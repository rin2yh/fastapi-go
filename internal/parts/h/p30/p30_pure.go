//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p29"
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
	ax = 16790442
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b4 == h {
		goto E
	}
	b5 = Fn4469(m)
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
	Fn2323(m, w)
	a = m.M
f:
	aJ = 19583368
	j = 0
	aK = 16784304
	ch = m.G0
	x = ch - 16
	m.G0 = x
	ci = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ci == j {
		goto G
	}
	cj = Fn4469(m)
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
	cx = Fn4470(m, aV, cu)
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
	cG = Fn4469(m)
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
	c6 = Fn4470(m, bd, c3)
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
	bn = Fn9540(m, b)
	a = m.M
	if -1 < bn {
		goto ad
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dc, 16876201)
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
	Fn2323(m, I)
	a = m.M
i:
	bF = 19619644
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
	bH = 17018054
	ao = 0
	dl = m.G0
	c = dl - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	J = Fn5126(m, bH, ao)
	a = m.M
	if J < ao {
		r = ao
		goto j
	}
	if J != 0 {
		goto ag
	}
	r = 19619644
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
	Fn2323(m, K)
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
	Fn2323(m, L)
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
	cN = Fn88(m, l0, cM, a3, 16784221, a3)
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
	Fn87(m, l0, cR, a8, cP, a8, a5, 16927563, B)
	a = m.M
	goto b
V:
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = Fn4474(m, cJ)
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
	Fn87(m, l0, cY, cZ, c0, c1, c2, 16781910, cX)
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
	ba = 16791400
ar:
	cW = Fn88(m, l0, cV, cU, ba, 0)
	a = m.M
	goto b
ap:
	a9 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = Fn88(m, l0, cS, a9, 16877155, a9)
	a = m.M
	goto b
aq:
	ba = 16791420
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
	Fn2323(m, O)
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
	ah = base.B2i32(D == 19638760)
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
	dj = Fn3339(m, b, bA, bm, 0)
	a = m.M
	am = dj
	goto af
ad:
	bo = 0
	dd = Fn3308(m, b, bn, 1, bo, bo)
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
	Fn2323(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(bP))) = r
	goto h
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dm
	if J == 1 {
		dn = Fn5127(m, c+8, c+4)
		a = m.M
		r = dn
		goto j
	}
	do = Fn5128(m, c+8, c+4, 0, J)
	a = m.M
	r = do
	goto j
}
func Fn171(m *base.Module, l0 int32) int32 {
	a := m.M
	var bf, b, F, G, h, k, H, I, bg, J, K, L, N, bh, bi, O int32
	var q, P, Q, bj, R, r, i, l, S, T, bk, U, V, W, X, bl int32
	var Y, Z, bm, aa, bn, bo, bp, ab, bq, br, ac, j, bs, ad, bt, bu int32
	var ae, s, af, n, c, ag, bv, bw, bx, t, by, ah, bz, ai, aj, bA int32
	var ak, bB, al, bC, bD, bE, am, an, bF, u, ao, ap, aq, ar, bG, v int32
	var bH, as, bI, at, au, av, bJ, bK, bL, w, bM, d, bN, bO, aw, ax int32
	var bP, bQ, ay, bR, bS, bT, bU, az, e, aA, bV, bW, bX, x, bY, aB int32
	var bZ, aC, aD, y, aE, b0, aF, b1, b2, aG, b3, aH, b4, z, aI, aJ int32
	var aK, aL, b5, A, b6, aM, b7, aN, aO, aP, b8, f, aQ, b9, ca, cb int32
	var B, cc, aR, cd, aS, aT, ce, aU, cf, aV, cg, aW, ch, ci, cj, ck int32
	var C, aX, aY, aZ, a0, cl, D, cm, a1, cn, a2, co, cp, g, a3, cq int32
	var a4, cr, a5, cs, a6, ct, cu, a7, cv, a8, cw, a9, o, ba, cx, E int32
	var bb, bc, cy, p, cz, bd, be int32
	_, _, _ = bG, b5, cl
	bf = m.G0
	b = bf - 32
	m.G0 = b
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto e
	}
	O = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Fn209(m, l0)
	a = m.M
	if P != 0 {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bj == 0 {
		bb = Q
		goto k
	}
	R = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q != 0 {
		bd = 0
		be = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = r + 1
	if r == 4000 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bh, 16891482)
	a = m.M
	goto j
u:
	k = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(h+788)))
	I = 8192
	if uint32(H+I) < uint32(k) {
		N = 0
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if bg != 0 {
		K = 1
		L = H
		goto x
	}
	Fn4007(m, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h+788)))
	K = base.B2i32(uint32(k) <= uint32(J+I))
	L = J
x:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(k))
w:
	m.G0 = k
	if N == 0 {
		goto j
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = be + -1
	m.G0 = b + 32
	return bd
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bd = p
	be = cz
	goto l
e:
	p = 0
	goto b
k:
	if bb != 0 {
		goto e
	}
	bc = Fn165(m, l0)
	a = m.M
	if bc == 0 {
		goto y
	}
	cy = Fn68(m, 0, 5, l0, 53)
	a = m.M
	if cy != 0 {
		p = bc
		goto b
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	goto e
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		goto z
	}
	Z = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bm + -1
	E = Y
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
	bb = E
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bl, 16891482)
	a = m.M
	goto n
v:
	l = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(l) {
		X = 0
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bk != 0 {
		V = 1
		W = S
		goto B
	}
	Fn4007(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(l) <= uint32(U+T))
	W = U
B:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(l))
A:
	m.G0 = l
	if X == 0 {
		goto n
	}
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != bn {
		ab = aa
		goto C
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = bp
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+ab<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if ac == 0 {
		goto p
	}
	j = ac
E:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs != 1215 {
		goto F
	}
	ad = 8
	bt = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	*(*int32)(unsafe.Add(a, uint32(l0+ad))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bu
	s = 1
q:
	if s != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		o = af
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn165(m, l0)
	a = m.M
	if c == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bv {
		t = ag
		goto G
	}
	bw = Fn64(m, l0)
	a = m.M
	if bw < 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bx
G:
	by = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(by+t<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bz != 53 {
		ai = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ai = ah
I:
	aj = ai
J:
	if aj == 0 {
		goto g
	}
	bA = Fn165(m, l0)
	a = m.M
	if bA == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = Fn142(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	am = 16
	an = b + am
	bF = m.G0
	u = bF - am
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = an
	ao = -5
	if al == ao {
		goto K
	}
	ap = al + 1
L:
	aq = -5
	if ak == aq {
		goto M
	}
	ar = ak + 1
N:
	bG = Fn89(m, l0, bD, bC, ap, bB, ar, 16834332, an)
	a = m.M
	m.G0 = u + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if as == v {
		at = v
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bI
O:
	if at == 0 {
		goto c
	}
s:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = a9
	o = a9
f:
	ba = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx + -1
	E = o
	goto o
r:
	a7 = l0 + 88
	cv = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cv + -1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8 != 0 {
		p = a8
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	E = cw
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = -1
	goto q
p:
	s = 0
	goto q
F:
	ae = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ae != 0 {
		j = ae
		goto E
	}
	goto p
c:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, cp, 16)
	a = m.M
	if g != 0 {
		goto P
	}
Q:
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		o = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if av != bJ {
		w = av
		goto R
	}
	bK = Fn64(m, l0)
	a = m.M
	if bK < 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bL
R:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(bM+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 1 {
		az = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	bO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aw = Fn793(m, bO)
	a = m.M
	if aw != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
h:
	if e == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bV {
		x = aA
		goto U
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bX
U:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bY+x<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bZ != 22 {
		aC = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aC = aB
W:
	aD = aC
X:
	if aD == 0 {
		goto d
	}
	y = Fn210(m, l0)
	a = m.M
	if y == 0 {
		goto d
	}
	aE = 0
	b0 = Fn66(m, aE, 12, l0)
	a = m.M
	if b0 == aE {
		goto d
	}
	aF = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(y+32)))
	b4 = m.G0
	z = b4 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	aI = -5
	if aG == aI {
		goto Y
	}
	aJ = aG + 1
Z:
	aK = -5
	if aH == aK {
		goto aa
	}
	aL = aH + 1
ab:
	b5 = Fn89(m, l0, b1, b2, aJ, b3, aL, 16977510, aF)
	a = m.M
	m.G0 = z + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(b6+88)))
	if aM == A {
		aN = A
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = b7
ac:
	if aN != 0 {
		goto s
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto J
K:
	ap = ao
	goto L
M:
	ar = aq
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		o = aO
		goto f
	}
	aP = 0
	b8 = Fn66(m, aP, 13, l0)
	a = m.M
	if b8 == aP {
		goto a
	}
	f = Fn210(m, l0)
	a = m.M
	if f == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aQ != b9 {
		B = aQ
		goto ad
	}
	ca = Fn64(m, l0)
	a = m.M
	if ca < 0 {
		goto ae
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cb
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cc+B<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd != 22 {
		aS = 0
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aS = aR
af:
	aT = aS
ag:
	if aT == 0 {
		goto a
	}
	ce = Fn210(m, l0)
	a = m.M
	if ce == 0 {
		goto a
	}
	aU = 0
	cf = Fn66(m, aU, 12, l0)
	a = m.M
	if cf == aU {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+32)))
	cg = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ch = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = Fn142(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = m.G0
	C = ck - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	aX = -5
	if aW == aX {
		goto ah
	}
	aY = aW + 1
ai:
	aZ = -5
	if aV == aZ {
		goto aj
	}
	a0 = aV + 1
ak:
	cl = Fn89(m, l0, ci, ch, aY, cg, a0, 16977447, b)
	a = m.M
	m.G0 = C + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm+88)))
	if a1 == D {
		a2 = D
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = cn
al:
	if a2 != 0 {
		goto s
	}
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto h
t:
	e = az
	goto h
T:
	ax = Fn75(m, l0, aw)
	a = m.M
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		e = 0
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = 20
	bR = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+ay)))
	bU = Fn3795(m, ax, 1, bP, bQ, bR, bS, bT)
	a = m.M
	az = bU
	goto t
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto X
Y:
	aJ = aI
	goto Z
aa:
	aL = aK
	goto ab
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto ag
ah:
	aY = aX
	goto ai
aj:
	a0 = aZ
	goto ak
P:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(g+a3))) = co
	cq = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = cq + n<<2
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cs = *(*int32)(unsafe.Add(a, uint32(cr+a5)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cs
	*(*int32)(unsafe.Add(a, uint32(g))) = 1215
	a6 = 8
	ct = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(g+a6))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cu+a5))) = g
	goto Q
}
func Fn191(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, ab, j, s, ac, ad, bd, ae, af, ag, ah, be, k, bf, t, bg int32
	var bh, bi, bj, ai, bk, bl, D, aj, bm, bn, ak, bo, al, bp, am, bq int32
	var E, an, ao, l, u, ap, aq, br, ar, as, at, au, bs, bt, bu, F int32
	var bv, av, aw, bw, bx, by, ax, bz, bA, G, bB, bC, n, ay, bD, v int32
	var az, H, I, J, K, L, w, aA, x, aB, aC, aD, aE, bE, aF, aG int32
	var bF, bG, bH, aH, bI, bJ, N, bK, bL, o, aI, bM, p, aJ, d, bN int32
	var bO, O, bP, P, g, bQ, c, aK, bR, bS, aL, bT, aM, aN, aO, f int32
	var y, z, bU, A, bV, bW, bX, bY, aP, bZ, b0, aQ, b1, Q, aR, B int32
	var aS, aT, b2, b3, aU, aV, b4, aW, aX, b5, b6, b7, R, b8, b9, ca int32
	var cb, S, T, cc, U, aY, V, aZ, a0, q, cd, ce, cf, W, cg, ch int32
	var ci, h, cj, X, a1, i, Y, Z, a2, ck, a3, cl, cm, cn, co, cp int32
	var a4, a5, a6, cq, a7, cr, cs, r, ct, e, a8, C, cu, a9, cv, ba int32
	var cw, bb, b, bc, cx int32
	_, _, _, _ = bO, bP, bQ, bS
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		b = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != bg {
		goto i
	}
	bh = Fn64(m, l0)
	a = m.M
	if -1 < bh {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = k
a:
	bc = l0 + 88
	cx = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cx + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, be, 16891482)
	a = m.M
	goto h
u:
	s = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(s) {
		ah = 0
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bd != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn4007(m, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = base.B2i32(uint32(s) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(s))
w:
	m.G0 = s
	if ah == 0 {
		goto h
	}
	goto g
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bj+t<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	bl = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	D = Fn261(m, l0)
	a = m.M
	if D == 0 {
		goto j
	}
	aj = 0
	bm = Fn68(m, aj, 5, l0, 12)
	a = m.M
	if bm == aj {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto y
	}
	b = D
	goto a
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		b = k
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	b = k
	goto a
k:
	b = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		b = k
		goto a
	}
	E = Fn261(m, l0)
	a = m.M
	if E == 0 {
		goto b
	}
	an = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	if ao == 4000 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ak = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if al == ak {
		am = ak
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bp
A:
	if am == 0 {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
m:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn2579(m, 4)
	a = m.M
	if F == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv != 0 {
		goto n
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto C
	}
	bw = Fn5331(m)
	a = m.M
	bx = Fn4006(m, bw, 1)
	a = m.M
	if bx == 0 {
		goto D
	}
C:
	Fn95(m, l0)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		n = 0
		goto c
	}
	ax = l0 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	bA = Fn70(m, l0, 12)
	a = m.M
	if bA == 0 {
		goto o
	}
	G = Fn261(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB == 0 {
		n = G
		goto c
	}
	bC = Fn4469(m)
	a = m.M
	if bC == 0 {
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	n = 0
c:
	ay = l0 + 88
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + -1
	if n != 0 {
		goto F
	}
	p = F
	aJ = bu
	d = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto H
	}
	bO = Fn4493(m)
	a = m.M
	c = 0
d:
	if c != 0 {
		goto I
	}
	aK = p
J:
	Fn2582(m, aK)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = Fn1228(m, bR)
	a = m.M
n:
	aL = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bT + -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bs, 16891482)
	a = m.M
	goto m
z:
	u = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aq = 8192
	if uint32(ap+aq) < uint32(u) {
		au = 0
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		as = 1
		at = ap
		goto L
	}
	Fn4007(m, l)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l+788)))
	as = base.B2i32(uint32(u) <= uint32(ar+aq))
	at = ar
L:
	au = as & base.B2i32(uint32(at+-16384) <= uint32(u))
K:
	m.G0 = u
	if au == 0 {
		goto m
	}
	goto l
I:
	if d < 1 {
		goto p
	}
	aM = d & 3
	if uint32(d) < 4 {
		aR = 0
		goto M
	}
	aN = 0
	aO = aN
	f = aN
N:
	y = 4
	z = c + y
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	A = p + f
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(bU+f))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	bX = *(*int32)(unsafe.Add(a, uint32(A+y)))
	*(*int32)(unsafe.Add(a, uint32(bW+f+y))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(A+aP)))
	*(*int32)(unsafe.Add(a, uint32(bY+f+aP))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(A+aQ)))
	*(*int32)(unsafe.Add(a, uint32(b0+f+aQ))) = b1
	Q = aO + y
	if d&2147483644 != Q {
		aO = Q
		f = f + 16
		goto N
	}
	if aM == 0 {
		goto p
	}
	aR = Q
M:
	B = aR << 2
	aS = aM
O:
	aT = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	b3 = *(*int32)(unsafe.Add(a, uint32(p+B)))
	*(*int32)(unsafe.Add(a, uint32(b2+B))) = b3
	aU = aS + -1
	if aU != 0 {
		B = B + aT
		aS = aU
		goto O
	}
p:
	Fn2582(m, p)
	a = m.M
	aV = l0 + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = b4 + -1
	aW = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	if aX != b5 {
		R = aX
		goto P
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = b7
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+R<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca != aW {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T+-1 < S {
		q = S
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = T<<2 + cc + -4
	aY = T
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aZ+-4) < 3 {
		goto S
	}
	if aZ != 0 {
		q = V
		goto r
	}
S:
	a0 = aY + -1
	if 0 < a0 {
		U = U + -4
		aY = a0
		goto R
	}
	q = V
r:
	if q == 0 {
		b = S
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if c != 0 {
		goto T
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = Fn3888(m, 1, cf)
	a = m.M
	if W != 0 {
		goto U
	}
	r = 0
e:
	if r != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
V:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, ct, 36)
	a = m.M
	if e != 0 {
		goto W
	}
	C = 0
X:
	if C == 0 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu == 0 {
		b = C
		goto a
	}
Y:
	a9 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if ba == a9 {
		bb = a9
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = cw
Z:
	if bb == 0 {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
F:
	v = 0
	az = n
	H = v
	I = v
	J = v
	K = v
	L = 1
	w = F
aa:
	if H == L {
		goto ab
	}
	x = w
	aB = L
ac:
	*(*int32)(unsafe.Add(a, uint32(x+J))) = az
	aC = 8
	aD = 1
	aE = H + aD
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	aF = l0 + 88
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + aD
	if aG == 4000 {
		goto ad
	}
	bF = Fn5331(m)
	a = m.M
	bG = Fn4006(m, bF, 1)
	a = m.M
	if bG == 0 {
		goto ae
	}
ad:
	Fn95(m, l0)
	a = m.M
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH != 0 {
		o = 0
		goto f
	}
	aH = l0 + 8
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bJ = Fn70(m, l0, 12)
	a = m.M
	if bJ == 0 {
		goto s
	}
	N = Fn261(m, l0)
	a = m.M
	if N == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK == 0 {
		o = N
		goto f
	}
	bL = Fn4469(m)
	a = m.M
	if bL == 0 {
		o = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
af:
	o = 0
f:
	aI = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM + -1
	if o != 0 {
		az = o
		H = aE
		I = I + 2
		J = J + 4
		K = K + aC
		L = aB
		w = x
		goto aa
	}
	p = x
	aJ = bE
	d = aE
	goto G
o:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz
	goto E
ab:
	aA = Fn2581(m, w, K)
	a = m.M
	if aA == 0 {
		aK = w
		goto J
	}
	x = aA
	aB = I
	goto ac
s:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bI
	goto af
H:
	if d != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		bP = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	g = Fn5197(m, bN, P)
	a = m.M
	if g != 0 {
		goto ai
	}
	bQ = Fn4493(m)
	a = m.M
	c = 0
	goto d
ag:
	O = d<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, g, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	c = g
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
T:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3888(m, ch+1, ci)
	a = m.M
	if h != 0 {
		goto ak
	}
	r = 0
	goto e
U:
	cg = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = E
	r = W
	goto e
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = E
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X < 2 {
		goto t
	}
	if X == 2 {
		a5 = 1
		goto al
	}
	a1 = X + -1
	i = 4
	Y = 0
am:
	Z = 4
	a2 = h + Z
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = c + Z
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(ck+i))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+i)))
	*(*int32)(unsafe.Add(a, uint32(cn+i+Z))) = cp
	a4 = Y + 2
	if a1&-2 != a4 {
		i = i + 8
		Y = a4
		goto am
	}
	if a1&1 == 0 {
		goto t
	}
	a5 = Y + 3
al:
	a6 = 4
	cq = *(*int32)(unsafe.Add(a, uint32(h+a6)))
	a7 = a5 << 2
	cr = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+a7+-4)))
	*(*int32)(unsafe.Add(a, uint32(cq+a7))) = cs
t:
	r = h
	goto e
W:
	a8 = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cd
	*(*int32)(unsafe.Add(a, uint32(e+a8))) = ce
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bk
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bl
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(e+4))) = r
	C = e
	goto X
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, be, 16891482)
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
	Fn4007(m, i)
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
	af = Fn793(m, bp)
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
	d = Fn5197(m, bF, 36)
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
	bv = Fn3795(m, ag, 1, bq, br, bs, bt, bu)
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
	e = Fn5197(m, bS, 36)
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
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19571608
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
	f = Fn5197(m, b5, 36)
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
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19571624
	u = e
	goto N
U:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 != 0 {
		goto b
	}
	ca = Fn66(m, 1, 19, l0)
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
	cd = Fn68(m, 1, 5, l0, 7)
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
	ce = Fn5331(m)
	a = m.M
	cf = Fn4006(m, ce, 1)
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
	cl = Fn68(m, 1, 5, l0, 9)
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
	cn = Fn68(m, 1, 5, l0, 25)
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
	g = Fn5197(m, cx, 36)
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
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19619644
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
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19635908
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
	Fn5245(m, 16794901, 17018182)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a7, 16891482)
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
	Fn4007(m, k)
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
	p = Fn3888(m, 1, cm)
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
	B = Fn2579(m, 4)
	a = m.M
	if B != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = Fn1228(m, bd)
	a = m.M
b:
	aV = l0 + 88
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cf + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ba, 16891482)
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
	Fn4007(m, l)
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
	bg = Fn5331(m)
	a = m.M
	bh = Fn4006(m, bg, 1)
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
	bm = Fn4469(m)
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
	bp = Fn5331(m)
	a = m.M
	bq = Fn4006(m, bp, 1)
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
	bv = Fn4469(m)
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
	Fn2582(m, c)
	a = m.M
	goto b
S:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = Fn1228(m, cd)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	Fn2582(m, B)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bj
	goto I
T:
	Fn2582(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = Fn1228(m, cb)
	a = m.M
	goto b
L:
	as = Fn2581(m, t, F)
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
	bz = Fn4493(m)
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
	Fn2582(m, c)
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
		bA = Fn4493(m)
		a = m.M
		b = 0
		goto f
	}
	L = K + 12
	g = Fn5197(m, by, L)
	a = m.M
	if g != 0 {
		goto ad
	}
	bB = Fn4493(m)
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
	P = Fn3888(m, 1, bU)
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
	h = Fn3888(m, bW+1, bX)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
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
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bF, 16891482)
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
	Fn4007(m, i)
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
	c = Fn5197(m, bY, 48)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto G
	}
	Fn5245(m, 16794901, 17018182)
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
	d = Fn5197(m, cQ, 48)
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
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ck = Fn89(m, l0, cg, ch, aP, ci, aR, 16976505, aK)
	a = m.M
	m.G0 = C + 16
	aS = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, b4, 16891482)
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
	Fn4007(m, k)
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
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cD = Fn89(m, l0, cz, cA, a7, cB, a9, 16976462, a2)
	a = m.M
	m.G0 = F + 16
	ba = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = Fn5197(m, c3, 48)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, a9, 16891482)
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
	Fn4007(m, j)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, be, 16891482)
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
	Fn4007(m, k)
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
	Fn5245(m, 16794901, 17018182)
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
	A = Fn2579(m, 4)
	a = m.M
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1228(m, bl)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = cc + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bi, 16891482)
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
	Fn4007(m, l)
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
	Fn2582(m, n)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto K
	}
	bE = Fn4493(m)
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
	Fn2582(m, e)
	a = m.M
	x = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + -1
	if c != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3888(m, 1, bS)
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
	aE = Fn2581(m, n, E)
	a = m.M
	if aE != 0 {
		p = aE
		aF = D
		goto T
	}
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1228(m, bw)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto X
L:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1228(m, ca)
	a = m.M
	goto a
K:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bF = Fn4493(m)
		a = m.M
		c = 0
		goto c
	}
	K = J + 12
	f = Fn5197(m, bD, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bG = Fn4493(m)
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
	g = Fn3888(m, bU+1, bV)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, a9, 16891482)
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
	Fn4007(m, j)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, be, 16891482)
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
	Fn4007(m, k)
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
	Fn5245(m, 16794901, 17018182)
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
	A = Fn2579(m, 4)
	a = m.M
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1228(m, bl)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = cc + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bi, 16891482)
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
	Fn4007(m, l)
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
	Fn2582(m, n)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto K
	}
	bE = Fn4493(m)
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
	Fn2582(m, e)
	a = m.M
	x = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + -1
	if c != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3888(m, 1, bS)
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
	aE = Fn2581(m, n, E)
	a = m.M
	if aE != 0 {
		p = aE
		aF = D
		goto T
	}
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1228(m, bw)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto X
L:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1228(m, ca)
	a = m.M
	goto a
K:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bF = Fn4493(m)
		a = m.M
		c = 0
		goto c
	}
	K = J + 12
	f = Fn5197(m, bD, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bG = Fn4493(m)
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
	g = Fn3888(m, bU+1, bV)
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
func Fn468(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, f, bE, bF, bG, bH, ad, y, bI, bJ, bK, ae, af, ag, ah, bL int32
	var bM, ai, g, n, bN, bO, aj, bP, bQ, N, ak, bR, bS, bT, al, am int32
	var bU, an, ao, O, ap, aq, bV, ar, as, z, at, bW, bX, au, av, aw int32
	var P, Q, bY, o, bZ, ax, t, ay, j, R, az, b0, b1, aA, aB, k int32
	var aC, p, b2, aD, aE, S, aF, aG, b3, aH, aI, A, aJ, b4, b5, aK int32
	var b6, b7, T, b8, b9, B, aL, ca, cb, aM, aN, cc, cd, ce, aO, cf int32
	var aP, cg, d, ch, C, ci, D, cj, aQ, E, ck, U, q, aR, aS, aT int32
	var aU, V, aV, aW, aX, W, aY, aZ, cl, u, a0, cm, X, r, cn, co int32
	var a1, b, a2, a3, cp, h, a4, F, G, v, c, i, Y, cq, a5, cr int32
	var a6, cs, l, w, ct, cu, cv, H, a7, cw, a8, a9, ba, bb, cx, bc int32
	var bd, be, cy, Z, cz, cA, bf, bg, cB, I, cC, J, cD, bh, K, cE int32
	var aa, s, bi, bj, bk, bl, ab, bm, bn, bo, ac, bp, bq, cF, x, br int32
	var bs, L, bt, bu, cG, cH, cI, bv, bw, bx, e int32
	var by, bz, bA, bB, bC int64
	_, _, _ = b0, co, cy
	bD = m.G0
	f = bD - 16
	m.G0 = f
	bE = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if bE != 0 {
		goto n
	}
	bF = Fn495(m, 37, 38, 39, l0)
	a = m.M
	if bF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bG != 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bH == 0 {
		goto o
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto o
	}
	Fn2582(m, ad)
	a = m.M
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = by
	e = 0
a:
	m.G0 = f + 16
	return e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0+2716)))
	if y != 0 {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if bI != 2 {
		goto p
	}
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bJ != 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if 0 < bK {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ae
q:
	if y == 0 {
		goto p
	}
	af = l0 + 2720
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		goto D
	}
	ah = Fn888(m, y)
	a = m.M
	if ah != 0 {
		g = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bL != 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bM == 0 {
		goto s
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto s
	}
	Fn2582(m, ai)
	a = m.M
s:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bz
	e = 0
	goto a
k:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto t
	}
	Fn2323(m, g)
	a = m.M
t:
	e = 0
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = l0 + 4
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if B != ca {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	e = 0
	goto a
p:
	P = l0 + 8
	Q = 0
G:
	bY = Fn450(m, l0, 1024)
	a = m.M
	if bY == 0 {
		e = Q
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ax = bZ - o
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Fn9481(m, t)
	a = m.M
	if ax+-1 < 1 {
		k = o
		goto e
	}
	ay = ax
	j = o
H:
	R = Fn9503(m, t)
	a = m.M
	switch R + 1 {
	case 0:
		k = j
		goto e
	default:
	case 14:
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	if R == 10 {
		goto J
	}
	aA = j + 1
	aB = ay + -1
	if aB < 2 {
		k = aA
		goto e
	}
	ay = aB
	j = aA
	goto H
r:
	n = Fn3380(m, g, f+8)
	a = m.M
	if n != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bN != 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bO == 0 {
		goto u
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto u
	}
	Fn2582(m, aj)
	a = m.M
u:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bA
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	g = ag
	goto r
K:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = Fn450(m, l0, bP+2)
	a = m.M
	if bQ == 0 {
		goto k
	}
	N = l0 + 8
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, bR, n, ak)
M:
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = bS + bT
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bU == am {
		goto N
	}
	if n == 0 {
		goto v
	}
	an = l0 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	O = Fn9540(m, n)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+O-base.B2i32(0 < O)))))
	aq = O + base.B2i32(ap != 10)
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = bV - ao
	as = aq + ar
	z = Fn2581(m, ao, as+1)
	a = m.M
	if z != 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(an)))
	if at == 0 {
		goto P
	}
	Fn2582(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	au = -1
Q:
	if au == -1 {
		goto k
	}
N:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
	goto d
v:
	au = 0
	goto Q
O:
	bW = Fn9536(m, z+ar, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 0
	if ap == 10 {
		goto R
	}
	bX = 10
	*(*uint16)(unsafe.Add(a, uint32(z+as+-1))) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 1
R:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bW + aq
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = z
	goto v
S:
	if p == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b2 == 0 {
		goto T
	}
	if p == 0 {
		goto w
	}
	aD = l0 + 16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	S = Fn9540(m, p)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p+S-base.B2i32(0 < S)))))
	aG = S + base.B2i32(aF != 10)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aH = b3 - aE
	aI = aG + aH
	A = Fn2581(m, aE, aI+1)
	a = m.M
	if A != 0 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aJ == 0 {
		goto V
	}
	Fn2582(m, aJ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	aK = -1
W:
	if aK == -1 {
		e = Q
		goto a
	}
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = b6 + b7
	*(*int32)(unsafe.Add(a, uint32(P))) = T
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == b8 {
		e = Q
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(T+-1))))
	if b9 != 10 {
		goto G
	}
	goto d
e:
	Fn9499(m, t)
	a = m.M
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aC)
	if k == o {
		p = aC
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k - o
	p = o
X:
	goto S
J:
	k = j + 1
	goto e
I:
	az = Fn9503(m, t)
	a = m.M
	if az == 10 {
		goto Y
	}
	b0 = Fn9515(m, az, t)
	a = m.M
Y:
	b1 = 10
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b1)
	k = j + 1
	goto e
w:
	aK = 0
	goto W
U:
	b4 = Fn9536(m, A+aH, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 0
	if aF == 10 {
		goto Z
	}
	b5 = 10
	*(*uint16)(unsafe.Add(a, uint32(A+aI+-1))) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b4 + aG
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	goto w
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1))))
	if cb == 10 {
		goto aa
	}
	aM = l0 + 8
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = B + aN
	cc = 10
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = aN
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	aO = l0 + 464
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cf + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	cg = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if cg == 2 {
		r = aP
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d&3 == 0 {
		q = d
		goto f
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ch != 0 {
		goto ab
	}
	a0 = d - d
ac:
	cm = Fn496(m, d, a0, l0, 39)
	a = m.M
	if cm != 0 {
		goto ad
	}
	e = 0
	goto a
l:
	if y != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+2692)))
	if cn != 2 {
		goto c
	}
	co = base.B2i32(r < 3)
	if r < 3 {
		goto ae
	}
	a1 = aL
af:
	b = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if a2 != 0 {
		goto ag
	}
	if r < 3 {
		goto ah
	}
	a3 = r
ai:
	cp = m.G0
	h = cp - 32
	m.G0 = h
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a4 != 0 {
		goto aj
	}
	Z = 1
x:
	m.G0 = h + 32
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cz != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if cA == 0 {
		goto y
	}
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == 0 {
		goto y
	}
	Fn2582(m, bf)
	a = m.M
y:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bB
	e = 0
	goto a
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if X < 2 {
		r = X
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2692))) = 2
	r = X
	goto l
g:
	a0 = u - d
	goto ac
f:
	aR = q + -5
	aS = q + -4
al:
	aT = 4
	aU = aR + aT
	V = aS + aT
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = V
		goto al
	}
	aX = aU
	W = V
am:
	aY = 1
	aZ = aX + aY
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cl != 0 {
		aX = aZ
		W = W + aY
		goto am
	}
	u = aZ
	goto g
ab:
	C = d + 1
	if C&3 == 0 {
		q = C
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ci == 0 {
		u = C
		goto g
	}
	D = d + 2
	if D&3 == 0 {
		q = D
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cj == 0 {
		u = D
		goto g
	}
	aQ = 3
	E = d + aQ
	if E&aQ == 0 {
		q = E
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ck == 0 {
		u = E
		goto g
	}
	U = d + 4
	if U&3 != 0 {
		u = U
		goto g
	}
	q = U
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cH != 0 {
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if cI == 0 {
		goto z
	}
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto z
	}
	Fn2582(m, bv)
	a = m.M
z:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = bC
	e = bg
	goto a
c:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = base.B2i32(cG == 10)
	goto a
ae:
	a1 = l0
	goto af
ag:
	bg = 0
	if b&3 == bg {
		s = b
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cB != 0 {
		goto ap
	}
	br = b - b
aq:
	bs = 0
	L = Fn3339(m, b, br, a2, bs)
	a = m.M
	if L == bs {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto c
	}
	Fn2323(m, L)
	a = m.M
	goto c
ah:
	a3 = 1
	goto ai
aj:
	F = b
	G = a3
	v = a4
	c = b
ar:
	if -1 < base.I32_extend8_s(v) {
		H = 1
		goto m
	}
	i = v & 255
	if 223 < uint32(i) {
		goto as
	}
	if uint32(i) < 194 {
		goto b
	}
	l = 2
	w = 0
j:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ct {
		goto b
	}
	if uint32(i) < 224 {
		H = l
		goto m
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if -65 < cu {
		goto b
	}
	if w != 0 {
		H = l
		goto m
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	if -65 < cv {
		goto b
	}
	H = l
m:
	a7 = 1
	cw = base.B2i32(v&255 == 10)
	if v&255 == 10 {
		goto at
	}
	a8 = F
au:
	a9 = c + H
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba != 0 {
		F = a8
		G = G + cw
		v = ba
		c = a9
		goto ar
	}
	Z = a7
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+464))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = c
	bb = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	bc = 17038680
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc
	if bb != 0 {
		goto av
	}
	bd = bc
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bd
	be = c - F + 1
	cy = Fn486(m, l0, be, be, 16812433, h)
	a = m.M
	Z = 0
	goto x
as:
	if 239 < uint32(i) {
		goto ax
	}
	Y = 3
	switch i + -224 {
	case 0:
		goto ay
	default:
		l = Y
		w = 1
		goto j
	case 13:
		goto az
	}
A:
	l = 4
	w = 0
	goto j
ay:
	a6 = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+a6))))
	if 160 <= uint32(cs) {
		l = Y
		w = a6
		goto j
	}
	goto b
az:
	a5 = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5))))
	if 159 < uint32(cr) {
		goto b
	}
	l = Y
	w = a5
	goto j
ax:
	if 244 < uint32(i) {
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if 143 < uint32(cq) {
		goto aA
	}
	if i == 240 {
		goto b
	}
	goto A
aA:
	if i != 244 {
		goto A
	}
	goto b
at:
	a8 = c + a7
	goto au
av:
	bd = 17031617
	goto aw
i:
	br = x - b
	goto aq
h:
	bi = s + -5
	bj = s + -4
aB:
	bk = 4
	bl = bi + bk
	ab = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = ab
		goto aB
	}
	bo = bl
	ac = ab
aC:
	bp = 1
	bq = bo + bp
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cF != 0 {
		bo = bq
		ac = ac + bp
		goto aC
	}
	x = bq
	goto i
ap:
	I = b + 1
	if I&3 == 0 {
		s = I
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cC == 0 {
		x = I
		goto i
	}
	J = b + 2
	if J&3 == 0 {
		s = J
		goto h
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cD == 0 {
		x = J
		goto i
	}
	bh = 3
	K = b + bh
	if K&bh == 0 {
		s = K
		goto h
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cE == 0 {
		x = K
		goto i
	}
	aa = b + 4
	if aa&3 != 0 {
		x = aa
		goto i
	}
	s = aa
	goto h
}
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, as, b, at, au, C, Q, e, R, av, q, S, T, r, aw, U int32
	var V, D, E, ax, W, X, F, G, ay, Y, az, Z, aA, aa, ab, aB int32
	var aC, aD, aE, aF, aG, aH, s, f, g, H, aI, aJ, aK, t, I, aL int32
	var aM, ac, aN, d, ad, ae, u, aO, aP, af, c, J, aQ, aR, v, k int32
	var w, l, ag, aS, ah, x, ai, aT, aj, y, ak, al, K, aU, am, aV int32
	var an, ao, z, aW, L, aX, aY, N, aZ, h, i, ap, a0, n, o, a1 int32
	var a2, j, A, aq, ar, B, a3, a4, O, a5, p int32
	_, _, _ = aG, aN, a2
	P = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == P {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = C & 32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C&64 != 0 {
		goto p
	}
	R = l0 + 28
	if Q != 0 {
		q = R
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	q = av
q:
	if 1 <= e {
		goto r
	}
	S = 0
	n = S
	o = S
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = Fn4454(m, a1, 16915156, b+16)
	a = m.M
	j = n
s:
	if j == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+256)))
	if A == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto f
	}
	Fn2323(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if a3 != 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11]))) = j
e:
	O = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == O {
		p = O
		goto c
	}
	Fn519(m, b+20)
	a = m.M
	p = O
c:
	m.G0 = b + 64
	return p
i:
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a0, 16805572)
	a = m.M
	j = ap
	goto s
a:
	if i != -1 {
		n = h
		o = i
		goto b
	}
	ap = h
	goto i
g:
	g = base.I32_div_s(s, int32(2))
	H = base.B2i32(l1 != 0)
	if -1 < g {
		goto u
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aJ, 16984571)
	a = m.M
	c = aI
j:
	if c == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if J == 0 {
		v = c
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aQ == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J+20)))
	v = aR
k:
	k = f + s
	if uint32(k) <= uint32(f) {
		z = v
		goto d
	}
	w = f
	l = v
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[12]))))
	if aS&8 == 0 {
		y = w
		ak = ag
		goto l
	}
	ah = w + 1
	if uint32(k) <= uint32(ah) {
		z = l
		goto d
	}
	x = ah
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[12]))))
	if aT&8 == 0 {
		y = x
		ak = ai
		goto l
	}
	aj = x + 1
	if uint32(k) <= uint32(aj) {
		z = l
		goto d
	}
	x = aj
	goto x
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = e
	f = aH
	goto g
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(az+80)))
	if Z != 0 {
		goto z
	}
	aa = 0
