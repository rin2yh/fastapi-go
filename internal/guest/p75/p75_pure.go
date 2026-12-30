//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32) int32 {
	a := m.M
	var bW, e, ap, P, bX, aq, bY, ar, bZ, as, at, b0, s, t, au, b1 int32
	var Q, R, av, b2, h, aw, ax, b3, u, b4, b5, ay, S, b6, az, b7 int32
	var b8, i, aA, T, U, aB, b9, v, ca, cb, cc, aC, aD, cd, ce, cf int32
	var aE, aF, cg, aG, w, aH, aI, aJ, j, aK, ch, x, ci, cj, aL, V int32
	var ck, aM, cl, cm, k, aN, W, X, aO, cn, y, co, cp, cq, aP, aQ int32
	var cr, aR, cs, aS, ct, aT, Y, cu, cv, aU, cw, aV, cx, Z, l, n int32
	var aW, aX, f, cy, z, A, aY, cz, cA, cB, aa, aZ, ab, a0, cC, a1 int32
	var a2, o, cD, cE, cF, B, cG, cH, cI, cJ, cK, cL, a3, cM, cN, ac int32
	var C, cO, a4, a5, a6, a7, cP, a8, cQ, cR, a9, cS, cT, cU, cV, ba int32
	var cW, cX, cY, cZ, c0, c1, c2, bb, c3, c4, bc, c5, bd, c6, c7, c8 int32
	var be, p, ad, D, ae, af, bf, bg, bh, ag, bi, c9, bj, ah, ai, E int32
	var bk, da, bl, b, bm, bn, db, dc, bo, dd, bp, de, F, df, G, dg int32
	var bq, H, dh, aj, g, br, bs, bt, bu, ak, bv, bw, bx, al, by, bz int32
	var di, q, bA, dj, am, bB, dk, bC, I, bD, bE, bF, bG, an, bH, ao int32
	var dl, c, J, dm, dn, do, r, bI, dp, bJ, K, bK, bL, dq, dr, bM int32
	var L, bN, bO, bP, N, bQ, bR, ds, dt, bS, O, bT, bU, d int32
	var bV, du int64
	_, _, _, _, _, _, _, _ = b6, cd, ck, cr, cE, cN, cT, cW
	bW = m.G0
	e = bW - 16
	m.G0 = e
	ap = Fn159(m, l0)
	a = m.M
	if ap == 0 {
		goto A
	}
	P = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(bX+88)))
	if aq == P {
		ar = P
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bY
B:
	if ar != 0 {
		d = P
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bZ != 256 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	s = b0
	t = at
r:
	switch s & 255 {
	case 0:
		goto q
	default:
	case 9, 10, 12, 32:
		goto C
	case 35:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(as+32))) = 27
	h = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = 16793500
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b4 == h {
		goto E
	}
	b5 = Fn4117(m)
	a = m.M
	if b5 != 0 {
		goto s
	}
E:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ay != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	S = 0
	b6 = Fn89(m, l0, aw, S, S, S, -1, ax, h)
	a = m.M
s:
	m.G0 = u + 16
	d = 0
a:
	m.G0 = e + 16
	return d
A:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+65))))
	if ce&1 == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(cf+32)))
	if 24 < uint32(aE) {
		goto e
	}
	if int32(1)<<(uint(aE)%32)&25167872 == 0 {
		goto e
	}
	aF = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cg + 88
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if w == aF {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	Fn2144(m, w)
	a = m.M
f:
	aJ = 20162364
	j = 0
	aK = 16787685
	ch = m.G0
	x = ch - 16
	m.G0 = x
	ci = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ci == j {
		goto G
	}
	cj = Fn4117(m)
	a = m.M
	if cj != 0 {
		goto t
	}
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	V = 0
	ck = Fn89(m, l0, aJ, V, V, V, -1, aK, j)
	a = m.M
t:
	m.G0 = x + 16
	d = 0
	goto a
q:
	d = ap
	goto a
D:
	Q = s
	R = t
I:
	switch Q & 255 {
	case 0, 10:
		s = Q
		t = R
		goto r
	default:
	}
	av = R + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	Q = b2
	R = av
	goto I
C:
	au = t + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	s = b1
	t = au
	goto r
F:
	az = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if az != 0 {
		i = az
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+(ay+-1)<<2)))
	i = b8
J:
	aA = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aA != -1 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != aB {
		goto L
	}
	v = 0
g:
	ca = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aC = ca + 1
	if aC != 0 {
		goto M
	}
	aD = -1
N:
	cd = Fn89(m, l0, aw, cb, v, cc, aD, ax, h)
	a = m.M
	goto s
K:
	v = aA + 1
	goto g
L:
	if aB == 0 {
		v = U - 0
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T+2708)))
	v = U - b9
	goto g
M:
	aD = aC
	goto N
e:
	aR = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if aS == aR {
		aT = aR
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = ct
O:
	if aT == 0 {
		goto P
	}
	Y = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if aU == Y {
		aV = Y
		goto Q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = cw
Q:
	cx = Fn4118(m, aV, cu)
	a = m.M
	if cx == 0 {
		d = Y
		goto a
	}
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(Z+l<<2+-4)))
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(l0+100))) = bV
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = bV
	if l < 1 {
		goto u
	}
	aW = l & 3
	if uint32(l) < 4 {
		aZ = 0
		goto R
	}
	aX = 0
	f = Z
S:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	z = 28
	A = 0
	*(*int32)(unsafe.Add(a, uint32(cy+z))) = A
	aY = 4
	cz = *(*int32)(unsafe.Add(a, uint32(f+aY)))
	*(*int32)(unsafe.Add(a, uint32(cz+z))) = A
	cA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(cA+z))) = A
	cB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cB+z))) = A
	aa = aX + aY
	if l&2147483644 != aa {
		aX = aa
		f = f + 16
		goto S
	}
	if aW == 0 {
		goto u
	}
	aZ = aa
R:
	ab = Z + aZ<<2
	a0 = aW
T:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(cC+28))) = 0
	a1 = a0 + -1
	if a1 != 0 {
		ab = ab + 4
		a0 = a1
		goto T
	}
u:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = a2
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cD+2744))) = a2
	cE = Fn159(m, l0)
	a = m.M
	cF = m.G0
	B = cF - 16
	m.G0 = B
	cG = Fn4117(m)
	a = m.M
	if cG == o {
		goto U
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+32)))
	switch cI + -10 {
	case 0, 6:
		goto V
	default:
	}
b:
	m.G0 = B + 16
	bb = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(c4+88)))
	if bc == bb {
		bd = bb
		goto W
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = c5
W:
	c6 = Fn4118(m, bd, c3)
	a = m.M
	if c6 == 0 {
		d = o
		goto a
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	be = c8 + 88
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c7
	if p == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad == D {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ae != 0 {
		goto Y
	}
	af = ad
Z:
	if af != D {
		goto aa
	}
	ai = 1
v:
	if ai == 0 {
		goto h
	}
X:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(E+2732)))
	if bk != 0 {
		b = bk
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if da == 0 {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if bl == 0 {
		goto w
	}
	b = bl
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(E+2700)))
	if bm != 0 {
		goto ac
	}
	bn = Fn12685(m, b)
	a = m.M
	if -1 < bn {
		goto ad
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dc, 16900328)
	a = m.M
	bp = db
ae:
	am = bp
af:
	if am != 0 {
		an = am
		goto x
	}
w:
	bB = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = dk + 88
	I = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	if I == bB {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto i
	}
	Fn2144(m, I)
	a = m.M
i:
	bF = 20198636
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < bG {
		an = bF
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bG + 1
	an = bF
x:
	du = *(*int64)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(e))) = du
	bH = 17037691
	ao = 0
	dl = m.G0
	c = dl - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	J = Fn4648(m, bH, ao)
	a = m.M
	if J < ao {
		r = ao
		goto j
	}
	if J != 0 {
		goto ag
	}
	r = 20198636
j:
	m.G0 = c + 16
	if r != 0 {
		goto ah
	}
	bI = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = dp + 88
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if K == bI {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = dr + 88
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	if L == dq {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto l
	}
	Fn2144(m, L)
	a = m.M
l:
	d = o
	goto a
H:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if aM != 0 {
		k = aM
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+(aL+-1)<<2)))
	k = cm
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aN != -1 {
		goto aj
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != aO {
		goto ak
	}
	y = 0
m:
	co = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	cp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aP = co + 1
	if aP != 0 {
		goto al
	}
	aQ = -1
am:
	cr = Fn89(m, l0, aJ, cp, y, cq, aQ, aK, j)
	a = m.M
	goto t
aj:
	y = aN + 1
	goto m
ak:
	if aO == 0 {
		y = X - 0
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W+2708)))
	y = X - cn
	goto m
al:
	aQ = aP
	goto am
y:
	Fn94(m, l0)
	a = m.M
	goto b
U:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cL != 0 {
		goto an
	}
	a3 = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = Fn88(m, l0, cM, a3, 16787602, a3)
	a = m.M
an:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac != 67 {
		goto ao
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if cO != 11 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C+480)))
	if a4 == 0 {
		goto ap
	}
	a5 = -1
	a6 = a4 + a5
	a7 = C + a6<<2
	cP = *(*int32)(unsafe.Add(a, uint32(a7+1484)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+684)))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(C+a6+484))))
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn87(m, l0, cR, a8, cP, a8, a5, 16950761, B)
	a = m.M
	goto b
V:
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = Fn4122(m, cJ)
	a = m.M
	if cK != 0 {
		goto y
	}
	goto b
z:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	c0 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	c1 = *(*int32)(unsafe.Add(a, uint32(n+20)))
	c2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	Fn87(m, l0, cY, cZ, c0, c1, c2, 16785380, cX)
	a = m.M
	goto y
ao:
	if 1 < uint32(ac+-5) {
		goto z
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	if ac == 5 {
		goto aq
	}
	ba = 16794458
ar:
	cW = Fn88(m, l0, cV, cU, ba, 0)
	a = m.M
	goto b
ap:
	a9 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = Fn88(m, l0, cS, a9, 16901317, a9)
	a = m.M
	goto b
aq:
	ba = 16794478
	goto ar
h:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = dt + 88
	O = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = p
	if O == ds {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto n
	}
	Fn2144(m, O)
	a = m.M
n:
	d = o
	goto a
o:
	ai = ah
	goto v
Y:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if bh < 1 {
		ah = bg
		goto o
	}
	ag = ae + 16
	bi = bh
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c9 == D {
		goto at
	}
	bj = bi + -1
	if bj == 0 {
		ah = bg
		goto o
	}
	ag = ag + 4
	bi = bj
	goto as
au:
	ah = base.B2i32(D == 20217688)
	goto o
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(af+128)))
	if bf != 0 {
		af = bf
		goto Z
	}
	goto au
at:
	ai = 1
	goto v
ac:
	if b&3 == 0 {
		g = b
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if de != 0 {
		goto av
	}
	bA = b - b
aw:
	dj = Fn3079(m, b, bA, bm, 0)
	a = m.M
	am = dj
	goto af
ad:
	bo = 0
	dd = Fn3050(m, b, bn, 1, bo, bo)
	a = m.M
	bp = dd
	goto ae
d:
	bA = q - b
	goto aw
c:
	br = g + -5
	bs = g + -4
ax:
	bt = 4
	bu = br + bt
	ak = bs + bt
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = ak
		goto ax
	}
	bx = bu
	al = ak
ay:
	by = 1
	bz = bx + by
	di = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if di != 0 {
		bx = bz
		al = al + by
		goto ay
	}
	q = bz
	goto d
av:
	F = b + 1
	if F&3 == 0 {
		g = F
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if df == 0 {
		q = F
		goto d
	}
	G = b + 2
	if G&3 == 0 {
		g = G
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dg == 0 {
		q = G
		goto d
	}
	bq = 3
	H = b + bq
	if H&bq == 0 {
		g = H
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dh == 0 {
		q = H
		goto d
	}
	aj = b + 4
	if aj&3 != 0 {
		q = aj
		goto d
	}
	g = aj
	goto c
ah:
	bP = p + 68
	N = *(*int32)(unsafe.Add(a, uint32(bP)))
	if N == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto p
	}
	Fn2144(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(bP))) = r
	goto h
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dm
	if J == 1 {
		dn = Fn4649(m, c+8, c+4)
		a = m.M
		r = dn
		goto j
	}
	do = Fn4650(m, c+8, c+4, 0, J)
	a = m.M
	r = do
	goto j
}
func Fn240(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, i, q, W, X, bd, Y, Z, aa, ab, be, bf, c, bg, bh int32
	var bi, bj, ac, r, ad, s, ae, bk, bl, bm, x, bn, h, bo, bp, af int32
	var ag, bq, br, ah, bs, bt, bu, bv, ai, j, bw, aj, bx, by, bz, y int32
	var bA, ak, bB, al, am, z, A, bC, B, an, C, ao, ap, k, aq, bD int32
	var bE, bF, d, t, bG, ar, bH, as, bI, at, bJ, au, bK, bL, bM, D int32
	var bN, av, bO, aw, ax, E, F, bP, G, ay, H, az, aA, l, aB, bQ int32
	var bR, bS, e, u, bT, aC, bU, aD, bV, aE, bW, aF, bX, bY, bZ, I int32
	var b0, aG, b1, aH, aI, J, K, b2, L, aJ, N, aK, aL, n, aM, b3 int32
	var b4, b5, f, v, b6, aN, b7, aO, b8, aP, b9, ca, aQ, cb, aR, cc int32
	var cd, aS, aT, ce, cf, cg, aU, O, aV, ch, aW, ci, aX, o, aY, cj int32
	var ck, cl, aZ, cm, cn, a0, co, a1, cp, cq, cr, P, cs, a2, ct, a3 int32
	var a4, Q, R, cu, S, a5, T, a6, a7, p, a8, cv, cw, cx, g, w int32
	var cy, a9, cz, ba, cA, bb, b, bc, cB int32
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bg {
		goto h
	}
	bh = Fn64(m, l0)
	a = m.M
	if -1 < bh {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	bc = l0 + 88
	cB = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cB + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto g
n:
	q = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = 8192
	if uint32(W+X) < uint32(q) {
		ab = 0
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bd != 0 {
		Z = 1
		aa = W
		goto q
	}
	Fn3722(m, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = base.B2i32(uint32(q) <= uint32(Y+X))
	aa = Y
q:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(q))
p:
	m.G0 = q
	if ab == 0 {
		goto g
	}
	goto f
h:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bj+c<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	ad = 12
	s = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	if ae != bk {
		x = ae
		goto r
	}
	bl = Fn64(m, l0)
	a = m.M
	if bl < 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bm
r:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(bn+x<<2)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo != 1 {
		ai = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	bp = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = Fn759(m, bp)
	a = m.M
	if af != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j != 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bx {
		y = aj
		goto u
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bz
u:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bA+y<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bB != 627 {
		al = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	al = ak
w:
	am = al
x:
	if am == 0 {
		goto y
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A+-1 < z {
		k = z
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = A<<2 + bC + -4
	an = A
z:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ao+-4) < 3 {
		goto A
	}
	if ao != 0 {
		k = C
		goto j
	}
A:
	ap = an + -1
	if 0 < ap {
		B = B + -4
		an = ap
		goto z
	}
	k = C
j:
	if k == 0 {
		b = z
		goto a
	}
	aq = 20
	bD = *(*int32)(unsafe.Add(a, uint32(k+aq)))
	bE = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	d = Fn4698(m, bF, 36)
	a = m.M
	if d != 0 {
		goto B
	}
	t = 0
C:
	if t == 0 {
		goto D
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG == 0 {
		b = t
		goto a
	}
D:
	ar = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if as == ar {
		at = ar
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bI
E:
	if at == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto b
	}
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
i:
	j = ai
	goto c
t:
	ag = Fn75(m, l0, af)
	a = m.M
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	br = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ah = 20
	bs = *(*int32)(unsafe.Add(a, uint32(h+ah)))
	bt = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	bv = Fn3510(m, ag, 1, bq, br, bs, bt, bu)
	a = m.M
	ai = bv
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != bK {
		D = au
		goto F
	}
	bL = Fn64(m, l0)
	a = m.M
	if bL < 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bM
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bN+D<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	if bO != 629 {
		aw = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aw = av
H:
	ax = aw
I:
	if ax == 0 {
		goto J
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if F+-1 < E {
		l = E
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = F<<2 + bP + -4
	ay = F
K:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(az+-4) < 3 {
		goto L
	}
	if az != 0 {
		l = H
		goto k
	}
L:
	aA = ay + -1
	if 0 < aA {
		G = G + -4
		ay = aA
		goto K
	}
	l = H
k:
	if l == 0 {
		b = E
		goto a
	}
	aB = 20
	bQ = *(*int32)(unsafe.Add(a, uint32(l+aB)))
	bR = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	e = Fn4698(m, bS, 36)
	a = m.M
	if e != 0 {
		goto M
	}
	u = 0
N:
	if u == 0 {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT == 0 {
		b = u
		goto a
	}
O:
	aC = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(bU+88)))
	if aD == aC {
		aE = aC
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bV
P:
	if aE == 0 {
		b = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto x
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bD
	*(*int32)(unsafe.Add(a, uint32(d+24))) = r
	*(*int32)(unsafe.Add(a, uint32(d+20))) = s
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20150616
	t = d
	goto C
J:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aF != bX {
		I = aF
		goto Q
	}
	bY = Fn64(m, l0)
	a = m.M
	if bY < 0 {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = bZ
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(b0+I<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b1 != 628 {
		aH = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aH = aG
S:
	aI = aH
T:
	if aI == 0 {
		goto U
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K+-1 < J {
		n = J
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = K<<2 + b2 + -4
	aJ = K
V:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aK+-4) < 3 {
		goto W
	}
	if aK != 0 {
		n = N
		goto l
	}
W:
	aL = aJ + -1
	if 0 < aL {
		L = L + -4
		aJ = aL
		goto V
	}
	n = N
l:
	if n == 0 {
		b = J
		goto a
	}
	aM = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(n+aM)))
	b4 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	f = Fn4698(m, b5, 36)
	a = m.M
	if f != 0 {
		goto X
	}
	v = 0
Y:
	if v == 0 {
		goto Z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 == 0 {
		b = v
		goto a
	}
Z:
	aN = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aO == aN {
		aP = aN
		goto aa
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = b8
aa:
	if aP == 0 {
		b = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	*(*int32)(unsafe.Add(a, uint32(e+32))) = bR
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e+24))) = r
	*(*int32)(unsafe.Add(a, uint32(e+20))) = s
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20150632
	u = e
	goto N
U:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 != 0 {
		goto b
	}
	ca = Fn66(m, 1, 20, l0)
	a = m.M
	if ca == 0 {
		goto ab
	}
	aQ = Fn249(m, l0)
	a = m.M
	if aQ != 0 {
		b = aQ
		goto a
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto b
	}
	aR = Fn79(m, l0)
	a = m.M
	if aR != 0 {
		b = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cc != 0 {
		goto b
	}
	cd = Fn68(m, 1, 6, l0, 7)
	a = m.M
	if cd == 0 {
		goto ac
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto ad
	}
	ce = Fn4805(m)
	a = m.M
	cf = Fn3721(m, ce, 1)
	a = m.M
	if cf == 0 {
		goto ae
	}
ad:
	Fn95(m, l0)
	a = m.M
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		goto d
	}
	aU = l0 + 8
	O = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = Fn226(m, l0)
	a = m.M
	if aV != 0 {
		o = aV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	ch = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ch != 0 {
		goto d
	}
	aW = Fn225(m, l0)
	a = m.M
	if aW != 0 {
		o = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	ci = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ci != 0 {
		goto d
	}
	aX = Fn287(m, l0)
	a = m.M
	if aX != 0 {
		o = aX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
d:
	o = 0
e:
	aY = l0 + 88
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj + -1
	if o != 0 {
		b = o
		goto a
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	ck = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ck != 0 {
		goto b
	}
	cl = Fn68(m, 1, 6, l0, 9)
	a = m.M
	if cl == 0 {
		goto af
	}
	aZ = Fn251(m, l0)
	a = m.M
	if aZ != 0 {
		b = aZ
		goto a
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		goto b
	}
	cn = Fn68(m, 1, 6, l0, 25)
	a = m.M
	if cn == 0 {
		goto ag
	}
	a0 = Fn252(m, l0)
	a = m.M
	if a0 != 0 {
		b = a0
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a1 != cp {
		P = a1
		goto ah
	}
	cq = Fn64(m, l0)
	a = m.M
	if cq < 0 {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cr
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs+P<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ct != 52 {
		a3 = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	a3 = a2
aj:
	a4 = a3
ak:
	if a4 == 0 {
		goto al
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < Q {
		p = Q
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cu + -4
	a5 = R
am:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a6+-4) < 3 {
		goto an
	}
	if a6 != 0 {
		p = T
		goto m
	}
an:
	a7 = a5 + -1
	if 0 < a7 {
		S = S + -4
		a5 = a7
		goto am
	}
	p = T
m:
	if p == 0 {
		b = Q
		goto a
	}
	a8 = 20
	cv = *(*int32)(unsafe.Add(a, uint32(p+a8)))
	cw = *(*int32)(unsafe.Add(a, uint32(p+24)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	g = Fn4698(m, cx, 36)
	a = m.M
	if g != 0 {
		goto ao
	}
	w = 0
ap:
	if w == 0 {
		goto aq
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cy == 0 {
		b = w
		goto a
	}
aq:
	a9 = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(cz+88)))
	if ba == a9 {
		bb = a9
		goto ar
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = cA
ar:
	if bb == 0 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = 0
	goto T
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	*(*int32)(unsafe.Add(a, uint32(f+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(f+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	*(*int32)(unsafe.Add(a, uint32(f+20))) = s
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20198636
	v = f
	goto Y
al:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a4 = 0
	goto ak
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	*(*int32)(unsafe.Add(a, uint32(g+32))) = cw
	*(*int32)(unsafe.Add(a, uint32(g+28))) = cv
	*(*int32)(unsafe.Add(a, uint32(g+24))) = r
	*(*int32)(unsafe.Add(a, uint32(g+20))) = s
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20214836
	w = g
	goto ap
}
func Fn267(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, k, q, W, X, a6, Y, Z, aa, ab, a7, ac, a8, ad, z int32
	var A, ae, af, l, r, ag, ah, a9, ai, aj, ak, al, ba, bb, bc, B int32
	var bd, be, bf, am, an, bg, bh, bi, ao, bj, bk, C, bl, bm, n, ap int32
	var bn, s, aq, t, ar, D, E, F, G, u, H, as, c, at, au, I int32
	var d, bo, av, aw, bp, bq, br, ax, bs, bt, J, bu, bv, o, ay, bw int32
	var bx, by, bz, K, bA, L, g, bB, b, az, aA, e, aB, v, w, bC int32
	var x, bD, bE, bF, bG, aC, bH, bI, aD, bJ, N, aE, y, aF, aG, bK int32
	var bL, aH, aI, bM, aJ, aK, bN, bO, bP, O, bQ, bR, bS, bT, bU, P int32
	var bV, bW, bX, h, bY, Q, aL, i, R, S, aM, bZ, aN, b0, b1, b2 int32
	var b3, b4, aO, aP, aQ, b5, aR, b6, b7, j, b8, aS, b9, aT, ca, aU int32
	var cb, cc, cd, ce, aV, cf, cg, aW, aX, aY, ch, ci, cj, T, ck, aZ int32
	var cl, a0, a1, cm, p, cn, co, a2, cp, a3, cq, a4, f, a5, cr int32
	_, _, _, _, _, _ = be, bz, bA, bB, cc, ce
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		f = ac
		goto a
	}
	ad = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = Fn261(m, l0)
	a = m.M
	if A == 0 {
		goto j
	}
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	if af == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a7, 16915269)
	a = m.M
	goto i
s:
	q = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(k+788)))
	X = 8192
	if uint32(W+X) < uint32(q) {
		ab = 0
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if a6 != 0 {
		Z = 1
		aa = W
		goto v
	}
	Fn3722(m, k)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(k+788)))
	Z = base.B2i32(uint32(q) <= uint32(Y+X))
	aa = Y
v:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(q))
u:
	m.G0 = q
	if ab == 0 {
		goto i
	}
	goto h
a:
	a5 = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cr + -1
	return f
c:
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		f = ac
		goto a
	}
	aW = Fn261(m, l0)
	a = m.M
	if aW == 0 {
		goto l
	}
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	if aY != ch {
		T = aY
		goto w
	}
	ci = Fn64(m, l0)
	a = m.M
	if ci < 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = cj
w:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ck+T<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cl != aX {
		a0 = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T + 1
	a0 = aZ
y:
	a1 = a0
z:
	if a1 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn3603(m, 1, cm)
	a = m.M
	if p == 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aW
A:
	if p == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co == 0 {
		f = p
		goto a
	}
B:
	a2 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if a3 == a2 {
		a4 = a2
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = cq
C:
	if a4 == 0 {
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
m:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = Fn2362(m, 4)
	a = m.M
	if B != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = Fn1132(m, bd)
	a = m.M
b:
	aV = l0 + 88
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cf + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ba, 16915269)
	a = m.M
	goto m
t:
	r = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(r) {
		al = 0
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if a9 != 0 {
		aj = 1
		ak = ag
		goto F
	}
	Fn3722(m, l)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aj = base.B2i32(uint32(r) <= uint32(ai+ah))
	ak = ai
F:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(r))
E:
	m.G0 = r
	if al == 0 {
		goto m
	}
	goto k
D:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto b
	}
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto G
	}
	bg = Fn4805(m)
	a = m.M
	bh = Fn3721(m, bg, 1)
	a = m.M
	if bh == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		n = 0
		goto d
	}
	ao = l0 + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = Fn70(m, l0, 12)
	a = m.M
	if bk == 0 {
		goto n
	}
	C = Fn261(m, l0)
	a = m.M
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl == 0 {
		n = C
		goto d
	}
	bm = Fn4117(m)
	a = m.M
	if bm == 0 {
		n = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
I:
	n = 0
d:
	ap = l0 + 88
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + -1
	if n == 0 {
		goto J
	}
	s = 0
	aq = 1
	t = B
	ar = n
	D = s
	E = s
	F = s
	G = aq
	u = s
	H = aq
K:
	if u == H {
		goto L
	}
	c = t
	at = H
M:
	*(*int32)(unsafe.Add(a, uint32(c+E))) = ar
	au = 8
	I = 1
	d = u + I
	bo = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + I
	if aw == 4000 {
		goto N
	}
	bp = Fn4805(m)
	a = m.M
	bq = Fn3721(m, bp, 1)
	a = m.M
	if bq == 0 {
		goto O
	}
N:
	Fn95(m, l0)
	a = m.M
O:
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br != 0 {
		o = 0
		goto e
	}
	ax = l0 + 8
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	bt = Fn70(m, l0, 12)
	a = m.M
	if bt == 0 {
		goto o
	}
	J = Fn261(m, l0)
	a = m.M
	if J == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		o = J
		goto e
	}
	bv = Fn4117(m)
	a = m.M
	if bv == 0 {
		o = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
P:
	o = 0
e:
	ay = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bw + -1
	if o != 0 {
		t = c
		ar = o
		D = D + 2
		E = E + 4
		F = F + au
		G = G + I
		u = d
		H = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bo
	if d == 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bx == 0 {
		goto R
	}
Q:
	Fn2365(m, c)
	a = m.M
	goto b
S:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = Fn1132(m, cd)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	Fn2365(m, B)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bj
	goto I
T:
	Fn2365(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = Fn1132(m, cb)
	a = m.M
	goto b
L:
	as = Fn2364(m, t, F)
	a = m.M
	if as == 0 {
		goto T
	}
	c = as
	at = D
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs
	goto P
R:
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto U
	}
	bz = Fn4137(m)
	a = m.M
	b = 0
f:
	if b == 0 {
		goto S
	}
	az = u + 0
	if 2147483646 < uint32(az) {
		goto p
	}
	if uint32(az) < 3 {
		aE = 0
		goto V
	}
	aA = 0
	e = aA
	aB = aA
W:
	v = 4
	w = b + v
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	x = c + e
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(bC+e))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = *(*int32)(unsafe.Add(a, uint32(x+v)))
	*(*int32)(unsafe.Add(a, uint32(bE+e+v))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = 8
	bH = *(*int32)(unsafe.Add(a, uint32(x+aC)))
	*(*int32)(unsafe.Add(a, uint32(bG+e+aC))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(x+aD)))
	*(*int32)(unsafe.Add(a, uint32(bI+e+aD))) = bJ
	N = aB + v
	if d&-4 != N {
		e = e + 16
		aB = N
		goto W
	}
	if d&3 == 0 {
		goto p
	}
	aE = N
V:
	y = aE << 2
	aF = G & 3
X:
	aG = 4
	bK = *(*int32)(unsafe.Add(a, uint32(b+aG)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(bK+y))) = bL
	aH = aF + -1
	if aH != 0 {
		y = y + aG
		aF = aH
		goto X
	}
p:
	Fn2365(m, c)
	a = m.M
	aI = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM + -1
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != bN {
		O = aK
		goto Y
	}
	bO = Fn64(m, l0)
	a = m.M
	if bO < 0 {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = bP
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+O<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS != aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	goto c
U:
	if d != 0 {
		goto ab
	}
	K = 0
ac:
	if !(uint32(K) < 4294967284) {
		bA = Fn4137(m)
		a = m.M
		b = 0
		goto f
	}
	L = K + 12
	g = Fn4698(m, by, L)
	a = m.M
	if g != 0 {
		goto ad
	}
	bB = Fn4137(m)
	a = m.M
	b = 0
	goto f
ab:
	K = d<<2 + -4
	goto ac
ad:
	if L == 0 {
		goto ae
	}
	base.MemoryFill(m, g, int32(0), L)
ae:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	b = g
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
aa:
	if b != 0 {
		goto af
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	P = Fn3603(m, 1, bU)
	a = m.M
	if P != 0 {
		goto ag
	}
	j = 0
g:
	if j == 0 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		f = j
		goto a
	}
ah:
	aS = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aT == aS {
		aU = aS
		goto ai
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = ca
ai:
	if aU == 0 {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
af:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, bW+1, bX)
	a = m.M
	if h != 0 {
		goto aj
	}
	j = 0
	goto g
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(P+4)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = A
	j = P
	goto g
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = A
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q < 2 {
		goto r
	}
	if Q == 2 {
		aP = 1
		goto ak
	}
	aL = Q + -1
	i = 4
	R = 0
al:
	S = 4
	aM = h + S
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b + S
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(bZ+i))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+i)))
	*(*int32)(unsafe.Add(a, uint32(b2+i+S))) = b4
	aO = R + 2
	if aL&-2 != aO {
		i = i + 8
		R = aO
		goto al
	}
	if aL&1 == 0 {
		goto r
	}
	aP = R + 3
ak:
	aQ = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(h+aQ)))
	aR = aP << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+aR+-4)))
	*(*int32)(unsafe.Add(a, uint32(b5+aR))) = b7
r:
	j = h
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = 0
	goto z
}
func Fn346(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, j, q, Y, Z, a8, aa, ab, ac, ad, a9, ba, bb, ae, af int32
	var bc, k, r, ag, ah, bd, ai, aj, ak, al, be, bf, bg, y, am, z int32
	var l, s, an, ao, bh, ap, aq, ar, as, bi, bj, bk, A, bl, bm, bn int32
	var at, au, bo, bp, bq, B, br, av, bs, aw, ax, ay, C, az, n, aA int32
	var D, E, o, F, G, bt, aB, bu, aC, bv, aD, aE, bw, bx, p, aF int32
	var aG, aH, aI, by, bz, bA, H, bB, aJ, bC, aK, aL, aM, b, e, I int32
	var bD, bE, J, bF, K, f, bG, c, aN, aO, d, aP, t, u, bH, v int32
	var bI, bJ, bK, bL, aQ, bM, bN, aR, bO, L, aS, w, aT, aU, bP, bQ int32
	var aV, x, bR, bS, N, bT, bU, bV, g, bW, O, aW, h, P, Q, aX int32
	var bX, aY, bY, bZ, b0, b1, b2, aZ, a0, a1, b3, a2, b4, b5, i, b6 int32
	var R, b7, a3, b8, a4, b9, a5, a6, ca, cb, cc, a7, S, T, U, V int32
	_, _, _, _, _, _ = bm, bx, bE, bF, bG, cb
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	T = bb
g:
	U = 0
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = V + -1
	return U
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto f
s:
	q = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Z = 8192
	if uint32(Y+Z) < uint32(q) {
		ad = 0
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ab = 1
		ac = Y
		goto v
	}
	Fn3722(m, j)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = base.B2i32(uint32(q) <= uint32(aa+Z))
	ac = aa
v:
	ad = ab & base.B2i32(uint32(ac+-16384) <= uint32(q))
u:
	m.G0 = q
	if ad == 0 {
		goto f
	}
	goto e
t:
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bg + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	T = S
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto j
w:
	r = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(r) {
		al = 0
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bd != 0 {
		aj = 1
		ak = ag
		goto z
	}
	Fn3722(m, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(k+788)))
	aj = base.B2i32(uint32(r) <= uint32(ai+ah))
	ak = ai
z:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(r))
y:
	m.G0 = r
	if al == 0 {
		goto j
	}
	goto i
x:
	y = Fn363(m, l0)
	a = m.M
	am = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	if y == 0 {
		a7 = z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = z + 1
	if z == 4000 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	S = a7 + -1
	goto k
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1132(m, bl)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = cc + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bi, 16915269)
	a = m.M
	goto n
A:
	s = m.G0
	an = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ao = 8192
	if uint32(an+ao) < uint32(s) {
		as = 0
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bh != 0 {
		aq = 1
		ar = an
		goto D
	}
	Fn3722(m, l)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aq = base.B2i32(uint32(s) <= uint32(ap+ao))
	ar = ap
D:
	as = aq & base.B2i32(uint32(ar+-16384) <= uint32(s))
C:
	m.G0 = s
	if as == 0 {
		goto n
	}
	goto m
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto a
	}
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != bo {
		B = au
		goto E
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bq
E:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(br+B<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if bs != at {
		aw = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
G:
	ax = aw
H:
	if ax == 0 {
		goto o
	}
	ay = Fn363(m, l0)
	a = m.M
	if ay == 0 {
		goto o
	}
	C = 0
	az = 1
	n = A
	aA = ay
	D = C
	E = C
	o = az
	F = C
	G = az
I:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt == 0 {
		goto p
	}
	aB = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bu+88)))
	if aC == aB {
		aD = aB
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bv
J:
	if aD == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, n)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto K
	}
	bE = Fn4137(m)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto L
	}
	if b < 1 {
		goto q
	}
	aN = b & 3
	if uint32(b) < 4 {
		aS = 0
		goto M
	}
	aO = 0
	d = aO
	aP = aO
N:
	t = 4
	u = c + t
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bH+d))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bJ+d+t))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = 8
	bM = *(*int32)(unsafe.Add(a, uint32(v+aQ)))
	*(*int32)(unsafe.Add(a, uint32(bL+d+aQ))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = 12
	bO = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	*(*int32)(unsafe.Add(a, uint32(bN+d+aR))) = bO
	L = aP + t
	if b&2147483644 != L {
		d = d + 16
		aP = L
		goto N
	}
	if aN == 0 {
		goto q
	}
	aS = L
M:
	w = aS << 2
	aT = aN
O:
	aU = 4
	bP = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bP+w))) = bQ
	aV = aT + -1
	if aV != 0 {
		w = w + aU
		aT = aV
		goto O
	}
q:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + -1
	if c != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bS)
	a = m.M
	if N != 0 {
		goto Q
	}
	i = 0
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	R = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if i == 0 {
		S = R
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		U = i
		V = R
		goto h
	}
	a3 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(b8+88)))
	if a4 == a3 {
		a5 = a3
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = b9
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if a5 == 0 {
		U = i
		V = a6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = a6
	goto g
o:
	b = 0
	e = A
	I = bk
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto H
p:
	if o+-1 == G {
		goto S
	}
	p = n
	aF = G
T:
	*(*int32)(unsafe.Add(a, uint32(p+F))) = aA
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if aI != by {
		H = aI
		goto U
	}
	bz = Fn64(m, l0)
	a = m.M
	if bz < 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bB+H<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bC != aH {
		aK = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aK = aJ
W:
	aL = aK
X:
	if aL == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	aM = Fn363(m, l0)
	a = m.M
	if aM == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	n = p
	aA = aM
	D = D + 2
	E = E + 8
	o = o + 1
	F = F + 4
	G = aF
	goto I
S:
	aE = Fn2364(m, n, E)
	a = m.M
	if aE != 0 {
		p = aE
		aF = D
		goto T
	}
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1132(m, bw)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto X
L:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1132(m, ca)
	a = m.M
	goto a
K:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bF = Fn4137(m)
		a = m.M
		c = 0
		goto c
	}
	K = J + 12
	f = Fn4698(m, bD, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bG = Fn4137(m)
	a = m.M
	c = 0
	goto c
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto c
P:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bU+1, bV)
	a = m.M
	if g != 0 {
		goto ac
	}
	i = 0
	goto d
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	i = N
	goto d
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		a0 = 1
		goto ad
	}
	aW = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aX = g + Q
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c + Q
	bY = *(*int32)(unsafe.Add(a, uint32(aY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bX+h))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+h)))
	*(*int32)(unsafe.Add(a, uint32(b0+h+Q))) = b2
	aZ = P + 2
	if aW&-2 != aZ {
		h = h + 8
		P = aZ
		goto ae
	}
	if aW&1 == 0 {
		goto r
	}
	a0 = P + 3
ad:
	a1 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a2 = a0 << 2
	b4 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+a2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b3+a2))) = b5
r:
	i = g
	goto d
}
func Fn347(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, U, g, k, V, W, bT, X, Y, Z, aa, bU, bV, e, bW, ab int32
	var bX, bY, r, bZ, ac, ad, ae, b0, af, s, h, l, ag, ah, b1, ai int32
	var aj, ak, al, b2, am, an, b3, ao, b4, b5, b6, t, b7, ap, b8, aq int32
	var ar, b9, ca, as, cb, cc, cd, at, au, ce, av, cf, cg, aw, ch, ci int32
	var u, d, ax, cj, ck, cl, v, cm, ay, cn, az, aA, co, aB, cp, cq int32
	var aC, cr, aD, cs, w, aE, aF, aG, aH, ct, aI, cu, aJ, cv, aK, aL int32
	var aM, cw, aN, cx, cy, x, aO, y, aP, cz, cA, cB, aQ, aR, cC, aS int32
	var cD, cE, aT, cF, cG, z, A, cH, aU, cI, cJ, cK, B, cL, aV, cM int32
	var aW, aX, aY, aZ, a0, cN, cO, cP, C, cQ, a1, cR, a2, a3, a4, a5 int32
	var D, cS, E, a6, F, a7, a8, i, a9, cT, cU, cV, G, cW, ba, cX int32
	var bb, cY, bc, bd, cZ, be, c0, c1, c2, bf, bg, c3, bh, c4, c5, bi int32
	var c6, c7, H, I, c8, bj, c9, da, db, J, dc, bk, dd, bl, bm, n int32
	var bn, de, df, dg, K, dh, bo, di, bp, bq, br, L, N, dj, O, bs int32
	var P, bt, bu, j, dk, dl, o, p, bv, bw, bx, by, bz, f, bA, bB int32
	var dm, dn, bC, do, dp, bD, dq, dr, bE, ds, dt, bF, Q, R, bG, bH int32
	var S, bI, bJ, du, dv, bK, bL, bM, q, bN, dw, b, dx, bO, dy, bP int32
	var dz, bQ, c, dA, bR, bS int32
	_ = ct
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bV != 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != bW {
		r = 0
		goto w
	}
	ab = 0
	bX = Fn64(m, l0)
	a = m.M
	if bX < ab {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = bY
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bZ+e<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if b0 == 0 {
		aO = r
		goto l
	}
	af = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	if r != 0 {
		bR = 0
		bS = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = s + 1
	if s == 4000 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bU, 16915269)
	a = m.M
	goto k
v:
	k = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(g+788)))
	W = 8192
	if uint32(V+W) < uint32(k) {
		aa = 0
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if bT != 0 {
		Y = 1
		Z = V
		goto A
	}
	Fn3722(m, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g+788)))
	Y = base.B2i32(uint32(k) <= uint32(X+W))
	Z = X
A:
	aa = Y & base.B2i32(uint32(Z+-16384) <= uint32(k))
z:
	m.G0 = k
	if aa == 0 {
		goto k
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bS + -1
	return bR
a:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bR = c
	bS = dA
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = ab
	goto a
l:
	y = 0
	if aO != 0 {
		c = y
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP != cz {
		aQ = aP
		goto B
	}
	cA = Fn64(m, l0)
	a = m.M
	if cA < 0 {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = cB
B:
	aR = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cC+aQ<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cD != 1 {
		z = aR
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = Fn759(m, cE)
	a = m.M
	if aT != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
o:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
f:
	c = 0
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		goto F
	}
	an = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = b3 + -1
	x = am
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	aO = x
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b2, 16915269)
	a = m.M
	goto p
y:
	l = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(h+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(l) {
		al = 0
		goto G
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if b1 != 0 {
		aj = 1
		ak = ag
		goto H
	}
	Fn3722(m, h)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h+788)))
	aj = base.B2i32(uint32(l) <= uint32(ai+ah))
	ak = ai
H:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(l))
G:
	m.G0 = l
	if al == 0 {
		goto p
	}
	goto n
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != b4 {
		t = ao
		goto I
	}
	b5 = Fn64(m, l0)
	a = m.M
	if b5 < 0 {
		goto J
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = b6
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(b7+t<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b8 != 650 {
		aq = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	aq = ap
K:
	ar = aq
L:
	if ar == 0 {
		goto b
	}
	b9 = Fn360(m, l0)
	a = m.M
	if b9 == 0 {
		goto b
	}
	ca = Fn345(m, l0)
	a = m.M
	if ca == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != cb {
		at = as
		goto M
	}
	cc = Fn64(m, l0)
	a = m.M
	if cc < 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = cd
M:
	au = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(ce+at<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if cf != 1 {
		u = au
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = Fn759(m, cg)
	a = m.M
	if aw != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
r:
	if d == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != cj {
		v = ax
		goto P
	}
	ck = Fn64(m, l0)
	a = m.M
	if ck < 0 {
		goto Q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = cl
P:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cm+v<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cn != 651 {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	az = ay
R:
	aA = az
S:
	if aA == 0 {
		goto b
	}
	co = Fn361(m, l0)
	a = m.M
	if co == 0 {
		goto b
	}
	aB = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cs = m.G0
	w = cs - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aB
	aE = -5
	if aC == aE {
		goto T
	}
	aF = aC + 1
U:
	aG = -5
	if aD == aG {
		goto V
	}
	aH = aD + 1
W:
	ct = Fn89(m, l0, cp, cq, aF, cr, aH, 17042518, aB)
	a = m.M
	m.G0 = w + 16
	aI = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cu+88)))
	if aJ == aI {
		aK = aI
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cv
X:
	if aK != 0 {
		aL = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = aL
		aM = l0 + 88
		cw = *(*int32)(unsafe.Add(a, uint32(aM)))
		*(*int32)(unsafe.Add(a, uint32(aM))) = cw + -1
		x = aL
		goto q
	}
b:
	aN = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cx + -1
	cy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	x = cy
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto r
g:
	d = u
	goto r
O:
	ch = Fn12679(m, aw, 16781332)
	a = m.M
	if ch != 0 {
		u = au
		goto g
	}
	ci = Fn74(m, l0)
	a = m.M
	u = ci
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = 0
	goto S
T:
	aF = aE
	goto U
V:
	aH = aG
	goto W
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto o
e:
	A = z
	goto o
D:
	cF = Fn12679(m, aT, 16781332)
	a = m.M
	if cF != 0 {
		z = aR
		goto e
	}
	cG = Fn74(m, l0)
	a = m.M
	z = cG
	goto e
E:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aU != cI {
		B = aU
		goto Y
	}
	cJ = Fn64(m, l0)
	a = m.M
	if cJ < 0 {
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cK
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(cL+B<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cM != 650 {
		aW = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aW = aV
aa:
	aX = aW
ab:
	if aX == 0 {
		goto c
	}
	aY = Fn360(m, l0)
	a = m.M
	if aY == 0 {
		goto c
	}
	aZ = Fn345(m, l0)
	a = m.M
	if aZ == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != cN {
		C = a0
		goto ac
	}
	cO = Fn64(m, l0)
	a = m.M
	if cO < 0 {
		goto ad
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = cP
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ+C<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cR != 651 {
		a2 = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	a2 = a1
ae:
	a3 = a2
af:
	if a3 == 0 {
		goto c
	}
	a4 = Fn361(m, l0)
	a = m.M
	if a4 == 0 {
		goto c
	}
	a5 = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < a5 {
		i = a5
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + cS + -4
	a6 = D
ag:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(a7+-4) < 3 {
		goto ah
	}
	if a7 != 0 {
		i = F
		goto s
	}
ah:
	a8 = a6 + -1
	if 0 < a8 {
		E = E + -4
		a6 = a8
		goto ag
	}
	i = F
s:
	if i == 0 {
		c = y
		goto a
	}
	a9 = 20
	cT = *(*int32)(unsafe.Add(a, uint32(i+a9)))
	cU = *(*int32)(unsafe.Add(a, uint32(i+24)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+a9)))
	G = Fn157(m, l0, aY, aZ, a4, A, ae, ad, cT, cU, cV)
	a = m.M
	if G == 0 {
		goto ai
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cW == 0 {
		c = G
		goto a
	}
ai:
	ba = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(cX+88)))
	if bb == ba {
		bc = ba
		goto aj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = cY
aj:
	if bc == 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	bd = l0 + 60
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cZ != 0 {
		c = y
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != c0 {
		bf = be
		goto ak
	}
	c1 = Fn64(m, l0)
	a = m.M
	if c1 < 0 {
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = c2
ak:
	bg = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(c3+bf<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c4 != 1 {
		H = bg
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = Fn759(m, c5)
	a = m.M
	if bi != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c8 != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != c9 {
		J = bj
		goto an
	}
	da = Fn64(m, l0)
	a = m.M
	if da < 0 {
		goto ao
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = db
an:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(dc+J<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dd != 650 {
		bl = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	bl = bk
ap:
	bm = bl
aq:
	if bm == 0 {
		goto d
	}
	n = Fn362(m, l0)
	a = m.M
	if n == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bn != de {
		K = bn
		goto ar
	}
	df = Fn64(m, l0)
	a = m.M
	if df < 0 {
		goto as
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = dg
ar:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(dh+K<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bo)))
	if di != 651 {
		bp = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	bp = bo
at:
	bq = bp
au:
	if bq == 0 {
		goto d
	}
	br = Fn361(m, l0)
	a = m.M
	if br == 0 {
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if N+-1 < L {
		j = L
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = N<<2 + dj + -4
	bs = N
av:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bt+-4) < 3 {
		goto aw
	}
	if bt != 0 {
		j = P
		goto u
	}
aw:
	bu = bs + -1
	if 0 < bu {
		O = O + -4
		bs = bu
		goto av
	}
	j = P
u:
	if j == 0 {
		c = L
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j+24)))
	dl = *(*int32)(unsafe.Add(a, uint32(j+20)))
	o = 0
	if n == o {
		q = o
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p < 1 {
		q = o
		goto i
	}
	bv = p & 3
	bw = 4
	bx = *(*int32)(unsafe.Add(a, uint32(n+bw)))
	by = 0
	if uint32(p) < uint32(bw) {
		bG = by
		bH = by
		goto ax
	}
	bz = 0
	f = bx
	bA = bz
	bB = bz
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == 52 {
		goto az
	}
	bC = 1
aA:
	do = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == 52 {
		goto aB
	}
	bD = 1
aC:
	dq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr == 52 {
		goto aD
	}
	bE = 1
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt == 52 {
		goto aF
	}
	bF = 1
aG:
	Q = bC + (bD + (bE + (bF + bA)))
	R = bB + 4
	if p&2147483644 != R {
		f = f + 16
		bA = Q
		bB = R
		goto ay
	}
	if bv == 0 {
		q = Q
		goto i
	}
	bG = Q
	bH = R
ax:
	S = bx + bH<<2
	bI = bG
	bJ = bv
aH:
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 52 {
		goto aI
	}
	bK = 1
aJ:
	bL = bK + bI
	bM = bJ + -1
	if bM != 0 {
		S = S + 4
		bI = bL
		bJ = bM
		goto aH
	}
	q = bL
i:
	bN = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4698(m, dw, 48)
	a = m.M
	if b == bN {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	*(*int32)(unsafe.Add(a, uint32(b+44))) = dk
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dl
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+16))) = base.B2i32(I != bN)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+8))) = br
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
aK:
	if b == 0 {
		goto aL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dx == 0 {
		c = b
		goto a
	}
aL:
	bO = 0
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(dy+88)))
	if bP == bO {
		bQ = bO
		goto aM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dz
aM:
	if bQ == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = 0
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = 0
	goto af
al:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto t
h:
	I = H
	goto t
am:
	c6 = Fn12679(m, bi, 16781332)
	a = m.M
	if c6 != 0 {
		H = bg
		goto h
	}
	c7 = Fn74(m, l0)
	a = m.M
	H = c7
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bq = 0
	goto au
az:
	bC = 3
	goto aA
aB:
	bD = 3
	goto aC
aD:
	bE = 3
	goto aE
aF:
	bF = 3
	goto aG
aI:
	bK = 3
	goto aJ
}
func Fn366(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, j, q, Y, Z, a8, aa, ab, ac, ad, a9, ba, bb, ae, af int32
	var bc, k, r, ag, ah, bd, ai, aj, ak, al, be, bf, bg, y, am, z int32
	var l, s, an, ao, bh, ap, aq, ar, as, bi, bj, bk, A, bl, bm, bn int32
	var at, au, bo, bp, bq, B, br, av, bs, aw, ax, ay, C, az, n, aA int32
	var D, E, o, F, G, bt, aB, bu, aC, bv, aD, aE, bw, bx, p, aF int32
	var aG, aH, aI, by, bz, bA, H, bB, aJ, bC, aK, aL, aM, b, e, I int32
	var bD, bE, J, bF, K, f, bG, c, aN, aO, d, aP, t, u, bH, v int32
	var bI, bJ, bK, bL, aQ, bM, bN, aR, bO, L, aS, w, aT, aU, bP, bQ int32
	var aV, x, bR, bS, N, bT, bU, bV, g, bW, O, aW, h, P, Q, aX int32
	var bX, aY, bY, bZ, b0, b1, b2, aZ, a0, a1, b3, a2, b4, b5, i, b6 int32
	var R, b7, a3, b8, a4, b9, a5, a6, ca, cb, cc, a7, S, T, U, V int32
	_, _, _, _, _, _ = bm, bx, bE, bF, bG, cb
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	T = bb
g:
	U = 0
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = V + -1
	return U
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto f
s:
	q = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Z = 8192
	if uint32(Y+Z) < uint32(q) {
		ad = 0
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ab = 1
		ac = Y
		goto v
	}
	Fn3722(m, j)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = base.B2i32(uint32(q) <= uint32(aa+Z))
	ac = aa
v:
	ad = ab & base.B2i32(uint32(ac+-16384) <= uint32(q))
u:
	m.G0 = q
	if ad == 0 {
		goto f
	}
	goto e
t:
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bg + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	T = S
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto j
w:
	r = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(r) {
		al = 0
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bd != 0 {
		aj = 1
		ak = ag
		goto z
	}
	Fn3722(m, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(k+788)))
	aj = base.B2i32(uint32(r) <= uint32(ai+ah))
	ak = ai
z:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(r))
y:
	m.G0 = r
	if al == 0 {
		goto j
	}
	goto i
x:
	y = Fn368(m, l0)
	a = m.M
	am = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	if y == 0 {
		a7 = z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = z + 1
	if z == 4000 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	S = a7 + -1
	goto k
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1132(m, bl)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = cc + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bi, 16915269)
	a = m.M
	goto n
A:
	s = m.G0
	an = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ao = 8192
	if uint32(an+ao) < uint32(s) {
		as = 0
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bh != 0 {
		aq = 1
		ar = an
		goto D
	}
	Fn3722(m, l)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aq = base.B2i32(uint32(s) <= uint32(ap+ao))
	ar = ap
D:
	as = aq & base.B2i32(uint32(ar+-16384) <= uint32(s))
C:
	m.G0 = s
	if as == 0 {
		goto n
	}
	goto m
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto a
	}
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != bo {
		B = au
		goto E
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bq
E:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(br+B<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if bs != at {
		aw = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
G:
	ax = aw
H:
	if ax == 0 {
		goto o
	}
	ay = Fn368(m, l0)
	a = m.M
	if ay == 0 {
		goto o
	}
	C = 0
	az = 1
	n = A
	aA = ay
	D = C
	E = C
	o = az
	F = C
	G = az
I:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt == 0 {
		goto p
	}
	aB = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bu+88)))
	if aC == aB {
		aD = aB
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bv
J:
	if aD == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, n)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto K
	}
	bE = Fn4137(m)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto L
	}
	if b < 1 {
		goto q
	}
	aN = b & 3
	if uint32(b) < 4 {
		aS = 0
		goto M
	}
	aO = 0
	d = aO
	aP = aO
N:
	t = 4
	u = c + t
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bH+d))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bJ+d+t))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = 8
	bM = *(*int32)(unsafe.Add(a, uint32(v+aQ)))
	*(*int32)(unsafe.Add(a, uint32(bL+d+aQ))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = 12
	bO = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	*(*int32)(unsafe.Add(a, uint32(bN+d+aR))) = bO
	L = aP + t
	if b&2147483644 != L {
		d = d + 16
		aP = L
		goto N
	}
	if aN == 0 {
		goto q
	}
	aS = L
M:
	w = aS << 2
	aT = aN
O:
	aU = 4
	bP = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bP+w))) = bQ
	aV = aT + -1
	if aV != 0 {
		w = w + aU
		aT = aV
		goto O
	}
q:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + -1
	if c != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bS)
	a = m.M
	if N != 0 {
		goto Q
	}
	i = 0
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	R = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if i == 0 {
		S = R
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		U = i
		V = R
		goto h
	}
	a3 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(b8+88)))
	if a4 == a3 {
		a5 = a3
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = b9
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if a5 == 0 {
		U = i
		V = a6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = a6
	goto g
o:
	b = 0
	e = A
	I = bk
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto H
p:
	if o+-1 == G {
		goto S
	}
	p = n
	aF = G
T:
	*(*int32)(unsafe.Add(a, uint32(p+F))) = aA
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if aI != by {
		H = aI
		goto U
	}
	bz = Fn64(m, l0)
	a = m.M
	if bz < 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bB+H<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bC != aH {
		aK = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aK = aJ
W:
	aL = aK
X:
	if aL == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	aM = Fn368(m, l0)
	a = m.M
	if aM == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	n = p
	aA = aM
	D = D + 2
	E = E + 8
	o = o + 1
	F = F + 4
	G = aF
	goto I
S:
	aE = Fn2364(m, n, E)
	a = m.M
	if aE != 0 {
		p = aE
		aF = D
		goto T
	}
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1132(m, bw)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto X
L:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1132(m, ca)
	a = m.M
	goto a
K:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bF = Fn4137(m)
		a = m.M
		c = 0
		goto c
	}
	K = J + 12
	f = Fn4698(m, bD, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bG = Fn4137(m)
	a = m.M
	c = 0
	goto c
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto c
P:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bU+1, bV)
	a = m.M
	if g != 0 {
		goto ac
	}
	i = 0
	goto d
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	i = N
	goto d
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		a0 = 1
		goto ad
	}
	aW = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aX = g + Q
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c + Q
	bY = *(*int32)(unsafe.Add(a, uint32(aY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bX+h))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+h)))
	*(*int32)(unsafe.Add(a, uint32(b0+h+Q))) = b2
	aZ = P + 2
	if aW&-2 != aZ {
		h = h + 8
		P = aZ
		goto ae
	}
	if aW&1 == 0 {
		goto r
	}
	a0 = P + 3
ad:
	a1 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a2 = a0 << 2
	b4 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+a2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b3+a2))) = b5
r:
	i = g
	goto d
}
func Fn933(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, S, c, e, g, aH, T, U, y, V, z, W, X, A, Y, Z int32
	var aa, i, B, aI, C, aJ, ab, D, E, ac, j, aK, k, ad, l, ae int32
	var n, aL, o, F, d, f, af, aM, ag, ah, G, ai, H, aj, ak, I int32
	var al, am, an, p, q, aN, J, aO, ao, r, K, s, aP, t, u, h int32
	var ap, L, aq, ar, as, N, O, at, au, av, P, aw, ax, ay, v, az int32
	var Q, aA, aB, aQ, aC, aD, aE, R, aR, b, w, aS, aT, aU, x, aF int32
	aG = m.G0
	S = 32
	c = aG - S
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if uint32(g) <= uint32(e) {
		aF = 0
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch int32(uint32(aH)>>3)&15 + -11 {
	case 0:
		i = 1
		goto a
	case 1:
		goto h
	case 2, 3:
		goto i
	default:
	}
	i = 0
a:
	B = l0 + 24
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aI + i
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ab = l0 + 12
	D = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = E
	ac = l0 + 20
	if uint32(aJ) < 248 {
		goto j
	}
	j = -1
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = l0 + 28
	ad = 1
	l = e + ad
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	ae = E + aK<<(uint(ad)%32)&14 + 2
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	if uint32(g) <= uint32(l) {
		F = l
		goto e
	}
	n = l
l:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if aL <= -1 {
		F = n
		goto e
	}
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if uint32(o) < uint32(g) {
		n = o
		goto l
	}
	F = o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	d = F
	f = ae
	af = C
m:
	if uint32(g) <= uint32(d) {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch int32(uint32(aM)>>3)&15 + -11 {
	case 0:
		p = 1
		goto b
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
	p = 0
b:
	q = af + p
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	if uint32(aN) < 248 {
		goto q
	}
	J = -1
r:
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ao = 1
	r = d + ao
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	K = aO<<(uint(ao)%32)&14 + f + 2
	*(*int32)(unsafe.Add(a, uint32(D))) = K
	if uint32(g) <= uint32(r) {
		u = r
		goto f
	}
	s = r
s:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aP <= -1 {
		u = s
		goto f
	}
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if uint32(t) < uint32(g) {
		s = t
		goto s
	}
	u = t
f:
	if J == j {
		d = u
		f = K
		af = q
		goto m
	}
	if f < 1 {
		aD = K
		goto t
	}
	h = u + -1
u:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = h
	ap = -1
	L = h + ap
	aq = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if ap < aq {
		h = L
		goto u
	}
	switch int32(uint32(aq)>>3)&15 + -11 {
	case 0:
		v = -1
		goto c
	case 1:
		goto v
	case 2, 3:
		goto w
	default:
	}
	v = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	az = q + v
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = az
	Q = L
x:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aB = -1
	if aB < aA {
		Q = Q + aB
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f - aA<<1&14 + -2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(aQ) < 248 {
		goto y
	}
	aC = -1
z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aC
n:
	aD = f
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 245
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	aE = 17051447
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	w = Fn4648(m, aE, R)
	a = m.M
	if w < R {
		x = R
		goto d
	}
	if w != 0 {
		goto A
	}
	x = 20198636
d:
	m.G0 = b + 16
	aF = x
g:
	m.G0 = c + 32
	return aF
h:
	i = 2
	goto a
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	U = T & 63
	if T&64 == 0 {
		A = U
		goto B
	}
	y = e + 2
	V = U
	z = 6
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	X = int32(int64(W&63<<(uint(z)%32)) | int64(V))
	if W&64 != 0 {
		y = y + 1
		V = X
		z = z + 6
		goto C
	}
	A = X
B:
	Y = 1
	Z = int32(uint32(A) >> (uint(Y) % 32))
	if A&Y != 0 {
		goto D
	}
	aa = Z
E:
	i = aa
	goto a
D:
	aa = 0 - Z
	goto E
j:
	j = C
	goto k
o:
	p = 2
	goto b
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ah = ag & 63
	if ag&64 == 0 {
		I = ah
		goto F
	}
	G = d + 2
	ai = ah
	H = 6
G:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ak = int32(int64(aj&63<<(uint(H)%32)) | int64(ai))
	if aj&64 != 0 {
		G = G + 1
		ai = ak
		H = H + 6
		goto G
	}
	I = ak
F:
	al = 1
	am = int32(uint32(I) >> (uint(al) % 32))
	if I&al != 0 {
		goto H
	}
	an = am
I:
	p = an
	goto b
H:
	an = 0 - am
	goto I
q:
	J = q
	goto r
v:
	v = -2
	goto c
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	as = ar & 63
	if ar&64 == 0 {
		P = as
		goto J
	}
	N = h + 2
	O = 6
	at = as
K:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	av = int32(int64(au&63<<(uint(O)%32)) | int64(at))
	if au&64 != 0 {
		N = N + 1
		O = O + 6
		at = av
		goto K
	}
	P = av
J:
	aw = 1
	ax = int32(uint32(P) >> (uint(aw) % 32))
	if P&aw != 0 {
		goto L
	}
	ay = 0 - ax
M:
	v = ay
	goto c
L:
	ay = ax
	goto M
y:
	aC = az
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if w == 1 {
		aT = Fn4649(m, b+8, b+4)
		a = m.M
		x = aT
		goto d
	}
	aU = Fn4650(m, b+8, b+4, 0, w)
	a = m.M
	x = aU
	goto d
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cU, i, ak, j, a6, a7, a8, a9, al, ba, cV, bb, cW, Y, bc, am int32
	var bd, an, ao, be, bf, bg, ap, bh, cX, bi, aq, ar, bj, cY, bk, bl int32
	var cZ, as, bm, Z, bn, bo, S, bp, bq, b, C, at, k, br, bs, bt int32
	var bu, au, bv, c0, bw, c1, aa, bx, av, by, aw, ax, bz, bA, bB, ay int32
	var bC, c2, bD, az, aA, aB, c3, c4, aC, bE, ab, bF, bG, T, bH, bI int32
	var c, ac, w, bJ, D, x, y, z, l, f, g, h, n, o, U, ad int32
	var aD, c5, c6, bK, bL, c7, c8, c9, da, bM, db, dc, aE, dd, de, df int32
	var aF, bN, dg, bO, dh, aG, di, dj, e, dk, E, aH, dl, dm, dn, do int32
	var bP, bQ, F, dp, bR, dq, bS, aI, bT, bU, dr, G, bV, ds, bW, dt int32
	var du, bX, dv, dw, dx, dy, dz, bY, bZ, b0, b1, aJ, b2, dA, b3, dB int32
	var dC, aK, b4, aL, aM, dD, H, aN, dE, dF, dG, dH, b5, b6, I, dI int32
	var b7, dJ, b8, aO, b9, ca, dK, J, cb, dL, aP, dM, dN, d, dO, K int32
	var aQ, dP, dQ, dR, dS, cc, cd, L, dT, ce, dU, cf, aR, cg, ch, dV int32
	var N, ci, dW, aS, dX, dY, dZ, cj, ck, d0, aT, d1, d2, d3, cl, cm int32
	var d4, V, W, X, cn, d5, d6, co, d7, d8, d9, ea, eb, cp, cq, cr int32
	var cs, aU, ct, ec, cu, ed, ee, aV, cv, aW, aX, ef, O, aY, eg, eh int32
	var ei, ej, cw, cx, P, ek, cy, el, cz, aZ, cA, cB, em, Q, cC, en int32
	var ae, af, ag, ah, ai, aj, p, q, r, s, t, u, v, a0, a1, eo int32
	var cD, ep, eq, er, cE, es, et, a2, eu, ev, ew, a3, cF, a4, ex, cG int32
	var ey, cH, cI, cJ, cK, cL, cM, cN, a5, ez, cO, eA, cP, A, B, cQ int32
	var cR, cS, cT, R int32
	_, _, _, _ = dq, dJ, dU, el
	cU = m.G0
	i = cU - 32
	m.G0 = i
	if l3 != 0 {
		goto P
	}
	ak = 0
	j = Fn2624(m, 20213584, ak)
	a = m.M
	if j == ak {
		Y = ak
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(j+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j+20))) = j + 32
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	al = j + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = al
	ba = j + -4
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | cV&3
	bb = a6 + 3824
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cW + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = al
	Y = j
Q:
	if Y != 0 {
		b = Y
		C = Y
		goto m
	}
	R = -1
c:
	m.G0 = i + 32
	return R
m:
	if l4 != 0 {
		goto R
	}
	at = 0
	k = Fn2624(m, 20213584, at)
	a = m.M
	if k == at {
		aa = at
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k+20))) = k + 32
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+3836)))
	bt = bs + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	au = k + -8
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	bv = k + -4
	c0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu | c0&3
	bw = br + 3824
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bs
	*(*int32)(unsafe.Add(a, uint32(bt))) = au
	aa = k
S:
	if aa != 0 {
		c = aa
		ac = aa
		goto n
	}
	A = -1
	B = 0
o:
	if C == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto p
	}
	Fn2144(m, C)
	a = m.M
p:
	if B == 0 {
		R = A
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		R = A
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		R = A
		goto c
	}
	Fn2144(m, B)
	a = m.M
	R = A
	goto c
P:
	bc = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if am == 20213584 {
		b = l3
		C = bc
		goto m
	}
	bd = 20213584
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if an != 0 {
		goto T
	}
	ao = am
U:
	if ao != bd {
		goto V
	}
	ar = 1
A:
	if ar != 0 {
		b = l3
		C = bc
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l3
	bj = 0
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	bk = 16
	bl = i + bk
	cZ = m.G0
	as = cZ - bk
	m.G0 = as
	bm = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bj
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bl
	if Z == bj {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo
	if bo != 0 {
		goto q
	}
	Fn2144(m, Z)
	a = m.M
q:
	S = Fn3064(m, 16981289, bl)
	a = m.M
	if S == 0 {
		goto r
	}
	Fn4107(m, l0, cY, S)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto r
	}
	Fn2144(m, S)
	a = m.M
r:
	m.G0 = as + 16
	R = -1
	goto c
s:
	ar = aq
	goto A
T:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bg < 1 {
		aq = bf
		goto s
	}
	ap = an + 16
	bh = bg
W:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cX == bd {
		goto X
	}
	bi = bh + -1
	if bi == 0 {
		aq = bf
		goto s
	}
	ap = ap + 4
	bh = bi
	goto W
Y:
	aq = 0
	goto s
V:
	be = *(*int32)(unsafe.Add(a, uint32(ao+128)))
	if be != 0 {
		ao = be
		goto U
	}
	goto Y
X:
	ar = 1
	goto A
n:
	w = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bJ < 1 {
		cI = w
		cJ = w
		cK = w
		cL = w
		cM = w
		cN = w
		a5 = w
		goto Z
	}
	D = l0 + 88
	x = 0
	y = x
	z = x
	l = x
	f = x
	g = x
	h = x
	n = x
	o = x
aa:
	U = i + 30
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1+y<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(ad)
	aD = ad & 255
	if 232 < uint32(aD) {
		goto ab
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(c5)
B:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+30)))
	switch dh + -79 {
	case 0:
		goto ac
	default:
		p = z
		q = l
		r = f
		s = g
		t = h
		u = n
		v = o
	case 12:
		goto ad
	}
b:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+y<<1+128))))
	a1 = a0 & 255
	if uint32(a1) < 233 {
		a4 = a1
		goto C
	}
	switch a0&255 + -253 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		a2 = a1
	}
ag:
	if a2 != 237 {
		a3 = a2
		goto ah
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+76)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+y))))
	a3 = ew
ah:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[9]))))
	if cF != 0 {
		cG = cF
		goto ai
	}
	a4 = a3
C:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[8]))))
	cG = ex
ai:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cG&255)+uint32(_consts[10]))))
	cH = ey + 1 + y
	if cH < bJ {
		y = cH
		z = p
		l = q
		f = r
		g = s
		h = t
		n = u
		o = v
		goto aa
	}
	cI = p
	cJ = q
	cK = r
	cL = s
	cM = t
	cN = u
	a5 = v
Z:
	*(*int32)(unsafe.Add(a, uint32(l2+84))) = cN
	*(*int32)(unsafe.Add(a, uint32(l2+80))) = cM
	*(*int32)(unsafe.Add(a, uint32(l2+76))) = cL
	*(*int32)(unsafe.Add(a, uint32(l2+72))) = cK
	*(*int32)(unsafe.Add(a, uint32(l2+68))) = cJ
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ez + a5
	cO = l2 + 64
	eA = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = eA + a5
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	*(*int32)(unsafe.Add(a, uint32(l2+88))) = cP - cI
	A = w
	B = ac
	goto o
R:
	bx = 0
	av = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if av == 20213584 {
		c = l4
		ac = bx
		goto n
	}
	by = 20213584
	aw = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if aw != 0 {
		goto aj
	}
	ax = av
ak:
	if ax != by {
		goto al
	}
	aA = 1
D:
	if aA != 0 {
		c = l4
		ac = bx
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l4
	aB = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[7]))
	c4 = m.G0
	aC = c4 - 16
	m.G0 = aC
	bE = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = i
	if ab == aB {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG
	if bG != 0 {
		goto t
	}
	Fn2144(m, ab)
	a = m.M
t:
	T = Fn3064(m, 16981250, i)
	a = m.M
	if T == 0 {
		goto u
	}
	Fn4107(m, l0, c3, T)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto u
	}
	Fn2144(m, T)
	a = m.M
u:
	m.G0 = aC + 16
	A = -1
	B = aB
	goto o
v:
	aA = az
	goto D
aj:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if bB < 1 {
		az = bA
		goto v
	}
	ay = aw + 16
	bC = bB
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c2 == by {
		goto an
	}
	bD = bC + -1
	if bD == 0 {
		az = bA
		goto v
	}
	ay = ay + 4
	bC = bD
	goto am
ao:
	az = 0
	goto v
al:
	bz = *(*int32)(unsafe.Add(a, uint32(ax+128)))
	if bz != 0 {
		ax = bz
		goto ak
	}
	goto ao
an:
	aA = 1
	goto D
a:
	A = -1
	B = ac
	goto o
ab:
	switch ad&255 + -253 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		aE = aD
	}
ar:
	if aE != 237 {
		aF = aE
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+76)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+y))))
	aF = df
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[9]))))
	if bN != 0 {
		bO = bN
		goto at
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[8]))))
	bO = dg
at:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bO)
	goto B
ap:
	da = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	bM = *(*int32)(unsafe.Add(a, uint32(da+68)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bM+y*db+1))))
	aE = dc
	goto ar
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	bK = 8
	bL = *(*int32)(unsafe.Add(a, uint32(c6+int32(uint32(ad)>>(uint(bK)%32))<<2+bK)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+17))))
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+16))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(c9)
	goto B
h:
	p = ae
	q = af
	r = ag
	s = ah
	t = ai
	u = aj
	v = o + 1
	goto b
ad:
	aP = 16
	dM = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+31)))
	d = *(*int32)(unsafe.Add(a, uint32(dM+dN<<1&508+aP)))
	dO = m.G0
	K = dO - aP
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aQ == 20213584 {
		goto i
	}
	if aQ == 20214160 {
		goto i
	}
	dP = Fn2627(m, aQ, 20213584)
	a = m.M
	if dP != 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dR = Fn2627(m, dQ, 20214160)
	a = m.M
	if dR != 0 {
		goto i
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	N = -1
d:
	m.G0 = K + 16
	if N == 0 {
		goto au
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if ci == 0 {
		p = z
		q = l
		r = f
		s = g
		t = h
		u = n
		v = o
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if dW == 0 {
		p = z
		q = l
		r = f
		s = g
		t = h
		u = n
		v = o
		goto b
	}
	goto a
ac:
	aG = 16
	di = *(*int32)(unsafe.Add(a, uint32(l1+aG)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+31)))
	e = *(*int32)(unsafe.Add(a, uint32(di+dj<<1&508+aG)))
	dk = m.G0
	E = dk - aG
	m.G0 = E
	aH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aH == 20213584 {
		goto j
	}
	if aH == 20214160 {
		goto j
	}
	dl = Fn2627(m, aH, 20213584)
	a = m.M
	if dl != 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dn = Fn2627(m, dm, 20214160)
	a = m.M
	if dn != 0 {
		goto j
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	G = -1
e:
	m.G0 = E + 16
	if G == 0 {
		goto av
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if bV == 0 {
		p = z
		q = l
		r = f
		s = g
		t = h
		u = n
		v = o
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	if ds != 0 {
		goto a
	}
	p = z
	q = l
	r = f
	s = g
	t = h
	u = n
	v = o
	goto b
av:
	bW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bW == 20213584 {
		goto aw
	}
	dt = Fn2627(m, bW, 20213584)
	a = m.M
	if dt == 0 {
		goto ax
	}
aw:
	du = Fn2470(m, c, e)
	a = m.M
	aK = du
E:
	if aK < 0 {
		goto a
	}
	b4 = 1
	aL = n + b4
	aM = z + b4
	dD = m.G0
	H = dD - 16
	m.G0 = H
	aN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aN == 20213584 {
		goto k
	}
	if aN == 20214160 {
		goto k
	}
	dE = Fn2627(m, aN, 20213584)
	a = m.M
	if dE != 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dG = Fn2627(m, dF, 20214160)
	a = m.M
	if dG != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	J = -1
f:
	m.G0 = H + 16
	if J == 0 {
		p = aM
		q = l
		r = f
		s = g
		t = h
		u = aL
		v = o
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb == 0 {
		ae = aM
		af = l
		ag = f
		ah = g
		ai = h
		aj = aL
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if dL != 0 {
		goto a
	}
	ae = aM
	af = l
	ag = f
	ah = g
	ai = h
	aj = aL
	goto h
j:
	do = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if do != 20225472 {
		goto ay
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bP != -1 {
		bU = bP
		goto F
	}
ay:
	bQ = Fn2165(m, e)
	a = m.M
	if bQ != -1 {
		bU = bQ
		goto F
	}
	F = Fn4125(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	if dp == bR {
		goto az
	}
	Fn4105(m, F)
	a = m.M
	G = -1
	goto e
F:
	dr = Fn2442(m, c, e, bU, E+12)
	a = m.M
	G = dr
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	dq = Fn4103(m, bR, 17037031, E)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		G = -1
		goto e
	}
	aI = -1
	bT = bS + aI
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		G = aI
		goto e
	}
	Fn2144(m, F)
	a = m.M
	G = aI
	goto e
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bX == 20214160 {
		goto aA
	}
	dv = Fn2627(m, bX, 20214160)
	a = m.M
	if dv == 0 {
		goto G
	}
aA:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if dw != 1 {
		goto G
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dx != 20214160 {
		goto w
	}
	dy = Fn4225(m, c)
	a = m.M
	if dy != 0 {
		goto w
	}
	dz = Fn4225(m, e)
	a = m.M
	if dz == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+3836)))
	b0 = bZ + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aJ = c + -8
	*(*int32)(unsafe.Add(a, uint32(b1))) = aJ
	b2 = c + -4
	dA = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 | dA&3
	b3 = bY + 3824
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dB + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0))) = aJ
w:
	dC = Fn2470(m, c, e)
	a = m.M
	aK = dC
	goto E
G:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aK = -1
	goto E
k:
	dH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dH != 20225472 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b5 != -1 {
		ca = b5
		goto H
	}
aB:
	b6 = Fn2165(m, e)
	a = m.M
	if b6 != -1 {
		ca = b6
		goto H
	}
	I = Fn4125(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if dI == b7 {
		goto aC
	}
	Fn4105(m, I)
	a = m.M
	J = -1
	goto f
H:
	dK = Fn2442(m, b, e, ca, H+12)
	a = m.M
	J = dK
	goto f
aC:
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	dJ = Fn4103(m, b7, 17037031, H)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		J = -1
		goto f
	}
	aO = -1
	b9 = b8 + aO
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		J = aO
		goto f
	}
	Fn2144(m, I)
	a = m.M
	J = aO
	goto f
au:
	if l5 == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	if aS == 20193232 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS+84)))
	if dX&536870912 != 0 {
		goto x
	}
	dY = Fn2627(m, aS, 20193232)
	a = m.M
	if dY != 0 {
		goto x
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	cj = -1
aD:
	if cj == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if ck == 0 {
		goto aE
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	if d0 != 0 {
		goto a
	}
aE:
	V = f + 1
	W = g
	X = h
J:
	cn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cn == 20213584 {
		goto aF
	}
	d5 = Fn2627(m, cn, 20213584)
	a = m.M
	if d5 == 0 {
		goto aG
	}
aF:
	d6 = Fn2470(m, b, d)
	a = m.M
	aV = d6
K:
	if aV < 0 {
		goto a
	}
	cv = 1
	aW = l + cv
	aX = z + cv
	ef = m.G0
	O = ef - 16
	m.G0 = O
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aY == 20213584 {
		goto l
	}
	if aY == 20214160 {
		goto l
	}
	eg = Fn2627(m, aY, 20213584)
	a = m.M
	if eg != 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ei = Fn2627(m, eh, 20214160)
	a = m.M
	if ei != 0 {
		goto l
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	Q = -1
g:
	m.G0 = O + 16
	if Q == 0 {
		p = aX
		q = aW
		r = V
		s = W
		t = X
		u = n
		v = o
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if cC == 0 {
		ae = aX
		af = aW
		ag = V
		ah = W
		ai = X
		aj = n
		goto h
	}
	en = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	if en != 0 {
		goto a
	}
	ae = aX
	af = aW
	ag = V
	ah = W
	ai = X
	aj = n
	goto h
i:
	dS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dS != 20225472 {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cc != -1 {
		ch = cc
		goto L
	}
aH:
	cd = Fn2165(m, d)
	a = m.M
	if cd != -1 {
		ch = cd
		goto L
	}
	L = Fn4125(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	if dT == ce {
		goto aI
	}
	Fn4105(m, L)
	a = m.M
	N = -1
	goto d
L:
	dV = Fn2442(m, b, d, ch, K+12)
	a = m.M
	N = dV
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	dU = Fn4103(m, ce, 17037031, K)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		N = -1
		goto d
	}
	aR = -1
	cg = cf + aR
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		N = aR
		goto d
	}
	Fn2144(m, L)
	a = m.M
	N = aR
	goto d
I:
	if l6 == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	if aT == 20193232 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if d1&536870912 != 0 {
		goto y
	}
	d2 = Fn2627(m, aT, 20193232)
	a = m.M
	if d2 != 0 {
		goto y
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	cl = -1
aJ:
	if cl == 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if cm == 0 {
		goto aK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	if d4 != 0 {
		goto a
	}
aK:
	V = f
	W = g + 1
	X = h
	goto J
x:
	dZ = Fn1831(m, l5, d)
	a = m.M
	cj = dZ
	goto aD
M:
	V = f
	W = g
	X = h + 1
	goto J
y:
	d3 = Fn1831(m, l6, d)
	a = m.M
	cl = d3
	goto aJ
aG:
	co = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if co == 20214160 {
		goto aL
	}
	d7 = Fn2627(m, co, 20214160)
	a = m.M
	if d7 == 0 {
		goto N
	}
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d8 != 1 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if d9 != 20214160 {
		goto z
	}
	ea = Fn4225(m, b)
	a = m.M
	if ea != 0 {
		goto z
	}
	eb = Fn4225(m, d)
	a = m.M
	if eb == 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+3836)))
	cr = cq + 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aU = b + -8
	*(*int32)(unsafe.Add(a, uint32(cs))) = aU
	ct = b + -4
	ec = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs | ec&3
	cu = cp + 3824
	ed = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ed + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cq
	*(*int32)(unsafe.Add(a, uint32(cr))) = aU
z:
	ee = Fn2470(m, b, d)
	a = m.M
	aV = ee
	goto K
N:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aV = -1
	goto K
l:
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ej != 20225472 {
		goto aM
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cw != -1 {
		cB = cw
		goto O
	}
aM:
	cx = Fn2165(m, d)
	a = m.M
	if cx != -1 {
		cB = cx
		goto O
	}
	P = Fn4125(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	if ek == cy {
		goto aN
	}
	Fn4105(m, P)
	a = m.M
	Q = -1
	goto g
O:
	em = Fn2442(m, c, d, cB, O+12)
	a = m.M
	Q = em
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = P
	el = Fn4103(m, cy, 17037031, O)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		Q = -1
		goto g
	}
	aZ = -1
	cA = cz + aZ
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		Q = aZ
		goto g
	}
	Fn2144(m, P)
	a = m.M
	Q = aZ
	goto g
ae:
	er = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	cE = *(*int32)(unsafe.Add(a, uint32(er+68)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cE+y*es+1))))
	a2 = et
	goto ag
af:
	eo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	cD = 8
	ep = *(*int32)(unsafe.Add(a, uint32(eo+int32(uint32(a0)>>(uint(cD)%32))<<2+cD)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+16))))
	a4 = eq
	goto C
}
func Fn1107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bt, u, E, aa, ab, bu, F, v, G, H, ac, ad, ae, I, af, bv int32
	var ag, J, K, bw, w, ah, ai, aj, x, y, bx, by, ak, l, al, am int32
	var an, ao, L, ap, bz, aq, bA, b, q, ar, z, A, bB, bC, as, n int32
	var at, au, av, aw, N, ax, bD, ay, bE, i, az, O, bF, g, aA, bG int32
	var bH, aB, bI, bJ, aC, bK, bL, aD, bM, bN, aE, j, aF, bO, bP, aG int32
	var bQ, aH, P, bR, bS, Q, aI, B, h, aJ, aK, aL, aM, R, aN, bT int32
	var aO, bU, e, aP, aQ, aR, aS, S, bV, C, k, bW, aT, aU, bX, r int32
	var T, aV, aW, aX, bY, aY, U, aZ, bZ, b0, a0, a1, b1, a2, b2, a3 int32
	var D, o, a4, V, a5, a6, b3, a7, a8, a9, ba, bb, d, bc, bd, be int32
	var b4, b5, bf, b6, bg, W, b7, b8, X, bh, bi, bj, b9, Y, bk, bl int32
	var s, ca, Z, bm, bn, t, cb, cc, cd, ce, cf, cg, ch, p, bo, c int32
	var bp, bq, br, bs, f int32
	bt = m.G0
	u = bt - 16
	m.G0 = u
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if E != 0 {
		goto w
	}
	aa = 20198636
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < ab {
		f = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = ab + 1
	f = aa
b:
	m.G0 = u + 16
	return f
w:
	bu = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if F == v {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto x
	}
	H = F
y:
	if H != v {
		goto z
	}
	K = 1
k:
	if K != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	f = w
	goto b
j:
	ai = 0
	aj = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	if y == aj {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = by + -1
	Fn2197(m, y)
	a = m.M
	l = y
B:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	L = l + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = L
	ap = l + -4
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | bz&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(l+8))) = ai
	aq = al + 3824
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	b = l
C:
	if b == 0 {
		f = bu
		goto b
	}
	q = 0
	ar = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	if A == ar {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))) = bC + -1
	Fn2197(m, A)
	a = m.M
	n = A
E:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	N = n + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	ax = n + -4
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bD&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = q
	*(*int32)(unsafe.Add(a, uint32(n+8))) = q
	ay = at + 3824
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = N
	i = n
F:
	if i == 0 {
		goto G
	}
	if E < 1 {
		goto H
	}
	az = E
	O = 0
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	g = *(*int32)(unsafe.Add(a, uint32(bF+O)))
	if g == 20198636 {
		goto J
	}
	aA = 16
	bG = *(*int32)(unsafe.Add(a, uint32(g+aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	if bG != bH {
		j = b
		goto f
	}
	aB = 20
	bI = *(*int32)(unsafe.Add(a, uint32(g+aB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	if bI != bJ {
		j = b
		goto f
	}
	aC = 28
	bK = *(*int32)(unsafe.Add(a, uint32(g+aC)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	if bK != bL {
		j = b
		goto f
	}
	aD = 24
	bM = *(*int32)(unsafe.Add(a, uint32(g+aD)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if bM == bN {
		goto K
	}
	aE = b
L:
	j = aE
f:
	aF = 0
	if g == aF {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+84)))
	if bP&33554432 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aH = j + 8
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bQ <= P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = P + 1
	bR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(bR+P<<2))) = g
	Q = 0
m:
	if Q < 0 {
		c = aF
		goto a
	}
J:
	aI = az + -1
	if aI != 0 {
		az = aI
		O = O + 4
		goto I
	}
H:
	B = 0
	h = Fn2624(m, 20213584, B)
	a = m.M
	if h == B {
		e = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h+20))) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = h + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = R
	aN = h + -4
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bT&3
	aO = aJ + 3824
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bU + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = R
	e = h
O:
	if e == 0 {
		c = B
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aP < 1 {
		goto n
	}
	aS = aP
	S = 0
P:
	bV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	C = *(*int32)(unsafe.Add(a, uint32(bV+S)))
	k = m.G0
	if C != 20198636 {
		goto Q
	}
	m.G0 = k
	o = 0
c:
	if o <= -1 {
		goto R
	}
	a4 = aS + -1
	if a4 == 0 {
		goto n
	}
	aS = a4
	S = S + 4
	goto P
g:
	K = J
	goto k
x:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ae < 1 {
		J = ad
		goto g
	}
	I = G + 16
	af = ae
S:
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if bv == v {
		goto T
	}
	ag = af + -1
	if ag == 0 {
		J = ad
		goto g
	}
	I = I + 4
	af = ag
	goto S
U:
	J = base.B2i32(v == 20217688)
	goto g
z:
	ac = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if ac != 0 {
		H = ac
		goto y
	}
	goto U
T:
	K = 1
	goto k
V:
	b = aj
	goto C
A:
	ak = Fn4220(m, 20187664)
	a = m.M
	if ak == 0 {
		goto V
	}
	l = ak
	goto B
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	if bq != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		f = c
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		f = c
		goto b
	}
	Fn2144(m, i)
	a = m.M
	f = c
	goto b
n:
	b3 = Fn1109(m, l0, 2, e, 0, u+8)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if b3 < 0 {
		goto W
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a9 != 0 {
		d = a9
		goto q
	}
	ba = 20198636
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < bb {
		d = ba
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bb + 1
	d = ba
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bc == 0 {
		c = d
		goto a
	}
	if 1 <= bc {
		goto X
	}
	c = 0
	goto a
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		f = q
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if aR != 0 {
		f = q
		goto b
	}
	Fn2144(m, b)
	a = m.M
	f = q
	goto b
Y:
	i = ar
	goto F
D:
	as = Fn4220(m, 20187664)
	a = m.M
	if as == 0 {
		goto Y
	}
	n = as
	goto E
K:
	aE = i
	goto L
l:
	Fn4147(m, 16960581, 569)
	a = m.M
	Q = -1
	goto m
N:
	bS = Fn1566(m, j, g)
	a = m.M
	Q = bS
	goto m
R:
	V = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		c = V
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		c = V
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = V
	goto a
Q:
	bW = 0
	aT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	if aT == aU {
		goto r
	}
	bX = Fn2627(m, aT, aU)
	a = m.M
	if bX != 0 {
		goto r
	}
	r = Fn1667(m, C)
	a = m.M
	if r != 0 {
		goto Z
	}
	m.G0 = k
	o = -1
	goto c
d:
	m.G0 = k
	o = D
	goto c
r:
	aX = C + 40
	bY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if aY < 1 {
		D = bW
		goto d
	}
	U = 16
	aZ = aY
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+U)))
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+788)))
	if uint32(a1) <= uint32(k) {
		goto h
	}
	if uint32(k) < uint32(a1+-16384) {
		goto h
	}
	b1 = Fn3723(m, a0, 16846508)
	a = m.M
	if b1 == 0 {
		goto h
	}
	m.G0 = k
	o = -1
	goto c
Z:
	T = Fn2469(m, e, r)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		D = T
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		D = T
		goto d
	}
	Fn2144(m, r)
	a = m.M
	m.G0 = k
	o = T
	goto c
ab:
	m.G0 = k
	o = 0
	goto c
h:
	a2 = -1
	b2 = Fn1108(m, b0, e)
	a = m.M
	if b2 <= a2 {
		D = a2
		goto d
	}
	a3 = aZ + -1
	if a3 != 0 {
		U = U + 4
		aZ = a3
		goto aa
	}
	goto ab
W:
	c = 0
	goto a
X:
	if d != 20198636 {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, _consts[3])) = be
	if be != 0 {
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b9 < 2 {
		goto ad
	}
	Y = 0
	bk = Fn3052(m, 17063712)
	a = m.M
	if bk == Y {
		t = Y
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 1
ae:
	s = Fn2574(m, bk, b)
	a = m.M
	if s == 0 {
		t = Y
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn864(m, ca, s)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		t = Z
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		t = Z
		goto e
	}
	Fn2144(m, s)
	a = m.M
	t = Z
e:
	c = t
	goto a
ac:
	if d == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+84)))
	if b5&33554432 == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bg = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	if b6 <= W {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = W + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b7+W<<2))) = d
	X = 0
t:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	bj = 0
	if X < bj {
		c = bj
		goto a
	}
	goto i
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	X = -1
	goto t
ag:
	b8 = Fn1566(m, b, d)
	a = m.M
	X = b8
	goto t
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&2 != 0 {
		goto ah
	}
	Fn4147(m, 16960581, 415)
	a = m.M
	p = 0
v:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
	c = p
	goto a
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(0 < uint32(cd)) {
		ce = 0
		cf = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4111(m, cf, 20275600)
		a = m.M
		p = ce
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+0)))
	p = ch
	goto v
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aG, d, N, aH, aI, j, p, O, aJ, aK, aL, f, aM, aN, aO int32
	var aP, aQ, aR, aS, q, P, Q, b, B, r, C, D, R, S, T, E int32
	var U, aT, V, F, G, aU, c, H, W, I, aV, X, s, k, Y, Z int32
	var aa, t, u, ab, ac, aW, e, ad, ae, v, af, ag, w, ah, ai, x int32
	var aj, aX, ak, y, al, am, aY, an, ao, ap, aZ, aq, a0, J, l, ar int32
	var as, at, a1, a2, a3, n, i, z, au, av, aw, ax, o, g, K, ay int32
	var az, a4, aA, aB, aC, aD, aE, L, aF, h int32
	_ = aR
	A = 0
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	N = Fn565(m, l1)
	a = m.M
	if A <= N {
		goto t
	}
	h = -1
b:
	m.G0 = d + 16
	return h
t:
	if N == 0 {
		h = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	aH = 0
	aI = m.G0
	j = aI - 16
	m.G0 = j
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == aH {
		goto u
	}
	f = Fn2166(m, l0, 16909167)
	a = m.M
	if f != 0 {
		goto v
	}
	b = 0
c:
	m.G0 = j + 16
	if b == 0 {
		h = -1
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	if B == r {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto w
	}
	D = B
x:
	if D != r {
		goto y
	}
	G = 1
k:
	if G != 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aU, 16873582)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		h = -1
		goto b
	}
	L = -1
	aF = aE + L
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		h = L
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = L
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if O == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if aJ != 0 {
		b = 0
		goto c
	}
z:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, p, aL, 16920368)
	a = m.M
	b = aK
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aM = Fn2184(m, f)
	a = m.M
	if aM != 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = Fn4108(m, p, aQ, 16927714, j)
	a = m.M
	q = aP
B:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		b = q
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		b = q
		goto c
	}
	Fn2144(m, f)
	a = m.M
	b = q
	goto c
A:
	aS = Fn868(m, p, f, 17037674, d)
	a = m.M
	q = aS
	goto B
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto D
	}
	W = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	I = W
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aV != 20429180 {
		goto E
	}
	X = b + 20
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	k = 0
	if s == k {
		e = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		e = k
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		e = k
		goto a
	}
	Fn2144(m, s)
	a = m.M
	e = k
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if e != 0 {
		goto e
	}
C:
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if v == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
m:
	ag = b + 24
	w = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = v
	if w == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if x == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
n:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(aX)
	ak = b + 28
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = x
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	aY = Fn2158(m, l0, 20280248, d+12)
	a = m.M
	if aY < 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an == 0 {
		goto f
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aZ&32 != 0 {
		J = ao
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aq == 0 {
		J = ao
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	J = base.B2i32(a0 != 0)
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		goto G
	}
	if l != 0 {
		goto H
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if at == ar {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if a1 != 0 {
		o = ar
		goto d
	}
I:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, as, a3, 16920368)
	a = m.M
	g = a2
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	if az != 0 {
		goto q
	}
	Fn2144(m, K)
	a = m.M
q:
	if g == 0 {
		goto e
	}
	a4 = Fn2171(m, b, 20280248, g)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	if a4 < 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	h = 0
	goto b
i:
	G = F
	goto k
w:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if T < 1 {
		F = S
		goto i
	}
	E = C + 16
	U = T
J:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == r {
		goto K
	}
	V = U + -1
	if V == 0 {
		F = S
		goto i
	}
	E = E + 4
	U = V
	goto J
L:
	F = base.B2i32(r == 20217688)
	goto i
y:
	R = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if R != 0 {
		D = R
		goto x
	}
	goto L
K:
	G = 1
	goto k
E:
	if c != 20198636 {
		goto M
	}
	aa = b + 20
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	if t != 0 {
		goto N
	}
	e = 0
	goto a
M:
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aW, 16919396)
	a = m.M
	e = 1
	goto a
N:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = u
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		e = u
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		e = u
		goto a
	}
	Fn2144(m, t)
	a = m.M
	e = u
	goto a
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
	goto f
d:
	g = o
	goto p
H:
	n = 0
	i = Fn1558(m, n)
	a = m.M
	if i == n {
		o = n
		goto d
	}
	z = Fn1575(m, i, l)
	a = m.M
	if z != 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		o = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		o = n
		goto d
	}
	Fn2144(m, i)
	a = m.M
	g = 0
	goto p
O:
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto s
	}
	Fn2144(m, z)
	a = m.M
s:
	o = i
	goto d
}
func Fn1218(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, aX, b, aa, aY, c, l, ab, aZ, s, ac, a0, a1, a2, a3, a4 int32
	var G, a5, a6, ad, a7, ae, a8, a9, H, I, d, f, ba, bb, t, u int32
	var bc, bd, af, ag, J, o, ah, ai, aj, ak, al, K, am, be, an, bf int32
	var p, ao, i, e, v, j, ap, bg, bh, bi, w, aq, x, ar, as, bj int32
	var at, au, L, bk, av, aw, bl, ax, bm, bn, N, q, ay, bo, bp, O int32
	var az, aA, bq, y, aB, aC, aD, aE, P, Q, br, r, R, S, T, aF int32
	var aG, z, aH, U, bs, aI, aJ, bt, bu, aK, V, aL, aM, aN, W, X int32
	var A, B, C, aO, aP, h, g, aQ, bv, D, aR, aS, bw, E, aT, aU int32
	var k, aV, aW, n, Y, Z int32
	_, _ = a3, a7
	F = 0
	aX = m.G0
	b = aX - 16
	m.G0 = b
	aa = 16885997
	aY = m.G0
	c = aY - 112
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(ab) <= uint32(c) {
		G = F
		goto j
	}
	if uint32(c) < uint32(ab+-16384) {
		G = F
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(c) < uint32(aZ) {
		goto s
	}
	s = l + 44
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	a1 = base.I32_div_s(a0-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[16]))
	a3 = Fn4108(m, l, a2, 16857192, c+16)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + -1
t:
	G = base.B2i32(ac == 0)
j:
	m.G0 = c + 112
	if G != 0 {
		Y = b
		Z = F
		goto k
	}
	ae = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&2 == ae {
		I = l0
		d = ae
		goto u
	}
	H = Fn570(m, l0)
	a = m.M
	if H == 0 {
		n = b
		goto b
	}
	I = H
	d = H
u:
	f = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if f != 0 {
		goto v
	}
	p = 20309452
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if p == 0 {
		k = b
		goto c
	}
	if f < 1 {
		D = b
		goto l
	}
	ao = 0
	i = f
	e = ao
	v = ao
w:
	j = *(*int32)(unsafe.Add(a, uint32(I+16+v<<2)))
	ap = j + 4
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+84)))
	if bh < 0 {
		h = i
		g = e
		goto a
	}
	bi = m.G0
	w = bi - 16
	m.G0 = w
	aq = Fn2158(m, j, 20281972, w+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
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
	m.G0 = w + 16
	if aq < 0 {
		goto d
	}
	if aq == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = bj + 16
	if e < 1 {
		goto m
	}
	au = e
	L = at
y:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk != j {
		goto z
	}
	h = i
	g = 0 + e
a:
	aQ = v + 1
	if aQ != f {
		i = h
		e = g
		v = aQ
		goto w
	}
	if h <= g {
		D = b
		goto l
	}
	bv = Fn2591(m, b+12, g)
	a = m.M
	if bv < 0 {
		goto d
	}
	D = b
l:
	if d == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Y = D
	Z = bw
k:
	m.G0 = Y + 16
	return Z
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	a6 = base.I32_div_s(a5-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = c + 32
	a7 = Fn12657(m, ad, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = n
	Z = 0
	goto k
v:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		p = 0
		goto e
	}
	if 20 < uint32(f) {
		goto A
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	t = bb + f<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	if u == ba {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = bd + -1
	Fn2197(m, u)
	a = m.M
	J = u
B:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	o = J
C:
	ah = f << 2
	if ah == 0 {
		goto D
	}
	base.MemoryFill(m, o+16, int32(0), ah)
D:
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = o + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	am = o + -4
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | be&3
	an = ai + 3824
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	p = o
	goto e
o:
	p = 0
	goto e
E:
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		o = ag
		goto C
	}
	goto o
n:
	af = Fn4222(m, 20216096, f)
	a = m.M
	if af != 0 {
		J = af
		goto B
	}
	goto o
A:
	if 536870907 < uint32(f) {
		goto E
	}
	goto n
c:
	if d == 0 {
		n = k
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		n = k
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		n = k
		goto b
	}
	Fn2144(m, d)
	a = m.M
	n = k
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		k = b
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		k = b
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		k = b
		goto c
	}
	Fn2144(m, E)
	a = m.M
	k = b
	goto c
x:
	bl = Fn2158(m, j, 20280408, b+8)
	a = m.M
	if bl < 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax != 0 {
		q = ax
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&6 == 0 {
		h = i
		g = e
		goto a
	}
	N = Fn1218(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if N == 0 {
		goto d
	}
	q = N
F:
	ay = 4
	bo = *(*int32)(unsafe.Add(a, uint32(q+ay)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+87))))
	if bp&ay == 0 {
		A = i
		B = e
		C = q
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	az = e + (v ^ -1) + O
	if az < 1 {
		P = i
		Q = q
		goto q
	}
	aA = az + i
	bq = Fn2591(m, b+12, aA)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < bq {
		P = aA
		Q = y
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto r
	}
	Fn2144(m, y)
	a = m.M
r:
	if d == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	n = b
	goto b
m:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(at+e<<2))) = j
	h = i
	g = 1 + e
	goto a
z:
	av = au + -1
	if av != 0 {
		au = av
		L = L + 4
		goto y
	}
	goto m
p:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		h = A
		g = B
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		h = A
		g = B
		goto a
	}
	Fn2144(m, C)
	a = m.M
	h = A
	g = B
	goto a
q:
	if O < 1 {
		W = e
		X = Q
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = e
	R = 0
	S = Q
	T = br
I:
	aF = 16
	aG = T + aF
	z = *(*int32)(unsafe.Add(a, uint32(S+R<<2+aF)))
	if r < 1 {
		goto i
	}
	aH = r
	U = aG
J:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs != z {
		goto K
	}
	aK = 0
	V = S
	aL = T
L:
	aM = aK + r
	aN = R + 1
	if aN != O {
		r = aM
		R = aN
		S = V
		T = aL
		goto I
	}
	W = aM
	X = V
H:
	if X == 0 {
		h = P
		g = W
		goto a
	}
	A = P
	B = W
	C = X
	goto p
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
M:
	*(*int32)(unsafe.Add(a, uint32(aG+r<<2))) = z
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = 1
	V = bu
	aL = bt
	goto L
K:
	aI = aH + -1
	if aI != 0 {
		aH = aI
		U = U + 4
		goto J
	}
	goto i
	goto i
}
func Fn1244(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2185(m, a9)
	a = m.M
	if b == 0 {
		return 0
	}
	H = 16964689
	I = Fn12685(m, H)
	a = m.M
	if -1 < I {
		goto E
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bb, 16900328)
	a = m.M
	d = ba
F:
	if d == 0 {
		goto b
	}
	K = Fn577(m, b, d)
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
	Fn2144(m, d)
	a = m.M
f:
	Q = 16965603
	R = Fn12685(m, Q)
	a = m.M
	if -1 < R {
		goto J
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bj, 16900328)
	a = m.M
	e = bi
K:
	if e == 0 {
		goto b
	}
	T = Fn577(m, b, e)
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
	Fn2144(m, e)
	a = m.M
i:
	Y = 16965015
	Z = Fn12685(m, Y)
	a = m.M
	if -1 < Z {
		goto O
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, br, 16900328)
	a = m.M
	f = bq
P:
	if f == 0 {
		goto b
	}
	ab = Fn577(m, b, f)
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
	Fn2144(m, f)
	a = m.M
l:
	ag = 16966864
	ah = Fn12685(m, ag)
	a = m.M
	if -1 < ah {
		goto T
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bz, 16900328)
	a = m.M
	g = by
U:
	if g == 0 {
		goto b
	}
	aj = Fn577(m, b, g)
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
	Fn2144(m, g)
	a = m.M
o:
	ao = 16964750
	ap = Fn12685(m, ao)
	a = m.M
	if -1 < ap {
		goto Y
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bH, 16900328)
	a = m.M
	h = bG
Z:
	if h == 0 {
		goto b
	}
	ar = Fn577(m, b, h)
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
	Fn2144(m, h)
	a = m.M
r:
	aw = 16964984
	ax = Fn12685(m, aw)
	a = m.M
	if -1 < ax {
		goto ad
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bP, 16900328)
	a = m.M
	i = bO
ae:
	if i == 0 {
		goto b
	}
	az = Fn577(m, b, i)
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
	Fn2144(m, i)
	a = m.M
u:
	aE = 16965084
	aF = Fn12685(m, aE)
	a = m.M
	if -1 < aF {
		goto ai
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bX, 16900328)
	a = m.M
	j = bW
aj:
	if j == 0 {
		goto b
	}
	aH = Fn577(m, b, j)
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
	Fn2144(m, j)
	a = m.M
x:
	aM = 16963603
	aN = Fn12685(m, aM)
	a = m.M
	if -1 < aN {
		goto an
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b5, 16900328)
	a = m.M
	k = b4
ao:
	if k == 0 {
		goto b
	}
	aP = Fn577(m, b, k)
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
	Fn2144(m, k)
	a = m.M
A:
	aU = 16966681
	aV = Fn12685(m, aU)
	a = m.M
	if -1 < aV {
		goto as
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cd, 16900328)
	a = m.M
	l = cc
at:
	if l == 0 {
		goto b
	}
	aX = Fn577(m, b, l)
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
	Fn2144(m, a8)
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
	Fn2144(m, b)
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
	bc = Fn3050(m, H, I, 1, J, J)
	a = m.M
	d = bc
	goto F
d:
	Fn4147(m, 16960581, 569)
	a = m.M
	p = -1
	goto e
I:
	bh = Fn1566(m, b, d)
	a = m.M
	p = bh
	goto e
J:
	S = 0
	bk = Fn3050(m, Q, R, 1, S, S)
	a = m.M
	e = bk
	goto K
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto h
N:
	bp = Fn1566(m, b, e)
	a = m.M
	r = bp
	goto h
O:
	aa = 0
	bs = Fn3050(m, Y, Z, 1, aa, aa)
	a = m.M
	f = bs
	goto P
j:
	Fn4147(m, 16960581, 569)
	a = m.M
	t = -1
	goto k
S:
	bx = Fn1566(m, b, f)
	a = m.M
	t = bx
	goto k
T:
	ai = 0
	bA = Fn3050(m, ag, ah, 1, ai, ai)
	a = m.M
	g = bA
	goto U
m:
	Fn4147(m, 16960581, 569)
	a = m.M
	v = -1
	goto n
X:
	bF = Fn1566(m, b, g)
	a = m.M
	v = bF
	goto n
Y:
	aq = 0
	bI = Fn3050(m, ao, ap, 1, aq, aq)
	a = m.M
	h = bI
	goto Z
p:
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto q
ac:
	bN = Fn1566(m, b, h)
	a = m.M
	x = bN
	goto q
ad:
	ay = 0
	bQ = Fn3050(m, aw, ax, 1, ay, ay)
	a = m.M
	i = bQ
	goto ae
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	z = -1
	goto t
ah:
	bV = Fn1566(m, b, i)
	a = m.M
	z = bV
	goto t
ai:
	aG = 0
	bY = Fn3050(m, aE, aF, 1, aG, aG)
	a = m.M
	j = bY
	goto aj
v:
	Fn4147(m, 16960581, 569)
	a = m.M
	B = -1
	goto w
am:
	b3 = Fn1566(m, b, j)
	a = m.M
	B = b3
	goto w
an:
	aO = 0
	b6 = Fn3050(m, aM, aN, 1, aO, aO)
	a = m.M
	k = b6
	goto ao
y:
	Fn4147(m, 16960581, 569)
	a = m.M
	D = -1
	goto z
ar:
	cb = Fn1566(m, b, k)
	a = m.M
	D = cb
	goto z
as:
	aW = 0
	ce = Fn3050(m, aU, aV, 1, aW, aW)
	a = m.M
	l = ce
	goto at
B:
	Fn4147(m, 16960581, 569)
	a = m.M
	F = -1
	goto C
aw:
	cj = Fn1566(m, b, l)
	a = m.M
	F = cj
	goto C
}
func Fn1701(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var p, g, X, j, a4, Y, a5, q, r, a6, a7, k, a8, Z, s, D int32
	var aa, ab, E, t, F, l, b, ac, a9, ad, ba, bb, bc, bd, u, v int32
	var be, bf, ae, n, bg, af, G, h, ag, ah, c, w, d, ai, bh, bi int32
	var bj, bk, bl, x, y, bm, bn, aj, o, bo, ak, H, e, al, am, an int32
	var ao, ap, aq, ar, i, as, bp, bq, br, bs, I, J, at, au, av, K int32
	var aw, bt, ax, ay, az, aA, L, aB, N, z, aC, aD, aE, aF, aG, A int32
	var aH, aI, aJ, B, aK, O, aL, aM, C, P, bu, aN, aO, bv, aP int32
	var aQ, aR, Q, aS, R, f, aT, aU, S, aV, aW, aX, T, U, aY, bw int64
	var aZ, bx, a0, a1, V, a2, by, a3, W int64
	_, _, _, _, _ = a8, bc, bg, bk, bo
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = p & 3
	if g == 1 {
		return 20252432
	}
	if l1 < 64424509411 {
		goto j
	}
	if g == 2 {
		goto k
	}
	X = 9392
l:
	return 20243040 + X
j:
	aQ = 30
	aR = base.I64_div_s(l1, aQ)
	Q = l1 - aR*aQ
	j = base.I32_wrap_i64(aR)
	if 15 < uint32(p) {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = a4 * (1 - g)
	aS = base.I64_extend_i32_s(Y)
	if j != 0 {
		goto n
	}
	R = Q & 4294967295
o:
	if Y < 0 {
		goto p
	}
	f = int64(uint64(aS) >> (uint(R) % 64))
q:
	if 1029 < uint64(f+5) {
		goto r
	}
	l = base.I32_wrap_i64(f)<<4 + 20252432
a:
	return l
k:
	X = 9376
	goto l
m:
	b = int32(uint32(p) >> 3)
	ac = base.I32_wrap_i64(Q)
	if Q != 0 {
		c = j
		w = ac
		goto b
	}
	if g != 2 {
		c = j
		w = ac
		goto b
	}
	if j != 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a9 != 20189268 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		aP = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
	return l0
n:
	R = 30
	goto o
p:
	f = aS >> (uint(R) % 64)
	goto q
r:
	if uint64(f+-1073741824) < 18446744071562067969 {
		goto u
	}
	a5 = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	if r == a5 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))) = a7 + -1
	Fn2197(m, r)
	a = m.M
	s = r
w:
	D = base.I32_wrap_i64(f)
	aa = D >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = D ^ aa - aa
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(s+ab))) = int32(uint32(D)>>30)&2 | ab
	l = s
	goto a
u:
	aT = f >> 63
	aU = f ^ aT - aT
	if uint64(aU) < 1152921504606846976 {
		goto x
	}
	E = 3
y:
	t = Fn1646(m, E)
	a = m.M
	if t != 0 {
		goto z
	}
	l = 0
	goto a
v:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		a8 = Fn4137(m)
		a = m.M
		l = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = Z + 1
A:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	s = k
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = E<<3 | base.I32_wrap_i64(int64(uint64(f)>>62))&2
	F = t + 12
	S = aU
B:
	*(*int32)(unsafe.Add(a, uint32(F))) = base.I32_wrap_i64(S) & 1073741823
	aV = int64(uint64(S) >> 30)
	if aV != 0 {
		F = F + 4
		S = aV
		goto B
	}
	l = t
	goto a
x:
	E = 2
	goto y
c:
	return aP
b:
	d = b - c
	if 0 < d {
		goto C
	}
	if g == 2 {
		goto D
	}
	ai = 0
E:
	bh = Fn1648(m, ai)
	a = m.M
	return bh
s:
	c = j + -1
	w = 30
	goto b
t:
	if b < 536870909 {
		goto F
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bb, 16870112)
	a = m.M
	h = ba
d:
	if h == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p & -6
	ag = b << 2
	if ag == 0 {
		goto G
	}
	ah = 12
	base.MemoryCopy(m, h+ah, l0+ah, ag)
G:
	return h
F:
	bc = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	bd = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if v == bd {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = bf + -1
	Fn2197(m, v)
	a = m.M
	G = v
H:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b<<3 | base.B2i32(b == 0)
	h = G
	goto d
e:
	if 1 < uint32(b) {
		goto I
	}
	ae = 1
J:
	n = Fn2372(m, ae<<2+12)
	a = m.M
	if n == 0 {
		bg = Fn4137(m)
		a = m.M
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = af + 1
K:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	G = n
	goto H
I:
	ae = b
	goto J
C:
	if d < 536870909 {
		goto L
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bj, 16870112)
	a = m.M
	e = bi
f:
	if e != 0 {
		goto M
	}
	return 0
D:
	ai = -1
	goto E
M:
	al = l0 + 12
	am = 2
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(al+c<<(uint(am)%32)))))
	an = 30 - w
	if g != am {
		aX = aW
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d<<3 | 2
	if 1 <= c {
		goto O
	}
	aA = 0
P:
	aX = base.I64_extend_i32_u(aA+int32(base.Ui32(int32(1073741823))>>(uint(an)%32))) + aW
N:
	T = int64(uint64(aX) >> (uint(base.I64_extend_i32_u(w)) % 64))
	L = c + 1
	if b <= L {
		W = T
		goto g
	}
	U = base.I64_extend_i32_u(an)
	if b+-2 == c {
		a2 = T
		aH = 0
		aI = L
		goto Q
	}
	aB = b + (c ^ -1)
	N = 0
	z = N
	aY = T
	aC = N
R:
	aD = e + z
	aE = l0 + c<<2 + z
	aF = 16
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(aE+aF))))
	aZ = bw<<(uint(U)%64) + aY
	aG = 1073741823
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = base.I32_wrap_i64(aZ) & aG
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(aE+20))))
	a0 = 30
	a1 = bx<<(uint(U)%64) + int64(uint64(aZ)>>(uint(a0)%64))
	*(*int32)(unsafe.Add(a, uint32(aD+aF))) = base.I32_wrap_i64(a1) & aG
	V = int64(uint64(a1) >> (uint(a0) % 64))
	A = aC + -2
	if N-aB&-2 != A {
		z = z + 8
		aY = V
		aC = A
		goto R
	}
	if aB&1 == 0 {
		W = V
		goto g
	}
	a2 = V
	aH = 0 - A
	aI = L - A
Q:
	aJ = 2
	by = int64(*(*uint32)(unsafe.Add(a, uint32(al+aI<<(uint(aJ)%32)))))
	a3 = by<<(uint(U)%64) + a2
	*(*int32)(unsafe.Add(a, uint32(e+12+aH<<(uint(aJ)%32)))) = base.I32_wrap_i64(a3) & 1073741823
	W = int64(uint64(a3) >> 30)
g:
	B = e + 8
	*(*uint32)(unsafe.Add(a, uint32(B+d<<2))) = uint32(W)
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	O = int32(uint32(aK) >> 3)
	if O == 0 {
		goto h
	}
	aL = 3
	aM = O << 2
	C = 0
	P = O<<(uint(aL)%32) | aK&aL
S:
	bu = *(*int32)(unsafe.Add(a, uint32(B+aM+C)))
	if bu != 0 {
		goto T
	}
	aN = C + -4
	if aM+aN != 0 {
		C = aN
		P = P + -8
		goto S
	}
	aO = 1
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
h:
	bv = Fn1662(m, e)
	a = m.M
	aP = bv
	goto c
L:
	bk = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto i
	}
	bl = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	if y == bl {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))) = bn + -1
	Fn2197(m, y)
	a = m.M
	H = y
V:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = d<<3 | base.B2i32(d == 0)
	e = H
	goto f
i:
	if 1 < uint32(d) {
		goto W
	}
	aj = 1
X:
	o = Fn2372(m, aj<<2+12)
	a = m.M
	if o == 0 {
		bo = Fn4137(m)
		a = m.M
		e = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ak + 1
Y:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	H = o
	goto V
W:
	aj = d
	goto X
O:
	ao = c & 3
	ap = 0
	if uint32(c) < 4 {
		at = ap
		au = ap
		goto Z
	}
	aq = 0
	ar = aq
	i = l0 + 24
	as = aq
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	br = *(*int32)(unsafe.Add(a, uint32(i+-8)))
	bs = *(*int32)(unsafe.Add(a, uint32(i+-12)))
	I = bp | (bq | (br | (bs | ar)))
	J = as + 4
	if c&2147483644 != J {
		ar = I
		i = i + 16
		as = J
		goto aa
	}
	if ao == 0 {
		az = I
		goto ab
	}
	at = I
	au = J
Z:
	av = at
	K = au<<2 + l0 + 12
	aw = ao
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = bt | av
	ay = aw + -1
	if ay != 0 {
		av = ax
		K = K + 4
		aw = ay
		goto ac
	}
	az = ax
ab:
	aA = base.B2i32(az != 0)
	goto P
T:
	if C == 0 {
		goto h
	}
	aO = P
	goto U
}
func Fn1927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, o, p, aK, aL, J, g, K, L, N, O, v, P, aM, Q, aN int32
	var b, aO, R, S, aP, aQ, aR, aS, aT, aU, T, U, f, j, w, q int32
	var k, aV, x, V, aW, y, z, aX, W, r, A, B, X, aY, aZ, C int32
	var D, a0, Y, s, t, Z, aa, a1, ab, a2, h, d, ac, ad, u, c int32
	var ae, l, n, E, af, ag, ah, ai, aj, ak, al, F, am, i, an, ao int32
	var ap, aq, ar, as, at, au, G, av, aw, ax, ay, az, aA, aB, aC, H int32
	var aD, e, aE, a3, a4, aF, a5, aG, I, aH, aI, a6 int32
	aJ = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	if p == aJ {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))) = aL + -1
	Fn2197(m, p)
	a = m.M
	g = p
k:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(8))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	v = g + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	P = g + -4
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | aM&3
	Q = K + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	b = g
l:
	if b == 0 {
		return 0
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aO != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, aQ, 16781538)
	a = m.M
	return aP
n:
	b = 0
	goto l
j:
	J = Fn4222(m, 20216096, 2)
	a = m.M
	if J != 0 {
		g = J
		goto k
	}
	goto n
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aR == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+4))))
	aU = Fn1830(m, l0, aT, 1)
	a = m.M
	if -1 < aU {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T <= 1073741823 {
		goto o
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(f+16)))
	w = -1
	q = j + w
	if q < w {
		goto p
	}
	k = w
q:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	x = int32(1) << (uint(aV) % 32)
	V = int32(int64(f)+int64(x)) + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if aW == 0 {
		goto r
	}
	if q < 0 {
		r = k
		goto b
	}
	y = j
	z = int32(int64(x)+int64(j<<3)) + f + 16
s:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if aX != 0 {
		goto t
	}
	W = y + -1
	if W < 1 {
		r = k
		goto b
	}
	y = W
	z = z + -8
	goto s
o:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
p:
	k = q
	goto q
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = u + 20
	ae = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	n = int32(int64(ae<<(uint(l)%32)) ^ int64(ae))
	if 7 < uint32(l) {
		goto u
	}
	E = h & n
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+E))))
	if d == af {
		aE = E
		goto v
	}
	ag = h
	ah = E
	ai = af
w:
	aj = -1
	if ai == aj {
		e = aj
		goto a
	}
	ak = 5
	al = int32(uint32(ag) >> (uint(ak) % 32))
	F = (ah*ak + al + 1) & n
	am = int32(*(*int8)(unsafe.Add(a, uint32(c+F))))
	if d != am {
		ag = al
		ah = F
		ai = am
		goto w
	}
	e = F
a:
	if 7 < uint32(l) {
		goto x
	}
	aE = e
v:
	a3 = 254
	*(*uint8)(unsafe.Add(a, uint32(c+aE))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	I = a4
g:
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(I+aH))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+aH))) = ac
	aI = l0 + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + -1
	return b
c:
	t = V + s*12
	Z = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if aa == 0 {
		goto y
	}
	Fn1789(m, aa, 2, l0, Z, 0)
	a = m.M
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967295
	ab = t + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	h = a1
	d = s
	ac = Z
	ad = a2
	goto f
z:
	C = j
	D = int32(int64(x)+int64(j*12)) + f + 16
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a0 != 0 {
		goto B
	}
	Y = C + -1
	if Y < 1 {
		s = k
		goto c
	}
	C = Y
	D = D + -12
	goto A
b:
	A = V + r<<3
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if X == 0 {
		goto C
	}
	Fn1789(m, X, 2, l0, B, 0)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(A+4)))
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(B+12)))
	h = aZ
	d = r
	ac = B
	ad = aY
	goto f
r:
	if q < 0 {
		s = k
		goto c
	}
	goto z
t:
	r = y + -1
	goto b
B:
	s = C + -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c+aG<<2))) = -2
	I = u
	goto g
i:
	a5 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c+aF<<1))) = uint16(a5)
	I = u
	goto g
x:
	if 15 < uint32(l) {
		aG = e
		goto h
	}
	aF = e
	goto i
u:
	i = h & n
	if 15 < uint32(l) {
		goto D
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(c+i<<1))))
	if d != an {
		goto E
	}
	aF = i
	goto i
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if aw != d {
		goto F
	}
	aG = i
	goto h
E:
	ao = h
	ap = i
	aq = an
G:
	ar = -1
	if aq == ar {
		e = ar
		goto a
	}
	as = 5
	at = int32(uint32(ao) >> (uint(as) % 32))
	au = 1
	G = (ap*as + at + au) & n
	av = int32(*(*int16)(unsafe.Add(a, uint32(c+G<<(uint(au)%32)))))
	if d != av {
		ao = at
		ap = G
		aq = av
		goto G
	}
	e = G
	goto a
F:
	ax = h
	ay = i
	az = aw
H:
	aA = -1
	if az == aA {
		e = aA
		goto a
	}
	aB = 5
	aC = int32(uint32(ax) >> (uint(aB) % 32))
	H = (ay*aB + aC + 1) & n
	aD = *(*int32)(unsafe.Add(a, uint32(c+H<<2)))
	if aD != d {
		ax = aC
		ay = H
		az = aD
		goto H
	}
	e = H
	goto a
}
func Fn2029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, t, W, X, aY, aZ, a0, u, a1, a2, a3, A, a4, l, Y, a5 int32
	var a6, a7, a8, a9, ba, Z, bb, bc, aa, bd, be, ab, bf, v, g, ac int32
	var bg, B, ad, ae, bh, bi, bj, bk, af, bl, bm, bn, n, ag, ah, h int32
	var bo, i, bp, bq, br, bs, bt, C, bu, o, ai, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, D, bE, aj, E, bF, bG, bH, bI, bJ, F, ak, al int32
	var bK, w, bL, bM, bN, e, am, bO, an, bP, ao, bQ, j, bR, bS, bT int32
	var bU, bV, G, bW, p, ap, bX, bY, bZ, b0, b1, b2, b3, b4, b5, H int32
	var b6, aq, I, b7, b8, b9, ca, cb, J, ar, as, cc, x, cd, ce, cf int32
	var f, cg, ch, b, at, au, ci, d, cj, av, ck, cl, cm, cn, K, co int32
	var cp, cq, cr, cs, ct, aw, ax, ay, az, y, aA, aB, k, aC, aD, cu int32
	var cv, aE, cw, cx, L, N, aF, aG, O, aH, aI, cy, aJ, aK, P, cz int32
	var cA, cB, cC, cD, cE, cF, aL, cG, Q, cH, aM, q, cI, aN, cJ, aO int32
	var R, aP, cK, cL, aQ, cM, aR, aS, cN, cO, S, T, aT, cP, cQ, aU int32
	var U, cR, cS, cT, cU, cV, z, cW, cX, cY, cZ, c0, V, c1, r, aV int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, aW, dc, s, dd, de, c int32
	_, _, _, _, _, _, _ = ba, bn, bA, bG, b2, b8, c8
	aX = m.G0
	t = aX - 16
	m.G0 = t
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if W&1 != 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if aY&1 == 0 {
		goto A
	}
z:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, a0, 16798968)
	a = m.M
	c = aZ
a:
	m.G0 = t + 16
	return c
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a1 != 0 {
		goto B
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if a2&4 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a3 != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	l = A + base.B2i32(a4 == 64)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		goto f
	}
	if Y != 90 {
		goto C
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if a5 == 0 {
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if a6 != 0 {
		goto f
	}
o:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	de = Fn2009(m, l0, dd, l)
	a = m.M
	c = de
	goto a
B:
	aa = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if aa == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aa+132)))
	if bd == 0 {
		goto p
	}
	be = 0
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	bf = m.G0
	v = bf - 16
	m.G0 = v
	g = Fn507(m, l1)
	a = m.M
	if g != 0 {
		goto D
	}
	h = -1
g:
	m.G0 = v + 16
	if h == -1 {
		goto E
	}
	bo = m.G0
	i = bo - 32
	m.G0 = i
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bp&1 != 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+8))))
	if br&1 == 0 {
		goto G
	}
F:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, bt, 16798968)
	a = m.M
	e = bs
b:
	m.G0 = i + 32
	c = e
	goto a
n:
	if l1 != 20214836 {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z <= 1073741823 {
		goto I
	}
	c = l0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ba = Fn4103(m, a9, 16858485, t)
	a = m.M
	c = a8
	goto a
C:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if a7 == 0 {
		goto o
	}
	goto f
H:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bc, 16782586)
	a = m.M
	c = bb
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
	c = l0
	goto a
p:
	if u != 20214992 {
		goto J
	}
	if W&32 == 0 {
		goto K
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, ch, 16786173)
	a = m.M
	c = cg
	goto a
E:
	am = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(bO+88)))
	if an == am {
		ao = am
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = bP
L:
	if ao != 0 {
		c = be
		goto a
	}
	bQ = m.G0
	j = bQ - 32
	m.G0 = j
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bR&1 != 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+8))))
	if bT&1 == 0 {
		goto N
	}
M:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, bV, 16798968)
	a = m.M
	f = bU
c:
	m.G0 = j + 32
	c = f
	goto a
D:
	ac = Fn1656(m, g)
	a = m.M
	if ac != -1 {
		n = ac
		goto q
	}
	bg = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if ad == bg {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ae == 0 {
		goto d
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = Fn4118(m, ae, bi)
	a = m.M
	if bj == bh {
		goto d
	}
	Fn4109(m, B)
	a = m.M
	if ab != 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bk&3 == 2 {
		goto P
	}
	af = 2147483647
Q:
	n = af
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		h = n
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		h = n
		goto g
	}
	Fn2144(m, g)
	a = m.M
	h = n
	goto g
d:
	n = -1
	goto q
O:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	bn = Fn4108(m, B, ab, 16871016, v)
	a = m.M
	goto d
P:
	af = -2147483648
	goto Q
G:
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	o = C + base.B2i32(bu == 64)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		goto h
	}
	if ai != 90 {
		goto R
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if bv == 0 {
		goto r
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if bw != 0 {
		goto h
	}
r:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bB {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, bN, 16948908)
	a = m.M
	e = bM
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[24]))
	bA = Fn4103(m, bz, 16858485, i+16)
	a = m.M
	e = by
	goto b
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if bx == 0 {
		goto r
	}
	goto h
T:
	D = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	E = h>>31&aj + h
	if E < D {
		goto U
	}
	if E < aj {
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	bG = Fn4103(m, bF, 16957047, i)
	a = m.M
	e = D
	goto b
S:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bD, 16782586)
	a = m.M
	e = bC
	goto b
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	F = bH + bJ*E
	ak = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if ak == 0 {
		w = F
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al < 0 {
		w = F
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	w = bK + al
s:
	if w == 0 {
		e = D
		goto b
	}
	bL = Fn2009(m, l0, w, o)
	a = m.M
	e = bL
	goto b
N:
	G = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	p = G + base.B2i32(bW == 64)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ap == 0 {
		goto i
	}
	if ap != 90 {
		goto W
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if bX == 0 {
		goto t
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if bY != 0 {
		goto i
	}
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch b3 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, cf, 16948908)
	a = m.M
	f = ce
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	b2 = Fn4103(m, b1, 16858485, j+16)
	a = m.M
	f = b0
	goto c
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if bZ == 0 {
		goto t
	}
	goto i
Y:
	H = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	I = -1&aq + -1
	if I < H {
		goto Z
	}
	if I < aq {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	b8 = Fn4103(m, b7, 16957047, j)
	a = m.M
	f = H
	goto c
X:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b5, 16782586)
	a = m.M
	f = b4
	goto c
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	J = b9 + cb*I
	ar = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if ar == 0 {
		x = J
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 0 {
		x = J
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	x = cc + as
u:
	if x == 0 {
		f = H
		goto c
	}
	cd = Fn2009(m, l0, x, p)
	a = m.M
	f = cd
	goto c
J:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if cJ&4 == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aO < 1 {
		goto v
	}
	R = l1 + 16
	aP = aO
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(R)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cL+48)))
	if aQ == 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aQ+132)))
	if cM == 0 {
		goto j
	}
	aR = aP + -1
	if aR == 0 {
		goto v
	}
	R = R + 4
	aP = aR
	goto ab
K:
	b = Fn1996(m, X, l0+28)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	at = b + 28
	au = 0
	ci = m.G0
	d = ci - 16
	m.G0 = d
	cj = Fn2527(m, l1, d+12, d+8, d+4)
	a = m.M
	if au <= cj {
		goto ac
	}
	aw = -1
ad:
	m.G0 = d + 16
	if -1 < aw {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= 1073741823 {
		goto af
	}
	c = 0
	goto a
ae:
	az = 1
	y = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if y < az {
		P = az
		goto w
	}
	aA = y & 3
	aB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if 4 <= uint32(y) {
		goto ag
	}
	aF = 1
	aG = 0
ah:
	O = aB + aG<<2
	aH = aF
	aI = aA
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	aJ = cy * aH
	aK = aI + -1
	if aK != 0 {
		O = O + 4
		aH = aJ
		aI = aK
		goto ai
	}
	P = aJ
w:
	cz = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = cz * P
	cA = *(*int32)(unsafe.Add(a, uint32(b+48)))
	switch cA {
	case 0:
		q = 14
		goto k
	case 1:
		goto aj
	default:
	}
	aL = b + 28
	cG = Fn517(m, aL, 67)
	a = m.M
	if cG != 0 {
		goto ak
	}
	Q = 0
al:
	cH = Fn517(m, aL, 70)
	a = m.M
	if cH != 0 {
		goto am
	}
	aM = Q
an:
	q = aM
k:
	cI = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if cI != 0 {
		goto ao
	}
	aN = q
ap:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aN
	c = b
	goto a
ac:
	av = b + 56
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = Fn2528(m, cl, d+12, d+8, cm)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b+60)))
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cn
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cr + cp*co
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cs * ct
	aw = au
	goto ad
af:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = 0
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
ag:
	k = aB
	aC = 1
	aD = 0
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aE = 4
	cw = *(*int32)(unsafe.Add(a, uint32(k+aE)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	L = cu * (cv * (cw * (cx * aC)))
	N = aD + aE
	if y&2147483644 != N {
		k = k + 16
		aC = L
		aD = N
		goto aq
	}
	if aA == 0 {
		P = L
		goto w
	}
	aF = L
	aG = N
	goto ah
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC == 1 {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if cE != cF {
		q = 0
		goto k
	}
ar:
	q = 6
	goto k
ak:
	Q = 2
	goto al
am:
	aM = Q | 4
	goto an
ao:
	aN = q&9 | 16
	goto ap
v:
	cV = m.G0
	z = cV - 16
	m.G0 = z
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if cW&1 != 0 {
		goto as
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+8))))
	if cY&1 == 0 {
		goto at
	}
as:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, c0, 16798968)
	a = m.M
	s = cZ
e:
	m.G0 = z + 16
	c = s
	goto a
j:
	aS = 4
	cN = *(*int32)(unsafe.Add(a, uint32(l1+aS)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&aS == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if S == 0 {
		goto l
	}
	if 1 <= S {
		goto au
	}
	U = 1
x:
	if U != 0 {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4116(m, cS, 16948818)
		a = m.M
		c = cR
		goto a
	}
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cU, 16783972)
	a = m.M
	c = cT
	goto a
l:
	U = 0
	goto x
au:
	T = l1 + 16
	aT = S
av:
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	if cQ != 20214992 {
		goto l
	}
	aU = aT + -1
	if aU != 0 {
		T = T + 4
		aT = aU
		goto av
	}
	U = 1
	goto x
at:
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	r = V + base.B2i32(c1 == 64)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aV == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV != 90 {
		goto aw
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if c3 == 0 {
		goto y
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if c4 != 0 {
		goto m
	}
y:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if c9 <= c2 {
		goto ax
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, db, 16948926)
	a = m.M
	s = da
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[24]))
	c8 = Fn4103(m, c7, 16858485, z)
	a = m.M
	s = c6
	goto e
aw:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if c5 == 0 {
		goto y
	}
	goto m
ax:
	aW = Fn2037(m, l0+28, l1)
	a = m.M
	if aW == 0 {
		s = 0
		goto e
	}
	dc = Fn2009(m, l0, aW, r)
	a = m.M
	s = dc
	goto e
}
func Fn2112(m *base.Module, l0 int32) {
	a := m.M
	var at, b, D, au, E, F, av, aw, c, ax, ay, e, f, G, H, az int32
	var aA, aB, I, aC, aD, aE, J, aF, K, aG, g, L, aH, N, aI, O int32
	var aJ, P, aK, Q, aL, R, aM, l, S, n, T, aN, o, aO, U, aP int32
	var V, j, W, X, p, aQ, q, aR, aS, aT, Y, Z, aU, r, s, aV int32
	var aa, t, aW, ab, aX, aY, d, aZ, a0, h, u, ac, a1, a2, a3, ad int32
	var a4, a5, a6, ae, a7, af, a8, i, ag, v, ah, a9, ai, ba, aj, bb int32
	var w, bc, ak, bd, al, x, be, am, bf, an, k, ao, ap, y, bg, z int32
	var bh, bi, bj, aq, ar, bk, A, B, bl, as, C, bm int32
	at = m.G0
	b = at - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D != 0 {
		goto m
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	av = Fn1785(m, l0, b+28, b+24, b+20, E)
	a = m.M
	if av == 0 {
		goto o
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw == 20198636 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = e & 32
	G = int32(uint32(e)>>2)&7 + -1
	switch G {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if f == 0 {
		goto s
	}
	if e&64 != 0 {
		goto t
	}
	J = 28
u:
	K = c + J
v:
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	g = aG
b:
	if g != 95 {
		goto a
	}
	switch G {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if f == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	Q = 28
A:
	R = c + Q
B:
	aM = *(*int32)(unsafe.Add(a, uint32(R+4)))
	l = aM
g:
	if l == 95 {
		goto a
	}
	if F < 2 {
		goto h
	}
	S = Fn3114(m, c, 0)
	a = m.M
	if S == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	n = 16
	T = b + n
	aN = m.G0
	o = aN - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	aO = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn5016(m, 20299796, aO, 17054422, T)
	a = m.M
	m.G0 = o + n
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = 20198636
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if aR&32 != 0 {
		goto D
	}
	if q == 20193232 {
		goto E
	}
	aS = Fn2627(m, q, 20193232)
	a = m.M
	if aS == 0 {
		goto F
	}
E:
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aT, 16792923)
	a = m.M
	r = -1
i:
	if r != 0 {
		s = 0
		aV = m.G0
		aa = 16
		t = aV - aa
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
		Fn4120(m, 16798439, s, s)
		a = m.M
		m.G0 = t + aa
	}
a:
	aW = Fn1785(m, l0, b+28, b+24, b+20, 0)
	a = m.M
	if aW != 0 {
		goto p
	}
o:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	aX = Fn1785(m, l0, b+28, b+24, b+20, ab)
	a = m.M
	if aX == 0 {
		goto G
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY == 20198636 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&16 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = h & 32
	switch int32(uint32(h)>>2)&7 + -1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if u == 0 {
		goto K
	}
	if h&64 != 0 {
		goto L
	}
	ae = 28
M:
	af = d + ae
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	i = a8
c:
	if i != 95 {
		goto O
	}
	ag = 16964884
	v = 0
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ah&64 == v {
		w = v
		goto j
	}
	a9 = Fn12685(m, ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a9 != ai {
		w = v
		goto j
	}
	if ah&32 == 0 {
		goto P
	}
	aj = d + 20
Q:
	bb = Fn12675(m, aj, ag, ai)
	a = m.M
	w = base.B2i32(bb == 0)
j:
	if w != 0 {
		goto d
	}
O:
	if F < 2 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = Fn3114(m, bc, 0)
	a = m.M
	if ak == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	bd = m.G0
	al = 16
	x = bd - al
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn5016(m, 20299796, be, 17054405, b)
	a = m.M
	m.G0 = x + al
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = 20198636
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if bh&32 != 0 {
		goto S
	}
	if z == 20193232 {
		goto T
	}
	bi = Fn2627(m, z, 20193232)
	a = m.M
	if bi == 0 {
		goto U
	}
T:
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bj, 16792923)
	a = m.M
	A = -1
l:
	if A != 0 {
		B = 0
		bl = m.G0
		as = 16
		C = bl - as
		m.G0 = C
		*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
		Fn4120(m, 16798439, B, B)
		a = m.M
		m.G0 = C + as
	}
d:
	bm = Fn1785(m, l0, b+28, b+24, b+20, 0)
	a = m.M
	if bm != 0 {
		goto H
	}
G:
	m.G0 = b + 32
	return
m:
	au = *(*int32)(unsafe.Add(a, uint32(D+8)))
	goto n
r:
	if f == 0 {
		goto V
	}
	if e&64 != 0 {
		goto W
	}
	I = 28
X:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+I))))
	g = aC
	goto b
q:
	if f == 0 {
		goto Y
	}
	if e&64 != 0 {
		goto Z
	}
	H = 28
aa:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	g = az
	goto b
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	g = aB
	goto b
Z:
	H = 20
	goto aa
V:
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	g = aE
	goto b
W:
	I = 20
	goto X
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = aF
	goto v
t:
	J = 20
	goto u
x:
	if f == 0 {
		goto ab
	}
	if e&64 != 0 {
		goto ac
	}
	O = 28
ad:
	P = c + O
ae:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(P+2))))
	l = aK
	goto g
w:
	if f == 0 {
		goto af
	}
	if e&64 != 0 {
		goto ag
	}
	L = 28
ah:
	N = c + L
ai:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	l = aI
	goto g
af:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	N = aH
	goto ai
ag:
	L = 20
	goto ah
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	P = aJ
	goto ae
ac:
	O = 20
	goto ad
y:
	aL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	R = aL
	goto B
z:
	Q = 20
	goto A
C:
	U = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aP + 88
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if j == U {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	goto h
D:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
aj:
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < Z {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = Z + 1
ak:
	aU = Fn1792(m, l0, p, aQ)
	a = m.M
	r = aU
	goto i
F:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto i
J:
	if u == 0 {
		goto al
	}
	if h&64 != 0 {
		goto am
	}
	ad = 28
an:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ad))))
	i = a4
	goto c
I:
	if u == 0 {
		goto ao
	}
	if h&64 != 0 {
		goto ap
	}
	ac = 28
aq:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ac))))
	i = a1
	goto c
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	i = a3
	goto c
ap:
	ac = 20
	goto aq
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	i = a6
	goto c
am:
	ad = 20
	goto an
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = a7
	goto N
L:
	ae = 20
	goto M
P:
	ba = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aj = ba
	goto Q
R:
	am = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	an = bf + 88
	k = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if k == am {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	goto k
S:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
ar:
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = ar + 1
as:
	bk = Fn1792(m, l0, y, bg)
	a = m.M
	A = bk
	goto l
U:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto l
}
func Fn2721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, f, C, v, N, g, h, aC, aD, o, O, D, aE, aF, aG int32
	var aH, aI, l, aJ, aK, aL, aM, E, P, Q, R, p, w, S, aN, d int32
	var F, x, T, i, j, aO, aP, q, U, G, aQ, aR, aS, aT, aU, n int32
	var aV, aW, aX, aY, H, V, W, X, r, y, Y, e, I, aZ, Z, aa int32
	var ab, ac, a0, ad, a1, ae, af, a2, a3, ag, a4, ah, a5, s, J, ai int32
	var aj, a6, a7, ak, a8, a9, t, K, al, am, k, an, ao, z, ba, bb int32
	var ap, bc, aq, bd, ar, be, as, A, at, au, av, bf, bg, aw, bh, bi int32
	var u, L, ax, ay, c, az, aA, B int32
	_, _ = aH, aT
	aB = m.G0
	b = aB - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = 20278440
	v = b + 8
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(f+192)))
	h = N + (g^2534805)&4095*12
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if aC != g {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if aD != C {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if o != 0 {
		goto u
	}
	D = 1
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = D
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 1 {
		goto m
	}
	if p&1 == 0 {
		goto v
	}
	w = p & -2
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		d = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	d = w
n:
	F = 20278472
	x = b + 8
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(f+192)))
	j = T + (i^2534809)&4095*12
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if aO != i {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if aP != F {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if q != 0 {
		goto w
	}
	G = 1
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = G
q:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 1 {
		goto e
	}
	if r&1 == 0 {
		goto x
	}
	y = r & -2
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		e = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	e = y
r:
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if I != 20159776 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aZ != 131 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	ab = Fn2161(m, l0, l1, 0, 1)
	a = m.M
	if ab != 0 {
		c = ab
		goto a
	}
	ac = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if ad == ac {
		ae = ac
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a1
y:
	if ae == 0 {
		goto z
	}
	c = 0
a:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		B = c
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		B = c
		goto h
	}
	Fn2144(m, d)
	a = m.M
	B = c
h:
	m.G0 = b + 16
	return B
j:
	if g != 0 {
		l = g
		goto f
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(f+206))))
	if 999 < uint32(aE) {
		l = g
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	if aF != 20225472 {
		l = g
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if 100 < aG {
		l = g
		goto f
	}
	aH = Fn2617(m, N, f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f+192)))
	l = aI
f:
	aJ = Fn2632(m, f, C, v)
	a = m.M
	if -1 < aJ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto l
u:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(O < 1073741824) {
		D = o | 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	D = o
	goto k
A:
	if l == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[28]))
	if aK != 20225472 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	if 100 < aL {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = aM & -2
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = C
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	if R != 0 {
		goto b
	}
	Fn2144(m, E)
	a = m.M
b:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f+72))) = 1177
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	aN = Fn2720(m, 20278472, b+8, 2)
	a = m.M
	B = aN
	goto h
v:
	if p != 0 {
		d = p
		goto n
	}
	goto m
o:
	if i != 0 {
		n = i
		goto g
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+206))))
	if 999 < uint32(aQ) {
		n = i
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	if aR != 20225472 {
		n = i
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	if 100 < aS {
		n = i
		goto g
	}
	aT = Fn2617(m, T, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f+192)))
	n = aU
g:
	aV = Fn2632(m, f, F, x)
	a = m.M
	if -1 < aV {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto q
w:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(U < 1073741824) {
		G = q | 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	G = q
	goto p
C:
	if n == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	if aW != 20225472 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	if 100 < aX {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = aY & -2
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = V + 1
D:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = F
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, H)
	a = m.M
c:
	goto q
s:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+86))))
	if a6&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	a7 = Fn859(m, e, b+8, 2, 0)
	a = m.M
	k = a7
d:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	if k != 0 {
		c = k
		goto a
	}
	z = 0
	ba = *(*int32)(unsafe.Add(a, _consts[36]))
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if ap == z {
		aq = z
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bc
F:
	bd = Fn4118(m, aq, ba)
	a = m.M
	if bd == 0 {
		c = z
		goto a
	}
	ar = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	as = be + 88
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	if A == ar {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av+86))))
	if bf&2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bg = Fn859(m, d, b+8, 2, 0)
	a = m.M
	c = bg
	goto a
x:
	if r == 0 {
		goto e
	}
	e = r
	goto r
z:
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af+86))))
	if a2&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		a3 = Fn859(m, d, b+8, 2, 0)
		a = m.M
		c = a3
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af+136)))
	if ag == 0 {
		a4 = Fn862(m, d, l1)
		a = m.M
		c = a4
		goto a
	}
	ah = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, a5)
	a = m.M
	if s == ah {
		c = ah
		goto a
	}
	J = Fn862(m, s, l1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		c = J
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		c = J
		goto a
	}
	Fn2144(m, s)
	a = m.M
	c = J
	goto a
E:
	ak = *(*int32)(unsafe.Add(a, uint32(I+136)))
	if ak == 0 {
		a8 = Fn862(m, e, l1)
		a = m.M
		k = a8
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, e, l0, a9)
	a = m.M
	if t == 0 {
		k = 0
		goto d
	}
	K = Fn862(m, t, l1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		k = K
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		k = K
		goto d
	}
	Fn2144(m, t)
	a = m.M
	k = K
	goto d
G:
	aw = *(*int32)(unsafe.Add(a, uint32(av+136)))
	if aw == 0 {
		bh = Fn862(m, d, l1)
		a = m.M
		c = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, bi)
	a = m.M
	if u == 0 {
		c = z
		goto a
	}
	L = Fn862(m, u, l1)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		c = L
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		c = L
		goto a
	}
	Fn2144(m, u)
	a = m.M
	c = L
	goto a
}
func Fn3218(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, d, v, j, k, w, x, e, y, z, l, f, b, n, o int32
	var g, p, q, r, A, B, s, h, t, C, c int32
	_, _, _ = x, z, B
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	k = Fn3128(m, v, d+12, i, i, j, j)
	a = m.M
	if k != -2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16904609
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	x = Fn4103(m, w, 16859031, d)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	return c
d:
	e = -1
	if !(e < k) {
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = Fn1132(m, y)
		a = m.M
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Fn3792(m, l)
	a = m.M
	Fn2361(m, l)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	b = Fn2166(m, f, 16922543)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	if b == 0 {
		c = e
		goto a
	}
	g = Fn3074(m, b, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	if g == 0 {
		goto e
	}
	r = Fn2366(m, g)
	a = m.M
	if r != 0 {
		goto f
	}
	Fn2365(m, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn1132(m, A)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		c = e
		goto a
	}
	h = -1
	t = s + h
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		c = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = h
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2361(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	Fn2365(m, g)
	a = m.M
	c = 0
	goto a
}
func Fn3813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, aH, F, G, cc, cd, aI, d, aJ, aK, aL, aM, ac, aN, ce, aO int32
	var cf, ad, cg, H, I, ch, ci, aP, b, aQ, aR, aS, aT, aU, ae, aV int32
	var cj, aW, ck, af, cl, J, K, cm, cn, aX, c, aY, aZ, a0, a1, a2 int32
	var ag, a3, co, a4, cp, ah, L, e, a5, cq, cr, n, a6, cs, ai, ct int32
	var cu, cv, aj, a7, a8, cw, v, ak, a9, ba, N, bb, bc, O, f, bd int32
	var cx, cy, o, be, cz, al, cA, cB, cC, am, bf, bg, cD, w, an, bh int32
	var bi, P, bj, bk, Q, g, bl, cE, cF, p, bm, cG, ao, cH, cI, cJ int32
	var ap, bn, bo, cK, x, aq, bp, bq, R, br, bs, S, h, bt, cL, cM int32
	var q, bu, cN, ar, cO, cP, cQ, as, bv, bw, cR, y, at, bx, by, T int32
	var bz, bA, U, i, bB, cS, cT, r, bC, cU, au, cV, cW, cX, av, bD int32
	var bE, cY, z, aw, bF, bG, V, bH, bI, W, j, bJ, cZ, c0, s, bK int32
	var c1, ax, c2, c3, c4, ay, bL, bM, c5, A, az, bN, bO, X, bP, bQ int32
	var Y, k, bR, c6, c7, t, bS, c8, aA, c9, da, db, aB, bT, bU, dc int32
	var B, aC, bV, bW, Z, bX, bY, aa, l, bZ, dd, de, u, b0, df, aD int32
	var dg, dh, di, aE, b1, b2, dj, C, aF, b3, b4, ab, b5, b6, D, dk int32
	var b7, b8, E, dl, dm, b9, ca int32
	var cb int64
	aG = 0
	aH = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	if G == aH {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))) = cd + -1
	Fn2197(m, G)
	a = m.M
	d = G
D:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ac = d + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = ac
	aN = d + -4
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | ce&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aG
	aO = aJ + 3824
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = ac
	ad = d
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[38]))) = ad
	if ad != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
G:
	ad = aH
	goto E
C:
	aI = Fn4220(m, 20187664)
	a = m.M
	if aI == 0 {
		goto G
	}
	d = aI
	goto D
F:
	cg = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	if I == cg {
		goto H
	}
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40]))) = ci + -1
	Fn2197(m, I)
	a = m.M
	b = I
I:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+3836)))
	aT = aS + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = b + -8
	*(*int32)(unsafe.Add(a, uint32(aU))) = ae
	aV = b + -4
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU | cj&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aQ
	aW = aR + 3824
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT))) = ae
	af = b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[41]))) = af
	if af != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
H:
	aP = Fn4220(m, 20190240)
	a = m.M
	if aP != 0 {
		b = aP
		goto I
	}
	Fn1777(m, 20193444)
	a = m.M
	af = 0
	goto J
K:
	cl = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	if K == cl {
		goto L
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40]))) = cn + -1
	Fn2197(m, K)
	a = m.M
	c = K
M:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ag = c + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	a3 = c + -4
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | co&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aY
	a4 = aZ + 3824
	cp = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cp + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = ag
	ah = c
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42]))) = ah
	if ah == 0 {
		goto a
	}
	L = 0
	e = Fn2068(m, 20232740, L, L, L)
	a = m.M
	if e == L {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cq = *(*int32)(unsafe.Add(a, _consts[43]))
	cr = m.G0
	n = cr - 16
	m.G0 = n
	a6 = Fn3052(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a6
	if a6 != 0 {
		goto O
	}
	N = -1
c:
	m.G0 = n + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if N <= -1 {
		goto b
	}
	O = 0
	f = Fn2068(m, 20232760, O, O, O)
	a = m.M
	if f == O {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cx = *(*int32)(unsafe.Add(a, _consts[44]))
	cy = m.G0
	o = cy - 16
	m.G0 = o
	be = Fn3052(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = be
	if be != 0 {
		goto P
	}
	P = -1
d:
	m.G0 = o + 16
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if P < 0 {
		goto b
	}
	Q = 0
	g = Fn2068(m, 20232780, Q, Q, Q)
	a = m.M
	if g == Q {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cE = *(*int32)(unsafe.Add(a, _consts[45]))
	cF = m.G0
	p = cF - 16
	m.G0 = p
	bm = Fn3052(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bm
	if bm != 0 {
		goto Q
	}
	R = -1
e:
	m.G0 = p + 16
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	if R < 0 {
		goto b
	}
	S = 0
	h = Fn2068(m, 20232800, S, S, S)
	a = m.M
	if h == S {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cL = *(*int32)(unsafe.Add(a, _consts[46]))
	cM = m.G0
	q = cM - 16
	m.G0 = q
	bu = Fn3052(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bu
	if bu != 0 {
		goto R
	}
	T = -1
f:
	m.G0 = q + 16
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if T < 0 {
		goto b
	}
	U = 0
	i = Fn2068(m, 20232820, U, U, U)
	a = m.M
	if i == U {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cS = *(*int32)(unsafe.Add(a, _consts[47]))
	cT = m.G0
	r = cT - 16
	m.G0 = r
	bC = Fn3052(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bC
	if bC != 0 {
		goto S
	}
	V = -1
g:
	m.G0 = r + 16
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto o
	}
	Fn2144(m, i)
	a = m.M
o:
	if V < 0 {
		goto b
	}
	W = 0
	j = Fn2068(m, 20232840, W, W, W)
	a = m.M
	if j == W {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	cZ = *(*int32)(unsafe.Add(a, _consts[48]))
	c0 = m.G0
	s = c0 - 16
	m.G0 = s
	bK = Fn3052(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bK
	if bK != 0 {
		goto T
	}
	X = -1
h:
	m.G0 = s + 16
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto p
	}
	Fn2144(m, j)
	a = m.M
p:
	if X < 0 {
		goto b
	}
	Y = 0
	k = Fn2068(m, 20232860, Y, Y, Y)
	a = m.M
	if k == Y {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	c6 = *(*int32)(unsafe.Add(a, _consts[49]))
	c7 = m.G0
	t = c7 - 16
	m.G0 = t
	bS = Fn3052(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bS
	if bS != 0 {
		goto U
	}
	Z = -1
i:
	m.G0 = t + 16
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto q
	}
	Fn2144(m, k)
	a = m.M
q:
	if Z < 0 {
		goto b
	}
	aa = 0
	l = Fn2068(m, 20232880, aa, aa, aa)
	a = m.M
	if l == aa {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[42])))
	dd = *(*int32)(unsafe.Add(a, _consts[50]))
	de = m.G0
	u = de - 16
	m.G0 = u
	b0 = Fn3052(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b0
	if b0 != 0 {
		goto V
	}
	ab = -1
j:
	m.G0 = u + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto r
	}
	Fn2144(m, l)
	a = m.M
r:
	if ab < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[51]))) = 1
	D = Fn3052(m, 16839536)
	a = m.M
	if D != 0 {
		goto W
	}
	E = 0
X:
	if E != 0 {
		goto Y
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4485(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16922987
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
L:
	aX = Fn4220(m, 20190240)
	a = m.M
	if aX != 0 {
		c = aX
		goto M
	}
	Fn1777(m, 20193444)
	a = m.M
	ah = 0
	goto N
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
O:
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, cs, n+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if ct&32 != 0 {
		goto Z
	}
	if ai == 20193232 {
		goto aa
	}
	cu = Fn2627(m, ai, 20193232)
	a = m.M
	if cu == 0 {
		goto ab
	}
aa:
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cv, 16792923)
	a = m.M
	v = -1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		N = v
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba
	if ba != 0 {
		N = v
		goto c
	}
	Fn2144(m, ak)
	a = m.M
	N = v
	goto c
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a7 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7 + 1
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + 1
ad:
	cw = Fn1792(m, a5, aj, e)
	a = m.M
	v = cw
	goto s
ab:
	Fn4147(m, 16960634, 2799)
	a = m.M
	v = -1
	goto s
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto t
	}
	Fn2144(m, E)
	a = m.M
t:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16782172
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
P:
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, cz, o+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if cA&32 != 0 {
		goto ae
	}
	if al == 20193232 {
		goto af
	}
	cB = Fn2627(m, al, 20193232)
	a = m.M
	if cB == 0 {
		goto ag
	}
af:
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cC, 16792923)
	a = m.M
	w = -1
u:
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bh {
		P = w
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bi
	if bi != 0 {
		P = w
		goto d
	}
	Fn2144(m, an)
	a = m.M
	P = w
	goto d
ae:
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bf + 1
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
ai:
	cD = Fn1792(m, bd, am, f)
	a = m.M
	w = cD
	goto u
ag:
	Fn4147(m, 16960634, 2799)
	a = m.M
	w = -1
	goto u
Q:
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, cG, p+12)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if cH&32 != 0 {
		goto aj
	}
	if ao == 20193232 {
		goto ak
	}
	cI = Fn2627(m, ao, 20193232)
	a = m.M
	if cI == 0 {
		goto al
	}
ak:
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cJ, 16792923)
	a = m.M
	x = -1
v:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		R = x
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bq
	if bq != 0 {
		R = x
		goto e
	}
	Fn2144(m, aq)
	a = m.M
	R = x
	goto e
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
am:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
an:
	cK = Fn1792(m, bl, ap, g)
	a = m.M
	x = cK
	goto v
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	x = -1
	goto v
R:
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, cN, q+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if cO&32 != 0 {
		goto ao
	}
	if ar == 20193232 {
		goto ap
	}
	cP = Fn2627(m, ar, 20193232)
	a = m.M
	if cP == 0 {
		goto aq
	}
ap:
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cQ, 16792923)
	a = m.M
	y = -1
w:
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		T = y
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if by != 0 {
		T = y
		goto f
	}
	Fn2144(m, at)
	a = m.M
	T = y
	goto f
ao:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
ar:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bw + 1
as:
	cR = Fn1792(m, bt, as, h)
	a = m.M
	y = cR
	goto w
aq:
	Fn4147(m, 16960634, 2799)
	a = m.M
	y = -1
	goto w
S:
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, cU, r+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if cV&32 != 0 {
		goto at
	}
	if au == 20193232 {
		goto au
	}
	cW = Fn2627(m, au, 20193232)
	a = m.M
	if cW == 0 {
		goto av
	}
au:
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cX, 16792923)
	a = m.M
	z = -1
x:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		V = z
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	if bG != 0 {
		V = z
		goto g
	}
	Fn2144(m, aw)
	a = m.M
	V = z
	goto g
at:
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bD + 1
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bE + 1
ax:
	cY = Fn1792(m, bB, av, i)
	a = m.M
	z = cY
	goto x
av:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto x
T:
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, c1, s+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if c2&32 != 0 {
		goto ay
	}
	if ax == 20193232 {
		goto az
	}
	c3 = Fn2627(m, ax, 20193232)
	a = m.M
	if c3 == 0 {
		goto aA
	}
az:
	c4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, c4, 16792923)
	a = m.M
	A = -1
y:
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		X = A
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bO
	if bO != 0 {
		X = A
		goto h
	}
	Fn2144(m, az)
	a = m.M
	X = A
	goto h
ay:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bL + 1
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aC:
	c5 = Fn1792(m, bJ, ay, j)
	a = m.M
	A = c5
	goto y
aA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto y
U:
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, c8, t+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if c9&32 != 0 {
		goto aD
	}
	if aA == 20193232 {
		goto aE
	}
	da = Fn2627(m, aA, 20193232)
	a = m.M
	if da == 0 {
		goto aF
	}
aE:
	db = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, db, 16792923)
	a = m.M
	B = -1
z:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bV {
		Z = B
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	if bW != 0 {
		Z = B
		goto i
	}
	Fn2144(m, aC)
	a = m.M
	Z = B
	goto i
aD:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT + 1
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bU + 1
aH:
	dc = Fn1792(m, bR, aB, k)
	a = m.M
	B = dc
	goto z
aF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	B = -1
	goto z
V:
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, df, u+12)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if dg&32 != 0 {
		goto aI
	}
	if aD == 20193232 {
		goto aJ
	}
	dh = Fn2627(m, aD, 20193232)
	a = m.M
	if dh == 0 {
		goto aK
	}
aJ:
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, di, 16792923)
	a = m.M
	C = -1
A:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b3 {
		ab = C
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4
	if b4 != 0 {
		ab = C
		goto j
	}
	Fn2144(m, aF)
	a = m.M
	ab = C
	goto j
aI:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b1 + 1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b2 + 1
aM:
	dj = Fn1792(m, bZ, aE, l)
	a = m.M
	C = dj
	goto A
aK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	C = -1
	goto A
W:
	dk = Fn4396(m, D)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto B
	}
	Fn2144(m, D)
	a = m.M
B:
	E = dk
	goto X
}
func Fn4467(m *base.Module, l0 int32) {
	a := m.M
	var c, n, Y, o, Z, p, aa, q, ab, d, ac, r, e, ad, ae, s int32
	var af, ag, f, ah, t, u, g, ai, aj, v, ak, al, h, am, w, x int32
	var i, an, ao, y, ap, aq, z, ar, A, B, j, as, at, C, au, D int32
	var av, b, E, aw, F, ax, G, ay, H, az, I, aA, J, aB, K, aC int32
	var L, aD, N, aE, O, aF, P, aG, Q, aH, R, aI, S, aJ, T, aK int32
	var U, aL, V, aM, k, aN, W, l, aO, aP, X, aQ, aR int32
	c = 0
	n = l0 + 80
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2361(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	o = l0 + 220
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn2361(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	p = l0 + 224
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2361(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	q = l0 + 216
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2361(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	d = l0 + 96
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac < 1 {
	} else {
		r = 0
		e = c
		for {
			ad = *(*int32)(unsafe.Add(a, uint32(l0+100)))
			ae = *(*int32)(unsafe.Add(a, uint32(ad+e)))
			Fn2361(m, ae)
			a = m.M
			s = r + 1
			af = *(*int32)(unsafe.Add(a, uint32(d)))
			if s < af {
				r = s
				e = e + 4
				continue
			}
			break
			break
		}
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	Fn2361(m, ag)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	f = l0 + 112
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah < 1 {
	} else {
		t = 0
		u = t
		g = t
		for {
			ai = *(*int32)(unsafe.Add(a, uint32(l0+116)))
			aj = *(*int32)(unsafe.Add(a, uint32(ai+g)))
			Fn2361(m, aj)
			a = m.M
			v = u + 1
			ak = *(*int32)(unsafe.Add(a, uint32(f)))
			if v < ak {
				u = v
				g = g + 4
				continue
			}
			break
			break
		}
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	Fn2361(m, al)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	h = l0 + 104
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am < 1 {
	} else {
		w = 0
		x = w
		i = w
		for {
			an = *(*int32)(unsafe.Add(a, uint32(l0+108)))
			ao = *(*int32)(unsafe.Add(a, uint32(an+i)))
			Fn2361(m, ao)
			a = m.M
			y = x + 1
			ap = *(*int32)(unsafe.Add(a, uint32(h)))
			if y < ap {
				x = y
				i = i + 4
				continue
			}
			break
			break
		}
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	Fn2361(m, aq)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	z = l0 + 236
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar < 1 {
	} else {
		A = 0
		B = A
		j = A
		for {
			as = *(*int32)(unsafe.Add(a, uint32(l0+240)))
			at = *(*int32)(unsafe.Add(a, uint32(as+j)))
			Fn2361(m, at)
			a = m.M
			C = B + 1
			au = *(*int32)(unsafe.Add(a, uint32(z)))
			if C < au {
				B = C
				j = j + 4
				continue
			}
			break
			break
		}
	}
	D = l0 + 240
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn2361(m, av)
	a = m.M
	b = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+232))) = 0
	E = l0 + 244
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn2361(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	F = l0 + 248
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn2361(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	G = l0 + 252
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn2361(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	H = l0 + 256
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn2361(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = b
	I = l0 + 260
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn2361(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	J = l0 + 264
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn2361(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	K = l0 + 268
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn2361(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	L = l0 + 228
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn2361(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = b
	N = l0 + 288
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn2361(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	O = l0 + 72
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn2361(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	P = l0 + 76
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn2361(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = b
	Q = l0 + 172
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn2361(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = b
	R = l0 + 176
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn2361(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	S = l0 + 276
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn2361(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = b
	T = l0 + 280
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn2361(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = b
	U = l0 + 284
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn2361(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = b
	V = l0 + 180
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn2361(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	k = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN < 1 {
	} else {
		W = 0
		l = b
		for {
			aO = *(*int32)(unsafe.Add(a, uint32(l0+92)))
			aP = *(*int32)(unsafe.Add(a, uint32(aO+l)))
			Fn2361(m, aP)
			a = m.M
			X = W + 1
			aQ = *(*int32)(unsafe.Add(a, uint32(k)))
			if X < aQ {
				W = X
				l = l + 4
				continue
			}
			break
			break
		}
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	Fn2361(m, aR)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	return
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, E, q, ax, ay, h, az, aA, aB, aC, aD, aE int32
	var aF, F, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, G, H, aP, I int32
	var aQ, r, aR, aS, aT, J, K, f, aU, z, aV, g, i, L, s, j int32
	var aW, aX, N, O, P, aY, aZ, a0, Q, R, S, T, U, a1, a2, V int32
	var a3, a4, W, a5, a6, a7, e, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, X, Y, bm, bn, bo, Z, bp, d, bq, t, br int32
	var bs, bt, bu, bv, aa, ab, ac, bw, bx, by, bz, bA, bB, bC, k, ad int32
	var bD, A, B, ae, bE, C, u, bF, af, D, bG, bH, ag, l, n, o int32
	var p, ah, ai, v, w, x, y, bI, bJ, bK, aj, bL, ak, al, bM, am int32
	var an, bN, bO, ao, bP int32
	var bQ, bR, ap, aq, ar, as int64
	_, _ = bF, bK
	at = m.G0
	b = at - 32
	m.G0 = b
	au = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if au != 0 {
		goto e
	}
	av = 0
	aw = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(aw)
	E = 16
	q = b + E
	ax = 20243040
	ay = m.G0
	h = ay - E
	m.G0 = h
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
	aB = *(*int32)(unsafe.Add(a, _consts[55]))
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	if aD == av {
		goto j
	}
	base.MemoryCopy(m, ax, int32(17302736), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[58])) = 8750607829840520312
j:
	Fn4887(m, h, 20252344)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		goto k
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bR
l:
	m.G0 = h + 16
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 32
	return
e:
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if aJ != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16787875
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16865716
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[54])) = aA
	*(*int32)(unsafe.Add(a, _consts[55])) = aB
	*(*int32)(unsafe.Add(a, _consts[56])) = aC
	Fn4688(m, 20248856)
	a = m.M
	aF = Fn5115(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[53])) = az
	*(*int32)(unsafe.Add(a, _consts[60])) = aF
	*(*int32)(unsafe.Add(a, _consts[57])) = 1
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = ap
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ap
	goto l
m:
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = aK
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4757(m, b+16, c, b+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	v = aL
	w = aM
	x = aN
	y = aO
b:
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	if bI != 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if bJ != 0 {
		goto q
	}
	Fn3722(m, c)
	a = m.M
q:
	Fn4268(m, c)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	aj = 8
	bL = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	*(*int32)(unsafe.Add(a, _consts[6])) = bL
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	ak = c + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al&aj != 0 {
		ao = al
		goto r
	}
	bM = 0
	am = *(*int32)(unsafe.Add(a, _consts[62]))
	if am == bM {
		goto s
	}
	an = am + 16
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bN & -9
s:
	*(*int32)(unsafe.Add(a, _consts[62])) = c
	bO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = bO | 8
r:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ao | 16
	bP = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if bP == 0 {
		goto f
	}
	Fn4010(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(G+3664))) = l3
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(H+3672))) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63]))) = 955
	if c == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if aP == 0 {
		goto u
	}
	Fn4009(m, c)
	a = m.M
u:
	I = c + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ & -17
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = r
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	aR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4269(m, aR, c, r)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	J = aS
v:
	K = 16
	f = b + K
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = aU + 4136
	aV = m.G0
	g = aV - K
	m.G0 = g
	Fn4467(m, z)
	a = m.M
	i = 17280724
w:
	L = *(*int32)(unsafe.Add(a, uint32(i+-32)))
	s = J + 4136 + L
	j = z + L
	aW = *(*int32)(unsafe.Add(a, uint32(i+-28)))
	switch aW {
	default:
	case 2:
		goto x
	case 4, 5, 6, 7, 8, 9:
		goto y
	case 10, 11:
		goto z
	case 12:
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 != 0 {
		i = i + 36
		goto w
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(f))) = aq
g:
	m.G0 = g + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = a5
	n = a6
	o = a7
	p = W
d:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai == ah {
		v = l
		w = n
		x = o
		y = p
		goto b
	}
	Fn4762(m, ai)
	a = m.M
	v = l
	w = n
	x = o
	y = p
	goto b
t:
	aT = *(*int32)(unsafe.Add(a, _consts[64]))
	J = aT
	goto v
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2361(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	goto c
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a1 = Fn4462(m, j, s, 0)
	a = m.M
	if -1 < a1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16783067
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto g
z:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = 0
	Fn4718(m, g, z, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == O {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = aY
	S = aZ
	T = a0
	U = P
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	goto g
x:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	goto c
C:
	if N == 0 {
		V = 0
		goto h
	}
	Q = Fn2366(m, N)
	a = m.M
	if Q != 0 {
		V = Q
		goto h
	}
	R = 0
	S = 16952822
	T = 16902907
	U = 1
	goto D
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = a9 | 32
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bb == 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = bc | 32768
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bd == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = be | 65536
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if bf == 0 {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = bg | 1024
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if bh == 0 {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = bi | 2048
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if bj == 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = bk | 256
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	if uint32(bl) <= 2 {
		goto L
	}
	l = 0
	n = 16912087
	o = 16839014
	p = 1
	goto d
E:
	ba = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ba != 0 {
		goto F
	}
	l = 0
	n = 16844781
	o = 16839014
	p = 1
	goto d
L:
	X = b + 16
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(X))) = ar
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
		*(*int32)(unsafe.Add(a, uint32(l0))) = Y
		goto a
	}
	Z = 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn4780(m, bp, Z)
	a = m.M
	if d == 0 {
		l = 0
		n = 16952822
		o = 16865716
		p = Z
		goto d
	}
	bq = Fn5115(m)
	a = m.M
	t = d + 16
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br | 2
	*(*int32)(unsafe.Add(a, uint32(d+108))) = bq
	bs = *(*int32)(unsafe.Add(a, _consts[62]))
	if bs != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bt | 8
M:
	bu = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4264(m, bv)
	a = m.M
	Fn4816(m, d)
	a = m.M
	Fn4263(m, d, base.B2i32(bu == 2))
	a = m.M
	Fn4732(m, b+16, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 0 {
		ac = aa
		goto i
	}
	Fn4722(m, b+16, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab != 0 {
		ac = ab
		goto i
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	goto a
i:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != bA {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+56)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if bB != bC {
		goto O
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(k+3676))) = 1
	ad = 0
	Fn4725(m, d, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+3724))) = d
	bD = *(*int32)(unsafe.Add(a, uint32(d+108)))
	*(*int32)(unsafe.Add(a, uint32(k+3728))) = bD
	A = Fn4793(m, d)
	a = m.M
	if A == ad {
		goto P
	}
	B = A
Q:
	Fn4800(m, B)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ae != 0 {
		B = ae
		goto Q
	}
P:
	bE = *(*int32)(unsafe.Add(a, uint32(k+3720)))
	Fn4802(m, bE)
	a = m.M
	C = k + 20
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bF = base.B2i32(u == 1)
	if u == 1 {
		goto R
	}
	af = u
S:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(af)
	if u == 1 {
		goto T
	}
	Fn4611(m, C)
	a = m.M
T:
	Fn4794(m, A, 0)
	a = m.M
	D = d + 8
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn4416(m, bG)
	a = m.M
	Fn4727(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn4413(m, bH)
	a = m.M
	Fn4728(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn4815(m, ag)
	a = m.M
	Fn4762(m, ag)
	a = m.M
	v = bw
	w = bx
	x = by
	y = ac
	goto b
O:
	Fn4734(m, 16866278, 16921533)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn4734(m, 16866278, 16791515)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	af = 0
	goto S
p:
	Fn4734(m, 16899731, 16914460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn4734(m, 16899731, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bv, e, p, ar, as, bw, g, bx, by, bz, B, bA, at, au, av, aw int32
	var bB, W, X, ax, bC, C, ay, az, bD, aA, D, aB, aC, Y, bE, aD int32
	var bF, aE, h, bG, E, bH, aF, aG, bI, bJ, bK, bL, F, aH, bM, bN int32
	var bO, t, bP, b, Z, aI, bQ, bR, G, bS, aJ, aK, u, q, bT, aL int32
	var bU, aM, bV, bW, aa, ab, bX, aN, H, bY, bZ, c, ac, b0, b1, aO int32
	var aP, ad, I, aQ, ae, b2, J, K, aR, aS, k, af, b3, aT, b4, n int32
	var aU, L, N, b5, aV, b6, aW, aX, v, aY, b7, b8, ag, b9, ah, aZ int32
	var o, ca, ai, cb, cc, a0, a1, aj, O, P, a2, cd, r, d, a3, ce int32
	var cf, a4, cg, ch, w, ci, x, cj, a5, ak, a6, ck, cl, a7, a8, al int32
	var a9, ba, bb, cm, bc, cn, bd, co, cp, be, bf, cq, cr, bg, bh, am int32
	var an, bi, bj, y, Q, cs, z, bk, ct, bl, cu, i, ao, cv, cw, R int32
	var cx, cy, bm, cz, bn, cA, j, ap, cB, cC, S, cD, cE, cF, bo, f int32
	var T, bp, bq, U, cG, cH, aq, V, cI, br, bs, bt, A, s, cJ, bu int32
	var l int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bL, bN, bQ, bS, bT, b3, cj, cw, cy, cC, cE, cI, cJ
	bv = m.G0
	e = bv - 48
	m.G0 = e
	if l2 == 0 {
		goto l
	}
	if 1 < uint32(l3) {
		goto l
	}
	if l4 == 0 {
		as = l2
		goto G
	}
l:
	p = 0
	ar = Fn4244(m, l2, l3, p, l4, 20431796, p, 1, p, p, e)
	a = m.M
	if ar == p {
		l = p
		goto a
	}
	as = ar
G:
	if 1 <= l3 {
		goto H
	}
	h = 16384
m:
	bG = m.G0
	E = bG - 16
	m.G0 = E
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bH&2 != 0 {
		goto I
	}
	aG = 16917258
J:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = Fn4103(m, bK, aG, E)
	a = m.M
	F = bJ
K:
	m.G0 = E + 16
	if F != 0 {
		goto L
	}
	l = 0
a:
	m.G0 = e + 48
	return l
H:
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	g = Fn507(m, bw)
	a = m.M
	if g == 0 {
		goto M
	}
	if g != 0 {
		goto N
	}
	Fn4147(m, 16960771, 714)
	a = m.M
n:
	aA = -1
O:
	D = aA
o:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	if D != -1 {
		h = D
		goto m
	}
M:
	Y = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aD == Y {
		aE = Y
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bF
P:
	if aE != 0 {
		l = Y
		goto a
	}
	h = -1
	goto m
N:
	bx = *(*int32)(unsafe.Add(a, uint32(g+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&1 == 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bz, 16951298)
		a = m.M
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(B)) {
		bA = *(*int32)(unsafe.Add(a, uint32(g+12)))
		D = bA * (1 - B&3)
		goto o
	}
	at = 3
	au = int32(uint32(B) >> (uint(at) % 32))
	av = B & at
	aw = au<<2 + g
	bB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	W = bB
	X = aw + 4
	ax = au + -1
Q:
	if 3 < uint32(W) {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	C = bC | W<<30
	ay = ax + -1
	if 0 < ay {
		W = C
		X = X + -4
		ax = ay
		goto Q
	}
	if C < 0 {
		goto R
	}
	D = C * (1 - av)
	goto o
i:
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bD, 16803312)
	a = m.M
	goto n
R:
	if uint32(av) < 2 {
		goto i
	}
	az = -2147483648
	if C == az {
		aA = az
		goto O
	}
	goto i
L:
	aH = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aH == 20198044 {
		goto q
	}
	bM = Fn2627(m, aH, 20198044)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = Fn4136(m)
	a = m.M
	t = 0
S:
	if 0 < h {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, bP, 16875773)
	a = m.M
	l = 0
	goto a
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aF != 0 {
		F = aF
		goto K
	}
	aG = 16923433
	goto J
q:
	bO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	t = bO
	goto S
T:
	b = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z != 0 {
		goto U
	}
	aI = 1
V:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	if Z != 0 {
		bQ = Fn4595(m, b, -1, 1)
		a = m.M
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+73))))
	if bR != 0 {
		goto W
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bS = base.B2i32(G == 1)
	if G == 1 {
		goto X
	}
	aJ = G
Y:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aJ)
	if G == 1 {
		goto r
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK&1 == 0 {
		goto s
	}
	u = aK
Z:
	if u&2 == 0 {
		goto aa
	}
	Fn4674(m, b, 1904, b)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, _consts[66]))
	l = bU
	goto a
U:
	aI = Z
	goto V
W:
	aM = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bW = Fn516(m, bV, e+4, aM)
	a = m.M
	if bW != -1 {
		goto ab
	}
	aa = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bX = base.B2i32(ab == 1)
	if ab == 1 {
		goto ac
	}
	aN = ab
ad:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	if bX == 0 {
		bs = aa
		goto t
	}
	l = aa
	goto a
X:
	aJ = 0
	goto Y
s:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto s
aa:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bT = base.B2i32(q == u&255)
	if q == u&255 {
		goto af
	}
	aL = q
ag:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	if q == u&255 {
		goto r
	}
	if q&1 != 0 {
		u = q
		goto Z
	}
	goto ae
af:
	aL = 0
	goto ag
t:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bt&1 == 0 {
		goto u
	}
	A = bt
ah:
	if A&2 == 0 {
		goto ai
	}
	Fn4674(m, b, 1904, b)
	a = m.M
aj:
	l = bs
	goto a
ab:
	H = l0 + 8
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn743(m, h, 0)
	a = m.M
	if c == 0 {
		f = aM
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ac == 0 {
		aO = c
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if b0 == 0 {
		goto ak
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	aP = b1
al:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bZ
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, ad)
	a = m.M
	I = Fn8095(m, H, 4)
	a = m.M
	if ad != 0 {
		goto am
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aN = aa
	goto ad
w:
	Fn515(m, e+4)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cI = base.B2i32(V == 1)
	if V == 1 {
		goto an
	}
	br = V
ao:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(br)
	if V == 1 {
		l = aq
		goto a
	}
	bs = aq
	goto t
b:
	if f == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if T == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto j
	}
	Fn2144(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	if cG != 0 {
		goto ap
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67]))) = 1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68]))) = f
aq:
	aq = 0
	goto w
v:
	aP = aO
	goto al
ak:
	aO = ac + 16
	goto v
ar:
	aQ = I + 5
	if 6 < uint32(aQ) {
		r = h
		d = I
		goto c
	}
	if int32(1)<<(uint(aQ)%32)&97 == 0 {
		r = h
		d = I
		goto c
	}
	ae = l0 + 24
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != 0 {
		r = h
		d = I
		goto c
	}
	J = h
	K = 1
as:
	aR = 16
	if uint32(K) < uint32(aR) {
		goto at
	}
	aS = aR
au:
	k = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[69])))
	if J^2147483647 < k {
		goto av
	}
	if k == 0 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if k < 0 {
		goto aw
	}
	if af^2147483647 < k {
		goto ax
	}
	n = af + k
ay:
	aU = 256
	L = c + aU
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		aV = aU
		goto az
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aV = b5
az:
	if n <= aV {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if b6 == 0 {
		v = n
		goto aA
	}
	aW = base.I32_div_s(n, int32(4))
	if aW^2147483647 < n {
		goto aB
	}
	aX = aW
aC:
	v = aX + n
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if N == 0 {
		goto aD
	}
	if aY == 0 {
		goto aE
	}
	b7 = Fn643(m, N, v)
	a = m.M
	if b7 == 0 {
		goto f
	}
	o = -1
d:
	if o == 0 {
		goto aF
	}
av:
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ca, 17512544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	f = c
	goto b
am:
	Fn4781(m, ad)
	a = m.M
	goto ar
c:
	a3 = e + 4
	if d != 1 {
		goto aG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ce == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 8
	cg = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+a4)))
	w = cf + cg - ch
	ci = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	x = *(*int32)(unsafe.Add(a, uint32(ci+a4)))
	if w <= x^2147483647 {
		goto aH
	}
	cj = Fn4137(m)
	a = m.M
	Q = -1
k:
	if 0 <= Q {
		goto aI
	}
	f = c
	goto b
aJ:
	r = P
	d = O
	goto c
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ai == 0 {
		a0 = c
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if cb == 0 {
		goto aK
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	a1 = cc
aL:
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a1 + J
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, aj)
	a = m.M
	O = Fn8095(m, H, 4)
	a = m.M
	if aj != 0 {
		goto aM
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aS = K
	goto au
y:
	o = 0
	goto d
aw:
	aT = af + k
	if -1 < aT {
		n = aT
		goto ay
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, b4, 16907595)
	a = m.M
	o = -1
	goto d
ax:
	b3 = Fn4137(m)
	a = m.M
	o = -1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = n
	goto y
aB:
	aX = 0
	goto aC
aD:
	if aY == 0 {
		goto aN
	}
	ag = Fn640(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	if ag != 0 {
		goto aO
	}
	o = -1
	goto d
aE:
	b8 = Fn779(m, L, v)
	a = m.M
	if b8 == 0 {
		goto f
	}
	o = -1
	goto d
B:
	base.MemoryCopy(m, aZ, c, int32(256))
	goto f
aN:
	ah = Fn740(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	if ah != 0 {
		goto aP
	}
	o = -1
	goto d
aO:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	aZ = b9
	goto B
aP:
	aZ = ah + 16
	goto B
A:
	a1 = a0
	goto aL
aK:
	a0 = ai + 16
	goto A
aQ:
	P = k + J
	a2 = O + 5
	if 6 < uint32(a2) {
		r = P
		d = O
		goto c
	}
	if int32(1)<<(uint(a2)%32)&97 == 0 {
		r = P
		d = O
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cd == 0 {
		J = P
		K = K + 1
		goto as
	}
	goto aJ
aM:
	Fn4781(m, aj)
	a = m.M
	goto aQ
aI:
	switch d + 5 {
	case 0, 5:
		goto C
	default:
	case 6:
		goto aR
	}
	bm = 32
	cz = *(*int32)(unsafe.Add(a, uint32(l0+bm)))
	bn = 16962445
	cA = m.G0
	j = cA - bm
	m.G0 = j
	if d == -6 {
		goto aS
	}
	ap = cz
aT:
	if ap != 0 {
		S = ap
		goto g
	}
	switch d + 5 {
	case 0:
		S = 16892430
		goto g
	default:
	case 2:
		goto aU
	case 3:
		goto aV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	cC = Fn4103(m, cB, 16859088, j)
	a = m.M
aW:
	m.G0 = j + 32
	f = c
	goto b
e:
	Q = y
	goto k
D:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	cr = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bg = Fn740(m, bf, cq+cr-bf)
	a = m.M
	if bg != 0 {
		goto aX
	}
	Q = -1
	goto k
E:
	co = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+8)))
	if cp != 0 {
		be = bd
		goto D
	}
	Q = 0
	goto k
aG:
	bc = l0 + 8
	cn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cn != 0 {
		be = bc
		goto D
	}
	bd = bc
	goto E
z:
	bd = l0 + 8
	goto E
aH:
	a5 = -1
	ak = Fn745(m, w+x)
	a = m.M
	if ak == 0 {
		y = a5
		goto e
	}
	a6 = Fn754(m, ak)
	a = m.M
	if x == 0 {
		goto aY
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	base.MemoryCopy(m, a6, ck+16, x)
aY:
	if w == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryCopy(m, a6+x, cl, w)
aZ:
	a7 = Fn785(m, ak)
	a = m.M
	if a7 == 0 {
		y = a5
		goto e
	}
	a8 = l0 + 64
	al = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	if ba != 0 {
		goto F
	}
	Fn2144(m, al)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	bb = l0 + 8
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cm + w
	goto z
aX:
	bh = l0 + 68
	am = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	an = 0
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		y = an
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	if bj != 0 {
		y = an
		goto e
	}
	Fn2144(m, am)
	a = m.M
	y = an
	goto e
C:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bo = Fn744(m, c, r-cF)
	a = m.M
	if bo != 0 {
		aq = bo
		goto w
	}
	f = 0
	goto b
aR:
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+72))) = uint16(cs)
	z = Fn8097(m, H)
	a = m.M
	if z == 0 {
		goto C
	}
	bk = 32
	ct = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	bl = 16887322
	cu = m.G0
	i = cu - bk
	m.G0 = i
	if z == -6 {
		goto a0
	}
	ao = ct
a1:
	if ao != 0 {
		R = ao
		goto h
	}
	switch z + 5 {
	case 0:
		R = 16892430
		goto h
	default:
	case 2:
		goto a2
	case 3:
		goto a3
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	cw = Fn4103(m, cv, 16859088, i)
	a = m.M
a4:
	m.G0 = i + 32
	f = c
	goto b
h:
	cx = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	cy = Fn4103(m, cx, 16855065, i+16)
	a = m.M
	goto a4
a0:
	ao = 16899531
	goto a1
a3:
	R = 16914299
	goto h
a2:
	R = 16962193
	goto h
g:
	cD = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	cE = Fn4103(m, cD, 16855065, j+16)
	a = m.M
	goto aW
aS:
	ap = 16899531
	goto aT
aV:
	S = 16914299
	goto g
aU:
	S = 16962193
	goto g
x:
	goto aq
ap:
	Fn2365(m, f)
	a = m.M
	goto x
an:
	br = 0
	goto ao
u:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	goto u
ai:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cJ = base.B2i32(s == A&255)
	if s == A&255 {
		goto a6
	}
	bu = s
a7:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bu)
	if s == A&255 {
		goto aj
	}
	if s&1 != 0 {
		A = s
		goto ah
	}
	goto a5
a6:
	bu = 0
	goto a7
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, e, bl, q, O, l, ah, r, P, bm, d, bn, bo, bp, s, bq int32
	var ai, aj, ak, al, br, Q, R, am, bs, t, an, ao, bt, ap, u, aq int32
	var ar, as, bu, at, bv, au, av, aw, ax, bw, v, bx, by, bz, w, ay int32
	var bA, az, bB, aA, S, bC, bD, x, bE, bF, bG, T, aB, bH, aC, bI int32
	var aD, h, i, bJ, bK, bL, U, bM, bN, bO, V, W, b, bP, bQ, bR int32
	var X, bS, bT, y, bU, aE, aF, bV, bW, f, bX, Y, z, bY, aG, aH int32
	var aI, A, aJ, aK, aL, aM, aN, bZ, b0, aO, b1, b2, aP, b3, aQ, B int32
	var aR, aS, b4, b5, aT, C, aU, aV, b6, b7, aW, b8, Z, D, b9, aX int32
	var ca, E, F, cb, cc, n, cd, aY, G, aa, aZ, a0, ab, H, ac, j int32
	var ce, cf, a1, cg, ch, ci, cj, k, ck, ad, g, cl, a2, a3, a4, I int32
	var ae, a5, o, cm, J, cn, a6, co, cp, cq, cr, cs, ct, cu, a7, cv int32
	var a8, cw, a9, K, ba, bb, cx, cy, bc, L, bd, be, p int32
	var c, bf, N, bg, af, cz, bh, bi, ag, bj, cA, cB, cC int64
	_, _, _, _, _, _, _, _, _, _, _ = bL, bO, bS, bW, bY, b7, b9, cd, cj, co, cs
	bk = m.G0
	e = bk - 32
	m.G0 = e
	if l3 == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	O = l2 + bl + -1
i:
	l = 0
	ah = Fn4244(m, l1, l2, l, l3, 20434172, 1, 3, l, l, e+20)
	a = m.M
	if ah == l {
		p = l
		goto a
	}
	r = ah
	P = O
v:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	d = Fn507(m, bm)
	a = m.M
	if d == 0 {
		goto w
	}
	if d != 0 {
		goto x
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	ap = -1
y:
	u = ap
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
	if u != -1 {
		av = u
		goto z
	}
w:
	as = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bu+88)))
	if at == as {
		au = as
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bv
A:
	if au != 0 {
		goto b
	}
	av = -1
z:
	aw = 1
	if P != 0 {
		goto B
	}
	V = 3
	W = aw
m:
	b = Fn2358(m, 36)
	a = m.M
	if b != 0 {
		goto C
	}
	af = -12
D:
	b7 = Fn5359(m, base.I32_wrap_i64(af), l0, af)
	a = m.M
b:
	p = 0
a:
	m.G0 = e + 32
	return p
u:
	q = l2 + -1
	if l1 == 0 {
		O = q
		goto i
	}
	if uint32(q) < 3 {
		r = l1
		P = q
		goto v
	}
	O = q
	goto i
x:
	bn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if bo&1 == 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bp, 16951298)
		a = m.M
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(s)) {
		bq = *(*int32)(unsafe.Add(a, uint32(d+12)))
		u = bq * (1 - s&3)
		goto k
	}
	ai = 3
	aj = int32(uint32(s) >> (uint(ai) % 32))
	ak = s & ai
	al = aj<<2 + d
	br = *(*int32)(unsafe.Add(a, uint32(al+8)))
	Q = br
	R = al + 4
	am = aj + -1
E:
	if 3 < uint32(Q) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	t = bs | Q<<30
	an = am + -1
	if 0 < an {
		Q = t
		R = R + -4
		am = an
		goto E
	}
	if t < 0 {
		goto F
	}
	u = t * (1 - ak)
	goto k
e:
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bt, 16803312)
	a = m.M
	goto j
F:
	if uint32(ak) < 2 {
		goto e
	}
	ao = -2147483648
	if t == ao {
		ap = ao
		goto y
	}
	goto e
B:
	ax = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ax == 0 {
		S = -1
		goto G
	}
	bw = m.G0
	v = bw - 16
	m.G0 = v
	bx = Fn1653(m, ax, v+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if by == 0 {
		w = bx
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bz, 16791302)
	a = m.M
	w = -1
H:
	m.G0 = v + 16
	if w != -1 {
		goto I
	}
	ay = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bA+88)))
	if az == ay {
		aA = ay
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bB
J:
	if aA != 0 {
		goto b
	}
I:
	if P == 1 {
		h = w
		i = -1
		goto n
	}
	S = w
G:
	bC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bD = m.G0
	x = bD - 16
	m.G0 = x
	bE = Fn1653(m, bC, x+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bF == 0 {
		T = bE
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bG, 16791302)
	a = m.M
	T = -1
K:
	m.G0 = x + 16
	if T != -1 {
		h = S
		i = T
		goto n
	}
	aB = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if aC == aB {
		aD = aB
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bI
L:
	if aD != 0 {
		goto b
	}
	h = S
	i = -1
n:
	if 0 <= h {
		goto M
	}
	U = 3
N:
	if i < 0 {
		V = U
		W = aw
		goto m
	}
	if 2 <= uint32(i) {
		goto O
	}
	V = U
	W = i
	goto m
M:
	if uint32(h+-1) < 3 {
		U = h
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	bL = Fn4103(m, bK, 16957022, e+16)
	a = m.M
	p = bJ
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[23]))
	bO = Fn4103(m, bN, 16957093, e)
	a = m.M
	p = bM
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW
	b8 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	cz = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = cz + 1
	Z = *(*int32)(unsafe.Add(a, _consts[72]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	b9 = base.B2i32(D == 1)
	if D == 1 {
		goto Q
	}
	aX = D
R:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aX)
	if D == 1 {
		goto S
	}
	Fn4611(m, Z)
	a = m.M
S:
	if 1029 < uint64(c+5) {
		goto T
	}
	j = base.I32_wrap_i64(c)<<4 + 20252432
c:
	if j != 0 {
		p = j
		goto a
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = cf + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ce
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[72]))
	cj = Fn5125(m, ci, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	if k == ch {
		goto o
	}
	cA = *(*int64)(unsafe.Add(a, uint32(k+8)))
	if cA == c {
		goto U
	}
	ad = k
V:
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	if g == 0 {
		goto o
	}
	cB = *(*int64)(unsafe.Add(a, uint32(g+8)))
	if cB == c {
		goto W
	}
	ad = g
	goto V
C:
	bP = *(*int32)(unsafe.Add(a, _consts[73]))
	if bP != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bQ != 0 {
		goto X
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(bR)
X:
	X = 20244208
	bS = Fn12477(m, X)
	a = m.M
	bT = Fn12478(m, X, 20130272)
	a = m.M
	if bT != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = X
p:
	y = Fn2358(m, 1)
	a = m.M
	if y == 0 {
		goto Y
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bU)
Y:
	if y != 0 {
		goto Z
	}
	bg = -12
aa:
	Fn2361(m, b)
	a = m.M
	af = bg
	goto D
Z:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_extend_i32_u(V)<<32 | base.I64_extend_i32_u(W)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	aF = b + 8
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	bV = *(*int32)(unsafe.Add(a, _consts[72]))
	bW = Fn4595(m, bV, -1, 0)
	a = m.M
	c = *(*int64)(unsafe.Add(a, _consts[76]))
	if 0 <= c {
		goto ab
	}
	bf = -1
ac:
	bX = 0
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bY = base.B2i32(z == 1)
	if z == 1 {
		goto ad
	}
	aG = z
ae:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aG)
	if z == 1 {
		goto af
	}
	Fn4611(m, Y)
	a = m.M
af:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aI == aH {
		goto ag
	}
	A = aI
ah:
	aJ = A + 16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	aM = A + 8
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == aL {
		goto ai
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = b0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ
	b2 = Fn4035(m, aN, 1)
	a = m.M
	if -1 < b2 {
		goto d
	}
	aP = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = b3 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if B == aP {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, B)
	a = m.M
d:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = b5 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b1
	if C == b4 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto f
	}
	Fn2144(m, C)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
ai:
	Fn2361(m, A)
	a = m.M
	if aK != 0 {
		A = aK
		goto ah
	}
ag:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn2361(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	bg = bf
	goto aa
ab:
	*(*int64)(unsafe.Add(a, _consts[76])) = c + 1
	f = Fn2358(m, 24)
	a = m.M
	if f != 0 {
		goto P
	}
	bf = -12
	goto ac
ad:
	aG = bX
	goto ae
Q:
	aX = aW
	goto R
T:
	if 2147483646 < uint64(c+1073741823) {
		goto aj
	}
	ca = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	if F == ca {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18]))) = cc + -1
	Fn2197(m, F)
	a = m.M
	G = F
al:
	aa = base.I32_wrap_i64(c)
	aZ = aa >> 31
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aa ^ aZ - aZ
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(G+a0))) = int32(uint32(aa)>>30)&2 | a0
	j = G
	goto c
aj:
	bh = c >> 63
	bi = c ^ bh - bh
	if uint64(bi) < 1152921504606846976 {
		goto am
	}
	ab = 3
an:
	H = Fn1646(m, ab)
	a = m.M
	if H != 0 {
		goto ao
	}
	j = 0
	goto c
ak:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		cd = Fn4137(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aY + 1
ap:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	G = n
	goto al
ao:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ab<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	ac = H + 12
	ag = bi
aq:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(ag) & 1073741823
	bj = int64(uint64(ag) >> 30)
	if bj != 0 {
		ac = ac + 4
		ag = bj
		goto aq
	}
	j = H
	goto c
am:
	ab = 2
	goto an
q:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = cy + 88
	L = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg
	if L == cx {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto g
	}
	Fn2144(m, L)
	a = m.M
g:
	goto b
r:
	cv = Fn5359(m, a7, l0, c)
	a = m.M
	if cv == 0 {
		goto q
	}
	a8 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = cw + 88
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	if K == a8 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	Fn2144(m, K)
	a = m.M
h:
	goto q
s:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = ae
	cC = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = cC + -1
	a5 = I + 20
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ae
	Fn2361(m, I)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn5124(m, cm)
	a = m.M
	J = o + 4
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = 1
	co = Fn5125(m, cn, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ae
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn5124(m, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if cq < a6 {
		goto ar
	}
as:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	cs = Fn5125(m, cr, 1)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn5124(m, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < cu {
		goto as
	}
ar:
	Fn5376(m, o)
	a = m.M
	a7 = 0
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2
	I = g
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[70])) = a4
	I = a3
	goto s
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if g != k {
		goto at
	}
	a3 = g
	a4 = a2
	goto t
o:
	cl = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn5124(m, cl)
	a = m.M
	a7 = -14
	goto r
U:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = k
	a4 = ck
	goto t
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, c, aH, aI, L, aJ, aK, N, w, aL, l, O, P, aM, Q, aN int32
	var x, aO, R, aP, n, o, aQ, aR, i, aS, S, p, T, g, aT, j int32
	var U, V, W, aU, aV, X, aW, Y, aX, Z, aY, aa, q, ab, ac, ad int32
	var r, ae, af, y, aZ, a0, a1, z, A, ag, ah, ai, aj, d, a2, s int32
	var t, a3, a4, k, a5, ak, u, al, am, h, a6, an, ao, B, C, ap int32
	var e, a7, aq, ar, as, f, at, D, au, E, av, aw, F, ax, ay, a8 int32
	var a9, G, az, H, aA, ba, aB, I, bb, bc, bd, J, v, K, aC, aD int32
	var aE, aF, b int32
	_, _, _ = aS, a5, a6
	aG = m.G0
	c = aG - 16
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	L = aH - aI
	if L < 1 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aK = m.G0
	N = 16
	w = aK - N
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn868(m, aL, aJ, 16890720, c)
	a = m.M
	m.G0 = w + N
	if l != 0 {
		goto m
	}
	b = -1
a:
	m.G0 = c + 16
	return b
f:
	Q = -1
	if l2 != Q {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	x = Fn849(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if x != 0 {
		aB = x
		goto g
	}
	b = Q
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto h
	}
	Fn2144(m, l)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = aM
	goto f
i:
	Fn2144(m, aE)
	a = m.M
	b = aF
	goto a
g:
	I = l1 + 36
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		goto o
	}
	Fn515(m, I)
	a = m.M
o:
	bc = Fn516(m, aB, I, 8)
	a = m.M
	if 0 <= bc {
		goto p
	}
	v = -1
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		b = v
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		b = v
		goto a
	}
	aE = K
	aF = v
	goto i
n:
	if 131071 < uint32(l2) {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if aO == 0 {
		goto b
	}
	R = -1
	aP = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if o == aP {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aR + -1
	Fn2197(m, o)
	a = m.M
	p = o
s:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 131072
	T = 8
	*(*int32)(unsafe.Add(a, uint32(p+T))) = T
	g = p
t:
	if g == 0 {
		b = R
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	j = Fn862(m, aT, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	if j != 0 {
		goto u
	}
	W = 0
	aU = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if X == W {
		Y = W
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aW
v:
	aX = Fn4118(m, Y, aU)
	a = m.M
	if aX == 0 {
		b = R
		goto a
	}
	Z = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aY + 88
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if q == Z {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	ad = l1 + 120
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, r)
	a = m.M
b:
	ai = -1
	aj = 1048576
	if uint32(l2) < uint32(aj) {
		goto w
	}
	d = aj
x:
	if 1029 < uint32(d+5) {
		goto y
	}
	e = d<<4 + 20252432
c:
	if e == 0 {
		b = ai
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	aq = Fn862(m, a7, e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	if aq == 0 {
		b = ai
		goto a
	}
	f = d
z:
	if l2 <= f {
		goto A
	}
	at = -1
	D = c + 12
	au = l2 - f
	if f < au {
		goto B
	}
	E = au
C:
	av = E + f
	aw = Fn779(m, D, av)
	a = m.M
	if -1 < aw {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, F)
	a = m.M
e:
	if aw < 0 {
		b = at
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = Fn5695(m, l0, l1, a8+f+16, E)
	a = m.M
	if -1 < a9 {
		f = av
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		b = at
		goto a
	}
	H = -1
	aA = az + H
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA == 0 {
		aE = G
		aF = H
		goto i
	}
	b = H
	goto a
r:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aS = Fn4137(m)
		a = m.M
		g = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = S + 1
D:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto s
u:
	y = l1 + 36
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aZ == 0 {
		goto E
	}
	Fn515(m, y)
	a = m.M
E:
	a0 = Fn516(m, j, y, 8)
	a = m.M
	if 0 <= a0 {
		goto F
	}
	A = -1
G:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto l
	}
	Fn2144(m, j)
	a = m.M
l:
	if 0 <= A {
		goto H
	}
	b = -1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(l1+80))) = a1
	z = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = z
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = z
	A = z
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = 0
	if uint32(A) < uint32(l2) {
		goto b
	}
	b = l2
	goto a
w:
	d = l2
	goto x
y:
	if 2147483646 < uint32(d+1073741823) {
		goto I
	}
	a2 = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	if t == a2 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))) = a4 + -1
	Fn2197(m, t)
	a = m.M
	u = t
K:
	al = d >> 31
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d ^ al - al
	am = 8
	*(*int32)(unsafe.Add(a, uint32(u+am))) = int32(uint32(d)>>30)&2 | am
	e = u
	goto c
I:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto L
	}
	a6 = Fn4137(m)
	a = m.M
	e = 0
	goto c
J:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		a5 = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ak + 1
M:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	u = k
	goto K
L:
	an = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ao + 1
N:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(d)>>30)&2 | 16
	B = h + 12
	C = d ^ an - an
O:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	ap = int32(uint32(C) >> 30)
	if ap != 0 {
		B = B + 4
		C = ap
		goto O
	}
	e = h
	goto c
A:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ba
	goto g
B:
	E = f
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(l1+80))) = bd
	J = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = J
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = J
	v = J
	goto q
}
func Fn5735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, b, aX, l, V, aY, n, aZ, A, a0, W, X, B, Y, Z, a1 int32
	var C, a2, aa, a3, a4, a5, a6, D, E, a7, a8, F, d, G, e, a9 int32
	var ba, ab, i, ac, bb, o, ad, ae, bc, p, af, H, ag, bd, ah, q int32
	var ai, be, f, I, j, bf, bg, bh, g, bi, bj, bk, bl, bm, r, bn int32
	var aj, ak, al, am, bo, J, K, an, bp, s, ao, ap, bq, aq, c, ar int32
	var br, as, bs, at, au, av, bt, t, bu, bv, bw, aw, bx, ax, k, by int32
	var bz, ay, az, L, aA, bA, aB, u, bB, aC, aD, aE, aF, N, aG, v int32
	var aH, bC, aI, aJ, aK, aL, aM, bD, O, h, P, aN, w, aO, aP, aQ int32
	var bE, bF, bG, x, y, Q, R, S, T, U, aR, z, aS, aT, aU, aV int32
	_, _, _, _, _ = a6, ba, bg, bB, bG
	aW = m.G0
	b = aW - 16
	m.G0 = b
	if l1 != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aX, 16948124)
	a = m.M
a:
	aV = -1
v:
	m.G0 = b + 16
	return aV
c:
	Q = l0 + 12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	if R == S {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T+-1 < 0 {
		goto x
	}
	U = T<<2 + R + -4
	aR = T
y:
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if z == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto d
	}
	Fn2144(m, z)
	a = m.M
d:
	aU = aR + -1
	if 0 < aU {
		U = U + -4
		aR = aU
		goto y
	}
x:
	Fn2365(m, R)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	aV = S
	goto v
u:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 20439860
	aY = m.G0
	n = aY - 16
	m.G0 = n
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aZ&2 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if A == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if a0 == V {
		D = A
		goto i
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(l+172)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X < 2 {
		goto h
	}
	B = W + 20
	Y = X + -1
A:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if a1&2 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(Z+448)))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C+44)))
	if a2 == V {
		D = C
		goto i
	}
j:
	aa = Y + -1
	if aa != 0 {
		B = B + 4
		Y = aa
		goto A
	}
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	a6 = Fn4103(m, a5, 16923199, n)
	a = m.M
	D = a4
i:
	m.G0 = n + 16
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+72)))
	if E != a8 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if 536870911 < uint32(d) {
		goto C
	}
	G = d << 2
	e = Fn2362(m, G)
	a = m.M
	if e != 0 {
		goto D
	}
C:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn1132(m, a9)
	a = m.M
	goto a
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if be&32 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 536870911 < uint32(f) {
		goto F
	}
	I = f << 2
	j = Fn2362(m, I)
	a = m.M
	if j != 0 {
		goto G
	}
F:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn1132(m, bf)
	a = m.M
	goto a
D:
	if G == 0 {
		goto H
	}
	base.MemoryFill(m, e, int32(0), G)
H:
	if d == 0 {
		x = 0
		y = e
		goto c
	}
	if d == 1 {
		ag = 0
		goto I
	}
	ab = F + 12
	i = 4
	ac = 0
J:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = *(*int32)(unsafe.Add(a, uint32(bb+i+-4)))
	if o == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
k:
	ae = e + i
	*(*int32)(unsafe.Add(a, uint32(ae+-4))) = o
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = *(*int32)(unsafe.Add(a, uint32(bc+i)))
	if p == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
l:
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	H = ac + 2
	if d&536870910 != H {
		i = i + 8
		ac = H
		goto J
	}
	if d&1 == 0 {
		x = d
		y = e
		goto c
	}
	ag = H
I:
	bd = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ah = ag << 2
	q = *(*int32)(unsafe.Add(a, uint32(bd+ah)))
	if q == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
m:
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = q
	x = d
	y = e
	goto c
E:
	bE = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int32)(unsafe.Add(a, _consts[7]))
	bG = Fn4103(m, bF, 16848469, b)
	a = m.M
	goto a
G:
	if I == 0 {
		goto n
	}
	base.MemoryFill(m, j, int32(0), I)
n:
	bh = Fn1785(m, l1, b+12, b+8, b+4, 0)
	a = m.M
	if bh == 0 {
		x = f
		y = j
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&1 != 0 {
		goto K
	}
	au = 16811398
	av = 20162216
L:
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn4116(m, bt, au)
	a = m.M
o:
	if f == 0 {
		goto a
	}
	P = f<<2 + j + -4
	aN = f
M:
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	if w == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	aQ = aN + -1
	if aQ != 0 {
		P = P + -4
		aN = aQ
		goto M
	}
	Fn2365(m, j)
	a = m.M
	goto a
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bu) <= uint32(c) {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = bv
P:
	aG = c << 2
	v = *(*int32)(unsafe.Add(a, uint32(N+aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		aI = N
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aI = bC
Q:
	*(*int32)(unsafe.Add(a, uint32(aI+aG))) = t
	if v == 0 {
		goto R
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		O = aJ
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		O = aJ
		goto f
	}
	Fn2144(m, v)
	a = m.M
	h = 0
b:
	if -1 < h {
		goto n
	}
	goto o
K:
	if g != 0 {
		goto S
	}
	Fn4147(m, 16960771, 714)
	a = m.M
p:
	aq = -1
T:
	c = aq
q:
	if c != -1 {
		goto U
	}
	ar = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if as == ar {
		at = ar
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bs
V:
	if at != 0 {
		goto o
	}
W:
	au = 17005787
	av = 20162240
	goto L
U:
	if -1 < c {
		goto N
	}
	goto W
S:
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == 0 {
		bm = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bm, 16951298)
		a = m.M
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(r)) {
		bn = *(*int32)(unsafe.Add(a, uint32(g+12)))
		c = bn * (1 - r&3)
		goto q
	}
	aj = 3
	ak = int32(uint32(r) >> (uint(aj) % 32))
	al = r & aj
	am = ak<<2 + g
	bo = *(*int32)(unsafe.Add(a, uint32(am+8)))
	J = bo
	K = am + 4
	an = ak + -1
X:
	if 3 < uint32(J) {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	s = bp | J<<30
	ao = an + -1
	if 0 < ao {
		J = s
		K = K + -4
		an = ao
		goto X
	}
	if s < 0 {
		goto Y
	}
	c = s * (1 - al)
	goto q
g:
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bq, 16803312)
	a = m.M
	goto p
Y:
	if uint32(al) < 2 {
		goto g
	}
	ap = -2147483648
	if s == ap {
		aq = ap
		goto T
	}
	goto g
O:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) <= uint32(bw<<1) {
		goto Z
	}
	aw = l0 + 24
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bx != 0 {
		goto r
	}
	ax = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto r
	}
	h = -1
	goto b
Z:
	L = c << 1
	if 536870911 < uint32(L) {
		goto aa
	}
	aA = l0 + 12
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c << 3
	u = Fn2364(m, bA, aB)
	a = m.M
	if u != 0 {
		goto ab
	}
aa:
	bB = Fn4137(m)
	a = m.M
	h = -1
	goto b
r:
	k = Fn1651(m, c)
	a = m.M
	if k == 0 {
		h = -1
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bz = Fn1807(m, by, k, t)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto s
	}
	Fn2144(m, k)
	a = m.M
s:
	h = bz >> 31
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(aA))) = u
	aC = l0 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(L) <= uint32(aD) {
		goto t
	}
	aE = aD << 2
	aF = aB - aE
	if aF == 0 {
		goto t
	}
	base.MemoryFill(m, u+aE, int32(0), aF)
t:
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	N = u
	goto P
f:
	h = O
	goto b
R:
	aM = l0 + 20
	bD = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bD + 1
	O = 0
	goto f
}
func Fn5899(m *base.Module, l0 int32) {
	a := m.M
	var b, s, p, t, q, am, u, v, an, ao, ap, w, aq, ar, as, x int32
	var y, z, A, B, at, C, r, D, au, c, d, E, F, e, G, H int32
	var f, I, J, K, av, aw, L, N, O, g, P, Q, h, R, S, i int32
	var T, U, ax, V, j, W, X, k, Y, Z, l, aa, ab, ac, ad, ae int32
	var n, af, ag, ah, o, ai, aj, ay, ak, al int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(s)))
	if p == 0 {
	} else {
		t = -4
		q = l0 + t
		am = *(*int32)(unsafe.Add(a, uint32(q)))
		u = am & t
		*(*int32)(unsafe.Add(a, uint32(u))) = p
		v = p + 4
		an = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = an&3 | u
		ao = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = ao
		ap = *(*int32)(unsafe.Add(a, _consts[6]))
		w = ap + 3824
		aq = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = aq + -1
		ar = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = ar & 1
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if as == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if x == 0 {
	} else {
		Fn2365(m, x)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if y == 0 {
	} else {
		Fn2365(m, y)
		a = m.M
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if z == 0 {
	} else {
		Fn2365(m, z)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if A == 0 {
	} else {
		B = l0 + 24
		at = *(*int32)(unsafe.Add(a, uint32(B)))
		if at == 0 {
			L = A
		} else {
			C = 0
			r = C
			D = C
			for {
				au = *(*int32)(unsafe.Add(a, uint32(l0+96)))
				c = au + r
				if c == 0 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(c)))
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
					e = *(*int32)(unsafe.Add(a, uint32(c+4)))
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
					f = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
				}
				K = D + 1
				av = *(*int32)(unsafe.Add(a, uint32(B)))
				if uint32(K) < uint32(av) {
					r = r + 16
					D = K
					continue
				}
				break
				break
			}
			aw = *(*int32)(unsafe.Add(a, uint32(l0+96)))
			L = aw
		}
		Fn2365(m, L)
		a = m.M
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if N == 0 {
	} else {
		Fn2365(m, N)
		a = m.M
	}
	O = l0 + 48
	if O == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(O)))
		if g == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < P {
			} else {
				Q = P + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = Q
				if Q != 0 {
				} else {
					Fn2144(m, g)
					a = m.M
				}
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		if h == 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < R {
			} else {
				S = R + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = S
				if S != 0 {
				} else {
					Fn2144(m, h)
					a = m.M
				}
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		if i == 0 {
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(i)))
			if 1073741823 < T {
			} else {
				U = T + -1
				*(*int32)(unsafe.Add(a, uint32(i))) = U
				if U != 0 {
				} else {
					Fn2144(m, i)
					a = m.M
				}
			}
		}
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+92))))
	if ax != 0 {
	} else {
		V = l0 + 64
		if V == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(V)))
			if j == 0 {
			} else {
				W = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < W {
				} else {
					X = W + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = X
					if X != 0 {
					} else {
						Fn2144(m, j)
						a = m.M
					}
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			if k == 0 {
			} else {
				Y = *(*int32)(unsafe.Add(a, uint32(k)))
				if 1073741823 < Y {
				} else {
					Z = Y + -1
					*(*int32)(unsafe.Add(a, uint32(k))) = Z
					if Z != 0 {
					} else {
						Fn2144(m, k)
						a = m.M
					}
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			if l == 0 {
			} else {
				aa = *(*int32)(unsafe.Add(a, uint32(l)))
				if 1073741823 < aa {
				} else {
					ab = aa + -1
					*(*int32)(unsafe.Add(a, uint32(l))) = ab
					if ab != 0 {
					} else {
						Fn2144(m, l)
						a = m.M
					}
				}
			}
		}
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ac == 0 {
	} else {
		Fn2365(m, ac)
		a = m.M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ad == 0 {
	} else {
		Fn2365(m, ad)
		a = m.M
	}
	ae = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ag
			if ag != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ah = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ah))) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aj
			if aj != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
	} else {
		al = ak + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = al
		if al != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn6221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, d, ba, bb, Q, bc, R, bd, S, T, U, V, W, be, bf, s int32
	var bg, X, e, Y, bh, bi, bj, Z, aa, bk, t, bl, u, bm, ab, f int32
	var ac, bn, bo, bp, ad, ae, bq, v, br, w, bs, af, g, ag, bt, bu int32
	var bv, ah, ai, bw, x, bx, y, by, aj, h, ak, bz, bA, bB, al, am int32
	var bC, z, an, ao, ap, J, bD, b, A, bE, bF, bG, c, aq, bH, bI int32
	var B, K, bJ, ar, C, as, at, bK, bL, bM, au, j, av, aw, ax, bN int32
	var bO, p, ay, az, aA, bP, L, aB, i, q, aC, aD, k, aE, aF, aG int32
	var aH, bQ, aI, aJ, l, bR, aK, aL, bS, bT, bU, D, N, bV, aM, E int32
	var aN, aO, bW, bX, bY, aP, aQ, aR, aS, bZ, aT, b0, aU, b1, b2, aV int32
	var O, b3, n, aW, b4, b5, o, b6, F, aX, b7, b8, b9, ca, G, P int32
	var aY, aZ, r, a0, a1, a2, cb, a3, H, a4, a5, cc, cd, a6, I, a7 int32
	var a8 int32
	_, _ = bQ, ca
	a9 = m.G0
	d = a9 - 32
	m.G0 = d
	ba = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	if bb == 0 {
		goto a
	}
	Q = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if R == Q {
		S = Q
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = bd
B:
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if T == 0 {
		goto n
	}
	U = l0 + 40
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto n
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	be = Fn6206(m, l0, T, V)
	a = m.M
	if be < W {
		goto a
	}
n:
	bf = m.G0
	s = bf - 16
	m.G0 = s
	if l1 != 0 {
		goto C
	}
	e = 20198636
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Y == 0 {
		t = e
		goto f
	}
	bh = Fn1799(m, Y, e, s+12)
	a = m.M
	if bh != 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bj = Fn1807(m, bi, e, e)
	a = m.M
	if bj == 0 {
		t = e
		goto f
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bk
f:
	m.G0 = s + 16
	bl = m.G0
	u = bl - 16
	m.G0 = u
	if l2 != 0 {
		goto F
	}
	f = 20198636
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ac == 0 {
		v = f
		goto g
	}
	bn = Fn1799(m, ac, f, u+12)
	a = m.M
	if bn != 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = Fn1807(m, bo, f, f)
	a = m.M
	if bp == 0 {
		v = f
		goto g
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bq
g:
	m.G0 = u + 16
	br = m.G0
	w = br - 16
	m.G0 = w
	if l3 != 0 {
		goto I
	}
	g = 20198636
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ag == 0 {
		x = g
		goto h
	}
	bt = Fn1799(m, ag, g, w+12)
	a = m.M
	if bt != 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = Fn1807(m, bu, g, g)
	a = m.M
	if bv == 0 {
		x = g
		goto h
	}
K:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bw
h:
	m.G0 = w + 16
	bx = m.G0
	y = bx - 16
	m.G0 = y
	if l4 != 0 {
		goto L
	}
	h = 20198636
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		z = h
		goto i
	}
	bz = Fn1799(m, ak, h, y+12)
	a = m.M
	if bz != 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bB = Fn1807(m, bA, h, h)
	a = m.M
	if bB == 0 {
		z = h
		goto i
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, h)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bC
i:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	an = 17037717
	ao = 16
	ap = d + ao
	J = 0
	bD = m.G0
	b = bD - ao
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	A = Fn4648(m, an, J)
	a = m.M
	if A < J {
		c = J
		goto j
	}
	if A != 0 {
		goto O
	}
	c = 20198636
j:
	m.G0 = b + 16
	aq = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto P
	}
	if aq == 0 {
		goto s
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[77]))
	if bI == bH {
		goto s
	}
	B = 20453936
	K = 0
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = bJ + K
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(B+-28)))
	m.T0[bL].(func(*base.Module, int32, int32))(m, bK, 0)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if bM != 0 {
		B = B + 32
		K = K + 4
		goto Q
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2863
a:
	m.G0 = d + 32
	return
C:
	bg = Fn12685(m, l1)
	a = m.M
	X = Fn3123(m, l1, bg, 16798100)
	a = m.M
	if X != 0 {
		e = X
		goto D
	}
	t = 0
	goto f
F:
	bm = Fn12685(m, l2)
	a = m.M
	ab = Fn3123(m, l2, bm, 16798100)
	a = m.M
	if ab != 0 {
		f = ab
		goto G
	}
	v = 0
	goto g
I:
	bs = Fn12685(m, l3)
	a = m.M
	af = Fn3123(m, l3, bs, 16798100)
	a = m.M
	if af != 0 {
		g = af
		goto J
	}
	x = 0
	goto h
L:
	by = Fn12685(m, l4)
	a = m.M
	aj = Fn3123(m, l4, by, 16798100)
	a = m.M
	if aj != 0 {
		h = aj
		goto M
	}
	z = 0
	goto i
O:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	if A == 1 {
		bF = Fn4649(m, b+8, b+4)
		a = m.M
		c = bF
		goto j
	}
	bG = Fn4650(m, b+8, b+4, 0, A)
	a = m.M
	c = bG
	goto j
P:
	j = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	if j != 0 {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
S:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Fn860(m, bO, j, c, bN)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto t
	}
	Fn2144(m, j)
	a = m.M
t:
	if p != 0 {
		goto b
	}
	aA = 774
	bP = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn4110(m, L)
	a = m.M
	i = Fn1776(m)
	a = m.M
	if i == bP {
		goto c
	}
	q = Fn925(m, 16961100, 16894121, aA)
	a = m.M
	if q != 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	Fn4131(m, aB)
	a = m.M
U:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+520)))
	switch bR {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	if p != 0 {
		goto Z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bS == 0 {
		goto v
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[77]))
	if bU == bT {
		goto v
	}
	D = 20453936
	N = 0
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aM = bV + N
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	if E == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto l
	}
	Fn2144(m, E)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(D+-28)))
	m.T0[bX].(func(*base.Module, int32, int32))(m, bW, 0)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if bY != 0 {
		D = D + 32
		N = N + 4
		goto aa
	}
v:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aP == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aP+132))) = 2863
ab:
	goto a
T:
	k = Fn1402(m, L, q, i, 0)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto x
	}
	Fn2144(m, q)
	a = m.M
x:
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+20))) = aA
	Fn4100(m, L, aB)
	a = m.M
	bQ = Fn5136(m, k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto y
	}
	Fn2144(m, k)
	a = m.M
y:
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(l+520))) = 2
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l+304))) = 36
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l+520))) = 2
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l+304))) = 44
	goto b
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto z
	}
	Fn2144(m, p)
	a = m.M
z:
	aS = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(bZ+88)))
	if aT == aS {
		aU = aS
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b0
ac:
	if aU == 0 {
		goto a
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = b2 + 88
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = b1
	*(*int32)(unsafe.Add(a, uint32(d))) = 16894121
	b3 = m.G0
	n = b3 - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	aW = n + 12
	Fn2994(m, aW)
	a = m.M
	b4 = Fn3065(m, aW, 16911619, d)
	a = m.M
	if -1 < b4 {
		goto ad
	}
	Fn2998(m, n+12)
	a = m.M
	o = 0
ae:
	m.G0 = n + 48
	if o == 0 {
		goto af
	}
	b6 = m.G0
	F = b6 - 16
	m.G0 = F
	aX = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if b7&64 != 0 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = Fn4103(m, b9, 17046154, F)
	a = m.M
	r = -1
d:
	m.G0 = F + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	Fn2144(m, o)
	a = m.M
A:
	if -1 < r {
		goto e
	}
af:
	a2 = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cb + 88
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
	if H == a2 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto e
	}
	Fn2144(m, H)
	a = m.M
e:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = cd + 88
	I = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	if I == cc {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto m
	}
	Fn2144(m, I)
	a = m.M
m:
	goto a
ad:
	b5 = Fn3011(m, n+12)
	a = m.M
	o = b5
	goto ae
ag:
	G = Fn1146(m, O, o)
	a = m.M
	if G == 0 {
		r = -1
		goto d
	}
	P = 0
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		r = P
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		r = P
		goto d
	}
	Fn2144(m, G)
	a = m.M
	r = P
	goto d
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a2, d, a3, a4, N, a5, O, a6, P, Q, R, S, T, a7, a8, r int32
	var a9, U, e, V, ba, bb, bc, W, X, bd, s, be, t, bf, Y, f int32
	var Z, bg, bh, bi, aa, ab, bj, u, bk, v, bl, ac, g, ad, bm, bn int32
	var bo, ae, af, bp, w, ag, ah, ai, G, bq, b, x, br, bs, bt, c int32
	var aj, bu, bv, y, H, bw, ak, z, al, am, bx, by, bz, an, i, ao int32
	var ap, aq, bA, bB, o, ar, as, at, bC, I, au, h, p, av, aw, j int32
	var ax, ay, az, aA, bD, aB, aC, k, bE, aD, aE, bF, bG, bH, A, J int32
	var bI, aF, B, aG, aH, bJ, bK, bL, aI, aJ, aK, aL, bM, aM, bN, aN int32
	var bO, bP, aO, K, bQ, l, aP, bR, bS, n, bT, C, aQ, bU, bV, bW int32
	var bX, D, L, aR, aS, q, aT, aU, aV, bY, aW, E, aX, aY, bZ, b0 int32
	var aZ, F, a0, a1 int32
	_, _ = bD, bX
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+60)))
	if a4 == 0 {
		goto a
	}
	N = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if O == N {
		P = N
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = a6
z:
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Q == 0 {
		goto m
	}
	R = l0 + 40
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto m
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	a7 = Fn6206(m, l0, Q, S)
	a = m.M
	if a7 < T {
		goto a
	}
m:
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	if l1 != 0 {
		goto A
	}
	e = 20198636
B:
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if V == 0 {
		s = e
		goto f
	}
	ba = Fn1799(m, V, e, r+12)
	a = m.M
	if ba != 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = Fn1807(m, bb, e, e)
	a = m.M
	if bc == 0 {
		s = e
		goto f
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bd
f:
	m.G0 = r + 16
	be = m.G0
	t = be - 16
	m.G0 = t
	if l2 != 0 {
		goto D
	}
	f = 20198636
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Z == 0 {
		u = f
		goto g
	}
	bg = Fn1799(m, Z, f, t+12)
	a = m.M
	if bg != 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bi = Fn1807(m, bh, f, f)
	a = m.M
	if bi == 0 {
		u = f
		goto g
	}
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bj
g:
	m.G0 = t + 16
	bk = m.G0
	v = bk - 16
	m.G0 = v
	if l3 != 0 {
		goto G
	}
	g = 20198636
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ad == 0 {
		w = g
		goto h
	}
	bm = Fn1799(m, ad, g, v+12)
	a = m.M
	if bm != 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bo = Fn1807(m, bn, g, g)
	a = m.M
	if bo == 0 {
		w = g
		goto h
	}
I:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bp
h:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	ag = 17030219
	ah = 16
	ai = d + ah
	G = 0
	bq = m.G0
	b = bq - ah
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	x = Fn4648(m, ag, G)
	a = m.M
	if x < G {
		c = G
		goto i
	}
	if x != 0 {
		goto J
	}
	c = 20198636
i:
	m.G0 = b + 16
	aj = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto K
	}
	if aj == 0 {
		goto q
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[77]))
	if bv == bu {
		goto q
	}
	y = 20453936
	H = 0
L:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ak = bw + H
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(y+-28)))
	m.T0[by].(func(*base.Module, int32, int32))(m, bx, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if bz != 0 {
		y = y + 32
		H = H + 4
		goto L
	}
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an+132))) = 2863
a:
	m.G0 = d + 32
	return
A:
	a9 = Fn12685(m, l1)
	a = m.M
	U = Fn3123(m, l1, a9, 16798100)
	a = m.M
	if U != 0 {
		e = U
		goto B
	}
	s = 0
	goto f
D:
	bf = Fn12685(m, l2)
	a = m.M
	Y = Fn3123(m, l2, bf, 16798100)
	a = m.M
	if Y != 0 {
		f = Y
		goto E
	}
	u = 0
	goto g
G:
	bl = Fn12685(m, l3)
	a = m.M
	ac = Fn3123(m, l3, bl, 16798100)
	a = m.M
	if ac != 0 {
		g = ac
		goto H
	}
	w = 0
	goto h
J:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if x == 1 {
		bs = Fn4649(m, b+8, b+4)
		a = m.M
		c = bs
		goto i
	}
	bt = Fn4650(m, b+8, b+4, 0, x)
	a = m.M
	c = bt
	goto i
K:
	i = *(*int32)(unsafe.Add(a, uint32(aj+60)))
	if i != 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
N:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn860(m, bB, i, c, bA)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	if o != 0 {
		goto b
	}
	at = 835
	bC = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Fn4110(m, I)
	a = m.M
	h = Fn1776(m)
	a = m.M
	if h == bC {
		goto c
	}
	p = Fn925(m, 16961100, 16894142, at)
	a = m.M
	if p != 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	Fn4131(m, au)
	a = m.M
P:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k+520)))
	switch bE {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if o != 0 {
		goto U
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bF == 0 {
		goto t
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[77]))
	if bH == bG {
		goto t
	}
	A = 20453936
	J = 0
V:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aF = bI + J
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto k
	}
	Fn2144(m, B)
	a = m.M
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(A+-28)))
	m.T0[bK].(func(*base.Module, int32, int32))(m, bJ, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if bL != 0 {
		A = A + 32
		J = J + 4
		goto V
	}
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aI == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aI+132))) = 2863
W:
	goto a
O:
	j = Fn1402(m, I, p, h, 0)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	Fn2144(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto v
	}
	Fn2144(m, p)
	a = m.M
v:
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+20))) = at
	Fn4100(m, I, au)
	a = m.M
	bD = Fn5136(m, j)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto w
	}
	Fn2144(m, j)
	a = m.M
w:
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(k+520))) = 2
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(k+304))) = 36
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(k+520))) = 2
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(k+304))) = 44
	goto b
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto x
	}
	Fn2144(m, o)
	a = m.M
x:
	aL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aM == aL {
		aN = aL
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = bN
X:
	if aN == 0 {
		goto a
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = bP + 88
	K = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bO
	*(*int32)(unsafe.Add(a, uint32(d))) = 16894142
	bQ = m.G0
	l = bQ - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	aP = l + 12
	Fn2994(m, aP)
	a = m.M
	bR = Fn3065(m, aP, 16911619, d)
	a = m.M
	if -1 < bR {
		goto Y
	}
	Fn2998(m, l+12)
	a = m.M
	n = 0
Z:
	m.G0 = l + 48
	if n == 0 {
		goto aa
	}
	bT = m.G0
	C = bT - 16
	m.G0 = C
	aQ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if bU&64 != 0 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	bX = Fn4103(m, bW, 17046154, C)
	a = m.M
	q = -1
d:
	m.G0 = C + 16
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto y
	}
	Fn2144(m, n)
	a = m.M
y:
	if -1 < q {
		goto e
	}
aa:
	aV = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = bY + 88
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if E == aV {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
e:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = b0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	if F == bZ {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto l
	}
	Fn2144(m, F)
	a = m.M
l:
	goto a
Y:
	bS = Fn3011(m, l+12)
	a = m.M
	n = bS
	goto Z
ab:
	D = Fn1146(m, K, n)
	a = m.M
	if D == 0 {
		q = -1
		goto d
	}
	L = 0
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		q = L
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		q = L
		goto d
	}
	Fn2144(m, D)
	a = m.M
	q = L
	goto d
}
func Fn6318(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, u, v, c, w, x, y, d, z, A, B, e, C, D int32
	var E, f, F, G, H, g, I, J, K, h, L, N, O, i, P, Q int32
	var R, j, S, T, U, k, V, W, X, l, Y, Z, aa, n, ab, ac int32
	var ad, o, ae, af, ag, p, ah, ai, aj, q, ak, al, am, r, an, ao int32
	s = l0 + 72
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	v = l0 + 68
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	y = l0 + 64
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	B = l0 + 60
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = D
			if D != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	E = l0 + 56
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			if G != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	H = l0 + 52
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = J
			if J != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	K = l0 + 48
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = N
			if N != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	O = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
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
	R = l0 + 24
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(R))) = 0
		S = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = T
			if T != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	U = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = W
			if W != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	X = l0 + 20
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(X))) = 0
		Y = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = Z
			if Z != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	aa = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ac
			if ac != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ad = l0 + 44
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ad))) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = af
			if af != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ag = l0 + 40
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ai
			if ai != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	aj = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		ak = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = al
			if al != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	am = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(am))) = 0
		an = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ao
			if ao != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, H, o, aJ, A, I, J, B, X, p, C, Y, aK, Z, aa, K int32
	var ab, ac, L, r, N, ad, D, O, P, ae, Q, R, S, T, U, af int32
	var ag, ah, ai, V, aj, aL, ak, f, g, h, i, q, W, s, al, am int32
	var an, t, u, v, ao, w, x, ap, aq, ar, as, at, au, av, d, e int32
	var b, c, aM, aN, y, j, aw, ax, ay, E, az, aA, aB, k, aO, aP int32
	var z, l, aC, aD, aE, F, aF, aG, aH, n, G int32
	aI = m.G0
	H = aI - 32
	m.G0 = H
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	I = l1 + 16
	J = aJ + o
g:
	B = 0
	X = Fn4244(m, I, o, l2, B, 20457484, B, 1, B, B, H)
	a = m.M
	if X != 0 {
		p = X
		C = J
		goto h
	}
	G = -1
d:
	m.G0 = H + 32
	return G
h:
	if C != 0 {
		goto m
	}
	Y = l0 + 36
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 20198636
	aa = 0
	t = aK
	u = Z
	v = Z
	ao = Y
	w = aa
	x = aa
n:
	if t == 0 {
		d = u
		e = v
		b = w
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		d = u
		e = v
		b = w
		c = x
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		d = u
		e = v
		b = w
		c = x
		goto a
	}
	ar = t
	as = u
	at = v
	au = w
	av = x
o:
	Fn2144(m, ar)
	a = m.M
	d = as
	e = at
	b = au
	c = av
a:
	if d != 20198636 {
		y = d
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	y = aN
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if y == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = y
	if j == 0 {
		k = c
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		k = c
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay == 0 {
		aB = c
		goto i
	}
	k = c
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(k)
	if e != 20198636 {
		z = e
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	z = aP
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if z == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = z
	if l == 0 {
		n = b
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		n = b
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE == 0 {
		aH = b
		goto j
	}
	n = b
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+77))) = uint8(n)
	G = 0
	goto d
l:
	A = l1 + 16
	if A == 0 {
		I = A
		J = o
		goto g
	}
	if 2 <= uint32(o) {
		I = A
		J = o
		goto g
	}
	p = A
	C = o
	goto h
m:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K != 0 {
		goto v
	}
	L = C
	r = 20198636
w:
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if N != 0 {
		goto x
	}
	D = 20198636
	O = L
y:
	P = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if P != 0 {
		goto z
	}
	U = 20198636
	af = O
A:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ah == ag {
		aj = ag
		goto k
	}
	ai = 0
	V = Fn2163(m, ah)
	a = m.M
	if ai <= V {
		goto B
	}
	G = -1
	goto d
e:
	W = l0 + 36
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	if q == 20198636 {
		t = s
		u = f
		v = g
		ao = W
		w = h
		x = i
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
C:
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	if s == 0 {
		d = f
		e = g
		b = h
		c = i
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		d = f
		e = g
		b = h
		c = i
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		d = f
		e = g
		b = h
		c = i
		goto a
	}
	ar = s
	as = f
	at = g
	au = h
	av = i
	goto o
f:
	f = Q
	g = R
	h = 0
	i = S
	q = T
	goto e
v:
	ab = C + -1
	if ab != 0 {
		L = ab
		r = K
		goto w
	}
	ac = 20198636
	Q = ac
	R = ac
	S = 0
	T = K
	goto f
x:
	ad = L + -1
	if ad != 0 {
		D = N
		O = ad
		goto y
	}
	Q = N
	R = 20198636
	S = 0
	T = r
	goto f
z:
	ae = O + -1
	if ae != 0 {
		U = P
		af = ae
		goto A
	}
	Q = D
	R = P
	S = 0
	T = r
	goto f
k:
	aL = *(*int32)(unsafe.Add(a, uint32(p+16)))
	ak = Fn2163(m, aL)
	a = m.M
	if 0 <= ak {
		f = D
		g = U
		h = ak
		i = aj
		q = r
		goto e
	}
	G = -1
	goto d
B:
	if uint32(af) < 2 {
		f = D
		g = U
		h = ai
		i = V
		q = r
		goto e
	}
	aj = V
	goto k
i:
	Fn2144(m, j)
	a = m.M
	k = aB
	goto b
q:
	if j == 0 {
		k = 0
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = E
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		k = E
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		k = E
		goto b
	}
	aB = E
	goto i
j:
	Fn2144(m, l)
	a = m.M
	n = aH
	goto c
t:
	if l == 0 {
		n = 0
		goto c
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		n = F
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		n = F
		goto c
	}
	aH = F
	goto j
}
func Fn6325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, e, g, x, a6, y, a7, Q, a8, a9, ba, bb, bc, R, S, T int32
	var bd, d, U, V, W, X, be, bf, z, Y, bg, n, bh, Z, aa, A int32
	var ab, bi, p, q, bj, bk, ac, h, ad, ae, af, ag, ah, B, ai, bl int32
	var aj, bm, l, bn, ak, bo, al, C, bp, D, am, an, ao, E, ap, bq int32
	var F, br, bs, b, G, c, aq, r, ar, as, bt, i, bu, H, at, bv int32
	var bw, bx, by, bz, bA, au, av, aw, ax, bB, bC, s, t, ay, az, j int32
	var bD, bE, aA, I, f, bF, bG, bH, aB, aC, bI, aD, aE, bJ, bK, aF int32
	var u, aG, aH, J, aI, bL, bM, aJ, bN, aK, K, bO, bP, L, aL, bQ int32
	var aM, N, aN, aO, aP, aQ, O, aR, aS, aT, v, aU, aV, o, bR, w int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, P, k int32
	_, _ = bh, bz
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	x = l0 + 24
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a6 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y != 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+52)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a9 = Fn6333(m, a7, Q, x, Q+12, a8)
	a = m.M
	R = a9
w:
	S = 0
	if R < S {
		k = S
		goto a
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if T != 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+52)))
	d = Fn4220(m, bd)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = V + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 20198636
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = W + 1
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = X
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 20198636
	Fn4215(m, d)
	a = m.M
	if l2 == X {
		A = d
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if be != 20190240 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bf == 0 {
		A = d
		goto f
	}
B:
	z = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = z
	if z == 0 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Y {
		n = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	n = bg
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	*(*int32)(unsafe.Add(a, uint32(n+12))) = n + 16
	*(*int64)(unsafe.Add(a, uint32(n+4))) = 17179869184
	ab = d
E:
	b = ab
e:
	G = 0
	if b == G {
		k = G
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aq = l0 + 20
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if c == 20198636 {
		goto F
	}
	bt = m.G0
	i = bt - 16
	m.G0 = i
	bu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if bu != H {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if at == H {
		goto k
	}
	bv = Fn2627(m, at, H)
	a = m.M
	if bv != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	bz = Fn4103(m, by, 17051574, i)
	a = m.M
	j = -1
b:
	m.G0 = i + 16
	if 0 <= j {
		goto l
	}
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a0 {
		k = G
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = 0
	if a1 != 0 {
		k = a2
		goto a
	}
	a3 = b
	a4 = a2
H:
	Fn2144(m, a3)
	a = m.M
	P = a4
m:
	k = P
a:
	m.G0 = e + 32
	return k
v:
	ba = *(*int32)(unsafe.Add(a, uint32(g+52)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bc = Fn6333(m, ba, y, x, y+16, bb)
	a = m.M
	R = bc
	goto w
x:
	if l2 != 0 {
		goto I
	}
	bi = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	if q == bi {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40]))) = bk + -1
	Fn2197(m, q)
	a = m.M
	h = q
K:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = h + -4
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | bl&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ad
	aj = ae + 3824
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	l = h
L:
	if l != 0 {
		goto M
	}
	k = 0
	goto a
f:
	ab = A
	goto E
d:
	A = 0
	goto f
C:
	bh = Fn4137(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	E = 16
	ap = e + E
	bq = m.G0
	F = bq - E
	m.G0 = F
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ap
	bs = Fn875(m, br, ao, T, ap)
	a = m.M
	m.G0 = F + E
	b = bs
	goto e
M:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	bo = m.G0
	al = 16
	C = bo - al
	m.G0 = C
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	D = Fn875(m, bp, ak, bn, e)
	a = m.M
	m.G0 = C + al
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		b = D
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		b = D
		goto e
	}
	Fn2144(m, l)
	a = m.M
	b = D
	goto e
J:
	ac = Fn4220(m, 20190240)
	a = m.M
	if ac != 0 {
		h = ac
		goto K
	}
	Fn1777(m, 20193444)
	a = m.M
	l = 0
	goto L
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bF <= I {
		goto N
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&2 != 0 {
		goto O
	}
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	Fn4147(m, 16960581, 480)
	a = m.M
	J = -1
n:
	if J < 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
o:
	aL = l0 + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bQ + 1
	aM = l0 + 12
	N = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 1
P:
	*(*int32)(unsafe.Add(a, uint32(aM))) = b
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto p
	}
	Fn2144(m, N)
	a = m.M
p:
	aQ = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto q
	}
	Fn2144(m, O)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if v == 0 {
		P = b
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
R:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 1
S:
	o = Fn2574(m, v, b)
	a = m.M
	if o == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = Fn862(m, bR, o)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto r
	}
	Fn2144(m, o)
	a = m.M
r:
	if w == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		P = b
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		k = b
		goto a
	}
	a3 = w
	a4 = b
	goto H
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bD == 0 {
		goto T
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4116(m, bE, 16893654)
	a = m.M
	goto c
G:
	bC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	s = 0
	t = Fn873(m, bC, i+8, -2147483646, s)
	a = m.M
	if t != 0 {
		goto U
	}
	j = -1
	goto b
k:
	bA = Fn6308(m, c, 1)
	a = m.M
	if !(0 <= bA) {
		j = -1
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + 1
	bB = *(*int32)(unsafe.Add(a, uint32(av+12)))
	*(*int32)(unsafe.Add(a, uint32(bB+ax<<2))) = b
	j = 0
	goto b
U:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		j = s
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		j = s
		goto b
	}
	Fn2144(m, t)
	a = m.M
	j = s
	goto b
T:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto l
N:
	if c == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+84)))
	if bM&33554432 == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
X:
	bN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aK = f + 8
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bN <= K {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = K + 1
	bO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bO+K<<2))) = c
	L = 0
t:
	if L < 0 {
		goto c
	}
	goto o
O:
	bI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(I) < uint32(bI) {
		goto Z
	}
	if c == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	bJ = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bJ, 16929323)
	a = m.M
	J = -1
	goto n
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aF = bK + I<<2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	if u == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	J = 0
	goto n
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	L = -1
	goto t
Y:
	bP = Fn1566(m, f, c)
	a = m.M
	L = bP
	goto t
}
func Fn6409(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, h, x, P, Q, R, b, y, c, z, o, A, B, s, f, p int32
	var q, i, j, g, r, C, D, d, E, t, F, u, G, H, S, I int32
	var v, J, T, U, w, V, W, X, Y, k, l, Z, K, L, N, aa int32
	var n int32
	var e int64
	_, _ = Q, W
	O = m.G0
	h = O - 256
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x == 20198044 {
		goto c
	}
	P = Fn2627(m, x, 20198044)
	a = m.M
	if P != 0 {
		goto c
	}
	Q = Fn4136(m)
	a = m.M
	b = 0
f:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	c = Fn2363(m, y, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	z = -1
	if c == 0 {
		n = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17620736
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 17001806
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 17716400
	A = 40
	*(*int32)(unsafe.Add(a, uint32(c+A))) = 17708880
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 16787554
	*(*int32)(unsafe.Add(a, uint32(c+32))) = o
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 17700368
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16877942
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 17651856
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	B = 12
	*(*int32)(unsafe.Add(a, uint32(c+B))) = 16787505
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b+s))) = s
	f = Fn2363(m, s, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+B))) = f
	if f == o {
		n = z
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3061
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3062
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = e
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = 17001806
	q = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i+68))) = e
	*(*int32)(unsafe.Add(a, uint32(i+64))) = 3063
	*(*int64)(unsafe.Add(a, uint32(i+56))) = e
	*(*int32)(unsafe.Add(a, uint32(i+52))) = 3064
	*(*int64)(unsafe.Add(a, uint32(i+44))) = e
	*(*int32)(unsafe.Add(a, uint32(i+76))) = p
	*(*int32)(unsafe.Add(a, uint32(i+40))) = 16897524
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j+108))) = e
	*(*int32)(unsafe.Add(a, uint32(j+104))) = 3065
	*(*int64)(unsafe.Add(a, uint32(j+96))) = e
	*(*int32)(unsafe.Add(a, uint32(j+92))) = 3066
	*(*int64)(unsafe.Add(a, uint32(j+84))) = e
	*(*int32)(unsafe.Add(a, uint32(j+116))) = p
	*(*int32)(unsafe.Add(a, uint32(j+80))) = 17002675
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(g+152))) = 3067
	*(*int32)(unsafe.Add(a, uint32(g+148))) = 3068
	*(*int32)(unsafe.Add(a, uint32(g+144))) = 3069
	*(*int32)(unsafe.Add(a, uint32(g+140))) = 3070
	*(*int32)(unsafe.Add(a, uint32(g+136))) = 3071
	*(*int32)(unsafe.Add(a, uint32(g+132))) = 3072
	*(*int64)(unsafe.Add(a, uint32(g+124))) = e
	*(*int32)(unsafe.Add(a, uint32(g+156))) = p
	*(*int32)(unsafe.Add(a, uint32(g+120))) = 16781326
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r < 1 {
		goto d
	}
	C = r & 7
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < 8 {
		F = 0
		goto g
	}
	d = D
	E = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d+316))) = b
	*(*int32)(unsafe.Add(a, uint32(d+276))) = b
	*(*int32)(unsafe.Add(a, uint32(d+236))) = b
	*(*int32)(unsafe.Add(a, uint32(d+196))) = b
	*(*int32)(unsafe.Add(a, uint32(d+156))) = b
	*(*int32)(unsafe.Add(a, uint32(d+116))) = b
	*(*int32)(unsafe.Add(a, uint32(d+76))) = b
	*(*int32)(unsafe.Add(a, uint32(d+36))) = b
	t = E + 8
	if r&2147483640 != t {
		d = d + 320
		E = t
		goto h
	}
	if C == 0 {
		goto d
	}
	F = t
g:
	u = F*40 + D + 36
	G = C
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	H = G + -1
	if H != 0 {
		u = u + 40
		G = H
		goto i
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= S {
		goto j
	}
	n = 0
a:
	m.G0 = h + 256
	return n
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = R
	goto f
j:
	I = 0
	v = I
	J = I
k:
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, h, int32(0), int32(256))
	U = 24432
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1634557791
	w = T + v
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = Fn12680(m, h|6, V)
	a = m.M
	if w != 0 {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, Y, 16865333)
	a = m.M
	l = X
e:
	Z = Fn4654(m, l0, h, l)
	a = m.M
	if l == 0 {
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
	if Z <= -1 {
		n = -1
		goto a
	}
	N = J + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if N < aa {
		v = v + 12
		J = N
		goto k
	}
	n = 0
	goto a
l:
	k = Fn4220(m, 20155396)
	a = m.M
	if k == 0 {
		l = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(k+8))) = w
	l = k
	goto e
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, d, ao, y, z, f, A, r, h, ap, B, C, b, aq, ar, D int32
	var as, at, au, E, F, G, H, s, j, I, J, k, l, av, aw, K int32
	var n, t, L, e, ax, u, N, o, O, P, Q, R, S, T, p, ay int32
	var U, az, aA, aB, V, W, X, v, Y, i, Z, aa, ab, ac, ad, ae int32
	var aC, aD, g, aE, af, q, ag, ah, aF, aG, aH, aI, w, ai, aj, ak int32
	var al, x, am, c int32
	_, _, _ = aB, aG, aI
	an = m.G0
	d = an - 48
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ao != y {
		goto k
	}
	z = l0 + 808
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if l2 != 20198636 {
		goto l
	}
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	h = l2 + 80
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 816
	B = l0 + 820
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l2+84))) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(B))) = h
m:
	if f != 0 {
		goto n
	}
	b = 20198636
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	ar = Fn3964(m, l0, aq)
	a = m.M
	if ar != -1 {
		goto p
	}
	D = l2 + 58
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = as & 247
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	E = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if au != E {
		goto q
	}
	F = l0 + 808
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if b != 20198636 {
		goto r
	}
	s = 0
f:
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if G != 0 {
		goto s
	}
	j = 20198636
t:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == 0 {
		goto u
	}
	ai = l2 + 84
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l2+80))) = ak
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		c = -1
		goto a
	}
	x = -1
	am = al + x
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		c = x
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = x
a:
	m.G0 = d + 48
	return c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aH = *(*int32)(unsafe.Add(a, _consts[37]))
	aI = Fn4103(m, aH, 16874056, d)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	aG = Fn4103(m, aF, 16874056, d+32)
	a = m.M
	c = -1
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		r = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
	r = l2
	goto e
n:
	b = f
	goto o
p:
	k = 0
	l = Fn6694(m, l1, l2, k)
	a = m.M
	if l != 0 {
		goto v
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aw + 88
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	L = t + 88
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	if e != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = n
g:
	p = -1
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ay == U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	aB = Fn4103(m, aA, 16874056, d+16)
	a = m.M
	i = az
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if i == 0 {
		ad = -1
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	ad = p
z:
	ae = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	aD = Fn3965(m, l0, aC)
	a = m.M
	if aD == ae {
		goto A
	}
	g = ad
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	if aE == 0 {
		c = g
		goto a
	}
	af = l2 + 68
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	if q == 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		c = g
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		c = g
		goto a
	}
	Fn2144(m, q)
	a = m.M
	c = g
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		s = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	s = f
	goto f
s:
	j = G
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		p = k
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		p = k
		goto d
	}
	Fn2144(m, l)
	a = m.M
	p = k
	goto d
b:
	goto g
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ax == 0 {
		goto C
	}
	u = t + 88
	N = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	Fn1104(m, e, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if o == N {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(t+88))) = n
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
	goto b
x:
	V = l0 + 808
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if b != 20198636 {
		goto D
	}
	v = 0
j:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	if W != 0 {
		goto E
	}
	Y = 20198636
F:
	i = Y
	goto y
D:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		v = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
	v = f
	goto j
E:
	Y = W
	goto F
A:
	g = ae
	goto B
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, G, d, b, aO, H, aP, W, aQ, aR, aS, aT, p, I, X, aU int32
	var aV, aW, Y, aX, aY, aZ, Z, a0, aa, a1, q, a2, a3, a4, J, ab int32
	var a5, ac, a6, a7, a8, e, K, a9, ba, ad, bb, ae, bc, bd, be, L int32
	var af, ag, bf, t, N, O, h, ah, f, u, r, v, ai, bg, w, bh int32
	var bi, bj, x, aj, bk, ak, bl, al, am, P, Q, g, an, bm, y, bn int32
	var bo, bp, z, ao, bq, ap, br, aq, ar, as, i, R, at, bs, A, bt int32
	var bu, bv, B, au, bw, av, bx, aw, ax, S, s, ay, by, C, bz, bA int32
	var bB, D, az, bC, aA, bD, aB, aC, aD, E, T, U, bE, bF, F, bG int32
	var bH, bI, V, bJ, aE, bK, aF, bL, aG, j, k, l, n, o, aH, aI int32
	var aJ, aK, aL, aM, bM, c int32
	_ = a4
	aN = m.G0
	G = aN - 32
	m.G0 = G
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 < uint32(d+-1) {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if d != 2 {
		H = 20198636
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	H = aO
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	if W&134217728 == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aQ != 6 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if 23 < uint32(aR&120) {
		goto b
	}
	aS = Fn7042(m, l0, b, H)
	a = m.M
	c = aS
a:
	m.G0 = G + 32
	return c
b:
	if l2 == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	N = l1 + 16
	O = bf + d
f:
	h = 0
	ah = Fn4244(m, N, d, l2, h, 20477196, h, 5, h, h, G)
	a = m.M
	if ah == h {
		c = h
		goto a
	}
	f = ah
	u = O
l:
	r = 20198636
	if u != 0 {
		goto m
	}
	v = 0
	j = r
	k = v
	l = v
	n = v
	o = v
d:
	aH = j
	aI = k
	aJ = 0
	aK = l
	aL = n
	aM = o
n:
	bM = Fn6957(m, aL, aI, aM, aK, aH, aJ, l0)
	a = m.M
	c = bM
	goto a
j:
	if W&268435456 == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aT != 6 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = p & 32
	switch int32(uint32(p)>>2)&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if I == 0 {
		goto q
	}
	if p&64 != 0 {
		goto r
	}
	Z = 28
s:
	aa = b + Z
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = a1
e:
	if 23 < uint32(q&120) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&16 != 0 {
		goto u
	}
	a4 = Fn4136(m)
	a = m.M
	e = 0
g:
	if e != 0 {
		goto v
	}
	K = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[78]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ad == K {
		ae = K
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = bb
w:
	bc = Fn4118(m, ae, a9)
	a = m.M
	if bc == 0 {
		c = K
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, be, 17017615)
	a = m.M
	c = bd
	goto a
p:
	if I == 0 {
		goto x
	}
	if p&64 != 0 {
		goto y
	}
	Y = 28
z:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b+Y))))
	q = aX
	goto e
o:
	if I == 0 {
		goto A
	}
	if p&64 != 0 {
		goto B
	}
	X = 28
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	q = aU
	goto e
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	q = aW
	goto e
B:
	X = 20
	goto C
x:
	aY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	q = aZ
	goto e
y:
	Y = 20
	goto z
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = a0
	goto t
r:
	Z = 20
	goto s
v:
	L = Fn7042(m, l0, e, H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		c = L
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		c = L
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = L
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J&28 != 4 {
		goto D
	}
	if J&32 == 0 {
		goto E
	}
	if J&64 != 0 {
		goto F
	}
	ab = 28
G:
	ac = b + ab
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a7 = Fn740(m, ac, a6)
	a = m.M
	e = a7
	goto g
D:
	a8 = Fn3099(m, b, 0, 256)
	a = m.M
	e = a8
	goto g
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = a5
	goto H
F:
	ab = 20
	goto G
k:
	t = l1 + 16
	if t == 0 {
		N = t
		O = d
		goto f
	}
	if 6 <= uint32(d) {
		N = t
		O = d
		goto f
	}
	f = t
	u = d
	goto l
m:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto I
	}
	Q = u
	g = 0
J:
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an == 0 {
		i = 0
		R = Q
		goto h
	}
	bm = m.G0
	y = bm - 16
	m.G0 = y
	bn = Fn1653(m, an, y+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bo == 0 {
		z = bn
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bp, 16791302)
	a = m.M
	z = -1
K:
	m.G0 = y + 16
	if z != -1 {
		goto L
	}
	ao = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if ap == ao {
		aq = ao
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = br
M:
	if aq != 0 {
		goto c
	}
L:
	ar = Q + -1
	if ar != 0 {
		i = z
		R = ar
		goto h
	}
	as = 0
	j = r
	k = z
	l = as
	n = g
	o = as
	goto d
c:
	c = 0
	goto a
I:
	bg = m.G0
	w = bg - 16
	m.G0 = w
	bh = Fn1653(m, ai, w+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bi == 0 {
		x = bh
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bj, 16791302)
	a = m.M
	x = -1
N:
	m.G0 = w + 16
	if x != -1 {
		goto O
	}
	aj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(bk+88)))
	if ak == aj {
		al = aj
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bl
P:
	if al != 0 {
		goto c
	}
O:
	am = u + -1
	if am != 0 {
		Q = am
		g = x
		goto J
	}
	P = 0
	j = r
	k = P
	l = P
	n = x
	o = P
	goto d
h:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at != 0 {
		goto Q
	}
	S = R
	s = 0
R:
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		aD = S
		E = 0
		goto S
	}
	by = m.G0
	C = by - 16
	m.G0 = C
	bz = Fn1653(m, ay, C+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bA == 0 {
		D = bz
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bB, 16791302)
	a = m.M
	D = -1
T:
	m.G0 = C + 16
	if D != -1 {
		goto U
	}
	az = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aA == az {
		aB = az
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bD
V:
	if aB != 0 {
		goto c
	}
U:
	aC = S + -1
	if aC == 0 {
		j = r
		k = i
		l = D
		n = g
		o = s
		goto d
	}
	aD = aC
	E = D
S:
	T = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if T != 0 {
		goto W
	}
	U = 20198636
X:
	bE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bF = m.G0
	F = bF - 16
	m.G0 = F
	bG = Fn1653(m, bE, F+12)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bH == 0 {
		V = bG
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bI, 16791302)
	a = m.M
	V = -1
Y:
	m.G0 = F + 16
	if V == -1 {
		goto Z
	}
	bJ = Fn6957(m, g, i, s, E, U, V, l0)
	a = m.M
	c = bJ
	goto a
Q:
	bs = m.G0
	A = bs - 16
	m.G0 = A
	bt = Fn1653(m, at, A+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bu == 0 {
		B = bt
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bv, 16791302)
	a = m.M
	B = -1
aa:
	m.G0 = A + 16
	if B != -1 {
		goto ab
	}
	au = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if av == au {
		aw = au
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bx
ac:
	if aw != 0 {
		goto c
	}
ab:
	ax = R + -1
	if ax != 0 {
		S = ax
		s = B
		goto R
	}
	j = r
	k = i
	l = 0
	n = g
	o = B
	goto d
W:
	if aD == 1 {
		j = T
		k = i
		l = E
		n = g
		o = s
		goto d
	}
	U = T
	goto X
Z:
	aE = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aF == aE {
		aG = aE
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = bL
ad:
	if aG == 0 {
		aH = U
		aI = i
		aJ = -1
		aK = E
		aL = g
		aM = s
		goto n
	}
	goto c
	goto c
}
func Fn8356(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, C, D, o, E, F, aa, ab, ac, p, ad, G, ae, af, h, ag int32
	var ah, H, ai, I, aj, J, q, ak, K, c, b, i, e, r, s, t int32
	var L, al, N, am, an, ao, u, ap, O, j, aq, P, ar, as, v, at int32
	var au, av, w, aw, Q, ax, ay, k, az, aA, R, aB, aC, x, aD, S int32
	var f, T, g, U, y, z, aE, V, aF, aG, aH, A, aI, W, l, aJ int32
	var X, aK, aL, Y, Z, aM, aN, aO, B, aP, aQ, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	C = *(*int32)(unsafe.Add(a, uint32(d+156)))
	if C == 0 {
		goto d
	}
	D = l0 + 456
	o = l0 + 468
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = l0 + 464
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if E != aa {
		p = E
		goto e
	}
	ab = Fn8251(m, D)
	a = m.M
	if ab != 0 {
		goto l
	}
	return 0
d:
	J = 0
	q = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if q == J {
		K = J
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+68)))
	K = q + ak<<2
m:
	c = l0 + 456
	b = l0 + 468
	i = l0 + 464
	e = q
	r = base.B2i32(C == 0)
b:
	if e == K {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = e + 4
	if s == 0 {
		e = t
		goto b
	}
	L = s + 4
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al == 0 {
		e = t
		goto b
	}
	if r&1 != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != am {
		u = N
		goto g
	}
	an = Fn8251(m, c)
	a = m.M
	if an != 0 {
		goto o
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	ad = 61
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	G = *(*int32)(unsafe.Add(a, uint32(d+156)))
	ae = *(*int32)(unsafe.Add(a, uint32(G+20)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	h = ae - base.B2i32(af != 0)
	ag = *(*int32)(unsafe.Add(a, uint32(G+16)))
p:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(h) <= uint32(ah-H) {
		goto q
	}
	ai = Fn8251(m, D)
	a = m.M
	if ai != 0 {
		goto p
	}
	return 0
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	p = ac
	goto e
q:
	if h == 0 {
		goto r
	}
	base.MemoryCopy(m, H, ag, h)
r:
	I = l0 + 468
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + h
	goto d
a:
	return n
n:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		goto s
	}
	S = 0
t:
	f = l0 + 468
	T = l0 + 464
	g = x
	U = r
c:
	if g == S {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = g + 4
	if y == 0 {
		g = z
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+32))))
	if aE != 1 {
		g = z
		goto c
	}
	if U&1 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if V != aF {
		A = V
		goto i
	}
	aG = Fn8251(m, c)
	a = m.M
	if aG != 0 {
		goto v
	}
	return 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	j = Fn12685(m, O)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(j) <= uint32(aq-P) {
		goto x
	}
	ar = Fn8251(m, c)
	a = m.M
	if ar != 0 {
		goto w
	}
	n = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	ap = 12
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ap)
	goto f
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ao
	goto g
x:
	if j == 0 {
		goto y
	}
	base.MemoryCopy(m, P, O, j)
y:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	v = as + j
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != at {
		w = v
		goto j
	}
	au = Fn8251(m, c)
	a = m.M
	if au != 0 {
		goto z
	}
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aw)
	Q = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	k = ax - base.B2i32(ay != 0)
	az = *(*int32)(unsafe.Add(a, uint32(Q+16)))
A:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(k) <= uint32(aA-R) {
		goto B
	}
	aB = Fn8251(m, c)
	a = m.M
	if aB != 0 {
		goto A
	}
	n = 0
	goto a
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	w = av
	goto j
B:
	if k == 0 {
		goto C
	}
	base.MemoryCopy(m, R, az, k)
C:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + k
	e = t
	r = 0
	goto b
s:
	aD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = x + aD<<2
	goto t
u:
	Y = l0 + 468
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if Z != aM {
		B = Z
		goto k
	}
	aN = Fn8251(m, c)
	a = m.M
	if aN != 0 {
		goto D
	}
	return 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	l = Fn12685(m, W)
	a = m.M
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l) <= uint32(aJ-X) {
		goto F
	}
	aK = Fn8251(m, c)
	a = m.M
	if aK != 0 {
		goto E
	}
	n = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	aI = 12
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aI)
	goto h
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aH
	goto i
F:
	if l == 0 {
		goto G
	}
	base.MemoryCopy(m, X, W, l)
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + l
	g = z
	U = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = B + 1
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	n = aQ
	goto a
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	B = aO
	goto k
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, h, q, H, r, I, s, t, d, c, e, b, u, J, j, K int32
	var v, k, w, L, x, y, g, N, O, P, Q, R, z, A, S, B int32
	var T, C, U, V, W, X, i, Y, D, E, F, Z, G, l, n, o int32
	var p int32
	base.MemoryCopy(m, l0, int32(19570400), int32(364))
	f = 0
	h = l1
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))))
	if q == 0 {
		goto b
	}
	if q == 28 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == H {
		goto b
	}
	return 0
j:
	t = 0
	d = t
	c = t
	e = 372
k:
	b = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	if b != -1 {
		goto l
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+c+72))) = uint8(u)
	J = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0+e))) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0+d+884))) = uint16(u)
a:
	G = d + 4
	if G != 1024 {
		d = G
		c = c + 1
		e = e + 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+368))) = l3
	if l2 == 0 {
		goto m
	}
	l = 4527
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = l
	n = 4528
	*(*int32)(unsafe.Add(a, uint32(l0+348))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+344))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = n
	o = 4529
	*(*int32)(unsafe.Add(a, uint32(l0+336))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+332))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+328))) = o
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 4530
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = 4531
	p = l0
e:
	return p
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	if r == 0 {
		goto f
	}
	if r == 28 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if f+1 != I {
		return 0
	}
f:
	s = f + 2
	if s != 128 {
		f = s
		h = h + 8
		goto i
	}
	goto j
l:
	if -1 < b {
		goto n
	}
	j = 0
	if l2 == j {
		p = j
		goto e
	}
	if uint32(b) < 4294967292 {
		p = j
		goto e
	}
	K = 3 - b
	*(*uint8)(unsafe.Add(a, uint32(l0+c+72))) = uint8(K)
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+d+884))) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(l0+e))) = uint16(v)
	goto a
n:
	if 127 < uint32(b) {
		goto o
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	if k == 0 {
		goto c
	}
	if k == 28 {
		goto c
	}
	if c == b {
		goto c
	}
	return 0
o:
	y = 8
	g = int32(uint32(b) >> (uint(y) % 32))
	if uint32(g+-216) < uint32(y) {
		goto d
	}
	if g == 255 {
		goto p
	}
	if g != 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	if N == 0 {
		goto d
	}
g:
	if uint32(b) <= 65535 {
		goto q
	}
	return 0
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+c+72))) = uint8(k)
	w = l0 + d
	*(*uint8)(unsafe.Add(a, uint32(w+885))) = uint8(b)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(w+884))) = uint8(L)
	if b != 0 {
		goto r
	}
	x = -1
s:
	*(*uint16)(unsafe.Add(a, uint32(l0+e))) = uint16(x)
	goto a
r:
	x = b
	goto s
d:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c+72))) = uint8(O)
	P = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0+e))) = uint16(P)
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+d+884))) = uint16(Q)
	goto a
p:
	if b&2147483646 != 65534 {
		goto g
	}
	goto d
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	z = 5
	A = int32(uint32(b)>>(uint(z)%32)) & 7 << 2
	S = *(*int32)(unsafe.Add(a, uint32(R<<(uint(z)%32)|A)+uint32(_consts[82])))
	B = int32(1) << (uint(b) % 32)
	if S&B == 0 {
		goto t
	}
	T = 22
	*(*uint8)(unsafe.Add(a, uint32(l0+c+72))) = uint8(T)
h:
	i = l0 + d
	if 2047 < uint32(b) {
		goto u
	}
	D = int32(uint32(b)>>6) | -64
	E = 2
	F = b
v:
	*(*uint8)(unsafe.Add(a, uint32(i+885))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(i+884))) = uint8(E)
	Z = F&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i+886))) = uint8(Z)
	*(*uint16)(unsafe.Add(a, uint32(l0+e))) = uint16(b)
	goto a
t:
	C = l0 + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))))
	V = *(*int32)(unsafe.Add(a, uint32(U<<5|A)+uint32(_consts[82])))
	if V&B != 0 {
		W = 26
		*(*uint8)(unsafe.Add(a, uint32(C+72))) = uint8(W)
		goto h
	}
	X = 28
	*(*uint8)(unsafe.Add(a, uint32(C+72))) = uint8(X)
	goto h
u:
	Y = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i+887))) = uint8(Y)
	D = int32(uint32(b)>>12) | -32
	E = 3
	F = int32(uint32(b) >> 6)
	goto v
}
func Fn8895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ak, b, G, H, I, e, al, u, v, am, an, ao, g, J, K int32
	var ap, aq, ar, n, L, o, N, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, h, w, O, p, j, P, k, aC, Q, x, y, c, R, aD, d int32
	var aE, l, i, z, S, A, B, f, aF, aG, aH, C, T, D, U, V int32
	var W, aI, aJ, X, Y, Z, aa, aK, ab, ac, q, ad, r, ae, s, af int32
	var aL, aM, aN, t, ag, ah int32
	var ai, aj, E, aO, aP, aQ, aR, aS, aT, aU, aV int64
	F = 0
	ai = 0
	ak = m.G0
	b = ak - 176
	m.G0 = b
	G = -2147483648
	H = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if H < F {
		goto l
	}
	I = 2
m:
	switch I {
	default:
		v = G
		E = ai
	case 1:
		goto n
	case 2:
		goto o
	}
b:
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	if am == 2 {
		goto p
	}
	an = 0
	ao = m.G0
	g = ao - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = an
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 175
	ap = *(*int32)(unsafe.Add(a, _consts[84]))
	if ap != 2 {
		goto q
	}
	Fn4273(m, K)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = J
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ar == aq {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 16
p:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L < 1073741824 {
		goto r
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if o == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+205)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+203)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+202)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+201)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+207)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+206)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+209)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if h != 0 {
		goto s
	}
	x = 4
	y = F
f:
	c = l1 + 8
	R = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD != R {
		goto t
	}
	d = b + 8
	aE = m.G0
	l = aE - 16
	m.G0 = l
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto u
	}
	z = 0
	X = z
	Y = 19767288
	Z = z
	aa = z
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	aS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
	m.G0 = l + 16
	ab = y
	ac = R
w:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if q == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad < 1073741824 {
		goto x
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if r == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= ae {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if s == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= af {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+208)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if t == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= ag {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ah = 8
	base.MemoryCopy(m, l0+ah, b+ah, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = aL
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+195)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l0)+194)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(l0)+193)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 20539240
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s
	m.G0 = b + 176
	return
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	goto d
y:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if e != 0 {
		goto z
	}
	aj = 1
A:
	v = e
	E = base.I64_extend_i32_u(e)<<32 | aj
	goto b
n:
	v = -2147483647
	E = ai
	goto b
l:
	I = H ^ G
	goto m
z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	u = Fn12723(m, e)
	a = m.M
	if u == 0 {
		goto y
	}
	if e == 0 {
		goto B
	}
	base.MemoryCopy(m, u, al, e)
B:
	aj = base.I64_extend_i32_u(u)
	goto A
q:
	Fn8704(m, g+4)
	a = m.M
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	goto g
C:
	Fn8571(m, 4, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	O = h * 36
	p = Fn12723(m, O)
	a = m.M
	if p == 0 {
		goto C
	}
	j = 0
	P = h
D:
	if h*36 == j {
		x = p
		y = w
		goto f
	}
	Fn8902(m, b+136, w+j)
	a = m.M
	k = p + j
	aC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aC
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(k))) = aR
	Q = P + -1
	if Q != 0 {
		j = j + 36
		P = Q
		goto D
	}
	x = p
	y = w
	goto f
t:
	base.MemoryCopy(m, b+8, c, int32(128))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = aK
	ac = 0
	goto w
k:
	Fn8571(m, 8, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	S = i + 1
	if 536870911 < uint32(S) {
		goto a
	}
	A = S << 3
	B = i + 9
	f = A + B
	if uint32(f) < uint32(A) {
		goto a
	}
	if 2147483640 < uint32(f) {
		goto a
	}
	if f != 0 {
		goto E
	}
	T = 8
F:
	D = T + A
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto G
	}
	base.MemoryCopy(m, D, U, B)
G:
	V = i<<3 + 8
	if V == 0 {
		goto H
	}
	W = (i ^ -1) << 3
	base.MemoryCopy(m, D+W, U+W, V)
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = i
	Y = D
	Z = aJ
	aa = aI
	goto v
E:
	if 7 < uint32(f) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aF = Fn12730(m, l+12, 8, f)
	a = m.M
	if aF != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = aG
J:
	if C == 0 {
		goto k
	}
	T = C
	goto F
I:
	aH = Fn12722(m, f)
	a = m.M
	C = aH
	goto J
}
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var n, b, o, p, q, r, s, g, t, u, v, w, c, j, d, x int32
	var y, z, A, B, C, D, E, F, G, k, e, h, H, I, J, K int32
	var l, f, i, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab int64
	_ = u
	n = m.G0
	b = n - 80
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if o != 1 {
		c = l2
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if p == 3 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	switch q {
	default:
	case 2:
		goto f
	case 3:
		goto d
	}
	r = 0
	s = 2
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(s)
	g = Fn12722(m, 112)
	a = m.M
	if g == r {
		goto g
	}
	t = 32
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	u = 0
	v = 3
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[88])) = g
d:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	c = w + 8
e:
	if l7 <= -1 {
		goto c
	}
	if l7 == 0 {
		d = 1
		goto h
	}
	j = Fn12723(m, l7)
	a = m.M
	if j == 0 {
		goto i
	}
	d = j
h:
	if l4 != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	if l5 <= -1 {
		goto c
	}
	if l5 != 0 {
		goto l
	}
	e = 1
m:
	if l5 == 0 {
		goto n
	}
	base.MemoryFill(m, e, int32(32), l5)
n:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	Fn8997(m, b+52, c, l1, b+24, l3)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == -1 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn8995(m, l0+8, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, K)
		a = m.M
	}
	if l5 != 0 {
		Fn12726(m, e)
		a = m.M
	}
a:
	m.G0 = b + 80
	return
f:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
p:
	Fn8571(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 1, l7)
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
r:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	if l5 == 0 {
		goto b
	}
	Fn12726(m, f)
	a = m.M
	goto b
o:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if l5 == 0 {
		goto b
	}
	Fn12726(m, e)
	a = m.M
	goto b
k:
	if l5 <= -1 {
		goto c
	}
	if l5 != 0 {
		goto s
	}
	f = 1
t:
	if l5 == 0 {
		goto u
	}
	base.MemoryFill(m, f, int32(32), l5)
u:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	Fn8998(m, b+52, c, l1, b+24, l3)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == -1 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	Y = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn8995(m, l0+8, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, P)
		a = m.M
	}
	if l5 == 0 {
		goto a
	}
	Fn12726(m, f)
	a = m.M
	goto a
l:
	k = Fn12723(m, l5)
	a = m.M
	if k == 0 {
		goto q
	}
	e = k
	goto m
j:
	if l6 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l7
	Fn8994(m, b+64, c, l1, b+52, l3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == -1 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	T = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn8995(m, l0+8, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12726(m, A)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l7
	Fn8996(m, b+64, c, l1, b+52, l3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == -1 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn8995(m, l0+8, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12726(m, F)
	a = m.M
	goto a
w:
	U = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	goto b
x:
	W = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	goto b
s:
	l = Fn12723(m, l5)
	a = m.M
	if l == 0 {
		goto p
	}
	f = l
	goto t
}
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var N, b, c, O, P, h, i, Q, R, s, S, T, U, V, W, X int32
	var Y, j, d, Z, r, k, aa, ab, ac, ad, e, l, t, u, v, f int32
	var ae, g, w, n, af, ag, ah, o, x, y, z, A, ai, aj, B, ak int32
	var al, am, C, an, ao, ap, aq, p, ar, as, at, q, D, E, F, G int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, H, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, I, J, K int64
	var L int64
	_ = as
	N = m.G0
	b = N - 240
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if c == 0 {
		goto k
	}
	Fn8921(m, b+200, l1, l2, l3, l6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if O == 0 {
		goto l
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
a:
	m.G0 = b + 240
	return
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if P != 1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	i = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+194)))
	R = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if R != 0 {
		goto n
	}
	s = 0
o:
	Fn9152(m, b+88, l4, Q, l7, s)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if S == 0 {
		goto p
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
b:
	B = l5 + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+198)))
	if ak == 0 {
		q = B
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 1 < uint32(al) {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if am != 0 {
		q = B
		goto d
	}
q:
	C = 20539504
	an = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if an == 3 {
		q = C
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	switch ao {
	default:
	case 2:
		goto r
	case 3:
		goto s
	}
	ap = 0
	aq = 2
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(aq)
	p = Fn12722(m, 112)
	a = m.M
	if p == ap {
		goto t
	}
	ar = 32
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	as = 0
	at = 3
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(at)
	*(*int32)(unsafe.Add(a, _consts[88])) = p
s:
	q = C
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if aj != 0 {
		goto g
	}
	goto b
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+42)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto i
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if d != 0 {
		goto v
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
w:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	goto h
x:
	e = b + 168
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	s = l5 + 16
	goto o
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if T != 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+193)))
	if U != 1 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 35 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if W != 2 {
		goto z
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if X&1 != 0 {
		goto b
	}
z:
	Fn9153(m, b+200, c+12, 0)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Y == 1 {
		aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if j == 0 {
		goto b
	}
	d = Fn2159(m, l4, j, 2)
	a = m.M
	if d != 0 {
		goto e
	}
	Z = m.G0
	r = Z - 16
	m.G0 = r
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		H = 0
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	if ab == 2 {
		goto B
	}
	Fn8564(m, r+15)
	a = m.M
B:
	ac = *(*int32)(unsafe.Add(a, _consts[90]))
	if aa == ac {
		goto C
	}
	Fn8565(m, b+208, k)
	a = m.M
	H = 1
A:
	*(*int64)(unsafe.Add(a, uint32(b+200))) = H
	m.G0 = r + 16
	ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ad == 0 {
		goto x
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	goto e
C:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	goto D
v:
	f = b + 128
	ae = m.G0
	g = ae - 48
	m.G0 = g
	w = Fn2163(m, d)
	a = m.M
	if -1 < w {
		goto E
	}
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	if ag == 2 {
		goto G
	}
	Fn8564(m, g+47)
	a = m.M
G:
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	if af == ah {
		goto H
	}
	Fn8565(m, g+8, n)
	a = m.M
I:
	o = g + 8
	aO = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aR
	y = 1
J:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	m.G0 = g + 48
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if ai != 1 {
		goto u
	}
	goto w
H:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(base.B2i32(w != x))
	y = x
	goto J
F:
	Fn8566(m, g+8)
	a = m.M
	goto I
r:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, i, g, d, j, I, J, K, k, L, l, N, O, P, Q int32
	var n, o, p, q, r, R, S, T, U, V, s, t, u, W, e, v int32
	var c, w, x, X, Y, y, z, A, B, Z, aa, ab, ac, ad, C, D int32
	var E, ae, af, ag, ah, ai, f, F, h, aj, ak, al, am, G int32
	var an, ao, ap, aq int64
	H = m.G0
	b = H - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(i+8)))
	d = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 20106744, j)
	a = m.M
	if g != 0 {
		if k != 0 {
			e = j
		} else {
			L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if L&128 == 0 {
				s = 28
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + s
				t = 13
				u = 4717
				W = Fn9314(m, l1, 19613202, t, 19600325, t, d, u, 19611662, 10, d+12, 4681, 19600338, 5, d+16, u, 19600343, 18, d+32, 4718, 19600361, 24, b+s, 4719)
				a = m.M
				e = W
			} else {
				l = 1
				N = *(*int32)(unsafe.Add(a, uint32(l1)))
				O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				P = *(*int32)(unsafe.Add(a, uint32(O)+12))
				Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19775650, l)
				a = m.M
				if Q != 0 {
					e = l
				} else {
					an = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = an
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = ao
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					o = 12
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + o
					p = 28
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + p
					q = 13
					r = 4717
					R = Fn9314(m, b+p, 19613202, q, 19600325, q, d, r, 19611662, 10, d+o, 4681, 19600338, 5, d+16, r, 19600343, 18, d+32, 4718, 19600361, 24, b+44, 4719)
					a = m.M
					if R != 0 {
						e = n
					} else {
						S = *(*int32)(unsafe.Add(a, uint32(b)+28))
						T = *(*int32)(unsafe.Add(a, uint32(b)+32))
						U = *(*int32)(unsafe.Add(a, uint32(T)+12))
						V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19630309, 2)
						a = m.M
						e = V
					}
				}
			}
		}
		if g == 1 {
			h = e
		} else {
			v = 36
			c = d + v
			w = g*v + -36
			x = e
			for {
				if x&1 == 0 {
					X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if X&128 == 0 {
						aa = *(*int32)(unsafe.Add(a, uint32(l1)))
						ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
						ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19774836, 2)
						a = m.M
						if ad != 0 {
							f = 1
						} else {
							C = 28
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + C
							D = 13
							E = 4717
							ae = Fn9314(m, l1, 19613202, D, 19600325, D, c, E, 19611662, 10, c+12, 4681, 19600338, 5, c+16, E, 19600343, 18, c+32, 4718, 19600361, 24, b+C, 4719)
							a = m.M
							f = ae
						}
					} else {
						ap = *(*int64)(unsafe.Add(a, uint32(l1)))
						Y = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(Y)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ap
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = aq
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						y = 12
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + y
						z = 28
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + z
						A = 13
						B = 4717
						Z = Fn9314(m, b+z, 19613202, A, 19600325, A, c, B, 19611662, 10, c+y, 4681, 19600338, 5, c+16, B, 19600343, 18, c+32, 4718, 19600361, 24, b+44, 4719)
						a = m.M
						if Z == 0 {
							af = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
							ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
							ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19630309, 2)
							a = m.M
							f = ai
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				F = w + -36
				if F != 0 {
					c = c + 36
					w = F
					x = f
					continue
				}
				break
				break
			}
			h = f
		}
	} else {
		h = k
	}
	if h != 0 {
		G = 1
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l1)))
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 20106745, 1)
		a = m.M
		G = am
	}
	m.G0 = b + 48
	return G
}
func Fn9396(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, D int64
	var a9, b, E, ba, S, bb, bc, bd, be, t, F, T, bf, U, V, W int32
	var X, Y, Z, bg, G, H, aa, ab, ac, bh, ad, q, g, bi, bj, ae int32
	var u, bk, bl, bm, bn, j, af, ag, bo, bp, bq, br, v, ah, bs, ai int32
	var c, bt, k, w, aj, ak, al, am, r, f, bu, bv, an, x, bw, bx int32
	var by, bz, l, ao, ap, bA, bB, bC, bD, y, aq, bE, ar, d, bF, n int32
	var z, as, at, au, A, av, aw, e, bG, h, bH, bI, ax, ay, B, az int32
	var aA, aB, I, i, C, J, K, aC, aD, aE, aF, bJ, bK, s, bL, o int32
	var L, aG, bM, bN, bO, aH, N, aI, p, O, aJ, P, bP, bQ, bR, Q int32
	_ = bf
	R = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if S != 0 {
		goto p
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ba
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bc == bb {
		goto r
	}
	bd = 0
	be = m.G0
	t = be - 16
	m.G0 = t
	F = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if F == 1 {
		goto s
	}
	T = F
t:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(T)
	if F != 1 {
		goto c
	}
	bf = 0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(U)
	if U == V {
		goto u
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[92]))
	if X == W {
		goto v
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[93]))
	bg = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[94])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[92])) = Y
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(Y)
	G = W
w:
	H = *(*int32)(unsafe.Add(a, uint32(Z+G)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, H)
	a = m.M
d:
	ac = G + 4
	if X<<2 != ac {
		G = ac
		goto w
	}
	if bg == 0 {
		goto c
	}
	Fn12725(m, Z)
	a = m.M
c:
	m.G0 = t + 16
r:
	ad = 0
	q = Fn3050(m, 19581804, 8, 1, ad, ad)
	a = m.M
	if q == 0 {
		goto x
	}
	g = Fn4396(m, q)
	a = m.M
	if g != 0 {
		goto e
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bj + 88
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	if u == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bl = *(*int32)(unsafe.Add(a, _consts[89]))
	if bl == 2 {
		goto z
	}
	bm = 0
	bn = m.G0
	j = bn - 16
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bm
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	bo = *(*int32)(unsafe.Add(a, _consts[89]))
	if bo != 2 {
		goto A
	}
	Fn4273(m, ag)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = af
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bq == bp {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 16
z:
	br = *(*int32)(unsafe.Add(a, _consts[90]))
	if bk == br {
		goto B
	}
	v = b + 16
	ah = 0
	bs = m.G0
	ai = 48
	c = bs - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bt)
	Fn11411(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = aN
	m.G0 = c + ai
	aO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
e:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	if g != 0 {
		goto C
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
D:
	s = -1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bL == 0 {
		p = s
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if aG == 0 {
		goto F
	}
	m.T0[aG].(func(*base.Module, int32))(m, L)
	a = m.M
F:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bM == 0 {
		p = s
		goto a
	}
	Fn12726(m, L)
	a = m.M
	p = s
a:
	O = p
	D = R
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if bP < 1 {
		Q = P
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Fn12726(m, bQ)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = bR
G:
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	m.G0 = b + 128
	return 1
p:
	Fn4781(m, S)
	a = m.M
	goto q
s:
	T = bd
	goto t
v:
	bh = 0
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(bh)
	goto c
u:
	Fn10203(m, t+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k = b + 48
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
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
A:
	Fn11406(m, j+4)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aj)
	goto e
C:
	am = 0
	r = Fn3050(m, 19581776, 11, 1, am, am)
	a = m.M
	if r == 0 {
		goto I
	}
	f = Fn2167(m, g, r)
	a = m.M
	if f != 0 {
		goto i
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	an = bv + 88
	x = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bu
	if x == 0 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[89]))
	if bx == 2 {
		goto K
	}
	by = 0
	bz = m.G0
	l = bz - 16
	m.G0 = l
	ao = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = by
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	bA = *(*int32)(unsafe.Add(a, _consts[89]))
	if bA != 2 {
		goto L
	}
	Fn4273(m, ap)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ao
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bC == bB {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = l + 16
K:
	bD = *(*int32)(unsafe.Add(a, _consts[90]))
	if bw == bD {
		goto M
	}
	y = b + 88
	aq = 0
	bE = m.G0
	ar = 48
	d = bE - ar
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aq)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bF)
	Fn11411(m, d+36, d+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = aZ
	m.G0 = d + ar
i:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	if f != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = b + 88
	a0 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw == 0 {
		goto l
	}
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ != 0 {
		goto D
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = bK
	D = a8
	goto h
M:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n = b + 88
	z = Fn12722(m, 8)
	a = m.M
	if z != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11406(m, l+4)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(z))) = 19765396
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(as)
	goto i
l:
	Fn2144(m, g)
	a = m.M
	goto b
N:
	e = b + 8
	bG = m.G0
	h = bG - 48
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if bI&16 != 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = ax + 1
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
R:
	B = Fn12722(m, 8)
	a = m.M
	if B == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(az)
	K = aA
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	m.G0 = h + 48
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto b
	}
	goto l
T:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	aB = Fn3114(m, f, h+44)
	a = m.M
	if aB == 0 {
		Fn8616(m, h+8)
		a = m.M
		a4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = a4
		I = h + 16
		a5 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(I)+16))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a7
		K = 1
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if i != 0 {
		goto U
	}
	J = 1
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	K = 0
	goto m
U:
	C = Fn12722(m, i)
	a = m.M
	if C == 0 {
		goto T
	}
	if i == 0 {
		J = C
		goto o
	}
	base.MemoryCopy(m, C, aB, i)
	J = C
	goto o
E:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(bN < bO) {
		Fn8601(m, o)
		a = m.M
		p = s
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		O = s
		D = R
		goto h
	}
	N = -1
	aI = aH + N
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		p = N
		goto a
	}
	Fn2144(m, o)
	a = m.M
	p = N
	goto a
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, ar, as, b, f, n, E, t, F, G, o, p, at, au, H, e int32
	var I, J, K, av, L, N, O, P, Q, u, R, aw, S, ax, c, T int32
	var U, v, V, w, x, ay, az, y, z, W, A, g, B, h, aA, aB int32
	var X, aC, Y, C, aD, aE, q, aF, aG, Z, r, aH, aI, aJ, aK, i int32
	var aa, ab, aL, aM, aN, aO, ac, aP, ad, d, aQ, j, s, ae, af, ag int32
	var ah, ai, aj, aR, k, D, ak, aS, aT, aU, al, am, aV, l, an, ao int32
	var ap int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi int64
	aq = l3
	ar = l4
	as = m.G0
	b = as - 224
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aq)
	Fn9367(m, b, l2)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	E = f * 56
	t = n + E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	F = b + 223
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	if -1 < f {
		goto m
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto n
	}
	T = b + 108
	if f == 0 {
		A = n
		goto d
	}
	U = 0
	v = U
	V = E
	w = U
	x = n
o:
	ay = Fn9406(m, T, x)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(az+w))) = ay
	y = x + 56
	if f+-1 == v {
		goto p
	}
	z = v + 1
	W = V + -56
	if W == 0 {
		goto q
	}
	v = z
	V = W
	w = w + 4
	x = y
	goto o
a:
	m.G0 = b + 224
	return
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if be != 1 {
		goto r
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	if f == z {
		goto b
	}
	aV = m.G0
	l = aV - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 136
	an = 20102848
	Fn9160(m, 0, l+8, an, l+12, an, 19759108, 205, 19594216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if p == G {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = au + -1
	Fn2197(m, p)
	a = m.M
	e = p
u:
	if f != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
w:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = e + -4
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aw&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = f
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	S = N + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	c = e
	goto c
e:
	c = L
	goto c
t:
	H = Fn4220(m, 20187664)
	a = m.M
	if H == 0 {
		L = G
		goto e
	}
	e = H
	goto u
v:
	I = Fn2363(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = I
	if I != 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	av = Fn4137(m)
	a = m.M
	L = av
	goto e
d:
	if A == t {
		goto b
	}
	g = b + 184
	B = A
x:
	h = Fn9406(m, T, B)
	a = m.M
	if h == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+84)))
	if aB&33554432 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = c + 8
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aC <= C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = C + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aD+C<<2))) = h
	q = 0
h:
	if -1 < q {
		goto i
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = aG + 88
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	if r == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[89]))
	if aI == 2 {
		goto B
	}
	aJ = 0
	aK = m.G0
	i = aK - 16
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aJ
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 223
	aL = *(*int32)(unsafe.Add(a, _consts[89]))
	if aL != 2 {
		goto C
	}
	Fn4273(m, ab)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aa
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aN == aM {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = i + 16
B:
	aO = *(*int32)(unsafe.Add(a, _consts[90]))
	if aH == aO {
		goto s
	}
	ac = 0
	aP = m.G0
	ad = 48
	d = aP - ad
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ac)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aQ)
	Fn11411(m, d+36, d+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = a0
	m.G0 = d + ad
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
i:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if q < 0 {
		goto D
	}
	ah = B + 56
	if ah != t {
		B = ah
		goto x
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	A = y
	goto d
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if bd == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak == 0 {
		goto F
	}
	m.T0[ak].(func(*base.Module, int32))(m, D)
	a = m.M
F:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aS == 0 {
		goto a
	}
	Fn12726(m, D)
	a = m.M
	goto a
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	q = -1
	goto h
z:
	aE = Fn1566(m, c, h)
	a = m.M
	q = aE
	goto h
A:
	j = b + 144
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11406(m, i+4)
	a = m.M
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	goto i
E:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[85]))
	if !(aT < aU) {
		Fn8601(m, k)
		a = m.M
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
}
func Fn9436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, D, an, E, ao, ap, e, F, G, aq, ar, as, at, H int32
	var l, z, A, au, f, B, av, aw, ax, I, J, i, ay, K, L, az int32
	var N, aA, O, P, aB, Q, R, S, aC, n, T, U, V, o, p, q int32
	var aD, aE, W, r, aF, aG, aH, aI, j, X, Y, aJ, aK, aL, aM, s int32
	var Z, aN, aa, c, aO, k, t, ab, u, d, aP, aQ, ac, ad, v, ae int32
	var g, af, aR, C, w, aS, aT, aU, aV, aW, x, ag, aX, h, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, ah, ai, aj, ak, a7, a8, a9, ba, bb int32
	var bc, y int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz int64
	_, _ = am, aB
	al = m.G0
	b = al - 176
	m.G0 = b
	if l1 == 0 {
		goto g
	}
	am = 0
	bd = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bd
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if D == 2 {
		H = 20503964
		goto o
	}
	an = 20503960
	E = b + 128
	ao = 0
	ap = m.G0
	e = ap - 32
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ao
	G = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	be = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = be
	ar = *(*int32)(unsafe.Add(a, _consts[98]))
	if ar != 2 {
		goto p
	}
	Fn4273(m, G)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = F
	at = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if at == as {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = e + 32
	H = 20503964
o:
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	A = b + 128
	au = m.G0
	f = au - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if B == 20193232 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if av&536870912 != 0 {
		goto a
	}
	aw = Fn2627(m, B, 20193232)
	a = m.M
	if aw != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	q = -1
i:
	m.G0 = f + 16
	if q < 0 {
		goto q
	}
	if q != 0 {
		goto r
	}
g:
	bb = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bc == 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504576
	Fn9434(m, 20504580, b+128)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20504576
	y = bb
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 176
	return
p:
	Fn8670(m, an, e+8)
	a = m.M
	goto h
t:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	switch ah & 255 {
	default:
		goto g
	case 1:
		goto w
	case 2:
		goto x
	}
j:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	y = 1
	goto b
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if aQ&16 != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < ac {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = ac + 1
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
A:
	v = Fn12723(m, 8)
	a = m.M
	if v == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ae)
k:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	ah = D
	ai = 1
B:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if ai == 0 {
		goto v
	}
	goto j
q:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aE + 88
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aD
	if r == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	if aG == 2 {
		goto D
	}
	aH = 0
	aI = m.G0
	j = aI - 16
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aH
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 175
	aJ = *(*int32)(unsafe.Add(a, _consts[89]))
	if aJ != 2 {
		goto E
	}
	Fn4273(m, Y)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = X
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aL == aK {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = j + 16
D:
	aM = *(*int32)(unsafe.Add(a, _consts[90]))
	if aF == aM {
		goto u
	}
	s = b + 96
	Z = 0
	aN = m.G0
	aa = 48
	c = aN - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aO)
	Fn11411(m, c+36, c+47)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bi
	m.G0 = c + aa
F:
	u = b + 96
	bj = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	goto j
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ax != 20225472 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if I != -1 {
		S = I
		goto n
	}
G:
	J = Fn2165(m, l)
	a = m.M
	if J != -1 {
		S = J
		goto n
	}
	i = Fn4125(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i+4)))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if ay == K {
		goto H
	}
	Fn4105(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	q = -1
	goto i
n:
	aC = Fn1781(m, z, l, S, f+12)
	a = m.M
	if aC != -3 {
		goto I
	}
	o = 0
	p = -1
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	q = p
	goto i
H:
	L = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if L != 20193232 {
		goto J
	}
	O = 17036955
	P = K
K:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	aB = Fn4103(m, P, O, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
J:
	az = Fn2627(m, L, 20193232)
	a = m.M
	if az != 0 {
		goto L
	}
	N = 17036996
M:
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	O = N
	P = aA
	goto K
L:
	N = 17036955
	goto M
I:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		T = 0
		o = T
		p = T
		goto d
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		o = n
		p = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	o = n
	p = U
	goto d
C:
	k = b + 96
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11406(m, j+4)
	a = m.M
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	goto F
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	ah = a6
	ai = 0
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = Fn3114(m, d, b+168)
	a = m.M
	if g != 0 {
		goto P
	}
	af = b + 136
	aR = m.G0
	C = aR - 16
	m.G0 = C
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	if aT == 2 {
		goto R
	}
	Fn8564(m, C+15)
	a = m.M
R:
	aU = *(*int32)(unsafe.Add(a, _consts[90]))
	if aS == aU {
		goto S
	}
	Fn8565(m, af, w)
	a = m.M
T:
	m.G0 = C + 16
	bn = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bp
	aV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	goto k
P:
	x = b + 48
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aX = m.G0
	h = aX - 16
	m.G0 = h
	switch ag + -4 {
	case 0:
		goto U
	default:
	case 3:
		goto V
	case 5:
		goto W
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn9351(m, b+56, 17052087, h+8)
	a = m.M
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a3)
f:
	m.G0 = h + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if a5 != 1 {
		goto O
	}
	goto k
S:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8566(m, af)
	a = m.M
	goto T
X:
	a4 = 512
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a4)
	goto f
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g+3)))
	if a1^1769108595|(a2^1936158313) == 0 {
		goto X
	}
	goto e
W:
	bq = *(*int64)(unsafe.Add(a, uint32(g)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bq^8389750308618530659|(br^115) != 0 {
		goto e
	}
	a0 = 256
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a0)
	goto f
U:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY != 1819047278 {
		goto e
	}
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aZ)
	goto f
x:
	a9 = 0
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ba == 3 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504584
	Fn9434(m, 20504588, b+128)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20504584
	y = a9
	goto b
w:
	a7 = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if a8 == 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 20504592
	Fn9434(m, 20504596, b+128)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20504592
	y = a7
	goto b
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, aa, b, ab, ac, z, ad, ae, e, A, B, af, ag, ah, ai, C int32
	var aj, D, ak, k, f, al, l, u, g, h, am, E, n, an, j, F int32
	var d, o, v, G, w, x, H, I, J, K, ao, p, L, N, O, ap int32
	var P, aq, q, ar, y, r, as, i, s, at, Q, R, S, T, au, c int32
	var t, av, aw, U, V int32
	var ax, ay, az, aA, aB, aC, aD, W, aE, X, Y, aF int64
	_ = Z
	Z = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	ax = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ax
	ab = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if ab == 2 {
		C = 20512412
		goto d
	}
	ac = 20512408
	z = b + 48
	ad = 0
	ae = m.G0
	e = ae - 32
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ad
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	af = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	ay = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay
	ag = *(*int32)(unsafe.Add(a, _consts[102]))
	if ag != 2 {
		goto e
	}
	Fn4273(m, B)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = A
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ai == ah {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 32
	C = 20512412
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9498(m, b+8, aj, C)
	a = m.M
	D = 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != D {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
a:
	m.G0 = b + 64
	return
e:
	Fn8670(m, ac, e+8)
	a = m.M
	goto b
g:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19623988, 41, 19595284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		u = D
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = Fn12723(m, f)
	a = m.M
	if l == 0 {
		goto m
	}
	if f == 0 {
		u = l
		goto c
	}
	base.MemoryCopy(m, l, al, f)
	u = l
c:
	g = Fn12723(m, 20)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967298
	Fn9499(m, b+8, l2, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn12723(m, 16)
	a = m.M
	if n == 0 {
		goto k
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	j = Fn12723(m, 28)
	a = m.M
	if j == 0 {
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = o & E
	aD = *(*int64)(unsafe.Add(a, uint32(d+v)))
	W = aD & -9187201950435737472
	if W != 0 {
		Y = W
		H = v
		goto o
	}
	G = v
	w = 8
p:
	x = (G + w) & o
	aE = *(*int64)(unsafe.Add(a, uint32(d+x)))
	X = aE & -9187201950435737472
	if X == 0 {
		G = x
		w = w + 8
		goto p
	}
	Y = X
	H = x
o:
	I = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(Y)))>>3) + H) & o
	J = int32(*(*int8)(unsafe.Add(a, uint32(d+I))))
	if J < 0 {
		p = I
		L = J
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	K = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aF&-9187201950435737472))) >> 3)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+K))))
	p = K
	L = ao
q:
	N = int32(uint32(E) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(N)
	O = -8
	*(*uint8)(unsafe.Add(a, uint32(d+(p+O)&o+8))) = uint8(N)
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap - L&P
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aq + P
	q = d + (0-p)*12
	*(*int32)(unsafe.Add(a, uint32(q+-4))) = j
	*(*int32)(unsafe.Add(a, uint32(q+O))) = n
	*(*int32)(unsafe.Add(a, uint32(q+-12))) = am
	y = q
r:
	r = *(*int32)(unsafe.Add(a, uint32(y+-8)))
s:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = as
t:
	if i == -1 {
		goto s
	}
	if i < 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	at = base.B2i32(s == i)
	if s == i {
		goto u
	}
	Q = s
v:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Q
	if at == 0 {
		i = s
		goto t
	}
	R = y + -4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T <= -1 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto g
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	av = 44
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aw = *(*int32)(unsafe.Add(a, _consts[85]))
	if t < aw {
		goto w
	}
	Fn8601(m, k)
	a = m.M
	goto a
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = ar
	goto r
u:
	Q = i + 1
	goto v
w:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
}
func Fn9640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, d, l, n, o, e, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g {
	default:
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = *(*int32)(unsafe.Add(a, uint32(i)+12))
		k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 19760892, 47)
		a = m.M
		b = k
	case 1:
		d = 4
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + d
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4745))<<32 | base.I64_extend_i32_u(c+d)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn8682(m, l, n, 16777470, c+8)
		a = m.M
		b = o
	case 2:
		e = 4
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + e
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4745))<<32 | base.I64_extend_i32_u(c+e)
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn8682(m, p, q, 16779616, c+8)
		a = m.M
		b = r
	case 3:
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		u = *(*int32)(unsafe.Add(a, uint32(t)+12))
		v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20090680, 24)
		a = m.M
		b = v
	case 4:
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		y = *(*int32)(unsafe.Add(a, uint32(x)+12))
		z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 20090704, 27)
		a = m.M
		b = z
	case 5:
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20090731, 26)
		a = m.M
		b = D
	case 6:
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		G = *(*int32)(unsafe.Add(a, uint32(F)+12))
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 20090757, 25)
		a = m.M
		b = H
	case 7:
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 20090782, 12)
		a = m.M
		b = L
	case 8:
		N = *(*int32)(unsafe.Add(a, uint32(l1)))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		P = *(*int32)(unsafe.Add(a, uint32(O)+12))
		Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 20090794, 19)
		a = m.M
		b = Q
	case 9:
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		T = *(*int32)(unsafe.Add(a, uint32(S)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 20090813, 19)
		a = m.M
		b = U
	case 10:
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 20090832, 14)
		a = m.M
		b = Y
	case 11:
		Z = *(*int32)(unsafe.Add(a, uint32(l1)))
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 20090846, 14)
		a = m.M
		b = ac
	case 12:
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 20090872, 14)
		a = m.M
		b = ag
	case 13:
		ah = *(*int32)(unsafe.Add(a, uint32(l1)))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 20090886, 14)
		a = m.M
		b = ak
	case 14:
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 20090900, 19)
		a = m.M
		b = ao
	case 15:
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 20090919, 26)
		a = m.M
		b = as
	case 16:
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		av = *(*int32)(unsafe.Add(a, uint32(au)+12))
		aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 20090945, 62)
		a = m.M
		b = aw
	case 17:
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 20091007, 20)
		a = m.M
		b = aA
	case 18:
		aB = *(*int32)(unsafe.Add(a, uint32(l1)))
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 20091123, 36)
		a = m.M
		b = aE
	case 19:
		aF = *(*int32)(unsafe.Add(a, uint32(l1)))
		aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
		aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 20091159, 14)
		a = m.M
		b = aI
	case 20:
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
		aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 20091173, 19)
		a = m.M
		b = aM
	case 21:
		aN = *(*int32)(unsafe.Add(a, uint32(l1)))
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, 20091192, 28)
		a = m.M
		b = aQ
	case 22:
		aR = *(*int32)(unsafe.Add(a, uint32(l1)))
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 20091220, 24)
		a = m.M
		b = aU
	}
	m.G0 = c + 16
	return b
}
func Fn9909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, g, d, n, x, y, z, o, A, p, B, C, D, E, q int32
	var h, F, G, H, I, J, i, K, e, r, c, s, t, L, N, j int32
	var O, P, Q, R, S, k, T, U, V, W, X, f, u, l, Y, Z int32
	var aa, ab, v int32
	var ac, ad, ae, af int64
	w = m.G0
	b = w - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	o = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 20106744, n)
	a = m.M
	if g != 0 {
		if o != 0 {
			e = n
		} else {
			A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if A&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
				i = 9
				K = Fn9314(m, l1, 19614456, i, 19764915, 10, d+76, 4693, 20110390, 4, d+56, 4717, 19614465, i, d+72, 4836, 19610604, i, d+68, 4766, 19610582, 22, b+28, 4862)
				a = m.M
				e = K
			} else {
				p = 1
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19775650, p)
				a = m.M
				if E != 0 {
					e = p
				} else {
					ac = *(*int64)(unsafe.Add(a, uint32(l1)))
					q = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
					ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = ad
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
					h = 9
					F = Fn9314(m, b+28, 19614456, h, 19764915, 10, d+76, 4693, 20110390, 4, d+56, 4717, 19614465, h, d+72, 4836, 19610604, h, d+68, 4766, 19610582, 22, b+44, 4862)
					a = m.M
					if F != 0 {
						e = q
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(b)+28))
						H = *(*int32)(unsafe.Add(a, uint32(b)+32))
						I = *(*int32)(unsafe.Add(a, uint32(H)+12))
						J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630309, 2)
						a = m.M
						e = J
					}
				}
			}
		}
		if g == 1 {
			l = e
		} else {
			r = 80
			c = d + r
			s = g*r + -80
			t = e
			for {
				if t&1 == 0 {
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if L&128 == 0 {
						P = *(*int32)(unsafe.Add(a, uint32(l1)))
						Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
						S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19774836, 2)
						a = m.M
						if S != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
							k = 9
							T = Fn9314(m, l1, 19614456, k, 19764915, 10, c+76, 4693, 20110390, 4, c+56, 4717, 19614465, k, c+72, 4836, 19610604, k, c+68, 4766, 19610582, 22, b+28, 4862)
							a = m.M
							f = T
						}
					} else {
						ae = *(*int64)(unsafe.Add(a, uint32(l1)))
						N = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(N)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
						af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = af
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
						j = 9
						O = Fn9314(m, b+28, 19614456, j, 19764915, 10, c+76, 4693, 20110390, 4, c+56, 4717, 19614465, j, c+72, 4836, 19610604, j, c+68, 4766, 19610582, 22, b+44, 4862)
						a = m.M
						if O == 0 {
							U = *(*int32)(unsafe.Add(a, uint32(b)+28))
							V = *(*int32)(unsafe.Add(a, uint32(b)+32))
							W = *(*int32)(unsafe.Add(a, uint32(V)+12))
							X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
							a = m.M
							f = X
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				u = s + -80
				if u != 0 {
					c = c + 80
					s = u
					t = f
					continue
				}
				break
				break
			}
			l = f
		}
	} else {
		l = o
	}
	if l != 0 {
		v = 1
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(l1)))
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 20106745, 1)
		a = m.M
		v = ab
	}
	m.G0 = b + 48
	return v
}
func Fn10024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, c, j, h, k, l, n, o, i, g, I, d int32
	var J, K, L, p, q, N, O, r, s, P, Q, t, u, R, S, v int32
	var w, T, U, V, W, X, x, f, e, Y, y, Z, z, A, aa, ab int32
	var B, C, D int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	E = m.G0
	b = E - 128
	m.G0 = b
	Fn10106(m, b+48, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F != 1 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
k:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[85]))
	if H <= G {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
m:
	if l2 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k < 1073741824 {
		o = k
		i = h
		goto f
	}
	g = h
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9427(m, b+88, b+48|4)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 1 {
		goto o
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[85]))
	if K < L {
		goto p
	}
	Fn8601(m, g)
	a = m.M
h:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	if N < O {
		goto i
	}
	Fn8601(m, c)
	a = m.M
b:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	if P < Q {
		goto q
	}
	Fn8601(m, c)
	a = m.M
c:
	if d == 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	if S <= R {
		B = d
		goto j
	}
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
r:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
j:
	Fn8601(m, B)
	a = m.M
	goto a
d:
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	al = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = al
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	if y < Z {
		goto t
	}
	Fn8601(m, c)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	if aa < ab {
		goto s
	}
	B = f
	goto j
u:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8594(m, 19765812, 145, 19613100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	g = i
	goto g
n:
	l = 20198636
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < n {
		g = l
		goto g
	}
	o = n
	i = l
	goto f
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	ak = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+12, 16967925, b+40)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, V)
		a = m.M
	}
	if d != 0 {
		goto v
	}
	f = 0
	goto d
i:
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
	goto b
p:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto i
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
v:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	if X <= W {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	f = d
	goto d
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
	goto e
}
func Fn10039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, b, al, am, y, an, ao, h, z, A, ap, aq, ar, as, B int32
	var C, at, i, au, av, aw, D, ax, ay, j, E, F, az, aA, aB, aC int32
	var G, e, aD, H, aE, c, I, o, aF, p, aG, aH, aI, q, aJ, J int32
	var K, L, aK, N, aL, r, O, P, Q, R, aM, S, k, aN, aO, T int32
	var s, aP, aQ, aR, aS, l, U, V, aT, aU, aV, aW, t, W, aX, X int32
	var d, aY, n, u, Y, v, Z, aa, ab, ac, ad, aZ, x, w, a0, a1 int32
	var a2, ae, a3, a4, af, ag, a5, g, a6, f int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, ah, bG, bH, bI, bJ, ai int64
	_, _ = aj, au
	aj = 0
	ak = m.G0
	b = ak - 192
	m.G0 = b
	a7 = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = a7
	al = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if al == 2 {
		B = 20508548
		goto h
	}
	am = 20508544
	y = b + 64
	an = 0
	ao = m.G0
	h = ao - 32
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = an
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ap
	a8 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a8
	aq = *(*int32)(unsafe.Add(a, _consts[104]))
	if aq != 2 {
		goto i
	}
	Fn4273(m, A)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = z
	as = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if as == ar {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = h + 32
	B = 20508548
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9345(m, b+144, C, B)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 1 {
		goto j
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 192
	return
i:
	Fn8670(m, am, h+8)
	a = m.M
	goto d
k:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 191
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ai)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ai)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	au = 0
	bd = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bd
	av = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if av == 2 {
		G = 20508564
		goto n
	}
	aw = 20508560
	D = b + 64
	ax = 0
	ay = m.G0
	j = ay - 32
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ax
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	az = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = az
	be = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = be
	aA = *(*int32)(unsafe.Add(a, _consts[106]))
	if aA != 2 {
		goto o
	}
	Fn4273(m, F)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = E
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aC == aB {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = j + 32
	G = 20508564
n:
	e = b + 144
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 0
	aE = m.G0
	c = aE - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	I = Fn1799(m, C, aD, c+44)
	a = m.M
	if I < H {
		goto p
	}
	if I == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8810(m, c, o)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto r
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
	J = 1
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	m.G0 = c + 96
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aK != 1 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
o:
	Fn8670(m, aw, j+8)
	a = m.M
	goto e
v:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	bn = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bn
	J = 0
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294967296
	goto b
p:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	if aH == 2 {
		goto x
	}
	Fn8564(m, c+95)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	if aG == aI {
		goto v
	}
	Fn8565(m, c+56, p)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = c + 56
	bj = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bm
	goto b
w:
	Fn8566(m, c+56)
	a = m.M
	goto y
c:
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(int32(4631))<<(uint(ah)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(int32(4606))<<(uint(ah)%64) | base.I64_extend_i32_u(int32(19607764))
	Fn8591(m, b+36, 16968084, b+144)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	g = Fn12723(m, 112)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 51
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	ac = Fn2152(m, k)
	a = m.M
	if ac != 0 {
		goto A
	}
	ad = b + 152
	aZ = m.G0
	x = aZ - 16
	m.G0 = x
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a1 == 2 {
		goto C
	}
	Fn8564(m, x+15)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if a0 == a2 {
		goto D
	}
	Fn8565(m, ad, w)
	a = m.M
E:
	m.G0 = x + 16
	bB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	ae = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	a3 = Fn8801(m, k, b+64, b+52, 19618064)
	a = m.M
	if a3 != 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != -1 {
		bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = bs
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if aL&2 == 0 {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(i+440)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		S = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	k = r
H:
	if k != 0 {
		goto z
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aO + 88
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aN
	if s == 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aQ = *(*int32)(unsafe.Add(a, _consts[89]))
	if aQ == 2 {
		goto J
	}
	aR = 0
	aS = m.G0
	l = aS - 16
	m.G0 = l
	U = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aR
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 191
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	if aT != 2 {
		goto K
	}
	Fn4273(m, V)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = U
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aV == aU {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = l + 16
J:
	aW = *(*int32)(unsafe.Add(a, _consts[90]))
	if aP == aW {
		goto m
	}
	t = b + 112
	W = 0
	aX = m.G0
	X = 48
	d = aX - X
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(W)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aY)
	Fn11411(m, d+36, d+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bw
	m.G0 = d + X
L:
	v = b + 112
	bx = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	goto u
f:
	k = S
	goto H
G:
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Q = Fn12692(m, P, 46)
	a = m.M
	if Q != 0 {
		goto M
	}
	R = P
N:
	aM = Fn3052(m, R)
	a = m.M
	S = aM
	goto f
M:
	R = Q + 1
	goto N
I:
	n = b + 112
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11406(m, l+4)
	a = m.M
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
	goto L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ae = ab
	goto F
D:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8566(m, ad)
	a = m.M
	goto E
}
func Fn10120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, aw, b, ax, ay, az, aA, f, J, K, aB, aC, aD, aE, L, l int32
	var D, aF, g, E, aG, aH, aI, N, O, h, aJ, P, Q, aK, R, aL int32
	var S, T, aM, U, V, W, aN, n, X, Y, Z, q, r, s, aO, aP int32
	var aa, t, aQ, aR, aS, aT, i, ab, ac, aU, aV, aW, aX, F, u, ad int32
	var aY, c, aZ, j, v, ae, w, e, a0, a1, o, af, a2, x, ag, a3 int32
	var a4, a5, a6, ah, y, a7, a8, a9, ba, k, ai, aj, bb, bc, bd, be int32
	var p, ak, bf, G, z, bg, bh, bi, bj, bk, al, bl, am, bm, bn, bo int32
	var A, bp, an, B, ao, bq, ap, d, br, C, aq, ar, as, H, I, at int32
	var au int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN int64
	_, _ = av, aM
	av = 0
	aw = m.G0
	b = aw - 144
	m.G0 = b
	bs = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bs
	ax = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 143
	if ax == 2 {
		L = 20505868
		goto p
	}
	ay = 20505864
	az = 0
	aA = m.G0
	f = aA - 32
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = az
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bt
	aC = *(*int32)(unsafe.Add(a, _consts[108]))
	if aC != 2 {
		goto q
	}
	Fn4273(m, K)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = J
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aE == aD {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = f + 32
	L = 20505868
p:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aF = m.G0
	g = aF - 16
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if E == 20193232 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aG&536870912 != 0 {
		goto b
	}
	aH = Fn2627(m, E, 20193232)
	a = m.M
	if aH != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = -1
i:
	m.G0 = g + 16
	if s < 0 {
		goto r
	}
	if s != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
a:
	m.G0 = b + 144
	return
q:
	Fn8670(m, ay, f+8)
	a = m.M
	goto h
j:
	Fn2144(m, e)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto a
	}
	goto j
k:
	H = 0
	I = as
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto a
	}
	goto j
t:
	B = b + 104
	ao = 0
	bq = m.G0
	ap = 48
	d = bq - ap
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ao)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(br)
	Fn11411(m, d+36, d+47)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = bJ
	m.G0 = d + ap
	C = b + 104
	bK = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	goto d
u:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+87)))
	if a1&16 != 0 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741824 <= o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = o
	if o != 0 {
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
e:
	af = 1
	a2 = m.G0
	x = a2 - 16
	m.G0 = x
	ag = Fn1653(m, e, x+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a3 == 0 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a4, 16900847)
	a = m.M
x:
	m.G0 = x + 16
	if ag == -1 {
		goto y
	}
	H = ag
	I = af
	goto c
r:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aP + 88
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO
	if t == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[89]))
	if aR == 2 {
		goto A
	}
	aS = 0
	aT = m.G0
	i = aT - 16
	m.G0 = i
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aS
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 143
	aU = *(*int32)(unsafe.Add(a, _consts[89]))
	if aU != 2 {
		goto B
	}
	Fn4273(m, ac)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ab
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aW == aV {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 16
A:
	aX = *(*int32)(unsafe.Add(a, _consts[90]))
	if aQ == aX {
		goto v
	}
	F = 48
	u = b + F
	ad = 0
	aY = m.G0
	c = aY - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ad)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aZ)
	Fn11411(m, c+36, c+47)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bx
	m.G0 = c + F
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = b + 48
	by = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	goto a
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aI != 20225472 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if N != -1 {
		W = N
		goto m
	}
D:
	O = Fn2165(m, l)
	a = m.M
	if O != -1 {
		W = O
		goto m
	}
	h = Fn4125(m)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if aJ == P {
		goto E
	}
	Fn4105(m, h)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = -1
	goto i
m:
	aN = Fn1781(m, D, l, W, g+12)
	a = m.M
	if aN != -3 {
		goto F
	}
	q = 0
	r = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	s = r
	goto i
E:
	Q = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if Q != 20193232 {
		goto G
	}
	S = 17036955
	T = P
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aM = Fn4103(m, T, S, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
	goto f
G:
	aK = Fn2627(m, Q, 20193232)
	a = m.M
	if aK != 0 {
		goto I
	}
	R = 17036996
J:
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	S = R
	T = aL
	goto H
I:
	R = 17036955
	goto J
F:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n == 0 {
		X = 0
		q = X
		r = X
		goto g
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		q = n
		r = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	q = n
	r = Y
	goto g
z:
	j = b + 48
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11406(m, i+4)
	a = m.M
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	goto C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	p = Fn3114(m, e, b+88)
	a = m.M
	if p != 0 {
		goto L
	}
	ak = b + 8
	bf = m.G0
	G = bf - 16
	m.G0 = G
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[89]))
	if bh == 2 {
		goto N
	}
	Fn8564(m, G+15)
	a = m.M
N:
	bi = *(*int32)(unsafe.Add(a, _consts[90]))
	if bg == bi {
		goto O
	}
	Fn8565(m, ak, z)
	a = m.M
P:
	m.G0 = G + 16
	bC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bE
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	goto d
y:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = a6 + 88
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5
	if y == 0 {
		H = -1
		I = af
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a8 == 2 {
		goto Q
	}
	a9 = 0
	ba = m.G0
	k = ba - 16
	m.G0 = k
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a9
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 143
	bb = *(*int32)(unsafe.Add(a, _consts[89]))
	if bb != 2 {
		goto R
	}
	Fn4273(m, aj)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ai
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bd == bc {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = k + 16
Q:
	be = *(*int32)(unsafe.Add(a, _consts[90]))
	if a7 != be {
		goto t
	}
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11406(m, k+4)
	a = m.M
	goto n
L:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	if al != 5 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	am = p + 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bl^1986617710|(bm^101) != 0 {
		goto S
	}
	as = 2
	goto k
O:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8566(m, ak)
	a = m.M
	goto P
o:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4730))<<32 | base.I64_extend_i32_u(b+80)
	Fn8591(m, b, 16777953, b+88)
	a = m.M
	A = Fn12723(m, 12)
	a = m.M
	if A == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bp
	bF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A))) = bF
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	goto d
S:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bn^1918990177|(bo^101) != 0 {
		goto o
	}
	as = 0
	goto k
}
func Fn10161(m *base.Module, l0 int32, l1 int64) {
	d := m.M
	var k, l, N, n, g, O, P, o, p, h, q int64
	var Q, r, e, s, R, S, t, u, v, w, f, x, T, U, i, y int32
	var j, V, W, X, Y, z, A, a, B, C, D, E, F, G, H, I int32
	var J, K, L, b, c, Z int32
	if l1 < -62167219200 {
		goto c
	}
	if 253402300799 < l1 {
		goto d
	}
	k = l1 + 62167219200
	l = base.I64_div_u_s(k, int64(31536000))
	N = base.I64_div_u_s(k, int64(86400))
	if l1 < -62135683200 {
		o = 0
		goto e
	}
	n = -1
	g = l + n
	O = base.I64_div_u_s(g, int64(100))
	P = base.I64_div_u_s(g, int64(400))
	o = int64(uint64(g)>>2) - O + P ^ n
e:
	Q = base.I32_rem_u_s(base.I32_wrap_i64(N), int32(365))
	r = base.I32_wrap_i64(o + base.I64_extend_i32_u(Q))
	e = base.I32_wrap_i64(l)
	s = e & 65535
	R = base.I32_rem_u_s(s, int32(100))
	if R == 0 {
		goto f
	}
	t = e & 3
g:
	u = r + 1
	if 32767 <= uint32(r&65535) {
		goto h
	}
	z = base.B2i32(t == 0)
	A = e
	a = u
i:
	if z != 0 {
		goto j
	}
	B = a & 65535
	if uint32(B) < 32 {
		goto k
	}
	if uint32(B) < 60 {
		goto l
	}
	C = a & 65535
	if uint32(C) < 91 {
		goto m
	}
	if uint32(C) < 121 {
		goto n
	}
	D = a & 65535
	if uint32(D) < 152 {
		goto o
	}
	if uint32(D) < 182 {
		goto p
	}
	E = a & 65535
	if uint32(E) < 213 {
		goto q
	}
	if uint32(E) < 244 {
		goto r
	}
	F = a & 65535
	if uint32(F) < 274 {
		goto s
	}
	if uint32(F) < 305 {
		goto t
	}
	if uint32(a&65535) < 335 {
		goto u
	}
	b = 786432
	c = a + -78
a:
	p = 86400
	h = base.I64_rem_s(l1, p)
	if h < 0 {
		goto v
	}
	q = h
w:
	*(*uint32)(unsafe.Add(d, uint32(l0)+8)) = uint32(q)
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = c<<24 | b | A&65535
	Z = 0
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(Z)
	return
d:
	X = 38
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(X)
	Y = 1
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(Y)
	return
c:
	V = 37
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(V)
	W = 1
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(W)
	return
f:
	S = base.I32_rem_u_s(s, int32(400))
	t = S
	goto g
h:
	v = e
	w = u
x:
	f = v + -1
	x = f & 65535
	T = base.I32_rem_u_s(x, int32(100))
	if T == 0 {
		goto y
	}
	i = f & 3
z:
	if i != 0 {
		goto A
	}
	y = 366
B:
	j = base.I32_extend16_s(y + w)
	if j < 1 {
		v = f
		w = j
		goto x
	}
	z = base.B2i32(i == 0)
	A = f
	a = j
	goto i
y:
	U = base.I32_rem_u_s(x, int32(400))
	i = U
	goto z
A:
	y = 365
	goto B
C:
	b = 655360
	c = a + -18
	goto a
D:
	b = 589824
	c = a + 12
	goto a
E:
	b = 524288
	c = a + 43
	goto a
F:
	b = 458752
	c = a + 74
	goto a
G:
	b = 393216
	c = a + 104
	goto a
H:
	b = 327680
	c = a + -121
	goto a
I:
	b = 262144
	c = a + -91
	goto a
J:
	b = 196608
	c = a + -60
	goto a
K:
	b = 131072
	c = a + -31
	goto a
L:
	b = 65536
	c = a
	goto a
t:
	b = 655360
	c = a + -17
	goto a
s:
	b = 589824
	c = a + 13
	goto a
r:
	b = 524288
	c = a + 44
	goto a
q:
	b = 458752
	c = a + 75
	goto a
p:
	b = 393216
	c = a + 105
	goto a
o:
	b = 327680
	c = a + -120
	goto a
n:
	b = 262144
	c = a + -90
	goto a
m:
	b = 196608
	c = a + -59
	goto a
l:
	b = 131072
	c = a + -31
	goto a
k:
	b = 65536
	c = a
	goto a
b:
	b = 720896
	c = L
	goto a
j:
	G = a & 65535
	if uint32(G) < 32 {
		goto L
	}
	if uint32(G) < 61 {
		goto K
	}
	H = a & 65535
	if uint32(H) < 92 {
		goto J
	}
	if uint32(H) < 122 {
		goto I
	}
	I = a & 65535
	if uint32(I) < 153 {
		goto H
	}
	if uint32(I) < 183 {
		goto G
	}
	J = a & 65535
	if uint32(J) < 214 {
		goto F
	}
	if uint32(J) < 245 {
		goto E
	}
	K = a & 65535
	if uint32(K) < 275 {
		goto D
	}
	if uint32(K) < 306 {
		goto C
	}
	if uint32(a&65535) < 336 {
		goto M
	}
	b = 786432
	c = a + -79
	goto a
u:
	L = a + -48
	goto b
M:
	L = a + -49
	goto b
v:
	q = h + p
	goto w
}
func Fn10382(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, N, ao, O, ap, g, n, P, o, aq, c, p, Q, ar, R int32
	var q, as, at, au, av, aw, ax, r, S, ay, az, aA, T, aB, h, s int32
	var U, t, aC, d, u, V, aD, W, v, aE, aF, aG, aH, aI, aJ, w int32
	var X, aK, aL, aM, aN, Y, aO, i, x, Z, y, aP, e, z, aa, aQ int32
	var ab, A, aR, aS, aT, aU, aV, aW, B, ac, aX, aY, aZ, ad, a0, j int32
	var C, ae, D, a1, f, E, af, a2, ag, F, a3, a4, a5, a6, a7, a8 int32
	var G, ah, a9, ba, bb, bc int32
	var k, bd, H, ai, be, bf, bg, bh, I, aj, bi, bj, bk, J, ak, bl int64
	var l, bm, K, al, bn, bo, bp, bq, L, am, br, bs, bt int64
	_, _ = aA, aZ
	an = m.G0
	b = an - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == -1 {
		goto h
	}
	if N == -1 {
		goto i
	}
	Fn10738(m, l0, l1, l2)
	a = m.M
a:
	m.G0 = b + 32
	return
j:
	Fn8594(m, 19632029, 97, 19619700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19631972, 115, 19619700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if -1 < l {
		goto l
	}
	Y = 0
	aO = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	bm = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	i = 1
	K = 0 - l
	x = Y
	Z = 4
	y = Y
m:
	if i+-1 != y {
		B = Z
		ac = y
		goto d
	}
	aP = m.G0
	e = aP - 16
	m.G0 = e
	z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = aa << 1
	if uint32(z) < uint32(ab) {
		goto n
	}
	A = z
o:
	Fn11199(m, e+z, aa, aQ, A)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if N == -1 {
		goto q
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < k {
		goto r
	}
	O = 0
	ap = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bd = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	g = 1
	H = 0 - k
	n = O
	P = 4
	o = O
s:
	if g+-1 != o {
		r = P
		S = o
		goto e
	}
	aq = m.G0
	c = aq - 16
	m.G0 = c
	p = 4
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Q << 1
	if uint32(p) < uint32(R) {
		goto t
	}
	q = p
u:
	Fn11199(m, c+p, Q, ar, q)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 1 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak != int64(-9223372036854775807-1) {
		goto w
	}
	if J == -1 {
		goto j
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bl = base.I64_rem_s(ak, J)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	goto a
b:
	Fn10738(m, b, b+16, l2)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, aN)
		a = m.M
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto a
r:
	if k != 0 {
		goto x
	}
	aA = 0
	bf = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(az)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r+n))) = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ai = int64(uint64(H) >> 32)
	if base.B2i32(ai == 0) == 0 {
		g = g + 1
		H = ai
		n = n + 4
		P = r
		o = S
		goto s
	}
	goto y
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	r = aw
	S = ax
	goto e
t:
	q = R
	goto u
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	m.G0 = c + 16
	goto z
x:
	T = 0
	aB = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	bh = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	h = 1
	I = k
	s = T
	U = 4
	t = T
A:
	if h+-1 != t {
		w = U
		X = t
		goto f
	}
	aC = m.G0
	d = aC - 16
	m.G0 = d
	u = 4
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = V << 1
	if uint32(u) < uint32(W) {
		goto B
	}
	v = u
C:
	Fn11199(m, d+u, V, aD, v)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE != 1 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aL)
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w+s))) = base.I32_wrap_i64(I)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	aj = int64(uint64(I) >> 32)
	if base.B2i32(aj == 0) == 0 {
		h = h + 1
		I = aj
		s = s + 4
		U = w
		t = X
		goto A
	}
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aI
	X = aJ
	goto f
B:
	v = W
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	m.G0 = d + 16
	goto F
c:
	Fn10738(m, b, l1, b+16)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, bc)
		a = m.M
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto a
l:
	if l != 0 {
		goto G
	}
	aZ = 0
	bo = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aY)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(B+x))) = base.I32_wrap_i64(K)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	al = int64(uint64(K) >> 32)
	if base.B2i32(al == 0) == 0 {
		i = i + 1
		K = al
		x = x + 4
		Z = B
		y = ac
		goto m
	}
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	B = aV
	ac = aW
	goto d
n:
	A = ab
	goto o
p:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	m.G0 = e + 16
	goto I
G:
	ad = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	bq = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	j = 1
	L = l
	C = ad
	ae = 4
	D = ad
J:
	if j+-1 != D {
		G = ae
		ah = D
		goto g
	}
	a1 = m.G0
	f = a1 - 16
	m.G0 = f
	E = 4
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = af << 1
	if uint32(E) < uint32(ag) {
		goto K
	}
	F = E
L:
	Fn11199(m, f+E, af, a2, F)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a3 != 1 {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	ba = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ba)
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(G+C))) = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	am = int64(uint64(L) >> 32)
	if base.B2i32(am == 0) == 0 {
		j = j + 1
		L = am
		C = C + 4
		ae = G
		D = ah
		goto J
	}
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	G = a7
	ah = a8
	goto g
K:
	F = ag
	goto L
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	m.G0 = f + 16
	goto O
}
func Fn10464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, as, q, R, at, au, r, I, e, av, S, v, w, h, f, aw int32
	var ax, T, U, ay, az, aA, b, i, J, aB, aC, aD, aE, aF, aG, V int32
	var aH, aI, aJ, aK, W, j, k, g, s, x, aL, X, Y, y, z, aM int32
	var Z, aa, ab, ac, A, ad, ae, af, ag, ah, ai, K, l, B, aN, aj int32
	var L, N, C, aO, O, ak, al, D, d, t, aP, am, P, aQ, an, aR int32
	var E, F, ao, c, u, aS, ap, Q, aT, aq, aU, G, H, n, ar, aV int32
	var o int32
	p = 0
	as = m.G0
	q = as - 16
	m.G0 = q
	if l3 == p {
		n = p
		goto a
	}
	R = q + 8
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != 1 {
		goto n
	}
	S = l0 + 4
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(h) < uint32(f) {
		goto d
	}
	if uint32(v) < uint32(h) {
		goto d
	}
	if f == v {
		goto j
	}
	if f == 0 {
		goto p
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(w+f))))
	if aw <= -65 {
		goto d
	}
p:
	if h == v {
		goto j
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(w+h))))
	if ax <= -65 {
		goto d
	}
j:
	T = h - f
	U = w + f
q:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(R))) = U
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ay != 1 {
		n = p
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA != 47 {
		n = p
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(i) < uint32(J) {
		goto r
	}
	if i == J {
		goto e
	}
s:
	Fn11158(m, b, J, 0, i, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 16
	aV = m.G0
	o = aV - ar
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o))) = 19598501
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(o)
	Fn8594(m, 16780778, o+8, 19598520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	return n
d:
	Fn8634(m, w, v, f, h, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		S = l0 + 12
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(r) {
		goto t
	}
	if r == e {
		goto f
	}
u:
	Fn8634(m, I, r, e, r, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = r - e
	U = I + e
	goto q
t:
	av = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if av < -64 {
		goto u
	}
	goto f
e:
	switch i + -2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		W = 0
	}
z:
	j = W
c:
	if j == 0 {
		n = p
		goto a
	}
	k = 0
A:
	g = l1 + k
	s = l2 - k
	if 7 < uint32(s) {
		goto B
	}
	if l2 == k {
		goto b
	}
	x = 0
C:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	if aL == 58 {
		L = x
		goto g
	}
	X = x + 1
	if s != X {
		x = X
		goto C
	}
	goto b
r:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b+i))))
	if aB < -64 {
		goto s
	}
	goto e
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(aK == 1701603686)
	goto z
w:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	V = b + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if (aG^29559|(aH^115))&65535 != 0 {
		goto E
	}
	j = 1
	goto c
v:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	j = base.B2i32(aF == 29559)
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	j = base.B2i32(aD^1886680168|(aE^115) == 0)
	goto c
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 1886680168 {
		goto D
	}
	j = 1
	goto c
E:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	j = base.B2i32((aI^29798|(aJ^112))&65535 == 0)
	goto c
g:
	N = L + k
	C = N + 1
	if uint32(l2) <= uint32(N) {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if aO != 58 {
		goto k
	}
	O = l2 - C
	ak = l1 + l2
	al = l1 + C
	D = 0
F:
	if D != O {
		goto G
	}
	ao = O
H:
	c = al + ao
I:
	if c == ak {
		goto l
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if u <= -1 {
		goto J
	}
	G = u & 255
	H = c + 1
h:
	switch G + -35 {
	case 0, 28:
		goto l
	default:
		c = H
		goto I
	case 12:
		n = 0
		goto a
	}
B:
	Y = (g + 3) & -4
	if Y == g {
		goto K
	}
	y = Y - g
	z = 0
L:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	if aM == 58 {
		L = z
		goto g
	}
	Z = z + 1
	if y != Z {
		z = Z
		goto L
	}
	aa = s + -8
	if uint32(aa) < uint32(y) {
		l = y
		goto m
	}
	ab = y
	ac = aa
M:
	A = ab
N:
	ad = 16843008
	ae = g + A
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = 976894522
	ah = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ai = -2139062144
	if (ad-(af^ag)|af)&(ad-(ah^ag)|ah)&ai != ai {
		l = A
		goto m
	}
	K = A + 8
	if uint32(K) <= uint32(ac) {
		A = K
		goto N
	}
	l = K
m:
	if s == l {
		goto b
	}
	B = 0
O:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g+l+B))))
	if aN == 58 {
		goto P
	}
	aj = B + 1
	if l2-l-k != aj {
		B = aj
		goto O
	}
	goto b
K:
	ab = 0
	ac = s + -8
	goto M
P:
	L = B + l
	goto g
k:
	if uint32(C) <= uint32(l2) {
		k = C
		goto A
	}
	goto b
Q:
	ao = D
	goto H
G:
	d = al + D
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if t <= -1 {
		goto R
	}
	E = t & 255
	F = d + 1
i:
	if E == 47 {
		D = O - ak + F
		goto F
	}
	goto Q
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = aP & 63
	P = t & 31
	if !(4294967263 < uint32(t)) {
		E = P<<6 | am
		F = d + 2
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	an = am<<6 | aQ&63
	if !(4294967280 <= uint32(t)) {
		E = an | P<<12
		F = d + 3
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	E = an<<6 | aR&63 | P<<18&1835008
	F = d + 4
	goto i
l:
	n = 1
	goto a
J:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ap = aS & 63
	Q = u & 31
	if !(4294967263 < uint32(u)) {
		G = Q<<6 | ap
		H = c + 2
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aq = ap<<6 | aT&63
	if !(4294967280 <= uint32(u)) {
		G = aq | Q<<12
		H = c + 3
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	G = aq<<6 | aU&63 | Q<<18&1835008
	H = c + 4
	goto h
}
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, c, X, b, e, f, Y int32
	var Z, aa, ab, ac, ad int64
	_ = Y
	switch l2 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
a:
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto i
	}
	if l2 == 0 {
		f = 1
		goto c
	}
	e = Fn12723(m, l2)
	a = m.M
	if e == 0 {
		goto j
	}
	if l2 == 0 {
		f = e
		goto c
	}
	base.MemoryCopy(m, e, l1, l2)
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Y = 0
	Z = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	return
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((V+-65)&255) < 26 {
		goto l
	}
	W = 0
m:
	if (W|V)&255 != 111 {
		goto a
	}
	c = j
	goto b
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((N+-65)&255) < 26 {
		goto n
	}
	O = 0
o:
	if (O|N)&255 != 116 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((P+-65)&255) < 26 {
		goto p
	}
	Q = 0
q:
	if (Q|P)&255 != 114 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((R+-65)&255) < 26 {
		goto r
	}
	S = 0
s:
	if (S|R)&255 != 117 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((T+-65)&255) < 26 {
		goto t
	}
	U = 0
u:
	if (U|T)&255 != 101 {
		goto a
	}
	c = 1
	goto b
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((I+-65)&255) < 26 {
		goto w
	}
	J = 0
x:
	if (J|I)&255 != 101 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((K+-65)&255) < 26 {
		goto y
	}
	L = 0
z:
	if (L|K)&255 != 115 {
		goto a
	}
	c = 1
	goto b
A:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((G+-65)&255) < 26 {
		goto B
	}
	H = 0
C:
	if (H|G)&255 != 110 {
		goto a
	}
	c = 1
	goto b
D:
	F = 1
	if d == 49 {
		c = F
		goto b
	}
	switch i + -116 {
	case 0, 5:
		c = F
		goto b
	default:
		goto a
	}
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((u+-65)&255) < 26 {
		goto E
	}
	v = 0
F:
	if (v|u)&255 != 102 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((w+-65)&255) < 26 {
		goto G
	}
	x = 0
H:
	if (x|w)&255 != 97 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((y+-65)&255) < 26 {
		goto I
	}
	z = 0
J:
	if (z|y)&255 != 108 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((A+-65)&255) < 26 {
		goto K
	}
	B = 0
L:
	if (B|A)&255 != 115 {
		goto a
	}
	C = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((D+-65)&255) < 26 {
		goto M
	}
	E = C
N:
	if (E|D)&255 != 101 {
		goto a
	}
	c = C
	goto b
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((n+-65)&255) < 26 {
		goto O
	}
	o = 0
P:
	switch (o|n)&255 + -111 {
	case 0:
		goto Q
	default:
		goto a
	case 10:
		goto v
	}
e:
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((k+-65)&255) < 26 {
		goto R
	}
	l = j
S:
	switch (l|k)&255 + -110 {
	case 0:
		goto k
	case 1:
		goto A
	default:
		goto a
	}
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 48 {
		c = 0
		goto b
	}
	g = 0
	if uint32((d+-65)&255) < 26 {
		goto T
	}
	h = g
U:
	i = h | d
	switch i + -102 {
	case 0, 8:
		c = g
		goto b
	default:
		goto D
	}
T:
	h = 32
	goto U
R:
	l = 32
	goto S
Q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((p+-65)&255) < 26 {
		goto V
	}
	q = 0
W:
	if (q|p)&255 != 102 {
		goto a
	}
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((s+-65)&255) < 26 {
		goto X
	}
	t = r
Y:
	if (t|s)&255 == 102 {
		c = r
		goto b
	}
	goto a
O:
	o = 32
	goto P
V:
	q = 32
	goto W
X:
	t = 32
	goto Y
E:
	v = 32
	goto F
G:
	x = 32
	goto H
I:
	z = 32
	goto J
K:
	B = 32
	goto L
M:
	E = 32
	goto N
B:
	H = 32
	goto C
w:
	J = 32
	goto x
y:
	L = 32
	goto z
n:
	O = 32
	goto o
p:
	Q = 32
	goto q
r:
	S = 32
	goto s
t:
	U = 32
	goto u
l:
	W = 32
	goto m
j:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, D, E, ap, aq, ar, as, x, F, G, y, H, I, J int32
	var i, at, q, z, A, f, K, L, g, N, au, r, av, aw, O, s int32
	var ax, ay, az, aA, k, P, Q, aB, aC, aD, aE, t, R, aF, S, c int32
	var aG, l, u, T, v, aH, U, V, W, d, n, X, aI, aJ, aK, aL int32
	var Y, aM, o, Z, aN, aa, ab, ac, ad, aO, B, aP, j, w, C, ae int32
	var af, p, aQ, h, e, ag, ah int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, ai, aj, ak, al, am int64
	an = m.G0
	b = an - 160
	m.G0 = b
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if D == 2 {
		goto k
	}
	E = D
l:
	if E&1 == 0 {
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if ap&255 == 0 {
		goto n
	}
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((aq+-1)&255) {
		goto o
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ar)
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10909(m, b+72, as, l2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G != -1 {
		goto p
	}
	if F == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= H {
		J = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I == 0 {
		goto b
	}
	J = I
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
a:
	m.G0 = b + 160
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	if r != 0 {
		goto r
	}
	d = b + 8
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aI == 3 {
		goto t
	}
	aJ = Fn8991(m, d)
	a = m.M
	Y = aJ
u:
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
v:
	aN = Fn4118(m, o, n)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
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
	if aN != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a9
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO
	goto a
x:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto a
y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
A:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = Fn862(m, au, g)
	a = m.M
	if r == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	U = 0
	goto c
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto C
	}
	z = 1
g:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
D:
	L = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
k:
	E = ao
	goto l
C:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = Fn12723(m, i)
	a = m.M
	if q == 0 {
		goto z
	}
	if i == 0 {
		z = q
		goto g
	}
	base.MemoryCopy(m, q, at, i)
	z = q
	goto g
B:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aw + 88
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = av
	if s == 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[89]))
	if ay == 2 {
		goto F
	}
	az = 0
	aA = m.G0
	k = aA - 16
	m.G0 = k
	P = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = az
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 159
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	if aB != 2 {
		goto G
	}
	Fn4273(m, Q)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aD == aC {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = k + 16
F:
	aE = *(*int32)(unsafe.Add(a, _consts[90]))
	if ax == aE {
		goto x
	}
	t = b + 120
	R = 0
	aF = m.G0
	S = 48
	c = aF - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aG)
	Fn11411(m, c+36, c+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aU
	m.G0 = c + S
H:
	v = b + 120
	aV = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	U = 1
	goto c
E:
	l = b + 120
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11406(m, k+4)
	a = m.M
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
	goto H
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
w:
	ba = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	B = b + 72 | 4
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto J
	}
	C = 1
i:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = 72
	p = b + af
	aQ = m.G0
	h = aQ - 48
	m.G0 = h
	e = Fn12722(m, af)
	a = m.M
	if e == ae {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	be = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = be
	ai = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = h + 48
	Fn9035(m, b+40)
	a = m.M
	goto a
j:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aK != 1 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aL != 0 {
		goto j
	}
	Y = b + 32
	goto u
M:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	w = Fn12722(m, j)
	a = m.M
	if w == 0 {
		goto M
	}
	if j == 0 {
		C = w
		goto i
	}
	base.MemoryCopy(m, w, aP, j)
	C = w
	goto i
K:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10922(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, b, t, ab, ac, ad, ae, p, u, A, af, B, C, D, E, F int32
	var G, ag, v, w, H, I, J, ah, q, ai, aj, ak, al, am, an, K int32
	var L, N, ao, ap, r, j, x, aq, ar, O, s, P, Q, R, as, at int32
	var au, av, aw, k, l, n, o, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, S, T, e, f, g, aH, aI, aJ, aK, U, aL, aM, aN, h, aO int32
	var i, aP, aQ, y, aR, aS, aT, z, aU, c, aV, d int32
	var aW, aX, V, W, aY, X, Y, Z int64
	_, _ = af, aR
	aa = m.G0
	b = aa - 160
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	if t <= -1 {
		goto h
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = t + 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ac == ab {
		goto i
	}
	ad = 0
	ae = m.G0
	p = ae - 16
	m.G0 = p
	u = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if u == 1 {
		goto j
	}
	A = u
k:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(A)
	if u != 1 {
		goto c
	}
	af = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(B)
	if B == C {
		goto l
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[92]))
	if E == D {
		goto m
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[94])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[92])) = F
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(F)
	v = D
n:
	w = *(*int32)(unsafe.Add(a, uint32(G+v)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	J = v + 4
	if E<<2 != J {
		v = J
		goto n
	}
	if ag == 0 {
		goto c
	}
	Fn12725(m, G)
	a = m.M
c:
	m.G0 = p + 16
i:
	q = l0 + 40
	Fn9376(m, b+104, q, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 1 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	r = ak
	j = aj
	x = al
f:
	if x != 1 {
		goto p
	}
	if r != 0 {
		goto q
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ar + 88
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	if s == aq {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	y = 0
g:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aS + -1
	m.G0 = b + 160
	return y
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 159
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Z)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Z)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aU = m.G0
	c = aU - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 159
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	if t != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = ad
	goto k
m:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(ah)
	goto c
l:
	Fn10203(m, p+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8567(m, r, aP, aQ)
	a = m.M
	goto b
p:
	aO = m.G0
	i = aO - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(i))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if R == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 144
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = Fn9377(m, as, b+24)
	a = m.M
	if at != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	aX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 20
	V = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4722))<<(uint(V)%64) | base.I64_extend_i32_u(b+144)
	W = base.I64_extend_i32_u(int32(4631)) << (uint(V) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+64, 16968091, b+24)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, aw)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		e = l
		f = k
		g = n
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	if ax < ay {
		goto x
	}
	Fn8601(m, o)
	a = m.M
	e = l
	f = k
	g = n
a:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn12726(m, aI)
		a = m.M
	}
	if -1 < f {
		goto y
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aK, 16907809)
	a = m.M
	h = aJ
d:
	if h == 0 {
		goto r
	}
	if g == 0 {
		y = h
		goto g
	}
	Fn12726(m, e)
	a = m.M
	y = h
	goto g
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	aW = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9409(m, b+24, q)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 1 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		r = L
		j = K
		x = N
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, ap)
	a = m.M
	r = L
	j = K
	x = N
	goto f
x:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = l
		f = k
		g = n
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		e = l
		f = k
		g = n
		goto a
	}
	Fn2144(m, o)
	a = m.M
	e = l
	f = k
	g = n
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 144
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = Fn9377(m, az, b+24)
	a = m.M
	if aA != 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	aY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	X = base.I64_extend_i32_u(int32(4631)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+76, 16967280, b+24)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, aD)
		a = m.M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = aF
	f = aE
	g = aG
	goto a
y:
	if e != 0 {
		U = 0
		aL = Fn3050(m, e, f, 1, U, U)
		a = m.M
		h = aL
		goto d
	}
	if f == 0 {
		h = 20275416
		goto d
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aN, 16907861)
	a = m.M
	h = aM
	goto d
u:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, aW, b, J, aX, aY, aZ, a0, w, K, Y, a1, Z, aa, ab, ac int32
	var ad, ae, a2, L, N, af, ag, ah, a3, a4, ai, q, r, a5, aj, ak int32
	var a6, a7, a8, x, a9, k, ba, al, bb, bc, f, am, an, bd, ao, be int32
	var ap, bf, aq, bg, ar, bh, bi, as, s, h, g, at, O, d, y, z int32
	var A, au, bj, bk, P, bl, Q, av, aw, bm, B, R, ax, bn, S, bo int32
	var T, bp, U, t, C, bq, ay, u, br, D, bs, az, aA, V, bt, bu int32
	var aB, bv, bw, bx, l, W, by, bz, aC, E, bA, bB, bC, bD, n, aD int32
	var aE, bE, bF, bG, bH, F, aF, bI, aG, e, bJ, o, G, aH, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, X, bT, j, aI, aJ, aK, aL, aM, bU int32
	var aN, aO, aP, bV, H, v, bW, bX, aQ, I, aR, aS, bY, p, bZ, b0 int32
	var aT, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, i, c, cb, cc, cd, ce, aU int64
	_, _ = a1, b1
	aV = 0
	aW = m.G0
	b = aW - 128
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J <= -1 {
		goto r
	}
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = J + 1
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aY == aX {
		goto s
	}
	aZ = 0
	a0 = m.G0
	w = a0 - 16
	m.G0 = w
	K = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if K == 1 {
		goto t
	}
	Y = K
u:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(Y)
	if K != 1 {
		goto e
	}
	a1 = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(Z)
	if Z == aa {
		goto v
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	if ac == ab {
		goto w
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[93]))
	a2 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[94])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[92])) = ad
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(ad)
	L = ab
x:
	N = *(*int32)(unsafe.Add(a, uint32(ae+L)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	if ag != 0 {
		goto j
	}
	Fn2144(m, N)
	a = m.M
j:
	ah = L + 4
	if ac<<2 != ah {
		L = ah
		goto x
	}
	if a2 == 0 {
		goto e
	}
	Fn12725(m, ae)
	a = m.M
e:
	m.G0 = w + 16
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = b + 93
	q = a4
y:
	if q == -1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = base.B2i32(r == q)
	if r == q {
		goto A
	}
	aj = r
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	if a5 == 0 {
		q = r
		goto y
	}
	ak = 7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19760452
	a6 = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if a6 != 2 {
		goto C
	}
	as = 20539656
D:
	s = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto k
	}
	at = g + -7
	if uint32(g) < uint32(at) {
		goto E
	}
	O = at
F:
	d = 0
G:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	z = base.I32_extend8_s(y)
	if z < 0 {
		goto H
	}
	if ((h+3)&-4-h-d)&3 != 0 {
		goto I
	}
	if uint32(O) <= uint32(d) {
		t = d
		goto l
	}
	A = d
J:
	au = h + A
	bj = *(*int32)(unsafe.Add(a, uint32(au+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	if (bj|bk)&-2139062144 != 0 {
		t = A
		goto l
	}
	P = A + 8
	if uint32(P) < uint32(O) {
		A = P
		goto J
	}
	t = P
l:
	if uint32(g) <= uint32(t) {
		u = t
		goto b
	}
	C = t
K:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(h+C))))
	if bq < 0 {
		u = C
		goto b
	}
	ay = C + 1
	if g != ay {
		C = ay
		goto K
	}
k:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
L:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if br != 1 {
		goto M
	}
	D = Fn12723(m, 8)
	a = m.M
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(D))) = 19760000
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bs + -1
	H = D
	v = 19760016
m:
	if H != 0 {
		goto O
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bX + 88
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	if I == bW {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto c
	}
	Fn2144(m, I)
	a = m.M
c:
	aT = 0
P:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = b2 + -1
	m.G0 = b + 128
	return aT
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Fn8567(m, H, bZ, b0)
	a = m.M
	goto c
Q:
	bY = m.G0
	p = bY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(p))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn8594(m, 16780778, p+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bV + -1
	if aP != 1 {
		goto Q
	}
	H = aN
	v = aO
	goto m
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	if W == 0 {
		aN = aI
		aO = aJ
		aP = aK
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bU + -1
	aT = W
	goto P
R:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bT = m.G0
	j = bT - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 127
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aU)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aU)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bS = m.G0
	X = bS - 16
	m.G0 = X
	if J != -1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, X+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = aZ
	goto u
w:
	a3 = 0
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(a3)
	goto e
v:
	Fn10203(m, w+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = bQ
	aO = bP
	aP = bR
	goto n
C:
	k = b + 16
	ba = 20539652
	al = b + 112
	bb = 0
	bc = m.G0
	f = bc - 64
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bb
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	b5 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b5
	bd = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	ao = 20539656
	be = *(*int32)(unsafe.Add(a, _consts[118]))
	if be != 2 {
		goto X
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	Fn4273(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[85])) = am
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bf == ap {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = f + 64
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh != 0 {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = bi
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	a7 = Fn8815(m, b+16, 19766285, 24)
	a = m.M
	if a7 != 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	x = Fn12723(m, 12)
	a = m.M
	if x == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a9
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(x))) = b4
	H = x
	v = 19765380
	goto m
A:
	aj = q + 1
	goto B
X:
	Fn11273(m, f+24, ba, f)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if b6 == 1 {
		b7 = *(*int64)(unsafe.Add(a, uint32(f)+56))
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(f)+48))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(f)+40))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(f)+32))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = ca
		*(*int32)(unsafe.Add(a, uint32(k))) = 1
		goto f
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	bg = *(*int32)(unsafe.Add(a, _consts[119]))
	if bg != 0 {
		goto Y
	}
	ar = aq
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ar
	goto f
Y:
	ar = ao
	goto Z
E:
	O = 0
	goto F
b:
	if uint32(u) < uint32(g) {
		d = u
		goto G
	}
	goto k
I:
	u = d + 1
	goto b
H:
	i = 1103806595072
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[120]))))
	switch bl + -2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		c = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto L
g:
	u = U + 1
	goto b
d:
	T = d + 2
	if uint32(g) <= uint32(T) {
		c = 0
		goto a
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(h+T))))
	if bp <= -65 {
		U = T
		goto g
	}
	c = 2203318222848
	goto a
ad:
	R = int32(*(*int8)(unsafe.Add(a, uint32(h+aw))))
	switch y + -240 {
	case 0:
		goto ae
	default:
	case 4:
		goto af
	}
	if 2 < uint32((z+15)&255) {
		c = i
		goto a
	}
	if R < -64 {
		goto h
	}
	c = i
	goto a
ag:
	B = int32(*(*int8)(unsafe.Add(a, uint32(h+av))))
	switch y + -224 {
	case 0:
		goto ah
	default:
	case 13:
		goto ai
	}
	if uint32((z+31)&255) < 12 {
		goto aj
	}
	if z&-2 != -18 {
		c = i
		goto a
	}
	if B < -64 {
		goto d
	}
	c = i
	goto a
ak:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h+Q))))
	if -65 < bm {
		c = i
		goto a
	}
	U = Q
	goto g
ac:
	aw = d + 1
	if uint32(aw) < uint32(g) {
		goto ad
	}
	c = 0
	goto a
ab:
	av = d + 1
	if uint32(av) < uint32(g) {
		goto ag
	}
	c = 0
	goto a
aa:
	Q = d + 1
	if uint32(Q) < uint32(g) {
		goto ak
	}
	c = 0
	goto a
ai:
	if -97 < B {
		c = i
		goto a
	}
	goto d
ah:
	if B&-32 == -96 {
		goto d
	}
	c = i
	goto a
aj:
	if B < -64 {
		goto d
	}
	c = i
	goto a
h:
	ax = d + 2
	if uint32(ax) < uint32(g) {
		goto al
	}
	c = 0
	goto a
af:
	if -113 < R {
		c = i
		goto a
	}
	goto h
ae:
	if uint32((R+112)&255) < 48 {
		goto h
	}
	c = i
	goto a
al:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(h+ax))))
	if !(bn <= -65) {
		c = 2203318222848
		goto a
	}
	S = d + 3
	if uint32(g) <= uint32(S) {
		c = 0
		goto a
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(h+S))))
	if bo < -64 {
		U = S
		goto g
	}
	c = 3302829850624
	goto a
M:
	az = *(*int32)(unsafe.Add(a, uint32(as)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < V {
		goto am
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bu, 16907809)
	a = m.M
	l = bt
i:
	if l == 0 {
		goto S
	}
	W = Fn862(m, az, l)
	a = m.M
	if W == 0 {
		goto an
	}
	aI = az
	aJ = r
	aK = aV
	goto o
am:
	if aA != 0 {
		aB = 0
		bv = Fn3050(m, aA, V, 1, aB, aB)
		a = m.M
		l = bv
		goto i
	}
	if V == 0 {
		l = 20275416
		goto i
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bx, 16907861)
	a = m.M
	l = bw
	goto i
an:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bz + 88
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = by
	if E == 0 {
		goto ao
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bB = *(*int32)(unsafe.Add(a, _consts[89]))
	if bB == 2 {
		goto ap
	}
	bC = 0
	bD = m.G0
	n = bD - 16
	m.G0 = n
	aD = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bC
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 127
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	if bE != 2 {
		goto aq
	}
	Fn4273(m, aE)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aD
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bG == bF {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = n + 16
ap:
	bH = *(*int32)(unsafe.Add(a, _consts[90]))
	if bA == bH {
		goto R
	}
	F = b + 64
	aF = 0
	bI = m.G0
	aG = 48
	e = bI - aG
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aF)
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bJ)
	Fn11411(m, e+36, e+47)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = ce
	m.G0 = e + aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = bL
	aJ = bK
	aK = bM
	goto o
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	o = b + 64
	G = Fn12722(m, 8)
	a = m.M
	if G != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11406(m, n+4)
	a = m.M
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(G))) = 19765396
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aH)
	goto ar
V:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, c, aj, ak, al, H, I, J, u, am, an, K, n, d, ao, h int32
	var v, L, ap, e, aq, w, x, ar, as, at, au, N, O, y, P, o int32
	var p, av, aw, Q, R, ax, q, ay, S, T, az, f, aA, z, U, aB int32
	var A, aC, B, j, aD, V, aE, W, X, aF, k, Y, aG, i, r, aH int32
	var b, aI, g, aJ int32
	var Z, aK, l, C, s, aa, D, aL, E, F, ab, ac, ad, G, ae, t int64
	var af, ag, ah int64
	_, _ = aj, al
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 20104101
	Z = *(*int64)(unsafe.Add(a, _consts[121]))
	if Z != 0 {
		D = Z
		goto d
	}
	aK = *(*int64)(unsafe.Add(a, _consts[122]))
	l = aK
e:
	if l == -1 {
		goto f
	}
	aj = 0
	C = l + 1
	s = *(*int64)(unsafe.Add(a, _consts[122]))
	ak = base.B2i32(s == l)
	if s == l {
		goto g
	}
	aa = s
h:
	*(*int64)(unsafe.Add(a, _consts[122])) = aa
	if ak == 0 {
		l = s
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[121])) = C
	D = C
d:
	aL = *(*int64)(unsafe.Add(a, _consts[123]))
	if D == aL {
		goto i
	}
	al = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	if H != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, _consts[123])) = D
	u = I
k:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20539808
	if l1&1 == am {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, _consts[126]))
	if an != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = -1
	K = int32(uint32(l1) >> 1)
	if K != 0 {
		goto n
	}
	o = 255
	F = 0
	p = u
b:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = aw + 1
	Q = base.B2i32(o&255 == av) & base.B2i32(p == 8)
	if Q != 0 {
		goto o
	}
	R = o
p:
	if Q != 0 {
		goto q
	}
	ab = base.I64_extend_i32_u(p)<<32 | F
r:
	B = R
	ae = ab
	j = 20539808
s:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	if V != 0 {
		goto t
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
t:
	W = 255
	if B&W == W {
		m.G0 = c + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae | base.I64_extend_i32_u(B)&255
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4949))<<(uint(ah)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ah)%64) | base.I64_extend_i32_u(c)
	aI = m.G0
	g = aI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16780415
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 20102880
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	r = 20105040
	aH = m.G0
	b = aH - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto v
	}
	if uint32(d) < uint32(d) {
		goto w
	}
	t = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = m.G0
	i = aG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(i))) = 20103752
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 20103792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = 16
	aF = m.G0
	k = aF - X
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c + X
	Y = 20102832
	Fn9160(m, 0, k+8, Y, k+12, Y, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 20104864, 111, 20104920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = C
	goto h
i:
	J = *(*int32)(unsafe.Add(a, _consts[125]))
	if J == -1 {
		goto y
	}
	u = J + 1
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 255
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	ay = Fn8682(m, c+16, 20103024, l0, l1)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay == 0 {
		goto z
	}
	T = 255
	if S&T != T {
		goto A
	}
	az = m.G0
	f = az - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 20102920
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 20103008
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ax = m.G0
	q = ax - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(q+15)
	Fn8594(m, 16780778, q, 20105024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = l0
	d = K
B:
	ao = m.G0
	h = ao - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	v = Fn12360(m, 2, h+8, 1, h+4)
	a = m.M
	if v == 0 {
		goto C
	}
	if v == 76 {
		goto D
	}
	L = v
E:
	*(*int32)(unsafe.Add(a, _consts[127])) = L
	e = -1
F:
	m.G0 = h + 16
	if e != -1 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, _consts[128]))
	if aq == 20103312 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 20103312
H:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	ar = *(*int32)(unsafe.Add(a, _consts[128]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if at != 0 {
		O = n
		y = d
		P = x
		goto c
	}
	N = c + 16
I:
	E = *(*int64)(unsafe.Add(a, uint32(N)))
	o = base.I32_wrap_i64(E)
	F = E & 4294967040
	p = base.I32_wrap_i64(int64(uint64(E) >> 32))
	goto b
J:
	o = 255
	F = 0
	p = P
	goto b
c:
	if y != 0 {
		n = O
		d = y
		goto B
	}
	goto J
K:
	if uint32(d) < uint32(e) {
		goto u
	}
	O = n + e
	y = d - e
	P = e
	goto c
G:
	au = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if e != 0 {
		goto K
	}
	N = 20104552
	goto I
C:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = ap
	goto F
D:
	L = 8
	goto E
o:
	R = -1
	goto p
q:
	ab = 0
	goto r
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = A
	ae = G
	j = aC
	goto s
A:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = base.I32_wrap_i64(ad)
	G = ad & -256
	goto a
z:
	z = 255
	ac = 0
	if S&z != 3 {
		A = z
		G = ac
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.T0[aB].(func(*base.Module, int32))(m, U)
	a = m.M
	A = z
	G = ac
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	af = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11464(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, b, o, H, I, aA, J, aB, aC, aD, aE, q, z, K, aF, L int32
	var N, O, P, Q, R, aG, A, B, S, T, U, aH, V, C, aI, aJ int32
	var W, aK, aL, aM, g, e, aN, aO, X, r, aP, aQ, aR, aS, i, Y int32
	var Z, aT, aU, aV, aW, D, s, aa, aX, c, aY, j, t, ab, ac, ad int32
	var u, ae, E, aZ, a0, af, a1, a2, a3, h, F, a4, a5, ag, v, a6 int32
	var a7, a8, a9, k, ah, ai, ba, bb, bc, bd, w, aj, be, ak, d, bf int32
	var l, x, al, am, an, y, ao, ap, f, bg, n, G, aq, bh, ar, as int32
	var at, bi, p, bj, bk, bl, bm, au, av, aw, ax, bn, ay int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI int64
	_ = aF
	az = m.G0
	b = az - 128
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if J != 0 {
		goto o
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aA
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aC == aB {
		goto q
	}
	aD = 0
	aE = m.G0
	q = aE - 16
	m.G0 = q
	z = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if z == 1 {
		goto r
	}
	K = z
s:
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(K)
	if z != 1 {
		goto c
	}
	aF = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(L)
	if L == N {
		goto t
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	if P == O {
		goto u
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	aG = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[94])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[92])) = Q
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(Q)
	A = O
v:
	B = *(*int32)(unsafe.Add(a, uint32(R+A)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, B)
	a = m.M
g:
	U = A + 4
	if P<<2 != U {
		A = U
		goto v
	}
	if aG == 0 {
		goto c
	}
	Fn12725(m, R)
	a = m.M
c:
	m.G0 = q + 16
q:
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	C = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if -1 < C {
		goto w
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aJ, 16907809)
	a = m.M
	g = aI
d:
	if g == 0 {
		goto x
	}
	e = Fn4396(m, g)
	a = m.M
	if e != 0 {
		goto h
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aO + 88
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	if r == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = *(*int32)(unsafe.Add(a, _consts[89]))
	if aQ == 2 {
		goto z
	}
	aR = 0
	aS = m.G0
	i = aS - 16
	m.G0 = i
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aR
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 127
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	if aT != 2 {
		goto A
	}
	Fn4273(m, Z)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = Y
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aV == aU {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = i + 16
z:
	aW = *(*int32)(unsafe.Add(a, _consts[90]))
	if aP == aW {
		goto B
	}
	D = 48
	s = b + D
	aa = 0
	aX = m.G0
	c = aX - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aa)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aY)
	Fn11411(m, c+36, c+47)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = br
	m.G0 = c + D
h:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	if e != 0 {
		goto C
	}
	u = b + 48
	bs = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(f)))
	if bE == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bg == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+32))
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if G == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq == 0 {
		goto E
	}
	m.T0[aq].(func(*base.Module, int32))(m, G)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bh != 0 {
		Fn12726(m, G)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	bF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bI
	ay = 0
F:
	m.G0 = b + 128
	return ay
o:
	Fn4781(m, J)
	a = m.M
	goto p
r:
	K = aD
	goto s
u:
	aH = 0
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(aH)
	goto c
t:
	Fn10203(m, q+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j = b + 48
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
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
w:
	if V != 0 {
		W = 0
		aK = Fn3050(m, V, C, 1, W, W)
		a = m.M
		g = aK
		goto d
	}
	if C == 0 {
		g = 20275416
		goto d
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aM, 16907861)
	a = m.M
	g = aL
	goto d
A:
	Fn11406(m, i+4)
	a = m.M
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	goto h
b:
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = F
	ay = 1
	goto F
H:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
D:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[85]))
	if bl < bm {
		goto I
	}
	Fn8601(m, n)
	a = m.M
	goto a
J:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	if p == 0 {
		goto b
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	if bj < bk {
		goto H
	}
	Fn8601(m, p)
	a = m.M
	goto b
C:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	E = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < E {
		goto K
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a0, 16907809)
	a = m.M
	h = aZ
f:
	if h == 0 {
		goto L
	}
	F = Fn2167(m, e, h)
	a = m.M
	if F != 0 {
		goto l
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = a5 + 88
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a4
	if v == 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a7 == 2 {
		goto N
	}
	a8 = 0
	a9 = m.G0
	k = a9 - 16
	m.G0 = k
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a8
	ai = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 127
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	if ba != 2 {
		goto O
	}
	Fn4273(m, ai)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ah
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bc == bb {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = k + 16
N:
	bd = *(*int32)(unsafe.Add(a, _consts[90]))
	if a6 == bd {
		goto P
	}
	w = b + 88
	aj = 0
	be = m.G0
	ak = 48
	d = be - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aj)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bf)
	Fn11411(m, d+36, d+47)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bz
	m.G0 = d + ak
l:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if F != 0 {
		goto J
	}
	y = b + 88
	bA = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
P:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	l = b + 88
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
L:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ae != 0 {
		af = 0
		a1 = Fn3050(m, ae, E, 1, af, af)
		a = m.M
		h = a1
		goto f
	}
	if E == 0 {
		h = 20275416
		goto f
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a3, 16907861)
	a = m.M
	h = a2
	goto f
O:
	Fn11406(m, k+4)
	a = m.M
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	goto l
I:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
}
func Fn11687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, h, u, i, v, w, x, y, z, A, B, C, D, E, F int32
	var G, k, H, I, J, K, f, l, L, N, O, n, P, Q, R, S int32
	var T, U, V, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, d, o, am, an, ao, ap, aq, ar, c, p, as, q int32
	var r, s, e, at, au, av, aw, ax, ay, az, aA, aB, g int32
	var aC, aD, aE, aF int64
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19775954, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if v != 0 {
		c = 1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto e
	}
	x = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if x != 0 {
		c = 1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19775963, 3)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19776222, 2)
	a = m.M
	if F != 0 {
		c = 1
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G+(H+-1)&-8+8, l1)
	a = m.M
	if J == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
	as = Fn8678(m, b+8, 19775973, 14, b+4, 4711)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	s = q | r
	if q != p {
		g = s
		goto b
	}
	if r&1 != 0 {
		g = s
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if at&128 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, 19630533, 2)
	a = m.M
	g = ax
b:
	m.G0 = b + 48
	return g & 1
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if W&128 != 0 {
		goto g
	}
	j = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19774836, 2)
	a = m.M
	if aa != 0 {
		c = j
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19775966, 7)
	a = m.M
	if ae != 0 {
		c = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19776222, 2)
	a = m.M
	if ai != 0 {
		c = j
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aj != 0 {
		goto h
	}
	ak = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = ak
	goto a
e:
	K = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if K != 0 {
		c = 1
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	L = Fn9216(m, l, 19775963, 3)
	a = m.M
	if L != 0 {
		c = f
		goto a
	}
	N = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if N != 0 {
		c = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O+(P+-1)&-8+8, b+32)
	a = m.M
	if R != 0 {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19630309, 2)
	a = m.M
	if V != 0 {
		c = 1
		goto a
	}
	goto c
g:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	am = Fn9216(m, o, 19775966, 7)
	a = m.M
	if am != 0 {
		c = d
		goto a
	}
	an = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if an != 0 {
		c = d
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ao != 1 {
		goto i
	}
	ap = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if ap == 0 {
		goto d
	}
	c = d
	goto a
h:
	al = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = al
	goto a
d:
	ar = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = ar
	goto a
i:
	aq = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if aq != 0 {
		c = d
		goto a
	}
	goto d
f:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 19774971, 1)
	a = m.M
	g = aB
	goto b
}
func Fn11752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, d, i, v, j, w, x, y, z, A, B, C, D, E, F int32
	var G, H, l, I, J, K, L, g, n, N, O, P, o, Q, R, S int32
	var T, U, V, W, X, k, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, e, p, an, ao, ap, aq, ar, as, c, q, at int32
	var r, s, t, f, au, av, aw, ax, ay, az, aA, aB, aC, h int32
	var aD, aE, aF, aG int64
	u = m.G0
	b = u - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775954, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if w != 0 {
		c = 1
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto e
	}
	y = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630303, 3)
	a = m.M
	if y != 0 {
		c = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19775963, 3)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19776222, 2)
	a = m.M
	if G != 0 {
		c = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, H+(I+-1)&-8+8, l1)
	a = m.M
	if K == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(q)
	at = Fn8678(m, b+8, 19775973, 14, b+4, 4711)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	t = r | s
	if r != q {
		h = t
		goto b
	}
	if s&1 != 0 {
		h = t
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if au&128 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 19630533, 2)
	a = m.M
	h = ay
b:
	m.G0 = b + 48
	return h & 1
c:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if X&128 != 0 {
		goto g
	}
	k = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19774836, 2)
	a = m.M
	if ab != 0 {
		c = k
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19775966, 7)
	a = m.M
	if af != 0 {
		c = k
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19776222, 2)
	a = m.M
	if aj != 0 {
		c = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ak != 0 {
		goto h
	}
	al = Fn8815(m, l1, 19642217, 5)
	a = m.M
	c = al
	goto a
e:
	L = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630306, 3)
	a = m.M
	if L != 0 {
		c = 1
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	N = Fn9216(m, n, 19775963, 3)
	a = m.M
	if N != 0 {
		c = g
		goto a
	}
	O = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if O != 0 {
		c = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, P+(Q+-1)&-8+8, b+32)
	a = m.M
	if S != 0 {
		c = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630309, 2)
	a = m.M
	if W != 0 {
		c = 1
		goto a
	}
	goto c
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	an = Fn9216(m, p, 19775966, 7)
	a = m.M
	if an != 0 {
		c = e
		goto a
	}
	ao = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if ao != 0 {
		c = e
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ap != 1 {
		goto i
	}
	aq = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if aq == 0 {
		goto d
	}
	c = e
	goto a
h:
	am = Fn8815(m, l1, 19642222, 4)
	a = m.M
	c = am
	goto a
d:
	as = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = as
	goto a
i:
	ar = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if ar != 0 {
		c = e
		goto a
	}
	goto d
f:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 19774971, 1)
	a = m.M
	h = aC
	goto b
}
func Fn11812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, u, i, v, w, x, y, z, A, B, C int32
	var D, j, E, F, e, k, G, H, l, I, J, K, L, N, c, n int32
	var O, o, p, q, d, P, Q, R, S, T, U, V, W, X, f int32
	var Y, Z int64
	r = m.G0
	b = r - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1712
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19777399, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if t != 0 {
		c = 1
	} else {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if u&128 != 0 {
			F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if F != 0 {
				c = 1
			} else {
				Y = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = Y
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19630584
				Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = Z
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				k = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
				G = Fn9216(m, k, 19775912, 4)
				a = m.M
				if G != 0 {
					c = e
				} else {
					H = Fn9216(m, b+20, 19776222, 2)
					a = m.M
					if H != 0 {
						c = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = 19777224
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19777208
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19777192
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19777176
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19777160
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19777144
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19776900
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19777128
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19777112
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 + 1380
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 1352
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 1328
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 1704
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 1700
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 1312
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 1696
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 1708
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 52
						l = 9
						I = Fn9323(m, b+36, 19777356, 4, 19777284, l, b+56, l)
						a = m.M
						if I != 0 {
							c = e
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(b)+36))
							K = *(*int32)(unsafe.Add(a, uint32(b)+40))
							L = *(*int32)(unsafe.Add(a, uint32(K)+12))
							N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19630309, 2)
							a = m.M
							c = N
						}
					}
				}
			}
		} else {
			i = 1
			v = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if v != 0 {
				c = i
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19775912, 4)
				a = m.M
				if z != 0 {
					c = i
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(l1)))
					B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					C = *(*int32)(unsafe.Add(a, uint32(B)+12))
					D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
					a = m.M
					if D != 0 {
						c = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = 19777224
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19777208
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19777192
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19777176
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19777160
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19777144
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19776900
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19777128
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19777112
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 + 1380
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 1352
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 1328
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 1704
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 1700
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 1312
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 1696
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 1708
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 36
						j = 9
						E = Fn9323(m, l1, 19777356, 4, 19777284, j, b+56, j)
						a = m.M
						c = E
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(n)
	O = Fn8678(m, b+12, 19775963, 3, b+8, 4990)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	q = o | p
	if o != n {
		f = q
	} else {
		if p&1 != 0 {
			f = q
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
	m.G0 = b + 128
	return f & 1
}
func Fn11894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, aa, c, R, t, ab, N, E, v, S, ac, F, G, O, H, I int32
	var w, x, ad, ae, af, ag, ah, ai, P, aj, ak, T, u, J, K, L int32
	var Q, al, f, g, am, A, U, B, V, y, an, W, h, i, ao, C int32
	var X, D, Y, z, ap, Z, j, k, e, l, n, o, p, q, r, s int32
	var d, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	b = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch R {
	default:
		n = b
		o = b
		p = b
		q = b
		r = b
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = Fn12723(m, 52)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = R
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(r)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+50)))
		*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(aq)
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(s)+48)))
		*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(ar)
		ay = *(*int64)(unsafe.Add(a, uint32(s)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(s)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(s)+24))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(s)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d))) = aD
		m.G0 = c + 32
		return
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11121(m, u, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = j
	o = e
	p = k
	q = e
	r = l
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 76695845 <= uint32(h) {
		goto e
	}
	i = h * 28
	if i != 0 {
		goto u
	}
	j = 4
	k = b
	e = h
	l = i
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 76695845 <= uint32(f) {
		goto e
	}
	g = f * 28
	if g != 0 {
		goto v
	}
	j = 4
	k = b
	e = f
	l = g
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != 0 {
		goto w
	}
	K = b
	L = 0
d:
	Q = Fn12723(m, 28)
	a = m.M
	if Q == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn11894(m, Q, al)
	a = m.M
	n = ak
	o = Q
	p = K
	q = L
	r = b
	goto b
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = Fn12723(m, 28)
	a = m.M
	if P == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11894(m, P, aj)
	a = m.M
	n = ag
	o = ah
	p = ai
	q = P
	r = af
	goto b
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = b
	o = ae
	p = b
	q = b
	r = b
	goto b
g:
	E = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac != E {
		goto x
	}
	if v != 0 {
		goto y
	}
	w = E
	x = 1
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	n = v
	o = w
	p = v
	q = x
	r = ad
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		n = t
		o = 1
		p = b
		q = b
		r = b
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = Fn12723(m, t)
	a = m.M
	if N == 0 {
		goto t
	}
	if t == 0 {
		goto z
	}
	base.MemoryCopy(m, N, ab, t)
z:
	n = t
	o = N
	p = b
	q = b
	r = b
	goto b
x:
	O = 0
	if v != 0 {
		goto A
	}
	w = O
	x = 4
	goto c
y:
	F = v << 1
	G = Fn12723(m, F)
	a = m.M
	if G == 0 {
		goto s
	}
	if F == 0 {
		w = E
		x = G
		goto c
	}
	base.MemoryCopy(m, G, S, F)
	w = E
	x = G
	goto c
A:
	H = v << 3
	I = Fn12723(m, H)
	a = m.M
	if I == 0 {
		goto r
	}
	if H == 0 {
		w = O
		x = I
		goto c
	}
	base.MemoryCopy(m, I, S, H)
	w = O
	x = I
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		K = 0
		L = 1
		goto d
	}
	J = Fn12723(m, u)
	a = m.M
	if J == 0 {
		goto p
	}
	if u == 0 {
		K = u
		L = J
		goto d
	}
	base.MemoryCopy(m, J, T, u)
	K = u
	L = J
	goto d
v:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = Fn12723(m, g)
	a = m.M
	if A == 0 {
		goto n
	}
	if f == 0 {
		j = A
		k = b
		e = f
		l = g
		goto a
	}
	U = f
	B = 0
	V = b
B:
	if g == B {
		j = A
		k = V
		e = f
		l = g
		goto a
	}
	Fn11894(m, c+4, am+B)
	a = m.M
	y = A + B
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = an
	as = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(y))) = au
	W = U + -1
	if W != 0 {
		U = W
		B = B + 28
		V = y
		goto B
	}
	j = A
	k = y
	e = f
	l = g
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = Fn12723(m, i)
	a = m.M
	if C == 0 {
		goto m
	}
	if h == 0 {
		j = C
		k = b
		e = h
		l = i
		goto a
	}
	X = h
	D = 0
	Y = b
C:
	if i == D {
		j = C
		k = Y
		e = h
		l = i
		goto a
	}
	Fn11894(m, c+4, ao+D)
	a = m.M
	z = C + D
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ap
	av = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = ax
	Z = X + -1
	if Z != 0 {
		X = Z
		D = D + 28
		Y = z
		goto C
	}
	j = C
	k = z
	e = h
	l = i
	goto a
}
func Fn12275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aN, c, aO, q, h, C, aP, aQ, aR, u, b, D, ad, E, ae, af int32
	var aS, i, F, ag, ah, aT, ai, aj, G, H, aU, aV, aW, aX, ak, al int32
	var v, I, am, an, aY, j, J, ao, ap, aZ, aq, ar, K, L, a0, a1 int32
	var a2, a3, a4, a5, w, N, a6, O, x, y, z, a7, k, P, as, at int32
	var a8, au, av, Q, R, a9, ba, bb, bc, aw, ax, bd, d, r, be, ay int32
	var S, bf, az, bg, e, s, A, aA, aB, aC, bh, l, t, p, T, B int32
	var bi, aD, n, aE, U, aF, bj, bk, f, bl, aG, g, V, W, X, bm int32
	var aH, bn, o, Y, aI, aJ, bo, aK, aL, Z, aa, bp, bq, br, bs, bt int32
	var bu, ab, ac, aM, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF int64
	aN = m.G0
	c = aN - 32
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h != 0 {
		goto m
	}
	u = q
	b = 0
a:
	D = b + (l4 - l3)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = ad - E
	if uint32(D) <= uint32(ae) {
		v = E
		I = ad
		am = ae
		goto e
	}
	af = 1
	aS = m.G0
	i = aS - 16
	m.G0 = i
	F = D + E
	if uint32(D) <= uint32(F) {
		goto n
	}
	ag = 0
	Fn8633(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11158(m, q, C, 0, h, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	u = aR
	b = aQ
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(h) < uint32(C) {
		goto o
	}
	if h == C {
		u = q
		b = h
		goto a
	}
	goto f
o:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(q+h))))
	if aP <= -65 {
		goto f
	}
	u = q
	b = h
	goto a
e:
	if uint32(b) <= uint32(am) {
		goto p
	}
	an = 1
	aY = m.G0
	j = aY - 16
	m.G0 = j
	J = b + v
	if uint32(b) <= uint32(J) {
		goto q
	}
	ao = 0
	Fn8633(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = al
	I = ak
	am = ak - al
	goto e
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 8
	aj = ah << 1
	if uint32(F) < uint32(aj) {
		goto s
	}
	G = F
t:
	if uint32(G) < uint32(ai) {
		goto u
	}
	H = G
v:
	Fn12274(m, i+4, ah, aT, H, af, af)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aU != 1 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	G = aj
	goto t
u:
	H = ai
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	m.G0 = i + 16
	goto r
b:
	y = O + b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	if x != y {
		goto g
	}
	z = 1
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	P = z + x
	if uint32(z) <= uint32(P) {
		goto x
	}
	as = 0
	Fn8633(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if b == 0 {
		O = w
		x = N
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, a6+w, u, b)
	O = w
	x = N
	goto b
p:
	if b == 0 {
		O = v
		x = I
		goto b
	}
	w = v
	N = I
	goto h
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = a5
	N = a4
	goto h
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = 8
	ar = ap << 1
	if uint32(J) < uint32(ar) {
		goto z
	}
	K = J
A:
	if uint32(K) < uint32(aq) {
		goto B
	}
	L = K
C:
	Fn12274(m, j+4, ap, aZ, L, an, an)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a0 != 1 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, a1, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = ar
	goto A
B:
	L = aq
	goto C
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3
	m.G0 = j + 16
	goto y
g:
	aw = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = 35
	*(*uint8)(unsafe.Add(a, uint32(ax+y))) = uint8(bd)
	if l3 == l4 {
		A = l3
		goto c
	}
	d = l3
E:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto F
	}
	e = d + 1
	s = r & 255
d:
	if 13 < uint32(s) {
		A = e
		goto c
	}
	if int32(1)<<(uint(s)%32)&9728 == 0 {
		A = e
		goto c
	}
	if e != l4 {
		d = e
		goto E
	}
	A = e
c:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	aA = aw
	aB = ax
G:
	Fn12296(m, c+8, c+16)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = bh
	t = aA
	p = aC
	T = aB
I:
	if l == 0 {
		aA = t
		aB = T
		goto G
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.I32_extend8_s(B) <= -1 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&28)+uint32(_consts[129])))
	if int32(uint32(bi)>>(uint(B)%32))&1 != 0 {
		goto i
	}
	aD = 1
	n = aD
J:
	if l != n {
		goto K
	}
	g = l
	V = 0
	W = p
	X = aD
j:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) <= uint32(bm-t) {
		ab = t
		ac = T
		goto k
	}
	aH = 1
	bn = m.G0
	o = bn - 16
	m.G0 = o
	Y = g + t
	if uint32(g) <= uint32(Y) {
		goto L
	}
	aI = 0
	Fn8633(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 8
	av = at << 1
	if uint32(P) < uint32(av) {
		goto N
	}
	Q = P
O:
	if uint32(Q) < uint32(au) {
		goto P
	}
	R = Q
Q:
	Fn12274(m, k+4, at, a8, R, z, z)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9 != 1 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Q = av
	goto O
P:
	R = au
	goto Q
R:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bc
	m.G0 = k + 16
	goto M
F:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ay = be & 63
	S = r & 31
	if !(4294967263 < uint32(r)) {
		e = d + 2
		s = S<<6 | ay
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	az = ay<<6 | bf&63
	if !(4294967280 <= uint32(r)) {
		e = d + 3
		s = az | S<<12
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	e = d + 4
	s = az<<6 | bg&63 | S<<18&1835008
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bv
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = bC
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bx
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bF
	by = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	m.G0 = c + 32
	return
i:
	aG = 3
	g = aG
	V = l + -1
	W = B*aG + 19762264
	X = p + 1
	goto j
S:
	if uint32(l) <= uint32(n+-1) {
		goto T
	}
	g = n
	V = l - n
	W = p
	X = aE
	goto j
K:
	aE = p + n
	U = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if U <= -1 {
		goto U
	}
	aF = 1
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>3)&536870908)+uint32(_consts[129])))
	if int32(uint32(bj)>>(uint(U)%32))&aF == 0 {
		n = n + aF
		goto J
	}
U:
	goto S
T:
	bk = m.G0
	f = bk - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19778828
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 0 {
		goto V
	}
	base.MemoryCopy(m, ac+ab, W, g)
V:
	aM = ab + g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	l = V
	t = aM
	p = X
	T = ac
	goto I
W:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = bu
	ac = bt
	goto k
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = 8
	aL = aJ << 1
	if uint32(Y) < uint32(aL) {
		goto X
	}
	Z = Y
Y:
	if uint32(Z) < uint32(aK) {
		goto Z
	}
	aa = Z
aa:
	Fn12274(m, o+4, aJ, bo, aa, aH, aH)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bp != 1 {
		goto ab
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Z = aL
	goto Y
Z:
	aa = aK
	goto aa
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs
	m.G0 = o + 16
	goto W
}
func Fn12292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, aB, s, h, v, aC, aa, i, ab, y, ac, aD, aE, b, aF, ad int32
	var z, A, c, B, aG, C, ae, aH, j, D, af, ag, aI, ah, ai, E int32
	var F, aJ, aK, aL, aM, aN, G, aO, t, k, w, aP, aj, l, ak, H int32
	var al, aQ, aR, d, aS, am, I, J, e, K, aT, L, an, aU, n, N int32
	var ao, ap, aV, aq, ar, O, P, aW, aX, aY, aZ, a0, Q, a1, u, o int32
	var x, a2, as, p, at, R, au, a3, a4, f, a5, av, S, T, g, U int32
	var a6, V, aw, a7, q, W, ax, ay, a8, az, aA, X, Y, a9, ba, bb int32
	var bc, bd, Z, be int32
	if l2 == l3 {
		goto a
	}
	r = l2 - l3
	if uint32(r) < uint32(l2) {
		goto l
	}
	if l3 == 0 {
		goto b
	}
m:
	Fn11158(m, l1, l2, 0, r, 20106648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	if l4&255 == 2 {
		goto n
	}
	s = l1
	h = r
o:
	if h == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.I32_extend8_s(v) <= -1 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&28)+uint32(_consts[130])))
	if int32(uint32(aC)>>(uint(v)%32))&1 != 0 {
		goto c
	}
	aa = 1
	i = aa
p:
	if h != i {
		goto q
	}
	z = s
	A = 0
	c = h
	B = aa
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(aG-C) {
		G = C
		goto e
	}
	ae = 1
	aH = m.G0
	j = aH - 16
	m.G0 = j
	D = c + C
	if uint32(c) <= uint32(D) {
		goto r
	}
	af = 0
	Fn8633(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l1+r))))
	if aB <= -65 {
		goto m
	}
	goto b
n:
	if l5&255 != 2 {
		goto s
	}
	t = l1
	k = r
t:
	if k == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.I32_extend8_s(w) <= -1 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&28)+uint32(_consts[131])))
	if int32(uint32(aP)>>(uint(w)%32))&1 != 0 {
		goto f
	}
	aj = 1
	l = aj
u:
	if k != l {
		goto v
	}
	I = t
	J = 0
	e = k
	K = aj
g:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e) <= uint32(aT-L) {
		Q = L
		goto h
	}
	an = 1
	aU = m.G0
	n = aU - 16
	m.G0 = n
	N = e + L
	if uint32(e) <= uint32(N) {
		goto w
	}
	ao = 0
	Fn8633(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 3
	z = v*ad + 19762264
	A = h + -1
	c = ad
	B = s + 1
	goto d
x:
	if uint32(h) <= uint32(i+-1) {
		goto y
	}
	z = s
	A = h - i
	c = i
	B = ab
	goto d
q:
	ab = s + i
	y = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if y <= -1 {
		goto z
	}
	ac = 1
	aD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&536870908)+uint32(_consts[130])))
	if int32(uint32(aD)>>(uint(y)%32))&ac == 0 {
		i = i + ac
		goto p
	}
z:
	goto x
y:
	aE = m.G0
	b = aE - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19778828
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c == 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aO+G, z, c)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G + c
	s = B
	h = A
	goto o
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = aN
	goto e
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = 8
	ai = ag << 1
	if uint32(D) < uint32(ai) {
		goto C
	}
	E = D
D:
	if uint32(E) < uint32(ah) {
		goto E
	}
	F = E
F:
	Fn12274(m, j+4, ag, aI, F, ae, ae)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aJ != 1 {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	E = ai
	goto D
E:
	F = ah
	goto F
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	m.G0 = j + 16
	goto B
s:
	u = l1
	o = r
H:
	if o == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.I32_extend8_s(x) <= -1 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&28)+uint32(_consts[132])))
	if int32(uint32(a2)>>(uint(x)%32))&1 != 0 {
		goto i
	}
	as = 1
	p = as
I:
	if o != p {
		goto J
	}
	S = u
	T = 0
	g = o
	U = as
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(a6-V) {
		Z = V
		goto k
	}
	aw = 1
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	W = g + V
	if uint32(g) <= uint32(W) {
		goto K
	}
	ax = 0
	Fn8633(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = 3
	I = w*am + 19762264
	J = k + -1
	e = am
	K = t + 1
	goto g
L:
	if uint32(k) <= uint32(l+-1) {
		goto M
	}
	I = t
	J = k - l
	e = l
	K = ak
	goto g
v:
	ak = t + l
	H = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if H <= -1 {
		goto N
	}
	al = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&536870908)+uint32(_consts[131])))
	if int32(uint32(aQ)>>(uint(H)%32))&al == 0 {
		l = l + al
		goto u
	}
N:
	goto L
M:
	aR = m.G0
	d = aR - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19778828
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a1+Q, I, e)
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + e
	t = K
	k = J
	goto t
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = a0
	goto h
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = 8
	ar = ap << 1
	if uint32(N) < uint32(ar) {
		goto Q
	}
	O = N
R:
	if uint32(O) < uint32(aq) {
		goto S
	}
	P = O
T:
	Fn12274(m, n+4, ap, aV, P, an, an)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aW != 1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	O = ar
	goto R
S:
	P = aq
	goto T
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	m.G0 = n + 16
	goto P
i:
	av = 3
	S = x*av + 19762264
	T = o + -1
	g = av
	U = u + 1
	goto j
V:
	if uint32(o) <= uint32(p+-1) {
		goto W
	}
	S = u
	T = o - p
	g = p
	U = at
	goto j
J:
	at = u + p
	R = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if R <= -1 {
		goto X
	}
	au = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>3)&536870908)+uint32(_consts[132])))
	if int32(uint32(a3)>>(uint(R)%32))&au == 0 {
		p = p + au
		goto I
	}
X:
	goto V
W:
	a4 = m.G0
	f = a4 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19778828
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 0 {
		goto Y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, be+Z, S, g)
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z + g
	u = U
	o = T
	goto H
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = bd
	goto k
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = 8
	aA = ay << 1
	if uint32(W) < uint32(aA) {
		goto aa
	}
	X = W
ab:
	if uint32(X) < uint32(az) {
		goto ac
	}
	Y = X
ad:
	Fn12274(m, q+4, ay, a8, Y, aw, aw)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9 != 1 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	X = aA
	goto ab
ac:
	Y = az
	goto ad
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	m.G0 = q + 16
	goto Z
}
