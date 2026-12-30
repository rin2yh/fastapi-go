//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p9"
	"math"
	"unsafe"
)

func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, eH, d, aa, cp, n, cq, f, bg, cr, eI, eJ, bh, ab, cs, ar int32
	var as, ct, eK, cu, bi, cv, bj, cw, cx, cy, cz, cA, at, L, au, bk int32
	var ac, eL, cB, bl, cC, ad, ae, bm, eM, eN, eO, af, ag, cD, cE, bn int32
	var eP, av, bo, cF, P, cG, Q, cH, bp, eQ, eR, bq, eS, aw, eT, eU int32
	var R, S, cI, T, cJ, br, cK, cL, cM, ax, bs, cN, cO, ay, az, bt int32
	var aA, F, cP, eV, bu, cQ, cR, bv, cS, aB, cT, cU, aC, aD, eW, eX int32
	var cV, cW, cX, aE, aF, eY, eZ, cY, cZ, v, w, b, x, y, z, A int32
	var e, c, B, o, C, ah, c0, aG, H, ai, e0, e1, e2, c1, c2, c3 int32
	var e3, e4, e5, c4, aH, aI, e6, e7, c5, c6, c7, aJ, aK, e8, e9, c8 int32
	var c9, bw, N, bx, da, db, U, by, aL, bz, bA, bB, bC, bD, I, bE int32
	var dc, dd, fa, de, fb, fc, df, dg, aM, dh, di, dj, aN, bF, bG, fd int32
	var fe, dk, dl, dm, aO, bH, bI, ff, fg, dn, do, dp, fh, fi, fj, dq int32
	var V, dr, ds, dt, du, aP, dv, dw, aQ, bJ, dx, dy, aR, aS, fk, fl int32
	var dz, dA, dB, aT, aU, fm, fn, dC, dD, aj, dE, bK, aV, aW, fo, fp int32
	var dF, dG, dH, aX, aY, fq, fr, dI, dJ, bL, bM, dK, dL, fs, ft, fu int32
	var dM, dN, aZ, dO, W, fv, fw, fx, dP, fy, bN, dQ, E, ak, dR, dS int32
	var dT, dU, bO, D, a0, bP, bQ, a1, a2, bR, bS, bT, bU, dV, bV, fz int32
	var fA, bW, h, bX, a3, dW, fB, bY, bZ, X, dX, dY, b0, dZ, d0, a4 int32
	var d1, fC, b1, b2, Y, d2, d3, fD, b3, a5, d4, d5, b4, J, b5, b6 int32
	var d6, b7, b8, d7, b9, fE, fF, ca, G, cb, a6, d8, fG, cc, cd, Z int32
	var d9, ea, ce, eb, al, ec, ed, ee, ef, fH, fI, eg, a7, a8, a9, ba int32
	var eh, ei, cf, bb, ej, fJ, ek, fK, cg, ch, el, em, en, bc, ci, eo int32
	var ep, fL, fM, eq, er, fN, k, q, j, p, i, g, r, l, s, t int32
	var u, cj, es, ck, et, eu, ev, fO, fP, fQ, cl, ew, bd, be, fR, fS int32
	var ex, ey, ez, O, am, an, ao, ap, K, eA, cm, eB, cn, co, eC, bf int32
	var eD, eE, eF, eG int32
	var fT, fU, fV, fW, fX, fY int64
	_ = eJ
	aq = 0
	eH = m.G0
	d = eH - 1600
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cp = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = -4294967296
	cq = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aq
	if l1 == 19619644 {
		at = aq
		L = n
		au = aq
		goto f
	}
	bg = 0
	if l1 == bg {
		at = bg
		L = n
		au = bg
		goto f
	}
	if f < 128 {
		goto N
	}
	cr = Fn2579(m, f<<2)
	a = m.M
	if cr != 0 {
		ab = cr
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = Fn1228(m, eI)
	a = m.M
	O = l0
	am = d
	an = aa
	ao = n
	ap = f
	K = 0
c:
	*(*int32)(unsafe.Add(a, uint32(O+16))) = an
	eA = O + 12
	cm = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ao
	eB = O + 8
	cn = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ap
	if cm == 0 {
		goto O
	}
	if cn+-1 < 0 {
		goto P
	}
	co = cn<<2 + cm + -4
	eC = cn
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(co)))
	if bf == 0 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eD {
		goto g
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eE
	if eE != 0 {
		goto g
	}
	Fn2323(m, bf)
	a = m.M
g:
	eF = eC + -1
	if 0 < eF {
		co = co + -4
		eC = eF
		goto Q
	}
P:
	Fn2582(m, cm)
	a = m.M
O:
	if K == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eG + 1
q:
	m.G0 = am + 1600
	return K
h:
	if F != 0 {
		goto R
	}
	cQ = 256
	cR = 0
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cR
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	bv = d + 552
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bv
	cS = -1
T:
	aB = cS + 1
	if 63 < f>>(uint(aB)%32) {
		cS = aB
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1588)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1592)) = aB
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(d)+1596)) = int32(int64(cT<<(uint(aB)%32)) ^ int64(cT))
	if f < 2 {
		k = l0
		q = l2
		j = d
		p = aa
		i = n
		g = f
		r = az
		l = F
		s = 19619644
		t = 1
		u = bv
		goto a
	}
	if l2 == 0 {
		goto r
	}
	if F == 0 {
		goto s
	}
	cU = F + f<<2 + -4
	if uint32(cU) <= uint32(F) {
		goto s
	}
	aC = cU
	aD = F
U:
	eW = *(*int32)(unsafe.Add(a, uint32(aD)))
	eX = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = eX
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	cV = aD + 4
	cW = aC + -4
	if uint32(cV) < uint32(cW) {
		aC = cW
		aD = cV
		goto U
	}
s:
	cX = n + f<<2 + -4
	if uint32(cX) <= uint32(n) {
		goto r
	}
	aE = cX
	aF = n
V:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	cY = aF + 4
	cZ = aE + -4
	if uint32(cY) < uint32(cZ) {
		aE = cZ
		aF = cY
		goto V
	}
r:
	v = l0
	w = l2
	b = d
	x = aa
	y = n
	z = f
	A = az
	e = bt
	c = aA
	B = F
	o = f
	C = bv
	ah = d + 40
W:
	if o < 2 {
		goto X
	}
	c0 = 0
	aG = c0
	H = 1
Y:
	ai = c + aG
	e0 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	c1 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, e0, e1, b+12)
	a = m.M
	if 0 <= c1 {
		goto Z
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = c0
	u = C
a:
	if l == 0 {
		goto i
	}
	if g < 1 {
		goto i
	}
	cj = l
	es = g
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	et = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < et {
		goto t
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eu
	if eu != 0 {
		goto t
	}
	Fn2323(m, ck)
	a = m.M
t:
	ev = es + -1
	if ev != 0 {
		cj = cj + 4
		es = ev
		goto aa
	}
	if g < 128 {
		goto i
	}
	Fn2582(m, l)
	a = m.M
i:
	fO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if t^1|base.B2i32(fO == -1) != 0 {
		cl = s
		goto ab
	}
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fQ, 16785827)
	a = m.M
	cl = fP
ab:
	if base.B2i32(q == 0)|(r^1) != 0 {
		goto u
	}
	ew = i + g<<2 + -4
	if uint32(ew) <= uint32(i) {
		goto u
	}
	bd = ew
	be = i
ac:
	fR = *(*int32)(unsafe.Add(a, uint32(be)))
	fS = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = fS
	*(*int32)(unsafe.Add(a, uint32(bd))) = fR
	ex = be + 4
	ey = bd + -4
	if uint32(ex) < uint32(ey) {
		bd = ey
		be = ex
		goto ac
	}
u:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ez == u {
		O = k
		am = j
		an = p
		ao = i
		ap = g
		K = cl
		goto c
	}
	Fn2582(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	O = k
	am = j
	an = p
	ao = i
	ap = g
	K = cl
	goto c
f:
	if f < 2 {
		az = aq
		bt = at
		aA = L
		F = au
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if ac != 19637168 {
		goto ad
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if 0 < eL {
		goto ae
	}
ad:
	cB = 1
	bl = L
	cC = f
	ad = cB
	ae = cB
af:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	eM = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if eM == ac {
		goto ag
	}
	ay = 707
j:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = ay
v:
	az = 1
	bt = at
	aA = L
	F = au
	goto h
p:
	cs = 0
	ar = cs
	as = cs
ah:
	ct = ab + ar
	eK = *(*int32)(unsafe.Add(a, uint32(n+ar)))
	cu = Fn903(m, l1, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto ai
	}
	if as == 0 {
		goto aj
	}
	bi = ct + -4
	cv = as + 1
ak:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cx
	if cx != 0 {
		goto w
	}
	Fn2323(m, bj)
	a = m.M
w:
	cy = cv + -1
	if 1 < cy {
		bi = bi + -4
		cv = cy
		goto ak
	}
aj:
	cz = 0
	if f < 128 {
		O = l0
		am = d
		an = aa
		ao = n
		ap = f
		K = cz
		goto c
	}
	Fn2582(m, ab)
	a = m.M
	O = l0
	am = d
	an = aa
	ao = n
	ap = f
	K = cz
	goto c
N:
	bh = d + 12 + f<<2 + 544
	if 1 <= f {
		ab = bh
		goto p
	}
	az = 0
	bt = n
	aA = bh
	F = bh
	goto h
al:
	at = n
	L = ab
	au = ab
	goto f
ai:
	cA = as + 1
	if f != cA {
		ar = ar + 4
		as = cA
		goto ah
	}
	goto al
x:
	if cJ != 0 {
		goto y
	}
	if T != 19646544 {
		goto z
	}
	if cL == 0 {
		goto z
	}
	ax = 708
A:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = ax
	if br == 0 {
		goto v
	}
	cO = ax
am:
	*(*int32)(unsafe.Add(a, uint32(d)+1584)) = cO
	ay = 712
	goto j
ae:
	bn = 1
	eP = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	av = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	bo = L
	cF = bn
	P = bn
	cG = f
	Q = bn
an:
	cH = 707
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if eQ != 19637168 {
		ay = cH
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if eR == 0 {
		ay = cH
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	eS = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if eS == av {
		goto ao
	}
	aw = 0
ap:
	if aw == 0 {
		R = P
		S = Q
		goto d
	}
	if av != 19610276 {
		goto aq
	}
	if P != 0 {
		goto ar
	}
aq:
	if av != 19646544 {
		R = P
		S = Q
		goto d
	}
	if Q == 0 {
		R = P
		S = Q
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	R = P
	S = base.B2i32(eT&28 == 4)
d:
	cI = cG + -1
	if cI != 0 {
		bo = bo + 4
		cF = aw
		P = R
		cG = cI
		Q = S
		goto an
	}
	T = av
	cJ = base.B2i32(aw == 0)
	br = 1
	cK = R
	cL = S
	goto x
as:
	cE = 0
	T = ac
	cJ = cE
	br = cE
	cK = af
	cL = ag
	goto x
ag:
	if ac != 19610276 {
		goto B
	}
	if ad == 0 {
		goto B
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	af = base.B2i32(uint32(eN) < 16)
	ag = ae
k:
	cD = cC + -1
	if cD != 0 {
		bl = bl + 4
		cC = cD
		ad = af
		ae = ag
		goto af
	}
	goto as
B:
	if ac != 19646544 {
		af = ad
		ag = ae
		goto k
	}
	if ae == 0 {
		af = ad
		ag = ae
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	af = ad
	ag = base.B2i32(eO&28 == 4)
	goto k
ao:
	aw = cF
	goto ap
ar:
	eU = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	R = base.B2i32(uint32(eU) < 16)
	S = Q
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+1576)) = bs
	if br == 0 {
		goto v
	}
	if T == 19637168 {
		goto at
	}
	cN = bs
au:
	cO = cN
	goto am
av:
	ax = 711
	goto A
y:
	bs = 707
	goto C
z:
	if T != 19610276 {
		goto aw
	}
	if cK != 0 {
		ax = 709
		goto A
	}
aw:
	if T == 19603868 {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T+100)))
	*(*int32)(unsafe.Add(a, uint32(d)+1580)) = cM
	if cM == 0 {
		goto y
	}
	bs = 710
	goto C
at:
	cN = 707
	goto au
R:
	cP = f + 1
	eV = base.I32_div_s(cP, int32(2))
	if 257 < cP {
		goto ax
	}
	bu = eV
ay:
	cQ = bu
	cR = d + 12 + bu<<2 + 540
	goto S
ax:
	bu = 128
	goto ay
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ci = base.B2i32(bc < 2)
	if ci == 0 {
		goto az
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 19619644
	t = ci
	u = C
	goto a
l:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+1596))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+1588))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dP = fw + fx
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = fv & dP
	fy = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	bN = dP >> (uint(fy) % 32)
	if bN <= W {
		al = W
		goto E
	}
	dQ = 1
	if uint32(dQ) < uint32(W) {
		goto aA
	}
	E = dQ
aB:
	if o < bN {
		goto aC
	}
	ak = bN
aD:
	if ak <= E {
		goto m
	}
	if e == 0 {
		goto aE
	}
	dR = -16
	dS = E << 2
	dT = -4
	dU = E + -1
	bO = 0
	D = E
	a0 = dU
	bP = e + dS + dT
	bQ = c + dS + dT
	a1 = E
aF:
	a2 = dU + bO
	bR = D << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c+bR)))
	bT = 0
	bU = D
aG:
	dV = 0
	bV = (bU + bT) >> 1
	fz = *(*int32)(unsafe.Add(a, uint32(c+bV<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	bW = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, bS, fz, b+12)
	a = m.M
	if dV <= bW {
		goto aH
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = dV
	u = C
	goto a
n:
	dO = 0
	if dO <= aZ {
		W = aZ
		goto l
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = dO
	u = C
	goto a
F:
	aZ = o
	goto n
b:
	bx = N + 1
	if o <= bx {
		aj = bx
		goto G
	}
	da = N << 2
	db = 0
	by = bx
	bz = N
	bB = c + da
	bD = e + da
	bE = db
	U = by
	aL = bz
	bA = bB
	bC = bD
	I = bE
aI:
	dc = 2
	dd = c + U<<(uint(dc)%32)
	fa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = c + aL<<(uint(dc)%32)
	fb = *(*int32)(unsafe.Add(a, uint32(de)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	df = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, fa, fb, b+12)
	a = m.M
	if 0 <= df {
		goto aJ
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = db
	u = C
	goto a
X:
	bw = 1
	if o == bw {
		W = bw
		goto l
	}
	N = bw
	goto b
aK:
	if uint32(H) < 2 {
		N = H
		goto b
	}
	c3 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	c4 = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, e3, e4, b+12)
	a = m.M
	if c3 <= c4 {
		goto aL
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = c3
	u = C
	goto a
Z:
	if c1 != 0 {
		goto aK
	}
	c2 = H + 1
	if o != c2 {
		aG = aG + 4
		H = c2
		goto Y
	}
	goto F
aL:
	if c4 != 0 {
		W = H
		goto l
	}
	if uint32(ai) <= uint32(c) {
		goto aM
	}
	aH = ai
	aI = c
aN:
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	c5 = aI + 4
	c6 = aH + -4
	if uint32(c5) < uint32(c6) {
		aH = c6
		aI = c5
		goto aN
	}
aM:
	if e == 0 {
		N = H
		goto b
	}
	c7 = e + aG
	if uint32(c7) <= uint32(e) {
		N = H
		goto b
	}
	aJ = c7
	aK = e
aO:
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	c8 = aK + 4
	c9 = aJ + -4
	if uint32(c8) < uint32(c9) {
		aJ = c9
		aK = c8
		goto aO
	}
	N = H
	goto b
G:
	dE = aj << 2
	bK = c + dE + -4
	if uint32(bK) <= uint32(c) {
		goto aP
	}
	aV = bK
	aW = c
aQ:
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	*(*int32)(unsafe.Add(a, uint32(aV))) = fo
	dF = aW + 4
	dG = aV + -4
	if uint32(dF) < uint32(dG) {
		aV = dG
		aW = dF
		goto aQ
	}
aP:
	if e == 0 {
		goto H
	}
	dH = e + dE + -4
	if uint32(dH) <= uint32(e) {
		goto H
	}
	aX = dH
	aY = e
aR:
	fq = *(*int32)(unsafe.Add(a, uint32(aY)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq
	dI = aY + 4
	dJ = aX + -4
	if uint32(dI) < uint32(dJ) {
		aX = dJ
		aY = dI
		goto aR
	}
H:
	if aj < o {
		goto aS
	}
	aZ = aj
	goto n
I:
	if aP == 0 {
		goto o
	}
	dv = (dt - aP) << 2
	dw = e + dv
	if e != 0 {
		goto aT
	}
	aQ = 0
aU:
	bJ = c + dv
	dx = (aP + 1) << 2
	dy = bJ + dx + -4
	if uint32(dy) <= uint32(bJ) {
		goto aV
	}
	aR = bJ
	aS = dy
aW:
	fk = *(*int32)(unsafe.Add(a, uint32(aR)))
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = fl
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk
	dz = aR + 4
	dA = aS + -4
	if uint32(dz) < uint32(dA) {
		aR = dz
		aS = dA
		goto aW
	}
aV:
	if aQ == 0 {
		goto o
	}
	dB = aQ + dx + -4
	if uint32(dB) <= uint32(aQ) {
		goto o
	}
	aT = dB
	aU = dw
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = fn
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm
	dC = aU + 4
	dD = aT + -4
	if uint32(dC) < uint32(dD) {
		aT = dD
		aU = dC
		goto aX
	}
o:
	aj = du
	goto G
aY:
	dt = U
	du = o
	aP = V
	goto I
aJ:
	if df == 0 {
		goto aZ
	}
	if I != 0 {
		goto a0
	}
	V = 0
e:
	dr = 4
	ds = U + 1
	if ds != o {
		by = ds
		bz = U
		bB = bA + dr
		bD = bC + dr
		bE = V
		U = by
		aL = bz
		bA = bB
		bC = bD
		I = bE
		goto aI
	}
	goto aY
aZ:
	dp = 0
	fh = *(*int32)(unsafe.Add(a, uint32(de)))
	fi = *(*int32)(unsafe.Add(a, uint32(dd)))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	dq = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, fh, fi, b+12)
	a = m.M
	if dp <= dq {
		goto a1
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = dp
	t = 0
	u = C
	goto a
a0:
	dg = (aL - I) << 2
	if e != 0 {
		goto a2
	}
	aM = 0
a3:
	dh = c + dg
	di = (I + 1) << 2
	dj = dh + di + -4
	if uint32(dj) <= uint32(dh) {
		goto a4
	}
	aN = dj
	bF = 0 - I<<2
a5:
	bG = bA + bF
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	fe = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = fe
	*(*int32)(unsafe.Add(a, uint32(aN))) = fd
	dk = 4
	dl = aN + -4
	if uint32(bG+dk) < uint32(dl) {
		aN = dl
		bF = bF + dk
		goto a5
	}
a4:
	if aM != 0 {
		goto a6
	}
	V = 0
	goto e
a2:
	aM = e + dg
	goto a3
a6:
	dm = aM + di + -4
	if !(uint32(aM) < uint32(dm)) {
		V = 0
		goto e
	}
	aO = dm
	bH = 0 - I<<2
a7:
	bI = bC + bH
	ff = *(*int32)(unsafe.Add(a, uint32(bI)))
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fg
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff
	dn = 4
	do = aO + -4
	if uint32(bI+dn) < uint32(do) {
		aO = do
		bH = bH + dn
		goto a7
	}
	V = 0
	goto e
a1:
	if dq != 0 {
		dt = aL
		du = U
		aP = I
		goto I
	}
	V = I + 1
	goto e
aT:
	aQ = dw
	goto aU
aS:
	bL = aj
	bM = bK
a8:
	dK = 0
	dL = bM + 4
	fs = *(*int32)(unsafe.Add(a, uint32(dL)))
	ft = *(*int32)(unsafe.Add(a, uint32(bM)))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	dM = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, fs, ft, b+12)
	a = m.M
	if !(dK <= dM) {
		k = v
		q = w
		j = b
		p = x
		i = y
		g = z
		r = A
		l = B
		s = 0
		t = dK
		u = C
		goto a
	}
	if dM != 0 {
		aZ = bL
		goto n
	}
	dN = bL + 1
	if o != dN {
		bL = dN
		bM = dL
		goto a8
	}
	goto F
E:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ec != 0 {
		goto a9
	}
	cg = 0
ba:
	ch = ah + cg<<4
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ch))) = c
	*(*int32)(unsafe.Add(a, uint32(ch+8))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg + 1
	el = al << 2
	if e != 0 {
		goto bb
	}
	em = 0
bc:
	en = o - al
	if en != 0 {
		e = em
		c = c + el
		o = en
		goto W
	}
	goto D
m:
	al = ak
	goto E
aA:
	E = W
	goto aB
aC:
	ak = o
	goto aD
aE:
	b4 = 0
	J = E
	b5 = c + E<<2 + -4
	b6 = E
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(c+J<<2)))
	b7 = 0
	b8 = J
be:
	d7 = 0
	b9 = (b8 + b7) >> 1
	fE = *(*int32)(unsafe.Add(a, uint32(c+b9<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	ca = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, d6, fE, b+12)
	a = m.M
	if d7 <= ca {
		goto bf
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = d7
	u = C
	goto a
bg:
	if D <= h {
		goto bh
	}
	if (D-h)&3 == 0 {
		bZ = D
		goto bi
	}
	a3 = bQ
	dW = 0
bj:
	fB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = fB
	bY = dW + 1
	if (a1-h)&3 != bY {
		a3 = a3 + -4
		dW = bY
		goto bj
	}
	bZ = D - bY
bi:
	if uint32(a2-h) < 3 {
		goto bk
	}
	X = c + dR + bZ<<2
	dX = bZ
bl:
	fT = *(*int64)(unsafe.Add(a, uint32(X+8)))
	*(*int64)(unsafe.Add(a, uint32(X+12))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X+4))) = fU
	dY = dX + -4
	if h < dY {
		X = X + -16
		dX = dY
		goto bl
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2))) = bS
	if h < a2 {
		goto bm
	}
	b0 = a2
bn:
	dZ = *(*int32)(unsafe.Add(a, uint32(e+bR)))
	if (D-b0)&3 == 0 {
		b2 = D
		goto bo
	}
	if h < a0 {
		goto bp
	}
	d0 = a0
bq:
	a4 = bP
	d1 = 0
br:
	fC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = fC
	b1 = d1 + 1
	if (a1-d0)&3 != b1 {
		a4 = a4 + -4
		d1 = b1
		goto br
	}
	b2 = D - b1
bo:
	if uint32(a2-b0) < 3 {
		b3 = dZ
		goto J
	}
	Y = e + dR + b2<<2
	d2 = b2
bs:
	fV = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+4))) = fW
	d3 = d2 + -4
	if h < d3 {
		Y = Y + -16
		d2 = d3
		goto bs
	}
	b3 = dZ
J:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = b3
	a5 = 1
	d4 = 4
	d5 = D + a5
	if d5 != ak {
		bO = bO + a5
		D = d5
		a0 = a0 + a5
		bP = bP + d4
		bQ = bQ + d4
		a1 = a1 + a5
		goto aF
	}
	goto m
aH:
	if bW != 0 {
		goto bt
	}
	h = bV + 1
bu:
	if bW != 0 {
		goto bv
	}
	bX = bU
bw:
	if h < bX {
		bT = h
		bU = bX
		goto aG
	}
	goto bg
bt:
	h = bT
	goto bu
bv:
	bX = bV
	goto bw
bh:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2))) = bS
	fD = *(*int32)(unsafe.Add(a, uint32(e+bR)))
	b3 = fD
	goto J
bm:
	b0 = h
	goto bn
bp:
	d0 = h
	goto bq
bx:
	if J <= G {
		goto K
	}
	if (J-G)&3 == 0 {
		cd = J
		goto by
	}
	a6 = b5
	d8 = 0
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = fG
	cc = d8 + 1
	if (b6-G)&3 != cc {
		a6 = a6 + -4
		d8 = cc
		goto bz
	}
	cd = J - cc
by:
	if uint32(E+-1+b4-G) < 3 {
		goto K
	}
	Z = c + -16 + cd<<2
	d9 = cd
bA:
	fX = *(*int64)(unsafe.Add(a, uint32(Z+8)))
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = fY
	ea = d9 + -4
	if G < ea {
		Z = Z + -16
		d9 = ea
		goto bA
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+G<<2))) = d6
	ce = 1
	eb = J + ce
	if eb != ak {
		b4 = b4 + ce
		J = eb
		b5 = b5 + 4
		b6 = b6 + ce
		goto bd
	}
	goto m
bf:
	if ca != 0 {
		goto bB
	}
	G = b9 + 1
bC:
	if ca != 0 {
		goto bD
	}
	cb = b8
bE:
	if G < cb {
		b7 = G
		b8 = cb
		goto be
	}
	goto bx
bB:
	G = b7
	goto bC
bD:
	cb = b9
	goto bE
a9:
	ed = 1
	ee = ah + ec<<4
	ef = *(*int32)(unsafe.Add(a, uint32(ee+-8)))
	fH = *(*int32)(unsafe.Add(a, uint32(ee+-16)))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eg = (fH-fI)>>(uint(ed)%32) + ef
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = ed
	a9 = eg
	ba = ef + al + eg
bF:
	if a9 < a7 {
		goto bG
	}
	eh = a9 - a7
	ei = ba - a7
bH:
	cf = 1
	a8 = a8 + cf
	a9 = eh << (uint(cf) % 32)
	ba = ei << (uint(cf) % 32)
	goto bF
L:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bb < 2 {
		goto M
	}
	ej = bb + -2
	fJ = *(*int32)(unsafe.Add(a, uint32(ah+ej<<4+12)))
	if fJ <= a8 {
		goto M
	}
	ek = 0
	fK = Fn1727(m, b+12, ej)
	a = m.M
	if ek <= fK {
		goto L
	}
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = 0
	t = ek
	u = C
	goto a
bG:
	if a7 <= ba {
		goto L
	}
	eh = a9
	ei = ba
	goto bH
M:
	*(*int32)(unsafe.Add(a, uint32(ah+bb<<4+-4))) = a8
	cg = bb
	goto ba
bb:
	em = e + el
	goto bc
bI:
	k = v
	q = w
	j = b
	p = x
	i = y
	g = z
	r = A
	l = B
	s = eo
	t = ci
	u = C
	goto a
az:
	eo = 0
	if bc == 2 {
		er = eo
		goto bJ
	}
	ep = ah + bc<<4
	fL = *(*int32)(unsafe.Add(a, uint32(ep+-40)))
	fM = *(*int32)(unsafe.Add(a, uint32(ep+-8)))
	if fL < fM {
		goto bK
	}
	eq = -2
bL:
	er = eq + bc
bJ:
	fN = Fn1727(m, b+12, er)
	a = m.M
	if -1 < fN {
		goto D
	}
	goto bI
bK:
	eq = -3
	goto bL
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var jL, j, dY, a4, jM, jN, dZ, a5, d0, d1, jO, d2, d3, a6, jP, jQ int32
	var jR, jS, jT, jU, d4, a7, d5, d6, jV, d7, d8, jW, jX, ar, as, jY int32
	var jZ, d9, z, ea, eb, ec, ed, ee, a8, ef, j0, eg, j1, at, a9, j2 int32
	var j3, eh, ba, ei, ej, j4, ek, bb, bc, el, em, t, T, j5, j6, en int32
	var bd, eo, ep, j7, eq, er, j8, es, j9, ka, et, eu, kb, U, kc, ev int32
	var kd, V, be, bf, ke, ew, kf, W, kg, au, av, kh, ki, ex, G, ey int32
	var bg, ez, eA, eB, aw, kj, kk, bh, eC, eD, eE, eF, eG, eH, bi, eI int32
	var kl, eJ, km, bj, A, eK, eL, eM, kn, eN, bk, eO, bl, ko, eP, eQ int32
	var kp, kq, kr, eR, ks, kt, ku, eS, eT, eU, bm, bn, eV, kv, ax, eW int32
	var eX, eY, bo, eZ, kw, e0, e1, kx, ky, kz, kA, H, ay, bp, kB, kC int32
	var kD, e2, bq, e3, e4, kE, e5, e6, az, br, kF, kG, kH, bs, bt, I int32
	var kI, bu, kJ, kK, kL, e7, e8, kM, bv, e9, fa, kN, fb, bw, kO, kP int32
	var kQ, fc, bx, fd, fe, kR, ff, fg, kS, kT, L, fh, fi, J, kU, k int32
	var fj, X, Y, kV, by, fk, Z, fl, kW, aA, aa, ab, kX, fm, bz, fn int32
	var kY, fo, fp, kZ, k0, bA, k1, bB, k2, k3, k4, bC, fq, bD, k5, bE int32
	var k6, k7, k8, fr, fs, k9, bF, ac, la, n, ft, fu, fv, fw, aB, p int32
	var bG, bH, lb, lc, ld, fx, fy, le, bI, aC, fz, fA, fB, lf, bJ, lg int32
	var bK, lh, fC, li, bL, bM, lj, lk, fD, bN, fE, fF, ll, fG, fH, lm int32
	var ln, ad, lo, lp, lq, lr, ae, q, fI, fJ, fK, fL, aD, B, ls, lt int32
	var fM, fN, fO, lu, lv, af, bO, lw, lx, fP, bP, fQ, fR, ly, fS, fT int32
	var lz, lA, aE, ag, lB, r, fU, fV, fW, fX, aF, K, lC, lD, fY, fZ int32
	var f0, lE, lF, bQ, lG, lH, f1, bR, f2, f3, lI, f4, f5, N, bS, lJ int32
	var lK, lL, bT, ah, bU, lM, f6, l, lN, aG, lO, aH, lP, f7, aI, lQ int32
	var bV, O, f8, f9, ga, gb, bW, gc, gd, ge, bX, gf, gg, lR, ai, aJ int32
	var gh, bY, P, bZ, aj, gi, gj, gk, gl, aK, aL, gm, gn, lS, gp, gq int32
	var gr, lT, gs, Q, gt, gu, gv, b0, R, b1, ak, gw, gx, gy, gz, aM int32
	var aN, gA, gB, lU, gC, lV, gD, lW, lX, lY, b2, lZ, l3, l4, gE, gF int32
	var l5, b3, b4, gG, l6, l7, gH, l8, C, l9, b5, ma, mb, mc, gI, gJ int32
	var md, b6, gK, gL, h, gM, S, me, mf, mg, gN, gO, al, mh, gP, gQ int32
	var mi, mj, gR, mk, ml, gS, mm, mn, gT, mo, mp, b7, b8, b9, gU, gV int32
	var ca, gW, cb, gX, cc, gY, cd, gZ, ce, g0, cf, g1, cg, g2, u, D int32
	var ch, g3, mq, g4, g5, ci, mr, g6, g7, cj, ms, g8, g9, ck, mt, ha int32
	var hb, cl, mu, hc, hd, cm, mv, he, hf, cn, mw, hg, hh, co, mx, hi int32
	var i, hj, my, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, cp, cq, hG, b, mz, mA, c int32
	var d, hH, e, f, mB, cr, mC, hI, mD, cs, mE, hJ, mF, ct, mG, hK int32
	var mH, cu, mI, hL, mJ, cv, mK, hM, mL, cw, mM, hN, mN, cx, mO, hO int32
	var mP, cy, mQ, hP, mR, cz, mS, hQ, mT, cA, mU, hR, mV, cB, mW, hS int32
	var mX, cC, mY, hT, mZ, cD, m0, hU, m1, cE, m2, hV, m3, cF, m4, hW int32
	var m5, cG, m6, hX, m7, cH, m8, hY, m9, cI, na, hZ, nb, cJ, nc, h0 int32
	var nd, cK, ne, h1, nf, cL, ng, h2, nh, cM, ni, h3, nj, cN, nk, h4 int32
	var nl, cO, nm, h5, nn, cP, no, h6, np, cQ, nq, h7, nr, cR, ns, h8 int32
	var nt, cS, nu, h9, nv, cT, nw, ia, nx, cU, ny, ib, nz, cV, nA, ic int32
	var nB, cW, nC, id, nD, cX, nE, ie, nF, cY, nG, ig, nH, cZ, nI, am int32
	var aO, ih, aP, aQ, nJ, c0, nK, ii, nL, c1, nM, ij, nN, c2, nO, s int32
	var v, ik, w, x, nP, c3, nQ, il, nR, c4, nS, im, nT, c5, nU, in int32
	var nV, c6, nW, io, nX, c7, nY, ip, nZ, c8, n0, iq, n1, c9, n2, ir int32
	var n3, da, n4, an, aR, is, aS, aT, n5, db, n6, it, n7, dc, n8, iu int32
	var n9, dd, oa, aU, de, iv, df, dg, ob, dh, oc, iw, od, di, oe, g int32
	var of, dj, og, oh, oi, oj, ok, ol, om, on, oo, op, dk, oq, or, dl int32
	var os, ot, ou, ix, ov, dm, ow, ox, dn, oy, oz, oA, oB, oC, oD, iy int32
	var do, iz, iA, oE, iB, iC, aV, dp, oF, oG, oH, dq, dr, oI, oJ, oK int32
	var iD, ds, oL, oM, oN, dt, oO, oP, du, oQ, iE, dv, aW, oR, aX, iF int32
	var iG, iH, oS, oT, dw, oU, oV, dx, oW, oX, dy, oY, oZ, dz, o0, o1 int32
	var dA, o2, o3, dB, o4, iI, iJ, dC, iK, iL, iM, o5, aY, o6, o7, o8 int32
	var dD, iN, iO, o9, pa, iP, pb, pc, iQ, pd, pe, iR, pf, pg, iS, ph int32
	var pi, ao, iT, iU, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu int32
	var pv, pw, px, py, pz, pA, iV, dE, iW, iX, pB, iY, iZ, aZ, dF, pC int32
	var pD, pE, dG, pF, pG, dH, pH, pI, pJ, i0, i1, pK, dI, i2, i3, i4 int32
	var dJ, y, pL, pM, dK, o, E, i5, dL, i6, pN, pO, pP, i7, dM, i8 int32
	var i9, pQ, ja, jb, jc, ap, pR, pS, pT, jd, dN, je, jf, pU, jg, jh int32
	var ji, jj, dO, jk, dP, dQ, jl, jm, jn, jo, dR, dS, F, jp, a0, pV int32
	var jq, a1, jr, pW, pX, pY, js, pZ, jt, p0, p1, ju, p2, aq, p3, a2 int32
	var jv, p4, dT, jw, p5, dU, p6, p7, p8, a3, jx, p9, jy, jz, qa, qb int32
	var jA, dV, jB, jC, qc, jD, qd, qe, qf, jE, jF, jG, qg, qh, jH, dW int32
	var jI, jJ, qi, jK, dX int32
	var qj int64
	_, _, _, _, _, _, _, _, _, _ = jS, kA, pl, pp, ps, pw, pY, p0, p8, qf
	jL = m.G0
	j = jL - 112
	m.G0 = j
	dY = l0 + 84
	a4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if a4&2 == 0 {
		goto bE
	}
	jM = *(*int32)(unsafe.Add(a, _consts[2]))
	jN = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	dZ = jN + -1
	a5 = jM + dZ*28
	d0 = a5 + 91548
	if 10 < uint32(dZ) {
		goto bF
	}
	d1 = a5 + 97240
bG:
	jO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	if jO == l0 {
		goto bH
	}
	d2 = d1
bI:
	*(*int32)(unsafe.Add(a, uint32(d2+8))) = 1
	a6 = a4
bJ:
	jP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if jP != 0 {
		goto bK
	}
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[4]))
	jS = Fn4454(m, jR, 16997835, jQ)
	a = m.M
a:
	jE = l0 + 84
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	if jF&2 == 0 {
		goto bL
	}
	jG = -1
	qg = *(*int32)(unsafe.Add(a, _consts[2]))
	qh = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	jH = qh + jG
	dW = qg + jH*28
	jI = dW + 91548
	if 10 < uint32(jH) {
		goto bM
	}
	jJ = dW + 97240
bN:
	qi = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	if qi == l0 {
		goto bO
	}
	jK = jJ
bP:
	*(*int32)(unsafe.Add(a, uint32(jK+8))) = 0
	dX = jG
aZ:
	m.G0 = j + 112
	return dX
bE:
	d3 = a4 | 8192
	*(*int32)(unsafe.Add(a, uint32(dY))) = d3
	a6 = d3
	goto bJ
bF:
	d1 = d0
	goto bG
bH:
	d2 = d0
	goto bI
bK:
	if a6&2 == 0 {
		goto bQ
	}
	jT = *(*int32)(unsafe.Add(a, _consts[2]))
	jU = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	d4 = jU + -1
	a7 = jT + d4*28
	d5 = a7 + 91548
	if 10 < uint32(d4) {
		goto bR
	}
	d6 = a7 + 97240
bS:
	jV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3])))
	if jV == l0 {
		goto bT
	}
	d7 = d6
bU:
	d8 = d7 + 16
bV:
	jW = *(*int32)(unsafe.Add(a, uint32(d8)))
	if jW != 0 {
		bb = a6
		goto a0
	}
	jX = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if as == jX {
		goto bW
	}
	jY = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5]))) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = jZ + -1
	Fn2386(m, as)
	a = m.M
	z = as
bX:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+3836)))
	ed = ec + 4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a8 = z + -8
	*(*int32)(unsafe.Add(a, uint32(ee))) = a8
	ef = z + -4
	j0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ee | j0&3
	*(*int32)(unsafe.Add(a, uint32(z+28))) = ea
	*(*int32)(unsafe.Add(a, uint32(z+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(z+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ea
	eg = eb + 3824
	j1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ec
	*(*int32)(unsafe.Add(a, uint32(ed))) = a8
	at = z
bY:
	if at == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if a9&2 == 0 {
		goto bZ
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[2]))
	j3 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	eh = j3 + -1
	ba = j2 + eh*28
	ei = ba + 91548
	if 10 < uint32(eh) {
		goto b0
	}
	ej = ba + 97240
b1:
	j4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	if j4 == l0 {
		goto b2
	}
	ek = ej
b3:
	*(*int32)(unsafe.Add(a, uint32(ek+16))) = at
	bb = a9
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if l0 == 19638760 {
		goto a1
	}
	if bc != 0 {
		goto a1
	}
	if bb&512 == 0 {
		goto a2
	}
	el = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < el {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = el + 1
a2:
	em = 19638760
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = em
	t = em
b4:
	T = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if T&2 == 0 {
		goto b5
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[2]))
	j6 = *(*int32)(unsafe.Add(a, uint32(t+180)))
	en = j6 + -1
	bd = j5 + en*28
	eo = bd + 91548
	if 10 < uint32(en) {
		goto b6
	}
	ep = bd + 97240
b7:
	j7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	if j7 == t {
		goto b8
	}
	eq = ep
b9:
	er = eq + 16
ca:
	if T&4096 != 0 {
		goto z
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(er)))
	if j8 != 0 {
		goto z
	}
	if T&512 != 0 {
		et = T
		goto cb
	}
	es = t + 84
	*(*int32)(unsafe.Add(a, uint32(es))) = T | 256
	j9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j9 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1342177280
cc:
	ka = *(*int32)(unsafe.Add(a, uint32(es)))
	et = ka
cb:
	if et&4096 != 0 {
		goto z
	}
	eu = 1
	kb = Fn2917(m, t, eu, eu)
	a = m.M
	if kb < 0 {
		goto a
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	kc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if kc != 0 {
		V = U
		goto A
	}
	if U == 0 {
		V = U
		goto A
	}
	ev = 4
	kd = *(*int32)(unsafe.Add(a, uint32(U+ev)))
	*(*int32)(unsafe.Add(a, uint32(l0+ev))) = kd
	V = U
A:
	be = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bf = be & 2
	if l1 != 0 {
		goto cd
	}
	if bf != 0 {
		bm = bf
		bn = be
		goto a3
	}
cd:
	ke = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if ke != 0 {
		bm = bf
		bn = be
		goto a3
	}
	if V != 0 {
		goto ce
	}
	A = 19731580
cf:
	if A == 0 {
		goto a
	}
	eK = 0
	eL = l0 + 84
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM&2 == eK {
		eT = eK
		eU = eM
		goto cg
	}
	kn = Fn4585(m, A)
	a = m.M
	if kn == 0 {
		goto a4
	}
	eN = A + -8
	bk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if bk == 0 {
		goto a4
	}
	eO = -4
	bl = A + eO
	ko = *(*int32)(unsafe.Add(a, uint32(bl)))
	eP = ko & eO
	*(*int32)(unsafe.Add(a, uint32(eP))) = bk
	eQ = bk + 4
	kp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kp&3 | eP
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(eN))) = kq
	kr = *(*int32)(unsafe.Add(a, _consts[2]))
	eR = kr + 3824
	ks = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = ks + -1
	kt = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = kt & 1
a4:
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1342177280
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(eL)))
	eT = eS & 2
	eU = eS
cg:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = A
	bm = eT
	bn = eU
a3:
	if l1 != 0 {
		goto ci
	}
	if bm != 0 {
		H = bn
		goto o
	}
ci:
	eV = 0
	kv = Fn2962(m, l0, eV)
	a = m.M
	if kv < eV {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ax&512 != 0 {
		H = ax
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+8)))
	if eX < 1 {
		H = ax
		goto o
	}
	eY = eX
	bo = eW + 16
cj:
	eZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+85))))
	if kw&2 != 0 {
		goto ck
	}
	e0 = eY + -1
	if e0 == 0 {
		H = ax
		goto o
	}
	eY = e0
	bo = bo + 4
	goto cj
bQ:
	d8 = l0 + 132
	goto bV
bR:
	d6 = d5
	goto bS
bT:
	d7 = d5
	goto bU
bW:
	d9 = Fn4588(m, 19611248)
	a = m.M
	if d9 != 0 {
		z = d9
		goto bX
	}
	Fn1928(m, 19614452)
	a = m.M
	at = 0
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = at
	bb = a9
	goto a0
b0:
	ej = ei
	goto b1
b2:
	ek = ei
	goto b3
a1:
	if bc != 0 {
		t = bc
		goto b4
	}
	V = 0
	goto A
b5:
	er = t + 132
	goto ca
b6:
	ep = eo
	goto b7
b8:
	eq = eo
	goto b9
ce:
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = V
	ew = 1
	kf = m.G0
	W = kf - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = j + 96
	kg = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	if av == kg {
		goto cl
	}
	kh = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8]))) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9]))) = ki + -1
	Fn2386(m, av)
	a = m.M
	G = av
cm:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	ey = ew
	bg = G + 16
	ez = 0
cn:
	eA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = eA + 4
	eB = 1
	aw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if ez&eB != 0 {
		bh = eB
		goto co
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+85))))
	bh = int32(uint32(kk&64) >> 6)
co:
	eC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eC {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eC + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(bg))) = aw
	eD = ey + -1
	if eD != 0 {
		ey = eD
		bg = bg + 4
		ez = bh
		goto cn
	}
	if bh == 0 {
		bj = G
		goto a5
	}
	eE = *(*int32)(unsafe.Add(a, _consts[2]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+3836)))
	eG = eF + 4
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bi = G + -8
	*(*int32)(unsafe.Add(a, uint32(eH))) = bi
	eI = G + -4
	kl = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH | kl&3
	eJ = eE + 3824
	km = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = km + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eF
	*(*int32)(unsafe.Add(a, uint32(eG))) = bi
	bj = G
a5:
	m.G0 = W + 16
	A = bj
	goto cf
cq:
	bj = 0
	goto a5
cl:
	ex = Fn4590(m, 19637168, ew)
	a = m.M
	if ex != 0 {
		G = ex
		goto cm
	}
	goto cq
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if bp != 0 {
		goto B
	}
	if ay != 19638760 {
		goto B
	}
	if l1 == 0 {
		goto B
	}
	if H&512 == 0 {
		goto cr
	}
B:
	if H&128 != 0 {
		goto cs
	}
	if bp == 0 {
		goto ct
	}
	if l1 != 0 {
		goto a6
	}
	if ay == 0 {
		goto a6
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ay+156)))
	if bp == kB {
		goto e
	}
a6:
	if H&2 == 0 {
		goto cu
	}
	kC = *(*int32)(unsafe.Add(a, _consts[2]))
	kD = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	e2 = kD + -1
	bq = kC + e2*28
	e3 = bq + 91548
	if 10 < uint32(e2) {
		goto cv
	}
	e4 = bq + 97240
cw:
	kE = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	if kE == l0 {
		goto cx
	}
	e5 = e4
cy:
	e6 = e5 + 16
cz:
	az = *(*int32)(unsafe.Add(a, uint32(e6)))
	br = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if br == 19614240 {
		goto C
	}
	kF = *(*int32)(unsafe.Add(a, uint32(br+84)))
	if kF&536870912 != 0 {
		goto C
	}
	kG = Fn2866(m, br, 19614240)
	a = m.M
	if kG != 0 {
		goto C
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	bs = -1
cA:
	if 0 < bs {
		goto e
	}
	if bs < 0 {
		goto a
	}
	bt = 0
	I = Fn2236(m, 19642208, l0, bt, bt)
	a = m.M
	if I == bt {
		goto a
	}
	kI = 19702248
	bu = *(*int32)(unsafe.Add(a, uint32(az+4)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if kJ&32 != 0 {
		goto cB
	}
	if bu == 19614240 {
		goto cC
	}
	kK = Fn2866(m, bu, 19614240)
	a = m.M
	if kK == 0 {
		goto cD
	}
cC:
	kL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, kL, 16789825)
	a = m.M
	bv = -1
a7:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto a8
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto a8
	}
	Fn2323(m, I)
	a = m.M
a8:
	if 0 <= bv {
		goto e
	}
	goto a
ck:
	e1 = 12
	kx = *(*int32)(unsafe.Add(a, uint32(eZ+e1)))
	ky = *(*int32)(unsafe.Add(a, uint32(l0+e1)))
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = ky
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = kx
	kz = *(*int32)(unsafe.Add(a, _consts[10]))
	kA = Fn4454(m, kz, 16927109, j+80)
	a = m.M
	goto a
e:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if kO&2 == 0 {
		goto cE
	}
	kP = *(*int32)(unsafe.Add(a, _consts[2]))
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	fc = kQ + -1
	bx = kP + fc*28
	fd = bx + 91548
	if 10 < uint32(fc) {
		goto cF
	}
	fe = bx + 97240
cG:
	kR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	if kR == l0 {
		goto cH
	}
	ff = fe
cI:
	fg = ff + 16
cJ:
	kS = 0
	kT = *(*int32)(unsafe.Add(a, _consts[11]))
	if kT == kS {
		goto a9
	}
	L = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = l0 + 100
	fi = l0 + 60
	J = 19639200
cK:
	kU = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if kU == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(J+4)))
	fj = base.B2i32(423 < uint32(k))
	if fj == 0 {
		goto cL
	}
	X = -424
	Y = 80
p:
	kV = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	by = kV
	fk = X + k
cM:
	if by == 0 {
		goto c
	}
	Z = by + fk
	if Z == 0 {
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fl == 0 {
		goto c
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if kW&2 == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if aA == 0 {
		goto g
	}
	if fj == 0 {
		goto cN
	}
	aa = -424
	ab = 80
q:
	kX = *(*int32)(unsafe.Add(a, uint32(aA+ab)))
	fm = aa + k
	bz = kX
cO:
	if bz == 0 {
		goto g
	}
	fn = bz + fm
	if fn == 0 {
		goto g
	}
	kY = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fl != kY {
		goto g
	}
	if Z != fi {
		goto cP
	}
	fo = 100
	fp = fh
cQ:
	kZ = *(*int32)(unsafe.Add(a, uint32(fp)))
	k0 = *(*int32)(unsafe.Add(a, uint32(aA+fo)))
	if kZ == k0 {
		goto c
	}
g:
	bA = J + 24
	k1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bB == 19614240 {
		goto D
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	if k2&536870912 != 0 {
		goto D
	}
	k3 = Fn2866(m, bB, 19614240)
	a = m.M
	if k3 != 0 {
		goto D
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	bC = -1
cR:
	if 0 < bC {
		goto c
	}
	if bC < 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fq != 738 {
		goto cS
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bA)))
	k5 = 19619644
	bE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if k6&32 != 0 {
		goto cT
	}
	if bE == 19614240 {
		goto cU
	}
	k7 = Fn2866(m, bE, 19614240)
	a = m.M
	if k7 == 0 {
		goto cV
	}
cU:
	k8 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, k8, 16789825)
	a = m.M
	bF = -1
ba:
	if 0 <= bF {
		goto c
	}
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = bw
	goto e
cr:
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = H | 128
	bw = 0
	goto E
cs:
	fb = 0
	if l1 == fb {
		goto e
	}
	bw = fb
	goto E
ct:
	if l1 == 0 {
		goto e
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ay+156)))
	bw = kN
	goto E
cu:
	e6 = l0 + 132
	goto cz
cv:
	e4 = e3
	goto cw
cx:
	e5 = e3
	goto cy
C:
	kH = Fn1989(m, az, 19702248)
	a = m.M
	bs = kH
	goto cA
cB:
	e7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < e7 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = e7 + 1
cW:
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e8 + 1
cX:
	kM = Fn1946(m, az, kI, I)
	a = m.M
	bv = kM
	goto a7
cD:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bv = -1
	goto a7
cE:
	fg = l0 + 132
	goto cJ
cF:
	fe = fd
	goto cG
cH:
	ff = fd
	goto cI
a9:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if bJ == 0 {
		goto bb
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if lg == 0 {
		goto bb
	}
	bK = bJ
cY:
	lh = Fn2961(m, l0, bK)
	a = m.M
	if lh < 0 {
		goto a
	}
	fC = bK + 16
	li = *(*int32)(unsafe.Add(a, uint32(fC)))
	if li != 0 {
		bK = fC
		goto cY
	}
bb:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if bM == 0 {
		af = bL
		goto bc
	}
	if bL&2 == 0 {
		goto cZ
	}
	lj = *(*int32)(unsafe.Add(a, _consts[2]))
	lk = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	fD = lk + -1
	bN = lj + fD*28
	fE = bN + 91548
	if 10 < uint32(fD) {
		goto c0
	}
	fF = bN + 97240
c1:
	ll = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	if ll == l0 {
		goto c2
	}
	fG = fF
c3:
	fH = fG + 16
c4:
	lm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if lm == 0 {
		af = bL
		goto bc
	}
	ln = *(*int32)(unsafe.Add(a, uint32(fH)))
	ad = bM
c5:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+12))))
	if lo&8 == 0 {
		goto c6
	}
	lp = 0
	lq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, lq, 16949182)
	a = m.M
	B = lp
bd:
	if B == 0 {
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(B+12)))
	lt = Fn1998(m, ln, ls, B, 0, 1)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fM {
		goto be
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fN
	if fN != 0 {
		goto be
	}
	Fn2323(m, B)
	a = m.M
be:
	if lt <= -1 {
		goto a
	}
	fO = ad + 20
	lu = *(*int32)(unsafe.Add(a, uint32(fO)))
	if lu != 0 {
		ad = fO
		goto c5
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	af = lv
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	if bO == 0 {
		bQ = af
		goto bf
	}
	if af&2 == 0 {
		goto c7
	}
	lw = *(*int32)(unsafe.Add(a, _consts[2]))
	lx = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	fP = lx + -1
	bP = lw + fP*28
	fQ = bP + 91548
	if 10 < uint32(fP) {
		goto c8
	}
	fR = bP + 97240
c9:
	ly = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	if ly == l0 {
		goto da
	}
	fS = fR
db:
	fT = fS + 16
dc:
	lz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lz == 0 {
		bQ = af
		goto bf
	}
	lA = *(*int32)(unsafe.Add(a, uint32(fT)))
	aE = bO
dd:
	ag = 0
	lB = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = Fn2864(m, 19580476, ag)
	a = m.M
	if r == ag {
		aF = ag
		goto r
	}
	Fn2390(m, r)
	a = m.M
	if l0 == 0 {
		goto bg
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fU + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = l0
	fV = Fn3490(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = fV
	if fV != 0 {
		goto de
	}
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		aF = ag
		goto r
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		aF = ag
		goto r
	}
	Fn2323(m, r)
	a = m.M
	K = 0
df:
	if K == 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(K+12)))
	lD = Fn1998(m, lA, lC, K, 0, 1)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto bh
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto bh
	}
	Fn2323(m, K)
	a = m.M
bh:
	if lD <= -1 {
		goto a
	}
	f0 = aE + 20
	lE = *(*int32)(unsafe.Add(a, uint32(f0)))
	if lE != 0 {
		aE = f0
		goto dd
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bQ = lF
bf:
	if bQ&2 == 0 {
		goto dg
	}
	lG = *(*int32)(unsafe.Add(a, _consts[2]))
	lH = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	f1 = lH + -1
	bR = lG + f1*28
	f2 = bR + 91548
	if 10 < uint32(f1) {
		goto dh
	}
	f3 = bR + 97240
di:
	lI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	if lI == l0 {
		goto dj
	}
	f4 = f3
dk:
	f5 = f4 + 16
dl:
	N = *(*int32)(unsafe.Add(a, uint32(f5)))
	bS = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bS == 19614240 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bS+84)))
	if lJ&536870912 != 0 {
		goto F
	}
	lK = Fn2866(m, bS, 19614240)
	a = m.M
	if lK != 0 {
		goto F
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	bT = -1
dm:
	if bT < 0 {
		goto a
	}
	if bT != 0 {
		goto bi
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ah == 0 {
		goto dn
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	lM = Fn9540(m, bU)
	a = m.M
	f6 = Fn9531(m, bU, 46, lM+1)
	a = m.M
	if f6 != 0 {
		goto do
	}
	l = bU
dp:
	if l&3 == 0 {
		O = l
		goto h
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lN != 0 {
		goto dq
	}
	aJ = l - l
dr:
	if aJ != 0 {
		goto ds
	}
	gp = 0
dt:
	if gp != 0 {
		goto s
	}
	gq = 40
	gr = ah + aJ
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if lT != gq {
		goto s
	}
	gs = gq
	Q = gr
du:
	gt = gs & 255
	switch gt {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto t
	case 10:
		goto dv
	default:
	}
	if gt != 41 {
		goto t
	}
	gu = 17038668
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if gv != 0 {
		goto dw
	}
	gA = gu
	gB = 0
dx:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if gB-lU != 0 {
		goto t
	}
	gC = Q + 6
	if gC != 0 {
		b4 = gC
		goto dy
	}
s:
	b4 = ah
dy:
	gG = Fn9540(m, b4)
	a = m.M
	if -1 < gG {
		goto dz
	}
	l6 = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, l7, 16876201)
	a = m.M
	C = l6
dA:
	if C == 0 {
		goto a
	}
	l9 = 19700160
	b5 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if ma&32 != 0 {
		goto dB
	}
	if b5 == 19614240 {
		goto dC
	}
	mb = Fn2866(m, b5, 19614240)
	a = m.M
	if mb == 0 {
		goto dD
	}
dC:
	mc = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, mc, 16789825)
	a = m.M
	b6 = -1
bj:
	gK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gK {
		goto bk
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gL
	if gL != 0 {
		goto bk
	}
	Fn2323(m, C)
	a = m.M
bk:
	if b6 <= -1 {
		goto a
	}
bi:
	if l1 == 0 {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if h == 0 {
		goto dE
	}
	gM = l0 + 84
	S = *(*int32)(unsafe.Add(a, uint32(gM)))
	if S&16384 != 0 {
		al = S
		goto u
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if me&64 == 0 {
		al = S
		goto u
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if mf != 0 {
		al = S
		goto u
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if mg != 0 {
		al = S
		goto u
	}
	gN = S | 16384
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = gN
	gO = 92
	qj = *(*int64)(unsafe.Add(a, uint32(h+gO)))
	*(*int64)(unsafe.Add(a, uint32(l0+gO))) = qj
	al = gN
u:
	mh = *(*int32)(unsafe.Add(a, uint32(h+84)))
	gP = mh&24 | al
	*(*int32)(unsafe.Add(a, uint32(gM))) = gP
	gQ = l0 + 16
	mi = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if mi != 0 {
		goto dF
	}
	mj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mj
dF:
	gR = l0 + 20
	mk = *(*int32)(unsafe.Add(a, uint32(gR)))
	if mk != 0 {
		goto dG
	}
	ml = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = ml
dG:
	gS = l0 + 104
	mm = *(*int32)(unsafe.Add(a, uint32(gS)))
	if mm != 0 {
		goto dH
	}
	mn = *(*int32)(unsafe.Add(a, uint32(h+104)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = mn
dH:
	gT = l0 + 144
	mo = *(*int32)(unsafe.Add(a, uint32(gT)))
	if mo != 0 {
		goto dI
	}
	mp = *(*int32)(unsafe.Add(a, uint32(h+144)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = mp
dI:
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	b8 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if b8 != 0 {
		goto dJ
	}
	b9 = h
dK:
	gU = 1073741824
	if b9 == b7 {
		i = gU
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b9+128)))
	if gV != 0 {
		b9 = gV
		goto dK
	}
	if b7 == 19638760 {
		i = gU
		goto b
	}
	ca = h
dL:
	if ca != 19638356 {
		goto dM
	}
	i = -2147483648
b:
	hj = 84
	my = *(*int32)(unsafe.Add(a, uint32(h+hj)))
	*(*int32)(unsafe.Add(a, uint32(l0+hj))) = i | my&12582912 | gP
dE:
	hk = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+8)))
	if hl < 2 {
		goto dN
	}
	hm = l0 + 24
	hn = l0 + 32
	ho = l0 + 72
	hp = l0 + 36
	hq = l0 + 76
	hr = l0 + 44
	hs = l0 + 28
	ht = l0 + 64
	hu = l0 + 68
	hv = l0 + 100
	hw = l0 + 60
	hx = l0 + 108
	hy = l0 + 112
	hz = l0 + 136
	hA = l0 + 140
	hB = l0 + 144
	hC = l0 + 148
	hD = l0 + 152
	hE = l0 + 164
	hF = l0 + 196
	cp = l0 + 160
	cq = hk + 20
	hG = hl + -1
dO:
	b = *(*int32)(unsafe.Add(a, uint32(cq)))
	mz = *(*int32)(unsafe.Add(a, uint32(b+4)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+84)))
	if -1 < mA {
		goto bl
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if c == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if d == 0 {
		goto i
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+128)))
	e = *(*int32)(unsafe.Add(a, uint32(hH+48)))
	if e != 0 {
		goto dP
	}
	f = 0
dQ:
	mB = *(*int32)(unsafe.Add(a, uint32(c)))
	if mB != 0 {
		goto H
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr == 0 {
		goto H
	}
	if f == 0 {
		goto dR
	}
	mC = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr == mC {
		goto H
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
H:
	hI = c + 4
	mD = *(*int32)(unsafe.Add(a, uint32(hI)))
	if mD != 0 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cs == 0 {
		goto I
	}
	if f == 0 {
		goto dS
	}
	mE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cs == mE {
		goto I
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(hI))) = cs
I:
	hJ = c + 8
	mF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if mF != 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ct == 0 {
		goto J
	}
	if f == 0 {
		goto dT
	}
	mG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ct == mG {
		goto J
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = ct
J:
	hK = c + 12
	mH = *(*int32)(unsafe.Add(a, uint32(hK)))
	if mH != 0 {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cu == 0 {
		goto K
	}
	if f == 0 {
		goto dU
	}
	mI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cu == mI {
		goto K
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(hK))) = cu
K:
	hL = c + 16
	mJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	if mJ != 0 {
		goto L
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cv == 0 {
		goto L
	}
	if f == 0 {
		goto dV
	}
	mK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cv == mK {
		goto L
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(hL))) = cv
L:
	hM = c + 20
	mL = *(*int32)(unsafe.Add(a, uint32(hM)))
	if mL != 0 {
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cw == 0 {
		goto M
	}
	if f == 0 {
		goto dW
	}
	mM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cw == mM {
		goto M
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(hM))) = cw
M:
	hN = c + 24
	mN = *(*int32)(unsafe.Add(a, uint32(hN)))
	if mN != 0 {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if cx == 0 {
		goto N
	}
	if f == 0 {
		goto dX
	}
	mO = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cx == mO {
		goto N
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(hN))) = cx
N:
	hO = c + 28
	mP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if mP != 0 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cy == 0 {
		goto O
	}
	if f == 0 {
		goto dY
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if cy == mQ {
		goto O
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(hO))) = cy
O:
	hP = c + 32
	mR = *(*int32)(unsafe.Add(a, uint32(hP)))
	if mR != 0 {
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if cz == 0 {
		goto P
	}
	if f == 0 {
		goto dZ
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if cz == mS {
		goto P
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(hP))) = cz
P:
	hQ = c + 36
	mT = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if mT != 0 {
		goto Q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if cA == 0 {
		goto Q
	}
	if f == 0 {
		goto d0
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if cA == mU {
		goto Q
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cA
Q:
	hR = c + 40
	mV = *(*int32)(unsafe.Add(a, uint32(hR)))
	if mV != 0 {
		goto R
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if cB == 0 {
		goto R
	}
	if f == 0 {
		goto d1
	}
	mW = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if cB == mW {
		goto R
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(hR))) = cB
R:
	hS = c + 44
	mX = *(*int32)(unsafe.Add(a, uint32(hS)))
	if mX != 0 {
		goto S
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if cC == 0 {
		goto S
	}
	if f == 0 {
		goto d2
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if cC == mY {
		goto S
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(hS))) = cC
S:
	hT = c + 48
	mZ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if mZ != 0 {
		goto T
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if cD == 0 {
		goto T
	}
	if f == 0 {
		goto d3
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cD == m0 {
		goto T
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(hT))) = cD
T:
	hU = c + 52
	m1 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if m1 != 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cE == 0 {
		goto U
	}
	if f == 0 {
		goto d4
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cE == m2 {
		goto U
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(hU))) = cE
U:
	hV = c + 56
	m3 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if m3 != 0 {
		goto V
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if cF == 0 {
		goto V
	}
	if f == 0 {
		goto d5
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if cF == m4 {
		goto V
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(hV))) = cF
V:
	hW = c + 60
	m5 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if m5 != 0 {
		goto W
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d+60)))
	if cG == 0 {
		goto W
	}
	if f == 0 {
		goto d6
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if cG == m6 {
		goto W
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(hW))) = cG
W:
	hX = c + 64
	m7 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if m7 != 0 {
		goto X
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d+64)))
	if cH == 0 {
		goto X
	}
	if f == 0 {
		goto d7
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(e+64)))
	if cH == m8 {
		goto X
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(hX))) = cH
X:
	hY = c + 72
	m9 = *(*int32)(unsafe.Add(a, uint32(hY)))
	if m9 != 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if cI == 0 {
		goto Y
	}
	if f == 0 {
		goto d8
	}
	na = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if cI == na {
		goto Y
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(hY))) = cI
Y:
	hZ = c + 76
	nb = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if nb != 0 {
		goto Z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if cJ == 0 {
		goto Z
	}
	if f == 0 {
		goto d9
	}
	nc = *(*int32)(unsafe.Add(a, uint32(e+76)))
	if cJ == nc {
		goto Z
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cJ
Z:
	h0 = c + 80
	nd = *(*int32)(unsafe.Add(a, uint32(h0)))
	if nd != 0 {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+80)))
	if cK == 0 {
		goto aa
	}
	if f == 0 {
		goto ea
	}
	ne = *(*int32)(unsafe.Add(a, uint32(e+80)))
	if cK == ne {
		goto aa
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(h0))) = cK
aa:
	h1 = c + 84
	nf = *(*int32)(unsafe.Add(a, uint32(h1)))
	if nf != 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if cL == 0 {
		goto ab
	}
	if f == 0 {
		goto eb
	}
	ng = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if cL == ng {
		goto ab
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(h1))) = cL
ab:
	h2 = c + 88
	nh = *(*int32)(unsafe.Add(a, uint32(h2)))
	if nh != 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if cM == 0 {
		goto ac
	}
	if f == 0 {
		goto ec
	}
	ni = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if cM == ni {
		goto ac
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(h2))) = cM
ac:
	h3 = c + 92
	nj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if nj != 0 {
		goto ad
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if cN == 0 {
		goto ad
	}
	if f == 0 {
		goto ed
	}
	nk = *(*int32)(unsafe.Add(a, uint32(e+92)))
	if cN == nk {
		goto ad
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(h3))) = cN
ad:
	h4 = c + 96
	nl = *(*int32)(unsafe.Add(a, uint32(h4)))
	if nl != 0 {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cO == 0 {
		goto ae
	}
	if f == 0 {
		goto ee
	}
	nm = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if cO == nm {
		goto ae
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(h4))) = cO
ae:
	h5 = c + 100
	nn = *(*int32)(unsafe.Add(a, uint32(h5)))
	if nn != 0 {
		goto af
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if cP == 0 {
		goto af
	}
	if f == 0 {
		goto ef
	}
	no = *(*int32)(unsafe.Add(a, uint32(e+100)))
	if cP == no {
		goto af
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(h5))) = cP
af:
	h6 = c + 104
	np = *(*int32)(unsafe.Add(a, uint32(h6)))
	if np != 0 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if cQ == 0 {
		goto ag
	}
	if f == 0 {
		goto eg
	}
	nq = *(*int32)(unsafe.Add(a, uint32(e+104)))
	if cQ == nq {
		goto ag
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(h6))) = cQ
ag:
	h7 = c + 108
	nr = *(*int32)(unsafe.Add(a, uint32(h7)))
	if nr != 0 {
		goto ah
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d+108)))
	if cR == 0 {
		goto ah
	}
	if f == 0 {
		goto eh
	}
	ns = *(*int32)(unsafe.Add(a, uint32(e+108)))
	if cR == ns {
		goto ah
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(h7))) = cR
ah:
	h8 = c + 112
	nt = *(*int32)(unsafe.Add(a, uint32(h8)))
	if nt != 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+112)))
	if cS == 0 {
		goto ai
	}
	if f == 0 {
		goto ei
	}
	nu = *(*int32)(unsafe.Add(a, uint32(e+112)))
	if cS == nu {
		goto ai
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(h8))) = cS
ai:
	h9 = c + 120
	nv = *(*int32)(unsafe.Add(a, uint32(h9)))
	if nv != 0 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if cT == 0 {
		goto aj
	}
	if f == 0 {
		goto ej
	}
	nw = *(*int32)(unsafe.Add(a, uint32(e+120)))
	if cT == nw {
		goto aj
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(h9))) = cT
aj:
	ia = c + 116
	nx = *(*int32)(unsafe.Add(a, uint32(ia)))
	if nx != 0 {
		goto ak
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+116)))
	if cU == 0 {
		goto ak
	}
	if f == 0 {
		goto ek
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e+116)))
	if cU == ny {
		goto ak
	}
ek:
	*(*int32)(unsafe.Add(a, uint32(ia))) = cU
ak:
	ib = c + 128
	nz = *(*int32)(unsafe.Add(a, uint32(ib)))
	if nz != 0 {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if cV == 0 {
		goto al
	}
	if f == 0 {
		goto el
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if cV == nA {
		goto al
	}
el:
	*(*int32)(unsafe.Add(a, uint32(ib))) = cV
al:
	ic = c + 124
	nB = *(*int32)(unsafe.Add(a, uint32(ic)))
	if nB != 0 {
		goto am
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+124)))
	if cW == 0 {
		goto am
	}
	if f == 0 {
		goto em
	}
	nC = *(*int32)(unsafe.Add(a, uint32(e+124)))
	if cW == nC {
		goto am
	}
em:
	*(*int32)(unsafe.Add(a, uint32(ic))) = cW
am:
	id = c + 132
	nD = *(*int32)(unsafe.Add(a, uint32(id)))
	if nD != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d+132)))
	if cX == 0 {
		goto an
	}
	if f == 0 {
		goto en
	}
	nE = *(*int32)(unsafe.Add(a, uint32(e+132)))
	if cX == nE {
		goto an
	}
en:
	*(*int32)(unsafe.Add(a, uint32(id))) = cX
an:
	ie = c + 136
	nF = *(*int32)(unsafe.Add(a, uint32(ie)))
	if nF != 0 {
		goto ao
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if cY == 0 {
		goto ao
	}
	if f == 0 {
		goto eo
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e+136)))
	if cY == nG {
		goto ao
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(ie))) = cY
ao:
	ig = c + 140
	nH = *(*int32)(unsafe.Add(a, uint32(ig)))
	if nH != 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if cZ == 0 {
		goto i
	}
	if f == 0 {
		goto ep
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e+140)))
	if cZ == nI {
		goto i
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(ig))) = cZ
i:
	am = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if am == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if aO == 0 {
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aP = *(*int32)(unsafe.Add(a, uint32(ih+40)))
	if aP != 0 {
		goto eq
	}
	aQ = 0
er:
	nJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if nJ != 0 {
		goto ap
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if c0 == 0 {
		goto ap
	}
	if aQ == 0 {
		goto es
	}
	nK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c0 == nK {
		goto ap
	}
es:
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
ap:
	ii = am + 4
	nL = *(*int32)(unsafe.Add(a, uint32(ii)))
	if nL != 0 {
		goto aq
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if c1 == 0 {
		goto aq
	}
	if aQ == 0 {
		goto et
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if c1 == nM {
		goto aq
	}
et:
	*(*int32)(unsafe.Add(a, uint32(ii))) = c1
aq:
	ij = am + 8
	nN = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nN != 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if c2 == 0 {
		goto j
	}
	if aQ == 0 {
		goto eu
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if c2 == nO {
		goto j
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(ij))) = c2
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if s == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if v == 0 {
		goto k
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b+128)))
	w = *(*int32)(unsafe.Add(a, uint32(ik+52)))
	if w != 0 {
		goto ev
	}
	x = 0
ew:
	nP = *(*int32)(unsafe.Add(a, uint32(s)))
	if nP != 0 {
		goto ar
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c3 == 0 {
		goto ar
	}
	if x == 0 {
		goto ex
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if c3 == nQ {
		goto ar
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
ar:
	il = s + 4
	nR = *(*int32)(unsafe.Add(a, uint32(il)))
	if nR != 0 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if c4 == 0 {
		goto as
	}
	if x == 0 {
		goto ey
	}
	nS = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c4 == nS {
		goto as
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(il))) = c4
as:
	im = s + 8
	nT = *(*int32)(unsafe.Add(a, uint32(im)))
	if nT != 0 {
		goto at
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if c5 == 0 {
		goto at
	}
	if x == 0 {
		goto ez
	}
	nU = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c5 == nU {
		goto at
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(im))) = c5
at:
	in = s + 12
	nV = *(*int32)(unsafe.Add(a, uint32(in)))
	if nV != 0 {
		goto au
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if c6 == 0 {
		goto au
	}
	if x == 0 {
		goto eA
	}
	nW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c6 == nW {
		goto au
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(in))) = c6
au:
	io = s + 20
	nX = *(*int32)(unsafe.Add(a, uint32(io)))
	if nX != 0 {
		goto av
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	if c7 == 0 {
		goto av
	}
	if x == 0 {
		goto eB
	}
	nY = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if c7 == nY {
		goto av
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(io))) = c7
av:
	ip = s + 28
	nZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	if nZ != 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if c8 == 0 {
		goto aw
	}
	if x == 0 {
		goto eC
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if c8 == n0 {
		goto aw
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(ip))) = c8
aw:
	iq = s + 32
	n1 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if n1 != 0 {
		goto ax
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if c9 == 0 {
		goto ax
	}
	if x == 0 {
		goto eD
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(w+32)))
	if c9 == n2 {
		goto ax
	}
eD:
	*(*int32)(unsafe.Add(a, uint32(iq))) = c9
ax:
	ir = s + 36
	n3 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if n3 != 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(v+36)))
	if da == 0 {
		goto k
	}
	if x == 0 {
		goto eE
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if da == n4 {
		goto k
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(ir))) = da
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if an == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if aR == 0 {
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aS = *(*int32)(unsafe.Add(a, uint32(is+56)))
	if aS != 0 {
		goto eF
	}
	aT = 0
eG:
	n5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if n5 != 0 {
		goto ay
	}
	db = *(*int32)(unsafe.Add(a, uint32(aR)))
	if db == 0 {
		goto ay
	}
	if aT == 0 {
		goto eH
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if db == n6 {
		goto ay
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(an))) = db
ay:
	it = an + 4
	n7 = *(*int32)(unsafe.Add(a, uint32(it)))
	if n7 != 0 {
		goto az
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if dc == 0 {
		goto az
	}
	if aT == 0 {
		goto eI
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if dc == n8 {
		goto az
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(it))) = dc
az:
	iu = an + 8
	n9 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if n9 != 0 {
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if dd == 0 {
		goto l
	}
	if aT == 0 {
		goto eJ
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if dd == oa {
		goto l
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(iu))) = dd
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if aU == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if de == 0 {
		goto m
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+128)))
	df = *(*int32)(unsafe.Add(a, uint32(iv+80)))
	if df != 0 {
		goto eK
	}
	dg = 0
eL:
	ob = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ob != 0 {
		goto aA
	}
	dh = *(*int32)(unsafe.Add(a, uint32(de)))
	if dh == 0 {
		goto aA
	}
	if dg == 0 {
		goto eM
	}
	oc = *(*int32)(unsafe.Add(a, uint32(df)))
	if dh == oc {
		goto aA
	}
eM:
	*(*int32)(unsafe.Add(a, uint32(aU))) = dh
aA:
	iw = aU + 4
	od = *(*int32)(unsafe.Add(a, uint32(iw)))
	if od != 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(de+4)))
	if di == 0 {
		goto m
	}
	if dg == 0 {
		goto eN
	}
	oe = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if di == oe {
		goto m
	}
eN:
	*(*int32)(unsafe.Add(a, uint32(iw))) = di
m:
	g = *(*int32)(unsafe.Add(a, uint32(b+128)))
	of = *(*int32)(unsafe.Add(a, uint32(hm)))
	if of != 0 {
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dj == 0 {
		goto aB
	}
	if g == 0 {
		goto eO
	}
	og = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if dj == og {
		goto aB
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(hm))) = dj
aB:
	oh = *(*int32)(unsafe.Add(a, uint32(hn)))
	if oh != 0 {
		goto bm
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ho)))
	if oi != 0 {
		goto bm
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(b+72)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = ok
bm:
	ol = *(*int32)(unsafe.Add(a, uint32(hp)))
	if ol != 0 {
		goto bn
	}
	om = *(*int32)(unsafe.Add(a, uint32(hq)))
	if om != 0 {
		goto bn
	}
	on = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = on
	oo = *(*int32)(unsafe.Add(a, uint32(b+76)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = oo
bn:
	op = *(*int32)(unsafe.Add(a, uint32(hr)))
	if op != 0 {
		goto aC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if dk == 0 {
		goto aC
	}
	if g == 0 {
		goto eP
	}
	oq = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if dk == oq {
		goto aC
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(hr))) = dk
aC:
	or = *(*int32)(unsafe.Add(a, uint32(hs)))
	if or != 0 {
		goto aD
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if dl == 0 {
		goto aD
	}
	if g == 0 {
		goto eQ
	}
	os = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if dl == os {
		goto aD
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(hs))) = dl
aD:
	ot = *(*int32)(unsafe.Add(a, uint32(ht)))
	if ot != 0 {
		goto aE
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if ou&8 == 0 {
		goto eR
	}
	ix = l0 + 84
	ov = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ov | 2048
eR:
	dm = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if dm == 0 {
		goto aE
	}
	if g == 0 {
		goto eS
	}
	ow = *(*int32)(unsafe.Add(a, uint32(g+64)))
	if dm == ow {
		goto aE
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(ht))) = dm
aE:
	ox = *(*int32)(unsafe.Add(a, uint32(hu)))
	if ox != 0 {
		goto aF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if dn == 0 {
		goto aF
	}
	if g == 0 {
		goto eT
	}
	oy = *(*int32)(unsafe.Add(a, uint32(g+68)))
	if dn == oy {
		goto aF
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(hu))) = dn
aF:
	oz = *(*int32)(unsafe.Add(a, uint32(hv)))
	if oz != 0 {
		goto aG
	}
	oA = *(*int32)(unsafe.Add(a, uint32(hw)))
	if oA != 0 {
		goto aG
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if oB&2 == 0 {
		iC = l0 + 132
		goto eU
	}
	oC = *(*int32)(unsafe.Add(a, _consts[2]))
	oD = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	iy = oD + -1
	do = oC + iy*28
	iz = do + 91548
	if 10 < uint32(iy) {
		goto eV
	}
	iA = do + 97240
eW:
	oE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[3])))
	if oE == l0 {
		goto eX
	}
	iB = iA
eY:
	iC = iB + 16
eU:
	aV = *(*int32)(unsafe.Add(a, uint32(iC)))
	dp = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if dp == 19614240 {
		goto aH
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dp+84)))
	if oF&536870912 != 0 {
		goto aH
	}
	oG = Fn2866(m, dp, 19614240)
	a = m.M
	if oG != 0 {
		goto aH
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	dq = -1
eZ:
	if dq != 0 {
		ds = dq
		goto e0
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if dr == 19614240 {
		goto aI
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dr+84)))
	if oI&536870912 != 0 {
		goto aI
	}
	oJ = Fn2866(m, dr, 19614240)
	a = m.M
	if oJ != 0 {
		goto aI
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	iD = -1
e1:
	ds = iD
e0:
	if ds < 0 {
		goto a
	}
	if ds != 0 {
		goto aG
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = oM
aG:
	oN = *(*int32)(unsafe.Add(a, uint32(hx)))
	if oN != 0 {
		goto aJ
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if dt == 0 {
		goto aJ
	}
	if g == 0 {
		goto e2
	}
	oO = *(*int32)(unsafe.Add(a, uint32(g+108)))
	if dt == oO {
		goto aJ
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(hx))) = dt
aJ:
	oP = *(*int32)(unsafe.Add(a, uint32(hy)))
	if oP != 0 {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if du == 0 {
		goto aK
	}
	if g == 0 {
		goto e3
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(g+112)))
	if du == oQ {
		goto aK
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(hy))) = du
aK:
	iE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if iE != 0 {
		aX = iE
		goto aL
	}
	dv = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if aW == dv {
		aX = dv
		goto aL
	}
	if g == 0 {
		goto e4
	}
	oR = *(*int32)(unsafe.Add(a, uint32(g+136)))
	if aW == oR {
		aX = dv
		goto aL
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(hz))) = aW
	aX = aW
aL:
	iF = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if iF == 0 {
		goto v
	}
	if aX != iF {
		goto v
	}
	iG = l0 + 84
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH&256 == 0 {
		goto v
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(b+86))))
	if oS&2 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH | 131072
v:
	oT = *(*int32)(unsafe.Add(a, uint32(hA)))
	if oT != 0 {
		goto aM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if dw == 0 {
		goto aM
	}
	if g == 0 {
		goto e5
	}
	oU = *(*int32)(unsafe.Add(a, uint32(g+140)))
	if dw == oU {
		goto aM
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(hA))) = dw
aM:
	oV = *(*int32)(unsafe.Add(a, uint32(hB)))
	if oV != 0 {
		goto aN
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if dx == 0 {
		goto aN
	}
	if g == 0 {
		goto e6
	}
	oW = *(*int32)(unsafe.Add(a, uint32(g+144)))
	if dx == oW {
		goto aN
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(hB))) = dx
aN:
	oX = *(*int32)(unsafe.Add(a, uint32(hC)))
	if oX != 0 {
		goto aO
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if dy == 0 {
		goto aO
	}
	if g == 0 {
		goto e7
	}
	oY = *(*int32)(unsafe.Add(a, uint32(g+148)))
	if dy == oY {
		goto aO
	}
e7:
	*(*int32)(unsafe.Add(a, uint32(hC))) = dy
aO:
	oZ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if oZ != 0 {
		goto aP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if dz == 0 {
		goto aP
	}
	if g == 0 {
		goto e8
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(g+152)))
	if dz == o0 {
		goto aP
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(hD))) = dz
aP:
	o1 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if o1 != 0 {
		goto aQ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if dA == 0 {
		goto aQ
	}
	if g == 0 {
		goto e9
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(g+164)))
	if dA == o2 {
		goto aQ
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(hE))) = dA
aQ:
	o3 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if o3 != 0 {
		goto aR
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if dB == 0 {
		goto aR
	}
	if g == 0 {
		goto fa
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(g+196)))
	if dB == o4 {
		goto aR
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(hF))) = dB
aR:
	iI = 84
	iJ = l0 + iI
	dC = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = 16384
	iL = dC & iK
	iM = *(*int32)(unsafe.Add(a, uint32(b+iI)))
	if iL != iM&iK {
		goto fb
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if o5 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+160)))
	if aY == 0 {
		goto f
	}
	if g == 0 {
		dD = aY
		goto aS
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(g+160)))
	if aY != o6 {
		dD = aY
		goto aS
	}
f:
	if dC&96 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iM&96 | dC
bl:
	iN = hG + -1
	if iN != 0 {
		cq = cq + 4
		hG = iN
		goto dO
	}
dN:
	if h == 0 {
		goto bo
	}
	iO = l0 + 40
	o9 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if o9 != 0 {
		goto fc
	}
	pa = *(*int32)(unsafe.Add(a, uint32(h+40)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = pa
fc:
	iP = l0 + 48
	pb = *(*int32)(unsafe.Add(a, uint32(iP)))
	if pb != 0 {
		goto fd
	}
	pc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = pc
fd:
	iQ = l0 + 52
	pd = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if pd != 0 {
		goto fe
	}
	pe = *(*int32)(unsafe.Add(a, uint32(h+52)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = pe
fe:
	iR = l0 + 56
	pf = *(*int32)(unsafe.Add(a, uint32(iR)))
	if pf != 0 {
		goto ff
	}
	pg = *(*int32)(unsafe.Add(a, uint32(h+56)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = pg
ff:
	iS = l0 + 80
	ph = *(*int32)(unsafe.Add(a, uint32(iS)))
	if ph != 0 {
		goto bo
	}
	pi = *(*int32)(unsafe.Add(a, uint32(h+80)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = pi
bo:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	iT = 17408
	if ao&iT != iT {
		goto bp
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	if iU == 0 {
		goto fg
	}
	if iU != 138 {
		goto bp
	}
fg:
	pj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = pj
	pk = *(*int32)(unsafe.Add(a, _consts[10]))
	pl = Fn4454(m, pk, 16787161, j)
	a = m.M
	goto a
c:
	fB = J + 28
	lf = *(*int32)(unsafe.Add(a, uint32(fB)))
	if lf != 0 {
		J = fB
		goto cK
	}
	goto a9
cL:
	if !(uint32(k) <= 383) {
		X = -384
		Y = 52
		goto p
	}
	if !(uint32(k) <= 371) {
		X = -372
		Y = 56
		goto p
	}
	if !(uint32(k) <= 227) {
		X = -228
		Y = 48
		goto p
	}
	if uint32(k) < 212 {
		by = l0
		fk = k
		goto cM
	}
	X = -212
	Y = 40
	goto p
cN:
	if !(uint32(k) <= 383) {
		aa = -384
		ab = 52
		goto q
	}
	if !(uint32(k) <= 371) {
		aa = -372
		ab = 56
		goto q
	}
	if !(uint32(k) <= 227) {
		aa = -228
		ab = 48
		goto q
	}
	if !(212 <= uint32(k)) {
		fm = k
		bz = aA
		goto cO
	}
	aa = -212
	ab = 40
	goto q
cP:
	if Z != fh {
		goto c
	}
	fo = 60
	fp = fi
	goto cQ
D:
	k4 = Fn1989(m, L, k1)
	a = m.M
	bC = k4
	goto cR
cS:
	ac = 0
	la = *(*int32)(unsafe.Add(a, uint32(J)))
	n = Fn2864(m, 19580768, ac)
	a = m.M
	if n == ac {
		aB = ac
		goto w
	}
	Fn2390(m, n)
	a = m.M
	if l0 == 0 {
		goto bq
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ft {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ft + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = l0
	fu = Fn3490(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = fu
	if fu != 0 {
		goto fh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		aB = ac
		goto w
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		aB = ac
		goto w
	}
	Fn2323(m, n)
	a = m.M
	p = 0
fi:
	if p == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bA)))
	bH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if lb&32 != 0 {
		goto fj
	}
	if bH == 19614240 {
		goto fk
	}
	lc = Fn2866(m, bH, 19614240)
	a = m.M
	if lc == 0 {
		goto fl
	}
fk:
	ld = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ld, 16789825)
	a = m.M
	bI = -1
br:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < bI {
		goto fm
	}
	if 1073741823 < aC {
		goto a
	}
	fz = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fz
	if fz != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
	goto a
cT:
	fr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fr {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fr + 1
fn:
	fs = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < fs {
		goto fo
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = fs + 1
fo:
	k9 = Fn1946(m, L, bD, k5)
	a = m.M
	bF = k9
	goto ba
cV:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bF = -1
	goto ba
w:
	p = aB
	goto fi
fh:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = fq
	*(*int32)(unsafe.Add(a, uint32(n+20))) = J
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 0
	aB = n
	goto w
fj:
	fx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fx {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fx + 1
fp:
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fy {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fy + 1
fq:
	le = Fn1946(m, L, bG, p)
	a = m.M
	bI = le
	goto br
fl:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bI = -1
	goto br
fm:
	if 1073741823 < aC {
		goto c
	}
	fA = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fA
	if fA != 0 {
		goto c
	}
	Fn2323(m, p)
	a = m.M
	goto c
cZ:
	fH = l0 + 132
	goto c4
c0:
	fF = fE
	goto c1
c2:
	fG = fE
	goto c3
c6:
	lr = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 0
	q = Fn2864(m, 19580204, ae)
	a = m.M
	if q == ae {
		aD = ae
		goto x
	}
	Fn2390(m, q)
	a = m.M
	if l0 == 0 {
		goto bs
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = l0
	fJ = Fn3490(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = fJ
	if fJ != 0 {
		goto fr
	}
	fK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fK {
		aD = ae
		goto x
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fL
	if fL != 0 {
		aD = ae
		goto x
	}
	Fn2323(m, q)
	a = m.M
	B = 0
	goto bd
x:
	B = aD
	goto bd
fr:
	*(*int32)(unsafe.Add(a, uint32(q+20))) = ad
	*(*int32)(unsafe.Add(a, uint32(q+16))) = 0
	aD = q
	goto x
c7:
	fT = l0 + 132
	goto dc
c8:
	fR = fQ
	goto c9
da:
	fS = fQ
	goto db
r:
	K = aF
	goto df
de:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = aE
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 0
	aF = r
	goto r
dg:
	f5 = l0 + 132
	goto dl
dh:
	f3 = f2
	goto di
dj:
	f4 = f2
	goto dk
F:
	lL = Fn1989(m, N, 19700160)
	a = m.M
	bT = lL
	goto dm
dn:
	lX = 19700160
	lY = 19619644
	b2 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if lZ&32 != 0 {
		goto fs
	}
	if b2 == 19614240 {
		goto ft
	}
	l3 = Fn2866(m, b2, 19614240)
	a = m.M
	if l3 == 0 {
		goto fu
	}
ft:
	l4 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, l4, 16789825)
	a = m.M
	b3 = -1
bt:
	if b3 < 0 {
		goto a
	}
	goto bi
do:
	l = f6 + 1
	goto dp
n:
	aJ = ai - l
	goto dr
h:
	f8 = O + -5
	f9 = O + -4
fv:
	ga = 4
	gb = f8 + ga
	bW = f9 + ga
	gc = *(*int32)(unsafe.Add(a, uint32(bW)))
	gd = -2139062144
	if (16843008-gc|gc)&gd == gd {
		f8 = gb
		f9 = bW
		goto fv
	}
	ge = gb
	bX = bW
fw:
	gf = 1
	gg = ge + gf
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if lR != 0 {
		ge = gg
		bX = bX + gf
		goto fw
	}
	ai = gg
	goto n
dq:
	aG = l + 1
	if aG&3 == 0 {
		O = aG
		goto h
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if lO == 0 {
		ai = aG
		goto n
	}
	aH = l + 2
	if aH&3 == 0 {
		O = aH
		goto h
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if lP == 0 {
		ai = aH
		goto n
	}
	f7 = 3
	aI = l + f7
	if aI&f7 == 0 {
		O = aI
		goto h
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if lQ == 0 {
		ai = aI
		goto n
	}
	bV = l + 4
	if bV&3 != 0 {
		ai = bV
		goto n
	}
	O = bV
	goto h
ds:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if gh != 0 {
		goto fx
	}
	gm = l
	gn = 0
fy:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	gp = gn - lS
	goto dt
fx:
	bY = ah + 1
	P = l
	bZ = aJ + -1
	aj = gh
fz:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aj&255 != gi {
		aK = P
		aL = aj
		goto aT
	}
	if gi == 0 {
		aK = P
		aL = aj
		goto aT
	}
	if bZ == 0 {
		aK = P
		aL = aj
		goto aT
	}
	gj = 1
	gk = P + gj
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if gl != 0 {
		bY = bY + gj
		P = gk
		bZ = bZ + -1
		aj = gl
		goto fz
	}
	aK = gk
	aL = 0
aT:
	gm = aK
	gn = aL & 255
	goto fy
t:
	gD = Q + 1
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	gs = lW
	Q = gD
	goto du
dv:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if lV == 10 {
		goto s
	}
	goto t
dw:
	b0 = Q + 1
	R = gu
	b1 = 5
	ak = gv
fA:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ak&255 != gw {
		aM = R
		aN = ak
		goto aU
	}
	if gw == 0 {
		aM = R
		aN = ak
		goto aU
	}
	if b1 == 0 {
		aM = R
		aN = ak
		goto aU
	}
	gx = 1
	gy = R + gx
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gz != 0 {
		b0 = b0 + gx
		R = gy
		b1 = b1 + -1
		ak = gz
		goto fA
	}
	aM = gy
	aN = 0
aU:
	gA = aM
	gB = aN & 255
	goto dx
fs:
	gE = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < gE {
		goto fB
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = gE + 1
fB:
	gF = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < gF {
		goto fC
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = gF + 1
fC:
	l5 = Fn1946(m, N, lX, lY)
	a = m.M
	b3 = l5
	goto bt
fu:
	Fn4503(m, 16937485, 2799)
	a = m.M
	b3 = -1
	goto bt
dz:
	gH = 0
	l8 = Fn3308(m, b4, gG, 1, gH, gH)
	a = m.M
	C = l8
	goto dA
dB:
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < gI {
		goto fD
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = gI + 1
fD:
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gJ + 1
fE:
	md = Fn1946(m, N, l9, C)
	a = m.M
	b6 = md
	goto bj
dD:
	Fn4503(m, 16937485, 2799)
	a = m.M
	b6 = -1
	goto bj
fF:
	qd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = qd
	qe = *(*int32)(unsafe.Add(a, _consts[10]))
	qf = Fn4454(m, qe, 16793962, j+16)
	a = m.M
	goto a
G:
	px = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if px != 0 {
		goto bu
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if py&2 == 0 {
		goto fG
	}
	pz = *(*int32)(unsafe.Add(a, _consts[2]))
	pA = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	iV = pA + -1
	dE = pz + iV*28
	iW = dE + 91548
	if 10 < uint32(iV) {
		goto fH
	}
	iX = dE + 97240
fI:
	pB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[3])))
	if pB == l0 {
		goto fJ
	}
	iY = iX
fK:
	iZ = iY + 16
fL:
	aZ = *(*int32)(unsafe.Add(a, uint32(iZ)))
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if dF == 19614240 {
		goto aV
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dF+84)))
	if pC&536870912 != 0 {
		goto aV
	}
	pD = Fn2866(m, dF, 19614240)
	a = m.M
	if pD != 0 {
		goto aV
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	dG = -1
fM:
	if dG < 0 {
		goto a
	}
	if dG != 0 {
		goto bu
	}
	pF = 19700848
	pG = 19619644
	dH = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(dH+87))))
	if pH&32 != 0 {
		goto fN
	}
	if dH == 19614240 {
		goto fO
	}
	pI = Fn2866(m, dH, 19614240)
	a = m.M
	if pI == 0 {
		goto fP
	}
fO:
	pJ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, pJ, 16789825)
	a = m.M
	dI = -1
bv:
	if dI < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 738
bu:
	if l2 == 0 {
		goto bw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2+8)))
	if i3 < 1 {
		goto bw
	}
	i4 = i3
	dJ = i2 + 16
fQ:
	y = *(*int32)(unsafe.Add(a, uint32(dJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(y+4)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL+84)))
	if -1 < pM {
		goto fR
	}
	dK = -1
	o = Fn1809(m, l0)
	a = m.M
	if o == 0 {
		F = dK
		goto d
	}
	E = Fn3643(m, l0, 0)
	a = m.M
	if E != 0 {
		goto fS
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i5 {
		F = dK
		goto d
	}
	dL = -1
	i6 = i5 + dL
	*(*int32)(unsafe.Add(a, uint32(o))) = i6
	if i6 == 0 {
		dR = dL
		dS = o
		goto aW
	}
	F = dL
d:
	if F < 0 {
		goto a
	}
fR:
	jp = i4 + -1
	if jp != 0 {
		i4 = jp
		dJ = dJ + 4
		goto fQ
	}
bw:
	if l1 == 0 {
		goto bx
	}
	a0 = 0
	pV = m.G0
	jq = 16
	a1 = pV - jq
	m.G0 = a1
	jr = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if jr&jq == a0 {
		aq = a0
		goto y
	}
	if jr&512 != 0 {
		goto fT
	}
	pW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = pW
	pX = *(*int32)(unsafe.Add(a, _consts[4]))
	pY = Fn4454(m, pX, 16881413, a1)
	a = m.M
	aq = -1
y:
	m.G0 = a1 + 16
	if aq < 0 {
		goto a
	}
	p3 = m.G0
	a2 = p3 - 16
	m.G0 = a2
	jv = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if jv&16384 == 0 {
		goto by
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if p4 != 0 {
		goto by
	}
	dU = 16855556
bz:
	p6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = p6
	p7 = *(*int32)(unsafe.Add(a, _consts[4]))
	p8 = Fn4454(m, p7, dU, a2)
	a = m.M
	a3 = -1
aX:
	m.G0 = a2 + 16
	if a3 < 0 {
		goto a
	}
	if l2 == 0 {
		goto bx
	}
	jx = l0 + 84
	p9 = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = p9 | 4096
bx:
	jy = l0 + 84
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jz&2 == 0 {
		goto fU
	}
	qa = *(*int32)(unsafe.Add(a, _consts[2]))
	qb = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	jA = qb + -1
	dV = qa + jA*28
	jB = dV + 91548
	if 10 < uint32(jA) {
		goto fV
	}
	jC = dV + 97240
fW:
	qc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[3])))
	if qc == l0 {
		goto fX
	}
	jD = jC
fY:
	*(*int32)(unsafe.Add(a, uint32(jD+8))) = 0
fZ:
	dX = 0
	goto aZ
f0:
	i = 1073741824
	goto b
aY:
	i = 0
	goto b
dJ:
	u = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if u < 1 {
		goto aY
	}
	D = b8 + 16
	ch = D
	g3 = u
f1:
	mq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if mq == b7 {
		goto f0
	}
	g4 = g3 + -1
	if g4 != 0 {
		ch = ch + 4
		g3 = g4
		goto f1
	}
	g5 = u
	ci = D
f2:
	mr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if mr != 19638356 {
		goto f3
	}
	i = -2147483648
	goto b
f4:
	cb = h
f5:
	if cb != 19610276 {
		goto f6
	}
	i = 16777216
	goto b
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(ca+128)))
	if gW != 0 {
		ca = gW
		goto dL
	}
	goto f4
f7:
	cc = h
f8:
	if cc != 19575216 {
		goto f9
	}
	i = 134217728
	goto b
f6:
	gX = *(*int32)(unsafe.Add(a, uint32(cb+128)))
	if gX != 0 {
		cb = gX
		goto f5
	}
	goto f7
ga:
	cd = h
gb:
	if cd != 19646544 {
		goto gc
	}
	i = 268435456
	goto b
f9:
	gY = *(*int32)(unsafe.Add(a, uint32(cc+128)))
	if gY != 0 {
		cc = gY
		goto f8
	}
	goto ga
gd:
	ce = h
ge:
	if ce != 19637168 {
		goto gf
	}
	i = 67108864
	goto b
gc:
	gZ = *(*int32)(unsafe.Add(a, uint32(cd+128)))
	if gZ != 0 {
		cd = gZ
		goto gb
	}
	goto gd
gg:
	cf = h
gh:
	if cf != 19608672 {
		goto gi
	}
	i = 33554432
	goto b
gf:
	g0 = *(*int32)(unsafe.Add(a, uint32(ce+128)))
	if g0 != 0 {
		ce = g0
		goto ge
	}
	goto gg
gj:
	cg = h
gk:
	if cg != 19611248 {
		goto gl
	}
	i = 536870912
	goto b
gi:
	g1 = *(*int32)(unsafe.Add(a, uint32(cf+128)))
	if g1 != 0 {
		cf = g1
		goto gh
	}
	goto gj
gl:
	g2 = *(*int32)(unsafe.Add(a, uint32(cg+128)))
	if g2 != 0 {
		cg = g2
		goto gk
	}
	goto aY
gm:
	g7 = u
	cj = D
gn:
	ms = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ms != 19610276 {
		goto gp
	}
	i = 16777216
	goto b
f3:
	g6 = g5 + -1
	if g6 != 0 {
		g5 = g6
		ci = ci + 4
		goto f2
	}
	goto gm
gq:
	g9 = u
	ck = D
gr:
	mt = *(*int32)(unsafe.Add(a, uint32(ck)))
	if mt != 19575216 {
		goto gs
	}
	i = 134217728
	goto b
gp:
	g8 = g7 + -1
	if g8 != 0 {
		g7 = g8
		cj = cj + 4
		goto gn
	}
	goto gq
gt:
	hb = u
	cl = D
gu:
	mu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if mu != 19646544 {
		goto gv
	}
	i = 268435456
	goto b
gs:
	ha = g9 + -1
	if ha != 0 {
		g9 = ha
		ck = ck + 4
		goto gr
	}
	goto gt
gw:
	hd = u
	cm = D
gx:
	mv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if mv != 19637168 {
		goto gy
	}
	i = 67108864
	goto b
gv:
	hc = hb + -1
	if hc != 0 {
		hb = hc
		cl = cl + 4
		goto gu
	}
	goto gw
gz:
	hf = u
	cn = D
gA:
	mw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if mw != 19608672 {
		goto gB
	}
	i = 33554432
	goto b
gy:
	he = hd + -1
	if he != 0 {
		hd = he
		cm = cm + 4
		goto gx
	}
	goto gz
gC:
	hh = u
	co = D
gD:
	mx = *(*int32)(unsafe.Add(a, uint32(co)))
	if mx == 19611248 {
		goto gE
	}
	hi = hh + -1
	if hi == 0 {
		goto aY
	}
	hh = hi
	co = co + 4
	goto gD
gB:
	hg = hf + -1
	if hg != 0 {
		hf = hg
		cn = cn + 4
		goto gA
	}
	goto gC
gE:
	i = 536870912
	goto b
dP:
	f = hH
	goto dQ
eq:
	aQ = ih
	goto er
ev:
	x = ik
	goto ew
eF:
	aT = is
	goto eG
eK:
	dg = iv
	goto eL
eV:
	iA = iz
	goto eW
eX:
	iB = iz
	goto eY
aH:
	oH = Fn1989(m, aV, 19700220)
	a = m.M
	dq = oH
	goto eZ
aI:
	oK = Fn1989(m, aV, 19700848)
	a = m.M
	iD = oK
	goto e1
aS:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dD
	goto f
fb:
	if iL == 0 {
		goto f
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if o7 != 0 {
		goto f
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b+160)))
	if o8 != 138 {
		goto f
	}
	dD = 363
	goto aS
bp:
	if ao&16 == 0 {
		goto bA
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if 4294967293 < uint32(pm+-1) {
		goto gF
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = pn
	po = *(*int32)(unsafe.Add(a, _consts[10]))
	pp = Fn4454(m, po, 16794039, j+48)
	a = m.M
	goto a
bA:
	if ao&8 == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	switch pt + 16 {
	case 0, 16:
		goto gG
	default:
		goto fF
	}
gF:
	if ao&16384 == 0 {
		pq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(j)+64)) = pq
		pr = *(*int32)(unsafe.Add(a, _consts[4]))
		ps = Fn4454(m, pr, 16881559, j+64)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = -1
	goto bA
gG:
	if ao&16384 == 0 {
		pu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = pu
		pv = *(*int32)(unsafe.Add(a, _consts[4]))
		pw = Fn4454(m, pv, 16881636, j+32)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = -16
	goto G
fG:
	iZ = l0 + 132
	goto fL
fH:
	iX = iW
	goto fI
fJ:
	iY = iW
	goto fK
aV:
	pE = Fn1989(m, aZ, 19700848)
	a = m.M
	dG = pE
	goto fM
fN:
	i0 = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < i0 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = i0 + 1
gH:
	i1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < i1 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = i1 + 1
gI:
	pK = Fn1946(m, aZ, pF, pG)
	a = m.M
	dI = pK
	goto bv
fP:
	Fn4503(m, 16937485, 2799)
	a = m.M
	dI = -1
	goto bv
aW:
	Fn2323(m, dS)
	a = m.M
	F = dR
	goto d
fS:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	if pN&2 == 0 {
		goto gJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[2]))
	pP = *(*int32)(unsafe.Add(a, uint32(y+180)))
	i7 = pP + -1
	dM = pO + i7*28
	i8 = dM + 91548
	if 10 < uint32(i7) {
		goto gK
	}
	i9 = dM + 97240
gL:
	pQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
	if pQ == y {
		goto gM
	}
	ja = i9
gN:
	jb = ja + 20
gO:
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if jc != 0 {
		dP = jc
		goto bB
	}
	ap = Fn1927(m)
	a = m.M
	if ap == 0 {
		goto gP
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	if pR&2 == 0 {
		goto gQ
	}
	pS = *(*int32)(unsafe.Add(a, _consts[2]))
	pT = *(*int32)(unsafe.Add(a, uint32(y+180)))
	jd = pT + -1
	dN = pS + jd*28
	je = dN + 91548
	if 10 < uint32(jd) {
		goto gR
	}
	jf = dN + 97240
gS:
	pU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[3])))
	if pU == y {
		goto gT
	}
	jg = jf
gU:
	*(*int32)(unsafe.Add(a, uint32(jg+20))) = ap
	dP = ap
bB:
	dQ = Fn1964(m, dP, o, E)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jl {
		goto bC
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jm
	if jm != 0 {
		goto bC
	}
	Fn2323(m, E)
	a = m.M
bC:
	jn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jn {
		F = dQ
		goto d
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jo
	if jo != 0 {
		F = dQ
		goto d
	}
	dR = dQ
	dS = o
	goto aW
gJ:
	jb = y + 180
	goto gO
gK:
	i9 = i8
	goto gL
gM:
	ja = i8
	goto gN
gQ:
	*(*int32)(unsafe.Add(a, uint32(y+180))) = ap
	dP = ap
	goto bB
gP:
	jh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ji
	if ji != 0 {
		goto bD
	}
	Fn2323(m, o)
	a = m.M
bD:
	jj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jj {
		F = dK
		goto d
	}
	dO = -1
	jk = jj + dO
	*(*int32)(unsafe.Add(a, uint32(E))) = jk
	if jk == 0 {
		dR = dO
		dS = E
		goto aW
	}
	F = dO
	goto d
gR:
	jf = je
	goto gS
gT:
	jg = je
	goto gU
fT:
	js = l0 + 444
	pZ = *(*int32)(unsafe.Add(a, uint32(js)))
	if pZ != 0 {
		goto gV
	}
	jt = Fn2053(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	if jt == 0 {
		p0 = Fn4493(m)
		a = m.M
		aq = -1
		goto y
	}
gV:
	p1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if p1 != 0 {
		aq = a0
		goto y
	}
	ju = l0 + 84
	p2 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = p2 | 4
	aq = a0
	goto y
by:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if jv&16 == 0 {
		goto gW
	}
	if dT == -1 {
		goto gX
	}
	dU = 16888082
	goto bz
gW:
	if dT <= 7 {
		goto gY
	}
	a3 = 0
	goto aX
gX:
	a3 = 0
	goto aX
gY:
	jw = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if jw < p5+dT {
		a3 = jw
		goto aX
	}
	dU = 16868553
	goto bz
fU:
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz & -8195
	goto fZ
fV:
	jC = jB
	goto fW
fX:
	jD = jB
	goto fY
bL:
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF & -8195
	dX = -1
	goto aZ
bM:
	jJ = jI
	goto bN
bO:
	jK = jI
	goto bP
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, kH, bu, kI, Z, kJ, df, kK, dg, kL, dh, di, aN, bv, dj, kM int32
	var dk, kN, bw, bx, dl, kO, dm, kP, dn, do, dp, kQ, kR, dq, dr, kS int32
	var ds, kT, dt, du, j, dv, kU, kV, h, i, c, kW, dw, kX, dx, kY int32
	var dy, dz, dA, kZ, k0, k1, dB, k2, dC, dD, dE, k3, k4, dF, k5, dG int32
	var k6, dH, dI, dJ, k7, by, k8, dK, aO, k9, dL, la, dM, lb, dN, dO int32
	var lc, dP, ld, dQ, dR, dS, le, lf, dT, lg, dU, lh, dV, dW, dX, li int32
	var dY, lj, dZ, d0, bz, d1, d2, d3, lk, d4, d5, ll, d6, bA, lm, d7 int32
	var ln, d8, d9, ea, lo, lp, eb, lq, ec, lr, ed, ee, ef, ls, lt, eg int32
	var lu, eh, lv, ei, ej, ek, lw, el, lx, em, en, eo, ly, lz, ep, lA int32
	var eq, lB, er, es, et, lC, lD, eu, lE, ev, lF, ew, ex, ey, lG, lH int32
	var ez, lI, eA, lJ, eB, eC, aa, lK, lL, eD, lM, lN, r, bB, lO, lP int32
	var bC, eE, eF, bD, lQ, eG, eH, lR, eI, lS, eJ, lT, eK, eL, eM, eN int32
	var lU, lV, lW, eO, lX, eP, lY, eQ, eR, eS, eT, lZ, l3, l4, eU, ab int32
	var eV, eW, l5, eX, l6, eY, eZ, l7, e0, e1, l8, e2, l9, e3, ma, e4 int32
	var e5, e6, mb, mc, md, e7, me, e8, mf, e9, fa, fb, mg, mh, mi, fc int32
	var ac, mj, mk, fd, ml, mm, s, bE, mn, mo, bF, fe, ad, mp, mq, ff int32
	var mr, ms, t, bG, mt, mu, bH, fg, bI, bJ, fh, mv, mw, bK, fi, fj int32
	var mx, fk, my, fl, fm, fn, mz, mA, mB, fo, ae, mC, mD, fp, mE, mF int32
	var u, bL, mG, mH, bM, fq, af, mI, mJ, fr, mK, mL, v, bN, mM, mN int32
	var bO, fs, ft, mO, mP, bP, aP, fu, bQ, fv, mQ, mR, fw, aQ, ag, mS int32
	var mT, fx, mU, mV, w, bR, mW, mX, bS, fy, ah, mY, mZ, fz, m0, m1 int32
	var x, bT, m2, m3, bU, fA, fB, m4, m5, bV, aR, fC, bW, fD, m6, m7 int32
	var fE, aS, ai, m8, m9, fF, na, nb, y, bX, nc, nd, bY, fG, aj, ne int32
	var nf, fH, ng, nh, z, bZ, ni, nj, b0, fI, fJ, nk, nl, b1, aT, fK int32
	var b2, fL, nm, nn, fM, aU, ak, no, np, fN, nq, nr, A, b3, ns, nt int32
	var b4, fO, al, nu, nv, fP, nw, nx, B, b5, ny, nz, b6, fQ, nA, fR int32
	var nB, nC, fS, nD, fT, nE, fU, fV, fW, nF, nG, fX, nH, fY, nI, fZ int32
	var f0, f1, nJ, nK, b7, aV, f2, b8, f3, nL, nM, f4, aW, am, nN, nO int32
	var f5, nP, nQ, C, b9, nR, nS, ca, f6, nT, f7, nU, f8, nV, f9, ga int32
	var gb, nW, gc, nX, gd, ge, gf, nY, nZ, an, n0, n1, gg, n2, n3, D int32
	var cb, n4, n5, cc, gh, gi, n6, gj, n7, gk, gl, gm, n8, n9, ao, oa int32
	var ob, gn, oc, od, E, cd, oe, of, ce, gp, gq, og, gr, oh, gs, gt int32
	var gu, oi, gv, oj, gw, gx, gy, ok, ol, gz, om, gA, on, gB, gC, gD int32
	var oo, gE, op, gF, gG, cf, oq, cg, or, gH, os, ot, gI, ch, gJ, ci int32
	var ou, gK, ov, gL, ow, gM, ox, gN, gO, gP, oy, oz, gQ, gR, gS, oA int32
	var gT, oB, gU, gV, gW, oC, oD, cj, ck, oE, ap, gX, oF, aq, cl, oG int32
	var gY, oH, gZ, oI, oJ, cm, g0, cn, g1, oK, oL, g2, oM, aX, ar, oN int32
	var oO, g3, oP, oQ, F, co, oR, oS, cp, g4, as, oT, oU, g5, oV, oW int32
	var G, cq, oX, oY, cr, g6, g7, g8, g9, oZ, o0, o1, ha, cs, hb, hc int32
	var o2, hd, o3, he, hf, hg, o4, o5, o6, hh, ct, hi, o7, hj, o8, hk int32
	var hl, o9, hm, at, hn, pa, pb, au, pc, ho, hp, aY, av, pd, pe, hq int32
	var pf, pg, H, cu, ph, pi, cv, hr, hs, pj, ht, pk, hu, hv, hw, pl int32
	var pm, cw, hx, hy, pn, hz, po, hA, hB, pp, hC, aw, hD, pq, hE, pr int32
	var hF, hG, hH, ps, pt, ax, pu, hI, hJ, aZ, ay, pv, pw, hK, px, py int32
	var I, cx, pz, pA, cy, hL, hM, pB, pC, hN, az, pD, pE, hO, pF, pG int32
	var J, cz, pH, pI, cA, hP, hQ, hR, pJ, hS, pK, hT, hU, aA, hV, pL int32
	var pM, aB, pN, hW, hX, a0, pO, K, pP, cB, cC, pQ, pR, pS, cD, cE int32
	var hY, hZ, pT, pU, pV, h0, cF, pW, pX, pY, L, h1, cG, pZ, a1, cH int32
	var p0, p1, h2, p2, d, p3, a2, h3, h4, a3, p4, p5, p6, e, h5, cI int32
	var h6, p7, p8, h7, a4, h8, h9, a5, p9, qa, l, a6, qb, qc, ia, qd int32
	var ib, qe, ic, id, n, ie, ig, ih, ii, ij, N, cJ, ik, il, a7, im int32
	var in, a8, io, ip, cK, qf, a9, cL, qg, qh, iq, qi, f, qj, ba, ir int32
	var is, bb, qk, ql, qm, g, it, cM, iu, qn, qo, iv, bc, iw, ix, bd int32
	var qp, qq, o, be, qr, qs, iy, qt, iz, qu, iA, iB, p, iC, iD, iE int32
	var iF, iG, O, cN, iH, iI, bf, iJ, iK, bg, iL, iM, qv, bh, iN, qw int32
	var P, iO, qx, iP, iQ, qy, iR, qz, iS, bi, iT, iU, bj, cO, iV, qA int32
	var bk, qB, iW, qC, iX, iY, iZ, i0, qD, i1, qE, cP, aC, qF, qG, i2 int32
	var qH, qI, Q, cQ, qJ, qK, cR, i3, q, i4, i5, qL, R, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, cS, cT, qV, i6, qW, i7, i8, i9, qX, qY int32
	var aD, qZ, ja, jb, bl, jc, q0, bm, q1, jd, q2, je, jf, jg, jh, q3 int32
	var ji, q4, cU, jj, q5, jk, q6, jl, jm, jn, cV, q7, q8, jo, q9, ra int32
	var cW, rb, jp, rc, jq, jr, bn, js, rd, re, aE, rf, jt, ju, bo, jv int32
	var rg, rh, aF, ri, rj, jw, rk, rl, S, cX, rm, rn, cY, jx, jy, ro int32
	var rp, aG, rq, rr, jz, rs, rt, T, cZ, ru, rv, c0, jA, aH, rw, rx int32
	var jB, ry, rz, U, c1, rA, rB, c2, jC, jD, rC, rD, jE, jF, jG, rE int32
	var aI, rF, rG, jH, rH, rI, V, c3, rJ, rK, c4, jI, jJ, jK, rL, rM int32
	var aJ, rN, rO, jL, rP, rQ, W, c5, rR, rS, c6, jM, jN, rT, rU, jO int32
	var bp, jP, rV, rW, aK, rX, jQ, jR, bq, aL, rY, rZ, jS, r0, r1, X int32
	var c7, r2, r3, c8, jT, c9, da, jU, r4, r5, db, jV, jW, r6, jX, r7 int32
	var jY, jZ, j0, r8, r9, sa, j1, aM, sb, sc, j2, sd, se, Y, dc, sf int32
	var sg, dd, j3, j4, br, j5, sh, j6, si, j7, j8, j9, sj, ka, sk, kb int32
	var kc, kd, sl, sm, sn, ke, de, kf, so, kg, sp, kh, ki, kj, sq, sr int32
	var ss, kk, kl, st, km, su, kn, ko, kp, sv, kq, sw, kr, ks, kt, sx int32
	var ku, sy, kv, kw, kx, sz, sA, ky, sB, kz, sC, kA, kB, kC, sD, sE int32
	var kD, sF, kE, sG, kF, kG, sH, b int32
	var bs, bt int64
	var sI, sJ float64
	_, _, _, _, _, _ = kI, kJ, kW, k9, qP, qT
	k = -1
	kH = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch kH + k {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	case 3:
		goto bi
	case 4:
		goto bj
	case 5:
		goto bk
	case 6:
		goto bl
	case 7:
		goto bm
	case 8:
		goto bn
	case 9:
		goto bo
	case 10:
		goto bp
	case 11:
		goto bq
	case 12:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	case 18:
		goto bx
	case 19:
		goto by
	case 20:
		goto bz
	case 21:
		goto bA
	case 22:
		goto bB
	case 23:
		goto bC
	case 24:
		goto bD
	case 25:
		goto bE
	case 26:
		goto bF
	case 27:
		goto bG
	case 28:
		goto bH
	default:
	}
	sH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, sH, 16921430)
	a = m.M
	b = k
a:
	return b
b:
	return 0
bg:
	if l2 == 0 {
		goto bI
	}
	kt = 17021886
	sx = Fn9540(m, kt)
	a = m.M
	ku = l0 + 20
	sy = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = 0
	kw = Fn3392(m, l0, kt, sx, 1, kv, kv)
	a = m.M
	if -1 < kw {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = sy
bJ:
	if kw == -1 {
		b = -1
		goto a
	}
bI:
	kx = -1
	sz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sA = Fn3927(m, l0, sz, 15)
	a = m.M
	if sA == kx {
		b = kx
		goto a
	}
	ky = 17031769
	sB = Fn9540(m, ky)
	a = m.M
	kz = l0 + 20
	sC = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = 0
	kB = Fn3392(m, l0, ky, sB, 1, kA, kA)
	a = m.M
	if -1 < kB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = sC
bK:
	if kB == -1 {
		b = -1
		goto a
	}
	kC = -1
	sD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	sE = Fn3927(m, l0, sD, 15)
	a = m.M
	if sE == kC {
		b = kC
		goto a
	}
	if l2 == 0 {
		goto b
	}
	kD = 17021884
	sF = Fn9540(m, kD)
	a = m.M
	kE = l0 + 20
	sG = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = 0
	kG = Fn3392(m, l0, kD, sF, 1, kF, kF)
	a = m.M
	if -1 < kG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = sG
bL:
	if kG != -1 {
		goto b
	}
	b = -1
	goto a
bG:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j4 == 0 {
		goto bM
	}
	br = *(*int32)(unsafe.Add(a, uint32(j4)))
	if br != 0 {
		goto bN
	}
bM:
	j5 = 17021373
	sh = Fn9540(m, j5)
	a = m.M
	j6 = l0 + 20
	si = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = 0
	j8 = Fn3392(m, l0, j5, sh, 1, j7, j7)
	a = m.M
	if -1 < j8 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = si
bO:
	return j8
bF:
	aL = 91
	rY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rY) < uint32(aL) {
		goto bP
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rZ-jS {
		X = jS
		goto J
	}
bP:
	r0 = Fn3247(m, l0, 1, aL)
	a = m.M
	if 0 <= r0 {
		goto bQ
	}
	jT = -1
bR:
	if jT == -1 {
		b = k
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c9 == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da < 1 {
		goto e
	}
	jU = -1
	r4 = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	r5 = Fn3927(m, l0, r4, 1)
	a = m.M
	if r5 == jU {
		b = jU
		goto a
	}
	if da == 1 {
		goto e
	}
	db = 12
	jV = da + -1
bS:
	jW = 17032464
	r6 = Fn9540(m, jW)
	a = m.M
	jX = l0 + 20
	r7 = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = 0
	jZ = Fn3392(m, l0, jW, r6, 1, jY, jY)
	a = m.M
	if -1 < jZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = r7
bT:
	if jZ == -1 {
		goto bU
	}
	j0 = -1
	r8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8+db)))
	sa = Fn3927(m, l0, r9, 1)
	a = m.M
	if sa == j0 {
		b = j0
		goto a
	}
	j1 = jV + -1
	if j1 == 0 {
		goto e
	}
	db = db + 4
	jV = j1
	goto bS
bE:
	jO = 4
	bp = *(*int32)(unsafe.Add(a, uint32(l1+jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bp+jO)))
	if jP != 19646544 {
		goto bV
	}
	rV = Fn3254(m, l0, bp)
	a = m.M
	bq = rV
m:
	return bq
bH:
	jF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if jF == 0 {
		goto bW
	}
	jG = -1
	rE = Fn3927(m, l0, jF, 1)
	a = m.M
	if rE == jG {
		b = jG
		goto a
	}
bW:
	aI = 58
	rF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rF) < uint32(aI) {
		goto bX
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rG-jH {
		V = jH
		goto K
	}
bX:
	rH = Fn3247(m, l0, 1, aI)
	a = m.M
	if 0 <= rH {
		goto bY
	}
	jI = -1
bZ:
	if jI == -1 {
		b = -1
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if jJ == 0 {
		goto b0
	}
	jK = -1
	rL = Fn3927(m, l0, jJ, 1)
	a = m.M
	if rL == jK {
		b = jK
		goto a
	}
b0:
	rM = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if rM == 0 {
		goto b
	}
	aJ = 58
	rN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rN) < uint32(aJ) {
		goto b1
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rO-jL {
		W = jL
		goto L
	}
b1:
	rP = Fn3247(m, l0, 1, aJ)
	a = m.M
	if 0 <= rP {
		goto b2
	}
	jM = -1
b3:
	if jM == -1 {
		b = -1
		goto a
	}
	jN = -1
	rT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	rU = Fn3927(m, l0, rT, 1)
	a = m.M
	if rU != jN {
		goto b
	}
	b = jN
	goto a
bD:
	aH = 42
	rw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rw) < uint32(aH) {
		goto b4
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rx-jB {
		U = jB
		goto M
	}
b4:
	ry = Fn3247(m, l0, 1, aH)
	a = m.M
	if 0 <= ry {
		goto b5
	}
	jC = -1
b6:
	if jC == -1 {
		b = -1
		goto a
	}
	jD = -1
	rC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	rD = Fn3927(m, l0, rC, 6)
	a = m.M
	if rD == jD {
		goto b7
	}
	jE = 0
b8:
	return jE
bC:
	jv = -1
	rg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	rh = Fn3927(m, l0, rg, 15)
	a = m.M
	if rh == jv {
		b = jv
		goto a
	}
	aF = 91
	ri = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ri) < uint32(aF) {
		goto b9
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rj-jw {
		S = jw
		goto N
	}
b9:
	rk = Fn3247(m, l0, 1, aF)
	a = m.M
	if 0 <= rk {
		goto ca
	}
	jx = -1
cb:
	if jx == -1 {
		b = -1
		goto a
	}
	jy = -1
	ro = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	rp = Fn3927(m, l0, ro, 0)
	a = m.M
	if rp == jy {
		b = jy
		goto a
	}
	aG = 93
	rq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rq) < uint32(aG) {
		goto cc
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	jz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < rr-jz {
		T = jz
		goto O
	}
cc:
	rs = Fn3247(m, l0, 1, aG)
	a = m.M
	if 0 <= rs {
		goto cd
	}
	jA = -1
ce:
	return jA
bB:
	jn = -1
	cV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q7 = Fn3927(m, l0, cV, 15)
	a = m.M
	if q7 == jn {
		b = jn
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if q8 != 22 {
		goto P
	}
	jo = 4
	q9 = *(*int32)(unsafe.Add(a, uint32(cV+jo)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9+jo)))
	if ra != 19610276 {
		goto P
	}
	cW = 17002940
cf:
	rb = Fn9540(m, cW)
	a = m.M
	jp = l0 + 20
	rc = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = 0
	jr = Fn3392(m, l0, cW, rb, 1, jq, jq)
	a = m.M
	if -1 < jr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = rc
cg:
	if jr == -1 {
		b = -1
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	js = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if js != 19646544 {
		goto ch
	}
	rd = Fn3254(m, l0, bn)
	a = m.M
	bo = rd
n:
	return bo
bx:
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i4 = 19727356
	i5 = 1
	qL = m.G0
	R = qL - 32
	m.G0 = R
	qM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM+87))))
	if qN&16 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	qO = *(*int32)(unsafe.Add(a, _consts[10]))
	qP = Fn4454(m, qO, 16951421, R)
	a = m.M
	cS = -2
Q:
	m.G0 = R + 32
	if cS != 0 {
		goto cj
	}
	cT = 17031437
ck:
	qV = Fn9540(m, cT)
	a = m.M
	i6 = l0 + 20
	qW = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = 0
	i8 = Fn3392(m, l0, cT, qV, 1, i7, i7)
	a = m.M
	if -1 < i8 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = qW
cl:
	if i8 == -1 {
		b = -1
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if i9 != 19646544 {
		goto cm
	}
	qX = Fn3254(m, l0, q)
	a = m.M
	bl = qX
o:
	if bl == -1 {
		b = -1
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if jc < 0 {
		goto R
	}
	switch jc + -97 {
	case 0:
		bm = 16939966
		goto p
	default:
	case 17:
		goto cn
	case 18:
		goto co
	}
	q0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, q0, 16921454)
	a = m.M
	return -1
bw:
	qv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bh = Fn3246(m, 256)
	a = m.M
	if bh != 0 {
		goto cp
	}
	cO = -1
S:
	if cO == -1 {
		b = -1
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if iV < 0 {
		goto T
	}
	switch iV + -97 {
	case 0:
		bk = 16939966
		goto q
	default:
	case 17:
		goto cq
	case 18:
		goto cr
	}
	qA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, qA, 16921454)
	a = m.M
	return -1
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qf = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18])))
	if cL == qf {
		goto cs
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18]))) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19]))) = qh + -1
	f = cL
ct:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(f))) = bt
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 127
	qj = Fn3247(m, f, 256, 127)
	a = m.M
	if -1 < qj {
		goto cu
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ir {
		goto r
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = is
	if is != 0 {
		goto r
	}
	Fn2323(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	qk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19])))
	if qk != 0 {
		goto cv
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f))) = ql
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[18]))) = f
	g = 0
s:
	if g == 0 {
		b = k
		goto a
	}
	if cK == 0 {
		goto t
	}
	it = *(*int32)(unsafe.Add(a, uint32(cK)))
	if it < 1 {
		goto t
	}
	cM = cK + 8
	iu = it
cw:
	qn = *(*int32)(unsafe.Add(a, uint32(cM)))
	qo = Fn3932(m, g, qn, 0)
	a = m.M
	if qo == -1 {
		goto cx
	}
	iv = iu + -1
	if iv == 0 {
		goto t
	}
	cM = cM + 4
	iu = iv
	goto cw
by:
	cG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	pZ = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[18])))
	if cH == pZ {
		goto cy
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[18]))) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[19]))) = p1 + -1
	d = cH
cz:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 127
	p3 = Fn3247(m, d, 256, 127)
	a = m.M
	if -1 < p3 {
		goto cA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h3 {
		goto u
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h4
	if h4 != 0 {
		goto u
	}
	Fn2323(m, a2)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	p4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	if p4 != 0 {
		goto cB
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d))) = p5
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18]))) = d
	e = 0
v:
	if e == 0 {
		b = k
		goto a
	}
	if cG == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if h5 < 1 {
		goto w
	}
	cI = cG + 8
	h6 = h5
cC:
	p7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	p8 = Fn3932(m, e, p7, 0)
	a = m.M
	if p8 == -1 {
		goto cD
	}
	h7 = h6 + -1
	if h7 == 0 {
		goto w
	}
	cI = cI + 4
	h6 = h7
	goto cC
bA:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if hQ != 19635908 {
		goto cE
	}
	hR = 17000612
	pJ = Fn9540(m, hR)
	a = m.M
	hS = l0 + 20
	pK = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = 0
	hU = Fn3392(m, l0, hR, pJ, 1, hT, hT)
	a = m.M
	if -1 < hU {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = pK
cF:
	return hU
bv:
	gW = -1
	oC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	oD = Fn3927(m, l0, oC, 15)
	a = m.M
	if oD == gW {
		b = gW
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ck == cj {
		ap = cj
		goto cG
	}
	oE = *(*int32)(unsafe.Add(a, uint32(ck)))
	ap = oE
cG:
	gX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if gX == 0 {
		aq = cj
		goto cH
	}
	oF = *(*int32)(unsafe.Add(a, uint32(gX)))
	aq = oF
cH:
	if ap != 1 {
		goto U
	}
	if aq != 0 {
		goto U
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	oG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oG != 12 {
		goto cI
	}
	gY = -1
	oH = Fn3253(m, l0, 40)
	a = m.M
	if oH == gY {
		aX = gY
		goto x
	}
	gZ = -1
	oI = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	oJ = Fn3927(m, l0, oI, 1)
	a = m.M
	if oJ == gZ {
		aX = gZ
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	if cm == 0 {
		goto V
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if g0 < 1 {
		goto V
	}
	cn = cm + 8
	g1 = g0
cJ:
	oK = *(*int32)(unsafe.Add(a, uint32(cn)))
	oL = Fn3936(m, l0, oK)
	a = m.M
	if oL == -1 {
		aX = -1
		goto x
	}
	g2 = g1 + -1
	if g2 != 0 {
		cn = cn + 4
		g1 = g2
		goto cJ
	}
V:
	oM = Fn3253(m, l0, 41)
	a = m.M
	aX = oM
x:
	return aX
bu:
	if uint32(l2) < 6 {
		goto cK
	}
	gD = 17021886
	oo = Fn9540(m, gD)
	a = m.M
	gE = l0 + 20
	op = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = 0
	gG = Fn3392(m, l0, gD, oo, 1, gF, gF)
	a = m.M
	if -1 < gG {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = op
cL:
	if gG == -1 {
		b = -1
		goto a
	}
cK:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cf != 0 {
		goto cM
	}
	cg = 0
cN:
	or = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	gH = -1
	os = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ot = Fn3927(m, l0, os, 6)
	a = m.M
	if ot == gH {
		b = gH
		goto a
	}
	if cg < 1 {
		goto W
	}
	gI = 8
	ch = or + gI
	gJ = cg
	ci = cf + gI
cO:
	ou = *(*int32)(unsafe.Add(a, uint32(ch)))
	gK = ou + -1
	if uint32(gK) < 10 {
		goto cP
	}
	ov = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ov, 16921403)
	a = m.M
	return -1
br:
	if l2 != 15 {
		goto cQ
	}
	gq = 17021886
	og = Fn9540(m, gq)
	a = m.M
	gr = l0 + 20
	oh = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = 0
	gt = Fn3392(m, l0, gq, og, 1, gs, gs)
	a = m.M
	if -1 < gt {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = oh
cR:
	if gt == -1 {
		b = -1
		goto a
	}
cQ:
	gu = 17031468
	oi = Fn9540(m, gu)
	a = m.M
	gv = l0 + 20
	oj = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = 0
	gx = Fn3392(m, l0, gu, oi, 1, gw, gw)
	a = m.M
	if -1 < gx {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = oj
cS:
	if gx == -1 {
		b = -1
		goto a
	}
	gy = -1
	ok = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ol = Fn3927(m, l0, ok, 15)
	a = m.M
	if ol == gy {
		b = gy
		goto a
	}
	if l2 != 15 {
		goto b
	}
	gz = 17021884
	om = Fn9540(m, gz)
	a = m.M
	gA = l0 + 20
	on = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = 0
	gC = Fn3392(m, l0, gz, om, 1, gB, gB)
	a = m.M
	if -1 < gC {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = on
cT:
	if gC != -1 {
		goto b
	}
	b = -1
	goto a
bt:
	gi = 17031512
	n6 = Fn9540(m, gi)
	a = m.M
	gj = l0 + 20
	n7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = 0
	gl = Fn3392(m, l0, gi, n6, 1, gk, gk)
	a = m.M
	if -1 < gl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = n7
cU:
	if gl == -1 {
		b = -1
		goto a
	}
	gm = -1
	n8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n9 = Fn3927(m, l0, n8, 1)
	a = m.M
	if n9 == gm {
		b = gm
		goto a
	}
	ao = 41
	oa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oa) < uint32(ao) {
		goto cV
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ob-gn {
		E = gn
		goto X
	}
cV:
	oc = Fn3247(m, l0, 1, ao)
	a = m.M
	if 0 <= oc {
		goto cW
	}
	gp = -1
cX:
	return gp
bs:
	nT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if nT != 0 {
		goto cY
	}
	f7 = 17015373
	nU = Fn9540(m, f7)
	a = m.M
	f8 = l0 + 20
	nV = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = 0
	ga = Fn3392(m, l0, f7, nU, 1, f9, f9)
	a = m.M
	if -1 < ga {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = nV
cZ:
	return ga
bp:
	al = 123
	nu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(nu) < uint32(al) {
		goto c0
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nv-fP {
		B = fP
		goto Y
	}
c0:
	nw = Fn3247(m, l0, 1, al)
	a = m.M
	if 0 <= nw {
		goto c1
	}
	fQ = -1
c2:
	if fQ == -1 {
		b = -1
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if nA == 0 {
		goto c3
	}
	fR = -1
	nB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nC = Fn3927(m, l0, nB, 1)
	a = m.M
	if nC == fR {
		b = fR
		goto a
	}
	fS = 17032206
	nD = Fn9540(m, fS)
	a = m.M
	fT = l0 + 20
	nE = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = 0
	fV = Fn3392(m, l0, fS, nD, 1, fU, fU)
	a = m.M
	if -1 < fV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nE
c4:
	if fV == -1 {
		b = -1
		goto a
	}
	fW = -1
	nF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	nG = Fn3927(m, l0, nF, 1)
	a = m.M
	if nG != fW {
		goto Z
	}
	b = fW
	goto a
bo:
	aj = 123
	ne = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ne) < uint32(aj) {
		goto c5
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nf-fH {
		z = fH
		goto aa
	}
c5:
	ng = Fn3247(m, l0, 1, aj)
	a = m.M
	if 0 <= ng {
		goto c6
	}
	fI = -1
c7:
	if fI == -1 {
		b = -1
		goto a
	}
	fJ = -1
	nk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nl = Fn3927(m, l0, nk, 1)
	a = m.M
	if nl == fJ {
		b = fJ
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = 0
	if b1 == aT {
		aU = aT
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fK < 1 {
		aU = aT
		goto f
	}
	b2 = b1 + 8
	fL = fK
c8:
	nm = *(*int32)(unsafe.Add(a, uint32(b2)))
	nn = Fn3936(m, l0, nm)
	a = m.M
	if nn == -1 {
		goto c9
	}
	fM = fL + -1
	if fM == 0 {
		aU = aT
		goto f
	}
	b2 = b2 + 4
	fL = fM
	goto c8
bn:
	ah = 91
	mY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mY) < uint32(ah) {
		goto da
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mZ-fz {
		x = fz
		goto ab
	}
da:
	m0 = Fn3247(m, l0, 1, ah)
	a = m.M
	if 0 <= m0 {
		goto db
	}
	fA = -1
dc:
	if fA == -1 {
		b = -1
		goto a
	}
	fB = -1
	m4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	m5 = Fn3927(m, l0, m4, 1)
	a = m.M
	if m5 == fB {
		b = fB
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aR = 0
	if bV == aR {
		aS = aR
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if fC < 1 {
		aS = aR
		goto g
	}
	bW = bV + 8
	fD = fC
dd:
	m6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	m7 = Fn3936(m, l0, m6)
	a = m.M
	if m7 == -1 {
		goto de
	}
	fE = fD + -1
	if fE == 0 {
		aS = aR
		goto g
	}
	bW = bW + 4
	fD = fE
	goto dd
bq:
	af = 40
	mI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mI) < uint32(af) {
		goto df
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mJ-fr {
		v = fr
		goto ac
	}
df:
	mK = Fn3247(m, l0, 1, af)
	a = m.M
	if 0 <= mK {
		goto dg
	}
	fs = -1
dh:
	if fs == -1 {
		b = -1
		goto a
	}
	ft = -1
	mO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mP = Fn3927(m, l0, mO, 1)
	a = m.M
	if mP == ft {
		b = ft
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aP = 0
	if bP == aP {
		aQ = aP
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if fu < 1 {
		aQ = aP
		goto h
	}
	bQ = bP + 8
	fv = fu
di:
	mQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	mR = Fn3936(m, l0, mQ)
	a = m.M
	if mR == -1 {
		goto dj
	}
	fw = fv + -1
	if fw == 0 {
		aQ = aP
		goto h
	}
	bQ = bQ + 4
	fv = fw
	goto di
bm:
	ad = 123
	mp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mp) < uint32(ad) {
		goto dk
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mq-ff {
		t = ff
		goto ad
	}
dk:
	mr = Fn3247(m, l0, 1, ad)
	a = m.M
	if 0 <= mr {
		goto dl
	}
	fg = -1
dm:
	if fg == -1 {
		b = -1
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bI == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ < 1 {
		goto i
	}
	fh = -1
	mv = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	mw = Fn3927(m, l0, mv, 1)
	a = m.M
	if mw == fh {
		b = fh
		goto a
	}
	if bJ == 1 {
		goto i
	}
	bK = 12
	fi = bJ + -1
dn:
	fj = 17032464
	mx = Fn9540(m, fj)
	a = m.M
	fk = l0 + 20
	my = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = 0
	fm = Fn3392(m, l0, fj, mx, 1, fl, fl)
	a = m.M
	if -1 < fm {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = my
do:
	if fm == -1 {
		goto dp
	}
	fn = -1
	mz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+bK)))
	mB = Fn3927(m, l0, mA, 1)
	a = m.M
	if mB == fn {
		b = fn
		goto a
	}
	fo = fi + -1
	if fo == 0 {
		goto i
	}
	bK = bK + 4
	fi = fo
	goto dn
bl:
	aa = 123
	lK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(lK) < uint32(aa) {
		goto dq
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	eD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < lL-eD {
		r = eD
		goto ae
	}
dq:
	lM = Fn3247(m, l0, 1, aa)
	a = m.M
	if 0 <= lM {
		goto dr
	}
	eE = -1
ds:
	if eE == -1 {
		b = -1
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eF == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(eF)))
	if bD < 1 {
		goto j
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(lQ+8)))
	if eG == 0 {
		goto dt
	}
	eH = -1
	lR = Fn3927(m, l0, eG, 1)
	a = m.M
	if lR == eH {
		b = eH
		goto a
	}
	eI = 17032206
	lS = Fn9540(m, eI)
	a = m.M
	eJ = l0 + 20
	lT = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = 0
	eL = Fn3392(m, l0, eI, lS, 1, eK, eK)
	a = m.M
	if -1 < eL {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = lT
du:
	if eL == -1 {
		b = -1
		goto a
	}
	eM = -1
	eN = 8
	lU = *(*int32)(unsafe.Add(a, uint32(l1+eN)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+eN)))
	lW = Fn3927(m, l0, lV, 1)
	a = m.M
	if lW != eM {
		goto af
	}
	b = eM
	goto a
bk:
	if uint32(l2) < 2 {
		goto dv
	}
	ek = 17021886
	lw = Fn9540(m, ek)
	a = m.M
	el = l0 + 20
	lx = *(*int32)(unsafe.Add(a, uint32(el)))
	em = 0
	en = Fn3392(m, l0, ek, lw, 1, em, em)
	a = m.M
	if -1 < en {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lx
dw:
	if en == -1 {
		b = -1
		goto a
	}
dv:
	eo = -1
	ly = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lz = Fn3927(m, l0, ly, 2)
	a = m.M
	if lz == eo {
		b = eo
		goto a
	}
	ep = 17031525
	lA = Fn9540(m, ep)
	a = m.M
	eq = l0 + 20
	lB = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 0
	es = Fn3392(m, l0, ep, lA, 1, er, er)
	a = m.M
	if -1 < es {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = lB
dx:
	if es == -1 {
		b = -1
		goto a
	}
	et = -1
	lC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lD = Fn3927(m, l0, lC, 2)
	a = m.M
	if lD == et {
		b = et
		goto a
	}
	eu = 17031530
	lE = Fn9540(m, eu)
	a = m.M
	ev = l0 + 20
	lF = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = 0
	ex = Fn3392(m, l0, eu, lE, 1, ew, ew)
	a = m.M
	if -1 < ex {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = lF
dy:
	if ex == -1 {
		b = -1
		goto a
	}
	ey = -1
	lG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	lH = Fn3927(m, l0, lG, 1)
	a = m.M
	if lH == ey {
		b = ey
		goto a
	}
	if uint32(l2) < 2 {
		goto b
	}
	ez = 17021884
	lI = Fn9540(m, ez)
	a = m.M
	eA = l0 + 20
	lJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = 0
	eC = Fn3392(m, l0, ez, lI, 1, eB, eB)
	a = m.M
	if -1 < eC {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = lJ
dz:
	if eC != -1 {
		goto b
	}
	b = -1
	goto a
bj:
	if uint32(l2) < 2 {
		goto dA
	}
	dX = 17021886
	li = Fn9540(m, dX)
	a = m.M
	dY = l0 + 20
	lj = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = 0
	d0 = Fn3392(m, l0, dX, li, 1, dZ, dZ)
	a = m.M
	if -1 < d0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = lj
dB:
	if d0 == -1 {
		b = -1
		goto a
	}
dA:
	bz = 0
	d1 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+d1)))
	if d3 == bz {
		d4 = bz
		goto dC
	}
	lk = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = lk
dC:
	d5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d5 == 0 {
		d6 = bz
		goto dD
	}
	ll = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = ll
dD:
	if d4 == 0-d6 {
		goto dE
	}
	bA = 17031694
dF:
	lm = Fn9540(m, bA)
	a = m.M
	d7 = l0 + 20
	ln = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 0
	d9 = Fn3392(m, l0, bA, lm, 1, d8, d8)
	a = m.M
	if -1 < d9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ln
dG:
	if d9 == -1 {
		b = -1
		goto a
	}
	ea = -1
	lo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lp = Fn3928(m, l0, lo)
	a = m.M
	if lp == ea {
		b = ea
		goto a
	}
	eb = 17032206
	lq = Fn9540(m, eb)
	a = m.M
	ec = l0 + 20
	lr = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = 0
	ee = Fn3392(m, l0, eb, lq, 1, ed, ed)
	a = m.M
	if -1 < ee {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = lr
dH:
	if ee == -1 {
		b = -1
		goto a
	}
	ef = -1
	ls = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lt = Fn3927(m, l0, ls, 1)
	a = m.M
	if lt == ef {
		b = ef
		goto a
	}
	if uint32(l2) < 2 {
		goto b
	}
	eg = 17021884
	lu = Fn9540(m, eg)
	a = m.M
	eh = l0 + 20
	lv = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = 0
	ej = Fn3392(m, l0, eg, lu, 1, ei, ei)
	a = m.M
	if -1 < ej {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = lv
dI:
	if ej != -1 {
		goto b
	}
	b = -1
	goto a
bi:
	dJ = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(l1+dJ)))
	by = k7 + -1
	if uint32(by) < uint32(dJ) {
		goto dJ
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, k8, 16837276)
	a = m.M
	return -1
bh:
	j = 0
	dv = 10
	kU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch kU + -1 {
	case 0:
		h = j
		i = 17032467
		c = dv
		goto c
	case 1:
		goto dK
	case 2:
		goto dL
	case 3:
		goto dM
	case 4:
		goto dN
	case 5:
		goto dO
	case 6:
		goto dP
	case 7:
		goto dQ
	case 8:
		goto dR
	case 9:
		goto dS
	case 10:
		goto dT
	case 11:
		goto dU
	case 12:
		goto dV
	default:
	}
	kV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, kV, 16837299)
	a = m.M
	return -1
bf:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	kI = base.B2i32(bu == 1)
	if bu == 1 {
		goto dW
	}
	Z = 2
dX:
	kJ = base.B2i32(uint32(l2) <= uint32(Z))
	if uint32(l2) <= uint32(Z) {
		goto dY
	}
	df = 17021886
	kK = Fn9540(m, df)
	a = m.M
	dg = l0 + 20
	kL = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = 0
	di = Fn3392(m, l0, df, kK, 1, dh, dh)
	a = m.M
	if -1 < di {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = kL
dZ:
	if di == -1 {
		b = -1
		goto a
	}
dY:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aN == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bv < 1 {
		goto k
	}
	dj = -1
	kM = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	dk = Z + 1
	kN = Fn3927(m, l0, kM, dk)
	a = m.M
	if kN == dj {
		b = dj
		goto a
	}
	if bv == 1 {
		goto k
	}
	if bu == 1 {
		goto d0
	}
	bw = 17031498
d1:
	bx = aN + 12
	dl = bv + -1
d2:
	kO = Fn9540(m, bw)
	a = m.M
	dm = l0 + 20
	kP = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = 0
	do = Fn3392(m, l0, bw, kO, 1, dn, dn)
	a = m.M
	if -1 < do {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = kP
d3:
	if do == -1 {
		goto d4
	}
	dp = -1
	kQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	kR = Fn3927(m, l0, kQ, dk)
	a = m.M
	if kR == dp {
		b = dp
		goto a
	}
	dq = dl + -1
	if dq == 0 {
		goto k
	}
	bx = bx + 4
	dl = dq
	goto d2
dW:
	Z = 3
	goto dX
k:
	if uint32(l2) <= uint32(Z) {
		goto b
	}
	dr = 17021884
	kS = Fn9540(m, dr)
	a = m.M
	ds = l0 + 20
	kT = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = 0
	du = Fn3392(m, l0, dr, kS, 1, dt, dt)
	a = m.M
	if -1 < du {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kT
d5:
	if du == -1 {
		b = -1
		goto a
	}
	goto b
d0:
	bw = 17031659
	goto d1
d4:
	return -1
c:
	kW = base.B2i32(uint32(l2) <= uint32(c))
	if uint32(l2) <= uint32(c) {
		goto d6
	}
	dw = 17021886
	kX = Fn9540(m, dw)
	a = m.M
	dx = l0 + 20
	kY = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = 0
	dz = Fn3392(m, l0, dw, kX, 1, dy, dy)
	a = m.M
	if -1 < dz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = kY
d7:
	if dz == -1 {
		b = -1
		goto a
	}
d6:
	dA = -1
	kZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k0 = Fn3927(m, l0, kZ, c+h)
	a = m.M
	if k0 == dA {
		b = dA
		goto a
	}
	k1 = Fn9540(m, i)
	a = m.M
	dB = l0 + 20
	k2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = 0
	dD = Fn3392(m, l0, i, k1, 1, dC, dC)
	a = m.M
	if -1 < dD {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = k2
d8:
	if dD == -1 {
		b = -1
		goto a
	}
	dE = -1
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	k4 = Fn3927(m, l0, k3, c+(h^1))
	a = m.M
	if k4 == dE {
		b = dE
		goto a
	}
	if uint32(l2) <= uint32(c) {
		goto b
	}
	dF = 17021884
	k5 = Fn9540(m, dF)
	a = m.M
	dG = l0 + 20
	k6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = 0
	dI = Fn3392(m, l0, dF, k5, 1, dH, dH)
	a = m.M
	if -1 < dI {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = k6
d9:
	if dI != -1 {
		goto b
	}
	b = -1
	goto a
dK:
	h = j
	i = 17032395
	c = dv
	goto c
dP:
	h = 1
	i = 17032471
	c = 13
	goto c
dV:
	h = j
	i = 17032209
	c = 11
	goto c
dU:
	h = j
	i = 17032490
	c = 8
	goto c
dT:
	h = j
	i = 17031702
	c = 7
	goto c
dS:
	h = j
	i = 17031433
	c = 6
	goto c
dR:
	h = j
	i = 17031745
	c = 9
	goto c
dQ:
	h = j
	i = 17031874
	c = 9
	goto c
dO:
	h = j
	i = 17032494
	c = 11
	goto c
dN:
	h = j
	i = 17032214
	c = 11
	goto c
dM:
	h = j
	i = 17031736
	c = 11
	goto c
dL:
	h = j
	i = 17032476
	c = 11
	goto c
dJ:
	dK = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[20])))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[21]))))
	k9 = base.B2i32(uint32(l2) <= uint32(aO))
	if uint32(l2) <= uint32(aO) {
		goto ea
	}
	dL = 17021886
	la = Fn9540(m, dL)
	a = m.M
	dM = l0 + 20
	lb = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	dO = Fn3392(m, l0, dL, la, 1, dN, dN)
	a = m.M
	if -1 < dO {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lb
eb:
	if dO == -1 {
		b = -1
		goto a
	}
ea:
	lc = Fn9540(m, dK)
	a = m.M
	dP = l0 + 20
	ld = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 0
	dR = Fn3392(m, l0, dK, lc, 1, dQ, dQ)
	a = m.M
	if -1 < dR {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = ld
ec:
	if dR == -1 {
		b = -1
		goto a
	}
	dS = -1
	le = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lf = Fn3927(m, l0, le, aO)
	a = m.M
	if lf == dS {
		b = dS
		goto a
	}
	if uint32(l2) <= uint32(aO) {
		goto b
	}
	dT = 17021884
	lg = Fn9540(m, dT)
	a = m.M
	dU = l0 + 20
	lh = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = 0
	dW = Fn3392(m, l0, dT, lg, 1, dV, dV)
	a = m.M
	if -1 < dW {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lh
ed:
	if dW != -1 {
		goto b
	}
	b = -1
	goto a
dE:
	bA = 16939776
	goto dF
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch lO + -1 {
	case 0:
		goto ee
	case 1:
		goto ef
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bB+r<<2))) = aa
	bC = r
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bC + 1
	eE = 0
	goto ds
dr:
	lN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = lN
	goto ae
ef:
	*(*uint16)(unsafe.Add(a, uint32(bB+r<<1))) = uint16(aa)
	bC = r
	goto ag
ee:
	*(*uint8)(unsafe.Add(a, uint32(bB+r))) = uint8(aa)
	lP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bC = lP
	goto ag
j:
	ac = 125
	mj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mj) < uint32(ac) {
		goto eg
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mk-fd {
		s = fd
		goto ah
	}
eg:
	ml = Fn3247(m, l0, 1, ac)
	a = m.M
	if 0 <= ml {
		goto eh
	}
	fe = -1
ei:
	return fe
af:
	if bD == 1 {
		goto j
	}
	eU = l1 + 8
	ab = 12
	eV = bD + -1
ej:
	eW = 17032464
	l5 = Fn9540(m, eW)
	a = m.M
	eX = l0 + 20
	l6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = 0
	eZ = Fn3392(m, l0, eW, l5, 1, eY, eY)
	a = m.M
	if -1 < eZ {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = l6
ek:
	if eZ != -1 {
		goto el
	}
	return -1
dt:
	eO = 17003105
	lX = Fn9540(m, eO)
	a = m.M
	eP = l0 + 20
	lY = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = 0
	eR = Fn3392(m, l0, eO, lX, 1, eQ, eQ)
	a = m.M
	if -1 < eR {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = lY
em:
	if eR == -1 {
		b = -1
		goto a
	}
	eS = -1
	eT = 8
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+eT)))
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ+eT)))
	l4 = Fn3927(m, l0, l3, 6)
	a = m.M
	if l4 == eS {
		b = eS
		goto a
	}
	goto af
el:
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l7+ab)))
	if e0 == 0 {
		goto en
	}
	e1 = -1
	l8 = Fn3927(m, l0, e0, 1)
	a = m.M
	if l8 == e1 {
		b = e1
		goto a
	}
	e2 = 17032206
	l9 = Fn9540(m, e2)
	a = m.M
	e3 = l0 + 20
	ma = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = 0
	e5 = Fn3392(m, l0, e2, l9, 1, e4, e4)
	a = m.M
	if -1 < e5 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ma
eo:
	if e5 == -1 {
		b = -1
		goto a
	}
	e6 = -1
	mb = *(*int32)(unsafe.Add(a, uint32(eU)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+ab)))
	md = Fn3927(m, l0, mc, 1)
	a = m.M
	if md == e6 {
		b = e6
		goto a
	}
ep:
	fc = eV + -1
	if fc != 0 {
		ab = ab + 4
		eV = fc
		goto ej
	}
	goto j
en:
	e7 = 17003105
	me = Fn9540(m, e7)
	a = m.M
	e8 = l0 + 20
	mf = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = 0
	fa = Fn3392(m, l0, e7, me, 1, e9, e9)
	a = m.M
	if -1 < fa {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = mf
eq:
	if fa == -1 {
		b = -1
		goto a
	}
	fb = -1
	mg = *(*int32)(unsafe.Add(a, uint32(eU)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+ab)))
	mi = Fn3927(m, l0, mh, 6)
	a = m.M
	if mi == fb {
		b = fb
		goto a
	}
	goto ep
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mn + -1 {
	case 0:
		goto er
	case 1:
		goto es
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bE+s<<2))) = ac
	bF = s
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bF + 1
	fe = 0
	goto ei
eh:
	mm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = mm
	goto ah
es:
	*(*uint16)(unsafe.Add(a, uint32(bE+s<<1))) = uint16(ac)
	bF = s
	goto ai
er:
	*(*uint8)(unsafe.Add(a, uint32(bE+s))) = uint8(ac)
	mo = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bF = mo
	goto ai
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mt + -1 {
	case 0:
		goto et
	case 1:
		goto eu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bG+t<<2))) = ad
	bH = t
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bH + 1
	fg = 0
	goto dm
dl:
	ms = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = ms
	goto ad
eu:
	*(*uint16)(unsafe.Add(a, uint32(bG+t<<1))) = uint16(ad)
	bH = t
	goto aj
et:
	*(*uint8)(unsafe.Add(a, uint32(bG+t))) = uint8(ad)
	mu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bH = mu
	goto aj
i:
	ae = 125
	mC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mC) < uint32(ae) {
		goto ev
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mD-fp {
		u = fp
		goto ak
	}
ev:
	mE = Fn3247(m, l0, 1, ae)
	a = m.M
	if 0 <= mE {
		goto ew
	}
	fq = -1
ex:
	return fq
dp:
	return -1
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mG + -1 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bL+u<<2))) = ae
	bM = u
al:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bM + 1
	fq = 0
	goto ex
ew:
	mF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = mF
	goto ak
ez:
	*(*uint16)(unsafe.Add(a, uint32(bL+u<<1))) = uint16(ae)
	bM = u
	goto al
ey:
	*(*uint8)(unsafe.Add(a, uint32(bL+u))) = uint8(ae)
	mH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bM = mH
	goto al
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mM + -1 {
	case 0:
		goto eA
	case 1:
		goto eB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bN+v<<2))) = af
	bO = v
am:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bO + 1
	fs = 0
	goto dh
dg:
	mL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = mL
	goto ac
eB:
	*(*uint16)(unsafe.Add(a, uint32(bN+v<<1))) = uint16(af)
	bO = v
	goto am
eA:
	*(*uint8)(unsafe.Add(a, uint32(bN+v))) = uint8(af)
	mN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bO = mN
	goto am
eC:
	if aQ == -1 {
		b = -1
		goto a
	}
	ag = 41
	mS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(mS) < uint32(ag) {
		goto eD
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < mT-fx {
		w = fx
		goto an
	}
eD:
	mU = Fn3247(m, l0, 1, ag)
	a = m.M
	if 0 <= mU {
		goto eE
	}
	fy = -1
eF:
	return fy
h:
	goto eC
dj:
	aQ = -1
	goto h
an:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch mW + -1 {
	case 0:
		goto eG
	case 1:
		goto eH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bR+w<<2))) = ag
	bS = w
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bS + 1
	fy = 0
	goto eF
eE:
	mV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = mV
	goto an
eH:
	*(*uint16)(unsafe.Add(a, uint32(bR+w<<1))) = uint16(ag)
	bS = w
	goto ao
eG:
	*(*uint8)(unsafe.Add(a, uint32(bR+w))) = uint8(ag)
	mX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bS = mX
	goto ao
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch m2 + -1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bT+x<<2))) = ah
	bU = x
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bU + 1
	fA = 0
	goto dc
db:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = m1
	goto ab
eJ:
	*(*uint16)(unsafe.Add(a, uint32(bT+x<<1))) = uint16(ah)
	bU = x
	goto ap
eI:
	*(*uint8)(unsafe.Add(a, uint32(bT+x))) = uint8(ah)
	m3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bU = m3
	goto ap
eK:
	if aS == -1 {
		b = -1
		goto a
	}
	ai = 93
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(m8) < uint32(ai) {
		goto eL
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < m9-fF {
		y = fF
		goto aq
	}
eL:
	na = Fn3247(m, l0, 1, ai)
	a = m.M
	if 0 <= na {
		goto eM
	}
	fG = -1
eN:
	return fG
g:
	goto eK
de:
	aS = -1
	goto g
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	nc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch nc + -1 {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bX+y<<2))) = ai
	bY = y
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bY + 1
	fG = 0
	goto eN
eM:
	nb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = nb
	goto aq
eP:
	*(*uint16)(unsafe.Add(a, uint32(bX+y<<1))) = uint16(ai)
	bY = y
	goto ar
eO:
	*(*uint8)(unsafe.Add(a, uint32(bX+y))) = uint8(ai)
	nd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bY = nd
	goto ar
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ni = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ni + -1 {
	case 0:
		goto eQ
	case 1:
		goto eR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+z<<2))) = aj
	b0 = z
as:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b0 + 1
	fI = 0
	goto c7
c6:
	nh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = nh
	goto aa
eR:
	*(*uint16)(unsafe.Add(a, uint32(bZ+z<<1))) = uint16(aj)
	b0 = z
	goto as
eQ:
	*(*uint8)(unsafe.Add(a, uint32(bZ+z))) = uint8(aj)
	nj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b0 = nj
	goto as
eS:
	if aU == -1 {
		b = -1
		goto a
	}
	ak = 125
	no = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(no) < uint32(ak) {
		goto eT
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < np-fN {
		A = fN
		goto at
	}
eT:
	nq = Fn3247(m, l0, 1, ak)
	a = m.M
	if 0 <= nq {
		goto eU
	}
	fO = -1
eV:
	return fO
f:
	goto eS
c9:
	aU = -1
	goto f
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ns = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ns + -1 {
	case 0:
		goto eW
	case 1:
		goto eX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b3+A<<2))) = ak
	b4 = A
au:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b4 + 1
	fO = 0
	goto eV
eU:
	nr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = nr
	goto at
eX:
	*(*uint16)(unsafe.Add(a, uint32(b3+A<<1))) = uint16(ak)
	b4 = A
	goto au
eW:
	*(*uint8)(unsafe.Add(a, uint32(b3+A))) = uint8(ak)
	nt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b4 = nt
	goto au
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ny + -1 {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b5+B<<2))) = al
	b6 = B
av:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b6 + 1
	fQ = 0
	goto c2
c1:
	nx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = nx
	goto Y
eZ:
	*(*uint16)(unsafe.Add(a, uint32(b5+B<<1))) = uint16(al)
	b6 = B
	goto av
eY:
	*(*uint8)(unsafe.Add(a, uint32(b5+B))) = uint8(al)
	nz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b6 = nz
	goto av
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aV = 0
	if b7 == aV {
		aW = aV
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if f2 < 1 {
		aW = aV
		goto l
	}
	b8 = b7 + 8
	f3 = f2
e0:
	nL = *(*int32)(unsafe.Add(a, uint32(b8)))
	nM = Fn3936(m, l0, nL)
	a = m.M
	if nM == -1 {
		goto e1
	}
	f4 = f3 + -1
	if f4 == 0 {
		aW = aV
		goto l
	}
	b8 = b8 + 4
	f3 = f4
	goto e0
c3:
	fX = 17003105
	nH = Fn9540(m, fX)
	a = m.M
	fY = l0 + 20
	nI = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = 0
	f0 = Fn3392(m, l0, fX, nH, 1, fZ, fZ)
	a = m.M
	if -1 < f0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = nI
e2:
	if f0 == -1 {
		b = -1
		goto a
	}
	f1 = -1
	nJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nK = Fn3927(m, l0, nJ, 1)
	a = m.M
	if nK == f1 {
		b = f1
		goto a
	}
	goto Z
e3:
	if aW == -1 {
		b = -1
		goto a
	}
	am = 125
	nN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(nN) < uint32(am) {
		goto e4
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < nO-f5 {
		C = f5
		goto aw
	}
e4:
	nP = Fn3247(m, l0, 1, am)
	a = m.M
	if 0 <= nP {
		goto e5
	}
	f6 = -1
e6:
	return f6
l:
	goto e3
e1:
	aW = -1
	goto l
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	nR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch nR + -1 {
	case 0:
		goto e7
	case 1:
		goto e8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b9+C<<2))) = am
	ca = C
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ca + 1
	f6 = 0
	goto e6
e5:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = nQ
	goto aw
e8:
	*(*uint16)(unsafe.Add(a, uint32(b9+C<<1))) = uint16(am)
	ca = C
	goto ax
e7:
	*(*uint8)(unsafe.Add(a, uint32(b9+C))) = uint8(am)
	nS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ca = nS
	goto ax
cY:
	gb = 17031665
	nW = Fn9540(m, gb)
	a = m.M
	gc = l0 + 20
	nX = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = 0
	ge = Fn3392(m, l0, gb, nW, 1, gd, gd)
	a = m.M
	if -1 < ge {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = nX
e9:
	if ge == -1 {
		b = -1
		goto a
	}
	gf = -1
	nY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	nZ = Fn3927(m, l0, nY, 1)
	a = m.M
	if nZ == gf {
		b = gf
		goto a
	}
	an = 41
	n0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(n0) < uint32(an) {
		goto fa
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	gg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < n1-gg {
		D = gg
		goto ay
	}
fa:
	n2 = Fn3247(m, l0, 1, an)
	a = m.M
	if 0 <= n2 {
		goto fb
	}
	gh = -1
fc:
	return gh
ay:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch n4 + -1 {
	case 0:
		goto fd
	case 1:
		goto fe
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cb+D<<2))) = an
	cc = D
az:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cc + 1
	gh = 0
	goto fc
fb:
	n3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = n3
	goto ay
fe:
	*(*uint16)(unsafe.Add(a, uint32(cb+D<<1))) = uint16(an)
	cc = D
	goto az
fd:
	*(*uint8)(unsafe.Add(a, uint32(cb+D))) = uint8(an)
	n5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cc = n5
	goto az
X:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oe + -1 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cd+E<<2))) = ao
	ce = E
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ce + 1
	gp = 0
	goto cX
cW:
	od = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = od
	goto X
fg:
	*(*uint16)(unsafe.Add(a, uint32(cd+E<<1))) = uint16(ao)
	ce = E
	goto aA
ff:
	*(*uint8)(unsafe.Add(a, uint32(cd+E))) = uint8(ao)
	of = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ce = of
	goto aA
cM:
	oq = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = oq
	goto cN
W:
	if uint32(l2) < 6 {
		goto b
	}
	gS = 17021884
	oA = Fn9540(m, gS)
	a = m.M
	gT = l0 + 20
	oB = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = 0
	gV = Fn3392(m, l0, gS, oA, 1, gU, gU)
	a = m.M
	if -1 < gV {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = oB
fh:
	if gV != -1 {
		goto b
	}
	b = -1
	goto a
cP:
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<2)+uint32(_consts[22])))
	ow = Fn9540(m, gL)
	a = m.M
	gM = l0 + 20
	ox = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = 0
	gO = Fn3392(m, l0, gL, ow, 1, gN, gN)
	a = m.M
	if -1 < gO {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = ox
fi:
	if gO == -1 {
		b = -1
		goto a
	}
	gP = -1
	oy = *(*int32)(unsafe.Add(a, uint32(ci)))
	oz = Fn3927(m, l0, oy, 6)
	a = m.M
	if oz == gP {
		b = gP
		goto a
	}
	gQ = 4
	gR = gJ + -1
	if gR != 0 {
		ch = ch + gQ
		gJ = gR
		ci = ci + gQ
		goto cO
	}
	goto W
y:
	if aq < 1 {
		goto z
	}
	if ct != 0 {
		goto fj
	}
	hi = 17032464
	o7 = Fn9540(m, hi)
	a = m.M
	hj = l0 + 20
	o8 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 0
	hl = Fn3392(m, l0, hi, o7, 1, hk, hk)
	a = m.M
	if -1 < hl {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = o8
fk:
	if hl == -1 {
		b = -1
		goto a
	}
fj:
	o9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hm = *(*int32)(unsafe.Add(a, uint32(o9+8)))
	at = *(*int32)(unsafe.Add(a, uint32(hm)))
	if at == 0 {
		goto fl
	}
	hn = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if hn != 19646544 {
		goto fm
	}
	pa = Fn3254(m, l0, at)
	a = m.M
	aY = pa
A:
	if aY == -1 {
		b = -1
		goto a
	}
	av = 61
	pd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pd) < uint32(av) {
		goto fn
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pe-hq {
		H = hq
		goto aB
	}
fn:
	pf = Fn3247(m, l0, 1, av)
	a = m.M
	if 0 <= pf {
		goto fo
	}
	hr = -1
fp:
	if hr != -1 {
		goto aC
	}
	b = -1
	goto a
aD:
	g8 = -1
	g9 = 8
	oZ = *(*int32)(unsafe.Add(a, uint32(l1+g9)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ+g9)))
	o1 = Fn3927(m, l0, o0, 1)
	a = m.M
	if o1 == g8 {
		b = g8
		goto a
	}
	ha = 0
	if ap == 1 {
		ct = ha
		goto y
	}
	cs = 12
	hb = ap + -1
fq:
	hc = 17032464
	o2 = Fn9540(m, hc)
	a = m.M
	hd = l0 + 20
	o3 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = 0
	hf = Fn3392(m, l0, hc, o2, 1, he, he)
	a = m.M
	if -1 < hf {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = o3
fr:
	if hf != -1 {
		goto fs
	}
	return -1
U:
	as = 40
	oT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oT) < uint32(as) {
		goto ft
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < oU-g5 {
		G = g5
		goto aE
	}
ft:
	oV = Fn3247(m, l0, 1, as)
	a = m.M
	if 0 <= oV {
		goto fu
	}
	g6 = -1
fv:
	if g6 == -1 {
		b = -1
		goto a
	}
	g7 = 1
	if ap < g7 {
		ct = g7
		goto y
	}
	goto aD
cI:
	ar = 40
	oN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(oN) < uint32(ar) {
		goto fw
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < oO-g3 {
		F = g3
		goto aF
	}
fw:
	oP = Fn3247(m, l0, 1, ar)
	a = m.M
	if 0 <= oP {
		goto fx
	}
	g4 = -1
fy:
	if g4 != -1 {
		goto aD
	}
	b = -1
	goto a
aF:
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oR + -1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(co+F<<2))) = ar
	cp = F
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cp + 1
	g4 = 0
	goto fy
fx:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = oQ
	goto aF
fA:
	*(*uint16)(unsafe.Add(a, uint32(co+F<<1))) = uint16(ar)
	cp = F
	goto aG
fz:
	*(*uint8)(unsafe.Add(a, uint32(co+F))) = uint8(ar)
	oS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cp = oS
	goto aG
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	oX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch oX + -1 {
	case 0:
		goto fB
	case 1:
		goto fC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cq+G<<2))) = as
	cr = G
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cr + 1
	g6 = 0
	goto fv
fu:
	oW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = oW
	goto aE
fC:
	*(*uint16)(unsafe.Add(a, uint32(cq+G<<1))) = uint16(as)
	cr = G
	goto aH
fB:
	*(*uint8)(unsafe.Add(a, uint32(cq+G))) = uint8(as)
	oY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cr = oY
	goto aH
fD:
	ct = ha
	goto y
fs:
	hg = -1
	o4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4+cs)))
	o6 = Fn3927(m, l0, o5, 1)
	a = m.M
	if o6 == hg {
		b = hg
		goto a
	}
	hh = hb + -1
	if hh != 0 {
		cs = cs + 4
		hb = hh
		goto fq
	}
	goto fD
z:
	az = 41
	pD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pD) < uint32(az) {
		goto fE
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pE-hO {
		J = hO
		goto aI
	}
fE:
	pF = Fn3247(m, l0, 1, az)
	a = m.M
	if 0 <= pF {
		goto fF
	}
	hP = -1
fG:
	return hP
aC:
	hw = -1
	pl = *(*int32)(unsafe.Add(a, uint32(hm+4)))
	pm = Fn3927(m, l0, pl, 1)
	a = m.M
	if pm == hw {
		b = hw
		goto a
	}
	if aq == 1 {
		goto z
	}
	cw = 12
	hx = aq + -1
fH:
	hy = 17032464
	pn = Fn9540(m, hy)
	a = m.M
	hz = l0 + 20
	po = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = 0
	hB = Fn3392(m, l0, hy, pn, 1, hA, hA)
	a = m.M
	if -1 < hB {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = po
fI:
	if hB != -1 {
		goto fJ
	}
	return -1
fl:
	hs = 17003105
	pj = Fn9540(m, hs)
	a = m.M
	ht = l0 + 20
	pk = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = 0
	hv = Fn3392(m, l0, hs, pj, 1, hu, hu)
	a = m.M
	if -1 < hv {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = pk
fK:
	if hv == -1 {
		b = -1
		goto a
	}
	goto aC
fm:
	if hn == 19610276 {
		pb = Fn1829(m, l0, at, 10, 0)
		a = m.M
		aY = pb
		goto A
	}
	au = Fn2333(m, at)
	a = m.M
	if au == 0 {
		aY = -1
		goto A
	}
	pc = Fn3254(m, l0, au)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ho {
		goto aJ
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hp
	if hp != 0 {
		goto aJ
	}
	Fn2323(m, au)
	a = m.M
aJ:
	aY = pc
	goto A
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ph = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ph + -1 {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu+H<<2))) = av
	cv = H
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cv + 1
	hr = 0
	goto fp
fo:
	pg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = pg
	goto aB
fM:
	*(*uint16)(unsafe.Add(a, uint32(cu+H<<1))) = uint16(av)
	cv = H
	goto aK
fL:
	*(*uint8)(unsafe.Add(a, uint32(cu+H))) = uint8(av)
	pi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cv = pi
	goto aK
fJ:
	pp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(pp+cw)))
	aw = *(*int32)(unsafe.Add(a, uint32(hC)))
	if aw != 0 {
		goto fN
	}
	hD = 17003105
	pq = Fn9540(m, hD)
	a = m.M
	hE = l0 + 20
	pr = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = 0
	hG = Fn3392(m, l0, hD, pq, 1, hF, hF)
	a = m.M
	if -1 < hG {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = pr
fO:
	if hG == -1 {
		b = -1
		goto a
	}
fP:
	hM = -1
	pB = *(*int32)(unsafe.Add(a, uint32(hC+4)))
	pC = Fn3927(m, l0, pB, 1)
	a = m.M
	if pC == hM {
		b = hM
		goto a
	}
	hN = hx + -1
	if hN != 0 {
		cw = cw + 4
		hx = hN
		goto fH
	}
	goto z
fN:
	hH = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if hH != 19646544 {
		goto fQ
	}
	ps = Fn3254(m, l0, aw)
	a = m.M
	aZ = ps
B:
	if aZ == -1 {
		b = -1
		goto a
	}
	ay = 61
	pv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(pv) < uint32(ay) {
		goto fR
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	hK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < pw-hK {
		I = hK
		goto aL
	}
fR:
	px = Fn3247(m, l0, 1, ay)
	a = m.M
	if 0 <= px {
		goto fS
	}
	hL = -1
fT:
	if hL == -1 {
		b = -1
		goto a
	}
	goto fP
fQ:
	if hH == 19610276 {
		pt = Fn1829(m, l0, aw, 10, 0)
		a = m.M
		aZ = pt
		goto B
	}
	ax = Fn2333(m, aw)
	a = m.M
	if ax == 0 {
		aZ = -1
		goto B
	}
	pu = Fn3254(m, l0, ax)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hI {
		goto aM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ
	if hJ != 0 {
		goto aM
	}
	Fn2323(m, ax)
	a = m.M
aM:
	aZ = pu
	goto B
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch pz + -1 {
	case 0:
		goto fU
	case 1:
		goto fV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cx+I<<2))) = ay
	cy = I
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cy + 1
	hL = 0
	goto fT
fS:
	py = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = py
	goto aL
fV:
	*(*uint16)(unsafe.Add(a, uint32(cx+I<<1))) = uint16(ay)
	cy = I
	goto aN
fU:
	*(*uint8)(unsafe.Add(a, uint32(cx+I))) = uint8(ay)
	pA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cy = pA
	goto aN
aI:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch pH + -1 {
	case 0:
		goto fW
	case 1:
		goto fX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cz+J<<2))) = az
	cA = J
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cA + 1
	hP = 0
	goto fG
fF:
	pG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = pG
	goto aI
fX:
	*(*uint16)(unsafe.Add(a, uint32(cz+J<<1))) = uint16(az)
	cA = J
	goto aO
fW:
	*(*uint8)(unsafe.Add(a, uint32(cz+J))) = uint8(az)
	pI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cA = pI
	goto aO
cE:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aA == 0 {
		K = hQ
		goto fY
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if hV != 19646544 {
		goto fZ
	}
	pL = Fn3254(m, l0, aA)
	a = m.M
	a0 = pL
C:
	if a0 == -1 {
		b = -1
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = pO
fY:
	pP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if pP != 19637168 {
		goto f0
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cC = -1
	pQ = Fn3253(m, l0, 40)
	a = m.M
	if pQ == cC {
		L = cC
		goto d
	}
	if cB < 1 {
		goto D
	}
	pR = *(*int32)(unsafe.Add(a, uint32(K+16)))
	pS = Fn3931(m, l0, pR)
	a = m.M
	if pS < 0 {
		L = cC
		goto d
	}
	if cB == 1 {
		goto f1
	}
	cD = -1
	cE = K + 20
	hY = cB + cD
f2:
	hZ = -1
	pT = Fn3261(m, l0, 17032464, hZ)
	a = m.M
	if pT == hZ {
		L = cD
		goto d
	}
	pU = *(*int32)(unsafe.Add(a, uint32(cE)))
	pV = Fn3931(m, l0, pU)
	a = m.M
	if pV < 0 {
		L = cD
		goto d
	}
	h0 = hY + -1
	if h0 == 0 {
		goto D
	}
	cE = cE + 4
	hY = h0
	goto f2
fZ:
	if hV == 19610276 {
		pM = Fn1829(m, l0, aA, 10, 0)
		a = m.M
		a0 = pM
		goto C
	}
	aB = Fn2333(m, aA)
	a = m.M
	if aB == 0 {
		a0 = -1
		goto C
	}
	pN = Fn3254(m, l0, aB)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hW {
		goto aP
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hX
	if hX != 0 {
		goto aP
	}
	Fn2323(m, aB)
	a = m.M
aP:
	a0 = pN
	goto C
aQ:
	return h1
d:
	h1 = L
	goto aQ
f0:
	pY = Fn3933(m, l0, K)
	a = m.M
	L = pY
	goto d
D:
	pX = Fn3253(m, l0, 41)
	a = m.M
	h1 = pX
	goto aQ
f1:
	cF = -1
	pW = Fn3261(m, l0, 17003087, cF)
	a = m.M
	if pW == cF {
		L = cF
		goto d
	}
	goto D
cy:
	h2 = Fn2579(m, 36)
	a = m.M
	if h2 != 0 {
		d = h2
		goto cz
	}
	p2 = Fn4493(m)
	a = m.M
	e = p2
	goto v
cA:
	p6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(p6)
	e = d
	goto v
cB:
	Fn2582(m, d)
	a = m.M
	e = 0
	goto v
w:
	l = Fn3264(m, e)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	qb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	if qb != 0 {
		goto f3
	}
	qc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e))) = qc
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18]))) = e
f4:
	if l == 0 {
		b = k
		goto a
	}
	ia = 16883081
	qd = Fn9540(m, ia)
	a = m.M
	ib = l0 + 20
	qe = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = 0
	id = Fn3392(m, l0, ia, qd, 1, ic, ic)
	a = m.M
	if -1 < id {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = qe
f5:
	if id == -1 {
		a8 = -1
		goto f6
	}
	n = Fn2334(m, l)
	a = m.M
	if n != 0 {
		goto f7
	}
	im = -1
f8:
	if im == -1 {
		goto f9
	}
	in = 0
ga:
	a8 = in
f6:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		b = a8
		goto a
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		b = a8
		goto a
	}
	Fn2323(m, l)
	a = m.M
	return a8
cD:
	if e == 0 {
		goto aR
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h8 {
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h9
	if h9 != 0 {
		goto E
	}
	Fn2323(m, a4)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	p9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	if p9 != 0 {
		goto gb
	}
	qa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e))) = qa
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18]))) = e
gc:
	return -1
aR:
	goto gc
gb:
	Fn2582(m, e)
	a = m.M
	goto aR
f3:
	Fn2582(m, e)
	a = m.M
	goto f4
f7:
	ie = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ie != 19603868 {
		goto gd
	}
	sI = *(*float64)(unsafe.Add(a, uint32(l+8)))
	if base.F64_eq(base.F64_abs(sI), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aS
	}
	N = n
aT:
	cJ = Fn3255(m, l0, N)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ik {
		a7 = cJ
		goto F
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = il
	if il != 0 {
		a7 = cJ
		goto F
	}
	Fn2323(m, N)
	a = m.M
	a7 = cJ
F:
	im = a7
	goto f8
aS:
	ig = -1
	ih = Fn3459(m, n, 19713824, 19697804, ig)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto aU
	}
	Fn2323(m, n)
	a = m.M
aU:
	if ih == 0 {
		a7 = ig
		goto F
	}
	N = ih
	goto aT
gd:
	if ie == 19579228 {
		goto aS
	}
	N = n
	goto aT
f9:
	in = -1
	goto ga
cs:
	iq = Fn2579(m, 36)
	a = m.M
	if iq != 0 {
		f = iq
		goto ct
	}
	qi = Fn4493(m)
	a = m.M
	g = qi
	goto s
cu:
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(qm)
	g = f
	goto s
cv:
	Fn2582(m, f)
	a = m.M
	g = 0
	goto s
t:
	o = Fn3264(m, g)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	qr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19])))
	if qr != 0 {
		goto ge
	}
	qs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(g))) = qs
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[18]))) = g
gf:
	if o == 0 {
		b = k
		goto a
	}
	iy = 16801320
	qt = Fn9540(m, iy)
	a = m.M
	iz = l0 + 20
	qu = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = 0
	iB = Fn3392(m, l0, iy, qt, 1, iA, iA)
	a = m.M
	if -1 < iB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = qu
gg:
	if iB == -1 {
		bg = -1
		goto gh
	}
	p = Fn2334(m, o)
	a = m.M
	if p != 0 {
		goto gi
	}
	iJ = -1
gj:
	if iJ == -1 {
		goto gk
	}
	iK = 0
gl:
	bg = iK
gh:
	iL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iL {
		b = bg
		goto a
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iM
	if iM != 0 {
		b = bg
		goto a
	}
	Fn2323(m, o)
	a = m.M
	return bg
cx:
	if g == 0 {
		goto aV
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		goto G
	}
	Fn2323(m, bc)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	qp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19])))
	if qp != 0 {
		goto gm
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(g))) = qq
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18]))) = g
gn:
	return -1
aV:
	goto gn
gm:
	Fn2582(m, g)
	a = m.M
	goto aV
ge:
	Fn2582(m, g)
	a = m.M
	goto gf
gi:
	iC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if iC != 19603868 {
		goto gp
	}
	sJ = *(*float64)(unsafe.Add(a, uint32(o+8)))
	if base.F64_eq(base.F64_abs(sJ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aW
	}
	O = p
aX:
	cN = Fn3255(m, l0, O)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iH {
		bf = cN
		goto H
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iI
	if iI != 0 {
		bf = cN
		goto H
	}
	Fn2323(m, O)
	a = m.M
	bf = cN
H:
	iJ = bf
	goto gj
aW:
	iD = -1
	iE = Fn3459(m, p, 19713824, 19697804, iD)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iF {
		goto aY
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iG
	if iG != 0 {
		goto aY
	}
	Fn2323(m, p)
	a = m.M
aY:
	if iE == 0 {
		bf = iD
		goto H
	}
	O = iE
	goto aX
gp:
	if iC == 19579228 {
		goto aW
	}
	O = p
	goto aX
gk:
	iK = -1
	goto gl
cp:
	iN = -1
	qw = Fn3927(m, bh, qv, 2)
	a = m.M
	if qw == iN {
		Fn3248(m, bh)
		a = m.M
		cO = -1
		goto S
	}
	P = Fn3265(m, bh)
	a = m.M
	if P == 0 {
		bj = iN
		goto I
	}
	iO = 1
	qx = Fn3430(m, P, 19727356, 0, iO, iO)
	a = m.M
	if qx != 0 {
		goto gq
	}
	iP = 17031437
gr:
	iQ = -1
	qy = Fn3261(m, l0, iP, iQ)
	a = m.M
	if qy == iQ {
		bi = -1
		goto gs
	}
	iR = -1
	qz = Fn3255(m, l0, P)
	a = m.M
	if qz == iR {
		goto gt
	}
	iS = 0
gu:
	bi = iS
gs:
	iT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iT {
		bj = bi
		goto I
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	if iU != 0 {
		bj = bi
		goto I
	}
	Fn2323(m, P)
	a = m.M
	bj = bi
I:
	cO = bj
	goto S
gq:
	iP = 16777682
	goto gr
gt:
	iS = iR
	goto gu
T:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if iZ == 0 {
		goto gv
	}
	i0 = -1
	qD = Fn3253(m, l0, 58)
	a = m.M
	if qD == i0 {
		cP = i0
		goto aZ
	}
	i1 = -1
	qE = Fn3932(m, l0, iZ, 1)
	a = m.M
	if qE == i1 {
		cP = i1
		goto aZ
	}
gv:
	cP = 0
aZ:
	if cP == -1 {
		b = -1
		goto a
	}
	aC = 125
	qF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qF) < uint32(aC) {
		goto gw
	}
	qG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < qG-i2 {
		Q = i2
		goto a0
	}
gw:
	qH = Fn3247(m, l0, 1, aC)
	a = m.M
	if 0 <= qH {
		goto gx
	}
	i3 = -1
gy:
	return i3
q:
	qB = Fn9540(m, bk)
	a = m.M
	iW = l0 + 20
	qC = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = 0
	iY = Fn3392(m, l0, bk, qB, 1, iX, iX)
	a = m.M
	if -1 < iY {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = qC
gz:
	if iY == -1 {
		b = -1
		goto a
	}
	goto T
cq:
	bk = 16848529
	goto q
cr:
	bk = 16835005
	goto q
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	qJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch qJ + -1 {
	case 0:
		goto gA
	case 1:
		goto gB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cQ+Q<<2))) = aC
	cR = Q
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cR + 1
	i3 = 0
	goto gy
gx:
	qI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = qI
	goto a0
gB:
	*(*uint16)(unsafe.Add(a, uint32(cQ+Q<<1))) = uint16(aC)
	cR = Q
	goto a1
gA:
	*(*uint8)(unsafe.Add(a, uint32(cQ+Q))) = uint8(aC)
	qK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cR = qK
	goto a1
ci:
	qQ = *(*int32)(unsafe.Add(a, _consts[23]))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(qQ+87))))
	if qR&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = i4
		qS = *(*int32)(unsafe.Add(a, _consts[10]))
		qT = Fn4454(m, qS, 16951421, R+16)
		a = m.M
		cS = -2
		goto Q
	}
	qU = Fn3431(m, q, i4, 0, i5, i5)
	a = m.M
	cS = qU
	goto Q
cj:
	cT = 16777682
	goto ck
cm:
	if i9 == 19610276 {
		qY = Fn1829(m, l0, q, 10, 0)
		a = m.M
		bl = qY
		goto o
	}
	aD = Fn2333(m, q)
	a = m.M
	if aD == 0 {
		bl = -1
		goto o
	}
	qZ = Fn3254(m, l0, aD)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ja {
		goto a2
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jb
	if jb != 0 {
		goto a2
	}
	Fn2323(m, aD)
	a = m.M
a2:
	bl = qZ
	goto o
R:
	jg = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if jg == 0 {
		goto gC
	}
	jh = -1
	q3 = Fn3253(m, l0, 58)
	a = m.M
	if q3 == jh {
		cU = jh
		goto a3
	}
	ji = -1
	q4 = Fn3932(m, l0, jg, 1)
	a = m.M
	if q4 == ji {
		cU = ji
		goto a3
	}
gC:
	cU = 0
a3:
	if cU == -1 {
		b = -1
		goto a
	}
	jj = 16777678
	q5 = Fn9540(m, jj)
	a = m.M
	jk = l0 + 20
	q6 = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = 0
	jm = Fn3392(m, l0, jj, q5, 1, jl, jl)
	a = m.M
	if -1 < jm {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = q6
gD:
	return jm
p:
	q1 = Fn9540(m, bm)
	a = m.M
	jd = l0 + 20
	q2 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = 0
	jf = Fn3392(m, l0, bm, q1, 1, je, je)
	a = m.M
	if -1 < jf {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = q2
gE:
	if jf == -1 {
		b = -1
		goto a
	}
	goto R
cn:
	bm = 16848529
	goto p
co:
	bm = 16835005
	goto p
P:
	cW = 17002941
	goto cf
ch:
	if js == 19610276 {
		re = Fn1829(m, l0, bn, 10, 0)
		a = m.M
		bo = re
		goto n
	}
	aE = Fn2333(m, bn)
	a = m.M
	if aE == 0 {
		bo = -1
		goto n
	}
	rf = Fn3254(m, l0, aE)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jt {
		goto a4
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ju
	if ju != 0 {
		goto a4
	}
	Fn2323(m, aE)
	a = m.M
a4:
	bo = rf
	goto n
N:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rm + -1 {
	case 0:
		goto gF
	case 1:
		goto gG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cX+S<<2))) = aF
	cY = S
a5:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cY + 1
	jx = 0
	goto cb
ca:
	rl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = rl
	goto N
gG:
	*(*uint16)(unsafe.Add(a, uint32(cX+S<<1))) = uint16(aF)
	cY = S
	goto a5
gF:
	*(*uint8)(unsafe.Add(a, uint32(cX+S))) = uint8(aF)
	rn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cY = rn
	goto a5
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ru = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ru + -1 {
	case 0:
		goto gH
	case 1:
		goto gI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cZ+T<<2))) = aG
	c0 = T
a6:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c0 + 1
	jA = 0
	goto ce
cd:
	rt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = rt
	goto O
gI:
	*(*uint16)(unsafe.Add(a, uint32(cZ+T<<1))) = uint16(aG)
	c0 = T
	goto a6
gH:
	*(*uint8)(unsafe.Add(a, uint32(cZ+T))) = uint8(aG)
	rv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c0 = rv
	goto a6
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rA + -1 {
	case 0:
		goto gJ
	case 1:
		goto gK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c1+U<<2))) = aH
	c2 = U
a7:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c2 + 1
	jC = 0
	goto b6
b5:
	rz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = rz
	goto M
gK:
	*(*uint16)(unsafe.Add(a, uint32(c1+U<<1))) = uint16(aH)
	c2 = U
	goto a7
gJ:
	*(*uint8)(unsafe.Add(a, uint32(c1+U))) = uint8(aH)
	rB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c2 = rB
	goto a7
b7:
	jE = jD
	goto b8
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rJ + -1 {
	case 0:
		goto gL
	case 1:
		goto gM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c3+V<<2))) = aI
	c4 = V
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c4 + 1
	jI = 0
	goto bZ
bY:
	rI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	V = rI
	goto K
gM:
	*(*uint16)(unsafe.Add(a, uint32(c3+V<<1))) = uint16(aI)
	c4 = V
	goto a8
gL:
	*(*uint8)(unsafe.Add(a, uint32(c3+V))) = uint8(aI)
	rK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c4 = rK
	goto a8
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	rR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch rR + -1 {
	case 0:
		goto gN
	case 1:
		goto gO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c5+W<<2))) = aJ
	c6 = W
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c6 + 1
	jM = 0
	goto b3
b2:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = rQ
	goto L
gO:
	*(*uint16)(unsafe.Add(a, uint32(c5+W<<1))) = uint16(aJ)
	c6 = W
	goto a9
gN:
	*(*uint8)(unsafe.Add(a, uint32(c5+W))) = uint8(aJ)
	rS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c6 = rS
	goto a9
bV:
	if jP == 19610276 {
		rW = Fn1829(m, l0, bp, 10, 0)
		a = m.M
		bq = rW
		goto m
	}
	aK = Fn2333(m, bp)
	a = m.M
	if aK == 0 {
		bq = -1
		goto m
	}
	rX = Fn3254(m, l0, aK)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jQ {
		goto ba
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jR
	if jR != 0 {
		goto ba
	}
	Fn2323(m, aK)
	a = m.M
ba:
	bq = rX
	goto m
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch r2 + -1 {
	case 0:
		goto gP
	case 1:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c7+X<<2))) = aL
	c8 = X
bb:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c8 + 1
	jT = 0
	goto bR
bQ:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = r1
	goto J
gQ:
	*(*uint16)(unsafe.Add(a, uint32(c7+X<<1))) = uint16(aL)
	c8 = X
	goto bb
gP:
	*(*uint8)(unsafe.Add(a, uint32(c7+X))) = uint8(aL)
	r3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c8 = r3
	goto bb
e:
	aM = 93
	sb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(sb) < uint32(aM) {
		goto gR
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < sc-j2 {
		Y = j2
		goto bc
	}
gR:
	sd = Fn3247(m, l0, 1, aM)
	a = m.M
	if 0 <= sd {
		goto gS
	}
	j3 = -1
gT:
	return j3
bU:
	return -1
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch sf + -1 {
	case 0:
		goto gU
	case 1:
		goto gV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dc+Y<<2))) = aM
	dd = Y
bd:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = dd + 1
	j3 = 0
	goto gT
gS:
	se = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = se
	goto bc
gV:
	*(*uint16)(unsafe.Add(a, uint32(dc+Y<<1))) = uint16(aM)
	dd = Y
	goto bd
gU:
	*(*uint8)(unsafe.Add(a, uint32(dc+Y))) = uint8(aM)
	sg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dd = sg
	goto bd
bN:
	if l2 == 0 {
		goto gW
	}
	j9 = 17021886
	sj = Fn9540(m, j9)
	a = m.M
	ka = l0 + 20
	sk = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = 0
	kc = Fn3392(m, l0, j9, sj, 1, kb, kb)
	a = m.M
	if -1 < kc {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = sk
gX:
	if kc == -1 {
		b = -1
		goto a
	}
gW:
	if br < 1 {
		goto be
	}
	kd = -1
	sl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl+8)))
	sn = Fn3927(m, l0, sm, 1)
	a = m.M
	if sn == kd {
		b = kd
		goto a
	}
	if br == 1 {
		goto gY
	}
	ke = br + -1
	de = 12
gZ:
	kf = 17032464
	so = Fn9540(m, kf)
	a = m.M
	kg = l0 + 20
	sp = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = 0
	ki = Fn3392(m, l0, kf, so, 1, kh, kh)
	a = m.M
	if -1 < ki {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = sp
g0:
	if ki == -1 {
		goto g1
	}
	kj = -1
	sq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq+de)))
	ss = Fn3927(m, l0, sr, 1)
	a = m.M
	if ss == kj {
		b = kj
		goto a
	}
	kk = ke + -1
	if kk != 0 {
		ke = kk
		de = de + 4
		goto gZ
	}
be:
	if l2 == 0 {
		goto b
	}
	kp = 17021884
	sv = Fn9540(m, kp)
	a = m.M
	kq = l0 + 20
	sw = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = 0
	ks = Fn3392(m, l0, kp, sv, 1, kr, kr)
	a = m.M
	if -1 < ks {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sw
g2:
	if ks != -1 {
		goto b
	}
	b = -1
	goto a
gY:
	kl = 17003087
	st = Fn9540(m, kl)
	a = m.M
	km = l0 + 20
	su = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = 0
	ko = Fn3392(m, l0, kl, st, 1, kn, kn)
	a = m.M
	if -1 < ko {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = su
g3:
	if ko == -1 {
		b = -1
		goto a
	}
	goto be
g1:
	return -1
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, cC, c, V, cD, ap, aq, cE, W, d, ar, X, z, as, cF int32
	var cG, k, cH, at, au, A, cI, av, cJ, aw, cK, ax, ay, az, cL, cM int32
	var Y, B, aA, cN, cO, l, cP, aB, aC, C, cQ, aD, cR, aE, cS, aF int32
	var aG, aH, cT, cU, Z, n, cV, cW, aI, cX, cY, e, aa, cZ, c0, ab int32
	var aJ, aK, c1, c2, c3, aL, c4, aM, c5, aN, aO, ac, aP, aQ, o, p int32
	var aR, c6, aS, c7, aT, aU, c8, aV, D, aW, c9, da, q, db, aX, aY int32
	var E, aZ, dc, a0, dd, a1, de, a2, a3, a4, df, dg, a5, dh, a6, F int32
	var a7, di, dj, r, dk, a8, a9, G, ba, dl, bb, dm, bc, dn, bd, be int32
	var bf, do, dp, s, dq, dr, bg, ds, dt, f, ad, du, dv, ae, bh, bi int32
	var dw, dx, dy, bj, dz, bk, dA, bl, bm, bn, dB, bo, dC, bp, dD, bq int32
	var dE, br, bs, bt, bu, dF, bv, dG, bw, bx, H, by, I, bz, dH, dI int32
	var t, dJ, bA, bB, J, dK, bC, dL, bD, dM, bE, bF, bG, dN, dO, g int32
	var af, ag, dP, h, bH, dQ, K, bI, dR, bJ, dS, bK, bL, dT, bM, ah int32
	var L, bN, dU, dV, u, dW, bO, bP, N, dX, bQ, dY, bR, dZ, bS, bT int32
	var bU, d0, d1, bV, bW, d2, bX, v, d3, d4, bY, d5, d6, i, ai, d7 int32
	var d8, aj, bZ, b0, d9, b1, O, ak, b2, b3, ea, b4, eb, b5, b6, ec int32
	var b7, P, b8, ed, ee, w, ef, b9, ca, Q, cb, eg, cc, eh, cd, ei int32
	var ce, cf, cg, ej, ek, el, ch, x, em, en, ci, eo, ep, j, al, eq int32
	var er, am, cj, ck, es, cl, an, et, cm, eu, cn, ev, co, cp, cq, ew int32
	var cr, ex, cs, ct, cu, ao, R, cv, ey, ez, y, eA, cw, cx, S, eB int32
	var cy, eC, cz, eD, cA, cB, eE, eF, b int32
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == T {
		c = T
		goto H
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	c = cC
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 0 {
		ap = T
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = cD
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aq != 0 {
		goto J
	}
	W = 0
K:
	d = ap + c
	ar = base.B2i32(d < 1)
	if d < 1 {
		goto f
	}
	if 0 < c {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(V-c<<2+8)))
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	as = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if as != 19646544 {
		goto M
	}
	cF = Fn3254(m, l0, z)
	a = m.M
	A = cF
g:
	if A < 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if cI == 0 {
		goto c
	}
	av = 17032206
	cJ = Fn9540(m, av)
	a = m.M
	aw = l0 + 20
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 0
	ay = Fn3392(m, l0, av, cJ, 1, ax, ax)
	a = m.M
	if -1 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK
N:
	if ay == -1 {
		b = -1
		goto a
	}
	az = -1
	cL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cM = Fn3927(m, l0, cL, 1)
	a = m.M
	if cM != az {
		goto c
	}
	b = az
a:
	return b
J:
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	W = cE
	goto K
b:
	b = -1
	goto a
f:
	dB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if dB != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bo == 0 {
		g = ar
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dC == 0 {
		g = ar
		goto d
	}
O:
	if d < 1 {
		goto P
	}
	bp = 17032464
	dD = Fn9540(m, bp)
	a = m.M
	bq = l0 + 20
	dE = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	bs = Fn3392(m, l0, bp, dD, 1, br, br)
	a = m.M
	if -1 < bs {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
Q:
	if bs == -1 {
		b = -1
		goto a
	}
P:
	bt = -1
	bu = 17003215
	dF = Fn9540(m, bu)
	a = m.M
	bv = l0 + 20
	dG = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = 0
	bx = Fn3392(m, l0, bu, dF, 1, bw, bw)
	a = m.M
	if -1 < bx {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dG
R:
	if bx == -1 {
		b = bt
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if H != 0 {
		goto S
	}
	g = 0
d:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ag == af {
		h = af
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = dP
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bH == 0 {
		K = af
		goto U
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	K = dQ
U:
	if h < 1 {
		an = g
		goto o
	}
	if g != 0 {
		bM = ag
		goto V
	}
	bI = 17032464
	dR = Fn9540(m, bI)
	a = m.M
	bJ = l0 + 20
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = Fn3392(m, l0, bI, dR, 1, bK, bK)
	a = m.M
	if -1 < bL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dS
W:
	if bL == -1 {
		b = -1
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bM = dT
V:
	ah = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	L = *(*int32)(unsafe.Add(a, uint32(ah)))
	bN = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bN != 19646544 {
		goto X
	}
	dU = Fn3254(m, l0, L)
	a = m.M
	N = dU
h:
	if N < 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if dX == 0 {
		goto Y
	}
	bQ = 17032206
	dY = Fn9540(m, bQ)
	a = m.M
	bR = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = 0
	bT = Fn3392(m, l0, bQ, dY, 1, bS, bS)
	a = m.M
	if -1 < bT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dZ
Z:
	if bT == -1 {
		b = -1
		goto a
	}
	bU = -1
	d0 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	d1 = Fn3927(m, l0, d0, 1)
	a = m.M
	if d1 == bU {
		b = bU
		goto a
	}
Y:
	bV = 0
	bW = K - h
	if bW < bV {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(d2+bW<<2+8)))
	if bX == 0 {
		goto p
	}
	v = 61
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(d3) < uint32(v) {
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < d4-bY {
		i = bY
		goto q
	}
aa:
	d5 = Fn3247(m, l0, 1, v)
	a = m.M
	if 0 <= d5 {
		goto ab
	}
	bZ = -1
ac:
	if bZ == -1 {
		b = -1
		goto a
	}
	b0 = -1
	d9 = Fn3927(m, l0, bX, 1)
	a = m.M
	if d9 == b0 {
		b = b0
		goto a
	}
p:
	if h == 1 {
		an = bV
		goto o
	}
	b1 = 2
	O = 12
	ak = 1 - h
ad:
	b2 = -1
	b3 = 17032464
	ea = Fn9540(m, b3)
	a = m.M
	b4 = l0 + 20
	eb = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = 0
	b6 = Fn3392(m, l0, b3, ea, 1, b5, b5)
	a = m.M
	if -1 < b6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eb
ae:
	if b6 == -1 {
		b = b2
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ec+O)))
	P = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if b8 != 19646544 {
		goto af
	}
	ed = Fn3254(m, l0, P)
	a = m.M
	Q = ed
i:
	if Q < 0 {
		b = b2
		goto a
	}
	cb = b7 + 4
	eg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eg == 0 {
		goto ag
	}
	cc = 17032206
	eh = Fn9540(m, cc)
	a = m.M
	cd = l0 + 20
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 0
	cf = Fn3392(m, l0, cc, eh, 1, ce, ce)
	a = m.M
	if -1 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei
ah:
	if cf == -1 {
		b = -1
		goto a
	}
	cg = -1
	ej = *(*int32)(unsafe.Add(a, uint32(cb)))
	ek = Fn3927(m, l0, ej, 1)
	a = m.M
	if ek == cg {
		b = cg
		goto a
	}
ag:
	if K+ak < 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ch = *(*int32)(unsafe.Add(a, uint32(el+(K<<(uint(b1)%32)-h<<(uint(b1)%32))+O)))
	if ch == 0 {
		goto r
	}
	x = 61
	em = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(em) < uint32(x) {
		goto ai
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < en-ci {
		j = ci
		goto s
	}
ai:
	eo = Fn3247(m, l0, 1, x)
	a = m.M
	if 0 <= eo {
		goto aj
	}
	cj = -1
ak:
	if cj == -1 {
		b = -1
		goto a
	}
	ck = -1
	es = Fn3927(m, l0, ch, 1)
	a = m.M
	if es == ck {
		b = ck
		goto a
	}
r:
	cl = ak + 1
	if cl != 0 {
		O = O + 4
		ak = cl
		goto ad
	}
	an = 0
o:
	et = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if et != 0 {
		goto al
	}
	return 0
c:
	Z = W - d
	if Z < 0 {
		goto am
	}
	n = 61
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(cV) < uint32(n) {
		goto an
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < cW-aI {
		e = aI
		goto t
	}
an:
	cX = Fn3247(m, l0, 1, n)
	a = m.M
	if 0 <= cX {
		goto ao
	}
	aJ = -1
ap:
	if aJ == -1 {
		b = -1
		goto a
	}
	aK = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+Z<<2+8)))
	c3 = Fn3927(m, l0, c2, 1)
	a = m.M
	if c3 == aK {
		b = aK
		goto a
	}
am:
	if c != 1 {
		goto aq
	}
	aL = 16984863
	c4 = Fn9540(m, aL)
	a = m.M
	aM = l0 + 20
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = 0
	aO = Fn3392(m, l0, aL, c4, 1, aN, aN)
	a = m.M
	if -1 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5
ar:
	if aO == -1 {
		b = -1
		goto a
	}
aq:
	if d == 1 {
		goto f
	}
	ac = 2
	aP = 12
	aQ = 0
	o = 1
	p = aQ
as:
	aR = 17032464
	c6 = Fn9540(m, aR)
	a = m.M
	aS = l0 + 20
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 0
	aU = Fn3392(m, l0, aR, c6, 1, aT, aT)
	a = m.M
	if -1 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7
at:
	if aU == -1 {
		goto b
	}
	if c <= o {
		goto au
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(c8+p+12)))
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if aW != 19646544 {
		goto av
	}
	c9 = Fn3254(m, l0, D)
	a = m.M
	E = c9
j:
	if E < 0 {
		goto b
	}
	aZ = aV + 4
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dc == 0 {
		goto e
	}
	a0 = 17032206
	dd = Fn9540(m, a0)
	a = m.M
	a1 = l0 + 20
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 0
	a3 = Fn3392(m, l0, a0, dd, 1, a2, a2)
	a = m.M
	if -1 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = de
aw:
	if a3 == -1 {
		b = -1
		goto a
	}
	a4 = -1
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dg = Fn3927(m, l0, df, 1)
	a = m.M
	if dg != a4 {
		goto e
	}
	b = a4
	goto a
L:
	Y = *(*int32)(unsafe.Add(a, uint32(U+8)))
	B = *(*int32)(unsafe.Add(a, uint32(Y)))
	aA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aA != 19646544 {
		goto ax
	}
	cN = Fn3254(m, l0, B)
	a = m.M
	C = cN
k:
	if C < 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if cQ == 0 {
		goto c
	}
	aD = 17032206
	cR = Fn9540(m, aD)
	a = m.M
	aE = l0 + 20
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 0
	aG = Fn3392(m, l0, aD, cR, 1, aF, aF)
	a = m.M
	if -1 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
ay:
	if aG == -1 {
		b = -1
		goto a
	}
	aH = -1
	cT = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cU = Fn3927(m, l0, cT, 1)
	a = m.M
	if cU == aH {
		b = aH
		goto a
	}
	goto c
M:
	if as == 19610276 {
		cG = Fn1829(m, l0, z, 10, 0)
		a = m.M
		A = cG
		goto g
	}
	k = Fn2333(m, z)
	a = m.M
	if k == 0 {
		A = -1
		goto g
	}
	cH = Fn3254(m, l0, k)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto u
	}
	Fn2323(m, k)
	a = m.M
u:
	A = cH
	goto g
ax:
	if aA == 19610276 {
		cO = Fn1829(m, l0, B, 10, 0)
		a = m.M
		C = cO
		goto k
	}
	l = Fn2333(m, B)
	a = m.M
	if l == 0 {
		C = -1
		goto k
	}
	cP = Fn3254(m, l0, l)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto v
	}
	Fn2323(m, l)
	a = m.M
v:
	C = cP
	goto k
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch cZ + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+e<<2))) = n
	ab = e
w:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ab + 1
	aJ = 0
	goto ap
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = cY
	goto t
aA:
	*(*uint16)(unsafe.Add(a, uint32(aa+e<<1))) = uint16(n)
	ab = e
	goto w
az:
	*(*uint8)(unsafe.Add(a, uint32(aa+e))) = uint8(n)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ab = c0
	goto w
e:
	if Z+o < 0 {
		goto aB
	}
	s = 61
	dq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dq) < uint32(s) {
		goto aC
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dr-bg {
		f = bg
		goto x
	}
aC:
	ds = Fn3247(m, l0, 1, s)
	a = m.M
	if 0 <= ds {
		goto aD
	}
	bh = -1
aE:
	if bh == -1 {
		b = -1
		goto a
	}
	bi = -1
	dw = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+(W<<(uint(ac)%32)-d<<(uint(ac)%32)+aP)+p)))
	dy = Fn3927(m, l0, dx, 1)
	a = m.M
	if dy == bi {
		b = bi
		goto a
	}
aB:
	if aQ-c+o != -1 {
		goto aF
	}
	bj = 16984863
	dz = Fn9540(m, bj)
	a = m.M
	bk = l0 + 20
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 0
	bm = Fn3392(m, l0, bj, dz, 1, bl, bl)
	a = m.M
	if -1 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dA
aG:
	if bm == -1 {
		b = -1
		goto a
	}
aF:
	bn = o + 1
	if d != bn {
		o = bn
		p = p + 4
		goto as
	}
	goto f
au:
	a5 = 4
	dh = *(*int32)(unsafe.Add(a, uint32(l1+a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dh+(aP-c<<(uint(ac)%32))+p)))
	F = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F+a5)))
	if a7 != 19646544 {
		goto aH
	}
	di = Fn3254(m, l0, F)
	a = m.M
	G = di
l:
	if G < 0 {
		goto b
	}
	ba = a6 + 4
	dl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dl == 0 {
		goto e
	}
	bb = 17032206
	dm = Fn9540(m, bb)
	a = m.M
	bc = l0 + 20
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 0
	be = Fn3392(m, l0, bb, dm, 1, bd, bd)
	a = m.M
	if -1 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dn
aI:
	if be == -1 {
		b = -1
		goto a
	}
	bf = -1
	do = *(*int32)(unsafe.Add(a, uint32(ba)))
	dp = Fn3927(m, l0, do, 1)
	a = m.M
	if dp == bf {
		b = bf
		goto a
	}
	goto e
av:
	if aW == 19610276 {
		da = Fn1829(m, l0, D, 10, 0)
		a = m.M
		E = da
		goto j
	}
	q = Fn2333(m, D)
	a = m.M
	if q == 0 {
		E = -1
		goto j
	}
	db = Fn3254(m, l0, q)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto y
	}
	Fn2323(m, q)
	a = m.M
y:
	E = db
	goto j
aH:
	if a7 == 19610276 {
		dj = Fn1829(m, l0, F, 10, 0)
		a = m.M
		G = dj
		goto l
	}
	r = Fn2333(m, F)
	a = m.M
	if r == 0 {
		G = -1
		goto l
	}
	dk = Fn3254(m, l0, r)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto z
	}
	Fn2323(m, r)
	a = m.M
z:
	G = dk
	goto l
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	du = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch du + -1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ad+f<<2))) = s
	ae = f
A:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ae + 1
	bh = 0
	goto aE
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = dt
	goto x
aK:
	*(*uint16)(unsafe.Add(a, uint32(ad+f<<1))) = uint16(s)
	ae = f
	goto A
aJ:
	*(*uint8)(unsafe.Add(a, uint32(ad+f))) = uint8(s)
	dv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ae = dv
	goto A
S:
	by = 0
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bz != 19646544 {
		goto aL
	}
	dH = Fn3254(m, l0, I)
	a = m.M
	J = dH
m:
	if J < 0 {
		b = bt
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dK == 0 {
		g = by
		goto d
	}
	bC = 17032206
	dL = Fn9540(m, bC)
	a = m.M
	bD = l0 + 20
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = 0
	bF = Fn3392(m, l0, bC, dL, 1, bE, bE)
	a = m.M
	if -1 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dM
aM:
	if bF == -1 {
		b = -1
		goto a
	}
	bG = -1
	dN = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dO = Fn3927(m, l0, dN, 1)
	a = m.M
	if dO == bG {
		b = bG
		goto a
	}
	g = by
	goto d
aL:
	if bz == 19610276 {
		dI = Fn1829(m, l0, I, 10, 0)
		a = m.M
		J = dI
		goto m
	}
	t = Fn2333(m, I)
	a = m.M
	if t == 0 {
		J = -1
		goto m
	}
	dJ = Fn3254(m, l0, t)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto B
	}
	Fn2323(m, t)
	a = m.M
B:
	J = dJ
	goto m
X:
	if bN == 19610276 {
		dV = Fn1829(m, l0, L, 10, 0)
		a = m.M
		N = dV
		goto h
	}
	u = Fn2333(m, L)
	a = m.M
	if u == 0 {
		N = -1
		goto h
	}
	dW = Fn3254(m, l0, u)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto C
	}
	Fn2323(m, u)
	a = m.M
C:
	N = dW
	goto h
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch d7 + -1 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ai+i<<2))) = v
	aj = i
D:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aj + 1
	bZ = 0
	goto ac
ab:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = d6
	goto q
aO:
	*(*uint16)(unsafe.Add(a, uint32(ai+i<<1))) = uint16(v)
	aj = i
	goto D
aN:
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(v)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = d8
	goto D
af:
	if b8 == 19610276 {
		ee = Fn1829(m, l0, P, 10, 0)
		a = m.M
		Q = ee
		goto i
	}
	w = Fn2333(m, P)
	a = m.M
	if w == 0 {
		Q = -1
		goto i
	}
	ef = Fn3254(m, l0, w)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto E
	}
	Fn2323(m, w)
	a = m.M
E:
	Q = ef
	goto i
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch eq + -1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+j<<2))) = x
	am = j
F:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = am + 1
	cj = 0
	goto ak
aj:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = ep
	goto s
aQ:
	*(*uint16)(unsafe.Add(a, uint32(al+j<<1))) = uint16(x)
	am = j
	goto F
aP:
	*(*uint8)(unsafe.Add(a, uint32(al+j))) = uint8(x)
	er = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	am = er
	goto F
al:
	if an != 0 {
		goto aR
	}
	cm = 17032464
	eu = Fn9540(m, cm)
	a = m.M
	cn = l0 + 20
	ev = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 0
	cp = Fn3392(m, l0, cm, eu, 1, co, co)
	a = m.M
	if -1 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ev
aS:
	if cp == -1 {
		b = -1
		goto a
	}
aR:
	cq = 17003105
	ew = Fn9540(m, cq)
	a = m.M
	cr = l0 + 20
	ex = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = 0
	ct = Fn3392(m, l0, cq, ew, 1, cs, cs)
	a = m.M
	if -1 < ct {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ex
aT:
	if ct == -1 {
		b = -1
		goto a
	}
	cu = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = *(*int32)(unsafe.Add(a, uint32(ao)))
	cv = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if cv != 19646544 {
		goto aU
	}
	ey = Fn3254(m, l0, R)
	a = m.M
	S = ey
n:
	if S < 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if eB == 0 {
		b = cu
		goto a
	}
	cy = 17032206
	eC = Fn9540(m, cy)
	a = m.M
	cz = l0 + 20
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 0
	cB = Fn3392(m, l0, cy, eC, 1, cA, cA)
	a = m.M
	if -1 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eD
aV:
	if cB == -1 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	eF = Fn3927(m, l0, eE, 1)
	a = m.M
	if eF != -1 {
		b = cu
		goto a
	}
	goto b
aU:
	if cv == 19610276 {
		ez = Fn1829(m, l0, R, 10, 0)
		a = m.M
		S = ez
		goto n
	}
	y = Fn2333(m, R)
	a = m.M
	if y == 0 {
		S = -1
		goto n
	}
	eA = Fn3254(m, l0, y)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto G
	}
	Fn2323(m, y)
	a = m.M
G:
	S = eA
	goto n
}
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, g, k, b, x, l, n, y, o, z, A, h, B, p, C int32
	var D, q, r, s, i, t, E, u, F, G, H, v, c, d, w, f int32
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 1 {
		f = e
		goto b
	}
	g = l1 + 8
	k = j
e:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != 0 {
		goto f
	}
	l = 17031492
g:
	n = -1
	y = Fn3261(m, l0, l, n)
	a = m.M
	if y == n {
		c = -1
		goto a
	}
	o = -1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn3927(m, l0, z, 0)
	a = m.M
	if A == o {
		c = o
		goto a
	}
	h = -1
	B = Fn3261(m, l0, 17031507, h)
	a = m.M
	if B == h {
		c = h
		goto a
	}
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = Fn3927(m, l0, C, 2)
	a = m.M
	if D == p {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if q != 0 {
		goto h
	}
	d = 0
c:
	if d == -1 {
		goto i
	}
	w = k + -1
	if w == 0 {
		f = e
		goto b
	}
	g = g + 4
	k = w
	goto e
b:
	return f
i:
	f = -1
	goto b
a:
	d = c
	goto c
f:
	l = 17031486
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(1 <= r) {
		d = 0
		goto c
	}
	s = r
	i = 8
j:
	t = -1
	E = Fn3261(m, l0, 17031525, t)
	a = m.M
	if E != t {
		goto k
	}
	d = -1
	goto c
d:
	d = 0
	goto c
k:
	u = -1
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+i)))
	H = Fn3927(m, l0, G, 2)
	a = m.M
	if H == u {
		c = u
		goto a
	}
	v = s + -1
	if v != 0 {
		s = v
		i = i + 4
		goto j
	}
	goto d
	goto d
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, K, L, s, N, O, b, j, P, Q, k, t, u, R, S, l int32
	var v, n, w, e, T, x, y, U, z, V, W, o, X, A, Y, Z int32
	var B, C, D, p, E, aa, F, ab, ac, ad, G, f, g, H, h, ae int32
	var af, I, ag, ah, c, q, ai, aj, r, J, i int32
	d = 40
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(K) < uint32(d) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < L-s {
		b = s
		goto d
	}
i:
	N = Fn3247(m, l0, 1, d)
	a = m.M
	if 0 <= N {
		goto j
	}
	t = -1
k:
	if t == -1 {
		i = -1
		goto c
	}
	u = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = Fn3927(m, l0, R, 1)
	a = m.M
	if S == u {
		i = u
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v < 1 {
		goto e
	}
	n = l + 8
	w = v
l:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if T != 0 {
		goto m
	}
	x = 17031492
n:
	y = -1
	U = Fn3261(m, l0, x, y)
	a = m.M
	if U == y {
		f = -1
		goto a
	}
	z = -1
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = Fn3927(m, l0, V, 0)
	a = m.M
	if W == z {
		f = z
		goto a
	}
	o = -1
	X = Fn3261(m, l0, 17031507, o)
	a = m.M
	if X == o {
		f = o
		goto a
	}
	A = -1
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Z = Fn3927(m, l0, Y, 2)
	a = m.M
	if Z == A {
		f = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if B != 0 {
		goto o
	}
	g = 0
b:
	if g == -1 {
		i = -1
		goto c
	}
	H = w + -1
	if H != 0 {
		n = n + 4
		w = H
		goto l
	}
e:
	h = 41
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ae) < uint32(h) {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < af-I {
		c = I
		goto f
	}
p:
	ag = Fn3247(m, l0, 1, h)
	a = m.M
	if 0 <= ag {
		goto q
	}
	J = -1
r:
	i = J
c:
	return i
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch P + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j+b<<2))) = d
	k = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = k + 1
	t = 0
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = O
	goto d
t:
	*(*uint16)(unsafe.Add(a, uint32(j+b<<1))) = uint16(d)
	k = b
	goto g
s:
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(d)
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Q
	goto g
a:
	g = f
	goto b
m:
	x = 17031486
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(1 <= C) {
		g = 0
		goto b
	}
	D = C
	p = 8
u:
	E = -1
	aa = Fn3261(m, l0, 17031525, E)
	a = m.M
	if aa != E {
		goto v
	}
	g = -1
	goto b
w:
	g = 0
	goto b
v:
	F = -1
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p)))
	ad = Fn3927(m, l0, ac, 2)
	a = m.M
	if ad == F {
		f = F
		goto a
	}
	G = D + -1
	if G != 0 {
		D = G
		p = p + 4
		goto u
	}
	goto w
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ai + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+c<<2))) = h
	r = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = r + 1
	J = 0
	goto r
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = ah
	goto f
y:
	*(*uint16)(unsafe.Add(a, uint32(q+c<<1))) = uint16(h)
	r = c
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(q+c))) = uint8(h)
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = aj
	goto h
}
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, aw, ax, ae, ay, az, cc, j, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, i, aA, aB, aC, ct, k, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, g, aD int32
	var aE, aF, cK, cL, y, cM, aG, aH, q, aI, aJ, af, aK, cN, F, ag int32
	var cO, cP, aL, cQ, c, cR, G, aM, aN, H, cS, cT, cU, d, aO, ah int32
	var aP, cV, cW, aQ, I, aR, aS, J, cX, cY, h, K, cZ, c0, aT, c1 int32
	var aU, c2, aV, aW, l, aX, aY, aZ, a0, a1, r, ai, a2, a3, L, a4 int32
	var a5, a6, c3, c4, z, c5, a7, a8, N, A, a9, ba, aj, bb, c6, O int32
	var ak, c7, c8, bc, c9, e, da, P, bd, be, Q, db, dc, dd, f, bf int32
	var al, bg, de, df, bh, R, bi, bj, S, dg, dh, n, T, di, dj, bk int32
	var dk, bl, dl, bm, bn, o, bo, bp, bq, br, bs, s, am, bt, bu, U int32
	var bv, bw, V, bx, by, dm, W, bz, dn, t, bA, do, bB, bC, dp, bD int32
	var dq, bE, X, bF, bG, Y, an, bH, dr, Z, ds, bI, dt, bJ, bK, bL int32
	var B, du, dv, bM, dw, dx, u, ao, dy, dz, ap, bN, bO, dA, C, dB int32
	var dC, bP, dD, dE, v, aq, dF, dG, ar, bQ, p, bR, bS, dH, w, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, as, at, dR, bT, dS, bU, bV, bW int32
	var dT, dU, D, dV, bX, bY, aa, bZ, dW, ab, dX, b0, dY, b1, b2, b3 int32
	var E, dZ, d0, b4, d1, d2, x, au, d3, d4, av, b5, b6, d5, b7, d6 int32
	var b8, d7, b9, ca, d8, b int32
	var ac, ad int64
	var d9, ea float64
	_, _, _, _, _, _, _, _ = ch, cm, cr, cy, cD, cI, dL, dP
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cb + -18 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, d8, 16877369)
	a = m.M
t:
	b = -1
a:
	return b
S:
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bR = 19727356
	bS = 1
	dH = m.G0
	w = dH - 32
	m.G0 = w
	dI = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if dJ&16 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	dL = Fn4454(m, dK, 16951421, w)
	a = m.M
	as = -2
u:
	m.G0 = w + 32
	if as != 0 {
		goto X
	}
	at = 17031437
Y:
	dR = Fn9540(m, at)
	a = m.M
	bT = l0 + 20
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 0
	bV = Fn3392(m, l0, at, dR, 1, bU, bU)
	a = m.M
	if -1 < bV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS
Z:
	if bV == -1 {
		b = -1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bW != 19646544 {
		goto aa
	}
	dT = Fn3254(m, l0, p)
	a = m.M
	aa = dT
b:
	if aa == -1 {
		b = -1
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bZ < 0 {
		goto v
	}
	switch bZ + -97 {
	case 0:
		ab = 16939966
		goto c
	default:
	case 17:
		goto ab
	case 18:
		goto ac
	}
	dW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dW, 16921454)
	a = m.M
	return -1
R:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = Fn3246(m, 256)
	a = m.M
	if W != 0 {
		goto ad
	}
	an = -1
w:
	if an == -1 {
		b = -1
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bH < 0 {
		goto x
	}
	switch bH + -97 {
	case 0:
		Z = 16939966
		goto d
	default:
	case 17:
		goto ae
	case 18:
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dr, 16921454)
	a = m.M
	return -1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bb = -1
	c6 = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	if ak == c6 {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19]))) = c8 + -1
	e = ak
ah:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	da = Fn3247(m, e, 256, 127)
	a = m.M
	if -1 < da {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto e
	}
	Fn2323(m, P)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	if db != 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18]))) = e
	f = 0
f:
	if f == 0 {
		b = bb
		goto a
	}
	if aj == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bf < 1 {
		goto g
	}
	al = aj + 8
	bg = bf
ak:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	df = Fn3932(m, f, de, 0)
	a = m.M
	if df == -1 {
		goto al
	}
	bh = bg + -1
	if bh == 0 {
		goto g
	}
	al = al + 4
	bg = bh
	goto ak
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = -1
	cN = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	if ag == cN {
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19]))) = cP + -1
	c = ag
an:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	cR = Fn3247(m, c, 256, 127)
	a = m.M
	if -1 < cR {
		goto ao
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto h
	}
	Fn2323(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	if cS != 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))) = c
	d = 0
i:
	if d == 0 {
		b = aK
		goto a
	}
	if af == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if aO < 1 {
		goto j
	}
	ah = af + 8
	aP = aO
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	cW = Fn3932(m, d, cV, l2)
	a = m.M
	if cW == -1 {
		goto ar
	}
	aQ = aP + -1
	if aQ == 0 {
		goto j
	}
	ah = ah + 4
	aP = aQ
	goto aq
V:
	aw = -1
	ax = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	ay = 19727356
	az = 19697432
	cc = m.G0
	j = cc - 48
	m.G0 = j
	cd = *(*int32)(unsafe.Add(a, uint32(ae+ax)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	ch = Fn4454(m, cg, 16951421, j)
	a = m.M
	i = cf
k:
	m.G0 = j + 48
	if i == 0 {
		b = aw
		goto a
	}
	aA = -1
	aB = 19727404
	aC = 19697408
	ct = m.G0
	k = ct - 48
	m.G0 = k
	cu = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&16 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[10]))
	cy = Fn4454(m, cx, 16951421, k)
	a = m.M
	g = cw
l:
	m.G0 = k + 48
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto y
	}
	Fn2323(m, i)
	a = m.M
y:
	if g == 0 {
		b = aA
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 19646544 {
		goto au
	}
	cK = Fn3254(m, l0, g)
	a = m.M
	q = cK
m:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		b = q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		b = q
		goto a
	}
	Fn2323(m, g)
	a = m.M
	return q
as:
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = ay
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[10]))
		cm = Fn4454(m, cl, 16951421, j+16)
		a = m.M
		i = ck
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, _consts[24]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = az
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[10]))
		cr = Fn4454(m, cq, 16951421, j+32)
		a = m.M
		i = cp
		goto k
	}
	cs = Fn3460(m, ae, ay, az, aw)
	a = m.M
	i = cs
	goto k
at:
	cz = *(*int32)(unsafe.Add(a, _consts[25]))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if cA&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[10]))
		cD = Fn4454(m, cC, 16951421, k+16)
		a = m.M
		g = cB
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, _consts[26]))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+87))))
	if cF&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+32)) = aC
		cG = 0
		cH = *(*int32)(unsafe.Add(a, _consts[10]))
		cI = Fn4454(m, cH, 16951421, k+32)
		a = m.M
		g = cG
		goto l
	}
	cJ = Fn3460(m, i, aB, aC, aA)
	a = m.M
	g = cJ
	goto l
au:
	if aF == 19610276 {
		cL = Fn1829(m, l0, g, 10, 0)
		a = m.M
		q = cL
		goto m
	}
	y = Fn2333(m, g)
	a = m.M
	if y == 0 {
		q = -1
		goto m
	}
	cM = Fn3254(m, l0, y)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto z
	}
	Fn2323(m, y)
	a = m.M
z:
	q = cM
	goto m
am:
	aL = Fn2579(m, 36)
	a = m.M
	if aL != 0 {
		c = aL
		goto an
	}
	cQ = Fn4493(m)
	a = m.M
	d = cQ
	goto i
ao:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(cU)
	d = c
	goto i
ap:
	Fn2582(m, c)
	a = m.M
	d = 0
	goto i
j:
	h = Fn3264(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	if cZ != 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))) = d
aw:
	if h == 0 {
		b = aK
		goto a
	}
	if l2 != 0 {
		goto ax
	}
	aT = 16883081
	c1 = Fn9540(m, aT)
	a = m.M
	aU = l0 + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 0
	aW = Fn3392(m, l0, aT, c1, 1, aV, aV)
	a = m.M
	if -1 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c2
ay:
	if aW == -1 {
		A = -1
		goto A
	}
	l = Fn2334(m, h)
	a = m.M
	if l != 0 {
		goto az
	}
	a4 = -1
aA:
	if a4 == -1 {
		goto aB
	}
	a5 = 0
aC:
	A = a5
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		b = A
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		b = A
		goto a
	}
	Fn2323(m, h)
	a = m.M
	return A
ar:
	if d == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto n
	}
	Fn2323(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	cX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	if cX != 0 {
		goto aD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18]))) = d
aE:
	goto t
B:
	goto aE
aD:
	Fn2582(m, d)
	a = m.M
	goto B
av:
	Fn2582(m, d)
	a = m.M
	goto aw
ax:
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 19646544 {
		goto aF
	}
	c3 = Fn3254(m, l0, h)
	a = m.M
	N = c3
o:
	A = N
	goto A
az:
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 19603868 {
		goto aG
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(h+8)))
	if base.F64_eq(base.F64_abs(d9), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	r = l
D:
	ai = Fn3255(m, l0, r)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		L = ai
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		L = ai
		goto p
	}
	Fn2323(m, r)
	a = m.M
	L = ai
p:
	a4 = L
	goto aA
C:
	aY = -1
	aZ = Fn3459(m, l, 19713824, 19697804, aY)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto E
	}
	Fn2323(m, l)
	a = m.M
E:
	if aZ == 0 {
		L = aY
		goto p
	}
	r = aZ
	goto D
aG:
	if aX == 19579228 {
		goto C
	}
	r = l
	goto D
aB:
	a5 = -1
	goto aC
aF:
	if a6 == 19610276 {
		c4 = Fn1829(m, l0, h, 10, 0)
		a = m.M
		N = c4
		goto o
	}
	z = Fn2333(m, h)
	a = m.M
	if z == 0 {
		N = -1
		goto o
	}
	c5 = Fn3254(m, l0, z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto F
	}
	Fn2323(m, z)
	a = m.M
F:
	N = c5
	goto o
ag:
	bc = Fn2579(m, 36)
	a = m.M
	if bc != 0 {
		e = bc
		goto ah
	}
	c9 = Fn4493(m)
	a = m.M
	f = c9
	goto f
ai:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(dd)
	f = e
	goto f
aj:
	Fn2582(m, e)
	a = m.M
	f = 0
	goto f
g:
	n = Fn3264(m, f)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	di = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	if di != 0 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = f
aI:
	if n == 0 {
		b = bb
		goto a
	}
	bk = 16801320
	dk = Fn9540(m, bk)
	a = m.M
	bl = l0 + 20
	dl = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	bn = Fn3392(m, l0, bk, dk, 1, bm, bm)
	a = m.M
	if -1 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dl
aJ:
	if bn == -1 {
		V = -1
		goto aK
	}
	o = Fn2334(m, n)
	a = m.M
	if o != 0 {
		goto aL
	}
	bv = -1
aM:
	if bv == -1 {
		goto aN
	}
	bw = 0
aO:
	V = bw
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		b = V
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		b = V
		goto a
	}
	Fn2323(m, n)
	a = m.M
	return V
al:
	if f == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto q
	}
	Fn2323(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	if dg != 0 {
		goto aP
	}
	dh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))) = f
aQ:
	goto t
G:
	goto aQ
aP:
	Fn2582(m, f)
	a = m.M
	goto G
aH:
	Fn2582(m, f)
	a = m.M
	goto aI
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bo != 19603868 {
		goto aR
	}
	ea = *(*float64)(unsafe.Add(a, uint32(n+8)))
	if base.F64_eq(base.F64_abs(ea), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
	s = o
I:
	am = Fn3255(m, l0, s)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		U = am
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		U = am
		goto r
	}
	Fn2323(m, s)
	a = m.M
	U = am
r:
	bv = U
	goto aM
H:
	bp = -1
	bq = Fn3459(m, o, 19713824, 19697804, bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto J
	}
	Fn2323(m, o)
	a = m.M
J:
	if bq == 0 {
		U = bp
		goto r
	}
	s = bq
	goto I
aR:
	if bo == 19579228 {
		goto H
	}
	s = o
	goto I
aN:
	bw = -1
	goto aO
ad:
	bz = -1
	dn = Fn3927(m, W, dm, 2)
	a = m.M
	if dn == bz {
		Fn3248(m, W)
		a = m.M
		an = -1
		goto w
	}
	t = Fn3265(m, W)
	a = m.M
	if t == 0 {
		Y = bz
		goto s
	}
	bA = 1
	do = Fn3430(m, t, 19727356, 0, bA, bA)
	a = m.M
	if do != 0 {
		goto aS
	}
	bB = 17031437
aT:
	bC = -1
	dp = Fn3261(m, l0, bB, bC)
	a = m.M
	if dp == bC {
		X = -1
		goto aU
	}
	bD = -1
	dq = Fn3255(m, l0, t)
	a = m.M
	if dq == bD {
		goto aV
	}
	bE = 0
aW:
	X = bE
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		Y = X
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		Y = X
		goto s
	}
	Fn2323(m, t)
	a = m.M
	Y = X
s:
	an = Y
	goto w
aS:
	bB = 16777682
	goto aT
aV:
	bE = bD
	goto aW
x:
	bL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bL == 0 {
		goto aX
	}
	B = 58
	du = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(du) < uint32(B) {
		goto aY
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dv-bM {
		u = bM
		goto K
	}
aY:
	dw = Fn3247(m, l0, 1, B)
	a = m.M
	if 0 <= dw {
		goto aZ
	}
	bN = -1
a0:
	if bN == -1 {
		b = -1
		goto a
	}
	bO = -1
	dA = Fn3932(m, l0, bL, 1)
	a = m.M
	if dA == bO {
		b = bO
		goto a
	}
aX:
	C = 125
	dB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dB) < uint32(C) {
		goto a1
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < dC-bP {
		v = bP
		goto L
	}
a1:
	dD = Fn3247(m, l0, 1, C)
	a = m.M
	if 0 <= dD {
		goto a2
	}
	bQ = -1
a3:
	return bQ
d:
	ds = Fn9540(m, Z)
	a = m.M
	bI = l0 + 20
	dt = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = 0
	bK = Fn3392(m, l0, Z, ds, 1, bJ, bJ)
	a = m.M
	if -1 < bK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dt
a4:
	if bK == -1 {
		b = -1
		goto a
	}
	goto x
ae:
	Z = 16848529
	goto d
af:
	Z = 16835005
	goto d
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dy + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ao+u<<2))) = B
	ap = u
M:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ap + 1
	bN = 0
	goto a0
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = dx
	goto K
a6:
	*(*uint16)(unsafe.Add(a, uint32(ao+u<<1))) = uint16(B)
	ap = u
	goto M
a5:
	*(*uint8)(unsafe.Add(a, uint32(ao+u))) = uint8(B)
	dz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ap = dz
	goto M
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dF + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aq+v<<2))) = C
	ar = v
N:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ar + 1
	bQ = 0
	goto a3
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = dE
	goto L
a8:
	*(*uint16)(unsafe.Add(a, uint32(aq+v<<1))) = uint16(C)
	ar = v
	goto N
a7:
	*(*uint8)(unsafe.Add(a, uint32(aq+v))) = uint8(C)
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = dG
	goto N
W:
	dM = *(*int32)(unsafe.Add(a, _consts[23]))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+87))))
	if dN&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(w)+16)) = bR
		dO = *(*int32)(unsafe.Add(a, _consts[10]))
		dP = Fn4454(m, dO, 16951421, w+16)
		a = m.M
		as = -2
		goto u
	}
	dQ = Fn3431(m, p, bR, 0, bS, bS)
	a = m.M
	as = dQ
	goto u
X:
	at = 16777682
	goto Y
aa:
	if bW == 19610276 {
		dU = Fn1829(m, l0, p, 10, 0)
		a = m.M
		aa = dU
		goto b
	}
	D = Fn2333(m, p)
	a = m.M
	if D == 0 {
		aa = -1
		goto b
	}
	dV = Fn3254(m, l0, D)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto O
	}
	Fn2323(m, D)
	a = m.M
O:
	aa = dV
	goto b
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b3 == 0 {
		goto a9
	}
	E = 58
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dZ) < uint32(E) {
		goto ba
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < d0-b4 {
		x = b4
		goto P
	}
ba:
	d1 = Fn3247(m, l0, 1, E)
	a = m.M
	if 0 <= d1 {
		goto bb
	}
	b5 = -1
bc:
	if b5 == -1 {
		b = -1
		goto a
	}
	b6 = -1
	d5 = Fn3932(m, l0, b3, 1)
	a = m.M
	if d5 == b6 {
		b = b6
		goto a
	}
a9:
	b7 = 16777678
	d6 = Fn9540(m, b7)
	a = m.M
	b8 = l0 + 20
	d7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = 0
	ca = Fn3392(m, l0, b7, d6, 1, b9, b9)
	a = m.M
	if -1 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = d7
bd:
	return ca
c:
	dX = Fn9540(m, ab)
	a = m.M
	b0 = l0 + 20
	dY = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = 0
	b2 = Fn3392(m, l0, ab, dX, 1, b1, b1)
	a = m.M
	if -1 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dY
be:
	if b2 == -1 {
		b = -1
		goto a
	}
	goto v
ab:
	ab = 16848529
	goto c
ac:
	ab = 16835005
	goto c
P:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch d3 + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(au+x<<2))) = E
	av = x
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = av + 1
	b5 = 0
	goto bc
bb:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = d2
	goto P
bg:
	*(*uint16)(unsafe.Add(a, uint32(au+x<<1))) = uint16(E)
	av = x
	goto Q
bf:
	*(*uint8)(unsafe.Add(a, uint32(au+x))) = uint8(E)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	av = d4
	goto Q
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, g, r, N, O, u, P, b, Q, h, v, w, i, R, S, T int32
	var c, x, U, j, y, z, k, V, W, d, l, X, Y, A, B, Z int32
	var e, aa, ab, ac, ad, ae, af, ag, ah, ai, s, t, aj, C, ak, D int32
	var E, F, al, am, f, an, G, H, n, I, o, J, K, p int32
	var q int64
	_, _ = ad, ah
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if r == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = O + -1
	b = r
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	Q = Fn3247(m, b, 256, 127)
	a = m.M
	if -1 < Q {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	if R != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = b
	c = 0
b:
	if c == 0 {
		return -1
	}
	x = -1
	U = Fn3927(m, c, l1, 2)
	a = m.M
	if U != x {
		goto m
	}
	if c == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if V != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))) = c
o:
	return -1
i:
	u = Fn2579(m, 36)
	a = m.M
	if u != 0 {
		b = u
		goto j
	}
	P = Fn4493(m)
	a = m.M
	c = P
	goto b
k:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(T)
	c = b
	goto b
l:
	Fn2582(m, b)
	a = m.M
	c = 0
	goto b
m:
	d = Fn3264(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	if X != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = c
q:
	if d == 0 {
		p = x
		goto d
	}
	A = 19727356
	B = 1
	Z = m.G0
	e = Z - 32
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = Fn4454(m, ac, 16951421, e)
	a = m.M
	s = -2
g:
	m.G0 = e + 32
	if s != 0 {
		goto s
	}
	t = 17031437
t:
	aj = Fn9540(m, t)
	a = m.M
	C = l0 + 20
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	E = Fn3392(m, l0, t, aj, 1, D, D)
	a = m.M
	if -1 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
u:
	if E == -1 {
		o = -1
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F != 19646544 {
		goto w
	}
	al = Fn3254(m, l0, d)
	a = m.M
	n = al
e:
	if n == -1 {
		goto x
	}
	I = 0
y:
	o = I
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		p = o
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		p = o
		goto d
	}
	Fn2323(m, d)
	a = m.M
	p = o
d:
	return p
f:
	goto o
n:
	Fn2582(m, c)
	a = m.M
	goto f
p:
	Fn2582(m, c)
	a = m.M
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
		ag = *(*int32)(unsafe.Add(a, _consts[10]))
		ah = Fn4454(m, ag, 16951421, e+16)
		a = m.M
		s = -2
		goto g
	}
	ai = Fn3431(m, d, A, 0, B, B)
	a = m.M
	s = ai
	goto g
s:
	t = 16777682
	goto t
w:
	if F == 19610276 {
		am = Fn1829(m, l0, d, 10, 0)
		a = m.M
		n = am
		goto e
	}
	f = Fn2333(m, d)
	a = m.M
	if f == 0 {
		n = -1
		goto e
	}
	an = Fn3254(m, l0, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	n = an
	goto e
x:
	I = -1
	goto y
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, g, l, n, b, d, o, p, e, h, i, q, f int32
	if l1 == 0 {
		goto d
	}
	c = 58
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(j) < uint32(c) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < k-g {
		b = g
		goto a
	}
e:
	l = Fn3247(m, l0, 1, c)
	a = m.M
	if 0 <= l {
		goto f
	}
	h = -1
g:
	if h == -1 {
		f = -1
		goto b
	}
	i = -1
	q = Fn3932(m, l0, l1, 1)
	a = m.M
	if q == i {
		f = i
		goto b
	}
d:
	f = 0
b:
	return f
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch o + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	h = 0
	goto g
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = n
	goto a
i:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = p
	goto c
}
func Fn3936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, e, z, f, g, h, A, B, i, C, j, D, k, l int32
	var n, E, F, o, p, q, d, r, G, s, H, t, u, v, I, J int32
	var K, w, b int32
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != 0 {
		goto c
	}
	c = 17031492
d:
	y = Fn9540(m, c)
	a = m.M
	e = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	g = Fn3392(m, l0, c, y, 1, f, f)
	a = m.M
	if -1 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
e:
	if g == -1 {
		b = -1
		goto a
	}
	h = -1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn3927(m, l0, A, 0)
	a = m.M
	if B == h {
		b = h
		goto a
	}
	i = 17031507
	C = Fn9540(m, i)
	a = m.M
	j = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 0
	l = Fn3392(m, l0, i, C, 1, k, k)
	a = m.M
	if -1 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
f:
	if l == -1 {
		b = -1
		goto a
	}
	n = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = Fn3927(m, l0, E, 2)
	a = m.M
	if F == n {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		goto g
	}
	return 0
a:
	return b
c:
	c = 17031486
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(1 <= p) {
		return 0
	}
	q = p
	d = 8
h:
	r = 17031525
	G = Fn9540(m, r)
	a = m.M
	s = l0 + 20
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 0
	u = Fn3392(m, l0, r, G, 1, t, t)
	a = m.M
	if -1 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H
i:
	if u != -1 {
		goto j
	}
	return -1
b:
	return 0
j:
	v = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	J = *(*int32)(unsafe.Add(a, uint32(I+d)))
	K = Fn3927(m, l0, J, 2)
	a = m.M
	if K == v {
		b = v
		goto a
	}
	w = q + -1
	if w != 0 {
		q = w
		d = d + 4
		goto h
	}
	goto b
	goto b
}
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kk, b, kl, e, eo, ep, ac, g, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, bu, ad, km, kn, ko, kp, i, kq, eD, kr, ks int32
	var kt, ku, kv, kw, eE, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, eF, kV, h int32
	var kW, eG, j, kX, kY, eH, kZ, k0, eI, k1, k2, eJ, k3, k4, eK, k5 int32
	var k6, ae, k7, k8, bv, k9, la, eL, lb, lc, eM, ld, le, eN, lf, lg int32
	var eO, lh, li, eP, lj, lk, eQ, ll, lm, eR, ln, lo, eS, lp, lq, eT int32
	var bw, lr, bx, ls, lt, lu, eU, by, A, eV, eW, lv, eX, lw, lx, bz int32
	var ly, lz, lA, I, af, eY, lB, lC, eZ, J, lD, lE, lF, e0, lG, lH int32
	var e1, lI, e2, lJ, lK, e3, lL, e4, e5, e6, lM, bA, lN, e7, lO, e8 int32
	var e9, fa, lP, fb, fc, fd, K, bB, L, fe, ff, lQ, bC, lR, bD, fg int32
	var ag, r, lS, fh, fi, bE, bF, fj, fk, fl, bG, fm, fn, fo, ah, lT int32
	var fp, lU, fq, lV, fr, ai, bH, aj, lW, ak, bI, bJ, fs, ft, al, fu int32
	var N, bK, fv, bL, fw, fx, fy, fz, bM, fA, bN, fB, fC, bO, fD, fE int32
	var fF, am, lX, fG, bP, fH, fI, bQ, lY, bR, fJ, lZ, an, bS, bT, l2 int32
	var fK, l3, l4, l5, fL, l6, l7, bU, l8, l9, ma, bV, fM, bW, mb, fN int32
	var bX, mc, fO, md, me, fP, mf, bY, fQ, ao, f, mg, mh, fR, ap, fS int32
	var mi, fT, fU, mj, aq, fV, ar, fW, k, as, O, fX, bZ, b0, mk, fY int32
	var ml, mm, mn, fZ, mo, mp, b1, mq, mr, ms, b2, f0, b3, mt, b4, b5 int32
	var f1, f2, mu, b6, mv, b7, f3, at, s, mw, f4, f5, b8, b9, f6, f7 int32
	var f8, ca, f9, ga, gb, au, mx, gc, my, gd, mz, ge, av, cb, aw, mA int32
	var ax, cc, cd, gf, gg, ay, gh, P, ce, gi, cf, gj, gk, gl, gm, cg int32
	var gn, ch, gp, gq, ci, gr, gs, gt, az, mB, gu, cj, gv, gw, ck, mC int32
	var cl, gx, mD, x, mE, cm, mF, gy, gz, cn, gA, gB, gC, gD, gE, aA int32
	var co, cp, mG, gF, mH, mI, mJ, gG, mK, mL, cq, mM, mN, mO, cr, gH int32
	var cs, mP, gI, ct, mQ, mR, aB, mS, gJ, mT, cu, gK, mU, aC, gL, cv int32
	var gM, gN, gO, gP, cw, gQ, mV, gR, gS, gT, gU, gV, gW, gX, t, aD int32
	var B, gY, aE, aF, aG, mW, mX, gZ, mY, mZ, m0, m1, g0, m2, m3, cx int32
	var m4, m5, m6, cy, g1, m7, g2, aH, aI, cz, Q, g3, g4, aJ, aK, aL int32
	var m8, m9, g5, na, nb, nc, nd, g6, ne, nf, cA, ng, nh, ni, cB, g7 int32
	var nj, g8, aM, aN, g9, ha, hb, hc, hd, he, hf, cC, aO, hg, hh, nk int32
	var nl, nm, nn, hi, no, np, cD, nq, nr, ns, cE, hj, cF, nt, hk, cG int32
	var hl, nu, R, C, aP, cH, hm, cI, hn, ho, hp, hq, D, hr, aQ, aR int32
	var nv, nw, hs, nx, ny, cJ, ht, hu, hv, hw, hx, cK, hy, cL, hz, nz int32
	var hA, hB, cM, cN, cO, nA, hC, nB, nC, nD, hD, nE, nF, cP, nG, nH int32
	var nI, cQ, hE, cR, nJ, cS, hF, cT, nK, hG, hH, aS, nL, hI, cU, nM int32
	var aT, nN, cV, hJ, nO, hK, cW, hL, hM, hN, hO, cX, hP, hQ, aU, S int32
	var nP, cY, hR, nQ, hS, cZ, c0, nR, hT, nS, nT, nU, hU, nV, nW, c1 int32
	var nX, nY, nZ, c2, hV, c3, n0, c4, aV, c5, hW, c6, hX, hY, hZ, h0 int32
	var h1, E, aW, aX, n1, n2, h2, n3, n4, c7, h3, h4, h5, h6, h7, c8 int32
	var h8, c9, h9, n5, ia, ib, da, ic, n6, id, n7, n8, db, n9, oa, ob int32
	var dc, ie, oc, od, ig, oe, ih, aY, aZ, of, ii, og, oh, oi, oj, ok int32
	var ol, om, dd, de, on, oo, op, oq, ij, or, os, ik, ot, il, a0, F int32
	var ou, a1, ov, a2, ow, ox, oy, oz, oA, oB, df, im, dg, in, oC, oD int32
	var oE, io, oF, c, oG, a3, oH, oI, a4, oJ, oK, a5, oL, oM, a6, oN int32
	var oO, a7, oP, oQ, a8, oR, oS, a9, oT, oU, ba, oV, oW, bb, oX, oY int32
	var bc, oZ, o0, bd, o1, o2, be, o3, o4, bf, o5, o6, bg, o7, o8, bh int32
	var o9, pa, bi, dh, pb, pc, ip, d, pd, iq, pe, ir, pf, is, pg, it int32
	var ph, iu, pi, iv, pj, iw, pk, ix, pl, iy, pm, iz, pn, iA, po, iB int32
	var pp, iC, pq, iD, pr, iE, ps, T, U, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, pH, pI, iF, y, iG, l, u, bj, bk, dw, pJ int32
	var pK, iH, pL, pM, pN, pO, iI, pP, pQ, dx, pR, pS, pT, dy, iJ, pU int32
	var bl, bm, bn, pV, pW, iK, dz, dA, bo, iL, iM, iN, pX, pY, pZ, p0 int32
	var p1, iO, dB, iP, p2, iQ, p3, iR, dC, p4, iS, p5, iT, iU, dD, p6 int32
	var p7, iV, dE, iW, iX, p8, p9, qa, bp, iY, iZ, qb, i0, qc, i1, dF int32
	var qd, i2, qe, i3, dG, i4, qf, qg, qh, dH, dI, qi, i5, qj, qk, ql int32
	var i6, qm, qn, dJ, qo, qp, qq, dK, i7, dL, qr, i8, qs, i9, dM, dN int32
	var ja, jb, bq, qt, jc, p, qu, qv, V, jd, je, qw, jf, jg, dO, qx int32
	var jh, qy, ji, qz, qA, jj, qB, jk, qC, qD, qE, dP, dQ, qF, jl, qG int32
	var qH, qI, jm, qJ, qK, dR, qL, qM, qN, dS, jn, dT, qO, jo, qP, jp int32
	var jq, z, dU, n, W, X, jr, Y, qQ, qR, qS, qT, js, qU, qV, dV int32
	var qW, qX, qY, dW, jt, dX, qZ, ju, jv, jw, q0, q1, q2, q3, jx, q4 int32
	var q5, dY, q6, q7, q8, dZ, jy, br, jz, jA, q9, jB, ra, jC, d0, jD int32
	var rb, jE, rc, jF, jG, rd, jH, re, rf, d1, d2, rg, jI, rh, ri, rj int32
	var jJ, rk, rl, d3, rm, rn, ro, d4, jK, G, rp, d5, rq, jL, jM, jN int32
	var Z, rr, jO, q, rs, rt, ru, jP, jQ, rv, rw, jR, jS, rx, jT, ry int32
	var rz, rA, d6, d7, rB, jU, rC, rD, rE, jV, rF, rG, d8, rH, rI, rJ int32
	var d9, jW, ea, rK, jX, rL, jY, jZ, v, eb, o, bs, aa, j0, ab, rM int32
	var rN, rO, rP, j1, rQ, rR, ec, rS, rT, rU, ed, j2, ee, rV, j3, j4 int32
	var j5, rW, rX, rY, rZ, j6, r0, r1, ef, r2, r3, r4, eg, j7, j8, j9 int32
	var ka, r5, r6, r7, r8, eh, ei, kb, r9, kc, sa, kd, bt, ke, sb, kf int32
	var sc, sd, ej, ek, se, kg, sf, sg, sh, kh, si, sj, el, sk, sl, sm int32
	var em, ki, H, sn, en, so, kj, sp, sq, sr, ss, st, w int32
	var su, sv int64
	_, _, _, _, _, _, _ = lu, lB, me, mh, ob, sr, st
	kk = m.G0
	b = kk - 48
	m.G0 = b
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if kl&2 != 0 {
		w = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eo = l0 + 112
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep != 0 {
		g = ep
		goto ag
	}
	ac = Fn2579(m, 84)
	a = m.M
	if ac == 0 {
		goto ah
	}
	base.MemoryFill(m, ac, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ac
	g = ac
ag:
	eq = g + 2
	er = g + 3
	es = g + 5
	et = g + 6
	eu = g + 7
	ev = g + 8
	ew = g + 9
	ex = g + 10
	ey = g + 11
	ez = g + 12
	eA = g + 13
	eB = g + 14
	eC = g + 15
	bu = 0
	ad = 114704
ai:
	km = *(*int32)(unsafe.Add(a, uint32(eo)))
	kn = *(*int32)(unsafe.Add(a, uint32(km+ad)+uint32(_consts[27])))
	ko = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	if kn == ko {
		goto aj
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = base.I32_rotl(int32(-2), bu)
	kq = kp & i
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(kq)
	eD = g + 1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	ks = kr & i
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(ks)
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	ku = kt & i
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(ku)
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	kw = kv & i
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(kw)
	eE = g + 4
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	ky = kx & i
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(ky)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	kA = kz & i
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(kA)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	kC = kB & i
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(kC)
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	kE = kD & i
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(kE)
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	kG = kF & i
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(kG)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	kI = kH & i
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kI)
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	kK = kJ & i
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(kK)
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	kM = kL & i
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(kM)
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kO = kN & i
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(kO)
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	kQ = kP & i
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(kQ)
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	kS = kR & i
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	kU = kT & i
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(kU)
aj:
	eF = ad + 4
	if eF != 114736 {
		bu = bu + 1
		ad = eF
		goto ai
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[28]))))
	h = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	eG = kV | kW
	j = -1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[29]))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	eH = kX | kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[30]))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	eI = kZ | k0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[31]))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	eJ = k1 | k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[32]))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	eK = k3 | k4
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[33]))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	ae = k5 | k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[34]))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	bv = k7 | k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[35]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	eL = k9 | la
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[36]))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	eM = lb | lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[37]))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	eN = ld | le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[38]))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	eO = lf | lg
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[39]))))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	eP = lh | li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[40]))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	eQ = lj | lk
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[41]))))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	eR = ll | lm
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[42]))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	eS = ln | lo
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[43]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	eT = lp | lq
	bw = base.B2i32((eG&(eG+j)|eH&(eH+j)|eI&(eI+j)|eJ&(eJ+j)|eK&(eK+j)|ae&(ae+j)|bv&(bv+j)|eL&(eL+j)|eM&(eM+j)|eN&(eN+j)|eO&(eO+j)|eP&(eP+j)|eQ&(eQ+j)|eR&(eR+j)|eS&(eS+j)|eT&(eT+j))&255 != 0)
	lr = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if lr != 0 {
		goto i
	}
	if bw == 0 {
		goto i
	}
	bx = Fn2579(m, e)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	*(*int32)(unsafe.Add(a, uint32(ls+32))) = bx
	if bx != 0 {
		goto ak
	}
	lt = *(*int32)(unsafe.Add(a, _consts[0]))
	lu = Fn1228(m, lt)
	a = m.M
	w = -1
b:
	m.G0 = b + 48
	return w
c:
	if bv&255 == 0 {
		goto f
	}
	ie = l0 + 112
	oc = *(*int32)(unsafe.Add(a, uint32(ie)))
	od = *(*int32)(unsafe.Add(a, uint32(oc+76)))
	if od != 0 {
		goto l
	}
	ig = Fn2579(m, e<<1)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(oe+76))) = ig
	if ig == 0 {
		goto al
	}
	if e < 1 {
		goto l
	}
	if e == 1 {
		de = 0
		goto am
	}
	ih = l0 + 112
	aY = 0
	aZ = l0 + 130
an:
	of = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = 76
	og = *(*int32)(unsafe.Add(a, uint32(of+ii)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+-2))))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(oh)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(og+aY))) = uint8(oi)
	oj = *(*int32)(unsafe.Add(a, uint32(ih)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj+ii)))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+aY+1))) = uint8(om)
	dd = aY + 2
	if e&2147483646 != dd {
		aY = dd
		aZ = aZ + 4
		goto an
	}
	if e&1 == 0 {
		goto l
	}
	de = dd
am:
	on = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oo = *(*int32)(unsafe.Add(a, uint32(on+76)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0+128+de<<1))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(oo+de))) = uint8(oq)
l:
	if bw == 0 {
		goto f
	}
	ij = l0 + 112
	or = *(*int32)(unsafe.Add(a, uint32(ij)))
	os = *(*int32)(unsafe.Add(a, uint32(or+80)))
	if os != 0 {
		goto f
	}
	ik = Fn2579(m, e)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ot+80))) = ik
	if ik == 0 {
		goto ao
	}
	if e < 1 {
		goto f
	}
	il = e & 3
	if uint32(e) < 4 {
		im = 0
		goto ap
	}
	a0 = l0 + 112
	F = 0
aq:
	ou = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 80
	ov = *(*int32)(unsafe.Add(a, uint32(ou+a1)))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ov+F))) = uint8(a2)
	ow = *(*int32)(unsafe.Add(a, uint32(a0)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow+a1)))
	*(*uint8)(unsafe.Add(a, uint32(ox+F+1))) = uint8(a2)
	oy = *(*int32)(unsafe.Add(a, uint32(a0)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+a1)))
	*(*uint8)(unsafe.Add(a, uint32(oz+F+2))) = uint8(a2)
	oA = *(*int32)(unsafe.Add(a, uint32(a0)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+a1)))
	*(*uint8)(unsafe.Add(a, uint32(oB+F+3))) = uint8(a2)
	df = F + 4
	if e&2147483644 != df {
		F = df
		goto aq
	}
	if il == 0 {
		goto f
	}
	im = df
ap:
	dg = im
	in = il
ar:
	oC = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC+80)))
	oE = 0
	*(*uint8)(unsafe.Add(a, uint32(oD+dg))) = uint8(oE)
	io = in + -1
	if io != 0 {
		dg = dg + 1
		in = io
		goto ar
	}
f:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[43]))))
	c = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	a3 = oF | oG
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[42]))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	a4 = oH | oI
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[41]))))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	a5 = oJ | oK
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[40]))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	a6 = oL | oM
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[39]))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	a7 = oN | oO
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[38]))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	a8 = oP | oQ
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[37]))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	a9 = oR | oS
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[36]))))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ba = oT | oU
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[35]))))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bb = oV | oW
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[34]))))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bc = oX | oY
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[33]))))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bd = oZ | o0
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[32]))))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	be = o1 | o2
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[31]))))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bf = o3 | o4
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[30]))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bg = o5 | o6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[29]))))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bh = o7 | o8
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[28]))))
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bi = o9 | pa
	dh = c + 16
	pb = *(*int32)(unsafe.Add(a, uint32(l1+3680)))
	pc = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(pb) <= uint32(pc) {
		goto as
	}
	su = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(b))) = sv
	T = bd
	U = bc
	di = bg
	dj = bh
	dk = bi
	dl = bf
	dm = be
	dn = bb
	do = ba
	dp = a9
	dq = a8
	dr = a7
	ds = a6
	dt = a5
	du = a4
	dv = a3
at:
	*(*uint8)(unsafe.Add(a, uint32(c+31))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(c+28))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(c+27))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(c+23))) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(c+19))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dk)
	if dk&255 != 0 {
		goto a
	}
	if dj&255 != 0 {
		goto a
	}
	if di&255 != 0 {
		goto a
	}
	if dl&255 != 0 {
		goto a
	}
	if dm&255 != 0 {
		goto a
	}
	if T&255 != 0 {
		goto a
	}
	if U&255 != 0 {
		goto a
	}
	if dn&255 != 0 {
		goto a
	}
	if do&255 != 0 {
		goto a
	}
	if dp&255 != 0 {
		goto a
	}
	if dq&255 != 0 {
		goto a
	}
	if dr&255 != 0 {
		goto a
	}
	if ds&255 != 0 {
		goto a
	}
	if dt&255 != 0 {
		goto a
	}
	if du&255 != 0 {
		goto a
	}
	if dv&255 != 0 {
		goto a
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if pt != 0 {
		goto a
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pu&255 != 0 {
		goto a
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if pv&255 != 0 {
		goto a
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if pw&255 != 0 {
		goto a
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if px&255 != 0 {
		goto a
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if py&255 != 0 {
		goto a
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if pz&255 != 0 {
		goto a
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if pA&255 != 0 {
		goto a
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if pB&255 != 0 {
		goto a
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if pC&255 != 0 {
		goto a
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if pD&255 != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if pE&255 != 0 {
		goto a
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if pF&255 != 0 {
		goto a
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if pG&255 != 0 {
		goto a
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if pH&255 != 0 {
		goto a
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if pI&255 == 0 {
		goto m
	}
a:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= iF {
		goto au
	}
	y = l0 + 112
	iG = l0 + 100
	l = iF
av:
	u = l0 + 128 + l<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bk = int32(uint32(bj) >> 8)
	dw = bj & 255
	if 232 < uint32(dw) {
		goto aw
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[44]))))
	bl = pJ
	bm = bk
n:
	bn = bl & 255
	if bn == 253 {
		goto g
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[45]))))
	if pV == 0 {
		goto g
	}
	if bn != 128 {
		goto ax
	}
	iK = base.B2i32(bm&255 != 0)
ay:
	dz = base.I32_extend8_s(iK)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+dz))))
	if dA == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	iL = bo + 32
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if iM == 0 {
		goto az
	}
	iN = iM + l
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	pY = pX & (dA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(iL)))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ+l))))
	if p0 != 0 {
		goto h
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	dB = p1
aA:
	if dB&255 != 253 {
		iR = u
		dC = dB
		goto aB
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bo+68)))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	iQ = iP + l*p2 + 1
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = iQ
	dC = p3
aB:
	if dC&255 != 237 {
		iT = iR
		iU = dC
		goto aC
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bo+76)))
	iS = p4 + l
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	iT = iS
	iU = p5
aC:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(iU&255)+uint32(_consts[46]))))
	if dD == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(dD)
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[47]))))
	if p6 == 0 {
		goto h
	}
	p7 = 9
	*(*uint16)(unsafe.Add(a, uint32(u+2))) = uint16(p7)
h:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b+24+dz))))
	if iV == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if dE != 0 {
		goto aD
	}
	bp = 0
u:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if iY != 253 {
		i1 = u
		dF = iY
		goto aE
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bp+68)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	i0 = iZ + l*qb + 1
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	i1 = i0
	dF = qc
aE:
	if dF&255 != 237 {
		i3 = i1
		dG = dF
		goto aF
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bp+76)))
	i2 = qd + l
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	i3 = i2
	dG = qe
aF:
	if uint32((dG+23)&255) < 21 {
		goto g
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(dG&255)+uint32(_consts[44]))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(qf)
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[47]))))
	if qg == 0 {
		goto g
	}
	qh = 9
	*(*uint16)(unsafe.Add(a, uint32(u+2))) = uint16(qh)
g:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	dI = dH & 255
	if uint32(dI) < 233 {
		dL = dI
		goto v
	}
	switch dH&255 + -253 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		dJ = dI
	}
aI:
	if dJ != 237 {
		dK = dJ
		goto aJ
	}
	qo = *(*int32)(unsafe.Add(a, uint32(y)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo+76)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp+l))))
	dK = qq
aJ:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[46]))))
	if i7 != 0 {
		i8 = i7
		goto aK
	}
	dL = dK
v:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[44]))))
	i8 = qr
aK:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(i8&255)+uint32(_consts[47]))))
	i9 = l + qs + 1
	if i9 < e {
		l = i9
		goto av
	}
au:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if dN == 0 {
		goto w
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= ja {
		goto w
	}
	jb = l0 + 128
	bq = l0 + 112
	qt = *(*int32)(unsafe.Add(a, uint32(bq)))
	jc = *(*int32)(unsafe.Add(a, uint32(qt+68)))
	p = ja
aL:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jc+1+p*qu))))
	if qv == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(bq)))
	jd = *(*int32)(unsafe.Add(a, uint32(V+72)))
	if jd == 0 {
		goto aM
	}
	je = jd + p
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	jf = qw & (dN ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(je))) = uint8(jf)
	if jf&255 == 0 {
		goto x
	}
j:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(jb+p<<1))))
	dQ = dP & 255
	if uint32(dQ) < 233 {
		dT = dQ
		goto y
	}
	switch dP&255 + -253 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		dR = dQ
	}
aP:
	if dR != 237 {
		dS = dR
		goto aQ
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bq)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL+76)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM+p))))
	dS = qN
aQ:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[46]))))
	if jn != 0 {
		jo = jn
		goto aR
	}
	dT = dS
y:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[44]))))
	jo = qO
aR:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(jo&255)+uint32(_consts[47]))))
	jp = p + qP + 1
	if jp < e {
		p = jp
		goto aL
	}
w:
	if dM&255 == 0 {
		goto z
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jq {
		goto z
	}
	z = l0 + 112
	dU = l0 + 100
	n = jq
aS:
	W = l0 + 128 + n<<1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	jr = int32(uint32(X) >> 8)
	Y = X & 255
	if uint32(Y) < 233 {
		dX = Y
		goto A
	}
	switch X&255 + -253 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		dV = Y
	}
aV:
	if dV != 237 {
		dW = dV
		goto aW
	}
	qW = *(*int32)(unsafe.Add(a, uint32(z)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW+76)))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX+n))))
	dW = qY
aW:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[46]))))
	if jt != 0 {
		ju = jt
		goto aX
	}
	dX = dW
A:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[44]))))
	ju = qZ
aX:
	jv = ju & 255
	if jv == 128 {
		goto aY
	}
	if jv != 9 {
		goto aZ
	}
aY:
	jw = X & 255
	if uint32(jw) < 233 {
		G = Y
		goto d
	}
	switch jw + -253 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		dY = Y
	}
a2:
	if dY != 237 {
		dZ = dY
		goto a3
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(z)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6+76)))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q7+n))))
	dZ = q8
a3:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[46]))))
	if jy == 0 {
		G = dZ
		goto d
	}
	d5 = jy
B:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(d5&255)+uint32(_consts[47]))))
	jL = n + rq + 1
	if jL < e {
		n = jL
		goto aS
	}
z:
	if T&255 == 0 {
		goto C
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jM {
		goto C
	}
	jN = l0 + 128
	Z = l0 + 112
	rr = *(*int32)(unsafe.Add(a, uint32(Z)))
	jO = *(*int32)(unsafe.Add(a, uint32(rr+68)))
	q = jM
a4:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(jO+1+q*rs))))
	if rt == 0 {
		goto D
	}
	ru = *(*int32)(unsafe.Add(a, uint32(Z)))
	jP = *(*int32)(unsafe.Add(a, uint32(ru+72)))
	if jP == 0 {
		goto a5
	}
	jQ = jP + q
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	rw = rv | T
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(rw)
a5:
	jR = jN + q<<1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if jS == 253 {
		goto D
	}
	rx = *(*int32)(unsafe.Add(a, uint32(Z)))
	jT = *(*int32)(unsafe.Add(a, uint32(rx+68)))
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(jT+q*ry+1))) = uint8(rz)
	rA = 253
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(rA)
D:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(jN+q<<1))))
	d7 = d6 & 255
	if uint32(d7) < 233 {
		ea = d7
		goto E
	}
	switch d6&255 + -253 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		d8 = d7
	}
a8:
	if d8 != 237 {
		d9 = d8
		goto a9
	}
	rH = *(*int32)(unsafe.Add(a, uint32(Z)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH+76)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI+q))))
	d9 = rJ
a9:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[46]))))
	if jW != 0 {
		jX = jW
		goto ba
	}
	ea = d9
E:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[44]))))
	jX = rK
ba:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(jX&255)+uint32(_consts[47]))))
	jY = q + rL + 1
	if jY < e {
		q = jY
		goto a4
	}
C:
	if U&255 == 0 {
		goto m
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= jZ {
		goto m
	}
	v = l0 + 112
	eb = l0 + 100
	o = jZ
bb:
	bs = l0 + 128 + o<<1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	j0 = int32(uint32(aa) >> 8)
	ab = aa & 255
	if uint32(ab) < 233 {
		ee = ab
		goto F
	}
	switch aa&255 + -253 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		ec = ab
	}
be:
	if ec != 237 {
		ed = ec
		goto bf
	}
	rS = *(*int32)(unsafe.Add(a, uint32(v)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS+76)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT+o))))
	ed = rU
bf:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[46]))))
	if j2 != 0 {
		j3 = j2
		goto bg
	}
	ee = ed
F:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[44]))))
	j3 = rV
bg:
	j4 = j3 & 255
	if j4 == 128 {
		goto bh
	}
	if j4 != 9 {
		goto bi
	}
bh:
	j5 = aa & 255
	if uint32(j5) < 233 {
		H = ab
		goto e
	}
	switch j5 + -253 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
		ef = ab
	}
bl:
	if ef != 237 {
		eg = ef
		goto bm
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(v)))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2+76)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3+o))))
	eg = r4
bm:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[46]))))
	if j7 == 0 {
		H = eg
		goto e
	}
	en = j7
G:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(en&255)+uint32(_consts[47]))))
	kj = o + so + 1
	if kj < e {
		o = kj
		goto bb
	}
m:
	sp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = sp
	w = 0
	goto b
H:
	if bw == 0 {
		goto c
	}
	id = l0 + 112
	n7 = *(*int32)(unsafe.Add(a, uint32(id)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+72)))
	if n8 != 0 {
		goto c
	}
	db = Fn2579(m, e)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(n9+72))) = db
	if db != 0 {
		goto bn
	}
	oa = *(*int32)(unsafe.Add(a, _consts[0]))
	ob = Fn1228(m, oa)
	a = m.M
	w = -1
	goto b
I:
	mf = *(*int32)(unsafe.Add(a, uint32(bA)))
	bY = fP - mf
	if 254 <= bY {
		goto bo
	}
	ao = 2
J:
	f = Fn2579(m, ao*e+1)
	a = m.M
	if f != 0 {
		goto bp
	}
	mg = *(*int32)(unsafe.Add(a, _consts[0]))
	mh = Fn1228(m, mg)
	a = m.M
	w = -1
	goto b
ah:
	md = *(*int32)(unsafe.Add(a, _consts[0]))
	me = Fn1228(m, md)
	a = m.M
	w = -1
	goto b
i:
	if ae&255 == 0 {
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ+68)))
	if lK != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967295
	e3 = 8
	*(*int32)(unsafe.Add(a, uint32(b+e3))) = -1
	lL = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = lL
	e4 = 16
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	e6 = e5 + e4
	*(*int32)(unsafe.Add(a, uint32(b+e4))) = e6
	lM = *(*int32)(unsafe.Add(a, uint32(e5+e3)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e6 + lM
	bA = l0 + 44
	lN = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967295
	e7 = 8
	*(*int32)(unsafe.Add(a, uint32(b+e7))) = -1
	lO = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = lO
	e8 = 16
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	fa = e9 + e8
	*(*int32)(unsafe.Add(a, uint32(b+e8))) = fa
	lP = *(*int32)(unsafe.Add(a, uint32(e9+e7)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = fa + lP
	fb = lN + 1
	fc = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if e <= fc {
		fP = fb
		goto I
	}
	fd = l0 + 112
	K = fc
	bB = fb
bq:
	L = K << 1
	fe = b + 4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ff <= L {
		goto br
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = lQ
bs:
	if bJ <= L {
		goto bt
	}
	fs = b + 16
	ft = b + 12
	al = bJ
bu:
	if 1 <= al {
		goto bv
	}
	an = -1
K:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+128+L))))
	bT = bS & 255
	if uint32(bT) < 233 {
		bW = bT
		goto L
	}
	switch bS&255 + -253 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		bU = bT
	}
by:
	if bU != 237 {
		bV = bU
		goto bz
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8+76)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+K))))
	bV = ma
bz:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[46]))))
	if fM != 0 {
		fN = fM
		goto bA
	}
	bW = bV
L:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[44]))))
	fN = mb
bA:
	if bB < an {
		goto bB
	}
	bX = bB
bC:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(fN&255)+uint32(_consts[47]))))
	fO = K + mc + 1
	if fO < e {
		K = fO
		bB = bX
		goto bq
	}
	fP = bX
	goto I
ak:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eU < 1 {
		goto i
	}
	by = l0 + 112
	A = 0
bD:
	eV = l0 + 128 + A<<1
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if eW != 253 {
		bz = eW
		goto bE
	}
	lv = *(*int32)(unsafe.Add(a, uint32(by)))
	eX = *(*int32)(unsafe.Add(a, uint32(lv+68)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(eX+A*lw+1))))
	bz = lx
bE:
	if bz&255 != 237 {
		I = bz
		goto bF
	}
	ly = *(*int32)(unsafe.Add(a, uint32(by)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly+76)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+A))))
	I = lA
bF:
	af = 255
	eY = I & af
	lB = base.B2i32(20 < uint32((I+23)&af))
	if 20 < uint32((I+23)&af) {
		eZ = eY
		goto bG
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[46]))))
	eZ = lC
bG:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[44]))))
	if J == 253 {
		goto M
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[45]))))
	if lD == 0 {
		goto M
	}
	if 20 < uint32((I+23)&af) {
		e1 = 0
		goto bH
	}
	if J != 128 {
		goto bI
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(eV+1))))
	e0 = base.B2i32(lE != 0)
bJ:
	lG = *(*int32)(unsafe.Add(a, uint32(by)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG+base.I32_extend8_s(e0)+16))))
	e1 = lH
bH:
	*(*uint8)(unsafe.Add(a, uint32(bx+A))) = uint8(e1)
M:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[47]))))
	e2 = A + lI + 1
	if e2 < eU {
		A = e2
		goto bD
	}
	goto i
bI:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[48]))))
	e0 = lF
	goto bJ
bt:
	lZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	an = lZ
	goto K
N:
	an = fJ
	goto K
br:
	bC = b + 16
	lR = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	fg = b + 12
	ag = ff
	r = lR
bK:
	if uint32(bD) <= uint32(r) {
		fJ = -1
		goto N
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch int32(uint32(lS)>>3)&15 + -11 {
	case 0:
		ah = 1
		goto o
	case 1:
		goto bL
	case 2, 3:
		goto bM
	default:
	}
	ah = 0
o:
	lT = *(*int32)(unsafe.Add(a, uint32(fg)))
	fp = lT + ah
	*(*int32)(unsafe.Add(a, uint32(fg))) = fp
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if uint32(lU) < 248 {
		goto bN
	}
	fq = -1
bO:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = fq
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	fr = 1
	ai = r + fr
	*(*int32)(unsafe.Add(a, uint32(bC))) = ai
	bH = lV<<(uint(fr)%32)&14 + ag + 2
	*(*int32)(unsafe.Add(a, uint32(fe))) = bH
	if uint32(bD) <= uint32(ai) {
		bI = ai
		goto O
	}
	aj = ai
bP:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if lW <= -1 {
		bI = aj
		goto O
	}
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ak
	if uint32(ak) < uint32(bD) {
		aj = ak
		goto bP
	}
	bI = ak
O:
	if bH <= L {
		ag = bH
		r = bI
		goto bK
	}
	bJ = ag
	goto bs
bL:
	ah = 2
	goto o
bM:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	fi = fh & 63
	if fh&64 == 0 {
		bG = fi
		goto bQ
	}
	bE = 6
	bF = r + 2
	fj = fi
bR:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	fl = int32(int64(fk&63<<(uint(bE)%32)) | int64(fj))
	if fk&64 != 0 {
		bE = bE + 6
		bF = bF + 1
		fj = fl
		goto bR
	}
	bG = fl
bQ:
	fm = 1
	fn = int32(uint32(bG) >> (uint(fm) % 32))
	if bG&fm != 0 {
		goto bS
	}
	fo = fn
bT:
	ah = fo
	goto o
bS:
	fo = 0 - fn
	goto bT
bN:
	fq = fp
	goto bO
bU:
	fJ = bR
	goto N
bv:
	fu = *(*int32)(unsafe.Add(a, uint32(fs)))
	N = fu + 1
	bK = fu + -2
bV:
	fv = N + -2
	*(*int32)(unsafe.Add(a, uint32(fs))) = fv
	bL = -1
	fw = N + bL
	fx = int32(*(*int8)(unsafe.Add(a, uint32(fv))))
	if bL < fx {
		N = fw
		bK = bK + bL
		goto bV
	}
	switch int32(uint32(fx)>>3)&15 + -11 {
	case 0:
		am = -1
		goto p
	case 1:
		goto bW
	case 2, 3:
		goto bX
	default:
	}
	am = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = al
	lX = *(*int32)(unsafe.Add(a, uint32(ft)))
	fG = lX + am
	*(*int32)(unsafe.Add(a, uint32(ft))) = fG
	bP = bK
bY:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	fI = -1
	if fI < fH {
		bP = bP + fI
		goto bY
	}
	bQ = al - fH<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(N+-3))))
	if uint32(lY) < 248 {
		goto bZ
	}
	bR = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bR
	if L < bQ {
		al = bQ
		goto bu
	}
	goto bU
bW:
	am = -2
	goto p
bX:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	fz = fy & 63
	if fy&64 == 0 {
		bO = fz
		goto b1
	}
	bM = N
	fA = fz
	bN = 6
b2:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fC = int32(int64(fB&63<<(uint(bN)%32)) | int64(fA))
	if fB&64 != 0 {
		bM = bM + 1
		fA = fC
		bN = bN + 6
		goto b2
	}
	bO = fC
b1:
	fD = 1
	fE = int32(uint32(bO) >> (uint(fD) % 32))
	if bO&fD != 0 {
		goto b3
	}
	fF = 0 - fE
b4:
	am = fF
	goto p
b3:
	fF = fE
	goto b4
bZ:
	bR = fG
	goto b0
bw:
	l5 = *(*int32)(unsafe.Add(a, uint32(fd)))
	fL = *(*int32)(unsafe.Add(a, uint32(l5+68)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(fL+K*l6+1))))
	bU = l7
	goto by
bx:
	l2 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	fK = 8
	l3 = *(*int32)(unsafe.Add(a, uint32(l2+int32(uint32(bS)>>(uint(fK)%32))<<2+fK)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+16))))
	bW = l4
	goto L
bB:
	bX = an
	goto bC
bo:
	if !(65534 <= uint32(bY)) {
		ao = 3
		goto J
	}
	if uint32(bY) < 16777214 {
		goto b5
	}
	fQ = 5
b6:
	ao = fQ
	goto J
b5:
	fQ = 4
	goto b6
bp:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ao)
	fR = 8
	ap = *(*int32)(unsafe.Add(a, uint32(l0+fR)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	fS = 44
	mi = *(*int32)(unsafe.Add(a, uint32(l0+fS)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = mi
	fT = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	fU = fT + 16
	*(*int32)(unsafe.Add(a, uint32(b+40))) = fU
	mj = *(*int32)(unsafe.Add(a, uint32(fT+fR)))
	*(*int32)(unsafe.Add(a, uint32(b+fS))) = fU + mj
	if ap < 1 {
		goto b7
	}
	aq = f + 1
	fV = f + 2
	ar = l0 + 112
	fW = l0 + 100
	k = 0
	as = -1
b8:
	O = k << 1
	fX = l0 + 128 + O
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(fX))))
	b0 = bZ & 255
	if uint32(b0) < 233 {
		b3 = b0
		goto P
	}
	switch bZ&255 + -253 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
		b1 = b0
	}
cb:
	if b1 != 237 {
		b2 = b1
		goto cc
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ar)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq+76)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(mr+k))))
	b2 = ms
cc:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[46]))))
	if f0 != 0 {
		b4 = f0
		goto cd
	}
	b3 = b2
P:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[44]))))
	b4 = mt
cd:
	b5 = b + 24
	f1 = b + 28
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 <= O {
		goto ce
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b5)))
	cd = mu
cf:
	if cd <= O {
		goto cg
	}
	gf = b + 40
	gg = b + 36
	ay = cd
ch:
	if 1 <= ay {
		goto ci
	}
	x = -1
Q:
	if x < 0 {
		cm = 0
		goto cj
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cm = x - mE + 2
cj:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gy = k * mF
	*(*uint8)(unsafe.Add(a, uint32(fV+gy))) = uint8(cm)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gz) < 3 {
		aA = gz
		goto ck
	}
	cn = 2
	gA = cm
cl:
	gB = 1
	gC = int32(uint32(gA) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+gy+cn+gB))) = uint8(gC)
	gD = cn + gB
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gD) < uint32(gE) {
		cn = gD
		gA = gC
		goto cl
	}
	aA = gE
ck:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(fX))))
	cp = co & 255
	if uint32(cp) < 233 {
		cs = cp
		goto R
	}
	switch co&255 + -253 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
		cq = cp
	}
co:
	if cq != 237 {
		cr = cq
		goto cp
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ar)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+76)))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN+k))))
	cr = mO
cp:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[46]))))
	if gH != 0 {
		gI = gH
		goto cq
	}
	cs = cr
R:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[44]))))
	gI = mP
cq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(gI&255)+uint32(_consts[47]))))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if mQ <= k {
		goto cr
	}
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+k*aA))) = uint8(mR)
	cu = as
S:
	if ct == 0 {
		goto cs
	}
	gK = 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aC = gK
	gL = mU
	cv = k + gK
ct:
	gM = aC + k
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+gM*(gL&255)))) = uint8(gN)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(fV+gM*gO))) = uint8(gN)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gP) < 3 {
		gT = gP
		goto cu
	}
	cw = 2
cv:
	gQ = 1
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(f+cv*gO+cw+gQ))) = uint8(mV)
	gR = cw + gQ
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(gR) < uint32(gS) {
		cw = gR
		goto cv
	}
	gT = gS
cu:
	gU = 1
	if base.B2i32(aC == ct) == 0 {
		aC = aC + gU
		gL = gT
		cv = cv + gU
		goto ct
	}
cs:
	gV = k + ct + 1
	if gV < ap {
		k = gV
		as = cu
		goto b8
	}
b7:
	gW = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if ap <= gW {
		goto cw
	}
	gX = l0 + 128
	t = l0 + 112
	aD = l0 + 100
	B = gW
cx:
	gY = B << 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(gX+gY))))
	aF = int32(uint32(aE) >> 8)
	aG = aE & 255
	if 232 < uint32(aG) {
		goto cy
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[44]))))
	g2 = mW
cz:
	aH = g2
	aI = aF
T:
	if aH&255 == 67 {
		goto cA
	}
	hb = aH
	hc = 0
	hd = aE
	he = aF
	hf = aI
	cC = aG
	aO = B
cB:
	hg = 255
	hh = hd & hg
	if uint32(hh) < 233 {
		cF = cC
		goto U
	}
	switch hh + -253 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
		cD = cC
	}
cE:
	if cD != 237 {
		cE = cD
		goto cF
	}
	nq = *(*int32)(unsafe.Add(a, uint32(t)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+76)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+aO))))
	cE = ns
cF:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[46]))))
	if hj != 0 {
		hk = hj
		goto cG
	}
	cF = cE
U:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[44]))))
	hk = nt
cG:
	cG = hc | hf&hg
	hl = 255
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(hk&hl)+uint32(_consts[47]))))
	R = aO + nu + 1
	switch hb&hl + -68 {
	case 0, 37:
		goto cH
	default:
	case 6, 7:
		goto cI
	case 8, 31, 32, 33, 34:
		goto cJ
	}
q:
	if R < ap {
		B = R
		goto cx
	}
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cT = hF + 16
	nK = *(*int32)(unsafe.Add(a, uint32(hF+8)))
	hG = cT + nK
	if uint32(hG) <= uint32(cT) {
		goto cK
	}
	hH = l0 + 112
	aS = cT
cL:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if nL&64 == 0 {
		aT = aS
		goto cM
	}
	hI = aS
cN:
	cU = hI + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if nM&64 != 0 {
		hI = cU
		goto cN
	}
	aT = cU
cM:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(aT+1))))
	if nN&64 == 0 {
		hK = aT
		goto cO
	}
	cV = aT
cP:
	hJ = cV + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(cV+2))))
	if nO&64 != 0 {
		cV = hJ
		goto cP
	}
	hK = hJ
cO:
	cW = hK + 2
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	hM = hL & 63
	if hL&64 == 0 {
		aU = cW
		S = hM
		goto cQ
	}
	hN = cW
	hO = hM
cR:
	cX = hN + 1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	hQ = hO<<6 | hP&63
	if hP&64 != 0 {
		hN = cX
		hO = hQ
		goto cR
	}
	aU = cX
	S = hQ
cQ:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(aU+1))))
	if nP&64 == 0 {
		hS = aU
		goto cS
	}
	cY = aU
cT:
	hR = cY + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	if nQ&64 != 0 {
		cY = hR
		goto cT
	}
	hS = hR
cS:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+128+S<<1))))
	c0 = cZ & 255
	if uint32(c0) < 233 {
		c3 = c0
		goto V
	}
	switch cZ&255 + -253 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
		c1 = c0
	}
cW:
	if c1 != 237 {
		c2 = c1
		goto cX
	}
	nX = *(*int32)(unsafe.Add(a, uint32(hH)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX+76)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY+S))))
	c2 = nZ
cX:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[46]))))
	if hV != 0 {
		c4 = hV
		goto cY
	}
	c3 = c2
V:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[44]))))
	c4 = n0
cY:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c5 = S * aV
	hW = f + 2 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	if uint32(aV) < 3 {
		da = c6
		goto W
	}
	hX = aV + -2
	hY = 3
	hZ = hX & hY
	if uint32((aV+-3)&255) < uint32(hY) {
		h5 = c6
		h6 = hW
		h7 = 2
		goto cZ
	}
	h0 = f + c5
	h1 = c6
	E = 32
	aW = 0
c0:
	aX = h0 + aW
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+6))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+5))))
	h2 = 4
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+h2))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+3))))
	c7 = int32(int64(n1<<(uint(E)%32)) | int64(int32(int64(n2<<(uint(E+-8)%32))|int64(int32(int64(n3<<(uint(E+-16)%32))|int64(int32(int64(n4<<(uint(E+-24)%32))|int64(h1))))))))
	h3 = aW + h2
	if hX&-4 != h3 {
		h1 = c7
		E = E + 32
		aW = h3
		goto c0
	}
	if hZ == 0 {
		da = c7
		goto W
	}
	h4 = aW + 6
	h5 = c7
	h6 = h4 + h0
	h7 = h4
cZ:
	c8 = h7<<3 + -8
	h8 = h5
	c9 = h6 + 1
	h9 = hZ
c1:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	ia = int32(int64(n5<<(uint(c8)%32)) | int64(h8))
	ib = h9 + -1
	if ib != 0 {
		c8 = c8 + 8
		h8 = ia
		c9 = c9 + 1
		h9 = ib
		goto c1
	}
	da = ia
W:
	ic = hS + 2
	if da == 0 {
		goto X
	}
	if c4&255 == 66 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1+c5))) = uint8(c4)
X:
	if uint32(ic) < uint32(hG) {
		aS = ic
		goto cL
	}
cK:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	*(*int32)(unsafe.Add(a, uint32(n6+68))) = f
	goto H
b9:
	mn = *(*int32)(unsafe.Add(a, uint32(ar)))
	fZ = *(*int32)(unsafe.Add(a, uint32(mn+68)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+k*mo+1))))
	b1 = mp
	goto cb
ca:
	mk = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = 8
	ml = *(*int32)(unsafe.Add(a, uint32(mk+int32(uint32(bZ)>>(uint(fY)%32))<<2+fY)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml+16))))
	b3 = mm
	goto P
cg:
	mD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	x = mD
	goto Q
Y:
	x = gx
	goto Q
ce:
	b6 = b + 40
	mv = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f3 = b + 36
	at = f2
	s = mv
c2:
	if uint32(b7) <= uint32(s) {
		gx = -1
		goto Y
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch int32(uint32(mw)>>3)&15 + -11 {
	case 0:
		au = 1
		goto r
	case 1:
		goto c3
	case 2, 3:
		goto c4
	default:
	}
	au = 0
r:
	mx = *(*int32)(unsafe.Add(a, uint32(f3)))
	gc = mx + au
	*(*int32)(unsafe.Add(a, uint32(f3))) = gc
	my = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(b5))) = at
	if uint32(my) < 248 {
		goto c5
	}
	gd = -1
c6:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = gd
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ge = 1
	av = s + ge
	*(*int32)(unsafe.Add(a, uint32(b6))) = av
	cb = mz<<(uint(ge)%32)&14 + at + 2
	*(*int32)(unsafe.Add(a, uint32(f1))) = cb
	if uint32(b7) <= uint32(av) {
		cc = av
		goto Z
	}
	aw = av
c7:
	mA = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if mA <= -1 {
		cc = aw
		goto Z
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ax
	if uint32(ax) < uint32(b7) {
		aw = ax
		goto c7
	}
	cc = ax
Z:
	if cb <= O {
		at = cb
		s = cc
		goto c2
	}
	cd = at
	goto cf
c3:
	au = 2
	goto r
c4:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	f5 = f4 & 63
	if f4&64 == 0 {
		ca = f5
		goto c8
	}
	b8 = 6
	b9 = s + 2
	f6 = f5
c9:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f8 = int32(int64(f7&63<<(uint(b8)%32)) | int64(f6))
	if f7&64 != 0 {
		b8 = b8 + 6
		b9 = b9 + 1
		f6 = f8
		goto c9
	}
	ca = f8
c8:
	f9 = 1
	ga = int32(uint32(ca) >> (uint(f9) % 32))
	if ca&f9 != 0 {
		goto da
	}
	gb = ga
db:
	au = gb
	goto r
da:
	gb = 0 - ga
	goto db
c5:
	gd = gc
	goto c6
dc:
	gx = cl
	goto Y
ci:
	gh = *(*int32)(unsafe.Add(a, uint32(gf)))
	P = gh + 1
	ce = gh + -2
dd:
	gi = P + -2
	*(*int32)(unsafe.Add(a, uint32(gf))) = gi
	cf = -1
	gj = P + cf
	gk = int32(*(*int8)(unsafe.Add(a, uint32(gi))))
	if cf < gk {
		P = gj
		ce = ce + cf
		goto dd
	}
	switch int32(uint32(gk)>>3)&15 + -11 {
	case 0:
		az = -1
		goto s
	case 1:
		goto de
	case 2, 3:
		goto df
	default:
	}
	az = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ay
	mB = *(*int32)(unsafe.Add(a, uint32(gg)))
	gu = mB + az
	*(*int32)(unsafe.Add(a, uint32(gg))) = gu
	cj = ce
dg:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	gw = -1
	if gw < gv {
		cj = cj + gw
		goto dg
	}
	ck = ay - gv<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(b5))) = ck
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(P+-3))))
	if uint32(mC) < 248 {
		goto dh
	}
	cl = -1
di:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cl
	if O < ck {
		ay = ck
		goto ch
	}
	goto dc
de:
	az = -2
	goto s
df:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	gm = gl & 63
	if gl&64 == 0 {
		ci = gm
		goto dj
	}
	cg = P
	gn = gm
	ch = 6
dk:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gq = int32(int64(gp&63<<(uint(ch)%32)) | int64(gn))
	if gp&64 != 0 {
		cg = cg + 1
		gn = gq
		ch = ch + 6
		goto dk
	}
	ci = gq
dj:
	gr = 1
	gs = int32(uint32(ci) >> (uint(gr) % 32))
	if ci&gr != 0 {
		goto dl
	}
	gt = 0 - gs
dm:
	az = gt
	goto s
dl:
	gt = gs
	goto dm
dh:
	cl = gu
	goto di
cm:
	mJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	gG = *(*int32)(unsafe.Add(a, uint32(mJ+68)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gG+k*mK+1))))
	cq = mL
	goto co
cn:
	mG = *(*int32)(unsafe.Add(a, uint32(fW)))
	gF = 8
	mH = *(*int32)(unsafe.Add(a, uint32(mG+int32(uint32(co)>>(uint(gF)%32))<<2+gF)))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH+16))))
	cs = mI
	goto R
cr:
	aB = b4 & 255
	if 28 < uint32(aB) {
		goto dn
	}
	if int32(1)<<(uint(aB)%32)&268436992 != 0 {
		goto aa
	}
dn:
	if aB == 128 {
		goto aa
	}
	if aB != 66 {
		goto do
	}
aa:
	mS = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+k*aA))) = uint8(mS)
	cu = as
	goto S
do:
	gJ = aq + k*aA
	if x == as {
		goto ab
	}
	if x < 0 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(b4)
dp:
	cu = x
	goto S
ab:
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(mT)
	goto dp
cy:
	switch aE&255 + -253 {
	case 0:
		goto dq
	case 1:
		goto dr
	default:
		cx = aG
	}
ds:
	if cx != 237 {
		cy = cx
		goto dt
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(t)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4+76)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+B))))
	cy = m6
dt:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[46]))))
	if g1 != 0 {
		aH = g1
		aI = aF
		goto T
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[44]))))
	g2 = m7
	goto cz
dq:
	m1 = *(*int32)(unsafe.Add(a, uint32(t)))
	g0 = *(*int32)(unsafe.Add(a, uint32(m1+68)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+B*m2+1))))
	cx = m3
	goto ds
dr:
	mX = *(*int32)(unsafe.Add(a, uint32(aD)))
	gZ = *(*int32)(unsafe.Add(a, uint32(mX+aF<<2+8)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+17))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+16))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+uint32(_consts[44]))))
	aH = m0
	aI = mY
	goto T
cA:
	cz = l0 + 130 + gY
	Q = B + 1
	g3 = aI
	g4 = 0
du:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	aK = int32(uint32(aJ) >> 8)
	aL = aJ & 255
	if 232 < uint32(aL) {
		goto dv
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[44]))))
	g8 = m8
dw:
	aM = g8
	aN = aK
ac:
	g9 = 255
	ha = g4<<8 | g3&g9
	if aM&g9 == 67 {
		cz = cz + 2
		Q = Q + 1
		g3 = aN
		g4 = ha
		goto du
	}
	hb = aM
	hc = ha << 8
	hd = aJ
	he = aK
	hf = aN
	cC = aL
	aO = Q + 0
	goto cB
dv:
	switch aJ&255 + -253 {
	case 0:
		goto dx
	case 1:
		goto dy
	default:
		cA = aL
	}
dz:
	if cA != 237 {
		cB = cA
		goto dA
	}
	ng = *(*int32)(unsafe.Add(a, uint32(t)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+76)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+Q))))
	cB = ni
dA:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[46]))))
	if g7 != 0 {
		aM = g7
		aN = aK
		goto ac
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[44]))))
	g8 = nj
	goto dw
dx:
	nd = *(*int32)(unsafe.Add(a, uint32(t)))
	g6 = *(*int32)(unsafe.Add(a, uint32(nd+68)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(g6+Q*ne+1))))
	cA = nf
	goto dz
dy:
	m9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	g5 = *(*int32)(unsafe.Add(a, uint32(m9+aK<<2+8)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(g5+17))))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(g5+16))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[44]))))
	aM = nc
	aN = na
	goto ac
cC:
	nn = *(*int32)(unsafe.Add(a, uint32(t)))
	hi = *(*int32)(unsafe.Add(a, uint32(nn+68)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(hi+aO*no+1))))
	cD = np
	goto cE
cD:
	nk = *(*int32)(unsafe.Add(a, uint32(aD)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk+he<<2+8)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl+16))))
	cF = nm
	goto U
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cH = C * aP
	hm = f + 2 + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if uint32(aP) < 3 {
		cM = cI
		goto ad
	}
	hn = aP + -2
	ho = 3
	hp = hn & ho
	if uint32((aP+-3)&255) < uint32(ho) {
		hv = hm
		hw = cI
		hx = 2
		goto dB
	}
	hq = f + cH
	D = 32
	hr = cI
	aQ = 0
dC:
	aR = hq + aQ
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	hs = 4
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aR+hs))))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aR+3))))
	cJ = int32(int64(nv<<(uint(D)%32)) | int64(int32(int64(nw<<(uint(D+-8)%32))|int64(int32(int64(nx<<(uint(D+-16)%32))|int64(int32(int64(ny<<(uint(D+-24)%32))|int64(hr))))))))
	ht = aQ + hs
	if hn&-4 != ht {
		D = D + 32
		hr = cJ
		aQ = ht
		goto dC
	}
	if hp == 0 {
		cM = cJ
		goto ad
	}
	hu = aQ + 6
	hv = hu + hq
	hw = cJ
	hx = hu
dB:
	cK = hv + 1
	hy = hp
	cL = hx<<3 + -8
	hz = hw
dD:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hA = int32(int64(nz<<(uint(cL)%32)) | int64(hz))
	hB = hy + -1
	if hB != 0 {
		cK = cK + 1
		hy = hB
		cL = cL + 8
		hz = hA
		goto dD
	}
	cM = hA
ad:
	if cM == 0 {
		goto q
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(gX+C<<1))))
	cO = cN & 255
	if uint32(cO) < 233 {
		cR = cO
		goto ae
	}
	switch cN&255 + -253 {
	case 0:
		goto dE
	case 1:
		goto dF
	default:
		cP = cO
	}
dG:
	if cP != 237 {
		cQ = cP
		goto dH
	}
	nG = *(*int32)(unsafe.Add(a, uint32(t)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG+76)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(nH+C))))
	cQ = nI
dH:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[46]))))
	if hE != 0 {
		cS = hE
		goto dI
	}
	cR = cQ
ae:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[44]))))
	cS = nJ
dI:
	if cS&255 == 28 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1+cH))) = uint8(cS)
	goto q
cI:
	C = R - cG
	goto t
cH:
	C = cG + R + 1
	goto t
cJ:
	C = R + cG
	goto t
dE:
	nD = *(*int32)(unsafe.Add(a, uint32(t)))
	hD = *(*int32)(unsafe.Add(a, uint32(nD+68)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(hD+C*nE+1))))
	cP = nF
	goto dG
dF:
	nA = *(*int32)(unsafe.Add(a, uint32(aD)))
	hC = 8
	nB = *(*int32)(unsafe.Add(a, uint32(nA+int32(uint32(cN)>>(uint(hC)%32))<<2+hC)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+16))))
	cR = nC
	goto ae
cU:
	nU = *(*int32)(unsafe.Add(a, uint32(hH)))
	hU = *(*int32)(unsafe.Add(a, uint32(nU+68)))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(hU+S*nV+1))))
	c1 = nW
	goto cW
cV:
	nR = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	hT = 8
	nS = *(*int32)(unsafe.Add(a, uint32(nR+int32(uint32(cZ)>>(uint(hT)%32))<<2+hT)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS+16))))
	c3 = nT
	goto V
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dc < 1 {
		goto c
	}
	if dc == 0 {
		goto c
	}
	base.MemoryFill(m, db, ae, dc)
	goto c
ao:
	ss = *(*int32)(unsafe.Add(a, _consts[0]))
	st = Fn1228(m, ss)
	a = m.M
	w = -1
	goto b
al:
	sq = *(*int32)(unsafe.Add(a, _consts[0]))
	sr = Fn1228(m, sq)
	a = m.M
	w = -1
	goto b
as:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(c+31))))
	d = -1
	pd = ip & (a3 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(pd)
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c+30))))
	pe = iq & (a4 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(pe)
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c+29))))
	pf = ir & (a5 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(pf)
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	pg = is & (a6 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(pg)
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c+27))))
	ph = it & (a7 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ph)
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c+26))))
	pi = iu & (a8 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(pi)
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c+25))))
	pj = iv & (a9 ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(pj)
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	pk = iw & (ba ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(pk)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	pl = ix & (bb ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(pl)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	pm = iy & (bc ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(pm)
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	pn = iz & (bd ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(pn)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	po = iA & (be ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(po)
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	pp = iB & (bf ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(pp)
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	pq = iC & (bg ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(pq)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	pr = iD & (bh ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(pr)
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	ps = iE & (bi ^ d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ps)
	T = bd & (iz ^ d)
	U = bc & (iy ^ d)
	di = bg & (iC ^ d)
	dj = bh & (iD ^ d)
	dk = bi & (iE ^ d)
	dl = bf & (iB ^ d)
	dm = be & (iA ^ d)
	dn = bb & (ix ^ d)
	do = ba & (iw ^ d)
	dp = a9 & (iv ^ d)
	dq = a8 & (iu ^ d)
	dr = a7 & (it ^ d)
	ds = a6 & (is ^ d)
	dt = a5 & (ir ^ d)
	du = a4 & (iq ^ d)
	dv = a3 & (ip ^ d)
	goto at
aw:
	switch bj&255 + -253 {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
		dx = dw
	}
dL:
	if dx != 237 {
		dy = dx
		goto dM
	}
	pR = *(*int32)(unsafe.Add(a, uint32(y)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR+76)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS+l))))
	dy = pT
dM:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[46]))))
	if iJ != 0 {
		bl = iJ
		bm = bk
		goto n
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[44]))))
	bl = pU
	bm = bk
	goto n
dJ:
	pO = *(*int32)(unsafe.Add(a, uint32(y)))
	iI = *(*int32)(unsafe.Add(a, uint32(pO+68)))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(iI+l*pP+1))))
	dx = pQ
	goto dL
dK:
	pK = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(pK+bk<<2+8)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iH+17))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iH+16))))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM)+uint32(_consts[44]))))
	bl = pN
	bm = pL
	goto n
ax:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[48]))))
	iK = pW
	goto ay
az:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bo+dz+16))))
	if iO&dA != iO {
		goto h
	}
	dB = bj
	goto aA
aD:
	iW = *(*int32)(unsafe.Add(a, uint32(dE+32)))
	if iW == 0 {
		bp = dE
		goto u
	}
	iX = iW + l
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	p9 = p8 | iV
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	qa = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = qa
	goto u
aG:
	ql = *(*int32)(unsafe.Add(a, uint32(y)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ql+68)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(i6+l*qm+1))))
	dJ = qn
	goto aI
aH:
	qi = *(*int32)(unsafe.Add(a, uint32(iG)))
	i5 = 8
	qj = *(*int32)(unsafe.Add(a, uint32(qi+int32(uint32(dH)>>(uint(i5)%32))<<2+i5)))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj+16))))
	dL = qk
	goto v
x:
	dO = jb + p<<1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if qx != 253 {
		goto af
	}
	jh = *(*int32)(unsafe.Add(a, uint32(V+68)))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh+p*qy+1))))
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(ji)
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[47]))))
	if qz == 0 {
		goto af
	}
	qA = 9
	*(*uint16)(unsafe.Add(a, uint32(dO+2))) = uint16(qA)
af:
	jj = *(*int32)(unsafe.Add(a, uint32(V+68)))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	jk = jj + p*qB + 1
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if qC != 237 {
		goto j
	}
	qD = *(*int32)(unsafe.Add(a, uint32(V+76)))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD+p))))
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(qE)
	goto j
aM:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(V+21))))
	if jg&dN != jg {
		goto j
	}
	goto x
aN:
	qI = *(*int32)(unsafe.Add(a, uint32(bq)))
	jm = *(*int32)(unsafe.Add(a, uint32(qI+68)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jm+p*qJ+1))))
	dR = qK
	goto aP
aO:
	qF = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	jl = 8
	qG = *(*int32)(unsafe.Add(a, uint32(qF+int32(uint32(dP)>>(uint(jl)%32))<<2+jl)))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG+16))))
	dT = qH
	goto y
aT:
	qT = *(*int32)(unsafe.Add(a, uint32(z)))
	js = *(*int32)(unsafe.Add(a, uint32(qT+68)))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(js+n*qU+1))))
	dV = qV
	goto aV
aU:
	qQ = *(*int32)(unsafe.Add(a, uint32(dU)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ+jr<<2+8)))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR+16))))
	dX = qS
	goto A
d:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[44]))))
	d5 = rp
	goto B
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	jz = *(*int32)(unsafe.Add(a, uint32(br+80)))
	if jz == 0 {
		goto dN
	}
	jA = jz + n
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	jB = q9 & (dM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(jB)
	if jB&255 != 0 {
		goto k
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d0 = ra
dO:
	if d0&255 != 253 {
		jF = W
		jG = d0
		goto dP
	}
	jD = *(*int32)(unsafe.Add(a, uint32(br+68)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	jE = jD + n*rb + 1
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	jF = jE
	jG = rc
dP:
	if jG&255 != 237 {
		goto k
	}
	rd = *(*int32)(unsafe.Add(a, uint32(br+76)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(rd+n))))
	*(*uint8)(unsafe.Add(a, uint32(jF))) = uint8(jH)
	re = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[47]))))
	if re == 0 {
		goto k
	}
	rf = 9
	*(*uint16)(unsafe.Add(a, uint32(W+2))) = uint16(rf)
k:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	d2 = d1 & 255
	if uint32(d2) < 233 {
		G = d2
		goto d
	}
	switch d1&255 + -253 {
	case 0:
		goto dQ
	case 1:
		goto dR
	default:
		d3 = d2
	}
dS:
	if d3 != 237 {
		d4 = d3
		goto dT
	}
	rm = *(*int32)(unsafe.Add(a, uint32(z)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+76)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn+n))))
	d4 = ro
dT:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[46]))))
	if jK != 0 {
		d5 = jK
		goto B
	}
	G = d4
	goto d
a0:
	q3 = *(*int32)(unsafe.Add(a, uint32(z)))
	jx = *(*int32)(unsafe.Add(a, uint32(q3+68)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(jx+n*q4+1))))
	dY = q5
	goto a2
a1:
	q0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0+jr<<2+8)))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(q1+16))))
	G = q2
	goto d
dN:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(br+22))))
	if jC&dM != jC {
		goto k
	}
	d0 = X
	goto dO
dQ:
	rj = *(*int32)(unsafe.Add(a, uint32(z)))
	jJ = *(*int32)(unsafe.Add(a, uint32(rj+68)))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+n*rk+1))))
	d3 = rl
	goto dS
dR:
	rg = *(*int32)(unsafe.Add(a, uint32(dU)))
	jI = 8
	rh = *(*int32)(unsafe.Add(a, uint32(rg+int32(uint32(d1)>>(uint(jI)%32))<<2+jI)))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(rh+16))))
	G = ri
	goto d
a6:
	rE = *(*int32)(unsafe.Add(a, uint32(Z)))
	jV = *(*int32)(unsafe.Add(a, uint32(rE+68)))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(jV+q*rF+1))))
	d8 = rG
	goto a8
a7:
	rB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	jU = 8
	rC = *(*int32)(unsafe.Add(a, uint32(rB+int32(uint32(d6)>>(uint(jU)%32))<<2+jU)))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC+16))))
	ea = rD
	goto E
bc:
	rP = *(*int32)(unsafe.Add(a, uint32(v)))
	j1 = *(*int32)(unsafe.Add(a, uint32(rP+68)))
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(j1+o*rQ+1))))
	ec = rR
	goto be
bd:
	rM = *(*int32)(unsafe.Add(a, uint32(eb)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM+j0<<2+8)))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN+16))))
	ee = rO
	goto F
e:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[44]))))
	en = sn
	goto G
bi:
	j8 = *(*int32)(unsafe.Add(a, uint32(v)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+80)))
	if j9 == 0 {
		eh = j8
		ei = aa
		goto dU
	}
	ka = j9 + o
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	r6 = r5 | U
	*(*uint8)(unsafe.Add(a, uint32(ka))) = uint8(r6)
	r7 = *(*int32)(unsafe.Add(a, uint32(v)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eh = r7
	ei = r8
dU:
	if ei&255 != 253 {
		kd = bs
		bt = ei
		goto dV
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eh+68)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	kc = kb + o*r9 + 1
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = kc
	bt = sa
dV:
	ke = bt & 255
	if ke == 237 {
		goto dW
	}
	if uint32((bt+23)&255) < 21 {
		kf = bt
		goto dX
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[44]))))
	kf = sb
dX:
	sc = *(*int32)(unsafe.Add(a, uint32(eh+76)))
	*(*uint8)(unsafe.Add(a, uint32(sc+o))) = uint8(kf)
	sd = 237
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(sd)
dW:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	ek = ej & 255
	if uint32(ek) < 233 {
		H = ek
		goto e
	}
	switch ej&255 + -253 {
	case 0:
		goto dY
	case 1:
		goto dZ
	default:
		el = ek
	}
d0:
	if el != 237 {
		em = el
		goto d1
	}
	sk = *(*int32)(unsafe.Add(a, uint32(v)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk+76)))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl+o))))
	em = sm
d1:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[46]))))
	if ki != 0 {
		en = ki
		goto G
	}
	H = em
	goto e
bj:
	rZ = *(*int32)(unsafe.Add(a, uint32(v)))
	j6 = *(*int32)(unsafe.Add(a, uint32(rZ+68)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+o*r0+1))))
	ef = r1
	goto bl
bk:
	rW = *(*int32)(unsafe.Add(a, uint32(eb)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW+j0<<2+8)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rX+16))))
	H = rY
	goto e
dY:
	sh = *(*int32)(unsafe.Add(a, uint32(v)))
	kh = *(*int32)(unsafe.Add(a, uint32(sh+68)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(kh+o*si+1))))
	el = sj
	goto d0
dZ:
	se = *(*int32)(unsafe.Add(a, uint32(eb)))
	kg = 8
	sf = *(*int32)(unsafe.Add(a, uint32(se+int32(uint32(ej)>>(uint(kg)%32))<<2+kg)))
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(sf+16))))
	H = sg
	goto e
}
func Fn5210(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[49]))
	return base.B2i32(a != 0)
}
func Fn5528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dH, lk, b, dI, ll, f, x, dJ, lm, az, dK, ln, lo, lp, lq, lr int32
	var bH, ls, lt, dL, lu, lv, bI, lw, lx, dM, ly, lz, y, lA, K, lB int32
	var lC, lD, lE, lF, lG, dN, lH, lI, lJ, dO, lK, lL, dP, bJ, aA, lM int32
	var dQ, bK, dR, lN, lO, dS, lP, lQ, bL, aB, dT, bM, dU, dV, dW, lR int32
	var lS, bN, dX, aC, lT, dY, bO, dZ, lU, lV, d0, lW, bP, lX, aD, bQ int32
	var lY, lZ, d1, d2, l2, bR, d3, l3, d4, aE, l4, l5, l6, l7, l8, l9 int32
	var aF, ma, d5, bS, d6, mb, mc, d7, md, me, mf, mg, mh, mi, j, d int32
	var bT, L, mj, d8, mk, d9, ml, ea, eb, mm, ec, N, ed, mn, mo, mp int32
	var mq, mr, ee, ef, eg, ms, mt, eh, O, ei, mu, aG, mv, ej, aH, ek int32
	var mw, mx, my, mz, mA, bU, el, P, bV, mB, mC, mD, mE, p, aI, em int32
	var en, mF, mG, aJ, mH, bW, eo, mI, mJ, ep, mK, eq, er, Q, es, mL int32
	var bX, mM, mN, mO, bY, et, eu, mP, ev, ew, R, ex, mQ, bZ, mR, mS int32
	var mT, b0, ey, b1, mU, mV, mW, mX, z, mY, S, mZ, m0, m1, m2, m3 int32
	var m4, ez, m5, m6, m7, eA, m8, m9, eB, aK, na, eC, b2, eD, nb, nc int32
	var eE, nd, ne, b3, nf, ng, nh, ni, nj, eF, nk, nl, aL, nm, nn, aM int32
	var o, eG, eH, eI, eJ, b4, eK, no, eL, np, b5, nq, aN, nr, eM, b6 int32
	var eN, ns, nt, eO, nu, aO, nv, eP, b7, eQ, nw, nx, eR, ny, eS, aP int32
	var eT, eU, eV, b8, eW, T, eX, nz, nA, nB, nC, nD, nE, b9, eY, eZ int32
	var nF, nG, nH, e0, ca, e1, aQ, nI, e2, cb, e3, nJ, nK, nL, e4, nM int32
	var nN, nO, nP, nQ, e5, nR, nS, nT, e6, nU, e7, nV, e8, nW, e9, nX int32
	var fa, nY, cc, A, nZ, U, n0, n1, n2, n3, n4, n5, fb, n6, n7, n8 int32
	var fc, n9, oa, fd, ob, oc, od, oe, of, og, fe, cd, V, oh, ff, oi int32
	var fg, oj, fh, fi, ok, fj, W, ol, fk, om, on, aR, oo, fl, ce, fm int32
	var op, oq, fn, or, fo, fp, X, fq, os, cf, ot, ou, ov, cg, fr, fs int32
	var ow, ch, ft, Y, fu, ox, ci, oy, oz, oA, cj, fv, fw, fx, oB, oC int32
	var fy, oD, fz, oE, fA, ck, cl, oF, oG, oH, oI, oJ, oK, aS, oL, aT int32
	var fB, oM, fC, cm, fD, oN, oO, fE, fF, oP, fG, fH, oQ, fI, oR, fJ int32
	var oS, oT, aU, oU, fK, cn, fL, oV, oW, fM, oX, aV, oY, fN, co, fO int32
	var oZ, o0, fP, o1, o2, o3, cp, fQ, o4, fR, o5, o6, g, o7, aW, o8 int32
	var fS, B, o9, Z, fT, fU, fV, fW, C, fX, fY, pa, pb, fZ, f0, cq int32
	var f1, f2, pc, pd, aa, f3, f4, D, pe, pf, pg, ph, pi, pj, pk, f5 int32
	var pl, pm, pn, po, f6, pp, pq, pr, cr, ps, pt, pu, pv, E, pw, ab int32
	var px, py, pz, pA, pB, pC, f7, pD, pE, pF, f8, pG, pH, f9, pI, cs int32
	var pJ, pK, pL, pM, F, pN, ac, pO, pP, pQ, pR, pS, pT, ga, pU, pV int32
	var pW, gb, pX, pY, gc, pZ, p0, p1, p2, p3, p4, p5, gd, p6, p7, p8 int32
	var ge, gf, p9, aX, qa, gg, ct, gh, qb, qc, gi, qd, aY, qe, gj, cu int32
	var gk, qf, qg, gl, qh, qi, gm, qj, qk, gn, ql, qm, qn, gp, gq, qo int32
	var aZ, qp, gr, cv, gs, qq, qr, gt, qs, a0, qt, gu, cw, gv, qu, qv int32
	var gw, qw, qx, gx, qy, qz, gy, qA, qB, qC, gz, gA, qD, a1, qE, gB int32
	var cx, gC, qF, qG, gD, qH, a2, qI, gE, cy, gF, qJ, qK, gG, qL, qM int32
	var gH, qN, qO, gI, qP, qQ, qR, gJ, gK, gL, qS, gM, cz, a3, gN, qT int32
	var gO, cA, cB, qU, qV, gP, qW, a4, qX, gQ, cC, gR, qY, qZ, gS, q0 int32
	var q1, gT, q2, q3, gU, q4, gV, q5, gW, gX, q6, gY, gZ, g0, q7, q8 int32
	var g1, g2, q9, a5, ra, g3, cD, g4, rb, rc, g5, rd, a6, re, g6, cE int32
	var g7, v, rf, l, g8, rg, cF, g9, ha, hb, hc, rh, ri, rj, rk, hd int32
	var rl, rm, cG, cH, he, hf, hg, rn, ro, rp, a7, hh, rq, a8, rr, hi int32
	var cI, hj, rs, rt, hk, ru, a9, rv, hl, cJ, hm, rw, rx, hn, ry, ho int32
	var rz, hp, hq, rA, rB, rC, hr, rD, rE, hs, ht, rF, hu, hv, hw, rG int32
	var rH, hx, hy, rI, ba, rJ, hz, cK, hA, rK, rL, hB, rM, bb, rN, hC int32
	var cL, hD, w, rO, n, hE, rP, cM, hF, hG, hH, hI, rQ, rR, rS, rT int32
	var hJ, rU, rV, cN, cO, hK, hL, hM, rW, rX, rY, bc, hN, rZ, bd, r0 int32
	var hO, cP, hP, r1, r2, hQ, r3, be, r4, hR, cQ, hS, r5, r6, hT, r7 int32
	var hU, r8, hV, hW, r9, sa, sb, hX, sc, sd, se, sf, hY, sg, sh, hZ int32
	var si, h0, bf, h1, sj, sk, cR, sl, sm, sn, so, sp, sq, h2, sr, ss int32
	var h3, bg, st, h4, cS, h5, su, sv, h6, sw, sx, sy, h7, bh, h8, sz int32
	var sA, cT, sB, sC, sD, sE, sF, sG, h9, sH, sI, ia, ib, ic, id, cU int32
	var ad, ie, ig, ih, sJ, ae, ii, cV, ij, sK, ik, sL, il, sM, cW, sN int32
	var cX, sO, sP, sQ, sR, sS, im, sT, sU, cY, sV, cZ, in, io, c0, ip int32
	var sW, sX, iq, sY, bi, sZ, bj, ir, is, it, iu, iv, c1, iw, s0, ix int32
	var h, s1, af, iy, iz, iA, iB, G, iC, iD, s2, s3, iE, iF, c2, iG int32
	var iH, s4, s5, ag, iI, iJ, q, iK, c3, s6, s7, s8, s9, ta, tb, iL int32
	var tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, bk, to, iM, r int32
	var iN, iO, tp, c4, iP, iQ, iR, tq, iS, iT, iU, iV, iW, c5, tr, ts int32
	var tt, tu, ah, tv, tw, tx, iX, iY, ai, iZ, ty, bl, tz, bm, i0, i1 int32
	var i2, i3, i4, c6, i5, tA, i6, i, tB, aj, i7, i8, i9, ja, H, jb int32
	var jc, tC, tD, jd, je, c7, jf, jg, tE, tF, ak, jh, ji, s, jj, c8 int32
	var tG, tH, tI, tJ, tK, tL, jk, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, bn, tY, jl, t, jm, jn, tZ, c9, jo, jp, jq, t0, jr int32
	var js, jt, ju, jv, da, t1, t2, t3, t4, al, t5, t6, t7, jw, jx, am int32
	var jy, t8, t9, ua, jz, ub, jA, jB, uc, bo, ud, db, dc, jC, jD, ue int32
	var uf, jE, ug, jF, uh, bp, ui, jG, dd, jH, uj, uk, jI, ul, um, jJ int32
	var un, uo, de, up, uq, ur, us, I, ut, an, uu, uv, uw, ux, uy, uz int32
	var jK, uA, uB, uC, jL, uD, uE, jM, df, bq, uF, jN, dg, jO, uG, uH int32
	var jP, uI, uJ, dh, br, jQ, di, jR, jS, jT, uK, uL, dj, jU, bs, uM int32
	var jV, dk, jW, uN, uO, jX, uP, dl, uQ, bt, dm, uR, uS, jY, jZ, uT int32
	var dn, j0, uU, j1, bu, uV, uW, uX, uY, uZ, u0, bv, u1, j2, do, j3 int32
	var u2, u3, j4, u4, u5, u6, u7, u8, u9, k, e, dp, ao, va, j5, vb int32
	var j6, vc, j7, j8, vd, j9, ap, ka, ve, vf, vg, vh, vi, kb, kc, kd int32
	var vj, vk, ke, aq, kf, vl, bw, vm, kg, bx, kh, vn, vo, vp, vq, vr int32
	var dq, ki, ar, dr, vs, vt, vu, vv, u, by, kj, kk, vw, kl, vx, vy int32
	var vz, vA, bz, vB, ds, km, vC, vD, kn, vE, ko, kp, as, kq, vF, dt int32
	var vG, vH, vI, du, kr, ks, vJ, kt, ku, at, kv, vK, dv, vL, vM, vN int32
	var dw, kw, kx, vO, vP, ky, vQ, kz, vR, vS, vT, vU, vV, vW, bA, vX int32
	var vY, vZ, v0, v1, v2, v3, kA, v4, v5, kB, kC, v6, kD, kE, v7, bB int32
	var v8, dx, dy, kF, kG, v9, wa, kH, wb, kI, wc, bC, wd, kJ, dz, kK int32
	var we, wf, kL, wg, wh, kM, wi, wj, kN, wk, wl, kO, wm, kP, wn, wo int32
	var wp, wq, wr, ws, bD, wt, wu, kQ, wv, ww, wx, wy, kR, wz, wA, wB int32
	var wC, kS, wD, wE, wF, kT, kU, wG, bE, wH, kV, dA, kW, wI, wJ, kX int32
	var wK, bF, wL, kY, dB, kZ, wM, wN, k0, wO, wP, k1, wQ, wR, k2, au int32
	var k3, wS, dC, wT, wU, wV, wW, k4, k5, wX, wY, wZ, w0, w1, w2, k6 int32
	var w3, w4, J, k7, w5, w6, w7, w8, k8, w9, av, xa, xb, xc, xd, k9 int32
	var xe, aw, xf, la, xg, lb, xh, bG, xi, xj, xk, xl, xm, xn, xo, xp int32
	var lc, ld, ax, le, xq, dD, xr, xs, xt, dE, lf, lg, lh, ay, li, xu int32
	var dF, xv, xw, xx, dG, lj, c int32
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN int64
	var xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3 int64
	var x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj int64
	var yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv int64
	_, _, _, _, _, _, _ = lq, lu, pl, sn, sD, s8, tI
	dH = 0
	lk = m.G0
	b = lk - 608
	m.G0 = b
	dI = 16861844
	ll = m.G0
	f = ll - 112
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, uint32(x+788)))
	if uint32(dJ) <= uint32(f) {
		bH = dH
		goto F
	}
	if uint32(f) < uint32(dJ+-16384) {
		bH = dH
		goto F
	}
	lm = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if uint32(f) < uint32(lm) {
		goto bk
	}
	az = x + 44
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if dK != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	ln = *(*int32)(unsafe.Add(a, uint32(x+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dI
	lo = base.I32_div_s(ln-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = lo
	lp = *(*int32)(unsafe.Add(a, _consts[50]))
	lq = Fn4459(m, x, lp, 16832682, f+16)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = lr + -1
bl:
	bH = base.B2i32(dK == 0)
F:
	m.G0 = f + 112
	if bH == 0 {
		goto bm
	}
	c = 0
a:
	m.G0 = b + 608
	return c
bm:
	lv = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch lv + -1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	case 6:
		goto bt
	case 7:
		goto bu
	case 8:
		goto bv
	case 9:
		goto bw
	case 10:
		goto bx
	case 11:
		goto by
	case 12:
		goto bz
	case 13:
		goto bA
	case 14:
		goto bB
	case 15:
		goto bC
	case 16:
		goto bD
	case 17:
		goto bE
	case 18:
		goto bF
	case 19:
		goto bG
	case 20:
		goto bH
	case 21:
		goto bI
	case 22:
		goto bJ
	case 23:
		goto bK
	case 24:
		goto bL
	default:
	}
b:
	c = 1
	goto a
bk:
	ls = *(*int32)(unsafe.Add(a, uint32(x+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dI
	lt = base.I32_div_s(ls-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = lt
	dL = f + 32
	lu = Fn9512(m, dL, 80, 16832638, f)
	a = m.M
	Fn5245(m, 16868904, dL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	xa = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = xc
	xd = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = xd
	ys = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yt
	k9 = 0
	xe = Fn5531(m, l0, fA, 4, l1, b+144)
	a = m.M
	if xe == k9 {
		c = k9
		goto a
	}
	aw = 0
	xf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	la = xf + 60
	xg = int32(*(*uint16)(unsafe.Add(a, uint32(la))))
	if fz == 1 {
		goto bM
	}
	lb = aw
bN:
	xh = xg&65407 | lb
	*(*uint16)(unsafe.Add(a, uint32(la))) = uint16(xh)
	if fz != 1 {
		goto bO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xi = *(*int32)(unsafe.Add(a, uint32(bG+24)))
	xj = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	xk = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	xl = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = xl
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = xk
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = xj
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = xi
	xm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	yu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yv
	xn = Fn5532(m, l0, 19699668, 16, xm, b+128)
	a = m.M
	if xn == 0 {
		c = aw
		goto a
	}
bO:
	xo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xp = Fn5529(m, l0, xo)
	a = m.M
	if xp == 0 {
		c = aw
		goto a
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(ld+8)))
	if ax != 0 {
		goto bP
	}
	lf = 1
bQ:
	if lf == 0 {
		c = aw
		goto a
	}
	if av == 0 {
		goto b
	}
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	if ay != 0 {
		goto bR
	}
	lj = 1
bS:
	if lj == 0 {
		c = aw
		goto a
	}
	goto b
p:
	k7 = 8
	w5 = *(*int32)(unsafe.Add(a, uint32(l1+k7)))
	w6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6+k7)))
	w8 = Fn5548(m, l0, w5, w7+1)
	a = m.M
	if w8 != 0 {
		goto bT
	}
	c = 0
	goto a
f:
	k2 = 0
	au = 1
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k3 == k2 {
		J = au
		goto g
	}
	wS = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if wS != 0 {
		J = au
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	wT = *(*int32)(unsafe.Add(a, uint32(dC+16)))
	wU = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	wV = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	wW = Fn3447(m, k3, 16942986)
	a = m.M
	if wW == 0 {
		J = au
		goto g
	}
	k4 = l1 + 32
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if wV < k5 {
		goto bU
	}
	if k5 != wU {
		J = au
		goto g
	}
	wX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if wX <= wT {
		J = au
		goto g
	}
bU:
	wY = 0
	wZ = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, wZ, 16902054)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	w1 = *(*int32)(unsafe.Add(a, uint32(k4)))
	w2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	k6 = 1
	w3 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	w4 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4521(m, w0, w1, w2+k6, w3, w4+k6)
	a = m.M
	J = wY
g:
	if J != 0 {
		goto b
	}
	c = k2
	goto a
bx:
	kN = 32
	wk = *(*int32)(unsafe.Add(a, uint32(l0+kN)))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wk)+1)))
	if wl&kN == 0 {
		goto G
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wm = *(*int32)(unsafe.Add(a, uint32(kO+40)))
	if wm != 2 {
		goto G
	}
	kP = kO + 52
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	wo = wn | 2
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(wo)
G:
	wp = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = wp
	wq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ws
	yq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = yr
	bD = b + 320
	wt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(wt+52))))
	kQ = wu & 2
	if kQ != 0 {
		goto bV
	}
	wv = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, wv, 16855807)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(l0)))
	wx = *(*int32)(unsafe.Add(a, uint32(bD)))
	wy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	kR = 1
	wz = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn4521(m, ww, wx, wy+kR, wz, wA+kR)
	a = m.M
bV:
	if kQ != 0 {
		goto bW
	}
	c = 0
	goto a
bB:
	kx = 32
	vO = *(*int32)(unsafe.Add(a, uint32(l0+kx)))
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+1)))
	if vP&kx == 0 {
		goto H
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	vQ = *(*int32)(unsafe.Add(a, uint32(ky+40)))
	if vQ != 2 {
		goto H
	}
	kz = ky + 52
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	vS = vR | 2
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(vS)
H:
	vT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = vW
	yo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yp
	bA = b + 336
	vX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(vX+52))))
	if vY&2 != 0 {
		kB = 1
		goto bX
	}
	vZ = 0
	v0 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, v0, 16855842)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kA = 1
	v4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn4521(m, v1, v2, v3+kA, v4, v5+kA)
	a = m.M
	kB = vZ
bX:
	if kB == 0 {
		c = 0
		goto a
	}
	kC = 4
	v6 = *(*int32)(unsafe.Add(a, uint32(l0+kC)))
	kD = v6 + 60
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(kD))))
	v7 = kE | 2048
	*(*uint16)(unsafe.Add(a, uint32(kD))) = uint16(v7)
	bB = *(*int32)(unsafe.Add(a, uint32(l1+kC)))
	if bB == 0 {
		goto I
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if v8 < 1 {
		goto I
	}
	dx = 0
	dy = bB + 8
	kF = dx
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(dy)))
	v9 = *(*int32)(unsafe.Add(a, uint32(kG)))
	wa = Fn5529(m, l0, v9)
	a = m.M
	if wa == 0 {
		c = dx
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(kG+4)))
	if kH == 0 {
		goto bZ
	}
	wb = Fn5529(m, l0, kH)
	a = m.M
	if wb == 0 {
		c = dx
		goto a
	}
bZ:
	kI = kF + 1
	wc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if kI < wc {
		dy = dy + 4
		kF = kI
		goto bY
	}
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bC == 0 {
		goto J
	}
	wd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if wd < 1 {
		goto J
	}
	kJ = 0
	dz = bC + 8
	kK = kJ
b0:
	we = *(*int32)(unsafe.Add(a, uint32(dz)))
	wf = Fn5528(m, l0, we)
	a = m.M
	if wf == 0 {
		c = kJ
		goto a
	}
	kL = kK + 1
	wg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if kL < wg {
		dz = dz + 4
		kK = kL
		goto b0
	}
J:
	wh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kM = wh + 60
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(kM))))
	wj = wi&63487 | kE&2048
	*(*uint16)(unsafe.Add(a, uint32(kM))) = uint16(wj)
	goto b
bo:
	de = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	up = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	uq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	ur = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	us = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = us
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ur
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = uq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = up
	yg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yh
	I = b + 384
	ut = m.G0
	an = ut - 16
	m.G0 = an
	uu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(I)))
	switch int32(0) {
	case 0:
		goto b1
	case 1:
		goto b2
	default:
	}
K:
	uD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	yi = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(an))) = yj
	uE = Fn5532(m, l0, de, 2, uD, an)
	a = m.M
	jM = uE
b3:
	m.G0 = an + 16
	if jM == 0 {
		c = 0
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(df+24)))
	if bq == 0 {
		dh = df
		goto L
	}
	uF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uF < 1 {
		dh = df
		goto L
	}
	jN = 0
	dg = bq + 8
	jO = jN
b4:
	uG = *(*int32)(unsafe.Add(a, uint32(dg)))
	uH = Fn5529(m, l0, uG)
	a = m.M
	if uH == 0 {
		c = jN
		goto a
	}
	jP = jO + 1
	uI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if jP < uI {
		dg = dg + 4
		jO = jP
		goto b4
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dh = uJ
L:
	br = *(*int32)(unsafe.Add(a, uint32(dh+16)))
	if br == 0 {
		goto q
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if jQ < 1 {
		goto q
	}
	di = br + 8
	jR = 0
	jS = jQ
b5:
	jT = *(*int32)(unsafe.Add(a, uint32(di)))
	if jT == 0 {
		dj = jS
		goto M
	}
	uK = Fn5529(m, l0, jT)
	a = m.M
	if uK != 0 {
		goto b6
	}
	c = 0
	goto a
bA:
	jz = 4
	ub = *(*int32)(unsafe.Add(a, uint32(l0+jz)))
	jA = ub + 60
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(jA))))
	uc = jB | 2048
	*(*uint16)(unsafe.Add(a, uint32(jA))) = uint16(uc)
	bo = *(*int32)(unsafe.Add(a, uint32(l1+jz)))
	if bo == 0 {
		goto N
	}
	ud = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ud < 1 {
		goto N
	}
	db = 0
	dc = bo + 8
	jC = db
b7:
	jD = *(*int32)(unsafe.Add(a, uint32(dc)))
	ue = *(*int32)(unsafe.Add(a, uint32(jD)))
	uf = Fn5529(m, l0, ue)
	a = m.M
	if uf == 0 {
		c = db
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(jD+4)))
	if jE == 0 {
		goto b8
	}
	ug = Fn5529(m, l0, jE)
	a = m.M
	if ug == 0 {
		c = db
		goto a
	}
b8:
	jF = jC + 1
	uh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if jF < uh {
		dc = dc + 4
		jC = jF
		goto b7
	}
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bp == 0 {
		goto O
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ui < 1 {
		goto O
	}
	jG = 0
	dd = bp + 8
	jH = jG
b9:
	uj = *(*int32)(unsafe.Add(a, uint32(dd)))
	uk = Fn5528(m, l0, uj)
	a = m.M
	if uk == 0 {
		c = jG
		goto a
	}
	jI = jH + 1
	ul = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jI < ul {
		dd = dd + 4
		jH = jI
		goto b9
	}
O:
	um = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jJ = um + 60
	un = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
	uo = un&63487 | jB&2048
	*(*uint16)(unsafe.Add(a, uint32(jJ))) = uint16(uo)
	goto b
bL:
	t9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ua = Fn5529(m, l0, t9)
	a = m.M
	if ua != 0 {
		goto b
	}
	c = 0
	goto a
bK:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bl == 0 {
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if tz < 1 {
		goto b
	}
	bm = 0
	i0 = l0 + 4
	i1 = l1 + 36
	i2 = l1 + 44
	i3 = l1 + 32
	i4 = l1 + 40
	c6 = bl + 8
	i5 = bm
ca:
	tA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i = *(*int32)(unsafe.Add(a, uint32(c6)))
	tB = m.G0
	aj = tB - 16
	m.G0 = aj
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+36)))
	if i7 == 0 {
		goto P
	}
	i8 = Fn2687(m, i7, i)
	a = m.M
	if i8 < 0 {
		goto Q
	}
	if i8 != 0 {
		goto P
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i9 {
		H = i
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i9 + 1
	H = i
R:
	jb = 0
	jc = 12
	tC = *(*int32)(unsafe.Add(a, uint32(i6+jc)))
	tD = Fn1954(m, tC, H, aj+jc)
	a = m.M
	if tD < jb {
		goto S
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if jd == 0 {
		ak = jb
		goto T
	}
	je = Fn1790(m, jd)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jf {
		goto U
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jg
	if jg != 0 {
		goto U
	}
	Fn2323(m, c7)
	a = m.M
U:
	if -1 < je {
		ak = je
		goto T
	}
	tE = Fn4469(m)
	a = m.M
	if tE != 0 {
		goto S
	}
	tF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, tF, 16868393)
	a = m.M
S:
	ak = -1
T:
	jh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jh {
		s = ak
		goto r
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ji
	if ji != 0 {
		s = ak
		goto r
	}
	Fn2323(m, H)
	a = m.M
	s = ak
r:
	m.G0 = aj + 16
	if s < 0 {
		c = bm
		goto a
	}
	if s&278 == 0 {
		goto cb
	}
	if s&4 == 0 {
		goto cc
	}
	c8 = 16870649
V:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i
	tG = 0
	tH = *(*int32)(unsafe.Add(a, _consts[51]))
	tI = Fn4454(m, tH, c8, b+304)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	tK = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	tL = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	jk = 1
	tM = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	tN = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, tJ, tK, tL+jk, tM, tN+jk)
	a = m.M
	c = tG
	goto a
bJ:
	bi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bi == 0 {
		goto b
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if sZ < 1 {
		goto b
	}
	bj = 0
	ir = l0 + 4
	is = l1 + 36
	it = l1 + 44
	iu = l1 + 32
	iv = l1 + 40
	c1 = bi + 8
	iw = bj
cd:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ix = *(*int32)(unsafe.Add(a, uint32(ir)))
	h = *(*int32)(unsafe.Add(a, uint32(c1)))
	s1 = m.G0
	af = s1 - 16
	m.G0 = af
	iy = *(*int32)(unsafe.Add(a, uint32(ix+36)))
	if iy == 0 {
		goto W
	}
	iz = Fn2687(m, iy, h)
	a = m.M
	if iz < 0 {
		goto X
	}
	if iz != 0 {
		goto W
	}
	iA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iA {
		G = h
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iA + 1
	G = h
Y:
	iC = 0
	iD = 12
	s2 = *(*int32)(unsafe.Add(a, uint32(ix+iD)))
	s3 = Fn1954(m, s2, G, af+iD)
	a = m.M
	if s3 < iC {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if iE == 0 {
		ag = iC
		goto aa
	}
	iF = Fn1790(m, iE)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iG {
		goto ab
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iH
	if iH != 0 {
		goto ab
	}
	Fn2323(m, c2)
	a = m.M
ab:
	if -1 < iF {
		ag = iF
		goto aa
	}
	s4 = Fn4469(m)
	a = m.M
	if s4 != 0 {
		goto Z
	}
	s5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, s5, 16868393)
	a = m.M
Z:
	ag = -1
aa:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		q = ag
		goto s
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		q = ag
		goto s
	}
	Fn2323(m, G)
	a = m.M
	q = ag
s:
	m.G0 = af + 16
	if q < 0 {
		c = bj
		goto a
	}
	if q&278 == 0 {
		goto ce
	}
	if q&4 == 0 {
		goto cf
	}
	c3 = 16870817
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	s6 = 0
	s7 = *(*int32)(unsafe.Add(a, _consts[51]))
	s8 = Fn4454(m, s7, c3, b+256)
	a = m.M
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ta = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	tb = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	iL = 1
	tc = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	td = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, s9, ta, tb+iL, tc, td+iL)
	a = m.M
	c = s6
	goto a
bI:
	sx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if sx == 0 {
		goto cg
	}
	sy = m.G0
	h7 = 16
	bh = sy - h7
	m.G0 = bh
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(h8+61))))
	if sz&h7 == 0 {
		goto ch
	}
	cT = 16813355
ad:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 16786112
	sB = 0
	sC = *(*int32)(unsafe.Add(a, _consts[51]))
	sD = Fn4454(m, sC, cT, bh)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(l0)))
	sF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h9 = 1
	sH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	sI = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4521(m, sE, sF, sG+h9, sH, sI+h9)
	a = m.M
	ia = sB
ci:
	m.G0 = bh + 16
	if ia != 0 {
		goto cj
	}
	c = 0
	goto a
bH:
	sh = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if sh == 0 {
		goto ck
	}
	hZ = 0
	si = m.G0
	h0 = 16
	bf = si - h0
	m.G0 = bf
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(h1+61))))
	if sj&h0 == hZ {
		goto cl
	}
	cR = 16813355
ae:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 16786121
	sl = 0
	sm = *(*int32)(unsafe.Add(a, _consts[51]))
	sn = Fn4454(m, sm, cR, bf)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(l0)))
	sp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h2 = 1
	sr = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	ss = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4521(m, so, sp, sq+h2, sr, ss+h2)
	a = m.M
	h3 = sl
cm:
	m.G0 = bf + 16
	if h3 == 0 {
		c = hZ
		goto a
	}
ck:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bg == 0 {
		goto b
	}
	st = *(*int32)(unsafe.Add(a, uint32(bg)))
	if st < 1 {
		goto b
	}
	h4 = 0
	cS = bg + 8
	h5 = h4
cn:
	su = *(*int32)(unsafe.Add(a, uint32(cS)))
	sv = Fn5544(m, l0, su)
	a = m.M
	if sv == 0 {
		c = h4
		goto a
	}
	h6 = h5 + 1
	sw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if sw <= h6 {
		goto b
	}
	cS = cS + 4
	h5 = h6
	goto cn
bG:
	se = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	sf = Fn5529(m, l0, se)
	a = m.M
	if sf != 0 {
		goto co
	}
	c = 0
	goto a
bF:
	hs = 4
	ht = l0 + hs
	rF = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = 60
	hv = rF + hu
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	rG = hw | 2048
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(rG)
	rH = *(*int32)(unsafe.Add(a, uint32(ht)))
	hx = rH + hu
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	rI = hy | 4096
	*(*uint16)(unsafe.Add(a, uint32(hx))) = uint16(rI)
	ba = *(*int32)(unsafe.Add(a, uint32(l1+hs)))
	if ba == 0 {
		goto af
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if rJ < 1 {
		goto af
	}
	hz = 0
	cK = ba + 8
	hA = hz
cp:
	rK = *(*int32)(unsafe.Add(a, uint32(cK)))
	rL = Fn5528(m, l0, rK)
	a = m.M
	if rL == 0 {
		c = hz
		goto a
	}
	hB = hA + 1
	rM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hB < rM {
		cK = cK + 4
		hA = hB
		goto cp
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bb == 0 {
		goto ag
	}
	rN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if rN < 1 {
		goto ag
	}
	hC = 0
	cL = bb + 8
	hD = hC
cq:
	w = *(*int32)(unsafe.Add(a, uint32(cL)))
	rO = m.G0
	n = rO - 32
	m.G0 = n
	hE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if hE == 0 {
		goto cr
	}
	rP = Fn5529(m, l0, hE)
	a = m.M
	if rP == 0 {
		goto t
	}
cr:
	cM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cM == 0 {
		goto ah
	}
	hF = *(*int32)(unsafe.Add(a, uint32(w+16)))
	hG = *(*int32)(unsafe.Add(a, uint32(w+24)))
	hH = *(*int32)(unsafe.Add(a, uint32(w+20)))
	hI = *(*int32)(unsafe.Add(a, uint32(w+28)))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = hI
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = hH
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = hG
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hF
	rQ = Fn3447(m, cM, 16942755)
	a = m.M
	if rQ == 0 {
		goto cs
	}
	rR = 0
	rS = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, rS, 16942714)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = 1
	Fn4521(m, rT, hF, hH+hJ, hG, hI+hJ)
	a = m.M
	bc = rR
u:
	m.G0 = n + 32
	if bc == 0 {
		c = hC
		goto a
	}
	hN = hD + 1
	rZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if hN < rZ {
		cL = cL + 4
		hD = hN
		goto cq
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bd == 0 {
		goto ai
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if r0 < 1 {
		goto ai
	}
	hO = 0
	cP = bd + 8
	hP = hO
ct:
	r1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	r2 = Fn5528(m, l0, r1)
	a = m.M
	if r2 == 0 {
		c = hO
		goto a
	}
	hQ = hP + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if hQ < r3 {
		cP = cP + 4
		hP = hQ
		goto ct
	}
ai:
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be == 0 {
		goto aj
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if r4 < 1 {
		goto aj
	}
	hR = 0
	cQ = be + 8
	hS = hR
cu:
	r5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	r6 = Fn5528(m, l0, r5)
	a = m.M
	if r6 == 0 {
		c = hR
		goto a
	}
	hT = hS + 1
	r7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if hT < r7 {
		cQ = cQ + 4
		hS = hT
		goto cu
	}
aj:
	hU = l0 + 4
	r8 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = 60
	hW = r8 + hV
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	sa = r9&61439 | hy&4096
	*(*uint16)(unsafe.Add(a, uint32(hW))) = uint16(sa)
	sb = *(*int32)(unsafe.Add(a, uint32(hU)))
	hX = sb + hV
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
	sd = sc&63487 | hw&2048
	*(*uint16)(unsafe.Add(a, uint32(hX))) = uint16(sd)
	goto b
bE:
	gW = 4
	gX = l0 + gW
	q6 = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = 60
	gZ = q6 + gY
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(gZ))))
	q7 = g0 | 2048
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(q7)
	q8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	g1 = q8 + gY
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(g1))))
	q9 = g2 | 4096
	*(*uint16)(unsafe.Add(a, uint32(g1))) = uint16(q9)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+gW)))
	if a5 == 0 {
		goto ak
	}
	ra = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ra < 1 {
		goto ak
	}
	g3 = 0
	cD = a5 + 8
	g4 = g3
cv:
	rb = *(*int32)(unsafe.Add(a, uint32(cD)))
	rc = Fn5528(m, l0, rb)
	a = m.M
	if rc == 0 {
		c = g3
		goto a
	}
	g5 = g4 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if g5 < rd {
		cD = cD + 4
		g4 = g5
		goto cv
	}
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a6 == 0 {
		goto al
	}
	re = *(*int32)(unsafe.Add(a, uint32(a6)))
	if re < 1 {
		goto al
	}
	g6 = 0
	cE = a6 + 8
	g7 = g6
cw:
	v = *(*int32)(unsafe.Add(a, uint32(cE)))
	rf = m.G0
	l = rf - 32
	m.G0 = l
	g8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if g8 == 0 {
		goto cx
	}
	rg = Fn5529(m, l0, g8)
	a = m.M
	if rg == 0 {
		goto v
	}
cx:
	cF = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cF == 0 {
		goto am
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ha = *(*int32)(unsafe.Add(a, uint32(v+24)))
	hb = *(*int32)(unsafe.Add(a, uint32(v+20)))
	hc = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = hc
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ha
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g9
	rh = Fn3447(m, cF, 16942755)
	a = m.M
	if rh == 0 {
		goto cy
	}
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, rj, 16942714)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(l0)))
	hd = 1
	Fn4521(m, rk, g9, hb+hd, ha, hc+hd)
	a = m.M
	a7 = ri
w:
	m.G0 = l + 32
	if a7 == 0 {
		c = g6
		goto a
	}
	hh = g7 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hh < rq {
		cE = cE + 4
		g7 = hh
		goto cw
	}
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a8 == 0 {
		goto an
	}
	rr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if rr < 1 {
		goto an
	}
	hi = 0
	cI = a8 + 8
	hj = hi
cz:
	rs = *(*int32)(unsafe.Add(a, uint32(cI)))
	rt = Fn5528(m, l0, rs)
	a = m.M
	if rt == 0 {
		c = hi
		goto a
	}
	hk = hj + 1
	ru = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hk < ru {
		cI = cI + 4
		hj = hk
		goto cz
	}
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if a9 == 0 {
		goto ao
	}
	rv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if rv < 1 {
		goto ao
	}
	hl = 0
	cJ = a9 + 8
	hm = hl
cA:
	rw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	rx = Fn5528(m, l0, rw)
	a = m.M
	if rx == 0 {
		c = hl
		goto a
	}
	hn = hm + 1
	ry = *(*int32)(unsafe.Add(a, uint32(a9)))
	if hn < ry {
		cJ = cJ + 4
		hm = hn
		goto cA
	}
ao:
	ho = l0 + 4
	rz = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = 60
	hq = rz + hp
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(hq))))
	rB = rA&61439 | g2&4096
	*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(ho)))
	hr = rC + hp
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(hr))))
	rE = rD&63487 | g0&2048
	*(*uint16)(unsafe.Add(a, uint32(hr))) = uint16(rE)
	goto b
bD:
	gU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if gU == 0 {
		goto b
	}
	q4 = Fn5529(m, l0, gU)
	a = m.M
	if q4 != 0 {
		goto cB
	}
	c = 0
	goto a
bC:
	gI = 0
	qP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qQ = Fn5529(m, l0, qP)
	a = m.M
	if qQ == gI {
		c = gI
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gJ = qR + 60
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	gL = 2048
	qS = gK | gL
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(qS)
	gM = 8
	cz = *(*int32)(unsafe.Add(a, uint32(l1+gM)))
	a3 = 0
cC:
	gN = 0
	if cz == gN {
		gO = gN
		goto cD
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cz)))
	gO = qT
cD:
	if gO <= a3 {
		goto cE
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(cz+gM+a3<<2)))
	qU = *(*int32)(unsafe.Add(a, uint32(cB)))
	qV = Fn5541(m, l0, qU)
	a = m.M
	if qV == cA {
		c = cA
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if gP == 0 {
		goto cF
	}
	qW = Fn5529(m, l0, gP)
	a = m.M
	if qW == 0 {
		c = cA
		goto a
	}
cF:
	a4 = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	if a4 == 0 {
		goto ap
	}
	qX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if qX < 1 {
		goto ap
	}
	gQ = 0
	cC = a4 + 8
	gR = gQ
cG:
	qY = *(*int32)(unsafe.Add(a, uint32(cC)))
	qZ = Fn5528(m, l0, qY)
	a = m.M
	if qZ == 0 {
		c = gQ
		goto a
	}
	gS = gR + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gS < q0 {
		cC = cC + 4
		gR = gS
		goto cG
	}
ap:
	a3 = a3 + 1
	goto cC
bz:
	gy = 0
	qA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qB = Fn5529(m, l0, qA)
	a = m.M
	if qB == gy {
		c = gy
		goto a
	}
	qC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gz = qC + 60
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gz))))
	qD = gA | 2048
	*(*uint16)(unsafe.Add(a, uint32(gz))) = uint16(qD)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a1 == 0 {
		goto aq
	}
	qE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if qE < 1 {
		goto aq
	}
	gB = 0
	cx = a1 + 8
	gC = gB
cH:
	qF = *(*int32)(unsafe.Add(a, uint32(cx)))
	qG = Fn5528(m, l0, qF)
	a = m.M
	if qG == 0 {
		c = gB
		goto a
	}
	gD = gC + 1
	qH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if gD < qH {
		cx = cx + 4
		gC = gD
		goto cH
	}
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a2 == 0 {
		goto ar
	}
	qI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if qI < 1 {
		goto ar
	}
	gE = 0
	cy = a2 + 8
	gF = gE
cI:
	qJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	qK = Fn5528(m, l0, qJ)
	a = m.M
	if qK == 0 {
		c = gE
		goto a
	}
	gG = gF + 1
	qL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gG < qL {
		cy = cy + 4
		gF = gG
		goto cI
	}
ar:
	qM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gH = qM + 60
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(gH))))
	qO = qN&63487 | gA&2048
	*(*uint16)(unsafe.Add(a, uint32(gH))) = uint16(qO)
	goto b
by:
	gn = 0
	ql = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	qm = Fn5529(m, l0, ql)
	a = m.M
	if qm == gn {
		c = gn
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gp = qn + 60
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	qo = gq | 2048
	*(*uint16)(unsafe.Add(a, uint32(gp))) = uint16(qo)
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aZ == 0 {
		goto as
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if qp < 1 {
		goto as
	}
	gr = 0
	cv = aZ + 8
	gs = gr
cJ:
	qq = *(*int32)(unsafe.Add(a, uint32(cv)))
	qr = Fn5528(m, l0, qq)
	a = m.M
	if qr == 0 {
		c = gr
		goto a
	}
	gt = gs + 1
	qs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if gt < qs {
		cv = cv + 4
		gs = gt
		goto cJ
	}
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if a0 == 0 {
		goto at
	}
	qt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if qt < 1 {
		goto at
	}
	gu = 0
	cw = a0 + 8
	gv = gu
cK:
	qu = *(*int32)(unsafe.Add(a, uint32(cw)))
	qv = Fn5528(m, l0, qu)
	a = m.M
	if qv == 0 {
		c = gu
		goto a
	}
	gw = gv + 1
	qw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gw < qw {
		cw = cw + 4
		gv = gw
		goto cK
	}
at:
	qx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gx = qx + 60
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	qz = qy&63487 | gq&2048
	*(*uint16)(unsafe.Add(a, uint32(gx))) = uint16(qz)
	goto b
bw:
	p4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p5 = Fn5529(m, l0, p4)
	a = m.M
	if p5 != 0 {
		goto cL
	}
	c = 0
	goto a
bu:
	p0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p1 = Fn5529(m, l0, p0)
	a = m.M
	if p1 != 0 {
		goto cM
	}
	c = 0
	goto a
bv:
	cp = 4
	fQ = l0 + cp
	o4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = o4 + 52
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	o6 = o5 | cp
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(o6)
	g = *(*int32)(unsafe.Add(a, uint32(l1+cp)))
	o7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if o7 != 26 {
		goto cN
	}
	aW = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o9 = m.G0
	Z = o9 - 16
	m.G0 = Z
	fT = *(*int32)(unsafe.Add(a, uint32(fS+36)))
	if fT == aW {
		goto au
	}
	fU = Fn2687(m, fT, B)
	a = m.M
	if fU < 0 {
		goto av
	}
	if fU != 0 {
		goto au
	}
	fV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fV {
		C = B
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fV + 1
	C = B
aw:
	fX = 0
	fY = 12
	pa = *(*int32)(unsafe.Add(a, uint32(fS+fY)))
	pb = Fn1954(m, pa, C, Z+fY)
	a = m.M
	if pb < fX {
		goto ax
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if fZ == 0 {
		aa = fX
		goto ay
	}
	f0 = Fn1790(m, fZ)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f2
	if f2 != 0 {
		goto az
	}
	Fn2323(m, cq)
	a = m.M
az:
	if -1 < f0 {
		aa = f0
		goto ay
	}
	pc = Fn4469(m)
	a = m.M
	if pc != 0 {
		goto ax
	}
	pd = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, pd, 16868393)
	a = m.M
ax:
	aa = -1
ay:
	f3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f3 {
		D = aa
		goto x
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f4
	if f4 != 0 {
		D = aa
		goto x
	}
	Fn2323(m, C)
	a = m.M
	D = aa
x:
	m.G0 = Z + 16
	if D < 0 {
		c = aW
		goto a
	}
	if D&9 == 0 {
		goto y
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+12)))
	pg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if pf == pg {
		goto y
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ph == 0 {
		goto y
	}
	pi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pi
	pj = 0
	pk = *(*int32)(unsafe.Add(a, _consts[51]))
	if D&1 != 0 {
		goto cO
	}
	f5 = 16870611
cP:
	pl = Fn4454(m, pk, f5, b+208)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(l0)))
	pn = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	po = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f6 = 1
	pp = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	pq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, pm, pn, po+f6, pp, pq+f6)
	a = m.M
	c = pj
	goto a
bs:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aV == 0 {
		goto aA
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oY < 1 {
		goto aA
	}
	fN = 0
	co = aV + 8
	fO = fN
cQ:
	oZ = *(*int32)(unsafe.Add(a, uint32(co)))
	o0 = Fn5529(m, l0, oZ)
	a = m.M
	if o0 == 0 {
		c = fN
		goto a
	}
	fP = fO + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fP < o1 {
		co = co + 4
		fO = fP
		goto cQ
	}
aA:
	o2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o3 = Fn5529(m, l0, o2)
	a = m.M
	if o3 != 0 {
		goto b
	}
	c = 0
	goto a
br:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aU == 0 {
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if oU < 1 {
		goto b
	}
	fK = 0
	cn = aU + 8
	fL = fK
cR:
	oV = *(*int32)(unsafe.Add(a, uint32(cn)))
	oW = Fn5529(m, l0, oV)
	a = m.M
	if oW == 0 {
		c = fK
		goto a
	}
	fM = fL + 1
	oX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if oX <= fM {
		goto b
	}
	cn = cn + 4
	fL = fM
	goto cR
bq:
	fG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fG == 0 {
		goto b
	}
	fH = 0
	oQ = Fn5529(m, l0, fG)
	a = m.M
	if oQ == fH {
		c = fH
		goto a
	}
	fI = 4
	oR = *(*int32)(unsafe.Add(a, uint32(l0+fI)))
	fJ = oR + 60
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	oT = oS | fI
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(oT)
	goto b
bt:
	fw = 0
	fx = l1 + 4
	oB = *(*int32)(unsafe.Add(a, uint32(fx)))
	oC = Fn5529(m, l0, oB)
	a = m.M
	if oC == fw {
		c = fw
		goto a
	}
	fy = 4
	oD = *(*int32)(unsafe.Add(a, uint32(l0+fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(oD+40)))
	oE = *(*int32)(unsafe.Add(a, uint32(fx)))
	fA = *(*int32)(unsafe.Add(a, uint32(oE+fy)))
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cl == ck {
		av = ck
		goto e
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oF < 1 {
		av = ck
		goto e
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(l1)))
	xU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = xV
	aS = 0
	oL = Fn5534(m, l0, fA, cl, aS, aS, oK, b+160)
	a = m.M
	if oL == aS {
		c = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aT != 0 {
		goto cS
	}
	av = 1
	goto e
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	mV = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	mW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	mX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = mW
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = mU
	xG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = xH
	z = b + 112
	mY = m.G0
	S = mY - 16
	m.G0 = S
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(z)))
	switch int32(0) {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
aB:
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xI = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(S))) = xJ
	m9 = Fn5532(m, l0, b1, 2, m8, S)
	a = m.M
	eB = m9
cV:
	m.G0 = S + 16
	if eB != 0 {
		goto cW
	}
	c = 0
	goto a
bn:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	lw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	lx = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	dM = 32
	ly = *(*int32)(unsafe.Add(a, uint32(l1+dM)))
	lz = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = lw
	xy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xz
	y = b + dM
	lA = m.G0
	K = lA - 16
	m.G0 = K
	lB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(y)))
	switch int32(0) {
	case 0:
		goto cX
	case 1:
		goto cY
	default:
	}
aC:
	lK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(K))) = xB
	lL = Fn5532(m, l0, bI, 2, lK, K)
	a = m.M
	dP = lL
cZ:
	m.G0 = K + 16
	if dP == 0 {
		c = 0
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	if aA == 0 {
		bL = bJ
		goto aD
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lM < 1 {
		bL = bJ
		goto aD
	}
	dQ = 0
	bK = aA + 8
	dR = dQ
c0:
	lN = *(*int32)(unsafe.Add(a, uint32(bK)))
	lO = Fn5529(m, l0, lN)
	a = m.M
	if lO == 0 {
		c = dQ
		goto a
	}
	dS = dR + 1
	lP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dS < lP {
		bK = bK + 4
		dR = dS
		goto c0
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bL = lQ
aD:
	aB = *(*int32)(unsafe.Add(a, uint32(bL+16)))
	if aB == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dT < 1 {
		goto z
	}
	bM = aB + 8
	dU = 0
	dV = dT
c1:
	dW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if dW == 0 {
		bN = dV
		goto aE
	}
	lR = Fn5529(m, l0, dW)
	a = m.M
	if lR != 0 {
		goto c2
	}
	c = 0
	goto a
aF:
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, lI, dN)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = 1
	Fn4521(m, lJ, lE, lC+dO, lD, lB+dO)
	a = m.M
	dP = lH
	goto cZ
cY:
	lG = Fn3447(m, bI, 16942755)
	a = m.M
	if lG == 0 {
		goto aC
	}
	dN = 16942741
	goto aF
cX:
	lF = Fn3447(m, bI, 16942755)
	a = m.M
	if lF == 0 {
		goto aC
	}
	dN = 16942714
	goto aF
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aC == 0 {
		goto aG
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lT < 1 {
		goto aG
	}
	dY = 0
	bO = aC + 8
	dZ = dY
c3:
	lU = *(*int32)(unsafe.Add(a, uint32(bO)))
	lV = Fn5529(m, l0, lU)
	a = m.M
	if lV == 0 {
		c = dY
		goto a
	}
	d0 = dZ + 1
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d0 < lW {
		bO = bO + 4
		dZ = d0
		goto c3
	}
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bP == 0 {
		goto h
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if lX < 1 {
		goto h
	}
	aD = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	lY = *(*int32)(unsafe.Add(a, uint32(bQ+24)))
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	if d1 == aD {
		aE = aD
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 < 1 {
		aE = 0
		goto A
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	bR = l2 + 8
	d3 = d2
c4:
	l3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if l3 != 0 {
		goto c5
	}
	d4 = d3 + -1
	if d4 != 0 {
		bR = bR + 4
		d3 = d4
		goto c4
	}
	aE = 0
A:
	l4 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	xC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = xD
	l9 = Fn5534(m, l0, lZ, bP, base.B2i32(lY != aD), aE, l8, b+16)
	a = m.M
	if l9 == 0 {
		c = aD
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aF == 0 {
		goto h
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ma < 1 {
		goto h
	}
	d5 = 0
	bS = aF + 8
	d6 = d5
c6:
	mb = *(*int32)(unsafe.Add(a, uint32(bS)))
	mc = Fn5535(m, l0, mb)
	a = m.M
	if mc == 0 {
		c = d5
		goto a
	}
	d7 = d6 + 1
	md = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d7 < md {
		bS = bS + 4
		d6 = d7
		goto c6
	}
h:
	me = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	xE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = xF
	j = 0
	d = Fn5526(m, l0, mi, j, l1, b)
	a = m.M
	if d == j {
		c = j
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	L = 0
	if bT == L {
		N = L
		goto i
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if mj == 0 {
		N = L
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	mk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if mk != 25 {
		N = L
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	ml = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ml != 22 {
		N = L
		goto i
	}
	ea = 4
	eb = *(*int32)(unsafe.Add(a, uint32(d9+ea)))
	mm = *(*int32)(unsafe.Add(a, uint32(eb+ea)))
	if mm == 19646544 {
		goto c7
	}
	ec = 0
c8:
	N = ec
i:
	if N == 0 {
		goto c9
	}
	ed = d + 60
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	mo = mn | 256
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(mo)
c9:
	mp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	mq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	mr = Fn5536(m, l0, l1, mp, mq, d)
	a = m.M
	if mr != 0 {
		goto da
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		c = j
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	if ef != 0 {
		c = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = j
	goto a
aE:
	dX = dU + 1
	if dX < bN {
		bM = bM + 4
		dU = dX
		dV = bN
		goto c1
	}
	goto z
c2:
	lS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bN = lS
	goto aE
c5:
	aE = 1
	goto A
c7:
	ec = eb
	goto c8
da:
	eg = 0
	ms = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mt = Fn1701(m, ms, d)
	a = m.M
	if mt < eg {
		p = eg
		goto c
	}
	eh = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(eh)))
	if O == 0 {
		goto B
	}
	ei = 64
	mu = *(*int32)(unsafe.Add(a, uint32(O+ei)))
	*(*int32)(unsafe.Add(a, uint32(d+ei))) = mu
	aG = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if aG == 0 {
		goto B
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if mv == 1 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ej {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej + 1
db:
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aG
B:
	*(*int32)(unsafe.Add(a, uint32(eh))) = d
	aH = 1
	ek = *(*int32)(unsafe.Add(a, uint32(d+40)))
	mw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+3)))
	if mx&aH == 0 {
		goto dc
	}
	if ek == 3 {
		p = aH
		goto c
	}
dc:
	if ek != 2 {
		goto dd
	}
	my = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = my
dd:
	if O == 0 {
		p = aH
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(O+28)))
	mA = Fn1701(m, mz, d)
	a = m.M
	if -1 < mA {
		p = aH
		goto c
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bU
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = *(*int32)(unsafe.Add(a, uint32(el+8)))
	if P == bU {
		p = bU
		goto c
	}
	bV = 0
	mB = Fn1707(m, el, P+-1, P, bV)
	a = m.M
	if P == 1 {
		p = bV
		goto c
	}
	if mB < 0 {
		p = bV
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC+12)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD+P<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mE
	p = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto de
	}
	if 1073741823 < aI {
		c = j
		goto a
	}
	em = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		c = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = j
	goto a
de:
	if 1073741823 < aI {
		goto aH
	}
	en = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto aH
	}
	Fn2323(m, d)
	a = m.M
aH:
	mF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	mG = Fn5537(m, l0, mF)
	a = m.M
	if mG == 0 {
		c = j
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aJ == 0 {
		goto aI
	}
	mH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if mH < 1 {
		goto aI
	}
	bW = aJ + 8
	eo = 0
df:
	mI = *(*int32)(unsafe.Add(a, uint32(bW)))
	mJ = Fn5528(m, l0, mI)
	a = m.M
	if mJ == 0 {
		goto dg
	}
	ep = eo + 1
	mK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(mK <= ep) {
		bW = bW + 4
		eo = ep
		goto df
	}
aI:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(er+8)))
	if Q != 0 {
		goto dh
	}
	et = 1
di:
	if et == 0 {
		c = j
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if eu == 0 {
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if mP < 1 {
		goto b
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(ew+8)))
	if R != 0 {
		goto dj
	}
	ey = 1
dk:
	if ey != 0 {
		goto b
	}
	c = j
	goto a
dg:
	c = 0
	goto a
dh:
	es = 0
	mL = Fn1707(m, er, Q+-1, Q, es)
	a = m.M
	if mL < es {
		bY = eq
		goto aJ
	}
	bX = 1
	if Q == bX {
		bY = bX
		goto aJ
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+12)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN+Q<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mO
	bY = bX
aJ:
	et = bY
	goto di
dj:
	ex = 0
	mQ = Fn1707(m, ew, R+-1, R, ex)
	a = m.M
	if mQ < ex {
		b0 = ev
		goto aK
	}
	bZ = 1
	if R == bZ {
		b0 = bZ
		goto aK
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+12)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS+R<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = mT
	b0 = bZ
aK:
	ey = b0
	goto dk
cW:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if aK == 0 {
		goto aL
	}
	na = *(*int32)(unsafe.Add(a, uint32(aK)))
	if na < 1 {
		goto aL
	}
	eC = 0
	b2 = aK + 8
	eD = eC
dl:
	nb = *(*int32)(unsafe.Add(a, uint32(b2)))
	nc = Fn5529(m, l0, nb)
	a = m.M
	if nc == 0 {
		c = eC
		goto a
	}
	eE = eD + 1
	nd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eE < nd {
		b2 = b2 + 4
		eD = eE
		goto dl
	}
aL:
	ne = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if b3 == 0 {
		goto j
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if nf < 1 {
		goto j
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = nj
	eF = l1 + 4
	nk = *(*int32)(unsafe.Add(a, uint32(eF)))
	nl = *(*int32)(unsafe.Add(a, uint32(l1)))
	xK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xL
	aL = 0
	nm = Fn5534(m, l0, nk, b3, aL, aL, nl, b+96)
	a = m.M
	if nm == aL {
		c = aL
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = nn
	aM = 0
	o = Fn2863(m, 19634640, aM)
	a = m.M
	if o == aM {
		b5 = aM
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+3836)))
	eI = eH + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b4 = o + -8
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b4
	eK = o + -4
	no = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eJ | no&3
	eL = eG + 3824
	np = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = np + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH
	*(*int32)(unsafe.Add(a, uint32(eI))) = b4
	b5 = o
dm:
	nq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(nq+36))) = b5
	if b5 == 0 {
		c = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aN == 0 {
		goto j
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if nr < 1 {
		goto j
	}
	eM = 0
	b6 = aN + 8
	eN = eM
dn:
	ns = *(*int32)(unsafe.Add(a, uint32(b6)))
	nt = Fn5535(m, l0, ns)
	a = m.M
	if nt == 0 {
		c = eM
		goto a
	}
	eO = eN + 1
	nu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eO < nu {
		b6 = b6 + 4
		eN = eO
		goto dn
	}
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aO == 0 {
		goto aM
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if nv < 1 {
		goto aM
	}
	eP = 0
	b7 = aO + 8
	eQ = eP
do:
	nw = *(*int32)(unsafe.Add(a, uint32(b7)))
	nx = Fn5529(m, l0, nw)
	a = m.M
	if nx == 0 {
		c = eP
		goto a
	}
	eR = eQ + 1
	ny = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eR < ny {
		b7 = b7 + 4
		eQ = eR
		goto do
	}
aM:
	eS = l1 + 12
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if aP != 0 {
		goto dp
	}
	e1 = 1
dq:
	if e1 != 0 {
		goto dr
	}
	c = 0
	goto a
aN:
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, m6, ez)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = 1
	Fn4521(m, m7, m2, m0+eA, m1, mZ+eA)
	a = m.M
	eB = m5
	goto cV
cU:
	m4 = Fn3447(m, b1, 16942755)
	a = m.M
	if m4 == 0 {
		goto aB
	}
	ez = 16942741
	goto aN
cT:
	m3 = Fn3447(m, b1, 16942755)
	a = m.M
	if m3 == 0 {
		goto aB
	}
	ez = 16942714
	goto aN
dr:
	aQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if aQ == 0 {
		goto aO
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nI < 1 {
		goto aO
	}
	e2 = 0
	cb = aQ + 8
	e3 = e2
ds:
	nJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ+4)))
	nL = Fn5529(m, l0, nK)
	a = m.M
	if nL == 0 {
		c = e2
		goto a
	}
	e4 = e3 + 1
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e4 < nM {
		cb = cb + 4
		e3 = e4
		goto ds
	}
aO:
	nN = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = nQ
	e5 = l1 + 4
	nR = *(*int32)(unsafe.Add(a, uint32(e5)))
	xM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xN
	nS = Fn5531(m, l0, nR, 1, l1, b+80)
	a = m.M
	if nS != 0 {
		goto dt
	}
	c = 0
	goto a
dp:
	eT = 1
	eU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eU < eT {
		ca = eT
		goto aP
	}
	eV = eU
	b8 = aP + 8
	eW = 0
du:
	T = *(*int32)(unsafe.Add(a, uint32(b8)))
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if eX == 0 {
		b9 = eV
		goto dv
	}
	nz = *(*int32)(unsafe.Add(a, uint32(T+20)))
	nA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	nB = *(*int32)(unsafe.Add(a, uint32(T+16)))
	nC = *(*int32)(unsafe.Add(a, uint32(T+8)))
	nD = Fn3447(m, eX, 16942755)
	a = m.M
	if nD != 0 {
		goto dw
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aP)))
	b9 = nE
dv:
	eY = 1
	eZ = eW + eY
	if eZ < b9 {
		eV = b9
		b8 = b8 + 4
		eW = eZ
		goto du
	}
	ca = eY
aP:
	e1 = ca
	goto dq
dw:
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, nG, 16942714)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = 1
	Fn4521(m, nH, nC, nA+e0, nB, nz+e0)
	a = m.M
	ca = nF
	goto aP
dt:
	nT = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = nT
	e6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if e6 == 0 {
		goto C
	}
	nU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if nU < 1 {
		goto C
	}
	e7 = l1 + 36
	nV = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = l1 + 44
	nW = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = l1 + 32
	nX = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = l1 + 40
	nY = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = nV
	xO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xP
	cc = 19703960
	A = b + 64
	nZ = m.G0
	U = nZ - 16
	m.G0 = U
	n0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(A)))
	switch int32(0) {
	case 0:
		goto dx
	case 1:
		goto dy
	default:
	}
aQ:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xQ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(U))) = xR
	oa = Fn5532(m, l0, cc, 2, n9, U)
	a = m.M
	fd = oa
dz:
	m.G0 = U + 16
	if fd != 0 {
		goto dA
	}
	c = 0
	goto a
C:
	fe = l1 + 16
	cd = *(*int32)(unsafe.Add(a, uint32(fe)))
	V = 0
	if cd == V {
		W = V
		goto k
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cd)))
	if oh == 0 {
		W = V
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	oi = *(*int32)(unsafe.Add(a, uint32(ff)))
	if oi != 25 {
		W = V
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff+4)))
	oj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if oj != 22 {
		W = V
		goto k
	}
	fh = 4
	fi = *(*int32)(unsafe.Add(a, uint32(fg+fh)))
	ok = *(*int32)(unsafe.Add(a, uint32(fi+fh)))
	if ok == 19646544 {
		goto dB
	}
	fj = 0
dC:
	W = fj
k:
	if W == 0 {
		goto dD
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fk = ol + 60
	om = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	on = om | 256
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(on)
dD:
	aR = *(*int32)(unsafe.Add(a, uint32(fe)))
	if aR == 0 {
		goto aR
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if oo < 1 {
		goto aR
	}
	fl = 0
	ce = aR + 8
	fm = fl
dE:
	op = *(*int32)(unsafe.Add(a, uint32(ce)))
	oq = Fn5528(m, l0, op)
	a = m.M
	if oq == 0 {
		c = fl
		goto a
	}
	fn = fm + 1
	or = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fn < or {
		ce = ce + 4
		fm = fn
		goto dE
	}
aR:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	X = *(*int32)(unsafe.Add(a, uint32(fp+8)))
	if X != 0 {
		goto dF
	}
	fr = 1
dG:
	if fr != 0 {
		goto dH
	}
	c = 0
	goto a
dA:
	ob = *(*int32)(unsafe.Add(a, uint32(e7)))
	oc = *(*int32)(unsafe.Add(a, uint32(e8)))
	od = *(*int32)(unsafe.Add(a, uint32(e9)))
	oe = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ob
	of = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xT
	og = Fn5532(m, l0, 19697832, 16, of, b+48)
	a = m.M
	if og != 0 {
		goto C
	}
	c = 0
	goto a
aS:
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, n7, fb)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = 1
	Fn4521(m, n8, n3, n1+fc, n2, n0+fc)
	a = m.M
	fd = n6
	goto dz
dy:
	n5 = Fn3447(m, cc, 16942755)
	a = m.M
	if n5 == 0 {
		goto aQ
	}
	fb = 16942741
	goto aS
dx:
	n4 = Fn3447(m, cc, 16942755)
	a = m.M
	if n4 == 0 {
		goto aQ
	}
	fb = 16942714
	goto aS
dB:
	fj = fi
	goto dC
dH:
	fs = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if fs == 0 {
		goto aT
	}
	ow = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ow < 1 {
		goto aT
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ch
	ft = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(ft+8)))
	if Y != 0 {
		goto dI
	}
	fv = 1
dJ:
	if fv == 0 {
		c = ch
		goto a
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = ne
	goto b
dF:
	fq = 0
	os = Fn1707(m, fp, X+-1, X, fq)
	a = m.M
	if os < fq {
		cg = fo
		goto aU
	}
	cf = 1
	if X == cf {
		cg = cf
		goto aU
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+12)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou+X<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ov
	cg = cf
aU:
	fr = cg
	goto dG
dI:
	fu = 0
	ox = Fn1707(m, ft, Y+-1, Y, fu)
	a = m.M
	if ox < fu {
		cj = ch
		goto aV
	}
	ci = 1
	if Y == ci {
		cj = ci
		goto aV
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+12)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz+Y<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = oA
	cj = ci
aV:
	fv = cj
	goto dJ
cS:
	fB = 1
	oM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if oM < fB {
		av = fB
		goto e
	}
	fC = 0
	cm = aT + 8
	fD = fC
dK:
	oN = *(*int32)(unsafe.Add(a, uint32(cm)))
	oO = Fn5535(m, l0, oN)
	a = m.M
	if oO == 0 {
		c = fC
		goto a
	}
	fE = 1
	fF = fD + fE
	oP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if oP <= fF {
		av = fE
		goto e
	}
	cm = cm + 4
	fD = fF
	goto dK
cN:
	pZ = Fn5529(m, l0, g)
	a = m.M
	if pZ != 0 {
		goto p
	}
	c = 0
	goto a
av:
	D = -1
	goto x
au:
	fW = Fn5561(m, o8, B)
	a = m.M
	if fW != 0 {
		C = fW
		goto aw
	}
	goto av
y:
	pr = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if pr == 0 {
		goto dL
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ps = *(*int32)(unsafe.Add(a, uint32(g+24)))
	pt = *(*int32)(unsafe.Add(a, uint32(g+32)))
	pu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	pv = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ps
	xW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = xX
	E = b + 192
	pw = m.G0
	ab = pw - 16
	m.G0 = ab
	px = *(*int32)(unsafe.Add(a, uint32(E)+12))
	py = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(E)))
	switch int32(0) {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
	}
aW:
	pG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	xY = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = xZ
	pH = Fn5532(m, l0, cr, 258, pG, ab)
	a = m.M
	f9 = pH
dO:
	m.G0 = ab + 16
	if f9 == 0 {
		c = aW
		goto a
	}
dL:
	pI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if pI == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	pJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	pK = *(*int32)(unsafe.Add(a, uint32(g+32)))
	pL = *(*int32)(unsafe.Add(a, uint32(g+20)))
	pM = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = pJ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x1
	F = b + 176
	pN = m.G0
	ac = pN - 16
	m.G0 = ac
	pO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(F)))
	switch int32(0) {
	case 0:
		goto dP
	case 1:
		goto dQ
	default:
	}
aX:
	pX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x2 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = x3
	pY = Fn5532(m, l0, cs, 2, pX, ac)
	a = m.M
	gc = pY
dR:
	m.G0 = ac + 16
	if gc == 0 {
		c = aW
		goto a
	}
	goto p
cO:
	f5 = 16870781
	goto cP
aY:
	pD = 0
	pE = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, pE, f7)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = 1
	Fn4521(m, pF, pA, py+f8, pz, px+f8)
	a = m.M
	f9 = pD
	goto dO
dN:
	pC = Fn3447(m, cr, 16942755)
	a = m.M
	if pC == 0 {
		goto aW
	}
	f7 = 16942741
	goto aY
dM:
	pB = Fn3447(m, cr, 16942755)
	a = m.M
	if pB == 0 {
		goto aW
	}
	f7 = 16942714
	goto aY
aZ:
	pU = 0
	pV = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, pV, ga)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(l0)))
	gb = 1
	Fn4521(m, pW, pR, pP+gb, pQ, pO+gb)
	a = m.M
	gc = pU
	goto dR
dQ:
	pT = Fn3447(m, cs, 16942755)
	a = m.M
	if pT == 0 {
		goto aX
	}
	ga = 16942741
	goto aZ
dP:
	pS = Fn3447(m, cs, 16942755)
	a = m.M
	if pS == 0 {
		goto aX
	}
	ga = 16942714
	goto aZ
cM:
	p2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p3 = Fn5529(m, l0, p2)
	a = m.M
	if p3 != 0 {
		goto b
	}
	c = 0
	goto a
cL:
	gd = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	p7 = Fn5529(m, l0, p6)
	a = m.M
	if p7 == gd {
		c = gd
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ge = p8 + 60
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	p9 = gf | 2048
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(p9)
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aX == 0 {
		goto a0
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if qa < 1 {
		goto a0
	}
	gg = 0
	ct = aX + 8
	gh = gg
dS:
	qb = *(*int32)(unsafe.Add(a, uint32(ct)))
	qc = Fn5528(m, l0, qb)
	a = m.M
	if qc == 0 {
		c = gg
		goto a
	}
	gi = gh + 1
	qd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if gi < qd {
		ct = ct + 4
		gh = gi
		goto dS
	}
a0:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aY == 0 {
		goto a1
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if qe < 1 {
		goto a1
	}
	gj = 0
	cu = aY + 8
	gk = gj
dT:
	qf = *(*int32)(unsafe.Add(a, uint32(cu)))
	qg = Fn5528(m, l0, qf)
	a = m.M
	if qg == 0 {
		c = gj
		goto a
	}
	gl = gk + 1
	qh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gl < qh {
		cu = cu + 4
		gk = gl
		goto dT
	}
a1:
	qi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gm = qi + 60
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(gm))))
	qk = qj&63487 | gf&2048
	*(*uint16)(unsafe.Add(a, uint32(gm))) = uint16(qk)
	goto b
cE:
	q1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gT = q1 + 60
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	q3 = q2&63487 | gK&gL
	*(*uint16)(unsafe.Add(a, uint32(gT))) = uint16(q3)
	goto b
cB:
	gV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if gV == 0 {
		goto b
	}
	q5 = Fn5529(m, l0, gV)
	a = m.M
	if q5 != 0 {
		goto b
	}
	c = 0
	goto a
v:
	a7 = 0
	goto w
am:
	cG = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cG != 0 {
		goto dU
	}
	a7 = 1
	goto w
cy:
	rl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x4 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = x5
	rm = Fn5532(m, l0, cF, 2, rl, l)
	a = m.M
	if rm == 0 {
		goto v
	}
	goto am
dU:
	cH = cG + 8
	he = -1
dV:
	hf = 1
	hg = he + hf
	rn = *(*int32)(unsafe.Add(a, uint32(cG)))
	if rn <= hg {
		a7 = hf
		goto w
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cH)))
	rp = Fn5528(m, l0, ro)
	a = m.M
	if rp != 0 {
		cH = cH + 4
		he = hg
		goto dV
	}
	goto v
t:
	bc = 0
	goto u
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cN != 0 {
		goto dW
	}
	bc = 1
	goto u
cs:
	rU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x6 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = x7
	rV = Fn5532(m, l0, cM, 2, rU, n)
	a = m.M
	if rV == 0 {
		goto t
	}
	goto ah
dW:
	cO = cN + 8
	hK = -1
dX:
	hL = 1
	hM = hK + hL
	rW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if rW <= hM {
		bc = hL
		goto u
	}
	rX = *(*int32)(unsafe.Add(a, uint32(cO)))
	rY = Fn5528(m, l0, rX)
	a = m.M
	if rY != 0 {
		cO = cO + 4
		hK = hM
		goto dX
	}
	goto t
co:
	hY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if hY == 0 {
		goto b
	}
	sg = Fn5529(m, l0, hY)
	a = m.M
	if sg != 0 {
		goto b
	}
	c = 0
	goto a
cl:
	sk = *(*int32)(unsafe.Add(a, uint32(h1+40)))
	switch sk {
	case 0:
		cR = 16810514
		goto ae
	case 1:
	default:
		h3 = 1
		goto cm
	}
	cR = 16817787
	goto ae
a2:
	if in < 1 {
		goto f
	}
	io = 0
	c0 = cZ + 8
	ip = io
dY:
	sW = *(*int32)(unsafe.Add(a, uint32(c0)))
	sX = Fn5544(m, l0, sW)
	a = m.M
	if sX == 0 {
		c = io
		goto a
	}
	iq = ip + 1
	sY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if sY <= iq {
		goto f
	}
	c0 = c0 + 4
	ip = iq
	goto dY
cg:
	cY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cY == 0 {
		goto f
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	in = sV
	goto a2
cj:
	ib = 8
	ic = l1 + ib
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if id == 0 {
		goto f
	}
	cU = ib
	ad = id
	ie = -1
dZ:
	ig = ie + 1
	ih = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ih <= ig {
		cZ = ad
		in = ih
		goto a2
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ad+cU)))
	ae = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if ae == 0 {
		cX = ad
		goto d0
	}
	ii = 17003215
	cV = 0
	ij = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if ij&64 == cV {
		cW = cV
		goto a3
	}
	sK = Fn9540(m, ii)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if sK != ik {
		cW = cV
		goto a3
	}
	if ij&32 == 0 {
		goto d1
	}
	il = ae + 20
d2:
	sM = Fn9530(m, il, ii, ik)
	a = m.M
	cW = base.B2i32(sM == 0)
a3:
	if cW != 0 {
		goto d3
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ic)))
	cX = sN
d0:
	if cX != 0 {
		cU = cU + 4
		ad = cX
		ie = ig
		goto dZ
	}
	goto f
ch:
	sA = *(*int32)(unsafe.Add(a, uint32(h8+40)))
	switch sA {
	case 0:
		cT = 16810514
		goto ad
	case 1:
	default:
		ia = 1
		goto ci
	}
	cT = 16817787
	goto ad
d3:
	sO = 0
	sP = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, sP, 16924257)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	sR = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	im = 1
	sT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	sU = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, sQ, sR, sS+im, sT, sU+im)
	a = m.M
	c = sO
	goto a
d1:
	sL = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	il = sL
	goto d2
X:
	q = -1
	goto s
W:
	iB = Fn5561(m, s0, h)
	a = m.M
	if iB != 0 {
		G = iB
		goto Y
	}
	goto X
ce:
	te = *(*int32)(unsafe.Add(a, uint32(is)))
	tf = *(*int32)(unsafe.Add(a, uint32(it)))
	tg = *(*int32)(unsafe.Add(a, uint32(iu)))
	th = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = th
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = tf
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = te
	ti = *(*int32)(unsafe.Add(a, uint32(ir)))
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x9
	tj = Fn5532(m, l0, h, 1, ti, b+240)
	a = m.M
	if tj == 0 {
		c = bj
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = tn
	ya = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yb
	bk = b + 224
	to = m.G0
	iM = 32
	r = to - iM
	m.G0 = r
	iN = l0 + 4
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	tp = *(*int32)(unsafe.Add(a, uint32(iO+iM)))
	if tp != 0 {
		iR = iO
		goto d4
	}
	c4 = 0
	iP = Fn1692(m, c4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iQ+32))) = iP
	if iP == c4 {
		ai = c4
		goto l
	}
	iR = iQ
d4:
	tq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+36)))
	if iS == 0 {
		goto a4
	}
	iT = 0
	iU = Fn2687(m, iS, h)
	a = m.M
	if iU < iT {
		ai = iT
		goto l
	}
	if iU != 0 {
		goto a4
	}
	iV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iV {
		c5 = h
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iV + 1
	c5 = h
a5:
	tr = *(*int32)(unsafe.Add(a, uint32(bk)))
	ts = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = tu
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = tt
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ts
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = tr
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	ah = Fn5125(m, 17010710, r)
	a = m.M
	if ah != 0 {
		goto d5
	}
	ai = 0
l:
	m.G0 = r + 32
	if ai == 0 {
		c = bj
		goto a
	}
	iZ = iw + 1
	ty = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ty <= iZ {
		goto b
	}
	c1 = c1 + 4
	iw = iZ
	goto cd
cf:
	if q&16 != 0 {
		c3 = 16861445
		goto ac
	}
	if q&256 != 0 {
		goto d6
	}
	iK = 16861491
d7:
	c3 = iK
	goto ac
d6:
	iK = 16870781
	goto d7
a4:
	iW = Fn5561(m, tq, h)
	a = m.M
	if iW != 0 {
		c5 = iW
		goto a5
	}
	ai = 0
	goto l
d5:
	tv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv+32)))
	tx = Fn1701(m, tw, ah)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iX {
		goto a6
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iY
	if iY != 0 {
		goto a6
	}
	Fn2323(m, ah)
	a = m.M
a6:
	ai = base.B2i32(tx == 0)
	goto l
Q:
	s = -1
	goto r
P:
	ja = Fn5561(m, tA, i)
	a = m.M
	if ja != 0 {
		H = ja
		goto R
	}
	goto Q
cb:
	tO = *(*int32)(unsafe.Add(a, uint32(i1)))
	tP = *(*int32)(unsafe.Add(a, uint32(i2)))
	tQ = *(*int32)(unsafe.Add(a, uint32(i3)))
	tR = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = tR
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = tP
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = tO
	tS = *(*int32)(unsafe.Add(a, uint32(i0)))
	yc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = yd
	tT = Fn5532(m, l0, i, 8, tS, b+288)
	a = m.M
	if tT == 0 {
		c = bm
		goto a
	}
	tU = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = tX
	ye = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = yf
	bn = b + 272
	tY = m.G0
	jl = 32
	t = tY - jl
	m.G0 = t
	jm = l0 + 4
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	tZ = *(*int32)(unsafe.Add(a, uint32(jn+jl)))
	if tZ != 0 {
		jq = jn
		goto d8
	}
	c9 = 0
	jo = Fn1692(m, c9)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jp+32))) = jo
	if jo == c9 {
		am = c9
		goto m
	}
	jq = jp
d8:
	t0 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+36)))
	if jr == 0 {
		goto a7
	}
	js = 0
	jt = Fn2687(m, jr, i)
	a = m.M
	if jt < js {
		am = js
		goto m
	}
	if jt != 0 {
		goto a7
	}
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ju {
		da = i
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ju + 1
	da = i
a8:
	t1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	t2 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = t4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = t3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	al = Fn5125(m, 17010710, t)
	a = m.M
	if al != 0 {
		goto d9
	}
	am = 0
m:
	m.G0 = t + 32
	if am == 0 {
		c = bm
		goto a
	}
	jy = i5 + 1
	t8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if t8 <= jy {
		goto b
	}
	c6 = c6 + 4
	i5 = jy
	goto ca
cc:
	if s&16 != 0 {
		c8 = 16861344
		goto V
	}
	if s&256 != 0 {
		goto ea
	}
	jj = 16861392
eb:
	c8 = jj
	goto V
ea:
	jj = 16870611
	goto eb
a7:
	jv = Fn5561(m, t0, i)
	a = m.M
	if jv != 0 {
		da = jv
		goto a8
	}
	am = 0
	goto m
d9:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5+32)))
	t7 = Fn1701(m, t6, al)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jw {
		goto a9
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jx
	if jx != 0 {
		goto a9
	}
	Fn2323(m, al)
	a = m.M
a9:
	am = base.B2i32(t7 == 0)
	goto m
ba:
	uA = 0
	uB = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, uB, jK)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(l0)))
	jL = 1
	Fn4521(m, uC, ux, uv+jL, uw, uu+jL)
	a = m.M
	jM = uA
	goto b3
b2:
	uz = Fn3447(m, de, 16942755)
	a = m.M
	if uz == 0 {
		goto K
	}
	jK = 16942741
	goto ba
b1:
	uy = Fn3447(m, de, 16942755)
	a = m.M
	if uy == 0 {
		goto K
	}
	jK = 16942714
	goto ba
q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bs == 0 {
		goto bb
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uM < 1 {
		goto bb
	}
	jV = 0
	dk = bs + 8
	jW = jV
ec:
	uN = *(*int32)(unsafe.Add(a, uint32(dk)))
	uO = Fn5529(m, l0, uN)
	a = m.M
	if uO == 0 {
		c = jV
		goto a
	}
	jX = jW + 1
	uP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if jX < uP {
		dk = dk + 4
		jW = jX
		goto ec
	}
bb:
	dl = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if dl == 0 {
		goto n
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if uQ < 1 {
		goto n
	}
	bt = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	uR = *(*int32)(unsafe.Add(a, uint32(dm+24)))
	uS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	if jY == bt {
		bu = bt
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	if jZ < 1 {
		bu = 0
		goto D
	}
	uT = *(*int32)(unsafe.Add(a, uint32(dm+16)))
	dn = uT + 8
	j0 = jZ
ed:
	uU = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uU != 0 {
		goto ee
	}
	j1 = j0 + -1
	if j1 != 0 {
		dn = dn + 4
		j0 = j1
		goto ed
	}
	bu = 0
D:
	uV = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	yk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = yl
	u0 = Fn5534(m, l0, uS, dl, base.B2i32(uR != bt), bu, uZ, b+368)
	a = m.M
	if u0 == 0 {
		c = bt
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bv == 0 {
		goto n
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if u1 < 1 {
		goto n
	}
	j2 = 0
	do = bv + 8
	j3 = j2
ef:
	u2 = *(*int32)(unsafe.Add(a, uint32(do)))
	u3 = Fn5535(m, l0, u2)
	a = m.M
	if u3 == 0 {
		c = j2
		goto a
	}
	j4 = j3 + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if j4 < u4 {
		do = do + 4
		j3 = j4
		goto ef
	}
n:
	u5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = u6
	u7 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ym = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yn
	k = 0
	e = Fn5526(m, l0, u9, k, l1, b+352)
	a = m.M
	if e == k {
		c = k
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ao = 0
	if dp == ao {
		ap = ao
		goto o
	}
	va = *(*int32)(unsafe.Add(a, uint32(dp)))
	if va == 0 {
		ap = ao
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dp+8)))
	vb = *(*int32)(unsafe.Add(a, uint32(j5)))
	if vb != 25 {
		ap = ao
		goto o
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+4)))
	vc = *(*int32)(unsafe.Add(a, uint32(j6)))
	if vc != 22 {
		ap = ao
		goto o
	}
	j7 = 4
	j8 = *(*int32)(unsafe.Add(a, uint32(j6+j7)))
	vd = *(*int32)(unsafe.Add(a, uint32(j8+j7)))
	if vd == 19646544 {
		goto eg
	}
	j9 = 0
eh:
	ap = j9
o:
	if ap == 0 {
		goto ei
	}
	ka = e + 60
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ka))))
	vf = ve | 256
	*(*uint16)(unsafe.Add(a, uint32(ka))) = uint16(vf)
ei:
	vg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vh = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	vi = Fn5536(m, l0, l1, vg, vh, e)
	a = m.M
	if vi != 0 {
		goto ej
	}
	kb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kb {
		c = k
		goto a
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kc
	if kc != 0 {
		c = k
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = k
	goto a
M:
	jU = jR + 1
	if jU < dj {
		di = di + 4
		jR = jU
		jS = dj
		goto b5
	}
	goto q
b6:
	uL = *(*int32)(unsafe.Add(a, uint32(br)))
	dj = uL
	goto M
ee:
	bu = 1
	goto D
eg:
	j9 = j8
	goto eh
ej:
	kd = 0
	vj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vk = Fn1701(m, vj, e)
	a = m.M
	if vk < kd {
		u = kd
		goto d
	}
	ke = l0 + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ke)))
	if aq == 0 {
		goto E
	}
	kf = 64
	vl = *(*int32)(unsafe.Add(a, uint32(aq+kf)))
	*(*int32)(unsafe.Add(a, uint32(e+kf))) = vl
	bw = *(*int32)(unsafe.Add(a, uint32(aq+36)))
	if bw == 0 {
		goto E
	}
	vm = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if vm == 1 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kg {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(e+36))) = bw
E:
	*(*int32)(unsafe.Add(a, uint32(ke))) = e
	bx = 1
	kh = *(*int32)(unsafe.Add(a, uint32(e+40)))
	vn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(vn)+3)))
	if vo&bx == 0 {
		goto el
	}
	if kh == 3 {
		u = bx
		goto d
	}
el:
	if kh != 2 {
		goto em
	}
	vp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = vp
em:
	if aq == 0 {
		u = bx
		goto d
	}
	vq = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	vr = Fn1701(m, vq, e)
	a = m.M
	if -1 < vr {
		u = bx
		goto d
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = dq
	ki = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(ki+8)))
	if ar == dq {
		u = dq
		goto d
	}
	dr = 0
	vs = Fn1707(m, ki, ar+-1, ar, dr)
	a = m.M
	if ar == 1 {
		u = dr
		goto d
	}
	if vs < 0 {
		u = dr
		goto d
	}
	vt = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vu = *(*int32)(unsafe.Add(a, uint32(vt+12)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu+ar<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vv
	u = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		goto en
	}
	if 1073741823 < by {
		c = k
		goto a
	}
	kj = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kj
	if kj != 0 {
		c = k
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = k
	goto a
en:
	if 1073741823 < by {
		goto bc
	}
	kk = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kk
	if kk != 0 {
		goto bc
	}
	Fn2323(m, e)
	a = m.M
bc:
	vw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kl = vw + 52
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	vy = vx | 2
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(vy)
	vz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vA = Fn5537(m, l0, vz)
	a = m.M
	if vA == 0 {
		c = k
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bz == 0 {
		goto bd
	}
	vB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if vB < 1 {
		goto bd
	}
	ds = bz + 8
	km = 0
eo:
	vC = *(*int32)(unsafe.Add(a, uint32(ds)))
	vD = Fn5528(m, l0, vC)
	a = m.M
	if vD == 0 {
		goto ep
	}
	kn = km + 1
	vE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if !(vE <= kn) {
		ds = ds + 4
		km = kn
		goto eo
	}
bd:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	as = *(*int32)(unsafe.Add(a, uint32(kp+8)))
	if as != 0 {
		goto eq
	}
	kr = 1
er:
	if kr == 0 {
		c = k
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ks == 0 {
		goto b
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ks)))
	if vJ < 1 {
		goto b
	}
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	at = *(*int32)(unsafe.Add(a, uint32(ku+8)))
	if at != 0 {
		goto es
	}
	kw = 1
et:
	if kw != 0 {
		goto b
	}
	c = k
	goto a
ep:
	c = 0
	goto a
eq:
	kq = 0
	vF = Fn1707(m, kp, as+-1, as, kq)
	a = m.M
	if vF < kq {
		du = ko
		goto be
	}
	dt = 1
	if as == dt {
		du = dt
		goto be
	}
	vG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG+12)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH+as<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vI
	du = dt
be:
	kr = du
	goto er
es:
	kv = 0
	vK = Fn1707(m, ku, at+-1, at, kv)
	a = m.M
	if vK < kv {
		dw = kt
		goto bf
	}
	dv = 1
	if at == dv {
		dw = dv
		goto bf
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+12)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM+at<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = vN
	dw = dv
bf:
	kw = dw
	goto et
bW:
	wB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	wC = Fn5529(m, l0, wB)
	a = m.M
	if wC == 0 {
		c = 0
		goto a
	}
	kS = 0
	wD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	wE = Fn5529(m, l0, wD)
	a = m.M
	if wE == kS {
		c = kS
		goto a
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kT = wF + 60
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT))))
	wG = kU | 2048
	*(*uint16)(unsafe.Add(a, uint32(kT))) = uint16(wG)
	bE = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bE == 0 {
		goto bg
	}
	wH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if wH < 1 {
		goto bg
	}
	kV = 0
	dA = bE + 8
	kW = kV
eu:
	wI = *(*int32)(unsafe.Add(a, uint32(dA)))
	wJ = Fn5528(m, l0, wI)
	a = m.M
	if wJ == 0 {
		c = kV
		goto a
	}
	kX = kW + 1
	wK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if kX < wK {
		dA = dA + 4
		kW = kX
		goto eu
	}
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bF == 0 {
		goto bh
	}
	wL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if wL < 1 {
		goto bh
	}
	kY = 0
	dB = bF + 8
	kZ = kY
ev:
	wM = *(*int32)(unsafe.Add(a, uint32(dB)))
	wN = Fn5528(m, l0, wM)
	a = m.M
	if wN == 0 {
		c = kY
		goto a
	}
	k0 = kZ + 1
	wO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if k0 < wO {
		dB = dB + 4
		kZ = k0
		goto ev
	}
bh:
	wP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k1 = wP + 60
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(k1))))
	wR = wQ&63487 | kU&2048
	*(*uint16)(unsafe.Add(a, uint32(k1))) = uint16(wR)
	goto b
bT:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if k8 == 0 {
		goto b
	}
	w9 = Fn5529(m, l0, k8)
	a = m.M
	if w9 != 0 {
		goto b
	}
	c = 0
	goto a
bM:
	lb = 128
	goto bN
bP:
	le = 0
	xq = Fn1707(m, ld, ax+-1, ax, le)
	a = m.M
	if xq < le {
		dE = lc
		goto bi
	}
	dD = 1
	if ax == dD {
		dE = dD
		goto bi
	}
	xr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr+12)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs+ax<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = xt
	dE = dD
bi:
	lf = dE
	goto bQ
bR:
	li = 0
	xu = Fn1707(m, lh, ay+-1, ay, li)
	a = m.M
	if xu < li {
		dG = lg
		goto bj
	}
	dF = 1
	if ay == dF {
		dG = dF
		goto bj
	}
	xv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv+12)))
	xx = *(*int32)(unsafe.Add(a, uint32(xw+ay<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = xx
	dG = dF
bj:
	lj = dG
	goto bS
}
func Fn5542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, i, y, c, j, k, l, n, o, p, e, q, z, r, A int32
	var s, B, f, C, D, E, t, F, G, g, h, u, v, w, H, I int32
	var J, d int32
	var K, L int64
	x = m.G0
	b = x - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 0 {
		goto e
	}
	y = Fn5529(m, l0, i)
	a = m.M
	if y == 0 {
		goto a
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c == 0 {
		goto c
	}
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	p = 16942755
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if q&64 == e {
		f = e
		goto d
	}
	z = Fn9540(m, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != r {
		f = e
		goto d
	}
	if q&32 == 0 {
		goto f
	}
	s = c + 20
g:
	B = Fn9530(m, s, p, r)
	a = m.M
	f = base.B2i32(B == 0)
d:
	if f == 0 {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, D, 16942714)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 1
	Fn4518(m, E, k, n+t, l, o+t)
	a = m.M
	d = C
b:
	m.G0 = b + 32
	return d
a:
	d = 0
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != 0 {
		goto i
	}
	d = 1
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	G = Fn5532(m, l0, c, 2, F, b)
	a = m.M
	if G == 0 {
		goto a
	}
	goto c
f:
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	s = A
	goto g
i:
	h = g + 8
	u = -1
j:
	v = 1
	w = u + v
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H <= w {
		d = v
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = Fn5528(m, l0, I)
	a = m.M
	if J != 0 {
		h = h + 4
		u = w
		goto j
	}
	goto a
	goto a
}
func Fn6188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ac, ct, cu, d4, b, d5, d6, h, d7, ad, ae, d8, d9, U, ea int32
	var cv, af, cw, cx, B, eb, cy, cz, aN, aO, cA, p, cB, ec, ed, cC int32
	var cD, d, ee, ef, eg, aP, eh, ei, C, cE, cF, ej, n, ek, ag, el int32
	var em, en, eo, ep, cG, eq, cH, er, es, cI, et, eu, D, cJ, cK, ev int32
	var o, ew, ah, ex, ey, ez, eA, eB, cL, eC, cM, eD, eE, cN, eF, eG int32
	var ai, aQ, eH, eI, eJ, aR, aS, eK, eL, eM, aT, eN, eO, eP, aU, aj int32
	var aV, eQ, eR, eS, aW, aX, eT, eU, eV, aY, eW, eX, eY, aZ, ak, a0 int32
	var eZ, e0, e1, a1, a2, e2, e3, e4, a3, a4, e5, e6, e7, a5, e8, e9 int32
	var fa, a6, al, a7, fb, fc, fd, a8, fe, ff, fg, a9, E, fh, fi, fj int32
	var cO, cP, cQ, am, ba, fk, fl, fm, bb, bc, fn, fo, fp, bd, be, fq int32
	var fr, fs, bf, bg, ft, fu, fv, bh, bi, fw, fx, fy, bj, bk, fz, fA int32
	var fB, bl, fC, fD, fE, bm, F, fF, fG, fH, cR, cS, cT, an, bn, fI int32
	var fJ, fK, bo, bp, fL, fM, fN, bq, br, fO, fP, fQ, bs, bt, fR, fS int32
	var fT, bu, bv, fU, fV, fW, bw, bx, fX, fY, fZ, by, bz, f0, f1, f2 int32
	var bA, f3, f4, f5, bB, G, f6, f7, f8, cU, cV, cW, cX, f9, c, ga int32
	var gb, gc, bC, ao, k, gd, ap, aq, ge, gf, V, gg, cY, ar, cZ, c0 int32
	var H, gh, c1, c2, bD, bE, c3, q, c4, gi, gj, c5, c6, gk, gl, gm int32
	var bF, gn, gp, gq, bG, as, bH, c7, c8, at, I, au, gr, gs, gt, bI int32
	var gu, gv, gw, bJ, c9, gx, gy, gz, bK, j, da, gA, av, aw, gB, gC int32
	var W, gD, db, ax, dc, dd, J, gE, de, df, bL, bM, dg, r, dh, gF int32
	var gG, di, dj, gH, gI, gJ, bN, K, gK, gL, gM, bO, dk, gN, gO, gP int32
	var bP, bQ, dl, L, ay, az, gQ, gR, gS, bR, gT, gU, gV, bS, dm, bT int32
	var i, N, gW, gX, gY, bU, gZ, g0, g1, bV, s, g2, g3, g4, bW, g5 int32
	var g6, g7, bX, x, dn, aA, O, aB, g8, g9, ha, bY, hb, hc, hd, bZ int32
	var do, X, dp, P, he, hf, hg, b0, hh, hi, hj, aC, hk, dq, aD, dr int32
	var ds, dt, du, b1, aE, dv, Q, u, hl, hm, dw, dx, dy, b2, Y, dz int32
	var Z, dA, hn, b3, ho, b4, R, dB, dC, hp, dD, hq, hr, hs, ht, b5 int32
	var t, hu, v, b6, l, hv, hw, hx, hy, y, dE, hz, dF, dG, dH, f int32
	var dI, dJ, S, b7, aF, hA, hB, dK, hC, hD, b8, b9, ca, cb, dL, hE int32
	var dM, dN, aG, aH, aI, hF, hG, hH, hI, cc, cd, dO, ce, cf, hJ, dP int32
	var dQ, dR, dS, T, cg, aJ, dT, hK, dU, hL, hM, hN, ch, ci, cj, ck int32
	var dV, hO, dW, cl, hP, g, cm, dX, cn, hQ, hR, dY, hS, dZ, hT, co int32
	var hU, cp, hV, cq, hW, hX, hY, hZ, aK, aL, z, aM, d0, d1, A, h0 int32
	var cr, cs, aa, d2, d3, w int32
	var ab int64
	_, _, _, _, _, _, _, _, _, _, _ = ea, eb, ep, et, eB, eF, gg, gh, gD, gE, hZ
	e = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ct = ac & 32
	if ct == 0 {
		goto az
	}
	if ac&64 != 0 {
		goto aA
	}
	cu = 28
aB:
	b = l2 + cu
aC:
	if -1 < l3 {
		goto aD
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d6, 16884850)
	a = m.M
	m.G0 = e
	return d5
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = d4
	goto aC
aA:
	cu = 20
	goto aB
aD:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l3 < h {
		goto aE
	}
	if 1029 < uint32(l3+5) {
		goto aF
	}
	p = l3<<4 + 19674560
g:
	if p != 0 {
		goto aG
	}
	m.G0 = e
	return 0
b:
	m.G0 = e
	return w
aE:
	d = int32(uint32(ac)>>2) & 7
	switch d + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+l3<<2)))
	aP = eg
r:
	switch aP + -34 {
	case 0:
		goto aJ
	default:
	case 11:
		goto aK
	case 39:
		goto aL
	case 44:
		goto aM
	case 57:
		goto aN
	case 68:
		goto aO
	case 76:
		goto aP
	case 82:
		goto aQ
	case 89:
		goto aR
	}
a:
	if ct == 0 {
		goto aS
	}
	if ac&64 != 0 {
		goto aT
	}
	cX = 28
aU:
	c = l2 + cX
aV:
	switch d + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c+l3<<2)))
	bC = gc
s:
	ao = h + -1
	if bC != 45 {
		k = l3
		goto aY
	}
	if uint32(ao) <= uint32(l3) {
		goto aZ
	}
	k = l3 + 1
aY:
	switch d + -1 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bF = gm
t:
	if uint32(bF) < 49 {
		goto u
	}
	switch d + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bG = gq
v:
	if 57 < uint32(bG) {
		goto u
	}
	as = k + 1
	if uint32(as) < uint32(h) {
		goto a4
	}
	bH = as
a5:
	if h <= as {
		j = bH
		goto h
	}
	c7 = 2
	c8 = d + -1
	at = k<<1 + c + c7
	I = as
	au = k<<(uint(c7)%32) + 4
a6:
	switch c8 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bI = gt
w:
	if 48 <= uint32(bI) {
		goto a9
	}
	j = I
h:
	da = 1
	if ao <= j {
		i = j
		N = da
		goto f
	}
	switch d + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+j<<2)))
	bN = gJ
x:
	if bN != 46 {
		i = j
		N = da
		goto f
	}
	K = j + 1
	switch d + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c+K<<2)))
	bO = gM
y:
	dk = 1
	if uint32(bO) < 48 {
		i = j
		N = dk
		goto f
	}
	switch d + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+K<<2)))
	bP = gP
z:
	if 57 < uint32(bP) {
		i = j
		N = dk
		goto f
	}
	bQ = j + 2
	if h <= bQ {
		bT = bQ
		goto k
	}
	dl = d + -1
	L = bQ
	ay = j<<1 + 4
	az = j<<2 + c + 8
bg:
	switch dl {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	gS = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = gS
A:
	if uint32(bR) < 48 {
		bT = L
		goto k
	}
	switch dl {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	gV = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = gV
B:
	if 57 < uint32(bS) {
		bT = L
		goto k
	}
	dm = L + 1
	if h != dm {
		L = dm
		ay = ay + 2
		az = az + 4
		goto bg
	}
	aD = h
C:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ds != 19603868 {
		b1 = ds
		aE = aD
		dv = dr
		goto D
	}
	v = aD
	b6 = dr
E:
	l = v - l3
	if -1 < l {
		goto bl
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, hw, 16883995)
	a = m.M
	f = hv
l:
	if f == 0 {
		w = 0
		goto b
	}
	if l < 1 {
		goto c
	}
	switch d + -1 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	dR = l & 3
	dS = l3 << 2
	if 4294967292 < uint32(l3-v) {
		ci = 0
		goto bo
	}
	T = c + dS
	cg = 0
bp:
	aJ = f + cg
	dT = 16
	hK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dT))) = uint8(hK)
	dU = 4
	hL = *(*int32)(unsafe.Add(a, uint32(T+dU)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+17))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+18))) = uint8(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*uint8)(unsafe.Add(a, uint32(aJ+19))) = uint8(hN)
	ch = cg + dU
	if l&2147483644 != ch {
		T = T + dT
		cg = ch
		goto bp
	}
	if dR == 0 {
		goto c
	}
	ci = ch
bo:
	cj = ci + f + 16
	ck = c + (ci<<2 + dS)
	dV = dR
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(hO)
	dW = dV + -1
	if dW != 0 {
		cj = cj + 1
		ck = ck + 4
		dV = dW
		goto bq
	}
c:
	if b6 != 0 {
		goto br
	}
	cl = 0
	hP = m.G0
	g = hP - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cl
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	cm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(cm+84)))
	if dX&268435456 == cl {
		goto bs
	}
	cn = Fn3423(m, f)
	a = m.M
	if cn == 0 {
		A = cl
		goto d
	}
	hQ = Fn3380(m, cn, g+60)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aK = hQ
	aL = hR
	z = cn
m:
	aM = Fn5794(m, aK, aL, 16800183, f, f, 550)
	a = m.M
	Fn519(m, g+16)
	a = m.M
	if z == 0 {
		A = aM
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		A = aM
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		A = aM
		goto d
	}
	Fn2323(m, z)
	a = m.M
	A = aM
d:
	m.G0 = g + 64
	cr = A
	cs = v
	aa = f
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d2 {
		goto G
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d3
	if d3 != 0 {
		goto G
	}
	Fn2323(m, aa)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cs
	w = cr
	goto b
aG:
	cB = 0
	ec = *(*int32)(unsafe.Add(a, _consts[52]))
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, ed, ec, p)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		w = cB
		goto b
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		w = cB
		goto b
	}
	Fn2323(m, p)
	a = m.M
	m.G0 = e
	return 0
aF:
	if 2147483646 < uint32(l3+1073741823) {
		goto bt
	}
	d7 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	if ae == d7 {
		goto bu
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53]))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54]))) = d9 + -1
	Fn2386(m, ae)
	a = m.M
	af = ae
bv:
	cw = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(af+12))) = l3 ^ cw - cw
	cx = 8
	*(*int32)(unsafe.Add(a, uint32(af+cx))) = int32(uint32(l3)>>30)&2 | cx
	p = af
	goto g
bt:
	B = Fn2589(m, 20)
	a = m.M
	if B != 0 {
		goto bw
	}
	eb = Fn4493(m)
	a = m.M
	p = 0
	goto g
bu:
	U = Fn2589(m, 16)
	a = m.M
	if U == 0 {
		ea = Fn4493(m)
		a = m.M
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U+4))) = 19610276
	cv = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = cv + 1
bx:
	Fn2386(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 1
	af = U
	goto bv
bw:
	cy = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19610276
	cz = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = cz + 1
by:
	Fn2386(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+8))) = int32(uint32(l3)>>30)&2 | 16
	aN = B + 12
	aO = l3 ^ cy - cy
bz:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO & 1073741823
	cA = int32(uint32(aO) >> 30)
	if cA != 0 {
		aN = aN + 4
		aO = cA
		goto bz
	}
	p = B
	goto g
aI:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b+l3<<1))))
	aP = ef
	goto r
aH:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+l3))))
	aP = ee
	goto r
aK:
	an = l3 + 8
	if h <= an {
		goto a
	}
	bn = l3 + 1
	switch d + -1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+bn<<2)))
	bo = fK
H:
	if bo != 73 {
		goto a
	}
	bp = l3 + 2
	switch d + -1 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+bp<<2)))
	bq = fN
I:
	if bq != 110 {
		goto a
	}
	br = l3 + 3
	switch d + -1 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+br<<2)))
	bs = fQ
J:
	if bs != 102 {
		goto a
	}
	bt = l3 + 4
	switch d + -1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b+bt<<2)))
	bu = fT
K:
	if bu != 105 {
		goto a
	}
	bv = l3 + 5
	switch d + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+bv<<2)))
	bw = fW
L:
	if bw != 110 {
		goto a
	}
	bx = l3 + 6
	switch d + -1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+bx<<2)))
	by = fZ
M:
	if by != 105 {
		goto a
	}
	bz = l3 + 7
	switch d + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b+bz<<2)))
	bA = f2
N:
	if bA != 116 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b+an<<2)))
	bB = f5
O:
	if bB != 121 {
		goto a
	}
	G = Fn3490(m, 16778484)
	a = m.M
	if G != 0 {
		goto bQ
	}
	cW = 0
bR:
	m.G0 = e
	return cW
aL:
	am = l3 + 7
	if h <= am {
		goto a
	}
	ba = l3 + 1
	switch d + -1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b+ba<<2)))
	bb = fm
P:
	if bb != 110 {
		goto a
	}
	bc = l3 + 2
	switch d + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+bc<<2)))
	bd = fp
Q:
	if bd != 102 {
		goto a
	}
	be = l3 + 3
	switch d + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b+be<<2)))
	bf = fs
R:
	if bf != 105 {
		goto a
	}
	bg = l3 + 4
	switch d + -1 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+bg<<2)))
	bh = fv
S:
	if bh != 110 {
		goto a
	}
	bi = l3 + 5
	switch d + -1 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b+bi<<2)))
	bj = fy
T:
	if bj != 105 {
		goto a
	}
	bk = l3 + 6
	switch d + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+bk<<2)))
	bl = fB
U:
	if bl != 116 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+am<<2)))
	bm = fE
V:
	if bm != 121 {
		goto a
	}
	F = Fn3490(m, 16778485)
	a = m.M
	if F != 0 {
		goto b6
	}
	cT = 0
b7:
	m.G0 = e
	return cT
aM:
	al = l3 + 2
	if h <= al {
		goto a
	}
	a7 = l3 + 1
	switch d + -1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+a7<<2)))
	a8 = fd
W:
	if a8 != 97 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b+al<<2)))
	a9 = fg
X:
	if a9 != 78 {
		goto a
	}
	E = Fn3490(m, 16963684)
	a = m.M
	if E != 0 {
		goto cc
	}
	cQ = 0
cd:
	m.G0 = e
	return cQ
aO:
	ak = l3 + 4
	if h <= ak {
		goto a
	}
	a0 = l3 + 1
	switch d + -1 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b+a0<<2)))
	a1 = e1
Y:
	if a1 != 97 {
		goto a
	}
	a2 = l3 + 2
	switch d + -1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+a2<<2)))
	a3 = e4
Z:
	if a3 != 108 {
		goto a
	}
	a4 = l3 + 3
	switch d + -1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b+a4<<2)))
	a5 = e7
aa:
	if a5 != 115 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+ak<<2)))
	a6 = fa
ab:
	if a6 != 101 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 5
	m.G0 = e
	return 19571624
aQ:
	aj = l3 + 3
	if h <= aj {
		goto a
	}
	aV = l3 + 1
	switch d + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+aV<<2)))
	aW = eS
ac:
	if aW != 114 {
		goto a
	}
	aX = l3 + 2
	switch d + -1 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+aX<<2)))
	aY = eV
ad:
	if aY != 117 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto cq
	case 1:
		goto cr
	default:
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+aj<<2)))
	aZ = eY
ae:
	if aZ != 101 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 4
	m.G0 = e
	return 19571608
aP:
	ai = l3 + 3
	if h <= ai {
		goto a
	}
	aQ = l3 + 1
	switch d + -1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+aQ<<2)))
	aR = eJ
af:
	if aR != 117 {
		goto a
	}
	aS = l3 + 2
	switch d + -1 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+aS<<2)))
	aT = eM
ag:
	if aT != 108 {
		goto a
	}
	switch d + -1 {
	case 0:
		goto cw
	case 1:
		goto cx
	default:
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b+ai<<2)))
	aU = eP
ah:
	if aU != 108 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 4
	m.G0 = e
	return 19619644
aN:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(D+788)))
	if uint32(cJ) <= uint32(e) {
		goto n
	}
	if uint32(e) < uint32(cJ+-16384) {
		goto n
	}
	cK = 16878151
	ev = m.G0
	o = ev - 112
	m.G0 = o
	ew = *(*int32)(unsafe.Add(a, uint32(D+792)))
	if uint32(o) < uint32(ew) {
		goto cy
	}
	ah = D + 44
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ex != 0 {
		cM = 0
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	ey = *(*int32)(unsafe.Add(a, uint32(D+784)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cK
	ez = base.I32_div_s(ey-o, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ez
	eA = *(*int32)(unsafe.Add(a, _consts[50]))
	eB = Fn4459(m, D, eA, 16832682, o+16)
	a = m.M
	cL = -1
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + cL
	cM = cL
cz:
	m.G0 = o + 112
	if cM == 0 {
		goto n
	}
	m.G0 = e
	return 0
aR:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*int32)(unsafe.Add(a, uint32(C+788)))
	if uint32(cE) <= uint32(e) {
		goto o
	}
	if uint32(e) < uint32(cE+-16384) {
		goto o
	}
	cF = 16878202
	ej = m.G0
	n = ej - 112
	m.G0 = n
	ek = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if uint32(n) < uint32(ek) {
		goto cA
	}
	ag = C + 44
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if el != 0 {
		cH = 0
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	em = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cF
	en = base.I32_div_s(em-n, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = en
	eo = *(*int32)(unsafe.Add(a, _consts[50]))
	ep = Fn4459(m, C, eo, 16832682, n+16)
	a = m.M
	cG = -1
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eq + cG
	cH = cG
cB:
	m.G0 = n + 112
	if cH == 0 {
		goto o
	}
	m.G0 = e
	return 0
aJ:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(l0+8))))
	ei = Fn6182(m, l2, l3+1, eh, l4)
	a = m.M
	m.G0 = e
	return ei
o:
	eu = Fn6191(m, l0, l1, l2, l3+1, l4)
	a = m.M
	m.G0 = e
	return eu
cA:
	er = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cF
	es = base.I32_div_s(er-n, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	cI = n + 32
	et = Fn9512(m, cI, 80, 16832638, n)
	a = m.M
	Fn5245(m, 16868904, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eG = Fn6192(m, l0, l1, l2, l3+1, l4)
	a = m.M
	m.G0 = e
	return eG
cy:
	eD = *(*int32)(unsafe.Add(a, uint32(D+784)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cK
	eE = base.I32_div_s(eD-o, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	cN = o + 32
	eF = Fn9512(m, cN, 80, 16832638, o)
	a = m.M
	Fn5245(m, 16868904, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b+aQ<<1))))
	aR = eI
	goto af
cs:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b+aQ))))
	aR = eH
	goto af
cv:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<1))))
	aT = eL
	goto ag
cu:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b+aS))))
	aT = eK
	goto ag
cx:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(b+ai<<1))))
	aU = eO
	goto ah
cw:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	aU = eN
	goto ah
cn:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(b+aV<<1))))
	aW = eR
	goto ac
cm:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aV))))
	aW = eQ
	goto ac
cp:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(b+aX<<1))))
	aY = eU
	goto ad
co:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b+aX))))
	aY = eT
	goto ad
cr:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(b+aj<<1))))
	aZ = eX
	goto ae
cq:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b+aj))))
	aZ = eW
	goto ae
cf:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a0<<1))))
	a1 = e0
	goto Y
ce:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+a0))))
	a1 = eZ
	goto Y
ch:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2<<1))))
	a3 = e3
	goto Z
cg:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a2))))
	a3 = e2
	goto Z
cj:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a4<<1))))
	a5 = e6
	goto aa
ci:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a4))))
	a5 = e5
	goto aa
cl:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+ak<<1))))
	a6 = e9
	goto ab
ck:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ak))))
	a6 = e8
	goto ab
b9:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(b+a7<<1))))
	a8 = fc
	goto W
b8:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b+a7))))
	a8 = fb
	goto W
cb:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(b+al<<1))))
	a9 = ff
	goto X
ca:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b+al))))
	a9 = fe
	goto X
cc:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fi = Fn903(m, fh, E)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto ai
	}
	Fn2323(m, E)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fj + l3
	cQ = fi
	goto cd
bT:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(b+ba<<1))))
	bb = fl
	goto P
bS:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b+ba))))
	bb = fk
	goto P
bV:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(b+bc<<1))))
	bd = fo
	goto Q
bU:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b+bc))))
	bd = fn
	goto Q
bX:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(b+be<<1))))
	bf = fr
	goto R
bW:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b+be))))
	bf = fq
	goto R
bZ:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b+bg<<1))))
	bh = fu
	goto S
bY:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b+bg))))
	bh = ft
	goto S
b1:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(b+bi<<1))))
	bj = fx
	goto T
b0:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b+bi))))
	bj = fw
	goto T
b3:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(b+bk<<1))))
	bl = fA
	goto U
b2:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b+bk))))
	bl = fz
	goto U
b5:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(b+am<<1))))
	bm = fD
	goto V
b4:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b+am))))
	bm = fC
	goto V
b6:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fG = Fn903(m, fF, F)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto aj
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto aj
	}
	Fn2323(m, F)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fH + l3
	cT = fG
	goto b7
bB:
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+bn<<1))))
	bo = fJ
	goto H
bA:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b+bn))))
	bo = fI
	goto H
bD:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(b+bp<<1))))
	bq = fM
	goto I
bC:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b+bp))))
	bq = fL
	goto I
bF:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(b+br<<1))))
	bs = fP
	goto J
bE:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b+br))))
	bs = fO
	goto J
bH:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(b+bt<<1))))
	bu = fS
	goto K
bG:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b+bt))))
	bu = fR
	goto K
bJ:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(b+bv<<1))))
	bw = fV
	goto L
bI:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b+bv))))
	bw = fU
	goto L
bL:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(b+bx<<1))))
	by = fY
	goto M
bK:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b+bx))))
	by = fX
	goto M
bN:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+bz<<1))))
	bA = f1
	goto N
bM:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+bz))))
	bA = f0
	goto N
bP:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(b+an<<1))))
	bB = f4
	goto O
bO:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+an))))
	bB = f3
	goto O
bQ:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f7 = Fn903(m, f6, G)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto ak
	}
	Fn2323(m, G)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f8 + l3
	cW = f7
	goto bR
aS:
	f9 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = f9
	goto aV
aT:
	cX = 20
	goto aU
aX:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(c+l3<<1))))
	bC = gb
	goto s
aW:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c+l3))))
	bC = ga
	goto s
a1:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bF = gl
	goto t
a0:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bF = gk
	goto t
aZ:
	if 1029 < uint32(l3+5) {
		goto cC
	}
	q = l3<<4 + 19674560
i:
	if q == 0 {
		m.G0 = e
		return 0
	}
	c4 = 0
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, gj, gi, q)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		w = c4
		goto b
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		w = c4
		goto b
	}
	Fn2323(m, q)
	a = m.M
	m.G0 = e
	return 0
cC:
	if 2147483646 < uint32(l3+1073741823) {
		goto cD
	}
	gd = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53])))
	if aq == gd {
		goto cE
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53]))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54]))) = gf + -1
	Fn2386(m, aq)
	a = m.M
	ar = aq
cF:
	cZ = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = l3 ^ cZ - cZ
	c0 = 8
	*(*int32)(unsafe.Add(a, uint32(ar+c0))) = int32(uint32(l3)>>30)&2 | c0
	q = ar
	goto i
cD:
	H = Fn2589(m, 20)
	a = m.M
	if H != 0 {
		goto cG
	}
	gh = Fn4493(m)
	a = m.M
	q = 0
	goto i
cE:
	V = Fn2589(m, 16)
	a = m.M
	if V == 0 {
		gg = Fn4493(m)
		a = m.M
		q = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 19610276
	cY = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < cY {
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = cY + 1
cH:
	Fn2386(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 1
	ar = V
	goto cF
cG:
	c1 = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19610276
	c2 = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < c2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = c2 + 1
cI:
	Fn2386(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+8))) = int32(uint32(l3)>>30)&2 | 16
	bD = H + 12
	bE = l3 ^ c1 - c1
cJ:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE & 1073741823
	c3 = int32(uint32(bE) >> 30)
	if c3 != 0 {
		bD = bD + 4
		bE = c3
		goto cJ
	}
	q = H
	goto i
D:
	if b1 == 0 {
		v = aE
		b6 = dv
		goto E
	}
	Q = c + d*l3
	u = aE - l3
	if -1 < u {
		goto cK
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hm, 16884468)
	a = m.M
	t = hl
e:
	if t != 0 {
		goto cL
	}
	m.G0 = e
	return 0
al:
	dt = 1
	du = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if du == 19610276 {
		v = i
		b6 = dt
		goto E
	}
	b1 = du
	aE = i
	dv = dt
	goto D
f:
	if ao <= i {
		goto p
	}
	switch d + -1 {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	bU = gY
am:
	if bU == 101 {
		goto cO
	}
	switch d + -1 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	bV = g1
an:
	if bV != 69 {
		goto p
	}
cO:
	s = i + 1
	if ao <= s {
		x = s
		goto ao
	}
	switch d + -1 {
	case 0:
		goto cR
	case 1:
		goto cS
	default:
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	bW = g4
ap:
	if bW == 45 {
		goto cT
	}
	switch d + -1 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	bX = g7
aq:
	if bX != 43 {
		x = s
		goto ao
	}
cT:
	x = i + 2
ao:
	if h <= x {
		X = x
		goto q
	}
	dn = d + -1
	aA = c + x<<2
	O = x
	aB = x << 1
cW:
	switch dn {
	case 0:
		goto cX
	case 1:
		goto cY
	default:
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aA)))
	bY = ha
ar:
	if uint32(bY) < 48 {
		X = O
		goto q
	}
	switch dn {
	case 0:
		goto cZ
	case 1:
		goto c0
	default:
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aA)))
	bZ = hd
as:
	if 57 < uint32(bZ) {
		X = O
		goto q
	}
	do = O + 1
	if h != do {
		aA = aA + 4
		O = do
		aB = aB + 2
		goto cW
	}
	X = h
q:
	dp = -1
	P = X + dp
	switch d + dp {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+P<<2)))
	b0 = hg
at:
	if uint32(b0) < 48 {
		goto p
	}
	switch d + -1 {
	case 0:
		goto c3
	case 1:
		goto c4
	default:
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+P<<2)))
	aC = hj
au:
	hk = base.B2i32(57 < uint32(aC))
	if hk&N != 0 {
		goto al
	}
	if 57 < uint32(aC) {
		goto c5
	}
	dq = X
c6:
	aD = dq
	goto C
bb:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j<<1))))
	bN = gI
	goto x
ba:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	bN = gH
	goto x
c7:
	if 1029 < uint32(l3+5) {
		goto c8
	}
	r = l3<<4 + 19674560
j:
	if r != 0 {
		goto c9
	}
	m.G0 = e
	return 0
u:
	switch d + -1 {
	case 0:
		goto da
	case 1:
		goto db
	default:
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bK = gz
av:
	if bK != 48 {
		goto c7
	}
	j = k + 1
	goto h
a3:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bG = gp
	goto v
a2:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bG = gn
	goto v
a4:
	bH = h
	goto a5
dc:
	j = I
	goto h
a8:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bI = gs
	goto w
a7:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	bI = gr
	goto w
a9:
	switch c8 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bJ = gw
aw:
	if 58 <= uint32(bJ) {
		goto dc
	}
	c9 = I + 1
	if h <= c9 {
		j = bH
		goto h
	}
	at = at + 2
	I = c9
	au = au + 4
	goto a6
de:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bJ = gv
	goto aw
dd:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	bJ = gu
	goto aw
db:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<1))))
	bK = gy
	goto av
da:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	bK = gx
	goto av
c9:
	dh = 0
	gF = *(*int32)(unsafe.Add(a, _consts[52]))
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, gG, gF, r)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		w = dh
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		w = dh
		goto b
	}
	Fn2323(m, r)
	a = m.M
	m.G0 = e
	return 0
c8:
	if 2147483646 < uint32(l3+1073741823) {
		goto df
	}
	gA = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[53])))
	if aw == gA {
		goto dg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[53]))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54]))) = gC + -1
	Fn2386(m, aw)
	a = m.M
	ax = aw
dh:
	dc = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = l3 ^ dc - dc
	dd = 8
	*(*int32)(unsafe.Add(a, uint32(ax+dd))) = int32(uint32(l3)>>30)&2 | dd
	r = ax
	goto j
df:
	J = Fn2589(m, 20)
	a = m.M
	if J != 0 {
		goto di
	}
	gE = Fn4493(m)
	a = m.M
	r = 0
	goto j
dg:
	W = Fn2589(m, 16)
	a = m.M
	if W == 0 {
		gD = Fn4493(m)
		a = m.M
		r = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 19610276
	db = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < db {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = db + 1
dj:
	Fn2386(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 1
	ax = W
	goto dh
di:
	de = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19610276
	df = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < df {
		goto dk
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = df + 1
dk:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = int32(uint32(l3)>>30)&2 | 16
	bL = J + 12
	bM = l3 ^ de - de
dl:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM & 1073741823
	dg = int32(uint32(bM) >> 30)
	if dg != 0 {
		bL = bL + 4
		bM = dg
		goto dl
	}
	r = J
	goto j
bd:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	bO = gL
	goto y
bc:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	bO = gK
	goto y
bf:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	bP = gO
	goto z
be:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	bP = gN
	goto z
k:
	i = bT
	N = 0
	goto f
bi:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	bR = gR
	goto A
bh:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	bR = gQ
	goto A
bk:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	bS = gU
	goto B
bj:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	bS = gT
	goto B
p:
	if N != 0 {
		goto al
	}
	aD = i
	goto C
cN:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<1))))
	bU = gX
	goto am
cM:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	bU = gW
	goto am
cQ:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<1))))
	bV = g0
	goto an
cP:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	bV = gZ
	goto an
cS:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	bW = g3
	goto ap
cR:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	bW = g2
	goto ap
cV:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1))))
	bX = g6
	goto aq
cU:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	bX = g5
	goto aq
cY:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	bY = g9
	goto ar
cX:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	bY = g8
	goto ar
c0:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	bZ = hc
	goto as
cZ:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	bZ = hb
	goto as
c2:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c+P<<1))))
	b0 = hf
	goto at
c1:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	b0 = he
	goto at
c4:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c+P<<1))))
	aC = hi
	goto au
c3:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	aC = hh
	goto au
c5:
	dq = i
	goto c6
cL:
	hu = Fn903(m, b1, t)
	a = m.M
	cr = hu
	cs = aE
	aa = t
	goto F
cK:
	switch d + -1 {
	case 0:
		goto dm
	case 1:
		goto dn
	default:
	case 3:
		goto do
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ht, 16921526)
	a = m.M
	b5 = hs
ax:
	t = b5
	goto e
do:
	hr = Fn3318(m, Q, u)
	a = m.M
	t = hr
	goto e
dn:
	hq = Fn3317(m, Q, u)
	a = m.M
	t = hq
	goto e
dm:
	switch u {
	case 0:
		b5 = 19697544
		goto ax
	case 1:
		goto dp
	default:
	}
	b2 = Q + u
	Y = Q
dq:
	dz = 127
	if uint32(b2) <= uint32(Y) {
		b4 = dz
		goto ay
	}
	if Y&3 == 0 {
		goto dr
	}
	b3 = Y
ds:
	ho = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if -1 < ho {
		Y = b3 + 1
		goto dq
	}
dt:
	b4 = 255
ay:
	R = Fn3297(m, u, b4)
	a = m.M
	if R != 0 {
		goto du
	}
	t = 0
	goto e
dp:
	dw = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	dx = dw & 255
	if dw < 0 {
		goto dv
	}
	dy = dx*24 + 19724404
dw:
	t = dy
	goto e
dv:
	dy = dx<<5 + 19723380
	goto dw
dr:
	Z = Y
dx:
	dA = Z + 4
	if uint32(b2) < uint32(dA) {
		goto dy
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if hn&-2139062144 == 0 {
		Z = dA
		goto dx
	}
	goto dt
dy:
	if Z == b2 {
		b4 = dz
		goto ay
	}
	b3 = Z
	goto ds
du:
	dB = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if dB&32 == 0 {
		goto dz
	}
	if dB&64 != 0 {
		goto dA
	}
	dC = 28
dB:
	dD = R + dC
dC:
	if u == 0 {
		b5 = R
		goto ax
	}
	base.MemoryCopy(m, dD, Q, u)
	t = R
	goto e
dz:
	hp = *(*int32)(unsafe.Add(a, uint32(R+28)))
	dD = hp
	goto dC
dA:
	dC = 20
	goto dB
bl:
	if l == 0 {
		f = 19690960
		goto l
	}
	if !(uint32(l) < 2147483631) {
		hx = 0
		hy = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, hy, 16905618)
		a = m.M
		f = hx
		goto l
	}
	y = Fn2589(m, l+17)
	a = m.M
	if y == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19575216
	dE = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < dE {
		goto dE
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = dE + 1
dE:
	Fn2386(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(y+8))) = l
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l+16))) = uint8(hz)
	dG = y
dF:
	dH = dG
dG:
	f = dH
	goto l
dD:
	dF = Fn4493(m)
	a = m.M
	if dF != 0 {
		dG = dF
		goto dF
	}
	dH = 0
	goto dG
bm:
	dN = l & 3
	if 4294967292 < uint32(l3-v) {
		cd = 0
		goto dH
	}
	aG = 0
dI:
	aH = f + aG
	aI = c + l3 + aG
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH+16))) = uint8(hF)
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	*(*uint8)(unsafe.Add(a, uint32(aH+17))) = uint8(hG)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	*(*uint8)(unsafe.Add(a, uint32(aH+18))) = uint8(hH)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	*(*uint8)(unsafe.Add(a, uint32(aH+19))) = uint8(hI)
	cc = aG + 4
	if l&2147483644 != cc {
		aG = cc
		goto dI
	}
	if dN == 0 {
		goto c
	}
	cd = cc
dH:
	dO = dN
	ce = cd + f + 16
	cf = c + (cd + l3)
dJ:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(hJ)
	dP = 1
	dQ = dO + -1
	if dQ != 0 {
		dO = dQ
		ce = ce + dP
		cf = cf + dP
		goto dJ
	}
	goto c
bn:
	dI = l & 3
	dJ = l3 << 1
	if 4294967292 < uint32(l3-v) {
		b9 = 0
		goto dK
	}
	S = c + dJ
	b7 = 0
dL:
	aF = f + b7
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aF+16))) = uint8(hA)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	*(*uint8)(unsafe.Add(a, uint32(aF+17))) = uint8(hB)
	dK = 4
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(S+dK))))
	*(*uint8)(unsafe.Add(a, uint32(aF+18))) = uint8(hC)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(S+6))))
	*(*uint8)(unsafe.Add(a, uint32(aF+19))) = uint8(hD)
	b8 = b7 + dK
	if l&2147483644 != b8 {
		S = S + 8
		b7 = b8
		goto dL
	}
	if dI == 0 {
		goto c
	}
	b9 = b8
dK:
	ca = b9 + f + 16
	cb = c + (b9<<1 + dJ)
	dL = dI
dM:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(hE)
	dM = dL + -1
	if dM != 0 {
		ca = ca + 1
		cb = cb + 2
		dL = dM
		goto dM
	}
	goto c
br:
	h0 = Fn1831(m, f+16, 0, 10)
	a = m.M
	cr = h0
	cs = v
	aa = f
	goto F
bs:
	if dX&134217728 != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(f+8)))
		*(*int32)(unsafe.Add(a, uint32(g)+60)) = dY
		aK = f + 16
		aL = dY
		z = 0
		goto m
	}
	if cm == 19573120 {
		goto dN
	}
	hS = Fn2866(m, cm, 19573120)
	a = m.M
	if hS == 0 {
		goto dO
	}
dN:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = dZ
	hT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aK = hT
	aL = dZ
	z = 0
	goto m
dO:
	co = 0
	hU = Fn524(m, f, g+16, co)
	a = m.M
	if hU != 0 {
		goto dP
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cp
	hV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cq = Fn770(m, hV, cp)
	a = m.M
	if cq == 0 {
		Fn519(m, g+16)
		a = m.M
		A = co
		goto d
	}
	aK = cq + 16
	aL = cp
	z = cq
	goto m
dP:
	hW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	hY = *(*int32)(unsafe.Add(a, _consts[10]))
	hZ = Fn4454(m, hY, 17024053, g)
	a = m.M
	A = co
	goto d
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cx, ai, n, aj, ak, bc, cy, b, cz, bd, be, V, W, cA, cB, bf int32
	var t, bg, bh, bi, bj, al, bk, cC, bl, cD, bm, cE, X, Y, cF, cG int32
	var bn, o, bo, bp, bq, br, bs, am, bt, cH, bu, cI, bv, d, an, h int32
	var Z, j, u, v, cJ, cK, cL, ao, cM, cN, cO, ap, cP, cQ, cR, aq int32
	var cS, cT, cU, ar, as, cV, cW, cX, at, au, c, w, cY, cZ, c0, av int32
	var c1, E, F, P, bw, bx, by, bz, c2, x, c3, e, bA, bB, Q, bC int32
	var bD, k, y, z, aw, ax, c4, c5, c6, ay, c7, c8, c9, az, da, db int32
	var dc, aA, dd, de, df, aB, bE, bF, aC, dg, dh, di, aD, aE, A, G int32
	var H, dj, dk, dl, aF, dm, dn, do, aG, dp, dq, dr, aH, ds, dt, du int32
	var aI, aJ, aa, f, dv, ab, ac, dw, dx, bG, bH, bI, aK, bJ, bK, p int32
	var dy, dz, dA, dB, bL, bM, bN, bO, aL, bP, dC, bQ, dD, ad, i, dE int32
	var dF, bR, dG, bS, aM, dH, dI, aN, bT, bU, aO, dJ, dK, dL, bV, bW int32
	var dM, aP, bX, bY, bZ, b0, R, b1, b2, b3, q, g, r, aQ, aR, dN int32
	var dO, dP, aS, dQ, dR, dS, aT, dT, dU, dV, aU, dW, dX, dY, aV, b4 int32
	var b5, aW, dZ, d0, d1, aX, d2, d3, d4, aY, b6, aZ, s, B, C, d5 int32
	var d6, d7, a0, d8, d9, ea, a1, eb, ec, ed, a2, ee, ef, eg, a3, b7 int32
	var a4, eh, ei, ej, a5, ek, I, J, S, b8, b9, ca, cb, ae, af, cc int32
	var el, a6, cd, ce, cf, a7, cg, ch, a8, em, K, L, T, ci, cj, ck int32
	var cl, a9, en, N, O, U, cm, cn, co, cp, ba, ag, ah, cq, cr, D int32
	var cs, ct, cu, cv, cw, bb, l int32
	cx = m.G0
	ai = 16
	n = cx - ai
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2+ai)))
	if ak&32 == 0 {
		goto aj
	}
	if ak&64 != 0 {
		goto ak
	}
	bc = 28
al:
	b = l2 + bc
am:
	cz = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aj == 19619644 {
		goto an
	}
	bd = 0
	be = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
	if W == be {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58]))) = cB + -1
	Fn2386(m, W)
	a = m.M
	t = W
ap:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = t + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = al
	bk = t + -4
	cC = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | cC&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bd
	bl = bg + 3824
	cD = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cD + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = al
	bm = t
aq:
	d = bm
ar:
	if d != 0 {
		goto as
	}
	l = 0
b:
	m.G0 = n + 16
	return l
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = cy
	goto am
ak:
	bc = 20
	goto al
an:
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if Y == cE {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = cG + -1
	Fn2386(m, Y)
	a = m.M
	o = Y
au:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = o + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = am
	bt = o + -4
	cH = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | cH&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bo
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bo
	bu = bp + 3824
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = am
	bv = o
av:
	d = bv
	goto ar
aw:
	bm = be
	goto aq
ao:
	bf = Fn4588(m, 19608672)
	a = m.M
	if bf == 0 {
		goto aw
	}
	t = bf
	goto ap
at:
	bn = Fn4588(m, 19611248)
	a = m.M
	if bn != 0 {
		o = bn
		goto au
	}
	Fn1928(m, 19614452)
	a = m.M
	bv = 0
	goto av
as:
	an = int32(uint32(ak)>>2) & 7
	h = cz + -1
	if h < l3 {
		au = l3
		goto x
	}
	Z = an + -1
	j = l3
	u = l3 << 1
	v = b + l3<<2
ax:
	switch Z {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = cL
y:
	if ao == 32 {
		goto f
	}
	switch Z {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = cO
z:
	if ap == 9 {
		goto f
	}
	switch Z {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = cR
A:
	if aq == 10 {
		goto f
	}
	switch Z {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = cU
B:
	if ar != 13 {
		goto aG
	}
f:
	as = j + 1
	if as <= h {
		j = as
		u = u + 2
		v = v + 4
		goto ax
	}
	au = as
x:
	c = an + -1
	w = au
aH:
	if h < w {
		goto aI
	}
	switch c {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	av = c0
C:
	if av == 34 {
		goto aL
	}
aI:
	c1 = m.G0
	E = c1 - 16
	m.G0 = E
	F = Fn4823(m, 19697660, 19698456)
	a = m.M
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(E))) = 16817542
	P = Fn909(m, F, 16866103, E)
	a = m.M
	if P == 0 {
		goto h
	}
	Fn4462(m, F, P)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto h
	}
	Fn2323(m, P)
	a = m.M
h:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
g:
	m.G0 = E + 16
a:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu <= 1073741823 {
		goto aM
	}
	l = 0
	goto b
i:
	Fn2323(m, d)
	a = m.M
	l = bb
	goto b
c:
	if D == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto a
	}
	Fn2323(m, D)
	a = m.M
	goto a
D:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		D = ag
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		D = ag
		goto c
	}
	Fn2323(m, ah)
	a = m.M
	D = ag
	goto c
E:
	if e == 0 {
		D = ba
		goto c
	}
	ag = ba
	ah = e
	goto D
F:
	ba = 0
	goto E
j:
	en = m.G0
	N = en - 16
	m.G0 = N
	O = Fn4823(m, 19697660, 19698456)
	a = m.M
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(N))) = 16841265
	U = Fn909(m, O, 16866103, N)
	a = m.M
	if U == 0 {
		goto l
	}
	Fn4462(m, O, U)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto l
	}
	Fn2323(m, U)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto k
	}
	Fn2323(m, O)
	a = m.M
k:
	m.G0 = N + 16
	goto F
m:
	em = m.G0
	K = em - 16
	m.G0 = K
	L = Fn4823(m, 19697660, 19698456)
	a = m.M
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(K))) = 16841289
	T = Fn909(m, L, 16866103, K)
	a = m.M
	if T == 0 {
		goto o
	}
	Fn4462(m, L, T)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto o
	}
	Fn2323(m, T)
	a = m.M
o:
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		goto n
	}
	Fn2323(m, L)
	a = m.M
n:
	m.G0 = K + 16
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cc + 1
	if aj == 19619644 {
		goto aN
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a6 = Fn903(m, el, d)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		l = a6
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce == 0 {
		bb = a6
		goto i
	}
	l = a6
	goto b
aG:
	switch an + -1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	at = cX
H:
	if at == 125 {
		cc = j
		goto G
	}
	au = j
	goto x
az:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ao = cK
	goto y
ay:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ao = cJ
	goto y
aB:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ap = cN
	goto z
aA:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ap = cM
	goto z
aD:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	aq = cQ
	goto A
aC:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aq = cP
	goto A
aF:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	ar = cT
	goto B
aE:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ar = cS
	goto B
aP:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	at = cW
	goto H
aO:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	at = cV
	goto H
aL:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(l0+8))))
	x = Fn6182(m, l2, w+1, c2, n+12)
	a = m.M
	if x == 0 {
		goto a
	}
	c3 = Fn1998(m, l1, x, x, n+8, 1)
	a = m.M
	if -1 < c3 {
		goto aQ
	}
	ag = 0
	ah = x
	goto D
aK:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	av = cZ
	goto C
aJ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
	av = cY
	goto C
aQ:
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto I
	}
	Fn2323(m, x)
	a = m.M
I:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h < Q {
		a9 = Q
		goto j
	}
	bC = Q << 2
	bD = Q << 1
	k = Q
	y = bD
	z = b + bC
	aw = bC + 4
	ax = b + 2 + bD
aR:
	switch c {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = c6
J:
	if ay == 32 {
		goto p
	}
	switch c {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	az = c9
K:
	if az == 9 {
		goto p
	}
	switch c {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = dc
L:
	if aA == 10 {
		goto p
	}
	switch c {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = df
M:
	if aB != 13 {
		goto a0
	}
p:
	bE = 4
	bF = 2
	aC = k + 1
	if aC <= h {
		k = aC
		y = y + bF
		z = z + bE
		aw = aw + bE
		ax = ax + bF
		goto aR
	}
	a9 = aC
	goto j
a0:
	switch c {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = di
N:
	if aD != 58 {
		a9 = k
		goto j
	}
	aE = k + 1
	if h < aE {
		aa = aE
		goto O
	}
	A = aE
	G = aw
	H = ax
a3:
	switch c {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aF = dl
P:
	if aF == 32 {
		goto q
	}
	switch c {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aG = do
Q:
	if aG == 9 {
		goto q
	}
	switch c {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aH = dr
R:
	if aH == 10 {
		goto q
	}
	switch c {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(b+G)))
	aI = du
S:
	if aI != 13 {
		aa = A
		goto O
	}
q:
	aJ = A + 1
	if aJ <= h {
		A = aJ
		G = G + 4
		H = H + 2
		goto a3
	}
	aa = aJ
O:
	f = Fn6188(m, l0, l1, l2, aa, n+12)
	a = m.M
	if f == 0 {
		goto F
	}
	if aj == 19619644 {
		goto bc
	}
	dv = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	if ac == dv {
		goto bd
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60]))) = dx + -1
	Fn2386(m, ac)
	a = m.M
	p = ac
be:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = f
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	dy = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+85))))
	if dz&64 != 0 {
		goto bf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+85))))
	if dB&64 == 0 {
		ad = p
		goto d
	}
bf:
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+3836)))
	bN = bM + 4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aL = p + -8
	*(*int32)(unsafe.Add(a, uint32(bO))) = aL
	bP = p + -4
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO | dC&3
	bQ = bL + 3824
	dD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = aL
	i = p
bg:
	if i == 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+84)))
	if dF&33554432 == 0 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR + 1
bh:
	dG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = d + 8
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dG <= aM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = aM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(dH+aM<<2))) = i
	aN = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto V
	}
	Fn2323(m, i)
	a = m.M
V:
	if aN != -1 {
		goto e
	}
	ae = aa
	af = 0
r:
	if af != 0 {
		w = ae
		goto aH
	}
	goto a
aT:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	ay = c5
	goto J
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	ay = c4
	goto J
aV:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	az = c8
	goto K
aU:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	az = c7
	goto K
aX:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aA = db
	goto L
aW:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aA = da
	goto L
aZ:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aB = de
	goto M
aY:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aB = dd
	goto M
a2:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	aD = dh
	goto N
a1:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	aD = dg
	goto N
a5:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aF = dk
	goto P
a4:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aF = dj
	goto P
a7:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aG = dn
	goto Q
a6:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aG = dm
	goto Q
a9:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aH = dq
	goto R
a8:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aH = dp
	goto R
bb:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aI = dt
	goto S
ba:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	aI = ds
	goto S
e:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h < R {
		a8 = R
		goto m
	}
	b1 = R << 1
	b2 = 2
	b3 = R << (uint(b2) % 32)
	q = b1
	g = R
	r = b + b3
	aQ = b + 4 + b3
	aR = b1 + b2
bj:
	switch c {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = dP
W:
	if aS == 32 {
		goto s
	}
	switch c {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = dS
X:
	if aT == 9 {
		goto s
	}
	switch c {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = dV
Y:
	if aU == 10 {
		goto s
	}
	switch c {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = dY
Z:
	if aV != 13 {
		goto bs
	}
s:
	b4 = 2
	b5 = 4
	aW = g + 1
	if aW <= h {
		q = q + b4
		g = aW
		r = r + b5
		aQ = aQ + b5
		aR = aR + b4
		goto bj
	}
	a8 = aW
	goto m
bc:
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if dJ&32 != 0 {
		goto bt
	}
	if aO == 19614240 {
		goto bu
	}
	dK = Fn2866(m, aO, 19614240)
	a = m.M
	if dK == 0 {
		goto bv
	}
bu:
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dL, 16789825)
	a = m.M
	aP = -1
aa:
	if aP < 0 {
		ba = f
		goto E
	}
	if e == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
	goto e
d:
	i = ad
	goto bg
bd:
	bG = Fn4590(m, 19637168, 2)
	a = m.M
	if bG != 0 {
		p = bG
		goto be
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto ab
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto ab
	}
	Fn2323(m, e)
	a = m.M
ab:
	aK = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		ad = aK
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		ad = aK
		goto d
	}
	Fn2323(m, f)
	a = m.M
	ad = aK
	goto d
T:
	Fn4503(m, 16937432, 569)
	a = m.M
	aN = -1
	goto U
bi:
	dI = Fn1700(m, d, i)
	a = m.M
	aN = dI
	goto U
bt:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
bw:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
bx:
	dM = Fn1946(m, d, e, f)
	a = m.M
	aP = dM
	goto aa
bv:
	Fn4503(m, 16937485, 2799)
	a = m.M
	aP = -1
	goto aa
bs:
	switch c {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = d1
ac:
	if aX != 125 {
		goto bA
	}
	cc = g
	goto G
bl:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aS = dO
	goto W
bk:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aS = dN
	goto W
bn:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aT = dR
	goto X
bm:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aT = dQ
	goto X
bp:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aU = dU
	goto Y
bo:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aU = dT
	goto Y
br:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aV = dX
	goto Z
bq:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aV = dW
	goto Z
bz:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aX = d0
	goto ac
by:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aX = dZ
	goto ac
bA:
	switch c {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = d4
ad:
	if aY != 44 {
		a8 = g
		goto m
	}
	b6 = 1
	aZ = g + b6
	if h < aZ {
		ae = aZ
		af = b6
		goto r
	}
	s = aZ
	B = aQ
	C = aR
bD:
	switch c {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = d7
ae:
	if a0 == 32 {
		goto u
	}
	switch c {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	a1 = ea
af:
	if a1 == 9 {
		goto u
	}
	switch c {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	a2 = ed
ag:
	if a2 == 10 {
		goto u
	}
	switch c {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	a3 = eg
ah:
	if a3 != 13 {
		goto bM
	}
u:
	b7 = 1
	a4 = s + b7
	if a4 <= h {
		s = a4
		B = B + 4
		C = C + 2
		goto bD
	}
	ae = a4
	af = b7
	goto r
bC:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aY = d3
	goto ad
bB:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	aY = d2
	goto ad
bM:
	switch c {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = ej
ai:
	if a5 != 125 {
		ae = s
		af = 1
		goto r
	}
	ek = m.G0
	I = ek - 16
	m.G0 = I
	J = Fn4823(m, 19697660, 19698456)
	a = m.M
	if J == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(I))) = 16797134
	S = Fn909(m, J, 16866103, I)
	a = m.M
	if S == 0 {
		goto w
	}
	Fn4462(m, J, S)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto w
	}
	Fn2323(m, S)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto v
	}
	Fn2323(m, J)
	a = m.M
v:
	m.G0 = I + 16
	goto a
bF:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a0 = d6
	goto ae
bE:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a0 = d5
	goto ae
bH:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a1 = d9
	goto af
bG:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a1 = d8
	goto af
bJ:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a2 = ec
	goto ag
bI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a2 = eb
	goto ag
bL:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a3 = ef
	goto ah
bK:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a3 = ee
	goto ah
bO:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(b+C))))
	a5 = ei
	goto ai
bN:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	a5 = eh
	goto ai
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cf == 19619644 {
		l = d
		goto b
	}
	a7 = Fn903(m, cf, d)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		l = a7
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch == 0 {
		bb = a7
		goto i
	}
	l = a7
	goto b
aM:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	cw = 0
	if cv != 0 {
		l = cw
		goto b
	}
	bb = cw
	goto i
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, a3, y, aq, F, G, a4, a5, ar, k, as, at, au, av, K, aw int32
	var a6, ax, a7, c, L, ay, a8, b, H, a9, l, I, g, n, o, ba int32
	var bb, bc, N, bd, be, bf, O, bg, bh, bi, P, bj, bk, bl, Q, R int32
	var bm, bn, bo, S, T, az, e, bp, bq, aA, br, aB, U, bs, bt, V int32
	var J, aC, z, aD, aE, aF, d, h, i, W, X, f, bu, bv, bw, Y int32
	var bx, by, bz, Z, bA, bB, bC, aa, bD, bE, bF, ab, aG, aH, ac, bG int32
	var bH, bI, ad, bJ, bK, bL, ae, af, j, p, q, bM, bN, bO, ag, bP int32
	var bQ, bR, ah, bS, bT, bU, ai, bV, bW, bX, aj, ak, bY, bZ, b0, al int32
	var b1, s, t, A, aI, aJ, aK, aL, aM, am, aN, B, b2, b3, b4, an int32
	var b5, u, v, C, aO, aP, aQ, aR, aS, ao, aT, aU, ap, b6, w, x int32
	var D, aV, aW, aX, aY, aZ, a0, a1, a2, r int32
	E = 0
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	aq = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	if G == aq {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))) = a5 + -1
	Fn2386(m, G)
	a = m.M
	k = G
K:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	K = k + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	aw = k + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | a6&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = E
	*(*int32)(unsafe.Add(a, uint32(k+8))) = E
	ax = as + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	c = k
L:
	if c == 0 {
		r = E
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if L&32 == 0 {
		goto M
	}
	if L&64 != 0 {
		goto N
	}
	ay = 28
O:
	b = l2 + ay
P:
	H = int32(uint32(L)>>2) & 7
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	l = a9 + -1
	if l < l3 {
		T = l3
		goto m
	}
	I = H + -1
	g = l3
	n = l3 << 1
	o = b + l3<<2
Q:
	switch I {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	N = bc
n:
	if N == 32 {
		goto c
	}
	switch I {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	O = bf
o:
	if O == 9 {
		goto c
	}
	switch I {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	P = bi
p:
	if P == 10 {
		goto c
	}
	switch I {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = bl
q:
	if Q != 13 {
		goto Z
	}
c:
	R = g + 1
	if R <= l {
		g = R
		n = n + 2
		o = o + 4
		goto Q
	}
	T = R
m:
	az = Fn6188(m, l0, l1, l2, T, y+12)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
aa:
	if e == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+84)))
	if bq&33554432 == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ab:
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = c + 8
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	if br <= U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = U + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bs+U<<2))) = e
	V = 0
s:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if V == -1 {
		goto ad
	}
	if 1073741823 < J {
		goto t
	}
	aC = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if l < z {
		ap = z
		goto u
	}
	aD = z << 1
	aE = 2
	aF = z << (uint(aE) % 32)
	d = z
	h = aD
	i = b + aF
	W = b + 4 + aF
	X = aD + aE
ae:
	f = H + -1
	switch f {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = bw
v:
	if Y == 32 {
		goto d
	}
	switch f {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = bz
w:
	if Z == 9 {
		goto d
	}
	switch f {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = bC
x:
	if aa == 10 {
		goto d
	}
	switch f {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = bF
y:
	if ab != 13 {
		goto an
	}
d:
	aG = 2
	aH = 4
	ac = d + 1
	if ac <= l {
		d = ac
		h = h + aG
		i = i + aH
		W = W + aH
		X = X + aG
		goto ae
	}
	ap = ac
u:
	b6 = m.G0
	w = b6 - 16
	m.G0 = w
	x = Fn4823(m, 19697660, 19698456)
	a = m.M
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = 16841289
	D = Fn909(m, x, 16866103, w)
	a = m.M
	if D == 0 {
		goto f
	}
	Fn4462(m, x, D)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto f
	}
	Fn2323(m, D)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto e
	}
	Fn2323(m, x)
	a = m.M
e:
	m.G0 = w + 16
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		r = E
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = 0
	if a0 != 0 {
		r = a1
		goto b
	}
	a2 = a1
ao:
	Fn2323(m, c)
	a = m.M
	r = a2
b:
	m.G0 = y + 16
	return r
ap:
	c = aq
	goto L
J:
	ar = Fn4588(m, 19608672)
	a = m.M
	if ar == 0 {
		goto ap
	}
	k = ar
	goto K
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = a8
	goto P
N:
	ay = 20
	goto O
z:
	switch H + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+B<<2)))
	an = b4
A:
	if an == 93 {
		goto as
	}
	b5 = m.G0
	u = b5 - 16
	m.G0 = u
	v = Fn4823(m, 19697660, 19698456)
	a = m.M
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = 16887983
	C = Fn909(m, v, 16866103, u)
	a = m.M
	if C == 0 {
		goto h
	}
	Fn4462(m, v, C)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto g
	}
	Fn2323(m, v)
	a = m.M
g:
	m.G0 = u + 16
	goto a
Z:
	switch H + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	S = bo
B:
	if S == 93 {
		B = g
		goto z
	}
	T = g
	goto m
S:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	N = bb
	goto n
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	N = ba
	goto n
U:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	O = be
	goto o
T:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	O = bd
	goto o
W:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	P = bh
	goto p
V:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	P = bg
	goto p
Y:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	Q = bk
	goto q
X:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	Q = bj
	goto q
au:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	S = bn
	goto B
at:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	S = bm
	goto B
r:
	Fn4503(m, 16937432, 569)
	a = m.M
	V = -1
	goto s
ac:
	bt = Fn1700(m, c, e)
	a = m.M
	V = bt
	goto s
i:
	aN = Fn6188(m, l0, l1, l2, am, y+12)
	a = m.M
	if aN != 0 {
		e = aN
		goto aa
	}
	goto a
ad:
	if 1073741823 < J {
		goto a
	}
	aM = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
an:
	switch f {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = bI
C:
	if ad == 93 {
		B = d
		goto z
	}
	switch f {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bL
D:
	if ae != 44 {
		ap = d
		goto u
	}
	af = d + 1
	if l < af {
		am = af
		goto i
	}
	j = af
	p = W
	q = X
az:
	switch f {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = bO
E:
	if ag == 32 {
		goto j
	}
	switch f {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bR
F:
	if ah == 9 {
		goto j
	}
	switch f {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = bU
G:
	if ai == 10 {
		goto j
	}
	switch f {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = bX
H:
	if aj != 13 {
		goto aI
	}
j:
	ak = j + 1
	if ak <= l {
		j = ak
		p = p + 4
		q = q + 2
		goto az
	}
	am = ak
	goto i
ag:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	Y = bv
	goto v
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	Y = bu
	goto v
ai:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	Z = by
	goto w
ah:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	Z = bx
	goto w
ak:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	aa = bB
	goto x
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	aa = bA
	goto x
am:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ab = bE
	goto y
al:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ab = bD
	goto y
aw:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ad = bH
	goto C
av:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ad = bG
	goto C
ay:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	ae = bK
	goto D
ax:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	ae = bJ
	goto D
aI:
	switch f {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	al = b0
I:
	if al != 93 {
		am = j
		goto i
	}
	b1 = m.G0
	s = b1 - 16
	m.G0 = s
	t = Fn4823(m, 19697660, 19698456)
	a = m.M
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = 16781160
	A = Fn909(m, t, 16866103, s)
	a = m.M
	if A == 0 {
		goto l
	}
	Fn4462(m, t, A)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto l
	}
	Fn2323(m, A)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	m.G0 = s + 16
	goto a
aB:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ag = bN
	goto E
aA:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ag = bM
	goto E
aD:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ah = bQ
	goto F
aC:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ah = bP
	goto F
aF:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	ai = bT
	goto G
aE:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	ai = bS
	goto G
aH:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	aj = bW
	goto H
aG:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aj = bV
	goto H
aK:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	al = bZ
	goto I
aJ:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	al = bY
	goto I
ar:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+B<<1))))
	an = b3
	goto A
aq:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	an = b2
	goto A
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = B + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aS == 19619644 {
		r = c
		goto b
	}
	ao = Fn903(m, aS, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		r = ao
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a2 = ao
		goto ao
	}
	r = ao
	goto b
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Ar, bb, bw, As, At, aP, Au, g0, nd, ne, Av, nf, ng, Aw, Ax, nh int32
	var ni, e, as, k, at, g, au, aG, av, b, aw, G, o, j, ag, c int32
	var q, F, ax, aH, ay, ao, az, aI, aA, B, aB, al, aC, z, aD, am int32
	var aE, d, r, h, s, l, P, p, aF, f, t, i, ah, n, ai, Ay int32
	var Az, AA, AB, g1, nj, nk, AC, g2, nl, nm, AD, g3, g4, nn, no, AE int32
	var g5, g6, g7, np, nq, AF, g8, AG, ce, dG, bc, cf, AH, e2, nr, AI int32
	var AJ, ns, nt, nu, AK, AL, AM, nv, g9, ha, nw, nx, AN, dH, ny, hb int32
	var AO, dI, e3, bd, dJ, AP, AQ, nz, AR, nA, AS, AT, AU, nB, be, bx int32
	var hc, cR, nC, nD, AV, hd, nE, nF, nG, AW, he, nH, nI, nJ, AX, hf int32
	var nK, AY, dK, cS, dL, nL, AZ, A0, A1, A2, nM, cT, dM, hg, e4, nN int32
	var nO, A3, hh, nP, A4, e5, dN, e6, hi, A5, A6, A7, A8, e7, nQ, hj int32
	var hk, cU, dO, e8, hl, nR, nS, A9, hm, nT, Ba, hn, dP, ho, hp, nU int32
	var nV, Bb, Bc, Bd, nW, nX, nY, Be, hq, nZ, n0, n1, Bf, hr, n2, Bg int32
	var dQ, cg, dR, n3, n4, n5, hs, ht, hu, hv, Bh, hw, n6, hx, hy, hz int32
	var hA, cV, bR, dS, dT, Bi, Bj, hB, dU, hC, hD, n7, hE, Bk, cW, hF int32
	var hG, n8, n9, Bl, hH, hI, oa, ob, Bm, hJ, hK, oc, od, Bn, hL, Bo int32
	var ch, dV, ci, cj, oe, Bp, hM, of, og, oh, oi, dW, e9, fa, cX, hN int32
	var hO, by, Bq, Br, oj, Bs, fb, hP, cY, fc, ok, ol, om, on, oo, op int32
	var Bt, oq, hQ, or, hR, os, ot, ou, ov, hS, ow, dX, cZ, fd, fe, hT int32
	var Bu, hU, hV, hW, ox, oy, hX, Bv, Bw, oz, oA, Bx, oB, ff, hY, oC int32
	var oD, By, hZ, h0, oE, oF, Bz, h1, h2, oG, oH, BA, h3, BB, dY, bz int32
	var c0, c1, BC, dZ, BD, h4, oI, oJ, BE, BF, BG, h5, oK, h6, h7, oL int32
	var BH, oM, BI, BJ, oN, oO, oP, oQ, oR, oS, oT, oU, ck, h8, h9, ia int32
	var ib, oV, oW, ic, oX, BK, oY, BL, id, ie, c2, oZ, BM, fg, fh, BN int32
	var o0, BO, BP, o1, o2, BQ, u, o3, c3, fi, BR, bS, o4, BS, BT, BU int32
	var o5, BV, BW, o6, BX, o7, BY, BZ, B0, o8, B1, B2, ig, o9, ih, B3 int32
	var pa, pb, B4, B5, pc, pd, pe, aQ, B6, B7, B8, B9, Ca, Cb, Cc, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, pf, ii, ij, pg, ph, pi, ik, ap, aR, il int32
	var im, in, Ck, pj, fj, pk, pl, d0, io, bT, pm, aJ, fk, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, Cl, pO, pP, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, Cm, fl, fm, p0, ip, p1, p2, Cn, p3, fn, p4 int32
	var p5, Co, Cp, fo, p6, iq, p7, p8, Cq, p9, d1, ir, is, it, iu, qa int32
	var qb, Cr, iv, qc, qd, qe, qf, d2, fp, qg, iw, ix, cl, d3, fq, qh int32
	var fr, qi, Cs, Ct, iy, iz, iA, iB, iC, d4, qj, qk, c4, ql, Cu, qm int32
	var qn, cm, fs, qo, Cv, Cw, bA, iD, d5, qp, qq, iE, qr, iF, Cx, qs int32
	var qt, qu, iG, qv, iH, qw, iI, qx, iJ, iK, qy, Cy, iL, Cz, CA, CB int32
	var qz, aj, CC, qA, iM, iN, iO, c5, iP, iQ, CD, bB, iR, qB, CE, qC int32
	var iS, ft, d6, d7, c6, bC, qD, qE, fu, qF, fv, iT, qG, CF, fw, qH int32
	var qI, iU, qJ, bU, bV, bW, ba, qK, a6, iV, qL, qM, qN, fx, iW, iX int32
	var fy, qO, CG, qP, qQ, iY, iZ, qR, i0, qS, qT, i1, CH, qU, CI, qV int32
	var fz, i2, i3, fA, qW, CJ, qX, qY, i4, qZ, q0, q1, q2, q3, q4, q5 int32
	var fB, i5, i6, fC, q6, CK, q7, q8, i7, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ri, i8, i9, ja, jb, c7, c8, jc, jd, rj, rk, fD, rl, c9 int32
	var rm, rn, ro, rp, je, jf, jg, jh, ji, jj, da, db, dc, dd, CL, CM int32
	var CN, v, rq, rr, de, fE, CO, bX, rs, CP, CQ, CR, rt, CS, CT, ru int32
	var CU, rv, CV, CW, CX, rw, CY, CZ, jk, rx, ry, jl, C0, rz, rA, C1 int32
	var C2, rB, rC, rD, C3, aS, aT, C4, C5, C6, C7, C8, C9, Da, Db, Dc int32
	var Dd, De, Df, Dg, Dh, rE, jm, jn, rF, rG, rH, jo, aq, aU, aM, jp int32
	var jq, jr, Di, rI, fF, rJ, rK, d8, js, bY, rL, aK, fG, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, sc, jt, sd, se, sf, sg, sh, si, sj int32
	var sk, sl, sm, sn, so, Dj, fH, fI, sp, ju, sq, sr, Dk, ss, fJ, st int32
	var su, Dl, Dm, jv, jw, sv, jx, sw, sx, Dn, sy, d9, jy, jz, jA, jB int32
	var sz, sA, Do, jC, sB, sC, sD, sE, ea, fK, sF, jD, jE, cn, eb, fL int32
	var sG, fM, sH, Dp, Dq, jF, jG, jH, jI, jJ, ec, sI, sJ, df, sK, Dr int32
	var sL, sM, co, fN, sN, Ds, Dt, bD, jK, ed, sO, sP, jL, sQ, jM, Du int32
	var sR, sS, sT, jN, sU, jO, sV, jP, sW, jQ, jR, sX, Dv, jS, Dw, Dx int32
	var Dy, sY, ak, Dz, DA, DB, ee, bZ, DC, w, sZ, s0, dg, fO, DD, b0 int32
	var s1, DE, DF, DG, s2, DH, DI, s3, DJ, s4, DK, DL, DM, s5, DN, DO int32
	var jT, s6, s7, jU, DP, s8, s9, DQ, DR, ta, tb, tc, DS, aV, aW, DT int32
	var DU, DV, DW, DX, DY, DZ, D0, D1, D2, D3, D4, D5, D6, td, jV, jW int32
	var te, tf, tg, jX, ar, aX, aN, jY, jZ, j0, D7, th, fP, ti, tj, ef int32
	var j1, bE, tk, aL, fQ, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int32
	var tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL int32
	var j2, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, D8, fR, fS int32
	var tY, j3, tZ, t0, D9, t1, fT, t2, t3, Ea, Eb, j4, j5, t4, j6, t5 int32
	var t6, Ec, t7, eg, j7, j8, j9, ka, t8, t9, Ed, kb, ua, ub, uc, ud int32
	var eh, fU, ue, kc, kd, cp, ei, fV, uf, fW, ug, Ee, Ef, ke, kf, kg int32
	var kh, ki, ej, uh, ui, dh, uj, Eg, uk, ul, cq, fX, um, Eh, Ei, bF int32
	var kj, ek, un, uo, kk, up, kl, Ej, uq, ur, us, km, ut, kn, uu, ko int32
	var uv, kp, kq, uw, Ek, kr, El, Em, En, ux, af, Eo, uy, uz, uA, uB int32
	var uC, Q, bG, bH, cr, R, b1, el, cs, ct, cu, cv, cw, cx, cy, cz int32
	var di, dj, bI, bJ, b2, bK, aY, fY, em, uD, aZ, a3, b3, ks, fZ, uE int32
	var uF, f0, uG, uH, Ep, uI, f1, Eq, Er, uJ, uK, uL, Es, Et, Eu, kt int32
	var ae, en, dk, Ev, Ew, ku, b4, uM, uN, uO, bL, bf, eo, kv, Ex, f2 int32
	var uP, ep, Ey, kw, uQ, uR, uS, dl, kx, eq, a7, Ez, EA, uT, ky, cA int32
	var f3, uU, uV, uW, kz, f4, kA, uX, kB, EB, uY, uZ, f5, u0, u1, u2 int32
	var kC, EC, u3, u4, u5, u6, kD, dm, u7, u8, cB, er, ED, u9, kE, EE int32
	var f6, bM, kF, va, cC, cD, cE, es, vb, a4, EF, kG, kH, kI, kJ, vc int32
	var vd, ve, vf, vg, vh, kK, kL, vi, EG, vj, kM, vk, vl, kN, vm, vn int32
	var bg, bh, vo, EH, vp, EI, vq, EJ, vr, EK, vs, EL, vt, EM, vu, EN int32
	var vv, EO, vw, vx, vy, vz, f7, vA, kO, kP, vB, EP, vC, kQ, vD, vE int32
	var kR, vF, vG, bi, bj, vH, EQ, vI, ER, vJ, ES, vK, ET, vL, EU, vM int32
	var EV, vN, EW, vO, EX, vP, vQ, vR, f8, kS, kT, kU, vS, EY, vT, vU int32
	var vV, vW, kV, vX, vY, bk, bl, vZ, EZ, v0, E0, v1, E1, v2, E2, v3 int32
	var E3, v4, E4, v5, E5, v6, E6, v7, v8, v9, kW, wa, wb, kX, kY, wc int32
	var E7, wd, kZ, we, wf, k0, wg, wh, bm, bn, wi, E8, wj, E9, wk, Fa int32
	var wl, Fb, wm, Fc, wn, Fd, wo, Fe, wp, Ff, wq, wr, ws, et, b5, b6 int32
	var bo, wt, wu, Fg, k1, eu, ev, wv, Fh, ww, Fi, wx, Fj, wy, wz, wA int32
	var wB, k2, k3, k4, a0, a1, wC, Fk, wD, Fl, k5, Fm, wE, Fn, wF, Fo int32
	var wG, Fp, wH, Fq, wI, Fr, wJ, Fs, wK, Ft, wL, Fu, wM, Fv, wN, wO int32
	var wP, k6, cF, f9, ga, Fw, wQ, gb, wR, k7, k8, Fx, wS, Fy, k9, Fz int32
	var ew, wT, ex, wU, FA, wV, FB, FC, bN, bp, bq, bO, la, gc, lb, gd int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, w4, FD, FE, lc, w5, FF, w6, w7 int32
	var w8, ge, w9, gf, ld, xa, FG, gg, xb, xc, le, xd, ey, dn, cG, lf int32
	var br, do, xe, lg, xf, xg, xh, xi, xj, xk, gh, gi, xl, lh, FH, gj int32
	var xm, xn, xo, li, xp, xq, xr, xs, lj, xt, xu, FI, FJ, xv, ez, xw int32
	var eA, xx, xy, gk, xz, gl, gm, gn, xA, xB, FK, xC, lk, ll, lm, xD int32
	var bs, ln, eB, xE, xF, xG, xH, xI, xJ, xK, xL, dp, eC, lo, lp, cH int32
	var lq, lr, b7, FL, gp, xM, gq, ls, FM, lt, xN, lu, xO, xP, xQ, lv int32
	var xR, FN, FO, xS, xT, xU, xV, xW, xX, xY, dq, eD, eE, lw, aO, eF int32
	var gr, lx, ly, lz, lA, lB, lC, lD, lE, eG, eH, eI, eJ, dr, eK, eL int32
	var lF, xZ, FP, x0, x1, x2, gs, x3, gt, lG, x4, FQ, gu, x5, x6, lH int32
	var x7, eM, ds, cI, lI, bt, dt, x8, lJ, FR, x9, ya, yb, yc, yd, ye int32
	var gv, lK, yf, gw, FS, gx, yg, yh, yi, lL, yj, yk, yl, ym, lM, yn int32
	var yo, FT, FU, FV, lN, lO, yp, yq, lP, yr, gy, ys, yt, yu, FW, yv int32
	var lQ, lR, lS, yw, b8, lT, eN, yx, yy, yz, yA, yB, yC, yD, yE, du int32
	var eO, lU, lV, cJ, lW, lX, b9, gz, yF, gA, lY, FX, lZ, yG, l2, yH int32
	var yI, yJ, l3, yK, FY, FZ, yL, yM, yN, yO, yP, dv, eP, eQ, gB, an int32
	var dw, eR, gC, gD, gE, gF, gG, gH, gI, gJ, eS, eT, eU, eV, eW, cK int32
	var dx, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, l4, y2, eX int32
	var F0, F1, F2, l5, F3, F4, y3, F5, y4, l6, l7, y5, y6, l8, l9, y7 int32
	var cL, y8, ma, mb, y9, F6, za, zb, zc, zd, ze, mc, zf, bu, bv, zg int32
	var F7, zh, F8, zi, F9, zj, Ga, zk, Gb, zl, Gc, zm, Gd, zn, Ge, zo int32
	var zp, zq, md, zr, Gf, zs, me, mf, mg, mh, gK, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, Gg, zt, zu, zv int32
	var zw, zx, zy, zz, Gh, mz, mA, mB, zA, zB, zC, zD, zE, zF, zG, zH int32
	var zI, dy, mC, mD, dz, gL, gM, ca, gN, zJ, mE, Gi, gO, mF, Gj, gP int32
	var Gk, Gl, Gm, Gn, zK, zL, mG, mH, zM, zN, cb, gQ, gR, cM, Go, mI int32
	var mJ, mK, zO, mL, Gp, cN, Gq, Gr, Gs, Gt, zP, mM, mN, cc, gS, gT int32
	var cO, Gu, mO, mP, mQ, zQ, mR, Gv, cP, Gw, Gx, Gy, Gz, zR, mS, mT int32
	var cd, bP, eY, dA, zS, mU, zT, zU, GA, mV, GB, gU, mW, gV, gW, GC int32
	var GD, GE, zV, zW, zX, zY, zZ, mX, z0, mY, z1, z2, mZ, a5, a2, dB int32
	var bQ, cQ, GF, m0, z3, z4, GG, m1, m2, z5, z6, GH, m3, m4, z7, z8 int32
	var GI, m5, GJ, eZ, dC, dD, dE, GK, GL, z9, m6, m7, m8, m9, Aa, Ab int32
	var Ac, Ad, Ae, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, x int32
	var H, I, y, J, L, N, O, K, D, A, C, E, GM, Af, GN, GO int32
	var GP, e0, dF, GQ, GR, e1, GS, GT, GU, Ag, Ah, GV, GW, GX, na, GY int32
	var Ai, GZ, nb, Aj, Ak, Al, Am, nc, An, Ao, Ap, Aq, a8, a9 int32
	var gX, gY, gZ int64
	Ar = m.G0
	bb = Ar - 16
	m.G0 = bb
	bw = -2
	if l0 == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	As = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if As == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	At = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if At == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	Au = *(*int32)(unsafe.Add(a, uint32(aP)))
	if Au != l0 {
		a8 = bb
		a9 = bw
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if 31 < uint32(g0+-16180) {
		a8 = bb
		a9 = bw
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if nd == 0 {
		a8 = bb
		a9 = bw
		goto j
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ne != 0 {
		goto ba
	}
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Av != 0 {
		a8 = bb
		a9 = bw
		goto j
	}
ba:
	if g0 != 16191 {
		ng = g0
		goto bb
	}
	nf = 16192
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = nf
	ng = nf
bb:
	Aw = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	Ax = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = l0
	at = l1
	au = bb
	av = bw
	aw = aP
	o = ng
	ag = nd
	q = ne
	ax = aP + 116
	ay = l1 + -5
	az = aP + 92
	aA = aP + 114
	aB = aP + 756
	aC = aP + 88
	aD = aP + 112
	aE = aP + 1332
	r = Aw
	s = Ax
	P = 0
	aF = nh
	t = nh
	ah = ni
	ai = ni
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
a:
	switch G + -16180 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		dy = c
		mC = d
		mD = h
		dz = f
		goto G
	case 6:
		cb = c
		gQ = d
		gR = h
		cM = f
		goto H
	case 7:
		cc = c
		gS = d
		gT = h
		cO = f
		goto I
	case 8:
		cd = c
		bP = d
		eY = h
		dA = f
		goto J
	case 9:
		goto bh
	case 10:
		hs = c
		ht = d
		hu = h
		hv = f
		goto K
	case 11:
		hx = c
		hy = d
		hz = h
		hA = f
		goto L
	case 12:
		cV = c
		bR = d
		dS = h
		dT = f
		goto M
	case 13:
		goto bi
	case 14:
		of = c
		og = d
		oh = h
		oi = f
		goto N
	case 15:
		dW = c
		e9 = d
		fa = h
		cX = f
		goto O
	case 16:
		goto bj
	case 17:
		goto bk
	case 18:
		goto bl
	case 19:
		uy = c
		uz = d
		uA = h
		uB = l
		uC = f
		goto P
	case 20:
		Q = e
		bG = k
		bH = g
		cr = aG
		R = b
		b1 = j
		el = c
		cs = F
		ct = aH
		cu = ao
		cv = aI
		cw = B
		cx = al
		cy = z
		cz = am
		di = d
		dj = h
		bI = l
		bJ = p
		b2 = f
		bK = i
		aY = n
		goto Q
	case 21:
		goto bm
	case 22:
		dq = e
		eD = k
		eE = g
		lw = aG
		aO = b
		eF = j
		gr = c
		lx = F
		ly = aH
		lz = ao
		lA = aI
		lB = B
		lC = al
		lD = z
		lE = am
		eG = d
		eH = h
		eI = l
		eJ = p
		dr = f
		eK = i
		eL = n
		goto R
	case 23:
		goto bn
	case 24:
		dv = e
		eP = k
		eQ = g
		gB = aG
		an = b
		dw = j
		eR = c
		gC = F
		gD = aH
		gE = ao
		gF = aI
		gG = B
		gH = al
		gI = z
		gJ = am
		eS = d
		eT = h
		eU = l
		eV = p
		eW = f
		cK = i
		dx = n
		goto S
	case 25:
		goto bo
	case 26:
		goto bp
	case 27:
		goto bq
	case 28:
		Aa = c
		Ab = d
		Ac = h
		Ad = f
		Ae = n
		goto T
	case 29:
		x = e
		H = k
		I = g
		y = b
		J = j
		L = c
		N = d
		O = h
		K = p
		D = f
		A = i
		C = n
		E = -3
		goto b
	case 30:
		Aq = g
		goto U
	default:
		a8 = g
		a9 = aG
	}
j:
	m.G0 = a8 + 16
	return a9
U:
	a8 = Aq
	a9 = -4
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = O
	GM = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if GM != 0 {
		goto V
	}
	if C == A {
		e0 = D
		dF = A
		goto s
	}
	Af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 16208 < uint32(Af) {
		e0 = D
		dF = A
		goto s
	}
	if H != 4 {
		goto V
	}
	if 16205 < uint32(Af) {
		e0 = D
		dF = A
		goto s
	}
V:
	GN = Fn8723(m, x, J, C-A)
	a = m.M
	if GN != 0 {
		goto br
	}
	GO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	GP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e0 = GP
	dF = GO
s:
	GQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K - e0 + GQ
	GR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e1 = C - dF
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = GR + e1
	GS = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = GS + e1
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if GT&4 == 0 {
		goto W
	}
	if C == dF {
		goto W
	}
	GU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Ag = GU - e1
	Ah = *(*int32)(unsafe.Add(a, uint32(y)+28))
	GV = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if GV == 0 {
		goto bs
	}
	GW = Fn8702(m, Ah, Ag, e1)
	a = m.M
	na = GW
bt:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = na
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = na
W:
	GY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if GY != 0 {
		goto bu
	}
	Ai = 0
bv:
	GZ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	nb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if nb == 16191 {
		goto bw
	}
	Aj = 0
bx:
	Ak = 256
	if nb == 16194 {
		goto by
	}
	Al = 0
bz:
	if nb == 16199 {
		goto bA
	}
	Am = Al
bB:
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = Ai + GZ + Aj + Am
	if E != 0 {
		goto bC
	}
	nc = -5
bD:
	if C == dF {
		goto bE
	}
	An = E
bF:
	if K == e0 {
		goto bG
	}
	Ao = E
bH:
	if H == 4 {
		goto bI
	}
	Ap = Ao
bJ:
	a8 = I
	a9 = Ap
	goto j
c:
	x = S
	H = T
	I = U
	y = V
	J = W
	L = X
	N = Y
	O = Z
	K = ab
	D = 0
	A = ac
	C = ad
	E = aa
	goto b
T:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = Aa
	N = Ab
	O = Ac
	K = p
	D = Ad
	A = i
	C = Ae
	E = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16208
	Aa = m6
	Ab = m7
	Ac = m8
	Ad = m9
	Ae = cQ
	goto T
bK:
	z9 = 0
	m6 = dE
	m7 = z9
	m8 = z9
	m9 = dD
	goto t
X:
	if mZ == 0 {
		m6 = a5
		m7 = a2
		m8 = dB
		m9 = bQ
		goto t
	}
	GF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if GF == 0 {
		m6 = a5
		m7 = a2
		m8 = dB
		m9 = bQ
		goto t
	}
	if uint32(a2) <= 31 {
		goto bL
	}
	eZ = a2
	dC = dB
	dD = bQ
	dE = a5
o:
	if mZ&4 == 0 {
		goto Y
	}
	GK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dC == GK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16872457
	GL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = GL
	q = dE
	r = eZ
	s = dC
	t = dD
	ai = cQ
	G = o
	c = q
	d = r
	h = s
	f = t
	n = ai
	goto a
J:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zS&512 == 0 {
		zW = cd
		zX = bP
		zY = eY
		zZ = dA
		goto Z
	}
	if uint32(bP) <= 15 {
		goto bM
	}
	gU = cd
	mW = bP
	gV = eY
	gW = dA
aa:
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if GC&4 == 0 {
		goto ab
	}
	GD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if gV == GD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16875429
	GE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = GE
	q = gU
	r = mW
	s = gV
	t = gW
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
I:
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gu&16 == 0 {
		goto bN
	}
	if cO == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cc
		Y = gS
		Z = gT
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mO = 0
bO:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cc+mO))))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mQ == 0 {
		goto u
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(mQ)+36))
	if zQ == 0 {
		goto u
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gv = *(*int32)(unsafe.Add(a, uint32(mQ)+40))
	if uint32(Gv) <= uint32(mR) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mR + 1
	*(*uint8)(unsafe.Add(a, uint32(zQ+mR))) = uint8(mP)
u:
	cP = mO + 1
	if mP&255 == 0 {
		goto bP
	}
	if uint32(cP) < uint32(cO) {
		mO = cP
		goto bO
	}
bP:
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gw&2 == 0 {
		goto ac
	}
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gx&4 == 0 {
		goto ac
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gz = Fn8702(m, Gy, cc, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gz
ac:
	if mP&255 != 0 {
		goto bQ
	}
	mS = cc + cP
	mT = cO - cP
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16188
	cd = mS
	bP = gS
	eY = gT
	dA = mT
	goto J
H:
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Go&8 == 0 {
		goto bR
	}
	if cM == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cb
		Y = gQ
		Z = gR
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mI = 0
bS:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(cb+mI))))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mK == 0 {
		goto v
	}
	zO = *(*int32)(unsafe.Add(a, uint32(mK)+28))
	if zO == 0 {
		goto v
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gp = *(*int32)(unsafe.Add(a, uint32(mK)+32))
	if uint32(Gp) <= uint32(mL) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mL + 1
	*(*uint8)(unsafe.Add(a, uint32(zO+mL))) = uint8(mJ)
v:
	cN = mI + 1
	if mJ&255 == 0 {
		goto bT
	}
	if uint32(cN) < uint32(cM) {
		mI = cN
		goto bS
	}
bT:
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Gq&2 == 0 {
		goto ae
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gr&4 == 0 {
		goto ae
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gt = Fn8702(m, Gs, cb, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gt
ae:
	if mJ&255 != 0 {
		goto bU
	}
	mM = cb + cN
	mN = cM - cN
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cc = mM
	gS = gQ
	gT = gR
	cO = mN
	goto I
G:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gL&1024 == 0 {
		zM = dy
		zN = dz
		goto ag
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(gM) < uint32(dz) {
		goto bV
	}
	ca = dz
bW:
	if ca == 0 {
		zL = gM
		mG = dy
		mH = dz
		goto bX
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gN == 0 {
		gP = gL
		goto w
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	if zJ == 0 {
		gP = gL
		goto w
	}
	mE = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	Gi = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gO = Gi - gM
	if uint32(mE) <= uint32(gO) {
		gP = gL
		goto w
	}
	if uint32(mE) < uint32(gO+ca) {
		goto bY
	}
	mF = ca
bZ:
	if mF == 0 {
		goto b0
	}
	base.MemoryCopy(m, zJ+gO, dy, mF)
b0:
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gP = Gj
w:
	if gP&512 == 0 {
		goto ah
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gk&4 == 0 {
		goto ah
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gm = Fn8702(m, Gl, dy, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Gm
ah:
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zK = Gn - ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zK
	zL = zK
	mG = dy + ca
	mH = dz - ca
bX:
	if zL == 0 {
		zM = mG
		zN = mH
		goto ag
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = mG
	N = mC
	O = mD
	K = p
	D = mH
	A = i
	C = n
	E = l
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16185
	dy = zF
	mC = zG
	mD = zH
	dz = zI
	goto G
aj:
	zE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zE == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(zE)+16)) = 0
b1:
	zF = zB
	zG = zA
	zH = zC
	zI = zD
	goto ai
x:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = mz
	N = mB
	O = mA
	K = p
	D = 0
	A = i
	C = n
	E = c5
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16800555
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Gh
	q = i8
	r = i9
	s = ja
	P = c5
	t = jb
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
ak:
	S = Q
	T = bG
	U = bH
	V = R
	W = b1
	X = el + b2
	Y = di + b2<<3
	Z = zz
	aa = bI
	ab = bJ
	ac = bK
	ad = aY
	goto c
al:
	S = Q
	T = bG
	U = bH
	V = R
	W = b1
	X = ey + cG
	Y = do + cG<<3
	Z = zy
	aa = bI
	ab = bJ
	ac = bK
	ad = aY
	goto c
am:
	S = lk
	T = ll
	U = lm
	V = bs
	W = ln
	X = eB + cH
	Y = dp + cH<<3
	Z = zx
	aa = lo
	ab = lp
	ac = lq
	ad = lr
	goto c
an:
	S = dq
	T = eD
	U = eE
	V = aO
	W = eF
	X = gr + dr
	Y = eG + dr<<3
	Z = zw
	aa = eI
	ab = eJ
	ac = eK
	ad = eL
	goto c
ao:
	S = dq
	T = eD
	U = eE
	V = aO
	W = eF
	X = eM + cI
	Y = dt + cI<<3
	Z = zv
	aa = eI
	ab = eJ
	ac = eK
	ad = eL
	goto c
ap:
	S = lQ
	T = lR
	U = lS
	V = b8
	W = lT
	X = eN + cJ
	Y = du + cJ<<3
	Z = zu
	aa = lU
	ab = lV
	ac = lW
	ad = lX
	goto c
aq:
	S = e
	T = k
	U = g
	V = b
	W = j
	X = ft + c6
	Y = d6 + c6<<3
	Z = zt
	aa = c5
	ab = p
	ac = i
	ad = n
	goto c
y:
	Gg = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	as = me
	at = mf
	au = mg
	av = mh
	aw = gK
	o = Gg
	ag = mi
	q = mj
	ax = mk
	ay = ml
	az = mm
	aA = mn
	aB = mo
	aC = mp
	aD = mq
	aE = mr
	r = ms
	s = mt
	P = mu
	aF = mv
	t = mw
	ah = mx
	ai = my
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
b3:
	l4 = *(*int32)(unsafe.Add(a, uint32(an)+72))
	y2 = dx - cK
	if uint32(l4) <= uint32(y2) {
		goto b4
	}
	eX = l4 - y2
	F0 = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if uint32(eX) <= uint32(F0) {
		goto ar
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[61])))
	if F1 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dv)+24)) = 16873164
	F2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	as = dv
	at = eP
	au = eQ
	av = gB
	aw = an
	o = F2
	ag = dw
	q = eR
	ax = gC
	ay = gD
	az = gE
	aA = gF
	aB = gG
	aC = gH
	aD = gI
	aE = gJ
	r = eS
	s = eT
	P = eU
	aF = eV
	t = eW
	ah = cK
	ai = dx
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
as:
	x = yQ
	H = yR
	I = yS
	y = yT
	J = yU
	L = yV
	N = yW
	O = yX
	K = yZ
	D = y0
	A = 0
	C = y1
	E = yY
	goto b
S:
	if cK != 0 {
		goto b3
	}
	yQ = dv
	yR = eP
	yS = eQ
	yT = an
	yU = dw
	yV = eR
	yW = eS
	yX = eT
	yY = eU
	yZ = eV
	y0 = eW
	y1 = dx
	goto as
at:
	if b9 == 0 {
		yM = eN
		yN = du
		yO = eO
		yP = cJ
		goto au
	}
	if uint32(b9) <= uint32(du) {
		yI = eN
		yJ = du
		l3 = eO
		yK = cJ
		goto av
	}
	if cJ == 0 {
		zu = eO
		goto ap
	}
	gz = du
	yF = eO
	gA = eN
	lY = 1 - cJ
b5:
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	lZ = int32(int64(FX<<(uint(gz)%32)) + int64(yF))
	yG = gz + 8
	if uint32(b9) <= uint32(yG) {
		goto b6
	}
	l2 = 1
	yH = lY + l2
	if yH == l2 {
		zu = lZ
		goto ap
	}
	gz = yG
	yF = lZ
	gA = gA + l2
	lY = yH
	goto b5
R:
	lF = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	xZ = -1
	FP = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	x0 = int32(int64(xZ<<(uint(FP)%32)) ^ int64(xZ))
	x1 = lF + eH&x0<<2
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(x1)+1)))
	if uint32(eG) < uint32(x2) {
		goto b7
	}
	eM = gr
	ds = eH
	cI = dr
	lI = x1
	bt = x2
	dt = eG
b8:
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+2)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if uint32(lJ) < 16 {
		goto b9
	}
	FR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[62])))
	lN = lJ
	lO = eM
	yp = FR
	yq = ds
	lP = cI
	yr = x8
	gy = bt
	ys = dt
ca:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[62]))) = yp + gy
	yt = ys - gy
	yu = int32(uint32(yq) >> (uint(gy) % 32))
	if lN&64 == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dq)+24)) = 16911531
	FW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	as = dq
	at = eD
	au = eE
	av = lw
	aw = aO
	o = FW
	ag = eF
	q = lO
	ax = lx
	ay = ly
	az = lz
	aA = lA
	aB = lB
	aC = lC
	aD = lD
	aE = lE
	r = yt
	s = yu
	P = eI
	aF = eJ
	t = lP
	ah = eK
	ai = eL
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
aw:
	if b7 != 0 {
		goto cc
	}
	FL = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	xU = FL
	xV = eB
	xW = dp
	xX = eC
	xY = cH
cd:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[63]))) = xU
	dq = lk
	eD = ll
	eE = lm
	lw = xD
	aO = bs
	eF = ln
	gr = xV
	lx = xE
	ly = xF
	lz = xG
	lA = xH
	lB = xI
	lC = xJ
	lD = xK
	lE = xL
	eG = xW
	eH = xX
	eI = lo
	eJ = lp
	dr = xY
	eK = lq
	eL = lr
	goto R
Q:
	if uint32(b2) < 6 {
		goto ax
	}
	if uint32(bK) < 258 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(Q))) = el
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = di
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = dj
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	em = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	uD = aY - fY - em
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	ks = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	fZ = b3 + ks
	uE = b3 + a3
	uF = a3 & 7
	f0 = em + fY
	uG = f0 + -257
	uH = *(*int32)(unsafe.Add(a, uint32(Q)))
	Ep = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	uI = uH + Ep + -5
	f1 = -1
	Eq = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	Er = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	uJ = a3 + aY
	uK = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	uL = *(*int32)(unsafe.Add(a, uint32(aZ)+80))
	Es = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	Et = *(*int32)(unsafe.Add(a, uint32(aZ)+60))
	Eu = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	kt = Et
	ae = em
	en = uH
	dk = Es
ce:
	if 14 < uint32(dk) {
		ku = kt
		b4 = en
		uM = dk
		goto cf
	}
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(en)+1)))
	ku = int32(int64(int32(int64(Ev<<(uint(dk)%32))+int64(kt))) + int64(Ew<<(uint(dk+8)%32)))
	b4 = en + 2
	uM = dk | 16
cf:
	uN = uL + ku&int32(int64(f1<<(uint(Er)%32))^int64(f1))<<2
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(uN)+1)))
	bL = int32(uint32(ku) >> (uint(uO) % 32))
	bf = uM - uO
	eo = uN
cg:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if kv != 0 {
		goto ch
	}
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+2)))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(Ex)
	bN = bL
	bp = ae + 1
	bq = b4
	bO = bf
k:
	if uint32(uI) <= uint32(bq) {
		la = bN
		gc = bp
		lb = bq
		gd = bO
		goto ay
	}
	if uint32(bp) < uint32(uG) {
		kt = bN
		ae = bp
		en = bq
		dk = bO
		goto ce
	}
	la = bN
	gc = bp
	lb = bq
	gd = bO
ay:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gc
	wW = gd & 7
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = wW
	wX = lb - int32(uint32(gd)>>3)
	*(*int32)(unsafe.Add(a, uint32(Q))) = wX
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = uG - gc + 257
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = uI - wX + 5
	wY = -1
	*(*int32)(unsafe.Add(a, uint32(aZ)+60)) = la & int32(int64(wY<<(uint(wW)%32))^int64(wY))
	wZ = *(*int32)(unsafe.Add(a, uint32(R)+64))
	w0 = *(*int32)(unsafe.Add(a, uint32(R)+60))
	w1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	w2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	w3 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	w4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	FD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if FD != 16191 {
		me = Q
		mf = bG
		mg = bH
		mh = cr
		gK = R
		mi = w4
		mj = w2
		mk = cs
		ml = ct
		mm = cu
		mn = cv
		mo = cw
		mp = cx
		mq = cy
		mr = cz
		ms = wZ
		mt = w0
		mu = bI
		mv = bJ
		mw = w1
		mx = w3
		my = aY
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62]))) = -1
	FE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = Q
	at = bG
	au = bH
	av = cr
	aw = R
	o = FE
	ag = w4
	q = w2
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	r = wZ
	s = w0
	P = bI
	aF = bJ
	t = w1
	ah = w3
	ai = aY
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16200
	Q = e
	bG = k
	bH = g
	cr = aG
	R = b
	b1 = j
	el = uy
	cs = F
	ct = aH
	cu = ao
	cv = aI
	cw = B
	cx = al
	cy = z
	cz = am
	di = uz
	dj = uA
	bI = uB
	bJ = p
	b2 = uC
	bK = i
	aY = n
	goto Q
az:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iR = CD + bB
	if uint32(iR) <= uint32(iQ) {
		da = iM
		db = iN
		dc = iO
		dd = iP
		goto ci
	}
	qB = -1
	CE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qC = int32(int64(qB<<(uint(CE)%32)) ^ int64(qB))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ft = iM
	d6 = iN
	d7 = iO
	c6 = iP
	bC = iQ
cj:
	qD = d7 & qC
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iS+qD<<2)+1)))
	if uint32(d6) < uint32(qE) {
		goto ck
	}
	bU = ft
	bV = d7
	bW = c6
	ba = d6
	qK = qD
	a6 = qE
cl:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(iS+qK<<2)+2)))
	if 15 < uint32(iV) {
		goto cm
	}
	qL = 1
	qM = bC + qL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qM
	*(*uint16)(unsafe.Add(a, uint32(F+bC<<(uint(qL)%32)))) = uint16(iV)
	jf = bU
	jg = ba - a6
	jh = int32(uint32(bV) >> (uint(a6) % 32))
	ji = bW
	jj = qM
cn:
	if uint32(jj) < uint32(iR) {
		ft = jf
		d6 = jg
		d7 = jh
		c6 = ji
		bC = jj
		goto cj
	}
	da = jf
	db = jg
	dc = jh
	dd = ji
ci:
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+628)))
	if CL != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16871601
	CM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = CM
	q = da
	r = db
	s = dc
	P = c5
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
aA:
	if 18 < uint32(ck) {
		goto cp
	}
	oV = 3
	oW = ck & oV
	if oW == oV {
		ie = ck
		goto cq
	}
	ic = ck<<1 + 19537392
	oX = 0
cr:
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	oY = 1
	BL = 0
	*(*uint16)(unsafe.Add(a, uint32(F+BK<<(uint(oY)%32)))) = uint16(BL)
	id = oX + oY
	if oW^id != 3 {
		ic = ic + 2
		oX = id
		goto cr
	}
	ie = ck + id
cq:
	if 15 < uint32(ck) {
		goto cs
	}
	c2 = ie<<1 + 19537392
	oZ = ie + -19
ct:
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	fg = 1
	fh = 0
	*(*uint16)(unsafe.Add(a, uint32(F+BM<<(uint(fg)%32)))) = uint16(fh)
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(c2+2))))
	*(*uint16)(unsafe.Add(a, uint32(F+BN<<(uint(fg)%32)))) = uint16(fh)
	o0 = 4
	BO = int32(*(*uint16)(unsafe.Add(a, uint32(c2+o0))))
	*(*uint16)(unsafe.Add(a, uint32(F+BO<<(uint(fg)%32)))) = uint16(fh)
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(c2+6))))
	*(*uint16)(unsafe.Add(a, uint32(F+BP<<(uint(fg)%32)))) = uint16(fh)
	o1 = oZ + o0
	if o1 != 0 {
		c2 = c2 + 8
		oZ = o1
		goto ct
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	o2 = 0
	BQ = m.G0
	u = BQ - 64
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = gX
	o3 = 0
	c3 = F
cu:
	fi = u + 32
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	bS = 1
	o4 = fi + BR<<(uint(bS)%32)
	BS = int32(*(*uint16)(unsafe.Add(a, uint32(o4))))
	BT = BS + bS
	*(*uint16)(unsafe.Add(a, uint32(o4))) = uint16(BT)
	BU = int32(*(*uint16)(unsafe.Add(a, uint32(c3+2))))
	o5 = fi + BU<<(uint(bS)%32)
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(o5))))
	BW = BV + bS
	*(*uint16)(unsafe.Add(a, uint32(o5))) = uint16(BW)
	o6 = 4
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(c3+o6))))
	o7 = fi + BX<<(uint(bS)%32)
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	BZ = BY + bS
	*(*uint16)(unsafe.Add(a, uint32(o7))) = uint16(BZ)
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+6))))
	o8 = fi + B0<<(uint(bS)%32)
	B1 = int32(*(*uint16)(unsafe.Add(a, uint32(o8))))
	B2 = B1 + bS
	*(*uint16)(unsafe.Add(a, uint32(o8))) = uint16(B2)
	ig = o3 + o6
	if 16 != ig {
		o3 = ig
		c3 = c3 + 8
		goto cu
	}
	o9 = 3
	ih = F + ig<<1
cv:
	B3 = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	pa = 1
	pb = u + 32 + B3<<(uint(pa)%32)
	B4 = int32(*(*uint16)(unsafe.Add(a, uint32(pb))))
	B5 = B4 + pa
	*(*uint16)(unsafe.Add(a, uint32(pb))) = uint16(B5)
	pc = o9 + -1
	if pc != 0 {
		o9 = pc
		ih = ih + 2
		goto cv
	}
	pd = *(*int32)(unsafe.Add(a, uint32(al)))
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(u)+62)))
	if pe == 0 {
		goto cw
	}
	ap = 15
	aR = pe
g:
	if uint32(pd) < uint32(ap) {
		goto cx
	}
	il = ap
cy:
	im = 1
	in = u + 32 | 2
cz:
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(in))))
	if Ck != 0 {
		fj = im
		goto cA
	}
	pj = im + 1
	if ap != pj {
		im = pj
		in = in + 2
		goto cz
	}
	fj = ap
cA:
	if uint32(fj) < uint32(il) {
		goto cB
	}
	pk = fj
cC:
	pl = fj
	d0 = ap
	io = aR
	bT = pk
	pm = 1
cD:
	aJ = -1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if 2 < uint32(fk) {
		aj = aJ
		goto e
	}
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	po = (4-fk<<1)&65534 - pn
	if po < 0 {
		aj = aJ
		goto e
	}
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	pq = po<<1 - pp
	if pq < 0 {
		aj = aJ
		goto e
	}
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	ps = pq<<1 - pr
	if ps < 0 {
		aj = aJ
		goto e
	}
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	pu = ps<<1 - pt
	if pu < 0 {
		aj = aJ
		goto e
	}
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	pw = pu<<1 - pv
	if pw < 0 {
		aj = aJ
		goto e
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	py = pw<<1 - px
	if py < 0 {
		aj = aJ
		goto e
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	pA = py<<1 - pz
	if pA < 0 {
		aj = aJ
		goto e
	}
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	pC = pA<<1 - pB
	if pC < 0 {
		aj = aJ
		goto e
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	pE = pC<<1 - pD
	if pE < 0 {
		aj = aJ
		goto e
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	pG = pE<<1 - pF
	if pG < 0 {
		aj = aJ
		goto e
	}
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	pI = pG<<1 - pH
	if pI < 0 {
		aj = aJ
		goto e
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	pK = pI<<1 - pJ
	if pK < 0 {
		aj = aJ
		goto e
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	pM = pK<<1 - pL
	if pM < 0 {
		aj = aJ
		goto e
	}
	pN = pM << 1
	if uint32(pN) < uint32(io) {
		aj = aJ
		goto e
	}
	if pN == io {
		goto cE
	}
	if 1|pm != 0 {
		aj = aJ
		goto e
	}
cE:
	Cl = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(Cl)
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(fk)
	pO = pn + fk
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(pO)
	pP = pp + pO
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(pP)
	pQ = pr + pP
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(pQ)
	pR = pt + pQ
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(pR)
	pS = pv + pR
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(pS)
	pT = px + pS
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(pT)
	pU = pz + pT
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(pU)
	pV = pB + pU
	*(*uint16)(unsafe.Add(a, uint32(u)+20)) = uint16(pV)
	pW = pD + pV
	*(*uint16)(unsafe.Add(a, uint32(u)+22)) = uint16(pW)
	pX = pF + pW
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(pX)
	pY = pH + pX
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(pY)
	pZ = pJ + pY
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(pZ)
	Cm = pL + pZ
	*(*uint16)(unsafe.Add(a, uint32(u)+30)) = uint16(Cm)
	fl = 0
	fm = F
cF:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if p0 == 0 {
		goto cG
	}
	ip = 1
	p1 = u + p0<<(uint(ip)%32)
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(p1))))
	Cn = p2 + ip
	*(*uint16)(unsafe.Add(a, uint32(p1))) = uint16(Cn)
	*(*uint16)(unsafe.Add(a, uint32(B+p2<<(uint(ip)%32)))) = uint16(fl)
cG:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(fm+2))))
	if p3 == 0 {
		goto cH
	}
	fn = 1
	p4 = u + p3<<(uint(fn)%32)
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	Co = p5 + fn
	*(*uint16)(unsafe.Add(a, uint32(p4))) = uint16(Co)
	Cp = fl + fn
	*(*uint16)(unsafe.Add(a, uint32(B+p5<<(uint(fn)%32)))) = uint16(Cp)
cH:
	fo = fl + 2
	if 18 != fo {
		fl = fo
		fm = fm + 4
		goto cF
	}
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(F+fo<<1))))
	if p6 == 0 {
		goto cI
	}
	iq = 1
	p7 = u + p6<<(uint(iq)%32)
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(p7))))
	Cq = p8 + iq
	*(*uint16)(unsafe.Add(a, uint32(p7))) = uint16(Cq)
	*(*uint16)(unsafe.Add(a, uint32(B+p8<<(uint(iq)%32)))) = uint16(fo)
cI:
	p9 = 0
	switch o2 {
	case 0:
		d1 = 20
		ir = B
		is = B
		it = p9
		iu = p9
		goto aB
	case 1:
		goto cJ
	default:
	}
	d1 = 0
	ir = 19539744
	is = 19539808
	it = 0
	iu = 0
aB:
	qa = int32(1) << (uint(bT) % 32)
	qb = -1
	Cr = *(*int32)(unsafe.Add(a, uint32(z)))
	iv = 0
	qc = pl
	qd = iv
	qe = bT
	qf = iv
	d2 = iv
	fp = Cr
	qg = qb
	iw = qa
cK:
	ix = int32(1) << (uint(qe) % 32)
	cl = qc
	d3 = qd
	fq = qf
aC:
	qh = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(B+fq<<(uint(qh)%32)))))
	if uint32(d1) <= uint32(fr+qh) {
		goto cL
	}
	iy = fr
	iz = 0
aD:
	iA = 2
	iB = cl - d2
	iC = int32(-1) << (uint(iB) % 32)
	d4 = fp + (int32(uint32(d3)>>(uint(d2)%32))<<(uint(iA)%32) + int32(int64(ix)+int64(iC))<<(uint(iA)%32))
	qj = ix
cM:
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(iz)
	*(*uint16)(unsafe.Add(a, uint32(d4+2))) = uint16(iy)
	*(*uint8)(unsafe.Add(a, uint32(d4+1))) = uint8(iB)
	qk = int32(int64(qj) + int64(iC))
	if qk != 0 {
		d4 = d4 + iC<<(uint(iA)%32)
		qj = qk
		goto cM
	}
	c4 = int32(1) << (uint(cl+-1) % 32)
cN:
	if c4&d3 != 0 {
		c4 = int32(uint32(c4) >> 1)
		goto cN
	}
	ql = u + 32 + cl<<1
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(ql))))
	qm = -1
	qn = Cu + qm
	*(*uint16)(unsafe.Add(a, uint32(ql))) = uint16(qn)
	if c4 != 0 {
		goto cO
	}
	cm = 0
cP:
	fs = fq + 1
	if qn&65535 != 0 {
		bA = cl
		goto cQ
	}
	if cl == d0 {
		goto cR
	}
	qo = 1
	Cv = int32(*(*uint16)(unsafe.Add(a, uint32(B+fs<<(uint(qo)%32)))))
	Cw = int32(*(*uint16)(unsafe.Add(a, uint32(F+Cv<<(uint(qo)%32)))))
	bA = Cw
cQ:
	if uint32(bA) <= uint32(bT) {
		cl = bA
		d3 = cm
		fq = fs
		goto aC
	}
	iD = cm & int32(int64(qa)+int64(qb))
	if iD == qg {
		cl = bA
		d3 = cm
		fq = fs
		goto aC
	}
	if d2 != 0 {
		goto cS
	}
	d5 = bT
cT:
	qp = bA - d5
	qq = int32(1) << (uint(qp) % 32)
	if uint32(d0) <= uint32(bA) {
		qv = qq
		iH = qp
		goto cU
	}
	iE = bA
	qr = qq
	iF = u + 32 + bA<<1
cV:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(iF))))
	qs = qr - Cx
	if qs < 1 {
		goto cW
	}
	qt = 1
	qu = iE + qt
	if uint32(qu) < uint32(d0) {
		iE = qu
		qr = qs << (uint(qt) % 32)
		iF = iF + 2
		goto cV
	}
	iG = d0 - d5
cX:
	qv = int32(1) << (uint(iG) % 32)
	iH = iG
cU:
	qw = 1
	iI = qv + iw
	if it&base.B2i32(852 < uint32(iI)) != 0 {
		aj = qw
		goto e
	}
	if iu&base.B2i32(592 < uint32(iI)) != 0 {
		aj = qw
		goto e
	}
	qx = *(*int32)(unsafe.Add(a, uint32(z)))
	iJ = 2
	iK = qx + iD<<(uint(iJ)%32)
	*(*uint8)(unsafe.Add(a, uint32(iK)+1)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(iH)
	qy = fp + ix<<(uint(iJ)%32)
	Cy = int32(uint32(qy-qx) >> (uint(iJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(iK)+2)) = uint16(Cy)
	qc = bA
	qd = cm
	qe = iH
	qf = fs
	d2 = d5
	fp = qy
	qg = iD
	iw = iI
	goto cK
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16207
	mZ = oP
	a5 = oQ
	a2 = oR
	dB = oS
	bQ = oT
	cQ = oU
	goto X
aF:
	oO = 0
	oP = h6
	oQ = c1
	oR = oO
	oS = oO
	oT = c0
	oU = i
	goto aE
cY:
	oN = 16206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oN
	o = oN
	q = cV
	r = bR & -8
	s = int32(uint32(dS) >> (uint(bR&7) % 32))
	t = dT
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16192
	me = e
	mf = k
	mg = g
	mh = aG
	gK = b
	mi = j
	mj = c
	mk = F
	ml = aH
	mm = ao
	mn = aI
	mo = B
	mp = al
	mq = z
	mr = am
	ms = d
	mt = h
	mu = l
	mv = p
	mw = f
	mx = i
	my = n
	goto y
bp:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ff != 0 {
		goto c0
	}
	oP = 0
	oQ = c
	oR = d
	oS = h
	oT = f
	oU = n
	goto aE
bo:
	if i == 0 {
		yQ = e
		yR = k
		yS = g
		yT = b
		yU = j
		yV = c
		yW = d
		yX = h
		yY = l
		yZ = p
		y0 = f
		y1 = n
		goto as
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Bx)
	oB = 16200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oB
	o = oB
	ag = j + 1
	ah = i + -1
	G = o
	j = ag
	i = ah
	goto a
aG:
	ow = hR
	dX = os
	cZ = ot
	fd = ou
	fe = ov
	hT = hR<<1 + 19537392
c1:
	if uint32(cZ) <= 2 {
		goto c2
	}
	hU = dX
	hV = fd
	hW = fe
	ox = cZ
c3:
	oy = 1
	hX = ow + oy
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hX
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(hT))))
	Bw = hV & 7
	*(*uint16)(unsafe.Add(a, uint32(F+Bv<<(uint(oy)%32)))) = uint16(Bw)
	oz = ox + -3
	oA = int32(uint32(hV) >> 3)
	if hS != hX {
		ow = hX
		dX = hU
		cZ = oz
		fd = oA
		fe = hW
		hT = hT + 2
		goto c1
	}
	ck = hS
	h8 = hU
	h9 = oz
	ia = oA
	ib = hW
	goto aA
bk:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	or = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(or) <= uint32(hQ) {
		ck = hQ
		h8 = c
		h9 = d
		ia = h
		ib = f
		goto aA
	}
	hR = hQ
	os = c
	ot = d
	ou = h
	ov = f
	hS = or
	goto aG
z:
	ok = 31
	ol = cY & ok
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ol + 257
	om = int32(uint32(cY)>>5) & ok
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = om + 1
	on = int32(uint32(cY)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = on
	oo = hP + -14
	op = int32(uint32(cY) >> 14)
	if 29 < uint32(ol) {
		goto c4
	}
	if uint32(om) < 30 {
		goto c5
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16811868
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bt
	q = fb
	r = oo
	s = op
	t = fc
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
c6:
	if nk != 0 {
		goto c7
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nj
	N = g1
	O = g2
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
O:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if hN == 0 {
		goto c8
	}
	if uint32(hN) < uint32(cX) {
		goto c9
	}
	hO = cX
da:
	if uint32(hO) < uint32(i) {
		goto db
	}
	by = i
dc:
	if by != 0 {
		goto dd
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = dW
	N = e9
	O = fa
	K = p
	D = cX
	A = i
	C = n
	E = l
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16195
	dW = of
	e9 = og
	fa = oh
	cX = oi
	goto O
bi:
	cW = d & -8
	hF = int32(uint32(h) >> (uint(d&7) % 32))
	if uint32(d) <= 31 {
		goto de
	}
	ch = c
	dV = cW
	ci = hF
	cj = f
p:
	oe = ci & 65535
	if oe == int32(uint32(ci^-1)>>16) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16813768
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bp
	q = ch
	r = dV
	s = ci
	t = cj
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
M:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Bi != 0 {
		goto cY
	}
	if uint32(bR) <= 2 {
		goto dg
	}
	hB = cV
	dU = dS
	hC = dT
	hD = bR
dh:
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU & n7
	switch int32(uint32(dU)>>(uint(n7)%32)) & 3 {
	default:
		hE = 16193
	case 1:
		goto di
	case 2:
		goto dj
	case 3:
		goto dk
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hE
dl:
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Bk
	q = hB
	r = hD + -3
	s = int32(uint32(dU) >> 3)
	t = hC
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
L:
	if 2 <= uint32(aH) {
		cV = hx
		bR = hy
		dS = hz
		dT = hA
		goto M
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = hx
	N = hy
	O = hz
	K = p
	D = hA
	A = i
	C = n
	E = l
	goto b
K:
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Bh != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(e))) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hu
	a8 = g
	a9 = 2
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16190
	n3 = 8
	n4 = int32(uint32((cg^base.I32_rotr(cg, int32(16)))&-16711936)>>(uint(n3)%32)) ^ base.I32_rotr(cg, n3)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n4
	n5 = 0
	hs = dQ
	ht = n5
	hu = n5
	hv = dR
	goto K
dn:
	nW = d + 8
	if nm != 0 {
		goto do
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nl
	N = nW
	O = g3
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	nU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nU == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(nU)+20)) = dP
dp:
	nV = 0
	if hp&512 == nV {
		goto aI
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Bb&4 == 0 {
		goto aI
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(dP)
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bd = Fn8702(m, Bc, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Bd
aI:
	zF = hn
	zG = nV
	zH = 0
	zI = ho
	goto ai
aJ:
	if e8 != 0 {
		goto dq
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cU
	N = dO
	O = hk
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
bg:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hj&1024 != 0 {
		goto dr
	}
	zA = d
	zB = c
	zC = h
	zD = f
	goto aj
B:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if hi == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = int32(uint32(dN) >> 8)
	*(*int32)(unsafe.Add(a, uint32(hi)+8)) = dN & 255
ds:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if A5&2 == 0 {
		goto aK
	}
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A6&4 == 0 {
		goto aK
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(dN)
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A8 = Fn8702(m, A7, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A8
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16184
	e7 = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if nQ&1024 != 0 {
		hk = e7
		cU = e5
		dO = e7
		e8 = e6
		hl = nQ
		goto aJ
	}
	zA = e7
	zB = e5
	zC = e7
	zD = e6
	goto aj
aL:
	if e4 == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cT
		Y = dM
		Z = hg
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nN = cT + 1
	nO = e4 + -1
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	hh = int32(int64(A3<<(uint(dM)%32)) + int64(hg))
	if uint32(dM) <= 7 {
		goto dt
	}
	e5 = nN
	dN = hh
	e6 = nO
	goto B
bf:
	if 15 < uint32(d) {
		e5 = c
		dN = h
		e6 = f
		goto B
	}
	cT = c
	dM = d
	hg = h
	e4 = f
	goto aL
m:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nL == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(nL)+4)) = cS
du:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if AZ&2 == 0 {
		goto aM
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A0&4 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cS
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A2 = Fn8702(m, A1, g+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A2
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16183
	nM = 0
	cT = dK
	dM = nM
	hg = nM
	e4 = dL
	goto aL
aN:
	if cR == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = be
		Y = bx
		Z = hc
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nC = be + 1
	nD = cR + -1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	hd = int32(int64(AV<<(uint(bx)%32)) + int64(hc))
	if uint32(bx) <= 23 {
		goto dv
	}
	dK = nC
	cS = hd
	dL = nD
	goto m
be:
	if 31 < uint32(d) {
		dK = c
		cS = h
		dL = f
		goto m
	}
	be = c
	bx = d
	hc = h
	cR = f
	goto aN
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	if bd&255 == 8 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16919931
	AP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AP
	q = dI
	r = e3
	s = bd
	t = dJ
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dx:
	if no != 0 {
		goto dy
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = nn
	N = g4
	O = g5
	K = p
	D = 0
	A = i
	C = n
	E = l
	goto b
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g6 == 0 {
		goto cZ
	}
	if 16 <= uint32(d) {
		ce = c
		dG = d
		bc = h
		cf = f
		goto aO
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g7 = d + 8
	np = c + 1
	nq = f + -1
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g8 = int32(int64(AF<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 7 {
		goto dz
	}
	ce = np
	dG = g7
	bc = g8
	cf = nq
aO:
	if g6&2 == 0 {
		goto aP
	}
	if bc != 35615 {
		goto aP
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if AH != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 15
dA:
	e2 = 0
	nr = Fn8702(m, e2, e2, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nr
	AI = 35615
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(AI)
	AJ = Fn8702(m, nr, g+12, 2)
	a = m.M
	ns = 16181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AJ
	o = ns
	q = ce
	r = 0
	s = e2
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
bd:
	if 16 <= uint32(d) {
		dI = c
		e3 = d
		bd = h
		dJ = f
		goto C
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g4 = d + 8
	nn = c + 1
	no = f + -1
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g5 = int32(int64(AE<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 7 {
		goto dx
	}
	dI = nn
	e3 = g4
	bd = g5
	dJ = no
	goto C
bh:
	if 32 <= uint32(d) {
		dQ = c
		cg = h
		dR = f
		goto l
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	nl = c + 1
	nm = f + -1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g3 = int32(int64(AD<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 23 {
		goto dn
	}
	dQ = nl
	cg = g3
	dR = nm
	goto l
bj:
	if 14 <= uint32(d) {
		fb = c
		hP = d
		cY = h
		fc = f
		goto z
	}
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	g1 = d + 8
	nj = c + 1
	nk = f + -1
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g2 = int32(int64(AC<<(uint(d)%32)) + int64(h))
	if uint32(d) <= 5 {
		goto c6
	}
	fb = nj
	hP = g1
	cY = g2
	fc = nk
	goto z
bq:
	AB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mZ = AB
	a5 = c
	a2 = d
	dB = h
	bQ = f
	cQ = n
	goto X
bl:
	AA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iM = c
	iN = d
	iO = h
	c5 = l
	iP = f
	iQ = AA
	goto az
bm:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lk = e
	ll = k
	lm = g
	xD = aG
	bs = b
	ln = j
	eB = c
	xE = F
	xF = aH
	xG = ao
	xH = aI
	xI = B
	xJ = al
	xK = z
	xL = am
	dp = d
	eC = h
	lo = l
	lp = p
	cH = f
	lq = i
	lr = n
	b7 = Az
	goto aw
bn:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lQ = e
	lR = k
	lS = g
	yw = aG
	b8 = b
	lT = j
	eN = c
	yx = F
	yy = aH
	yz = ao
	yA = aI
	yB = B
	yC = al
	yD = z
	yE = am
	du = d
	eO = h
	lU = l
	lV = p
	cJ = f
	lW = i
	lX = n
	b9 = Ay
	goto at
dz:
	if nq == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = np
		N = g7
		O = g8
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ce = c + 2
	dG = d | 16
	bc = int32(int64(AG<<(uint(g7)%32)) + int64(g8))
	cf = f + -2
	goto aO
aP:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nt == 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(nt)+48)) = -1
dB:
	if g6&1 == 0 {
		goto dC
	}
	nu = 8
	AK = base.I32_rem_u_s(bc<<(uint(nu)%32)&65280+int32(uint32(bc)>>(uint(nu)%32)), int32(31))
	if AK == 0 {
		goto dD
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16872434
	AL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AL
	q = ce
	r = dG
	s = bc
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dD:
	if bc&15 != 8 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16919931
		AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = AM
		q = ce
		r = dG
		s = bc
		t = cf
		G = o
		c = q
		d = r
		h = s
		f = t
		goto a
	}
	nv = int32(uint32(bc) >> 4)
	g9 = nv & 15
	ha = g9 + 8
	nw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nw != 0 {
		nx = nw
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ha
	nx = ha
dE:
	if 7 < uint32(g9) {
		goto dF
	}
	if uint32(ha) <= uint32(nx) {
		goto dG
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16883518
	AN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = AN
	q = ce
	r = dG + -4
	s = nv
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dG:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(256) << (uint(g9) % 32)
	ny = Fn8699(m, dH, dH, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ny
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ny
	if bc&8192 != 0 {
		goto dH
	}
	hb = 16191
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hb
	o = hb
	q = ce
	r = dH
	s = 0
	t = cf
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dH:
	hb = 16189
	goto dI
dy:
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dI = c + 2
	e3 = d | 16
	bd = int32(int64(AO<<(uint(g4)%32)) + int64(g5))
	dJ = f + -2
	goto C
dw:
	if bd&57344 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16794162
		AQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = AQ
		q = dI
		r = e3
		s = bd
		t = dJ
		G = o
		c = q
		d = r
		h = s
		f = t
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if nz == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = int32(uint32(bd)>>8) & 1
dJ:
	if bd&512 == 0 {
		goto aQ
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if AR&4 == 0 {
		goto aQ
	}
	nA = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(nA)
	AS = int32(uint32(bd) >> (uint(nA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(AS)
	AT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	AU = Fn8702(m, AT, g+12, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AU
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16182
	nB = 0
	be = dI
	bx = nB
	hc = nB
	cR = dJ
	goto aN
dv:
	nE = bx + 8
	if nD == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nC
		N = nE
		O = hd
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	nF = be + 2
	nG = cR + -2
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	he = int32(int64(AW<<(uint(nE)%32)) + int64(hd))
	if !(uint32(bx) <= 15) {
		dK = nF
		cS = he
		dL = nG
		goto m
	}
	nH = bx + 16
	if nG == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nF
		N = nH
		O = he
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	nI = be + 3
	nJ = cR + -3
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
	hf = int32(int64(AX<<(uint(nH)%32)) + int64(he))
	if !(uint32(bx) <= 7) {
		dK = nI
		cS = hf
		dL = nJ
		goto m
	}
	nK = bx + 24
	if nJ == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nI
		Y = nK
		Z = hf
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+3)))
	dK = be + 4
	cS = int32(int64(AY<<(uint(nK)%32)) + int64(hf))
	dL = cR + -4
	goto m
dt:
	nP = dM + 8
	if nO == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nN
		Y = nP
		Z = hh
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	e5 = cT + 2
	dN = int32(int64(A4<<(uint(nP)%32)) + int64(hh))
	e6 = e4 + -2
	goto B
dr:
	if 15 < uint32(d) {
		hn = c
		dP = h
		ho = f
		hp = hj
		goto A
	}
	hk = h
	cU = c
	dO = d
	e8 = f
	hl = hj
	goto aJ
dq:
	nR = cU + 1
	nS = e8 + -1
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	hm = int32(int64(A9<<(uint(dO)%32)) + int64(hk))
	if !(uint32(dO) <= 7) {
		hn = nR
		dP = hm
		ho = nS
		hp = hl
		goto A
	}
	nT = dO + 8
	if nS == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = nR
		Y = nT
		Z = hm
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+1)))
	hn = cU + 2
	dP = int32(int64(Ba<<(uint(nT)%32)) + int64(hm))
	ho = e8 + -2
	hp = hl
	goto A
do:
	nX = c + 2
	nY = f + -2
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hq = int32(int64(Be<<(uint(nW)%32)) + int64(g3))
	if !(uint32(d) <= 15) {
		dQ = nX
		cg = hq
		dR = nY
		goto l
	}
	nZ = d + 16
	if nY == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = nX
		N = nZ
		O = hq
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	n0 = c + 3
	n1 = f + -3
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hr = int32(int64(Bf<<(uint(nZ)%32)) + int64(hq))
	if !(uint32(d) <= 7) {
		dQ = n0
		cg = hr
		dR = n1
		goto l
	}
	n2 = d + 24
	if n1 == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = n0
		Y = n2
		Z = hr
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	dQ = c + 4
	cg = int32(int64(Bg<<(uint(n2)%32)) + int64(hr))
	dR = f + -4
	goto l
dm:
	hw = 0
	n6 = Fn8699(m, hw, hw, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16191
	hx = hs
	hy = ht
	hz = hu
	hA = hv
	goto L
dg:
	if dT == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cV
		Y = bR
		Z = dS
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	hB = cV + 1
	dU = int32(int64(Bj<<(uint(bR)%32)) + int64(dS))
	hC = dT + -1
	hD = bR | 8
	goto dh
dk:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16893770
	hE = 16209
	goto aH
dj:
	hE = 16196
	goto aH
di:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19537440
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19539488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		goto dl
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = hB
	N = hD + -3
	O = int32(uint32(dU) >> 3)
	K = p
	D = hC
	A = i
	C = n
	E = l
	goto b
de:
	if f == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = c
		N = cW
		O = hF
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hG = cW + 8
	n8 = c + 1
	n9 = f + -1
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hH = int32(int64(Bl<<(uint(cW)%32)) + int64(hF))
	if !(uint32(d) <= 23) {
		ch = n8
		dV = hG
		ci = hH
		cj = n9
		goto p
	}
	if n9 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = n8
		N = hG
		O = hH
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hI = cW + 16
	oa = c + 2
	ob = f + -2
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hJ = int32(int64(Bm<<(uint(hG)%32)) + int64(hH))
	if !(uint32(d) <= 15) {
		ch = oa
		dV = hI
		ci = hJ
		cj = ob
		goto p
	}
	if ob == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oa
		N = hI
		O = hJ
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	hK = cW + 24
	oc = c + 3
	od = f + -3
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hL = int32(int64(Bn<<(uint(hI)%32)) + int64(hJ))
	if !(uint32(d) <= 7) {
		ch = oc
		dV = hK
		ci = hL
		cj = od
		goto p
	}
	if od == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oc
		N = hK
		O = hL
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ch = c + 4
	dV = 32
	ci = int32(int64(Bo<<(uint(hK)%32)) + int64(hL))
	cj = f + -4
	goto p
df:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oe
	hM = 0
	if k != 6 {
		of = ch
		og = hM
		oh = hM
		oi = cj
		goto N
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = ch
	N = 0
	O = hM
	K = p
	D = cj
	A = i
	C = n
	E = l
	goto b
c8:
	oj = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oj
	o = oj
	q = dW
	r = e9
	s = fa
	t = cX
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
dd:
	if by == 0 {
		goto dK
	}
	base.MemoryCopy(m, j, dW, by)
dK:
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bq - by
	Br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Br
	ag = j + by
	q = dW + by
	r = e9
	s = fa
	t = cX - by
	ah = i - by
	G = o
	j = ag
	c = q
	d = r
	h = s
	f = t
	i = ah
	goto a
c9:
	hO = hN
	goto da
db:
	by = hO
	goto dc
c7:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fb = c + 2
	hP = d | 16
	cY = int32(int64(Bs<<(uint(g1)%32)) + int64(g2))
	fc = f + -2
	goto z
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16197
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oq
	hR = oq
	os = fb
	ot = oo
	ou = op
	ov = fc
	hS = on
	goto aG
c2:
	if fe == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = dX
		Y = cZ
		Z = fd
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	hU = dX + 1
	hV = int32(int64(Bu<<(uint(cZ)%32)) + int64(fd))
	hW = fe + -1
	ox = cZ | 8
	goto c3
c0:
	if uint32(d) <= 31 {
		goto dL
	}
	dY = d
	bz = h
	c0 = f
	c1 = c
q:
	BC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dZ = n - i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = BC + dZ
	BD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BD + dZ
	h4 = ff & 4
	if h4 == 0 {
		h6 = ff
		h7 = h4
		goto aR
	}
	if n == i {
		h6 = ff
		h7 = h4
		goto aR
	}
	oI = j - dZ
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BE == 0 {
		goto dM
	}
	BF = Fn8702(m, oJ, oI, dZ)
	a = m.M
	h5 = BF
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h5
	oK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h6 = oK
	h7 = oK & 4
aR:
	if h7 == 0 {
		goto aF
	}
	oL = 8
	BH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BH != 0 {
		goto dO
	}
	oM = int32(uint32((bz^base.I32_rotr(bz, int32(16)))&-16711936)>>(uint(oL)%32)) ^ base.I32_rotr(bz, oL)
dP:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oM == BI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16872480
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = BJ
	q = c1
	r = dY
	s = bz
	t = c0
	ai = i
	G = o
	c = q
	d = r
	h = s
	f = t
	n = ai
	goto a
dL:
	if f == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = c
		Y = d
		Z = h
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	hY = d + 8
	oC = c + 1
	oD = f + -1
	By = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hZ = int32(int64(By<<(uint(d)%32)) + int64(h))
	if !(uint32(d) <= 23) {
		dY = hY
		bz = hZ
		c0 = oD
		c1 = oC
		goto q
	}
	if oD == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oC
		N = hY
		O = hZ
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	h0 = d + 16
	oE = c + 2
	oF = f + -2
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	h1 = int32(int64(Bz<<(uint(hY)%32)) + int64(hZ))
	if !(uint32(d) <= 15) {
		dY = h0
		bz = h1
		c0 = oF
		c1 = oE
		goto q
	}
	if oF == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oE
		N = h0
		O = h1
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	h2 = d + 24
	oG = c + 3
	oH = f + -3
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h3 = int32(int64(BA<<(uint(h0)%32)) + int64(h1))
	if !(uint32(d) <= 7) {
		dY = h2
		bz = h3
		c0 = oH
		c1 = oG
		goto q
	}
	if oH == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = oG
		N = h2
		O = h3
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	dY = d | 32
	bz = int32(int64(BB<<(uint(h2)%32)) + int64(h3))
	c0 = f + -4
	c1 = c + 4
	goto q
dM:
	BG = Fn8699(m, oJ, oI, dZ)
	a = m.M
	h5 = BG
	goto dN
dO:
	oM = bz
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16198
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qA
	iM = h8
	iN = h9
	iO = ia
	c5 = qA
	iP = ib
	iQ = o2
	goto az
dR:
	if aj == 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16794137
	CC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = CC
	q = h8
	r = h9
	s = ia
	P = aj
	t = ib
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
e:
	goto dR
aS:
	*(*int32)(unsafe.Add(a, uint32(al))) = qz
	aj = 0
	goto e
cw:
	aQ = 0
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	if B6 != aQ {
		ap = 14
		aR = aQ
		goto g
	}
	B7 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	if B7 != 0 {
		ap = 13
		aR = aQ
		goto g
	}
	B8 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	if B8 != 0 {
		ap = 12
		aR = aQ
		goto g
	}
	B9 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	if B9 != 0 {
		ap = 11
		aR = aQ
		goto g
	}
	Ca = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	if Ca != 0 {
		ap = 10
		aR = aQ
		goto g
	}
	Cb = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	if Cb != 0 {
		ap = 9
		aR = aQ
		goto g
	}
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	if Cc != 0 {
		ap = 8
		aR = aQ
		goto g
	}
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	if Cd != 0 {
		ap = 7
		aR = aQ
		goto g
	}
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	if Ce != 0 {
		ap = 6
		aR = aQ
		goto g
	}
	Cf = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	if Cf != 0 {
		ap = 5
		aR = aQ
		goto g
	}
	Cg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	if Cg != 0 {
		ap = 4
		aR = aQ
		goto g
	}
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	if Ch != 0 {
		ap = 3
		aR = aQ
		goto g
	}
	Ci = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	if Ci != 0 {
		ap = 2
		aR = aQ
		goto g
	}
	Cj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if Cj != 0 {
		pf = 0
		ii = 1
		pl = ii
		d0 = ii
		io = pf
		bT = ii
		pm = pf
		goto cD
	}
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	pg = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = ij + pg
	ph = 320
	*(*uint16)(unsafe.Add(a, uint32(ij))) = uint16(ph)
	pi = 0
	*(*uint16)(unsafe.Add(a, uint32(ij)+2)) = uint16(pi)
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ik + pg
	*(*uint16)(unsafe.Add(a, uint32(ik)+2)) = uint16(pi)
	*(*uint16)(unsafe.Add(a, uint32(ik))) = uint16(ph)
	qz = 1
	goto aS
cx:
	il = pd
	goto cy
cB:
	pk = il
	goto cC
cJ:
	if 9 < uint32(bT) {
		aj = 1
		goto e
	}
	d1 = 257
	ir = 19539616
	is = 19539680
	it = 1
	iu = 0
	goto aB
cR:
	if cm == 0 {
		goto dS
	}
	iL = fp + cm<<2
	Cz = 0
	*(*uint16)(unsafe.Add(a, uint32(iL)+2)) = uint16(Cz)
	*(*uint8)(unsafe.Add(a, uint32(iL)+1)) = uint8(iB)
	CA = 64
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(CA)
dS:
	CB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = CB + iw<<2
	qz = bT
	goto aS
cL:
	if !(uint32(d1) <= uint32(fr)) {
		iy = 0
		iz = 96
		goto aD
	}
	qi = (fr - d1) << 1
	Cs = int32(*(*uint16)(unsafe.Add(a, uint32(ir+qi))))
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(is+qi))))
	iy = Cs
	iz = Ct
	goto aD
cO:
	cm = (c4+qm)&d3 + c4
	goto cP
cS:
	d5 = d2
	goto cT
cW:
	iG = iE - d5
	goto cX
ck:
	if c6 == 0 {
		zt = d7
		goto aq
	}
	fu = d6
	qF = d7
	fv = ft
	iT = 1 - c6
dT:
	qG = fu + 8
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	fw = int32(int64(CF<<(uint(fu)%32)) + int64(qF))
	qH = fw & qC
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(iS+qH<<2)+1)))
	if uint32(qI) <= uint32(qG) {
		goto dU
	}
	iU = 1
	qJ = iT + iU
	if qJ == iU {
		zt = fw
		goto aq
	}
	fu = fu + 8
	qF = fw
	fv = fv + iU
	iT = qJ
	goto dT
dU:
	bU = fv + 1
	bV = fw
	bW = 0 - iT
	ba = qG
	qK = qH
	a6 = qI
	goto cl
cm:
	switch iV + -16 {
	case 0:
		goto dV
	case 1:
		goto dW
	default:
	}
	q5 = a6 + 7
	if uint32(q5) <= uint32(ba) {
		q9 = bU
		ra = bV
		rb = bW
		rc = ba
		goto dX
	}
	fB = bU
	i5 = bV
	i6 = bW
	fC = ba
dY:
	if i6 == 0 {
		mz = fB
		mA = i5
		mB = fC
		goto x
	}
	q6 = i6 + -1
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	q7 = int32(int64(CK<<(uint(fC)%32)) + int64(i5))
	q8 = fB + 1
	i7 = fC + 8
	if uint32(i7) < uint32(q5) {
		fB = q8
		i5 = q7
		i6 = q6
		fC = i7
		goto dY
	}
	q9 = q8
	ra = q7
	rb = q6
	rc = i7
dX:
	rd = int32(uint32(ra) >> (uint(a6) % 32))
	re = q9
	rf = rc - a6 + -7
	rg = int32(uint32(rd) >> 7)
	rh = rb
	ri = rd&127 + 11
dZ:
	i8 = re
	i9 = rf
	ja = rg
	jb = rh
	c7 = 0
	c8 = ri
d0:
	if uint32(iR) < uint32(c8+bC) {
		goto b2
	}
	jc = c8 & 3
	if jc != 0 {
		goto d1
	}
	fD = bC
	rl = c8
d2:
	if uint32(c8) < 4 {
		je = fD
		goto d3
	}
	c9 = b + fD<<1
	rm = fD
	rn = rl
d4:
	*(*uint16)(unsafe.Add(a, uint32(c9+122))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+120))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+118))) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(c9+116))) = uint16(c7)
	ro = rm + 4
	rp = rn + -4
	if rp != 0 {
		c9 = c9 + 8
		rm = ro
		rn = rp
		goto d4
	}
	je = ro
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = je
	jf = i8
	jg = i9
	jh = ja
	ji = jb
	jj = je
	goto cn
dW:
	qV = a6 + 3
	if uint32(qV) <= uint32(ba) {
		qZ = bU
		q0 = bV
		q1 = bW
		q2 = ba
		goto d5
	}
	fz = bU
	i2 = bV
	i3 = bW
	fA = ba
d6:
	if i3 == 0 {
		mz = fz
		mA = i2
		mB = fA
		goto x
	}
	qW = i3 + -1
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	qX = int32(int64(CJ<<(uint(fA)%32)) + int64(i2))
	qY = fz + 1
	i4 = fA + 8
	if uint32(i4) < uint32(qV) {
		fz = qY
		i2 = qX
		i3 = qW
		fA = i4
		goto d6
	}
	qZ = qY
	q0 = qX
	q1 = qW
	q2 = i4
d5:
	q3 = int32(uint32(q0) >> (uint(a6) % 32))
	q4 = 3
	re = qZ
	rf = q2 - a6 + -3
	rg = int32(uint32(q3) >> (uint(q4) % 32))
	rh = q1
	ri = q3&7 + q4
	goto dZ
dV:
	qN = a6 + 2
	if uint32(qN) <= uint32(ba) {
		iZ = bU
		qR = bV
		i0 = bW
		qS = ba
		goto d7
	}
	fx = bU
	iW = bV
	iX = bW
	fy = ba
d8:
	if iX == 0 {
		mz = fx
		mA = iW
		mB = fy
		goto x
	}
	qO = iX + -1
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	qP = int32(int64(CG<<(uint(fy)%32)) + int64(iW))
	qQ = fx + 1
	iY = fy + 8
	if uint32(iY) < uint32(qN) {
		fx = qQ
		iW = qP
		iX = qO
		fy = iY
		goto d8
	}
	iZ = qQ
	qR = qP
	i0 = qO
	qS = iY
d7:
	qT = qS - a6
	i1 = int32(uint32(qR) >> (uint(a6) % 32))
	if bC == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16800555
		CH = *(*int32)(unsafe.Add(a, uint32(b)+4))
		o = CH
		q = iZ
		r = qT
		s = i1
		P = c5
		t = i0
		G = o
		c = q
		d = r
		h = s
		l = P
		f = t
		goto a
	}
	qU = 3
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(aI+bC<<1))))
	i8 = iZ
	i9 = qT + -2
	ja = int32(uint32(i1) >> 2)
	jb = i0
	c7 = CI
	c8 = i1&qU + qU
	goto d0
d1:
	jd = F + bC<<1
	rj = jc
d9:
	*(*uint16)(unsafe.Add(a, uint32(jd))) = uint16(c7)
	rk = rj + -1
	if rk != 0 {
		jd = jd + 2
		rj = rk
		goto d9
	}
	fD = bC + jc
	rl = c8 & 252
	goto d2
co:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	CN = m.G0
	v = CN - 64
	gY = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = gY
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = gY
	if bB == 0 {
		goto ea
	}
	rq = bB & 3
	if uint32(bB) < 4 {
		rx = 0
		goto eb
	}
	rr = 0
	de = F
ec:
	fE = v + 32
	CO = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	bX = 1
	rs = fE + CO<<(uint(bX)%32)
	CP = int32(*(*uint16)(unsafe.Add(a, uint32(rs))))
	CQ = CP + bX
	*(*uint16)(unsafe.Add(a, uint32(rs))) = uint16(CQ)
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(de+2))))
	rt = fE + CR<<(uint(bX)%32)
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(rt))))
	CT = CS + bX
	*(*uint16)(unsafe.Add(a, uint32(rt))) = uint16(CT)
	ru = 4
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(de+ru))))
	rv = fE + CU<<(uint(bX)%32)
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(rv))))
	CW = CV + bX
	*(*uint16)(unsafe.Add(a, uint32(rv))) = uint16(CW)
	CX = int32(*(*uint16)(unsafe.Add(a, uint32(de+6))))
	rw = fE + CX<<(uint(bX)%32)
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(rw))))
	CZ = CY + bX
	*(*uint16)(unsafe.Add(a, uint32(rw))) = uint16(CZ)
	jk = rr + ru
	if bB&-4 != jk {
		rr = jk
		de = de + 8
		goto ec
	}
	if rq == 0 {
		goto ed
	}
	rx = jk
eb:
	ry = rq
	jl = F + rx<<1
ee:
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	rz = 1
	rA = v + 32 + C0<<(uint(rz)%32)
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(rA))))
	C2 = C1 + rz
	*(*uint16)(unsafe.Add(a, uint32(rA))) = uint16(C2)
	rB = ry + -1
	if rB != 0 {
		ry = rB
		jl = jl + 2
		goto ee
	}
ed:
	rC = *(*int32)(unsafe.Add(a, uint32(al)))
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if rD == 0 {
		aS = rC
		goto aT
	}
	aq = 15
	aU = rD
	aM = rC
h:
	if uint32(aM) < uint32(aq) {
		goto ef
	}
	jp = aq
eg:
	jq = 1
	jr = v + 32 | 2
eh:
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(jr))))
	if Di != 0 {
		fF = jq
		goto ei
	}
	rI = jq + 1
	if aq != rI {
		jq = rI
		jr = jr + 2
		goto eh
	}
	fF = aq
ei:
	if uint32(fF) < uint32(jp) {
		goto ej
	}
	rJ = fF
ek:
	rK = fF
	d8 = aq
	js = aU
	bY = rJ
	rL = 1
el:
	aK = -1
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(fG) {
		ak = aK
		goto f
	}
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	rN = (4-fG<<1)&65534 - rM
	if rN < 0 {
		ak = aK
		goto f
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	rP = rN<<1 - rO
	if rP < 0 {
		ak = aK
		goto f
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	rR = rP<<1 - rQ
	if rR < 0 {
		ak = aK
		goto f
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	rT = rR<<1 - rS
	if rT < 0 {
		ak = aK
		goto f
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	rV = rT<<1 - rU
	if rV < 0 {
		ak = aK
		goto f
	}
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	rX = rV<<1 - rW
	if rX < 0 {
		ak = aK
		goto f
	}
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	rZ = rX<<1 - rY
	if rZ < 0 {
		ak = aK
		goto f
	}
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	r1 = rZ<<1 - r0
	if r1 < 0 {
		ak = aK
		goto f
	}
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	r3 = r1<<1 - r2
	if r3 < 0 {
		ak = aK
		goto f
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	r5 = r3<<1 - r4
	if r5 < 0 {
		ak = aK
		goto f
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	r7 = r5<<1 - r6
	if r7 < 0 {
		ak = aK
		goto f
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	r9 = r7<<1 - r8
	if r9 < 0 {
		ak = aK
		goto f
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	sb = r9<<1 - sa
	if sb < 0 {
		ak = aK
		goto f
	}
	sc = sb << 1
	if uint32(sc) < uint32(js) {
		ak = aK
		goto f
	}
	if sc == js {
		goto em
	}
	if 0|rL != 0 {
		ak = aK
		goto f
	}
em:
	jt = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(jt)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(fG)
	sd = rM + fG
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(sd)
	se = rO + sd
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(se)
	sf = rQ + se
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(sf)
	sg = rS + sf
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(sg)
	sh = rU + sg
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(sh)
	si = rW + sh
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(si)
	sj = rY + si
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(sj)
	sk = r0 + sj
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(sk)
	sl = r2 + sk
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(sl)
	sm = r4 + sl
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(sm)
	sn = r6 + sm
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(sn)
	so = r8 + sn
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(so)
	Dj = sa + so
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(Dj)
	if bB == jt {
		goto D
	}
	if bB == 1 {
		jw = jt
		goto en
	}
	fH = 0
	fI = F
eo:
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if sp == 0 {
		goto ep
	}
	ju = 1
	sq = v + sp<<(uint(ju)%32)
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(sq))))
	Dk = sr + ju
	*(*uint16)(unsafe.Add(a, uint32(sq))) = uint16(Dk)
	*(*uint16)(unsafe.Add(a, uint32(B+sr<<(uint(ju)%32)))) = uint16(fH)
ep:
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(fI+2))))
	if ss == 0 {
		goto eq
	}
	fJ = 1
	st = v + ss<<(uint(fJ)%32)
	su = int32(*(*uint16)(unsafe.Add(a, uint32(st))))
	Dl = su + fJ
	*(*uint16)(unsafe.Add(a, uint32(st))) = uint16(Dl)
	Dm = fH + fJ
	*(*uint16)(unsafe.Add(a, uint32(B+su<<(uint(fJ)%32)))) = uint16(Dm)
eq:
	jv = fH + 2
	if bB&-2 != jv {
		fH = jv
		fI = fI + 4
		goto eo
	}
	if bB&1 == 0 {
		goto D
	}
	jw = jv
en:
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(F+jw<<1))))
	if sv == 0 {
		goto D
	}
	jx = 1
	sw = v + sv<<(uint(jx)%32)
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(sw))))
	Dn = sx + jx
	*(*uint16)(unsafe.Add(a, uint32(sw))) = uint16(Dn)
	*(*uint16)(unsafe.Add(a, uint32(B+sx<<(uint(jx)%32)))) = uint16(jw)
D:
	sy = 0
	switch int32(1) {
	case 0:
		d9 = 20
		jy = B
		jz = B
		jA = sy
		jB = sy
		goto aU
	case 1:
		goto er
	default:
	}
	d9 = 0
	jy = 19539744
	jz = 19539808
	jA = 0
	jB = 0
aU:
	sz = int32(1) << (uint(bY) % 32)
	sA = -1
	Do = *(*int32)(unsafe.Add(a, uint32(z)))
	jC = 0
	sB = rK
	sC = jC
	sD = bY
	sE = jC
	ea = jC
	fK = Do
	sF = sA
	jD = sz
es:
	jE = int32(1) << (uint(sD) % 32)
	cn = sB
	eb = sC
	fL = sE
aV:
	sG = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(B+fL<<(uint(sG)%32)))))
	if uint32(d9) <= uint32(fM+sG) {
		goto et
	}
	jF = fM
	jG = 0
aW:
	jH = 2
	jI = cn - ea
	jJ = int32(-1) << (uint(jI) % 32)
	ec = fK + (int32(uint32(eb)>>(uint(ea)%32))<<(uint(jH)%32) + int32(int64(jE)+int64(jJ))<<(uint(jH)%32))
	sI = jE
eu:
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(jG)
	*(*uint16)(unsafe.Add(a, uint32(ec+2))) = uint16(jF)
	*(*uint8)(unsafe.Add(a, uint32(ec+1))) = uint8(jI)
	sJ = int32(int64(sI) + int64(jJ))
	if sJ != 0 {
		ec = ec + jJ<<(uint(jH)%32)
		sI = sJ
		goto eu
	}
	df = int32(1) << (uint(cn+-1) % 32)
ev:
	if df&eb != 0 {
		df = int32(uint32(df) >> 1)
		goto ev
	}
	sK = v + 32 + cn<<1
	Dr = int32(*(*uint16)(unsafe.Add(a, uint32(sK))))
	sL = -1
	sM = Dr + sL
	*(*uint16)(unsafe.Add(a, uint32(sK))) = uint16(sM)
	if df != 0 {
		goto ew
	}
	co = 0
ex:
	fN = fL + 1
	if sM&65535 != 0 {
		bD = cn
		goto ey
	}
	if cn == d8 {
		goto ez
	}
	sN = 1
	Ds = int32(*(*uint16)(unsafe.Add(a, uint32(B+fN<<(uint(sN)%32)))))
	Dt = int32(*(*uint16)(unsafe.Add(a, uint32(F+Ds<<(uint(sN)%32)))))
	bD = Dt
ey:
	if uint32(bD) <= uint32(bY) {
		cn = bD
		eb = co
		fL = fN
		goto aV
	}
	jK = co & int32(int64(sz)+int64(sA))
	if jK == sF {
		cn = bD
		eb = co
		fL = fN
		goto aV
	}
	if ea != 0 {
		goto eA
	}
	ed = bY
eB:
	sO = bD - ed
	sP = int32(1) << (uint(sO) % 32)
	if uint32(d8) <= uint32(bD) {
		sU = sP
		jO = sO
		goto eC
	}
	jL = bD
	sQ = sP
	jM = v + 32 + bD<<1
eD:
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	sR = sQ - Du
	if sR < 1 {
		goto eE
	}
	sS = 1
	sT = jL + sS
	if uint32(sT) < uint32(d8) {
		jL = sT
		sQ = sR << (uint(sS) % 32)
		jM = jM + 2
		goto eD
	}
	jN = d8 - ed
eF:
	sU = int32(1) << (uint(jN) % 32)
	jO = jN
eC:
	sV = 1
	jP = sU + jD
	if jA&base.B2i32(852 < uint32(jP)) != 0 {
		ak = sV
		goto f
	}
	if jB&base.B2i32(592 < uint32(jP)) != 0 {
		ak = sV
		goto f
	}
	sW = *(*int32)(unsafe.Add(a, uint32(z)))
	jQ = 2
	jR = sW + jK<<(uint(jQ)%32)
	*(*uint8)(unsafe.Add(a, uint32(jR)+1)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(jO)
	sX = fK + jE<<(uint(jQ)%32)
	Dv = int32(uint32(sX-sW) >> (uint(jQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(jR)+2)) = uint16(Dv)
	sB = bD
	sC = co
	sD = jO
	sE = fN
	ea = ed
	fK = sX
	sF = jK
	jD = jP
	goto es
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	DA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ee = F + DB<<1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	DC = m.G0
	w = DC - 64
	gZ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = gZ
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = gZ
	if bZ == 0 {
		goto eH
	}
	sZ = bZ & 3
	if uint32(bZ) < 4 {
		s6 = 0
		goto eI
	}
	s0 = 0
	dg = ee
eJ:
	fO = w + 32
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	b0 = 1
	s1 = fO + DD<<(uint(b0)%32)
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(s1))))
	DF = DE + b0
	*(*uint16)(unsafe.Add(a, uint32(s1))) = uint16(DF)
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(dg+2))))
	s2 = fO + DG<<(uint(b0)%32)
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(s2))))
	DI = DH + b0
	*(*uint16)(unsafe.Add(a, uint32(s2))) = uint16(DI)
	s3 = 4
	DJ = int32(*(*uint16)(unsafe.Add(a, uint32(dg+s3))))
	s4 = fO + DJ<<(uint(b0)%32)
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(s4))))
	DL = DK + b0
	*(*uint16)(unsafe.Add(a, uint32(s4))) = uint16(DL)
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(dg+6))))
	s5 = fO + DM<<(uint(b0)%32)
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(s5))))
	DO = DN + b0
	*(*uint16)(unsafe.Add(a, uint32(s5))) = uint16(DO)
	jT = s0 + s3
	if bZ&-4 != jT {
		s0 = jT
		dg = dg + 8
		goto eJ
	}
	if sZ == 0 {
		goto eK
	}
	s6 = jT
eI:
	s7 = sZ
	jU = ee + s6<<1
eL:
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	s8 = 1
	s9 = w + 32 + DP<<(uint(s8)%32)
	DQ = int32(*(*uint16)(unsafe.Add(a, uint32(s9))))
	DR = DQ + s8
	*(*uint16)(unsafe.Add(a, uint32(s9))) = uint16(DR)
	ta = s7 + -1
	if ta != 0 {
		s7 = ta
		jU = jU + 2
		goto eL
	}
eK:
	tb = *(*int32)(unsafe.Add(a, uint32(ao)))
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if tc == 0 {
		aV = tb
		goto aX
	}
	ar = 15
	aX = tc
	aN = tb
i:
	if uint32(aN) < uint32(ar) {
		goto eM
	}
	jY = ar
eN:
	jZ = 1
	j0 = w + 32 | 2
eO:
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	if D7 != 0 {
		fP = jZ
		goto eP
	}
	th = jZ + 1
	if ar != th {
		jZ = th
		j0 = j0 + 2
		goto eO
	}
	fP = ar
eP:
	if uint32(fP) < uint32(jY) {
		goto eQ
	}
	ti = fP
eR:
	tj = fP
	ef = ar
	j1 = aX
	bE = ti
	tk = 1
eS:
	aL = -1
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(fQ) {
		af = aL
		goto d
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	tm = (4-fQ<<1)&65534 - tl
	if tm < 0 {
		af = aL
		goto d
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	to = tm<<1 - tn
	if to < 0 {
		af = aL
		goto d
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	tq = to<<1 - tp
	if tq < 0 {
		af = aL
		goto d
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	ts = tq<<1 - tr
	if ts < 0 {
		af = aL
		goto d
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	tu = ts<<1 - tt
	if tu < 0 {
		af = aL
		goto d
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	tw = tu<<1 - tv
	if tw < 0 {
		af = aL
		goto d
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	ty = tw<<1 - tx
	if ty < 0 {
		af = aL
		goto d
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	tA = ty<<1 - tz
	if tA < 0 {
		af = aL
		goto d
	}
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	tC = tA<<1 - tB
	if tC < 0 {
		af = aL
		goto d
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	tE = tC<<1 - tD
	if tE < 0 {
		af = aL
		goto d
	}
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	tG = tE<<1 - tF
	if tG < 0 {
		af = aL
		goto d
	}
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	tI = tG<<1 - tH
	if tI < 0 {
		af = aL
		goto d
	}
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	tK = tI<<1 - tJ
	if tK < 0 {
		af = aL
		goto d
	}
	tL = tK << 1
	if uint32(tL) < uint32(j1) {
		af = aL
		goto d
	}
	if tL == j1 {
		goto eT
	}
	if 0|tk != 0 {
		af = aL
		goto d
	}
eT:
	j2 = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(j2)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(fQ)
	tM = tl + fQ
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(tM)
	tN = tn + tM
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(tN)
	tO = tp + tN
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(tO)
	tP = tr + tO
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(tP)
	tQ = tt + tP
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(tQ)
	tR = tv + tQ
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(tR)
	tS = tx + tR
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(tS)
	tT = tz + tS
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(tT)
	tU = tB + tT
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(tU)
	tV = tD + tU
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(tV)
	tW = tF + tV
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(tW)
	tX = tH + tW
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(tX)
	D8 = tJ + tX
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(D8)
	if bZ == j2 {
		goto E
	}
	if bZ == 1 {
		j5 = j2
		goto eU
	}
	fR = 0
	fS = ee
eV:
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(fS))))
	if tY == 0 {
		goto eW
	}
	j3 = 1
	tZ = w + tY<<(uint(j3)%32)
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(tZ))))
	D9 = t0 + j3
	*(*uint16)(unsafe.Add(a, uint32(tZ))) = uint16(D9)
	*(*uint16)(unsafe.Add(a, uint32(B+t0<<(uint(j3)%32)))) = uint16(fR)
eW:
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(fS+2))))
	if t1 == 0 {
		goto eX
	}
	fT = 1
	t2 = w + t1<<(uint(fT)%32)
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(t2))))
	Ea = t3 + fT
	*(*uint16)(unsafe.Add(a, uint32(t2))) = uint16(Ea)
	Eb = fR + fT
	*(*uint16)(unsafe.Add(a, uint32(B+t3<<(uint(fT)%32)))) = uint16(Eb)
eX:
	j4 = fR + 2
	if bZ&-2 != j4 {
		fR = j4
		fS = fS + 4
		goto eV
	}
	if bZ&1 == 0 {
		goto E
	}
	j5 = j4
eU:
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(ee+j5<<1))))
	if t4 == 0 {
		goto E
	}
	j6 = 1
	t5 = w + t4<<(uint(j6)%32)
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(t5))))
	Ec = t6 + j6
	*(*uint16)(unsafe.Add(a, uint32(t5))) = uint16(Ec)
	*(*uint16)(unsafe.Add(a, uint32(B+t6<<(uint(j6)%32)))) = uint16(j5)
E:
	t7 = 0
	switch int32(2) {
	case 0:
		eg = 20
		j7 = B
		j8 = B
		j9 = t7
		ka = t7
		goto aY
	case 1:
		goto eY
	default:
	}
	if 9 < uint32(bE) {
		af = 1
		goto d
	}
	eg = 0
	j7 = 19539744
	j8 = 19539808
	j9 = 0
	ka = 1
aY:
	t8 = int32(1) << (uint(bE) % 32)
	t9 = -1
	Ed = *(*int32)(unsafe.Add(a, uint32(z)))
	kb = 0
	ua = tj
	ub = kb
	uc = bE
	ud = kb
	eh = kb
	fU = Ed
	ue = t9
	kc = t8
eZ:
	kd = int32(1) << (uint(uc) % 32)
	cp = ua
	ei = ub
	fV = ud
aZ:
	uf = 1
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(B+fV<<(uint(uf)%32)))))
	if uint32(eg) <= uint32(fW+uf) {
		goto e0
	}
	ke = fW
	kf = 0
a0:
	kg = 2
	kh = cp - eh
	ki = int32(-1) << (uint(kh) % 32)
	ej = fU + (int32(uint32(ei)>>(uint(eh)%32))<<(uint(kg)%32) + int32(int64(kd)+int64(ki))<<(uint(kg)%32))
	uh = kd
e1:
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(kf)
	*(*uint16)(unsafe.Add(a, uint32(ej+2))) = uint16(ke)
	*(*uint8)(unsafe.Add(a, uint32(ej+1))) = uint8(kh)
	ui = int32(int64(uh) + int64(ki))
	if ui != 0 {
		ej = ej + ki<<(uint(kg)%32)
		uh = ui
		goto e1
	}
	dh = int32(1) << (uint(cp+-1) % 32)
e2:
	if dh&ei != 0 {
		dh = int32(uint32(dh) >> 1)
		goto e2
	}
	uj = w + 32 + cp<<1
	Eg = int32(*(*uint16)(unsafe.Add(a, uint32(uj))))
	uk = -1
	ul = Eg + uk
	*(*uint16)(unsafe.Add(a, uint32(uj))) = uint16(ul)
	if dh != 0 {
		goto e3
	}
	cq = 0
e4:
	fX = fV + 1
	if ul&65535 != 0 {
		bF = cp
		goto e5
	}
	if cp == ef {
		goto e6
	}
	um = 1
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(B+fX<<(uint(um)%32)))))
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(ee+Eh<<(uint(um)%32)))))
	bF = Ei
e5:
	if uint32(bF) <= uint32(bE) {
		cp = bF
		ei = cq
		fV = fX
		goto aZ
	}
	kj = cq & int32(int64(t8)+int64(t9))
	if kj == ue {
		cp = bF
		ei = cq
		fV = fX
		goto aZ
	}
	if eh != 0 {
		goto e7
	}
	ek = bE
e8:
	un = bF - ek
	uo = int32(1) << (uint(un) % 32)
	if uint32(ef) <= uint32(bF) {
		ut = uo
		kn = un
		goto e9
	}
	kk = bF
	up = uo
	kl = w + 32 + bF<<1
fa:
	Ej = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	uq = up - Ej
	if uq < 1 {
		goto fb
	}
	ur = 1
	us = kk + ur
	if uint32(us) < uint32(ef) {
		kk = us
		up = uq << (uint(ur) % 32)
		kl = kl + 2
		goto fa
	}
	km = ef - ek
fc:
	ut = int32(1) << (uint(km) % 32)
	kn = km
e9:
	uu = 1
	ko = ut + kc
	if j9&base.B2i32(852 < uint32(ko)) != 0 {
		af = uu
		goto d
	}
	if ka&base.B2i32(592 < uint32(ko)) != 0 {
		af = uu
		goto d
	}
	uv = *(*int32)(unsafe.Add(a, uint32(z)))
	kp = 2
	kq = uv + kj<<(uint(kp)%32)
	*(*uint8)(unsafe.Add(a, uint32(kq)+1)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(kq))) = uint8(kn)
	uw = fU + kd<<(uint(kp)%32)
	Ek = int32(uint32(uw-uv) >> (uint(kp) % 32))
	*(*uint16)(unsafe.Add(a, uint32(kq)+2)) = uint16(Ek)
	ua = bF
	ub = cq
	uc = kn
	ud = fX
	eh = ek
	fU = uw
	ue = kj
	kc = ko
	goto eZ
fd:
	if ak == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16794109
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Dz
	q = da
	r = db
	s = dc
	P = ak
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
f:
	goto fd
a1:
	*(*int32)(unsafe.Add(a, uint32(al))) = sY
	ak = 0
	goto f
aT:
	aT = 0
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if C4 == aT {
		goto fe
	}
	aq = 14
	aU = aT
	aM = aS
	goto h
ea:
	C3 = *(*int32)(unsafe.Add(a, uint32(al)))
	aS = C3
	goto aT
fe:
	C5 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if C5 != 0 {
		aq = 13
		aU = aT
		aM = aS
		goto h
	}
	C6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if C6 != 0 {
		aq = 12
		aU = aT
		aM = aS
		goto h
	}
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if C7 != 0 {
		aq = 11
		aU = aT
		aM = aS
		goto h
	}
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if C8 != 0 {
		aq = 10
		aU = aT
		aM = aS
		goto h
	}
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if C9 != 0 {
		aq = 9
		aU = aT
		aM = aS
		goto h
	}
	Da = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if Da != 0 {
		aq = 8
		aU = aT
		aM = aS
		goto h
	}
	Db = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if Db != 0 {
		aq = 7
		aU = aT
		aM = aS
		goto h
	}
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if Dc != 0 {
		aq = 6
		aU = aT
		aM = aS
		goto h
	}
	Dd = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if Dd != 0 {
		aq = 5
		aU = aT
		aM = aS
		goto h
	}
	De = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if De != 0 {
		aq = 4
		aU = aT
		aM = aS
		goto h
	}
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if Df != 0 {
		aq = 3
		aU = aT
		aM = aS
		goto h
	}
	Dg = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if Dg != 0 {
		aq = 2
		aU = aT
		aM = aS
		goto h
	}
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if Dh != 0 {
		rE = 0
		jm = 1
		rK = jm
		d8 = jm
		js = rE
		bY = jm
		rL = rE
		goto el
	}
	jn = *(*int32)(unsafe.Add(a, uint32(z)))
	rF = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = jn + rF
	rG = 320
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(rG)
	rH = 0
	*(*uint16)(unsafe.Add(a, uint32(jn)+2)) = uint16(rH)
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = jo + rF
	*(*uint16)(unsafe.Add(a, uint32(jo)+2)) = uint16(rH)
	*(*uint16)(unsafe.Add(a, uint32(jo))) = uint16(rG)
	sY = 1
	goto a1
ef:
	jp = aM
	goto eg
ej:
	rJ = jp
	goto ek
er:
	if 9 < uint32(bY) {
		ak = 1
		goto f
	}
	d9 = 257
	jy = 19539616
	jz = 19539680
	jA = 1
	jB = 0
	goto aU
ez:
	if co == 0 {
		goto ff
	}
	jS = fK + co<<2
	Dw = 0
	*(*uint16)(unsafe.Add(a, uint32(jS)+2)) = uint16(Dw)
	*(*uint8)(unsafe.Add(a, uint32(jS)+1)) = uint8(jI)
	Dx = 64
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(Dx)
ff:
	Dy = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Dy + jD<<2
	sY = bY
	goto a1
et:
	if !(uint32(d9) <= uint32(fM)) {
		jF = 0
		jG = 96
		goto aW
	}
	sH = (fM - d9) << 1
	Dp = int32(*(*uint16)(unsafe.Add(a, uint32(jy+sH))))
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(jz+sH))))
	jF = Dp
	jG = Dq
	goto aW
ew:
	co = (df+sL)&eb + df
	goto ex
eA:
	ed = ea
	goto eB
eE:
	jN = jL - ed
	goto eF
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		uy = da
		uz = db
		uA = dc
		uB = 0
		uC = dd
		goto P
	}
	x = e
	H = k
	I = g
	y = b
	J = j
	L = da
	N = db
	O = dc
	K = p
	D = dd
	A = i
	C = n
	E = 0
	goto b
fh:
	if af == 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 16794187
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Eo
	q = da
	r = db
	s = dc
	P = af
	t = dd
	G = o
	c = q
	d = r
	h = s
	l = P
	f = t
	goto a
d:
	goto fh
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ux
	af = 0
	goto d
aX:
	aW = 0
	DT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if DT == aW {
		goto fi
	}
	ar = 14
	aX = aW
	aN = aV
	goto i
eH:
	DS = *(*int32)(unsafe.Add(a, uint32(ao)))
	aV = DS
	goto aX
fi:
	DU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if DU != 0 {
		ar = 13
		aX = aW
		aN = aV
		goto i
	}
	DV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if DV != 0 {
		ar = 12
		aX = aW
		aN = aV
		goto i
	}
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if DW != 0 {
		ar = 11
		aX = aW
		aN = aV
		goto i
	}
	DX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if DX != 0 {
		ar = 10
		aX = aW
		aN = aV
		goto i
	}
	DY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if DY != 0 {
		ar = 9
		aX = aW
		aN = aV
		goto i
	}
	DZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if DZ != 0 {
		ar = 8
		aX = aW
		aN = aV
		goto i
	}
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if D0 != 0 {
		ar = 7
		aX = aW
		aN = aV
		goto i
	}
	D1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if D1 != 0 {
		ar = 6
		aX = aW
		aN = aV
		goto i
	}
	D2 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if D2 != 0 {
		ar = 5
		aX = aW
		aN = aV
		goto i
	}
	D3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if D3 != 0 {
		ar = 4
		aX = aW
		aN = aV
		goto i
	}
	D4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if D4 != 0 {
		ar = 3
		aX = aW
		aN = aV
		goto i
	}
	D5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if D5 != 0 {
		ar = 2
		aX = aW
		aN = aV
		goto i
	}
	D6 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if D6 != 0 {
		td = 0
		jV = 1
		tj = jV
		ef = jV
		j1 = td
		bE = jV
		tk = td
		goto eS
	}
	jW = *(*int32)(unsafe.Add(a, uint32(z)))
	te = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = jW + te
	tf = 320
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tf)
	tg = 0
	*(*uint16)(unsafe.Add(a, uint32(jW)+2)) = uint16(tg)
	jX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = jX + te
	*(*uint16)(unsafe.Add(a, uint32(jX)+2)) = uint16(tg)
	*(*uint16)(unsafe.Add(a, uint32(jX))) = uint16(tf)
	ux = 1
	goto a2
eM:
	jY = aN
	goto eN
eQ:
	ti = jY
	goto eR
eY:
	if 9 < uint32(bE) {
		af = 1
		goto d
	}
	eg = 257
	j7 = 19539616
	j8 = 19539680
	j9 = 1
	ka = 0
	goto aY
e6:
	if cq == 0 {
		goto fj
	}
	kr = fU + cq<<2
	El = 0
	*(*uint16)(unsafe.Add(a, uint32(kr)+2)) = uint16(El)
	*(*uint8)(unsafe.Add(a, uint32(kr)+1)) = uint8(kh)
	Em = 64
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(Em)
fj:
	En = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = En + kc<<2
	ux = bE
	goto a2
e0:
	if !(uint32(eg) <= uint32(fW)) {
		ke = 0
		kf = 96
		goto a0
	}
	ug = (fW - eg) << 1
	Ee = int32(*(*uint16)(unsafe.Add(a, uint32(j7+ug))))
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(j8+ug))))
	ke = Ee
	kf = Ef
	goto a0
e3:
	cq = (dh+uk)&ei + dh
	goto e4
e7:
	ek = eh
	goto e8
fb:
	km = kk - ek
	goto fc
ax:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62]))) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(R)+80))
	w5 = -1
	FF = *(*int32)(unsafe.Add(a, uint32(R)+88))
	w6 = int32(int64(w5<<(uint(FF)%32)) ^ int64(w5))
	w7 = lc + dj&w6<<2
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(w7)+1)))
	if uint32(di) < uint32(w8) {
		goto fk
	}
	ey = el
	dn = dj
	cG = b2
	lf = w7
	br = w8
	do = di
fl:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(lf)+2)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if uint32((lg+-1)&255) <= 14 {
		goto fm
	}
	xv = xe
	ez = ey
	xw = dn
	eA = cG
	xx = 0
	xy = lg
	gk = br
	xz = do
fn:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = xv & 65535
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62]))) = xx + gk
	gl = xz - gk
	gm = int32(uint32(xw) >> (uint(gk) % 32))
	gn = xy & 255
	if gn != 0 {
		goto fo
	}
	xA = 16205
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = xA
	as = Q
	at = bG
	au = bH
	av = cr
	aw = R
	o = xA
	ag = b1
	q = ez
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	r = gl
	s = gm
	P = bI
	aF = bJ
	t = eA
	ah = bK
	ai = aY
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
fp:
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+1)) = uint8(FC)
	bN = cE
	bp = cF + 2
	bq = bM
	bO = cD
	goto k
fq:
	wQ = ae - es
	gb = 0
	wR = a7
fr:
	k7 = ae + gb
	k8 = wQ + gb
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(Fx)
	wS = 1
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(k8+wS))))
	*(*uint8)(unsafe.Add(a, uint32(k7+wS))) = uint8(Fy)
	k9 = 2
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(k8+k9))))
	*(*uint8)(unsafe.Add(a, uint32(k7+k9))) = uint8(Fz)
	ew = gb + 3
	wT = wR + -3
	if uint32(k9) < uint32(wT) {
		gb = ew
		wR = wT
		goto fr
	}
	ex = ae + ew
	if a7 == ew {
		bN = cE
		bp = ex
		bq = bM
		bO = cD
		goto k
	}
	wU = wQ + ew
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(FA)
	if a7+-2 == ew {
		goto fs
	}
	bN = cE
	bp = ex + 1
	bq = bM
	bO = cD
	goto k
a3:
	if a3 != 0 {
		goto ft
	}
	vg = b3 + (ks - a4)
	if uint32(a4) < uint32(a7) {
		goto fu
	}
	b5 = ae
	b6 = vg
	bo = a7
n:
	if uint32(bo) < 3 {
		cF = b5
		f9 = b6
		ga = bo
		goto a4
	}
	wt = bo + -3
	wu = 3
	Fg = base.I32_div_u_s(wt, wu)
	k1 = (Fg + 1) & wu
	if k1 == 0 {
		k2 = b5
		k3 = b6
		k4 = bo
		goto fv
	}
	eu = b5
	ev = b6
	wv = k1
fw:
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(Fh)
	ww = 1
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ev+ww))))
	*(*uint8)(unsafe.Add(a, uint32(eu+ww))) = uint8(Fi)
	wx = 2
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(ev+wx))))
	*(*uint8)(unsafe.Add(a, uint32(eu+wx))) = uint8(Fj)
	wy = 3
	wz = eu + wy
	wA = ev + wy
	wB = wv + -1
	if wB != 0 {
		eu = wz
		ev = wA
		wv = wB
		goto fw
	}
	k2 = wz
	k3 = wA
	k4 = bo - k1*3
fv:
	if uint32(wt) < 9 {
		cF = k2
		f9 = k3
		ga = k4
		goto a4
	}
	a0 = k2
	a1 = k3
	wC = k4
fx:
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(Fk)
	wD = 1
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wD))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wD))) = uint8(Fl)
	k5 = 2
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(a1+k5))))
	*(*uint8)(unsafe.Add(a, uint32(a0+k5))) = uint8(Fm)
	wE = 3
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wE))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wE))) = uint8(Fn)
	wF = 4
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wF))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wF))) = uint8(Fo)
	wG = 5
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wG))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wG))) = uint8(Fp)
	wH = 6
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wH))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wH))) = uint8(Fq)
	wI = 7
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wI))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wI))) = uint8(Fr)
	wJ = 8
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wJ))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wJ))) = uint8(Fs)
	wK = 9
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wK))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wK))) = uint8(Ft)
	wL = 10
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wL))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wL))) = uint8(Fu)
	wM = 11
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(a1+wM))))
	*(*uint8)(unsafe.Add(a, uint32(a0+wM))) = uint8(Fv)
	wN = 12
	wO = a0 + wN
	wP = a1 + wN
	k6 = wC + -12
	if uint32(k5) < uint32(k6) {
		a0 = wO
		a1 = wP
		wC = k6
		goto fx
	}
	cF = wO
	f9 = wP
	ga = k6
a4:
	if ga != 0 {
		goto fy
	}
	bN = cE
	bp = cF
	bq = bM
	bO = cD
	goto k
a5:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = vf
	la = vc
	gc = ae
	lb = vd
	gd = ve
	goto ay
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = kJ
	vc = kG
	vd = kH
	ve = kI
	vf = 16209
	goto a5
a6:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(u7)+2)))
	er = u8 & 15
	if uint32(dm) < uint32(er) {
		goto fz
	}
	f6 = kD
	bM = cA
	kF = dm
a7:
	va = -1
	cC = f6 & int32(int64(va<<(uint(er)%32))^int64(va))
	cD = kF - er
	cE = int32(uint32(f6) >> (uint(er) % 32))
	es = cC + cB
	vb = ae - (em + (fY - aY))
	if uint32(es) <= uint32(vb) {
		goto fq
	}
	a4 = es - vb
	if uint32(a4) <= uint32(Eu) {
		goto a3
	}
	EF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[61])))
	if EF == 0 {
		goto a3
	}
	kG = cE
	kH = bM
	kI = cD
	kJ = 16873164
	goto F
fA:
	if f2&32 != 0 {
		vc = bL
		vd = b4
		ve = bf
		vf = 16191
		goto a5
	}
	kG = bL
	kH = b4
	kI = bf
	kJ = 16911428
	goto F
ch:
	f2 = kv & 255
	if kv&16 == 0 {
		goto fB
	}
	uP = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+2)))
	ep = f2 & 15
	if ep != 0 {
		goto fC
	}
	dl = bf
	kx = bL
	eq = b4
	a7 = uP
fD:
	if 14 < uint32(dl) {
		uT = dl
		ky = kx
		cA = eq
		goto fE
	}
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+1)))
	uT = dl | 16
	ky = int32(int64(int32(int64(Ez<<(uint(dl)%32))+int64(kx))) + int64(EA<<(uint(dl+8)%32)))
	cA = eq + 2
fE:
	f3 = uK + ky&int32(int64(f1<<(uint(Eq)%32))^int64(f1))<<2
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+1)))
	uV = uT - uU
	uW = int32(uint32(ky) >> (uint(uU) % 32))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if kz&16 != 0 {
		kD = uW
		dm = uV
		u7 = f3
		u8 = kz
		goto a6
	}
	f4 = uW
	kA = uV
	uX = f3
	kB = kz
fF:
	if kB&64 != 0 {
		goto fG
	}
	EB = int32(*(*uint16)(unsafe.Add(a, uint32(uX)+2)))
	uY = 2
	uZ = -1
	f5 = uK + EB<<(uint(uY)%32) + f4&int32(int64(uZ<<(uint(kB)%32))^int64(uZ))<<(uint(uY)%32)
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+1)))
	u1 = kA - u0
	u2 = int32(uint32(f4) >> (uint(u0) % 32))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if kC&16 != 0 {
		kD = u2
		dm = u1
		u7 = f5
		u8 = kC
		goto a6
	}
	f4 = u2
	kA = u1
	uX = f5
	kB = kC
	goto fF
fB:
	if f2&64 != 0 {
		goto fA
	}
	EC = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+2)))
	u3 = 2
	u4 = -1
	u5 = uL + EC<<(uint(u3)%32) + bL&int32(int64(u4<<(uint(f2)%32))^int64(u4))<<(uint(u3)%32)
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+1)))
	bL = int32(uint32(bL) >> (uint(u6) % 32))
	bf = bf - u6
	eo = u5
	goto cg
fC:
	if uint32(bf) < uint32(ep) {
		goto fH
	}
	kw = bL
	uQ = bf
	uR = b4
fI:
	uS = -1
	dl = uQ - ep
	kx = int32(uint32(kw) >> (uint(ep) % 32))
	eq = uR
	a7 = kw&int32(int64(uS<<(uint(ep)%32))^int64(uS)) + uP
	goto fD
fH:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	kw = int32(int64(Ey<<(uint(bf)%32)) + int64(bL))
	uQ = bf + 8
	uR = b4 + 1
	goto fI
fG:
	kG = f4
	kH = cA
	kI = kA
	kJ = 16911531
	goto F
fz:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	u9 = int32(int64(ED<<(uint(dm)%32)) + int64(kD))
	kE = dm + 8
	if !(uint32(kE) < uint32(er)) {
		f6 = u9
		bM = cA + 1
		kF = kE
		goto a7
	}
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	f6 = int32(int64(EE<<(uint(kE)%32)) + int64(u9))
	bM = cA + 2
	kF = dm + 16
	goto a7
r:
	b5 = et
	b6 = et - es
	bo = a7 - a4
	goto n
ft:
	if uint32(a4) <= uint32(a3) {
		goto fJ
	}
	vz = b3 + (a3 + ks - a4)
	f7 = a4 - a3
	if uint32(f7) < uint32(a7) {
		goto fK
	}
	b5 = ae
	b6 = vz
	bo = a7
	goto n
fu:
	vh = a4 & 7
	if vh == 0 {
		kN = ae
		vm = vg
		vn = a4
		goto fL
	}
	kK = ae
	kL = uD + ae - cC - cB
	vi = vh
fM:
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(EG)
	vj = 1
	kM = kL + vj
	vk = kK + vj
	vl = vi + -1
	if vl != 0 {
		kK = vk
		kL = kM
		vi = vl
		goto fM
	}
	kN = vk
	vm = fZ + kM
	vn = 0 - kM
fL:
	if 4294967288 < uint32(aY-(f0+cC+cB)+ae) {
		et = kN
		goto r
	}
	bg = kN
	bh = vm
	vo = vn
fN:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(EH)
	vp = 1
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vp))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vp))) = uint8(EI)
	vq = 2
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vq))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vq))) = uint8(EJ)
	vr = 3
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vr))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vr))) = uint8(EK)
	vs = 4
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vs))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vs))) = uint8(EL)
	vt = 5
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vt))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vt))) = uint8(EM)
	vu = 6
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vu))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vu))) = uint8(EN)
	vv = 7
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(bh+vv))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vv))) = uint8(EO)
	vw = 8
	vx = bg + vw
	vy = vo + -8
	if vy != 0 {
		bg = vx
		bh = bh + vw
		vo = vy
		goto fN
	}
	et = vx
	goto r
fJ:
	wa = b3 + (a3 - a4)
	if uint32(a4) < uint32(a7) {
		goto fO
	}
	b5 = ae
	b6 = wa
	bo = a7
	goto n
fK:
	vA = f7 & 7
	if vA == 0 {
		kR = ae
		vF = vz
		vG = f7
		goto fP
	}
	kO = ae
	kP = uJ - fY - em + ae - cC - cB
	vB = vA
fQ:
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+kP))))
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(EP)
	vC = 1
	kQ = kP + vC
	vD = kO + vC
	vE = vB + -1
	if vE != 0 {
		kO = vD
		kP = kQ
		vB = vE
		goto fQ
	}
	kR = vD
	vF = fZ + kQ
	vG = 0 - kQ
fP:
	if 4294967288 < uint32(uJ-(f0+cC+cB)+ae) {
		f8 = kR
		goto fR
	}
	bi = kR
	bj = vF
	vH = vG
fS:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(EQ)
	vI = 1
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vI))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vI))) = uint8(ER)
	vJ = 2
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vJ))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vJ))) = uint8(ES)
	vK = 3
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vK))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vK))) = uint8(ET)
	vL = 4
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vL))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vL))) = uint8(EU)
	vM = 5
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vM))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vM))) = uint8(EV)
	vN = 6
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vN))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vN))) = uint8(EW)
	vO = 7
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(bj+vO))))
	*(*uint8)(unsafe.Add(a, uint32(bi+vO))) = uint8(EX)
	vP = 8
	vQ = bi + vP
	vR = vH + -8
	if vR != 0 {
		bi = vQ
		bj = bj + vP
		vH = vR
		goto fS
	}
	f8 = vQ
fR:
	kS = a7 - f7
	if !(uint32(a3) < uint32(kS)) {
		b5 = f8
		b6 = b3
		bo = kS
		goto n
	}
	if uF != 0 {
		goto fT
	}
	kV = f8
	vX = b3
	vY = a3
fU:
	if uint32(a3) < 8 {
		kW = kV
		goto fV
	}
	bk = kV
	bl = vX
	vZ = vY
fW:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(EZ)
	v0 = 1
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v0))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v0))) = uint8(E0)
	v1 = 2
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v1))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v1))) = uint8(E1)
	v2 = 3
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v2))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v2))) = uint8(E2)
	v3 = 4
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v3))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v3))) = uint8(E3)
	v4 = 5
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v4))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v4))) = uint8(E4)
	v5 = 6
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v5))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v5))) = uint8(E5)
	v6 = 7
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+v6))))
	*(*uint8)(unsafe.Add(a, uint32(bk+v6))) = uint8(E6)
	v7 = 8
	v8 = bk + v7
	v9 = vZ + -8
	if v9 != 0 {
		bk = v8
		bl = bl + v7
		vZ = v9
		goto fW
	}
	kW = v8
fV:
	b5 = kW
	b6 = kW - es
	bo = kS - a3
	goto n
fT:
	kT = f8
	kU = b3
	vS = uF
fX:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(EY)
	vT = 1
	vU = kT + vT
	vV = kU + vT
	vW = vS + -1
	if vW != 0 {
		kT = vU
		kU = vV
		vS = vW
		goto fX
	}
	kV = vU
	vX = vV
	vY = a3 & -8
	goto fU
fO:
	wb = a4 & 7
	if wb == 0 {
		k0 = ae
		wg = wa
		wh = a4
		goto fY
	}
	kX = ae
	kY = uD + ae - cC - cB
	wc = wb
fZ:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(uE+kY))))
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(E7)
	wd = 1
	kZ = kY + wd
	we = kX + wd
	wf = wc + -1
	if wf != 0 {
		kX = we
		kY = kZ
		wc = wf
		goto fZ
	}
	k0 = we
	wg = uE + kZ
	wh = 0 - kZ
fY:
	if 4294967288 < uint32(aY-(f0+cC+cB)+ae) {
		et = k0
		goto r
	}
	bm = k0
	bn = wg
	wi = wh
f0:
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(E8)
	wj = 1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wj))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wj))) = uint8(E9)
	wk = 2
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wk))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wk))) = uint8(Fa)
	wl = 3
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wl))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wl))) = uint8(Fb)
	wm = 4
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wm))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wm))) = uint8(Fc)
	wn = 5
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wn))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wn))) = uint8(Fd)
	wo = 6
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wo))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wo))) = uint8(Fe)
	wp = 7
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(bn+wp))))
	*(*uint8)(unsafe.Add(a, uint32(bm+wp))) = uint8(Ff)
	wq = 8
	wr = bm + wq
	ws = wi + -8
	if ws != 0 {
		bm = wr
		bn = bn + wq
		wi = ws
		goto f0
	}
	et = wr
	goto r
fy:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(Fw)
	if ga == 2 {
		goto fp
	}
	bN = cE
	bp = cF + 1
	bq = bM
	bO = cD
	goto k
fs:
	wV = 1
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(wU+wV))))
	*(*uint8)(unsafe.Add(a, uint32(ex+wV))) = uint8(FB)
	bN = cE
	bp = ex + 2
	bq = bM
	bO = cD
	goto k
fk:
	if b2 == 0 {
		zz = dj
		goto ak
	}
	ge = di
	w9 = dj
	gf = el
	ld = 1 - b2
f1:
	xa = ge + 8
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	gg = int32(int64(FG<<(uint(ge)%32)) + int64(w9))
	xb = lc + gg&w6<<2
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(xb)+1)))
	if uint32(xc) <= uint32(xa) {
		goto f2
	}
	le = 1
	xd = ld + le
	if xd == le {
		zz = gg
		goto ak
	}
	ge = ge + 8
	w9 = gg
	gf = gf + le
	ld = xd
	goto f1
f2:
	ey = gf + 1
	dn = gg
	cG = 0 - ld
	lf = xb
	br = xc
	do = xa
	goto fl
fm:
	xf = 2
	xg = lc + xe<<(uint(xf)%32)
	xh = -1
	xi = int32(int64(xh<<(uint(br+lg)%32)) ^ int64(xh))
	xj = xg + int32(uint32(dn&xi)>>(uint(br)%32))<<(uint(xf)%32)
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(xj)+1)))
	if uint32(do) < uint32(br+xk) {
		goto f3
	}
	xq = ey
	xr = dn
	xs = cG
	lj = xj
	xt = xk
	xu = do
f4:
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(lj))))
	FJ = int32(*(*uint16)(unsafe.Add(a, uint32(lj)+2)))
	xv = FJ
	ez = xq
	xw = int32(uint32(xr) >> (uint(br) % 32))
	eA = xs
	xx = br
	xy = FI
	gk = xt
	xz = xu - br
	goto fn
f3:
	if cG == 0 {
		zy = dn
		goto al
	}
	gh = do
	gi = ey
	xl = dn
	lh = 1 - cG
f5:
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gj = int32(int64(FH<<(uint(gh)%32)) + int64(xl))
	xm = xg + int32(uint32(gj&xi)>>(uint(br)%32))<<2
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(xm)+1)))
	xo = gh + 8
	if uint32(br+xn) <= uint32(xo) {
		goto f6
	}
	li = 1
	xp = lh + li
	if xp == li {
		zy = gj
		goto al
	}
	gh = gh + 8
	gi = gi + li
	xl = gj
	lh = xp
	goto f5
f6:
	xq = gi + 1
	xr = gj
	xs = 0 - lh
	lj = xm
	xt = xn
	xu = xo
	goto f4
fo:
	if gn&32 != 0 {
		xB = 16191
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = xB
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62]))) = -1
		as = Q
		at = bG
		au = bH
		av = cr
		aw = R
		o = xB
		ag = b1
		q = ez
		ax = cs
		ay = ct
		az = cu
		aA = cv
		aB = cw
		aC = cx
		aD = cy
		aE = cz
		r = gl
		s = gm
		P = bI
		aF = bJ
		t = eA
		ah = bK
		ai = aY
		e = as
		k = at
		g = au
		aG = av
		b = aw
		G = o
		j = ag
		c = q
		F = ax
		aH = ay
		ao = az
		aI = aA
		B = aB
		al = aC
		z = aD
		am = aE
		d = r
		h = s
		l = P
		p = aF
		f = t
		i = ah
		n = ai
		goto a
	}
	if gn&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 16911428
		FK = *(*int32)(unsafe.Add(a, uint32(R)+4))
		as = Q
		at = bG
		au = bH
		av = cr
		aw = R
		o = FK
		ag = b1
		q = ez
		ax = cs
		ay = ct
		az = cu
		aA = cv
		aB = cw
		aC = cx
		aD = cy
		aE = cz
		r = gl
		s = gm
		P = bI
		aF = bJ
		t = eA
		ah = bK
		ai = aY
		e = as
		k = at
		g = au
		aG = av
		b = aw
		G = o
		j = ag
		c = q
		F = ax
		aH = ay
		ao = az
		aI = aA
		B = aB
		al = aC
		z = aD
		am = aE
		d = r
		h = s
		l = P
		p = aF
		f = t
		i = ah
		n = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16201
	xC = gn & 15
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = xC
	lk = Q
	ll = bG
	lm = bH
	xD = cr
	bs = R
	ln = b1
	eB = ez
	xE = cs
	xF = ct
	xG = cu
	xH = cv
	xI = cw
	xJ = cx
	xK = cy
	xL = cz
	dp = gl
	eC = gm
	lo = bI
	lp = bJ
	cH = eA
	lq = bK
	lr = aY
	b7 = xC
	goto aw
cc:
	if uint32(b7) <= uint32(dp) {
		xP = eB
		xQ = dp
		lv = eC
		xR = cH
		goto a8
	}
	if cH == 0 {
		zx = eC
		goto am
	}
	gp = dp
	xM = eC
	gq = eB
	ls = 1 - cH
f7:
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	lt = int32(int64(FM<<(uint(gp)%32)) + int64(xM))
	xN = gp + 8
	if uint32(b7) <= uint32(xN) {
		goto f8
	}
	lu = 1
	xO = ls + lu
	if xO == lu {
		zx = lt
		goto am
	}
	gp = xN
	xM = lt
	gq = gq + lu
	ls = xO
	goto f7
a8:
	FN = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62]))) = FN + b7
	FO = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	xS = -1
	xT = FO + lv&int32(int64(xS<<(uint(b7)%32))^int64(xS))
	*(*int32)(unsafe.Add(a, uint32(bs)+68)) = xT
	xU = xT
	xV = xP
	xW = xQ - b7
	xX = int32(uint32(lv) >> (uint(b7) % 32))
	xY = xR
	goto cd
f8:
	xP = gq + 1
	xQ = gp + 8
	lv = lt
	xR = 0 - ls
	goto a8
b7:
	if dr == 0 {
		zw = eH
		goto an
	}
	gs = eG
	x3 = eH
	gt = gr
	lG = 1 - dr
f9:
	x4 = gs + 8
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	gu = int32(int64(FQ<<(uint(gs)%32)) + int64(x3))
	x5 = lF + gu&x0<<2
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(x5)+1)))
	if uint32(x6) <= uint32(x4) {
		goto ga
	}
	lH = 1
	x7 = lG + lH
	if x7 == lH {
		zw = gu
		goto an
	}
	gs = gs + 8
	x3 = gu
	gt = gt + lH
	lG = x7
	goto f9
ga:
	eM = gt + 1
	ds = gu
	cI = 0 - lG
	lI = x5
	bt = x6
	dt = x4
	goto b8
b9:
	x9 = 2
	ya = lF + x8<<(uint(x9)%32)
	yb = -1
	yc = int32(int64(yb<<(uint(bt+lJ)%32)) ^ int64(yb))
	yd = ya + int32(uint32(ds&yc)>>(uint(bt)%32))<<(uint(x9)%32)
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(yd)+1)))
	if uint32(dt) < uint32(bt+ye) {
		goto gb
	}
	yk = eM
	yl = ds
	ym = cI
	lM = yd
	yn = ye
	yo = dt
gc:
	FT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[62])))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	FV = int32(*(*uint16)(unsafe.Add(a, uint32(lM)+2)))
	lN = FU
	lO = yk
	yp = FT + bt
	yq = int32(uint32(yl) >> (uint(bt) % 32))
	lP = ym
	yr = FV
	gy = yn
	ys = yo - bt
	goto ca
gb:
	if cI == 0 {
		zv = ds
		goto ao
	}
	gv = dt
	lK = 1 - cI
	yf = ds
	gw = eM
gd:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	gx = int32(int64(FS<<(uint(gv)%32)) + int64(yf))
	yg = ya + int32(uint32(gx&yc)>>(uint(bt)%32))<<2
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(yg)+1)))
	yi = gv + 8
	if uint32(bt+yh) <= uint32(yi) {
		goto ge
	}
	lL = 1
	yj = lK + lL
	if yj == lL {
		zv = gx
		goto ao
	}
	gv = gv + 8
	lK = yj
	yf = gx
	gw = gw + lL
	goto gd
ge:
	yk = gw + 1
	yl = gx
	ym = 0 - lK
	lM = yg
	yn = yh
	yo = yi
	goto gc
cb:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16203
	yv = lN & 255 & 15
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = yv
	*(*int32)(unsafe.Add(a, uint32(aO)+72)) = yr & 65535
	lQ = dq
	lR = eD
	lS = eE
	yw = lw
	b8 = aO
	lT = eF
	eN = lO
	yx = lx
	yy = ly
	yz = lz
	yA = lA
	yB = lB
	yC = lC
	yD = lD
	yE = lE
	du = yt
	eO = yu
	lU = eI
	lV = eJ
	cJ = lP
	lW = eK
	lX = eL
	b9 = yv
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = 16204
	dv = lQ
	eP = lR
	eQ = lS
	gB = yw
	an = b8
	dw = lT
	eR = yM
	gC = yx
	gD = yy
	gE = yz
	gF = yA
	gG = yB
	gH = yC
	gI = yD
	gJ = yE
	eS = yN
	eT = yO
	eU = lU
	eV = lV
	eW = yP
	cK = lW
	dx = lX
	goto S
av:
	FY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62]))) = FY + b9
	FZ = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	yL = -1
	*(*int32)(unsafe.Add(a, uint32(b8)+72)) = FZ + l3&int32(int64(yL<<(uint(b9)%32))^int64(yL))
	yM = yI
	yN = yJ - b9
	yO = int32(uint32(l3) >> (uint(b9) % 32))
	yP = yK
	goto au
b6:
	yI = gA + 1
	yJ = gz + 8
	l3 = lZ
	yK = 0 - lY
	goto av
a9:
	if uint32(l9) < uint32(cK) {
		goto gf
	}
	cL = cK
gg:
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = y7 - cL
	y8 = cL & 7
	if y8 != 0 {
		goto gh
	}
	ze = l8
	mc = dw
	zf = cL
gi:
	if uint32(cL+-1) < 7 {
		md = mc
		goto gj
	}
	bu = ze
	bv = mc
	zg = zf
gk:
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(F7)
	zh = 1
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zh))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zh))) = uint8(F8)
	zi = 2
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zi))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zi))) = uint8(F9)
	zj = 3
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zj))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zj))) = uint8(Ga)
	zk = 4
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zk))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zk))) = uint8(Gb)
	zl = 5
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zl))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zl))) = uint8(Gc)
	zm = 6
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zm))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zm))) = uint8(Gd)
	zn = 7
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zn))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zn))) = uint8(Ge)
	zo = 8
	zp = bv + zo
	zq = zg + -8
	if zq != 0 {
		bu = bu + zo
		bv = zp
		zg = zq
		goto gk
	}
	md = zp
gj:
	zr = cK - cL
	Gf = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if Gf != 0 {
		me = dv
		mf = eP
		mg = eQ
		mh = gB
		gK = an
		mi = md
		mj = eR
		mk = gC
		ml = gD
		mm = gE
		mn = gF
		mo = gG
		mp = gH
		mq = gI
		mr = gJ
		ms = eS
		mt = eT
		mu = eU
		mv = eV
		mw = eW
		mx = zr
		my = dx
		goto y
	}
	zs = 16200
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = zs
	as = dv
	at = eP
	au = eQ
	av = gB
	aw = an
	o = zs
	ag = md
	q = eR
	ax = gC
	ay = gD
	az = gE
	aA = gF
	aB = gG
	aC = gH
	aD = gI
	aE = gJ
	r = eS
	s = eT
	P = eU
	aF = eV
	t = eW
	ah = zr
	ai = dx
	e = as
	k = at
	g = au
	aG = av
	b = aw
	G = o
	j = ag
	c = q
	F = ax
	aH = ay
	ao = az
	aI = aA
	B = aB
	al = aC
	z = aD
	am = aE
	d = r
	h = s
	l = P
	p = aF
	f = t
	i = ah
	n = ai
	goto a
b4:
	y6 = *(*int32)(unsafe.Add(a, uint32(an)+68))
	l8 = dw - l4
	l9 = y6
	y7 = y6
	goto a9
ar:
	l5 = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if uint32(eX) <= uint32(l5) {
		goto gl
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	F4 = *(*int32)(unsafe.Add(a, uint32(an)+44))
	y3 = eX - l5
	y4 = F3 + (F4 - y3)
	l6 = y3
gm:
	l7 = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if uint32(l6) < uint32(l7) {
		goto gn
	}
	y5 = l7
gp:
	l8 = y4
	l9 = y5
	y7 = l7
	goto a9
gl:
	F5 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	y4 = F5 + (l5 - eX)
	l6 = eX
	goto gm
gn:
	y5 = l6
	goto gp
gf:
	cL = l9
	goto gg
gh:
	ma = l8
	mb = dw
	y9 = y8
gq:
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	*(*uint8)(unsafe.Add(a, uint32(mb))) = uint8(F6)
	za = 1
	zb = mb + za
	zc = ma + za
	zd = y9 + -1
	if zd != 0 {
		ma = zc
		mb = zb
		y9 = zd
		goto gq
	}
	ze = zc
	mc = zb
	zf = cL & -8
	goto gi
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cb = zM
	gQ = mC
	gR = mD
	cM = zN
	goto H
bV:
	ca = gM
	goto bW
bY:
	mF = mE - gO
	goto bZ
bR:
	zP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zP == 0 {
		mM = cb
		mN = cM
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(zP)+28)) = 0
	mM = cb
	mN = cM
	goto af
bU:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cb + cN
	N = gQ
	O = gR
	K = p
	D = cM - cN
	A = i
	C = n
	E = l
	goto b
bN:
	zR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if zR == 0 {
		mS = cc
		mT = cO
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(zR)+36)) = 0
	mS = cc
	mT = cO
	goto ad
bQ:
	x = e
	H = k
	I = g
	y = b
	J = j
	L = cc + cP
	N = gS
	O = gT
	K = p
	D = cO - cP
	A = i
	C = n
	E = l
	goto b
Z:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mX == 0 {
		goto gr
	}
	z0 = 1
	*(*int32)(unsafe.Add(a, uint32(mX)+48)) = z0
	*(*int32)(unsafe.Add(a, uint32(mX)+44)) = int32(uint32(zS)>>9) & z0
gr:
	mY = 0
	z1 = Fn8702(m, mY, mY, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z1
	z2 = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z2
	o = z2
	q = zW
	r = zX
	s = zY
	t = zZ
	G = o
	c = q
	d = r
	h = s
	f = t
	goto a
bM:
	if dA == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = cd
		Y = bP
		Z = eY
		aa = l
		ab = p
		ac = i
		ad = n
		goto c
	}
	mU = bP + 8
	zT = cd + 1
	zU = dA + -1
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	mV = int32(int64(GA<<(uint(bP)%32)) + int64(eY))
	if !(uint32(bP) <= 7) {
		gU = zT
		mW = mU
		gV = mV
		gW = zU
		goto aa
	}
	if zU == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = zT
		N = mU
		O = mV
		K = p
		D = 0
		A = i
		C = n
		E = l
		goto b
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	gU = cd + 2
	mW = bP | 16
	gV = int32(int64(GB<<(uint(mU)%32)) + int64(mV))
	gW = dA + -2
	goto aa
ab:
	zV = 0
	zW = gU
	zX = zV
	zY = zV
	zZ = gW
	goto Z
bL:
	if bQ == 0 {
		S = e
		T = k
		U = g
		V = b
		W = j
		X = a5
		Y = a2
		Z = dB
		aa = l
		ab = p
		ac = i
		ad = cQ
		goto c
	}
	m0 = a2 + 8
	z3 = a5 + 1
	z4 = bQ + -1
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m1 = int32(int64(GG<<(uint(a2)%32)) + int64(dB))
	if !(uint32(a2) <= 23) {
		eZ = m0
		dC = m1
		dD = z4
		dE = z3
		goto o
	}
	if z4 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z3
		N = m0
		O = m1
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	m2 = a2 + 16
	z5 = a5 + 2
	z6 = bQ + -2
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	m3 = int32(int64(GH<<(uint(m0)%32)) + int64(m1))
	if !(uint32(a2) <= 15) {
		eZ = m2
		dC = m3
		dD = z6
		dE = z5
		goto o
	}
	if z6 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z5
		N = m2
		O = m3
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	m4 = a2 + 24
	z7 = a5 + 3
	z8 = bQ + -3
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	m5 = int32(int64(GI<<(uint(m2)%32)) + int64(m3))
	if !(uint32(a2) <= 7) {
		eZ = m4
		dC = m5
		dD = z8
		dE = z7
		goto o
	}
	if z8 == 0 {
		x = e
		H = k
		I = g
		y = b
		J = j
		L = z7
		N = m4
		O = m5
		K = p
		D = 0
		A = i
		C = cQ
		E = l
		goto b
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+3)))
	eZ = a2 | 32
	dC = int32(int64(GJ<<(uint(m4)%32)) + int64(m5))
	dD = bQ + -4
	dE = a5 + 4
	goto o
Y:
	goto bK
br:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16210
	Aq = I
	goto U
bs:
	GX = Fn8699(m, Ah, Ag, e1)
	a = m.M
	na = GX
	goto bt
bu:
	Ai = 64
	goto bv
bw:
	Aj = 128
	goto bx
by:
	Al = Ak
	goto bz
bA:
	Am = Ak
	goto bB
bC:
	nc = E
	goto bD
bE:
	An = nc
	goto bF
bG:
	Ao = An
	goto bH
bI:
	Ap = nc
	goto bJ
}