A:
	if aa == 0 {
		goto B
	}
	ab = 0
	aB = Fn524(m, l0, b+20, ab)
	a = m.M
	if aB != 0 {
		p = ab
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = aD
	f = aC
	goto g
p:
	if Q == 0 {
		goto y
	}
	s = e
	f = l0 + 20
	goto g
r:
	switch int32(uint32(C)>>2)&7 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	X = 0
	F = q
	G = X
E:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ay) <= 127 {
		goto F
	}
	n = X
	o = G
	goto b
D:
	V = 0
	D = q
	E = V
G:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(ax) <= 127 {
		goto H
	}
	n = V
	o = E
	goto b
C:
	T = 0
	r = T
I:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(q+r))))
	if 0 <= aw {
		goto J
	}
	n = T
	o = r
	goto b
K:
	h = 0
	i = e
	goto a
J:
	U = r + 1
	if e != U {
		r = U
		goto I
	}
	goto K
L:
	h = 0
	i = e
	goto a
H:
	W = E + 1
	if e != W {
		D = D + 2
		E = W
		goto G
	}
	goto L
M:
	h = 0
	i = e
	goto a
F:
	Y = G + 1
	if e != Y {
		F = F + 4
		G = Y
		goto E
	}
	goto M
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = Fn4454(m, aF, 16953904, b)
	a = m.M
	p = aE
	goto c
z:
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = base.B2i32(aA != 0)
	goto A
u:
	aK = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if I == aK {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = aM + -1
	d = I
O:
	*(*int32)(unsafe.Add(a, uint32(d+268))) = H ^ 1
	*(*int32)(unsafe.Add(a, uint32(d+264))) = H
	*(*int64)(unsafe.Add(a, uint32(d+256))) = 0
	if g == 0 {
		af = d
		goto P
	}
	if uint32(g) < 257 {
		goto h
	}
	if H == 0 {
		goto Q
	}
	ad = Fn670(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+256))) = ad
	if ad != 0 {
		goto h
	}
R:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if aO != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))) = d
m:
	af = 0
P:
	c = af
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(d+260))) = g
	c = d
	goto j
N:
	ac = Fn2579(m, 272)
	a = m.M
	if ac != 0 {
		d = ac
		goto O
	}
	aN = Fn4493(m)
	a = m.M
	goto m
Q:
	ae = Fn770(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+256))) = ae
	if ae != 0 {
		goto h
	}
	goto R
S:
	Fn2582(m, d)
	a = m.M
	goto m
v:
	v = J + 16
	goto k
d:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == 0 {
		goto T
	}
	Fn519(m, b+20)
	a = m.M
T:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		N = c
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aX == 0 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L+20)))
	N = aY
n:
	aZ = Fn776(m, c, z-N)
	a = m.M
	p = aZ
	goto c
V:
	z = an
	goto d
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[14]))))
	if !(uint32(al) < 16) {
		h = c
		i = y - f
		goto a
	}
	K = y + 1
	if uint32(k) <= uint32(K) {
		ap = c
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[14]))))
	if !(uint32(am) < 16) {
		h = c
		i = K - f
		goto a
	}
	aV = am | al<<4
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aV)
	an = l + 1
	ao = y + 2
	if uint32(ao) < uint32(k) {
		w = ao
		l = an
		goto w
	}
	goto V
U:
	N = L + 16
	goto n
t:
	Fn2582(m, j)
	a = m.M
	goto e
}
func Fn997(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 246
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	aE = 17031050
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	w = Fn5126(m, aE, R)
	a = m.M
	if w < R {
		x = R
		goto d
	}
	if w != 0 {
		goto A
	}
	x = 19619644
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
		aT = Fn5127(m, b+8, b+4)
		a = m.M
		x = aT
		goto d
	}
	aU = Fn5128(m, b+8, b+4, 0, w)
	a = m.M
	x = aU
	goto d
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	j = Fn2863(m, 19634640, ak)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	k = Fn2863(m, 19634640, at)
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
	br = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2323(m, C)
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
	Fn2323(m, B)
	a = m.M
	R = A
	goto c
P:
	bc = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if am == 19634640 {
		b = l3
		C = bc
		goto m
	}
	bd = 19634640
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
	cY = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2323(m, Z)
	a = m.M
q:
	S = Fn3324(m, 16959747, bl)
	a = m.M
	if S == 0 {
		goto r
	}
	Fn4458(m, l0, cY, S)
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
	Fn2323(m, S)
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
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[15]))))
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
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[16]))))
	if cF != 0 {
		cG = cF
		goto ai
	}
	a4 = a3
C:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[15]))))
	cG = ex
ai:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cG&255)+uint32(_consts[17]))))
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
	if av == 19634640 {
		c = l4
		ac = bx
		goto n
	}
	by = 19634640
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
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2323(m, ab)
	a = m.M
t:
	T = Fn3324(m, 16959708, i)
	a = m.M
	if T == 0 {
		goto u
	}
	Fn4458(m, l0, c3, T)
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
	Fn2323(m, T)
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[16]))))
	if bN != 0 {
		bO = bN
		goto at
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[15]))))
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
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[15]))))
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
	if aQ == 19634640 {
		goto i
	}
	if aQ == 19635216 {
		goto i
	}
	dP = Fn2866(m, aQ, 19634640)
	a = m.M
	if dP != 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dR = Fn2866(m, dQ, 19635216)
	a = m.M
	if dR != 0 {
		goto i
	}
	Fn4503(m, 16937459, 3069)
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
	if aH == 19634640 {
		goto j
	}
	if aH == 19635216 {
		goto j
	}
	dl = Fn2866(m, aH, 19634640)
	a = m.M
	if dl != 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dn = Fn2866(m, dm, 19635216)
	a = m.M
	if dn != 0 {
		goto j
	}
	Fn4503(m, 16937459, 3069)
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
	if bW == 19634640 {
		goto aw
	}
	dt = Fn2866(m, bW, 19634640)
	a = m.M
	if dt == 0 {
		goto ax
	}
aw:
	du = Fn2691(m, c, e)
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
	if aN == 19634640 {
		goto k
	}
	if aN == 19635216 {
		goto k
	}
	dE = Fn2866(m, aN, 19634640)
	a = m.M
	if dE != 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dG = Fn2866(m, dF, 19635216)
	a = m.M
	if dG != 0 {
		goto k
	}
	Fn4503(m, 16937459, 3069)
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
	if do != 19646544 {
		goto ay
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bP != -1 {
		bU = bP
		goto F
	}
ay:
	bQ = Fn2347(m, e)
	a = m.M
	if bQ != -1 {
		bU = bQ
		goto F
	}
	F = Fn4477(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	if dp == bR {
		goto az
	}
	Fn4456(m, F)
	a = m.M
	G = -1
	goto e
F:
	dr = Fn2663(m, c, e, bU, E+12)
	a = m.M
	G = dr
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	dq = Fn4454(m, bR, 17017394, E)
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
	Fn2323(m, F)
	a = m.M
	G = aI
	goto e
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bX == 19635216 {
		goto aA
	}
	dv = Fn2866(m, bX, 19635216)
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
	if dx != 19635216 {
		goto w
	}
	dy = Fn4594(m, c)
	a = m.M
	if dy != 0 {
		goto w
	}
	dz = Fn4594(m, e)
	a = m.M
	if dz == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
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
	dC = Fn2691(m, c, e)
	a = m.M
	aK = dC
	goto E
G:
	Fn4503(m, 16937459, 3121)
	a = m.M
	aK = -1
	goto E
k:
	dH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dH != 19646544 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b5 != -1 {
		ca = b5
		goto H
	}
aB:
	b6 = Fn2347(m, e)
	a = m.M
	if b6 != -1 {
		ca = b6
		goto H
	}
	I = Fn4477(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if dI == b7 {
		goto aC
	}
	Fn4456(m, I)
	a = m.M
	J = -1
	goto f
H:
	dK = Fn2663(m, b, e, ca, H+12)
	a = m.M
	J = dK
	goto f
aC:
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	dJ = Fn4454(m, b7, 17017394, H)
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
	Fn2323(m, I)
	a = m.M
	J = aO
	goto f
au:
	if l5 == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	if aS == 19614240 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS+84)))
	if dX&536870912 != 0 {
		goto x
	}
	dY = Fn2866(m, aS, 19614240)
	a = m.M
	if dY != 0 {
		goto x
	}
	Fn4503(m, 16937485, 5251)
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
	if cn == 19634640 {
		goto aF
	}
	d5 = Fn2866(m, cn, 19634640)
	a = m.M
	if d5 == 0 {
		goto aG
	}
aF:
	d6 = Fn2691(m, b, d)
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
	if aY == 19634640 {
		goto l
	}
	if aY == 19635216 {
		goto l
	}
	eg = Fn2866(m, aY, 19634640)
	a = m.M
	if eg != 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ei = Fn2866(m, eh, 19635216)
	a = m.M
	if ei != 0 {
		goto l
	}
	Fn4503(m, 16937459, 3069)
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
	if dS != 19646544 {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cc != -1 {
		ch = cc
		goto L
	}
aH:
	cd = Fn2347(m, d)
	a = m.M
	if cd != -1 {
		ch = cd
		goto L
	}
	L = Fn4477(m)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	if dT == ce {
		goto aI
	}
	Fn4456(m, L)
	a = m.M
	N = -1
	goto d
L:
	dV = Fn2663(m, b, d, ch, K+12)
	a = m.M
	N = dV
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	dU = Fn4454(m, ce, 17017394, K)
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
	Fn2323(m, L)
	a = m.M
	N = aR
	goto d
I:
	if l6 == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	if aT == 19614240 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if d1&536870912 != 0 {
		goto y
	}
	d2 = Fn2866(m, aT, 19614240)
	a = m.M
	if d2 != 0 {
		goto y
	}
	Fn4503(m, 16937485, 5251)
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
	dZ = Fn1989(m, l5, d)
	a = m.M
	cj = dZ
	goto aD
M:
	V = f
	W = g
	X = h + 1
	goto J
y:
	d3 = Fn1989(m, l6, d)
	a = m.M
	cl = d3
	goto aJ
aG:
	co = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if co == 19635216 {
		goto aL
	}
	d7 = Fn2866(m, co, 19635216)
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
	if d9 != 19635216 {
		goto z
	}
	ea = Fn4594(m, b)
	a = m.M
	if ea != 0 {
		goto z
	}
	eb = Fn4594(m, d)
	a = m.M
	if eb == 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ee = Fn2691(m, b, d)
	a = m.M
	aV = ee
	goto K
N:
	Fn4503(m, 16937459, 3121)
	a = m.M
	aV = -1
	goto K
l:
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ej != 19646544 {
		goto aM
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cw != -1 {
		cB = cw
		goto O
	}
aM:
	cx = Fn2347(m, d)
	a = m.M
	if cx != -1 {
		cB = cx
		goto O
	}
	P = Fn4477(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	if ek == cy {
		goto aN
	}
	Fn4456(m, P)
	a = m.M
	Q = -1
	goto g
O:
	em = Fn2663(m, c, d, cB, O+12)
	a = m.M
	Q = em
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = P
	el = Fn4454(m, cy, 17017394, O)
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
	Fn2323(m, P)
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
func Fn1192(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = 19619644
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
	v = *(*int32)(unsafe.Add(a, _consts[18]))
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
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	if y == aj {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = by + -1
	Fn2386(m, y)
	a = m.M
	l = y
B:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	al = *(*int32)(unsafe.Add(a, _consts[9]))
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
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	if A == ar {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = bC + -1
	Fn2386(m, A)
	a = m.M
	n = A
E:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	at = *(*int32)(unsafe.Add(a, _consts[9]))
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
	if g == 19619644 {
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
	h = Fn2863(m, 19634640, B)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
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
	if C != 19619644 {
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
	J = base.B2i32(v == 19638760)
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
	ak = Fn4588(m, 19608672)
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
	Fn2323(m, b)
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
	Fn2323(m, i)
	a = m.M
	f = c
	goto b
n:
	b3 = Fn1194(m, l0, 2, e, 0, u+8)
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
	Fn2323(m, e)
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
	ba = 19619644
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
	Fn2323(m, b)
	a = m.M
	f = q
	goto b
Y:
	i = ar
	goto F
D:
	as = Fn4588(m, 19608672)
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
	Fn4503(m, 16937432, 569)
	a = m.M
	Q = -1
	goto m
N:
	bS = Fn1700(m, j, g)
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
	Fn2323(m, e)
	a = m.M
	c = V
	goto a
Q:
	bW = 0
	aT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	if aT == aU {
		goto r
	}
	bX = Fn2866(m, aT, aU)
	a = m.M
	if bX != 0 {
		goto r
	}
	r = Fn1809(m, C)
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
	b1 = Fn4010(m, a0, 16821938)
	a = m.M
	if b1 == 0 {
		goto h
	}
	m.G0 = k
	o = -1
	goto c
Z:
	T = Fn2690(m, e, r)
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
	Fn2323(m, r)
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
	b2 = Fn1193(m, b0, e)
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
	if d != 19619644 {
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
	Fn2323(m, 19619644)
	a = m.M
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b9 < 2 {
		goto ad
	}
	Y = 0
	bk = Fn3310(m, 17038680)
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
	s = Fn2800(m, bk, b)
	a = m.M
	if s == 0 {
		t = Y
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = Fn906(m, ca, s)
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
	Fn2323(m, s)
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
	Fn2323(m, d)
	a = m.M
u:
	bj = 0
	if X < bj {
		c = bj
		goto a
	}
	goto i
s:
	Fn4503(m, 16937432, 569)
	a = m.M
	X = -1
	goto t
ag:
	b8 = Fn1700(m, b, d)
	a = m.M
	X = b8
	goto t
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&2 != 0 {
		goto ah
	}
	Fn4503(m, 16937432, 415)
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
		cf = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4462(m, cf, 19697728)
		a = m.M
		p = ce
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+0)))
	p = ch
	goto v
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn581(m, l1)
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
	f = Fn2348(m, l0, 16885459)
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
	r = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aU, 16849076)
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
	Fn2323(m, b)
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
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4466(m, p, aL, 16896653)
	a = m.M
	b = aK
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aM = Fn2373(m, f)
	a = m.M
	if aM != 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = Fn4459(m, p, aQ, 16904163, j)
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
	Fn2323(m, f)
	a = m.M
	b = q
	goto c
A:
	aS = Fn910(m, p, f, 17018037, d)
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
	if aV != 19851308 {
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
	Fn2323(m, s)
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
	Fn2323(m, c)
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
	Fn2323(m, w)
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
	Fn2323(m, y)
	a = m.M
h:
	aY = Fn2340(m, l0, 19702376, d+12)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4466(m, as, a3, 16896653)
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
	Fn2323(m, K)
	a = m.M
q:
	if g == 0 {
		goto e
	}
	a4 = Fn2355(m, b, 19702376, g)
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
	Fn2323(m, g)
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
	F = base.B2i32(r == 19638760)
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
	if c != 19619644 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aW, 16895681)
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
	Fn2323(m, t)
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
	Fn2323(m, l)
	a = m.M
	goto f
d:
	g = o
	goto p
H:
	n = 0
	i = Fn1692(m, n)
	a = m.M
	if i == n {
		o = n
		goto d
	}
	z = Fn1709(m, i, l)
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
	Fn2323(m, i)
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
	Fn2323(m, z)
	a = m.M
s:
	o = i
	goto d
}
func Fn1314(m *base.Module, l0 int32) int32 {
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
	aa = 16861542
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
	a2 = *(*int32)(unsafe.Add(a, _consts[23]))
	a3 = Fn4459(m, l, a2, 16832682, c+16)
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
	H = Fn590(m, l0)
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
	p = 19731580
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
	aq = Fn2340(m, j, 19704100, w+12)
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
	Fn2323(m, x)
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
	bv = Fn2818(m, b+12, g)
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
	Fn2323(m, d)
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
	a7 = Fn9512(m, ad, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, ad)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		p = 0
		goto e
	}
	if 20 < uint32(f) {
		goto A
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	t = bb + f<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if u == ba {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = bd + -1
	Fn2386(m, u)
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
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		o = ag
		goto C
	}
	goto o
n:
	af = Fn4590(m, 19637168, f)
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
	Fn2323(m, d)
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
	Fn2323(m, E)
	a = m.M
	k = b
	goto c
x:
	bl = Fn2340(m, j, 19702536, b+8)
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
	N = Fn1314(m, j)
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
	bq = Fn2818(m, b+12, aA)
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
	Fn2323(m, y)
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
	Fn2323(m, d)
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
	Fn2323(m, C)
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
func Fn1354(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, aX, e, aY, O, aZ, s, a0, a1, P, Q, n, R, S, d int32
	var a2, t, T, u, U, V, W, X, Y, v, Z, a3, aa, a4, a5, w int32
	var a6, a7, ab, ac, o, ad, ae, c, a8, x, af, y, ag, ah, a9, ai int32
	var aj, ak, al, am, z, an, ba, bb, A, bc, bd, ao, ap, p, aq, ar int32
	var b, be, B, as, C, at, au, av, aw, ax, ay, D, az, bf, aA, bg int32
	var aB, E, bh, aC, f, aD, bi, bj, aE, bk, aF, i, bl, j, F, aG int32
	var aH, k, aI, bm, bn, aJ, bo, aK, G, H, l, bp, I, q, bq, br int32
	var aL, bs, bt, aM, J, aN, aO, K, aP, g, aQ, bu, bv, aR, bw, aS int32
	var r, aT, h, aU, aV, aW int32
	L = 24
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(N+52)))
	e = aX + -10
	aY = *(*int32)(unsafe.Add(a, uint32(N+L)))
	O = aY & 672
	if O == 512 {
		goto j
	}
	if O != 32 {
		goto k
	}
	aZ = 19600612
	if -1 < e {
		goto l
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	d = 0
m:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+36))) = 19619645
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	a2 = 5
	*(*uint8)(unsafe.Add(a, uint32(d+35))) = uint8(a2)
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
o:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = d + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | a3&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = u
	aa = V + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	return d
e:
	return aW
a:
	aW = 0
	goto e
k:
	bb = 19601172
	if -1 < e {
		goto p
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
q:
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 19619645
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	be = 5
	*(*uint8)(unsafe.Add(a, uint32(b+35))) = uint8(be)
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
s:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = b + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = D
	az = b + -4
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bf&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	aA = av + 3824
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aB+124)))
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	return b
j:
	a5 = 19602000
	if -1 < e {
		goto u
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	c = 0
v:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 19619645
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	a8 = 5
	*(*uint8)(unsafe.Add(a, uint32(c+35))) = uint8(a8)
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
x:
	ah = c + -4
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9&3 | am
	z = c + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	an = aj + 3824
	ba = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = z
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+31))) = ai
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ai
	return c
l:
	s = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[26]))
	a1 = *(*int32)(unsafe.Add(a, _consts[27]))
	P = 3
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	n = Fn4589(m, (a0+a1*e+P)&-4, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != s))<<(uint(P)%32))
	a = m.M
	if n == s {
		S = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aZ
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = R + 1
z:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = e
	S = n
y:
	d = S
	goto m
u:
	w = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[30]))
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = 3
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	o = Fn4589(m, (a6+a7*e+ab)&-4, (int32(uint32(ac)>>14)&1+base.B2i32(ac&24 != w))<<(uint(ab)%32))
	a = m.M
	if o == w {
		ae = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a5
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = ad + 1
B:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = e
	ae = o
A:
	c = ae
	goto v
p:
	A = 0
	bc = *(*int32)(unsafe.Add(a, _consts[34]))
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = 3
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	p = Fn4589(m, (bc+bd*e+ao)&-4, (int32(uint32(ap)>>14)&1+base.B2i32(ap&24 != A))<<(uint(ao)%32))
	a = m.M
	if p == A {
		ar = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = bb
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = aq + 1
D:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = e
	ar = p
C:
	b = ar
	goto q
t:
	bh = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if aC == 0 {
		i = au
		goto c
	}
	f = aC
E:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < aD {
		goto f
	}
	if aD != 1 {
		goto F
	}
	i = f
c:
	bl = m.G0
	j = bl - 16
	m.G0 = j
	if i == 0 {
		goto g
	}
	if E < 1 {
		goto g
	}
	F = 0
	aG = i
G:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if aH == 0 {
		goto H
	}
	k = aH
I:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(k+38))))
	if 2 < aI {
		goto J
	}
	if aI == 1 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = bn & -2
	bo = *(*int32)(unsafe.Add(a, uint32(aJ+120)))
	if uint32(aJ+bo<<1+128) <= uint32(bm) {
		goto h
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aK != 0 {
		k = aK
		goto I
	}
H:
	H = F + 1
K:
	l = Fn2792(m, H)
	a = m.M
	if l != 0 {
		goto L
	}
	h = 0
b:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		aW = b
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
M:
	i = au
	goto c
f:
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		f = aF
		goto E
	}
	goto M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = bj & -2
	bk = *(*int32)(unsafe.Add(a, uint32(aE+120)))
	if uint32(bi) < uint32(aE+bk<<1+128) {
		goto f
	}
	i = f
	goto c
L:
	I = 0
	q = i
N:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = Fn4557(m, q)
	a = m.M
	aL = bq & -2
	bs = *(*int32)(unsafe.Add(a, uint32(aL+80)))
	bt = *(*int32)(unsafe.Add(a, uint32(aL+84)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	aM = Fn5125(m, 16963174, j)
	a = m.M
	if aM != 0 {
		goto O
	}
	J = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		h = J
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		h = J
		goto b
	}
	Fn2323(m, l)
	a = m.M
	h = J
	goto b
g:
	bp = Fn2792(m, 0)
	a = m.M
	h = bp
	goto b
P:
	H = G
	goto K
h:
	G = F + 1
	if G < E {
		F = G
		aG = k
		goto G
	}
	goto P
Q:
	h = l
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l+16+I<<2))) = aM
	K = 0
	aP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aP == K {
		r = K
		goto d
	}
	g = aP
R:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < aQ {
		goto i
	}
	if aQ != 1 {
		goto S
	}
	r = g
d:
	aT = I + 1
	if aT != H {
		I = aT
		q = r
		goto N
	}
	goto Q
T:
	r = K
	goto d
i:
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aS != 0 {
		g = aS
		goto R
	}
	goto T
S:
	bu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = bv & -2
	bw = *(*int32)(unsafe.Add(a, uint32(aR+120)))
	if uint32(bu) < uint32(aR+bw<<1+128) {
		goto i
	}
	r = g
	goto d
}
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, x, N, y, z, O, P, Q, A, R, bd, S, B, C, be int32
	var bf, bg, t, bh, bi, bj, T, bk, bl, D, bm, U, bn, V, W, X int32
	var Y, c, bo, bp, bq, u, br, v, bs, Z, w, bt, E, g, aa, ab int32
	var ac, ad, F, ae, af, ag, G, ah, ai, bu, o, p, aj, ak, al, q int32
	var am, an, bv, ao, H, ap, aq, bw, bx, ar, by, as, at, au, bz, bA int32
	var av, bB, aw, r, ax, I, bC, ay, az, aA, aB, aC, s, d, aD, bD int32
	var bE, aE, bF, aF, bG, aG, bH, aH, bI, aI, bJ, aJ, bK, aK, bL, aL int32
	var bM, aM, bN, aN, bO, aO, bP, aP, bQ, bR, h, bS, J, K, bT, i int32
	var aQ, bU, bV, aR, aS, bW, j, aT, bX, bY, aU, f int32
	var bZ, b0, b1, k, l, b2, aV, n, b3, aW, L, aX, e, aY, aZ, a0 float64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 float64
	var ba, bb int64
	_ = bS
	bc = m.G0
	b = bc - 64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x == 19603868 {
		goto k
	}
	N = 19603868
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto l
	}
	z = x
m:
	if z != N {
		goto n
	}
	C = 1
f:
	if C == 0 {
		goto o
	}
k:
	bZ = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	l = bZ
p:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	Y = 0
	c = Fn5795(m, b2, 114, Y, 2, Y)
	a = m.M
	if c != 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = Fn1228(m, bo)
	a = m.M
	f = bp
a:
	m.G0 = b + 64
	return f
g:
	r = b + 60
	bb = base.I64_reinterpret_f64(n)
	ax = 2047
	I = base.I32_wrap_i64(int64(uint64(bb)>>52)) & ax
	if I == ax {
		aW = n
		goto h
	}
	if I != 0 {
		goto s
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	L = n
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	az = -1021 - ay
	aA = 0
	if aA < az {
		goto u
	}
	aB = aA
v:
	aC = 1 - aB
	aX = Fn9450(m, L, aC)
	a = m.M
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	aD = base.I32_trunc_sat_f64_s(aX)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+aD))))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bD)
	bE = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bE)
	e = float64(16)
	aY = base.F64_mul(base.F64_sub(aX, base.F64_convert_i32_s(aD)), e)
	aE = base.I32_trunc_sat_f64_s(aY)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+aE))))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bF)
	aZ = base.F64_mul(base.F64_sub(aY, base.F64_convert_i32_s(aE)), e)
	aF = base.I32_trunc_sat_f64_s(aZ)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+aF))))
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bG)
	a0 = base.F64_mul(base.F64_sub(aZ, base.F64_convert_i32_s(aF)), e)
	aG = base.I32_trunc_sat_f64_s(a0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+aG))))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bH)
	a1 = base.F64_mul(base.F64_sub(a0, base.F64_convert_i32_s(aG)), e)
	aH = base.I32_trunc_sat_f64_s(a1)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aH))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(bI)
	a2 = base.F64_mul(base.F64_sub(a1, base.F64_convert_i32_s(aH)), e)
	aI = base.I32_trunc_sat_f64_s(a2)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aI))))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bJ)
	a3 = base.F64_mul(base.F64_sub(a2, base.F64_convert_i32_s(aI)), e)
	aJ = base.I32_trunc_sat_f64_s(a3)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(bK)
	a4 = base.F64_mul(base.F64_sub(a3, base.F64_convert_i32_s(aJ)), e)
	aK = base.I32_trunc_sat_f64_s(a4)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+aK))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bL)
	a5 = base.F64_mul(base.F64_sub(a4, base.F64_convert_i32_s(aK)), e)
	aL = base.I32_trunc_sat_f64_s(a5)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aL))))
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bM)
	a6 = base.F64_mul(base.F64_sub(a5, base.F64_convert_i32_s(aL)), e)
	aM = base.I32_trunc_sat_f64_s(a6)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+aM))))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(bN)
	a7 = base.F64_mul(base.F64_sub(a6, base.F64_convert_i32_s(aM)), e)
	aN = base.I32_trunc_sat_f64_s(a7)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+aN))))
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(bO)
	a8 = base.F64_mul(base.F64_sub(a7, base.F64_convert_i32_s(aN)), e)
	aO = base.I32_trunc_sat_f64_s(a8)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+aO))))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bP)
	a9 = base.F64_mul(base.F64_sub(a8, base.F64_convert_i32_s(aO)), e)
	aP = base.I32_trunc_sat_f64_s(a9)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aP))))
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(a9, base.F64_convert_i32_s(aP)), e))))))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	h = ay - aC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bS = base.B2i32(h < s)
	if h < s {
		goto w
	}
	J = h
x:
	if h < s {
		goto y
	}
	K = 43
z:
	if base.F64_lt(aV, float64(0)) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	bT = m.G0
	i = bT - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	aQ = i + 12
	Fn3245(m, aQ)
	a = m.M
	bU = Fn3325(m, aQ, 16933218, b)
	a = m.M
	if -1 < bU {
		goto B
	}
	Fn3249(m, i+12)
	a = m.M
	aR = 0
C:
	m.G0 = i + 48
	f = aR
	goto a
o:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&1 == 0 {
		goto D
	}
	bg = m.G0
	t = bg - 16
	m.G0 = t
	if l0 != 0 {
		goto E
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	k = float64(-1)
d:
	m.G0 = t + 16
	if base.F64_ne(k, float64(-1)) != 0 {
		l = k
		goto p
	}
	D = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if U == D {
		V = D
		goto F
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = bn
F:
	if V != 0 {
		f = D
		goto a
	}
	aV = float64(-1)
	n = float64(1)
	goto g
e:
	C = B
	goto f
l:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if Q < 1 {
		B = P
		goto e
	}
	A = y + 16
	R = Q
G:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if bd == N {
		goto H
	}
	S = R + -1
	if S == 0 {
		B = P
		goto e
	}
	A = A + 4
	R = S
	goto G
I:
	B = 0
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if O != 0 {
		z = O
		goto m
	}
	goto I
H:
	C = 1
	goto f
D:
	W = 19620436
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < X {
		f = W
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = X + 1
	f = W
	goto a
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&1 == 0 {
		bj = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bj, 16928100)
		a = m.M
		k = float64(-1)
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(T)) {
		bk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		k = base.F64_convert_i32_s(bk * (1 - T&3))
		goto d
	}
	b0 = Fn1840(m, l0, t+8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if !(ba < 1025) {
		bl = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bl, 16799542)
		a = m.M
		k = float64(-1)
		goto d
	}
	b1 = Fn9437(m, b0, base.I32_wrap_i64(ba))
	a = m.M
	k = b1
	goto d
q:
	if base.F64_eq(l, float64(0)) != 0 {
		goto J
	}
	aV = l
	n = base.F64_abs(l)
	goto g
r:
	if c&3 == 0 {
		g = c
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bq != 0 {
		goto K
	}
	p = c - c
L:
	if p != 1 {
		goto M
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ak = aj & 255
	if aj < 0 {
		goto N
	}
	al = ak*24 + 19724404
O:
	H = al
j:
	Fn2582(m, c)
	a = m.M
	f = H
	goto a
c:
	p = o - c
	goto L
b:
	aa = g + -5
	ab = g + -4
P:
	ac = 4
	ad = aa + ac
	F = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = F
		goto P
	}
	ag = ad
	G = F
Q:
	ah = 1
	ai = ag + ah
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bu != 0 {
		ag = ai
		G = G + ah
		goto Q
	}
	o = ai
	goto c
K:
	u = c + 1
	if u&3 == 0 {
		g = u
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if br == 0 {
		o = u
		goto c
	}
	v = c + 2
	if v&3 == 0 {
		g = v
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bs == 0 {
		o = v
		goto c
	}
	Z = 3
	w = c + Z
	if w&Z == 0 {
		g = w
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bt == 0 {
		o = w
		goto c
	}
	E = c + 4
	if E&3 != 0 {
		o = E
		goto c
	}
	g = E
	goto b
M:
	q = Fn3297(m, p, 127)
	a = m.M
	if q != 0 {
		goto R
	}
	H = 0
	goto j
N:
	al = ak<<5 + 19723380
	goto O
R:
	am = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if am&32 == 0 {
		goto S
	}
	if am&64 != 0 {
		goto T
	}
	an = 28
U:
	ao = q + an
V:
	if p == 0 {
		goto W
	}
	base.MemoryCopy(m, ao, c, p)
W:
	H = q
	goto j
S:
	bv = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ao = bv
	goto V
T:
	an = 20
	goto U
J:
	if base.F64_ne(base.F64_copysign(float64(1), l), float64(-1)) != 0 {
		goto X
	}
	ap = 16984004
	aq = Fn9540(m, ap)
	a = m.M
	if -1 < aq {
		goto Y
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bx, 16876201)
	a = m.M
	as = bw
Z:
	f = as
	goto a
X:
	at = 16984005
	au = Fn9540(m, at)
	a = m.M
	if -1 < au {
		goto aa
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bA, 16876201)
	a = m.M
	aw = bz
ab:
	f = aw
	goto a
Y:
	ar = 0
	by = Fn3308(m, ap, aq, 1, ar, ar)
	a = m.M
	as = by
	goto Z
aa:
	av = 0
	bB = Fn3308(m, at, au, 1, av, av)
	a = m.M
	aw = bB
	goto ab
h:
	L = aW
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = I + -1022
	aW = base.F64_reinterpret_i64(bb&-9218868437227405313 | 4602678819172646912)
	goto h
t:
	b3 = Fn9435(m, base.F64_mul(n, float64(1.8446744073709552e+19)), r)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + -64
	L = b3
	goto i
u:
	aB = az
	goto v
w:
	J = s - h
	goto x
y:
	K = 45
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	aS = b + 16
	bW = m.G0
	j = bW - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aS
	aT = j + 12
	Fn3245(m, aT)
	a = m.M
	bX = Fn3325(m, aT, 16933219, aS)
	a = m.M
	if -1 < bX {
		goto ac
	}
	Fn3249(m, j+12)
	a = m.M
	aU = 0
ad:
	m.G0 = j + 48
	f = aU
	goto a
B:
	bV = Fn3264(m, i+12)
	a = m.M
	aR = bV
	goto C
ac:
	bY = Fn3264(m, j+12)
	a = m.M
	aU = bY
	goto ad
}
func Fn1846(m *base.Module, l0 int32, l1 int64) int32 {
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
		return 19674560
	}
	if l1 < 64424509411 {
		goto j
	}
	if g == 2 {
		goto k
	}
	X = 9392
l:
	return 19665168 + X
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
	l = base.I32_wrap_i64(f)<<4 + 19674560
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
	if a9 != 19610276 {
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
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	if r == a5 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25]))) = a7 + -1
	Fn2386(m, r)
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
	t = Fn1781(m, E)
	a = m.M
	if t != 0 {
		goto z
	}
	l = 0
	goto a
v:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		a8 = Fn4493(m)
		a = m.M
		l = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = Z + 1
A:
	Fn2386(m, k)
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
	bh = Fn1784(m, ai)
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
	Fn4467(m, bb, 16845704)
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
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if v == bd {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = bf + -1
	Fn2386(m, v)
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
	n = Fn2589(m, ae<<2+12)
	a = m.M
	if n == 0 {
		bg = Fn4493(m)
		a = m.M
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	af = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = af + 1
K:
	Fn2386(m, n)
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
	Fn4467(m, bj, 16845704)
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
	bv = Fn1803(m, e)
	a = m.M
	aP = bv
	goto c
L:
	bk = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto i
	}
	bl = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if y == bl {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))) = bn + -1
	Fn2386(m, y)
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
	o = Fn2589(m, aj<<2+12)
	a = m.M
	if o == 0 {
		bo = Fn4493(m)
		a = m.M
		e = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	ak = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ak + 1
Y:
	Fn2386(m, o)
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
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, o, p, aK, aL, J, g, K, L, N, O, v, P, aM, Q, aN int32
	var b, aO, R, S, aP, aQ, aR, aS, aT, aU, T, U, f, j, w, q int32
	var k, aV, x, V, aW, y, z, aX, W, r, A, B, X, aY, aZ, C int32
	var D, a0, Y, s, t, Z, aa, a1, ab, a2, h, d, ac, ad, u, c int32
	var ae, l, n, E, af, ag, ah, ai, aj, ak, al, F, am, i, an, ao int32
	var ap, aq, ar, as, at, au, G, av, aw, ax, ay, az, aA, aB, aC, H int32
	var aD, e, aE, a3, a4, aF, a5, aG, I, aH, aI, a6 int32
	aJ = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if p == aJ {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42]))) = aL + -1
	Fn2386(m, p)
	a = m.M
	g = p
k:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(8))
	K = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2323(m, b)
	a = m.M
d:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4467(m, aQ, 16777968)
	a = m.M
	return aP
n:
	b = 0
	goto l
j:
	J = Fn4590(m, 19637168, 2)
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
	aU = Fn1988(m, l0, aT, 1)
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
	Fn2323(m, b)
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
	Fn1942(m, aa, 2, l0, Z, 0)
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
	Fn1942(m, X, 2, l0, B, 0)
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
func Fn2196(m *base.Module, l0 int32, l1 int32) int32 {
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
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a0, 16795957)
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
	de = Fn2176(m, l0, dd, l)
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
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	bf = m.G0
	v = bf - 16
	m.G0 = v
	g = Fn509(m, l1)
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
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bt, 16795957)
	a = m.M
	e = bs
b:
	m.G0 = i + 32
	c = e
	goto a
n:
	if l1 != 19635908 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[44]))
	ba = Fn4454(m, a9, 16834027, t)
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
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bc, 16779039)
	a = m.M
	c = bb
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
	c = l0
	goto a
p:
	if u != 19636064 {
		goto J
	}
	if W&32 == 0 {
		goto K
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ch, 16782719)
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
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bV, 16795957)
	a = m.M
	f = bU
c:
	m.G0 = j + 32
	c = f
	goto a
D:
	ac = Fn1792(m, g)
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
	bj = Fn4470(m, ae, bi)
	a = m.M
	if bj == bh {
		goto d
	}
	Fn4460(m, B)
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
	Fn2323(m, g)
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
	bn = Fn4459(m, B, ab, 16846570, v)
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
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, bN, 16925710)
	a = m.M
	e = bM
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = Fn4454(m, bz, 16834027, i+16)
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
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	bG = Fn4454(m, bF, 16933664, i)
	a = m.M
	e = D
	goto b
S:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bD, 16779039)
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
	bL = Fn2176(m, l0, w, o)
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
	cf = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, cf, 16925710)
	a = m.M
	f = ce
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[44]))
	b2 = Fn4454(m, b1, 16834027, j+16)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[21]))
	b8 = Fn4454(m, b7, 16933664, j)
	a = m.M
	f = H
	goto c
X:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, b5, 16779039)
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
	cd = Fn2176(m, l0, x, p)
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
	b = Fn2162(m, X, l0+28)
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
	cj = Fn2749(m, l1, d+12, d+8, d+4)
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
	cG = Fn525(m, aL, 67)
	a = m.M
	if cG != 0 {
		goto ak
	}
	Q = 0
al:
	cH = Fn525(m, aL, 70)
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
	cn = Fn2750(m, cl, d+12, d+8, cm)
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
	Fn2323(m, b)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, c0, 16795957)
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
		cS = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4467(m, cS, 16925620)
		a = m.M
		c = cR
		goto a
	}
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, cU, 16780453)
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
	if cQ != 19636064 {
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
	db = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, db, 16925728)
	a = m.M
	s = da
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
	c8 = Fn4454(m, c7, 16834027, z)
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
	aW = Fn2204(m, l0+28, l1)
	a = m.M
	if aW == 0 {
		s = 0
		goto e
	}
	dc = Fn2176(m, l0, aW, r)
	a = m.M
	s = dc
	goto e
}
func Fn2289(m *base.Module, l0 int32) {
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
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	av = Fn1938(m, l0, b+28, b+24, b+20, E)
	a = m.M
	if av == 0 {
		goto o
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw == 19619644 {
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
	S = Fn3380(m, c, 0)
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
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn5580(m, 19721924, aO, 17033675, T)
	a = m.M
	m.G0 = o + n
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = 19619644
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if aR&32 != 0 {
		goto D
	}
	if q == 19614240 {
		goto E
	}
	aS = Fn2866(m, q, 19614240)
	a = m.M
	if aS == 0 {
		goto F
	}
E:
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aT, 16789825)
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
		Fn4472(m, 16795390, s, s)
		a = m.M
		m.G0 = t + aa
	}
a:
	aW = Fn1938(m, l0, b+28, b+24, b+20, 0)
	a = m.M
	if aW != 0 {
		goto p
	}
o:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	aX = Fn1938(m, l0, b+28, b+24, b+20, ab)
	a = m.M
	if aX == 0 {
		goto G
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY == 19619644 {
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
	ag = 16941341
	v = 0
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ah&64 == v {
		w = v
		goto j
	}
	a9 = Fn9540(m, ag)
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
	bb = Fn9530(m, aj, ag, ai)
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
	ak = Fn3380(m, bc, 0)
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
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn5580(m, 19721924, be, 17033658, b)
	a = m.M
	m.G0 = x + al
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = 19619644
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if bh&32 != 0 {
		goto S
	}
	if z == 19614240 {
		goto T
	}
	bi = Fn2866(m, z, 19614240)
	a = m.M
	if bi == 0 {
		goto U
	}
T:
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bj, 16789825)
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
		Fn4472(m, 16795390, B, B)
		a = m.M
		m.G0 = C + as
	}
d:
	bm = Fn1938(m, l0, b+28, b+24, b+20, 0)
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
	Fn2323(m, j)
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
	aU = Fn1946(m, l0, p, aQ)
	a = m.M
	r = aU
	goto i
F:
	Fn4503(m, 16937485, 2799)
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
	Fn2323(m, k)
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
	bk = Fn1946(m, l0, y, bg)
	a = m.M
	A = bk
	goto l
U:
	Fn4503(m, 16937485, 2799)
	a = m.M
	A = -1
	goto l
}
func Fn2782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var be, p, bf, bg, q, C, r, Y, D, E, Z, aa, f, g, ab, j int32
	var bh, k, bi, bj, bk, bl, bm, ac, bn, bo, bp, bq, br, ad, bs, bt int32
	var ae, s, F, bu, bv, af, ag, ah, ai, aj, t, ak, al, am, an, G int32
	var ao, ap, u, n, bw, bx, d, h, by, bz, v, w, bA, bB, aq, ar int32
	var H, o, as, at, au, av, aw, I, ax, bC, ay, bD, b, az, x, y int32
	var aA, J, aB, K, aC, aD, L, N, O, aE, l, aF, aG, aH, P, z int32
	var aI, aJ, Q, aK, aL, R, aM, A, aN, aO, S, aP, aQ, bE, bF, i int32
	var aR, aS, T, aT, aU, U, aV, aW, V, aX, aY, bG, bH, aZ, a0, c int32
	var a1, bI, a2, a3, B, bJ, a4, a5, a6, a7, a8, bK, a9, bL, ba, bb int32
	var bc, bd, W, X, bM, bN, bO, e int32
	_, _, _, _, _ = bm, br, bw, bx, bO
	be = m.G0
	p = be - 16
	m.G0 = p
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bf != 19636824 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bg != 19636824 {
		goto e
	}
	q = 8
	C = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = *(*int32)(unsafe.Add(a, uint32(C+q)))
	Y = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	E = 16
	Z = D + E
	aa = *(*int32)(unsafe.Add(a, uint32(D+q)))
	f = aa + -1
	g = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	ab = C + E
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	bh = m.G0
	k = bh - 32
	m.G0 = k
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&E != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[13]))
	bm = Fn4454(m, bl, 16951421, k)
	a = m.M
	d = bk
b:
	m.G0 = k + 32
	if d == 0 {
		e = Y
		goto a
	}
	h = r + f
	if h != 0 {
		goto n
	}
	b = 19731580
c:
	if b == 0 {
		goto o
	}
	if 1 <= f {
		goto p
	}
	l = 0
f:
	aF = b + 16
	aG = 2
	*(*int32)(unsafe.Add(a, uint32(aF+l<<(uint(aG)%32)))) = d
	if r < aG {
		goto g
	}
	if r == 2 {
		aN = 1
		aO = l
		goto q
	}
	aH = r + -1
	P = 0
	z = P
	aI = P
r:
	aJ = C + z
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
s:
	aL = b + l<<2 + z
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
t:
	*(*int32)(unsafe.Add(a, uint32(aL+24))) = R
	A = aI + -2
	if P-aH&-2 != A {
		z = z + 8
		aI = A
		goto r
	}
	if aH&1 == 0 {
		goto g
	}
	aN = 1 - A
	aO = l - A
q:
	S = *(*int32)(unsafe.Add(a, uint32(ab+aN<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
u:
	*(*int32)(unsafe.Add(a, uint32(aF+aO<<2+4))) = S
g:
	aQ = 12
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1+aQ)))
	i = Fn583(m, bE, bF)
	a = m.M
	if i != 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		e = 0
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	T = 0
	if aS == T {
		W = T
		X = b
		goto d
	}
	e = T
a:
	m.G0 = p + 16
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	bO = Fn4454(m, bN, 16890944, p)
	a = m.M
	e = bM
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if bn&16 == 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(ac+12)))
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bo
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[13]))
		br = Fn4454(m, bq, 16835249, k+16)
		a = m.M
		d = bp
		goto b
	}
	ad = 19697544
	if g == ad {
		bs = Fn3336(m, j)
		a = m.M
		d = bs
		goto b
	}
	if j == ad {
		bt = Fn3336(m, g)
		a = m.M
		d = bt
		goto b
	}
	ae = 8
	s = *(*int32)(unsafe.Add(a, uint32(g+ae)))
	F = *(*int32)(unsafe.Add(a, uint32(j+ae)))
	if !(s <= F^2147483647) {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bv, 16800623)
		a = m.M
		d = bu
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if af&64 != 0 {
		t = 127
		goto w
	}
	ag = 2
	ah = int32(uint32(af)>>(uint(ag)%32)) & 7
	if ah == ag {
		goto x
	}
	ai = 1114111
y:
	if ah == 1 {
		goto z
	}
	aj = ai
A:
	t = aj
w:
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ak&64 != 0 {
		ap = t
		goto B
	}
	al = 2
	am = int32(uint32(ak)>>(uint(al)%32)) & 7
	if am == al {
		goto C
	}
	an = 1114111
D:
	if am == 1 {
		goto E
	}
	G = an
F:
	if uint32(G) < uint32(t) {
		goto G
	}
	ao = G
H:
	ap = ao
B:
	u = Fn3297(m, F+s, ap)
	a = m.M
	if u != 0 {
		goto I
	}
	d = 0
	goto b
x:
	ai = 65535
	goto y
z:
	aj = 255
	goto A
C:
	an = 65535
	goto D
E:
	G = 255
	goto F
G:
	ao = t
	goto H
I:
	n = 0
	bw = Fn3298(m, u, n, g, n, s, n)
	a = m.M
	bx = Fn3298(m, u, s, j, n, F, n)
	a = m.M
	d = u
	goto b
d:
	Fn2323(m, X)
	a = m.M
	e = W
	goto a
v:
	aV = 19636824
	aW = 0
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	if V&4 == aW {
		a0 = aX
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	bG = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	aZ = bG + bH
	a0 = aX + aZ<<2 + (aZ+3)&-4 + 4
J:
	c = Fn4589(m, a0, (int32(uint32(V)>>14)&1+base.B2i32(V&24 != aW))<<3)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aV
	a1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < a1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = a1 + 1
K:
	Fn2386(m, c)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bI&4 == 0 {
		goto h
	}
	Fn2054(m, c, aV)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	B = c + -8
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bJ == 0 {
		goto N
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = Y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	U = 0
	if aU == U {
		W = U
		X = d
		goto d
	}
	e = U
	goto a
n:
	if !(-1 < h) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(h) {
		goto O
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	v = bz + h<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if w == by {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))) = bB + -1
	Fn2386(m, w)
	a = m.M
	H = w
P:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	o = H
Q:
	as = h << 2
	if as == 0 {
		goto R
	}
	base.MemoryFill(m, o+16, int32(0), as)
R:
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	I = o + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = o + -4
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bC&3
	ay = at + 3824
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	b = o
	goto c
k:
	b = 0
	goto c
S:
	ar = Fn4493(m)
	a = m.M
	if ar != 0 {
		o = ar
		goto Q
	}
	goto k
j:
	aq = Fn4590(m, 19637168, h)
	a = m.M
	if aq != 0 {
		H = aq
		goto P
	}
	goto k
O:
	if 536870907 < uint32(h) {
		goto S
	}
	goto j
p:
	if aa == 2 {
		N = 0
		goto T
	}
	az = 20
	x = b + az
	y = D + az
	aA = 0
U:
	J = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(x+-4))) = J
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	aD = 8
	L = aA + 2
	if f&2147483646 != L {
		x = x + aD
		y = y + aD
		aA = L
		goto U
	}
	if f&1 == 0 {
		l = f
		goto f
	}
	N = L
T:
	O = *(*int32)(unsafe.Add(a, uint32(Z+N<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b+16+N<<2))) = O
	l = f
	goto f
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		e = c
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		e = c
		goto a
	}
	W = c
	X = i
	goto d
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+3836)))
	a6 = a5 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = B
	a8 = c + -4
	bK = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | bK&3
	a9 = a4 + 3824
	bL = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	goto i
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, u, bs, bt, aa, p, q, F, G, H, ab, ac, ad, ae, af, bu int32
	var ag, I, ah, ai, aj, i, j, bv, bw, v, w, bx, by, ak, al, J int32
	var r, am, an, ao, ap, aq, K, ar, bz, as, bA, b, bB, bC, x, y int32
	var bD, bE, at, au, L, s, av, aw, ax, ay, az, N, aA, bF, aB, bG int32
	var c, O, aC, P, Q, aD, R, S, f, z, A, d, aE, bH, aF, h int32
	var bI, l, bJ, bK, bL, bM, bN, aG, bO, bP, bQ, bR, bS, aH, bT, bU int32
	var aI, B, T, bV, bW, aJ, aK, aL, aM, aN, C, aO, aP, aQ, aR, U int32
	var aS, aT, D, t, bX, bY, k, aU, aV, V, aW, aX, W, aY, aZ, a0 int32
	var a1, X, a2, a3, n, o, a4, Y, a5, a6, Z, a7, a8, bZ, b0, a9 int32
	var ba, e, bb, b1, bc, bd, E, b2, be, bf, bg, bh, bi, b3, bj, b4 int32
	var bk, bl, bm, bn, bo, b5, b6, b7, bp, bq, g int32
	_, _, _, _, _ = bN, bS, bX, bY, b7
	br = m.G0
	u = br - 16
	m.G0 = u
	if l2 == 0 {
		goto p
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bt, 16803032)
	a = m.M
	g = bs
a:
	m.G0 = u + 16
	return g
p:
	aa = 1
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q < aa {
		i = aa
		j = p
		goto q
	}
	F = 0
	G = l1 + 16
	H = F
	ab = q
	ac = F
	ad = F
r:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(af+84)))
	ag = bu & 268435456
	if ag == 0 {
		goto s
	}
	I = H
	ah = 1
t:
	ai = ac + base.B2i32(ad == 0)
	aj = ab + -1
	if aj != 0 {
		G = G + 4
		H = I
		ab = aj
		ac = ai
		ad = ah
		goto r
	}
	i = ai + (int32(uint32(ag)>>28) ^ 1)
	j = I
q:
	if i != 0 {
		goto u
	}
	b = 19731580
d:
	if b == 0 {
		g = p
		goto a
	}
	if j != 0 {
		goto v
	}
	c = 19731580
e:
	if c == 0 {
		goto w
	}
	if 1 <= q {
		goto x
	}
	Y = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b+Y<<2+16))) = 19697544
y:
	a5 = 19636824
	a6 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	a7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if Z&4 == a6 {
		ba = a7
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[49]))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	a9 = bZ + b0
	ba = a7 + a9<<2 + (a9+3)&-4 + 4
z:
	e = Fn4589(m, ba, (int32(uint32(Z)>>14)&1+base.B2i32(Z&24 != a6))<<3)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a5
	bb = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = bb + 1
A:
	Fn2386(m, e)
	a = m.M
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if b1&4 == 0 {
		goto g
	}
	Fn2054(m, e, a5)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
C:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	E = e + -8
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b2 == 0 {
		goto D
	}
	Fn2318(m, e, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		g = p
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	if bq != 0 {
		g = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = p
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[13]))
	b7 = Fn4454(m, b6, 16954756, u)
	a = m.M
	g = b5
	goto a
s:
	if af != 19606964 {
		goto E
	}
	I = H + 1
	ah = 0
	goto t
u:
	if !(-1 < i) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto d
	}
	if 20 < uint32(i) {
		goto F
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	v = bw + i<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if w == bv {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))) = by + -1
	Fn2386(m, w)
	a = m.M
	J = w
G:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	r = J
H:
	am = i << 2
	if am == 0 {
		goto I
	}
	base.MemoryFill(m, r+16, int32(0), am)
I:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	K = r + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	ar = r + -4
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bz&3
	as = an + 3824
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	b = r
	goto d
j:
	b = 0
	goto d
J:
	al = Fn4493(m)
	a = m.M
	if al != 0 {
		r = al
		goto H
	}
	goto j
i:
	ak = Fn4590(m, 19637168, i)
	a = m.M
	if ak != 0 {
		J = ak
		goto G
	}
	goto j
F:
	if 536870907 < uint32(i) {
		goto J
	}
	goto i
v:
	if !(-1 < j) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(j) {
		goto K
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bC + j<<3
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if y == bB {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))) = bE + -1
	Fn2386(m, y)
	a = m.M
	L = y
L:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	s = L
M:
	av = j << 2
	if av == 0 {
		goto N
	}
	base.MemoryFill(m, s+16, int32(0), av)
N:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = s + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	aA = s + -4
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bF&3
	aB = aw + 3824
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	c = s
	goto e
l:
	c = 0
	goto e
O:
	au = Fn4493(m)
	a = m.M
	if au != 0 {
		s = au
		goto M
	}
	goto l
k:
	at = Fn4590(m, 19637168, j)
	a = m.M
	if at != 0 {
		L = at
		goto L
	}
	goto l
K:
	if 536870907 < uint32(j) {
		goto O
	}
	goto k
m:
	Fn2323(m, c)
	a = m.M
	g = bo
	goto a
x:
	O = 16
	aC = b + O
	P = 0
	Q = P
	aD = P
	R = P
P:
	S = l1 + O + R<<2
	f = aD
	z = R
	A = 0
Q:
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if bH&16 == 0 {
		goto R
	}
	if A == 0 {
		goto S
	}
	aF = b + 12 + f<<2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	bI = m.G0
	l = bI - 32
	m.G0 = l
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+87))))
	if bK&16 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	bN = Fn4454(m, bM, 16951421, l)
	a = m.M
	k = bL
b:
	m.G0 = l + 32
	if k != 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	V = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		g = V
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		bo = V
		goto m
	}
	g = V
	goto a
V:
	if o != 0 {
		goto y
	}
	Y = n
	goto f
c:
	a4 = z + 1
	if q != a4 {
		S = S + 4
		f = n
		z = a4
		A = o
		goto Q
	}
	goto V
R:
	if aE != 19606964 {
		n = f
		o = A
		goto c
	}
	if A != 0 {
		X = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC+f<<2))) = 19697544
	X = f + 1
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
X:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(c+O+Q<<2))) = d
	if q+-1 != z {
		Q = Q + a3
		aD = X
		R = z + a3
		goto P
	}
	Y = X
	goto f
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(aC+f<<2))) = d
	a1 = 1
	n = f + a1
	o = a1
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(aF))) = k
	W = 1
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		n = f
		o = W
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		n = f
		o = W
		goto c
	}
	Fn2323(m, h)
	a = m.M
	n = f
	o = W
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if bO&16 == 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(aG+12)))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = bP
		bQ = 0
		bR = *(*int32)(unsafe.Add(a, _consts[13]))
		bS = Fn4454(m, bR, 16835249, l+16)
		a = m.M
		k = bQ
		goto b
	}
	aH = 19697544
	if h == aH {
		bT = Fn3336(m, d)
		a = m.M
		k = bT
		goto b
	}
	if d == aH {
		bU = Fn3336(m, h)
		a = m.M
		k = bU
		goto b
	}
	aI = 8
	B = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	T = *(*int32)(unsafe.Add(a, uint32(d+aI)))
	if !(B <= T^2147483647) {
		bV = 0
		bW = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bW, 16800623)
		a = m.M
		k = bV
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aJ&64 != 0 {
		C = 127
		goto Z
	}
	aK = 2
	aL = int32(uint32(aJ)>>(uint(aK)%32)) & 7
	if aL == aK {
		goto aa
	}
	aM = 1114111
ab:
	if aL == 1 {
		goto ac
	}
	aN = aM
ad:
	C = aN
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aO&64 != 0 {
		aT = C
		goto ae
	}
	aP = 2
	aQ = int32(uint32(aO)>>(uint(aP)%32)) & 7
	if aQ == aP {
		goto af
	}
	aR = 1114111
ag:
	if aQ == 1 {
		goto ah
	}
	U = aR
ai:
	if uint32(U) < uint32(C) {
		goto aj
	}
	aS = U
ak:
	aT = aS
ae:
	D = Fn3297(m, T+B, aT)
	a = m.M
	if D != 0 {
		goto al
	}
	k = 0
	goto b
aa:
	aM = 65535
	goto ab
ac:
	aN = 255
	goto ad
af:
	aR = 65535
	goto ag
ah:
	U = 255
	goto ai
aj:
	aS = C
	goto ak
al:
	t = 0
	bX = Fn3298(m, D, t, h, t, B, t)
	a = m.M
	bY = Fn3298(m, D, B, d, t, T, t)
	a = m.M
	k = D
	goto b
h:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		g = e
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		g = e
		goto a
	}
	bo = e
	goto m
D:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = e + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | b3&3
	bj = be + 3824
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = E
	goto h
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, b, br, bs, bt, bu, Q, bv, bw, bx, by, ah, bz, bA, ai, aj int32
	var ak, al, am, an, ao, s, ap, aq, bB, ar, R, as, bC, at, au, t int32
	var A, bD, bE, bF, av, bG, bH, aw, bI, bJ, S, ax, T, ay, c, u int32
	var az, B, aA, k, l, bK, bL, v, aB, U, bM, bN, bO, bP, bQ, p int32
	var bR, bS, bT, bU, V, aC, aD, aE, aF, w, C, aG, q, bV, aH, W int32
	var X, aI, aJ, bW, D, E, bX, bY, aK, h, aL, aM, aN, aO, aP, Y int32
	var aQ, bZ, aR, b0, F, G, i, aS, b1, n, b2, aT, aU, r, b3, aV int32
	var aW, b4, aX, b5, aY, aZ, b6, a0, a1, a2, b7, x, a3, a4, a5, H int32
	var I, a6, a7, b8, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, ci, cj int32
	var ck, cl, a8, a9, j, o, ba, Z, bb, cm, J, bc, cn, co, cp, cq int32
	var aa, ab, cr, d, cs, K, L, ct, ac, bd, cu, be, bf, bg, y, ad int32
	var cv, N, cw, ae, af, bh, bi, cx, cy, cz, e, z, O, bj, ag, bk int32
	var bl, bm, bn, P, bo, bp, f int32
	_, _, _, _, _, _ = bu, by, bP, b6, cc, cy
	bq = m.G0
	b = bq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if br&1 == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	bu = Fn4454(m, bt, 17027027, b+32)
	a = m.M
	f = -1
a:
	m.G0 = b + 64
	return f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bv&16 == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(Q+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = bw
		bx = *(*int32)(unsafe.Add(a, _consts[13]))
		by = Fn4454(m, bx, 17024118, b)
		a = m.M
		f = -1
		goto a
	}
	if Q != 19646544 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		A = l1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
	A = l1
j:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if bD&3 != 0 {
		c = A
		goto k
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	av = b + 56
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	bH = Fn3312(m, bF, bG, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = bH
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if bI&3 != 0 {
		c = aw
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bJ, 16898455)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if ax <= 1073741823 {
		goto y
	}
	f = -1
	goto a
x:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if bA&16 != 0 {
		goto z
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	t = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		A = t
		goto j
	}
	f = -1
	goto a
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aj&64 != 0 {
		ao = 127
		goto A
	}
	ak = 2
	al = int32(uint32(aj)>>(uint(ak)%32)) & 7
	if al == ak {
		goto B
	}
	am = 1114111
C:
	if al == 1 {
		goto D
	}
	an = am
E:
	ao = an
A:
	s = Fn3297(m, ai, ao)
	a = m.M
	if s != 0 {
		goto F
	}
	t = 0
	goto l
B:
	am = 65535
	goto C
D:
	an = 255
	goto E
F:
	ap = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	aq = 28
I:
	ar = s + aq
J:
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if R&32 == 0 {
		goto K
	}
	if R&64 != 0 {
		goto L
	}
	as = 28
M:
	at = l1 + as
N:
	au = int32(uint32(R)>>2) & 7 * ai
	if au == 0 {
		goto O
	}
	base.MemoryCopy(m, ar, at, au)
O:
	t = s
	goto l
G:
	bB = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ar = bB
	goto J
H:
	aq = 20
	goto I
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	at = bC
	goto N
L:
	as = 20
	goto M
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	B = b + 60
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(u+192)))
	l = aA + (k^int32(uint32(c)>>3))&4095*12
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if bK != k {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if bL != c {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if v != 0 {
		goto P
	}
	U = 1
n:
	*(*int32)(unsafe.Add(a, uint32(B))) = U
o:
	aF = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == aF {
		W = az
		X = aF
		goto p
	}
	if w&1 == 0 {
		goto Q
	}
	C = w & -2
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		q = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	q = C
q:
	bV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bV+140)))
	if aH != 0 {
		goto R
	}
	W = q
	X = 0
p:
	aI = l0 + 132
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		G = aJ
		goto S
	}
	bW = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	if E == bW {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55]))) = bY + -1
	Fn2386(m, E)
	a = m.M
	h = E
U:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Y = h + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y
	aQ = h + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bZ&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aL
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aL
	aR = aM + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	F = h
V:
	*(*int32)(unsafe.Add(a, uint32(aI))) = F
	if F == 0 {
		goto r
	}
	G = F
S:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = b + 52
	b1 = m.G0
	n = b1 - 16
	m.G0 = n
	b2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b2 != 19646544 {
		goto W
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aT != -1 {
		a2 = aT
		goto s
	}
W:
	aU = Fn2347(m, i)
	a = m.M
	if aU != -1 {
		a2 = aU
		goto s
	}
	r = Fn4477(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	if b3 == aV {
		goto X
	}
	Fn4456(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	a6 = -1
Y:
	m.G0 = n + 16
	if a6 < 0 {
		goto r
	}
	Fn2854(m, l0)
	a = m.M
	a7 = -1
	b8 = Fn2058(m, G, i, l2)
	a = m.M
	if a7 < b8 {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[56]))
	cc = Fn4454(m, cb, 17029767, b+16)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[56]))
	ce = Fn4474(m, cd)
	a = m.M
	if ce == ca {
		goto d
	}
	cf = 0
	g = Fn4477(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[56]))
	ch = Fn4470(m, g, cg)
	a = m.M
	if ch == cf {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ci != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if cj != 0 {
		goto e
	}
	ck = Fn2355(m, g, 19717060, i)
	a = m.M
	if ck != 0 {
		goto aa
	}
	cl = Fn2355(m, g, 19717656, l0)
	a = m.M
	if cl == 0 {
		goto e
	}
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
ab:
	e = a7
b:
	z = e
	O = W
	bj = X
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto t
	}
	Fn2323(m, ag)
	a = m.M
t:
	if bj != 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto h
	}
	Fn2323(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		f = z
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		f = z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		f = z
		goto a
	}
	Fn2323(m, P)
	a = m.M
	f = z
	goto a
y:
	T = -1
	ay = ax + T
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	if ay != 0 {
		f = T
		goto a
	}
	Fn2323(m, S)
	a = m.M
	f = T
	goto a
m:
	if k != 0 {
		p = k
		goto f
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(u+206))))
	if 999 < uint32(bM) {
		p = k
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bN != 19646544 {
		p = k
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 100 < bO {
		p = k
		goto f
	}
	bP = Fn2851(m, aA, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u+192)))
	p = bQ
f:
	bR = Fn2871(m, u, c, B)
	a = m.M
	if -1 < bR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto o
P:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(aB < 1073741824) {
		U = v | 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	U = v
	goto n
ad:
	if p == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bS != 19646544 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 100 < bT {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))) = bU & -2
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52]))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	if aE != 0 {
		goto c
	}
	Fn2323(m, V)
	a = m.M
c:
	goto o
r:
	e = -1
	goto b
R:
	cz = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, q, l0, l2)
	a = m.M
	z = cz
	O = q
	bj = 0
	goto ac
Q:
	if w != 0 {
		q = w
		goto q
	}
	W = 0
	X = 1
	goto p
T:
	aK = Fn4588(m, 19611248)
	a = m.M
	if aK != 0 {
		h = aK
		goto U
	}
	Fn1928(m, 19614452)
	a = m.M
	F = 0
	goto V
s:
	b7 = Fn1934(m, G, i, a2, n+12)
	a = m.M
	if b7 != -3 {
		goto af
	}
	H = -1
	I = 0
i:
	*(*int32)(unsafe.Add(a, uint32(aS))) = I
	a6 = H
	goto Y
X:
	aW = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aW != 19614240 {
		goto ag
	}
	aY = 17017318
	aZ = aV
ah:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	b6 = Fn4454(m, aZ, aY, n)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
	goto g
ag:
	b4 = Fn2866(m, aW, 19614240)
	a = m.M
	if b4 != 0 {
		goto ai
	}
	aX = 17017359
aj:
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = aX
	aZ = b5
	goto ah
ai:
	aX = 17017318
	goto aj
af:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if x == 0 {
		a3 = 0
		H = a3
		I = a3
		goto i
	}
	a4 = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		H = a4
		I = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	H = a4
	I = x
	goto i
Z:
	j = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ba < 5 {
		e = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if Z&28 != 4 {
		e = j
		goto b
	}
	if Z&32 == 0 {
		goto ak
	}
	if Z&64 != 0 {
		goto al
	}
	bb = 28
am:
	J = o + bb
an:
	bc = J + ba
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bc+-2))))
	if cn != 95 {
		e = j
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bc+-1))))
	if co != 95 {
		e = j
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cp != 95 {
		e = j
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	if cq != 95 {
		e = j
		goto b
	}
	aa = 19639224
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == o {
		goto ap
	}
	if ab != 0 {
		aa = aa + 28
		goto ao
	}
ap:
	if ab == 0 {
		e = j
		goto b
	}
	cr = m.G0
	d = cr - 64
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, _consts[57]))
	if cs != 0 {
		goto aq
	}
	be = d + 16
ar:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bg == bf {
		goto u
	}
	y = bg
	ad = d + 16
as:
	if uint32(y) <= 19639200 {
		af = y
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	N = y
at:
	cw = *(*int32)(unsafe.Add(a, uint32(N+-24)))
	if cw != cv {
		af = N
		goto v
	}
	ae = N + -28
	if 19639200 < uint32(ae) {
		N = ae
		goto at
	}
	af = ae
v:
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	bh = ad + 4
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 0 {
		y = bi
		ad = bh
		goto as
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cx == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	cy = Fn2995(m, l0, o, d+8)
	a = m.M
u:
	m.G0 = d + 64
	e = j
	goto b
d:
	goto ab
e:
	Fn4456(m, g)
	a = m.M
	goto d
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(o+28)))
	J = cm
	goto an
al:
	bb = 20
	goto am
aq:
	K = d + 16
	L = 19639200
au:
	ct = *(*int32)(unsafe.Add(a, uint32(L+24)))
	if ct != o {
		ac = K
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	ac = K + 4
av:
	bd = L + 28
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cu != 0 {
		K = ac
		L = bd
		goto au
	}
	be = ac
	goto ar
}
func Fn2971(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = 19700568
	v = b + 8
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f+192)))
	h = N + (g^2462571)&4095*12
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	if aC != g {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	if aD != C {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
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
	F = 19700600
	x = b + 8
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(f+192)))
	j = T + (i^2462575)&4095*12
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	if aO != i {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if aP != F {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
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
	if I != 19580768 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aZ != 132 {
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
	Fn2323(m, e)
	a = m.M
e:
	ab = Fn2343(m, l0, l1, 0, 1)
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
	Fn2323(m, d)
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
	aF = *(*int32)(unsafe.Add(a, _consts[58]))
	if aF != 19646544 {
		l = g
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[59]))
	if 100 < aG {
		l = g
		goto f
	}
	aH = Fn2851(m, N, f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f+192)))
	l = aI
f:
	aJ = Fn2871(m, f, C, v)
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
	aK = *(*int32)(unsafe.Add(a, _consts[58]))
	if aK != 19646544 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	if 100 < aL {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))) = aM & -2
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))) = C
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	if R != 0 {
		goto b
	}
	Fn2323(m, E)
	a = m.M
b:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f+72))) = 1178
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	aN = Fn2970(m, 19700600, b+8, 2)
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
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	if aR != 19646544 {
		n = i
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, _consts[62]))
	if 100 < aS {
		n = i
		goto g
	}
	aT = Fn2851(m, T, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f+192)))
	n = aU
g:
	aV = Fn2871(m, f, F, x)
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
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	if aW != 19646544 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[62]))
	if 100 < aX {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = aY & -2
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = V + 1
D:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = F
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = X
	if X != 0 {
		goto c
	}
	Fn2323(m, H)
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
	a7 = Fn899(m, e, b+8, 2, 0)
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
	Fn2323(m, e)
	a = m.M
t:
	if k != 0 {
		c = k
		goto a
	}
	z = 0
	ba = *(*int32)(unsafe.Add(a, _consts[56]))
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if ap == z {
		aq = z
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bc
F:
	bd = Fn4470(m, aq, ba)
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
	Fn2323(m, A)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av+86))))
	if bf&2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bg = Fn899(m, d, b+8, 2, 0)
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
		a3 = Fn899(m, d, b+8, 2, 0)
		a = m.M
		c = a3
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af+136)))
	if ag == 0 {
		a4 = Fn903(m, d, l1)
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
	J = Fn903(m, s, l1)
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
	Fn2323(m, s)
	a = m.M
	c = J
	goto a
E:
	ak = *(*int32)(unsafe.Add(a, uint32(I+136)))
	if ak == 0 {
		a8 = Fn903(m, e, l1)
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
	K = Fn903(m, t, l1)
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
	Fn2323(m, t)
	a = m.M
	k = K
	goto d
G:
	aw = *(*int32)(unsafe.Add(a, uint32(av+136)))
	if aw == 0 {
		bh = Fn903(m, d, l1)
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
	L = Fn903(m, u, l1)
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
	Fn2323(m, u)
	a = m.M
	c = L
	goto a
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, ao, c, ap, aq, k, l, A, B, n, ar, C, D, E, F, G int32
	var o, H, p, f, I, as, at, q, J, K, L, N, au, av, aw, ax int32
	var ay, O, P, Q, R, r, g, S, T, az, aA, aB, h, U, V, d int32
	var aC, aD, s, W, X, Y, Z, aE, aF, t, u, aa, aG, b, aH, v int32
	var aI, w, aJ, x, aK, i, ab, ac, ad, ae, af, j, aL, ag, ah, ai int32
	var aj, y, ak, al, am, an, aM, aN, aO, aP, aQ, z int32
	e = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l4 - (l3 + l5 + l6) - base.B2i32(l7 != e)
	if l7 == e {
		k = e
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l8)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	k = aq
f:
	l = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	A = 16
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = k
	n = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l9+A)))
	switch ar + -32 {
	case 0:
		goto g
	default:
	case 11:
		goto h
	}
	G = 45
	if l2 != G {
		H = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	o = G
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(o)
	H = 1
i:
	if l6 != 0 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = p
	O = l1
	P = k
	Q = H
	R = l5
	r = p
	g = p
k:
	S = O + Q + P + g + R
	T = 0
	az = *(*int32)(unsafe.Add(a, uint32(l9)))
	if az != 48 {
		h = T
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	if aA != 61 {
		h = T
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	h = g + aB - (S + r)
c:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = h
	U = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if U != 0 {
		goto l
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = V
	t = V
	u = r
	aa = g
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	b = aG - (S + t + u) + aa
	if b < 1 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	switch aH + -60 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		goto p
	case 34:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aI
r:
	if w != 0 {
		i = w
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aJ != 0 {
		i = 0
		goto a
	}
	x = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK == x {
		ae = x
		goto s
	}
	i = x
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l10)))
	ac = *(*int32)(unsafe.Add(a, uint32(l9)))
	if uint32(ac) < uint32(ab) {
		goto t
	}
	ad = ac
u:
	*(*int32)(unsafe.Add(a, uint32(l10))) = ad
	ae = i
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if af == 0 {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(l10)))
	aL = *(*int32)(unsafe.Add(a, uint32(l8)))
	ag = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	if ag&64 != 0 {
		goto w
	}
	ah = 2
	ai = int32(uint32(ag)>>(uint(ah)%32)) & 7
	if ai == ah {
		goto x
	}
	aj = 1114111
y:
	if ai == 1 {
		goto z
	}
	y = aj
A:
	if uint32(y) < uint32(j) {
		goto B
	}
	ak = y
C:
	an = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l10))) = an
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = u + t + ae + af + aM + aN + aO + aP + aQ
e:
	m.G0 = c + 16
	return z
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	E = 45
	if l2 == E {
		goto E
	}
	F = 32
F:
	o = F
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	C = 45
	if l2 == C {
		goto G
	}
	D = 43
H:
	o = D
	goto b
G:
	D = C
	goto H
E:
	F = E
	goto F
j:
	f = 0
	I = 12
	as = *(*int32)(unsafe.Add(a, uint32(l8+I)))
	at = *(*int32)(unsafe.Add(a, uint32(l8+8)))
	q = Fn3243(m, f, f, f, f, l6, l6, as, at, c+I, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = q
	J = -1
	if q == J {
		z = J
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l10)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < uint32(K) {
		goto I
	}
	N = L
J:
	*(*int32)(unsafe.Add(a, uint32(l10))) = N
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = ax
	P = aw
	Q = ay
	R = au
	r = q
	g = av
	goto k
I:
	N = K
	goto J
l:
	d = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l8+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	s = Fn3243(m, d, d, d, d, U, h, aC, aD, c+8, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = s
	W = -1
	if s == W {
		z = W
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l10)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) < uint32(X) {
		goto K
	}
	Z = Y
L:
	*(*int32)(unsafe.Add(a, uint32(l10))) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	t = s
	u = aF
	aa = aE
	goto m
K:
	Z = X
	goto L
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	i = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	goto d
q:
	v = int32(uint32(b) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b - v
	w = v
	goto r
t:
	ad = ab
	goto u
w:
	al = 127
	if uint32(al) < uint32(j) {
		goto M
	}
	am = al
N:
	an = am
	goto D
x:
	aj = 65535
	goto y
z:
	y = 255
	goto A
B:
	ak = j
	goto C
M:
	am = j
	goto N
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var bm, b, bn, bo, bp, j, bq, br, C, bs, S, bt, bu, bv, w, T int32
	var U, x, V, bw, bx, W, h, by, X, bz, bA, p, Y, Z, bB, bC int32
	var bD, aa, D, bE, bF, q, ab, ac, bG, bH, bI, ad, E, bJ, r, ae int32
	var af, bK, bL, bM, ag, ah, y, s, ai, aj, k, ak, z, al, am, bN int32
	var F, G, bO, d, an, bP, bQ, bR, ao, bS, A, ap, bT, bU, bV, bW int32
	var bX, bY, aq, H, bZ, e, ar, as, b0, b1, b2, b3, l, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, at, f, cc, cd, au, I, ce, av, aw, J, ax int32
	var n, cf, cg, K, o, ay, ch, ci, L, az, aA, cj, ck, cl, N, aB int32
	var aC, aD, aE, cm, t, cn, O, aF, aG, aH, aI, aJ, aK, u, B, co int32
	var cp, aL, aM, aN, aO, aP, cq, cr, c, v, i, aQ, aR, aS, aT, aU int32
	var P, cs, ct, aV, cu, cv, cw, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, cx, a6, a7, cy, cz, a8, a9, ba, cA, bb, cB, cC, bc, bd, cD int32
	var be, cE, bf, Q, cF, bg, bh, bi, bj, R, bk, bl, g int32
	_, _, _, _, _, _, _, _ = bv, bD, bI, bM, b3, b6, cb, cg
	bm = m.G0
	b = bm - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn != 0 {
		goto f
	}
	bo = 0
	bp = m.G0
	j = bp - 16
	m.G0 = j
	bq = *(*int32)(unsafe.Add(a, _consts[9]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[65])))
	if l0 != 0 {
		goto v
	}
	C = 16795051
w:
	bs = Fn2030(m, br, C, j+12)
	a = m.M
	if bs < 0 {
		w = bo
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S != 0 {
		w = S
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[66]))
	bv = Fn4454(m, bu, 17023042, j)
	a = m.M
	w = bt
g:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w != 0 {
		goto f
	}
	g = -1
a:
	m.G0 = b + 32
	return g
f:
	T = *(*int32)(unsafe.Add(a, uint32(l7)))
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	x = *(*int32)(unsafe.Add(a, uint32(l8)))
	if x != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	bw = *(*int32)(unsafe.Add(a, uint32(l5)))
	bx = m.G0
	W = 32
	h = bx - W
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h+16))) = T
	*(*int32)(unsafe.Add(a, uint32(h+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw - V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	by = *(*int32)(unsafe.Add(a, _consts[67]))
	X = Fn909(m, by, 16811068, h)
	a = m.M
	m.G0 = h + W
	*(*int32)(unsafe.Add(a, uint32(l8))) = X
	F = X
y:
	G = -1
	if F == 0 {
		g = G
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn903(m, bO, F)
	a = m.M
	if d == 0 {
		g = G
		goto a
	}
	an = 4
	bP = *(*int32)(unsafe.Add(a, uint32(d+an)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if bQ&an != 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bR, 16901281)
	a = m.M
b:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		g = G
		goto a
	}
	R = -1
	bk = bj + R
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		g = R
		goto a
	}
	bl = R
A:
	Fn2323(m, d)
	a = m.M
	g = bl
	goto a
v:
	C = l0
	goto w
x:
	bz = 0
	bA = m.G0
	p = bA - 16
	m.G0 = p
	Y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	if Y == Z {
		goto h
	}
	bB = Fn2866(m, Y, Z)
	a = m.M
	if bB != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	bD = Fn4454(m, bC, 16954339, p)
	a = m.M
	aa = -1
B:
	m.G0 = p + 16
	if aa != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l8)))
	bE = 0
	bF = m.G0
	q = bF - 16
	m.G0 = q
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	if ab == ac {
		goto j
	}
	bG = Fn2866(m, ab, ac)
	a = m.M
	if bG != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	bI = Fn4454(m, bH, 16954339, q)
	a = m.M
	ad = -1
C:
	m.G0 = q + 16
	if ad != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l8)))
	bJ = m.G0
	r = bJ - 16
	m.G0 = r
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	if ae == af {
		goto k
	}
	bK = Fn2866(m, ae, af)
	a = m.M
	if bK != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	bM = Fn4454(m, bL, 16954339, r)
	a = m.M
	k = -1
c:
	m.G0 = r + 16
	if k == 0 {
		goto l
	}
i:
	ak = -1
	z = *(*int32)(unsafe.Add(a, uint32(l8)))
	if z == 0 {
		g = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < al {
		g = ak
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto l
	}
	Fn2323(m, z)
	a = m.M
l:
	bN = *(*int32)(unsafe.Add(a, uint32(l8)))
	F = bN
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = U
	aa = bz
	goto B
j:
	*(*int32)(unsafe.Add(a, uint32(D+48))) = T
	ad = bE
	goto C
k:
	ag = Fn3310(m, l3)
	a = m.M
	if ag == 0 {
		k = -1
		goto c
	}
	ah = E + 52
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	s = 0
	if y == s {
		k = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		k = s
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		k = s
		goto c
	}
	Fn2323(m, y)
	a = m.M
	k = s
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	ao = 16
	bS = m.G0
	A = bS - ao
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b + ao
	ap = 4
	bT = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&ap != 0 {
		goto D
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bW, 16900702)
	a = m.M
	aq = bV
E:
	m.G0 = A + 16
	if aq == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l8)))
	bZ = m.G0
	e = bZ - 48
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	as = *(*int32)(unsafe.Add(a, _consts[64]))
	if ar == as {
		goto m
	}
	b0 = Fn2866(m, ar, as)
	a = m.M
	if b0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = H
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[13]))
	b3 = Fn4454(m, b2, 16954339, e+32)
	a = m.M
	f = b1
d:
	m.G0 = e + 48
	if f == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l5)))
	cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	au = f + 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = au + I
	ce = *(*int32)(unsafe.Add(a, uint32(l7)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < J {
		n = J
		goto F
	}
	ax = J + I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	n = ax
F:
	if n < 0 {
		goto G
	}
	if n <= I {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	cg = Fn4454(m, cf, 16821597, b)
	a = m.M
	goto b
D:
	bX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bY = Fn4600(m, d, d+16, bX, 16901278, A+12, 0)
	a = m.M
	aq = bY
	goto E
m:
	l = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 16799253
		b4 = 0
		b5 = *(*int32)(unsafe.Add(a, _consts[13]))
		b6 = Fn4454(m, b5, 16793923, e)
		a = m.M
		f = b4
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16817289
		b9 = 0
		ca = *(*int32)(unsafe.Add(a, _consts[13]))
		cb = Fn4454(m, ca, 16834694, e+16)
		a = m.M
		f = b9
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	f = l
	goto d
H:
	K = cc - (ce + cd)
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 1 < ay {
		goto I
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l5)))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = ci + n
	az = ch - L
	if K < az {
		aC = az
		aD = L
		goto o
	}
	c = o
	v = L
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i != 0 {
		goto J
	}
	Q = 0
p:
	if Q == -1 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cF
	*(*int32)(unsafe.Add(a, uint32(l9))) = v
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= 1073741823 {
		goto K
	}
	g = 0
	goto a
q:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l10+32))) = uint8(cn)
	O = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aF = O & 64
	if aF != 0 {
		aK = 127
		goto L
	}
	aG = 2
	aH = int32(uint32(O)>>(uint(aG)%32)) & 7
	if aH == aG {
		goto M
	}
	aI = 1114111
N:
	if aH == 1 {
		goto O
	}
	aJ = aI
P:
	aK = aJ
L:
	u = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	B = *(*int32)(unsafe.Add(a, uint32(l10+24)))
	co = *(*int32)(unsafe.Add(a, uint32(l10+12)))
	if uint32(co) < uint32(aK) {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l10+16)))
	if B-u <= cp-u {
		c = o
		v = t
		goto e
	}
	if B != u {
		goto r
	}
	c = o
	v = t
	goto e
o:
	aE = l10 + 24
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC - K + cm
	t = aD
	goto q
I:
	aA = l10 + 24
	cj = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay + cj + -1
	ck = *(*int32)(unsafe.Add(a, uint32(l5)))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = cl + n
	aB = ck - N
	if aB <= K {
		t = N
		goto q
	}
	aC = aB
	aD = N
	goto o
M:
	aI = 65535
	goto N
O:
	aJ = 255
	goto P
r:
	if aF != 0 {
		aP = 127
		goto R
	}
	aL = 2
	aM = int32(uint32(O)>>(uint(aL)%32)) & 7
	if aM == aL {
		goto S
	}
	aN = 1114111
T:
	if aM == 1 {
		goto U
	}
	aO = aN
V:
	aP = aO
R:
	cq = Fn3247(m, l10, B-u, aP)
	a = m.M
	if cq == -1 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = cr
	v = t
	goto e
Q:
	if B == u {
		c = o
		v = t
		goto e
	}
	goto r
S:
	aN = 65535
	goto T
U:
	aO = 255
	goto V
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ&64 != 0 {
		P = 127
		goto W
	}
	aR = 2
	aS = int32(uint32(aQ)>>(uint(aR)%32)) & 7
	if aS == aR {
		goto X
	}
	aT = 1114111
Y:
	if aS == 1 {
		goto Z
	}
	aU = aT
aa:
	P = aU
W:
	cs = *(*int32)(unsafe.Add(a, uint32(l10+12)))
	if uint32(cs) < uint32(P) {
		goto ab
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l10+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	if i <= ct-aV {
		bc = aV
		goto s
	}
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(l10)))
	if cu != 0 {
		goto t
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l10+32))))
	if cv != 0 {
		goto t
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(l10+33))) = uint8(cw)
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(l10))) = c
	aX = c + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY&64 != 0 {
		a3 = 127
		goto ad
	}
	aZ = 2
	a0 = int32(uint32(aY)>>(uint(aZ)%32)) & 7
	if a0 == aZ {
		goto ae
	}
	a1 = 1114111
af:
	if a0 == 1 {
		goto ag
	}
	a2 = a1
ah:
	a3 = a2
ad:
	*(*int32)(unsafe.Add(a, uint32(l10+12))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if a4&32 == 0 {
		goto ai
	}
	if a4&64 != 0 {
		goto aj
	}
	a5 = 28
ak:
	a6 = c + a5
al:
	*(*int32)(unsafe.Add(a, uint32(l10+4))) = a6
	a7 = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l10+33))))
	if cy != 0 {
		a8 = a7
		a9 = a7
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a8 = int32(uint32(cz)>>2) & 7
	a9 = i
am:
	*(*int32)(unsafe.Add(a, uint32(l10+16))) = a9
	*(*int32)(unsafe.Add(a, uint32(l10+8))) = a8
	ba = l10 + 20
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cA + i
	Q = 0
	goto p
X:
	aT = 65535
	goto Y
Z:
	aU = 255
	goto aa
u:
	Q = bf
	goto p
s:
	bd = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l10)))
	Fn3299(m, cD, bc, c, bd, i)
	a = m.M
	be = l10 + 20
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cE + i
	bf = bd
	goto u
t:
	bb = -1
	cB = Fn3247(m, l10, i, P)
	a = m.M
	if cB == bb {
		bf = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l10+20)))
	bc = cC
	goto s
ae:
	a1 = 65535
	goto af
ag:
	a2 = 255
	goto ah
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a6 = cx
	goto al
aj:
	a5 = 20
	goto ak
K:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = 0
	if bh != 0 {
		g = bi
		goto a
	}
	bl = bi
	goto A
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, j, o, a4, x, L, N, p, Z, y, z, g, aa, ab, ac, u int32
	var a5, a6, ad, a7, k, a8, a9, ba, ae, bb, d, bc, A, bd, B, be int32
	var af, C, bf, O, q, ag, ah, ai, aj, P, ak, al, am, Q, an, ao int32
	var bg, v, ap, bh, bi, aq, D, bj, bk, ar, bl, l, bm, bn, bo, as int32
	var bp, e, bq, E, br, F, bs, at, G, bt, R, r, au, av, aw, ax int32
	var S, ay, az, aA, T, aB, aC, bu, w, aD, bv, bw, bx, aE, aF, s int32
	var t, by, bz, h, bA, aG, aH, aI, bB, aJ, bC, bD, bE, aK, bF, bG int32
	var bH, bI, bJ, aL, aM, bK, aN, bL, bM, n, b, U, bN, c, aO, V int32
	var bO, aP, H, aQ, bP, W, bQ, aR, I, aS, bR, aT, bS, J, X, aU int32
	var K, aV, aW, bT, aX, aY, bU, bV, Y, aZ, a0, i, a1, a2, f int32
	_, _, _, _ = bb, bp, bJ, bV
	a3 = m.G0
	j = a3 - 32
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	L = l1 + 16
	N = a4 + o
i:
	p = 0
	Z = Fn4625(m, L, o, l2, p, 19648036, p, 3, p, p, j+20)
	a = m.M
	if Z == p {
		f = p
		goto a
	}
	y = Z
	z = N
o:
	if z != 0 {
		goto p
	}
	b = 19697544
h:
	if l0 != 19646544 {
		goto q
	}
	f = b
a:
	m.G0 = j + 32
	return f
n:
	x = l1 + 16
	if x == 0 {
		L = x
		N = o
		goto i
	}
	if 4 <= uint32(o) {
		L = x
		N = o
		goto i
	}
	y = x
	z = o
	goto o
p:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		ac = z
		goto j
	}
	aa = z + -1
	if aa != 0 {
		ac = aa
		goto j
	}
	ab = 0
	s = ab
	t = ab
r:
	if t|s != 0 {
		goto s
	}
	by = Fn2333(m, g)
	a = m.M
	b = by
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if u != 0 {
		goto t
	}
	aq = 0
u:
	D = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto v
	}
	ar = 16835469
	bl = m.G0
	l = bl - 16
	m.G0 = l
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	if D != 19619644 {
		goto w
	}
	as = 16896318
x:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	bp = Fn4454(m, bm, 16823403, l)
	a = m.M
	m.G0 = l + 16
	f = 0
	goto a
k:
	if g != 0 {
		s = aE
		t = aF
		goto r
	}
	b = 19697544
	goto h
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&16 != 0 {
		goto y
	}
	ad = 16835469
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if u != 19619644 {
		goto z
	}
	ae = 16896318
A:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	bb = Fn4454(m, a8, 16823403, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
y:
	d = Fn3380(m, u, j+16)
	a = m.M
	if d == 0 {
		goto B
	}
	if d&3 == 0 {
		q = d
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc != 0 {
		goto C
	}
	ap = d - d
D:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ap == bh {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bi, 16842662)
	a = m.M
B:
	f = 0
	goto a
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ae = ba
	goto A
E:
	if uint32(ac) <= 1 {
		aE = d
		aF = 0
		goto k
	}
	aq = d
	goto u
d:
	ap = v - d
	goto D
c:
	ag = q + -5
	ah = q + -4
F:
	ai = 4
	aj = ag + ai
	P = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = P
		goto F
	}
	am = aj
	Q = P
G:
	an = 1
	ao = am + an
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bg != 0 {
		am = ao
		Q = Q + an
		goto G
	}
	v = ao
	goto d
C:
	A = d + 1
	if A&3 == 0 {
		q = A
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bd == 0 {
		v = A
		goto d
	}
	B = d + 2
	if B&3 == 0 {
		q = B
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be == 0 {
		v = B
		goto d
	}
	af = 3
	C = d + af
	if C&af == 0 {
		q = C
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bf == 0 {
		v = C
		goto d
	}
	O = d + 4
	if O&3 != 0 {
		v = O
		goto d
	}
	q = O
	goto c
v:
	e = Fn3380(m, D, j+12)
	a = m.M
	if e != 0 {
		goto H
	}
	f = 0
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	as = bo
	goto x
H:
	if e&3 == 0 {
		r = e
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bq != 0 {
		goto I
	}
	aD = e - e
J:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aD == bv {
		aE = aq
		aF = e
		goto k
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bx, 16842662)
	a = m.M
	f = bw
	goto a
f:
	aD = w - e
	goto J
e:
	au = r + -5
	av = r + -4
K:
	aw = 4
	ax = au + aw
	S = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = S
		goto K
	}
	aA = ax
	T = S
L:
	aB = 1
	aC = aA + aB
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bu != 0 {
		aA = aC
		T = T + aB
		goto L
	}
	w = aC
	goto f
I:
	E = e + 1
	if E&3 == 0 {
		r = E
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if br == 0 {
		w = E
		goto f
	}
	F = e + 2
	if F&3 == 0 {
		r = F
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bs == 0 {
		w = F
		goto f
	}
	at = 3
	G = e + at
	if G&at == 0 {
		r = G
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bt == 0 {
		w = G
		goto f
	}
	R = e + 4
	if R&3 != 0 {
		w = R
		goto f
	}
	r = R
	goto e
s:
	bz = m.G0
	h = bz - 48
	m.G0 = h
	if g != 0 {
		goto M
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	n = 0
b:
	m.G0 = h + 48
	b = n
	goto h
M:
	bA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(bA+84)))
	if aG&134217728 == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH != 0 {
		goto O
	}
	aI = 0
	bB = Fn3338(m, s, t)
	a = m.M
	if bB < aI {
		goto P
	}
	aJ = 19697544
Q:
	n = aJ
	goto b
N:
	if aG&268435456 == 0 {
		goto R
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bE, 16924871)
	a = m.M
	n = bD
	goto b
O:
	bC = Fn3339(m, g+16, aH, s, t)
	a = m.M
	n = bC
	goto b
P:
	aJ = aI
	goto Q
R:
	aK = 0
	bF = Fn524(m, g, h+4, aK)
	a = m.M
	if !(-1 < bF) {
		bG = *(*int32)(unsafe.Add(a, uint32(g+4)))
		bH = *(*int32)(unsafe.Add(a, uint32(bG+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = bH
		bI = *(*int32)(unsafe.Add(a, _consts[13]))
		bJ = Fn4454(m, bI, 16920786, h)
		a = m.M
		n = aK
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aL != 0 {
		goto S
	}
	Fn519(m, h+4)
	a = m.M
	aM = 0
	bK = Fn3338(m, s, t)
	a = m.M
	if bK < aM {
		goto T
	}
	aN = 19697544
U:
	n = aN
	goto b
S:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = Fn3339(m, bL, aL, s, t)
	a = m.M
	Fn519(m, h+4)
	a = m.M
	n = bM
	goto b
T:
	aN = aM
	goto U
q:
	if b == 0 {
		f = b
		goto a
	}
	U = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, l0, U)
	a = m.M
	if c == U {
		i = U
		goto g
	}
	aO = 16
	V = b + aO
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = 8
	H = *(*int32)(unsafe.Add(a, uint32(b+aP)))
	*(*int32)(unsafe.Add(a, uint32(c+aP))) = H
	aQ = 12
	bP = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = bP
	W = c + aO
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aR = 2
	I = int32(uint32(bO)>>(uint(aR)%32)) & 7
	aS = bQ&-64 | I<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aS&-228 | bR&64
	aT = 1
	switch I + -1 {
	case 0:
		goto V
	case 1:
		J = I
		X = aT
		goto l
	default:
	}
	J = 4
	X = aT
l:
	if int32(base.Ui32(int32(2147483647))>>(uint(base.I32_ctz(J))%32)) <= H {
		goto m
	}
	aU = H + 1
	K = Fn2579(m, J*aU)
	a = m.M
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = K
	if X != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = K
	*(*int32)(unsafe.Add(a, uint32(c+20))) = H
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aV&32 == 0 {
		goto X
	}
	if aV&64 != 0 {
		goto Y
	}
	aW = 28
Z:
	aX = b + aW
aa:
	aY = I * aU
	if aY != 0 {
		goto ab
	}
	i = c
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		f = i
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		f = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = i
	goto a
V:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	J = 1
	X = base.B2i32(bS&64 == 0)
	goto l
m:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = Fn1228(m, bU)
	a = m.M
	Y = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		i = Y
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		i = Y
		goto g
	}
	Fn2323(m, c)
	a = m.M
	i = Y
	goto g
X:
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aX = bT
	goto aa
Y:
	aW = 20
	goto Z
ab:
	base.MemoryCopy(m, K, aX, aY)
	i = c
	goto g
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, d, e, b, g, s, O, aw, P, ax, Q, ay, R, az, S int32
	var aA, T, aB, n, U, t, u, h, v, w, i, x, V, aC, W, aD int32
	var X, aE, Y, aF, Z, aG, aa, aH, o, y, ab, ac, z, A, B, j int32
	var C, k, D, ad, aI, ae, aJ, af, aK, ag, aL, ah, aM, ai, aN, E int32
	var aj, p, F, G, H, I, f, l, J, ak, aO, al, aP, am, aQ, an int32
	var aR, ao, aS, ap, aT, K, L, aU, aV, aW, aX, aq, ar, aY, as, q int32
	var at, aZ, au, a0, av, a1, a2, r, a3, a4 int32
	_ = aX
	N = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(c < d) {
		return 1
	}
	e = c + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if s == 0 {
		goto m
	}
	if g&64 != 0 {
		goto n
	}
	S = 28
o:
	T = b + S
p:
	aB = *(*int32)(unsafe.Add(a, uint32(T+c<<2)))
	n = aB
c:
	if n == 91 {
		goto q
	}
	if n == 46 {
		goto r
	}
	r = 16845365
a:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a4, r)
	a = m.M
	return a3
l:
	if s == 0 {
		goto s
	}
	if g&64 != 0 {
		goto t
	}
	Q = 28
u:
	R = b + Q
v:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(R+c<<1))))
	n = az
	goto c
k:
	if s == 0 {
		goto w
	}
	if g&64 != 0 {
		goto x
	}
	O = 28
y:
	P = b + O
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P+c))))
	n = ax
	goto c
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = aw
	goto z
x:
	O = 20
	goto y
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = ay
	goto v
t:
	Q = 20
	goto u
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	T = aA
	goto p
n:
	S = 20
	goto o
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if a1 == a2 {
		goto A
	}
	return 2
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = e
	ab = 16877804
	if e == d {
		r = ab
		goto a
	}
	ac = 2
	z = b + 28
	A = c<<(uint(ac)%32) + 4
	B = c<<1 + ac
	j = e
B:
	C = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = k & 32
	switch int32(uint32(k)>>2)&7 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	if D == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	ah = 28
G:
	ai = b + ah
H:
	aN = *(*int32)(unsafe.Add(a, uint32(ai+A)))
	E = aN
d:
	if E == 93 {
		goto I
	}
	if d == C {
		r = ab
		goto a
	}
	A = A + 4
	B = B + 2
	j = C
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = e
	if e != d {
		goto J
	}
	y = d
e:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto b
J:
	U = 2
	t = b + 28
	u = c<<1 + U
	h = e
	v = c<<(uint(U)%32) + 4
K:
	w = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if x == 0 {
		goto N
	}
	if i&64 != 0 {
		goto O
	}
	Z = 28
P:
	aa = b + Z
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+v)))
	o = aH
f:
	if o == 91 {
		goto g
	}
	if o == 46 {
		goto g
	}
	if d != w {
		u = u + 2
		h = w
		v = v + 4
		goto K
	}
	y = d
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = h
	y = h
	goto e
M:
	if x == 0 {
		goto R
	}
	if i&64 != 0 {
		goto S
	}
	X = 28
T:
	Y = b + X
U:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(Y+u))))
	o = aF
	goto f
L:
	if x == 0 {
		goto V
	}
	if i&64 != 0 {
		goto W
	}
	V = 28
X:
	W = b + V
Y:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+h))))
	o = aD
	goto f
V:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	W = aC
	goto Y
W:
	V = 20
	goto X
R:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = aE
	goto U
S:
	X = 20
	goto T
N:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = aG
	goto Q
O:
	Z = 20
	goto P
I:
	aj = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	p = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if j <= p {
		as = -1
		goto h
	}
	F = 0
	G = p
	H = p << 2
	I = p << 1
Z:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(f+16)))
	J = l & 32
	switch int32(uint32(l)>>2)&7 + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	if J == 0 {
		goto ac
	}
	if l&64 != 0 {
		goto ad
	}
	ao = 28
ae:
	ap = f + ao
af:
	aT = *(*int32)(unsafe.Add(a, uint32(ap+H)))
	K = aT
i:
	L = Fn3273(m, K)
	a = m.M
	if 0 <= L {
		goto ag
	}
	q = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q != -1 {
		goto b
	}
	at = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if au == at {
		av = at
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = a0
ah:
	if av == 0 {
		goto b
	}
	return 0
D:
	if D == 0 {
		goto ai
	}
	if k&64 != 0 {
		goto aj
	}
	af = 28
ak:
	ag = b + af
al:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(ag+B))))
	E = aL
	goto d
C:
	if D == 0 {
		goto am
	}
	if k&64 != 0 {
		goto an
	}
	ad = 28
ao:
	ae = b + ad
ap:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+j))))
	E = aJ
	goto d
am:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = aI
	goto ap
an:
	ad = 20
	goto ao
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = aK
	goto al
aj:
	af = 20
	goto ak
E:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = aM
	goto H
F:
	ah = 20
	goto G
h:
	q = as
	goto j
aq:
	as = aq
	goto h
ab:
	if J == 0 {
		goto ar
	}
	if l&64 != 0 {
		goto as
	}
	am = 28
at:
	an = f + am
au:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(an+I))))
	K = aR
	goto i
aa:
	if J == 0 {
		goto av
	}
	if l&64 != 0 {
		goto aw
	}
	ak = 28
ax:
	al = f + ak
ay:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al+G))))
	K = aP
	goto i
av:
	aO = *(*int32)(unsafe.Add(a, uint32(f+28)))
	al = aO
	goto ay
aw:
	ak = 20
	goto ax
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	an = aQ
	goto au
as:
	am = 20
	goto at
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ap = aS
	goto af
ad:
	ao = 20
	goto ae
ag:
	aU = base.I32_div_u_s(L^2147483647, int32(10))
	if !(F <= aU) {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[8]))
		aX = Fn4454(m, aW, 16877573, aV)
		a = m.M
		q = -1
		goto j
	}
	aq = L + F*10
	ar = G + 1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ar < aY {
		F = aq
		G = ar
		H = H + 4
		I = I + 2
		goto Z
	}
	goto aq
A:
	r = 16877691
	goto a
}
func Fn4049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aj, b, ak, al, w, am, an, x, d, y, ao, ap, z, aq, A, ar int32
	var as, q, r, at, B, e, C, au, av, D, aw, E, ax, ay, F, G int32
	var H, I, az, J, aA, aB, l, aC, K, aD, n, aE, aF, aG, s, L int32
	var aH, f, aI, t, N, O, P, aJ, aK, aL, aM, h, i, Q, R, S int32
	var aN, aO, aP, aQ, T, aR, U, V, W, X, aS, Y, aT, aU, o, Z int32
	var aa, aV, k, ab, ac, u, aW, aX, aY, p, aZ, a0, a1, v, ad, a2 int32
	var ae, a3, af, a4, a5, a6, c, j, ag, ah, ai, a7, a8, a9, ba, g int32
	_, _, _ = aK, aO, a8
	aj = m.G0
	b = aj - 32
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3880)))
	if l7 != 0 {
		q = l7
		goto e
	}
	if al != 1 {
		q = l7
		goto e
	}
	w = 19948332
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if x == am {
		r = w
		goto j
	}
	d = x
o:
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < y {
		goto p
	}
	if y == 1 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ap & -2
	aq = *(*int32)(unsafe.Add(a, uint32(z+120)))
	if uint32(z+aq<<1+128) <= uint32(ao) {
		goto k
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if A != 0 {
		d = A
		goto o
	}
	r = w
j:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int32)(unsafe.Add(a, uint32(at+56)))
	if B == 0 {
		goto b
	}
	e = B
q:
	C = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < C {
		goto r
	}
	if C == 1 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+28)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	D = av & -2
	aw = *(*int32)(unsafe.Add(a, uint32(D+120)))
	if uint32(D+aw<<1+128) <= uint32(au) {
		goto l
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if E != 0 {
		e = E
		goto q
	}
b:
	aR = Fn4050(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	g = aR
a:
	m.G0 = b + 32
	return g
m:
	U = 0
	V = 19701612
	W = b + 28
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X == 19611248 {
		goto s
	}
	if X != 19614240 {
		goto t
	}
s:
	aS = Fn1954(m, l1, V, W)
	a = m.M
	o = aS
f:
	if o < 0 {
		c = U
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z != 0 {
		goto u
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[68]))
	k = Fn3310(m, 16920552)
	a = m.M
	if k == aa {
		goto g
	}
	Fn4458(m, l0, aV, k)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	c = aa
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		g = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		g = c
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		g = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
	if ai == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[70]))
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, a7)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	m.T0[ba].(func(*base.Module, int32))(m, j)
	a = m.M
	g = c
	goto a
e:
	if q != 0 {
		goto m
	}
	r = 19948332
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	as = *(*int32)(unsafe.Add(a, uint32(d+20)))
	q = base.B2i32(ar == as)
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if ax != ay {
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if l2 == F {
		goto b
	}
	G = 19701648
	H = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if I == 19611248 {
		goto w
	}
	if I != 19614240 {
		goto x
	}
w:
	az = Fn1954(m, l2, G, H)
	a = m.M
	l = az
h:
	if !(-1 < l) {
		g = 0
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC == 0 {
		goto b
	}
	K = -1
	aD = m.G0
	n = aD - 16
	m.G0 = n
	aE = Fn1789(m, l6, n+12)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aF == 0 {
		s = aE
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aG, 16788227)
	a = m.M
	s = -1
y:
	m.G0 = n + 16
	if s != -1 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if L == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aH != 0 {
		h = K
		goto d
	}
n:
	f = Fn4801(m, l0, l4, l2, s)
	a = m.M
	if f == 0 {
		h = K
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn597(m, aI, f)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		h = t
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		h = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if P == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[70]))
	aK = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, aJ)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	m.T0[aM].(func(*base.Module, int32))(m, f)
	a = m.M
	h = t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	if S == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	aO = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, aN)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+24)))
	m.T0[aQ].(func(*base.Module, int32))(m, i)
	a = m.M
i:
	T = 0
	if h < T {
		g = T
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
x:
	J = Fn506(m, l2, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	if J != 0 {
		l = 1
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[43]))
	aB = Fn4474(m, aA)
	a = m.M
	if aB == 0 {
		l = -1
		goto h
	}
	Fn4479(m)
	a = m.M
	l = 0
	goto h
t:
	Y = Fn506(m, l1, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		o = 1
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, _consts[43]))
	aU = Fn4474(m, aT)
	a = m.M
	if aU == 0 {
		o = -1
		goto f
	}
	Fn4479(m)
	a = m.M
	o = 0
	goto f
u:
	if l3 != 0 {
		goto B
	}
	u = 19619644
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+3876)))
	if base.B2i32(Z == aX) == 0 {
		goto D
	}
	aY = m.G0
	p = aY - 16
	m.G0 = p
	aZ = Fn1789(m, l6, p+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a0 == 0 {
		v = aZ
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a1, 16788227)
	a = m.M
	v = -1
E:
	m.G0 = p + 16
	if v != -1 {
		goto F
	}
	ad = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ae == ad {
		af = ad
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a3
G:
	if af != 0 {
		c = U
		goto c
	}
F:
	a4 = Fn4807(m, l0, l4, l1, l2, u, l5, v)
	a = m.M
	c = a4
	goto c
B:
	u = l3
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = Fn899(m, a5, b, 5, 0)
	a = m.M
	c = a6
	goto c
}
func Fn4133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, p, q, aE, aF, L, d, N, O, P, Q, D, R, aG, S int32
	var aH, E, aI, r, s, aJ, aK, T, b, U, V, W, X, Y, F, Z int32
	var aL, aa, aM, G, aN, t, u, aO, aP, ab, c, ac, ad, ae, af, ag int32
	var H, ah, aQ, ai, aR, I, v, e, aS, aT, aU, aj, ak, w, f, aV int32
	var aW, aX, al, am, x, g, aY, aZ, a0, an, ao, y, h, a1, a2, a3 int32
	var ap, aq, z, i, a4, a5, a6, ar, as, A, j, a7, a8, a9, at, au int32
	var B, k, ba, bb, bc, av, aw, C, l, bd, be, bf, ax, ay, n, bg int32
	var az, aA, o, bh, bi, aB, aC int32
	var aD int64
	J = 0
	K = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if q == K {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))) = aF + -1
	Fn2386(m, q)
	a = m.M
	d = q
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	D = d + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = D
	R = d + -4
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aG&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = J
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	S = N + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	E = d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71]))) = E
	if E != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
q:
	E = K
	goto o
m:
	L = Fn4588(m, 19608672)
	a = m.M
	if L == 0 {
		goto q
	}
	d = L
	goto n
p:
	aI = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	if s == aI {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55]))) = aK + -1
	Fn2386(m, s)
	a = m.M
	b = s
s:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	F = b + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = F
	Z = b + -4
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aL&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	aa = V + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = F
	G = b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[72]))) = G
	if G != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
r:
	T = Fn4588(m, 19611248)
	a = m.M
	if T != 0 {
		b = T
		goto s
	}
	Fn1928(m, 19614452)
	a = m.M
	G = 0
	goto t
u:
	aN = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	if u == aN {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55]))) = aP + -1
	Fn2386(m, u)
	a = m.M
	c = u
w:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	H = c + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = H
	ah = c + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aQ&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ac
	ai = ad + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = H
	I = c
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65]))) = I
	if I == 0 {
		goto a
	}
	v = 0
	e = Fn2236(m, 19653812, v, v, v)
	a = m.M
	if e == v {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	aT = *(*int32)(unsafe.Add(a, _consts[73]))
	aU = Fn2031(m, aS, aT, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if aU <= -1 {
		goto b
	}
	w = 0
	f = Fn2236(m, 19653832, w, w, w)
	a = m.M
	if f == w {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	aW = *(*int32)(unsafe.Add(a, _consts[74]))
	aX = Fn2031(m, aV, aW, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if aX < 0 {
		goto b
	}
	x = 0
	g = Fn2236(m, 19653852, x, x, x)
	a = m.M
	if g == x {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	aZ = *(*int32)(unsafe.Add(a, _consts[75]))
	a0 = Fn2031(m, aY, aZ, g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if a0 < 0 {
		goto b
	}
	y = 0
	h = Fn2236(m, 19653872, y, y, y)
	a = m.M
	if h == y {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	a3 = Fn2031(m, a1, a2, h)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	if a3 < 0 {
		goto b
	}
	z = 0
	i = Fn2236(m, 19653892, z, z, z)
	a = m.M
	if i == z {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	a5 = *(*int32)(unsafe.Add(a, _consts[77]))
	a6 = Fn2031(m, a4, a5, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	if a6 < 0 {
		goto b
	}
	A = 0
	j = Fn2236(m, 19653912, A, A, A)
	a = m.M
	if j == A {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	a8 = *(*int32)(unsafe.Add(a, _consts[78]))
	a9 = Fn2031(m, a7, a8, j)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	if a9 < 0 {
		goto b
	}
	B = 0
	k = Fn2236(m, 19653932, B, B, B)
	a = m.M
	if k == B {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	bb = *(*int32)(unsafe.Add(a, _consts[79]))
	bc = Fn2031(m, ba, bb, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	if bc < 0 {
		goto b
	}
	C = 0
	l = Fn2236(m, 19653952, C, C, C)
	a = m.M
	if l == C {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, _consts[80]))
	bf = Fn2031(m, bd, be, l)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	if bf < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[81]))) = 1
	n = Fn3310(m, 16814963)
	a = m.M
	if n != 0 {
		goto y
	}
	o = 0
z:
	if o != 0 {
		goto A
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4903(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899326
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
v:
	ab = Fn4588(m, 19611248)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	Fn1928(m, 19614452)
	a = m.M
	I = 0
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
A:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto k
	}
	Fn2323(m, o)
	a = m.M
k:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16778602
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
y:
	bg = Fn4799(m, n)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	o = bg
	goto z
}
func Fn4765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, x, ad, g, ae, af, ag, ah, ai, e, aj, q, y, ak, al int32
	var z, am, an, j, A, b, ao, ap, r, k, aq, B, ar, as, s, l int32
	var C, D, E, F, t, G, at, H, au, I, u, av, aw, d, ax, ay int32
	var J, az, K, v, L, aA, aB, aC, aD, aE, N, n, O, P, aF, o int32
	var Q, R, S, aG, T, U, h, aH, p, aI, V, W, X, i, f, aJ int32
	var Y, Z, w int32
	var aK, aL, aM, aN, aO, aa, aP, ab, aQ, aR int64
	_, _, _, _, _, _, _, _ = aj, ak, an, ap, aE, aH, aI, aJ
	ac = m.G0
	c = ac - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x != 0 {
		g = 0
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	g = ad
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	if ae == af {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	if ag != -1 {
		w = 0
		goto e
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = 1924
	q = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if q != 0 {
		goto l
	}
	y = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	if q != 0 {
		ak = Fn5057(m, 19667092, -1, 1)
		a = m.M
	}
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	if al != 0 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	z = Fn4726(m, 1819, 1820, 1821, 1822, c+24)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[84])) = z
	if z != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn1228(m, am)
	a = m.M
n:
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e
	h = 0
a:
	aH = 1924
	p = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	aI = base.B2i32(p == 1)
	if p == 1 {
		goto o
	}
	V = p
p:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(V)
	if p == 1 {
		goto g
	}
	W = 19667092
	X = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if X&1 == 0 {
		goto h
	}
	i = X
q:
	if i&2 == 0 {
		goto r
	}
	Fn5157(m, W, 1905, W)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == 0 {
		w = h
		goto e
	}
	Fn2578(m, Z)
	a = m.M
	w = h
e:
	m.G0 = c + 32
	return w
l:
	y = q
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	k = b + 12
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	if g == r {
		d = l3
		goto t
	}
	aq = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if g == aq {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&32 != 0 {
		goto v
	}
u:
	Fn4503(m, 16937485, 4552)
	a = m.M
	u = 0
w:
	if u == 0 {
		goto x
	}
	if B != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, av, 16931478)
	a = m.M
	ab = -1
z:
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b + 16
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	d = aw
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1342177280
A:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if J == az {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = J
B:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = v
C:
	if j != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[84]))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = Fn4723(m, aA, aB, b)
	a = m.M
	if -1 < aC {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn1228(m, aD)
	a = m.M
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aR
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == 0 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if o == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = S
	Fn2578(m, b)
	a = m.M
	h = S
	goto a
f:
	j = Fn4761(m, l1, l2, c+20)
	a = m.M
	if j == 0 {
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if A != 0 {
		h = A
		goto a
	}
H:
	b = Fn2575(m, 40)
	a = m.M
	if b != 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn1228(m, ao)
	a = m.M
	goto n
i:
	if e == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	h = b
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b
	goto i
v:
	s = 0
	l = Fn2003(m, g, s)
	a = m.M
	if l == s {
		I = s
		goto I
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	t = l + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	G = l + -4
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | at&3
	H = C + 3824
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	I = l
I:
	u = I
	goto w
y:
	aP = *(*int64)(unsafe.Add(a, uint32(B+3648)))
	ab = aP
	goto z
o:
	V = 0
	goto p
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto h
r:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	aJ = base.B2i32(f == i&255)
	if f == i&255 {
		goto K
	}
	Y = f
L:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(Y)
	if f == i&255 {
		goto g
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto J
K:
	Y = 0
	goto L
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, g, ab, a9, s, ba, ac, ad, bb, bc, bd, be, bf, C, bg, f int32
	var bh, bi, D, ae, bj, E, af, bk, F, ag, bl, t, ah, u, G, d int32
	var ai, H, bm, k, bn, I, bo, bp, bq, J, aj, br, p, ak, al, K int32
	var bs, v, am, an, e, ao, ap, aq, bt, bu, q, ar, as, at, au, L int32
	var bv, bw, bx, by, N, av, aw, ax, ay, o, az, bz, O, bA, i, aA int32
	var w, bB, bC, bD, l, bE, bF, aB, bG, bH, j, P, Q, bI, x, aC int32
	var bJ, bK, aD, bL, bM, aE, bN, bO, bP, bQ, r, aF, bR, aG, y, aH int32
	var aI, bS, bT, aJ, aK, c, aL, R, bU, S, bV, aM, aN, z, A, bW int32
	var bX, aO, n, aP, aQ, aR, aS, T, aT, bY, aU, bZ, U, h, b0, aV int32
	var b1, b2, aW, b3, aX, V, b4, b5, W, aY, b6, b7, aZ, a0, b8, a1 int32
	var a2, b9, ca, a3, B, a4, a5, X, cb, cc, cd, ce, Y, a6, a7, b int32
	var Z, aa int64
	_, _, _, _, _, _ = be, bD, bF, bH, bP, ce
	a8 = m.G0
	g = a8 - 32
	m.G0 = g
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	s = Fn3380(m, a9, 0)
	a = m.M
	ba = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3864)))
	if ad < ba {
		goto o
	}
	if ad != 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[87])))
	if base.B2i32(bb&256 != 0) == 0 {
		goto o
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[68]))
	be = Fn4454(m, bd, 16807907, g)
	a = m.M
	b = bc
a:
	m.G0 = g + 32
	return b
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(bf+3848)))
	if C == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if bg != -1 {
		goto C
	}
	f = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if bh != 1 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bi != D {
		b = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = Fn3444(m, D, 16801327)
	a = m.M
	if bj != 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af < 1073741824 {
		u = E
		G = af
		goto h
	}
	d = E
i:
	ai = 8
	H = *(*int32)(unsafe.Add(a, uint32(l2+ai)))
	bm = m.G0
	k = bm - 16
	m.G0 = k
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	I = *(*int32)(unsafe.Add(a, uint32(bn+3848)))
	if I != 0 {
		goto F
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4466(m, l0, bp, 16820272)
	a = m.M
	e = bo
d:
	m.G0 = k + 16
	if e != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		b = f
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		b = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = f
	goto a
j:
	cd = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ce = Fn514(m, C, cd)
	a = m.M
	Y = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		b = Y
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		b = Y
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = Y
	goto a
B:
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	cc = Fn9480(m, cb)
	a = m.M
	Fn5228(m, cc, 1, 16795274, 16779219, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = 8
	R = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	S = bU + 3852
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if bV != 0 {
		goto q
	}
	aM = 0
	aN = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	if A == aN {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = bX + -1
	Fn2386(m, A)
	a = m.M
	n = A
I:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+3836)))
	aR = aQ + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = n + -8
	*(*int32)(unsafe.Add(a, uint32(aS))) = T
	aT = n + -4
	bY = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | bY&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aM
	aU = aP + 3824
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	U = n
J:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	if U == 0 {
		goto j
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if R < b0 {
		goto K
	}
	aV = 19619644
	b1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if b2&33554432 == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aW + 1
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aX = h + 8
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b3 <= V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(b4+V<<2))) = aV
	W = 0
r:
	if 0 <= W {
		goto q
	}
	goto j
C:
	o = 0
	az = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if az == o {
		b = o
		goto a
	}
	bz = Fn4859(m, az, l2, g+8)
	a = m.M
	if -1 < bz {
		goto O
	}
	O = g + 8
	bA = m.G0
	i = bA - 48
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(g+20)))
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = Z
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = Z
	switch bB {
	case 0:
		goto P
	case 1:
		l = 16854268
		goto b
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	bD = Fn4454(m, bC, 16855399, i)
	a = m.M
k:
	m.G0 = i + 48
	b = o
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	d = u
	goto i
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if t == 0 {
		b = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		d = t
		goto i
	}
	u = t
	G = ah
	goto h
E:
	bk = Fn3444(m, D, 16811200)
	a = m.M
	if bk != 0 {
		b = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if ag < 1073741824 {
		u = F
		G = ag
		goto h
	}
	d = F
	goto i
G:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq == 19619052 {
		goto s
	}
	bt = Fn2866(m, aq, 19619052)
	a = m.M
	if bt != 0 {
		goto s
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	q = 0
V:
	if q != 0 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		b = f
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		b = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = f
	goto a
F:
	bq = Fn510(m, I, H, k+12)
	a = m.M
	if bq < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if J == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aj == 19619052 {
		e = J
		goto d
	}
	br = Fn2866(m, aj, 19619052)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if br != 0 {
		e = p
		goto d
	}
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	K = Fn2262(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	if K == 0 {
		goto e
	}
	bs = Fn512(m, I, H, K)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bs == 0 {
		e = v
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	e = 0
	goto d
W:
	if q == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if d == 0 {
		goto X
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if bv&536870912 != 0 {
		goto Y
	}
X:
	if L == 19614240 {
		goto Z
	}
	bw = Fn2866(m, L, 19614240)
	a = m.M
	if bw == 0 {
		goto u
	}
Z:
	bx = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bx, 16789825)
	a = m.M
	N = -1
v:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
w:
	if -1 < N {
		c = e
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		b = f
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		b = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = f
	goto a
s:
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = bu
	goto V
Y:
	by = Fn1983(m, q, d, 1, 0)
	a = m.M
	N = by
	goto v
u:
	Fn4503(m, 16937485, 4369)
	a = m.M
	N = -1
	goto v
O:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = g + 8
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(P))) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto c
	}
	bI = m.G0
	x = bI - 16
	m.G0 = x
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aC == 19619052 {
		goto x
	}
	bJ = Fn2866(m, aC, 19619052)
	a = m.M
	if bJ != 0 {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bK, 16899825)
	a = m.M
	r = -1
g:
	m.G0 = x + 16
	if -1 < r {
		goto c
	}
	aF = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = bR + 88
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if y == aF {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto c
	}
	Fn2323(m, y)
	a = m.M
c:
	bS = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bT = Fn512(m, C, bS, j)
	a = m.M
	if bT != -1 {
		c = j
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		b = o
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		b = o
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = o
	goto a
aa:
	Fn4456(m, w)
	a = m.M
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	bH = Fn4454(m, bG, aB, i+16)
	a = m.M
	goto k
P:
	if w != 0 {
		goto aa
	}
	aB = 0
	goto y
b:
	if w == 0 {
		aB = l
		goto y
	}
	Fn4456(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	bF = Fn4491(m, bE, l, i+32)
	a = m.M
	goto k
Q:
	l = 16854387
	goto b
U:
	l = 16899477
	goto b
T:
	l = 16899421
	goto b
S:
	l = 16882847
	goto b
R:
	l = 16798720
	goto b
x:
	if Q != 0 {
		goto ab
	}
	aD = -1
	bL = Fn4469(m)
	a = m.M
	if bL != 0 {
		r = aD
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bM, 16965334)
	a = m.M
	r = aD
	goto g
ab:
	aE = Fn2277(m, j)
	a = m.M
	if aE == 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[22]))
		bO = Fn2281(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = bO
		bP = Fn4454(m, bN, 16940840, x)
		a = m.M
		r = -1
		goto g
	}
	bQ = Fn2031(m, aE, 16943106, Q)
	a = m.M
	r = bQ
	goto g
ac:
	U = aN
	goto J
H:
	aO = Fn4588(m, 19608672)
	a = m.M
	if aO == 0 {
		goto ac
	}
	n = aO
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&2 != 0 {
		goto ae
	}
	if c == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	Fn4503(m, 16937432, 480)
	a = m.M
	X = -1
z:
	if X <= -1 {
		goto j
	}
	b = c
	goto a
L:
	Fn4503(m, 16937432, 569)
	a = m.M
	W = -1
	goto r
N:
	b5 = Fn1700(m, h, aV)
	a = m.M
	W = b5
	goto r
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(R) < uint32(b8) {
		goto af
	}
	if c == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, b9, 16906114)
	a = m.M
	X = -1
	goto z
af:
	ca = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a3 = ca + R<<2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	if B == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto n
	}
	Fn2323(m, B)
	a = m.M
n:
	X = 0
	goto z
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if au != 0 {
		goto e
	}
	av = 0
	aw = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aw)
	E = 16
	q = b + E
	ax = 19665168
	ay = m.G0
	h = ay - E
	m.G0 = h
	az = *(*int32)(unsafe.Add(a, _consts[91]))
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	aB = *(*int32)(unsafe.Add(a, _consts[93]))
	aC = *(*int32)(unsafe.Add(a, _consts[94]))
	aD = *(*int32)(unsafe.Add(a, _consts[95]))
	if aD == av {
		goto j
	}
	base.MemoryCopy(m, ax, int32(17278496), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[96])) = 8750607829840520312
j:
	Fn5450(m, h, 19674472)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[97]))
	if aJ != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16784494
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16841413
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[92])) = aA
	*(*int32)(unsafe.Add(a, _consts[93])) = aB
	*(*int32)(unsafe.Add(a, _consts[94])) = aC
	Fn5185(m, 19670984)
	a = m.M
	aF = Fn5698(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = az
	*(*int32)(unsafe.Add(a, _consts[98])) = aF
	*(*int32)(unsafe.Add(a, _consts[95])) = 1
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = ap
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ap
	goto l
m:
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = aK
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5272(m, b+16, c, b+12)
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
	Fn4007(m, c)
	a = m.M
q:
	Fn4653(m, c)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	aj = 8
	bL = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	*(*int32)(unsafe.Add(a, _consts[9])) = bL
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	ak = c + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al&aj != 0 {
		ao = al
		goto r
	}
	bM = 0
	am = *(*int32)(unsafe.Add(a, _consts[100]))
	if am == bM {
		goto s
	}
	an = am + 16
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bN & -9
s:
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	bO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = bO | 8
r:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ao | 16
	bP = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if bP == 0 {
		goto f
	}
	Fn4342(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101]))) = 956
	if c == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if aP == 0 {
		goto u
	}
	Fn4341(m, c)
	a = m.M
u:
	I = c + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ & -17
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = r
	*(*int32)(unsafe.Add(a, _consts[9])) = r
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	aR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4654(m, aR, c, r)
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
	Fn4878(m, z)
	a = m.M
	i = 17256052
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
	Fn5279(m, ai)
	a = m.M
	v = l
	w = n
	x = o
	y = p
	goto b
t:
	aT = *(*int32)(unsafe.Add(a, _consts[82]))
	J = aT
	goto v
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2578(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	goto c
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a1 = Fn4871(m, j, s, 0)
	a = m.M
	if -1 < a1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16779548
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto g
z:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = 0
	Fn5221(m, g, z, O)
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
	Q = Fn2583(m, N)
	a = m.M
	if Q != 0 {
		V = Q
		goto h
	}
	R = 0
	S = 16929571
	T = 16878784
	U = 1
	goto D
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = a9 | 32
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bb == 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = bc | 32768
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bd == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = be | 65536
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if bf == 0 {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = bg | 1024
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if bh == 0 {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = bi | 2048
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if bj == 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = bk | 256
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	if uint32(bl) <= 2 {
		goto L
	}
	l = 0
	n = 16888317
	o = 16814458
	p = 1
	goto d
E:
	ba = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ba != 0 {
		goto F
	}
	l = 0
	n = 16820385
	o = 16814458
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
	d = Fn5298(m, bp, Z)
	a = m.M
	if d == 0 {
		l = 0
		n = 16929571
		o = 16841413
		p = Z
		goto d
	}
	bq = Fn5698(m)
	a = m.M
	t = d + 16
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br | 2
	*(*int32)(unsafe.Add(a, uint32(d+108))) = bq
	bs = *(*int32)(unsafe.Add(a, _consts[100]))
	if bs != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bt | 8
M:
	bu = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4646(m, bv)
	a = m.M
	Fn5344(m, d)
	a = m.M
	Fn4645(m, d, base.B2i32(bu == 2))
	a = m.M
	Fn5242(m, b+16, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 0 {
		ac = aa
		goto i
	}
	Fn5225(m, b+16, d)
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
	Fn5234(m, d, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+3724))) = d
	bD = *(*int32)(unsafe.Add(a, uint32(d+108)))
	*(*int32)(unsafe.Add(a, uint32(k+3728))) = bD
	A = Fn5315(m, d)
	a = m.M
	if A == ad {
		goto P
	}
	B = A
Q:
	Fn5324(m, B)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ae != 0 {
		B = ae
		goto Q
	}
P:
	bE = *(*int32)(unsafe.Add(a, uint32(k+3720)))
	Fn5326(m, bE)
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
	Fn5083(m, C)
	a = m.M
T:
	Fn5316(m, A, 0)
	a = m.M
	D = d + 8
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn4822(m, bG)
	a = m.M
	Fn5236(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn4819(m, bH)
	a = m.M
	Fn5237(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn5343(m, ag)
	a = m.M
	Fn5279(m, ag)
	a = m.M
	v = bw
	w = bx
	x = by
	y = ac
	goto b
O:
	Fn5245(m, 16841975, 16897828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn5245(m, 16841975, 16788489)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	af = 0
	goto S
p:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, a9, b, q, ba, bb, bc, bd, aa, be, bf, ab, bg, bh, bi, bj int32
	var bk, ac, bl, bm, P, ad, bn, bo, Q, bp, ae, R, bq, br, bs, bt int32
	var g, bu, bv, bw, af, H, ag, bx, B, ah, ai, by, bz, S, bA, aj int32
	var bB, ak, T, bC, U, C, bD, al, am, D, E, bE, an, ao, k, bF int32
	var bG, bH, e, bI, bJ, bK, h, bL, I, J, bM, bN, ap, i, aq, ar int32
	var as, at, au, V, av, bO, aw, bP, c, F, bQ, bR, ax, ay, f, bS int32
	var az, bT, bU, K, W, aA, aB, aC, bV, bW, aD, bX, aE, bY, bZ, b0 int32
	var b1, b2, L, b3, b4, aF, aG, b5, aH, N, aI, aJ, aK, aL, b6, b7 int32
	var aM, b8, j, aN, l, b9, ca, cb, aO, aP, aQ, G, aR, aS, cc, cd int32
	var ce, X, aT, aU, aV, aW, Y, r, s, t, u, cf, cg, ch, Z, v int32
	var w, x, y, z, aX, aY, A, n, o, p, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, d int32
	_, _, _ = bH, bK, b1
	O = 0
	a9 = m.G0
	b = a9 - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn5362(m)
	a = m.M
	if ba == O {
		P = O
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bc = Fn5336(m)
	a = m.M
	if bb != bc {
		P = O
		goto f
	}
	bd = Fn5362(m)
	a = m.M
	if bd == 0 {
		goto b
	}
	aa = q + 8
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = Fn5336(m)
	a = m.M
	if be != bf {
		goto b
	}
	ab = q + 12
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg & -3
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = Fn5362(m)
	a = m.M
	if bi == 0 {
		goto b
	}
	bj = Fn5336(m)
	a = m.M
	if bh != bj {
		goto b
	}
	bk = Fn7546(m, q)
	a = m.M
	if -1 < bk {
		goto b
	}
	ac = q + 12
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl | 2
	ad = -1
y:
	if -1 < ad {
		goto z
	}
	bn = Fn5392(m, b)
	a = m.M
	if bn == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	d = bo
a:
	m.G0 = b + 16
	return d
d:
	if n == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto h
	}
	Fn2323(m, n)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto i
	}
	Fn2323(m, o)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		d = A
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		d = A
		goto a
	}
	Fn2323(m, D)
	a = m.M
	d = A
	goto a
e:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		A = v
		n = w
		o = x
		p = z
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		A = v
		n = w
		o = x
		p = z
		goto d
	}
	Fn2323(m, y)
	a = m.M
	A = v
	n = w
	o = x
	p = z
	goto d
c:
	cf = Fn5392(m, b)
	a = m.M
	if cf == 0 {
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = cg
B:
	if t == 0 {
		A = Z
		n = r
		o = s
		p = u
		goto d
	}
	v = Z
	w = r
	x = s
	y = t
	z = u
	goto e
p:
	Y = 0
	r = aW
	s = Y
	t = Y
	u = Y
	goto c
q:
	r = h
	s = e
	t = aV
	u = 0
	goto c
C:
	X = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		d = X
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		d = X
		goto a
	}
	Fn2323(m, G)
	a = m.M
	d = X
	goto a
g:
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, ce, 1)
	a = m.M
	d = 1
	goto a
z:
	Q = 0
	bp = m.G0
	ae = 16
	R = bp - ae
	m.G0 = R
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	br = Fn5582(m, bq, 16864043, Q, Q)
	a = m.M
	m.G0 = R + ae
	if -1 < br {
		goto D
	}
	bs = Fn5392(m, b)
	a = m.M
	if bs == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	d = bt
	goto a
f:
	ad = P
	goto y
b:
	bm = Fn4663(m, q)
	a = m.M
	P = bm
	goto f
D:
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if -1 < bu {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+56))
	H = bv
r:
	if -1 < H {
		ag = H
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 8
	ag = -1
F:
	bx = m.G0
	B = bx - 32
	m.G0 = B
	ah = Fn9199(m, ag, B+8)
	a = m.M
	if ah != 0 {
		S = ah
		goto l
	}
	ai = 59
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if by != 2 {
		S = ai
		goto l
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if bz&36 != 0 {
		S = ai
		goto l
	}
	aj = 1
G:
	m.G0 = B + 32
	if aj == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = 0
	if bB == ak {
		U = ak
		goto s
	}
	T = Fn9306(m, 16965057)
	a = m.M
	if T == 0 {
		goto H
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bC != 0 {
		U = T
		goto s
	}
H:
	U = 0
s:
	if U != 0 {
		goto m
	}
	C = Fn3310(m, 16868189)
	a = m.M
	if C != 0 {
		goto I
	}
	D = 0
J:
	if D == 0 {
		goto K
	}
	E = Fn3310(m, 16864174)
	a = m.M
	if E != 0 {
		goto L
	}
	k = 0
M:
	if k != 0 {
		goto N
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[46]))
	bH = Fn9501(m, 17034319, 30, 1, bG)
	a = m.M
	aW = bF
	goto p
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509440
	aK = 16978997
	aL = Fn9540(m, aK)
	a = m.M
	if -1 < aL {
		goto O
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b7, 16876201)
	a = m.M
	j = b6
P:
	if j == 0 {
		goto Q
	}
	if j != 0 {
		l = j
		goto t
	}
	aN = Fn3310(m, 16976304)
	a = m.M
	if aN != 0 {
		l = aN
		goto t
	}
	G = 0
R:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto u
	}
	Fn2323(m, j)
	a = m.M
u:
	if G != 0 {
		goto C
	}
Q:
	cc = Fn5392(m, b+12)
	a = m.M
	if cc == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = cd
	goto a
E:
	bw = Fn9469(m, g)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if bw == 0 {
		H = af
		goto r
	}
	Fn9470(m, g)
	a = m.M
	H = af
	goto r
l:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = S
	aj = bA
	goto G
K:
	aC = 0
	bV = *(*int32)(unsafe.Add(a, _consts[104]))
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if aD == aC {
		aE = aC
		goto S
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bX
S:
	bY = Fn4470(m, aE, bV)
	a = m.M
	if bY != 0 {
		goto T
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[46]))
	b1 = Fn9501(m, 17034319, 30, 1, b0)
	a = m.M
	b2 = m.G0
	L = b2 - 16
	m.G0 = L
	b3 = Fn5392(m, L+12)
	a = m.M
	if b3 == bZ {
		goto U
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aF = b4
V:
	m.G0 = L + 16
	d = aF
	goto a
I:
	bD = Fn4799(m, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	if am != 0 {
		goto v
	}
	Fn2323(m, C)
	a = m.M
v:
	D = bD
	goto J
N:
	e = Fn2348(m, k, 16901644)
	a = m.M
	if e != 0 {
		goto W
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[46]))
	bK = Fn9501(m, 17034776, 50, 1, bJ)
	a = m.M
	aW = bI
	goto p
L:
	bE = Fn4799(m, E)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto w
	}
	Fn2323(m, E)
	a = m.M
w:
	k = bE
	goto M
W:
	h = 19731580
	bL = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	if J == bL {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55]))) = bN + -1
	Fn2386(m, J)
	a = m.M
	i = J
Y:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	V = i + -8
	*(*int32)(unsafe.Add(a, uint32(au))) = V
	av = i + -4
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | bO&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aq
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aq
	aw = ar + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = V
	c = i
Z:
	if c == 0 {
		aV = 0
		goto q
	}
	F = Fn3310(m, 16942191)
	a = m.M
	if F != 0 {
		goto aa
	}
	f = 0
ab:
	if f == 0 {
		aV = c
		goto q
	}
	bS = Fn2031(m, c, 16899120, f)
	a = m.M
	if bS != 0 {
		r = h
		s = e
		t = c
		u = f
		goto c
	}
	if l1 != 0 {
		goto ac
	}
	az = 19571624
ad:
	bT = Fn2031(m, c, 16848949, az)
	a = m.M
	if bT != 0 {
		r = h
		s = e
		t = c
		u = f
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn900(m, bU, e, h, c)
	a = m.M
	if K == 0 {
		r = h
		s = e
		t = c
		u = f
		goto c
	}
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		v = W
		w = h
		x = e
		y = c
		z = f
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	if aB != 0 {
		v = W
		w = h
		x = e
		y = c
		z = f
		goto e
	}
	Fn2323(m, K)
	a = m.M
	v = W
	w = h
	x = e
	y = c
	z = f
	goto e
X:
	ap = Fn4588(m, 19611248)
	a = m.M
	if ap != 0 {
		i = ap
		goto Y
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto Z
aa:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = Fn4747(m, bQ, F)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	if ay != 0 {
		goto x
	}
	Fn2323(m, F)
	a = m.M
x:
	f = bR
	goto ab
ac:
	az = 19571608
	goto ad
T:
	aG = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = b5 + 88
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	if N == aG {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	if aJ != 0 {
		goto n
	}
	Fn2323(m, N)
	a = m.M
n:
	goto m
U:
	Fn5384(m)
	a = m.M
	aF = 1
	goto V
O:
	aM = 0
	b8 = Fn3308(m, aK, aL, 1, aM, aM)
	a = m.M
	j = b8
	goto P
t:
	b9 = Fn5254(m, g, l)
	a = m.M
	if b9 == 0 {
		goto ae
	}
	ca = Fn5375(m, g, l, b)
	a = m.M
	aO = ca
af:
	if j != 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	G = aO
	goto R
ae:
	cb = Fn5376(m, g, l, 0, b)
	a = m.M
	aO = cb
	goto af
A:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5378(m, ch, 1)
	a = m.M
	Z = 1
	goto B
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ar = Fn4625(m, l2, l3, p, l4, 19853924, p, 1, p, p, e)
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
	aG = 16893528
J:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	bL = Fn4454(m, bK, aG, E)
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
	g = Fn509(m, bw)
	a = m.M
	if g == 0 {
		goto M
	}
	if g != 0 {
		goto N
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, g)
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
		bz = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bz, 16928100)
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
	Fn4467(m, bD, 16800745)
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
	if aH == 19619052 {
		goto q
	}
	bM = Fn2866(m, aH, 19619052)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = Fn4492(m)
	a = m.M
	t = 0
S:
	if 0 < h {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bP, 16851274)
	a = m.M
	l = 0
	goto a
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aF != 0 {
		F = aF
		goto K
	}
	aG = 16899772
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
		bQ = Fn5057(m, b, -1, 1)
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
	Fn5157(m, b, 1905, b)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, _consts[105]))
	l = bU
	goto a
U:
	aI = Z
	goto V
W:
	aM = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bW = Fn524(m, bV, e+4, aM)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn5157(m, b, 1905, b)
	a = m.M
aj:
	l = bs
	goto a
ab:
	H = l0 + 8
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn774(m, h, 0)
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
	Fn5281(m, ad)
	a = m.M
	I = Fn8722(m, H, 4)
	a = m.M
	if ad != 0 {
		goto am
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aN = aa
	goto ad
w:
	Fn519(m, e+4)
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
	Fn2323(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	cG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	if cG != 0 {
		goto ap
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11]))) = f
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
	k = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[106])))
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
	b7 = Fn673(m, N, v)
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
	Fn4467(m, ca, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	f = c
	goto b
am:
	Fn5299(m, ad)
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
	cj = Fn4493(m)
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
	Fn5281(m, aj)
	a = m.M
	O = Fn8722(m, H, 4)
	a = m.M
	if aj != 0 {
		goto aM
	}
	Fn5245(m, 16932635, 17018182)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, b4, 16883831)
	a = m.M
	o = -1
	goto d
ax:
	b3 = Fn4493(m)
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
	ag = Fn670(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	if ag != 0 {
		goto aO
	}
	o = -1
	goto d
aE:
	b8 = Fn816(m, L, v)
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
	ah = Fn770(m, 0, v)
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
	Fn5299(m, aj)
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
	bn = 16939325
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
		S = 16868017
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
	cC = Fn4454(m, cB, 16834682, j)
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
	bg = Fn770(m, bf, cq+cr-bf)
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
	ak = Fn777(m, w+x)
	a = m.M
	if ak == 0 {
		y = a5
		goto e
	}
	a6 = Fn788(m, ak)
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
	a7 = Fn823(m, ak)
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
	Fn2323(m, al)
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
	Fn2323(m, am)
	a = m.M
	y = an
	goto e
C:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bo = Fn776(m, c, r-cF)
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
	z = Fn8724(m, H)
	a = m.M
	if z == 0 {
		goto C
	}
	bk = 32
	ct = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	bl = 16862867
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
		R = 16868017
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
	cw = Fn4454(m, cv, 16834682, i)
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
	cy = Fn4454(m, cx, 16830555, i+16)
	a = m.M
	goto a4
a0:
	ao = 16875404
	goto a1
a3:
	R = 16890529
	goto h
a2:
	R = 16939073
	goto h
g:
	cD = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	cE = Fn4454(m, cD, 16830555, j+16)
	a = m.M
	goto aW
aS:
	ap = 16875404
	goto aT
aV:
	S = 16890529
	goto g
aU:
	S = 16939073
	goto g
x:
	goto aq
ap:
	Fn2582(m, f)
	a = m.M
	goto x
an:
	br = 0
	goto ao
u:
	Fn5245(m, 16871547, 16930547)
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
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = Fn4625(m, l1, l2, l, l3, 19856300, 1, 3, l, l, e+20)
	a = m.M
	if ah == l {
		p = l
		goto a
	}
	r = ah
	P = O
v:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	d = Fn509(m, bm)
	a = m.M
	if d == 0 {
		goto w
	}
	if d != 0 {
		goto x
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, d)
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
	b = Fn2575(m, 36)
	a = m.M
	if b != 0 {
		goto C
	}
	af = -12
D:
	b7 = Fn5977(m, base.I32_wrap_i64(af), l0, af)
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
		bp = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bp, 16928100)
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
	Fn4467(m, bt, 16800745)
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
	bx = Fn1789(m, ax, v+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if by == 0 {
		w = bx
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bz, 16788227)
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
	bE = Fn1789(m, bC, x+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bF == 0 {
		T = bE
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bG, 16788227)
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
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = Fn4454(m, bK, 16933639, e+16)
	a = m.M
	p = bJ
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = Fn4454(m, bN, 16933710, e)
	a = m.M
	p = bM
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW
	b8 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	cz = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = cz + 1
	Z = *(*int32)(unsafe.Add(a, _consts[109]))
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
	Fn5083(m, Z)
	a = m.M
S:
	if 1029 < uint64(c+5) {
		goto T
	}
	j = base.I32_wrap_i64(c)<<4 + 19674560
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
	ci = *(*int32)(unsafe.Add(a, _consts[109]))
	cj = Fn5715(m, ci, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[107]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[110]))
	if bP != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if bQ != 0 {
		goto X
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(bR)
X:
	X = 19666336
	bS = Fn9331(m, X)
	a = m.M
	bT = Fn9332(m, X, 19551284)
	a = m.M
	if bT != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = X
p:
	y = Fn2575(m, 1)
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
	Fn2578(m, b)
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
	bV = *(*int32)(unsafe.Add(a, _consts[109]))
	bW = Fn5057(m, bV, -1, 0)
	a = m.M
	c = *(*int64)(unsafe.Add(a, _consts[113]))
	if 0 <= c {
		goto ab
	}
	bf = -1
ac:
	bX = 0
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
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
	Fn5083(m, Y)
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
	b2 = Fn4383(m, aN, 1)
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
	Fn2323(m, B)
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
	Fn2323(m, C)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
ai:
	Fn2578(m, A)
	a = m.M
	if aK != 0 {
		A = aK
		goto ah
	}
ag:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn2578(m, b6)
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
	*(*int64)(unsafe.Add(a, _consts[113])) = c + 1
	f = Fn2575(m, 24)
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
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	if F == ca {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))) = cc + -1
	Fn2386(m, F)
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
	H = Fn1781(m, ab)
	a = m.M
	if H != 0 {
		goto ao
	}
	j = 0
	goto c
ak:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		cd = Fn4493(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aY + 1
ap:
	Fn2386(m, n)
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
	Fn2323(m, L)
	a = m.M
g:
	goto b
r:
	cv = Fn5977(m, a7, l0, c)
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
	Fn2323(m, K)
	a = m.M
h:
	goto q
s:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = ae
	cC = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = cC + -1
	a5 = I + 20
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ae
	Fn2578(m, I)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn5714(m, cm)
	a = m.M
	J = o + 4
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = 1
	co = Fn5715(m, cn, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ae
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn5714(m, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if cq < a6 {
		goto ar
	}
as:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	cs = Fn5715(m, cr, 1)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn5714(m, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < cu {
		goto as
	}
ar:
	Fn5994(m, o)
	a = m.M
	a7 = 0
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2
	I = g
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[107])) = a4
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
	cl = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn5714(m, cl)
	a = m.M
	a7 = -14
	goto r
U:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = k
	a4 = ck
	goto t
}
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn910(m, aL, aJ, 16866201, c)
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
	x = Fn888(m, aN)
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
	Fn2323(m, l)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = aM
	goto f
i:
	Fn2323(m, aE)
	a = m.M
	b = aF
	goto a
g:
	I = l1 + 36
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		goto o
	}
	Fn519(m, I)
	a = m.M
o:
	bc = Fn524(m, aB, I, 8)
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
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	if o == aP {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = aR + -1
	Fn2386(m, o)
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
	j = Fn903(m, aT, g)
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
	Fn2323(m, g)
	a = m.M
j:
	if j != 0 {
		goto u
	}
	W = 0
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if X == W {
		Y = W
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aW
v:
	aX = Fn4470(m, Y, aU)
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
	Fn2323(m, q)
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
	Fn2323(m, r)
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
	e = d<<4 + 19674560
c:
	if e == 0 {
		b = ai
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	aq = Fn903(m, a7, e)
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
	Fn2323(m, e)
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
	aw = Fn816(m, D, av)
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
	Fn2323(m, F)
	a = m.M
e:
	if aw < 0 {
		b = at
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = Fn6313(m, l0, l1, a8+f+16, E)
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
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aS = Fn4493(m)
		a = m.M
		g = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	S = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = S + 1
D:
	Fn2386(m, i)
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
	Fn519(m, y)
	a = m.M
E:
	a0 = Fn524(m, j, y, 8)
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
	Fn2323(m, j)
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
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	if t == a2 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))) = a4 + -1
	Fn2386(m, t)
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
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto L
	}
	a6 = Fn4493(m)
	a = m.M
	e = 0
	goto c
J:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		a5 = Fn4493(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	ak = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ak + 1
M:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	u = k
	goto K
L:
	an = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ao + 1
N:
	Fn2386(m, h)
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
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, ag, C, p, k, q, l, D, i, ah, E, F, G, r, H int32
	var s, I, J, t, u, v, K, ai, w, e, L, N, aj, ak, x, al int32
	var am, y, an, n, o, ao, ap, O, aq, P, ar, Q, as, at, f, z int32
	var au, av, aw, R, ax, S, A, ay, g, T, b, az, aA, U, aB, V int32
	var d, W, aC, X, Y, B, Z, aD, aE, aF, aa, ab, aG, ac, aH, ad int32
	var aI, aJ, ae, j int32
	var c int64
	_, _, _ = am, at, aA
	af = m.G0
	h = af - 32
	m.G0 = h
	if l2 != 0 {
		goto j
	}
	C = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	k = -1
	q = l1 + 16
	if q == 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	if uint32(p+-1) < 4 {
		i = q
		goto l
	}
e:
	l = 0
	D = Fn4625(m, q, p, l2, l, 19863276, 1, 4, l, l, h+16)
	a = m.M
	if D == l {
		j = k
		goto b
	}
	i = D
l:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	E = 1
	F = C + p
	G = F + -1
	if G != 0 {
		goto m
	}
	u = 19619644
	v = E
f:
	w = u
	e = 19619644
	L = v
n:
	N = l0 + 76
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, ak, 16927390)
	a = m.M
	j = k
b:
	m.G0 = h + 32
	return j
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	C = ag
	goto k
g:
	ai = *(*int32)(unsafe.Add(a, uint32(i+12)))
	w = s
	e = ai
	L = K
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if r != 0 {
		goto p
	}
	s = 19619644
	I = G
q:
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if J != 0 {
		goto r
	}
	K = 1
	goto g
p:
	H = F + -2
	if H == 0 {
		u = r
		v = E
		goto f
	}
	s = r
	I = H
	goto q
r:
	t = Fn2345(m, J)
	a = m.M
	if t < 0 {
		j = k
		goto b
	}
	if 2 <= uint32(I) {
		K = t
		goto g
	}
	u = s
	v = t
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	x = l0 + 28
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	am = Fn6333(m, l0)
	a = m.M
s:
	y = 5
	if w == 19619644 {
		f = y
		goto d
	}
	an = m.G0
	n = an - 16
	m.G0 = n
	o = Fn1789(m, w, n+12)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ao == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ap, 16876685)
	a = m.M
t:
	m.G0 = n + 16
	if -1 < o {
		goto u
	}
	if o != -1 {
		f = y
		goto d
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if P == O {
		Q = O
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ar
v:
	if Q != 0 {
		goto a
	}
	f = y
d:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = base.B2i32(f != z)
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = base.B2i32(L != z) & base.B2i32(uint32(f) < 3)
	au = Fn2340(m, ah, 19724252, x)
	a = m.M
	if au < z {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aw, 16889438)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = 0
	j = k
	goto b
c:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = ae
	j = ae
	goto b
u:
	if uint32(o) < 6 {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = Fn4454(m, as, 16935388, h)
	a = m.M
	goto a
w:
	R = 0
	if e == 19619644 {
		A = R
		goto h
	}
	if e == 0 {
		A = R
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ax < 5 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
y:
	A = e
h:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = A
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay != 0 {
		goto i
	}
	g = Fn2579(m, 16)
	a = m.M
	if g == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 7
	T = 8
	*(*int32)(unsafe.Add(a, uint32(g+T))) = T
	b = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b
	if b != 0 {
		goto A
	}
	Fn2582(m, g)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = Fn1228(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	goto a
B:
	aJ = Fn2340(m, l0, 19710384, Z)
	a = m.M
	if 0 <= aJ {
		goto c
	}
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aI, 16981462)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = 0
	U = l0 + 32
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if aB != 0 {
		goto C
	}
	V = 4096
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = V
	d = Fn2589(m, 4113)
	a = m.M
	if d == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = W + 1
E:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = uint8(aC)
	Y = d
F:
	B = Y
G:
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	if B == 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	Z = l0 + 20
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aD != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+72)))
	if aF != 2397 {
		goto B
	}
	aa = Fn2343(m, l0, 19710384, 0, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aa
	if aa != 0 {
		goto c
	}
	ab = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if ac == ab {
		ad = ab
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aH
H:
	if ad != 0 {
		goto a
	}
	goto c
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto i
D:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		Y = X
		goto F
	}
	B = 0
	goto G
}
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn4625(m, l2, l3, w, l4, 19863604, O, O, w, w, b+72)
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
	a4 = Fn5582(m, a3, 16806874, 16963338, Q)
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
	f = Fn4799(m, s)
	a = m.M
	if f == 0 {
		c = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if bO < 4 {
		goto t
	}
	aH = 19725508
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
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	bU = Fn4454(m, bT, 16951421, t)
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
	g = Fn2800(m, d, j)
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
	if G == 19614240 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if a9&536870912 != 0 {
		goto h
	}
	ba = Fn2866(m, G, 19614240)
	a = m.M
	if ba != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2624)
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
	Fn2323(m, g)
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
	bm = *(*int32)(unsafe.Add(a, _consts[86]))
	bn = Fn4454(m, bm, 16824976, b+32)
	a = m.M
	c = bl
	goto a
h:
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 19646544 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if V != -1 {
		ae = V
		goto n
	}
B:
	W = Fn2347(m, g)
	a = m.M
	if W != -1 {
		ae = W
		goto n
	}
	y = 0
	q = Fn4477(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	if bc == X {
		goto C
	}
	Fn4456(m, q)
	a = m.M
	e = y
	goto c
n:
	bg = Fn1934(m, F, g, ae, n+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = bh
	goto c
C:
	Y = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if Y != 19614240 {
		goto D
	}
	aa = 17017318
	ab = X
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	bf = Fn4454(m, ab, aa, n)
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
	Fn2323(m, q)
	a = m.M
	e = y
	goto c
D:
	bd = Fn2866(m, Y, 19614240)
	a = m.M
	if bd != 0 {
		goto F
	}
	Z = 17017359
G:
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = Z
	ab = be
	goto E
F:
	Z = 17017318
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
	if I == 19614240 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if by&536870912 != 0 {
		goto i
	}
	bz = Fn2866(m, I, 19614240)
	a = m.M
	if bz != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2624)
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
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	bL = Fn4454(m, bK, 16824727, b+16)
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
	bt = *(*int32)(unsafe.Add(a, _consts[86]))
	bu = Fn4454(m, bt, 17007580, b+48)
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
	if bA != 19646544 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at != -1 {
		aC = at
		goto o
	}
L:
	au = Fn2347(m, d)
	a = m.M
	if au != -1 {
		aC = au
		goto o
	}
	z = 0
	r = Fn4477(m)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	av = *(*int32)(unsafe.Add(a, _consts[13]))
	if bB == av {
		goto M
	}
	Fn4456(m, r)
	a = m.M
	l = z
	goto d
o:
	bF = Fn1934(m, H, d, aC, o+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	l = bG
	goto d
M:
	aw = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if aw != 19614240 {
		goto N
	}
	ay = 17017318
	az = av
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	bE = Fn4454(m, az, ay, o)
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
	Fn2323(m, r)
	a = m.M
	l = z
	goto d
N:
	bC = Fn2866(m, aw, 19614240)
	a = m.M
	if bC != 0 {
		goto P
	}
	ax = 17017359
Q:
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = ax
	az = bD
	goto O
P:
	ax = 17017318
	goto Q
l:
	Fn2323(m, f)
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
	b9 = Fn2349(m, f, h)
	a = m.M
	v = b9
	goto f
u:
	bV = *(*int32)(unsafe.Add(a, _consts[116]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = aH
		bX = 0
		bY = *(*int32)(unsafe.Add(a, _consts[13]))
		bZ = Fn4454(m, bY, 16951421, t+16)
		a = m.M
		i = bX
		goto k
	}
	b0 = Fn3465(m, h, aH, -1)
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
	K = Fn2349(m, x, b2)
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
	Fn2323(m, x)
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
	Fn2323(m, i)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[56]))
	b7 = Fn4454(m, b6, 16961433, b)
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
	Fn1187(m, p, B)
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
	Fn2323(m, C)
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
	Fn2323(m, p)
	a = m.M
	goto b
}
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aX, 16924901)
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
	Fn2323(m, z)
	a = m.M
d:
	aU = aR + -1
	if 0 < aU {
		U = U + -4
		aR = aU
		goto y
	}
x:
	Fn2582(m, R)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	aV = S
	goto v
u:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 19861988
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
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	a6 = Fn4454(m, a5, 16899538, n)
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
	e = Fn2579(m, G)
	a = m.M
	if e != 0 {
		goto D
	}
C:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn1228(m, a9)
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
	j = Fn2579(m, I)
	a = m.M
	if j != 0 {
		goto G
	}
F:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn1228(m, bf)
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
	bF = *(*int32)(unsafe.Add(a, _consts[13]))
	bG = Fn4454(m, bF, 16823891, b)
	a = m.M
	goto a
G:
	if I == 0 {
		goto n
	}
	base.MemoryFill(m, j, int32(0), I)
n:
	bh = Fn1938(m, l1, b+12, b+8, b+4, 0)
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
	au = 16809069
	av = 19583208
L:
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn4467(m, bt, au)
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
	Fn2323(m, w)
	a = m.M
e:
	aQ = aN + -1
	if aQ != 0 {
		P = P + -4
		aN = aQ
		goto M
	}
	Fn2582(m, j)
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
	Fn2323(m, v)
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
	Fn4503(m, 16937622, 714)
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
	au = 16987011
	av = 19583232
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
		bm = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bm, 16928100)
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
	Fn4467(m, bq, 16800745)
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
	ax = Fn1927(m)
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
	u = Fn2581(m, bA, aB)
	a = m.M
	if u != 0 {
		goto ab
	}
aa:
	bB = Fn4493(m)
	a = m.M
	h = -1
	goto b
r:
	k = Fn1787(m, c)
	a = m.M
	if k == 0 {
		h = -1
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bz = Fn1964(m, by, k, t)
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
	Fn2323(m, k)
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
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, h, aF, v, C, D, i, P, w, x, Q, n, R, S, T int32
	var U, aG, aH, j, V, W, X, aI, Y, o, E, aJ, Z, aa, y, ab int32
	var ac, z, ad, ae, af, F, G, aK, aL, f, k, aM, l, H, ag, ah int32
	var aN, aO, ai, aj, b, ak, aP, I, al, A, aQ, am, an, ao, ap, aq int32
	var aR, ar, aS, aT, aU, aV, as, aW, aX, aY, e, aZ, p, J, a0, K int32
	var L, d, N, at, q, a1, a2, a3, a4, a5, a6, a7, r, a8, au, a9 int32
	var ba, bb, av, aw, bc, bd, s, be, ax, bf, bg, bh, bi, bj, bk, bl int32
	var ay, bm, az, bn, bo, bp, bq, aA, O, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, aB, t, bA, bB, bC, aC, aD, bD, B, g int32
	var u int64
	_, _, _, _, _, _, _, _ = a2, a4, ba, bg, bu, bx, by, bC
	aE = m.G0
	c = aE - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	C = l1 + 16
	D = aF + h
h:
	i = 0
	P = Fn4625(m, C, h, l2, i, 19873536, i, 1, i, i, c+4)
	a = m.M
	if P == i {
		g = i
		goto a
	}
	w = P
	x = D
s:
	if x != 0 {
		goto t
	}
	Q = 1
	F = Q
	G = Q
i:
	if F == 0 {
		goto u
	}
	if G != 0 {
		f = 0
		goto f
	}
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aL, 16991108)
	a = m.M
	g = aK
a:
	m.G0 = c + 64
	return g
r:
	v = l1 + 16
	if v == 0 {
		C = v
		D = h
		goto h
	}
	if 2 <= uint32(h) {
		C = v
		D = h
		goto h
	}
	w = v
	x = h
	goto s
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	aM = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	l = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H&4 == k {
		aj = ag
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ai = aN + aO
	aj = ag + ai<<2 + (ai+3)&-4 + 4
v:
	b = Fn4589(m, aj, (int32(uint32(H)>>14)&1+base.B2i32(H&24 != k))<<3)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
w:
	Fn2386(m, b)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aP&4 == 0 {
		goto j
	}
	Fn2054(m, b, l0)
	a = m.M
j:
	if b == 0 {
		goto d
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	al = 8
	*(*uint8)(unsafe.Add(a, uint32(b+al))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	A = b + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aQ == I {
		goto x
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		S = x
		goto k
	}
	R = x + -1
	if R != 0 {
		S = R
		goto k
	}
	j = 0
l:
	if n == 0 {
		goto m
	}
	if j != 0 {
		goto m
	}
	f = n
	goto f
k:
	T = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if T == 0 {
		goto y
	}
	U = 0
	aG = Fn2345(m, T)
	a = m.M
	if aG < U {
		g = U
		goto a
	}
	if S == 1 {
		j = 0
		goto l
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	j = aH
	goto l
m:
	V = 0
	W = base.B2i32(j == V)
	X = base.B2i32(n == V)
	if n != 0 {
		F = X
		G = W
		goto i
	}
	if j == 0 {
		F = X
		G = W
		goto i
	}
	aI = 0
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	o = Fn3310(m, 16931737)
	a = m.M
	if o != 0 {
		goto z
	}
	af = -1
A:
	if af < 0 {
		g = aI
		goto a
	}
	f = j
	goto f
z:
	E = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[118]))
	if Y != 0 {
		goto B
	}
	Z = aJ
C:
	aa = 0
	y = Fn3700(m, o, Z, 1, aa, aa)
	a = m.M
	if y != 0 {
		goto D
	}
	z = -1
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto n
	}
	Fn2323(m, o)
	a = m.M
n:
	af = z
	goto A
D:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		z = E
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		z = E
		goto g
	}
	Fn2323(m, y)
	a = m.M
	z = E
	goto g
B:
	Z = Y
	goto C
e:
	Fn519(m, c+16)
	a = m.M
	g = B
	goto a
d:
	if f == 0 {
		g = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bD == 0 {
		g = k
		goto a
	}
	B = k
	goto e
E:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 != aT {
		goto F
	}
	e = 9
b:
	aZ = m.G0
	p = aZ - 16
	m.G0 = p
	if 6 <= uint32((e+-8)&255) {
		goto G
	}
	J = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))))
	K = Fn9582(m, a0, 1)
	a = m.M
	if K == J {
		q = J
		goto o
	}
	L = Fn9582(m, 25, 8)
	a = m.M
	if L == 0 {
		at = J
		goto p
	}
	d = Fn9577(m, 24)
	a = m.M
	if d == 0 {
		goto H
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	q = d
o:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	if q != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn1228(m, a3)
	a = m.M
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
	goto d
x:
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = *(*int32)(unsafe.Add(a, uint32(am+3836)))
	ao = an + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = A
	aq = b + -4
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap | aR&3
	ar = am + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	goto E
J:
	by = 0
	bz = m.G0
	aB = 16
	t = bz - aB
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = 16938218
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 180
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	bC = Fn4459(m, bA, bB, 16855515, t)
	a = m.M
	m.G0 = t + aB
	goto c
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if l0 == aU {
		e = al
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if l0 == aV {
		e = 10
		goto b
	}
	as = 12
	aW = *(*int32)(unsafe.Add(a, uint32(l+as)))
	if l0 == aW {
		e = 11
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if l0 == aX {
		e = as
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if l0 != aY {
		goto J
	}
	e = 13
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(p))) = 16938329
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	a2 = Fn9489(m, a1, 17035231, p)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9580(m, K)
	a = m.M
	q = at
	goto o
H:
	Fn9580(m, L)
	a = m.M
	at = d
	goto p
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a5&254 == 12 {
		av = 0
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a7 = m.G0
	r = a7 - 16
	m.G0 = r
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	au = (a8 + -8) & 255
	if uint32(au) < 4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(r))) = 16938329
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ba = Fn9489(m, a9, 17035231, r)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b+aw))) = av
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = m.G0
	s = bd - aw
	m.G0 = s
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ax = (be + -8) & 255
	if uint32(ax) < 6 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(s))) = 16938329
	bf = *(*int32)(unsafe.Add(a, _consts[46]))
	bg = Fn9489(m, bf, 17035231, s)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	av = bb
	goto q
K:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[120]))))
	m.G0 = r + 16
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bh
	if f != 0 {
		goto O
	}
	B = b
	goto e
L:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[121]))))
	m.G0 = s + 16
	goto N
O:
	bi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&16 != 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bk, 16880272)
		a = m.M
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bl+80)))
	if ay != 0 {
		goto P
	}
	az = 0
Q:
	if az == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, bn, 16928316)
		a = m.M
		goto c
	}
	bo = Fn524(m, f, c+16, 0)
	a = m.M
	if bo == -1 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bp < 2 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4467(m, bq, 16863129)
	a = m.M
	Fn519(m, c+16)
	a = m.M
	goto c
P:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = base.B2i32(bm != 0)
	goto Q
R:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aA < 2049 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, O)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = Fn8802(m, br, bs, bt)
	a = m.M
	if O != 0 {
		goto T
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = Fn8802(m, bv, bw, aA)
	a = m.M
	B = b
	goto e
U:
	B = b
	goto e
T:
	Fn5299(m, O)
	a = m.M
	goto U
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bg, b, bh, bi, T, bj, U, bk, V, W, X, Y, Z, bl, bm, t int32
	var bn, aa, e, ab, bo, bp, bq, ac, ad, br, u, bs, v, bt, ae, f int32
	var af, bu, bv, bw, ag, ah, bx, w, by, x, bz, ai, g, aj, bA, bB int32
	var bC, ak, al, bD, y, bE, z, bF, am, h, an, bG, bH, bI, ao, ap int32
	var bJ, A, bK, B, bL, aq, i, ar, bM, bN, bO, as, at, bP, C, au int32
	var av, aw, N, bQ, c, D, bR, bS, bT, d, ax, bU, bV, E, O, bW int32
	var ay, F, az, aA, bX, bY, bZ, aB, k, aC, aD, aE, b0, b1, q, aF int32
	var aG, aH, b2, P, aI, j, r, aJ, aK, l, aL, aM, aN, aO, b3, aP int32
	var aQ, n, b4, aR, aS, b5, b6, b7, G, Q, b8, aT, H, aU, aV, b9 int32
	var ca, cb, aW, aX, aY, aZ, cc, a0, cd, a1, ce, cf, a2, R, cg, o int32
	var a3, ch, ci, p, cj, I, a4, ck, cl, cm, cn, J, S, a5, a6, s int32
	var a7, a8, a9, co, ba, K, bb, bc, cp, cq, bd, L, be, bf int32
	_, _ = b3, cn
	bg = m.G0
	b = bg - 48
	m.G0 = b
	bh = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if bi == 0 {
		goto a
	}
	T = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if U == T {
		V = T
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = bk
D:
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if W == 0 {
		goto o
	}
	X = l0 + 40
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto o
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	bl = Fn6824(m, l0, W, Y)
	a = m.M
	if bl < Z {
		goto a
	}
o:
	bm = m.G0
	t = bm - 16
	m.G0 = t
	if l1 != 0 {
		goto E
	}
	e = 19619644
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ab == 0 {
		u = e
		goto f
	}
	bo = Fn1954(m, ab, e, t+12)
	a = m.M
	if bo != 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bq = Fn1964(m, bp, e, e)
	a = m.M
	if bq == 0 {
		u = e
		goto f
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = br
f:
	m.G0 = t + 16
	bs = m.G0
	v = bs - 16
	m.G0 = v
	if l2 != 0 {
		goto H
	}
	f = 19619644
I:
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if af == 0 {
		w = f
		goto g
	}
	bu = Fn1954(m, af, f, v+12)
	a = m.M
	if bu != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bw = Fn1964(m, bv, f, f)
	a = m.M
	if bw == 0 {
		w = f
		goto g
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bx
g:
	m.G0 = v + 16
	by = m.G0
	x = by - 16
	m.G0 = x
	if l3 != 0 {
		goto K
	}
	g = 19619644
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aj == 0 {
		y = g
		goto h
	}
	bA = Fn1954(m, aj, g, x+12)
	a = m.M
	if bA != 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bC = Fn1964(m, bB, g, g)
	a = m.M
	if bC == 0 {
		y = g
		goto h
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bD
h:
	m.G0 = x + 16
	bE = m.G0
	z = bE - 16
	m.G0 = z
	if l4 != 0 {
		goto N
	}
	h = 19619644
O:
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if an == 0 {
		A = h
		goto i
	}
	bG = Fn1954(m, an, h, z+12)
	a = m.M
	if bG != 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bI = Fn1964(m, bH, h, h)
	a = m.M
	if bI == 0 {
		A = h
		goto i
	}
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	Fn2323(m, h)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bJ
i:
	m.G0 = z + 16
	bK = m.G0
	B = bK - 16
	m.G0 = B
	if l5 != 0 {
		goto Q
	}
	i = 19619644
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar == 0 {
		C = i
		goto j
	}
	bM = Fn1954(m, ar, i, B+12)
	a = m.M
	if bM != 0 {
		goto S
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bO = Fn1964(m, bN, i, i)
	a = m.M
	if bO == 0 {
		C = i
		goto j
	}
S:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto t
	}
	Fn2323(m, i)
	a = m.M
t:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bP
j:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	au = 17018072
	av = 16
	aw = b + av
	N = 0
	bQ = m.G0
	c = bQ - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	D = Fn5126(m, au, N)
	a = m.M
	if D < N {
		d = N
		goto k
	}
	if D != 0 {
		goto T
	}
	d = 19619644
k:
	m.G0 = c + 16
	ax = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto U
	}
	if ax == 0 {
		goto u
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[123]))
	if bV == bU {
		goto u
	}
	E = 19876064
	O = 0
V:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ay = bW + O
	F = *(*int32)(unsafe.Add(a, uint32(ay)))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto l
	}
	Fn2323(m, F)
	a = m.M
l:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(E+-28)))
	m.T0[bY].(func(*base.Module, int32, int32))(m, bX, 0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bZ != 0 {
		E = E + 32
		O = O + 4
		goto V
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB+132))) = 2865
a:
	m.G0 = b + 48
	return
E:
	bn = Fn9540(m, l1)
	a = m.M
	aa = Fn3391(m, l1, bn, 16795051)
	a = m.M
	if aa != 0 {
		e = aa
		goto F
	}
	u = 0
	goto f
H:
	bt = Fn9540(m, l2)
	a = m.M
	ae = Fn3391(m, l2, bt, 16795051)
	a = m.M
	if ae != 0 {
		f = ae
		goto I
	}
	w = 0
	goto g
K:
	bz = Fn9540(m, l3)
	a = m.M
	ai = Fn3391(m, l3, bz, 16795051)
	a = m.M
	if ai != 0 {
		g = ai
		goto L
	}
	y = 0
	goto h
N:
	bF = Fn9540(m, l4)
	a = m.M
	am = Fn3391(m, l4, bF, 16795051)
	a = m.M
	if am != 0 {
		h = am
		goto O
	}
	A = 0
	goto i
Q:
	bL = Fn9540(m, l5)
	a = m.M
	aq = Fn3391(m, l5, bL, 16795051)
	a = m.M
	if aq != 0 {
		i = aq
		goto R
	}
	C = 0
	goto j
T:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	if D == 1 {
		bS = Fn5127(m, c+8, c+4)
		a = m.M
		d = bS
		goto k
	}
	bT = Fn5128(m, c+8, c+4, 0, D)
	a = m.M
	d = bT
	goto k
U:
	k = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	if k != 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
X:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn900(m, b1, k, d, b0)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto v
	}
	Fn2323(m, k)
	a = m.M
v:
	if q != 0 {
		goto b
	}
	aH = 631
	b2 = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn4461(m, P)
	a = m.M
	j = Fn1927(m)
	a = m.M
	if j == b2 {
		goto c
	}
	r = Fn988(m, 16937951, 16869665, aH)
	a = m.M
	if r != 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	Fn4487(m, aI)
	a = m.M
Z:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+520)))
	switch b4 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
w:
	if q != 0 {
		goto ae
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if b5 == 0 {
		goto x
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[123]))
	if b7 == b6 {
		goto x
	}
	G = 19876064
	Q = 0
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aT = b8 + Q
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto m
	}
	Fn2323(m, H)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(G+-28)))
	m.T0[ca].(func(*base.Module, int32, int32))(m, b9, 0)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if cb != 0 {
		G = G + 32
		Q = Q + 4
		goto af
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aW == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW+132))) = 2865
ag:
	goto a
Y:
	l = Fn1511(m, P, r, j, 0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto y
	}
	Fn2323(m, j)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto z
	}
	Fn2323(m, r)
	a = m.M
z:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+20))) = aH
	Fn4451(m, P, aI)
	a = m.M
	b3 = Fn5731(m, l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto A
	}
	Fn2323(m, l)
	a = m.M
A:
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 36
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 44
	goto b
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto B
	}
	Fn2323(m, q)
	a = m.M
B:
	aZ = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if a0 == aZ {
		a1 = aZ
		goto ah
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = cd
ah:
	if a1 == 0 {
		goto a
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = cf + 88
	R = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = 16869665
	cg = m.G0
	o = cg - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	a3 = o + 12
	Fn3245(m, a3)
	a = m.M
	ch = Fn3325(m, a3, 16887849, b)
	a = m.M
	if -1 < ch {
		goto ai
	}
	Fn3249(m, o+12)
	a = m.M
	p = 0
aj:
	m.G0 = o + 48
	if p == 0 {
		goto ak
	}
	cj = m.G0
	I = cj - 16
	m.G0 = I
	a4 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if ck&64 != 0 {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	cm = *(*int32)(unsafe.Add(a, _consts[13]))
	cn = Fn4454(m, cm, 17026190, I)
	a = m.M
	s = -1
d:
	m.G0 = I + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto C
	}
	Fn2323(m, p)
	a = m.M
C:
	if -1 < s {
		goto e
	}
ak:
	a9 = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = co + 88
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if K == a9 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto e
	}
	Fn2323(m, K)
	a = m.M
e:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = cq + 88
	L = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = R
	if L == cp {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto n
	}
	Fn2323(m, L)
	a = m.M
n:
	goto a
ai:
	ci = Fn3264(m, o+12)
	a = m.M
	p = ci
	goto aj
al:
	J = Fn1242(m, R, p)
	a = m.M
	if J == 0 {
		s = -1
		goto d
	}
	S = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		s = S
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		s = S
		goto d
	}
	Fn2323(m, J)
	a = m.M
	s = S
	goto d
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	be = Fn6824(m, l0, T, V)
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
	e = 19619644
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Y == 0 {
		t = e
		goto f
	}
	bh = Fn1954(m, Y, e, s+12)
	a = m.M
	if bh != 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bj = Fn1964(m, bi, e, e)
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
	Fn2323(m, e)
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
	f = 19619644
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ac == 0 {
		v = f
		goto g
	}
	bn = Fn1954(m, ac, f, u+12)
	a = m.M
	if bn != 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = Fn1964(m, bo, f, f)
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
	Fn2323(m, f)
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
	g = 19619644
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ag == 0 {
		x = g
		goto h
	}
	bt = Fn1954(m, ag, g, w+12)
	a = m.M
	if bt != 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = Fn1964(m, bu, g, g)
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
	Fn2323(m, g)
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
	h = 19619644
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		z = h
		goto i
	}
	bz = Fn1954(m, ak, h, y+12)
	a = m.M
	if bz != 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bB = Fn1964(m, bA, h, h)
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
	Fn2323(m, h)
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
	an = 17018080
	ao = 16
	ap = d + ao
	J = 0
	bD = m.G0
	b = bD - ao
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	A = Fn5126(m, an, J)
	a = m.M
	if A < J {
		c = J
		goto j
	}
	if A != 0 {
		goto O
	}
	c = 19619644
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
	bI = *(*int32)(unsafe.Add(a, _consts[123]))
	if bI == bH {
		goto s
	}
	B = 19876064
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
	Fn2323(m, C)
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
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2865
a:
	m.G0 = d + 32
	return
C:
	bg = Fn9540(m, l1)
	a = m.M
	X = Fn3391(m, l1, bg, 16795051)
	a = m.M
	if X != 0 {
		e = X
		goto D
	}
	t = 0
	goto f
F:
	bm = Fn9540(m, l2)
	a = m.M
	ab = Fn3391(m, l2, bm, 16795051)
	a = m.M
	if ab != 0 {
		f = ab
		goto G
	}
	v = 0
	goto g
I:
	bs = Fn9540(m, l3)
	a = m.M
	af = Fn3391(m, l3, bs, 16795051)
	a = m.M
	if af != 0 {
		g = af
		goto J
	}
	x = 0
	goto h
L:
	by = Fn9540(m, l4)
	a = m.M
	aj = Fn3391(m, l4, by, 16795051)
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
		bF = Fn5127(m, b+8, b+4)
		a = m.M
		c = bF
		goto j
	}
	bG = Fn5128(m, b+8, b+4, 0, A)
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
	Fn2323(m, c)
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
	p = Fn900(m, bO, j, c, bN)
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
	Fn2323(m, j)
	a = m.M
t:
	if p != 0 {
		goto b
	}
	aA = 774
	bP = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn4461(m, L)
	a = m.M
	i = Fn1927(m)
	a = m.M
	if i == bP {
		goto c
	}
	q = Fn988(m, 16937951, 16869708, aA)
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
	Fn2323(m, i)
	a = m.M
c:
	Fn4487(m, aB)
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
	Fn2323(m, c)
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
	bU = *(*int32)(unsafe.Add(a, _consts[123]))
	if bU == bT {
		goto v
	}
	D = 19876064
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
	Fn2323(m, E)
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
	*(*int32)(unsafe.Add(a, uint32(aP+132))) = 2865
ab:
	goto a
T:
	k = Fn1511(m, L, q, i, 0)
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
	Fn2323(m, i)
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
	Fn2323(m, q)
	a = m.M
x:
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+20))) = aA
	Fn4451(m, L, aB)
	a = m.M
	bQ = Fn5731(m, k)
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
	Fn2323(m, k)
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
	Fn2323(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16869708
	b3 = m.G0
	n = b3 - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	aW = n + 12
	Fn3245(m, aW)
	a = m.M
	b4 = Fn3325(m, aW, 16887849, d)
	a = m.M
	if -1 < b4 {
		goto ad
	}
	Fn3249(m, n+12)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ca = Fn4454(m, b9, 17026190, F)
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
	Fn2323(m, o)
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
	Fn2323(m, H)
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
	Fn2323(m, I)
	a = m.M
m:
	goto a
ad:
	b5 = Fn3264(m, n+12)
	a = m.M
	o = b5
	goto ae
ag:
	G = Fn1242(m, O, o)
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
	Fn2323(m, G)
	a = m.M
	r = P
	goto d
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	a7 = Fn6824(m, l0, Q, S)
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
	e = 19619644
B:
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if V == 0 {
		s = e
		goto f
	}
	ba = Fn1954(m, V, e, r+12)
	a = m.M
	if ba != 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = Fn1964(m, bb, e, e)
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
	Fn2323(m, e)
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
	f = 19619644
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Z == 0 {
		u = f
		goto g
	}
	bg = Fn1954(m, Z, f, t+12)
	a = m.M
	if bg != 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bi = Fn1964(m, bh, f, f)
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
	Fn2323(m, f)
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
	g = 19619644
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ad == 0 {
		w = g
		goto h
	}
	bm = Fn1954(m, ad, g, v+12)
	a = m.M
	if bm != 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bo = Fn1964(m, bn, g, g)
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
	Fn2323(m, g)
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
	ag = 17010744
	ah = 16
	ai = d + ah
	G = 0
	bq = m.G0
	b = bq - ah
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	x = Fn5126(m, ag, G)
	a = m.M
	if x < G {
		c = G
		goto i
	}
	if x != 0 {
		goto J
	}
	c = 19619644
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
	bv = *(*int32)(unsafe.Add(a, _consts[123]))
	if bv == bu {
		goto q
	}
	y = 19876064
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
	Fn2323(m, z)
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
	*(*int32)(unsafe.Add(a, uint32(an+132))) = 2865
a:
	m.G0 = d + 32
	return
A:
	a9 = Fn9540(m, l1)
	a = m.M
	U = Fn3391(m, l1, a9, 16795051)
	a = m.M
	if U != 0 {
		e = U
		goto B
	}
	s = 0
	goto f
D:
	bf = Fn9540(m, l2)
	a = m.M
	Y = Fn3391(m, l2, bf, 16795051)
	a = m.M
	if Y != 0 {
		f = Y
		goto E
	}
	u = 0
	goto g
G:
	bl = Fn9540(m, l3)
	a = m.M
	ac = Fn3391(m, l3, bl, 16795051)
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
		bs = Fn5127(m, b+8, b+4)
		a = m.M
		c = bs
		goto i
	}
	bt = Fn5128(m, b+8, b+4, 0, x)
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
	Fn2323(m, c)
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
	o = Fn900(m, bB, i, c, bA)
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
	Fn2323(m, i)
	a = m.M
r:
	if o != 0 {
		goto b
	}
	at = 835
	bC = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Fn4461(m, I)
	a = m.M
	h = Fn1927(m)
	a = m.M
	if h == bC {
		goto c
	}
	p = Fn988(m, 16937951, 16869729, at)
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
	Fn2323(m, h)
	a = m.M
c:
	Fn4487(m, au)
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
	Fn2323(m, c)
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
	bH = *(*int32)(unsafe.Add(a, _consts[123]))
	if bH == bG {
		goto t
	}
	A = 19876064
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
	Fn2323(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(aI+132))) = 2865
W:
	goto a
O:
	j = Fn1511(m, I, p, h, 0)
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
	Fn2323(m, h)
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
	Fn2323(m, p)
	a = m.M
v:
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+20))) = at
	Fn4451(m, I, au)
	a = m.M
	bD = Fn5731(m, j)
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
	Fn2323(m, j)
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
	Fn2323(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16869729
	bQ = m.G0
	l = bQ - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	aP = l + 12
	Fn3245(m, aP)
	a = m.M
	bR = Fn3325(m, aP, 16887849, d)
	a = m.M
	if -1 < bR {
		goto Y
	}
	Fn3249(m, l+12)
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
	bW = *(*int32)(unsafe.Add(a, _consts[13]))
	bX = Fn4454(m, bW, 17026190, C)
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
	Fn2323(m, n)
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
	Fn2323(m, E)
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
	Fn2323(m, F)
	a = m.M
l:
	goto a
Y:
	bS = Fn3264(m, l+12)
	a = m.M
	n = bS
	goto Z
ab:
	D = Fn1242(m, K, n)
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
	Fn2323(m, D)
	a = m.M
	q = L
	goto d
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aW, b, aX, aY, J, aZ, K, a0, L, N, O, P, Q, a1, a2, q int32
	var a3, R, e, S, a4, a5, a6, T, U, a7, r, a8, s, a9, V, f int32
	var W, ba, bb, bc, X, Y, bd, t, Z, aa, ab, ac, D, be, c, u int32
	var bf, bg, bh, d, ad, bi, bj, v, E, bk, ae, w, af, ag, bl, bm int32
	var bn, ah, h, ai, aj, ak, bo, bp, n, al, am, an, bq, F, ao, g int32
	var o, ap, aq, i, ar, as, at, au, br, av, aw, j, bs, ax, ay, bt int32
	var bu, bv, x, G, bw, az, y, aA, aB, bx, by, bz, aC, aD, aE, aF int32
	var bA, aG, bB, aH, bC, bD, aI, H, bE, k, aJ, bF, bG, l, bH, z int32
	var aK, bI, bJ, bK, bL, A, I, aL, aM, p, aN, aO, aP, bM, aQ, B int32
	var aR, aS, bN, bO, aT, C, aU, aV int32
	_, _ = br, bL
	aW = m.G0
	b = aW - 48
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+80)))
	if aY == 0 {
		goto a
	}
	J = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if K == J {
		L = J
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = a0
x:
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if N == 0 {
		goto l
	}
	O = l0 + 40
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto l
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	a1 = Fn6824(m, l0, N, P)
	a = m.M
	if a1 < Q {
		goto a
	}
l:
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	if l1 != 0 {
		goto y
	}
	e = 19619644
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if S == 0 {
		r = e
		goto f
	}
	a4 = Fn1954(m, S, e, q+12)
	a = m.M
	if a4 != 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a6 = Fn1964(m, a5, e, e)
	a = m.M
	if a6 == 0 {
		r = e
		goto f
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = a7
f:
	m.G0 = q + 16
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	if l2 != 0 {
		goto B
	}
	f = 19619644
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if W == 0 {
		t = f
		goto g
	}
	ba = Fn1954(m, W, f, s+12)
	a = m.M
	if ba != 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = Fn1964(m, bb, f, f)
	a = m.M
	if bc == 0 {
		t = f
		goto g
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bd
g:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	Z = 2867
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aa = 17010751
	ab = 16
	ac = b + ab
	D = 0
	be = m.G0
	c = be - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	u = Fn5126(m, aa, D)
	a = m.M
	if u < D {
		d = D
		goto h
	}
	if u != 0 {
		goto E
	}
	d = 19619644
h:
	m.G0 = c + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto F
	}
	if ad == 0 {
		goto o
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[123]))
	if bj == bi {
		goto o
	}
	v = 19876064
	E = 0
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ae = bk + E
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto i
	}
	Fn2323(m, w)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+-28)))
	m.T0[bm].(func(*base.Module, int32, int32))(m, bl, 0)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != 0 {
		v = v + 32
		E = E + 4
		goto G
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah+132))) = 2865
a:
	m.G0 = b + 48
	return
y:
	a3 = Fn9540(m, l1)
	a = m.M
	R = Fn3391(m, l1, a3, 16795051)
	a = m.M
	if R != 0 {
		e = R
		goto z
	}
	r = 0
	goto f
B:
	a9 = Fn9540(m, l2)
	a = m.M
	V = Fn3391(m, l2, a9, 16795051)
	a = m.M
	if V != 0 {
		f = V
		goto C
	}
	t = 0
	goto g
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf
	if u == 1 {
		bg = Fn5127(m, c+8, c+4)
		a = m.M
		d = bg
		goto h
	}
	bh = Fn5128(m, c+8, c+4, 0, u)
	a = m.M
	d = bh
	goto h
F:
	h = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if h != 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn900(m, bp, h, d, bo)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	if n != 0 {
		goto b
	}
	an = 755
	bq = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = Fn4461(m, F)
	a = m.M
	g = Fn1927(m)
	a = m.M
	if g == bq {
		goto c
	}
	o = Fn988(m, 16937951, 16869684, an)
	a = m.M
	if o != 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	Fn4487(m, ao)
	a = m.M
K:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+520)))
	switch bs {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	if n != 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bt == 0 {
		goto r
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[123]))
	if bv == bu {
		goto r
	}
	x = 19876064
	G = 0
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	az = bw + G
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, y)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(x+-28)))
	m.T0[by].(func(*base.Module, int32, int32))(m, bx, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if bz != 0 {
		x = x + 32
		G = G + 4
		goto Q
	}
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aC+132))) = 2865
R:
	goto a
J:
	i = Fn1511(m, F, o, g, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	Fn2323(m, g)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto t
	}
	Fn2323(m, o)
	a = m.M
t:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = an
	Fn4451(m, F, ao)
	a = m.M
	br = Fn5731(m, i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto u
	}
	Fn2323(m, i)
	a = m.M
u:
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 36
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 44
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto v
	}
	Fn2323(m, n)
	a = m.M
v:
	aF = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*int32)(unsafe.Add(a, uint32(bA+88)))
	if aG == aF {
		aH = aF
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = bB
S:
	if aH == 0 {
		goto a
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bD + 88
	H = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = 16869684
	bE = m.G0
	k = bE - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	aJ = k + 12
	Fn3245(m, aJ)
	a = m.M
	bF = Fn3325(m, aJ, 16887849, b)
	a = m.M
	if -1 < bF {
		goto T
	}
	Fn3249(m, k+12)
	a = m.M
	l = 0
U:
	m.G0 = k + 48
	if l == 0 {
		goto V
	}
	bH = m.G0
	z = bH - 16
	m.G0 = z
	aK = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if bI&64 != 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	bL = Fn4454(m, bK, 17026190, z)
	a = m.M
	p = -1
d:
	m.G0 = z + 16
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto w
	}
	Fn2323(m, l)
	a = m.M
w:
	if -1 < p {
		goto e
	}
V:
	aP = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bM + 88
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if B == aP {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = bO + 88
	C = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	if C == bN {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto k
	}
	Fn2323(m, C)
	a = m.M
k:
	goto a
T:
	bG = Fn3264(m, k+12)
	a = m.M
	l = bG
	goto U
W:
	A = Fn1242(m, H, l)
	a = m.M
	if A == 0 {
		p = -1
		goto d
	}
	I = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		p = I
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		p = I
		goto d
	}
	Fn2323(m, A)
	a = m.M
	p = I
	goto d
}
func Fn6936(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
				Fn2323(m, i)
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
				Fn2323(m, j)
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
				Fn2323(m, k)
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
				Fn2323(m, l)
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
				Fn2323(m, n)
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
				Fn2323(m, o)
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
				Fn2323(m, p)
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
				Fn2323(m, q)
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
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn4625(m, I, o, l2, B, 19879612, B, 1, B, B, H)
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
	Z = 19619644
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
	Fn2323(m, ar)
	a = m.M
	d = as
	e = at
	b = au
	c = av
a:
	if d != 19619644 {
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
	if e != 19619644 {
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
	r = 19619644
w:
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if N != 0 {
		goto x
	}
	D = 19619644
	O = L
y:
	P = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if P != 0 {
		goto z
	}
	U = 19619644
	af = O
A:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ah == ag {
		aj = ag
		goto k
	}
	ai = 0
	V = Fn2345(m, ah)
	a = m.M
	if ai <= V {
		goto B
	}
	G = -1
	goto d
e:
	W = l0 + 36
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	if q == 19619644 {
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
	ac = 19619644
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
	R = 19619644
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
	ak = Fn2345(m, aL)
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
	Fn2323(m, j)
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
	Fn2323(m, l)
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
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = Fn6951(m, a7, Q, x, Q+12, a8)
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
	d = Fn4588(m, bd)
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
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 19619644
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = W + 1
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = X
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 19619644
	Fn4583(m, d)
	a = m.M
	if l2 == X {
		A = d
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if be != 19611248 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bf == 0 {
		A = d
		goto f
	}
B:
	z = Fn2579(m, 32)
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
	Fn2323(m, r)
	a = m.M
g:
	if c == 19619644 {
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
	bv = Fn2866(m, at, H)
	a = m.M
	if bv != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	bz = Fn4454(m, by, 17031177, i)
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
	Fn2323(m, a3)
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
	bc = Fn6951(m, ba, y, x, y+16, bb)
	a = m.M
	R = bc
	goto w
x:
	if l2 != 0 {
		goto I
	}
	bi = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	if q == bi {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))) = bk + -1
	Fn2386(m, q)
	a = m.M
	h = q
K:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = h + -4
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | bl&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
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
	bh = Fn4493(m)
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
	Fn2323(m, d)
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
	bs = Fn922(m, br, ao, T, ap)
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
	D = Fn922(m, bp, ak, bn, e)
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
	Fn2323(m, l)
	a = m.M
	b = D
	goto e
J:
	ac = Fn4588(m, 19611248)
	a = m.M
	if ac != 0 {
		h = ac
		goto K
	}
	Fn1928(m, 19614452)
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
	Fn2323(m, c)
	a = m.M
h:
	Fn4503(m, 16937432, 480)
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
	Fn2323(m, N)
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
	Fn2323(m, O)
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
	o = Fn2800(m, v, b)
	a = m.M
	if o == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = Fn903(m, bR, o)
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
	Fn2323(m, o)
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
	Fn4467(m, bE, 16869241)
	a = m.M
	goto c
G:
	bC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	s = 0
	t = Fn920(m, bC, i+8, -2147483646, s)
	a = m.M
	if t != 0 {
		goto U
	}
	j = -1
	goto b
k:
	bA = Fn6926(m, c, 1)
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
	Fn2323(m, t)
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
	Fn2323(m, c)
	a = m.M
i:
	bJ = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, bJ, 16906114)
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
	Fn2323(m, u)
	a = m.M
j:
	J = 0
	goto n
s:
	Fn4503(m, 16937432, 569)
	a = m.M
	L = -1
	goto t
Y:
	bP = Fn1700(m, f, c)
	a = m.M
	L = bP
	goto t
}
func Fn7027(m *base.Module, l0 int32) int32 {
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
	if x == 19619052 {
		goto c
	}
	P = Fn2866(m, x, 19619052)
	a = m.M
	if P != 0 {
		goto c
	}
	Q = Fn4492(m)
	a = m.M
	b = 0
f:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	c = Fn2580(m, y, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	z = -1
	if c == 0 {
		n = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17596544
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 16982764
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 17692208
	A = 40
	*(*int32)(unsafe.Add(a, uint32(c+A))) = 17684688
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c+32))) = o
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 17676176
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16853425
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 17627664
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	B = 12
	*(*int32)(unsafe.Add(a, uint32(c+B))) = 16784124
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b+s))) = s
	f = Fn2580(m, s, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+B))) = f
	if f == o {
		n = z
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3063
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3064
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = e
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = 16982764
	q = b + 12
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i+68))) = e
	*(*int32)(unsafe.Add(a, uint32(i+64))) = 3065
	*(*int64)(unsafe.Add(a, uint32(i+56))) = e
	*(*int32)(unsafe.Add(a, uint32(i+52))) = 3066
	*(*int64)(unsafe.Add(a, uint32(i+44))) = e
	*(*int32)(unsafe.Add(a, uint32(i+76))) = p
	*(*int32)(unsafe.Add(a, uint32(i+40))) = 16873194
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j+108))) = e
	*(*int32)(unsafe.Add(a, uint32(j+104))) = 3067
	*(*int64)(unsafe.Add(a, uint32(j+96))) = e
	*(*int32)(unsafe.Add(a, uint32(j+92))) = 3068
	*(*int64)(unsafe.Add(a, uint32(j+84))) = e
	*(*int32)(unsafe.Add(a, uint32(j+116))) = p
	*(*int32)(unsafe.Add(a, uint32(j+80))) = 16983700
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(g+152))) = 3069
	*(*int32)(unsafe.Add(a, uint32(g+148))) = 3070
	*(*int32)(unsafe.Add(a, uint32(g+144))) = 3071
	*(*int32)(unsafe.Add(a, uint32(g+140))) = 3072
	*(*int32)(unsafe.Add(a, uint32(g+136))) = 3073
	*(*int32)(unsafe.Add(a, uint32(g+132))) = 3074
	*(*int64)(unsafe.Add(a, uint32(g+124))) = e
	*(*int32)(unsafe.Add(a, uint32(g+156))) = p
	*(*int32)(unsafe.Add(a, uint32(g+120))) = 16777756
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
	W = Fn9535(m, h|6, V)
	a = m.M
	if w != 0 {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, Y, 16840984)
	a = m.M
	l = X
e:
	Z = Fn5134(m, l0, h, l)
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
	Fn2323(m, l)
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
	k = Fn4588(m, 19576388)
	a = m.M
	if k == 0 {
		l = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(k+8))) = w
	l = k
	goto e
}
func Fn7366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l2 != 19619644 {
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
	b = 19619644
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	ar = Fn4292(m, l0, aq)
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
	if b != 19619644 {
		goto r
	}
	s = 0
f:
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if G != 0 {
		goto s
	}
	j = 19619644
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
	Fn2323(m, j)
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
	Fn2323(m, b)
	a = m.M
	c = x
a:
	m.G0 = d + 48
	return c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	aI = Fn4454(m, aH, 16849550, d)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	aF = *(*int32)(unsafe.Add(a, _consts[86]))
	aG = Fn4454(m, aF, 16849550, d+32)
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
	l = Fn7312(m, l1, l2, k)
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
	aA = *(*int32)(unsafe.Add(a, _consts[86]))
	aB = Fn4454(m, aA, 16849550, d+16)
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
	Fn2323(m, b)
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
	Fn2323(m, i)
	a = m.M
i:
	ad = p
z:
	ae = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	aD = Fn4294(m, l0, aC)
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
	Fn2323(m, q)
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
	Fn2323(m, l)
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
	Fn1187(m, e, n)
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
	Fn2323(m, o)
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
	Fn2323(m, e)
	a = m.M
	goto b
x:
	V = l0 + 808
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if b != 19619644 {
		goto D
	}
	v = 0
j:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	if W != 0 {
		goto E
	}
	Y = 19619644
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
func Fn7412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, d, ay, G, o, H, g, az, aA, p, aB, aC, aD, c, I, aE int32
	var J, aF, K, q, L, N, O, P, h, Q, z, R, S, A, T, U int32
	var r, V, W, B, C, aG, e, aH, aI, aJ, s, aK, X, Y, Z, aa int32
	var aL, D, E, ab, aM, t, ac, ad, aN, ae, u, af, ag, ah, aO, ai int32
	var aP, aj, i, j, k, l, aQ, aR, aS, aT, aU, aV, aW, aX, ak, aY int32
	var aZ, al, am, F, v, an, ao, a0, a1, ap, f, a2, aq, a3, w, n int32
	var a4, a5, x, ar, as, at, y, a6, au, av, aw, a7, a8, a9, ba, b int32
	_, _ = a5, ba
	ax = m.G0
	d = ax - 48
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	G = 0
q:
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if uint32(l2+-1) < 4 {
		g = l1
		goto r
	}
g:
	o = 0
	H = Fn4625(m, l1, l2, o, l3, 19890208, 1, 4, o, o, d+16)
	a = m.M
	if H == o {
		b = o
		goto a
	}
	g = H
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = Fn1789(m, az, p+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC == 0 {
		c = aB
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aD, 16788227)
	a = m.M
	c = -1
s:
	m.G0 = p + 16
	if c != -1 {
		goto h
	}
	I = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if J == I {
		K = I
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aF
t:
	if K == 0 {
		goto h
	}
	b = 0
a:
	m.G0 = d + 48
	return b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	G = ay
	goto q
h:
	q = 100
	L = 1
	N = G + l2
	O = N + -1
	if O != 0 {
		goto u
	}
	P = 0
	i = P
	j = q
	k = L
	l = P
b:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	aQ = *(*int32)(unsafe.Add(a, _consts[124]))
	if aQ == c {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[125]))
	if aR == c {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[126]))
	if aS == c {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[127]))
	if aT == c {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[128]))
	if aU == c {
		goto c
	}
	if 4294967232 <= uint32(c+-65) {
		goto v
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aW, 16906531)
	a = m.M
	b = aV
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if h == 0 {
		z = O
		goto i
	}
	Q = N + -2
	if Q != 0 {
		z = Q
		goto i
	}
	i = h
	j = q
	k = L
	l = 0
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if R != 0 {
		goto w
	}
	U = z
	r = 1
x:
	V = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if V != 0 {
		goto y
	}
	C = 0
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	e = Fn509(m, aG)
	a = m.M
	if e == 0 {
		goto A
	}
	if e != 0 {
		goto B
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	ae = -1
C:
	u = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if u != -1 {
		i = h
		j = u
		k = r
		l = C
		goto b
	}
A:
	ah = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if ai == ah {
		aj = ah
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = aP
D:
	if aj == 0 {
		goto E
	}
	b = 0
	goto a
w:
	S = 0
	A = Fn2345(m, R)
	a = m.M
	if A < S {
		b = S
		goto a
	}
	T = z + -1
	if T != 0 {
		U = T
		r = A
		goto x
	}
	i = h
	j = q
	k = A
	l = 0
	goto b
y:
	W = 0
	B = Fn2345(m, V)
	a = m.M
	if B < W {
		b = W
		goto a
	}
	if U == 1 {
		i = h
		j = q
		k = r
		l = B
		goto b
	}
	C = B
	goto z
B:
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		aJ = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, aJ, 16928100)
		a = m.M
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(s)) {
		aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
		u = aK * (1 - s&3)
		goto k
	}
	X = 3
	Y = int32(uint32(s) >> (uint(X) % 32))
	Z = s & X
	aa = Y<<2 + e
	aL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	D = aL
	E = aa + 4
	ab = Y + -1
F:
	if 3 < uint32(D) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	t = aM | D<<30
	ac = ab + -1
	if 0 < ac {
		D = t
		E = E + -4
		ab = ac
		goto F
	}
	if t < 0 {
		goto G
	}
	u = t * (1 - Z)
	goto k
d:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aN, 16800745)
	a = m.M
	goto j
G:
	if uint32(Z) < 2 {
		goto d
	}
	ad = -2147483648
	if t == ad {
		ae = ad
		goto C
	}
	goto d
E:
	i = h
	j = -1
	k = r
	l = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[86]))
	ba = Fn4454(m, a9, 16931981, d)
	a = m.M
	b = a8
	goto a
v:
	aX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak == 0 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[86]))
		Fn4467(m, aZ, 16890651)
		a = m.M
		b = aY
		goto a
	}
	al = Fn7402(m, d+44)
	a = m.M
	if al < 0 {
		b = aX
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[129]))
	if am != 0 {
		ap = am
		goto m
	}
	F = Fn2580(m, 65, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[129])) = F
	if F != 0 {
		ap = F
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if v == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn1228(m, a0)
	a = m.M
	b = a1
	goto a
m:
	f = ap + c<<5
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 != 0 {
		goto n
	}
	if uint32(c) < 65 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 28
	w = 1915
o:
	if w != 1915 {
		goto I
	}
	n = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[130]))
	a5 = Fn4495(m, a4, n, n)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if x == 0 {
		b = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		b = n
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		b = n
		goto a
	}
	Fn2323(m, x)
	a = m.M
	b = n
	goto a
n:
	at = f + 4
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(at))) = a6
	if y == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto f
	}
	Fn2323(m, y)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(f+aw))) = al
	a7 = *(*int32)(unsafe.Add(a, uint32(ak+aw)))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = j
	*(*int32)(unsafe.Add(a, uint32(f+24))) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	b = 19619644
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = w
	goto n
H:
	switch c + -9 {
	case 0, 10:
		goto J
	default:
	}
	aq = c << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131]))) = 3387
	w = a3
	goto o
J:
	*(*int32)(unsafe.Add(a, _consts[103])) = 28
	w = 1915
	goto o
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, d, s, b, af, A, ag, ah, t, ai, l, aj, ak, i, u, B int32
	var al, C, am, D, an, E, ao, F, ap, G, aq, v, ar, as, at, w int32
	var H, au, I, av, aw, ax, g, x, ay, az, J, aA, K, aB, aC, aD int32
	var L, aE, h, aF, N, O, j, n, k, P, Q, o, aG, aH, p, aI int32
	var aJ, aK, e, R, aL, S, aM, T, aN, aO, q, aP, aQ, aR, f, U int32
	var aS, V, aT, W, aU, aV, r, aW, aX, aY, y, aZ, X, a0, Y, a1 int32
	var Z, aa, a2, a3, a4, ab, a5, a6, a7, ac, a8, ad, a9, ba, z, bb int32
	var bc, bd, c int32
	_, _, _, _ = at, a4, a7, bd
	ae = m.G0
	d = ae - 64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != 1 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	af = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if A&134217728 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ag != 4 {
		goto b
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+18))))
	if 11 < uint32(ah+-1) {
		goto b
	}
	t = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	l = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, t)
	a = m.M
	if l == t {
		c = t
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+13))) = aj
	c = l
a:
	m.G0 = d + 64
	return c
d:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = m.G0
	p = aH - 16
	m.G0 = p
	aI = Fn1789(m, aG, p+12)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aJ == 0 {
		e = aI
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aK, 16788227)
	a = m.M
	e = -1
l:
	m.G0 = p + 16
	if e != -1 {
		goto e
	}
	R = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if S == R {
		T = R
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aM
m:
	if T == 0 {
		goto e
	}
	c = 0
	goto a
c:
	k = 0
	P = 3
	Q = Fn4625(m, n, s, l2, k, 19898436, P, P, k, k, d+52)
	a = m.M
	if Q == k {
		c = k
		goto a
	}
	o = Q
	goto d
j:
	j = l1 + 16
	if j == 0 {
		n = j
		goto c
	}
	if l2 != 0 {
		n = j
		goto c
	}
	if s == 3 {
		o = j
		goto d
	}
	n = j
	goto c
b:
	n = l1 + 16
	goto c
k:
	if A&268435456 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	u = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if u == 0 {
		goto p
	}
	if i&64 != 0 {
		goto q
	}
	F = 28
r:
	G = b + F
s:
	aq = *(*int32)(unsafe.Add(a, uint32(G+8)))
	v = aq
f:
	if 11 < uint32(v+-1) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&16 != 0 {
		goto t
	}
	at = Fn4492(m)
	a = m.M
	g = 0
g:
	if g != 0 {
		goto u
	}
	x = 0
	ay = *(*int32)(unsafe.Add(a, _consts[133]))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if J == x {
		K = x
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aA
v:
	aB = Fn4470(m, K, ay)
	a = m.M
	if aB == 0 {
		c = x
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aD, 16998741)
	a = m.M
	c = aC
	goto a
o:
	if u == 0 {
		goto w
	}
	if i&64 != 0 {
		goto x
	}
	D = 28
y:
	E = b + D
z:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(E+4))))
	v = ao
	goto f
n:
	if u == 0 {
		goto A
	}
	if i&64 != 0 {
		goto B
	}
	B = 28
C:
	C = b + B
D:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	v = am
	goto f
A:
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	C = al
	goto D
B:
	B = 20
	goto C
w:
	an = *(*int32)(unsafe.Add(a, uint32(b+28)))
	E = an
	goto z
x:
	D = 20
	goto y
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = ap
	goto s
q:
	F = 20
	goto r
u:
	L = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if h == L {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+13))) = aF
E:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		c = h
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		c = h
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = h
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&28 != 4 {
		goto F
	}
	if w&32 == 0 {
		goto G
	}
	if w&64 != 0 {
		goto H
	}
	H = 28
I:
	I = b + H
J:
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aw = Fn770(m, I, av)
	a = m.M
	g = aw
	goto g
F:
	ax = Fn3363(m, b, 0, 256)
	a = m.M
	g = ax
	goto g
G:
	au = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = au
	goto J
H:
	H = 20
	goto I
e:
	aN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aO = m.G0
	q = aO - 16
	m.G0 = q
	aP = Fn1789(m, aN, q+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aQ == 0 {
		f = aP
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aR, 16788227)
	a = m.M
	f = -1
K:
	m.G0 = q + 16
	if f != -1 {
		goto L
	}
	U = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if V == U {
		W = U
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aT
M:
	if W != 0 {
		c = 0
		goto a
	}
L:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aV = m.G0
	r = aV - 16
	m.G0 = r
	aW = Fn1789(m, aU, r+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aX == 0 {
		y = aW
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aY, 16788227)
	a = m.M
	y = -1
N:
	m.G0 = r + 16
	if y != -1 {
		aZ = Fn7579(m, e, f, y, l0)
		a = m.M
		c = aZ
		goto a
	}
	X = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Y == X {
		Z = X
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a1
O:
	if Z != 0 {
		c = 0
		goto a
	}
	aa = -10000
	if !(uint32(aa) < uint32(e+aa)) {
		*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[8]))
		a4 = Fn4454(m, a3, 16933465, d)
		a = m.M
		c = a2
		goto a
	}
	ab = -13
	if !(uint32(ab) < uint32(f+ab)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[8]))
		a7 = Fn4454(m, a6, 16933496, d+16)
		a = m.M
		c = a5
		goto a
	}
	if e&3 != 0 {
		goto h
	}
	if f != 2 {
		goto h
	}
	ac = e & 65535
	a8 = base.I32_rem_u_s(ac, int32(400))
	ad = 29
	a9 = base.I32_rem_u_s(ac, int32(100))
	if a9 != 0 {
		z = ad
		goto i
	}
	if a8 == 0 {
		z = ad
		goto i
	}
h:
	ba = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[132])))
	z = ba
i:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = Fn4454(m, bc, 16874031, d+32)
	a = m.M
	c = bb
	goto a
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		H = 19619644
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
	aS = Fn7668(m, l0, b, H)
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
	ah = Fn4625(m, N, d, l2, h, 19899324, h, 5, h, h, G)
	a = m.M
	if ah == h {
		c = h
		goto a
	}
	f = ah
	u = O
l:
	r = 19619644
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
	bM = Fn7583(m, aL, aI, aM, aK, aH, aJ, l0)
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
	a4 = Fn4492(m)
	a = m.M
	e = 0
g:
	if e != 0 {
		goto v
	}
	K = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[133]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ad == K {
		ae = K
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = bb
w:
	bc = Fn4470(m, ae, a9)
	a = m.M
	if bc == 0 {
		c = K
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, be, 16998967)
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
	L = Fn7668(m, l0, e, H)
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
	Fn2323(m, e)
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
	a7 = Fn770(m, ac, a6)
	a = m.M
	e = a7
	goto g
D:
	a8 = Fn3363(m, b, 0, 256)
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
	bn = Fn1789(m, an, y+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bo == 0 {
		z = bn
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bp, 16788227)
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
	bh = Fn1789(m, ai, w+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bi == 0 {
		x = bh
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bj, 16788227)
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
	bz = Fn1789(m, ay, C+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bA == 0 {
		D = bz
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bB, 16788227)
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
	U = 19619644
X:
	bE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bF = m.G0
	F = bF - 16
	m.G0 = F
	bG = Fn1789(m, bE, F+12)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bH == 0 {
		V = bG
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bI, 16788227)
	a = m.M
	V = -1
Y:
	m.G0 = F + 16
	if V == -1 {
		goto Z
	}
	bJ = Fn7583(m, g, i, s, E, U, V, l0)
	a = m.M
	c = bJ
	goto a
Q:
	bs = m.G0
	A = bs - 16
	m.G0 = A
	bt = Fn1789(m, at, A+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bu == 0 {
		B = bt
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bv, 16788227)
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
func Fn8168(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, e, c, au, av, aw, ax, Y, C, f, ay, az, aA, aB, Z int32
	var D, g, aC, aD, aE, aF, aa, E, h, aG, aH, aI, aJ, ab, F, i int32
	var aK, aL, aM, aN, ac, G, j, aO, aP, aQ, aR, ad, H, k, aS, aT int32
	var aU, aV, ae, I, l, aW, aX, aY, aZ, af, J, n, a0, a1, a2, a3 int32
	var ag, K, o, a4, a5, a6, a7, ah, L, p, a8, a9, ba, bb, ai, N int32
	var q, bc, bd, be, bf, aj, O, r, bg, bh, bi, bj, ak, P, s, bk int32
	var bl, bm, bn, al, Q, t, bo, bp, bq, br, am, R, u, bs, bt, bu int32
	var bv, an, S, v, bw, bx, by, bz, ao, T, w, bA, bB, bC, bD, ap int32
	var U, x, bE, bF, bG, bH, aq, V, y, bI, bJ, bK, bL, ar, W, z int32
	var bM, bN, bO, bP, as, X, A, bQ, bR, bS, bT, at, bU, b int32
	B = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2882(m, B, 19912100, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	c = -1
	if e == 0 {
		b = c
		goto a
	}
	au = Fn2836(m, e)
	a = m.M
	if au != 0 {
		goto b
	}
	av = Fn2928(m, e)
	a = m.M
	if 0 <= av {
		goto b
	}
	Y = -1
x:
	if Y < 0 {
		b = c
		goto a
	}
	C = 0
	f = Fn2882(m, C, 19912120, C, l0, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	if f == 0 {
		b = c
		goto a
	}
	ay = Fn2836(m, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = Fn2928(m, f)
	a = m.M
	if 0 <= az {
		goto c
	}
	Z = -1
y:
	if Z < 0 {
		b = c
		goto a
	}
	D = 0
	g = Fn2882(m, D, 19912140, D, l0, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		b = c
		goto a
	}
	aC = Fn2836(m, g)
	a = m.M
	if aC != 0 {
		goto d
	}
	aD = Fn2928(m, g)
	a = m.M
	if 0 <= aD {
		goto d
	}
	aa = -1
z:
	if aa < 0 {
		b = c
		goto a
	}
	E = 0
	h = Fn2882(m, E, 19912160, E, l0, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	if h == 0 {
		b = c
		goto a
	}
	aG = Fn2836(m, h)
	a = m.M
	if aG != 0 {
		goto e
	}
	aH = Fn2928(m, h)
	a = m.M
	if 0 <= aH {
		goto e
	}
	ab = -1
A:
	if ab < 0 {
		b = c
		goto a
	}
	F = 0
	i = Fn2882(m, F, 19912180, F, l0, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	if i == 0 {
		b = c
		goto a
	}
	aK = Fn2836(m, i)
	a = m.M
	if aK != 0 {
		goto f
	}
	aL = Fn2928(m, i)
	a = m.M
	if 0 <= aL {
		goto f
	}
	ac = -1
B:
	if ac < 0 {
		b = c
		goto a
	}
	G = 0
	j = Fn2882(m, G, 19912200, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	aO = Fn2836(m, j)
	a = m.M
	if aO != 0 {
		goto g
	}
	aP = Fn2928(m, j)
	a = m.M
	if 0 <= aP {
		goto g
	}
	ad = -1
C:
	if ad < 0 {
		b = c
		goto a
	}
	H = 0
	k = Fn2882(m, H, 19912220, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+24))) = k
	if k == 0 {
		b = c
		goto a
	}
	aS = Fn2836(m, k)
	a = m.M
	if aS != 0 {
		goto h
	}
	aT = Fn2928(m, k)
	a = m.M
	if 0 <= aT {
		goto h
	}
	ae = -1
D:
	if ae < 0 {
		b = c
		goto a
	}
	I = 0
	l = Fn2882(m, I, 19912240, I, l0, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l
	if l == 0 {
		b = c
		goto a
	}
	aW = Fn2836(m, l)
	a = m.M
	if aW != 0 {
		goto i
	}
	aX = Fn2928(m, l)
	a = m.M
	if 0 <= aX {
		goto i
	}
	af = -1
E:
	if af < 0 {
		b = c
		goto a
	}
	J = 0
	n = Fn2882(m, J, 19912260, J, l0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	if n == 0 {
		b = c
		goto a
	}
	a0 = Fn2836(m, n)
	a = m.M
	if a0 != 0 {
		goto j
	}
	a1 = Fn2928(m, n)
	a = m.M
	if 0 <= a1 {
		goto j
	}
	ag = -1
F:
	if ag < 0 {
		b = c
		goto a
	}
	K = 0
	o = Fn2882(m, K, 19912280, K, l0, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+36))) = o
	if o == 0 {
		b = c
		goto a
	}
	a4 = Fn2836(m, o)
	a = m.M
	if a4 != 0 {
		goto k
	}
	a5 = Fn2928(m, o)
	a = m.M
	if 0 <= a5 {
		goto k
	}
	ah = -1
G:
	if ah < 0 {
		b = c
		goto a
	}
	L = 0
	p = Fn2882(m, L, 19912300, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+40))) = p
	if p == 0 {
		b = c
		goto a
	}
	a8 = Fn2836(m, p)
	a = m.M
	if a8 != 0 {
		goto l
	}
	a9 = Fn2928(m, p)
	a = m.M
	if 0 <= a9 {
		goto l
	}
	ai = -1
H:
	if ai < 0 {
		b = c
		goto a
	}
	N = 0
	q = Fn2882(m, N, 19912320, N, l0, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = q
	if q == 0 {
		b = c
		goto a
	}
	bc = Fn2836(m, q)
	a = m.M
	if bc != 0 {
		goto m
	}
	bd = Fn2928(m, q)
	a = m.M
	if 0 <= bd {
		goto m
	}
	aj = -1
I:
	if aj < 0 {
		b = c
		goto a
	}
	O = 0
	r = Fn2882(m, O, 19912340, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+48))) = r
	if r == 0 {
		b = c
		goto a
	}
	bg = Fn2836(m, r)
	a = m.M
	if bg != 0 {
		goto n
	}
	bh = Fn2928(m, r)
	a = m.M
	if 0 <= bh {
		goto n
	}
	ak = -1
J:
	if ak < 0 {
		b = c
		goto a
	}
	P = 0
	s = Fn2882(m, P, 19912360, P, l0, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	if s == 0 {
		b = c
		goto a
	}
	bk = Fn2836(m, s)
	a = m.M
	if bk != 0 {
		goto o
	}
	bl = Fn2928(m, s)
	a = m.M
	if 0 <= bl {
		goto o
	}
	al = -1
K:
	if al < 0 {
		b = c
		goto a
	}
	Q = 0
	t = Fn2882(m, Q, 19912380, Q, l0, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+56))) = t
	if t == 0 {
		b = c
		goto a
	}
	bo = Fn2836(m, t)
	a = m.M
	if bo != 0 {
		goto p
	}
	bp = Fn2928(m, t)
	a = m.M
	if 0 <= bp {
		goto p
	}
	am = -1
L:
	if am < 0 {
		b = c
		goto a
	}
	R = 0
	u = Fn2882(m, R, 19912400, R, l0, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+60))) = u
	if u == 0 {
		b = c
		goto a
	}
	bs = Fn2836(m, u)
	a = m.M
	if bs != 0 {
		goto q
	}
	bt = Fn2928(m, u)
	a = m.M
	if 0 <= bt {
		goto q
	}
	an = -1
M:
	if an < 0 {
		b = c
		goto a
	}
	S = 0
	v = Fn2882(m, S, 19912420, S, l0, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+64))) = v
	if v == 0 {
		b = c
		goto a
	}
	bw = Fn2836(m, v)
	a = m.M
	if bw != 0 {
		goto r
	}
	bx = Fn2928(m, v)
	a = m.M
	if 0 <= bx {
		goto r
	}
	ao = -1
N:
	if ao < 0 {
		b = c
		goto a
	}
	T = 0
	w = Fn2882(m, T, 19912440, T, l0, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+68))) = w
	if w == 0 {
		b = c
		goto a
	}
	bA = Fn2836(m, w)
	a = m.M
	if bA != 0 {
		goto s
	}
	bB = Fn2928(m, w)
	a = m.M
	if 0 <= bB {
		goto s
	}
	ap = -1
O:
	if ap < 0 {
		b = c
		goto a
	}
	U = 0
	x = Fn2882(m, U, 19912460, U, l0, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+72))) = x
	if x == 0 {
		b = c
		goto a
	}
	bE = Fn2836(m, x)
	a = m.M
	if bE != 0 {
		goto t
	}
	bF = Fn2928(m, x)
	a = m.M
	if 0 <= bF {
		goto t
	}
	aq = -1
P:
	if aq < 0 {
		b = c
		goto a
	}
	V = 0
	y = Fn2882(m, V, 19912480, V, l0, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+76))) = y
	if y == 0 {
		b = c
		goto a
	}
	bI = Fn2836(m, y)
	a = m.M
	if bI != 0 {
		goto u
	}
	bJ = Fn2928(m, y)
	a = m.M
	if 0 <= bJ {
		goto u
	}
	ar = -1
Q:
	if ar < 0 {
		b = c
		goto a
	}
	W = 0
	z = Fn2882(m, W, 19912500, W, l0, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+80))) = z
	if z == 0 {
		b = c
		goto a
	}
	bM = Fn2836(m, z)
	a = m.M
	if bM != 0 {
		goto v
	}
	bN = Fn2928(m, z)
	a = m.M
	if 0 <= bN {
		goto v
	}
	as = -1
R:
	if as < 0 {
		b = c
		goto a
	}
	X = 0
	A = Fn2882(m, X, 19912520, X, l0, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+84))) = A
	if A == 0 {
		b = c
		goto a
	}
	bQ = Fn2836(m, A)
	a = m.M
	if bQ != 0 {
		goto w
	}
	bR = Fn2928(m, A)
	a = m.M
	if 0 <= bR {
		goto w
	}
	at = -1
S:
	if at < 0 {
		b = c
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+80)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = 19638356
	b = 0
a:
	return b
b:
	aw = Fn2857(m, e)
	a = m.M
	ax = Fn5134(m, l0, aw, e)
	a = m.M
	Y = ax
	goto x
c:
	aA = Fn2857(m, f)
	a = m.M
	aB = Fn5134(m, l0, aA, f)
	a = m.M
	Z = aB
	goto y
d:
	aE = Fn2857(m, g)
	a = m.M
	aF = Fn5134(m, l0, aE, g)
	a = m.M
	aa = aF
	goto z
e:
	aI = Fn2857(m, h)
	a = m.M
	aJ = Fn5134(m, l0, aI, h)
	a = m.M
	ab = aJ
	goto A
f:
	aM = Fn2857(m, i)
	a = m.M
	aN = Fn5134(m, l0, aM, i)
	a = m.M
	ac = aN
	goto B
g:
	aQ = Fn2857(m, j)
	a = m.M
	aR = Fn5134(m, l0, aQ, j)
	a = m.M
	ad = aR
	goto C
h:
	aU = Fn2857(m, k)
	a = m.M
	aV = Fn5134(m, l0, aU, k)
	a = m.M
	ae = aV
	goto D
i:
	aY = Fn2857(m, l)
	a = m.M
	aZ = Fn5134(m, l0, aY, l)
	a = m.M
	af = aZ
	goto E
j:
	a2 = Fn2857(m, n)
	a = m.M
	a3 = Fn5134(m, l0, a2, n)
	a = m.M
	ag = a3
	goto F
k:
	a6 = Fn2857(m, o)
	a = m.M
	a7 = Fn5134(m, l0, a6, o)
	a = m.M
	ah = a7
	goto G
l:
	ba = Fn2857(m, p)
	a = m.M
	bb = Fn5134(m, l0, ba, p)
	a = m.M
	ai = bb
	goto H
m:
	be = Fn2857(m, q)
	a = m.M
	bf = Fn5134(m, l0, be, q)
	a = m.M
	aj = bf
	goto I
n:
	bi = Fn2857(m, r)
	a = m.M
	bj = Fn5134(m, l0, bi, r)
	a = m.M
	ak = bj
	goto J
o:
	bm = Fn2857(m, s)
	a = m.M
	bn = Fn5134(m, l0, bm, s)
	a = m.M
	al = bn
	goto K
p:
	bq = Fn2857(m, t)
	a = m.M
	br = Fn5134(m, l0, bq, t)
	a = m.M
	am = br
	goto L
q:
	bu = Fn2857(m, u)
	a = m.M
	bv = Fn5134(m, l0, bu, u)
	a = m.M
	an = bv
	goto M
r:
	by = Fn2857(m, v)
	a = m.M
	bz = Fn5134(m, l0, by, v)
	a = m.M
	ao = bz
	goto N
s:
	bC = Fn2857(m, w)
	a = m.M
	bD = Fn5134(m, l0, bC, w)
	a = m.M
	ap = bD
	goto O
t:
	bG = Fn2857(m, x)
	a = m.M
	bH = Fn5134(m, l0, bG, x)
	a = m.M
	aq = bH
	goto P
u:
	bK = Fn2857(m, y)
	a = m.M
	bL = Fn5134(m, l0, bK, y)
	a = m.M
	ar = bL
	goto Q
v:
	bO = Fn2857(m, z)
	a = m.M
	bP = Fn5134(m, l0, bO, z)
	a = m.M
	as = bP
	goto R
w:
	bS = Fn2857(m, A)
	a = m.M
	bT = Fn5134(m, l0, bS, A)
	a = m.M
	at = bT
	goto S
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, f, P, Q, b, i, r, s, R, t, S, j, T, g, u int32
	var v, w, h, k, x, U, y, z, A, B, C, V, W, X, e, D int32
	var E, l, p, Y, Z, aa, n, ab, F, ac, G, ad, o, q, H, I int32
	var J, K, L, N, ae, d int32
	c = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = Fn8517(m, P, l1, l2, Q)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	i = Fn2347(m, b)
	a = m.M
	if i != -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = c
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
a:
	m.G0 = f + 16
	return d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = 12
	S = m.G0
	j = S - 16
	m.G0 = j
	T = Fn1934(m, R, b, i, j+t)
	a = m.M
	if T != -3 {
		goto h
	}
	h = -1
	k = 0
c:
	*(*int32)(unsafe.Add(a, uint32(f+t))) = k
	m.G0 = j + 16
	if h < 1 {
		goto i
	}
	x = l0 + 40
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto e
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = ae
	goto a
e:
	Fn2323(m, b)
	a = m.M
	goto b
i:
	if -1 < h {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g == 0 {
		u = 0
		h = u
		k = u
		goto c
	}
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		h = v
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	h = v
	k = g
	goto c
j:
	C = l0 + 52
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn900(m, X, W, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	if e != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = c
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	p = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if Y&32 != 0 {
		goto l
	}
	if p == 19614240 {
		goto m
	}
	Z = Fn2866(m, p, 19614240)
	a = m.M
	if Z == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aa, 16789825)
	a = m.M
	o = -1
d:
	if -1 < o {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = c
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	goto e
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ab != 19614452 {
		goto p
	}
	if 1073741823 < n {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
r:
	ac = Fn1961(m, l, b, i, e)
	a = m.M
	o = ac
	goto d
n:
	Fn4503(m, 16937485, 2852)
	a = m.M
	o = -1
	goto d
p:
	if 1073741823 < n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
t:
	ad = Fn1962(m, l, b, i, e)
	a = m.M
	o = ad
	goto d
}
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, N, bv, p, q, O, P, Q, r, R, S, T, U, V, s int32
	var c, bw, W, bx, X, by, Y, bz, Z, bA, aa, bB, ab, bC, ac, bD int32
	var ad, bE, ae, bF, af, bG, ag, bH, ah, bI, ai, bJ, aj, bK, ak, bL int32
	var t, al, am, an, k, l, u, f, ao, ap, aq, ar, b, as, at, au int32
	var bM, av, bN, aw, bO, ax, bP, ay, bQ, az, bR, aA, bS, aB, bT, aC int32
	var bU, aD, bV, aE, bW, aF, bX, aG, bY, aH, bZ, aI, b0, aJ, aK, b1 int32
	var n, v, aL, o, w, i, x, y, aM, aN, aO, z, aP, aQ, aR, aS int32
	var aT, aU, b2, A, aV, aW, aX, aY, B, C, aZ, g, a0, a1, b3, a2 int32
	var b4, a3, b5, a4, b6, D, a5, a6, j, E, b7, a7, a8, F, a9, ba int32
	var bb, bc, bd, be, b8, G, bf, bg, bh, bi, H, I, bj, h, bk, bl int32
	var b9, bm, ca, bn, cb, bo, cc, J, bp, bq, K, L, br, cd, ce, bs int32
	var bt, bu int32
	d = l0 & 65535
	e = int32(uint32(l0) >> 16)
	N = 1
	if l2 != N {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = d + bv
	if 65520 < uint32(p) {
		goto d
	}
	q = p
e:
	O = q + e
	P = O << 16
	if 65520 < uint32(O) {
		goto f
	}
	Q = P
g:
	return Q | q
c:
	if l1 == 0 {
		bu = N
		goto h
	}
	if uint32(l2) < 16 {
		goto i
	}
	if uint32(l2) < 5552 {
		ao = l1
		ap = l2
		aq = d
		ar = e
		goto j
	}
	r = l1
	R = l2
	S = d
	T = e
k:
	U = S
	V = T
	s = 0
l:
	c = r + s
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = U + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	X = W + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	Y = X + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	Z = Y + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aa = Z + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ab = aa + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ac = ab + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	ad = ac + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	ae = ad + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	af = ae + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ag = af + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	ah = ag + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ai = ah + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aj = ai + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	ak = aj + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	t = ak + bL
	al = W + V + X + Y + Z + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + t
	am = s + 16
	if am != 5552 {
		U = t
		V = al
		s = am
		goto l
	}
	an = 65521
	k = base.I32_rem_u_s(al, an)
	l = base.I32_rem_u_s(t, an)
	u = r + 5552
	f = R + -5552
	if 5551 < uint32(f) {
		r = u
		R = f
		S = l
		T = k
		goto k
	}
	if f == 0 {
		bs = l
		bt = k
		goto m
	}
	if uint32(f) < 16 {
		w = u
		i = f
		x = l
		y = k
		goto n
	}
	ao = u
	ap = f
	aq = l
	ar = k
j:
	b = ao
	as = ap
	at = aq
	au = ar
o:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	av = at + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aw = av + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ax = aw + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	ay = ax + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	az = ay + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aA = az + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aB = aA + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aC = aB + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aD = aC + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aE = aD + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	aF = aE + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aG = aF + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aH = aG + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aI = aH + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aJ = aI + b0
	aK = 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aK))))
	n = aJ + b1
	v = av + au + aw + ax + ay + az + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + n
	aL = b + 16
	o = as + -16
	if uint32(aK) < uint32(o) {
		b = aL
		as = o
		at = n
		au = v
		goto o
	}
	if o == 0 {
		K = n
		L = v
		goto a
	}
	w = aL
	i = o
	x = n
	y = v
n:
	aM = i & 3
	if aM != 0 {
		goto p
	}
	bh = i
	bi = w
	H = x
	I = y
q:
	if uint32(i) < 4 {
		K = H
		L = I
		goto a
	}
	bj = bh
	h = bi
	bk = H
	bl = I
r:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bm = bk + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bn = bm + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bo = bn + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	J = bo + cc
	bp = J + (bo + (bn + (bm + bl)))
	bq = bj + -4
	if bq != 0 {
		bj = bq
		h = h + 4
		bk = J
		bl = bp
		goto r
	}
	K = J
	L = bp
a:
	br = 65521
	cd = base.I32_rem_u_s(L, br)
	ce = base.I32_rem_u_s(K, br)
	bs = ce
	bt = cd
m:
	bu = bt<<16 | bs
h:
	return bu
d:
	q = p + -65521
	goto e
f:
	Q = P + 983040
	goto g
p:
	a8 = i
	F = w
	a9 = x
	ba = y
	bb = aM
s:
	bc = F + 1
	bd = -1
	be = a8 + bd
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = a9 + b8
	bf = G + ba
	bg = bb + bd
	if bg != 0 {
		a8 = be
		F = bc
		a9 = G
		ba = bf
		bb = bg
		goto s
	}
	bh = be
	bi = bc
	H = G
	I = bf
	goto q
i:
	if l2 == 0 {
		j = d
		E = e
		goto b
	}
	aN = l2 & 3
	if aN != 0 {
		goto t
	}
	aX = l2
	aY = l1
	B = d
	C = e
u:
	if uint32(l2) < 4 {
		j = B
		E = C
		goto b
	}
	aZ = aX
	g = aY
	a0 = B
	a1 = C
v:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a2 = a0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	a3 = a2 + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a4 = a3 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	D = a4 + b6
	a5 = D + (a4 + (a3 + (a2 + a1)))
	a6 = aZ + -4
	if a6 != 0 {
		aZ = a6
		g = g + 4
		a0 = D
		a1 = a5
		goto v
	}
	j = D
	E = a5
b:
	b7 = base.I32_rem_u_s(E, int32(65521))
	if 65520 < uint32(j) {
		goto w
	}
	a7 = j
x:
	return b7<<16 | a7
t:
	aO = l2
	z = l1
	aP = d
	aQ = e
	aR = aN
y:
	aS = z + 1
	aT = -1
	aU = aO + aT
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = aP + b2
	aV = A + aQ
	aW = aR + aT
	if aW != 0 {
		aO = aU
		z = aS
		aP = A
		aQ = aV
		aR = aW
		goto y
	}
	aX = aU
	aY = aS
	B = A
	C = aV
	goto u
w:
	a7 = j + -65521
	goto x
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, d, B, E, aq, h, ar, r, as, at, au, i, av, s, aw int32
	var ax, t, C, R, S, T, o, q, ay, u, D, az, g, F, U, w int32
	var aA, V, G, W, H, X, aB, Y, x, Z, aC, aa, j, aD, ab, ac int32
	var ad, I, J, y, z, n, K, L, N, O, ae, aE, c, af, ag, aF int32
	var v, aG, A, ah, aH, aI, aJ, aK, aL, aM, aN, k, l, f, aO, e int32
	var aP, aQ, aR, aS, ai, aT, aU, aV, aW, aj, P, aX int32
	var aY, aZ, a0, a1, a2, a3, ak, al, am, a4, a5, a6, a7, an, Q, p int64
	var ao int64
	_, _, _, _ = at, ax, aU, aX
	ap = m.G0
	b = ap - 544
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	h = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ar = m.G0
	r = ar - 16
	m.G0 = r
	switch aq & 255 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11, 13:
		goto b
	case 12:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(r))) = 16938287
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	at = Fn9489(m, as, 17033876, r)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	i = *(*int32)(unsafe.Add(a, uint32(B+4)))
	av = m.G0
	s = av - 16
	m.G0 = s
	switch au & 255 {
	case 0:
		goto x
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
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11, 13:
		goto c
	case 12:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(s))) = 16938287
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = Fn9489(m, aw, 17033876, s)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = r + 16
	goto w
k:
	Fn8739(m, h)
	a = m.M
	goto b
v:
	Fn8828(m, h, 0, 64)
	a = m.M
	goto b
u:
	Fn8815(m, h, 0, 32)
	a = m.M
	goto b
t:
	Fn8795(m, 11, h)
	a = m.M
	goto b
s:
	Fn8795(m, 10, h)
	a = m.M
	goto b
r:
	Fn8795(m, 8, h)
	a = m.M
	goto b
q:
	Fn8795(m, 9, h)
	a = m.M
	goto b
p:
	Fn8768(m, h)
	a = m.M
	goto b
o:
	Fn8773(m, h)
	a = m.M
	goto b
n:
	Fn8759(m, h)
	a = m.M
	goto b
m:
	Fn8764(m, h)
	a = m.M
	goto b
l:
	Fn8749(m, h)
	a = m.M
	goto b
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 14 <= uint32(t) {
		goto K
	}
	switch t {
	default:
		C = 5
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		R = 2
		goto h
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10, 11:
		S = 6
		goto i
	case 12, 13:
		goto T
	}
g:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = C
	q = 64
e:
	if uint32(q) < uint32(d) {
		goto U
	}
	switch t {
	default:
	case 4, 5, 12, 13:
		u = 128
		goto f
	case 6:
		goto V
	case 7:
		goto W
	case 8:
		goto X
	case 9:
		goto Y
	}
	u = 64
f:
	if uint32(u) < uint32(d) {
		goto Z
	}
V:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+368, l0, d)
a:
	ag = 168
	base.MemoryFill(m, b+192, int32(54), ag)
	base.MemoryFill(m, b+16, int32(92), ag)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))))
	v = 0
aa:
	if uint32(v) < uint32(aF) {
		goto ab
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))))
	A = 0
ac:
	if uint32(aG) <= uint32(A) {
		goto ad
	}
	ah = b + 16 + A
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+368+A))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aJ)
	A = A + 1
	goto ac
c:
	m.G0 = s + 16
	goto J
x:
	Fn8739(m, i)
	a = m.M
	goto c
I:
	Fn8828(m, i, 0, 64)
	a = m.M
	goto c
H:
	Fn8815(m, i, 0, 32)
	a = m.M
	goto c
G:
	Fn8795(m, 11, i)
	a = m.M
	goto c
F:
	Fn8795(m, 10, i)
	a = m.M
	goto c
E:
	Fn8795(m, 8, i)
	a = m.M
	goto c
D:
	Fn8795(m, 9, i)
	a = m.M
	goto c
C:
	Fn8768(m, i)
	a = m.M
	goto c
B:
	Fn8773(m, i)
	a = m.M
	goto c
A:
	Fn8759(m, i)
	a = m.M
	goto c
z:
	Fn8764(m, i)
	a = m.M
	goto c
y:
	Fn8749(m, i)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 175
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	aW = m.G0
	aj = 16
	P = aW - aj
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aX = Fn9572(m, aV, 17033876, b)
	a = m.M
	m.G0 = P + aj
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	if t&14 == 12 {
		goto ae
	}
	T = 64
af:
	o = S
	q = T
	goto e
T:
	S = 7
	goto i
h:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = R
	q = 128
	goto e
O:
	R = 3
	goto h
L:
	C = 4
	goto g
S:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 11
	q = 72
	goto e
R:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 10
	q = 104
	goto e
Q:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 8
	q = 136
	goto e
P:
	base.MemoryFill(m, b+368, int32(0), int32(168))
	o = 9
	q = 144
	goto e
N:
	C = 1
	goto g
M:
	C = 0
	goto g
ae:
	T = 128
	goto af
Z:
	switch t {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 11, 13:
		goto a
	case 12:
		goto aq
	}
	D = 0
	az = m.G0
	g = az - 144
	m.G0 = g
	aY = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(g))) = aZ
	F = 6
	U = int32(uint32(d) >> (uint(F) % 32))
	w = d & 63
	aA = base.B2i32(w == D)
	V = U - aA&base.B2i32(U != D)
	Fn8741(m, g, l0, V)
	a = m.M
	G = V << (uint(F) % 32)
	W = l0 + G
	H = d - G
	Fn8741(m, g, W, int32(uint32(H)>>(uint(F)%32)))
	a = m.M
	base.MemoryFill(m, g+16, D, int32(128))
	if w == D {
		goto ar
	}
	base.MemoryCopy(m, g+16, W+H&-64, w)
ar:
	X = g + 16 + w
	aB = 128
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aB)
	Y = X + 1
	x = (55 - d) & 63
	if x == 0 {
		goto j
	}
	if x == 0 {
		goto j
	}
	base.MemoryFill(m, Y, int32(0), x)
j:
	*(*int64)(unsafe.Add(a, uint32(Y+x))) = (base.I64_extend_i32_u(H) + base.I64_extend_i32_u(G)) << 3
	Fn8741(m, g, g+16, int32(uint32(w+x+9)>>6))
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+368))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+376))) = a1
	m.G0 = g + 144
	goto a
U:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))))
	u = ay
	goto f
Y:
	u = 72
	goto f
X:
	u = 104
	goto f
W:
	u = 136
	goto f
aq:
	af = 0
	Fn8839(m, b+368, 64, l0, d, af, af)
	a = m.M
	goto a
ap:
	ae = 0
	aE = m.G0
	c = aE - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 1541459225
	ak = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ak
	al = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = al
	am = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1795745351
	Fn8827(m, c, c+64, ae, ae, d, l0)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = a7
	base.MemoryCopy(m, b+368, c+128, int32(32))
	Fn8841(m, c+128, 32)
	a = m.M
	an = 64
	Fn8841(m, c, an)
	a = m.M
	Fn8841(m, c+64, an)
	a = m.M
	m.G0 = c + 160
	goto a
ao:
	Fn8814(m, b+368, l0, d)
	a = m.M
	goto a
an:
	Fn8813(m, b+368, l0, d)
	a = m.M
	goto a
am:
	Fn8812(m, b+368, l0, d)
	a = m.M
	goto a
al:
	Fn8811(m, b+368, l0, d)
	a = m.M
	goto a
ak:
	Fn8792(m, b+368, l0, d)
	a = m.M
	goto a
aj:
	Fn8794(m, b+368, l0, d)
	a = m.M
	goto a
ai:
	Fn8783(m, b+368, l0, d)
	a = m.M
	goto a
ah:
	Fn8785(m, b+368, l0, d)
	a = m.M
	goto a
ag:
	Z = 0
	aC = m.G0
	aa = 32
	j = aC - aa
	m.G0 = j
	aD = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aD
	a2 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(j))) = a3
	ab = 6
	ac = int32(uint32(d) >> (uint(ab) % 32))
	ad = ac - base.B2i32(d&63 == Z)&base.B2i32(ac != Z)
	Fn8751(m, j, l0, ad)
	a = m.M
	I = ad << (uint(ab) % 32)
	Fn8752(m, j, base.I64_extend_i32_u(I), l0+I, d-I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	y = 16
	z = -16711936
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b+368))) = int32(uint32((J^base.I32_rotr(J, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(J, n)
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = int32(uint32((K^base.I32_rotr(K, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(K, n)
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = int32(uint32((L^base.I32_rotr(L, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(L, n)
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = int32(uint32((N^base.I32_rotr(N, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(N, n)
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b+384))) = int32(uint32((O^base.I32_rotr(O, y))&z)>>(uint(n)%32)) ^ base.I32_rotr(O, n)
	m.G0 = j + aa
	goto a
ad:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	k = *(*int32)(unsafe.Add(a, uint32(B+4)))
	Q = 0
	l = b + 16
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))))
	aO = m.G0
	e = aO - 176
	m.G0 = e
	switch aN & 255 {
	case 0:
		goto as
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
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	case 11, 13:
		goto d
	case 12:
		goto aD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938287
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	aU = Fn9489(m, aT, 17033876, e)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+368+v))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+192+v))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(l1+v))) = uint8(aM)
	v = v + 1
	goto aa
aE:
	m.G0 = b + 544
	return
d:
	m.G0 = e + 176
	goto aE
as:
	Fn8741(m, k, l, int32(uint32(f)>>6))
	a = m.M
	goto d
aD:
	ai = e + 48
	base.MemoryFill(m, ai, int32(0), int32(128))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	Fn8829(m, f&-128, ai, k, e+16, l, int32(uint32(f)>>7))
	a = m.M
	goto d
aC:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = p
	Fn8816(m, f&-64, e+48, k, Q, l, int32(uint32(f)>>6))
	a = m.M
	goto d
aB:
	aS = base.I32_div_u_s(f, int32(72))
	Fn8796(m, 11, k, l, aS)
	a = m.M
	goto d
aA:
	aR = base.I32_div_u_s(f, int32(104))
	Fn8796(m, 10, k, l, aR)
	a = m.M
	goto d
az:
	aQ = base.I32_div_u_s(f, int32(136))
	Fn8796(m, 8, k, l, aQ)
	a = m.M
	goto d
ay:
	aP = base.I32_div_u_s(f, int32(144))
	Fn8796(m, 9, k, l, aP)
	a = m.M
	goto d
ax:
	Fn8769(m, f&-128, l, k)
	a = m.M
	goto d
aw:
	Fn8774(m, f&-128, l, k)
	a = m.M
	goto d
av:
	Fn8760(m, f&-64, l, k)
	a = m.M
	goto d
au:
	Fn8765(m, f&-64, l, k)
	a = m.M
	goto d
at:
	Fn8751(m, k, l, int32(uint32(f)>>6))
	a = m.M
	goto d
}
func Fn8879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ap, cC, N, cD, cE, O, aq, cF, b, t, ar, as, P, u, v int32
	var w, at, n, cG, cH, au, av, cI, aw, cJ, cK, c, x, ax, ay, Q int32
	var y, z, A, az, o, cL, cM, aA, aB, cN, aC, B, aD, R, aE, S int32
	var aF, aG, T, U, V, W, aH, X, h, Y, p, aI, aJ, aK, aL, C int32
	var D, aM, aN, cO, aO, cP, cQ, Z, aP, aQ, aa, aR, aS, q, cR, aT int32
	var aU, i, cS, ab, f, j, E, aV, aW, aX, aY, ac, cT, aZ, a0, ad int32
	var cU, cV, d, F, a1, a2, ae, G, H, I, a3, r, cW, cX, a4, a5 int32
	var cY, a6, a7, a8, a9, cZ, af, ag, ah, ba, bb, bc, bd, c0, be, c1 int32
	var c2, c3, ai, bf, bg, bh, g, bi, bj, c4, bk, c5, bl, aj, c6, c7 int32
	var c8, bm, e, c9, da, db, ak, dc, bn, al, am, an, bo, bp, ao, dd int32
	var s, de, df, dg, bq, dh, br, di, bs, dj, bt, dk, dl, k int32
	var bu, bv, dm, dn, do, bw, bx, by, bz, bA, bB, dp, bC, bD, J, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dq, bR, bS, dr int64
	var ds, dt, bT, bU, bV, bW, bX, bY, du, bZ, b0, K, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, dv, ce, cf, dw, dx, dy, cg int64
	var ch, ci, cj, ck, cl, dz, cm, cn, L, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, dA, cB int64
	_, _, _, _ = cG, cL, cW, da
	l = Fn9540(m, l2)
	a = m.M
	ap = l1 + 8
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cC != 0 {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	return 0
a:
	return k
b:
	de = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	df = Fn8870(m, de, l3, 8331)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = s << 2
	*(*int32)(unsafe.Add(a, uint32(dg+bq))) = df
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(dh+bq)))
	if br != 0 {
		goto i
	}
	return 0
g:
	cK = m.G0
	c = cK - 64
	m.G0 = c
	x = l0
j:
	ax = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if ax != 0 {
		x = ax
		goto j
	}
	bR = *(*int64)(unsafe.Add(a, uint32(x+536)))
	bS = *(*int64)(unsafe.Add(a, uint32(x+544)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ay = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bS ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR ^ 8317987319222330741
	Q = l2 + l
	y = c + 48
	z = l2
k:
	if uint32(Q) <= uint32(z) {
		goto d
	}
	A = z
	az = Q - z
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cL = base.B2i32(uint32(y) <= uint32(o))
	if uint32(y) <= uint32(o) {
		aC = A
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o + aA
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cM)
	aB = az + -1
	if aB != 0 {
		A = A + aA
		az = aB
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(cN) < uint32(y) {
		goto d
	}
	aC = Q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	dr = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dr + 8
	ds = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bU = dt ^ bT
	bV = ds + bU
	bW = 16
	bX = bV ^ base.I64_rotl(bU, bW)
	bY = 21
	du = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b0 = du + bZ
	K = 32
	b1 = bX + base.I64_rotl(b0, K)
	b2 = base.I64_rotl(bX, bY) ^ b1
	b3 = 13
	b4 = b0 ^ base.I64_rotl(bZ, b3)
	b5 = bV + b4
	b6 = b2 + base.I64_rotl(b5, K)
	b7 = 17
	b8 = b5 ^ base.I64_rotl(b4, b7)
	b9 = b1 + b8
	ca = b9 ^ base.I64_rotl(b8, b3)
	cb = b6 + ca
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cb ^ base.I64_rotl(ca, b7)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(cb, K)
	cc = b6 ^ base.I64_rotl(b2, bW)
	cd = cc + base.I64_rotl(b9, K)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_rotl(cc, bY) ^ cd
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ bT
	if uint32(y) <= uint32(o) {
		z = aC
		goto k
	}
d:
	dv = Fn8981(m, c+8)
	a = m.M
	m.G0 = c + 64
	B = base.I32_wrap_i64(dv)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	aE = R + -1
	S = B & aE
	aF = *(*int32)(unsafe.Add(a, uint32(aD+S<<2)))
	if aF == 0 {
		aS = S
		goto n
	}
	aG = 0
	T = S
	U = aG
	V = aF
o:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if l != 0 {
		goto p
	}
	aO = 0
q:
	if aO != 0 {
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(W+l))))
	if cP == 0 {
		k = V
		goto a
	}
r:
	if U&255 != 0 {
		Z = U
		goto s
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	Z = int32(uint32(B&(aG-R))>>(uint(cQ+-1)%32))&int32(uint32(aE)>>2) | 1
s:
	aP = Z & 255
	if uint32(T) < uint32(aP) {
		goto t
	}
	aQ = 0
u:
	aa = aQ + (T - aP)
	aR = *(*int32)(unsafe.Add(a, uint32(aD+aa<<2)))
	if aR != 0 {
		T = aa
		U = Z
		V = aR
		goto o
	}
	aS = aa
n:
	q = 0
	if l3 == q {
		k = q
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if int32(uint32(cR)>>(uint(aT+-1)%32)) == 0 {
		s = aS
		goto b
	}
	aU = aT + 1
	i = aU & 255
	if 31 < uint32(i) {
		k = q
		goto a
	}
	if 29 < uint32(i) {
		k = q
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = int32(4) << (uint(i) % 32)
	f = Fn8870(m, cS, ab, 8300)
	a = m.M
	if f == 0 {
		k = q
		goto a
	}
	j = int32(1) << (uint(i) % 32)
	if ab == 0 {
		goto v
	}
	base.MemoryFill(m, f, int32(0), ab)
v:
	E = int32(int64(j) + int64(int32(-1)))
	aV = l1 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto w
	}
	aX = 0
	aY = aW
	ac = aX
x:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = ac << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(cT+aZ)))
	if a0 == 0 {
		ai = aY
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	cU = Fn9540(m, ad)
	a = m.M
	cV = m.G0
	d = cV - 64
	m.G0 = d
	F = l0
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(F+516)))
	if a1 != 0 {
		F = a1
		goto z
	}
	ce = *(*int64)(unsafe.Add(a, uint32(F+536)))
	cf = *(*int64)(unsafe.Add(a, uint32(F+544)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	a2 = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ce ^ 8317987319222330741
	ae = ad + cU
	G = d + 48
	H = ad
A:
	if uint32(ae) <= uint32(H) {
		goto e
	}
	I = H
	a3 = ae - H
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cW = base.B2i32(uint32(G) <= uint32(r))
	if uint32(G) <= uint32(r) {
		a6 = I
		goto C
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r + a4
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cX)
	a5 = a3 + -1
	if a5 != 0 {
		I = I + a4
		a3 = a5
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(cY) < uint32(G) {
		goto e
	}
	a6 = ae
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	dw = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dw + 8
	dx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ch = dy ^ cg
	ci = dx + ch
	cj = 16
	ck = ci ^ base.I64_rotl(ch, cj)
	cl = 21
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cn = dz + cm
	L = 32
	co = ck + base.I64_rotl(cn, L)
	cp = base.I64_rotl(ck, cl) ^ co
	cq = 13
	cr = cn ^ base.I64_rotl(cm, cq)
	cs = ci + cr
	ct = cp + base.I64_rotl(cs, L)
	cu = 17
	cv = cs ^ base.I64_rotl(cr, cu)
	cw = co + cv
	cx = cw ^ base.I64_rotl(cv, cq)
	cy = ct + cx
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cy ^ base.I64_rotl(cx, cu)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(cy, L)
	cz = ct ^ base.I64_rotl(cp, cj)
	cA = cz + base.I64_rotl(cw, L)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_rotl(cz, cl) ^ cA
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA ^ cg
	if uint32(G) <= uint32(r) {
		H = a6
		goto A
	}
e:
	dA = Fn8981(m, d+8)
	a = m.M
	m.G0 = d + 64
	a7 = base.I32_wrap_i64(dA)
	a8 = a7 & E
	a9 = f + a8<<2
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cZ == 0 {
		be = a9
		goto D
	}
	af = a8
	ag = 0
E:
	if ag&255 != 0 {
		goto F
	}
	ah = int32(uint32(a7&(aX-j))>>(uint(i+-1)%32))&int32(uint32(E)>>2) | 1
G:
	ba = ah & 255
	if uint32(af) < uint32(ba) {
		goto H
	}
	bb = 0
I:
	bc = bb + (af - ba)
	bd = f + bc<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c0 != 0 {
		af = bc
		ag = ah
		goto E
	}
	be = bd
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+aZ)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ai = c3
y:
	bf = ac + 1
	if uint32(bf) < uint32(ai) {
		aY = ai
		ac = bf
		goto x
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	g = bh
K:
	bi = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if bi != 0 {
		g = bi
		goto K
	}
	bj = g + 592
	c4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bg + -8
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c5 + 8
	aj = c4 - bl
	*(*int32)(unsafe.Add(a, uint32(bj))) = aj
	c6 = *(*int32)(unsafe.Add(a, uint32(g+600)))
	if !(uint32(c6) < 2) {
		c7 = *(*int32)(unsafe.Add(a, uint32(g+596)))
		c8 = m.G0
		bm = 48
		e = c8 - bm
		m.G0 = e
		cB = *(*int64)(unsafe.Add(a, uint32(g+560)))
		*(*int32)(unsafe.Add(a, uint32(e+40))) = 8317
		*(*int32)(unsafe.Add(a, uint32(e+28))) = c7
		*(*int32)(unsafe.Add(a, uint32(e+24))) = aj
		*(*int32)(unsafe.Add(a, uint32(e+20))) = bl
		*(*int32)(unsafe.Add(a, uint32(e+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aj), base.F32_convert_i64_u(cB)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cB
		*(*int32)(unsafe.Add(a, uint32(e))) = g
		c9 = *(*int32)(unsafe.Add(a, _consts[46]))
		da = Fn9489(m, c9, 17037889, e)
		a = m.M
		m.G0 = e + bm
	}
	db = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	m.T0[db].(func(*base.Module, int32))(m, bk)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = j
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(aU)
	ak = E & B
	dc = *(*int32)(unsafe.Add(a, uint32(f+ak<<2)))
	if dc == 0 {
		s = ak
		goto b
	}
	bn = 0
	al = ak
	am = bn
L:
	if am&255 != 0 {
		goto M
	}
	an = int32(uint32(B&(bn-j))>>(uint(i+-1)%32))&int32(uint32(E)>>2) | 1
N:
	bo = an & 255
	if uint32(al) < uint32(bo) {
		goto O
	}
	bp = 0
P:
	ao = bp + (al - bo)
	dd = *(*int32)(unsafe.Add(a, uint32(f+ao<<2)))
	if dd != 0 {
		al = ao
		am = an
		goto L
	}
	s = ao
	goto b
h:
	N = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(N))) = 64
	cD = 6
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	O = Fn8870(m, cE, 256, 8260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	if O == 0 {
		aq = 0
		*(*int32)(unsafe.Add(a, uint32(N))) = aq
		return aq
	}
	base.MemoryFill(m, O, int32(0), int32(256))
	cF = m.G0
	b = cF - 64
	m.G0 = b
	t = l0
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(t+516)))
	if ar != 0 {
		t = ar
		goto Q
	}
	bu = *(*int64)(unsafe.Add(a, uint32(t+536)))
	bv = *(*int64)(unsafe.Add(a, uint32(t+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	as = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu ^ 8317987319222330741
	P = l2 + l
	u = b + 48
	v = l2
R:
	if uint32(P) <= uint32(v) {
		goto f
	}
	w = v
	at = P - v
S:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cG = base.B2i32(uint32(u) <= uint32(n))
	if uint32(u) <= uint32(n) {
		aw = w
		goto T
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + au
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cH)
	av = at + -1
	if av != 0 {
		w = w + au
		at = av
		goto S
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cI) < uint32(u) {
		goto f
	}
	aw = P
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm + 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	do = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bx = do ^ bw
	by = dn + bx
	bz = 16
	bA = by ^ base.I64_rotl(bx, bz)
	bB = 21
	dp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bD = dp + bC
	J = 32
	bE = bA + base.I64_rotl(bD, J)
	bF = base.I64_rotl(bA, bB) ^ bE
	bG = 13
	bH = bD ^ base.I64_rotl(bC, bG)
	bI = by + bH
	bJ = bF + base.I64_rotl(bI, J)
	bK = 17
	bL = bI ^ base.I64_rotl(bH, bK)
	bM = bE + bL
	bN = bM ^ base.I64_rotl(bL, bG)
	bO = bJ + bN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO ^ base.I64_rotl(bN, bK)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bO, J)
	bP = bJ ^ base.I64_rotl(bF, bz)
	bQ = bP + base.I64_rotl(bM, J)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(bP, bB) ^ bQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ ^ bw
	if uint32(u) <= uint32(n) {
		v = aw
		goto R
	}
f:
	dq = Fn8981(m, b+8)
	a = m.M
	m.G0 = b + 64
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	s = base.I32_wrap_i64(dq) & (cJ + -1)
	goto b
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH != 0 {
		goto U
	}
	aM = W
	aN = 0
V:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aO = aN - cO
	goto q
U:
	X = l2 + 1
	h = W
	Y = l + -1
	p = aH
W:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p&255 != aI {
		C = h
		D = p
		goto c
	}
	if aI == 0 {
		C = h
		D = p
		goto c
	}
	if Y == 0 {
		C = h
		D = p
		goto c
	}
	aJ = 1
	aK = h + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aL != 0 {
		X = X + aJ
		h = aK
		Y = Y + -1
		p = aL
		goto W
	}
	C = aK
	D = 0
c:
	aM = C
	aN = D & 255
	goto V
t:
	aQ = R
	goto u
F:
	ah = ag
	goto G
H:
	bb = j
	goto I
M:
	an = am
	goto N
O:
	bp = j
	goto P
i:
	if l3 == 0 {
		goto X
	}
	base.MemoryFill(m, br, int32(0), l3)
X:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = di + s<<2
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = l2
	bt = l1 + 12
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dk + 1
	dl = *(*int32)(unsafe.Add(a, uint32(bs)))
	k = dl
	goto a
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, E, F, am, r, G, H, I, J, f, k, K, an, i int32
	var j, ao, s, L, N, ap, t, c, O, P, Q, aq, R, S, T, U int32
	var V, W, ar, as, e, g, X, at, au, av, h, Y, Z, aw, u, ax int32
	var ay, v, az, w, l, x, aa, aA, y, ab, n, aB, ac, aC, o, z int32
	var aD, aE, ad, aF, d int32
	var ae, af, ag, A, ah, aG, B, p, C, q int64
	var ai, aH, aj, ak float32
	_, _, _ = aq, av, az
	al = m.G0
	b = al - 48
	m.G0 = b
	D = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	E = l0 + 164
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	r = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, l1, l2, b+40)
	a = m.M
	G = l0 + 312
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if 1 <= r {
		goto e
	}
	o = r
	z = l1
f:
	if o == 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if aD&255 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	d = 0
a:
	m.G0 = b + 48
	return d
e:
	I = l1
	J = r
	f = H
	k = l1
g:
	switch J + -12 {
	case 0:
		goto h
	default:
		l = f
		x = k
	case 2:
		goto i
	case 17:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, l, l2, b+40)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if y < 1 {
		o = y
		z = x
		goto f
	}
	I = l
	J = y
	f = ab
	k = x
	goto g
c:
	if n == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if aB&255 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	d = 0
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	l = w
	x = w
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	d = 2
	goto a
i:
	c = l0
	O = -1
m:
	P = O + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if Q != 0 {
		c = Q
		O = P
		goto m
	}
	aq = base.B2i32(l0 == c)
	if l0 == c {
		goto n
	}
	R = 568
o:
	ae = *(*int64)(unsafe.Add(a, uint32(c+R)))
	S = f - k
	af = base.I64_extend_i32_s(S)
	if uint64(af^-1) < uint64(ae) {
		goto p
	}
	T = c + 560
	U = c + 568
	if l0 == c {
		goto q
	}
	V = U
r:
	*(*int64)(unsafe.Add(a, uint32(V))) = ae + af
	ag = *(*int64)(unsafe.Add(a, uint32(U)))
	A = *(*int64)(unsafe.Add(a, uint32(T)))
	ah = ag + A
	if A == 0 {
		goto s
	}
	ai = base.F32_div(base.F32_convert_i64_u(ah), base.F32_convert_i64_u(A))
t:
	aG = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(ah) < uint64(aG) {
		W = 0
		goto u
	}
	aH = *(*float32)(unsafe.Add(a, uint32(c+580)))
	W = base.F32_le(ai, aH) ^ 1
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(ar) < 2 {
		goto v
	}
	as = m.G0
	e = as - 48
	m.G0 = e
	g = c
w:
	X = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if X != 0 {
		g = X
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if at == 0 {
		goto x
	}
	B = *(*int64)(unsafe.Add(a, uint32(g+568)))
	p = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if p == 0 {
		goto y
	}
	aj = base.F32_div(base.F32_convert_i64_u(B+p), base.F32_convert_i64_u(p))
z:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(aj)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	av = Fn9489(m, au, 16832426, e)
	a = m.M
x:
	m.G0 = e + 48
	Fn8973(m, c, P, k, f, S, 5357, 0)
	a = m.M
v:
	if W == 0 {
		goto l
	}
p:
	h = l0
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h+516)))
	if Y != 0 {
		h = Y
		goto A
	}
	Z = 43
	aw = *(*int32)(unsafe.Add(a, uint32(h+576)))
	if aw == 0 {
		d = Z
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(h+568)))
	q = *(*int64)(unsafe.Add(a, uint32(h+560)))
	if q == 0 {
		goto B
	}
	ak = base.F32_div(base.F32_convert_i64_u(C+q), base.F32_convert_i64_u(q))
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(ak)
	u = 16
	*(*int64)(unsafe.Add(a, uint32(b+u))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	ay = m.G0
	v = ay - u
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b
	az = Fn9572(m, ax, 16832426, b)
	a = m.M
	m.G0 = v + u
	d = Z
	goto a
h:
	K = Fn8956(m, l0, 0, I, f)
	a = m.M
	if K != 0 {
		d = K
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if an == 2 {
		d = 35
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4468
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	s = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, i, l2, b+44)
	a = m.M
	if s < 1 {
		n = s
		goto c
	}
	L = s
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L == 29 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	t = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, N, l2, b+44)
	a = m.M
	if t < 1 {
		n = t
		goto c
	}
	L = t
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	d = 2
	goto a
n:
	R = 560
	goto o
q:
	V = T
	goto r
s:
	ai = base.F32_div(base.F32_convert_i64_u(ag+22), float32(22))
	goto t
y:
	aj = base.F32_div(base.F32_convert_i64_u(B+22), float32(22))
	goto z
B:
	ak = base.F32_div(base.F32_convert_i64_u(C+22), float32(22))
	goto C
d:
	if !(-3 < n) {
		ac = 0
		aC = Fn8962(m, l0, j, i, l2, ac, ac)
		a = m.M
		d = aC
		goto a
	}
	d = 4 - n
	goto a
b:
	if !(uint32(o+2) < 3) {
		aE = *(*int32)(unsafe.Add(a, uint32(l0+164)))
		ad = 0
		aF = Fn8962(m, l0, aE, z, l2, ad, ad)
		a = m.M
		d = aF
		goto a
	}
	d = 4 - o
	goto a
}
func Fn8983(m *base.Module, l0 int32) int32 {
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
	ab = Fn8878(m, D)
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
	an = Fn8878(m, c)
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
	ai = Fn8878(m, D)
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
	aG = Fn8878(m, c)
	a = m.M
	if aG != 0 {
		goto v
	}
	return 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	j = Fn9540(m, O)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(j) <= uint32(aq-P) {
		goto x
	}
	ar = Fn8878(m, c)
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
	au = Fn8878(m, c)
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
	aB = Fn8878(m, c)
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
	aN = Fn8878(m, c)
	a = m.M
	if aN != 0 {
		goto D
	}
	return 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	l = Fn9540(m, W)
	a = m.M
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l) <= uint32(aJ-X) {
		goto F
	}
	aK = Fn8878(m, c)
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
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aC, i, O, P, c, aD, d, aE, e, aF, b, Q, R, f, q, r int32
	var s, t, aG, S, l, T, U, V, W, X, aH, aI, u, Y, v, Z int32
	var g, w, x, y, z, A, aJ, aa, n, ab, ac, ad, ae, af, aK, aL int32
	var B, ag, C, ah, h, D, E, F, G, H, aM, ai, o, aj, ak, al int32
	var am, an, aN, aO, I, ao, k, aP, p, J, ap, aQ, aq, K, L, ar int32
	var as, at, au, j, N, av, aR, aw, aS, ax, aT, ay, aU, az, aV, aW int32
	var aA, aB int32
	aC = m.G0
	i = aC - 4112
	m.G0 = i
	O = -1
	if O < l0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 28
	aB = O
g:
	m.G0 = i + 4112
	return aB
f:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	if l2 != 0 {
		goto h
	}
	c = i + 12
i:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != 0 {
		goto j
	}
	d = i + 12
k:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if l3 != 0 {
		goto l
	}
	e = i + 12
m:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	b = i - ((aD+aE+aF)<<3+15)&-16
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q == 0 {
		v = P
		goto n
	}
	R = 0
	f = R
	q = R
o:
	r = *(*int32)(unsafe.Add(a, uint32(d+4+q<<2)))
	if l0 <= r {
		u = f
		goto p
	}
	if f != 0 {
		goto q
	}
	l = 0
r:
	if l != f {
		V = f
		W = l
		goto s
	}
	T = l
t:
	U = b + f<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	V = f + 1
	W = T
s:
	X = b + W<<3
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	aI = aH | 1
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(aI)
	u = V
p:
	Y = q + 1
	if Y != Q {
		f = u
		q = Y
		goto o
	}
	v = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		C = v
		goto u
	}
	g = v
	w = 0
v:
	x = *(*int32)(unsafe.Add(a, uint32(c+4+w<<2)))
	if l0 <= x {
		B = g
		goto w
	}
	y = 0
	if g == y {
		n = y
		goto a
	}
	z = b
	A = y
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == x {
		n = A
		goto a
	}
	aa = A + 1
	if g != aa {
		z = z + 8
		A = aa
		goto x
	}
	ab = g
y:
	ac = b + g<<3
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = g + 1
	ae = ab
z:
	af = b + ae<<3
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	aL = aK | 2
	*(*uint16)(unsafe.Add(a, uint32(af)+4)) = uint16(aL)
	B = ad
w:
	ag = w + 1
	if ag != Z {
		g = B
		w = ag
		goto v
	}
	C = B
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		k = C
		goto A
	}
	h = C
	D = 0
B:
	E = *(*int32)(unsafe.Add(a, uint32(e+4+D<<2)))
	if l0 <= E {
		I = h
		goto C
	}
	F = 0
	if h == F {
		o = F
		goto b
	}
	G = b
	H = F
D:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if aM == E {
		o = H
		goto b
	}
	ai = H + 1
	if h != ai {
		G = G + 8
		H = ai
		goto D
	}
	aj = h
E:
	ak = b + h<<3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	al = h + 1
	am = aj
F:
	an = b + am<<3
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	aO = aN | 512
	*(*uint16)(unsafe.Add(a, uint32(an)+4)) = uint16(aO)
	I = al
C:
	ao = D + 1
	if ao != ah {
		h = I
		D = ao
		goto B
	}
	k = I
A:
	aP = Fn9291(m, b, k, l4, l5)
	a = m.M
	if aP < 0 {
		goto c
	}
	if k == 0 {
		goto G
	}
	J = b + 6
	ap = k
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if aQ&64 != 0 {
		goto I
	}
	aq = ap + -1
	if aq == 0 {
		goto J
	}
	J = J + 8
	ap = aq
	goto H
h:
	c = l2
	goto i
j:
	d = l1
	goto k
l:
	e = l3
	goto m
q:
	s = b
	t = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if aG == r {
		l = t
		goto r
	}
	S = t + 1
	if f != S {
		s = s + 8
		t = S
		goto K
	}
	T = f
	goto t
a:
	if n != g {
		ad = g
		ae = n
		goto z
	}
	ab = n
	goto y
b:
	if o != h {
		al = h
		am = o
		goto F
	}
	aj = o
	goto E
d:
	aB = aA
	goto g
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = aV + aW + az
	goto d
J:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = i + 16
	if l3 != 0 {
		goto L
	}
	ar = L
M:
	if l2 != 0 {
		goto N
	}
	as = L
O:
	if l1 != 0 {
		goto P
	}
	at = L
Q:
	au = k
	j = b
R:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	if N&1 == 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(at+av<<2))) = aR
S:
	if N&2 == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(as+aw<<2))) = aS
T:
	if N&512 == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ar+ax<<2))) = aT
U:
	ay = au + -1
	if ay != 0 {
		au = ay
		j = j + 8
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	az = aU
	goto e
c:
	aA = -1
	goto d
G:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	az = p
	goto e
I:
	*(*int32)(unsafe.Add(a, _consts[103])) = 8
	goto c
L:
	ar = l3 + 4
	goto M
N:
	as = l2 + 4
	goto O
P:
	at = l1 + 4
	goto Q
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, q, c, b, o, ab, ac, ad, B, ae, af, ag, p, j, C int32
	var f, r, ah, ai, k, D, E, F, G, H, g, l, s, n, I, J int32
	var d, K, L, aj, ak, al, am, t, u, N, an, e, O, P, v, Q int32
	var R, S, ao, w, T, U, i, x, V, W, X, ap, y, h, aq, Y int32
	var Z, aa int32
	_, _, _, _ = ac, af, ah, ak
	z = -8
	A = 15
	q = l0 + (z-l0)&A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2 | 3
	c = l1 + (z-l1)&A
	b = q + l2
	o = c - b
	ab = *(*int32)(unsafe.Add(a, _consts[141]))
	if c != ab {
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	ad = *(*int32)(unsafe.Add(a, _consts[142]))
	B = ad + o
	*(*int32)(unsafe.Add(a, _consts[142])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
b:
	return q + 8
f:
	ae = *(*int32)(unsafe.Add(a, _consts[143]))
	if c == ae {
		af = 0
		*(*int32)(unsafe.Add(a, _consts[143])) = b
		ag = *(*int32)(unsafe.Add(a, _consts[144]))
		p = ag + o
		*(*int32)(unsafe.Add(a, _consts[144])) = p
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 1
		*(*int32)(unsafe.Add(a, uint32(b+p))) = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&3 != 1 {
		e = o
		O = j
		P = c
		goto g
	}
	C = j & -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(j) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != r {
		goto i
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = ai & base.I32_rotl(int32(-2), int32(uint32(j)>>3))
a:
	N = c + C
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = C + o
	O = an
	P = N
g:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if 255 < uint32(e) {
		goto j
	}
	v = e & 248
	Q = v + 19953856
	R = *(*int32)(unsafe.Add(a, _consts[145]))
	S = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if R&S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = int32(int64(R) | int64(S))
	w = Q
l:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == c {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	d = f
c:
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = K << 2
	aj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	if c != aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147]))) = d
	if d != 0 {
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = al & base.I32_rotl(int32(-2), K)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto o
	}
	G = E
	H = c + 20
p:
	l = G
	n = H
	g = l
	s = n
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if I != 0 {
		l = I
		n = g + 20
		g = l
		s = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 0 {
		l = J
		n = g + 16
		g = l
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	d = g
	goto c
q:
	d = 0
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto q
	}
	G = F
	H = c + 16
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = d
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != c {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	goto t
j:
	if 16777215 < uint32(e) {
		i = 31
		goto u
	}
	T = base.I32_clz(int32(uint32(e) >> 8))
	U = 1
	i = int32(uint32(e)>>(uint(38-T)%32))&U | T<<(uint(U)%32) ^ 62
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	x = i << 2
	V = *(*int32)(unsafe.Add(a, _consts[148]))
	W = int32(1) << (uint(i) % 32)
	if V&W != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147]))) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = int32(int64(V) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x + 19954120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
k:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	w = ao
	goto l
v:
	if i == 31 {
		goto w
	}
	X = 25 - int32(uint32(i)>>1)
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	y = e << (uint(X) % 32)
	h = ap
y:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&-8 == e {
		goto z
	}
	Y = h + int32(uint32(y)>>29)&4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Z != 0 {
		y = y << 1
		h = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto b
w:
	X = 0
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto b
}
