//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p21"
	"unsafe"
)

func Fn284(m *base.Module, l0 int32) int32 {
	a := m.M
	var cn, e, aq, ar, n, D, as, at, co, au, av, aw, ax, cp, cq, ay int32
	var cr, az, aA, cs, ct, cu, aB, cv, cw, aC, o, cx, aD, cy, cz, aE int32
	var R, aF, cA, cB, aG, cC, E, cD, cE, cF, S, cG, aH, cH, aI, p int32
	var aJ, aK, q, F, aL, aM, cI, aN, aO, aP, aQ, cJ, cK, cL, aR, c int32
	var cM, b, r, T, aS, f, U, V, s, d, aT, t, G, aU, aV, cN int32
	var aW, aX, aY, aZ, cO, cP, cQ, a0, cR, u, H, a1, a2, cS, a3, a4 int32
	var a5, a6, cT, cU, W, cV, cW, cX, cY, a7, cZ, a8, c0, a9, c1, c2 int32
	var c3, X, c4, ba, c5, bb, bc, bd, be, c6, c7, c8, bf, bg, bh, c9 int32
	var bi, I, bj, da, bk, db, dc, dd, Y, de, bl, df, bm, bn, dg, bo int32
	var bp, dh, di, dj, bq, dk, br, bs, Z, dl, dm, J, bt, dn, do, dp int32
	var dq, bu, dr, ds, dt, aa, du, bv, dv, bw, ab, bx, ac, dw, ad, by int32
	var ae, bz, bA, v, bB, dx, dy, dz, K, dA, bC, dB, bD, dC, bE, dD int32
	var af, dE, dF, bF, bG, dG, dH, bH, bI, dI, bJ, dJ, dK, dL, ag, dM int32
	var bK, dN, bL, g, w, dO, bM, j, bN, dP, dQ, bO, bP, dR, dS, dT int32
	var dU, dV, dW, x, y, dX, dY, bQ, dZ, bR, d0, bS, d1, d2, d3, d4 int32
	var z, d5, d6, ah, d7, ai, k, d8, h, bT, i, bU, L, N, d9, O int32
	var ea, eb, ec, ed, bV, ee, ef, bW, eg, aj, bX, P, bY, bZ, eh, ei int32
	var b0, b1, ej, b2, ek, el, em, ak, en, b3, eo, b4, A, b5, b6, ep int32
	var eq, b7, er, es, et, eu, al, ev, B, ew, ex, ey, ez, C, eA, b8 int32
	var eB, b9, eC, ca, eD, cb, eE, am, an, cc, cd, ao, ce, cf, eF, eG int32
	var eH, cg, eI, ch, ap, eJ, l, ci, eK, cj, eL, ck, eM, cl, eN, eO int32
	var cm, eP, eQ, Q int32
	_, _, _, _ = d6, d7, d8, eH
	cn = m.G0
	e = cn - 16
	m.G0 = e
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		goto J
	}
	ay = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + -1
	Q = 0
e:
	m.G0 = e + 16
	return Q
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cp, 16891482)
	a = m.M
	goto m
I:
	D = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(n+788)))
	at = 8192
	if uint32(as+at) < uint32(D) {
		ax = 0
		goto K
	}
	co = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if co != 0 {
		av = 1
		aw = as
		goto L
	}
	Fn4007(m, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n+788)))
	av = base.B2i32(uint32(D) <= uint32(au+at))
	aw = au
L:
	ax = av & base.B2i32(uint32(aw+-16384) <= uint32(D))
K:
	m.G0 = D
	if ax == 0 {
		goto m
	}
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	az = 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if aA != cs {
		aB = aA
		goto M
	}
	ct = Fn64(m, l0)
	a = m.M
	if ct < 0 {
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = cu
M:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+aB<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	if aC == 0 {
		goto n
	}
	o = aC
O:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if cx != 1171 {
		goto P
	}
	aD = 8
	cy = *(*int32)(unsafe.Add(a, uint32(o+aD)))
	*(*int32)(unsafe.Add(a, uint32(l0+aD))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e+az))) = cz
	R = 1
o:
	if R == 0 {
		goto Q
	}
	aF = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cA + -1
R:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = eQ
	goto e
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cB == 0 {
		goto S
	}
	aG = l0 + 88
	cC = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cC + -1
	Q = 0
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = -1
	goto o
n:
	R = 0
	goto o
P:
	aE = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if aE != 0 {
		o = aE
		goto O
	}
	goto n
S:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != cD {
		S = E
		goto T
	}
	cE = Fn64(m, l0)
	a = m.M
	if cE < 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cF
T:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(cG+S<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cH != 62 {
		aI = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	aI = aH
V:
	p = aI
W:
	if p == 0 {
		goto f
	}
	aJ = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK == 4000 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto X
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, eJ, 16)
	a = m.M
	if l != 0 {
		goto Y
	}
Z:
	cm = l0 + 88
	eP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = eP + -1
	goto R
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ch
	ap = ch
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto W
q:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK != 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = Fn2579(m, 4)
	a = m.M
	if aR == 0 {
		goto r
	}
	c = l0 + 60
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 0 {
		goto h
	}
	b = l0 + 88
	r = l0 + 8
	T = 0
	aS = cL
	f = aR
	U = T
	V = T
	s = 1
	d = T
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 1
	if aT == 4000 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto ab
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cJ, 16891482)
	a = m.M
	goto q
X:
	F = m.G0
	aL = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aM = 8192
	if uint32(aL+aM) < uint32(F) {
		aQ = 0
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if cI != 0 {
		aO = 1
		aP = aL
		goto ad
	}
	Fn4007(m, q)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aO = base.B2i32(uint32(F) <= uint32(aN+aM))
	aP = aN
ad:
	aQ = aO & base.B2i32(uint32(aP+-16384) <= uint32(F))
ac:
	m.G0 = F
	if aQ == 0 {
		goto q
	}
	goto p
h:
	cg = l0 + 88
	eI = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eI + -1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = Fn1228(m, eG)
	a = m.M
	goto h
ae:
	Fn2582(m, f)
	a = m.M
	goto r
t:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP == 0 {
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	z = cQ
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = z + -1
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto ah
	}
	d6 = Fn4493(m)
	a = m.M
	h = 0
i:
	if h == 0 {
		goto u
	}
	if d < 1 {
		goto v
	}
	if uint32(d) < 4 {
		bX = 0
		goto ai
	}
	bT = 0
	i = bT
	bU = bT
aj:
	L = 4
	N = h + L
	d9 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = f + i
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d9+i))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(N)))
	ec = *(*int32)(unsafe.Add(a, uint32(O+L)))
	*(*int32)(unsafe.Add(a, uint32(eb+i+L))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = 8
	ee = *(*int32)(unsafe.Add(a, uint32(O+bV)))
	*(*int32)(unsafe.Add(a, uint32(ed+i+bV))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	bW = 12
	eg = *(*int32)(unsafe.Add(a, uint32(O+bW)))
	*(*int32)(unsafe.Add(a, uint32(ef+i+bW))) = eg
	aj = bU + L
	if d&2147483644 != aj {
		i = i + 16
		bU = aj
		goto aj
	}
	if d&3 == 0 {
		goto v
	}
	bX = aj
ai:
	P = bX << 2
	bY = V & 3
ak:
	bZ = 4
	eh = *(*int32)(unsafe.Add(a, uint32(h+bZ)))
	ei = *(*int32)(unsafe.Add(a, uint32(f+P)))
	*(*int32)(unsafe.Add(a, uint32(eh+P))) = ei
	b0 = bY + -1
	if b0 != 0 {
		P = P + bZ
		bY = b0
		goto ak
	}
v:
	Fn2582(m, f)
	a = m.M
	b1 = l0 + 88
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ej + -1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b2 != ek {
		ak = b2
		goto al
	}
	el = Fn64(m, l0)
	a = m.M
	if el < 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = em
al:
	en = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(en+ak<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eo != 64 {
		b4 = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	b4 = b3
an:
	A = b4
ao:
	if A == 0 {
		goto f
	}
	b5 = 14
	b6 = Fn149(m, l0, p, h, A, 1)
	a = m.M
	if b6 != 0 {
		goto ap
	}
	al = 0
aq:
	ev = m.G0
	B = ev - 16
	m.G0 = B
	if al != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
w:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	if C == 0 {
		goto as
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA == 0 {
		ap = C
		goto g
	}
as:
	b8 = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*int32)(unsafe.Add(a, uint32(eB+88)))
	if b9 == b8 {
		ca = b8
		goto at
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	ca = eC
at:
	if ca != 0 {
		goto au
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = eD
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cO, 16891482)
	a = m.M
	goto t
ab:
	G = m.G0
	aU = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aV = 8192
	if uint32(aU+aV) < uint32(G) {
		aZ = 0
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if cN != 0 {
		aX = 1
		aY = aU
		goto aw
	}
	Fn4007(m, t)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aX = base.B2i32(uint32(G) <= uint32(aW+aV))
	aY = aW
aw:
	aZ = aX & base.B2i32(uint32(aY+-16384) <= uint32(G))
av:
	m.G0 = G
	if aZ == 0 {
		goto t
	}
	goto s
u:
	goto ae
x:
	if d != s {
		ao = f
		ce = s
		goto ax
	}
	cd = Fn2581(m, f, s<<3)
	a = m.M
	if cd == 0 {
		goto u
	}
	ao = cd
	ce = s << 1
ax:
	*(*int32)(unsafe.Add(a, uint32(ao+U))) = cc
	cf = 1
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = eF
	f = ao
	U = U + 4
	V = V + cf
	s = ce
	d = d + cf
	goto aa
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = an + -1
	cc = am
	goto x
af:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 1
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 4000 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto ay
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != cV {
		goto az
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX != 0 {
		goto a
	}
az:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cY+W<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	a8 = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(a7+a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	if a9 != c1 {
		X = a9
		goto aA
	}
	c2 = Fn64(m, l0)
	a = m.M
	if c2 < 0 {
		goto aB
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = c3
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(c4+X<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if c5 != 25 {
		bb = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	bb = ba
aC:
	bc = bb
aD:
	if bc == 0 {
		goto b
	}
	bd = l0 + 88
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + 1
	if be == 4000 {
		goto aE
	}
	c6 = Fn5331(m)
	a = m.M
	c7 = Fn4006(m, c6, 1)
	a = m.M
	if c7 == 0 {
		goto aF
	}
aE:
	Fn95(m, l0)
	a = m.M
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c8 != 0 {
		goto B
	}
	bf = l0 + 8
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn297(m, l0)
	a = m.M
	if bh != 0 {
		I = bh
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c9 != 0 {
		goto B
	}
	bi = Fn192(m, l0)
	a = m.M
	if bi != 0 {
		I = bi
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bg
B:
	I = 0
C:
	bj = l0 + 88
	da = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = da + -1
	if I == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	db = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bk != db {
		Y = bk
		goto aG
	}
	dc = Fn64(m, l0)
	a = m.M
	if dc < 0 {
		goto aH
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = dd
aG:
	de = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(de+Y<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bl)))
	if df != 22 {
		bm = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bm = bl
aI:
	bn = bm
aJ:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg != 0 {
		goto b
	}
	bo = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp + 1
	if bp == 4000 {
		goto aK
	}
	dh = Fn5331(m)
	a = m.M
	di = Fn4006(m, dh, 1)
	a = m.M
	if di == 0 {
		goto aL
	}
aK:
	Fn95(m, l0)
	a = m.M
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dj != 0 {
		J = 0
		goto k
	}
	bq = l0 + 8
	dk = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = Fn70(m, l0, 54)
	a = m.M
	if br == 0 {
		goto D
	}
	bs = Fn74(m, l0)
	a = m.M
	if bs == 0 {
		goto D
	}
	Z = Fn138(m, l0, br, bs)
	a = m.M
	if Z == 0 {
		goto aM
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dl == 0 {
		J = Z
		goto k
	}
aM:
	dm = Fn4469(m)
	a = m.M
	if dm == 0 {
		J = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aN:
	J = 0
k:
	bt = l0 + 88
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dn + -1
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do != 0 {
		goto b
	}
	dp = Fn294(m, l0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bu != dr {
		aa = bu
		goto aO
	}
	ds = Fn64(m, l0)
	a = m.M
	if ds < 0 {
		goto aP
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = dt
aO:
	du = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(du+aa<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dv != 26 {
		bw = 0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bw = bv
aQ:
	ab = bw
aR:
	if ab == 0 {
		goto b
	}
	bx = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac+-1 < bx {
		v = bx
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = ac<<2 + dw + -4
	by = ac
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bz+-4) < 3 {
		goto aT
	}
	if bz != 0 {
		v = ae
		goto E
	}
aT:
	bA = by + -1
	if 0 < bA {
		ad = ad + -4
		by = bA
		goto aS
	}
	v = ae
E:
	if v == 0 {
		goto a
	}
	bB = 20
	dx = *(*int32)(unsafe.Add(a, uint32(v+bB)))
	dy = *(*int32)(unsafe.Add(a, uint32(v+24)))
	dz = *(*int32)(unsafe.Add(a, uint32(l0+bB)))
	K = Fn154(m, l0, I, bn, J, dp, ab, c0, cZ, dx, dy, dz)
	a = m.M
	if K == 0 {
		goto aU
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA == 0 {
		bG = K
		goto F
	}
aU:
	bC = 0
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*int32)(unsafe.Add(a, uint32(dB+88)))
	if bD == bC {
		bE = bC
		goto aV
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = dC
aV:
	if bE != 0 {
		goto A
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	af = dD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if K == 0 {
		bI = af
		goto G
	}
	am = K
	an = af
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cT, 16891482)
	a = m.M
	goto z
ay:
	H = m.G0
	a1 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a2 = 8192
	if uint32(a1+a2) < uint32(H) {
		a6 = 0
		goto aW
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if cS != 0 {
		a4 = 1
		a5 = a1
		goto aX
	}
	Fn4007(m, u)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a4 = base.B2i32(uint32(H) <= uint32(a3+a2))
	a5 = a3
aX:
	a6 = a4 & base.B2i32(uint32(a5+-16384) <= uint32(H))
aW:
	m.G0 = H
	if a6 == 0 {
		goto z
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	z = d4 + -1
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if dI != 0 {
		z = bI
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != dJ {
		ag = bJ
		goto aY
	}
	dK = Fn64(m, l0)
	a = m.M
	if dK < 0 {
		goto aZ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dL
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(dM+ag<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dN != 63 {
		bL = 0
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bL = bK
a0:
	g = bL
a1:
	if g == 0 {
		goto a2
	}
	w = 0
	dO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bM = Fn793(m, dO)
	a = m.M
	if bM == w {
		x = w
		goto c
	}
	j = Fn3310(m, bM)
	a = m.M
	if j == 0 {
		x = w
		goto c
	}
	bN = l0 + 20
	dP = *(*int32)(unsafe.Add(a, uint32(bN)))
	dQ = Fn5198(m, dP, j)
	a = m.M
	if -1 < dQ {
		goto a3
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		x = w
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		x = w
		goto c
	}
	Fn2323(m, j)
	a = m.M
	y = 0
a4:
	if y == 0 {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if dX != 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	am = y
	an = dY
	goto j
a:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = bH
	goto G
F:
	dG = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bG
	an = dG + -1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	dE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dE == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if dF != 0 {
		goto a
	}
	bF = Fn295(m, l0)
	a = m.M
	if bF == 0 {
		goto a
	}
	bG = bF
	goto F
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = 0
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = 0
	goto aJ
D:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dk
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ab = 0
	goto aR
a5:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d3 + -1
	if y == 0 {
		goto ag
	}
	cc = y
	goto x
a2:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	z = d2
	goto d
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto a1
H:
	bQ = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(dZ+88)))
	if bR == bQ {
		bS = bQ
		goto a6
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = d0
a6:
	if bS == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	z = d1
	goto d
c:
	y = x
	goto a4
a3:
	dR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dU = *(*int32)(unsafe.Add(a, uint32(g+24)))
	dV = *(*int32)(unsafe.Add(a, uint32(bN)))
	dW = Fn3791(m, j, 0, dR, dS, dT, dU, dV)
	a = m.M
	x = dW
	goto c
ah:
	if d != 0 {
		goto a7
	}
	ah = 0
a8:
	if !(uint32(ah) < 4294967284) {
		d7 = Fn4493(m)
		a = m.M
		h = 0
		goto i
	}
	ai = ah + 12
	k = Fn5197(m, d5, ai)
	a = m.M
	if k != 0 {
		goto a9
	}
	d8 = Fn4493(m)
	a = m.M
	h = 0
	goto i
a7:
	ah = d<<2 + -4
	goto a8
a9:
	if ai == 0 {
		goto ba
	}
	base.MemoryFill(m, k, int32(0), ai)
ba:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	h = k
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto ao
ap:
	ep = *(*int32)(unsafe.Add(a, uint32(p+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(p+16)))
	b7 = 20
	er = *(*int32)(unsafe.Add(a, uint32(A+b7)))
	es = *(*int32)(unsafe.Add(a, uint32(A+24)))
	et = *(*int32)(unsafe.Add(a, uint32(l0+b7)))
	eu = Fn3790(m, b6, ep, eq, er, es, et)
	a = m.M
	al = eu
	goto aq
ar:
	ew = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if b5 <= ew {
		C = al
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = 16893234
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b5
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[2]))
	ez = Fn88(m, l0, ey, ex, 16842889, B)
	a = m.M
	C = ez
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = l0 + 88
	eE = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = eE + -1
	Q = 0
	goto e
Y:
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(l+ci))) = ap
	eK = *(*int32)(unsafe.Add(a, uint32(l0+ci)))
	cj = eK + E<<2
	eL = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = 28
	eM = *(*int32)(unsafe.Add(a, uint32(eL+ck)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = eM
	*(*int32)(unsafe.Add(a, uint32(l))) = 1171
	cl = 8
	eN = *(*int32)(unsafe.Add(a, uint32(l0+cl)))
	*(*int32)(unsafe.Add(a, uint32(l+cl))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(eO+ck))) = l
	goto Z
}
func Fn324(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, f, p, q, L, r, s, t, u, N, g, O, h, P int32
	var Q, R, S, v, T, w, U, x, V, W, X, i, Y, y, Z, z int32
	var A, aa, ab, B, j, ac, k, C, l, D, E, e, F, ad, ae, af int32
	var b, G, ag, H, ah, I, ai, J, c, K, aj int32
	n = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != P {
		goto d
	}
	Q = Fn64(m, l0)
	a = m.M
	if -1 < Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
a:
	K = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, N, 16891482)
	a = m.M
	goto c
h:
	f = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = 8192
	if uint32(p+q) < uint32(f) {
		u = 0
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if L != 0 {
		s = 1
		t = p
		goto k
	}
	Fn4007(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = base.B2i32(uint32(f) <= uint32(r+q))
	t = r
k:
	u = s & base.B2i32(uint32(t+-16384) <= uint32(f))
j:
	m.G0 = f
	if u == 0 {
		goto c
	}
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(S+h<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = 12
	U = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != V {
		i = x
		goto l
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = X
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z != 522 {
		z = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
n:
	A = z
o:
	if A == 0 {
		goto f
	}
	aa = Fn192(m, l0)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		goto f
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+-1 < B {
		e = B
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = j<<2 + ac + -4
	C = j
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D+-4) < 3 {
		goto q
	}
	if D != 0 {
		e = l
		goto g
	}
q:
	E = C + -1
	if 0 < E {
		k = k + -4
		C = E
		goto p
	}
	e = l
g:
	if e == 0 {
		c = g
		goto a
	}
	F = 20
	ad = *(*int32)(unsafe.Add(a, uint32(e+F)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	b = Fn5197(m, af, 48)
	a = m.M
	if b == 0 {
		goto r
	}
	G = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+36))) = T
	*(*int32)(unsafe.Add(a, uint32(b+32))) = U
	*(*int32)(unsafe.Add(a, uint32(b+G))) = aa
r:
	if b == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		c = b
		goto a
	}
s:
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if I == H {
		J = H
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ai
t:
	if J == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = g
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto o
}
func Fn391(m *base.Module, l0 int32) int32 {
	a := m.M
	var ds, u, an, ao, n, v, ap, aq, dt, ar, as, at, au, du, dv, c int32
	var dw, av, aw, o, w, ax, ay, dx, az, aA, aB, aC, dy, dz, aD, p int32
	var dA, dB, dC, C, dD, aE, dE, aF, j, aG, aH, q, x, aI, aJ, dF int32
	var aK, aL, aM, aN, dG, dH, aO, aP, D, dI, dJ, dK, E, dL, aQ, dM int32
	var aR, aS, aT, dN, dO, aU, aV, dP, dQ, dR, F, dS, aW, dT, aX, G int32
	var aY, aZ, r, y, a0, a1, dU, a2, a3, a4, a5, dV, dW, a6, a7, H int32
	var dX, dY, dZ, I, d0, a8, d1, a9, J, d2, ba, d3, d4, d5, K, d6 int32
	var bb, d7, bc, L, bd, d8, be, d9, bf, z, ea, eb, bg, ec, ed, bh int32
	var bi, ee, bj, ef, N, bk, bl, bm, bn, eg, bo, eh, bp, ei, bq, ej int32
	var br, ek, el, em, O, en, bs, eo, bt, bu, bv, bw, ep, eq, er, P int32
	var es, bx, et, by, bz, bA, eu, ev, ew, Q, ex, bB, ey, bC, bD, s int32
	var bE, bF, ez, A, eA, eB, bG, R, eC, bH, eD, eE, t, bI, S, T int32
	var bJ, eF, B, eG, eH, eI, bK, bL, eJ, eK, bM, eL, eM, eN, U, eO int32
	var bN, eP, bO, bP, eQ, bQ, eR, eS, eT, V, eU, bR, eV, bS, k, bT int32
	var eW, eX, bU, bV, eY, bW, eZ, W, bX, bY, bZ, b0, e0, b1, e1, b2 int32
	var e2, b3, e3, b4, e4, e5, e6, X, e7, b5, e8, b6, b7, b8, b9, e9 int32
	var fa, fb, ca, cb, cc, fc, cd, Y, ce, fd, fe, cf, ff, fg, fh, Z int32
	var fi, cg, fj, ch, l, ci, cj, fk, fl, fm, ck, cl, cm, fn, cn, aa int32
	var co, fo, cp, fp, fq, cq, cr, fr, cs, fs, ab, ct, cu, cv, cw, ft int32
	var cx, fu, cy, fv, cz, cA, fw, cB, fx, cC, cD, fy, cE, fz, fA, cF int32
	var fB, fC, fD, ac, fE, cG, fF, cH, cI, cJ, cK, fG, fH, cL, fI, cM int32
	var ad, cN, fJ, fK, fL, ae, fM, fN, fO, cO, fP, fQ, fR, af, fS, fT int32
	var d, cP, fU, cQ, fV, fW, fX, f, fY, cR, fZ, cS, f0, cT, f1, cU int32
	var f2, f3, f4, ag, f5, cV, f6, cW, cX, cY, cZ, f7, f8, c0, f9, c1 int32
	var ah, c2, ga, gb, gc, ai, gd, ge, gf, c3, gg, gh, gi, aj, gj, gk int32
	var e, c4, gl, c5, gm, gn, gp, g, gq, c6, gr, c7, gs, c8, gt, c9 int32
	var gu, gv, gw, ak, gx, da, gy, db, dc, dd, de, gz, gA, gB, al, gC int32
	var df, gD, dg, dh, di, gE, gF, dj, gG, h, gH, dk, gI, dl, gJ, dm int32
	var gK, dn, am, gL, i, gM, do, gN, dp, gO, dq, b, dr, gP int32
	_, _, _, _, _ = eg, eC, eJ, e0, ft
	ds = m.G0
	u = ds - 16
	m.G0 = u
	an = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	if ao == 4000 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto L
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dv != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dw == 0 {
		goto t
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto M
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, du, 16891482)
	a = m.M
	goto s
L:
	v = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aq = 8192
	if uint32(ap+aq) < uint32(v) {
		au = 0
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if dt != 0 {
		as = 1
		at = ap
		goto O
	}
	Fn4007(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n+788)))
	as = base.B2i32(uint32(v) <= uint32(ar+aq))
	at = ar
O:
	au = as & base.B2i32(uint32(at+-16384) <= uint32(v))
N:
	m.G0 = v
	if au == 0 {
		goto s
	}
	goto r
c:
	dr = l0 + 88
	gP = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gP + -1
	m.G0 = u + 16
	return b
a:
	b = 0
	goto c
t:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cF != fB {
		ac = cF
		goto P
	}
	fC = Fn64(m, l0)
	a = m.M
	if fC < 0 {
		goto Q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = fD
P:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(fE+ac<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if fF != 16 {
		cH = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	cH = cG
R:
	cI = cH
S:
	if cI == 0 {
		goto h
	}
	cJ = l0 + 88
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK + 1
	if cK == 4000 {
		goto T
	}
	fG = Fn5331(m)
	a = m.M
	fH = Fn4006(m, fG, 1)
	a = m.M
	if fH == 0 {
		goto U
	}
T:
	Fn95(m, l0)
	a = m.M
U:
	cL = 0
	fI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fI != 0 {
		d = cL
		goto d
	}
	cM = l0 + 8
	ad = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = Fn395(m, l0)
	a = m.M
	if cN == 0 {
		goto v
	}
	fJ = Fn70(m, l0, 12)
	a = m.M
	if fJ == 0 {
		goto v
	}
	fK = Fn70(m, l0, 57)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fL == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
i:
	d = 0
d:
	cP = l0 + 88
	fU = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fU + -1
	if d == 0 {
		goto h
	}
	cQ = Fn380(m, l0)
	a = m.M
	if cQ == 0 {
		goto h
	}
	fV = Fn398(m, l0)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fW == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
w:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dz != 0 {
		goto b
	}
	aD = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != dA {
		C = p
		goto X
	}
	dB = Fn64(m, l0)
	a = m.M
	if dB < 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = dC
X:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(dD+C<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dE != 16 {
		aF = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	aF = aE
Z:
	j = aF
aa:
	if j == 0 {
		goto x
	}
	aG = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH + 1
	if aH == 4000 {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto ab
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dy, 16891482)
	a = m.M
	goto w
M:
	w = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(w) {
		aC = 0
		goto ac
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if dx != 0 {
		aA = 1
		aB = ax
		goto ad
	}
	Fn4007(m, o)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aA = base.B2i32(uint32(w) <= uint32(az+ay))
	aB = az
ad:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(w))
ac:
	m.G0 = w
	if aC == 0 {
		goto w
	}
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	fA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fA != 0 {
		goto a
	}
	goto t
b:
	cE = l0 + 88
	fz = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fz + -1
	goto z
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(aD))) = p
	ej = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ej != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if br != ek {
		O = br
		goto ae
	}
	el = Fn64(m, l0)
	a = m.M
	if el < 0 {
		goto af
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = em
ae:
	en = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(en+O<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if eo != 16 {
		bt = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	bt = bs
ag:
	bu = bt
ah:
	if bu == 0 {
		goto j
	}
	bv = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	if bw != ep {
		P = bw
		goto ai
	}
	eq = Fn64(m, l0)
	a = m.M
	if eq < 0 {
		goto aj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = er
ai:
	es = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(es+P<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(bx)))
	if et != bv {
		by = 0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	by = bx
ak:
	bz = by
al:
	if bz == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bA != eu {
		Q = bA
		goto am
	}
	ev = Fn64(m, l0)
	a = m.M
	if ev < 0 {
		goto an
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = ew
am:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(ex+Q<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(bB)))
	if ey != 57 {
		bC = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	bC = bB
ao:
	bD = bC
ap:
	if bD == 0 {
		goto j
	}
	s = 0
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = 16790188
	ez = m.G0
	A = ez - 16
	m.G0 = A
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA == s {
		goto aq
	}
	eB = Fn4469(m)
	a = m.M
	if eB != 0 {
		goto A
	}
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bG != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	R = 0
	eC = Fn89(m, l0, bE, R, R, R, -1, bF, s)
	a = m.M
A:
	m.G0 = A + 16
	cA = 0
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*int32)(unsafe.Add(a, uint32(fw+88)))
	if cB == cA {
		cC = cA
		goto as
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	cC = fx
as:
	if cC != 0 {
		goto f
	}
	cD = l0 + 88
	fy = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = fy + -1
	goto z
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto aa
B:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dH != 0 {
		goto g
	}
	aO = 8
	aP = l0 + aO
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != dI {
		E = D
		goto at
	}
	dJ = Fn64(m, l0)
	a = m.M
	if dJ < 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dK
at:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dL+E<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dM != aO {
		aR = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aR = aQ
av:
	aS = aR
aw:
	if aS == 0 {
		goto ax
	}
	aT = l0 + 88
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dN + -1
ay:
	bg = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	ed = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bh = 16
	bi = *(*int32)(unsafe.Add(a, uint32(j+bh)))
	ee = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ef = m.G0
	N = ef - bh
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bg
	bk = -5
	if bi == bk {
		goto az
	}
	bl = bi + 1
aA:
	bm = -5
	if bj == bm {
		goto aB
	}
	bn = bj + 1
aC:
	eg = Fn89(m, l0, ec, ed, bl, ee, bn, 17003150, bg)
	a = m.M
	m.G0 = N + 16
	bo = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(eh+88)))
	if bp == bo {
		bq = bo
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = ei
aD:
	if bq != 0 {
		goto f
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dG, 16891482)
	a = m.M
	goto B
ab:
	x = m.G0
	aI = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aJ = 8192
	if uint32(aI+aJ) < uint32(x) {
		aN = 0
		goto aE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if dF != 0 {
		aL = 1
		aM = aI
		goto aF
	}
	Fn4007(m, q)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aL = base.B2i32(uint32(x) <= uint32(aK+aJ))
	aM = aK
aF:
	aN = aL & base.B2i32(uint32(aM+-16384) <= uint32(x))
aE:
	m.G0 = x
	if aN == 0 {
		goto B
	}
	goto y
C:
	z = l0 + 88
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = eb + -1
	goto ay
g:
	be = l0 + 88
	d9 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = d9 + -1
	goto x
ax:
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	dO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dO != 0 {
		goto g
	}
	aU = 12
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	if aV != dP {
		F = aV
		goto aG
	}
	dQ = Fn64(m, l0)
	a = m.M
	if dQ < 0 {
		goto aH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = dR
aG:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(dS+F<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dT != aU {
		aX = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	aX = aW
aI:
	G = aX
aJ:
	if G == 0 {
		goto g
	}
	aY = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	if aZ == 4000 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto aK
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto aw
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
	goto aJ
E:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		goto F
	}
	a6 = 8
	a7 = l0 + a6
	H = *(*int32)(unsafe.Add(a, uint32(a7)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != dX {
		I = H
		goto aL
	}
	dY = Fn64(m, l0)
	a = m.M
	if dY < 0 {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dZ
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d0+I<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if d1 != a6 {
		a9 = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	a9 = a8
aN:
	J = a9
aO:
	if J != 0 {
		bf = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = H
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d2 != 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != d3 {
		K = ba
		goto aP
	}
	d4 = Fn64(m, l0)
	a = m.M
	if d4 < 0 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = d5
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(d6+K<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if d7 != 35 {
		bc = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	bc = bb
aR:
	L = bc
aS:
	if L != 0 {
		bf = L
		goto C
	}
F:
	bd = l0 + 88
	d8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = d8 + -1
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dV, 16891482)
	a = m.M
	goto E
aK:
	y = m.G0
	a0 = *(*int32)(unsafe.Add(a, uint32(r+788)))
	a1 = 8192
	if uint32(a0+a1) < uint32(y) {
		a5 = 0
		goto aT
	}
	dU = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if dU != 0 {
		a3 = 1
		a4 = a0
		goto aU
	}
	Fn4007(m, r)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r+788)))
	a3 = base.B2i32(uint32(y) <= uint32(a2+a1))
	a4 = a2
aU:
	a5 = a3 & base.B2i32(uint32(a4+-16384) <= uint32(y))
aT:
	m.G0 = y
	if a5 == 0 {
		goto E
	}
	goto D
aM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto aS
az:
	bl = bk
	goto aA
aB:
	bn = bm
	goto aC
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	eK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eK != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bM != eL {
		U = bM
		goto aV
	}
	eM = Fn64(m, l0)
	a = m.M
	if eM < 0 {
		goto aW
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = eN
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(eO+U<<2)))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)))
	if eP != 16 {
		bO = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bO = bN
aX:
	bP = bO
aY:
	if bP == 0 {
		goto k
	}
	eQ = Fn395(m, l0)
	a = m.M
	if eQ == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bQ != eR {
		V = bQ
		goto aZ
	}
	eS = Fn64(m, l0)
	a = m.M
	if eS < 0 {
		goto a0
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = eT
aZ:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(eU+V<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eV != 22 {
		bS = 0
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	bS = bR
a1:
	k = bS
a2:
	if k == 0 {
		goto k
	}
	bT = 0
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	eX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bU = 16
	bV = *(*int32)(unsafe.Add(a, uint32(k+bU)))
	eY = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bW = *(*int32)(unsafe.Add(a, uint32(k+24)))
	eZ = m.G0
	W = eZ - bU
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bT
	bX = -5
	if bV == bX {
		goto a3
	}
	bY = bV + 1
a4:
	bZ = -5
	if bW == bZ {
		goto a5
	}
	b0 = bW + 1
a6:
	e0 = Fn89(m, l0, eW, eX, bY, eY, b0, 16887664, bT)
	a = m.M
	m.G0 = W + 16
	b1 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(e1+88)))
	if b2 == b1 {
		b3 = b1
		goto a7
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	b3 = e2
a7:
	if b3 != 0 {
		goto f
	}
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = 0
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto ap
ar:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bH != 0 {
		t = bH
		goto a8
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+(bG+-1)<<2)))
	t = eE
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bI != -1 {
		goto a9
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != bJ {
		goto ba
	}
	B = 0
l:
	eG = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	eH = *(*int32)(unsafe.Add(a, uint32(t+12)))
	eI = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bK = eG + 1
	if bK != 0 {
		goto bb
	}
	bL = -1
bc:
	eJ = Fn89(m, l0, bE, eH, B, eI, bL, bF, s)
	a = m.M
	goto A
a9:
	B = bI + 1
	goto l
ba:
	if bJ == 0 {
		B = T - 0
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S+2708)))
	B = T - eF
	goto l
bb:
	bL = bK
	goto bc
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e3 != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b4 != e4 {
		X = b4
		goto bd
	}
	e5 = Fn64(m, l0)
	a = m.M
	if e5 < 0 {
		goto be
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = e6
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e7+X<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if e8 != 16 {
		b6 = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	b6 = b5
bf:
	b7 = b6
bg:
	if b7 == 0 {
		goto b
	}
	b8 = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
	if b9 == 4000 {
		goto bh
	}
	e9 = Fn5331(m)
	a = m.M
	fa = Fn4006(m, e9, 1)
	a = m.M
	if fa == 0 {
		goto bi
	}
bh:
	Fn95(m, l0)
	a = m.M
bi:
	fb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fb != 0 {
		goto G
	}
	ca = l0 + 8
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = Fn384(m, l0)
	a = m.M
	if cc != 0 {
		Y = cc
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	fc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fc != 0 {
		goto G
	}
	cd = Fn70(m, l0, 12)
	a = m.M
	if cd != 0 {
		Y = cd
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cb
G:
	Y = 0
H:
	ce = l0 + 88
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd + -1
	if Y == 0 {
		goto b
	}
	fe = Fn380(m, l0)
	a = m.M
	if fe == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cf != ff {
		Z = cf
		goto bj
	}
	fg = Fn64(m, l0)
	a = m.M
	if fg < 0 {
		goto bk
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = fh
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(fi+Z<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fj != 16 {
		ch = 0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	ch = cg
bl:
	l = ch
bm:
	if l == 0 {
		goto b
	}
	ci = l0 + 88
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj + 1
	if cj == 4000 {
		goto bn
	}
	fk = Fn5331(m)
	a = m.M
	fl = Fn4006(m, fk, 1)
	a = m.M
	if fl == 0 {
		goto bo
	}
bn:
	Fn95(m, l0)
	a = m.M
bo:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fm != 0 {
		goto I
	}
	ck = l0 + 8
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn384(m, l0)
	a = m.M
	if cm != 0 {
		aa = cm
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	fn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fn != 0 {
		goto I
	}
	cn = Fn70(m, l0, 12)
	a = m.M
	if cn != 0 {
		aa = cn
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cl
I:
	aa = 0
J:
	co = l0 + 88
	fo = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fo + -1
	if aa == 0 {
		goto b
	}
	cp = 0
	fp = *(*int32)(unsafe.Add(a, _consts[2]))
	fq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cq = 16
	cr = *(*int32)(unsafe.Add(a, uint32(l+cq)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+20)))
	cs = *(*int32)(unsafe.Add(a, uint32(l+24)))
	fs = m.G0
	ab = fs - cq
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cp
	ct = -5
	if cr == ct {
		goto bp
	}
	cu = cr + 1
bq:
	cv = -5
	if cs == cv {
		goto br
	}
	cw = cs + 1
bs:
	ft = Fn89(m, l0, fp, fq, cu, fr, cw, 16911804, cp)
	a = m.M
	m.G0 = ab + 16
	cx = 0
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*int32)(unsafe.Add(a, uint32(fu+88)))
	if cy == cx {
		cz = cx
		goto bt
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	cz = fv
bt:
	if cz == 0 {
		goto b
	}
	goto f
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = 0
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto a2
a3:
	bY = bX
	goto a4
a5:
	b0 = bZ
	goto a6
be:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b7 = 0
	goto bg
bk:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto bm
bp:
	cu = ct
	goto bq
br:
	cw = cv
	goto bs
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f1 != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cU != f2 {
		ag = cU
		goto bu
	}
	f3 = Fn64(m, l0)
	a = m.M
	if f3 < 0 {
		goto bv
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = f4
bu:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(f5+ag<<2)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if f6 != 16 {
		cW = 0
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	cW = cV
bw:
	cX = cW
bx:
	if cX == 0 {
		goto m
	}
	cY = l0 + 88
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ + 1
	if cZ == 4000 {
		goto by
	}
	f7 = Fn5331(m)
	a = m.M
	f8 = Fn4006(m, f7, 1)
	a = m.M
	if f8 == 0 {
		goto bz
	}
by:
	Fn95(m, l0)
	a = m.M
bz:
	c0 = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f9 != 0 {
		e = c0
		goto e
	}
	c1 = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = Fn400(m, l0)
	a = m.M
	if c2 == 0 {
		goto K
	}
	ga = Fn70(m, l0, 12)
	a = m.M
	if ga == 0 {
		goto K
	}
	gb = Fn70(m, l0, 57)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
n:
	e = 0
e:
	c4 = l0 + 88
	gl = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = gl + -1
	if e == 0 {
		goto m
	}
	c5 = Fn380(m, l0)
	a = m.M
	if c5 == 0 {
		goto m
	}
	gm = Fn398(m, l0)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gn == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cI = 0
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(cM))) = ad
	fO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fO != 0 {
		d = cL
		goto d
	}
	cO = Fn395(m, l0)
	a = m.M
	if cO == 0 {
		goto o
	}
	fP = Fn70(m, l0, 57)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fQ != 0 {
		goto o
	}
	fR = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if fR == 0 {
		goto o
	}
	af = Fn118(m, l0, cO, fP)
	a = m.M
	if af == 0 {
		goto bC
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS == 0 {
		d = af
		goto d
	}
bC:
	fT = Fn4469(m)
	a = m.M
	if fT == 0 {
		d = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
V:
	ae = Fn118(m, l0, cN, fK)
	a = m.M
	if ae == 0 {
		goto bD
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fM == 0 {
		d = ae
		goto d
	}
bD:
	fN = Fn4469(m)
	a = m.M
	if fN == 0 {
		d = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	goto i
W:
	fX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, fX, 12)
	a = m.M
	if f == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+8))) = fV
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cQ
bE:
	if f == 0 {
		goto bF
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fY == 0 {
		b = f
		goto c
	}
bF:
	cR = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*int32)(unsafe.Add(a, uint32(fZ+88)))
	if cS == cR {
		cT = cR
		goto bG
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cT = f0
bG:
	if cT == 0 {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gt != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c9 != gu {
		ak = c9
		goto bH
	}
	gv = Fn64(m, l0)
	a = m.M
	if gv < 0 {
		goto bI
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = gw
bH:
	gx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	da = *(*int32)(unsafe.Add(a, uint32(gx+ak<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(da)))
	if gy != 16 {
		db = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	db = da
bJ:
	dc = db
bK:
	if dc == 0 {
		goto p
	}
	dd = 12
	de = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0+dd)))
	if de != gz {
		al = de
		goto bL
	}
	gA = Fn64(m, l0)
	a = m.M
	if gA < 0 {
		goto bM
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = gB
bL:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	df = *(*int32)(unsafe.Add(a, uint32(gC+al<<2)))
	gD = *(*int32)(unsafe.Add(a, uint32(df)))
	if gD != dd {
		dg = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	dg = df
bN:
	dh = dg
bO:
	if dh == 0 {
		goto p
	}
	di = Fn387(m, l0)
	a = m.M
	if di == 0 {
		goto p
	}
	gE = Fn398(m, l0)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gF == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cX = 0
	goto bx
K:
	*(*int32)(unsafe.Add(a, uint32(c1))) = ah
	gf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gf != 0 {
		e = c0
		goto e
	}
	c3 = Fn400(m, l0)
	a = m.M
	if c3 == 0 {
		goto q
	}
	gg = Fn70(m, l0, 57)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gh != 0 {
		goto q
	}
	gi = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if gi == 0 {
		goto q
	}
	aj = Fn118(m, l0, c3, gg)
	a = m.M
	if aj == 0 {
		goto bQ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gj == 0 {
		e = aj
		goto e
	}
bQ:
	gk = Fn4469(m)
	a = m.M
	if gk == 0 {
		e = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
bA:
	ai = Fn118(m, l0, c2, gb)
	a = m.M
	if ai == 0 {
		goto bR
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gd == 0 {
		e = ai
		goto e
	}
bR:
	ge = Fn4469(m)
	a = m.M
	if ge == 0 {
		e = ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
	goto n
bB:
	gp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, gp, 12)
	a = m.M
	if g == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g+8))) = gm
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c5
bS:
	if g == 0 {
		goto bT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gq == 0 {
		b = g
		goto c
	}
bT:
	c6 = 0
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*int32)(unsafe.Add(a, uint32(gr+88)))
	if c7 == c6 {
		c8 = c6
		goto bU
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	c8 = gs
bU:
	if c8 == 0 {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gK != 0 {
		goto a
	}
	dn = Fn398(m, l0)
	a = m.M
	if dn == 0 {
		goto bV
	}
	am = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, gL, 12)
	a = m.M
	if i == am {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	*(*int32)(unsafe.Add(a, uint32(i+8))) = dn
	*(*int32)(unsafe.Add(a, uint32(i+4))) = am
bW:
	if i == 0 {
		goto bX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gM == 0 {
		b = i
		goto c
	}
bX:
	do = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, uint32(gN+88)))
	if dp == do {
		dq = do
		goto bY
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	dq = gO
bY:
	if dq == 0 {
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dc = 0
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dh = 0
	goto bO
bP:
	dj = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, gG, 12)
	a = m.M
	if h == dj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	*(*int32)(unsafe.Add(a, uint32(h+8))) = gE
	*(*int32)(unsafe.Add(a, uint32(h+4))) = di
bZ:
	if h == 0 {
		goto b0
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gH == 0 {
		b = h
		goto c
	}
b0:
	dk = 0
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*int32)(unsafe.Add(a, uint32(gI+88)))
	if dl == dk {
		dm = dk
		goto b1
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	dm = gJ
b1:
	if dm == 0 {
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
}
func Fn802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, j, ak, al, am, bz, bA, bB, an, ao, v, ap, aq, bC, bD, bE int32
	var bF, D, k, E, ar, as, K, at, au, av, aw, l, ax, ay, s, b int32
	var az, c, h, bG, bH, bI, aA, w, bJ, aB, aC, bK, bL, aD, L, g int32
	var aE, bM, bN, bO, aF, d, F, bP, aG, bQ, N, aH, aI, aJ, bR, x int32
	var bS, aK, p, O, aL, P, G, bT, bU, bV, aM, e, H, bW, bX, aN int32
	var bY, Q, aO, aP, y, aQ, aR, aS, aT, bZ, R, S, aU, aV, aW, aX int32
	var aY, f, i, n, b0, b1, b2, b3, q, aZ, b4, a0, a1, a2, r, a3 int32
	var a4, T, I, U, b5, a5, V, a6, a7, W, t, X, b6, a8, Y, b7 int32
	var a9, ba, Z, b8, bb, bc, aa, bd, be, bf, b9, u, ab, bg, ac, ca int32
	var bh, ad, cb, bi, ae, bj, bk, bl, bm, cc, bn, bo, bp, cd, z, af int32
	var bq, br, ce, cf, cg, ch, ci, A, B, C, bs, bt, ag, ah, bu, bv int32
	var ai, aj, o, bw, bx, J int32
	_, _, _ = bL, b6, ci
	by = m.G0
	j = by - 464
	m.G0 = j
	if l1 != 0 {
		goto u
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if am == ak {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bz != 0 {
		s = ak
		goto b
	}
v:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, al, bB, 16896653)
	a = m.M
	b = bA
g:
	if b != 0 {
		goto w
	}
	J = 0
h:
	m.G0 = j + 464
	return J
w:
	az = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	h = *(*int32)(unsafe.Add(a, uint32(b+az)))
	switch h {
	case 0:
		o = 19690960
		goto c
	case 1:
		goto x
	default:
	}
	if h < 11 {
		goto y
	}
	if 48806446 < uint32(h) {
		goto z
	}
	aC = Fn2579(m, h*44)
	a = m.M
	if aC != 0 {
		g = aC
		goto i
	}
z:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1228(m, bK)
	a = m.M
	o = 0
c:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		J = o
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		J = o
		goto h
	}
	Fn2323(m, b)
	a = m.M
	J = o
	goto h
b:
	b = s
	goto g
u:
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if an == 19608672 {
		goto A
	}
	if an != 19637168 {
		goto B
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ao {
		s = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	b = l1
	goto g
B:
	v = Fn591(m, l1)
	a = m.M
	if v != 0 {
		goto C
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	bD = Fn4473(m, aq, bC)
	a = m.M
	if bD == ap {
		s = ap
		goto b
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, aq, bF, 16903895)
	a = m.M
	b = bE
	goto g
C:
	D = 0
	k = Fn1692(m, D)
	a = m.M
	if k == D {
		l = D
		goto d
	}
	E = Fn1709(m, k, v)
	a = m.M
	if E != 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		l = D
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	K = 0
	if as == K {
		av = K
		aw = k
		goto l
	}
	l = K
d:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		s = l
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		s = l
		goto b
	}
	Fn2323(m, v)
	a = m.M
	s = l
	goto b
l:
	Fn2323(m, aw)
	a = m.M
	l = av
	goto d
D:
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(at <= 1073741823) {
		l = k
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		l = k
		goto d
	}
	av = k
	aw = E
	goto l
m:
	if aj == j+16 {
		o = ai
		goto c
	}
	Fn2582(m, aj)
	a = m.M
	o = ai
	goto c
n:
	ah = ag
	bu = bt
E:
	Fn519(m, ah)
	a = m.M
	bv = bu + -1
	if bv != 0 {
		ah = ah + 44
		bu = bv
		goto E
	}
	ai = bs
	aj = ag
	goto m
e:
	if B <= 0 {
		ai = A
		aj = C
		goto m
	}
	bs = A
	bt = B
	ag = C
	goto n
o:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto p
	}
	Fn2323(m, z)
	a = m.M
p:
	ce = *(*int32)(unsafe.Add(a, uint32(z+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cf
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	ci = Fn4454(m, ch, 16920725, j)
	a = m.M
	A = cg
	B = af
	C = g
	goto e
q:
	cd = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn4467(m, cd, bo)
	a = m.M
	bs = 0
	bt = bn
	ag = g
	goto n
r:
	if -1 < n {
		goto F
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b1, 16883995)
	a = m.M
	r = b0
j:
	if r != 0 {
		goto G
	}
	A = 0
	B = f
	C = i
	goto e
i:
	aE = b + 16
	bM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+87))))
	if bN&2 == 0 {
		aF = aE
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aF = bO
H:
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bP == 19575216 {
		goto I
	}
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
J:
	aG = 0
	bQ = Fn524(m, d, g, aG)
	a = m.M
	if bQ == aG {
		goto K
	}
	z = d
	af = 0
	goto o
x:
	bG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&2 == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aA = bI
M:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bJ != 19575216 {
		g = j + 16
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		o = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	o = w
	goto c
L:
	aA = b + 16
	goto M
y:
	aD = j + 16
	if 1 <= h {
		g = aD
		goto i
	}
	L = 0
	aY = L
	f = L
	i = aD
	n = L
	goto r
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bS {
		goto N
	}
	bn = 1
	bo = 16857207
	bp = 19583328
	goto q
I:
	if 1073741823 < F {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	aJ = 8
	bR = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	*(*int32)(unsafe.Add(a, uint32(g+aJ))) = bR
	x = 1
	goto f
K:
	N = 0
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		x = N
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		x = N
		goto f
	}
	Fn2323(m, d)
	a = m.M
	x = N
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h == 1 {
		aW = aK
		aX = x
		goto s
	}
	p = g
	O = aK
	aL = x
	P = 4
	G = 1
P:
	bT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&2 == 0 {
		aM = aE
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aM = bV
Q:
	e = *(*int32)(unsafe.Add(a, uint32(aM+P)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bW != 19575216 {
		goto R
	}
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(p+44))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(p+48))) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(p+52))) = bX
	y = aL
k:
	aQ = 16876232
	aR = 19583620
	aS = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if O^2147483647 < aS {
		R = aQ
		S = aR
		goto t
	}
	aT = aS + O
	if aT^2147483647 < c {
		R = aQ
		S = aR
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bZ {
		goto T
	}
	R = 16857207
	S = 19583328
t:
	bn = G + 1
	bo = R
	bp = S
	goto q
s:
	aY = base.B2i32(aX == 0)
	f = h
	i = g
	n = aW
	goto r
U:
	aW = aU
	aX = y
	goto s
R:
	if 1073741823 < H {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
V:
	aN = 0
	bY = Fn524(m, e, p+44, aN)
	a = m.M
	if bY != aN {
		z = e
		af = G
		goto o
	}
	Q = 0
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		y = Q
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		y = Q
		goto k
	}
	Fn2323(m, e)
	a = m.M
	y = Q
	goto k
T:
	aU = aT + c
	aV = G + 1
	if h != aV {
		p = p + 44
		O = aU
		aL = y
		P = P + 4
		G = aV
		goto P
	}
	goto U
G:
	a3 = base.B2i32(n < 1048576) | aY
	if a3&1 != 0 {
		T = 0
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, a4)
	a = m.M
	T = a4
W:
	I = r + 16
	if c == 0 {
		goto X
	}
	if f < 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if U == 0 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, I, b5, U)
Y:
	a5 = 1
	if f == a5 {
		goto a
	}
	V = l0 + 16
	a6 = I + U
	if f == 2 {
		aa = a6
		bd = a5
		goto Z
	}
	a7 = f + -1
	W = a6
	t = i + 96
	X = 0
aa:
	b6 = base.B2i32(c == 0)
	if c == 0 {
		goto ab
	}
	base.MemoryCopy(m, W, V, c)
ab:
	a8 = W + c
	Y = *(*int32)(unsafe.Add(a, uint32(t+-44)))
	if Y == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t+-52)))
	base.MemoryCopy(m, a8, b7, Y)
ac:
	a9 = a8 + Y
	if c == 0 {
		goto ad
	}
	base.MemoryCopy(m, a9, V, c)
ad:
	ba = a9 + c
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z == 0 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	base.MemoryCopy(m, ba, b8, Z)
ae:
	bb = ba + Z
	bc = X + 2
	if a7&-2 != bc {
		W = bb
		t = t + 88
		X = bc
		goto aa
	}
	if a7&1 == 0 {
		goto a
	}
	aa = bb
	bd = X + 3
Z:
	if c == 0 {
		goto af
	}
	base.MemoryCopy(m, aa, V, c)
af:
	be = i + bd*44
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if bf == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	base.MemoryCopy(m, aa+c, b9, bf)
a:
	if a3&1 != 0 {
		A = r
		B = f
		C = i
		goto e
	}
	if T != 0 {
		goto ag
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if n == 0 {
		r = 19690960
		goto j
	}
	if !(uint32(n) < 2147483631) {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, b3, 16905618)
		a = m.M
		r = b2
		goto j
	}
	q = Fn2589(m, n+17)
	a = m.M
	if q == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19575216
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aZ + 1
ai:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = n
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+n+16))) = uint8(b4)
	a1 = q
aj:
	a2 = a1
ak:
	r = a2
	goto j
ah:
	a0 = Fn4493(m)
	a = m.M
	if a0 != 0 {
		a1 = a0
		goto aj
	}
	a2 = 0
	goto ak
X:
	if f < 1 {
		goto a
	}
	if f == 1 {
		bj = I
		bk = 0
		goto al
	}
	u = i
	ab = I
	bg = 0
am:
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ac == 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, ab, ca, ac)
an:
	bh = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if ad == 0 {
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+44)))
	base.MemoryCopy(m, bh, cb, ad)
ao:
	bi = bh + ad
	ae = bg + 2
	if f&2147483646 != ae {
		u = u + 88
		ab = bi
		bg = ae
		goto am
	}
	if f&1 == 0 {
		goto a
	}
	bj = bi
	bk = ae
al:
	bl = i + bk*44
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if bm == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bl)))
	base.MemoryCopy(m, bj, cc, bm)
	goto a
ap:
	A = r
	B = f
	C = i
	goto e
ag:
	Fn5299(m, T)
	a = m.M
	goto ap
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, bb, D, s, ac, E, ad, t, bc, k, F, bd, be, ae, bf int32
	var bg, af, ag, bh, bi, bj, i, ah, bk, bl, G, bm, bn, ai, aj, bo int32
	var l, H, c, bp, bq, br, bs, j, ak, bt, al, am, an, e, ao, w int32
	var n, I, J, K, L, ap, bu, bv, aq, ar, as, at, au, av, aw, o int32
	var p, ax, bw, bx, ay, by, bz, az, bA, bB, aA, bC, bD, aB, aC, bE int32
	var N, O, P, aD, aE, aF, aG, aH, Q, aI, aJ, aK, R, q, S, x int32
	var bF, aL, bG, bH, bI, aM, f, g, aN, aO, aP, aQ, aR, T, y, z int32
	var bJ, u, A, bK, bL, bM, U, aS, V, aT, bN, aU, aV, aW, r, B int32
	var v, aX, aY, W, aZ, a0, a1, X, a2, a3, a4, Y, Z, bO, aa, a5 int32
	var a6, a7, bP, bQ, C, ab, a8, a9, d int32
	var h int64
	ba = m.G0
	b = ba - 1152
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = bb + l2
d:
	s = 0
	ac = Fn4625(m, l1, l2, s, l3, 19576264, 1, 2, s, s, b+8)
	a = m.M
	if ac == s {
		d = s
		goto a
	}
	E = ac
	ad = D
q:
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	if ad == 1 {
		k = 0
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E+4)))
	k = bc
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	bd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&8 == F {
		goto s
	}
	af = t
	ag = t + 16
t:
	bh = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if bh == 256 {
		i = ag
		goto e
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bj, 16876094)
	a = m.M
	Fn519(m, b+1104)
	a = m.M
	d = bi
a:
	m.G0 = b + 1152
	return d
p:
	if l1 == 0 {
		D = l2
		goto d
	}
	if 2 <= uint32(l2+-1) {
		D = l2
		goto d
	}
	E = l1
	ad = l2
	goto q
e:
	if k != 0 {
		goto u
	}
	ah = 0
	l = ah
	H = ah
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < c {
		goto w
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bq, 16883995)
	a = m.M
	e = bp
b:
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	if e != 0 {
		goto x
	}
	Fn519(m, b+1056)
	a = m.M
	Fn519(m, b+1104)
	a = m.M
	d = 0
	goto a
s:
	if t == 19619644 {
		i = 0
		goto e
	}
	ae = 0
	bf = Fn524(m, t, b+1104, ae)
	a = m.M
	if bf != 0 {
		d = ae
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	af = b + 1104
	ag = bg
	goto t
u:
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&8 == 0 {
		goto y
	}
	ai = k
	aj = k + 16
z:
	bo = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	l = bo
	H = aj
	goto v
y:
	G = 0
	bm = Fn524(m, k, b+1056, G)
	a = m.M
	if bm != G {
		Fn519(m, b+1104)
		a = m.M
		d = G
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	ai = b + 1056
	aj = bn
	goto z
w:
	if c == 0 {
		e = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bs, 16905618)
		a = m.M
		e = br
		goto b
	}
	j = Fn2589(m, c+17)
	a = m.M
	if j == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ak + 1
B:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(bt)
	am = j
C:
	an = am
D:
	e = an
	goto b
A:
	al = Fn4493(m)
	a = m.M
	if al != 0 {
		am = al
		goto C
	}
	an = 0
	goto D
x:
	ao = 16
	w = l0 + ao
	n = e + ao
	if l != 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	I = c + -1
	if I < 0 {
		goto g
	}
	J = c & 3
	if J == 0 {
		au = w
		av = n
		aw = I
		goto E
	}
	K = w
	L = n
	ap = J
F:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i+bu))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bv)
	aq = 1
	ar = L + aq
	as = K + aq
	at = ap + -1
	if at != 0 {
		K = as
		L = ar
		ap = at
		goto F
	}
	au = as
	av = ar
	aw = J ^ -1 + c
E:
	if uint32(I) < 3 {
		goto g
	}
	o = au
	p = av
	ax = aw + 1
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i+bw))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bx)
	ay = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i+by))))
	*(*uint8)(unsafe.Add(a, uint32(p+ay))) = uint8(bz)
	az = 2
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o+az))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i+bA))))
	*(*uint8)(unsafe.Add(a, uint32(p+az))) = uint8(bB)
	aA = 3
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o+aA))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	*(*uint8)(unsafe.Add(a, uint32(p+aA))) = uint8(bD)
	aB = 4
	aC = ax + -4
	if aC != 0 {
		o = o + aB
		p = p + aB
		ax = aC
		goto G
	}
g:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bE != 19575216 {
		R = e
		goto h
	}
	N = 0
	if c == N {
		Q = N
		goto i
	}
	O = w
	P = n
	aD = c
H:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aE != aF {
		goto I
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		O = O + aG
		P = P + aG
		aD = aH
		goto H
	}
	Q = N
i:
	if Q != 0 {
		R = e
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	R = l0
h:
	Fn519(m, b+1056)
	a = m.M
	Fn519(m, b+1104)
	a = m.M
	d = R
	goto a
f:
	if i == 0 {
		goto K
	}
	q = b + 16
	S = -256
L:
	x = i + S
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+256))))
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	aL = 4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x+257))))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x+258))))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x+259))))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bI
	aM = S + aL
	if aM != 0 {
		q = q + 16
		S = aM
		goto L
	}
M:
	aQ = 1
	Fn519(m, b+1104)
	a = m.M
	if l < aQ {
		goto k
	}
	aR = l & 3
	if uint32(l) < 4 {
		aS = 0
		goto N
	}
	T = 0
O:
	y = b + 16
	z = H + T
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	u = 2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(y+bJ<<(uint(u)%32)))) = A
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	*(*int32)(unsafe.Add(a, uint32(y+bK<<(uint(u)%32)))) = A
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z+u))))
	*(*int32)(unsafe.Add(a, uint32(y+bL<<(uint(u)%32)))) = A
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	*(*int32)(unsafe.Add(a, uint32(y+bM<<(uint(u)%32)))) = A
	U = T + 4
	if l&2147483644 != U {
		T = U
		goto O
	}
	if aR == 0 {
		goto k
	}
	aS = U
N:
	V = H + aS
	aT = aR
P:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b+16+bN<<2))) = aU
	aV = aT + aU
	if aV != 0 {
		V = V + 1
		aT = aV
		goto P
	}
k:
	Fn519(m, b+1056)
	a = m.M
	aW = c + -1
	if aW < 0 {
		Y = n
		Z = aQ
		goto c
	}
	r = n
	B = aW
	v = w
	aX = 1
l:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = *(*int32)(unsafe.Add(a, uint32(b+16+aY<<2)))
	if W == -1 {
		X = r
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(W)
	if aY != W&255 {
		goto Q
	}
	aZ = 1
	a0 = r + aZ
	a1 = B + -1
	if a1 < 0 {
		Y = a0
		Z = aX
		goto c
	}
	r = a0
	B = a1
	v = v + aZ
	goto l
I:
	Q = aE - aF
	goto i
K:
	f = 0
	g = b + 16
R:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + aN
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(g+aO))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+aN))) = f + 1
	aP = f + aO
	if aP != 256 {
		f = aP
		g = g + 32
		goto R
	}
	goto M
c:
	if Z&1 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bO != 19575216 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto o
	}
	Fn2323(m, aa)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 <= 1073741823 {
		goto S
	}
	d = l0
	goto a
T:
	Y = X
	Z = a2
	goto c
m:
	a2 = 0
	a3 = -1
	a4 = B + a3
	if a3 < a4 {
		r = X
		B = a4
		v = v + 1
		aX = a2
		goto l
	}
	goto T
Q:
	X = r + 1
	goto m
n:
	if 0 < c {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	d = bP
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + 1
	d = l0
	goto a
U:
	bQ = Fn816(m, b+1052, Y-n)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	if !(bQ <= -1) {
		d = C
		goto a
	}
	ab = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		d = ab
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		d = ab
		goto a
	}
	Fn2323(m, C)
	a = m.M
	d = ab
	goto a
}
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bm, d, Y, B, bn, bo, Z, aa, ab, bp, bq, br, bs, bt, bu, bv int32
	var b, ac, g, C, j, bw, ad, D, E, bx, x, by, ae, bz, l, af int32
	var ag, n, y, ah, ai, aj, F, ak, bA, bB, al, am, bC, o, bD, bE int32
	var bF, bG, bH, h, z, bI, an, ao, bJ, p, ap, aq, G, bK, ar, as int32
	var bL, bM, bN, H, bO, at, au, q, bP, av, aw, bQ, ax, bR, bS, e int32
	var bT, I, bU, bV, bW, ay, bX, bY, J, az, aA, k, aB, aC, K, L int32
	var bZ, aD, b0, aE, b1, b2, aF, aG, b3, aH, aI, aJ, b4, aK, N, O int32
	var aL, b5, aM, P, b6, Q, aN, b7, aO, b8, R, aP, aQ, r, aR, aS int32
	var b9, s, aT, aU, S, ca, aV, aW, cb, cc, cd, T, ce, aX, aY, t int32
	var cf, aZ, a0, cg, a1, ch, ci, f, cj, U, ck, cl, cm, a2, cn, co int32
	var V, a3, a4, cp, cq, u, a5, a6, a7, W, cr, a8, a9, cs, ct, cu int32
	var X, cv, ba, bb, v, cw, bc, bd, cx, be, cy, cz, i, cA, w, cB int32
	var cC, cD, cE, bf, cF, cG, bg, cH, cI, bh, A, bi, bj, bk, bl, c int32
	_, _, _, _ = bs, bJ, b9, cq
	bm = m.G0
	d = bm - 32
	m.G0 = d
	Y = l0 + 35
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	switch B + -4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	bt = 4
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bt)
	if B != 2 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+-8)))
	b = bv & -2
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 1
w:
	g = l0 + 36
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if l2 == C {
		h = C
		goto b
	}
	if j == 0 {
		h = C
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bw+84)))
	if ad&67108864 == 0 {
		goto x
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn4006(m, E, 2)
	a = m.M
	if bx == D {
		goto y
	}
	x = E + 88
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	l = Fn3310(m, 16900528)
	a = m.M
	if l == ae {
		goto j
	}
	Fn4458(m, E, bz, l)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	n = 0
	Fn4471(m, 16900479, n)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if y == n {
		h = n
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	Fn2323(m, y)
	a = m.M
	z = 0
k:
	if l1 == 0 {
		goto o
	}
	if z == 0 {
		goto o
	}
	bI = Fn1388(m, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	if -1 < bI {
		goto c
	}
	bJ = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	if ap < 1073741824 {
		goto z
	}
	aq = 19619645
A:
	G = l0 + 68
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aq
	ar = 92
	as = p + ar
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 4
	bN = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*int32)(unsafe.Add(a, uint32(H+ar)))
	at = *(*int32)(unsafe.Add(a, uint32(bO)))
	if at == bN {
		goto d
	}
	if at == 19619644 {
		goto d
	}
	au = H + 88
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4458(m, H, bP, q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	if ax != 0 {
		goto B
	}
	bR = Fn4015(m, p, g, 1)
	a = m.M
	e = bR
C:
	bT = *(*int32)(unsafe.Add(a, uint32(p+812)))
	if bT != 1 {
		goto D
	}
	c = e
a:
	m.G0 = d + 32
	return c
v:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bp != 19601172 {
		goto E
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, br, 16896614)
	a = m.M
	c = bq
	goto a
u:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Z == 19602000 {
		goto F
	}
	aa = 16876846
G:
	if Z == 19601172 {
		goto H
	}
	ab = aa
I:
	Fn4467(m, bo, ab)
	a = m.M
	c = bn
	goto a
F:
	aa = 16876840
	goto G
H:
	ab = 16876919
	goto I
E:
	bs = Fn1390(m, l2, l3, l4)
	a = m.M
	c = 0
	goto a
J:
	cq = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a5 < 1073741824 {
		goto K
	}
	a6 = 19619645
L:
	a7 = l0 + 36
	W = l0 + 68
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a6
	a8 = 92
	a9 = u + a8
	cs = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 4
	cu = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(X+a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(cv)))
	if ba == cu {
		goto e
	}
	if ba == 19619644 {
		goto e
	}
	bb = X + 88
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn4458(m, X, cw, v)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	cx = *(*int32)(unsafe.Add(a, uint32(u+8)))
	be = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[11])))
	if be != 0 {
		goto M
	}
	cy = Fn4015(m, u, a7, 1)
	a = m.M
	i = cy
N:
	cA = *(*int32)(unsafe.Add(a, uint32(u+812)))
	if cA != 1 {
		goto O
	}
	c = i
	goto a
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	if r != 0 {
		goto P
	}
	b9 = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT < 1073741824 {
		goto Q
	}
	aU = 19619645
R:
	S = l0 + 68
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aU
	aV = 92
	aW = s + aV
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cc + 4
	cd = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*int32)(unsafe.Add(a, uint32(T+aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aX == cd {
		goto g
	}
	if aX == 19619644 {
		goto g
	}
	aY = T + 88
	t = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4458(m, T, cf, t)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2323(m, t)
	a = m.M
g:
	cg = *(*int32)(unsafe.Add(a, uint32(s+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[11])))
	if a1 != 0 {
		goto S
	}
	ch = Fn4015(m, s, g, 1)
	a = m.M
	f = ch
T:
	cj = *(*int32)(unsafe.Add(a, uint32(s+812)))
	if cj != 1 {
		goto U
	}
	c = f
	goto a
V:
	aK = l0 + 40
	N = k + 56
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	b5 = m.G0
	aM = 16
	P = b5 - aM
	m.G0 = P
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = d
	Q = Fn922(m, b6, aL, aH, d)
	a = m.M
	m.G0 = P + aM
	aN = k + 64
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b7 != g {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = k + 68
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b8 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		r = Q
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	if aQ != 0 {
		r = Q
		goto f
	}
	Fn2323(m, R)
	a = m.M
	r = Q
	goto f
c:
	b4 = Fn1390(m, l2, l3, l4)
	a = m.M
	if -1 < b4 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(B)
	c = 0
	goto a
b:
	z = h
	goto k
x:
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if bC&64 != 0 {
		goto X
	}
	o = l2
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+84)))
	if -1 < bE {
		goto h
	}
	if -1 < ad {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if bF&1073741824 == 0 {
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if bG&64 == 0 {
		goto h
	}
	bH = Fn2866(m, o, j)
	a = m.M
	z = bH
	goto k
y:
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aj < 1 {
		h = D
		goto b
	}
	F = j + 16
	ak = aj
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	bB = Fn4470(m, l2, bA)
	a = m.M
	if bB != 0 {
		goto aa
	}
	al = ak + -1
	if al == 0 {
		h = D
		goto b
	}
	F = F + 4
	ak = al
	goto Z
aa:
	z = 1
	goto k
h:
	h = base.B2i32(o == j)
	goto b
X:
	o = am
	goto Y
o:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aB == 19600612 {
		goto ab
	}
	if aB != 19601172 {
		goto ac
	}
ab:
	aC = l0 + 40
	K = k + 56
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	bZ = Fn1387(m, b, l1, l2, l3, l4)
	a = m.M
	aD = k + 64
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b0 != g {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	aE = k + 68
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	r = bZ
	goto f
z:
	*(*int32)(unsafe.Add(a, _consts[10])) = ap + 1
	aq = 19619644
	goto A
B:
	bS = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, p, g, 1)
	a = m.M
	e = bS
	goto C
D:
	I = 0
	if e == I {
		c = I
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bU != 19602000 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4465(m, bV)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto r
	}
	Fn2323(m, e)
	a = m.M
r:
	c = I
	goto a
ae:
	if e == 19619644 {
		bW = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4465(m, bW)
		a = m.M
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	if e != 0 {
		goto af
	}
	bX = Fn888(m, ay)
	a = m.M
	J = bX
ag:
	if J == 0 {
		goto l
	}
	Fn4456(m, J)
	a = m.M
	goto l
af:
	bY = Fn903(m, ay, e)
	a = m.M
	J = bY
	goto ag
ac:
	b2 = Fn2340(m, b, 19722836, d+28)
	a = m.M
	if -1 < b2 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(b3)
	c = 0
	goto a
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aH != 0 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
P:
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(cp)
	c = r
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[10])) = aT + 1
	aU = 19619644
	goto R
S:
	ci = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, s, g, 1)
	a = m.M
	f = ci
	goto T
U:
	U = 0
	if f == U {
		c = U
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ck != 19602000 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4465(m, cl)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2323(m, f)
	a = m.M
t:
	c = U
	goto a
ai:
	if f == 19619644 {
		cm = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4465(m, cm)
		a = m.M
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if f != 0 {
		goto aj
	}
	cn = Fn888(m, a2)
	a = m.M
	V = cn
ak:
	if V == 0 {
		goto m
	}
	Fn4456(m, V)
	a = m.M
	goto m
aj:
	co = Fn903(m, a2, f)
	a = m.M
	V = co
	goto ak
K:
	*(*int32)(unsafe.Add(a, _consts[10])) = a5 + 1
	a6 = 19619644
	goto L
M:
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, u, a7, 1)
	a = m.M
	i = cz
	goto N
O:
	w = 0
	if i == w {
		c = w
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cB != 19602000 {
		goto al
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[13]))
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, cE, cD, cC)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		c = w
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		c = w
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = w
	goto a
al:
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	if i == 19619644 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, cG, bf, cF)
		a = m.M
		goto i
	}
	bg = Fn903(m, bf, i)
	a = m.M
	if bg == 0 {
		goto i
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = cI + 88
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if A == cH {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto n
	}
	Fn2323(m, A)
	a = m.M
n:
	goto i
	goto i
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, gD, gE, gF, ca, cb, av, aw, gG, Q, gH, cc, ax, gI, cd, gJ int32
	var ay, az, aA, ce, cf, gK, cg, ch, gL, w, ci, cj, ck, cl, cm, x int32
	var cn, co, gM, R, cp, gN, gO, gP, aB, aC, cq, cr, aD, cs, ct, gQ int32
	var cu, cv, cw, gR, gS, aE, aF, aG, cx, cy, gT, cz, cA, S, gU, aH int32
	var I, cB, cC, cD, aI, aJ, aK, cE, cF, gV, cG, cH, aL, aM, cI, aN int32
	var aO, cJ, gW, cK, cL, e, q, aP, gX, T, gY, cM, aQ, gZ, cN, g0 int32
	var aR, aS, aT, cO, cP, g1, cQ, cR, g2, y, cS, cT, cU, cV, cW, z int32
	var cX, cY, g3, U, cZ, g4, g5, g6, aU, aV, c0, c1, aW, c2, c3, g7 int32
	var c4, c5, c6, g8, g9, aX, aY, aZ, c7, c8, ha, c9, da, V, hb, a0 int32
	var J, db, dc, dd, a1, a2, a3, de, df, hc, dg, dh, a4, a5, di, a6 int32
	var a7, dj, hd, dk, dl, f, r, he, hf, dm, dn, a8, A, hg, hh, hi int32
	var hj, s, do, hk, dp, dq, dr, l, ds, dt, a9, du, dv, hl, hm, dw int32
	var dx, g, dy, hn, W, dz, dA, dB, dC, ba, dD, ho, dE, dF, hp, hq int32
	var dG, dH, d, dI, dJ, X, j, hr, Y, hs, Z, ht, dK, aa, hu, bb int32
	var B, dL, dM, dN, dO, bc, dP, dQ, dR, bd, dS, dT, hv, K, dU, be int32
	var hw, dV, hx, dW, ab, b, dX, hy, dY, dZ, d0, d1, bf, d2, hz, d3 int32
	var bg, d4, hA, hB, d5, hC, hD, d6, hE, hF, d7, d8, hG, d9, ea, hH int32
	var eb, ec, ed, ee, ac, ef, eg, eh, ei, ej, ad, ek, ae, af, hI, bh int32
	var hJ, el, hK, em, hL, bi, en, eo, bj, bk, ep, hM, eq, er, hN, L int32
	var n, o, ag, es, et, eu, hO, hP, bl, ev, ah, ai, ew, hQ, hR, ex int32
	var ey, ez, hS, eA, hT, hU, eB, eC, C, eD, eE, eF, eG, eH, eI, aj int32
	var bm, ak, bn, al, hV, eJ, eK, hW, eL, eM, hX, eN, eO, hY, bo, eP int32
	var eQ, eR, eS, eT, bp, bq, eU, hZ, eV, eW, eX, D, eY, h0, h1, h2 int32
	var h3, am, h4, an, h5, eZ, br, h6, e0, h7, bs, bt, bu, e1, e2, h8 int32
	var e3, e4, h9, E, e5, e6, e7, e8, e9, F, fa, fb, ia, ao, fc, ib int32
	var ic, id, bv, bw, fd, fe, bx, ff, fg, ie, fh, fi, fj, ig, ih, by int32
	var bz, bA, fk, fl, ii, fm, fn, ap, ij, bB, N, fo, fp, fq, bC, bD int32
	var bE, fr, fs, ik, ft, fu, bF, bG, fv, bH, bI, fw, il, fx, fy, h int32
	var t, bJ, bK, im, aq, in, fz, bL, io, fA, ip, bM, bN, bO, fB, fC int32
	var iq, fD, fE, ir, G, fF, fG, fH, fI, fJ, H, fK, fL, is, ar, fM int32
	var it, iu, iv, bP, bQ, fN, fO, bR, fP, fQ, iw, fR, fS, fT, ix, iy int32
	var bS, bT, bU, fU, fV, iz, fW, fX, as, iA, bV, O, fY, fZ, f0, bW int32
	var bX, bY, f1, f2, iB, f3, f4, bZ, b0, f5, b1, b2, f6, iC, f7, f8 int32
	var i, u, f9, iD, ga, at, gb, iE, gc, gd, iF, iG, P, iH, p, iI int32
	var iJ, iK, b3, b4, b5, ge, iL, gf, b6, iM, b7, iN, gg, gh, iO, gi int32
	var iP, iQ, iR, gj, iS, iT, iU, iV, iW, iX, gk, gl, gm, gn, au, gp int32
	var gq, iY, iZ, i0, i1, i2, b8, gr, gs, gt, gu, k, gv, gw, b9, v int32
	var gx, gy, gz, gA, gB, gC int32
	_, _, _ = hw, hU, i2
	c = Fn2167(m, l0, 284)
	a = m.M
	if c == 0 {
		return 0
	}
	if l1 != 512 {
		goto D
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if gD == 0 {
		goto E
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, gF, 16903542)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		v = gE
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	av = 0
	if cb == av {
		b9 = av
		goto p
	}
	v = av
f:
	return v
p:
	Fn2323(m, c)
	a = m.M
	v = b9
	goto f
F:
	A = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if -1 < A {
		goto G
	}
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hh, 16883995)
	a = m.M
	l = hg
q:
	if l == 0 {
		k = 0
		goto e
	}
	ds = 19616524
	dt = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[16]))
	du = *(*int32)(unsafe.Add(a, _consts[17]))
	if a9&4 == dt {
		dx = du
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, _consts[18]))
	hl = *(*int32)(unsafe.Add(a, uint32(dv+16)))
	hm = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	dw = hl + hm
	dx = du + dw<<2 + (dw+3)&-4 + 4
H:
	g = Fn4589(m, dx, (int32(uint32(a9)>>14)&1+base.B2i32(a9&24 != dt))<<3)
	a = m.M
	if g == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ds
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < dy {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = dy + 1
I:
	Fn2386(m, g)
	a = m.M
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if hn&4 == 0 {
		goto t
	}
	Fn2054(m, g, ds)
	a = m.M
t:
	if g != 0 {
		goto J
	}
	d = 0
n:
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto u
	}
	Fn2323(m, l)
	a = m.M
u:
	X = 0
	if d == X {
		k = X
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if j == 0 {
		goto K
	}
	if j&3 == 0 {
		B = j
		goto k
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hr != 0 {
		goto L
	}
	dU = j - j
M:
	be = Fn2579(m, dU+1)
	a = m.M
	if be == 0 {
		goto N
	}
	hw = Fn9535(m, be, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+40))) = be
	dV = d + 8
	hx = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = hx | 2
K:
	dW = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c+48)))
	b = Fn4590(m, 19617476, ab*3)
	a = m.M
	if b == dW {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	dX = b + 12
	*(*int64)(unsafe.Add(a, uint32(dX))) = -4294967296
	hy = 0
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+3836)))
	d0 = dZ + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bf = b + -8
	*(*int32)(unsafe.Add(a, uint32(d1))) = bf
	d2 = b + -4
	hz = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = 3
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 | hz&d3
	*(*int32)(unsafe.Add(a, uint32(b+72))) = hy
	bg = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+56))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bg + ab<<(uint(d3)%32)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bg + ab<<2
	d4 = dY + 3824
	hA = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = hA + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dZ
	*(*int32)(unsafe.Add(a, uint32(d0))) = bf
	hB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = hB
	d5 = 28
	hC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b+d5))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = hD
	d6 = 40
	hE = *(*int32)(unsafe.Add(a, uint32(d+d5)))
	*(*int32)(unsafe.Add(a, uint32(b+d6))) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = hF
	d7 = *(*int32)(unsafe.Add(a, uint32(d+d6)))
	if d7 != 0 {
		goto P
	}
	d8 = 16974846
Q:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = d8
	hG = *(*int32)(unsafe.Add(a, uint32(d+56)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = hG
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(dX))) = d
	ea = d + 12
	hH = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = hH + 1
O:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto v
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		goto v
	}
	Fn2323(m, d)
	a = m.M
v:
	if b == 0 {
		k = dW
		goto e
	}
	ed = 40
	ee = *(*int32)(unsafe.Add(a, uint32(c+ed)))
	*(*int32)(unsafe.Add(a, uint32(b+ed))) = ee
	ac = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ac < 1 {
		L = ee
		goto S
	}
	ef = ac & 3
	eg = 56
	eh = *(*int32)(unsafe.Add(a, uint32(b+eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(c+eg)))
	if uint32(ac) < 4 {
		en = 0
		goto T
	}
	ej = 0
	ad = ej
	ek = ej
U:
	ae = eh + ad
	af = ei + ad
	hI = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hI
	bh = 4
	hJ = *(*int32)(unsafe.Add(a, uint32(af+bh)))
	*(*int32)(unsafe.Add(a, uint32(ae+bh))) = hJ
	el = 8
	hK = *(*int32)(unsafe.Add(a, uint32(af+el)))
	*(*int32)(unsafe.Add(a, uint32(ae+el))) = hK
	em = 12
	hL = *(*int32)(unsafe.Add(a, uint32(af+em)))
	*(*int32)(unsafe.Add(a, uint32(ae+em))) = hL
	bi = ek + bh
	if ac&2147483644 != bi {
		ad = ad + 16
		ek = bi
		goto U
	}
	if ef == 0 {
		goto V
	}
	en = bi
T:
	eo = en << 2
	bj = ei + eo
	bk = eh + eo
	ep = ef
W:
	hM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hM
	eq = 4
	er = ep + -1
	if er != 0 {
		bj = bj + eq
		bk = bk + eq
		ep = er
		goto W
	}
V:
	hN = *(*int32)(unsafe.Add(a, uint32(b+40)))
	L = hN
S:
	n = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if l2&-3 != 65 {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(n+o<<2+-4))) = L
	ag = o + -2
	if ag < 0 {
		D = o
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if o&1 != 0 {
		bl = ag
		goto Y
	}
	et = 2
	eu = o<<(uint(et)%32) + -4
	hO = *(*int32)(unsafe.Add(a, uint32(es+eu)))
	hP = *(*int32)(unsafe.Add(a, uint32(n+eu)))
	*(*int32)(unsafe.Add(a, uint32(n+ag<<(uint(et)%32)))) = hO * hP
	bl = o + -3
Y:
	if ag == 0 {
		D = o
		goto l
	}
	ev = bl << 2
	ah = es + ev
	ai = ev + n + 4
	ew = bl + 1
Z:
	hQ = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	ex = hQ * hR
	*(*int32)(unsafe.Add(a, uint32(ai+-4))) = ex
	ey = -8
	ez = ai + ey
	hS = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = hS * ex
	eA = ew + -2
	if eA != 0 {
		ah = ah + ey
		ai = ez
		ew = eA
		goto Z
	}
	D = o
l:
	eY = b + 64
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	switch D {
	case 0:
		at = 14
		goto r
	case 1:
		goto aa
	default:
	}
	am = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if h4 != 0 {
		h = am
		goto a
	}
	switch int32(2) {
	case 0:
		goto ab
	default:
		h = am
	case 2:
		goto ac
	case 5:
		goto ad
	}
a:
	t = h
g:
	if t != 0 {
		goto ae
	}
	bJ = am
af:
	bK = 0
	im = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if im != 0 {
		i = bK
		goto b
	}
	switch int32(5) {
	case 0:
		goto ag
	default:
		i = bK
	case 2:
		goto ah
	case 5:
		goto ai
	}
b:
	u = i
h:
	if u != 0 {
		goto aj
	}
	f9 = bJ
ak:
	iD = *(*int32)(unsafe.Add(a, uint32(eY)))
	if iD != 0 {
		goto al
	}
	ga = f9
am:
	at = ga
r:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = at
	gx = 52
	gb = *(*int32)(unsafe.Add(a, uint32(b+gx)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	gc = 64
	gd = *(*int32)(unsafe.Add(a, uint32(c+gx)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	iG = Fn9534(m, gb+base.B2i32(iE == gc), gd+base.B2i32(iF == gc))
	a = m.M
	if iG != 0 {
		goto o
	}
	gy = 40
	P = *(*int32)(unsafe.Add(a, uint32(b+gy)))
	iH = *(*int32)(unsafe.Add(a, uint32(c+gy)))
	if P != iH {
		goto o
	}
	gz = 48
	p = *(*int32)(unsafe.Add(a, uint32(b+gz)))
	iI = *(*int32)(unsafe.Add(a, uint32(c+gz)))
	if p != iI {
		goto o
	}
	if p < 1 {
		goto w
	}
	gA = 56
	iJ = *(*int32)(unsafe.Add(a, uint32(c+gA)))
	iK = *(*int32)(unsafe.Add(a, uint32(b+gA)))
	b3 = iJ
	b4 = p + -1
	b5 = iK
an:
	ge = *(*int32)(unsafe.Add(a, uint32(b5)))
	iL = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ge != iL {
		goto o
	}
	if ge == 0 {
		goto w
	}
	gf = 4
	if b4 != 0 {
		b3 = b3 + gf
		b4 = b4 + -1
		b5 = b5 + gf
		goto an
	}
w:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if b6 == 0 {
		goto ao
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b6+p<<2+-4)))
	if -1 < iM {
		goto s
	}
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if b7 == 0 {
		goto ap
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b7+p<<2+-4)))
	if -1 < iN {
		goto s
	}
ap:
	gg = *(*int32)(unsafe.Add(a, uint32(b+60)))
	gh = p << 2
	iO = *(*int32)(unsafe.Add(a, uint32(gg+gh+-4)))
	if iO != P {
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+60)))
	iP = *(*int32)(unsafe.Add(a, uint32(gi+gh+-4)))
	if iP == P {
		gk = b6
		gl = P
		gm = p
		gn = gg
		au = 0
		gp = b7
		gq = gi
		goto aq
	}
s:
	iQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+p<<2+-4)))
	gj = Fn2579(m, P*iR)
	a = m.M
	if gj == 0 {
		goto ar
	}
	gB = 64
	iS = *(*int32)(unsafe.Add(a, uint32(c+gB)))
	gC = 60
	iT = *(*int32)(unsafe.Add(a, uint32(c+gC)))
	iU = *(*int32)(unsafe.Add(a, uint32(b+gB)))
	iV = *(*int32)(unsafe.Add(a, uint32(b+gC)))
	iW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	iX = *(*int32)(unsafe.Add(a, uint32(b+48)))
	gk = iU
	gl = iW
	gm = iX
	gn = iV
	au = gj
	gp = iS
	gq = iT
aq:
	iY = *(*int32)(unsafe.Add(a, uint32(b+56)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn2192(m, iY, gm, gl, iZ, gn, gk, i0, gq, gp, au)
	a = m.M
	if au == 0 {
		goto as
	}
	Fn2582(m, au)
	a = m.M
as:
	b8 = 0
x:
	if b8 <= -1 {
		goto at
	}
	k = b
e:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		v = k
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		v = k
		goto f
	}
	b9 = k
	goto p
au:
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, hf, 16986129)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		v = he
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	a8 = 0
	if dn == a8 {
		b9 = a8
		goto p
	}
	v = a8
	goto f
D:
	aP = 0
	gX = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if gX != 0 {
		f = aP
		goto c
	}
	switch l2 + -65 {
	case 0:
		goto av
	default:
		f = aP
	case 2:
		goto aw
	case 5:
		goto ax
	}
c:
	r = f
i:
	if r == 0 {
		goto F
	}
	return c
E:
	aw = 0
	gG = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if gG != 0 {
		e = aw
		goto d
	}
	switch l2 + -65 {
	case 0:
		goto ay
	default:
		e = aw
	case 2:
		goto az
	case 5:
		goto aA
	}
d:
	q = e
j:
	if q == 0 {
		goto au
	}
	return c
ay:
	S = 1
	gU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if gU == 0 {
		e = S
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if aH == 0 {
		e = S
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if I+-1 < 0 {
		e = S
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cC = I<<2 + -4
	cD = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aI = cD
	aJ = cB + cC
	aK = aH + cC
	cE = I
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cF < 2 {
		goto aC
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if gV != aI {
		goto aD
	}
aC:
	cG = -4
	cH = cE + -1
	if 0 < cH {
		aI = cF * aI
		aJ = aJ + cG
		aK = aK + cG
		cE = cH
		goto aB
	}
	e = S
	goto d
aA:
	gL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if gL != 0 {
		goto aE
	}
	q = 1
	goto j
az:
	Q = 1
	gH = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if gH == 0 {
		e = Q
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if cc == 0 {
		e = Q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ax+-1 < 0 {
		e = Q
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cd = ax<<2 + -4
	gJ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ay = gJ
	az = gI + cd
	aA = cc + cd
	ce = ax
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	if cf < 2 {
		goto aG
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gK != ay {
		q = 0
		goto j
	}
aG:
	cg = -4
	ch = ce + -1
	if 0 < ch {
		ay = cf * ay
		az = az + cg
		aA = aA + cg
		ce = ch
		goto aF
	}
	e = Q
	goto d
aE:
	w = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if ci != 0 {
		goto aH
	}
	if w < 2 {
		e = 1
		goto d
	}
	cj = w & 3
	ck = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cl = 0
	if uint32(w) < 4 {
		cq = cl
		cr = cl
		goto aI
	}
	cm = 0
	x = ck
	cn = cm
	co = cm
aJ:
	gM = *(*int32)(unsafe.Add(a, uint32(x)))
	R = 1
	cp = 4
	gN = *(*int32)(unsafe.Add(a, uint32(x+cp)))
	gO = *(*int32)(unsafe.Add(a, uint32(x+8)))
	gP = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aB = cn + base.B2i32(R < gM) + base.B2i32(R < gN) + base.B2i32(R < gO) + base.B2i32(R < gP)
	aC = co + cp
	if w&2147483644 != aC {
		x = x + 16
		cn = aB
		co = aC
		goto aJ
	}
	if cj == 0 {
		cw = aB
		goto aK
	}
	cq = aB
	cr = aC
aI:
	aD = ck + cr<<2
	cs = cj
	ct = cq
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	cu = ct + base.B2i32(1 < gQ)
	cv = cs + -1
	if cv != 0 {
		aD = aD + 4
		cs = cv
		ct = cu
		goto aL
	}
	cw = cu
aK:
	q = base.B2i32(cw < 2)
	goto j
aH:
	if !(1 <= w) {
		q = 1
		goto j
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c+56)))
	gS = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aE = gS
	aF = gR
	aG = ci
	cx = w
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cy < 2 {
		goto aN
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gT != aE {
		e = aw
		goto d
	}
aN:
	cz = 4
	cA = cx + -1
	if cA != 0 {
		aE = cy * aE
		aF = aF + cz
		aG = aG + cz
		cx = cA
		goto aM
	}
	q = 1
	goto j
aD:
	aL = 1
	if I < aL {
		e = aL
		goto d
	}
	aM = aH
	cI = I
	aN = cB
	aO = cD
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cJ < 2 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if gW == aO {
		goto y
	}
	q = 0
	goto j
aP:
	e = aL
	goto d
y:
	cK = 4
	cL = cI + -1
	if cL != 0 {
		aM = aM + cK
		cI = cL
		aN = aN + cK
		aO = cJ * aO
		goto aO
	}
	goto aP
av:
	V = 1
	hb = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if hb == 0 {
		f = V
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if a0 == 0 {
		f = V
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if J+-1 < 0 {
		f = V
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+56)))
	dc = J<<2 + -4
	dd = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a1 = dd
	a2 = db + dc
	a3 = a0 + dc
	de = J
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(a2)))
	if df < 2 {
		goto aR
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hc != a1 {
		goto aS
	}
aR:
	dg = -4
	dh = de + -1
	if 0 < dh {
		a1 = df * a1
		a2 = a2 + dg
		a3 = a3 + dg
		de = dh
		goto aQ
	}
	f = V
	goto c
ax:
	g2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if g2 != 0 {
		goto aT
	}
	r = 1
	goto i
aw:
	T = 1
	gY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if gY == 0 {
		f = T
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if cM == 0 {
		f = T
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aQ+-1 < 0 {
		f = T
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cN = aQ<<2 + -4
	g0 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aR = g0
	aS = gZ + cN
	aT = cM + cN
	cO = aQ
aU:
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cP < 2 {
		goto aV
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if g1 != aR {
		r = 0
		goto i
	}
aV:
	cQ = -4
	cR = cO + -1
	if 0 < cR {
		aR = cP * aR
		aS = aS + cQ
		aT = aT + cQ
		cO = cR
		goto aU
	}
	f = T
	goto c
aT:
	y = *(*int32)(unsafe.Add(a, uint32(c+48)))
	cS = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if cS != 0 {
		goto aW
	}
	if y < 2 {
		f = 1
		goto c
	}
	cT = y & 3
	cU = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cV = 0
	if uint32(y) < 4 {
		c0 = cV
		c1 = cV
		goto aX
	}
	cW = 0
	z = cU
	cX = cW
	cY = cW
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(z)))
	U = 1
	cZ = 4
	g4 = *(*int32)(unsafe.Add(a, uint32(z+cZ)))
	g5 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aU = cX + base.B2i32(U < g3) + base.B2i32(U < g4) + base.B2i32(U < g5) + base.B2i32(U < g6)
	aV = cY + cZ
	if y&2147483644 != aV {
		z = z + 16
		cX = aU
		cY = aV
		goto aY
	}
	if cT == 0 {
		c6 = aU
		goto aZ
	}
	c0 = aU
	c1 = aV
aX:
	aW = cU + c1<<2
	c2 = cT
	c3 = c0
a0:
	g7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c4 = c3 + base.B2i32(1 < g7)
	c5 = c2 + -1
	if c5 != 0 {
		aW = aW + 4
		c2 = c5
		c3 = c4
		goto a0
	}
	c6 = c4
aZ:
	r = base.B2i32(c6 < 2)
	goto i
aW:
	if !(1 <= y) {
		r = 1
		goto i
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	g9 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aX = g9
	aY = g8
	aZ = cS
	c7 = y
a1:
	c8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c8 < 2 {
		goto a2
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ha != aX {
		f = aP
		goto c
	}
a2:
	c9 = 4
	da = c7 + -1
	if da != 0 {
		aX = c8 * aX
		aY = aY + c9
		aZ = aZ + c9
		c7 = da
		goto a1
	}
	r = 1
	goto i
aS:
	a4 = 1
	if J < a4 {
		f = a4
		goto c
	}
	a5 = a0
	di = J
	a6 = db
	a7 = dd
a3:
	dj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dj < 2 {
		goto z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hd == a7 {
		goto z
	}
	r = 0
	goto i
a4:
	f = a4
	goto c
z:
	dk = 4
	dl = di + -1
	if dl != 0 {
		a5 = a5 + dk
		di = dl
		a6 = a6 + dk
		a7 = dj * a7
		goto a3
	}
	goto a4
G:
	if A == 0 {
		l = 19690960
		goto q
	}
	if !(uint32(A) < 2147483631) {
		hi = 0
		hj = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, hj, 16905618)
		a = m.M
		l = hi
		goto q
	}
	s = Fn2589(m, A+17)
	a = m.M
	if s == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19575216
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < do {
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = do + 1
a6:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = A
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(s+A+16))) = uint8(hk)
	dq = s
a7:
	dr = dq
a8:
	l = dr
	goto q
a5:
	dp = Fn4493(m)
	a = m.M
	if dp != 0 {
		dq = dp
		goto a7
	}
	dr = 0
	goto a8
J:
	W = 0
	dz = *(*int32)(unsafe.Add(a, _consts[20]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+3836)))
	dB = dA + 4
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ba = g + -8
	*(*int32)(unsafe.Add(a, uint32(dC))) = ba
	dD = g + -4
	ho = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC | ho&3
	dE = g + 20
	*(*int32)(unsafe.Add(a, uint32(dE))) = W
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	dF = dz + 3824
	hp = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = hp + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dA
	*(*int32)(unsafe.Add(a, uint32(dB))) = ba
	hq = Fn524(m, l, g+16, 284)
	a = m.M
	if !(hq <= -1) {
		d = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		d = W
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		d = W
		goto n
	}
	Fn2323(m, g)
	a = m.M
	d = W
	goto n
A:
	Fn2323(m, gu)
	a = m.M
	k = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	C = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if C < 2 {
		D = C
		goto l
	}
	eD = C + -1
	eE = 3
	eF = eD & eE
	eG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if uint32(C+-2) < uint32(eE) {
		eQ = L
		eR = 1
		goto a9
	}
	eH = 0
	eI = L
	aj = eH
	bm = eH
ba:
	ak = n + aj
	bn = 4
	al = eG + aj
	hV = *(*int32)(unsafe.Add(a, uint32(al)))
	eJ = hV * eI
	*(*int32)(unsafe.Add(a, uint32(ak+bn))) = eJ
	eK = 8
	hW = *(*int32)(unsafe.Add(a, uint32(al+bn)))
	eL = hW * eJ
	*(*int32)(unsafe.Add(a, uint32(ak+eK))) = eL
	eM = 12
	hX = *(*int32)(unsafe.Add(a, uint32(al+eK)))
	eN = hX * eL
	*(*int32)(unsafe.Add(a, uint32(ak+eM))) = eN
	eO = 16
	hY = *(*int32)(unsafe.Add(a, uint32(al+eM)))
	bo = hY * eN
	*(*int32)(unsafe.Add(a, uint32(ak+eO))) = bo
	eP = bm + bn
	if eD&-4 != eP {
		eI = bo
		aj = aj + eO
		bm = eP
		goto ba
	}
	if eF == 0 {
		D = C
		goto l
	}
	eQ = bo
	eR = bm + 5
a9:
	eS = eR << 2
	eT = eQ
	bp = n + eS
	bq = eS + eG + -4
	eU = eF
bb:
	hZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	eV = hZ * eT
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV
	eW = 4
	eX = eU + -1
	if eX != 0 {
		eT = eV
		bp = bp + eW
		bq = bq + eW
		eU = eX
		goto bb
	}
	D = C
	goto l
N:
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = Fn1228(m, hT)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		k = X
		goto e
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC == 0 {
		gu = d
		goto A
	}
	k = X
	goto e
m:
	dU = K - j
	goto M
k:
	dL = B + -5
	dM = B + -4
bc:
	dN = 4
	dO = dL + dN
	bc = dM + dN
	dP = *(*int32)(unsafe.Add(a, uint32(bc)))
	dQ = -2139062144
	if (16843008-dP|dP)&dQ == dQ {
		dL = dO
		dM = bc
		goto bc
	}
	dR = dO
	bd = bc
bd:
	dS = 1
	dT = dR + dS
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hv != 0 {
		dR = dT
		bd = bd + dS
		goto bd
	}
	K = dT
	goto m
L:
	Y = j + 1
	if Y&3 == 0 {
		B = Y
		goto k
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if hs == 0 {
		K = Y
		goto m
	}
	Z = j + 2
	if Z&3 == 0 {
		B = Z
		goto k
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ht == 0 {
		K = Z
		goto m
	}
	dK = 3
	aa = j + dK
	if aa&dK == 0 {
		B = aa
		goto k
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if hu == 0 {
		K = aa
		goto m
	}
	bb = j + 4
	if bb&3 != 0 {
		K = bb
		goto m
	}
	B = bb
	goto k
P:
	d8 = d7
	goto Q
aa:
	h0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if h1 == 1 {
		goto be
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n)))
	h3 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if h2 != h3 {
		at = 0
		goto r
	}
be:
	at = 6
	goto r
ab:
	ap = 1
	ij = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ij == 0 {
		h = ap
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if bB == 0 {
		h = ap
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if N+-1 < 0 {
		h = ap
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+56)))
	fp = N<<2 + -4
	fq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bC = fq
	bD = fo + fp
	bE = bB + fp
	fr = N
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fs < 2 {
		goto bg
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bE)))
	if ik != bC {
		goto bh
	}
bg:
	ft = -4
	fu = fr + -1
	if 0 < fu {
		bC = fs * bC
		bD = bD + ft
		bE = bE + ft
		fr = fu
		goto bf
	}
	h = ap
	goto a
ad:
	h9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h9 != 0 {
		goto bi
	}
	t = 1
	goto g
ac:
	an = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h5 == 0 {
		h = an
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if eZ == 0 {
		h = an
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if br+-1 < 0 {
		h = an
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	e0 = br<<2 + -4
	h7 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bs = h7
	bt = h6 + e0
	bu = eZ + e0
	e1 = br
bj:
	e2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if e2 < 2 {
		goto bk
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if h8 != bs {
		t = 0
		goto g
	}
bk:
	e3 = -4
	e4 = e1 + -1
	if 0 < e4 {
		bs = e2 * bs
		bt = bt + e3
		bu = bu + e3
		e1 = e4
		goto bj
	}
	h = an
	goto a
bi:
	E = *(*int32)(unsafe.Add(a, uint32(b+48)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if e5 != 0 {
		goto bl
	}
	if E < 2 {
		h = 1
		goto a
	}
	e6 = E & 3
	e7 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	e8 = 0
	if uint32(E) < 4 {
		fd = e8
		fe = e8
		goto bm
	}
	e9 = 0
	F = e7
	fa = e9
	fb = e9
bn:
	ia = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = 1
	fc = 4
	ib = *(*int32)(unsafe.Add(a, uint32(F+fc)))
	ic = *(*int32)(unsafe.Add(a, uint32(F+8)))
	id = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bv = fa + base.B2i32(ao < ia) + base.B2i32(ao < ib) + base.B2i32(ao < ic) + base.B2i32(ao < id)
	bw = fb + fc
	if E&2147483644 != bw {
		F = F + 16
		fa = bv
		fb = bw
		goto bn
	}
	if e6 == 0 {
		fj = bv
		goto bo
	}
	fd = bv
	fe = bw
bm:
	bx = e7 + fe<<2
	ff = e6
	fg = fd
bp:
	ie = *(*int32)(unsafe.Add(a, uint32(bx)))
	fh = fg + base.B2i32(1 < ie)
	fi = ff + -1
	if fi != 0 {
		bx = bx + 4
		ff = fi
		fg = fh
		goto bp
	}
	fj = fh
bo:
	t = base.B2i32(fj < 2)
	goto g
bl:
	if !(1 <= E) {
		t = 1
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ih = *(*int32)(unsafe.Add(a, uint32(b+40)))
	by = ih
	bz = ig
	bA = e5
	fk = E
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if fl < 2 {
		goto br
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ii != by {
		h = am
		goto a
	}
br:
	fm = 4
	fn = fk + -1
	if fn != 0 {
		by = fl * by
		bz = bz + fm
		bA = bA + fm
		fk = fn
		goto bq
	}
	t = 1
	goto g
bh:
	bF = 1
	if N < bF {
		h = bF
		goto a
	}
	bG = bB
	fv = N
	bH = fo
	bI = fq
bs:
	fw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if fw < 2 {
		goto B
	}
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if il == bI {
		goto B
	}
	t = 0
	goto g
bt:
	h = bF
	goto a
B:
	fx = 4
	fy = fv + -1
	if fy != 0 {
		bG = bG + fx
		fv = fy
		bH = bH + fx
		bI = fw * bI
		goto bs
	}
	goto bt
ae:
	bJ = 2
	goto af
ag:
	as = 1
	iA = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if iA == 0 {
		i = as
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if bV == 0 {
		i = as
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if O+-1 < 0 {
		i = as
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b+56)))
	fZ = O<<2 + -4
	f0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bW = f0
	bX = fY + fZ
	bY = bV + fZ
	f1 = O
bu:
	f2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if f2 < 2 {
		goto bv
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if iB != bW {
		goto bw
	}
bv:
	f3 = -4
	f4 = f1 + -1
	if 0 < f4 {
		bW = f2 * bW
		bX = bX + f3
		bY = bY + f3
		f1 = f4
		goto bu
	}
	i = as
	goto b
ai:
	ir = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ir != 0 {
		goto bx
	}
	u = 1
	goto h
ah:
	aq = 1
	in = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if in == 0 {
		i = aq
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if fz == 0 {
		i = aq
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bL+-1 < 0 {
		i = aq
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(b+56)))
	fA = bL<<2 + -4
	ip = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bM = ip
	bN = io + fA
	bO = fz + fA
	fB = bL
by:
	fC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fC < 2 {
		goto bz
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if iq != bM {
		u = 0
		goto h
	}
bz:
	fD = -4
	fE = fB + -1
	if 0 < fE {
		bM = fC * bM
		bN = bN + fD
		bO = bO + fD
		fB = fE
		goto by
	}
	i = aq
	goto b
bx:
	G = *(*int32)(unsafe.Add(a, uint32(b+48)))
	fF = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if fF != 0 {
		goto bA
	}
	if G < 2 {
		i = 1
		goto b
	}
	fG = G & 3
	fH = *(*int32)(unsafe.Add(a, uint32(b+56)))
	fI = 0
	if uint32(G) < 4 {
		fN = fI
		fO = fI
		goto bB
	}
	fJ = 0
	H = fH
	fK = fJ
	fL = fJ
bC:
	is = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = 1
	fM = 4
	it = *(*int32)(unsafe.Add(a, uint32(H+fM)))
	iu = *(*int32)(unsafe.Add(a, uint32(H+8)))
	iv = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bP = fK + base.B2i32(ar < is) + base.B2i32(ar < it) + base.B2i32(ar < iu) + base.B2i32(ar < iv)
	bQ = fL + fM
	if G&2147483644 != bQ {
		H = H + 16
		fK = bP
		fL = bQ
		goto bC
	}
	if fG == 0 {
		fT = bP
		goto bD
	}
	fN = bP
	fO = bQ
bB:
	bR = fH + fO<<2
	fP = fG
	fQ = fN
bE:
	iw = *(*int32)(unsafe.Add(a, uint32(bR)))
	fR = fQ + base.B2i32(1 < iw)
	fS = fP + -1
	if fS != 0 {
		bR = bR + 4
		fP = fS
		fQ = fR
		goto bE
	}
	fT = fR
bD:
	u = base.B2i32(fT < 2)
	goto h
bA:
	if !(1 <= G) {
		u = 1
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+56)))
	iy = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bS = iy
	bT = ix
	bU = fF
	fU = G
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if fV < 2 {
		goto bG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if iz != bS {
		i = bK
		goto b
	}
bG:
	fW = 4
	fX = fU + -1
	if fX != 0 {
		bS = fV * bS
		bT = bT + fW
		bU = bU + fW
		fU = fX
		goto bF
	}
	u = 1
	goto h
bw:
	bZ = 1
	if O < bZ {
		i = bZ
		goto b
	}
	b0 = bV
	f5 = O
	b1 = fY
	b2 = f0
bH:
	f6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if f6 < 2 {
		goto C
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iC == b2 {
		goto C
	}
	u = 0
	goto h
bI:
	i = bZ
	goto b
C:
	f7 = 4
	f8 = f5 + -1
	if f8 != 0 {
		b0 = b0 + f7
		f5 = f8
		b1 = b1 + f7
		b2 = f6 * b2
		goto bH
	}
	goto bI
aj:
	f9 = bJ | 4
	goto ak
al:
	ga = 16
	goto am
at:
	gr = 0
	gs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gs {
		k = gr
		goto e
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	if gt != 0 {
		k = gr
		goto e
	}
	gu = b
	goto A
ar:
	i2 = Fn4493(m)
	a = m.M
	b8 = -1
	goto x
o:
	i1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, i1, 16818274)
	a = m.M
	b8 = -1
	goto x
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dz, b, ae, af, dA, a5, dB, a6, ag, dC, dD, a7, dE, a8, dF, a9 int32
	var dG, ba, N, bb, bc, ah, bd, dH, be, dI, bf, dJ, dK, bg, dL, O int32
	var dM, P, Q, bh, g, dN, dO, bi, bj, bk, dP, bl, ai, aj, dQ, h int32
	var ak, dR, dS, dT, bm, bn, p, dU, bo, bp, dV, bq, dW, br, bs, dX int32
	var bt, bu, bv, dY, B, bw, bx, by, R, S, al, bz, am, dZ, an, d0 int32
	var bA, d1, bB, ao, ap, bC, bD, d2, d3, aq, ar, bE, bF, bG, bH, bI int32
	var i, as, d4, d5, bJ, d6, d7, C, T, bK, bL, bM, at, bN, bO, bP int32
	var q, bQ, bR, U, bS, d8, d9, bT, ea, bU, eb, bV, ec, bW, V, bX int32
	var bY, au, bZ, b0, d, av, aw, ax, ed, j, ay, ee, ef, eg, b1, b2 int32
	var r, eh, b3, b4, ei, b5, ej, b6, b7, ek, b8, b9, ca, el, D, cb int32
	var cc, cd, W, X, az, s, em, en, ce, cf, eo, ep, eq, aA, aB, aC int32
	var er, k, aD, es, et, eu, cg, ch, t, ev, ci, cj, ew, ck, ex, cl int32
	var cm, ey, cn, co, cp, ez, E, cq, cr, cs, Y, Z, aE, aF, ct, cu int32
	var aG, eA, eB, eC, aH, cv, cw, cx, eD, f, cy, eE, cz, aI, cA, cB int32
	var cC, F, eF, eG, aJ, cD, cE, l, e, aK, cF, eH, cG, G, aa, eI int32
	var cH, cI, cJ, cK, aL, eJ, H, eK, eL, cL, cM, eM, u, v, aM, ab int32
	var eN, cN, eO, eP, cO, cP, eQ, cQ, ac, ad, cR, aN, aO, cS, cT, cU int32
	var aP, cV, eR, cW, aQ, aR, cX, cY, cZ, aS, aT, c0, c1, c2, aU, c3 int32
	var eS, c4, aV, aW, c5, w, I, eT, x, aX, eU, eV, eW, eX, c6, c7 int32
	var y, eY, c8, eZ, c9, aY, da, db, e0, n, o, dc, dd, de, df, dg int32
	var e1, e2, J, dh, di, dj, e3, K, dk, e4, aZ, a0, dl, dm, z, e5 int32
	var e6, e7, e8, dn, do, e9, fa, dp, fb, L, dq, fc, a1, a2, dr, ds int32
	var A, fd, fe, ff, fg, fh, fi, dt, du, a3, dv, dw, a4, dx, dy, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dM, dX, ek, eq, ey, eC, eK, eZ, e2, e7, e9, fa, ff, fi
	dz = m.G0
	b = dz - 160
	m.G0 = b
	ae = Fn2343(m, l0, l1, 0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	if ae != 0 {
		am = ae
		goto F
	}
	if l2 != 1 {
		goto Y
	}
	af = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(dA+88)))
	if a5 == af {
		a6 = af
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = dB
Z:
	if a6 == 0 {
		goto G
	}
	c = af
a:
	m.G0 = b + 160
	return c
aa:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bI = 19700568
	i = b + 148
	as = Fn1954(m, bH, bI, i)
	a = m.M
	if as < 1 {
		q = as
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	if d5 != 19608144 {
		q = as
		goto c
	}
	bJ = Fn5331(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	d7 = Fn1676(m, bJ, d6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if d7 == 0 {
		goto ab
	}
	T = 0
	if C == T {
		q = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		q = T
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		q = T
		goto c
	}
	Fn2323(m, C)
	a = m.M
	bQ = 0
ac:
	if bQ < 0 {
		c = bG
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bR == 0 {
		goto ad
	}
	U = Fn903(m, bR, l1)
	a = m.M
	if l2 != 1 {
		goto d
	}
	if U != 0 {
		goto d
	}
	bS = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[21]))
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if bT == bS {
		bU = bS
		goto ae
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	bU = ea
ae:
	eb = Fn4470(m, bU, d8)
	a = m.M
	if eb == 0 {
		goto d
	}
	bV = 0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = ec + 88
	V = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	if V == bV {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto d
	}
	Fn2323(m, V)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		c = U
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b0
	if b0 != 0 {
		c = U
		goto a
	}
	Fn2323(m, au)
	a = m.M
	c = U
	goto a
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if dZ != 19608144 {
		c = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if an != 0 {
		goto af
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ah = Fn4805(m, l0, l1, l2, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	if ah != 0 {
		c = ah
		goto a
	}
	bd = 0
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if be == bd {
		bf = bd
		goto ag
	}
	dI = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = dI
ag:
	if bf == 0 {
		goto ah
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = dJ
	goto a
Y:
	ag = 0
	dC = *(*int32)(unsafe.Add(a, _consts[21]))
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*int32)(unsafe.Add(a, uint32(dD+88)))
	if a7 == ag {
		a8 = ag
		goto ai
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = dE
ai:
	dF = Fn4470(m, a8, dC)
	a = m.M
	if dF == 0 {
		c = ag
		goto a
	}
	a9 = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = dG + 88
	N = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if N == a9 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto k
	}
	Fn2323(m, N)
	a = m.M
k:
	goto G
ah:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dK == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bg == 19619052 {
		goto l
	}
	dL = m.G0
	O = dL - 16
	m.G0 = O
	dM = Fn2868(m, bg, l1, O+12)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 1 {
		g = 0
		goto m
	}
	if P&1 != 0 {
		goto aj
	}
	g = P
m:
	m.G0 = O + 16
	if g == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+136)))
	bi = base.B2i32(dO == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		bl = bi
		goto ak
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bl = dP
ak:
	if bl == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = b + 156
	dQ = m.G0
	h = dQ - 16
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ak == 19614240 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dR&536870912 != 0 {
		goto n
	}
	dS = Fn2866(m, ak, 19614240)
	a = m.M
	if dS != 0 {
		goto n
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
I:
	m.G0 = h + 16
	if !(-1 < al) {
		c = 0
		goto a
	}
H:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bz == 0 {
		goto aa
	}
	am = bz
	goto F
aj:
	Q = P & -2
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		g = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
	g = Q
	goto m
n:
	dT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dT != 19646544 {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bm != -1 {
		bv = bm
		goto J
	}
al:
	bn = Fn2347(m, l1)
	a = m.M
	if bn != -1 {
		bv = bn
		goto J
	}
	p = Fn4477(m)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if dU == bo {
		goto am
	}
	Fn4456(m, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto I
J:
	dY = Fn1934(m, ai, l1, bv, h+12)
	a = m.M
	if dY != -3 {
		goto an
	}
	R = 0
	S = -1
p:
	*(*int32)(unsafe.Add(a, uint32(aj))) = R
	al = S
	goto I
am:
	bp = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bp != 19614240 {
		goto ao
	}
	br = 17017318
	bs = bo
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	dX = Fn4454(m, bs, br, h)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto o
	}
	Fn2323(m, p)
	a = m.M
	goto o
ao:
	dV = Fn2866(m, bp, 19614240)
	a = m.M
	if dV != 0 {
		goto aq
	}
	bq = 17017359
ar:
	dW = *(*int32)(unsafe.Add(a, _consts[4]))
	br = bq
	bs = dW
	goto ap
aq:
	bq = 17017318
	goto ar
an:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == 0 {
		bw = 0
		R = bw
		S = bw
		goto p
	}
	bx = 1
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		R = B
		S = bx
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = by + 1
	R = B
	S = bx
	goto p
af:
	if l2 == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bA = *(*int32)(unsafe.Add(a, uint32(an+836)))
	if bA != 0 {
		goto as
	}
	bB = 0
at:
	if bB == 0 {
		goto K
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		c = ao
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD
	if bD != 0 {
		c = ao
		goto a
	}
	Fn2323(m, ap)
	a = m.M
	c = ao
	goto a
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = Fn1684(m, an, d2, l1, d3)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bE {
		c = aq
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bF
	if bF != 0 {
		c = aq
		goto a
	}
	Fn2323(m, ar)
	a = m.M
	c = aq
	goto a
as:
	d1 = Fn2687(m, bA, d0)
	a = m.M
	bB = d1
	goto at
c:
	bQ = q
	goto ac
ab:
	bM = Fn1684(m, bJ, C, bI, bH)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bO
	if bO != 0 {
		goto L
	}
	Fn2323(m, at)
	a = m.M
L:
	if bM != 0 {
		goto au
	}
	bP = -1
av:
	q = bP
	goto c
au:
	bP = 1
	goto av
ad:
	if l2 == 1 {
		c = bG
		goto a
	}
	d = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = 19702160
	ax = b + 152
	ed = m.G0
	j = ed - 16
	m.G0 = j
	ay = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if ay == 19614240 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if ee&536870912 != 0 {
		goto q
	}
	ef = Fn2866(m, ay, 19614240)
	a = m.M
	if ef != 0 {
		goto q
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
M:
	m.G0 = j + 16
	if az < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s == 0 {
		goto aw
	}
	em = *(*int32)(unsafe.Add(a, uint32(s+4)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if en&16 != 0 {
		goto ax
	}
aw:
	if s == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto r
	}
	Fn2323(m, s)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[21]))
	eq = Fn4454(m, ep, 17029738, b)
	a = m.M
	c = eo
	goto a
q:
	eg = *(*int32)(unsafe.Add(a, _consts[22]))
	if eg != 19646544 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b1 != -1 {
		ca = b1
		goto N
	}
ay:
	b2 = Fn2347(m, aw)
	a = m.M
	if b2 != -1 {
		ca = b2
		goto N
	}
	r = Fn4477(m)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(r+4)))
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if eh == b3 {
		goto az
	}
	Fn4456(m, r)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
	goto M
N:
	el = Fn1934(m, av, aw, ca, j+12)
	a = m.M
	if el != -3 {
		goto aA
	}
	W = 0
	X = -1
t:
	*(*int32)(unsafe.Add(a, uint32(ax))) = W
	az = X
	goto M
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if b4 != 19614240 {
		goto aB
	}
	b6 = 17017318
	b7 = b3
aC:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	ek = Fn4454(m, b7, b6, j)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto s
	}
	Fn2323(m, r)
	a = m.M
	goto s
aB:
	ei = Fn2866(m, b4, 19614240)
	a = m.M
	if ei != 0 {
		goto aD
	}
	b5 = 17017359
aE:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	b6 = b5
	b7 = ej
	goto aC
aD:
	b5 = 17017318
	goto aE
aA:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == 0 {
		cb = 0
		W = cb
		X = cb
		goto t
	}
	cc = 1
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		W = D
		X = cc
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cd + 1
	W = D
	X = cc
	goto t
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = 19703684
	aC = b + 144
	er = m.G0
	k = er - 16
	m.G0 = k
	aD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aD == 19614240 {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if es&536870912 != 0 {
		goto u
	}
	et = Fn2866(m, aD, 19614240)
	a = m.M
	if et != 0 {
		goto u
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
O:
	m.G0 = k + 16
	if -1 < aE {
		goto aF
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ct = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ct {
		c = d
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu
	if cu != 0 {
		c = d
		goto a
	}
	Fn2323(m, aF)
	a = m.M
	c = d
	goto a
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG != 0 {
		goto aG
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	eB = *(*int32)(unsafe.Add(a, _consts[21]))
	eC = Fn4454(m, eB, 17029852, b+16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		c = d
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	if cw != 0 {
		c = d
		goto a
	}
	Fn2323(m, aH)
	a = m.M
	c = d
	goto a
u:
	eu = *(*int32)(unsafe.Add(a, _consts[24]))
	if eu != 19646544 {
		goto aH
	}
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	if cg != -1 {
		cp = cg
		goto P
	}
aH:
	ch = Fn2347(m, aB)
	a = m.M
	if ch != -1 {
		cp = ch
		goto P
	}
	t = Fn4477(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	if ev == ci {
		goto aI
	}
	Fn4456(m, t)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
	goto O
P:
	ez = Fn1934(m, aA, aB, cp, k+12)
	a = m.M
	if ez != -3 {
		goto aJ
	}
	Y = 0
	Z = -1
w:
	*(*int32)(unsafe.Add(a, uint32(aC))) = Y
	aE = Z
	goto O
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if cj != 19614240 {
		goto aK
	}
	cl = 17017318
	cm = ci
aL:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	ey = Fn4454(m, cm, cl, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto v
	}
	Fn2323(m, t)
	a = m.M
	goto v
aK:
	ew = Fn2866(m, cj, 19614240)
	a = m.M
	if ew != 0 {
		goto aM
	}
	ck = 17017359
aN:
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	cl = ck
	cm = ex
	goto aL
aM:
	ck = 17017318
	goto aN
aJ:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E == 0 {
		cq = 0
		Y = cq
		Z = cq
		goto w
	}
	cr = 1
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		Y = E
		Z = cr
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cs + 1
	Y = E
	Z = cr
	goto w
aG:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	eD = m.G0
	f = eD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cx
	cy = Fn2340(m, aG, 19713196, f+12)
	a = m.M
	if cy < 1 {
		l = cy
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = Fn2345(m, eE)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cA {
		goto Q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB
	if cB != 0 {
		goto Q
	}
	Fn2323(m, aI)
	a = m.M
Q:
	if cz < 1 {
		l = cz
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cC = Fn2340(m, aG, 19718204, f+8)
	a = m.M
	if cC < 1 {
		l = cC
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(F+4)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+87))))
	if eG&16 != 0 {
		goto aO
	}
	aJ = 0
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		l = aJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		l = aJ
		goto e
	}
	Fn2323(m, F)
	a = m.M
	l = aJ
e:
	m.G0 = f + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l < 0 {
		goto b
	}
	aK = 0
	if e == aK {
		aM = aK
		goto x
	}
	cF = Fn5356(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(cF+188)))
	if eH != 0 {
		aM = aK
		goto x
	}
	cG = 0
	G = Fn3334(m, e, cG)
	a = m.M
	if G != 0 {
		goto aP
	}
	ab = -1
aQ:
	if ab < 0 {
		goto b
	}
	if ab == 0 {
		goto y
	}
	eN = 0
	cN = b + 136
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(eP+3840)))
	if cO != 0 {
		goto aR
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP
	cQ = cP
aS:
	if cQ < 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ac == 0 {
		J = eN
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if ad == 19634640 {
		w = ac
		goto z
	}
	if ad == 19635216 {
		w = ac
		goto z
	}
	cR = 19634640
	aN = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if aN != 0 {
		goto aT
	}
	aO = ad
aU:
	if aO != cR {
		goto aV
	}
	aR = 1
S:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		w = cX
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	cZ = 19635216
	aS = *(*int32)(unsafe.Add(a, uint32(cY+172)))
	if aS != 0 {
		goto aW
	}
	aT = cY
aX:
	if aT != cZ {
		goto aY
	}
	aW = 1
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW == 0 {
		J = c5
		goto R
	}
	w = c5
z:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eT = m.G0
	x = eT - 16
	m.G0 = x
	aX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if aX == 19634640 {
		goto h
	}
	if aX == 19635216 {
		goto h
	}
	eU = Fn2866(m, aX, 19634640)
	a = m.M
	if eU != 0 {
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w+4)))
	eW = Fn2866(m, eV, 19635216)
	a = m.M
	if eW != 0 {
		goto h
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	n = -1
f:
	m.G0 = x + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if -1 < n {
		goto aZ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	if e == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto A
	}
	Fn2323(m, e)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dw
	if dw != 0 {
		goto U
	}
	Fn2323(m, a3)
	a = m.M
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dx {
		c = d
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dy
	if dy != 0 {
		c = d
		goto a
	}
	Fn2323(m, a4)
	a = m.M
	c = d
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = F
	l = 1
	goto e
x:
	ab = aM
	goto aQ
aP:
	aa = Fn9558(m, G, 47)
	a = m.M
	if aa != 0 {
		goto a0
	}
	u = cG
	v = 0
g:
	Fn2582(m, G)
	a = m.M
	Fn2582(m, v)
	a = m.M
	aM = u
	goto x
a0:
	eI = Fn9553(m, aa+4, 17088140)
	a = m.M
	if eI != 0 {
		cJ = aa
		goto V
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	cI = Fn9558(m, G, 47)
	a = m.M
	if cI != 0 {
		cJ = cI
		goto V
	}
	u = cH
	v = 0
	goto g
V:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	aL = *(*int32)(unsafe.Add(a, uint32(cF+288)))
	if aL == 0 {
		u = cK
		v = 0
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eJ != 0 {
		cL = 0
		cM = aL
		goto W
	}
	H = Fn2579(m, 16384)
	a = m.M
	if H != 0 {
		goto a1
	}
	eK = Fn4493(m)
	a = m.M
	u = -1
	v = 0
	goto g
a2:
	u = 0
	v = H
	goto g
W:
	eM = Fn9553(m, cM, G)
	a = m.M
	u = base.B2i32(eM == 0)
	v = cL
	goto g
a1:
	eL = Fn5849(m, H, 4096)
	a = m.M
	if eL == 0 {
		goto a2
	}
	cL = H
	cM = H
	goto W
y:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e3 = m.G0
	K = e3 - 16
	m.G0 = K
	if dj != 0 {
		goto a3
	}
	z = 0
i:
	m.G0 = K + 16
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto a4
	}
	if ab == 0 {
		goto a5
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	e6 = *(*int32)(unsafe.Add(a, _consts[21]))
	e7 = Fn4454(m, e6, 17004801, b+96)
	a = m.M
	goto b
aR:
	eQ = Fn2030(m, cO, 16820089, cN)
	a = m.M
	cQ = eQ
	goto aS
R:
	if J == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto B
	}
	Fn2323(m, J)
	a = m.M
B:
	goto y
C:
	aR = aQ
	goto S
aT:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if cU < 1 {
		aQ = cT
		goto C
	}
	aP = aN + 16
	cV = cU
a6:
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eR == cR {
		goto a7
	}
	cW = cV + -1
	if cW == 0 {
		aQ = cT
		goto C
	}
	aP = aP + 4
	cV = cW
	goto a6
a8:
	aQ = 0
	goto C
aV:
	cS = *(*int32)(unsafe.Add(a, uint32(aO+128)))
	if cS != 0 {
		aO = cS
		goto aU
	}
	goto a8
a7:
	aR = 1
	goto S
D:
	aW = aV
	goto T
aW:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if c2 < 1 {
		aV = c1
		goto D
	}
	aU = aS + 16
	c3 = c2
a9:
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eS == cZ {
		goto ba
	}
	c4 = c3 + -1
	if c4 == 0 {
		aV = c1
		goto D
	}
	aU = aU + 4
	c3 = c4
	goto a9
bb:
	aV = 0
	goto D
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aT+128)))
	if c0 != 0 {
		aT = c0
		goto aX
	}
	goto bb
ba:
	aW = 1
	goto T
h:
	eX = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eX != 19646544 {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if c6 != -1 {
		db = c6
		goto X
	}
bc:
	c7 = Fn2347(m, I)
	a = m.M
	if c7 != -1 {
		db = c7
		goto X
	}
	y = Fn4477(m)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(y+4)))
	c8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if eY == c8 {
		goto bd
	}
	Fn4456(m, y)
	a = m.M
	n = -1
	goto f
X:
	e0 = Fn2663(m, w, I, db, x+12)
	a = m.M
	n = e0
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	eZ = Fn4454(m, c8, 17017394, x)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		n = -1
		goto f
	}
	aY = -1
	da = c9 + aY
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		n = aY
		goto f
	}
	Fn2323(m, y)
	a = m.M
	n = aY
	goto f
aZ:
	if o == 0 {
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto E
	}
	Fn2323(m, o)
	a = m.M
E:
	if n == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	e1 = *(*int32)(unsafe.Add(a, _consts[21]))
	e2 = Fn4454(m, e1, 17012652, b+112)
	a = m.M
	goto b
a3:
	dk = Fn2340(m, dj, 19705108, K+12)
	a = m.M
	if dk < 1 {
		z = dk
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aZ = Fn2345(m, e4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		z = aZ
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dm
	if dm != 0 {
		z = aZ
		goto i
	}
	Fn2323(m, a0)
	a = m.M
	z = aZ
	goto i
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fb = m.G0
	L = fb - 16
	m.G0 = L
	if dp != 0 {
		goto be
	}
	A = 0
j:
	m.G0 = L + 16
	if A < 1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	fd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fd
	fe = *(*int32)(unsafe.Add(a, _consts[21]))
	ff = Fn4454(m, fe, 17004605, b+32)
	a = m.M
	goto b
a5:
	e8 = 0
	dn = *(*int32)(unsafe.Add(a, _consts[21]))
	do = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if e != e8 {
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
		e9 = Fn4454(m, dn, 17004405, b+80)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	fa = Fn4454(m, dn, 17004510, b+64)
	a = m.M
	goto b
bf:
	if A != 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	fh = *(*int32)(unsafe.Add(a, _consts[21]))
	fi = Fn4454(m, fh, 17029852, b+48)
	a = m.M
	goto b
be:
	dq = Fn2340(m, dp, 19705816, L+12)
	a = m.M
	if dq < 1 {
		A = dq
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a1 = Fn597(m, fc, l1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		A = a1
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		A = a1
		goto j
	}
	Fn2323(m, a2)
	a = m.M
	A = a1
	goto j
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, g, be, d, c, bf, bg, bh, ab, H, ac, ad, bi, ae, bj, bk int32
	var af, ag, l, ah, bl, ai, aj, bm, I, n, ak, J, bn, al, bo, bp int32
	var K, o, am, bq, an, br, ao, h, i, bs, bt, k, ap, L, bu, bv int32
	var bw, bx, by, j, bz, bA, bB, bC, N, aq, ar, as, bD, e, at, au int32
	var bE, O, bF, bG, bH, P, p, av, bI, aw, q, ax, bJ, ay, bK, az int32
	var Q, R, aA, bL, bM, aB, S, r, bN, bO, aC, s, aD, T, bP, aE int32
	var U, t, bQ, bR, aF, aG, aH, aI, aJ, aK, aL, aM, u, aN, V, bS int32
	var aO, v, aP, W, bT, aQ, aR, w, x, aS, aT, bU, aU, y, aV, aW int32
	var z, bV, aX, A, B, aY, aZ, bW, a0, C, a1, X, bX, a2, Y, D int32
	var a3, bY, a4, E, a5, bZ, a6, b0, F, a7, Z, b1, a8, b2, b3, b4 int32
	var b5, b6, b7, b8, f, b9, ca, cb, cc, cd, ce, a9, ba, G, bb, aa int32
	var cf, bc, b int32
	_, _ = bx, b5
	bd = m.G0
	g = bd - 16
	m.G0 = g
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = be & -2
	c = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if bf&2 == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	bh = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ab = bh + -1
	H = bg + ab*28
	ac = H + 91548
	if 10 < uint32(ab) {
		goto y
	}
	ad = H + 97240
z:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	if bi == c {
		goto A
	}
	ae = ad
B:
	bj = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	af = bj
C:
	if af != 0 {
		goto g
	}
	ag = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if l&4096 != 0 {
		I = ag
		goto h
	}
	if l&512 != 0 {
		ai = l
		goto D
	}
	ah = c + 84
	*(*int32)(unsafe.Add(a, uint32(ah))) = l | 256
	Fn2388(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bl
D:
	if ai&4096 != 0 {
		I = ag
		goto h
	}
	aj = 1
	bm = Fn2917(m, c, aj, aj)
	a = m.M
	I = bm
h:
	if -1 < I {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	if n&ak != 0 {
		b = -1
		goto a
	}
	J = -1
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	al = bn + J
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		b = J
		goto a
	}
	Fn2323(m, n)
	a = m.M
	b = J
a:
	m.G0 = g + 16
	return b
g:
	bo = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if bo != 132 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bp == 19646544 {
		goto F
	}
E:
	K = Fn2349(m, d, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if o&am != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	Fn2323(m, o)
	a = m.M
i:
	if K != 0 {
		goto G
	}
	b = -1
	goto a
x:
	bk = *(*int32)(unsafe.Add(a, uint32(c+132)))
	af = bk
	goto C
y:
	ad = ac
	goto z
A:
	ae = ac
	goto B
F:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	h = *(*int32)(unsafe.Add(a, uint32(c+192)))
	i = ao + (h^int32(uint32(l2)>>3))&4095*12
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if bs != h {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if bt != l2 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if k != 0 {
		goto H
	}
	L = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
l:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = bD & -2
	if e == 0 {
		goto m
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(au+86))))
	if bE&2 != 0 {
		Q = at
		R = at
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(au+136)))
	if O == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+140)))
	if base.B2i32(bG != 0) == 0 {
		az = O
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, d, bH)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	if p&av != 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto p
	}
	Fn2323(m, p)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	if q&ax != 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	Fn2323(m, q)
	a = m.M
q:
	if P != 0 {
		goto I
	}
	b = -1
	goto a
G:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < br) | K
	b = 0
	goto a
j:
	if h != 0 {
		j = h
		goto c
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+206))))
	if 999 < uint32(bu) {
		j = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bv != 19646544 {
		j = h
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 100 < bw {
		j = h
		goto c
	}
	bx = Fn2851(m, ao, c)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c+192)))
	j = by
c:
	bz = Fn2871(m, c, l2, l3)
	a = m.M
	if -1 < bz {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto l
H:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(ap < 1073741824) {
		L = k | 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
	L = k
	goto k
J:
	if j == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bA != 19646544 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 100 < bB {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = bC & -2
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = l2
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	if as != 0 {
		goto b
	}
	Fn2323(m, N)
	a = m.M
b:
	goto l
n:
	aA = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if aA&4 == 0 {
		aB = aA
		goto L
	}
	bL = Fn2063(m, d, l2, g+12)
	a = m.M
	if bL != 0 {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+84)))
	aB = bM
L:
	if aB&16 == 0 {
		goto N
	}
	aJ = d + -12
O:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto d
	}
	aL = -1
	aM = Fn1936(m, aK, l2, l3)
	a = m.M
	if aL < aM {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	if u&aN != 0 {
		b = aL
		goto a
	}
	V = -1
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = bS + V
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		b = V
		goto a
	}
	Fn2323(m, u)
	a = m.M
	b = V
	goto a
o:
	Q = az
	R = 1
	goto n
m:
	az = 0
	goto o
I:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < bK) | P
	b = 0
	goto a
r:
	if Q == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 19606084 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS < 1073741824 {
		goto S
	}
	aT = w | 1
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aT
	if x&1 != 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto s
	}
	Fn2323(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV < 1073741824 {
		goto U
	}
	aW = c | 1
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	z = 1
	if y&z != 0 {
		b = z
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		b = z
		goto a
	}
	Fn2323(m, y)
	a = m.M
	b = z
	goto a
d:
	if R != 0 {
		goto r
	}
	b = 1
	goto a
N:
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = *(*int32)(unsafe.Add(a, uint32(U+144)))
	if t == 0 {
		goto d
	}
	if -1 < t {
		aH = t
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(U+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = aF >> 31
	aH = (bQ+bR*(aF^aG-aG)+3)&-4 + t
W:
	aI = d + aH
	if aI == 0 {
		goto d
	}
	aJ = aI
	goto O
M:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < bN) | S
	if r&1 != 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto t
	}
	Fn2323(m, r)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	T = 0
	if s&aD != 0 {
		b = T
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		b = T
		goto a
	}
	Fn2323(m, s)
	a = m.M
	b = T
	goto a
P:
	if aM == 0 {
		goto X
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	W = 0
	if v&aP != 0 {
		b = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		b = W
		goto a
	}
	Fn2323(m, v)
	a = m.M
	b = W
	goto a
X:
	if R != 0 {
		goto r
	}
	b = 1
	goto a
Q:
	if e == 0 {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Z = 0
	if F&a7 != 0 {
		b = Z
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	a8 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		b = Z
		goto a
	}
	Fn2323(m, F)
	a = m.M
	b = Z
	goto a
R:
	if aR != 19606500 {
		goto Z
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if aY < 1073741824 {
		goto aa
	}
	aZ = A | 1
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aZ
	if B&1 != 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto u
	}
	Fn2323(m, B)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	X = 0
	if C&a1 != 0 {
		b = X
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		b = X
		goto a
	}
	Fn2323(m, C)
	a = m.M
	b = X
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	aT = w
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	aW = c
	goto V
Z:
	Y = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = a3
	if D&a3 != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto v
	}
	Fn2323(m, D)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	if E&a5 != 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto w
	}
	Fn2323(m, E)
	a = m.M
w:
	if Y != 0 {
		goto ac
	}
	b = -1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	aZ = A
	goto ab
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < b0) | Y
	b = 0
	goto a
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[21]))
	b5 = Fn4454(m, b4, 17029700, g)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[21]))
	b7 = Fn4474(m, b6)
	a = m.M
	if b7 == b3 {
		goto e
	}
	b8 = 0
	f = Fn4477(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = Fn4470(m, f, b9)
	a = m.M
	if ca == b8 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if cb != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if cc != 0 {
		goto f
	}
	cd = Fn2355(m, f, 19717060, l2)
	a = m.M
	if cd != 0 {
		goto ad
	}
	ce = Fn2355(m, f, 19717656, d)
	a = m.M
	if ce == 0 {
		goto f
	}
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	if G&bb == 0 {
		goto af
	}
	b = -1
	goto a
e:
	goto ae
f:
	Fn4456(m, f)
	a = m.M
	goto e
af:
	aa = -1
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = cf + aa
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		b = aa
		goto a
	}
	Fn2323(m, G)
	a = m.M
	b = aa
	goto a
}
func Fn2494(m *base.Module) int32 {
	a := m.M
	var a4, a5, c, O, P, a6, Q, a7, a8, a9, x, R, S, T, U, V int32
	var ba, y, z, W, X, Y, Z, aa, bb, A, B, ab, ac, ad, ae, af int32
	var bc, ag, bd, be, bf, bg, ah, bh, bi, bj, ai, bk, bl, bm, aj, bn int32
	var bo, bp, ak, bq, br, bs, al, bt, bu, bv, am, bw, bx, by, an, bz int32
	var bA, bB, ao, bC, bD, bE, ap, bF, bG, bH, aq, bI, bJ, bK, ar, bL int32
	var bM, bN, as, bO, bP, bQ, at, bR, bS, bT, au, bU, bV, bW, av, bX int32
	var bY, bZ, aw, b0, b1, b2, ax, b3, b4, b5, ay, b6, b7, b8, az, b9 int32
	var ca, cb, aA, cc, cd, ce, aB, cf, cg, ch, aC, ci, cj, ck, aD, cl int32
	var cm, cn, aE, co, cp, cq, aF, cr, cs, ct, aG, cu, cv, cw, aH, cx int32
	var cy, cz, aI, cA, cB, cC, aJ, cD, cE, cF, aK, cG, cH, cI, aL, cJ int32
	var cK, cL, aM, aN, cM, f, aO, cN, d, cO, aP, C, aQ, cP, D, cQ int32
	var cR, cS, cT, cU, cV, j, aR, cW, aS, cX, g, aT, cY, e, cZ, aU int32
	var E, aV, c0, F, c1, c2, c3, c4, c5, c6, k, aW, c7, G, aX, aY int32
	var i, H, I, b, h, aZ, l int32
	var c8, c9, n, J, da, o, p, a0, db, dc, K, dd, q, r, a1, de int64
	var df, dg, s, L, dh, t, u, a2, di, dj, N, dk, v, w, a3, dl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bd, cQ, cR, cS, cT, cU, cV, c1, c2, c3, c4, c5, c6
	a4 = 0
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	P = base.B2i32(O != a4) & base.B2i32(O != 17089216)
	if P != 0 {
		goto b
	}
	a6 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if Q == a6 {
		goto g
	}
	if Q != 19624704 {
		goto h
	}
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a7 != 0 {
		goto i
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	*(*int32)(unsafe.Add(a, _consts[31])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	x = a9
j:
	if 0 < x {
		S = x
		goto k
	}
	Fn2448(m, 19624796)
	a = m.M
	R = 16
	*(*int32)(unsafe.Add(a, _consts[33])) = R
	S = R
k:
	T = (16 - S) << 2
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34]))) = V
	ba = *(*int32)(unsafe.Add(a, _consts[33]))
	y = ba + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = y
	if U == V {
		x = y
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = U
	z = y
l:
	if 0 < z {
		X = z
		goto m
	}
	Fn2448(m, 19624796)
	a = m.M
	W = 16
	*(*int32)(unsafe.Add(a, _consts[33])) = W
	X = W
m:
	Y = (16 - X) << 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34]))) = aa
	bb = *(*int32)(unsafe.Add(a, _consts[33]))
	A = bb + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	if Z == aa {
		z = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = Z
	B = A
n:
	if 0 < B {
		ac = B
		goto o
	}
	Fn2448(m, 19624796)
	a = m.M
	ab = 16
	*(*int32)(unsafe.Add(a, _consts[33])) = ab
	ac = ab
o:
	ad = (16 - ac) << 2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34]))) = af
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	ag = bc + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = ag
	if ae == af {
		B = ag
		goto n
	}
	bd = 0
	*(*int64)(unsafe.Add(a, _consts[36])) = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = ae
i:
	*(*int32)(unsafe.Add(a, _consts[30])) = 19624768
b:
	m.G0 = c + 16
	return P
h:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[38]))
	if bf == be {
		goto p
	}
	bg = 0
	ah = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = bg
	if ah != 0 {
		b = ah
		goto a
	}
p:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[39]))
	if bi == bh {
		goto q
	}
	bj = 0
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = bj
	if ai != 0 {
		b = ai
		goto a
	}
q:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[40]))
	if bl == bk {
		goto r
	}
	bm = 0
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bm
	if aj != 0 {
		b = aj
		goto a
	}
r:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[41]))
	if bo == bn {
		goto s
	}
	bp = 0
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bp
	if ak != 0 {
		b = ak
		goto a
	}
s:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	if br == bq {
		goto t
	}
	bs = 0
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = bs
	if al != 0 {
		b = al
		goto a
	}
t:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[43]))
	if bu == bt {
		goto u
	}
	bv = 0
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bv
	if am != 0 {
		b = am
		goto a
	}
u:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[44]))
	if bx == bw {
		goto v
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = by
	if an != 0 {
		b = an
		goto a
	}
v:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	if bA == bz {
		goto w
	}
	bB = 0
	ao = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bB
	if ao != 0 {
		b = ao
		goto a
	}
w:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	if bD == bC {
		goto x
	}
	bE = 0
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = bE
	if ap != 0 {
		b = ap
		goto a
	}
x:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	if bG == bF {
		goto y
	}
	bH = 0
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bH
	if aq != 0 {
		b = aq
		goto a
	}
y:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if bJ == bI {
		goto z
	}
	bK = 0
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bK
	if ar != 0 {
		b = ar
		goto a
	}
z:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[49]))
	if bM == bL {
		goto A
	}
	bN = 0
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = bN
	if as != 0 {
		b = as
		goto a
	}
A:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[50]))
	if bP == bO {
		goto B
	}
	bQ = 0
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bQ
	if at != 0 {
		b = at
		goto a
	}
B:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[51]))
	if bS == bR {
		goto C
	}
	bT = 0
	au = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bT
	if au != 0 {
		b = au
		goto a
	}
C:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[52]))
	if bV == bU {
		goto D
	}
	bW = 0
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = bW
	if av != 0 {
		b = av
		goto a
	}
D:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[53]))
	if bY == bX {
		goto E
	}
	bZ = 0
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bZ
	if aw != 0 {
		b = aw
		goto a
	}
E:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if b1 == b0 {
		goto F
	}
	b2 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = b2
	if ax != 0 {
		b = ax
		goto a
	}
F:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b4 == b3 {
		goto G
	}
	b5 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = b5
	if ay != 0 {
		b = ay
		goto a
	}
G:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b7 == b6 {
		goto H
	}
	b8 = 0
	az = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b8
	if az != 0 {
		b = az
		goto a
	}
H:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[57]))
	if ca == b9 {
		goto I
	}
	cb = 0
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cb
	if aA != 0 {
		b = aA
		goto a
	}
I:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[58]))
	if cd == cc {
		goto J
	}
	ce = 0
	aB = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = ce
	if aB != 0 {
		b = aB
		goto a
	}
J:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	if cg == cf {
		goto K
	}
	ch = 0
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = ch
	if aC != 0 {
		b = aC
		goto a
	}
K:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[60]))
	if cj == ci {
		goto L
	}
	ck = 0
	aD = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ck
	if aD != 0 {
		b = aD
		goto a
	}
L:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[61]))
	if cm == cl {
		goto M
	}
	cn = 0
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = cn
	if aE != 0 {
		b = aE
		goto a
	}
M:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[62]))
	if cp == co {
		goto N
	}
	cq = 0
	aF = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cq
	if aF != 0 {
		b = aF
		goto a
	}
N:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[63]))
	if cs == cr {
		goto O
	}
	ct = 0
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = ct
	if aG != 0 {
		b = aG
		goto a
	}
O:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[64]))
	if cv == cu {
		goto P
	}
	cw = 0
	aH = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cw
	if aH != 0 {
		b = aH
		goto a
	}
P:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[65]))
	if cy == cx {
		goto Q
	}
	cz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = cz
	if aI != 0 {
		b = aI
		goto a
	}
Q:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[66]))
	if cB == cA {
		goto R
	}
	cC = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = cC
	if aJ != 0 {
		b = aJ
		goto a
	}
R:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[67]))
	if cE == cD {
		goto S
	}
	cF = 0
	aK = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = cF
	if aK != 0 {
		b = aK
		goto a
	}
S:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[68]))
	if cH == cG {
		goto T
	}
	cI = 0
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = cI
	if aL != 0 {
		b = aL
		goto a
	}
T:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[69]))
	if cK == cJ {
		goto U
	}
	cL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = cL
	if aM != 0 {
		b = aM
		goto a
	}
U:
	aN = 0
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aN)
	if cM != 0 {
		goto V
	}
	f = 8192
W:
	aO = c + 12
	cN = m.G0
	d = cN - 32
	m.G0 = d
	if f != 0 {
		goto X
	}
	j = 0
c:
	m.G0 = d + 32
	if j == 0 {
		goto Y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cW == 0 {
		G = j
		aX = f
		aY = aR
		goto d
	}
	i = j
	H = f
	I = aR
e:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73]))) = i
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))) = base.I64_extend_i32_u(I)&255<<32 | 282574488338432
	h = i
Z:
	aZ = h + 1616
	base.MemoryCopy(m, aZ, int32(17090880), int32(4640))
	*(*int32)(unsafe.Add(a, uint32(h+2092))) = h + 2096
	*(*int32)(unsafe.Add(a, uint32(h+2088))) = 19927680
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h+1632))) = l
	*(*int32)(unsafe.Add(a, uint32(h+1628))) = h
	Fn2495(m, h, aZ, l, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	goto b
a:
	base.MemoryFill(m, b, int32(0), int32(6256))
	h = b
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 6280
	Fn2427(m, 48, 17037526, c)
	a = m.M
	goto b
d:
	base.MemoryFill(m, G, int32(0), int32(6280))
	i = G
	H = aX
	I = aY
	goto e
Y:
	aS = 0
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aS)
	if cX != 0 {
		goto ab
	}
	g = 8192
ac:
	aT = c + 14
	cY = m.G0
	e = cY - 32
	m.G0 = e
	if g != 0 {
		goto ad
	}
	k = 0
f:
	m.G0 = e + 32
	if k == 0 {
		goto aa
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if c7 != 0 {
		i = k
		H = g
		I = aW
		goto e
	}
	G = k
	aX = g
	aY = aW
	goto d
V:
	f = 65536
	goto W
X:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cO)
	aP = 1
	C = Fn2465(m, f, f, aP, f, f, c+13, aO, d+28)
	a = m.M
	if C == 0 {
		goto ae
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	Fn2466(m, 17038268, d)
	a = m.M
ae:
	cP = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, _consts[75])) = c8 + 1
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if D == cP {
		j = D
		goto c
	}
	cQ = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[76]))
	n = base.I64_extend_i32_u(f)
	J = c9 + n
	*(*int64)(unsafe.Add(a, _consts[76])) = J
	da = *(*int64)(unsafe.Add(a, _consts[77]))
	o = da
af:
	if J <= o {
		goto ag
	}
	cR = 0
	p = *(*int64)(unsafe.Add(a, _consts[77]))
	if p == o {
		goto ah
	}
	a0 = p
ai:
	*(*int64)(unsafe.Add(a, _consts[77])) = a0
	if p != o {
		o = p
		goto af
	}
ag:
	cS = 0
	db = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, _consts[78])) = db + n
	cT = 0
	dc = *(*int64)(unsafe.Add(a, _consts[79]))
	K = dc + n
	*(*int64)(unsafe.Add(a, _consts[79])) = K
	dd = *(*int64)(unsafe.Add(a, _consts[80]))
	q = dd
aj:
	if K <= q {
		goto ak
	}
	cU = 0
	r = *(*int64)(unsafe.Add(a, _consts[80]))
	if r == q {
		goto al
	}
	a1 = r
am:
	*(*int64)(unsafe.Add(a, _consts[80])) = a1
	if r != q {
		q = r
		goto aj
	}
ak:
	cV = 0
	de = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, _consts[81])) = de + n
	j = D
	goto c
ah:
	a0 = J
	goto ai
al:
	a1 = K
	goto am
ab:
	g = 65536
	goto ac
ad:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cZ)
	aU = 1
	E = Fn2465(m, g, g, aU, g, g, c+15, aT, e+28)
	a = m.M
	if E == 0 {
		goto an
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aV
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	Fn2466(m, 17038268, e)
	a = m.M
an:
	c0 = 0
	df = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, _consts[75])) = df + 1
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if F == c0 {
		k = F
		goto f
	}
	c1 = 0
	dg = *(*int64)(unsafe.Add(a, _consts[76]))
	s = base.I64_extend_i32_u(g)
	L = dg + s
	*(*int64)(unsafe.Add(a, _consts[76])) = L
	dh = *(*int64)(unsafe.Add(a, _consts[77]))
	t = dh
ao:
	if L <= t {
		goto ap
	}
	c2 = 0
	u = *(*int64)(unsafe.Add(a, _consts[77]))
	if u == t {
		goto aq
	}
	a2 = u
ar:
	*(*int64)(unsafe.Add(a, _consts[77])) = a2
	if u != t {
		t = u
		goto ao
	}
ap:
	c3 = 0
	di = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, _consts[78])) = di + s
	c4 = 0
	dj = *(*int64)(unsafe.Add(a, _consts[79]))
	N = dj + s
	*(*int64)(unsafe.Add(a, _consts[79])) = N
	dk = *(*int64)(unsafe.Add(a, _consts[80]))
	v = dk
as:
	if N <= v {
		goto at
	}
	c5 = 0
	w = *(*int64)(unsafe.Add(a, _consts[80]))
	if w == v {
		goto au
	}
	a3 = w
av:
	*(*int64)(unsafe.Add(a, _consts[80])) = a3
	if w != v {
		v = w
		goto as
	}
at:
	c6 = 0
	dl = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, _consts[81])) = dl + s
	k = F
	goto f
aq:
	a2 = L
	goto ar
au:
	a3 = N
	goto av
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aV, Q, A, D, aW, R, aX, E, aY, F, k, aZ, a0, S, T, g int32
	var U, a1, B, a2, a3, a4, a5, a6, V, W, a7, u, G, X, Y, H int32
	var v, C, b, w, c, I, Z, a8, aa, a9, ba, l, bb, bc, ab, ac int32
	var e, bd, n, ad, ae, J, af, ag, ah, ai, aj, ak, al, am, an, d int32
	var K, ao, be, ap, bf, bg, bh, aq, o, bi, bj, ar, as, f, bk, p int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF, aG, aH int32
	var L, i, j, N, aI, aJ, aK, aL, q, r, s, O, x, y, z, aM int32
	var aN, aO, aP, aQ, aR, P, aS, aT, aU, t int32
	_ = a5
	aV = m.G0
	Q = 16
	A = aV - Q
	m.G0 = A
	D = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if D != 19619644 {
		goto v
	}
	X = 19674576
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y <= 1073741823 {
		goto x
	}
	H = 19674560
y:
	v = l1
	C = X
	b = H
	w = H
	c = l1
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I != 19619644 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	d = w
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != 19619644 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	h = v
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		t = 0
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	L = 0
	if aH == L {
		aT = L
		aU = b
		goto k
	}
	t = L
e:
	m.G0 = A + 16
	return t
k:
	Fn2323(m, aU)
	a = m.M
	t = aT
	goto e
l:
	if y == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto f
	}
	Fn2323(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto g
	}
	Fn2323(m, z)
	a = m.M
g:
	aQ = -1
	if x == 0 {
		t = aQ
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		t = aQ
		goto e
	}
	P = -1
	aS = aR + P
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		t = P
		goto e
	}
	aT = P
	aU = x
	goto k
d:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	x = q
	y = r
	z = s
	goto l
v:
	aW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aW+48)))
	if R == 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R+132)))
	if aX != 0 {
		goto D
	}
C:
	E = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aY, 16920099)
	a = m.M
	q = E
	r = E
	s = E
	goto d
D:
	F = 0
	k = Fn509(m, D)
	a = m.M
	if k != 0 {
		goto E
	}
	g = 0
m:
	if g == 0 {
		U = 0
		q = U
		r = U
		s = F
		goto d
	}
	a1 = m.G0
	B = a1 - 16
	m.G0 = B
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = Fn4454(m, a4, 16954299, B)
	a = m.M
G:
	m.G0 = B + 16
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if V != 0 {
		goto H
	}
	W = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16851345)
	a = m.M
	q = W
	r = g
	s = W
	goto d
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aZ == 19610276 {
		g = k
		goto m
	}
	a0 = Fn1783(m, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto n
	}
	Fn2323(m, k)
	a = m.M
n:
	g = a0
	goto m
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 1 - a6&3
	goto G
H:
	if -1 < V {
		X = g
		goto w
	}
	u = Fn1784(m, -1)
	a = m.M
	if u == 0 {
		q = 0
		r = g
		s = F
		goto d
	}
	G = Fn547(m, l1, u)
	a = m.M
	if G != 0 {
		v = u
		C = g
		b = u
		w = G
		c = G
		goto z
	}
	q = u
	r = g
	s = F
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
	H = 19674560
	goto y
h:
	q = b
	r = C
	s = c
	goto d
c:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto o
	}
	Fn2323(m, j)
	a = m.M
o:
	if i == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	x = b
	y = C
	z = c
	goto l
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(a8+48)))
	if aa == 0 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa+132)))
	if a9 != 0 {
		goto J
	}
I:
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ba, 16920099)
	a = m.M
	goto h
J:
	l = Fn509(m, I)
	a = m.M
	if l != 0 {
		goto K
	}
	e = 0
p:
	if e == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bd&3 != 2 {
		goto L
	}
	n = Fn547(m, e, l1)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	if n == 0 {
		goto h
	}
	J = 0
	af = Fn2344(m, n, b, J)
	a = m.M
	if J <= af {
		goto M
	}
	i = J
	j = n
	goto c
K:
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb == 19610276 {
		e = l
		goto p
	}
	bc = Fn1783(m, l)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	e = bc
	goto p
L:
	aj = 0
	ak = Fn2344(m, e, c, 4)
	a = m.M
	if aj <= ak {
		goto N
	}
	i = aj
	j = e
	goto c
M:
	if af == 0 {
		d = n
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
O:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		d = b
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		d = b
		goto a
	}
	Fn2323(m, n)
	a = m.M
	d = b
	goto a
N:
	if ak == 0 {
		d = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		d = c
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		d = c
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = c
	goto a
B:
	be = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(be+48)))
	if ap == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap+132)))
	if bf != 0 {
		goto R
	}
Q:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bh, 16920099)
	a = m.M
	i = bg
	j = d
	goto c
R:
	aq = 0
	o = Fn509(m, K)
	a = m.M
	if o != 0 {
		goto S
	}
	f = 0
s:
	if f == 0 {
		i = aq
		j = d
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bk&3 != 2 {
		goto T
	}
	p = Fn547(m, f, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	Fn2323(m, f)
	a = m.M
t:
	if p == 0 {
		i = aq
		j = d
		goto c
	}
	av = 0
	aw = Fn2344(m, p, b, av)
	a = m.M
	if av <= aw {
		goto U
	}
	i = p
	j = d
	goto c
S:
	bi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bi == 19610276 {
		f = o
		goto s
	}
	bj = Fn1783(m, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto u
	}
	Fn2323(m, o)
	a = m.M
u:
	f = bj
	goto s
T:
	aA = Fn2344(m, f, c, 4)
	a = m.M
	if 0 <= aA {
		goto V
	}
	i = f
	j = d
	goto c
U:
	if aw == 0 {
		h = p
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
W:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		h = b
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		h = b
		goto b
	}
	Fn2323(m, p)
	a = m.M
	h = b
	goto b
V:
	if aA == 0 {
		h = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		h = c
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		h = c
		goto b
	}
	Fn2323(m, f)
	a = m.M
	h = c
	goto b
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, bu, bv, R, bw, bx, by, S, l, T, U, bz, bA, bB, V, A int32
	var W, X, bC, Y, Z, n, aa, ab, ac, o, ad, ae, af, ag, bD, ah int32
	var p, ai, aj, bE, ak, q, al, am, an, r, ao, ap, bF, bG, bH, aq int32
	var B, ar, as, bI, at, au, s, av, aw, ax, t, ay, az, aA, b, bJ int32
	var bK, aB, aC, aD, aE, aF, c, bL, bM, aG, aH, aI, aJ, aK, bN, aL int32
	var u, aM, aN, bO, bP, aO, C, aP, aQ, bQ, aR, aS, v, aT, aU, aV int32
	var bR, aW, aX, d, aY, h, aZ, bS, bT, bU, bV, bW, D, w, bX, a0 int32
	var E, bY, F, a1, a2, a3, a4, a5, bZ, G, H, a6, b0, b1, a7, x int32
	var b2, a8, a9, i, e, b3, ba, bb, b4, bc, bd, b5, b6, be, b7, bf int32
	var bg, f, bh, j, bi, b8, b9, ca, cb, cc, I, y, cd, bj, J, ce int32
	var K, bk, bl, bm, bn, bo, L, N, cf, O, P, bp, cg, ch, bq, z int32
	var ci, br, bs, k, g, cj, bt int32
	var ck, cl int64
	_, _, _, _, _, _ = b0, b2, b3, cg, ci, cj
	Q = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if Q == 0 {
		goto f
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bv + 88
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	Fn2931(m, l1, Q)
	a = m.M
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	S = by + 88
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if l == bx {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	if l3 != 0 {
		goto s
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bz&2 == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	V = bB + -1
	A = bA + V*28
	W = A + 91548
	if 10 < uint32(V) {
		goto u
	}
	X = A + 97240
v:
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	if bC == l1 {
		goto w
	}
	Y = X
x:
	Z = Y + 16
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab == 0 {
		af = n
		goto j
	}
c:
	ag = l1 + 84
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bD&2 != 0 {
		goto g
	}
	ah = l1 + 168
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bE&2 != 0 {
		goto a
	}
	ak = l1 + 172
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto a
	}
	Fn2323(m, q)
	a = m.M
a:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bN&2 != 0 {
		goto y
	}
	aL = l1 + 180
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN == 0 {
		aV = u
		goto k
	}
d:
	if l3 != 0 {
		goto z
	}
	bR = Fn2834(m, l0, l1)
	a = m.M
	aW = bR + 24
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto A
	}
	d = aX
B:
	aY = d + 8
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	if h == 19619644 {
		F = d
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if -1 < bS {
		goto l
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bT&2 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, _consts[20]))
	bV = Fn2834(m, bU, h)
	a = m.M
	D = bV + 24
D:
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if bX != d {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = w
E:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 19619644
	a0 = d + 20
	E = *(*int32)(unsafe.Add(a, uint32(a0)))
	if E == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E+24))) = w
F:
	if w == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w+20))) = E
G:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	F = bY
C:
	if F != 0 {
		d = F
		goto B
	}
A:
	if l2 != 0 {
		goto H
	}
	a1 = 97240
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0+a1+a3*28))) = 0
	if l2 != 0 {
		goto J
	}
	a4 = a2 + 202
K:
	a5 = a4 << 4
	ck = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[82]))) = ck + -1
	if l2 == 0 {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = bZ + -1
	return
s:
	an = l1 + 176
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bF&2 == 0 {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, _consts[20]))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	aq = bH + -1
	B = bG + aq*28
	ar = B + 91548
	if 10 < uint32(aq) {
		goto N
	}
	as = B + 97240
O:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	if bI == l1 {
		goto P
	}
	at = as
Q:
	au = at + 16
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw == 0 {
		aA = s
		goto m
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bJ&2 == 0 {
		goto R
	}
	if b == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bK != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC == 0 {
		goto n
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bL&2 == 0 {
		goto T
	}
	if c == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bM != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		goto o
	}
	goto a
j:
	Fn2323(m, af)
	a = m.M
	goto c
t:
	ac = l1 + 132
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	af = o
	goto j
u:
	X = W
	goto v
w:
	Y = W
	goto x
m:
	Fn2323(m, aA)
	a = m.M
	goto e
M:
	ax = l1 + 132
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto e
	}
	aA = t
	goto m
N:
	as = ar
	goto O
P:
	at = ar
	goto Q
n:
	Fn2323(m, b)
	a = m.M
	goto b
R:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto b
	}
	goto n
S:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	Fn2323(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = aD
	goto b
o:
	Fn2323(m, c)
	a = m.M
	goto a
T:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto a
	}
	goto o
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Fn2323(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = aI
	goto a
k:
	Fn2323(m, aV)
	a = m.M
	goto d
y:
	bO = *(*int32)(unsafe.Add(a, _consts[20]))
	bP = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	aO = bP + -1
	C = bO + aO*28
	aP = C + 91548
	if 10 < uint32(aO) {
		goto V
	}
	aQ = C + 97240
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	if bQ == l1 {
		goto X
	}
	aR = aQ
Y:
	aS = aR + 20
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto d
	}
	aV = v
	goto k
V:
	aQ = aP
	goto W
X:
	aR = aP
	goto Y
i:
	return
z:
	bb = l1 + 84
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 & -4097
	bc = l1 + 192
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == 0 {
		goto Z
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b6+bd&4095<<2)+uint32(_consts[84]))) = b5
Z:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	b7 = Fn2834(m, l0, l1)
	a = m.M
	bf = b7 + 24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == be {
		goto aa
	}
	f = bg
ab:
	bh = f + 8
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	if j == 19619644 {
		K = f
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi+84)))
	if -1 < b8 {
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if b9&2 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	cb = Fn2834(m, ca, j)
	a = m.M
	I = cb + 24
ad:
	y = *(*int32)(unsafe.Add(a, uint32(f+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if cd != f {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = y
ae:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 19619644
	bj = f + 20
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	if J == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J+24))) = y
af:
	if y == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y+20))) = J
ag:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = ce
ac:
	if K != 0 {
		f = K
		goto ab
	}
aa:
	if l2 != 0 {
		goto ah
	}
	bk = 97240
ai:
	bl = l1 + 180
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l0+bk+bn*28))) = 0
	if l2 != 0 {
		goto aj
	}
	bo = bm + 202
ak:
	L = bo << 4
	cl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[82]))) = cl + -1
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))) = N
	*(*int32)(unsafe.Add(a, uint32(bl))) = N
	if l2 == N {
		goto al
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = cf + -1
	return
l:
	bW = *(*int32)(unsafe.Add(a, uint32(aZ+104)))
	D = h + bW
	goto D
H:
	a1 = 91548
	goto I
J:
	a4 = a3
	goto K
L:
	G = l0 + 97520
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	if H != 0 {
		goto am
	}
	a6 = 1
an:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(a6)
	if H != 0 {
		b0 = Fn5057(m, G, -1, 1)
		a = m.M
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	a7 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = a7
	if a7 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 0
ao:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	b2 = base.B2i32(x == 1)
	if x == 1 {
		goto ap
	}
	a8 = x
aq:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(a8)
	if x == 1 {
		goto i
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	if a9&1 == 0 {
		goto q
	}
	i = a9
ar:
	if i&2 == 0 {
		goto as
	}
	Fn5157(m, G, 1905, G)
	a = m.M
at:
	return
am:
	a6 = H
	goto an
ap:
	a8 = 0
	goto aq
q:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto q
as:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	b3 = base.B2i32(e == i&255)
	if e == i&255 {
		goto av
	}
	ba = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(ba)
	if e == i&255 {
		goto at
	}
	if e&1 != 0 {
		i = e
		goto ar
	}
	goto au
av:
	ba = 0
	goto aw
p:
	cc = *(*int32)(unsafe.Add(a, uint32(bi+104)))
	I = j + cc
	goto ad
ah:
	bk = 91548
	goto ai
aj:
	bo = bn
	goto ak
al:
	O = l0 + 97520
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	if P != 0 {
		goto ax
	}
	bp = 1
ay:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(bp)
	if P != 0 {
		cg = Fn5057(m, O, -1, 1)
		a = m.M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	bq = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = bq
	if bq != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = 0
az:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	ci = base.B2i32(z == 1)
	if z == 1 {
		goto aA
	}
	br = z
aB:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(br)
	if z == 1 {
		goto i
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	if bs&1 == 0 {
		goto r
	}
	k = bs
aC:
	if k&2 == 0 {
		goto aD
	}
	Fn5157(m, O, 1905, O)
	a = m.M
aE:
	goto i
ax:
	bp = P
	goto ay
aA:
	br = 0
	goto aB
r:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto r
aD:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))))
	cj = base.B2i32(g == k&255)
	if g == k&255 {
		goto aG
	}
	bt = g
aH:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = uint8(bt)
	if g == k&255 {
		goto aE
	}
	if g&1 != 0 {
		k = g
		goto aC
	}
	goto aF
aG:
	bt = 0
	goto aH
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, bk, e, bl, bm, aw, b, I, bn, bo, ax, J, K, l, L, ay int32
	var N, O, c, f, p, P, Q, az, g, bp, bq, aA, br, bs, bt, bu int32
	var bv, bw, bx, aB, R, n, S, aC, T, U, V, by, aD, d, W, X int32
	var aE, aF, bz, bA, aG, bB, Y, Z, aH, k, s, aI, aJ, aa, t, u int32
	var bC, aK, aL, bD, ab, bE, aM, ac, bF, bG, bH, aN, aO, bI, bJ, bK int32
	var bL, v, ad, ae, aP, aQ, aR, aS, af, o, h, ag, ah, bM, bN, ai int32
	var aT, bO, aj, bP, bQ, ak, al, bR, bS, aU, aV, bT, bU, aW, aX, aY int32
	var bV, bW, am, w, an, bX, bY, ao, aZ, bZ, ap, b0, b1, aq, x, a0 int32
	var a1, b2, a2, a3, b3, b4, b5, ar, as, b6, b7, b8, b9, q, at, a4 int32
	var y, a5, a6, z, ca, cb, a7, a8, au, A, a9, ba, B, cc, cd, C int32
	var bb, bc, bd, D, be, bf, i, j, av, E, bg, bh, F, bi, bj, G int32
	var H int32
	_, _ = bm, bV
	r = 0
	bk = m.G0
	e = bk - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	if l2 < 536870912 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1228(m, bl)
	a = m.M
	G = r
	H = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	m.G0 = e + 16
	return H
B:
	aw = 0
	b = Fn774(m, l2<<2, aw)
	a = m.M
	if b == 0 {
		G = r
		H = aw
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if I == 0 {
		ax = b
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bn == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = bo
D:
	if l2 < 1 {
		av = J
		goto p
	}
	K = b + 268
	l = b + 260
	L = l3
	ay = J
	N = 0
E:
	O = N << 2
	c = ay
	f = N
	p = O
	P = l1 + O
	Q = l1 + 4 + O
F:
	az = l1 + p
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	if 127 < uint32(g) {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
	q = c + 1
e:
	at = 4
	a4 = f + 1
	if a4 < l2 {
		c = q
		f = a4
		p = p + at
		P = P + at
		Q = Q + at
		goto F
	}
	av = q
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto f
	}
	Fn2323(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
g:
	G = av
	H = b
	goto d
o:
	J = ax
	goto D
C:
	ax = I + 16
	goto o
H:
	av = i
	goto p
a:
	if j < l2 {
		L = S
		ay = i
		N = j
		goto E
	}
	goto H
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto h
	}
	Fn2323(m, C)
	a = m.M
h:
	bd = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == bd {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto i
	}
	Fn2323(m, D)
	a = m.M
i:
	G = bd
	H = 0
	goto d
q:
	if b == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if A == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto j
	}
	Fn2323(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	if cc != 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90]))) = b
J:
	goto c
s:
	if au != 0 {
		i = au
		j = d
		goto a
	}
	goto q
k:
	if b == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if y == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto l
	}
	Fn2323(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	if ca != 0 {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90]))) = b
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
	goto c
G:
	if !(2047 < uint32(g)) {
		bp = g&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bp)
		bq = int32(uint32(g)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bq)
		q = c + 2
		goto e
	}
	if g&-2048 != 55296 {
		goto M
	}
	if L != 0 {
		S = L
		goto N
	}
	aA = 1
	if l4 == 0 {
		R = aA
		goto m
	}
	br = Fn9534(m, l4, 16795051)
	a = m.M
	if br == 0 {
		R = aA
		goto m
	}
	bs = Fn9534(m, l4, 16895008)
	a = m.M
	if bs != 0 {
		goto O
	}
	n = 2
b:
	S = n
N:
	aC = 0
	T = f + 1
	if l2 <= T {
		d = T
		W = aC
		goto u
	}
	U = T
	V = Q
P:
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if by&-2048 == 55296 {
		goto Q
	}
	d = U
	W = 1
u:
	*(*int32)(unsafe.Add(a, uint32(K))) = W
	switch S + -2 {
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
	case 5:
		goto W
	default:
		af = c
		o = f
	}
X:
	h = Fn3365(m, l4, e+12, 16980459, 16924332, l0, e+8, o, d, e+4)
	a = m.M
	if h == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o <= ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if ah == 0 {
		ai = b
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bM == 0 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	ai = bN
v:
	aT = 0
	bO = Fn778(m, b, (o-ag)<<2)
	a = m.M
	if bO < aT {
		al = aT
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aj == 0 {
		ak = b
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bP == 0 {
		goto ab
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	ak = bQ
w:
	al = ak + (af - ai)
aa:
	if al != 0 {
		aU = al
		goto x
	}
	goto k
M:
	if 65535 < uint32(g) {
		goto ac
	}
	a2 = 63
	a3 = 128
	b3 = g&a2 | a3
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(b3)
	b4 = int32(uint32(g)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b4)
	b5 = int32(uint32(g)>>6)&a2 | a3
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(b5)
	q = c + 3
	goto e
m:
	n = R
	goto b
O:
	bt = Fn9534(m, l4, 16913575)
	a = m.M
	if bt == 0 {
		n = 3
		goto b
	}
	bu = Fn9534(m, l4, 16892375)
	a = m.M
	if bu == 0 {
		n = 4
		goto b
	}
	bv = Fn9534(m, l4, 16913536)
	a = m.M
	if bv == 0 {
		n = 5
		goto b
	}
	bw = Fn9534(m, l4, 16806747)
	a = m.M
	if bw == 0 {
		n = 6
		goto b
	}
	bx = Fn9534(m, l4, 16913553)
	a = m.M
	if bx != 0 {
		goto ad
	}
	aB = 7
ae:
	R = aB
	goto m
ad:
	aB = 8
	goto ae
af:
	d = l2
	W = aC
	goto u
Q:
	aD = U + 1
	if l2 != aD {
		U = aD
		V = V + 4
		goto P
	}
	goto af
ag:
	v = c
	ad = f
	ae = P
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aP&-128 != 56448 {
		af = v
		o = ad
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aP)
	aQ = 1
	aR = v + aQ
	aS = ad + aQ
	if d != aS {
		v = aR
		ad = aS
		ae = ae + 4
		goto ah
	}
	i = aR
	j = d
	goto a
W:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bK - d<<2 + p
	bL = Fn3410(m, b, c, l0, f, d)
	a = m.M
	au = bL
	goto s
U:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bI - d<<2 + p
	bJ = Fn3409(m, b, c, l0, f, d)
	a = m.M
	au = bJ
	goto s
ai:
	k = Y
	s = l1 + Z<<2
	aI = Z
aj:
	aJ = 2
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 63
	u = 128
	bC = aa&t | u
	*(*uint8)(unsafe.Add(a, uint32(k+aJ))) = uint8(bC)
	aK = 12
	aL = 224
	bD = int32(uint32(aa)>>(uint(aK)%32)) | aL
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bD)
	ab = 6
	bE = int32(uint32(aa)>>(uint(ab)%32))&t | u
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bE)
	aM = 4
	ac = *(*int32)(unsafe.Add(a, uint32(s+aM)))
	bF = ac&t | u
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(bF)
	bG = int32(uint32(ac)>>(uint(aK)%32)) | aL
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bG)
	bH = int32(uint32(ac)>>(uint(ab)%32))&t | u
	*(*uint8)(unsafe.Add(a, uint32(k+aM))) = uint8(bH)
	aN = k + ab
	aO = aI + aJ
	if d != aO {
		k = aN
		s = s + 8
		aI = aO
		goto aj
	}
	i = aN
	j = d
	goto a
S:
	aH = d - f
	if aH == 0 {
		goto ak
	}
	base.MemoryFill(m, c, int32(63), aH)
ak:
	i = c + d - f
	j = d
	goto a
V:
	if f < d {
		goto al
	}
	i = c
	j = d
	goto a
R:
	if f < d {
		goto ag
	}
	i = c
	j = d
	goto a
T:
	i = c
	j = d
	goto a
al:
	if (d-f)&1 != 0 {
		goto am
	}
	Y = c
	Z = f
an:
	if d+-1 != f {
		goto ai
	}
	i = Y
	j = d
	goto a
am:
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 63
	aF = 128
	bz = X&aE | aF
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bz)
	bA = int32(uint32(X)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bA)
	aG = 1
	bB = int32(uint32(X)>>6)&aE | aF
	*(*uint8)(unsafe.Add(a, uint32(c+aG))) = uint8(bB)
	Y = c + 3
	Z = f + aG
	goto an
x:
	aV = h + 16
	bT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&8 != 0 {
		am = aV
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW&64 != 0 {
		goto ao
	}
	aX = e + 8
	Fn3366(m, aX, 16980459, l0, o, d, 16924332)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto ap
	}
	bV = Fn4126(m, aY)
	a = m.M
ap:
	goto k
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + (o-ag)<<2
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.B2i32(bS < l2)
	aU = af
	goto x
Z:
	ai = ah + 16
	goto v
ab:
	ak = aj + 16
	goto w
n:
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	an = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if an == 0 {
		ao = b
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bX == 0 {
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(an+20)))
	ao = bY
y:
	aZ = 0
	bZ = Fn778(m, b, w)
	a = m.M
	if bZ < aZ {
		x = aZ
		goto ar
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if ap == 0 {
		aq = b
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if b0 == 0 {
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	aq = b1
z:
	x = aq + (aU - ao)
ar:
	if x == 0 {
		goto k
	}
	if w == 0 {
		goto at
	}
	base.MemoryCopy(m, x, am, w)
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto A
	}
	Fn2323(m, h)
	a = m.M
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = x + w
	j = b2
	goto a
ao:
	if aW&32 != 0 {
		am = h + 20
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	am = bW
	goto n
aq:
	ao = an + 16
	goto y
as:
	aq = ap + 16
	goto z
ac:
	ar = 63
	as = 128
	b6 = g&ar | as
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(b6)
	b7 = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b7)
	b8 = int32(uint32(g)>>6)&ar | as
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(b8)
	b9 = int32(uint32(g)>>12)&ar | as
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(b9)
	q = c + 4
	goto e
t:
	goto L
K:
	Fn2582(m, b)
	a = m.M
	goto t
r:
	goto J
I:
	Fn2582(m, b)
	a = m.M
	goto r
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bC, aQ, c, e, Y, aR, bD, h, bE, b, Z, bF, bG, aS, aa int32
	var bH, s, B, aT, aU, ab, ac, t, ad, g, ae, aV, af, i, ag, ah int32
	var ai, C, aj, D, bI, bJ, bK, E, j, p, u, ak, aW, aX, aY, z int32
	var bL, aZ, al, F, bM, a0, am, G, bN, an, a1, ao, a2, a3, ap, v int32
	var aq, d, H, a4, bO, bP, bQ, bR, bS, bT, bU, a5, ar, w, as, x int32
	var a6, bV, n, a7, bW, bX, bY, bZ, b0, b1, b2, I, a8, a9, at, ba int32
	var b3, b4, au, b5, b6, b7, b8, bb, av, aw, J, K, b9, ca, cb, L int32
	var bc, bd, be, q, ax, f, ay, az, cc, cd, aA, bf, ce, aB, cf, cg int32
	var aC, aD, ch, ci, bg, bh, cj, ck, N, y, cl, o, bi, cm, cn, co int32
	var cp, cq, cr, cs, O, bj, bk, aE, bl, ct, cu, bm, cv, aF, P, aG int32
	var cw, cx, aH, bn, cy, aI, cz, cA, aJ, Q, aK, aL, bo, bp, bq, br int32
	var aM, R, bs, bt, S, cB, cC, T, bu, bv, A, U, bw, bx, k, l int32
	var aN, V, by, bz, W, bA, bB, aO, cD, cE, aP, cF, r int32
	_ = bH
	X = 0
	bC = m.G0
	aQ = 16
	c = bC - aQ
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	if Y&32 == X {
		goto F
	}
	if Y&64 != 0 {
		goto G
	}
	aR = 28
H:
	h = l0 + aR
I:
	if e != 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, _consts[91]))
	r = bE
b:
	m.G0 = c + 16
	return r
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = bD
	goto I
G:
	aR = 20
	goto H
J:
	b = Fn774(m, e, 0)
	a = m.M
	if b == 0 {
		r = 0
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if Z == 0 {
		aS = b
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bF == 0 {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aa = bG
L:
	if e < 1 {
		aN = aa
		goto h
	}
	bH = base.B2i32(l2 == 256)
	if l2 == 256 {
		goto M
	}
	s = 17018452
N:
	if l2 == 256 {
		goto O
	}
	B = 16873669
P:
	aT = 2
	aU = 0
	ab = int32(uint32(Y)>>(uint(aT)%32))&7 + -1
	ac = b + 268
	t = b + 260
	ad = aa
	g = aU
	ae = aU
Q:
	aV = g << 2
	af = g << 1
	i = 0
	ag = h + 4 + aV
	ah = af
	ai = h + aT + af
	C = h + aV
	aj = h + af
	D = g
R:
	switch ab {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bK
q:
	j = ad + i
	if uint32(E) < uint32(l2) {
		goto U
	}
	p = g + i
	u = p + 1
	if u < e {
		goto V
	}
	ak = u
W:
	switch ab {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	aY = 0
	if e <= u {
		v = aY
		goto c
	}
	am = ag
	G = D
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bN) < uint32(l2) {
		an = G
		goto r
	}
	if e <= G+2 {
		v = aY
		goto c
	}
	am = am + 4
	G = G + 1
	goto Z
p:
	aa = aS
	goto L
K:
	aS = Z + 16
	goto p
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto i
	}
	Fn2323(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bB
	if bB != 0 {
		goto j
	}
	Fn2323(m, W)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aO == 0 {
		aP = b
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cD == 0 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aO+20)))
	aP = cE
s:
	cF = Fn776(m, b, aN-aP)
	a = m.M
	r = cF
	goto b
M:
	s = 17018478
	goto N
O:
	B = 16983260
	goto P
ab:
	aN = k
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aq
	if ae != 0 {
		as = ae
		goto ac
	}
	a4 = 1
	if l1 == 0 {
		ar = a4
		goto l
	}
	bO = Fn9534(m, l1, 16795051)
	a = m.M
	if bO == 0 {
		ar = a4
		goto l
	}
	bP = Fn9534(m, l1, 16895008)
	a = m.M
	if bP != 0 {
		goto ad
	}
	w = 2
e:
	as = w
ac:
	switch as + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
		q = p
		ax = j
	case 6:
		goto aj
	}
ak:
	f = Fn3365(m, l1, c+12, B, s, l0, c+8, q, d, c+4)
	a = m.M
	if f == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q <= ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if az == 0 {
		aA = b
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cc == 0 {
		goto am
	}
	cd = *(*int32)(unsafe.Add(a, uint32(az+20)))
	aA = cd
t:
	bf = 0
	ce = Fn778(m, b, q-ay)
	a = m.M
	if ce < bf {
		aD = bf
		goto an
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aB == 0 {
		aC = b
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cf == 0 {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	aC = cg
u:
	aD = aC + (ax - aA)
an:
	if aD != 0 {
		bg = aD
		goto v
	}
m:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if b == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if R == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto n
	}
	Fn2323(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	if cB != 0 {
		goto ap
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[90]))) = b
aq:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		goto o
	}
	Fn2323(m, T)
	a = m.M
o:
	A = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == A {
		r = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		r = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		r = A
		goto b
	}
	Fn2323(m, U)
	a = m.M
	r = A
	goto b
c:
	aq = v
	d = ak
	H = ak + -1
	goto k
ar:
	aN = ad + ap
	goto h
T:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	E = bJ
	goto q
S:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+g+i))))
	E = bI
	goto q
U:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	ao = 2
	a2 = 4
	a3 = 1
	ap = i + a3
	if g+ap < e {
		i = ap
		ag = ag + a2
		ah = ah + ao
		ai = ai + ao
		C = C + a2
		aj = aj + ao
		D = D + a3
		goto R
	}
	goto ar
V:
	ak = e
	goto W
r:
	a1 = 1
	aq = a1
	d = an + a1
	H = an
	goto k
as:
	al = ai
	F = D
at:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if uint32(bM) < uint32(l2&65535) {
		an = F
		goto r
	}
	a0 = 2
	if e <= F+a0 {
		v = aW
		goto c
	}
	al = al + a0
	F = F + 1
	goto at
au:
	z = u
av:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	if uint32(bL) < uint32(l2) {
		goto aw
	}
	aZ = z + 1
	if e <= aZ {
		v = aX
		goto c
	}
	z = aZ
	goto av
X:
	aX = 0
	if e <= u {
		v = aX
		goto c
	}
	goto au
Y:
	aW = 0
	if u < e {
		goto as
	}
	v = aW
	goto c
aw:
	aq = 1
	d = z
	H = z + -1
	goto k
l:
	w = ar
	goto e
ad:
	bQ = Fn9534(m, l1, 16913575)
	a = m.M
	if bQ == 0 {
		w = 3
		goto e
	}
	bR = Fn9534(m, l1, 16892375)
	a = m.M
	if bR == 0 {
		w = 4
		goto e
	}
	bS = Fn9534(m, l1, 16913536)
	a = m.M
	if bS == 0 {
		w = 5
		goto e
	}
	bT = Fn9534(m, l1, 16806747)
	a = m.M
	if bT == 0 {
		w = 6
		goto e
	}
	bU = Fn9534(m, l1, 16913553)
	a = m.M
	if bU != 0 {
		goto ax
	}
	a5 = 7
ay:
	ar = a5
	goto l
ax:
	a5 = 8
	goto ay
a:
	if l < e {
		ad = k
		g = l
		ae = as
		goto Q
	}
	goto ab
x:
	if aM != 0 {
		k = aM
		l = d
		goto a
	}
	goto d
az:
	bb = H + 1
	av = ah
	aw = C
	J = p
	K = j
aA:
	switch ab {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	L = cb
y:
	if uint32(L+-56576) < 4294967168 {
		q = J
		ax = K
		goto ak
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	bc = 1
	bd = K + bc
	be = J + bc
	if bb != be {
		av = av + 2
		aw = aw + 4
		J = be
		K = bd
		goto aA
	}
	k = bd
	l = bb
	goto a
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g + (b7 - d) + i
	b8 = Fn3410(m, b, j, l0, p, d)
	a = m.M
	aM = b8
	goto x
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g + (b5 - d) + i
	b6 = Fn3409(m, b, j, l0, p, d)
	a = m.M
	aM = b6
	goto x
ag:
	au = d - g - i
	if au == 0 {
		goto aD
	}
	base.MemoryFill(m, j, int32(63), au)
aD:
	k = j + au
	l = d
	goto a
ae:
	x = c + 8
	a6 = g + i
	bV = m.G0
	n = bV - 32
	m.G0 = n
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a7 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	bW = *(*int32)(unsafe.Add(a, _consts[92]))
	bX = Fn909(m, bW, 16811062, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
f:
	m.G0 = n + 32
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if b3&64 == 0 {
		goto aF
	}
	Fn4462(m, ba, at)
	a = m.M
aG:
	goto d
af:
	if p <= H {
		goto az
	}
	k = j
	l = p
	goto a
ah:
	k = j
	l = d
	goto a
aE:
	bY = Fn1211(m, a7, a6)
	a = m.M
	if bY != 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = Fn1217(m, bZ, d)
	a = m.M
	if b0 != 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = Fn1223(m, b1, s)
	a = m.M
	if b2 == 0 {
		goto f
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto f
	}
	Fn2323(m, I)
	a = m.M
	goto f
aF:
	b4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, b4, 16912834)
	a = m.M
	goto aG
aC:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(h+av))))
	L = ca
	goto y
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
	L = b9
	goto y
v:
	bh = f + 16
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if ck&8 != 0 {
		aF = bh
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	if l2 != 256 {
		goto aH
	}
	if N&28 != 4 {
		goto B
	}
aI:
	if N&32 == 0 {
		goto aJ
	}
	if N&64 != 0 {
		goto aK
	}
	bm = 28
aL:
	aF = f + bm
A:
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aG == 0 {
		aH = b
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cw == 0 {
		goto aM
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	aH = cx
C:
	bn = 0
	cy = Fn778(m, b, P)
	a = m.M
	if cy < bn {
		Q = bn
		goto aN
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aI == 0 {
		aJ = b
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cz == 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	aJ = cA
D:
	Q = aJ + (bg - aH)
aN:
	if Q == 0 {
		goto m
	}
	if P == 0 {
		goto aP
	}
	base.MemoryCopy(m, Q, aF, P)
aP:
	aK = Q + P
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		k = aK
		l = aL
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		k = aK
		l = aL
		goto a
	}
	Fn2323(m, f)
	a = m.M
	k = aK
	l = aL
	goto a
al:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q - ay + ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.B2i32(ci < e)
	bg = ax
	goto v
am:
	aA = az + 16
	goto t
ao:
	aC = aB + 16
	goto u
B:
	y = c + 8
	cl = m.G0
	o = cl - 32
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if bi != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = s
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	cm = *(*int32)(unsafe.Add(a, _consts[92]))
	cn = Fn909(m, cm, 16811062, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
g:
	m.G0 = o + 32
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if ct&64 == 0 {
		goto aR
	}
	Fn4462(m, bl, aE)
	a = m.M
aS:
	goto m
aH:
	if N&64 != 0 {
		goto aI
	}
	goto B
aQ:
	co = Fn1211(m, bi, q)
	a = m.M
	if co != 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	cq = Fn1217(m, cp, d)
	a = m.M
	if cq != 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	cs = Fn1223(m, cr, s)
	a = m.M
	if cs == 0 {
		goto g
	}
E:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto g
	}
	Fn2323(m, O)
	a = m.M
	goto g
aR:
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cu, 16912834)
	a = m.M
	goto aS
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aF = cv
	goto A
aK:
	bm = 20
	goto aL
aM:
	aH = aG + 16
	goto C
aO:
	aJ = aI + 16
	goto D
w:
	goto aq
ap:
	Fn2582(m, b)
	a = m.M
	goto w
aa:
	aP = aO + 16
	goto s
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var lM, X, b2, bn, lN, ee, ef, lO, lP, lQ, lR, lS, eg, eh, ei, ej int32
	var ek, b3, el, em, bP, bQ, b4, c, d, b5, en, bR, eo, lT, b6, b7 int32
	var ep, eq, er, es, b8, lU, b9, ca, cb, cc, cd, et, ce, eu, bS, ev int32
	var lV, lW, cf, ew, ex, ey, ez, cg, eA, lX, ch, ci, eB, eC, ai, n int32
	var eD, eE, cj, eF, eG, eH, ck, bo, bT, bU, bV, aj, lY, lZ, l3, k int32
	var l4, eI, eJ, l5, l6, cl, l7, l8, l9, ma, b, cm, eK, o, h, e int32
	var ak, K, Y, eL, mb, eM, eN, p, L, al, Z, eO, mc, eP, eQ, md int32
	var eR, me, eS, eT, mf, cn, eU, bp, eV, eW, am, an, mg, eX, mh, eY int32
	var mi, mj, eZ, co, cp, ao, e0, e1, cq, cr, e2, mk, e3, e4, e5, e6 int32
	var e7, q, r, ml, e8, mm, e9, mn, fa, mo, fb, mp, mq, mr, ms, fc int32
	var fd, mt, fe, ff, mu, cs, fg, bq, fh, fi, ap, aq, mv, fj, mw, mx int32
	var my, fk, ct, cu, ar, fl, fm, cv, cw, fn, mz, fo, fp, fq, fr, fs int32
	var s, t, mA, ft, mB, fu, mC, mD, mE, mF, mG, mH, fv, fw, mI, fx int32
	var fy, mJ, fz, fA, fB, br, fC, fD, as, at, mK, fE, mL, fF, mM, mN int32
	var fG, cx, fH, cy, cz, cA, mO, fI, fJ, mP, fK, fL, mQ, fM, fN, fO int32
	var bs, fP, fQ, au, av, mR, fR, mS, fS, mT, mU, fT, cB, fU, cC, cD int32
	var cE, mV, fV, fW, mW, fX, fY, mX, fZ, f0, f1, bt, f2, f3, aw, ax int32
	var mY, f4, mZ, m0, m1, f5, cF, f6, cG, cH, cI, m2, f7, f8, m3, f9 int32
	var ga, m4, gb, gc, gd, bu, ge, gf, ay, az, m5, gg, m6, gh, m7, m8 int32
	var gi, cJ, gj, cK, cL, cM, m9, gk, gl, gm, i, f, W, N, aa, gn int32
	var na, gp, gq, O, P, aA, ab, gr, nb, gs, gt, gu, nc, gv, nd, gw int32
	var gx, gy, ne, cN, gz, bv, gA, gB, aB, aC, nf, gC, ng, gD, nh, ni int32
	var gE, cO, cP, aD, gF, gG, cQ, cR, gH, nj, gI, gJ, gK, gL, gM, u int32
	var v, nk, gN, nl, gO, nm, gP, nn, gQ, no, np, nq, nr, gR, gS, ns int32
	var gT, gU, gV, nt, cS, gW, bw, gX, gY, aE, aF, nu, gZ, nv, nw, nx int32
	var g0, cT, cU, aG, g1, g2, cV, cW, g3, ny, g4, g5, g6, g7, g8, w int32
	var x, nz, g9, nA, ha, nB, nC, nD, nE, nF, nG, hb, hc, nH, hd, he int32
	var hf, nI, hg, hh, hi, bx, hj, hk, aH, aI, nJ, hl, nK, hm, nL, nM int32
	var hn, cX, ho, cY, cZ, c0, nN, hp, hq, nO, hr, hs, nP, ht, hu, hv int32
	var by, hw, hx, aJ, aK, nQ, hy, nR, hz, nS, nT, hA, c1, hB, c2, c3 int32
	var c4, nU, hC, hD, nV, hE, hF, nW, hG, hH, hI, bz, hJ, hK, aL, aM int32
	var nX, hL, nY, nZ, n0, hM, c5, hN, c6, c7, c8, n1, hO, hP, n2, hQ int32
	var hR, hS, n3, hT, hU, hV, bA, hW, hX, aN, aO, n4, hY, n5, hZ, n6 int32
	var n7, h0, c9, h1, da, db, dc, n8, h2, dd, h3, Q, j, aP, R, ac int32
	var h4, n9, h5, h6, y, S, aQ, ad, h7, oa, h8, h9, ob, ia, oc, ib int32
	var ic, od, de, id, bB, ie, ig, aR, aS, oe, ih, of, ii, og, oh, ij int32
	var df, dg, aT, ik, il, dh, di, im, oi, in, io, ip, iq, ir, z, A int32
	var oj, is, ok, it, ol, iu, om, iv, on, oo, op, oq, iw, ix, or, iy int32
	var iz, os, dj, iA, bC, iB, iC, aU, aV, ot, iD, ou, ov, ow, iE, dk int32
	var dl, aW, iF, iG, dm, dn, iH, ox, iI, iJ, iK, iL, iM, B, C, oy int32
	var iN, oz, iO, oA, oB, oC, oD, oE, oF, iP, iQ, oG, iR, iS, oH, iT int32
	var iU, iV, bD, iW, iX, aX, aY, oI, iY, oJ, iZ, oK, oL, i0, do, i1 int32
	var dp, dq, dr, oM, i2, i3, oN, i4, i5, oO, i6, i7, i8, bE, i9, ja int32
	var aZ, a0, oP, jb, oQ, jc, oR, oS, jd, ds, je, dt, du, dv, oT, jf int32
	var jg, oU, jh, ji, oV, jj, jk, jl, bF, jm, jn, a1, a2, oW, jo, oX int32
	var oY, oZ, jp, dw, jq, dx, dy, dz, o0, jr, js, o1, jt, ju, o2, jv int32
	var jw, jx, bG, jy, jz, a3, a4, o3, jA, o4, jB, o5, o6, jC, dA, jD int32
	var dB, dC, dD, o7, jE, T, g, a5, U, ae, jF, o8, jG, jH, D, V int32
	var a6, af, jI, o9, jJ, jK, pa, jL, pb, jM, jN, pc, dE, jO, bH, jP int32
	var jQ, a7, a8, pd, jR, pe, jS, pf, pg, jT, dF, dG, a9, jU, jV, dH int32
	var dI, jW, ph, jX, jY, jZ, j0, j1, E, F, pi, j2, pj, j3, pk, j4 int32
	var pl, j5, pm, pn, po, pp, j6, j7, pq, j8, j9, pr, dJ, ka, bI, kb int32
	var kc, ba, bb, ps, kd, pt, pu, pv, ke, dK, dL, bc, kf, kg, dM, dN int32
	var kh, pw, ki, kj, kk, kl, km, G, H, px, kn, py, ko, pz, pA, pB int32
	var pC, pD, pE, kp, kq, pF, kr, ks, pG, kt, ku, kv, bJ, kw, kx, bd int32
	var be, pH, ky, pI, kz, pJ, pK, kA, dO, kB, dP, dQ, dR, pL, kC, kD int32
	var pM, kE, kF, pN, kG, kH, kI, bK, kJ, kK, bf, bg, pO, kL, pP, kM int32
	var pQ, pR, kN, dS, kO, dT, dU, dV, pS, kP, kQ, pT, kR, kS, pU, kT int32
	var kU, kV, bL, kW, kX, bh, bi, pV, kY, pW, pX, pY, kZ, dW, k0, dX int32
	var dY, dZ, pZ, k1, k2, p0, k3, k4, p1, k5, k6, k7, bM, k8, k9, bj int32
	var bk, p2, la, p3, lb, p4, p5, lc, d0, ld, d1, d2, d3, p6, le, lf int32
	var lg, I, J, d4, bW, d5, lh, p7, bN, bX, li, lj, p8, d6, lk, bY int32
	var bZ, ll, lm, ln, p9, lo, d7, lp, lq, lr, b0, ls, lt, lu, qa, lv int32
	var d8, lw, d9, ea, lx, eb, b1, ec, ly, lz, lA, qb, lB, ed, lC, lD int32
	var ag, ah, bl, bm, lE, lF, qc, lG, lH, qd, qe, qf, bO, lI, lJ, lK int32
	var lL, l int32
	_, _, _, _, _, _ = lS, md, nc, ob, pa, qf
	lM = m.G0
	X = lM - 32
	m.G0 = X
	switch l2 {
	case 0:
		l = 19697544
		goto e
	case 1:
		goto N
	default:
	}
	if l0 != 0 {
		goto O
	}
	bP = 19725172
	bQ = 1
	b4 = 32
l:
	if l2 < 1 {
		goto P
	}
	c = bP
	d = bQ
	b5 = b4
Q:
	en = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(eo+87))))
	if lT&16 == en {
		lG = en
		lH = eo
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bR+16)))
	if b7&64 != 0 {
		b8 = 127
		goto R
	}
	ep = 2
	eq = int32(uint32(b7)>>(uint(ep)%32)) & 7
	if eq == ep {
		goto S
	}
	er = 1114111
T:
	if eq == 1 {
		goto U
	}
	es = er
V:
	b8 = es
R:
	if b6 < 0 {
		goto n
	}
	if c == 0 {
		b9 = 1
		goto W
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b9 = base.B2i32((lU^b7)&28 == 0)
W:
	if uint32(b8) < uint32(b5) {
		goto X
	}
	ca = b8
Y:
	if l2 == 1 {
		ai = ca
		n = b6
		eD = b9
		goto Z
	}
	cb = ca
	cc = b6
	cd = 1
	et = bR
	ce = l1 + 4
	eu = b9
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(ce)))
	ev = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(ev+87))))
	if lV&16 == 0 {
		lG = cd
		lH = ev
		goto m
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(bS+16)))
	if cf&64 != 0 {
		cg = 127
		goto ab
	}
	ew = 2
	ex = int32(uint32(cf)>>(uint(ew)%32)) & 7
	if ex == ew {
		goto ac
	}
	ey = 1114111
ad:
	if ex == 1 {
		goto ae
	}
	ez = ey
af:
	cg = ez
ab:
	eA = lW + d
	if uint32(cc^2147483647) < uint32(eA) {
		goto n
	}
	if eu != 0 {
		goto ag
	}
	ch = 0
ah:
	if uint32(cg) < uint32(cb) {
		goto ai
	}
	ci = cg
aj:
	eB = eA + cc
	eC = cd + 1
	if l2 != eC {
		cb = ci
		cc = eB
		cd = eC
		et = bS
		ce = ce + 4
		eu = ch
		goto aa
	}
	ai = ci
	n = eB
	eD = ch
Z:
	if n != 0 {
		goto ak
	}
	b = 19697544
f:
	if b == 0 {
		goto h
	}
	if eD != 0 {
		I = c
		J = b
		d4 = d
		bW = 1
		goto o
	}
	if d != 0 {
		goto al
	}
	cm = l1
	eK = l2
	o = 0
am:
	h = *(*int32)(unsafe.Add(a, uint32(cm)))
	e = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if e == 0 {
		gl = o
		goto an
	}
	ak = 0
	if e == ak {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h+16)))
	Y = K & 32
	if Y == 0 {
		goto ao
	}
	if K&64 != 0 {
		goto ap
	}
	eL = 28
aq:
	eM = h + eL
ar:
	eN = 7
	p = int32(uint32(K)>>2) & eN
	L = *(*int32)(unsafe.Add(a, uint32(b+16)))
	al = int32(uint32(L)>>2) & eN
	Z = L & 32
	if Z == 0 {
		goto as
	}
	if L&64 != 0 {
		goto at
	}
	eO = 28
au:
	eP = b + eO
av:
	if p != al {
		goto aw
	}
	eQ = p * e
	if eQ == 0 {
		goto p
	}
	base.MemoryCopy(m, eP+p*o, eM+p*ak, eQ)
p:
	gl = e + o
an:
	gm = eK + -1
	if gm != 0 {
		cm = cm + 4
		eK = gm
		o = gl
		goto am
	}
	ag = c
	ah = b
g:
	if ag == 0 {
		l = ah
		goto e
	}
	bl = ag
	bm = ah
i:
	lE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lE {
		l = bm
		goto e
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lF
	if lF == 0 {
		lK = bl
		lL = bm
		goto q
	}
	l = bm
e:
	m.G0 = X + 32
	return l
q:
	Fn2323(m, lK)
	a = m.M
	l = lL
	goto e
h:
	bO = 0
	if c == bO {
		l = bO
		goto e
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lI {
		l = bO
		goto e
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lJ
	if lJ != 0 {
		l = bO
		goto e
	}
	lK = c
	lL = bO
	goto q
m:
	qd = *(*int32)(unsafe.Add(a, uint32(lH+12)))
	*(*int32)(unsafe.Add(a, uint32(X))) = lG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = qd
	qe = *(*int32)(unsafe.Add(a, _consts[4]))
	qf = Fn4454(m, qe, 16920887, X)
	a = m.M
	goto h
n:
	qc = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, qc, 16878031)
	a = m.M
	goto h
o:
	d5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if d5&32 == 0 {
		goto ax
	}
	if d5&64 != 0 {
		goto ay
	}
	lh = 28
az:
	bN = J + lh
aA:
	bX = int32(uint32(d5)>>2) & 7
	if d4 == 0 {
		goto aB
	}
	li = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if li&32 == 0 {
		goto aC
	}
	if bW == 0 {
		bl = I
		bm = J
		goto i
	}
	if li&64 != 0 {
		goto aD
	}
	lj = 28
aE:
	lr = I + lj
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ls = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if ls == 0 {
		lw = bN
		goto aG
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	if lt&32 == 0 {
		goto aH
	}
	if lt&64 != 0 {
		goto aI
	}
	lu = 28
aJ:
	lv = b0 + lu
aK:
	d8 = ls * bX
	if d8 == 0 {
		goto aL
	}
	base.MemoryCopy(m, bN, lv, d8)
aL:
	lw = bN + d8
aG:
	if l2 == 1 {
		bl = I
		bm = J
		goto i
	}
	d9 = bX * d4
	ea = l1 + 4
	lx = l2 + -1
	eb = lw
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if d9 == 0 {
		goto aN
	}
	base.MemoryCopy(m, eb, lr, d9)
aN:
	ec = eb + d9
	ly = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if ly == 0 {
		lC = ec
		goto aO
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	if lz&32 == 0 {
		goto aP
	}
	if lz&64 != 0 {
		goto aQ
	}
	lA = 28
aR:
	lB = b1 + lA
aS:
	ed = ly * bX
	if ed == 0 {
		goto aT
	}
	base.MemoryCopy(m, ec, lB, ed)
aT:
	lC = ec + ed
aO:
	lD = lx + -1
	if lD != 0 {
		ea = ea + 4
		lx = lD
		eb = lC
		goto aM
	}
	ag = I
	ah = J
	goto g
P:
	I = bP
	J = 19697544
	d4 = bQ
	bW = 0
	goto o
N:
	b2 = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	lN = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if lN != 19646544 {
		c = b2
		d = b2
		b5 = b2
		goto Q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ee {
		l = bn
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ee + 1
	l = bn
	goto e
O:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(ef+87))))
	if lO&16 == 0 {
		lP = *(*int32)(unsafe.Add(a, uint32(ef+12)))
		*(*int32)(unsafe.Add(a, uint32(X)+16)) = lP
		lQ = 0
		lR = *(*int32)(unsafe.Add(a, _consts[4]))
		lS = Fn4454(m, lR, 16920841, X+16)
		a = m.M
		l = lQ
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if eg&64 != 0 {
		b3 = 127
		goto aU
	}
	eh = 2
	ei = int32(uint32(eg)>>(uint(eh)%32)) & 7
	if ei == eh {
		goto aV
	}
	ej = 1114111
aW:
	if ei == 1 {
		goto aX
	}
	ek = ej
aY:
	b3 = ek
aU:
	el = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < em {
		bP = l0
		bQ = el
		b4 = b3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = em + 1
	bP = l0
	bQ = el
	b4 = b3
	goto l
aV:
	ej = 65535
	goto aW
aX:
	ek = 255
	goto aY
S:
	er = 65535
	goto T
U:
	es = 255
	goto V
X:
	ca = b5
	goto Y
ac:
	ey = 65535
	goto ad
ae:
	ez = 255
	goto af
ag:
	lX = *(*int32)(unsafe.Add(a, uint32(et+16)))
	ch = base.B2i32((lX^cf)&28 == 0)
	goto ah
ai:
	ci = cb
	goto aj
ak:
	if 128 <= uint32(ai) {
		goto aZ
	}
	eE = 1
	bo = 20
	bT = eE
	bU = 0
	bV = 64
	aj = eE
j:
	if -1 < n {
		goto a0
	}
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, lZ, 16782917)
	a = m.M
	b = lY
	goto f
a1:
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ma, 16782867)
	a = m.M
	b = l9
	goto f
aZ:
	cj = 28
	if !(256 <= uint32(ai)) {
		eF = 1
		eG = 0
		bo = cj
		bT = eF
		bU = eG
		bV = eG
		aj = eF
		goto j
	}
	if !(65536 <= uint32(ai)) {
		eH = 0
		bo = cj
		bT = eH
		bU = 1
		bV = eH
		aj = 2
		goto j
	}
	if 1114112 <= uint32(ai) {
		goto a1
	}
	ck = 0
	bo = cj
	bT = ck
	bU = ck
	bV = ck
	aj = 4
	goto j
a0:
	if !(uint32(n) < uint32(int32(uint32(bo^2147483647)>>(uint(base.I32_ctz(aj))%32)))) {
		l3 = Fn4493(m)
		a = m.M
		b = l3
		goto f
	}
	k = Fn2589(m, bo+aj*(n+1))
	a = m.M
	if k == 0 {
		l4 = Fn4493(m)
		a = m.M
		b = l4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19646544
	eI = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < eI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = eI + 1
a2:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = n
	eJ = k + 16
	l5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l5&-256 | aj<<2 | bV | 32
	if !(127 < uint32(ai)) {
		l6 = 0
		*(*uint8)(unsafe.Add(a, uint32(k+20+n))) = uint8(l6)
		b = k
		goto f
	}
	cl = k + 28
	if bT != 0 {
		l7 = 0
		*(*uint8)(unsafe.Add(a, uint32(cl+n))) = uint8(l7)
		*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
		b = k
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
	if bU != 0 {
		l8 = 0
		*(*uint16)(unsafe.Add(a, uint32(cl+n<<1))) = uint16(l8)
		b = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cl+n<<2))) = 0
	b = k
	goto f
al:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if f == 0 {
		goto k
	}
	W = 0
	if f == W {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aa = N & 32
	if aa == 0 {
		goto a3
	}
	if N&64 != 0 {
		goto a4
	}
	gn = 28
a5:
	gp = i + gn
a6:
	gq = 7
	O = int32(uint32(N)>>2) & gq
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = int32(uint32(P)>>2) & gq
	ab = P & 32
	if ab == 0 {
		goto a7
	}
	if P&64 != 0 {
		goto a8
	}
	gr = 28
a9:
	gs = b + gr
ba:
	if O != aA {
		goto bb
	}
	gt = O * f
	if gt == 0 {
		goto k
	}
	gu = O * W
	base.MemoryCopy(m, gs+gu, gp+gu, gt)
k:
	if l2 == 1 {
		ag = c
		ah = b
		goto g
	}
	dd = l1 + 4
	h3 = l2 + -1
	Q = f
bc:
	j = *(*int32)(unsafe.Add(a, uint32(dd)))
	aP = 0
	if d == aP {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = R & 32
	if ac == 0 {
		goto bd
	}
	if R&64 != 0 {
		goto be
	}
	h4 = 28
bf:
	h5 = c + h4
bg:
	h6 = 7
	y = int32(uint32(R)>>2) & h6
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = int32(uint32(S)>>2) & h6
	ad = S & 32
	if ad == 0 {
		goto bh
	}
	if S&64 != 0 {
		goto bi
	}
	h7 = 28
bj:
	h8 = b + h7
bk:
	if y != aQ {
		goto bl
	}
	h9 = y * d
	if h9 == 0 {
		goto r
	}
	base.MemoryCopy(m, h8+y*Q, h5+y*aP, h9)
r:
	T = Q + d
	g = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if g == 0 {
		lf = T
		goto bm
	}
	a5 = 0
	if g == a5 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ae = U & 32
	if ae == 0 {
		goto bn
	}
	if U&64 != 0 {
		goto bo
	}
	jF = 28
bp:
	jG = j + jF
bq:
	jH = 7
	D = int32(uint32(U)>>2) & jH
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a6 = int32(uint32(V)>>2) & jH
	af = V & 32
	if af == 0 {
		goto br
	}
	if V&64 != 0 {
		goto bs
	}
	jI = 28
bt:
	jJ = b + jI
bu:
	if D != a6 {
		goto bv
	}
	jK = D * g
	if jK == 0 {
		goto s
	}
	base.MemoryCopy(m, jJ+D*T, jG+D*a5, jK)
s:
	lf = g + T
bm:
	lg = h3 + -1
	if lg != 0 {
		dd = dd + 4
		h3 = lg
		Q = lf
		goto bc
	}
	ag = c
	ah = b
	goto g
a:
	goto p
ao:
	mb = *(*int32)(unsafe.Add(a, uint32(h+28)))
	eM = mb
	goto ar
ap:
	eL = 20
	goto aq
as:
	mc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eP = mc
	goto av
at:
	eO = 20
	goto au
aw:
	md = base.B2i32(p != 1)
	if p != 1 {
		goto t
	}
	if al != 2 {
		goto t
	}
	if Z == 0 {
		goto bw
	}
	if L&64 != 0 {
		goto bx
	}
	eR = 28
by:
	eS = b + eR
bz:
	if Y == 0 {
		goto bA
	}
	if K&64 != 0 {
		goto bB
	}
	eT = 28
bC:
	cn = h + eT
bD:
	eU = eS + o<<1
	bp = cn + ak
	eV = bp + e
	eW = bp + e&-4
	if uint32(eW) <= uint32(bp) {
		cp = eU
		ao = bp
		goto bE
	}
	am = eU
	an = bp
bF:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(mg)
	eX = 2
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(an+1))))
	*(*uint16)(unsafe.Add(a, uint32(am+eX))) = uint16(mh)
	eY = 4
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(an+eX))))
	*(*uint16)(unsafe.Add(a, uint32(am+eY))) = uint16(mi)
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(an+3))))
	*(*uint16)(unsafe.Add(a, uint32(am+6))) = uint16(mj)
	eZ = am + 8
	co = an + eY
	if uint32(co) < uint32(eW) {
		am = eZ
		an = co
		goto bF
	}
	cp = eZ
	ao = co
bE:
	if uint32(eV) <= uint32(ao) {
		goto a
	}
	e0 = e + ak + cn
	e1 = (e0 - ao) & 7
	if e1 != 0 {
		goto bG
	}
	e6 = ao
	e7 = cp
bH:
	if 4294967288 < uint32(ao-e0) {
		goto a
	}
	q = e6
	r = e7
bI:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ml)
	e8 = 2
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*uint16)(unsafe.Add(a, uint32(r+e8))) = uint16(mm)
	e9 = 4
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(q+e8))))
	*(*uint16)(unsafe.Add(a, uint32(r+e9))) = uint16(mn)
	fa = 6
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*uint16)(unsafe.Add(a, uint32(r+fa))) = uint16(mo)
	fb = 8
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(q+e9))))
	*(*uint16)(unsafe.Add(a, uint32(r+fb))) = uint16(mp)
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(r+10))) = uint16(mq)
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(q+fa))))
	*(*uint16)(unsafe.Add(a, uint32(r+12))) = uint16(mr)
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(r+14))) = uint16(ms)
	fc = q + fb
	if uint32(fc) < uint32(eV) {
		q = fc
		r = r + 16
		goto bI
	}
	goto a
t:
	if p != 1 {
		goto u
	}
	if al != 4 {
		goto u
	}
	if Z == 0 {
		goto bJ
	}
	if L&64 != 0 {
		goto bK
	}
	fd = 28
bL:
	fe = b + fd
bM:
	if Y == 0 {
		goto bN
	}
	if K&64 != 0 {
		goto bO
	}
	ff = 28
bP:
	cs = h + ff
bQ:
	fg = fe + o<<2
	bq = cs + ak
	fh = bq + e
	fi = bq + e&-4
	if uint32(fi) <= uint32(bq) {
		cu = fg
		ar = bq
		goto bR
	}
	ap = fg
	aq = bq
bS:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*int32)(unsafe.Add(a, uint32(ap))) = mv
	fj = 4
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	*(*int32)(unsafe.Add(a, uint32(ap+fj))) = mw
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = mx
	my = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = my
	fk = ap + 16
	ct = aq + fj
	if uint32(ct) < uint32(fi) {
		ap = fk
		aq = ct
		goto bS
	}
	cu = fk
	ar = ct
bR:
	if uint32(fh) <= uint32(ar) {
		goto a
	}
	fl = e + ak + cs
	fm = (fl - ar) & 7
	if fm != 0 {
		goto bT
	}
	fr = ar
	fs = cu
bU:
	if 4294967288 < uint32(ar-fl) {
		goto a
	}
	s = fr
	t = fs
bV:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(t))) = mA
	ft = 4
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*int32)(unsafe.Add(a, uint32(t+ft))) = mB
	fu = 8
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	*(*int32)(unsafe.Add(a, uint32(t+fu))) = mC
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = mD
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(s+ft))))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = mE
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = mF
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	*(*int32)(unsafe.Add(a, uint32(t+24))) = mG
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*int32)(unsafe.Add(a, uint32(t+28))) = mH
	fv = s + fu
	if uint32(fv) < uint32(fh) {
		s = fv
		t = t + 32
		goto bV
	}
	goto a
bw:
	me = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eS = me
	goto bz
bx:
	eR = 20
	goto by
bA:
	mf = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cn = mf
	goto bD
bB:
	eT = 20
	goto bC
bG:
	cq = ao
	cr = cp
	e2 = e1
bW:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	*(*uint16)(unsafe.Add(a, uint32(cr))) = uint16(mk)
	e3 = cr + 2
	e4 = cq + 1
	e5 = e2 + -1
	if e5 != 0 {
		cq = e4
		cr = e3
		e2 = e5
		goto bW
	}
	e6 = e4
	e7 = e3
	goto bH
u:
	if p != 2 {
		goto v
	}
	if al != 4 {
		goto v
	}
	if Z == 0 {
		goto bX
	}
	if L&64 != 0 {
		goto bY
	}
	fw = 28
bZ:
	fx = b + fw
b0:
	if Y == 0 {
		goto b1
	}
	if K&64 != 0 {
		goto b2
	}
	fy = 28
b3:
	fz = h + fy
b4:
	fA = fx + o<<2
	fB = 1
	br = fz + 0
	fC = br + e<<(uint(fB)%32)
	fD = br + e&2147483644<<(uint(fB)%32)
	if uint32(fD) <= uint32(br) {
		fH = fA
		cy = br
		goto b5
	}
	as = fA
	at = br
b6:
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	*(*int32)(unsafe.Add(a, uint32(as))) = mK
	fE = 4
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(at+2))))
	*(*int32)(unsafe.Add(a, uint32(as+fE))) = mL
	fF = 8
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(at+fE))))
	*(*int32)(unsafe.Add(a, uint32(as+fF))) = mM
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(at+6))))
	*(*int32)(unsafe.Add(a, uint32(as+12))) = mN
	fG = as + 16
	cx = at + fF
	if uint32(cx) < uint32(fD) {
		as = fG
		at = cx
		goto b6
	}
	fH = fG
	cy = cx
b5:
	if uint32(fC) <= uint32(cy) {
		goto a
	}
	cz = fH
	cA = cy
b7:
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	*(*int32)(unsafe.Add(a, uint32(cz))) = mO
	fI = cA + 2
	if uint32(fI) < uint32(fC) {
		cz = cz + 4
		cA = fI
		goto b7
	}
	goto a
bJ:
	mt = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fe = mt
	goto bM
bK:
	fd = 20
	goto bL
bN:
	mu = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cs = mu
	goto bQ
bO:
	ff = 20
	goto bP
bT:
	cv = ar
	cw = cu
	fn = fm
b8:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	*(*int32)(unsafe.Add(a, uint32(cw))) = mz
	fo = cw + 4
	fp = cv + 1
	fq = fn + -1
	if fq != 0 {
		cv = fp
		cw = fo
		fn = fq
		goto b8
	}
	fr = fp
	fs = fo
	goto bU
v:
	if p != 2 {
		goto w
	}
	if al != 1 {
		goto w
	}
	if Z == 0 {
		goto b9
	}
	if L&64 != 0 {
		goto ca
	}
	fJ = 28
cb:
	fK = b + fJ
cc:
	if Y == 0 {
		goto cd
	}
	if K&64 != 0 {
		goto ce
	}
	fL = 28
cf:
	fM = h + fL
cg:
	fN = fK + o
	fO = 1
	bs = fM + 0
	fP = bs + e<<(uint(fO)%32)
	fQ = bs + e&2147483644<<(uint(fO)%32)
	if uint32(fQ) <= uint32(bs) {
		fU = fN
		cC = bs
		goto ch
	}
	au = fN
	av = bs
ci:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(mR)
	fR = 2
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(av+fR))))
	*(*uint8)(unsafe.Add(a, uint32(au+1))) = uint8(mS)
	fS = 4
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(av+fS))))
	*(*uint8)(unsafe.Add(a, uint32(au+fR))) = uint8(mT)
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(av+6))))
	*(*uint8)(unsafe.Add(a, uint32(au+3))) = uint8(mU)
	fT = au + fS
	cB = av + 8
	if uint32(cB) < uint32(fQ) {
		au = fT
		av = cB
		goto ci
	}
	fU = fT
	cC = cB
ch:
	if uint32(fP) <= uint32(cC) {
		goto a
	}
	cD = fU
	cE = cC
cj:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(mV)
	fV = cE + 2
	if uint32(fV) < uint32(fP) {
		cD = cD + 1
		cE = fV
		goto cj
	}
	goto a
bX:
	mI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fx = mI
	goto b0
bY:
	fw = 20
	goto bZ
b1:
	mJ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	fz = mJ
	goto b4
b2:
	fy = 20
	goto b3
w:
	if p != 4 {
		goto x
	}
	if al != 1 {
		goto x
	}
	if Z == 0 {
		goto ck
	}
	if L&64 != 0 {
		goto cl
	}
	fW = 28
cm:
	fX = b + fW
cn:
	if Y == 0 {
		goto co
	}
	if K&64 != 0 {
		goto cp
	}
	fY = 28
cq:
	fZ = h + fY
cr:
	f0 = fX + o
	f1 = 2
	bt = fZ + 0
	f2 = bt + e<<(uint(f1)%32)
	f3 = bt + e&1073741820<<(uint(f1)%32)
	if uint32(f3) <= uint32(bt) {
		f6 = f0
		cG = bt
		goto cs
	}
	aw = f0
	ax = bt
ct:
	mY = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(mY)
	f4 = 4
	mZ = *(*int32)(unsafe.Add(a, uint32(ax+f4)))
	*(*uint8)(unsafe.Add(a, uint32(aw+1))) = uint8(mZ)
	m0 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	*(*uint8)(unsafe.Add(a, uint32(aw+2))) = uint8(m0)
	m1 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	*(*uint8)(unsafe.Add(a, uint32(aw+3))) = uint8(m1)
	f5 = aw + f4
	cF = ax + 16
	if uint32(cF) < uint32(f3) {
		aw = f5
		ax = cF
		goto ct
	}
	f6 = f5
	cG = cF
cs:
	if uint32(f2) <= uint32(cG) {
		goto a
	}
	cH = f6
	cI = cG
cu:
	m2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(m2)
	f7 = cI + 4
	if uint32(f7) < uint32(f2) {
		cH = cH + 1
		cI = f7
		goto cu
	}
	goto a
b9:
	mP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fK = mP
	goto cc
ca:
	fJ = 20
	goto cb
cd:
	mQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	fM = mQ
	goto cg
ce:
	fL = 20
	goto cf
x:
	if Z == 0 {
		goto cv
	}
	if L&64 != 0 {
		goto cw
	}
	f8 = 28
cx:
	f9 = b + f8
cy:
	if Y == 0 {
		goto cz
	}
	if K&64 != 0 {
		goto cA
	}
	ga = 28
cB:
	gb = h + ga
cC:
	gc = f9 + o<<1
	gd = 2
	bu = gb + 0
	ge = bu + e<<(uint(gd)%32)
	gf = bu + e&1073741820<<(uint(gd)%32)
	if uint32(gf) <= uint32(bu) {
		gj = gc
		cK = bu
		goto cD
	}
	ay = gc
	az = bu
cE:
	m5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(m5)
	gg = 4
	m6 = *(*int32)(unsafe.Add(a, uint32(az+gg)))
	*(*uint16)(unsafe.Add(a, uint32(ay+2))) = uint16(m6)
	gh = 8
	m7 = *(*int32)(unsafe.Add(a, uint32(az+gh)))
	*(*uint16)(unsafe.Add(a, uint32(ay+gg))) = uint16(m7)
	m8 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*uint16)(unsafe.Add(a, uint32(ay+6))) = uint16(m8)
	gi = ay + gh
	cJ = az + 16
	if uint32(cJ) < uint32(gf) {
		ay = gi
		az = cJ
		goto cE
	}
	gj = gi
	cK = cJ
cD:
	if uint32(ge) <= uint32(cK) {
		goto a
	}
	cL = gj
	cM = cK
cF:
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(m9)
	gk = cM + 4
	if uint32(gk) < uint32(ge) {
		cL = cL + 2
		cM = gk
		goto cF
	}
	goto a
ck:
	mW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fX = mW
	goto cn
cl:
	fW = 20
	goto cm
co:
	mX = *(*int32)(unsafe.Add(a, uint32(h+28)))
	fZ = mX
	goto cr
cp:
	fY = 20
	goto cq
cv:
	m3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f9 = m3
	goto cy
cw:
	f8 = 20
	goto cx
cz:
	m4 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	gb = m4
	goto cC
cA:
	ga = 20
	goto cB
b:
	goto k
a3:
	na = *(*int32)(unsafe.Add(a, uint32(i+28)))
	gp = na
	goto a6
a4:
	gn = 20
	goto a5
a7:
	nb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gs = nb
	goto ba
a8:
	gr = 20
	goto a9
bb:
	nc = base.B2i32(O != 1)
	if O != 1 {
		goto y
	}
	if aA != 2 {
		goto y
	}
	if ab == 0 {
		goto cG
	}
	if P&64 != 0 {
		goto cH
	}
	gv = 28
cI:
	gw = b + gv
cJ:
	gx = 0
	if aa == gx {
		goto cK
	}
	if N&64 != 0 {
		goto cL
	}
	gy = 28
cM:
	cN = i + gy
cN:
	gz = gw + gx
	bv = cN + W
	gA = bv + f
	gB = bv + f&-4
	if uint32(gB) <= uint32(bv) {
		cP = gz
		aD = bv
		goto cO
	}
	aB = gz
	aC = bv
cP:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(nf)
	gC = 2
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	*(*uint16)(unsafe.Add(a, uint32(aB+gC))) = uint16(ng)
	gD = 4
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(aC+gC))))
	*(*uint16)(unsafe.Add(a, uint32(aB+gD))) = uint16(nh)
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aC+3))))
	*(*uint16)(unsafe.Add(a, uint32(aB+6))) = uint16(ni)
	gE = aB + 8
	cO = aC + gD
	if uint32(cO) < uint32(gB) {
		aB = gE
		aC = cO
		goto cP
	}
	cP = gE
	aD = cO
cO:
	if uint32(gA) <= uint32(aD) {
		goto b
	}
	gF = f + W + cN
	gG = (gF - aD) & 7
	if gG != 0 {
		goto cQ
	}
	gL = aD
	gM = cP
cR:
	if 4294967288 < uint32(aD-gF) {
		goto b
	}
	u = gL
	v = gM
cS:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(nk)
	gN = 2
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*uint16)(unsafe.Add(a, uint32(v+gN))) = uint16(nl)
	gO = 4
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(u+gN))))
	*(*uint16)(unsafe.Add(a, uint32(v+gO))) = uint16(nm)
	gP = 6
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*uint16)(unsafe.Add(a, uint32(v+gP))) = uint16(nn)
	gQ = 8
	no = int32(*(*uint8)(unsafe.Add(a, uint32(u+gO))))
	*(*uint16)(unsafe.Add(a, uint32(v+gQ))) = uint16(no)
	np = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(np)
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(u+gP))))
	*(*uint16)(unsafe.Add(a, uint32(v+12))) = uint16(nq)
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+14))) = uint16(nr)
	gR = u + gQ
	if uint32(gR) < uint32(gA) {
		u = gR
		v = v + 16
		goto cS
	}
	goto b
y:
	if O != 1 {
		goto z
	}
	if aA != 4 {
		goto z
	}
	if ab == 0 {
		goto cT
	}
	if P&64 != 0 {
		goto cU
	}
	gS = 28
cV:
	gT = b + gS
cW:
	gU = 0
	if aa == gU {
		goto cX
	}
	if N&64 != 0 {
		goto cY
	}
	gV = 28
cZ:
	cS = i + gV
c0:
	gW = gT + gU
	bw = cS + W
	gX = bw + f
	gY = bw + f&-4
	if uint32(gY) <= uint32(bw) {
		cU = gW
		aG = bw
		goto c1
	}
	aE = gW
	aF = bw
c2:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = nu
	gZ = 4
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	*(*int32)(unsafe.Add(a, uint32(aE+gZ))) = nv
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+2))))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = nw
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = nx
	g0 = aE + 16
	cT = aF + gZ
	if uint32(cT) < uint32(gY) {
		aE = g0
		aF = cT
		goto c2
	}
	cU = g0
	aG = cT
c1:
	if uint32(gX) <= uint32(aG) {
		goto b
	}
	g1 = f + W + cS
	g2 = (g1 - aG) & 7
	if g2 != 0 {
		goto c3
	}
	g7 = aG
	g8 = cU
c4:
	if 4294967288 < uint32(aG-g1) {
		goto b
	}
	w = g7
	x = g8
c5:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(x))) = nz
	g9 = 4
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*int32)(unsafe.Add(a, uint32(x+g9))) = nA
	ha = 8
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(x+ha))) = nB
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(w+g9))))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = nD
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*int32)(unsafe.Add(a, uint32(x+20))) = nE
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(x+24))) = nF
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*int32)(unsafe.Add(a, uint32(x+28))) = nG
	hb = w + ha
	if uint32(hb) < uint32(gX) {
		w = hb
		x = x + 32
		goto c5
	}
	goto b
cG:
	nd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gw = nd
	goto cJ
cH:
	gv = 20
	goto cI
cK:
	ne = *(*int32)(unsafe.Add(a, uint32(i+28)))
	cN = ne
	goto cN
cL:
	gy = 20
	goto cM
cQ:
	cQ = aD
	cR = cP
	gH = gG
c6:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	*(*uint16)(unsafe.Add(a, uint32(cR))) = uint16(nj)
	gI = cR + 2
	gJ = cQ + 1
	gK = gH + -1
	if gK != 0 {
		cQ = gJ
		cR = gI
		gH = gK
		goto c6
	}
	gL = gJ
	gM = gI
	goto cR
z:
	if O != 2 {
		goto A
	}
	if aA != 4 {
		goto A
	}
	if ab == 0 {
		goto c7
	}
	if P&64 != 0 {
		goto c8
	}
	hc = 28
c9:
	hd = b + hc
da:
	he = 0
	if aa == he {
		goto db
	}
	if N&64 != 0 {
		goto dc
	}
	hf = 28
dd:
	hg = i + hf
de:
	hh = hd + he
	hi = 1
	bx = hg + 0
	hj = bx + f<<(uint(hi)%32)
	hk = bx + f&2147483644<<(uint(hi)%32)
	if uint32(hk) <= uint32(bx) {
		ho = hh
		cY = bx
		goto df
	}
	aH = hh
	aI = bx
dg:
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = nJ
	hl = 4
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(aI+2))))
	*(*int32)(unsafe.Add(a, uint32(aH+hl))) = nK
	hm = 8
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(aI+hl))))
	*(*int32)(unsafe.Add(a, uint32(aH+hm))) = nL
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(aI+6))))
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = nM
	hn = aH + 16
	cX = aI + hm
	if uint32(cX) < uint32(hk) {
		aH = hn
		aI = cX
		goto dg
	}
	ho = hn
	cY = cX
df:
	if uint32(hj) <= uint32(cY) {
		goto b
	}
	cZ = ho
	c0 = cY
dh:
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nN
	hp = c0 + 2
	if uint32(hp) < uint32(hj) {
		cZ = cZ + 4
		c0 = hp
		goto dh
	}
	goto b
cT:
	ns = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gT = ns
	goto cW
cU:
	gS = 20
	goto cV
cX:
	nt = *(*int32)(unsafe.Add(a, uint32(i+28)))
	cS = nt
	goto c0
cY:
	gV = 20
	goto cZ
c3:
	cV = aG
	cW = cU
	g3 = g2
di:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ny
	g4 = cW + 4
	g5 = cV + 1
	g6 = g3 + -1
	if g6 != 0 {
		cV = g5
		cW = g4
		g3 = g6
		goto di
	}
	g7 = g5
	g8 = g4
	goto c4
A:
	if O != 2 {
		goto B
	}
	if aA != 1 {
		goto B
	}
	if ab == 0 {
		goto dj
	}
	if P&64 != 0 {
		goto dk
	}
	hq = 28
dl:
	hr = b + hq
dm:
	if aa == 0 {
		goto dn
	}
	if N&64 != 0 {
		goto do
	}
	hs = 28
dp:
	ht = i + hs
dq:
	hu = hr + W
	hv = 1
	by = ht + 0
	hw = by + f<<(uint(hv)%32)
	hx = by + f&2147483644<<(uint(hv)%32)
	if uint32(hx) <= uint32(by) {
		hB = hu
		c2 = by
		goto dr
	}
	aJ = hu
	aK = by
ds:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(nQ)
	hy = 2
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hy))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(nR)
	hz = 4
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hz))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+hy))) = uint8(nS)
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(aK+6))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+3))) = uint8(nT)
	hA = aJ + hz
	c1 = aK + 8
	if uint32(c1) < uint32(hx) {
		aJ = hA
		aK = c1
		goto ds
	}
	hB = hA
	c2 = c1
dr:
	if uint32(hw) <= uint32(c2) {
		goto b
	}
	c3 = hB
	c4 = c2
dt:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(nU)
	hC = c4 + 2
	if uint32(hC) < uint32(hw) {
		c3 = c3 + 1
		c4 = hC
		goto dt
	}
	goto b
c7:
	nH = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hd = nH
	goto da
c8:
	hc = 20
	goto c9
db:
	nI = *(*int32)(unsafe.Add(a, uint32(i+28)))
	hg = nI
	goto de
dc:
	hf = 20
	goto dd
B:
	if O != 4 {
		goto C
	}
	if aA != 1 {
		goto C
	}
	if ab == 0 {
		goto du
	}
	if P&64 != 0 {
		goto dv
	}
	hD = 28
dw:
	hE = b + hD
dx:
	if aa == 0 {
		goto dy
	}
	if N&64 != 0 {
		goto dz
	}
	hF = 28
dA:
	hG = i + hF
dB:
	hH = hE + W
	hI = 2
	bz = hG + 0
	hJ = bz + f<<(uint(hI)%32)
	hK = bz + f&1073741820<<(uint(hI)%32)
	if uint32(hK) <= uint32(bz) {
		hN = hH
		c6 = bz
		goto dC
	}
	aL = hH
	aM = bz
dD:
	nX = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(nX)
	hL = 4
	nY = *(*int32)(unsafe.Add(a, uint32(aM+hL)))
	*(*uint8)(unsafe.Add(a, uint32(aL+1))) = uint8(nY)
	nZ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	*(*uint8)(unsafe.Add(a, uint32(aL+2))) = uint8(nZ)
	n0 = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*uint8)(unsafe.Add(a, uint32(aL+3))) = uint8(n0)
	hM = aL + hL
	c5 = aM + 16
	if uint32(c5) < uint32(hK) {
		aL = hM
		aM = c5
		goto dD
	}
	hN = hM
	c6 = c5
dC:
	if uint32(hJ) <= uint32(c6) {
		goto b
	}
	c7 = hN
	c8 = c6
dE:
	n1 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(n1)
	hO = c8 + 4
	if uint32(hO) < uint32(hJ) {
		c7 = c7 + 1
		c8 = hO
		goto dE
	}
	goto b
dj:
	nO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hr = nO
	goto dm
dk:
	hq = 20
	goto dl
dn:
	nP = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ht = nP
	goto dq
do:
	hs = 20
	goto dp
C:
	if ab == 0 {
		goto dF
	}
	if P&64 != 0 {
		goto dG
	}
	hP = 28
dH:
	hQ = b + hP
dI:
	hR = 0
	if aa == hR {
		goto dJ
	}
	if N&64 != 0 {
		goto dK
	}
	hS = 28
dL:
	hT = i + hS
dM:
	hU = hQ + hR
	hV = 2
	bA = hT + 0
	hW = bA + f<<(uint(hV)%32)
	hX = bA + f&1073741820<<(uint(hV)%32)
	if uint32(hX) <= uint32(bA) {
		h1 = hU
		da = bA
		goto dN
	}
	aN = hU
	aO = bA
dO:
	n4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(n4)
	hY = 4
	n5 = *(*int32)(unsafe.Add(a, uint32(aO+hY)))
	*(*uint16)(unsafe.Add(a, uint32(aN+2))) = uint16(n5)
	hZ = 8
	n6 = *(*int32)(unsafe.Add(a, uint32(aO+hZ)))
	*(*uint16)(unsafe.Add(a, uint32(aN+hY))) = uint16(n6)
	n7 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*uint16)(unsafe.Add(a, uint32(aN+6))) = uint16(n7)
	h0 = aN + hZ
	c9 = aO + 16
	if uint32(c9) < uint32(hX) {
		aN = h0
		aO = c9
		goto dO
	}
	h1 = h0
	da = c9
dN:
	if uint32(hW) <= uint32(da) {
		goto b
	}
	db = h1
	dc = da
dP:
	n8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(n8)
	h2 = dc + 4
	if uint32(h2) < uint32(hW) {
		db = db + 2
		dc = h2
		goto dP
	}
	goto b
du:
	nV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hE = nV
	goto dx
dv:
	hD = 20
	goto dw
dy:
	nW = *(*int32)(unsafe.Add(a, uint32(i+28)))
	hG = nW
	goto dB
dz:
	hF = 20
	goto dA
dF:
	n2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hQ = n2
	goto dI
dG:
	hP = 20
	goto dH
dJ:
	n3 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	hT = n3
	goto dM
dK:
	hS = 20
	goto dL
c:
	goto r
bd:
	n9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h5 = n9
	goto bg
be:
	h4 = 20
	goto bf
bh:
	oa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h8 = oa
	goto bk
bi:
	h7 = 20
	goto bj
bl:
	ob = base.B2i32(y != 1)
	if y != 1 {
		goto D
	}
	if aQ != 2 {
		goto D
	}
	if ad == 0 {
		goto dQ
	}
	if S&64 != 0 {
		goto dR
	}
	ia = 28
dS:
	ib = b + ia
dT:
	if ac == 0 {
		goto dU
	}
	if R&64 != 0 {
		goto dV
	}
	ic = 28
dW:
	de = c + ic
dX:
	id = ib + Q<<1
	bB = de + aP
	ie = bB + d
	ig = bB + d&-4
	if uint32(ig) <= uint32(bB) {
		dg = id
		aT = bB
		goto dY
	}
	aR = id
	aS = bB
dZ:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(oe)
	ih = 2
	of = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	*(*uint16)(unsafe.Add(a, uint32(aR+ih))) = uint16(of)
	ii = 4
	og = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ih))))
	*(*uint16)(unsafe.Add(a, uint32(aR+ii))) = uint16(og)
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(aS+3))))
	*(*uint16)(unsafe.Add(a, uint32(aR+6))) = uint16(oh)
	ij = aR + 8
	df = aS + ii
	if uint32(df) < uint32(ig) {
		aR = ij
		aS = df
		goto dZ
	}
	dg = ij
	aT = df
dY:
	if uint32(ie) <= uint32(aT) {
		goto c
	}
	ik = d + aP + de
	il = (ik - aT) & 7
	if il != 0 {
		goto d0
	}
	iq = aT
	ir = dg
d1:
	if 4294967288 < uint32(aT-ik) {
		goto c
	}
	z = iq
	A = ir
d2:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(oj)
	is = 2
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	*(*uint16)(unsafe.Add(a, uint32(A+is))) = uint16(ok)
	it = 4
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(z+is))))
	*(*uint16)(unsafe.Add(a, uint32(A+it))) = uint16(ol)
	iu = 6
	om = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	*(*uint16)(unsafe.Add(a, uint32(A+iu))) = uint16(om)
	iv = 8
	on = int32(*(*uint8)(unsafe.Add(a, uint32(z+it))))
	*(*uint16)(unsafe.Add(a, uint32(A+iv))) = uint16(on)
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	*(*uint16)(unsafe.Add(a, uint32(A+10))) = uint16(oo)
	op = int32(*(*uint8)(unsafe.Add(a, uint32(z+iu))))
	*(*uint16)(unsafe.Add(a, uint32(A+12))) = uint16(op)
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(z+7))))
	*(*uint16)(unsafe.Add(a, uint32(A+14))) = uint16(oq)
	iw = z + iv
	if uint32(iw) < uint32(ie) {
		z = iw
		A = A + 16
		goto d2
	}
	goto c
D:
	if y != 1 {
		goto E
	}
	if aQ != 4 {
		goto E
	}
	if ad == 0 {
		goto d3
	}
	if S&64 != 0 {
		goto d4
	}
	ix = 28
d5:
	iy = b + ix
d6:
	if ac == 0 {
		goto d7
	}
	if R&64 != 0 {
		goto d8
	}
	iz = 28
d9:
	dj = c + iz
ea:
	iA = iy + Q<<2
	bC = dj + aP
	iB = bC + d
	iC = bC + d&-4
	if uint32(iC) <= uint32(bC) {
		dl = iA
		aW = bC
		goto eb
	}
	aU = iA
	aV = bC
ec:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ot
	iD = 4
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	*(*int32)(unsafe.Add(a, uint32(aU+iD))) = ou
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = ov
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = ow
	iE = aU + 16
	dk = aV + iD
	if uint32(dk) < uint32(iC) {
		aU = iE
		aV = dk
		goto ec
	}
	dl = iE
	aW = dk
eb:
	if uint32(iB) <= uint32(aW) {
		goto c
	}
	iF = d + aP + dj
	iG = (iF - aW) & 7
	if iG != 0 {
		goto ed
	}
	iL = aW
	iM = dl
ee:
	if 4294967288 < uint32(aW-iF) {
		goto c
	}
	B = iL
	C = iM
ef:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int32)(unsafe.Add(a, uint32(C))) = oy
	iN = 4
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*int32)(unsafe.Add(a, uint32(C+iN))) = oz
	iO = 8
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	*(*int32)(unsafe.Add(a, uint32(C+iO))) = oA
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = oB
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(B+iN))))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = oC
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = oD
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	*(*int32)(unsafe.Add(a, uint32(C+24))) = oE
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(B+7))))
	*(*int32)(unsafe.Add(a, uint32(C+28))) = oF
	iP = B + iO
	if uint32(iP) < uint32(iB) {
		B = iP
		C = C + 32
		goto ef
	}
	goto c
dQ:
	oc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ib = oc
	goto dT
dR:
	ia = 20
	goto dS
dU:
	od = *(*int32)(unsafe.Add(a, uint32(c+28)))
	de = od
	goto dX
dV:
	ic = 20
	goto dW
d0:
	dh = aT
	di = dg
	im = il
eg:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(oi)
	in = di + 2
	io = dh + 1
	ip = im + -1
	if ip != 0 {
		dh = io
		di = in
		im = ip
		goto eg
	}
	iq = io
	ir = in
	goto d1
E:
	if y != 2 {
		goto F
	}
	if aQ != 4 {
		goto F
	}
	if ad == 0 {
		goto eh
	}
	if S&64 != 0 {
		goto ei
	}
	iQ = 28
ej:
	iR = b + iQ
ek:
	if ac == 0 {
		goto el
	}
	if R&64 != 0 {
		goto em
	}
	iS = 28
en:
	iT = c + iS
eo:
	iU = iR + Q<<2
	iV = 1
	bD = iT + 0
	iW = bD + d<<(uint(iV)%32)
	iX = bD + d&2147483644<<(uint(iV)%32)
	if uint32(iX) <= uint32(bD) {
		i1 = iU
		dp = bD
		goto ep
	}
	aX = iU
	aY = bD
eq:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	*(*int32)(unsafe.Add(a, uint32(aX))) = oI
	iY = 4
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(aY+2))))
	*(*int32)(unsafe.Add(a, uint32(aX+iY))) = oJ
	iZ = 8
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(aY+iY))))
	*(*int32)(unsafe.Add(a, uint32(aX+iZ))) = oK
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(aY+6))))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = oL
	i0 = aX + 16
	do = aY + iZ
	if uint32(do) < uint32(iX) {
		aX = i0
		aY = do
		goto eq
	}
	i1 = i0
	dp = do
ep:
	if uint32(iW) <= uint32(dp) {
		goto c
	}
	dq = i1
	dr = dp
er:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	*(*int32)(unsafe.Add(a, uint32(dq))) = oM
	i2 = dr + 2
	if uint32(i2) < uint32(iW) {
		dq = dq + 4
		dr = i2
		goto er
	}
	goto c
d3:
	or = *(*int32)(unsafe.Add(a, uint32(b+28)))
	iy = or
	goto d6
d4:
	ix = 20
	goto d5
d7:
	os = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dj = os
	goto ea
d8:
	iz = 20
	goto d9
ed:
	dm = aW
	dn = dl
	iH = iG
es:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ox
	iI = dn + 4
	iJ = dm + 1
	iK = iH + -1
	if iK != 0 {
		dm = iJ
		dn = iI
		iH = iK
		goto es
	}
	iL = iJ
	iM = iI
	goto ee
F:
	if y != 2 {
		goto G
	}
	if aQ != 1 {
		goto G
	}
	if ad == 0 {
		goto et
	}
	if S&64 != 0 {
		goto eu
	}
	i3 = 28
ev:
	i4 = b + i3
ew:
	if ac == 0 {
		goto ex
	}
	if R&64 != 0 {
		goto ey
	}
	i5 = 28
ez:
	i6 = c + i5
eA:
	i7 = i4 + Q
	i8 = 1
	bE = i6 + 0
	i9 = bE + d<<(uint(i8)%32)
	ja = bE + d&2147483644<<(uint(i8)%32)
	if uint32(ja) <= uint32(bE) {
		je = i7
		dt = bE
		goto eB
	}
	aZ = i7
	a0 = bE
eC:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(oP)
	jb = 2
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0+jb))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+1))) = uint8(oQ)
	jc = 4
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(a0+jc))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+jb))) = uint8(oR)
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(a0+6))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+3))) = uint8(oS)
	jd = aZ + jc
	ds = a0 + 8
	if uint32(ds) < uint32(ja) {
		aZ = jd
		a0 = ds
		goto eC
	}
	je = jd
	dt = ds
eB:
	if uint32(i9) <= uint32(dt) {
		goto c
	}
	du = je
	dv = dt
eD:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(oT)
	jf = dv + 2
	if uint32(jf) < uint32(i9) {
		du = du + 1
		dv = jf
		goto eD
	}
	goto c
eh:
	oG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	iR = oG
	goto ek
ei:
	iQ = 20
	goto ej
el:
	oH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	iT = oH
	goto eo
em:
	iS = 20
	goto en
G:
	if y != 4 {
		goto H
	}
	if aQ != 1 {
		goto H
	}
	if ad == 0 {
		goto eE
	}
	if S&64 != 0 {
		goto eF
	}
	jg = 28
eG:
	jh = b + jg
eH:
	if ac == 0 {
		goto eI
	}
	if R&64 != 0 {
		goto eJ
	}
	ji = 28
eK:
	jj = c + ji
eL:
	jk = jh + Q
	jl = 2
	bF = jj + 0
	jm = bF + d<<(uint(jl)%32)
	jn = bF + d&1073741820<<(uint(jl)%32)
	if uint32(jn) <= uint32(bF) {
		jq = jk
		dx = bF
		goto eM
	}
	a1 = jk
	a2 = bF
eN:
	oW = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(oW)
	jo = 4
	oX = *(*int32)(unsafe.Add(a, uint32(a2+jo)))
	*(*uint8)(unsafe.Add(a, uint32(a1+1))) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	*(*uint8)(unsafe.Add(a, uint32(a1+2))) = uint8(oY)
	oZ = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*uint8)(unsafe.Add(a, uint32(a1+3))) = uint8(oZ)
	jp = a1 + jo
	dw = a2 + 16
	if uint32(dw) < uint32(jn) {
		a1 = jp
		a2 = dw
		goto eN
	}
	jq = jp
	dx = dw
eM:
	if uint32(jm) <= uint32(dx) {
		goto c
	}
	dy = jq
	dz = dx
eO:
	o0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(o0)
	jr = dz + 4
	if uint32(jr) < uint32(jm) {
		dy = dy + 1
		dz = jr
		goto eO
	}
	goto c
et:
	oN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i4 = oN
	goto ew
eu:
	i3 = 20
	goto ev
ex:
	oO = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i6 = oO
	goto eA
ey:
	i5 = 20
	goto ez
H:
	if ad == 0 {
		goto eP
	}
	if S&64 != 0 {
		goto eQ
	}
	js = 28
eR:
	jt = b + js
eS:
	if ac == 0 {
		goto eT
	}
	if R&64 != 0 {
		goto eU
	}
	ju = 28
eV:
	jv = c + ju
eW:
	jw = jt + Q<<1
	jx = 2
	bG = jv + 0
	jy = bG + d<<(uint(jx)%32)
	jz = bG + d&1073741820<<(uint(jx)%32)
	if uint32(jz) <= uint32(bG) {
		jD = jw
		dB = bG
		goto eX
	}
	a3 = jw
	a4 = bG
eY:
	o3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(o3)
	jA = 4
	o4 = *(*int32)(unsafe.Add(a, uint32(a4+jA)))
	*(*uint16)(unsafe.Add(a, uint32(a3+2))) = uint16(o4)
	jB = 8
	o5 = *(*int32)(unsafe.Add(a, uint32(a4+jB)))
	*(*uint16)(unsafe.Add(a, uint32(a3+jA))) = uint16(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*uint16)(unsafe.Add(a, uint32(a3+6))) = uint16(o6)
	jC = a3 + jB
	dA = a4 + 16
	if uint32(dA) < uint32(jz) {
		a3 = jC
		a4 = dA
		goto eY
	}
	jD = jC
	dB = dA
eX:
	if uint32(jy) <= uint32(dB) {
		goto c
	}
	dC = jD
	dD = dB
eZ:
	o7 = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(o7)
	jE = dD + 4
	if uint32(jE) < uint32(jy) {
		dC = dC + 2
		dD = jE
		goto eZ
	}
	goto c
eE:
	oU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	jh = oU
	goto eH
eF:
	jg = 20
	goto eG
eI:
	oV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	jj = oV
	goto eL
eJ:
	ji = 20
	goto eK
eP:
	o1 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	jt = o1
	goto eS
eQ:
	js = 20
	goto eR
eT:
	o2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	jv = o2
	goto eW
eU:
	ju = 20
	goto eV
d:
	goto s
bn:
	o8 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	jG = o8
	goto bq
bo:
	jF = 20
	goto bp
br:
	o9 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	jJ = o9
	goto bu
bs:
	jI = 20
	goto bt
bv:
	pa = base.B2i32(D != 1)
	if D != 1 {
		goto I
	}
	if a6 != 2 {
		goto I
	}
	if af == 0 {
		goto e0
	}
	if V&64 != 0 {
		goto e1
	}
	jL = 28
e2:
	jM = b + jL
e3:
	if ae == 0 {
		goto e4
	}
	if U&64 != 0 {
		goto e5
	}
	jN = 28
e6:
	dE = j + jN
e7:
	jO = jM + T<<1
	bH = dE + a5
	jP = bH + g
	jQ = bH + g&-4
	if uint32(jQ) <= uint32(bH) {
		dG = jO
		a9 = bH
		goto e8
	}
	a7 = jO
	a8 = bH
e9:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(pd)
	jR = 2
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(a8+1))))
	*(*uint16)(unsafe.Add(a, uint32(a7+jR))) = uint16(pe)
	jS = 4
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(a8+jR))))
	*(*uint16)(unsafe.Add(a, uint32(a7+jS))) = uint16(pf)
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(a8+3))))
	*(*uint16)(unsafe.Add(a, uint32(a7+6))) = uint16(pg)
	jT = a7 + 8
	dF = a8 + jS
	if uint32(dF) < uint32(jQ) {
		a7 = jT
		a8 = dF
		goto e9
	}
	dG = jT
	a9 = dF
e8:
	if uint32(jP) <= uint32(a9) {
		goto d
	}
	jU = g + a5 + dE
	jV = (jU - a9) & 7
	if jV != 0 {
		goto fa
	}
	j0 = a9
	j1 = dG
fb:
	if 4294967288 < uint32(a9-jU) {
		goto d
	}
	E = j0
	F = j1
fc:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(pi)
	j2 = 2
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	*(*uint16)(unsafe.Add(a, uint32(F+j2))) = uint16(pj)
	j3 = 4
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(E+j2))))
	*(*uint16)(unsafe.Add(a, uint32(F+j3))) = uint16(pk)
	j4 = 6
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	*(*uint16)(unsafe.Add(a, uint32(F+j4))) = uint16(pl)
	j5 = 8
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(E+j3))))
	*(*uint16)(unsafe.Add(a, uint32(F+j5))) = uint16(pm)
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	*(*uint16)(unsafe.Add(a, uint32(F+10))) = uint16(pn)
	po = int32(*(*uint8)(unsafe.Add(a, uint32(E+j4))))
	*(*uint16)(unsafe.Add(a, uint32(F+12))) = uint16(po)
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(E+7))))
	*(*uint16)(unsafe.Add(a, uint32(F+14))) = uint16(pp)
	j6 = E + j5
	if uint32(j6) < uint32(jP) {
		E = j6
		F = F + 16
		goto fc
	}
	goto d
I:
	if D != 1 {
		goto J
	}
	if a6 != 4 {
		goto J
	}
	if af == 0 {
		goto fd
	}
	if V&64 != 0 {
		goto fe
	}
	j7 = 28
ff:
	j8 = b + j7
fg:
	if ae == 0 {
		goto fh
	}
	if U&64 != 0 {
		goto fi
	}
	j9 = 28
fj:
	dJ = j + j9
fk:
	ka = j8 + T<<2
	bI = dJ + a5
	kb = bI + g
	kc = bI + g&-4
	if uint32(kc) <= uint32(bI) {
		dL = ka
		bc = bI
		goto fl
	}
	ba = ka
	bb = bI
fm:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ps
	kd = 4
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bb+1))))
	*(*int32)(unsafe.Add(a, uint32(ba+kd))) = pt
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = pu
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bb+3))))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = pv
	ke = ba + 16
	dK = bb + kd
	if uint32(dK) < uint32(kc) {
		ba = ke
		bb = dK
		goto fm
	}
	dL = ke
	bc = dK
fl:
	if uint32(kb) <= uint32(bc) {
		goto d
	}
	kf = g + a5 + dJ
	kg = (kf - bc) & 7
	if kg != 0 {
		goto fn
	}
	kl = bc
	km = dL
fo:
	if 4294967288 < uint32(bc-kf) {
		goto d
	}
	G = kl
	H = km
fp:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(H))) = px
	kn = 4
	py = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*int32)(unsafe.Add(a, uint32(H+kn))) = py
	ko = 8
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	*(*int32)(unsafe.Add(a, uint32(H+ko))) = pz
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = pA
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(G+kn))))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = pB
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*int32)(unsafe.Add(a, uint32(H+20))) = pC
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	*(*int32)(unsafe.Add(a, uint32(H+24))) = pD
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*int32)(unsafe.Add(a, uint32(H+28))) = pE
	kp = G + ko
	if uint32(kp) < uint32(kb) {
		G = kp
		H = H + 32
		goto fp
	}
	goto d
e0:
	pb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	jM = pb
	goto e3
e1:
	jL = 20
	goto e2
e4:
	pc = *(*int32)(unsafe.Add(a, uint32(j+28)))
	dE = pc
	goto e7
e5:
	jN = 20
	goto e6
fa:
	dH = a9
	dI = dG
	jW = jV
fq:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	*(*uint16)(unsafe.Add(a, uint32(dI))) = uint16(ph)
	jX = dI + 2
	jY = dH + 1
	jZ = jW + -1
	if jZ != 0 {
		dH = jY
		dI = jX
		jW = jZ
		goto fq
	}
	j0 = jY
	j1 = jX
	goto fb
J:
	if D != 2 {
		goto K
	}
	if a6 != 4 {
		goto K
	}
	if af == 0 {
		goto fr
	}
	if V&64 != 0 {
		goto fs
	}
	kq = 28
ft:
	kr = b + kq
fu:
	if ae == 0 {
		goto fv
	}
	if U&64 != 0 {
		goto fw
	}
	ks = 28
fx:
	kt = j + ks
fy:
	ku = kr + T<<2
	kv = 1
	bJ = kt + 0
	kw = bJ + g<<(uint(kv)%32)
	kx = bJ + g&2147483644<<(uint(kv)%32)
	if uint32(kx) <= uint32(bJ) {
		kB = ku
		dP = bJ
		goto fz
	}
	bd = ku
	be = bJ
fA:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = pH
	ky = 4
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(be+2))))
	*(*int32)(unsafe.Add(a, uint32(bd+ky))) = pI
	kz = 8
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(be+ky))))
	*(*int32)(unsafe.Add(a, uint32(bd+kz))) = pJ
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(be+6))))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = pK
	kA = bd + 16
	dO = be + kz
	if uint32(dO) < uint32(kx) {
		bd = kA
		be = dO
		goto fA
	}
	kB = kA
	dP = dO
fz:
	if uint32(kw) <= uint32(dP) {
		goto d
	}
	dQ = kB
	dR = dP
fB:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pL
	kC = dR + 2
	if uint32(kC) < uint32(kw) {
		dQ = dQ + 4
		dR = kC
		goto fB
	}
	goto d
fd:
	pq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	j8 = pq
	goto fg
fe:
	j7 = 20
	goto ff
fh:
	pr = *(*int32)(unsafe.Add(a, uint32(j+28)))
	dJ = pr
	goto fk
fi:
	j9 = 20
	goto fj
fn:
	dM = bc
	dN = dL
	kh = kg
fC:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*int32)(unsafe.Add(a, uint32(dN))) = pw
	ki = dN + 4
	kj = dM + 1
	kk = kh + -1
	if kk != 0 {
		dM = kj
		dN = ki
		kh = kk
		goto fC
	}
	kl = kj
	km = ki
	goto fo
K:
	if D != 2 {
		goto L
	}
	if a6 != 1 {
		goto L
	}
	if af == 0 {
		goto fD
	}
	if V&64 != 0 {
		goto fE
	}
	kD = 28
fF:
	kE = b + kD
fG:
	if ae == 0 {
		goto fH
	}
	if U&64 != 0 {
		goto fI
	}
	kF = 28
fJ:
	kG = j + kF
fK:
	kH = kE + T
	kI = 1
	bK = kG + 0
	kJ = bK + g<<(uint(kI)%32)
	kK = bK + g&2147483644<<(uint(kI)%32)
	if uint32(kK) <= uint32(bK) {
		kO = kH
		dT = bK
		goto fL
	}
	bf = kH
	bg = bK
fM:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(pO)
	kL = 2
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bg+kL))))
	*(*uint8)(unsafe.Add(a, uint32(bf+1))) = uint8(pP)
	kM = 4
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(bg+kM))))
	*(*uint8)(unsafe.Add(a, uint32(bf+kL))) = uint8(pQ)
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(bg+6))))
	*(*uint8)(unsafe.Add(a, uint32(bf+3))) = uint8(pR)
	kN = bf + kM
	dS = bg + 8
	if uint32(dS) < uint32(kK) {
		bf = kN
		bg = dS
		goto fM
	}
	kO = kN
	dT = dS
fL:
	if uint32(kJ) <= uint32(dT) {
		goto d
	}
	dU = kO
	dV = dT
fN:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(pS)
	kP = dV + 2
	if uint32(kP) < uint32(kJ) {
		dU = dU + 1
		dV = kP
		goto fN
	}
	goto d
fr:
	pF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	kr = pF
	goto fu
fs:
	kq = 20
	goto ft
fv:
	pG = *(*int32)(unsafe.Add(a, uint32(j+28)))
	kt = pG
	goto fy
fw:
	ks = 20
	goto fx
L:
	if D != 4 {
		goto M
	}
	if a6 != 1 {
		goto M
	}
	if af == 0 {
		goto fO
	}
	if V&64 != 0 {
		goto fP
	}
	kQ = 28
fQ:
	kR = b + kQ
fR:
	if ae == 0 {
		goto fS
	}
	if U&64 != 0 {
		goto fT
	}
	kS = 28
fU:
	kT = j + kS
fV:
	kU = kR + T
	kV = 2
	bL = kT + 0
	kW = bL + g<<(uint(kV)%32)
	kX = bL + g&1073741820<<(uint(kV)%32)
	if uint32(kX) <= uint32(bL) {
		k0 = kU
		dX = bL
		goto fW
	}
	bh = kU
	bi = bL
fX:
	pV = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(pV)
	kY = 4
	pW = *(*int32)(unsafe.Add(a, uint32(bi+kY)))
	*(*uint8)(unsafe.Add(a, uint32(bh+1))) = uint8(pW)
	pX = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	*(*uint8)(unsafe.Add(a, uint32(bh+2))) = uint8(pX)
	pY = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	*(*uint8)(unsafe.Add(a, uint32(bh+3))) = uint8(pY)
	kZ = bh + kY
	dW = bi + 16
	if uint32(dW) < uint32(kX) {
		bh = kZ
		bi = dW
		goto fX
	}
	k0 = kZ
	dX = dW
fW:
	if uint32(kW) <= uint32(dX) {
		goto d
	}
	dY = k0
	dZ = dX
fY:
	pZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(pZ)
	k1 = dZ + 4
	if uint32(k1) < uint32(kW) {
		dY = dY + 1
		dZ = k1
		goto fY
	}
	goto d
fD:
	pM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	kE = pM
	goto fG
fE:
	kD = 20
	goto fF
fH:
	pN = *(*int32)(unsafe.Add(a, uint32(j+28)))
	kG = pN
	goto fK
fI:
	kF = 20
	goto fJ
M:
	if af == 0 {
		goto fZ
	}
	if V&64 != 0 {
		goto f0
	}
	k2 = 28
f1:
	k3 = b + k2
f2:
	if ae == 0 {
		goto f3
	}
	if U&64 != 0 {
		goto f4
	}
	k4 = 28
f5:
	k5 = j + k4
f6:
	k6 = k3 + T<<1
	k7 = 2
	bM = k5 + 0
	k8 = bM + g<<(uint(k7)%32)
	k9 = bM + g&1073741820<<(uint(k7)%32)
	if uint32(k9) <= uint32(bM) {
		ld = k6
		d1 = bM
		goto f7
	}
	bj = k6
	bk = bM
f8:
	p2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(p2)
	la = 4
	p3 = *(*int32)(unsafe.Add(a, uint32(bk+la)))
	*(*uint16)(unsafe.Add(a, uint32(bj+2))) = uint16(p3)
	lb = 8
	p4 = *(*int32)(unsafe.Add(a, uint32(bk+lb)))
	*(*uint16)(unsafe.Add(a, uint32(bj+la))) = uint16(p4)
	p5 = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	*(*uint16)(unsafe.Add(a, uint32(bj+6))) = uint16(p5)
	lc = bj + lb
	d0 = bk + 16
	if uint32(d0) < uint32(k9) {
		bj = lc
		bk = d0
		goto f8
	}
	ld = lc
	d1 = d0
f7:
	if uint32(k8) <= uint32(d1) {
		goto d
	}
	d2 = ld
	d3 = d1
f9:
	p6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(p6)
	le = d3 + 4
	if uint32(le) < uint32(k8) {
		d2 = d2 + 2
		d3 = le
		goto f9
	}
	goto d
fO:
	pT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	kR = pT
	goto fR
fP:
	kQ = 20
	goto fQ
fS:
	pU = *(*int32)(unsafe.Add(a, uint32(j+28)))
	kT = pU
	goto fV
fT:
	kS = 20
	goto fU
fZ:
	p0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	k3 = p0
	goto f2
f0:
	k2 = 20
	goto f1
f3:
	p1 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	k5 = p1
	goto f6
f4:
	k4 = 20
	goto f5
ax:
	p7 = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bN = p7
	goto aA
ay:
	lh = 20
	goto az
aB:
	if bW == 0 {
		ag = I
		ah = J
		goto g
	}
	d6 = l1
	lk = l2
	bY = bN
ga:
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	ll = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	if ll == 0 {
		lp = bY
		goto gb
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	if lm&32 == 0 {
		goto gc
	}
	if lm&64 != 0 {
		goto gd
	}
	ln = 28
ge:
	lo = bZ + ln
gf:
	d7 = ll * bX
	if d7 == 0 {
		goto gg
	}
	base.MemoryCopy(m, bY, lo, d7)
gg:
	lp = bY + d7
gb:
	lq = lk + -1
	if lq != 0 {
		d6 = d6 + 4
		lk = lq
		bY = lp
		goto ga
	}
	ag = I
	ah = J
	goto g
aC:
	if bW == 0 {
		bl = I
		bm = J
		goto i
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	lr = p8
	goto aF
aD:
	lj = 20
	goto aE
gc:
	p9 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	lo = p9
	goto gf
gd:
	ln = 20
	goto ge
aH:
	qa = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	lv = qa
	goto aK
aI:
	lu = 20
	goto aJ
aP:
	qb = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	lB = qb
	goto aS
aQ:
	lA = 20
	goto aR
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, aR, cA, u, av, aS, aT, cB, v, g, G, aU, w, aV, aW, H int32
	var cC, cD, cE, cF, aw, aX, aY, aZ, a0, ax, a1, a2, a3, cG, a4, a5 int32
	var a6, a7, a8, a9, ba, x, bb, bc, Z, cH, cI, cJ, cK, ay, bd, be int32
	var bf, bg, az, bh, bi, cL, bj, bk, bl, bm, bn, bo, y, bp, bq, aa int32
	var cM, cN, cO, cP, aA, br, bs, bt, bu, aB, bv, bw, cQ, bx, by, r int32
	var bz, bA, ab, z, cR, cS, cT, h, ac, aC, bB, bC, bD, bE, e, aD int32
	var bF, cU, b, ad, cV, bG, bH, cW, I, bI, bJ, J, cX, K, bK, bL int32
	var L, cY, N, bM, bN, bO, O, cZ, bP, s, n, o, c0, ae, aE, c1 int32
	var bQ, bR, bS, aF, aG, af, A, B, ag, bT, c2, bU, aH, c3, bV, ah int32
	var c4, bW, ai, bX, c5, bY, aI, P, bZ, aj, k, l, Q, c6, c7, c8 int32
	var i, ak, aJ, b0, b1, b2, b3, f, aK, b4, c9, c, al, da, b5, b6 int32
	var db, R, b7, b8, S, dc, T, b9, ca, U, dd, V, cb, cc, cd, W int32
	var de, ce, t, p, q, df, am, aL, dg, cf, cg, ch, aM, aN, an, C int32
	var D, ao, ci, dh, cj, aO, di, ck, ap, dj, cl, aq, cm, dk, cn, aP int32
	var X, d, j, ar, dl, aQ, dm, dn, co, Y, as, do, cp, cq, cr, cs int32
	var ct, E, cu, cv, dp, cw, cx, cy, dq, cz, dr, at, F int32
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if au&32 == 0 {
		goto z
	}
	if au&64 != 0 {
		goto A
	}
	aR = 28
B:
	u = l0 + aR
C:
	av = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aS = 8
	if av&32 == 0 {
		goto D
	}
	if av&64 != 0 {
		goto E
	}
	aT = 28
F:
	v = l2 + aT
G:
	g = *(*int32)(unsafe.Add(a, uint32(l2+aS)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	switch int32(uint32(av)>>2)&7 + -1 {
	default:
	case 1:
		goto H
	case 2:
		goto l
	case 3:
		goto I
	}
	if g != 0 {
		goto J
	}
	r = 0
c:
	bz = int32(uint32(au)>>2) & 7
	if l1 == 1 {
		k = 0
		goto o
	}
	bA = 0
	if bA < G {
		goto K
	}
	ab = bA
L:
	if G < 1 {
		aj = ab
		goto p
	}
	z = 0
M:
	switch bz + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u+z<<2)))
	h = cT
q:
	if int32(uint32(r)>>(uint(h)%32))&1 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if g < ac {
		goto P
	}
	aC = ac
Q:
	bB = ac + g
	bC = 0
	if bC < bB {
		goto R
	}
	bD = bC
S:
	if -1 < g {
		goto T
	}
	bE = bD
U:
	if ac < g {
		goto V
	}
	e = bE
W:
	if e < 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if aD&32 == 0 {
		goto X
	}
	if aD&64 != 0 {
		goto Y
	}
	bF = 28
Z:
	b = l2 + bF
aa:
	switch int32(uint32(aD)>>2)&7 + -1 {
	default:
	case 1:
		goto ab
	case 2:
		goto l
	case 3:
		goto ac
	}
	if 255 < uint32(h) {
		goto b
	}
	if 15 < uint32(e) {
		goto ad
	}
	if uint32(b+e) <= uint32(b) {
		goto b
	}
	ad = 0
ae:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	if cV == h&255 {
		P = ad
		goto f
	}
	bG = ad + 1
	if e != bG {
		ad = bG
		goto ae
	}
b:
	aj = z
p:
	if l1 != 0 {
		k = aj
		goto o
	}
	d = aj
	j = G
a:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto r
	}
	if j < ar {
		goto r
	}
	dl = Fn3457(m, l0)
	a = m.M
	F = dl
g:
	return F
z:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	u = cA
	goto C
A:
	aR = 20
	goto B
D:
	cB = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	v = cB
	goto G
E:
	aT = 20
	goto F
l:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bl = g << 2
	if bl != 0 {
		goto af
	}
	r = 0
	goto c
H:
	a6 = g << 1
	if a6 != 0 {
		goto ag
	}
	r = 0
	goto c
J:
	aU = g & 3
	if uint32(g) < 4 {
		aZ = v
		a0 = 0
		goto ah
	}
	w = v
	aV = 0
	aW = g & -4
ai:
	H = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(w+H))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aw = int32(int64(H<<(uint(cC)%32)) | int64(int32(int64(H<<(uint(cD)%32))|int64(int32(int64(H<<(uint(cE)%32))|int64(int32(int64(H<<(uint(cF)%32))|int64(aV))))))))
	aX = w + 4
	aY = aW + -4
	if aY != 0 {
		w = aX
		aV = aw
		aW = aY
		goto ai
	}
	if aU == 0 {
		r = aw
		goto c
	}
	aZ = aX
	a0 = aw
ah:
	ax = aZ
	a1 = a0
	a2 = aU
aj:
	a3 = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	a4 = int32(int64(a3<<(uint(cG)%32)) | int64(a1))
	a5 = a2 + -1
	if a5 != 0 {
		ax = ax + a3
		a1 = a4
		a2 = a5
		goto aj
	}
	r = a4
	goto c
ag:
	a7 = a6 + -2
	a8 = 1
	a9 = int32(uint32(a7)>>(uint(a8)%32)) + a8
	ba = a9 & 3
	if uint32(a7) < 6 {
		bf = v
		bg = 0
		goto ak
	}
	x = v
	bb = 0
	bc = a9 & -4
al:
	Z = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(x+6))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(x+4))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	ay = int32(int64(Z<<(uint(cH)%32)) | int64(int32(int64(Z<<(uint(cI)%32))|int64(int32(int64(Z<<(uint(cJ)%32))|int64(int32(int64(Z<<(uint(cK)%32))|int64(bb))))))))
	bd = x + 8
	be = bc + -4
	if be != 0 {
		x = bd
		bb = ay
		bc = be
		goto al
	}
	if ba == 0 {
		r = ay
		goto c
	}
	bf = bd
	bg = ay
ak:
	az = bf
	bh = bg
	bi = ba << 1
am:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bj = int32(int64(int32(1)<<(uint(cL)%32)) | int64(bh))
	bk = bi + -2
	if bk != 0 {
		az = az + 2
		bh = bj
		bi = bk
		goto am
	}
	r = bj
	goto c
af:
	bm = bl + -4
	bn = int32(uint32(bm)>>2) + 1
	bo = bn & 3
	if uint32(bm) < 12 {
		bt = v
		bu = 0
		goto an
	}
	y = v
	bp = 0
	bq = bn & 2147483644
ao:
	aa = 1
	cM = *(*int32)(unsafe.Add(a, uint32(y+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = int32(int64(aa<<(uint(cM)%32)) | int64(int32(int64(aa<<(uint(cN)%32))|int64(int32(int64(aa<<(uint(cO)%32))|int64(int32(int64(aa<<(uint(cP)%32))|int64(bp))))))))
	br = y + 16
	bs = bq + -4
	if bs != 0 {
		y = br
		bp = aA
		bq = bs
		goto ao
	}
	if bo == 0 {
		r = aA
		goto c
	}
	bt = br
	bu = aA
an:
	aB = bt
	bv = bu
	bw = bo << 2
ap:
	cQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = int32(int64(int32(1)<<(uint(cQ)%32)) | int64(bv))
	by = bw + -4
	if by != 0 {
		aB = aB + 4
		bv = bx
		bw = by
		goto ap
	}
	r = bx
	goto c
o:
	l = G
aq:
	Q = l + -1
	if Q < k {
		d = k
		j = l
		goto a
	}
	switch bz + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u+Q<<2)))
	i = c8
s:
	if int32(uint32(r)>>(uint(i)%32))&1 == 0 {
		d = k
		j = l
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if g < ak {
		goto at
	}
	aJ = ak
au:
	b0 = ak + g
	b1 = 0
	if b1 < b0 {
		goto av
	}
	b2 = b1
aw:
	if -1 < g {
		goto ax
	}
	b3 = b2
ay:
	if ak < g {
		goto az
	}
	f = b3
aA:
	if f < 1 {
		d = k
		j = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if aK&32 == 0 {
		goto aB
	}
	if aK&64 != 0 {
		goto aC
	}
	b4 = 28
aD:
	c = l2 + b4
aE:
	switch int32(uint32(aK)>>2)&7 + -1 {
	default:
	case 1:
		goto aF
	case 2:
		goto l
	case 3:
		goto aG
	}
	if 255 < uint32(i) {
		d = k
		j = l
		goto a
	}
	if 15 < uint32(f) {
		goto aH
	}
	if uint32(c+f) <= uint32(c) {
		d = k
		j = l
		goto a
	}
	al = 0
aI:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c+al))))
	if da == i&255 {
		X = al
		goto h
	}
	b5 = al + 1
	if f == b5 {
		d = k
		j = l
		goto a
	}
	al = b5
	goto aI
K:
	ab = G
	goto L
O:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(u+z<<1))))
	h = cS
	goto q
N:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(u+z))))
	h = cR
	goto q
P:
	aC = g
	goto Q
R:
	bD = bB
	goto S
T:
	bE = aC
	goto U
V:
	e = aC
	goto W
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = cU
	goto aa
Y:
	bF = 20
	goto Z
f:
	if P <= -1 {
		goto b
	}
	bZ = z + 1
	if bZ == ab {
		aj = ab
		goto p
	}
	z = bZ
	goto M
ac:
	if 15 < uint32(e) {
		goto aJ
	}
	bV = b + e<<2
	if uint32(bV) <= uint32(b) {
		goto b
	}
	ah = 0
aK:
	c4 = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	if c4 != h {
		goto aL
	}
	P = ah >> 2
	goto f
ab:
	if 65535 < uint32(h) {
		goto b
	}
	c3 = Fn3379(m, b, e, h)
	a = m.M
	P = c3
	goto f
ad:
	bH = 0
	if b&3 == bH {
		goto t
	}
	if e == 0 {
		goto t
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cW != h&255 {
		goto aM
	}
	A = b
	B = e
i:
	ag = A
	bT = B
aN:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c2 != h&255 {
		goto aO
	}
	aH = ag
aP:
	if aH == 0 {
		goto b
	}
	P = aH - b
	goto f
m:
	aH = 0
	goto aP
d:
	if s == 0 {
		goto m
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c0 == h&255 {
		aG = n
		af = o
		goto u
	}
	if uint32(o) < 4 {
		aG = n
		af = o
		goto u
	}
	ae = n
	aE = o
aQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = c1 ^ h&255*16843009
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		A = ae
		B = aE
		goto i
	}
	bS = ae + 4
	aF = aE + -4
	if 3 < uint32(aF) {
		ae = bS
		aE = aF
		goto aQ
	}
	aG = bS
	af = aF
u:
	if af == 0 {
		goto m
	}
	A = aG
	B = af
	goto i
t:
	s = base.B2i32(e != bH)
	n = b
	o = e
	goto d
aM:
	I = e + -1
	bI = 0
	bJ = base.B2i32(I != bI)
	J = b + 1
	if J&3 == bI {
		s = bJ
		n = J
		o = I
		goto d
	}
	if I == 0 {
		s = bJ
		n = J
		o = I
		goto d
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cX == h&255 {
		A = J
		B = I
		goto i
	}
	K = e + -2
	bK = 0
	bL = base.B2i32(K != bK)
	L = b + 2
	if L&3 == bK {
		s = bL
		n = L
		o = K
		goto d
	}
	if K == 0 {
		s = bL
		n = L
		o = K
		goto d
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cY == h&255 {
		A = L
		B = K
		goto i
	}
	N = e + -3
	bM = 0
	bN = base.B2i32(N != bM)
	bO = 3
	O = b + bO
	if O&bO == bM {
		s = bN
		n = O
		o = N
		goto d
	}
	if N == 0 {
		s = bN
		n = O
		o = N
		goto d
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cZ == h&255 {
		A = O
		B = N
		goto i
	}
	bP = e + -4
	s = base.B2i32(bP != 0)
	n = b + 4
	o = bP
	goto d
aO:
	bU = bT + -1
	if bU != 0 {
		ag = ag + 1
		bT = bU
		goto aN
	}
	goto m
aJ:
	if e == 0 {
		goto v
	}
	ai = b
	bX = e
aR:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c5 != h {
		goto aS
	}
	aI = ai
aT:
	if aI == 0 {
		goto b
	}
	P = (aI - b) >> 2
	goto f
aL:
	bW = ah + 4
	if uint32(b+bW) < uint32(bV) {
		ah = bW
		goto aK
	}
	goto b
v:
	aI = 0
	goto aT
aS:
	bY = bX + -1
	if bY != 0 {
		ai = ai + 4
		bX = bY
		goto aR
	}
	goto v
as:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(u+Q<<1))))
	i = c7
	goto s
ar:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+Q))))
	i = c6
	goto s
at:
	aJ = g
	goto au
av:
	b2 = b0
	goto aw
ax:
	b3 = aJ
	goto ay
az:
	f = aJ
	goto aA
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = c9
	goto aE
aC:
	b4 = 20
	goto aD
h:
	if X <= -1 {
		d = k
		j = l
		goto a
	}
	l = Q
	goto aq
aG:
	if 15 < uint32(f) {
		goto aU
	}
	ck = c + f<<2
	if uint32(ck) <= uint32(c) {
		d = k
		j = l
		goto a
	}
	ap = 0
aV:
	dj = *(*int32)(unsafe.Add(a, uint32(c+ap)))
	if dj != i {
		goto aW
	}
	X = ap >> 2
	goto h
aF:
	if 65535 < uint32(i) {
		d = k
		j = l
		goto a
	}
	di = Fn3379(m, c, f, i)
	a = m.M
	X = di
	goto h
aH:
	b6 = 0
	if c&3 == b6 {
		goto w
	}
	if f == 0 {
		goto w
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if db != i&255 {
		goto aX
	}
	C = c
	D = f
j:
	ao = C
	ci = D
aY:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dh != i&255 {
		goto aZ
	}
	aO = ao
a0:
	if aO == 0 {
		d = k
		j = l
		goto a
	}
	X = aO - c
	goto h
n:
	aO = 0
	goto a0
e:
	if t == 0 {
		goto n
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if df == i&255 {
		aN = p
		an = q
		goto x
	}
	if uint32(q) < 4 {
		aN = p
		an = q
		goto x
	}
	am = p
	aL = q
a1:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	cf = dg ^ i&255*16843009
	cg = -2139062144
	if (16843008-cf|cf)&cg != cg {
		C = am
		D = aL
		goto j
	}
	ch = am + 4
	aM = aL + -4
	if 3 < uint32(aM) {
		am = ch
		aL = aM
		goto a1
	}
	aN = ch
	an = aM
x:
	if an == 0 {
		goto n
	}
	C = aN
	D = an
	goto j
w:
	t = base.B2i32(f != b6)
	p = c
	q = f
	goto e
aX:
	R = f + -1
	b7 = 0
	b8 = base.B2i32(R != b7)
	S = c + 1
	if S&3 == b7 {
		t = b8
		p = S
		q = R
		goto e
	}
	if R == 0 {
		t = b8
		p = S
		q = R
		goto e
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dc == i&255 {
		C = S
		D = R
		goto j
	}
	T = f + -2
	b9 = 0
	ca = base.B2i32(T != b9)
	U = c + 2
	if U&3 == b9 {
		t = ca
		p = U
		q = T
		goto e
	}
	if T == 0 {
		t = ca
		p = U
		q = T
		goto e
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dd == i&255 {
		C = U
		D = T
		goto j
	}
	V = f + -3
	cb = 0
	cc = base.B2i32(V != cb)
	cd = 3
	W = c + cd
	if W&cd == cb {
		t = cc
		p = W
		q = V
		goto e
	}
	if V == 0 {
		t = cc
		p = W
		q = V
		goto e
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if de == i&255 {
		C = W
		D = V
		goto j
	}
	ce = f + -4
	t = base.B2i32(ce != 0)
	p = c + 4
	q = ce
	goto e
aZ:
	cj = ci + -1
	if cj != 0 {
		ao = ao + 1
		ci = cj
		goto aY
	}
	goto n
aU:
	if f == 0 {
		goto y
	}
	aq = c
	cm = f
a2:
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dk != i {
		goto a3
	}
	aP = aq
a4:
	if aP == 0 {
		d = k
		j = l
		goto a
	}
	X = (aP - c) >> 2
	goto h
aW:
	cl = ap + 4
	if uint32(ck) <= uint32(c+cl) {
		d = k
		j = l
		goto a
	}
	ap = cl
	goto aV
y:
	aP = 0
	goto a4
a3:
	cn = cm + -1
	if cn != 0 {
		aq = aq + 4
		cm = cn
		goto a2
	}
	goto y
r:
	if d < 0 {
		goto a5
	}
	if j < ar {
		goto a6
	}
	aQ = ar
a7:
	if -1 < aQ {
		goto a8
	}
a5:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, dn, 16906276)
	a = m.M
	F = dm
	goto g
a8:
	co = 19697544
	if j < d {
		at = co
		goto k
	}
	if ar <= d {
		at = co
		goto k
	}
	Y = aQ - d
	as = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if as&64 == 0 {
		goto a9
	}
	if as&32 == 0 {
		goto ba
	}
	cp = l0 + 20
bb:
	cq = cp + d
	if Y != 1 {
		goto bc
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	cs = cr & 255
	if cr < 0 {
		goto bd
	}
	ct = cs*24 + 19724404
be:
	F = ct
	goto g
a6:
	aQ = j
	goto a7
k:
	F = at
	goto g
a9:
	cx = l0 + 28
	cy = int32(uint32(as)>>2) & 7
	if as&32 != 0 {
		cz = cx
		goto bf
	}
	dq = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = dq
bf:
	dr = Fn3316(m, cy, cz+cy*d, Y)
	a = m.M
	at = dr
	goto k
ba:
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cp = do
	goto bb
bc:
	E = Fn3297(m, Y, 127)
	a = m.M
	if E != 0 {
		goto bg
	}
	F = 0
	goto g
bd:
	ct = cs<<5 + 19723380
	goto be
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cu&32 == 0 {
		goto bh
	}
	if cu&64 != 0 {
		goto bi
	}
	cv = 28
bj:
	cw = E + cv
bk:
	if Y == 0 {
		at = E
		goto k
	}
	base.MemoryCopy(m, cw, cq, Y)
	F = E
	goto g
bh:
	dp = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cw = dp
	goto bk
bi:
	cv = 20
	goto bj
}
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, h, bn, E, bo, ac, u, ad, bp, v, ae, af, ag, ah, F, ai int32
	var aj, o, L, bq, br, p, bs, ak, N, bt, w, q, bu, e, G, bv int32
	var O, al, bw, bx, by, am, an, P, ao, bz, bA, l, x, ap, bB, aq int32
	var bC, ar, as, bD, Q, at, H, au, av, y, aw, ax, ay, az, aA, aB int32
	var bE, bF, bG, aC, bH, bI, bJ, z, aD, aE, c, b, R, aF, S, bK int32
	var bL, r, bM, aG, T, bN, A, s, bO, f, I, bP, U, aH, bQ, bR int32
	var bS, aI, aJ, V, aK, bT, bU, n, d, aL, bV, aM, bW, bX, W, aN int32
	var J, aO, aP, B, aQ, aR, aS, aT, aU, bY, bZ, b0, b1, aV, aW, aX int32
	var b2, b3, b4, aY, b5, aZ, a0, a1, b6, b7, X, Y, Z, aa, b8, b9 int32
	var t, ca, a2, K, a3, a4, a5, a6, a7, cb, cc, cd, ce, ab, a8, a9 int32
	var ba, cf, cg, ch, ci, cj, ck, C, bb, bc, j, g, bd, be, bf, cl int32
	var cm, cn, co, k, bg, bh, bi, cp, cq, cr, cs, D, bj, bk, bl, ct int32
	var cu, cv, cw, i int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bw, bx, bz, bA, bF, bQ, bR, bT, bU, bZ, b3, b7, cc, cg, cm, cq
	_ = cu
	bm = m.G0
	h = bm - 32
	m.G0 = h
	if l1 != 0 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	E = bn
A:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if bo != 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ac != 0 {
		E = ac
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u == 19619644 {
		goto C
	}
	if u != 0 {
		goto D
	}
C:
	ad = 0
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	v = Fn3310(m, 16891737)
	a = m.M
	if v == ad {
		goto f
	}
	Fn4458(m, l0, bp, v)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto f
	}
	Fn2323(m, v)
	a = m.M
f:
	i = ad
a:
	m.G0 = h + 32
	return i
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if -1 < L {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if bq&64 == 0 {
		goto r
	}
	br = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if L&2048 == br {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+bs)))
	if ak != 0 {
		goto F
	}
E:
	N = 0
	bt = Fn889(m, p, l1, N, N, N)
	a = m.M
	x = bt
G:
	if x == 0 {
		k = l1
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if bB&64 != 0 {
		c = l1
		b = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ap
	aq = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = 16
	as = h + ar
	bD = m.G0
	Q = bD - ar
	m.G0 = Q
	at = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = as
	if H == aq {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av != 0 {
		goto h
	}
	Fn2323(m, H)
	a = m.M
h:
	y = Fn3324(m, 16958604, as)
	a = m.M
	if y == 0 {
		goto i
	}
	Fn4458(m, l0, bC, y)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	Fn2323(m, y)
	a = m.M
i:
	m.G0 = Q + 16
	j = l1
	g = x
e:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		k = j
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		k = j
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, _consts[95]))
	if bf == 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, _consts[96]))
	cm = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cl)
	a = m.M
H:
	cn = *(*int32)(unsafe.Add(a, uint32(g+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+24)))
	m.T0[co].(func(*base.Module, int32))(m, g)
	a = m.M
	k = j
g:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, _consts[95]))
	if bi == 0 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, _consts[96]))
	cq = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, k, 1, cp)
	a = m.M
I:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+24)))
	m.T0[cs].(func(*base.Module, int32))(m, k)
	a = m.M
j:
	D = 0
	if l2 == D {
		i = D
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		i = D
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	if bk != 0 {
		i = D
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[95]))
	if bl == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, _consts[96]))
	cu = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, ct)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+24)))
	m.T0[cw].(func(*base.Module, int32))(m, l2)
	a = m.M
	i = D
	goto a
D:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
K:
	ah = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	if F == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, F)
	a = m.M
k:
	i = 1
	goto a
s:
	if l2 == 0 {
		goto t
	}
	R = l2 + 4
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if -1 < S {
		goto u
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if bK&64 == 0 {
		goto u
	}
	bL = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if S&2048 == bL {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2+bM)))
	if aG != 0 {
		goto M
	}
L:
	T = 0
	bN = Fn889(m, r, l2, T, T, T)
	a = m.M
	d = bN
N:
	if d == 0 {
		j = c
		g = b
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if bV&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aL
	aM = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = m.G0
	W = bX - 16
	m.G0 = W
	aN = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	if J == aM {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto l
	}
	Fn2323(m, J)
	a = m.M
l:
	B = Fn3324(m, 16958604, h)
	a = m.M
	if B == 0 {
		goto m
	}
	Fn4458(m, l0, bW, B)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto m
	}
	Fn2323(m, B)
	a = m.M
m:
	m.G0 = W + 16
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		j = c
		g = b
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		j = c
		g = b
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[95]))
	if aU == 0 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, _consts[96]))
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, bY)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	m.T0[b1].(func(*base.Module, int32))(m, d)
	a = m.M
	j = c
	g = b
	goto e
r:
	if L&1073741824 == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
R:
	c = o
	b = l1
	goto s
F:
	w = 0
	q = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, w, w, w)
	a = m.M
	bu = m.G0
	e = bu - 64
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q != 0 {
		goto S
	}
	if G == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if bv != 0 {
		l = 0
		goto b
	}
T:
	O = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	bw = Fn4459(m, p, al, 16854222, e+16)
	a = m.M
	l = O
b:
	m.G0 = e + 64
	x = l
	goto G
S:
	if G == 0 {
		l = q
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if by == 0 {
		l = q
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto v
	}
	Fn2323(m, q)
	a = m.M
v:
	P = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	bz = Fn4489(m, p, ao, 16794399, e+48)
	a = m.M
	l = P
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	bx = Fn4459(m, p, al, 16854176, e)
	a = m.M
	l = O
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	bA = Fn4489(m, p, ao, 16794356, e+32)
	a = m.M
	l = P
	goto b
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	if aA != 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, _consts[95]))
	if aB == 0 {
		aC = o
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, _consts[96]))
	bF = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l1, 1, bE)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = bG
W:
	bH = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	m.T0[bH].(func(*base.Module, int32))(m, l1)
	a = m.M
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	z = Fn3310(m, 16854675)
	a = m.M
	if z == bI {
		goto n
	}
	Fn4458(m, l0, bJ, z)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto n
	}
	Fn2323(m, z)
	a = m.M
n:
	goto j
X:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	C = Fn3310(m, 16854717)
	a = m.M
	if C == cj {
		goto o
	}
	Fn4458(m, l0, ck, C)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto o
	}
	Fn2323(m, C)
	a = m.M
o:
	j = c
	g = b
	goto e
t:
	Fn4458(m, l0, c, b)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	if a7 == 0 {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, _consts[96]))
	cc = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cb)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+24)))
	m.T0[ce].(func(*base.Module, int32))(m, b)
	a = m.M
x:
	ab = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		i = ab
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		i = ab
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[95]))
	if ba == 0 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, _consts[96]))
	cg = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, cf)
	a = m.M
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	m.T0[ci].(func(*base.Module, int32))(m, c)
	a = m.M
	i = ab
	goto a
c:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(ca)
	a2 = b + 28
	K = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	if K == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto p
	}
	Fn2323(m, K)
	a = m.M
p:
	goto t
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+24)))
	m.T0[b9].(func(*base.Module, int32))(m, Y)
	a = m.M
	t = Z
	goto c
u:
	if S&1073741824 == 0 {
		goto aa
	}
	t = l2
	goto c
M:
	A = 0
	s = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, A, A, A)
	a = m.M
	bO = m.G0
	f = bO - 64
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if s != 0 {
		goto ab
	}
	if I == 0 {
		goto ac
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bP != 0 {
		n = 0
		goto d
	}
ac:
	U = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	if l2 == U {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	bQ = Fn4459(m, r, aH, 16854222, f+16)
	a = m.M
	n = U
d:
	m.G0 = f + 64
	d = n
	goto N
ab:
	if I == 0 {
		n = s
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bS == 0 {
		n = s
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto y
	}
	Fn2323(m, s)
	a = m.M
y:
	V = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	if l2 == V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l2
	bT = Fn4489(m, r, aK, 16794399, f+48)
	a = m.M
	n = V
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	bR = Fn4459(m, r, aH, 16854176, f)
	a = m.M
	n = U
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	bU = Fn4489(m, r, aK, 16794356, f+32)
	a = m.M
	n = V
	goto d
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aV {
		t = d
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	if aW != 0 {
		t = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[95]))
	if aX == 0 {
		Y = l2
		Z = d
		aa = R
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[96]))
	b3 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, b2)
	a = m.M
	Y = l2
	Z = d
	aa = R
	goto q
aa:
	if l2 != 19619644 {
		goto X
	}
	b4 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aY {
		t = b4
		goto c
	}
	b5 = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = aZ
	if aZ != 0 {
		t = b5
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[95]))
	if a0 != 0 {
		goto af
	}
	X = 19619644
ag:
	Y = X
	Z = 0
	aa = X + 4
	goto q
af:
	a1 = 19619644
	b6 = *(*int32)(unsafe.Add(a, _consts[96]))
	b7 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, a1, 1, b6)
	a = m.M
	X = a1
	goto ag
}
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cT, b, ad, ae, a9, t, d, cU, cV, cW, cX, cY, af, cZ, c0, u int32
	var c1, c2, c3, ba, bb, ag, c4, ah, y, bc, c5, bd, e, be, ai, c6 int32
	var c7, bf, c8, bg, bh, z, aj, ak, bi, c9, da, db, dc, al, bj, bk int32
	var dd, bl, f, bm, am, an, de, df, bn, dg, bo, bp, A, ao, dh, ap int32
	var B, bq, di, br, g, bs, aq, dj, dk, bt, dl, bu, bv, C, ar, as int32
	var bw, dm, dn, do, at, D, bx, dp, by, h, bz, au, dq, dr, bA, ds int32
	var bB, bC, E, av, dt, aw, F, bD, bE, du, bF, i, bG, ax, dv, dw int32
	var bH, dx, bI, bJ, G, ay, dy, bK, dz, az, dA, dB, v, dC, dD, dE int32
	var bL, bM, aA, dF, aB, H, bN, dG, bO, j, bP, aC, dH, dI, bQ, dJ int32
	var bR, bS, I, aD, dK, aE, J, bT, dL, bU, k, bV, aF, dM, dN, bW int32
	var dO, bX, bY, K, aG, aH, bZ, dP, dQ, dR, aI, L, b0, dS, b1, l int32
	var b2, aJ, dT, dU, b3, dV, b4, b5, N, aK, dW, aL, O, b6, b7, dX int32
	var b8, n, b9, aM, dY, dZ, ca, d0, cb, cc, P, aN, d1, cd, d2, aO int32
	var d3, d4, w, d5, d6, d7, ce, cf, aP, d8, aQ, Q, cg, d9, ch, o int32
	var ci, aR, ea, eb, cj, ec, ck, cl, R, aS, ed, aT, S, cm, cn, ee int32
	var co, p, cp, aU, ef, eg, cq, eh, cr, cs, T, aV, aW, ct, ei, ej int32
	var ek, aX, U, cu, el, cv, q, cw, aY, em, en, cx, eo, cy, cz, V int32
	var aZ, ep, a0, W, cA, cB, eq, cC, r, cD, a1, er, es, cE, et, cF int32
	var cG, X, a2, eu, cH, ev, Y, cI, ew, a3, cJ, Z, ex, ey, a4, ez int32
	var eA, aa, eB, s, cK, a5, eC, eD, cL, eE, cM, cN, ab, a6, cO, a7 int32
	var eF, ac, cP, eG, a8, x, eH, eI, eJ, cQ, eK, eL, cR, cS, c int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	cT = m.G0
	b = cT - 336
	m.G0 = b
	if l1 != 0 {
		goto z
	}
	c = 0
a:
	m.G0 = b + 336
	return c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad < 1 {
		goto A
	}
	ae = l1 + 8
	a9 = ad
	t = 0
B:
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	cU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cY + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		Y = t
	}
b:
	cI = a9 + -1
	if cI != 0 {
		ae = ae + 4
		a9 = cI
		t = Y
		goto B
	}
A:
	ew = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ew+28)))
	cJ = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l1+cJ)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	ey = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	a4 = 16
	ez = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	eA = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ex
	fV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	aa = -1
	eB = m.G0
	s = eB - a4
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	cK = a3 + cJ
	fX = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fX
	a5 = a3 + a4
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	eD = Fn4148(m, s, eC+1)
	a = m.M
	if eD == aa {
		a6 = aa
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	eE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = eE
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cN
	if cN == 0 {
		a6 = aa
		goto e
	}
	ab = cL + cM*44
	*(*int32)(unsafe.Add(a, uint32(ab))) = 49
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ad
	fY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(ab+8))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = fZ
	a6 = 0
e:
	m.G0 = s + 16
	if a6 == -1 {
		goto F
	}
	cO = 0
G:
	c = cO
	goto a
c:
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	ac = b + 80
	cP = b + 64
	eG = m.G0
	a8 = eG - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cP
	x = Fn3324(m, 16841993, cP)
	a = m.M
	if x == 0 {
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cQ = 1
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn4522(m, x, eH, eI, eJ+cQ, eK, eL+cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto d
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	m.G0 = a8 + 16
	c = -1
	goto a
D:
	aO = d + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	w = Fn4236(m, d4, d3, 1)
	a = m.M
	if w != 0 {
		goto H
	}
	aP = -1
I:
	if 0 <= aP {
		goto J
	}
	c = -1
	goto a
E:
	az = d + 4
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	v = Fn4236(m, dB, dA, 1)
	a = m.M
	if v != 0 {
		goto K
	}
	aA = -1
L:
	if 0 <= aA {
		goto M
	}
	c = -1
	goto a
C:
	af = d + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	u = Fn4236(m, c0, cZ, 1)
	a = m.M
	if u != 0 {
		goto N
	}
	ag = -1
O:
	if !(0 <= ag) {
		c = -1
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(c4+28)))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	y = -1
	bc = b + 128
	c5 = m.G0
	bd = 16
	e = c5 - bd
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	be = ah + 8
	eO = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eO
	ai = ah + bd
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c7 = Fn4148(m, e, c6+1)
	a = m.M
	if c7 == y {
		aj = y
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = c8
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bh
	if bh == 0 {
		aj = y
		goto f
	}
	z = bf + bg*44
	*(*int32)(unsafe.Add(a, uint32(z))) = 81
	*(*int32)(unsafe.Add(a, uint32(z+4))) = ag
	eP = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = eQ
	aj = 0
f:
	m.G0 = e + 16
	if aj == -1 {
		c = y
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto P
	}
	bi = -1
	c9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	da = Fn4212(m, l0, ak, c9, d, 0)
	a = m.M
	if da == bi {
		c = bi
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	if db == 28 {
		goto Q
	}
	bj = 2
R:
	bk = b + 112
	dd = m.G0
	bl = 16
	f = dd - bl
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	bm = al + 8
	eT = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(f))) = eT
	am = -1
	an = al + bl
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	df = Fn4148(m, f, de+1)
	a = m.M
	if df == am {
		ao = am
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = dg
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bp
	if bp == 0 {
		ao = am
		goto g
	}
	A = bn + bo*44
	*(*int32)(unsafe.Add(a, uint32(A))) = 52
	*(*int32)(unsafe.Add(a, uint32(A+4))) = bj
	eU = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(A+8))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(A+16))) = eV
	ao = 0
g:
	m.G0 = f + 16
	if ao != -1 {
		goto h
	}
	c = -1
	goto a
N:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+728)))
	c3 = Fn4234(m, c2, u)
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
	ag = c3
	goto O
h:
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto S
	}
	bw = -1
	dm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dn = Fn4212(m, l0, as, dm, d+1, 0)
	a = m.M
	if dn == bw {
		c = bw
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(do+28)))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e2
	D = -1
	bx = b + 48
	dp = m.G0
	by = 16
	h = dp - by
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	bz = at + 8
	e3 = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(h))) = e3
	au = at + by
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	dr = Fn4148(m, h, dq+1)
	a = m.M
	if dr == D {
		av = D
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = ds
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bC
	if bC == 0 {
		av = D
		goto j
	}
	E = bA + bB*44
	*(*int32)(unsafe.Add(a, uint32(E))) = 52
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 5
	e4 = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(E+8))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(E+16))) = e5
	av = 0
j:
	m.G0 = h + 16
	if av != -1 {
		goto k
	}
	c = D
	goto a
P:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ap = *(*int32)(unsafe.Add(a, uint32(dh+28)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	B = -1
	bq = b + 96
	di = m.G0
	br = 16
	g = di - br
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	bs = ap + 8
	eY = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eY
	aq = ap + br
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	dk = Fn4148(m, g, dj+1)
	a = m.M
	if dk == B {
		ar = B
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = dl
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv
	if bv == 0 {
		ar = B
		goto l
	}
	C = bt + bu*44
	*(*int32)(unsafe.Add(a, uint32(C))) = 51
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 7
	eZ = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(C+8))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = e0
	ar = 0
l:
	m.G0 = g + 16
	if ar == -1 {
		c = B
		goto a
	}
	goto h
Q:
	bj = 3
	goto R
k:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	F = -1
	bD = 1
	bE = b + 32
	du = m.G0
	bF = 16
	i = du - bF
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	bG = aw + 8
	e8 = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(i))) = e8
	ax = aw + bF
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = Fn4148(m, i, dv+bD)
	a = m.M
	if dw == F {
		ay = F
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = dx
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ
	if bJ == 0 {
		ay = F
		goto m
	}
	G = bH + bI*44
	*(*int32)(unsafe.Add(a, uint32(G))) = 57
	*(*int32)(unsafe.Add(a, uint32(G+4))) = bD
	e9 = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(G+8))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(G+16))) = fa
	ay = 0
m:
	m.G0 = i + 16
	if ay == -1 {
		c = F
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	bK = -1
	dz = Fn4173(m, l0, b+16, dy, 2)
	a = m.M
	if dz == bK {
		c = bK
		goto a
	}
	Y = base.B2i32(as != 0)
	goto b
S:
	if t&1 != 0 {
		a7 = af
		goto c
	}
	goto k
M:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aB = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fe
	H = -1
	bN = b + 208
	dG = m.G0
	bO = 16
	j = dG - bO
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	bP = aB + 8
	ff = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ff
	aC = aB + bO
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	dI = Fn4148(m, j, dH+1)
	a = m.M
	if dI == H {
		aD = H
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = dJ
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS == 0 {
		aD = H
		goto n
	}
	I = bQ + bR*44
	*(*int32)(unsafe.Add(a, uint32(I))) = 81
	*(*int32)(unsafe.Add(a, uint32(I+4))) = aA
	fg = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = fh
	aD = 0
n:
	m.G0 = j + 16
	if aD == -1 {
		c = H
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aE = *(*int32)(unsafe.Add(a, uint32(dK+28)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fj
	J = -1
	bT = b + 192
	dL = m.G0
	bU = 16
	k = dL - bU
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bV = aE + 8
	fk = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fk
	aF = aE + bU
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	dN = Fn4148(m, k, dM+1)
	a = m.M
	if dN == J {
		aG = J
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	dO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = dO
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY
	if bY == 0 {
		aG = J
		goto o
	}
	K = bW + bX*44
	*(*int32)(unsafe.Add(a, uint32(K))) = 51
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 9
	fl = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(K+8))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(K+16))) = fm
	aG = 0
o:
	m.G0 = k + 16
	if aG == -1 {
		c = J
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aH == 0 {
		goto T
	}
	bZ = -1
	dP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dQ = Fn4212(m, l0, aH, dP, d, 1)
	a = m.M
	if dQ == bZ {
		c = bZ
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fo
	L = -1
	b0 = b + 176
	dS = m.G0
	b1 = 16
	l = dS - b1
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	b2 = aI + 8
	fp = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(l))) = fp
	aJ = aI + b1
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dU = Fn4148(m, l, dT+1)
	a = m.M
	if dU == L {
		aK = L
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = dV
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b5
	if b5 == 0 {
		aK = L
		goto p
	}
	N = b3 + b4*44
	*(*int32)(unsafe.Add(a, uint32(N))) = 52
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 5
	fq = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(N+8))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	*(*int64)(unsafe.Add(a, uint32(N+16))) = fr
	aK = 0
p:
	m.G0 = l + 16
	if aK != -1 {
		goto q
	}
	c = L
	goto a
K:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+728)))
	dE = Fn4234(m, dD, v)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto r
	}
	Fn2323(m, v)
	a = m.M
r:
	aA = dE
	goto L
q:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = *(*int32)(unsafe.Add(a, uint32(dW+28)))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ft
	O = -1
	b6 = 1
	b7 = b + 160
	dX = m.G0
	b8 = 16
	n = dX - b8
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	b9 = aL + 8
	fu = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fu
	aM = aL + b8
	dY = *(*int32)(unsafe.Add(a, uint32(aM)))
	dZ = Fn4148(m, n, dY+b6)
	a = m.M
	if dZ == O {
		aN = O
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aL+12))) = d0
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc
	if cc == 0 {
		aN = O
		goto s
	}
	P = ca + cb*44
	*(*int32)(unsafe.Add(a, uint32(P))) = 57
	*(*int32)(unsafe.Add(a, uint32(P+4))) = b6
	fv = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(P+16))) = fw
	aN = 0
s:
	m.G0 = n + 16
	if aN == -1 {
		c = O
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(az)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fy
	cd = -1
	d2 = Fn4173(m, l0, b+144, d1, 2)
	a = m.M
	if d2 == cd {
		c = cd
		goto a
	}
	Y = base.B2i32(aH != 0)
	goto b
T:
	if t&1 != 0 {
		a7 = az
		goto c
	}
	goto q
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d8+28)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	Q = -1
	cg = b + 288
	d9 = m.G0
	ch = 16
	o = d9 - ch
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	ci = aQ + 8
	fB = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fB
	aR = aQ + ch
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	eb = Fn4148(m, o, ea+1)
	a = m.M
	if eb == Q {
		aS = Q
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ+12))) = ec
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl
	if cl == 0 {
		aS = Q
		goto t
	}
	R = cj + ck*44
	*(*int32)(unsafe.Add(a, uint32(R))) = 81
	*(*int32)(unsafe.Add(a, uint32(R+4))) = aP
	fC = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = fD
	aS = 0
t:
	m.G0 = o + 16
	if aS == -1 {
		c = Q
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fF
	S = -1
	cm = 8
	cn = b + 272
	ee = m.G0
	co = 16
	p = ee - co
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	cp = aT + cm
	fG = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fG
	aU = aT + co
	ef = *(*int32)(unsafe.Add(a, uint32(aU)))
	eg = Fn4148(m, p, ef+1)
	a = m.M
	if eg == S {
		aV = S
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = eh
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs == 0 {
		aV = S
		goto u
	}
	T = cq + cr*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 51
	*(*int32)(unsafe.Add(a, uint32(T+4))) = cm
	fH = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = fI
	aV = 0
u:
	m.G0 = p + 16
	if aV == -1 {
		c = S
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aW == 0 {
		goto U
	}
	ct = -1
	ei = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ej = Fn4212(m, l0, aW, ei, d, 0)
	a = m.M
	if ej == ct {
		c = ct
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(ek+28)))
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fK
	U = -1
	cu = b + 256
	el = m.G0
	cv = 16
	q = el - cv
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	cw = aX + 8
	fL = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fL
	aY = aX + cv
	em = *(*int32)(unsafe.Add(a, uint32(aY)))
	en = Fn4148(m, q, em+1)
	a = m.M
	if en == U {
		aZ = U
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	eo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = eo
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cz
	if cz == 0 {
		aZ = U
		goto v
	}
	V = cx + cy*44
	*(*int32)(unsafe.Add(a, uint32(V))) = 52
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 5
	fM = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(V+16))) = fN
	aZ = 0
v:
	m.G0 = q + 16
	if aZ != -1 {
		goto w
	}
	c = U
	goto a
H:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+728)))
	d7 = Fn4234(m, d6, w)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto x
	}
	Fn2323(m, w)
	a = m.M
x:
	aP = d7
	goto I
w:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ep+28)))
	fO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fP
	W = -1
	cA = 1
	cB = b + 240
	eq = m.G0
	cC = 16
	r = eq - cC
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	cD = a0 + 8
	fQ = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(r))) = fQ
	a1 = a0 + cC
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	es = Fn4148(m, r, er+cA)
	a = m.M
	if es == W {
		a2 = W
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	et = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = et
	cF = *(*int32)(unsafe.Add(a, uint32(a1)))
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cG
	if cG == 0 {
		a2 = W
		goto y
	}
	X = cE + cF*44
	*(*int32)(unsafe.Add(a, uint32(X))) = 57
	*(*int32)(unsafe.Add(a, uint32(X+4))) = cA
	fR = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(X+8))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	*(*int64)(unsafe.Add(a, uint32(X+16))) = fS
	a2 = 0
y:
	m.G0 = r + 16
	if a2 == -1 {
		c = W
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fU
	cH = -1
	ev = Fn4173(m, l0, b+224, eu, 2)
	a = m.M
	if ev == cH {
		c = cH
		goto a
	}
	Y = base.B2i32(aW != 0)
	goto b
U:
	if t&1 != 0 {
		a7 = aO
		goto c
	}
	goto w
F:
	cO = aa
	goto G
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ew, ax, g, bh, ay, ex, ac, ey, ez, eA, eB, eC, eD, eE, eF, bi int32
	var eG, az, b, aA, bj, bk, aB, bl, bm, bn, eH, aC, h, I, bo, bp int32
	var bq, ad, br, bs, bt, bu, aD, bv, bw, o, aE, bx, eI, by, J, aF int32
	var bz, bA, w, bB, bC, eJ, bD, K, aG, bE, bF, x, bG, bH, eK, aH int32
	var i, L, bI, bJ, bK, ae, bL, bM, bN, bO, aI, bP, bQ, p, aJ, bR int32
	var eL, bS, N, aK, bT, bU, y, bV, bW, eM, aL, j, O, bX, bY, bZ int32
	var af, b0, b1, b2, b3, aM, b4, b5, q, aN, b6, ag, b7, b8, b9, ca int32
	var eN, cb, P, aO, cc, cd, z, ce, cf, eO, cg, Q, aP, ch, ci, A int32
	var cj, aQ, r, R, ck, cl, aR, S, aS, cm, cn, B, co, cp, cq, cr int32
	var cs, e, eP, eQ, ct, cu, cv, ah, cw, cx, cy, cz, cA, ai, cB, cC int32
	var cD, eR, cE, aj, cF, cG, cH, d, eS, eT, cI, cJ, cK, ak, cL, cM int32
	var cN, cO, eU, cP, T, aT, cQ, cR, C, cS, cT, cU, eV, cV, aU, cW int32
	var cX, aV, cY, cZ, eW, c0, c1, eX, c2, eY, aW, c3, c4, c5, eZ, c6 int32
	var aX, c7, c8, aY, c9, da, e0, db, dc, e1, dd, e2, aZ, de, e3, a0 int32
	var k, U, df, dg, dh, al, di, dj, dk, dl, a1, dm, dn, s, a2, am int32
	var a3, do, dp, dq, e4, dr, V, a4, ds, dt, D, du, dv, dw, e5, an int32
	var dx, dy, dz, dA, e6, dB, f, e7, e8, dC, dD, dE, ao, dF, dG, dH int32
	var dI, e9, dJ, W, a5, dK, dL, E, dM, fa, a6, l, X, dN, dO, dP int32
	var ap, dQ, dR, dS, dT, a7, dU, dV, t, a8, aq, a9, dW, dX, dY, fb int32
	var dZ, Y, ba, d0, d1, F, d2, fc, bb, n, Z, d3, d4, d5, ar, d6 int32
	var d7, d8, d9, bc, ea, eb, u, bd, ec, ed, as, ee, ef, eg, fd, eh int32
	var aa, be, ei, ej, G, ek, el, fe, em, ab, bf, en, eo, H, ep, at int32
	var ff, au, av, eq, er, aw, c, bg, es, et, eu, ev, v int32
	_ = eC
	ew = m.G0
	ax = 16
	g = ew - ax
	m.G0 = g
	bh = 19721924
	ay = g + 4
	ex = m.G0
	ac = ex - ax
	m.G0 = ac
	ey = *(*int32)(unsafe.Add(a, _consts[97]))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+87))))
	if ez&ax != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	eC = Fn4454(m, eB, 17030080, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA
	az = -1
I:
	m.G0 = ac + 16
	if 0 <= az {
		goto ao
	}
	v = -1
h:
	m.G0 = g + 16
	return v
ao:
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == 0 {
		goto ap
	}
	if b != 19619644 {
		goto aq
	}
ap:
	aA = 0
	if b == aA {
		v = aA
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		v = aA
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	aB = 0
	if bk == aB {
		eu = aB
		ev = b
		goto J
	}
	v = aB
	goto h
an:
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(eF+3840)))
	if bi == 0 {
		*(*int32)(unsafe.Add(a, uint32(ay))) = 0
		az = eD
		goto I
	}
	eG = Fn1954(m, bi, bh, ay)
	a = m.M
	az = eG
	goto I
J:
	Fn2323(m, ev)
	a = m.M
	v = eu
	goto h
aq:
	bl = 0
	bm = base.B2i32(l4 != bl) & base.B2i32(l4 != 19619644)
	if l5 == bl {
		goto K
	}
	if l5 == 19619644 {
		goto K
	}
	if bm == 0 {
		goto ar
	}
	bn = -1
	if b != 0 {
		goto as
	}
	eH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eH, 16902401)
	a = m.M
	aE = -1
L:
	if aE < 0 {
		c = bn
		goto a
	}
	bx = Fn4469(m)
	a = m.M
	if b != 0 {
		goto at
	}
	if bx != 0 {
		w = -1
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eI, 16878815)
	a = m.M
	bB = -1
au:
	if bB < 0 {
		c = bn
		goto a
	}
av:
	bW = -1
	if b != 0 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eM, 16902401)
	a = m.M
	aN = -1
M:
	if -1 < aN {
		goto ax
	}
	b6 = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if ag == b7 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b8 {
		goto z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b9
	if b9 != 0 {
		goto z
	}
	Fn2323(m, ag)
	a = m.M
z:
	ca = Fn4469(m)
	a = m.M
	if b != 0 {
		goto ay
	}
	if ca != 0 {
		z = -1
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eN, 16878815)
	a = m.M
	ce = -1
az:
	if ce < 0 {
		c = bW
		goto a
	}
ax:
	cf = Fn4469(m)
	a = m.M
	if b != 0 {
		goto aA
	}
	if cf != 0 {
		A = -1
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eO, 16878815)
	a = m.M
	cj = -1
aB:
	if cj < 0 {
		c = bW
		goto a
	}
N:
	aQ = 0
	r = Fn3310(m, 16873147)
	a = m.M
	if r == aQ {
		e = aQ
		goto u
	}
	R = Fn3310(m, 16863940)
	a = m.M
	if R != 0 {
		goto aC
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		e = aQ
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	aR = 0
	if cl == aR {
		cs = aR
		goto O
	}
	e = aR
u:
	if e == 0 {
		goto v
	}
	if e != 0 {
		goto aD
	}
	ct = 0
aE:
	if ct != 0 {
		goto aF
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto v
	}
	Fn2323(m, e)
	a = m.M
v:
	cA = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if ai == cB {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto A
	}
	Fn2323(m, ai)
	a = m.M
A:
	if l3 == 0 {
		goto l
	}
	if l3 == 19619644 {
		goto l
	}
	eR = Fn5735(m, l3, 17036313, b)
	a = m.M
	if -1 < eR {
		goto l
	}
	cE = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if aj == cF {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto l
	}
	Fn2323(m, aj)
	a = m.M
l:
	if l1 != 0 {
		goto aG
	}
	c = -1
a:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		v = c
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = et
	if et != 0 {
		v = c
		goto h
	}
	eu = c
	ev = bg
	goto J
K:
	if bm == 0 {
		goto N
	}
	bH = -1
	if b != 0 {
		goto aH
	}
	eK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eK, 16902401)
	a = m.M
	aJ = -1
P:
	if aJ < 0 {
		c = bH
		goto a
	}
	bR = Fn4469(m)
	a = m.M
	if b != 0 {
		goto aI
	}
	if bR != 0 {
		y = -1
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eL, 16878815)
	a = m.M
	bV = -1
aJ:
	if bV < 0 {
		c = bH
		goto a
	}
	goto N
ar:
	bC = Fn4469(m)
	a = m.M
	if b != 0 {
		goto aK
	}
	if bC != 0 {
		x = -1
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eJ, 16878815)
	a = m.M
	bG = -1
aL:
	if 0 <= bG {
		goto av
	}
	c = -1
	goto a
as:
	aC = -1
	h = Fn2349(m, b, 19724252)
	a = m.M
	if h == 0 {
		o = aC
		goto b
	}
	I = Fn2333(m, l4)
	a = m.M
	if I != 0 {
		goto aM
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		o = aC
		goto b
	}
	bp = -1
	bq = bo + bp
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		o = bp
		goto b
	}
	Fn2323(m, h)
	a = m.M
	aE = -1
	goto L
b:
	aE = o
	goto L
aM:
	ad = Fn903(m, h, I)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto Q
	}
	Fn2323(m, I)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	Fn2323(m, h)
	a = m.M
R:
	if ad == 0 {
		o = aC
		goto b
	}
	aD = 0
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		o = aD
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw
	if bw != 0 {
		o = aD
		goto b
	}
	Fn2323(m, ad)
	a = m.M
	o = aD
	goto b
i:
	bB = w
	goto au
at:
	by = -1
	if bx != 0 {
		w = by
		goto i
	}
	J = Fn3310(m, 17032206)
	a = m.M
	if J == 0 {
		w = by
		goto i
	}
	aF = Fn1423(m, J, b, 1)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		w = aF
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		w = aF
		goto i
	}
	Fn2323(m, J)
	a = m.M
	w = aF
	goto i
n:
	bG = x
	goto aL
aK:
	bD = -1
	if bC != 0 {
		x = bD
		goto n
	}
	K = Fn3310(m, 17032051)
	a = m.M
	if K == 0 {
		x = bD
		goto n
	}
	aG = Fn1423(m, K, b, 1)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		x = aG
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		x = aG
		goto n
	}
	Fn2323(m, K)
	a = m.M
	x = aG
	goto n
aH:
	aH = -1
	i = Fn2349(m, b, 19724252)
	a = m.M
	if i == 0 {
		p = aH
		goto c
	}
	L = Fn2333(m, l4)
	a = m.M
	if L != 0 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		p = aH
		goto c
	}
	bJ = -1
	bK = bI + bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		p = bJ
		goto c
	}
	Fn2323(m, i)
	a = m.M
	aJ = -1
	goto P
c:
	aJ = p
	goto P
aN:
	ae = Fn903(m, i, L)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto S
	}
	Fn2323(m, L)
	a = m.M
S:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto T
	}
	Fn2323(m, i)
	a = m.M
T:
	if ae == 0 {
		p = aH
		goto c
	}
	aI = 0
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		p = aI
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		p = aI
		goto c
	}
	Fn2323(m, ae)
	a = m.M
	p = aI
	goto c
m:
	bV = y
	goto aJ
aI:
	bS = -1
	if bR != 0 {
		y = bS
		goto m
	}
	N = Fn3310(m, 17036346)
	a = m.M
	if N == 0 {
		y = bS
		goto m
	}
	aK = Fn1423(m, N, b, 1)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		y = aK
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		y = aK
		goto m
	}
	Fn2323(m, N)
	a = m.M
	y = aK
	goto m
aw:
	aL = -1
	j = Fn2349(m, b, 19724252)
	a = m.M
	if j == 0 {
		q = aL
		goto d
	}
	O = Fn2334(m, l5)
	a = m.M
	if O != 0 {
		goto aO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		q = aL
		goto d
	}
	bY = -1
	bZ = bX + bY
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		q = bY
		goto d
	}
	Fn2323(m, j)
	a = m.M
	aN = -1
	goto M
d:
	aN = q
	goto M
aO:
	af = Fn903(m, j, O)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto U
	}
	Fn2323(m, O)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto V
	}
	Fn2323(m, j)
	a = m.M
V:
	if af == 0 {
		q = aL
		goto d
	}
	aM = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		q = aM
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b5
	if b5 != 0 {
		q = aM
		goto d
	}
	Fn2323(m, af)
	a = m.M
	q = aM
	goto d
j:
	ce = z
	goto az
ay:
	cb = -1
	if ca != 0 {
		z = cb
		goto j
	}
	P = Fn3310(m, 16979351)
	a = m.M
	if P == 0 {
		z = cb
		goto j
	}
	aO = Fn1423(m, P, b, 1)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		z = aO
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cd
	if cd != 0 {
		z = aO
		goto j
	}
	Fn2323(m, P)
	a = m.M
	z = aO
	goto j
k:
	cj = A
	goto aB
aA:
	cg = -1
	if cf != 0 {
		A = cg
		goto k
	}
	Q = Fn3310(m, 17038673)
	a = m.M
	if Q == 0 {
		A = cg
		goto k
	}
	aP = Fn1423(m, Q, b, 1)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		A = aP
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		A = aP
		goto k
	}
	Fn2323(m, Q)
	a = m.M
	A = aP
	goto k
O:
	Fn2323(m, r)
	a = m.M
	e = cs
	goto u
aC:
	S = Fn4799(m, r)
	a = m.M
	if S != 0 {
		goto aP
	}
	B = 0
B:
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	if cp != 0 {
		goto W
	}
	Fn2323(m, R)
	a = m.M
W:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		e = B
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		e = B
		goto u
	}
	cs = B
	goto O
aP:
	aS = Fn2349(m, S, R)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		B = aS
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		B = aS
		goto B
	}
	Fn2323(m, S)
	a = m.M
	B = aS
	goto B
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	ah = Fn899(m, e, g+8, 2, 0)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto X
	}
	Fn2323(m, e)
	a = m.M
X:
	if ah == 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto Y
	}
	Fn2323(m, ah)
	a = m.M
Y:
	c = 0
	goto a
aD:
	eP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+64)))
	ct = base.B2i32(eQ != 0)
	goto aE
aG:
	if l1 == 19619644 {
		c = -1
		goto a
	}
	d = Fn2349(m, l1, 19702064)
	a = m.M
	if d == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+87))))
	if eT&16 != 0 {
		goto aQ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	cK = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if ak == cL {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		goto D
	}
	Fn2323(m, ak)
	a = m.M
D:
	cO = Fn4469(m)
	a = m.M
	if b != 0 {
		goto aR
	}
	if cO != 0 {
		C = -1
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eU, 16878815)
	a = m.M
	cS = -1
aS:
	if !(0 <= cS) {
		c = -1
		goto a
	}
w:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if e5&2 == 0 {
		goto aT
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+440)))
	dx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dx {
		dB = an
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dx + 1
	f = an
aU:
	if f == 0 {
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+87))))
	if e8&16 != 0 {
		goto aV
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto E
	}
	Fn2323(m, f)
	a = m.M
E:
	dE = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	if ao == dF {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto F
	}
	Fn2323(m, ao)
	a = m.M
F:
	dI = Fn4469(m)
	a = m.M
	if b != 0 {
		goto aW
	}
	if dI != 0 {
		E = -1
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e9, 16878815)
	a = m.M
	dM = -1
aX:
	if 0 <= dM {
		goto x
	}
	c = -1
	goto a
aQ:
	cT = 19707264
	if d != cT {
		goto aY
	}
	c3 = 1
aZ:
	if c3 != 0 {
		goto aa
	}
	c4 = 19701904
	if d != c4 {
		goto a0
	}
	de = 1
a1:
	if de != 0 {
		goto aa
	}
	if b != 0 {
		goto a2
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, e3, 16902401)
	a = m.M
	a2 = -1
ab:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < a2 {
		goto a3
	}
	if 1073741823 < am {
		c = -1
		goto a
	}
	a3 = -1
	do = am + a3
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		c = a3
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = a3
	goto a
o:
	cS = C
	goto aS
aR:
	cP = -1
	if cO != 0 {
		C = cP
		goto o
	}
	T = Fn3310(m, 16978976)
	a = m.M
	if T == 0 {
		C = cP
		goto o
	}
	aT = Fn1423(m, T, b, 1)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cQ {
		C = aT
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cR
	if cR != 0 {
		C = aT
		goto o
	}
	Fn2323(m, T)
	a = m.M
	C = aT
	goto o
aa:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
	goto w
aY:
	cU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[98]))
	cV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if eV != cV {
		aW = cU
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	cW = 2
	cX = 7
	aV = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cY = int32(uint32(aV)>>(uint(cW)%32)) & cX
	if int32(uint32(aU)>>(uint(cW)%32))&cX != cY {
		aW = cU
		goto ac
	}
	if aV&32 == 0 {
		goto a4
	}
	if aV&64 != 0 {
		goto a5
	}
	cZ = 28
a6:
	c0 = d + cZ
a7:
	if aU&32 == 0 {
		goto a8
	}
	if aU&64 != 0 {
		goto a9
	}
	c1 = 28
ba:
	c2 = cT + c1
bb:
	eY = Fn9530(m, c0, c2, cY*cV)
	a = m.M
	aW = base.B2i32(eY == 0)
ac:
	c3 = aW
	goto aZ
a4:
	eW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c0 = eW
	goto a7
a5:
	cZ = 20
	goto a6
a8:
	eX = *(*int32)(unsafe.Add(a, _consts[100]))
	c2 = eX
	goto bb
a9:
	c1 = 20
	goto ba
a0:
	c5 = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[101]))
	c6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if eZ != c6 {
		aZ = c5
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, _consts[102]))
	c7 = 2
	c8 = 7
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	c9 = int32(uint32(aY)>>(uint(c7)%32)) & c8
	if int32(uint32(aX)>>(uint(c7)%32))&c8 != c9 {
		aZ = c5
		goto ad
	}
	if aY&32 == 0 {
		goto bc
	}
	if aY&64 != 0 {
		goto bd
	}
	da = 28
be:
	db = d + da
bf:
	if aX&32 == 0 {
		goto bg
	}
	if aX&64 != 0 {
		goto bh
	}
	dc = 28
bi:
	dd = c4 + dc
bj:
	e2 = Fn9530(m, db, dd, c9*c6)
	a = m.M
	aZ = base.B2i32(e2 == 0)
ad:
	de = aZ
	goto a1
bc:
	e0 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	db = e0
	goto bf
bd:
	da = 20
	goto be
bg:
	e1 = *(*int32)(unsafe.Add(a, _consts[103]))
	dd = e1
	goto bj
bh:
	dc = 20
	goto bi
a2:
	a0 = -1
	k = Fn2349(m, b, 19724252)
	a = m.M
	if k == 0 {
		s = a0
		goto e
	}
	U = Fn2333(m, d)
	a = m.M
	if U != 0 {
		goto bk
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		s = a0
		goto e
	}
	dg = -1
	dh = df + dg
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		s = dg
		goto e
	}
	Fn2323(m, k)
	a = m.M
	a2 = -1
	goto ab
e:
	a2 = s
	goto ab
bk:
	al = Fn903(m, k, U)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dj
	if dj != 0 {
		goto ae
	}
	Fn2323(m, U)
	a = m.M
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto af
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto af
	}
	Fn2323(m, k)
	a = m.M
af:
	if al == 0 {
		s = a0
		goto e
	}
	a1 = 0
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		s = a1
		goto e
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dn
	if dn != 0 {
		s = a1
		goto e
	}
	Fn2323(m, al)
	a = m.M
	s = a1
	goto e
a3:
	if 1073741823 < am {
		goto ag
	}
	dp = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ag
	}
	Fn2323(m, d)
	a = m.M
ag:
	dq = Fn4469(m)
	a = m.M
	if b != 0 {
		goto bl
	}
	if dq != 0 {
		D = -1
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, e4, 16878815)
	a = m.M
	du = -1
bm:
	if 0 <= du {
		goto w
	}
	c = -1
	goto a
q:
	du = D
	goto bm
bl:
	dr = -1
	if dq != 0 {
		D = dr
		goto q
	}
	V = Fn3310(m, 17002941)
	a = m.M
	if V == 0 {
		D = dr
		goto q
	}
	a4 = Fn1423(m, V, b, 1)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		D = a4
		goto q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dt
	if dt != 0 {
		D = a4
		goto q
	}
	Fn2323(m, V)
	a = m.M
	D = a4
	goto q
x:
	if l2 == 0 {
		goto y
	}
	if l2 == 19619644 {
		goto y
	}
	dY = Fn4469(m)
	a = m.M
	if b != 0 {
		goto bn
	}
	if dY != 0 {
		F = -1
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fb, 16878815)
	a = m.M
	d2 = -1
bo:
	if 0 <= d2 {
		goto bp
	}
	c = -1
	goto a
aV:
	if b != 0 {
		goto bq
	}
	fa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fa, 16902401)
	a = m.M
	a8 = -1
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < a8 {
		goto br
	}
	if 1073741823 < aq {
		c = -1
		goto a
	}
	a9 = -1
	dW = aq + a9
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	if dW != 0 {
		c = a9
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = a9
	goto a
Z:
	f = dB
	goto aU
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dz = Fn9547(m, dy, 46)
	a = m.M
	if dz != 0 {
		goto bs
	}
	dA = dy
bt:
	e6 = Fn3310(m, dA)
	a = m.M
	dB = e6
	goto Z
bs:
	dA = dz + 1
	goto bt
p:
	dM = E
	goto aX
aW:
	dJ = -1
	if dI != 0 {
		E = dJ
		goto p
	}
	W = Fn3310(m, 16978976)
	a = m.M
	if W == 0 {
		E = dJ
		goto p
	}
	a5 = Fn1423(m, W, b, 1)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dK {
		E = a5
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dL
	if dL != 0 {
		E = a5
		goto p
	}
	Fn2323(m, W)
	a = m.M
	E = a5
	goto p
bq:
	a6 = -1
	l = Fn2349(m, b, 19724252)
	a = m.M
	if l == 0 {
		t = a6
		goto f
	}
	X = Fn2333(m, f)
	a = m.M
	if X != 0 {
		goto bu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		t = a6
		goto f
	}
	dO = -1
	dP = dN + dO
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		t = dO
		goto f
	}
	Fn2323(m, l)
	a = m.M
	a8 = -1
	goto ah
f:
	a8 = t
	goto ah
bu:
	ap = Fn903(m, l, X)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dR
	if dR != 0 {
		goto ai
	}
	Fn2323(m, X)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto aj
	}
	Fn2323(m, l)
	a = m.M
aj:
	if ap == 0 {
		t = a6
		goto f
	}
	a7 = 0
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		t = a7
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		t = a7
		goto f
	}
	Fn2323(m, ap)
	a = m.M
	t = a7
	goto f
br:
	if 1073741823 < aq {
		goto x
	}
	dX = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
	goto x
y:
	el = Fn4469(m)
	a = m.M
	if b != 0 {
		goto bv
	}
	if el != 0 {
		H = -1
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fe, 16878815)
	a = m.M
	ep = -1
bw:
	if ep < 0 {
		c = -1
		goto a
	}
	at = 0
	ff = m.G0
	au = ff - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b
	av = Fn920(m, 19712252, au+12, -2147483647, at)
	a = m.M
	if av != 0 {
		goto bx
	}
	aw = -1
G:
	m.G0 = au + 16
	c = aw >> 31
	goto a
bp:
	if b != 0 {
		goto by
	}
	fc = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fc, 16902401)
	a = m.M
	bd = -1
ak:
	if -1 < bd {
		goto y
	}
	ec = 0
	ed = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec
	if as == ec {
		goto H
	}
	ee = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ef
	if ef != 0 {
		goto H
	}
	Fn2323(m, as)
	a = m.M
H:
	eg = Fn4469(m)
	a = m.M
	if b != 0 {
		goto bz
	}
	if eg != 0 {
		G = -1
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fd, 16878815)
	a = m.M
	ek = -1
bA:
	if ek < 0 {
		c = -1
		goto a
	}
	goto y
r:
	d2 = F
	goto bo
bn:
	dZ = -1
	if dY != 0 {
		F = dZ
		goto r
	}
	Y = Fn3310(m, 17032206)
	a = m.M
	if Y == 0 {
		F = dZ
		goto r
	}
	ba = Fn1423(m, Y, b, 1)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		F = ba
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		F = ba
		goto r
	}
	Fn2323(m, Y)
	a = m.M
	F = ba
	goto r
by:
	bb = -1
	n = Fn2349(m, b, 19724252)
	a = m.M
	if n == 0 {
		u = bb
		goto g
	}
	Z = Fn2333(m, l2)
	a = m.M
	if Z != 0 {
		goto bB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		u = bb
		goto g
	}
	d4 = -1
	d5 = d3 + d4
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		u = d4
		goto g
	}
	Fn2323(m, n)
	a = m.M
	bd = -1
	goto ak
g:
	bd = u
	goto ak
bB:
	ar = Fn903(m, n, Z)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		goto al
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7
	if d7 != 0 {
		goto al
	}
	Fn2323(m, Z)
	a = m.M
al:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d8 {
		goto am
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d9
	if d9 != 0 {
		goto am
	}
	Fn2323(m, n)
	a = m.M
am:
	if ar == 0 {
		u = bb
		goto g
	}
	bc = 0
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ea {
		u = bc
		goto g
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eb
	if eb != 0 {
		u = bc
		goto g
	}
	Fn2323(m, ar)
	a = m.M
	u = bc
	goto g
t:
	ek = G
	goto bA
bz:
	eh = -1
	if eg != 0 {
		G = eh
		goto t
	}
	aa = Fn3310(m, 16979326)
	a = m.M
	if aa == 0 {
		G = eh
		goto t
	}
	be = Fn1423(m, aa, b, 1)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		G = be
		goto t
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		G = be
		goto t
	}
	Fn2323(m, aa)
	a = m.M
	G = be
	goto t
s:
	ep = H
	goto bw
bv:
	em = -1
	if el != 0 {
		H = em
		goto s
	}
	ab = Fn3310(m, 17038673)
	a = m.M
	if ab == 0 {
		H = em
		goto s
	}
	bf = Fn1423(m, ab, b, 1)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		H = bf
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		H = bf
		goto s
	}
	Fn2323(m, ab)
	a = m.M
	H = bf
	goto s
bx:
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eq {
		aw = at
		goto G
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = er
	if er != 0 {
		aw = at
		goto G
	}
	Fn2323(m, av)
	a = m.M
	aw = at
	goto G
}
func Fn4532(m *base.Module, l0 int32) int32 {
	a := m.M
	var bt, b, q, I, J, aj, K, ak, d, r, al, bu, L, am, bv, bw int32
	var an, ao, h, N, i, ap, O, aq, ar, P, as, bx, by, at, Q, au int32
	var bz, av, R, bA, c, bB, bC, aw, ax, ay, bD, bE, az, aA, S, aB int32
	var aC, s, bF, T, bG, j, aD, aE, aF, bH, aG, bI, t, aH, U, aI int32
	var bJ, u, bK, aJ, v, aK, w, x, bL, y, aL, bM, V, z, bN, A int32
	var aM, bO, aN, W, aO, aP, bP, bQ, aQ, e, aR, f, aS, bR, aT, aU int32
	var X, aV, aW, aX, Y, B, k, aY, aZ, Z, a0, bS, bT, a1, aa, a2 int32
	var bU, a3, a4, a5, ab, a6, l, a7, ac, a8, a9, ba, bb, C, bc, D int32
	var ad, bd, be, bf, bg, bh, n, bV, bW, bX, o, p, E, bi, bj, bk int32
	var bl, bm, bn, bo, ae, bp, af, bY, bZ, b0, ag, b1, bq, b2, b3, ah int32
	var b4, F, b5, ai, b6, G, b7, H, br, b8, bs, g int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	_, _, _, _ = bC, bI, bK, bL
	bt = m.G0
	b = bt - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto o
	}
	g = 0
d:
	m.G0 = b + 16
	return g
o:
	I = -1
	J = q
p:
	aj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if I < aj {
		goto q
	}
	K = I
r:
	ak = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if ak != 0 {
		I = K
		J = ak
		goto p
	}
	d = K + 1
	r = q
s:
	al = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if al < 1 {
		e = d
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	L = bu + al<<5
	am = L + -32
	if am == 0 {
		e = d
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<3)+uint32(_consts[104]))))
	if bw&8 == 0 {
		e = d
		goto b
	}
	an = L + -8
	ao = an
t:
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	N = h + 20
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	if i == 0 {
		ao = h + 16
		goto t
	}
	if i < 1 {
		e = d
		goto b
	}
	ap = h + 12
	O = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = O + i<<5 + -32
	if aq == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ar+-103) < 2 {
		goto g
	}
	if ar == 33 {
		goto g
	}
u:
	P = O
	as = i
v:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[104]))))
	if by&64 != 0 {
		goto g
	}
	at = as + -1
	if at == 0 {
		e = d
		goto b
	}
	P = P + 32
	as = at
	goto v
q:
	K = aj
	goto r
w:
	f = q
x:
	aS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if aS < 1 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aT = bR + aS<<5
	aU = aT + -32
	if aU == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = X + -74
	if 30 < uint32(aV) {
		goto k
	}
	if int32(1)<<(uint(aV)%32)&1610612743 == 0 {
		goto k
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if a5 != 0 {
		f = a5
		goto x
	}
	ab = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 == ab {
		g = ab
		goto d
	}
	l = a6
z:
	a7 = l + 20
	ac = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ac < 1 {
		goto e
	}
	a8 = l + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 + ac<<5
	bb = ba + -32
	if bb == 0 {
		goto e
	}
	C = -1
	bc = ac
	D = 8
	ad = a9
	bd = C
	be = C
	bf = 0
	bg = C
	bh = C
A:
	n = ad + D
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if bV != -1 {
		o = bc
		p = ad
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bd
	bW = *(*int32)(unsafe.Add(a, uint32(a7)))
	bX = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = bW
	p = bX
B:
	E = p + D
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = D + 32
	bn = bf + 1
	if bn < o {
		bc = o
		D = bm
		ad = p
		bd = bi
		be = bk
		bf = bn
		bg = bj
		bh = bl
		goto A
	}
	if o < 1 {
		goto h
	}
	bo = p + o<<5 + -32
	if bo == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = ae + -74
	if 30 < uint32(bp) {
		goto C
	}
	if int32(1)<<(uint(bp)%32)&1610612743 != 0 {
		goto c
	}
C:
	switch ae + -257 {
	case 0, 3:
		goto c
	case 1, 2:
		goto h
	default:
	}
	if ae == 33 {
		goto c
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(af+40)))
	if bY != 1 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af+20)))
	if bZ < 1 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = b0 + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b1 != -1 {
		goto c
	}
	bq = p + bm + -32
	ch = *(*int64)(unsafe.Add(a, uint32(bq)))
	ci = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(ag))) = ch
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2<<3)+uint32(_consts[104]))))
	if b3&8 == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ba+-8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	if b4 != 0 {
		G = ah
		goto l
	}
	F = ah
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(F+40)))
	if b5 != 1 {
		G = F
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	if b6 == 0 {
		F = ai
		goto D
	}
	G = ai
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(G+40)))
	if b7 != 1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	br = H + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if b8 != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H+12))) = bk
	*(*int32)(unsafe.Add(a, uint32(br))) = bl
	*(*int32)(unsafe.Add(a, uint32(H+16))) = bj
	*(*int32)(unsafe.Add(a, uint32(H+20))) = bi
e:
	bs = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bs != 0 {
		l = bs
		goto z
	}
	g = ab
	goto d
b:
	aR = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aR != 0 {
		d = e
		r = aR
		goto s
	}
	goto w
g:
	Q = O + 8
	au = i
E:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 0 <= bz {
		e = d
		goto b
	}
	av = au + -1
	if av != 0 {
		Q = Q + 32
		au = av
		goto E
	}
	R = h + 40
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if bA < 2 {
		e = d
		goto b
	}
	c = Fn2580(m, 1, 56)
	a = m.M
	if c == 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[0]))
		bC = Fn1228(m, bB)
		a = m.M
		g = -1
		goto d
	}
	aw = 4
	ax = c + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = -1
	ay = l0 + aw
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if bE < 1 {
		goto m
	}
	az = 0
	aA = c + 24
	S = az
	aB = az
F:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 68719476768
	aC = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	T = c + 20
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	j = bG + 1
	if s != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j < aD {
		goto H
	}
	aE = j
I:
	aF = aE + aD
	bH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aG = Fn2580(m, aF, bH)
	a = m.M
	if aG != 0 {
		w = aG
		x = aF
		goto f
	}
	bI = Fn4493(m)
	a = m.M
	y = -1
i:
	if y != -1 {
		goto J
	}
	g = -1
	goto d
m:
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = 16
	aO = L + -24
	cd = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(aN+W))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aN+8))) = ce
	aP = h + W
	bP = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(c+W))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	*(*int32)(unsafe.Add(a, uint32(ax))) = d
	*(*int32)(unsafe.Add(a, uint32(aP))) = c
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aQ
	e = d + aQ
	goto b
J:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bM
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 1
	if 0 <= V {
		goto K
	}
	g = -1
	goto d
L:
	bL = Fn4493(m)
	a = m.M
	y = -1
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b+4))) = x
	y = 0
	goto i
G:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j < t {
		w = s
		x = t
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	U = aH * t
	aI = t << 1
	if j < aI {
		u = aI
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	u = bJ + j
M:
	if -1 < U {
		goto N
	}
	bK = Fn4493(m)
	a = m.M
	y = -1
	goto i
H:
	aE = 0
	goto I
N:
	aJ = u * aH
	v = Fn2581(m, s, aJ)
	a = m.M
	if v == 0 {
		goto L
	}
	aK = aJ - U
	if aK == 0 {
		w = v
		x = u
		goto f
	}
	base.MemoryFill(m, v+U, int32(0), aK)
	w = v
	x = u
	goto f
K:
	z = aL + V<<5
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	A = bN + S
	b9 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cc
	aM = aB + 1
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if aM < bO {
		S = S + 32
		aB = aM
		goto F
	}
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	if B < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aY = k + B<<5 + -32
	if aY == 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(aZ+-103) < 2 {
		goto j
	}
	if aZ == 33 {
		goto j
	}
O:
	Z = k
	a0 = B
P:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS<<3)+uint32(_consts[104]))))
	if bT&64 != 0 {
		goto j
	}
	a1 = a0 + -1
	if a1 == 0 {
		goto a
	}
	Z = Z + 32
	a0 = a1
	goto P
k:
	switch X + -257 {
	case 0, 3:
		goto a
	case 1, 2:
		goto Q
	default:
	}
	if X == 33 {
		goto a
	}
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aX == 0 {
		goto a
	}
	Y = aX
	goto n
y:
	aW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aW != 0 {
		Y = aW
		goto n
	}
	goto a
j:
	aa = k + 8
	a2 = B
R:
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 <= bU {
		goto a
	}
	a3 = a2 + -1
	if a3 != 0 {
		aa = aa + 32
		a2 = a3
		goto R
	}
	a4 = aT + -24
	cf = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = cg
	goto a
}
func Fn4930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cc, cd, b, af, J, K, ce, cf, ag, k, ah, ai, aj, ak, al, P int32
	var am, cg, an, ch, c, Q, ci, cj, ck, cl, R, ao, w, cm, ap, aq int32
	var ar, e, as, at, au, cn, co, av, cp, aw, cq, S, ax, x, cr, ay int32
	var az, aA, cs, aB, ct, aC, cu, aD, cv, cw, aE, aF, y, cx, aG, aH int32
	var aI, z, cy, aJ, aK, aL, f, aM, aN, aO, cz, cA, aP, cB, aQ, cC int32
	var T, aR, A, cD, aS, aT, aU, cE, aV, cF, aW, cG, aX, cH, cI, aY int32
	var aZ, B, cJ, a0, a1, a2, C, cK, a3, a4, a5, g, a6, a7, a8, cL int32
	var cM, a9, cN, ba, cO, U, bb, cP, n, cQ, cR, cS, cT, cU, bc, bd int32
	var D, cV, be, bf, bg, E, cW, bh, bi, bj, h, bk, bl, bm, cX, cY int32
	var bn, cZ, bo, c0, V, bp, c1, o, c2, c3, c4, c5, c6, bq, br, F int32
	var c7, bs, bt, bu, c8, p, c9, i, bv, bw, bx, da, db, by, bz, W int32
	var bA, dc, bB, dd, X, bC, de, q, df, dg, dh, di, dj, dk, G, dl int32
	var bD, bE, bF, dm, r, dn, j, bG, bH, bI, do, dp, bJ, bK, Y, bL int32
	var dq, bM, dr, Z, bN, ds, s, dt, du, dv, dw, dx, dy, H, dz, bO int32
	var bP, dA, t, dB, d, dC, dD, bQ, bR, dE, dF, bS, bT, aa, bU, L int32
	var bV, dG, bW, bX, bY, l, bZ, dH, b0, dI, b1, b2, dJ, u, dK, dL int32
	var dM, dN, dO, N, ab, dP, O, dQ, dR, dS, ac, dT, dU, b3, dV, I int32
	var dW, b4, b5, ad, dX, dY, dZ, d0, b6, b7, b8, b9, ae, ca, cb, v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cw, cx, cA, cI, cJ, cM, cU, cV, cY, c6, c7, db, dj, dl, dp
	_, _, _, _, _, _, _, _ = dx, dz, dF, dO, dU, dW, dY, d0
	cc = 0
	cd = m.G0
	b = cd - 160
	m.G0 = b
	af = -1
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	if K == cc {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106]))) = cf + -1
	Fn2386(m, K)
	a = m.M
	k = K
ag:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = k + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	am = k + -4
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | cg&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = ah
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = ah
	an = ai + 3824
	ch = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	c = k
ah:
	if c == 0 {
		v = af
		goto c
	}
	if c == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l0 == 0 {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if ci&536870912 != 0 {
		goto aj
	}
ai:
	if Q == 19614240 {
		goto ak
	}
	cj = Fn2866(m, Q, 19614240)
	a = m.M
	if cj == 0 {
		goto k
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ck, 16789825)
	a = m.M
	R = -1
l:
	if R < 0 {
		goto a
	}
	ao = b + 156
	w = Fn3310(m, 16935651)
	a = m.M
	if w != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ar = -1
am:
	if ar < 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if e == 0 {
		goto m
	}
	as = base.B2i32(e == 19571608)
	if as == base.B2i32(e != 19571624) {
		goto an
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16935651
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	co = Fn4454(m, cn, 16834950, b+112)
	a = m.M
m:
	av = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if aw == av {
		S = av
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	S = cq
ao:
	if l2 != 0 {
		goto o
	}
	if S != 0 {
		goto o
	}
	ax = b + 156
	x = Fn3310(m, 16935651)
	a = m.M
	if x != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	aA = -1
aq:
	if aA < 0 {
		goto ar
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto a
	}
ar:
	aB = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if aC == aB {
		aD = aB
		goto as
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = cu
as:
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16935651
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	cw = Fn4454(m, cv, 16834735, b+96)
	a = m.M
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		v = af
		goto c
	}
	ae = -1
	ca = b9 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		v = ae
		goto c
	}
	cb = ae
at:
	Fn2323(m, c)
	a = m.M
	v = cb
c:
	m.G0 = b + 160
	return v
af:
	ag = Fn4588(m, 19611248)
	a = m.M
	if ag != 0 {
		k = ag
		goto ag
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto ah
aj:
	cl = Fn1983(m, c, l0, 1, 0)
	a = m.M
	R = cl
	goto l
k:
	Fn4503(m, 16937485, 4369)
	a = m.M
	R = -1
	goto l
p:
	aI = b + 156
	z = Fn3310(m, 16871067)
	a = m.M
	if z != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aL = -1
av:
	if aL < 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == 0 {
		goto q
	}
	aM = base.B2i32(f == 19571608)
	if aM == base.B2i32(f != 19571624) {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto r
	}
	Fn2323(m, f)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16871067
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	cA = Fn4454(m, cz, 16834950, b+80)
	a = m.M
q:
	aP = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if aQ == aP {
		T = aP
		goto ax
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	T = cC
ax:
	if l2 != 0 {
		goto s
	}
	if T != 0 {
		goto s
	}
	aR = b + 156
	A = Fn3310(m, 16871067)
	a = m.M
	if A != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aU = -1
az:
	if aU < 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cE != 0 {
		goto a
	}
aA:
	aV = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if aW == aV {
		aX = aV
		goto aB
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = cG
aB:
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16871067
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	cI = Fn4454(m, cH, 16834735, b+64)
	a = m.M
	goto a
o:
	if S != 0 {
		goto a
	}
	goto p
an:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	y = Fn3310(m, 16935651)
	a = m.M
	if y != 0 {
		goto aC
	}
d:
	goto p
al:
	cm = Fn1954(m, c, w, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto u
	}
	Fn2323(m, w)
	a = m.M
u:
	ar = cm
	goto am
ap:
	cr = Fn1954(m, c, x, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto v
	}
	Fn2323(m, x)
	a = m.M
v:
	aA = cr
	goto aq
aC:
	cx = Fn1979(m, c, y, 0)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto d
	}
	Fn2323(m, y)
	a = m.M
	goto d
w:
	a2 = b + 156
	C = Fn3310(m, 16936696)
	a = m.M
	if C != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a5 = -1
aE:
	if a5 < 0 {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == 0 {
		goto x
	}
	a6 = base.B2i32(g == 19571608)
	if a6 == base.B2i32(g != 19571624) {
		goto aF
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16936696
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = Fn4454(m, cL, 16834950, b+48)
	a = m.M
x:
	a9 = 0
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if ba == a9 {
		U = a9
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	U = cO
aG:
	if l2 != 0 {
		goto z
	}
	if U != 0 {
		goto z
	}
	bb = 16936696
	cP = m.G0
	n = cP - 16
	m.G0 = n
	cQ = Fn2030(m, c, bb, n+12)
	a = m.M
	if cQ < 0 {
		goto aH
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cR != 0 {
		goto A
	}
aH:
	cS = Fn4469(m)
	a = m.M
	if cS != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	cT = *(*int32)(unsafe.Add(a, _consts[7]))
	cU = Fn4454(m, cT, 16834735, n)
	a = m.M
A:
	m.G0 = n + 16
	goto a
s:
	if T != 0 {
		goto a
	}
	goto w
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	Fn2323(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = aM
	B = Fn3310(m, 16871067)
	a = m.M
	if B != 0 {
		goto aI
	}
e:
	goto w
au:
	cy = Fn1954(m, c, z, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto C
	}
	Fn2323(m, z)
	a = m.M
C:
	aL = cy
	goto av
ay:
	cD = Fn1954(m, c, A, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto D
	}
	Fn2323(m, A)
	a = m.M
D:
	aU = cD
	goto az
aI:
	cJ = Fn1979(m, c, B, 0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
	goto e
E:
	bg = b + 156
	E = Fn3310(m, 16822068)
	a = m.M
	if E != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bj = -1
aK:
	if bj < 0 {
		goto F
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		goto F
	}
	bk = base.B2i32(h == 19571608)
	if bk == base.B2i32(h != 19571624) {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto G
	}
	Fn2323(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16822068
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = Fn4454(m, cX, 16834950, b+32)
	a = m.M
F:
	bn = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bo == bn {
		V = bn
		goto aM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	V = c0
aM:
	if l2 != 0 {
		goto H
	}
	if V != 0 {
		goto H
	}
	bp = 16822068
	c1 = m.G0
	o = c1 - 16
	m.G0 = o
	c2 = Fn2030(m, c, bp, o+12)
	a = m.M
	if c2 < 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c3 != 0 {
		goto I
	}
aN:
	c4 = Fn4469(m)
	a = m.M
	if c4 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = Fn4454(m, c5, 16834735, o)
	a = m.M
I:
	m.G0 = o + 16
	goto a
z:
	if U != 0 {
		goto a
	}
	goto E
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto J
	}
	Fn2323(m, g)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = a6
	D = Fn3310(m, 16936696)
	a = m.M
	if D != 0 {
		goto aO
	}
f:
	goto E
aD:
	cK = Fn1954(m, c, C, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto K
	}
	Fn2323(m, C)
	a = m.M
K:
	a5 = cK
	goto aE
aO:
	cV = Fn1979(m, c, D, 0)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto f
	}
	Fn2323(m, D)
	a = m.M
	goto f
L:
	bu = 16822082
	c8 = m.G0
	p = c8 - 16
	m.G0 = p
	c9 = Fn2030(m, c, bu, p+12)
	a = m.M
	if c9 < 0 {
		goto aP
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if i != 0 {
		goto aQ
	}
aP:
	W = -1
M:
	m.G0 = p + 16
	if -1 < W {
		goto aR
	}
	bA = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(dc+88)))
	if bB == bA {
		X = bA
		goto aS
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	X = dd
aS:
	if l2 != 0 {
		goto N
	}
	if X != 0 {
		goto N
	}
	bC = 16822082
	de = m.G0
	q = de - 16
	m.G0 = q
	df = Fn2030(m, c, bC, q+12)
	a = m.M
	if df < 0 {
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dg != 0 {
		goto O
	}
aT:
	dh = Fn4469(m)
	a = m.M
	if dh != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	dj = Fn4454(m, di, 16834735, q)
	a = m.M
O:
	m.G0 = q + 16
	goto a
H:
	if V != 0 {
		goto a
	}
	goto L
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto P
	}
	Fn2323(m, h)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = bk
	F = Fn3310(m, 16822068)
	a = m.M
	if F != 0 {
		goto aU
	}
g:
	goto L
aJ:
	cW = Fn1954(m, c, E, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto Q
	}
	Fn2323(m, E)
	a = m.M
Q:
	bj = cW
	goto aK
aU:
	c7 = Fn1979(m, c, F, 0)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
	goto g
R:
	bF = 16810885
	dm = m.G0
	r = dm - 16
	m.G0 = r
	dn = Fn2030(m, c, bF, r+12)
	a = m.M
	if dn < 0 {
		goto aV
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		goto aW
	}
aV:
	Y = -1
S:
	m.G0 = r + 16
	if -1 < Y {
		goto aX
	}
	bL = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*int32)(unsafe.Add(a, uint32(dq+88)))
	if bM == bL {
		Z = bL
		goto aY
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	Z = dr
aY:
	if l2 != 0 {
		goto T
	}
	if Z != 0 {
		goto T
	}
	bN = 16810885
	ds = m.G0
	s = ds - 16
	m.G0 = s
	dt = Fn2030(m, c, bN, s+12)
	a = m.M
	if dt < 0 {
		goto aZ
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if du != 0 {
		goto U
	}
aZ:
	dv = Fn4469(m)
	a = m.M
	if dv != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = Fn4454(m, dw, 16834735, s)
	a = m.M
U:
	m.G0 = s + 16
	goto a
N:
	if X != 0 {
		goto a
	}
	goto R
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = dk
	G = Fn3310(m, 16822082)
	a = m.M
	if G != 0 {
		goto a0
	}
h:
	goto R
aQ:
	bv = base.B2i32(i == 19571608)
	if bv == base.B2i32(i != 19571624) {
		goto a1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto V
	}
	Fn2323(m, i)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	db = Fn4454(m, da, 16834950, p)
	a = m.M
	W = -1
	goto M
a1:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto W
	}
	Fn2323(m, i)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = bv
	W = 0
	goto M
a0:
	dl = Fn1979(m, c, G, 0)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto h
	}
	Fn2323(m, G)
	a = m.M
	goto h
X:
	dA = m.G0
	t = dA - 16
	m.G0 = t
	dB = Fn2030(m, c, 16869121, t+12)
	a = m.M
	if dB < 0 {
		goto a2
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d != 0 {
		goto a3
	}
a2:
	l = -1
b:
	m.G0 = t + 16
	if -1 < l {
		goto a4
	}
	bZ = 0
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if b0 == bZ {
		b1 = bZ
		goto a5
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = dI
a5:
	if b1 != 0 {
		goto a
	}
	if l2 != 0 {
		goto Y
	}
	b2 = 16869121
	dJ = m.G0
	u = dJ - 16
	m.G0 = u
	dK = Fn2030(m, c, b2, u+12)
	a = m.M
	if dK < 0 {
		goto a6
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dL != 0 {
		goto Z
	}
a6:
	dM = Fn4469(m)
	a = m.M
	if dM != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	dN = *(*int32)(unsafe.Add(a, _consts[7]))
	dO = Fn4454(m, dN, 16834735, u)
	a = m.M
Z:
	m.G0 = u + 16
	goto a
T:
	if Z != 0 {
		goto a
	}
	goto X
aX:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = dy
	H = Fn3310(m, 16810885)
	a = m.M
	if H != 0 {
		goto a7
	}
i:
	goto X
aW:
	bG = base.B2i32(j == 19571608)
	if bG == base.B2i32(j != 19571624) {
		goto a8
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto aa
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto aa
	}
	Fn2323(m, j)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = Fn4454(m, do, 16834950, r)
	a = m.M
	Y = -1
	goto S
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto ab
	}
	Fn2323(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = bG
	Y = 0
	goto S
a7:
	dz = Fn1979(m, c, H, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto i
	}
	Fn2323(m, H)
	a = m.M
	goto i
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != 1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	dX = *(*int32)(unsafe.Add(a, _consts[7]))
	dY = Fn4454(m, dX, 17017813, b)
	a = m.M
	goto a
a4:
	N = b + 128
	ab = 0
	dP = m.G0
	O = dP - 16
	m.G0 = O
	dQ = Fn9534(m, N, 16792123)
	a = m.M
	if dQ == ab {
		ac = ab
		goto ac
	}
	dR = Fn9534(m, N, 16928537)
	a = m.M
	if dR != 0 {
		goto ba
	}
	ac = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = ac
	b3 = ab
bb:
	m.G0 = O + 16
	if b3 < 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = dV
	I = Fn3310(m, 16869121)
	a = m.M
	if I != 0 {
		goto bc
	}
j:
	goto Y
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+87))))
	if dD&16 != 0 {
		goto bd
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto ad
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto ad
	}
	Fn2323(m, d)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(t))) = 16869121
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = Fn4454(m, dE, 16834950, t)
	a = m.M
	l = -1
	goto b
bd:
	bS = Fn3381(m, d)
	a = m.M
	if bS != 0 {
		goto be
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		l = -1
		goto b
	}
	aa = -1
	bU = bT + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		bY = aa
		goto ae
	}
	l = aa
	goto b
ae:
	Fn2323(m, d)
	a = m.M
	l = bY
	goto b
be:
	L = 0
	bV = 19
	dG = Fn9544(m, b+128, bS, bV)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(dG+bV))) = uint8(L)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		l = L
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		l = L
		goto b
	}
	bY = L
	goto ae
bf:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	dU = Fn4454(m, dT, 17026836, O)
	a = m.M
	b3 = -1
	goto bb
ba:
	dS = Fn9534(m, N, 16852310)
	a = m.M
	if dS != 0 {
		goto bf
	}
	ac = 2
	goto ac
bc:
	dW = Fn1979(m, c, I, 0)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto j
	}
	Fn2323(m, I)
	a = m.M
	goto j
a9:
	if !(ad < 1) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		dZ = *(*int32)(unsafe.Add(a, _consts[7]))
		d0 = Fn4454(m, dZ, 17017776, b+16)
		a = m.M
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		v = 0
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	b8 = 0
	if b7 != 0 {
		v = b8
		goto c
	}
	cb = b8
	goto at
}
func Fn5603(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, bJ, bK, n, bL, ad, F, ae, bM, bN, af, ag, ah, ai, bO int32
	var aj, bP, N, f, bQ, ak, al, am, t, bR, an, ao, ap, u, bS, aq int32
	var ar, as, v, bT, at, au, av, w, bU, aw, ax, ay, x, bV, az, aA int32
	var aB, y, bW, aC, aD, aE, z, bX, aF, aG, aH, A, bY, aI, aJ, bZ int32
	var b0, o, b1, aK, G, aL, b2, b3, aM, aN, aO, aP, b4, aQ, b5, O int32
	var g, b6, aR, aS, b7, p, b8, aT, H, aU, b9, ca, aV, aW, aX, aY int32
	var cb, aZ, cc, P, h, cd, a0, a1, ce, q, cf, a2, I, a3, cg, ch int32
	var a4, a5, a6, a7, ci, a8, cj, Q, i, ck, a9, ba, r, bb, cl, bc int32
	var R, J, S, T, bd, be, U, bf, j, k, cm, bg, bh, bi, bj, bk int32
	var B, K, bl, bm, bn, bo, bp, bq, l, cn, br, bs, co, V, cp, W int32
	var C, cq, bt, bu, cr, X, cs, e, ct, bv, cu, cv, cw, cx, cy, Y int32
	var L, cz, bw, cA, cB, cC, cD, cE, Z, bx, D, by, d, bz, cF, bA int32
	var bB, bC, bD, cG, aa, cH, cI, cJ, ab, bE, bF, cK, s, cL, bG, bH int32
	var ac, bI, cM, E int32
	_, _ = cy, cE
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b+3840)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if bJ == 0 {
		goto R
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	n = Fn1692(m, bK)
	a = m.M
	if n != 0 {
		goto S
	}
	f = 0
i:
	if f == 0 {
		goto a
	}
	bQ = Fn2031(m, c, 16875198, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	if bQ < 0 {
		goto a
	}
R:
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if am == 0 {
		goto T
	}
	t = Fn3305(m, am, -1)
	a = m.M
	if t == 0 {
		goto a
	}
	bR = Fn2031(m, c, 16903155, t)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	if bR < 0 {
		goto a
	}
T:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if ap == 0 {
		goto U
	}
	u = Fn3305(m, ap, -1)
	a = m.M
	if u == 0 {
		goto a
	}
	bS = Fn2031(m, c, 16903149, u)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto l
	}
	Fn2323(m, u)
	a = m.M
l:
	if bS < 0 {
		goto a
	}
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if as == 0 {
		goto V
	}
	v = Fn3305(m, as, -1)
	a = m.M
	if v == 0 {
		goto a
	}
	bT = Fn2031(m, c, 16781668, v)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto m
	}
	Fn2323(m, v)
	a = m.M
m:
	if bT < 0 {
		goto a
	}
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if av == 0 {
		goto W
	}
	w = Fn3305(m, av, -1)
	a = m.M
	if w == 0 {
		goto a
	}
	bU = Fn2031(m, c, 16781578, w)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto n
	}
	Fn2323(m, w)
	a = m.M
n:
	if bU < 0 {
		goto a
	}
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if ay == 0 {
		goto X
	}
	x = Fn3305(m, ay, -1)
	a = m.M
	if x == 0 {
		goto a
	}
	bV = Fn2031(m, c, 16781622, x)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto o
	}
	Fn2323(m, x)
	a = m.M
o:
	if bV < 0 {
		goto a
	}
X:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if aB == 0 {
		goto Y
	}
	y = Fn3305(m, aB, -1)
	a = m.M
	if y == 0 {
		goto a
	}
	bW = Fn2031(m, c, 16781617, y)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto p
	}
	Fn2323(m, y)
	a = m.M
p:
	if bW < 0 {
		goto a
	}
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if aE == 0 {
		goto Z
	}
	z = Fn3305(m, aE, -1)
	a = m.M
	if z == 0 {
		goto a
	}
	bX = Fn2031(m, c, 16840327, z)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto q
	}
	Fn2323(m, z)
	a = m.M
q:
	if bX < 0 {
		goto a
	}
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if aH == 0 {
		goto aa
	}
	A = Fn3305(m, aH, -1)
	a = m.M
	if A == 0 {
		goto a
	}
	bY = Fn2031(m, c, 16781602, A)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto r
	}
	Fn2323(m, A)
	a = m.M
r:
	if 0 <= bY {
		goto s
	}
a:
	E = -1
d:
	return E
S:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if bL < 1 {
		goto t
	}
	ad = 0
	F = ad
	ae = ad
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+F)))
	af = Fn3305(m, bN, -1)
	a = m.M
	if af != 0 {
		goto ac
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		N = ag
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		N = ag
		goto e
	}
	Fn2323(m, n)
	a = m.M
	f = 0
	goto i
e:
	f = N
	goto i
t:
	N = n
	goto e
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(bO+F))) = af
	aj = ae + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if aj < bP {
		F = F + 4
		ae = aj
		goto ab
	}
	goto t
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	o = Fn1692(m, b0)
	a = m.M
	if o != 0 {
		goto ad
	}
	g = 0
u:
	if g == 0 {
		goto a
	}
	b6 = Fn2031(m, c, 16783275, g)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto v
	}
	Fn2323(m, g)
	a = m.M
v:
	if b6 < 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	p = Fn1692(m, b7)
	a = m.M
	if p != 0 {
		goto ae
	}
	h = 0
w:
	if h == 0 {
		goto a
	}
	cd = Fn2031(m, c, 16783168, h)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto x
	}
	Fn2323(m, h)
	a = m.M
x:
	if cd < 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	q = Fn1692(m, ce)
	a = m.M
	if q != 0 {
		goto af
	}
	i = 0
y:
	if i == 0 {
		goto a
	}
	ck = Fn2031(m, c, 16810257, i)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto z
	}
	Fn2323(m, i)
	a = m.M
z:
	if ck < 0 {
		goto a
	}
	r = Fn1927(m)
	a = m.M
	if r != 0 {
		goto ag
	}
	l = 0
A:
	if l == 0 {
		goto a
	}
	cn = Fn2031(m, c, 16810247, l)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto B
	}
	Fn2323(m, l)
	a = m.M
B:
	if cn < 0 {
		goto a
	}
	co = 0
	V = *(*int32)(unsafe.Add(a, _consts[121]))
	if V == co {
		goto ah
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if cp != 0 {
		W = V
		goto ai
	}
ah:
	W = 0
ai:
	if W == 0 {
		goto aj
	}
	C = Fn3305(m, W, -1)
	a = m.M
	if C == 0 {
		goto a
	}
	cq = Fn2031(m, c, 16840360, C)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto C
	}
	Fn2323(m, C)
	a = m.M
C:
	if 0 <= cq {
		goto D
	}
	goto a
aa:
	bZ = Fn2031(m, c, 16781602, 19619644)
	a = m.M
	if bZ < 0 {
		goto a
	}
	goto s
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if b1 < 1 {
		goto E
	}
	aK = 0
	G = aK
	aL = aK
ak:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+G)))
	aM = Fn3305(m, b3, -1)
	a = m.M
	if aM != 0 {
		goto al
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		O = aN
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		O = aN
		goto f
	}
	Fn2323(m, o)
	a = m.M
	g = 0
	goto u
f:
	g = O
	goto u
E:
	O = o
	goto f
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(b4+G))) = aM
	aQ = aL + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if aQ < b5 {
		G = G + 4
		aL = aQ
		goto ak
	}
	goto E
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if b8 < 1 {
		goto F
	}
	aT = 0
	H = aT
	aU = aT
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+H)))
	aV = Fn3305(m, ca, -1)
	a = m.M
	if aV != 0 {
		goto an
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		P = aW
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		P = aW
		goto g
	}
	Fn2323(m, p)
	a = m.M
	h = 0
	goto w
g:
	h = P
	goto w
F:
	P = p
	goto g
an:
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(cb+H))) = aV
	aZ = aU + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if aZ < cc {
		H = H + 4
		aU = aZ
		goto am
	}
	goto F
af:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if cf < 1 {
		goto G
	}
	a2 = 0
	I = a2
	a3 = a2
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+I)))
	a4 = Fn3305(m, ch, -1)
	a = m.M
	if a4 != 0 {
		goto ap
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		Q = a5
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		Q = a5
		goto h
	}
	Fn2323(m, q)
	a = m.M
	i = 0
	goto y
h:
	i = Q
	goto y
G:
	Q = q
	goto h
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(ci+I))) = a4
	a8 = a3 + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if a8 < cj {
		I = I + 4
		a3 = a8
		goto ao
	}
	goto G
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if bb < 1 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	bc = bb
	R = cl
ar:
	J = *(*int32)(unsafe.Add(a, uint32(R)))
	S = Fn9552(m, J, 61)
	a = m.M
	if S != 0 {
		goto as
	}
	T = Fn3305(m, J, -1)
	a = m.M
	if T == 0 {
		goto c
	}
	bd = 19571608
	be = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < be {
		j = bd
		k = T
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = be + 1
	j = bd
	k = T
H:
	cm = Fn1964(m, r, k, j)
	a = m.M
	if cm < 0 {
		B = j
		K = k
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto J
	}
	Fn2323(m, k)
	a = m.M
J:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto K
	}
	Fn2323(m, j)
	a = m.M
K:
	bk = bc + -1
	if bk != 0 {
		bc = bk
		R = R + 4
		goto ar
	}
aq:
	l = r
	goto A
c:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto L
	}
	Fn2323(m, r)
	a = m.M
L:
	l = 0
	goto A
I:
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto M
	}
	Fn2323(m, K)
	a = m.M
M:
	if B == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto c
	}
	Fn2323(m, B)
	a = m.M
	goto c
as:
	U = Fn3305(m, J, (S-J)>>2)
	a = m.M
	if U == 0 {
		goto c
	}
	bf = Fn3305(m, S+4, -1)
	a = m.M
	if bf != 0 {
		j = bf
		k = U
		goto H
	}
	B = 0
	K = U
	goto I
D:
	X = 19948368
	cs = m.G0
	e = cs - 32
	m.G0 = e
	ct = Fn2836(m, X)
	a = m.M
	bv = Fn1956(m, ct, 19716948)
	a = m.M
	if bv != 0 {
		goto at
	}
	cu = Fn4469(m)
	a = m.M
	if cu != 0 {
		d = 0
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(e))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	cy = Fn4454(m, cx, 16834592, e)
	a = m.M
	d = cw
b:
	m.G0 = e + 32
	if d == 0 {
		goto a
	}
	bz = -1
	cF = Fn5604(m, b, d)
	a = m.M
	if bz < cF {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		E = bz
		goto d
	}
	bB = -1
	bC = bA + bB
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		E = bB
		goto d
	}
	Fn2323(m, d)
	a = m.M
	return -1
aj:
	cr = Fn2031(m, c, 16840360, 19619644)
	a = m.M
	if cr < 0 {
		goto a
	}
	goto D
at:
	Y = 0
	L = Fn1792(m, bv)
	a = m.M
	if L < Y {
		d = Y
		goto b
	}
	cz = Fn2836(m, X)
	a = m.M
	bw = Fn1956(m, cz, 19716980)
	a = m.M
	if bw != 0 {
		goto av
	}
	cA = Fn4469(m)
	a = m.M
	if cA != 0 {
		d = Y
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cB
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	cE = Fn4454(m, cD, 16834592, e+16)
	a = m.M
	d = cC
	goto b
av:
	Z = 0
	bx = Fn1792(m, bw)
	a = m.M
	if bx < Z {
		d = Z
		goto b
	}
	D = Fn4590(m, X, L)
	a = m.M
	if D == 0 {
		d = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	if L == 0 {
		goto N
	}
	by = L << 2
	if by == 0 {
		goto N
	}
	base.MemoryFill(m, D+16, int32(0), by)
N:
	d = D
	goto b
au:
	bD = 19712224
	cG = *(*int32)(unsafe.Add(a, _consts[20]))
	aa = *(*int32)(unsafe.Add(a, uint32(cG+3840)))
	if aa != 0 {
		goto aw
	}
	cH = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, cH, 16899179)
	a = m.M
	ab = -1
O:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto P
	}
	Fn2323(m, d)
	a = m.M
P:
	if ab < 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if cK == 0 {
		goto ax
	}
	s = 19571624
ay:
	if s == 0 {
		goto a
	}
	cL = Fn2031(m, c, 16911056, s)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto Q
	}
	Fn2323(m, s)
	a = m.M
Q:
	ac = 0
	if cL < ac {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bI == 0 {
		E = ac
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if cM == 0 {
		E = ac
		goto d
	}
	goto a
az:
	ab = cJ
	goto O
aw:
	if d == 0 {
		cI = Fn1979(m, aa, bD, 0)
		a = m.M
		ab = cI >> 31
		goto O
	}
	cJ = Fn1964(m, aa, bD, d)
	a = m.M
	goto az
ax:
	s = 19571608
	goto ay
}
func Fn6141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cC, C, aP, e, D, cD, cE, aQ, cF, aR, cG, cH, cI, cJ, cK, aS int32
	var b, aT, R, S, E, F, cL, cM, cN, cO, j, cP, cQ, k, cR, cS int32
	var cT, o, T, U, aU, cU, V, aV, aW, aX, aY, cV, cW, aZ, a0, cX int32
	var cY, W, X, Y, G, Z, cZ, a1, a2, c0, a3, a4, aa, c1, a5, c2 int32
	var c3, p, a6, a7, c4, q, ab, a8, a9, c5, c6, ba, bb, c7, c8, bc int32
	var H, ac, c9, bd, be, da, bf, bg, ad, db, bh, dc, dd, r, bi, bj int32
	var g, bk, bl, ae, bm, bn, de, s, af, ag, bo, df, ah, bp, bq, br int32
	var bs, dg, dh, bt, bu, di, dj, ai, aj, ak, I, al, dk, bv, bw, dl int32
	var bx, by, am, dm, bz, dn, do, t, bA, bB, an, ao, l, bC, ap, bD int32
	var bE, bF, bG, bH, bI, dp, bJ, dq, bK, bL, dr, bM, bN, ds, dt, du int32
	var u, aq, bO, bP, dv, dw, bQ, bR, dx, dy, bS, J, ar, dz, bT, bU int32
	var dA, bV, bW, as, dB, bX, dC, dD, K, dE, bY, d, dF, bZ, dG, b0 int32
	var dH, at, b1, dI, b2, dJ, dK, L, au, b3, dL, n, h, b4, z, b5 int32
	var av, b6, v, b7, w, dM, aw, dN, b8, dO, dP, ax, ay, b9, az, aA int32
	var ca, dQ, cb, cc, x, aB, N, dR, cd, dS, dT, dU, aC, aD, ce, aE int32
	var aF, cf, dV, cg, ch, ci, O, cj, P, Q, dW, aG, dX, ck, dY, cl int32
	var dZ, aH, cm, cn, co, aI, aJ, cp, d0, cq, cr, i, d1, d2, cs, ct int32
	var cu, aK, A, cv, B, cw, d3, aL, d4, aM, y, cx, cy, d5, cz, d6 int32
	var d7, d8, d9, aN, f, ea, aO, cA, cB, eb, ec, c int32
	_, _, _, _, _, _, _, _, _, _, _ = cK, cY, c3, c8, dd, dj, do, dt, dy, dD, ec
	cC = m.G0
	C = cC - 16
	m.G0 = C
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn591(m, l1)
	a = m.M
	if e != 0 {
		goto D
	}
	D = 0
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if aQ == D {
		aR = D
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = cF
E:
	cG = Fn4470(m, aR, cD)
	a = m.M
	if cG == 0 {
		c = D
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	cK = Fn4454(m, cH, 16826519, C)
	a = m.M
	c = D
a:
	m.G0 = C + 16
	return c
D:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
	aS = Fn592(m, e)
	a = m.M
	if aS != 0 {
		goto F
	}
	bF = 0
G:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	bI = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bJ == bI {
		bK = bI
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	bK = dq
H:
	if bK == 0 {
		goto I
	}
	c = 0
	goto a
F:
	b = aS
J:
	aT = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	switch aT + -1 {
	case 0:
		k = aT
		goto f
	case 1:
		goto K
	default:
	case 3:
		goto L
	case 4:
		goto M
	}
	k = 0
f:
	cR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if cS&16 == 0 {
		goto N
	}
	cT = m.G0
	o = cT - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		goto O
	}
	aX = -1
	aY = 0
P:
	cV = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if cV != 32 {
		goto g
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	if cW == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if aZ == 3 {
		goto Q
	}
	if b != 0 {
		goto r
	}
	if aZ&-2 != 4 {
		goto r
	}
Q:
	a0 = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cY = Fn4454(m, cX, 16885485, a0)
	a = m.M
	p = a0
h:
	m.G0 = o + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		l = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	if a7 == 0 {
		an = p
		ao = b
		goto i
	}
	l = p
b:
	if l == 0 {
		goto R
	}
	bC = Fn592(m, e)
	a = m.M
	if bC != 0 {
		b = bC
		goto J
	}
	bF = base.B2i32(b == 19619644)
	goto G
R:
	ap = 0
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		c = ap
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		c = ap
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = ap
	goto a
M:
	k = base.B2i32(b != 19619644)
	goto f
L:
	cP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+84)))
	k = int32(uint32(cQ)>>28) & 1
	goto f
K:
	R = 0
	if b == R {
		j = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if E == 0 {
		j = R
		goto c
	}
	F = 1
	cL = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if cL != 0 {
		j = F
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E+64)))
	if cM != 0 {
		j = F
		goto c
	}
	if S == 19579228 {
		j = F
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(E+72)))
	if cN != 0 {
		j = F
		goto c
	}
	cO = Fn2866(m, S, 19579228)
	a = m.M
	j = base.B2i32(cO != 0)
c:
	k = base.B2i32(j == 0)
	goto f
i:
	Fn2323(m, ao)
	a = m.M
	l = an
	goto b
N:
	if b != 19619644 {
		goto S
	}
	c4 = m.G0
	q = c4 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a8 = -1
	a9 = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if c5 != 32 {
		goto j
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+9))))
	if c6 == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if ba == 3 {
		goto T
	}
	if ba&-2 != 4 {
		goto U
	}
T:
	bb = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c8 = Fn4454(m, c7, 16885485, bb)
	a = m.M
	r = bb
k:
	m.G0 = q + 16
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < bi {
		l = r
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = bj
	if bj != 0 {
		l = r
		goto b
	}
	an = r
	ao = 19619644
	goto i
s:
	G = 0
	Z = Fn6144(m, l0, X, Y, W, o+12, G)
	a = m.M
	if Z < G {
		p = G
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if Z <= cZ {
		goto V
	}
	a1 = Z & 2147450880
	if 536838143 < uint32(a1) {
		goto t
	}
	a2 = l0 + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a1 + 32768
	a4 = Fn2581(m, c0, a3<<2)
	a = m.M
	if a4 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4
V:
	aa = 1
	c1 = Fn6144(m, l0, X, Y, W, o+12, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c1
	a5 = l0 + 28
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = c2 + aa
	p = aa
	goto h
O:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if U&32 == 0 {
		goto W
	}
	if U&64 != 0 {
		goto X
	}
	aU = 28
Y:
	V = b + aU
Z:
	aV = int32(uint32(U)>>2) & 7
	aW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aW != 0 {
		W = aW
		X = aV
		Y = V
		goto s
	}
	aX = aV
	aY = V
	goto P
W:
	cU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	V = cU
	goto Z
X:
	aU = 20
	goto Y
g:
	W = 0
	X = aX
	Y = aY
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	goto g
t:
	c3 = Fn4493(m)
	a = m.M
	p = G
	goto h
S:
	g = Fn2333(m, b)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto u
	}
	Fn2323(m, b)
	a = m.M
u:
	if g != 0 {
		goto aa
	}
	ae = 0
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		c = ae
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		c = ae
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = ae
	goto a
ab:
	H = 0
	ac = Fn6144(m, l0, a8, a9, bc, q+12, H)
	a = m.M
	if ac < H {
		r = H
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ac <= c9 {
		goto ac
	}
	bd = ac & 2147450880
	if 536838143 < uint32(bd) {
		goto v
	}
	be = l0 + 16
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = bd + 32768
	bg = Fn2581(m, da, bf<<2)
	a = m.M
	if bg == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bf
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
ac:
	ad = 1
	db = Fn6144(m, l0, a8, a9, bc, q+12, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = db
	bh = l0 + 28
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc + ad
	r = ad
	goto k
j:
	bc = 0
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	goto j
v:
	dd = Fn4493(m)
	a = m.M
	r = H
	goto k
aa:
	de = m.G0
	s = de - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != 0 {
		goto ad
	}
	br = -1
	bs = 0
ae:
	dg = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if dg != 32 {
		goto l
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+9))))
	if dh == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if bt == 3 {
		goto af
	}
	if g != 0 {
		goto w
	}
	if bt&-2 != 4 {
		goto w
	}
af:
	bu = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dj = Fn4454(m, di, 16885485, bu)
	a = m.M
	t = bu
m:
	m.G0 = s + 16
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		l = t
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		l = t
		goto b
	}
	an = t
	ao = g
	goto i
x:
	I = 0
	al = Fn6144(m, l0, aj, ak, ai, s+12, I)
	a = m.M
	if al < I {
		t = I
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if al <= dk {
		goto ag
	}
	bv = al & 2147450880
	if 536838143 < uint32(bv) {
		goto y
	}
	bw = l0 + 16
	dl = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bv + 32768
	by = Fn2581(m, dl, bx<<2)
	a = m.M
	if by == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bx
	*(*int32)(unsafe.Add(a, uint32(bw))) = by
ag:
	am = 1
	dm = Fn6144(m, l0, aj, ak, ai, s+12, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = dm
	bz = l0 + 28
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dn + am
	t = am
	goto m
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ag&32 == 0 {
		goto ah
	}
	if ag&64 != 0 {
		goto ai
	}
	bo = 28
aj:
	ah = g + bo
ak:
	bp = int32(uint32(ag)>>2) & 7
	bq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bq != 0 {
		ai = bq
		aj = bp
		ak = ah
		goto x
	}
	br = bp
	bs = ah
	goto ae
ah:
	df = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ah = df
	goto ak
ai:
	bo = 20
	goto aj
l:
	ai = 0
	aj = br
	ak = bs
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	goto l
y:
	do = Fn4493(m)
	a = m.M
	t = I
	goto m
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bL < 1 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dr != 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if bM == 3 {
		goto al
	}
	if bF^1|base.B2i32(bM&-2 != 4) != 0 {
		goto am
	}
al:
	bN = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dt = Fn4454(m, ds, 16925459, bN)
	a = m.M
	c = bN
	goto a
n:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	d = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if d != -1 {
		goto an
	}
	c = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = bL + -1
	du = m.G0
	u = du - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bO = -1
	bP = 0
	dv = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if dv != 32 {
		goto o
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	if dw == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if bQ == 3 {
		goto ao
	}
	if bQ&-2 != 4 {
		goto ap
	}
ao:
	bR = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dy = Fn4454(m, dx, 16885485, bR)
	a = m.M
	K = bR
p:
	m.G0 = u + 16
	if K == 0 {
		c = 0
		goto a
	}
	goto n
aq:
	J = 0
	ar = Fn6144(m, l0, bO, bP, bS, u+12, J)
	a = m.M
	if ar < J {
		K = J
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ar <= dz {
		goto ar
	}
	bT = ar & 2147450880
	if 536838143 < uint32(bT) {
		goto z
	}
	bU = l0 + 16
	dA = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = bT + 32768
	bW = Fn2581(m, dA, bV<<2)
	a = m.M
	if bW == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bV
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW
ar:
	as = 1
	dB = Fn6144(m, l0, bO, bP, bS, u+12, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = dB
	bX = l0 + 28
	dC = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dC + as
	K = as
	goto p
o:
	bS = 0
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	goto o
z:
	dD = Fn4493(m)
	a = m.M
	K = J
	goto p
an:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bZ = dF + d
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bZ <= dG {
		L = bY
		goto as
	}
	b0 = 32768
	dH = base.I32_div_s(bZ, b0)
	at = dH<<15 + b0
	if 536870911 < uint32(at) {
		goto A
	}
	b1 = l0 + 16
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = Fn2581(m, dI, at<<2)
	a = m.M
	if b2 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = at
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+28)))
	L = dK
as:
	au = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if au&32 == 0 {
		goto at
	}
	if au&64 != 0 {
		goto au
	}
	b3 = 28
av:
	n = L + b3
aw:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b4 = l0 + 24
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d < 1 {
		goto d
	}
	b5 = 2
	av = h + z<<(uint(b5)%32)
	switch int32(uint32(au)>>(uint(b5)%32))&7 + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	ch = d & 3
	if uint32(d) < 4 {
		cm = 0
		goto az
	}
	ci = 0
	O = ci
	cj = ci
aA:
	P = av + O
	Q = n + O
	dW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	aG = 4
	dX = *(*int32)(unsafe.Add(a, uint32(Q+aG)))
	*(*int32)(unsafe.Add(a, uint32(P+aG))) = dX
	ck = 8
	dY = *(*int32)(unsafe.Add(a, uint32(Q+ck)))
	*(*int32)(unsafe.Add(a, uint32(P+ck))) = dY
	cl = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(Q+cl)))
	*(*int32)(unsafe.Add(a, uint32(P+cl))) = dZ
	aH = cj + aG
	if d&2147483644 != aH {
		O = O + 16
		cj = aH
		goto aA
	}
	if ch == 0 {
		goto d
	}
	cm = aH
az:
	cn = 2
	co = cm << (uint(cn) % 32)
	aI = h + (co + z<<(uint(cn)%32))
	aJ = n + co
	cp = ch
aB:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	cq = 4
	cr = cp + -1
	if cr != 0 {
		aI = aI + cq
		aJ = aJ + cq
		cp = cr
		goto aB
	}
d:
	i = z + d
	*(*int32)(unsafe.Add(a, uint32(b4))) = i
	if -1 < i {
		goto aC
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, d2, 16884468)
	a = m.M
	f = d1
e:
	if f == 0 {
		c = 0
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = Fn903(m, ea, f)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		c = aO
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		c = aO
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = aO
	goto a
A:
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = Fn1228(m, eb)
	a = m.M
	c = 0
	goto a
at:
	dL = *(*int32)(unsafe.Add(a, uint32(L+28)))
	n = dL
	goto aw
au:
	b3 = 20
	goto av
ax:
	cc = d & 3
	if uint32(d) < 4 {
		aD = 0
		goto aD
	}
	x = av
	aB = 0
aE:
	N = n + aB
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	cd = 4
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	*(*int32)(unsafe.Add(a, uint32(x+cd))) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dU
	aC = aB + cd
	if d&2147483644 != aC {
		x = x + 16
		aB = aC
		goto aE
	}
	if cc == 0 {
		goto d
	}
	aD = aC
aD:
	ce = 2
	aE = h + (aD<<(uint(ce)%32) + z<<(uint(ce)%32))
	aF = n + aD
	cf = cc
aF:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	cg = cf + -1
	if cg != 0 {
		aE = aE + 4
		aF = aF + 1
		cf = cg
		goto aF
	}
	goto d
ay:
	b6 = d & 3
	if uint32(d) < 4 {
		ay = 0
		goto aG
	}
	v = av
	b7 = 0
	w = n
aH:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = dM
	aw = 4
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+aw))) = dN
	b8 = 8
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(w+aw))))
	*(*int32)(unsafe.Add(a, uint32(v+b8))) = dO
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dP
	ax = b7 + aw
	if d&2147483644 != ax {
		v = v + 16
		b7 = ax
		w = w + b8
		goto aH
	}
	if b6 == 0 {
		goto d
	}
	ay = ax
aG:
	b9 = 2
	az = h + (ay<<(uint(b9)%32) + z<<(uint(b9)%32))
	aA = n + ay<<1
	ca = b6
aI:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(az))) = dQ
	cb = ca + -1
	if cb != 0 {
		az = az + 4
		aA = aA + 2
		ca = cb
		goto aI
	}
	goto d
aC:
	switch int32(3) {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	case 3:
		goto aL
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, d9, 16921526)
	a = m.M
	aN = d8
B:
	f = aN
	goto e
aL:
	d7 = Fn3318(m, h, i)
	a = m.M
	f = d7
	goto e
aK:
	d6 = Fn3317(m, h, i)
	a = m.M
	f = d6
	goto e
aJ:
	switch i {
	case 0:
		aN = 19697544
		goto B
	case 1:
		goto aM
	default:
	}
	aK = h + i
	A = h
aN:
	cv = 127
	if uint32(aK) <= uint32(A) {
		aM = cv
		goto C
	}
	if A&3 == 0 {
		goto aO
	}
	aL = A
aP:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if -1 < d4 {
		A = aL + 1
		goto aN
	}
aQ:
	aM = 255
C:
	y = Fn3297(m, i, aM)
	a = m.M
	if y != 0 {
		goto aR
	}
	f = 0
	goto e
aM:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ct = cs & 255
	if cs < 0 {
		goto aS
	}
	cu = ct*24 + 19724404
aT:
	f = cu
	goto e
aS:
	cu = ct<<5 + 19723380
	goto aT
aO:
	B = A
aU:
	cw = B + 4
	if uint32(aK) < uint32(cw) {
		goto aV
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d3&-2139062144 == 0 {
		B = cw
		goto aU
	}
	goto aQ
aV:
	if B == aK {
		aM = cv
		goto C
	}
	aL = B
	goto aP
aR:
	cx = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if cx&32 == 0 {
		goto aW
	}
	if cx&64 != 0 {
		goto aX
	}
	cy = 28
aY:
	cz = y + cy
aZ:
	if i == 0 {
		aN = y
		goto B
	}
	base.MemoryCopy(m, cz, h, i)
	f = y
	goto e
aW:
	d5 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	cz = d5
	goto aZ
aX:
	cy = 20
	goto aY
}
func Fn6609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, cj, g, ck, cl, U, s, aA, V, aB, cm, C, W, b, f, aC int32
	var aD, aE, cn, co, aF, aG, i, D, cp, aH, aI, aJ, aK, aL, cq, X int32
	var Y, aM, cr, E, aN, aO, F, aP, aQ, t, cs, Z, aR, aS, aT, aa int32
	var ab, ac, aU, ad, ae, u, aV, af, G, j, ag, v, ah, o, H, e int32
	var aW, aX, ai, ct, aY, cu, aZ, cv, cw, a0, cx, cy, a1, a2, k, I int32
	var cz, a3, a4, a5, a6, a7, cA, aj, ak, a8, cB, J, a9, ba, K, bb int32
	var bc, L, cC, w, al, bd, be, x, bf, bg, am, bh, bi, bj, bk, bl int32
	var bm, bn, an, bo, bp, cD, p, bq, br, bs, ao, c, bt, bu, bv, cE int32
	var bw, cF, bx, cG, N, ap, cH, cI, O, cJ, by, y, bz, bA, bB, bC int32
	var bD, cK, cL, bE, bF, l, P, cM, bG, bH, bI, bJ, bK, cN, aq, ar int32
	var bL, cO, Q, bM, bN, R, bO, bP, as, cP, bQ, bR, cQ, S, at, cR int32
	var cS, T, cT, bS, z, q, bT, bU, au, bV, bW, bX, bY, bZ, b0, b1 int32
	var av, b2, b3, b4, h, A, b5, cU, b6, cV, b7, aw, b8, b9, ca, cb int32
	var cc, cd, ce, n, cf, cg, B, d int32
	var ax, ch, ay, ci, cW, r, cX float64
	az = 0
	cj = m.G0
	g = cj - 16
	m.G0 = g
	if l3 == az {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	U = ck + l2
o:
	s = 0
	aA = 1
	V = Fn4625(m, l1, l2, s, l3, 19868600, aA, aA, s, s, g+4)
	a = m.M
	if V == s {
		d = s
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if U == 1 {
		C = 0
		W = aB
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V+4)))
	C = cm
	W = aB
p:
	b = Fn591(m, W)
	a = m.M
	if b != 0 {
		goto R
	}
	d = 0
a:
	m.G0 = g + 16
	return d
Q:
	if l1 == 0 {
		U = l2
		goto o
	}
	if l2 != 1 {
		U = l2
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 0
	W = cl
	goto p
R:
	if C != 0 {
		goto S
	}
	f = 19674576
T:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
U:
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD == 19610276 {
		goto V
	}
	p = f
	bq = aD
W:
	if bq != 19603868 {
		b4 = p
		goto q
	}
	cW = *(*float64)(unsafe.Add(a, uint32(p+8)))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto r
	}
	Fn2323(m, p)
	a = m.M
r:
	r = cW
s:
	ao = 0
X:
	if ao != 0 {
		b4 = ao
		goto q
	}
	c = Fn592(m, b)
	a = m.M
	if c != 0 {
		goto Y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bt {
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	bv = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if bw == bv {
		bx = bv
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = cF
Z:
	if bx == 0 {
		goto aa
	}
	d = 0
	goto a
S:
	f = C
	goto T
b:
	Fn2323(m, b)
	a = m.M
	d = B
	goto a
V:
	aE = g + 12
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	if f != 0 {
		goto ab
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	t = -1
u:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cs == 0 {
		goto ac
	}
	aT = f
ad:
	aa = aT
	ab = 1
	ac = az
v:
	ad = f
	u = aa
	af = t
	j = ab
	v = ac
	aU = ad
	ae = u
	aV = af
	G = j
	ag = v
d:
	switch G {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	ah = ae
	o = ag
w:
	H = ah
ag:
	if H != 0 {
		goto ah
	}
	e = Fn592(m, b)
	a = m.M
	if e != 0 {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto x
	}
	Fn2323(m, b)
	a = m.M
x:
	ai = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if aY == ai {
		aZ = ai
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	aZ = cu
aj:
	if aZ != 0 {
		d = ai
		goto a
	}
	cv = Fn1784(m, o)
	a = m.M
	d = cv
	goto a
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(f+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+84)))
	aF = co & 16777216
	if aF != 0 {
		i = f
		goto y
	}
	aG = Fn509(m, f)
	a = m.M
	if aG != 0 {
		i = aG
		goto y
	}
	t = -1
	goto u
y:
	D = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(D) {
		goto ak
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i+12)))
	F = cp * (1 - D&3)
e:
	if aF != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	t = F
	goto u
ak:
	aH = 3
	aI = int32(uint32(D) >> (uint(aH) % 32))
	aJ = D & aH
	aK = 1 - aJ
	aL = aI<<2 + i
	cq = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	X = cq
	Y = aL + 4
	aM = aI + -1
al:
	if 4 <= uint32(X) {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = cr | X<<30
	aN = aM + -1
	if 0 < aN {
		X = E
		Y = Y + -4
		aM = aN
		goto al
	}
	if E < 0 {
		goto am
	}
	F = E * aK
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aK
	F = -1
	goto e
am:
	if uint32(aJ) < 2 {
		goto g
	}
	aO = -2147483648
	if E == aO {
		F = aO
		goto e
	}
	goto g
ac:
	Z = 0
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		aT = Z
		goto ad
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS == 0 {
		aa = Z
		ab = 0
		ac = t
		goto v
	}
	aa = Z
	ab = 2
	ac = t
	goto v
af:
	j = 2
	v = aV
	G = j
	ag = v
	goto d
ae:
	Fn2323(m, aU)
	a = m.M
	u = 0
	j = 1
	ae = u
	G = j
	goto d
an:
	ad = e
	u = al
	af = w
	j = 0
	v = w
	aU = ad
	ae = u
	aV = af
	G = j
	ag = v
	goto d
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(H+4)))
	p = H
	bq = cD
	goto W
ao:
	an = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		d = an
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp == 0 {
		B = an
		goto b
	}
	d = an
	goto a
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cw != 19610276 {
		goto h
	}
	a0 = g + 12
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	if e != 0 {
		goto ap
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	L = -1
z:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cC != 0 {
		goto h
	}
	ax = base.F64_mul(base.F64_convert_i32_s(o), base.F64_convert_i32_s(L))
	w = L * o
	ch = base.F64_convert_i32_s(w)
	if base.F64_eq(ax, ch) != 0 {
		goto aq
	}
	ay = base.F64_sub(ch, ax)
	if base.F64_ge(ay, float64(0)) != 0 {
		goto ar
	}
	ci = base.F64_neg(ay)
as:
	if base.F64_le(base.F64_mul(ci, float64(32)), base.F64_abs(ax)) == 0 {
		goto h
	}
aq:
	al = 0
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		ah = al
		o = w
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be == 0 {
		goto an
	}
	ah = al
	o = w
	goto w
h:
	x = Fn1784(m, o)
	a = m.M
	if x != 0 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto A
	}
	Fn2323(m, e)
	a = m.M
A:
	am = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		d = am
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	if bi == 0 {
		B = am
		goto b
	}
	d = am
	goto a
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+84)))
	a1 = cy & 16777216
	if a1 != 0 {
		k = e
		goto B
	}
	a2 = Fn509(m, e)
	a = m.M
	if a2 != 0 {
		k = a2
		goto B
	}
	L = -1
	goto z
B:
	I = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(I) {
		goto au
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	K = cz * (1 - I&3)
i:
	if a1 != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	L = K
	goto z
au:
	a3 = 3
	a4 = int32(uint32(I) >> (uint(a3) % 32))
	a5 = I & a3
	a6 = 1 - a5
	a7 = a4<<2 + k
	cA = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	aj = cA
	ak = a7 + 4
	a8 = a4 + -1
av:
	if 4 <= uint32(aj) {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	J = cB | aj<<30
	a9 = a8 + -1
	if 0 < a9 {
		aj = J
		ak = ak + -4
		a8 = a9
		goto av
	}
	if J < 0 {
		goto aw
	}
	K = J * a6
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(a0))) = a6
	K = -1
	goto i
aw:
	if uint32(a5) < 2 {
		goto k
	}
	ba = -2147483648
	if J == ba {
		K = ba
		goto i
	}
	goto k
ar:
	ci = ay
	goto as
at:
	bj = Fn548(m, x, e)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto C
	}
	Fn2323(m, x)
	a = m.M
C:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto D
	}
	Fn2323(m, e)
	a = m.M
D:
	if bj != 0 {
		H = bj
		goto ag
	}
	goto ao
q:
	h = b4
ax:
	A = Fn592(m, b)
	a = m.M
	if A != 0 {
		goto ay
	}
	b5 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(cU+88)))
	if b6 == b5 {
		b7 = b5
		goto az
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	b7 = cV
az:
	if b7 != 0 {
		goto aA
	}
	n = h
c:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		d = n
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		d = n
		goto a
	}
	B = n
	goto b
aB:
	av = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		d = av
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	if b3 == 0 {
		B = av
		goto b
	}
	d = av
	goto a
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bA != 19603868 {
		goto aC
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto E
	}
	Fn2323(m, c)
	a = m.M
E:
	r = base.F64_mul(r, cX)
	goto s
aa:
	cG = 0
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	if ap == cG {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131]))) = cI + -1
	y = ap
F:
	Fn2386(m, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y+8))) = r
	bz = y
aE:
	d = bz
	goto a
aD:
	O = Fn2589(m, 16)
	a = m.M
	if O == 0 {
		cJ = Fn4493(m)
		a = m.M
		bz = cJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 19603868
	by = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < by {
		y = O
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = by + 1
	y = O
	goto F
aC:
	if bA != 19610276 {
		goto G
	}
	bD = g + 12
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	if c != 0 {
		goto aF
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	as = -1
H:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cP != 0 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto I
	}
	Fn2323(m, c)
	a = m.M
I:
	r = base.F64_mul(r, base.F64_convert_i32_s(as))
	goto s
G:
	cQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130])))
	if at == cQ {
		goto aG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130]))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131]))) = cS + -1
	z = at
J:
	Fn2386(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = r
	q = z
aH:
	if q != 0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto K
	}
	Fn2323(m, c)
	a = m.M
K:
	au = 0
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bV {
		d = au
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW
	if bW == 0 {
		B = au
		goto b
	}
	d = au
	goto a
aF:
	cK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	bE = cL & 16777216
	if bE != 0 {
		l = c
		goto L
	}
	bF = Fn509(m, c)
	a = m.M
	if bF != 0 {
		l = bF
		goto L
	}
	as = -1
	goto H
L:
	P = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(P) {
		goto aJ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	R = cM * (1 - P&3)
l:
	if bE != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto m
	}
	Fn2323(m, l)
	a = m.M
m:
	as = R
	goto H
aJ:
	bG = 3
	bH = int32(uint32(P) >> (uint(bG) % 32))
	bI = P & bG
	bJ = 1 - bI
	bK = bH<<2 + l
	cN = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aq = cN
	ar = bK + 4
	bL = bH + -1
aK:
	if 4 <= uint32(aq) {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	Q = cO | aq<<30
	bM = bL + -1
	if 0 < bM {
		aq = Q
		ar = ar + -4
		bL = bM
		goto aK
	}
	if Q < 0 {
		goto aL
	}
	R = Q * bJ
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bJ
	R = -1
	goto l
aL:
	if uint32(bI) < 2 {
		goto n
	}
	bN = -2147483648
	if Q == bN {
		R = bN
		goto l
	}
	goto n
aI:
	bX = Fn548(m, q, c)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto M
	}
	Fn2323(m, q)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	Fn2323(m, c)
	a = m.M
N:
	if bX != 0 {
		ao = bX
		goto X
	}
	goto aB
aG:
	T = Fn2589(m, 16)
	a = m.M
	if T == 0 {
		cT = Fn4493(m)
		a = m.M
		q = cT
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 19603868
	bS = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < bS {
		z = T
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = bS + 1
	z = T
	goto J
aM:
	n = 0
	goto c
ay:
	ca = Fn548(m, h, A)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto O
	}
	Fn2323(m, h)
	a = m.M
O:
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ce
	if ce != 0 {
		goto P
	}
	Fn2323(m, A)
	a = m.M
P:
	if ca != 0 {
		h = ca
		goto ax
	}
	goto aM
aA:
	aw = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		n = aw
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		n = aw
		goto c
	}
	Fn2323(m, h)
	a = m.M
	n = aw
	goto c
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bk, b, bl, ah, z, p, ai, aj, q, ak, bm, bn, al, am, an int32
	var ao, G, ap, aq, H, ar, I, as, bo, bp, J, at, bq, br, r, A int32
	var K, s, au, bs, bt, bu, c, t, bv, av, aw, B, ax, ay, az, aA int32
	var u, aB, aC, aD, bw, g, v, aE, aF, bx, by, bz, L, bA, f, N int32
	var bB, bC, aG, O, e, h, k, aH, aI, aJ, aK, P, Q, aL, bD, l int32
	var bE, bF, bG, bH, R, bI, bJ, bK, aM, w, d, aN, bL, aO, bM, S int32
	var T, aP, aQ, bN, aR, bO, bP, aS, bQ, aT, aU, C, aV, aW, aX, bR int32
	var aY, U, bS, bT, aZ, bU, bV, D, V, W, bW, X, a0, a1, bX, a2 int32
	var a3, x, bY, bZ, a4, b0, a5, b1, b2, b3, n, E, Y, b4, b5, a6 int32
	var o, y, a7, a8, F, Z, aa, a9, b6, ab, ba, ac, bb, bc, b7, bd int32
	var be, ad, ae, b8, b9, af, ca, i, cb, cc int32
	var j, cd, bf, bg, bh, bi, bj int64
	_ = by
	ag = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	if l3 == ag {
		ah = ag
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ah = bl
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	if l1 == z {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		q = l1
		goto n
	}
d:
	p = 0
	ai = 1
	aj = Fn4625(m, l1, l2, p, l3, 19870508, ai, ai, p, p, b+96)
	a = m.M
	if aj == p {
		i = p
		goto a
	}
	q = aj
n:
	ak = 0
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = Fn524(m, bm, b+48, ak)
	a = m.M
	if bn != 0 {
		i = ak
		goto a
	}
	al = ah + l2
	am = al + -1
	if am != 0 {
		goto o
	}
	r = 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 0 {
		goto p
	}
	c = 17566016
q:
	t = 5
	bv = base.I32_div_u_s(A+4, t)
	av = 0
	aw = base.I32_div_s(A, t)
	B = A - aw*t
	ax = t - B
	if uint32(ax) < uint32(t) {
		goto r
	}
	ay = av - B
s:
	az = base.I32_div_u_s(ay<<3&248, int32(5))
	if r != 0 {
		goto t
	}
	aA = az
u:
	u = bv<<3 - aA
	if s == 0 {
		g = s
		v = u
		goto e
	}
	if u == 0 {
		g = s
		v = u
		goto e
	}
	aB = 8
	if uint32(aB) < uint32(s) {
		goto v
	}
	aC = aB
w:
	aD = aC & -8
	bw = base.I32_div_u_s(u+-1, aD)
	g = aD
	v = bw + u
e:
	if -1 < v {
		goto x
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 19619052 {
		goto f
	}
	bx = Fn2866(m, aF, 19619052)
	a = m.M
	if bx != 0 {
		goto f
	}
	by = Fn4492(m)
	a = m.M
	L = 0
y:
	if L == 0 {
		i = aE
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn4467(m, bA, 16982541)
	a = m.M
	i = aE
a:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cb == 0 {
		goto z
	}
	Fn519(m, b+48)
	a = m.M
z:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cc == 0 {
		goto A
	}
	Fn519(m, b)
	a = m.M
A:
	m.G0 = b + 112
	return i
o:
	an = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if an != 0 {
		goto B
	}
	aq = am
	H = 1
C:
	ar = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ar == 0 {
		goto D
	}
	I = 0
	as = Fn1806(m, ar, b+44, 4, 31)
	a = m.M
	if as < I {
		J = I
		goto g
	}
	if uint32(as) < 5 {
		J = 1
		goto g
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bp, 16800829)
	a = m.M
	J = bo
g:
	if J == 0 {
		i = I
		goto a
	}
	if uint32(aq) < 2 {
		r = H
		goto c
	}
D:
	at = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q+12)))
	br = Fn524(m, bq, b, at)
	a = m.M
	if br != 0 {
		i = at
		goto a
	}
	r = H
	goto c
B:
	ao = 0
	G = Fn2345(m, an)
	a = m.M
	if G < ao {
		i = ao
		goto a
	}
	ap = al + -2
	if ap == 0 {
		r = G
		goto c
	}
	aq = ap
	H = G
	goto C
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs == 32 {
		c = au
		goto q
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bu, 16982643)
	a = m.M
	i = bt
	goto a
r:
	ay = ax
	goto s
t:
	aA = av
	goto u
v:
	aC = s
	goto w
x:
	f = Fn774(m, v, 0)
	a = m.M
	if f != 0 {
		goto E
	}
	i = 0
	goto a
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = bz
	goto y
E:
	N = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if N == 0 {
		aG = f
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if bB == 0 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N+20)))
	O = bC
G:
	e = K + (A - B)
	if uint32(e) <= uint32(K) {
		goto H
	}
	h = O
	k = K
I:
	aH = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+aH))))
	aJ = 3
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k+aJ))))
	P = 2
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(k+P))))
	Q = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q))))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bf)>>3))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bD)
	bg = 255
	bh = base.I64_extend_i32_u(aL) & bg << 24
	l = 31
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bh|bf<<32)>>30))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+Q))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(Q)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+P))) = uint8(bF)
	bi = cd << 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bi|bh))>>20)&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+aJ))) = uint8(bG)
	bj = base.I64_extend_i32_u(aK) & bg << 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bj|bi))>>15)&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+aH))) = uint8(bH)
	R = 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(P)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+R))) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bj|base.I64_extend_i32_u(aI)))>>(uint(R)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+aI&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(bK)
	aM = k + R
	if uint32(aM) < uint32(e) {
		h = h + 8
		k = aM
		goto I
	}
H:
	if r != 0 {
		goto J
	}
	w = 0
K:
	d = O + aw<<3
	switch B + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		n = d
	}
b:
	if w == 0 {
		E = n
		goto P
	}
	if w == 0 {
		goto Q
	}
	base.MemoryFill(m, n, int32(61), w)
Q:
	E = n + w
P:
	if v == 0 {
		ad = E
		goto i
	}
	if g == 0 {
		ad = E
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if Y == 0 {
		a6 = f
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if b4 == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	o = b5
S:
	y = E - o
	if uint32(y) <= uint32(g) {
		be = y
		goto T
	}
	a7 = base.I32_div_u_s(y+-1, g)
	a8 = a7 + y
	F = a7 * g
	if F == 0 {
		goto k
	}
	Z = y - F
	aa = o + a8 - Z
	a9 = o + F
	if Z == 0 {
		goto U
	}
	base.MemoryCopy(m, aa, a9, Z)
U:
	b6 = 10
	*(*uint8)(unsafe.Add(a, uint32(aa+-1))) = uint8(b6)
	if F == g {
		goto k
	}
	ab = 0 - g
	ba = aa
	ac = a9 + ab
V:
	bb = ba + ab
	bc = bb + -1
	if g == 0 {
		goto W
	}
	base.MemoryCopy(m, bc, ac, g)
W:
	b7 = 10
	*(*uint8)(unsafe.Add(a, uint32(bb+-2))) = uint8(b7)
	bd = ac + ab
	if bd != o {
		ba = bc
		ac = bd
		goto V
	}
k:
	be = a8
T:
	ad = o + be
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if ae == 0 {
		af = f
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if b8 == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	af = b9
l:
	ca = Fn776(m, f, ad-af)
	a = m.M
	i = ca
	goto a
h:
	O = aG
	goto G
F:
	aG = N + 16
	goto h
J:
	w = az
	goto K
O:
	D = 3
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	W = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	X = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a1)>>(uint(D)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bX)
	a2 = a0 << 16
	a3 = 24
	x = 31
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a2|a1<<(uint(a3)%32))>>22)&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a0)>>(uint(X)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(bZ)
	a4 = bW << 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a4|a2)>>12)&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(b0)
	a5 = 7
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a4|V)>>(uint(a5)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(W)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+V<<(uint(D)%32)&a3))))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(b3)
	n = d + a5
	goto b
N:
	aT = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+aT))))
	C = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aX = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aW)>>(uint(aX)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bR)
	aY = aV << 8
	U = 31
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aY|aW<<16)>>14)&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aV)>>(uint(C)%32))&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+aT))) = uint8(bT)
	aZ = 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aY|aU)>>(uint(aZ)%32))&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+aU<<(uint(C)%32)&30))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(bV)
	n = d + 5
	goto b
M:
	S = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+S))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aQ = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aP)>>(uint(aQ)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bN)
	aR = 31
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(T|aP<<8)>>6)&aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(S)%32))&aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(bP)
	aS = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+T<<(uint(aS)%32)&16))))
	*(*uint8)(unsafe.Add(a, uint32(d+aQ))) = uint8(bQ)
	n = d + aS
	goto b
L:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aN)>>3)))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bL)
	aO = 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN<<(uint(aO)%32)&28))))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(bM)
	n = d + aO
	goto b
j:
	o = a6
	goto S
R:
	a6 = Y + 16
	goto j
X:
	af = ae + 16
	goto l
}
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ck, q, cl, cm, ao, cn, ap, co, aq, ar, as, at, au, cp, cq, W int32
	var av, aw, cr, ax, cs, ay, j, az, aA, y, z, ct, cu, aB, f, aC int32
	var aD, aE, cv, aF, aG, aH, aI, aJ, X, aK, cw, aL, cx, Y, cy, A int32
	var B, cz, cA, aM, o, aN, aO, aP, aQ, aR, Z, aS, cB, aT, cC, aU int32
	var b, aV, C, aW, aX, aa, cD, D, cE, aY, k, aZ, cF, cG, cH, a0 int32
	var a1, cI, r, d, cJ, E, cK, F, cL, a2, G, cM, ab, s, a3, a4 int32
	var a5, a6, ac, a7, a8, a9, ad, ba, bb, cN, u, bc, bd, be, cO, bf int32
	var bg, cP, cQ, cR, ae, H, cS, bh, I, bi, bj, cT, cU, cV, bk, J int32
	var bl, af, cW, K, cX, bm, l, bn, cY, cZ, c0, bo, bp, c1, c, e int32
	var c2, L, c3, N, c4, bq, O, c5, ag, t, br, bs, bt, bu, ah, bv int32
	var bw, bx, ai, by, bz, c6, v, bA, bB, i, aj, c7, c8, c9, bC, bD int32
	var da, ak, bE, bF, bG, bH, bI, db, P, dc, bJ, n, bK, dd, de, df int32
	var bL, bM, dg, w, bN, bO, Q, dh, di, dj, R, al, dk, bP, S, bQ int32
	var bR, dl, dm, dn, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var am, do, g, T, dp, dq, dr, h, ds, p, b4, b5, b6, b7, x, b8 int32
	var b9, dt, du, ca, cb, cc, cd, dv, dw, dx, an, U, dy, ce, V, cf int32
	var cg, dz, dA, dB, ch, ci, cj int32
	_ = du
	ck = m.G0
	q = ck - 16
	m.G0 = q
	cl = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == 0 {
		goto a
	}
	ao = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(cn+88)))
	if ap == ao {
		aq = ao
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = co
H:
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ar == 0 {
		goto m
	}
	as = l0 + 40
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto m
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = au
	cp = Fn6824(m, l0, ar, at)
	a = m.M
	if cp < au {
		goto a
	}
m:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cq != 0 {
		goto I
	}
	W = l2
	av = -2
J:
	aw = av + 2
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if cr != 0 {
		W = W + 8
		av = aw
		goto J
	}
	j = aw
K:
	az = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if az == 0 {
		goto L
	}
	if -1 < j {
		goto M
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	Y = 0
n:
	b = Y
N:
	if b == 0 {
		goto O
	}
	if j < 1 {
		goto o
	}
	if az == 0 {
		goto P
	}
	aV = 0
	C = aV
	aW = aV
Q:
	aX = l2 + C
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = m.G0
	D = cD - 16
	m.G0 = D
	if aa != 0 {
		goto R
	}
	k = 19619644
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aZ == 0 {
		r = k
		goto f
	}
	cF = Fn1954(m, aZ, k, D+12)
	a = m.M
	if cF != 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = Fn1964(m, cG, k, k)
	a = m.M
	if cH == 0 {
		r = k
		goto f
	}
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2323(m, k)
	a = m.M
p:
	cI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	r = cI
f:
	m.G0 = D + 16
	if r == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if d != 0 {
		goto U
	}
	be = 19619644
V:
	cO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bf = cO + C
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = be
	bg = aW + 2
	if bg < j {
		C = C + 8
		aW = bg
		goto Q
	}
o:
	db = m.G0
	P = db - 16
	m.G0 = P
	if l1 != 0 {
		goto W
	}
	n = 19619644
X:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bK == 0 {
		w = n
		goto g
	}
	dd = Fn1954(m, bK, n, P+12)
	a = m.M
	if dd != 0 {
		goto Y
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	df = Fn1964(m, de, n, n)
	a = m.M
	if df == 0 {
		w = n
		goto g
	}
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto r
	}
	Fn2323(m, n)
	a = m.M
r:
	dg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w = dg
g:
	m.G0 = P + 16
	if w != 0 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	m.G0 = q + 16
	return
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ax != 0 {
		goto aa
	}
	ay = -1
ab:
	j = ay
	goto K
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(ax+412)))
	ay = cs
	goto ab
L:
	cy = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	if B == cy {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106]))) = cA + -1
	Fn2386(m, B)
	a = m.M
	o = B
ad:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Z = o + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = Z
	aS = o + -4
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | cB&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aN
	aT = aO + 3824
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Z
	aU = o
ae:
	b = aU
	goto N
M:
	aA = 0
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	if z == aA {
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133]))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134]))) = cu + -1
	Fn2386(m, z)
	a = m.M
	f = z
ag:
	if j != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
ai:
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	X = f + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = X
	aK = f + -4
	cw = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | cw&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = j
	*(*int32)(unsafe.Add(a, uint32(f+8))) = j
	aL = aG + 3824
	cx = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = X
	Y = f
	goto n
s:
	Y = aF
	goto n
af:
	aB = Fn4588(m, 19608672)
	a = m.M
	if aB == 0 {
		aF = aA
		goto s
	}
	f = aB
	goto ag
ah:
	aC = Fn2580(m, j, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aC
	if aC != 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	Fn2323(m, f)
	a = m.M
t:
	cv = Fn4493(m)
	a = m.M
	aF = cv
	goto s
ac:
	aM = Fn4588(m, 19611248)
	a = m.M
	if aM != 0 {
		o = aM
		goto ad
	}
	Fn1928(m, 19614452)
	a = m.M
	aU = 0
	goto ae
q:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if dv == 0 {
		goto u
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[135]))
	if dx == dw {
		goto u
	}
	an = 0
	U = 19876064
aj:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ce = dy + an
	V = *(*int32)(unsafe.Add(a, uint32(ce)))
	if V == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto h
	}
	Fn2323(m, V)
	a = m.M
h:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dA = *(*int32)(unsafe.Add(a, uint32(U+-28)))
	m.T0[dA].(func(*base.Module, int32, int32))(m, dz, 0)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if dB != 0 {
		an = an + 4
		U = U + 32
		goto aj
	}
u:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ch == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ch+132))) = 2865
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ci {
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	if cj != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	b3 = 17018101
	am = 0
	do = m.G0
	g = do - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b3
	T = Fn5126(m, b3, am)
	a = m.M
	if T < am {
		h = am
		goto i
	}
	if T != 0 {
		goto al
	}
	h = 19619644
i:
	m.G0 = g + 16
	if h == 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	p = *(*int32)(unsafe.Add(a, uint32(ds)))
	if p != 0 {
		goto am
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
an:
	Fn6827(m, l0)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto v
	}
	Fn2323(m, c)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto w
	}
	Fn2323(m, i)
	a = m.M
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
x:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if dh == 0 {
		goto y
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[135]))
	if dj == di {
		goto y
	}
	R = 19876064
	al = 0
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bP = dk + al
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto j
	}
	Fn2323(m, S)
	a = m.M
j:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(R+-28)))
	m.T0[dm].(func(*base.Module, int32, int32))(m, dl, 0)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if dn != 0 {
		R = R + 32
		al = al + 4
		goto ao
	}
y:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bS == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bS+132))) = 2865
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	if bU != 0 {
		goto z
	}
	Fn2323(m, b)
	a = m.M
z:
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto a
	}
	Fn2323(m, Q)
	a = m.M
	goto a
P:
	J = l2
	bl = 0
aq:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	cW = m.G0
	K = cW - 16
	m.G0 = K
	if af != 0 {
		goto ar
	}
	l = 19619644
as:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bn == 0 {
		c = l
		goto k
	}
	cY = Fn1954(m, bn, l, K+12)
	a = m.M
	if cY != 0 {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c0 = Fn1964(m, cZ, l, l)
	a = m.M
	if c0 == 0 {
		c = l
		goto k
	}
at:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto A
	}
	Fn2323(m, l)
	a = m.M
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c = c1
k:
	m.G0 = K + 16
	if c == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if e != 0 {
		goto au
	}
	i = 19619644
av:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if c7&32 != 0 {
		goto aw
	}
	if aj == 19614240 {
		goto ax
	}
	c8 = Fn2866(m, aj, 19614240)
	a = m.M
	if c8 == 0 {
		goto ay
	}
ax:
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, c9, 16789825)
	a = m.M
	ak = -1
B:
	if ak != 0 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto C
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto C
	}
	Fn2323(m, c)
	a = m.M
C:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto D
	}
	Fn2323(m, i)
	a = m.M
D:
	bI = bl + 2
	if bI < j {
		J = J + 8
		bl = bI
		goto aq
	}
	goto o
O:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if cP == 0 {
		goto E
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[135]))
	if cR == cQ {
		goto E
	}
	ae = 0
	H = 19876064
az:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bh = cS + ae
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto l
	}
	Fn2323(m, I)
	a = m.M
l:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(H+-28)))
	m.T0[cU].(func(*base.Module, int32, int32))(m, cT, 0)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if cV != 0 {
		ae = ae + 4
		H = H + 32
		goto az
	}
E:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bk == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bk+132))) = 2865
aA:
	goto a
R:
	cE = Fn9540(m, aa)
	a = m.M
	aY = Fn3391(m, aa, cE, 16795051)
	a = m.M
	if aY != 0 {
		k = aY
		goto S
	}
	r = 0
	goto f
U:
	if d&3 == 0 {
		s = d
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cJ != 0 {
		goto aB
	}
	bc = d - d
aC:
	bd = Fn3308(m, d, bc, 0, 16795051, 0)
	a = m.M
	if bd == 0 {
		Q = r
		goto x
	}
	be = bd
	goto V
c:
	bc = u - d
	goto aC
b:
	a3 = s + -5
	a4 = s + -4
aD:
	a5 = 4
	a6 = a3 + a5
	ac = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = ac
		goto aD
	}
	a9 = a6
	ad = ac
aE:
	ba = 1
	bb = a9 + ba
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN != 0 {
		a9 = bb
		ad = ad + ba
		goto aE
	}
	u = bb
	goto c
aB:
	E = d + 1
	if E&3 == 0 {
		s = E
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cK == 0 {
		u = E
		goto c
	}
	F = d + 2
	if F&3 == 0 {
		s = F
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cL == 0 {
		u = F
		goto c
	}
	a2 = 3
	G = d + a2
	if G&a2 == 0 {
		s = G
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cM == 0 {
		u = G
		goto c
	}
	ab = d + 4
	if ab&3 != 0 {
		u = ab
		goto c
	}
	s = ab
	goto b
ar:
	cX = Fn9540(m, af)
	a = m.M
	bm = Fn3391(m, af, cX, 16795051)
	a = m.M
	if bm != 0 {
		l = bm
		goto as
	}
	c = 0
	goto k
au:
	if e&3 == 0 {
		t = e
		goto d
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c2 != 0 {
		goto aF
	}
	bA = e - e
aG:
	bB = Fn3308(m, e, bA, 0, 16795051, 0)
	a = m.M
	if bB == 0 {
		Q = c
		goto x
	}
	i = bB
	goto av
e:
	bA = v - e
	goto aG
d:
	br = t + -5
	bs = t + -4
aH:
	bt = 4
	bu = br + bt
	ah = bs + bt
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = ah
		goto aH
	}
	bx = bu
	ai = ah
aI:
	by = 1
	bz = bx + by
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c6 != 0 {
		bx = bz
		ai = ai + by
		goto aI
	}
	v = bz
	goto e
aF:
	L = e + 1
	if L&3 == 0 {
		t = L
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c3 == 0 {
		v = L
		goto e
	}
	N = e + 2
	if N&3 == 0 {
		t = N
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c4 == 0 {
		v = N
		goto e
	}
	bq = 3
	O = e + bq
	if O&bq == 0 {
		t = O
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c5 == 0 {
		v = O
		goto e
	}
	ag = e + 4
	if ag&3 != 0 {
		v = ag
		goto e
	}
	t = ag
	goto d
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
aK:
	da = Fn1946(m, b, c, i)
	a = m.M
	ak = da
	goto B
ay:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ak = -1
	goto B
W:
	dc = Fn9540(m, l1)
	a = m.M
	bJ = Fn3391(m, l1, dc, 16795051)
	a = m.M
	if bJ != 0 {
		n = bJ
		goto X
	}
	w = 0
	goto g
al:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dp
	if T == 1 {
		dq = Fn5127(m, g+8, g+4)
		a = m.M
		h = dq
		goto i
	}
	dr = Fn5128(m, g+8, g+4, 0, T)
	a = m.M
	h = dr
	goto i
am:
	b6 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b6))) = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b7 + 1
aL:
	x = Fn901(m, p, h, 0)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto F
	}
	Fn2323(m, p)
	a = m.M
F:
	if x != 0 {
		goto aM
	}
	Fn5732(m, 16791226, 16937951, 518)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	du = Fn8932(m, dt, 0)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto G
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto G
	}
	Fn2323(m, h)
	a = m.M
G:
	if x == 0 {
		Fn6827(m, l0)
		a = m.M
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto a
	}
	Fn2323(m, x)
	a = m.M
	goto a
}
func Fn7002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, n, o, bV, P, Q, r, s, g, R, S, ah, T, p, bW, bX int32
	var d, bY, t, bZ, u, b0, ai, v, b1, U, k, aj, ak, al, am, V int32
	var an, ao, ap, W, aq, ar, b2, q, as, b3, b4, b5, j, b6, b7, b8 int32
	var at, b9, f, w, ca, x, y, cb, cc, au, h, av, aw, ax, ay, az int32
	var X, aA, cd, aB, ce, Y, c, cf, z, A, cg, ch, aC, i, aD, aE int32
	var aF, aG, aH, Z, aI, ci, aJ, cj, aa, aK, B, aL, ab, aM, l, aN int32
	var ck, cl, C, aO, D, aP, aQ, aR, E, aS, aT, cm, cn, aU, aV, co int32
	var aW, cp, cq, aX, cr, aY, aZ, F, a0, a1, a2, G, a3, ac, a4, e int32
	var a5, a6, cs, ct, a7, cu, a8, cv, a9, cw, ba, H, bb, bc, bd, be int32
	var cx, cy, bf, cz, bg, cA, bh, cB, bi, I, bj, bk, bl, bm, cC, cD int32
	var bn, cE, bo, cF, bp, cG, bq, J, br, bs, bt, bu, cH, cI, bv, cJ int32
	var bw, cK, bx, cL, by, K, bz, bA, bB, bC, cM, cN, bD, cO, bE, cP int32
	var bF, cQ, bG, L, bH, bI, bJ, cR, cS, ad, bK, cT, cU, ae, bL, cV int32
	var cW, af, bM, cX, cY, ag, bN, cZ, bO, c0, c1, c2, c3, c4, c5, c6 int32
	var N, c7, O, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, bP, do, bQ, bR, dp, dq, bS, dr, bT, ds, dt, b int32
	_, _, _, _ = b9, cn, co, cq
	bU = m.G0
	n = bU - 16
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Q = l1 + 16
	r = bV + o
m:
	s = -1
	g = 0
	R = Fn4625(m, Q, o, l2, g, 19881304, g, g, g, g, n+8)
	a = m.M
	if R == g {
		b = s
		goto a
	}
	if r == 0 {
		ah = g
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		T = 19619644
		goto o
	}
	if r != 1 {
		T = S
		goto o
	}
	f = S
	w = g
i:
	ca = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	if y == ca {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106]))) = cc + -1
	Fn2386(m, y)
	a = m.M
	h = y
x:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	X = h + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = X
	aA = h + -4
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | cd&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = av
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = av
	aB = aw + 3824
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ce + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	Y = h
y:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Y
	c = -1
	if Y == 0 {
		b = c
		goto a
	}
	cf = 0
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	if A == cf {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106]))) = ch + -1
	Fn2386(m, A)
	a = m.M
	i = A
A:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Z = i + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = Z
	aI = i + -4
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | ci&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aD
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aD
	aJ = aE + 3824
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	aa = i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aa
	if aa != 0 {
		goto C
	}
	aK = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	if B == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		b = c
		goto a
	}
	ab = -1
	aM = aL + ab
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		b = ab
		goto a
	}
	Fn2323(m, B)
	a = m.M
	b = ab
a:
	m.G0 = n + 16
	return b
o:
	p = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if p == 19619644 {
		f = T
		w = g
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+87))))
	if bX&16 == 0 {
		goto D
	}
	d = Fn3380(m, p, n+4)
	a = m.M
	if d == 0 {
		b = s
		goto a
	}
	if d&3 == 0 {
		k = d
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bY != 0 {
		goto E
	}
	as = d - d
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if as == b3 {
		f = T
		w = d
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b4, 16842662)
	a = m.M
	b = s
	goto a
n:
	f = 19619644
	w = ah
	goto i
v:
	P = l1 + 16
	if P == 0 {
		Q = P
		r = o
		goto m
	}
	if o != 0 {
		Q = P
		r = o
		goto m
	}
	ah = 0
	goto n
D:
	b5 = m.G0
	j = b5 - 16
	m.G0 = j
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 19619644 {
		goto G
	}
	at = 16896318
H:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(j))) = 16843211
	b9 = Fn4454(m, b6, 16823403, j)
	a = m.M
	m.G0 = j + 16
	b = s
	goto a
c:
	as = q - d
	goto F
b:
	aj = k + -5
	ak = k + -4
I:
	al = 4
	am = aj + al
	V = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = V
		goto I
	}
	ap = am
	W = V
J:
	aq = 1
	ar = ap + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if b2 != 0 {
		ap = ar
		W = W + aq
		goto J
	}
	q = ar
	goto c
E:
	t = d + 1
	if t&3 == 0 {
		k = t
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bZ == 0 {
		q = t
		goto c
	}
	u = d + 2
	if u&3 == 0 {
		k = u
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if b0 == 0 {
		q = u
		goto c
	}
	ai = 3
	v = d + ai
	if v&ai == 0 {
		k = v
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b1 == 0 {
		q = v
		goto c
	}
	U = d + 4
	if U&3 != 0 {
		q = U
		goto c
	}
	k = U
	goto b
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	at = b8
	goto H
w:
	au = Fn4588(m, 19611248)
	a = m.M
	if au != 0 {
		h = au
		goto x
	}
	Fn1928(m, 19614452)
	a = m.M
	Y = 0
	goto y
z:
	aC = Fn4588(m, 19611248)
	a = m.M
	if aC != 0 {
		i = aC
		goto A
	}
	Fn1928(m, 19614452)
	a = m.M
	aa = 0
	goto B
C:
	l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aN = l + 72
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+40)))
	C = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, w, 19881348, 16777678)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	if C != 0 {
		goto K
	}
	aO = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
j:
	aR = l0 + 20
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto k
	}
	Fn2323(m, E)
	a = m.M
k:
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = Fn1228(m, cm)
	a = m.M
	b = c
	goto a
K:
	aU = *(*int32)(unsafe.Add(a, uint32(aN)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+116)))
	if aV == 0 {
		goto L
	}
	co = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, C, 19948296)
	a = m.M
p:
	if f == 19619644 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		e = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
	e = f
q:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	a5 = Fn2348(m, e, 16811255)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = a5
	if a5 != 0 {
		goto d
	}
	a6 = 0
	cs = *(*int32)(unsafe.Add(a, _consts[21]))
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if a7 == a6 {
		a8 = a6
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = cu
N:
	cv = Fn4470(m, a8, cs)
	a = m.M
	if cv == 0 {
		b = c
		goto a
	}
	a9 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = cw + 88
	H = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if H == a9 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	Fn2323(m, H)
	a = m.M
d:
	bd = Fn2348(m, e, 16811349)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = bd
	if bd != 0 {
		goto e
	}
	be = 0
	cx = *(*int32)(unsafe.Add(a, _consts[21]))
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(cy+88)))
	if bf == be {
		bg = be
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cz
O:
	cA = Fn4470(m, bg, cx)
	a = m.M
	if cA == 0 {
		b = c
		goto a
	}
	bh = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = cB + 88
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	if I == bh {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto e
	}
	Fn2323(m, I)
	a = m.M
e:
	bl = Fn2348(m, e, 16786708)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = bl
	if bl != 0 {
		goto f
	}
	bm = 0
	cC = *(*int32)(unsafe.Add(a, _consts[21]))
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(cD+88)))
	if bn == bm {
		bo = bm
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = cE
P:
	cF = Fn4470(m, bo, cC)
	a = m.M
	if cF == 0 {
		b = c
		goto a
	}
	bp = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = cG + 88
	J = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	if J == bp {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto f
	}
	Fn2323(m, J)
	a = m.M
f:
	bt = Fn2348(m, e, 16939498)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = bt
	if bt != 0 {
		goto g
	}
	bu = 0
	cH = *(*int32)(unsafe.Add(a, _consts[21]))
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*int32)(unsafe.Add(a, uint32(cI+88)))
	if bv == bu {
		bw = bu
		goto Q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = cJ
Q:
	cK = Fn4470(m, bw, cH)
	a = m.M
	if cK == 0 {
		b = c
		goto a
	}
	bx = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	by = cL + 88
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	if K == bx {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto g
	}
	Fn2323(m, K)
	a = m.M
g:
	bB = Fn2348(m, e, 16921673)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bB
	if bB != 0 {
		goto h
	}
	bC = 0
	cM = *(*int32)(unsafe.Add(a, _consts[21]))
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if bD == bC {
		bE = bC
		goto R
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = cO
R:
	cP = Fn4470(m, bE, cM)
	a = m.M
	if cP == 0 {
		b = c
		goto a
	}
	bF = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = cQ + 88
	L = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	if L == bF {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto h
	}
	Fn2323(m, L)
	a = m.M
h:
	bJ = Fn2348(m, e, 16790215)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = bJ
	if bJ == 0 {
		goto S
	}
	ad = 0
r:
	if ad != 0 {
		b = c
		goto a
	}
	bK = Fn2348(m, e, 16873514)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = bK
	if bK == 0 {
		goto T
	}
	ae = 0
s:
	if ae != 0 {
		b = c
		goto a
	}
	bL = Fn2348(m, e, 16891558)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = bL
	if bL == 0 {
		goto U
	}
	af = 0
t:
	if af != 0 {
		b = c
		goto a
	}
	bM = Fn2348(m, e, 16893301)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = bM
	if bM == 0 {
		goto V
	}
	ag = 0
u:
	if ag != 0 {
		b = c
		goto a
	}
	bN = l0 + 8
	cZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = l + 72
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+76)))
	m.T0[c1].(func(*base.Module, int32, int32))(m, cZ, l0)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c2 != 0 {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c3 == 0 {
		goto X
	}
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+64)))
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, c4, 2981, 2982)
	a = m.M
X:
	N = l0 + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = l + 72
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+60)))
	m.T0[c9].(func(*base.Module, int32, int32, int32))(m, c7, 2983, 2984)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+56)))
	m.T0[dc].(func(*base.Module, int32, int32))(m, da, 2985)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	df = *(*int32)(unsafe.Add(a, uint32(de+48)))
	m.T0[df].(func(*base.Module, int32, int32))(m, dd, 2986)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if dg == 0 {
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+52)))
	m.T0[dj].(func(*base.Module, int32, int32))(m, dh, 2987)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if dk == 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(l+72)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+68)))
	m.T0[dn].(func(*base.Module, int32, int32))(m, dl, 2988)
	a = m.M
Z:
	bP = l0 + 8
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = 72
	bR = l + bQ
	dp = *(*int32)(unsafe.Add(a, uint32(bR)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+80)))
	m.T0[dq].(func(*base.Module, int32, int32))(m, do, 2989)
	a = m.M
	bS = 0
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)))
	ds = *(*int32)(unsafe.Add(a, uint32(bT+88)))
	dt = *(*int32)(unsafe.Add(a, uint32(bT+bQ)))
	m.T0[dt].(func(*base.Module, int32, int32, int32))(m, dr, ds, bS)
	a = m.M
	b = bS
	goto a
L:
	aW = *(*int32)(unsafe.Add(a, uint32(aU+92)))
	if aW == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, _consts[136]))
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, C, cp)
	a = m.M
	goto p
M:
	cr = *(*int32)(unsafe.Add(a, uint32(l+60)))
	aY = Fn6939(m, cr, f, f)
	a = m.M
	if aY != 0 {
		e = aY
		goto q
	}
	aZ = l0 + 16
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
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
	a2 = l0 + 20
	G = *(*int32)(unsafe.Add(a, uint32(a2)))
	if G == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		b = c
		goto a
	}
	ac = -1
	a4 = a3 + ac
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		b = ac
		goto a
	}
	Fn2323(m, G)
	a = m.M
	b = ac
	goto a
S:
	cR = *(*int32)(unsafe.Add(a, _consts[21]))
	cS = Fn4474(m, cR)
	a = m.M
	if cS == 0 {
		ad = -1
		goto r
	}
	Fn4479(m)
	a = m.M
	ad = 0
	goto r
T:
	cT = *(*int32)(unsafe.Add(a, _consts[21]))
	cU = Fn4474(m, cT)
	a = m.M
	if cU == 0 {
		ae = -1
		goto s
	}
	Fn4479(m)
	a = m.M
	ae = 0
	goto s
U:
	cV = *(*int32)(unsafe.Add(a, _consts[21]))
	cW = Fn4474(m, cV)
	a = m.M
	if cW == 0 {
		af = -1
		goto t
	}
	Fn4479(m)
	a = m.M
	af = 0
	goto t
V:
	cX = *(*int32)(unsafe.Add(a, _consts[21]))
	cY = Fn4474(m, cX)
	a = m.M
	if cY == 0 {
		ag = -1
		goto u
	}
	Fn4479(m)
	a = m.M
	ag = 0
	goto u
}
func Fn7058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aj, b, C, q, f, e, l, ak, al, am, i, an, ao, ap, aq, ar int32
	var as, D, at, n, au, av, aw, ax, ay, az, r, aA, aB, E, F, aC int32
	var o, G, aD, s, aE, j, H, aF, I, J, t, aG, aH, aI, u, aJ int32
	var K, L, aK, k, N, aL, O, P, v, aM, aN, aO, w, Q, aP, R int32
	var S, aQ, x, T, y, U, aR, z, d, V, W, A, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, X, g, a0, Y, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, Z, bv, bw, bx, by, bz, bA, bB, bC, aa int32
	var ab, ac, ad, bD, bE, bF, bG, bH, bI, bJ, p, bK, bL, bM, bN, ae int32
	var bO, bP, h, bQ, bR, bS, bT, af, ag, bU, bV, ah, ai, B, c int32
	aj = m.G0
	b = aj - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= C {
		goto c
	}
	q = l2 + -1
	f = l0 + 4
	e = l7
	l = C
q:
	switch q {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3+l<<2)))
	i = am
d:
	if 127 < uint32(i) {
		goto t
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if an == 66 {
		n = e
		goto e
	}
	if 3 <= e {
		goto u
	}
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto a
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))))
	i = al
	goto d
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l))))
	i = ak
	goto d
f:
	if B < l5 {
		e = ai
		l = B
		goto q
	}
	goto c
t:
	o = 1
	G = 4
	aD = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	s = *(*int32)(unsafe.Add(a, uint32(aD+G)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		c = o
		goto a
	}
	if l8&1 != 0 {
		goto v
	}
	j = s
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	H = j + 12
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	I = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	switch I + -65534 {
	case 0:
		goto x
	case 1:
		goto g
	default:
		x = I
		T = j
	}
y:
	z = x
	d = T
	V = 1
	W = int32(uint32(x) >> 8)
z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 0 {
		c = o
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch aS {
	case 0:
		goto A
	case 1:
		goto B
	default:
		c = -3
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au&1 == 0 {
		r = n
		goto h
	}
	if 1 <= n {
		goto C
	}
	c = -1
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	ap = 27
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	ar = 40
	*(*uint8)(unsafe.Add(a, uint32(aq+1))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = 66
	*(*uint8)(unsafe.Add(a, uint32(as+2))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = at + 3
	n = e + -3
	goto e
h:
	if 1 <= r {
		goto D
	}
	c = -1
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	aw = 15
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = ax & 254
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = az + 1
	r = n + -1
	goto h
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(i)
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = 1
	F = aB + E
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aC + E
	ai = r + -1
	B = F
	goto f
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = y
	d = U
	V = aR
	W = int32(uint32(y) >> 8)
	goto z
v:
	k = s
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	N = k + 12
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	O = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	switch O + -65534 {
	case 0:
		goto F
	case 1:
		goto j
	default:
		x = O
		T = k
		goto y
	}
G:
	c = -2
	goto a
g:
	L = j + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aK != 0 {
		j = L
		goto w
	}
	c = o
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5-J < 2 {
		goto G
	}
	t = J + 1
	switch q {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3+t<<2)))
	u = aI
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	K = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	if K != 65535 {
		y = K
		U = j
		goto i
	}
	goto g
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+t))))
	u = aH
	goto k
I:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l3+t<<1))))
	u = aG
	goto k
j:
	S = k + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aQ == 0 {
		c = o
		goto a
	}
	k = S
	goto E
F:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5-P < 2 {
		Q = -1
		goto J
	}
	v = P + 1
	switch q {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3+v<<2)))
	w = aO
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	Q = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	R = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	if R != 65535 {
		y = R
		U = k
		goto i
	}
	goto j
L:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l3+v<<1))))
	w = aN
	goto l
K:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+v))))
	w = aM
	goto l
b:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bQ != 1 {
		goto M
	}
	if 1 <= h {
		goto N
	}
	c = -1
	goto a
B:
	Z = l0 + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bv == A {
		p = e
		goto m
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bw != 1 {
		goto O
	}
	if 3 <= e {
		goto P
	}
	c = -1
	goto a
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aT&1 == 0 {
		X = A
		g = e
		goto n
	}
	if 1 <= e {
		goto Q
	}
	c = -1
	goto a
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Y = X & 255
	if a0 == Y {
		h = g
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if a1 != 1 {
		goto R
	}
	if 3 <= g {
		goto S
	}
	c = -1
	goto a
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(l6)))
	aV = 15
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = aW & 254
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aY + 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	X = aZ
	g = e + -1
	goto n
R:
	if Y != 194 {
		goto T
	}
	if 3 <= g {
		goto U
	}
	c = -1
	goto a
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a3 = 27
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = 40
	*(*uint8)(unsafe.Add(a, uint32(a4+1))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a8 = a7 & 127
	*(*uint8)(unsafe.Add(a, uint32(a6+2))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ba + 3
	h = g + -3
	goto b
T:
	if 4 <= g {
		goto V
	}
	c = -1
	goto a
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = 27
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	be = 36
	*(*uint8)(unsafe.Add(a, uint32(bd+1))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l6)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bh = bg & 127
	*(*uint8)(unsafe.Add(a, uint32(bf+2))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj + 3
	h = g + -3
	goto b
V:
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	bl = 27
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l6)))
	bn = 36
	*(*uint8)(unsafe.Add(a, uint32(bm+1))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l6)))
	bp = 40
	*(*uint8)(unsafe.Add(a, uint32(bo+2))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l6)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = br & 127
	*(*uint8)(unsafe.Add(a, uint32(bq+3))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bu + 4
	h = g + -4
	goto b
m:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK&1 != 0 {
		h = p
		goto b
	}
	if 1 <= p {
		goto W
	}
	c = -1
	goto a
o:
	bD = *(*int32)(unsafe.Add(a, uint32(l6)))
	bE = 41
	*(*uint8)(unsafe.Add(a, uint32(bD+ad))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l6)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bH = bG & 127
	*(*uint8)(unsafe.Add(a, uint32(bF+ac))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bJ + ab
	p = e + aa
	goto m
O:
	if 4 <= e {
		goto X
	}
	c = -1
	goto a
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	by = 27
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(by)
	aa = -3
	ab = 3
	ac = 2
	ad = 1
	goto o
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l6)))
	bA = 27
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l6)))
	bC = 36
	*(*uint8)(unsafe.Add(a, uint32(bB+1))) = uint8(bC)
	aa = -4
	ab = 4
	ac = 3
	ad = 2
	goto o
W:
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	bM = 14
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ae = 1
	bO = bN | ae
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bP + ae
	h = p + -1
	goto b
p:
	bU = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bU + ag
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = bV + V
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	ai = h + af
	B = ah
	goto f
M:
	if 2 <= h {
		goto Y
	}
	c = -1
	goto a
N:
	bR = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(z)
	af = -1
	ag = 1
	goto p
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(W)
	bT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bT+1))) = uint8(z)
	af = -2
	ag = 2
	goto p
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bA, b, bB, am, bC, bD, w, an, o, V, bE, bF, ao, ap, I int32
	var W, aq, X, x, f, ar, as, p, bG, at, bH, au, bI, bJ, bK, av int32
	var aw, ax, bL, bM, J, bN, bO, bP, bQ, y, bR, ay, az, aA, bS, bT int32
	var bU, bV, z, aB, bW, aC, A, Y, bX, bY, bZ, b0, aD, b1, b2, b3 int32
	var aE, b4, b5, Z, aF, b6, b7, aG, aH, b8, B, h, aI, aJ, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aK, cm, q, aL, aM int32
	var K, cn, co, aN, cp, C, i, aO, aP, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, aQ, cD, r, aR, aS, L, aT, aU, aa, ab int32
	var aV, aW, j, aX, aY, aZ, cE, a0, cF, cG, cH, a1, cI, a2, cJ, cK int32
	var cL, cM, cN, cO, a3, s, ac, g, ad, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, a4, c4, a5, c5, a6, ae, c6, c7 int32
	var af, c8, c9, k, da, db, dc, a7, dd, de, df, l, dg, dh, di, a8 int32
	var dj, dk, dl, dm, dn, do, t, dp, d, ag, u, a9, dq, D, ah, v int32
	var ba, dr, N, bb, e, bc, ds, dt, n, du, dv, dw, bd, dx, O, be int32
	var dy, dz, dA, c, dB, P, bf, bg, Q, bh, bi int32
	var dC, dD, dE, dF, dG, dH, dI, E, F, bj, bk, G, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, bl, ai, bm, R, bn, aj, bo, bp, bq, br, bs, H int64
	var bt, S, bu, ak, bv, bw, bx, by, bz, T, U, dR, dS int64
	_, _, _, _, _, _, _, _, _, _ = bC, bL, bX, ci, cz, cP, cU, cY, c2, dA
	al = 0
	bA = m.G0
	b = bA - 256
	m.G0 = b
	if l3 == al {
		am = al
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	am = bB
x:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	dC = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	dH = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -2
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(l2+-1) < 2 {
		o = l1
		goto y
	}
n:
	w = 0
	an = Fn4625(m, l1, l2, w, l3, 19892656, 1, 2, w, w, b+144)
	a = m.M
	if an == w {
		c = w
		goto a
	}
	o = an
y:
	V = 0
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = Fn7433(m, bE, b+80)
	a = m.M
	if bF == V {
		c = V
		goto a
	}
	ao = am + l2
	ap = ao + -1
	if ap != 0 {
		goto z
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aa = 1
	ab = -2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aV = 19619644
	s = aa
	ac = aV
	g = ab
	ad = aV
p:
	cP = base.B2i32(g == -2)
	if g == -2 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ != 0 {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cR != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16897023
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[7]))
	cU = Fn4454(m, cT, 16875144, b)
	a = m.M
	c = cS
a:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2582(m, dB)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto e
	}
	Fn2323(m, P)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto f
	}
	Fn2323(m, Q)
	a = m.M
f:
	m.G0 = b + 256
	return c
g:
	c = 0
	goto a
q:
	cE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cE != 19637168 {
		goto A
	}
	a0 = 4
	cF = *(*int32)(unsafe.Add(a, uint32(j+a0)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&a0 != 0 {
		goto B
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	a1 = -1
C:
	if a1 == 2 {
		goto D
	}
A:
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cI, 16895465)
	a = m.M
	goto g
z:
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if I != 0 {
		goto E
	}
	X = ap
	x = 19619644
F:
	f = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if f == 0 {
		as = X
		goto r
	}
	ar = X + -1
	if ar != 0 {
		as = ar
		goto r
	}
	A = 1
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	bX = base.B2i32(x == 19619644)
	if x == 19619644 {
		goto t
	}
	if f == 0 {
		goto t
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bZ, 16874342)
	a = m.M
	c = bY
	goto a
G:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	aT = 0
	aU = 1
	if I != 19619644 {
		aW = aU
		j = I
		aX = W
		aY = aT
		aZ = aT
		goto q
	}
	aa = aU
	ab = W
	goto o
E:
	W = -2
	aq = ao + W
	if aq == 0 {
		goto G
	}
	X = aq
	x = I
	goto F
r:
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if p == 0 {
		goto H
	}
	if p != 19619644 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -2
J:
	if !(2 <= uint32(as)) {
		A = 1
		goto s
	}
H:
	aB = 0
	bW = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aC = Fn2345(m, bW)
	a = m.M
	if aC < aB {
		c = aB
		goto a
	}
	A = aC
	goto s
I:
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bG+48)))
	if at != 0 {
		goto K
	}
	au = 0
L:
	if au != 0 {
		goto M
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = *(*int32)(unsafe.Add(a, uint32(p+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aw = Fn9547(m, av, 46)
	a = m.M
	if aw != 0 {
		goto N
	}
	ax = av
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bL = Fn4454(m, bJ, 16826114, b+64)
	a = m.M
	c = bI
	goto a
M:
	bM = m.G0
	J = bM - 16
	m.G0 = J
	bN = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bN != 19571784 {
		goto P
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[145]))
	bQ = Fn3702(m, bP, 16836346, 1)
	a = m.M
	if bQ != 0 {
		z = bO
		goto c
	}
P:
	y = Fn509(m, p)
	a = m.M
	if y != 0 {
		goto Q
	}
	z = 0
c:
	m.G0 = J + 16
	if z == 0 {
		c = V
		goto a
	}
	goto J
K:
	bH = *(*int32)(unsafe.Add(a, uint32(at+132)))
	au = base.B2i32(bH != 0)
	goto L
N:
	ax = aw + 1
	goto O
Q:
	bR = Fn1789(m, y, J+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto u
	}
	Fn2323(m, y)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if !(aA < 1) {
		bS = 0
		bT = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bT, 16866506)
		a = m.M
		z = bS
		goto c
	}
	if !(-1 < aA) {
		bU = 0
		bV = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bV, 16866737)
		a = m.M
		z = bU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = bR
	z = 1
	goto c
t:
	if x != 19619644 {
		aW = A
		j = x
		aX = Y
		aY = base.B2i32(f != 0)
		aZ = f
		goto q
	}
	if f == 0 {
		aa = A
		ab = Y
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b0 != 19637168 {
		goto R
	}
	aD = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&aD != 0 {
		goto S
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	aE = -1
T:
	if aE == 2 {
		goto U
	}
R:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, b5, 16802573)
	a = m.M
	c = b4
	goto a
U:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
	aF = l0 + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aG = 16
	aH = *(*int32)(unsafe.Add(a, uint32(f+aG)))
	b8 = m.G0
	B = b8 - aG
	m.G0 = B
	h = Fn546(m, aH, b7)
	a = m.M
	if h != 0 {
		goto V
	}
	K = 0
h:
	m.G0 = B + 16
	if K == 0 {
		c = Z
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aN = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cp = m.G0
	C = cp - 16
	m.G0 = C
	i = Fn546(m, aN, co)
	a = m.M
	if i != 0 {
		goto W
	}
	L = 0
i:
	m.G0 = C + 16
	if L != 0 {
		s = A
		ac = 19619644
		g = Y
		ad = f
		goto p
	}
	c = Z
	goto a
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aE = b3
	goto T
V:
	aI = 4
	aJ = h + aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+87))))
	if ca&aI == 0 {
		goto X
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cb == 2 {
		goto Y
	}
X:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	ce = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	cf = Fn2857(m, ce)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ch = Fn2857(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	ci = Fn4454(m, cd, 16826225, B)
	a = m.M
	q = cc
j:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		K = q
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		K = q
		goto h
	}
	Fn2323(m, h)
	a = m.M
	K = q
	goto h
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bj = Fn5426(m, cj)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bj
	if bj != -1 {
		goto Z
	}
	ck = Fn4469(m)
	a = m.M
	if ck != 0 {
		q = 0
		goto j
	}
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aK = Fn1790(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+200))) = aK
	if aK != -1 {
		goto aa
	}
	cm = Fn4469(m)
	a = m.M
	if cm != 0 {
		q = 0
		goto j
	}
aa:
	q = 1
	goto j
W:
	aO = 4
	aP = i + aO
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if cr&aO == 0 {
		goto ab
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cs == 2 {
		goto ac
	}
ab:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	cw = Fn2857(m, cv)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	cy = Fn2857(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	cz = Fn4454(m, cu, 16826225, C)
	a = m.M
	r = ct
k:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		L = r
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		L = r
		goto i
	}
	Fn2323(m, i)
	a = m.M
	L = r
	goto i
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bk = Fn5426(m, cA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+208))) = bk
	if bk != -1 {
		goto ad
	}
	cB = Fn4469(m)
	a = m.M
	if cB != 0 {
		r = 0
		goto k
	}
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aQ = Fn1790(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+216))) = aQ
	if aQ != -1 {
		goto ae
	}
	cD = Fn4469(m)
	a = m.M
	if cD != 0 {
		r = 0
		goto k
	}
ae:
	r = 1
	goto k
D:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	cJ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cK = Fn5430(m, cJ, b+224, b+172, 1000000000, a2)
	a = m.M
	if cK == -1 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cM = Fn5430(m, cL, b+176, b+168, 1000000000, 0)
	a = m.M
	if cM == -1 {
		goto g
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	cN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	cO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cO
	if aY != 0 {
		goto af
	}
	a3 = 19619644
ag:
	s = aW
	ac = j
	g = aX
	ad = a3
	goto p
B:
	cH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a1 = cH
	goto C
af:
	a3 = aZ
	goto ag
d:
	if g == -2 {
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cV != -1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16897023
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[7]))
		cY = Fn4454(m, cX, 16923435, b+16)
		a = m.M
		c = cW
		goto a
	}
ah:
	if s != 0 {
		goto ai
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if cZ&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16897023
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[7]))
		c2 = Fn4454(m, c1, 16845422, b+48)
		a = m.M
		c = c0
		goto a
	}
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if g == -2 {
		goto aj
	}
	a4 = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	c4 = 0
	a5 = b + 32
	c5 = m.G0
	a6 = 16
	ae = c5 - a6
	m.G0 = ae
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a5
	c7 = Fn5582(m, c6, 16897020, 16873795, a5)
	a = m.M
	m.G0 = ae + a6
	if c7 < 0 {
		c = c4
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, af)
	a = m.M
	if s != 0 {
		goto v
	}
	if g != -2 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c9 = m.G0
	k = c9 - 32
	m.G0 = k
	da = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if da != 0 {
		a7 = 0
		goto al
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dL
	db = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = db
	dM = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dM
	dc = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dc
	a7 = k
al:
	dd = Fn9253(m, -2, c8, a7, 1)
	a = m.M
	m.G0 = k + 32
	O = dd
l:
	if af != 0 {
		goto am
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a4 = -1
	goto ak
v:
	if s == 0 {
		goto an
	}
	if g == -2 {
		goto ao
	}
an:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	df = m.G0
	l = df - 32
	m.G0 = l
	dg = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if dg != 0 {
		a8 = 0
		goto ap
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dN
	dh = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dh
	dO = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dO
	di = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = di
	a8 = l
ap:
	dj = Fn9253(m, g, de, a8, base.B2i32(s == 0))
	a = m.M
	m.G0 = l + 32
	O = dj
	goto l
ao:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if dk&1 == 0 {
		goto aq
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dm != 0 {
		t = 0
		goto ar
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dn
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dQ
	do = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = do
	t = b + 224
ar:
	dp = m.G0
	d = dp - 64
	m.G0 = d
	if t != 0 {
		goto as
	}
	bl = 0
	N = 10
	T = bl
	U = bl
m:
	bb = Fn9203(m, dl, T, U, N)
	a = m.M
	if bb != 0 {
		e = bb
		goto b
	}
	bc = 0
at:
	m.G0 = d + 64
	O = bc
	goto l
aq:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = m.G0
	n = dt - 32
	m.G0 = n
	du = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if du != 0 {
		bd = 0
		goto au
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dR
	dv = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dv
	dS = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dS
	dw = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dw
	bd = n
au:
	dx = Fn9253(m, -2, ds, bd, 0)
	a = m.M
	m.G0 = n + 32
	O = dx
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[146])) = e
	bc = -1
	goto at
as:
	ai = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	switch ag + 2 {
	case 0:
		D = 0
		H = ai
		goto w
	case 1:
		goto av
	default:
	}
	u = 28
	if 999999999 < uint32(ag) {
		e = u
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(t)))
	if bm < 0 {
		e = u
		goto b
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a9
	R = 0
	Fn9587(m, d+32, bm, R, 1000000000, R, d+60)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aj = R - bn&1
	dq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if base.B2i32(aj^bn != R)|base.B2i32(dq != a9) != 0 {
		e = u
		goto b
	}
	if aj < 0 {
		e = u
		goto b
	}
	bo = 0
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	bq = bp + base.I64_extend_i32_u(ag)
	br = base.I64_extend_i32_u(base.B2i32(uint64(bq) < uint64(bp))) + aj
	bs = bo - br&1
	if bs^br != bo {
		e = u
		goto b
	}
	if bs < 0 {
		e = u
		goto b
	}
	D = 1
	H = bq
w:
	ah = *(*int32)(unsafe.Add(a, uint32(t)+24))
	switch ah + 2 {
	case 0:
		N = D
		T = H
		U = ai
		goto m
	case 1:
		goto aw
	default:
	}
	v = 28
	if 999999999 < uint32(ah) {
		e = v
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bt < 0 {
		e = v
		goto b
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba
	S = 0
	Fn9587(m, d, bt, S, 1000000000, S, d+28)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ak = S - bu&1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if base.B2i32(ak^bu != S)|base.B2i32(dr != ba) != 0 {
		e = v
		goto b
	}
	if ak < 0 {
		e = v
		goto b
	}
	bv = 0
	bw = *(*int64)(unsafe.Add(a, uint32(d)))
	bx = bw + base.I64_extend_i32_u(ah)
	by = base.I64_extend_i32_u(base.B2i32(uint64(bx) < uint64(bw))) + ak
	bz = bv - by&1
	if bz^by != bv {
		e = v
		goto b
	}
	if bz < 0 {
		e = v
		goto b
	}
	N = D | 4
	T = H
	U = bx
	goto m
av:
	D = 2
	H = 0
	goto w
aw:
	N = D | 8
	T = H
	U = ai
	goto m
ax:
	if -1 < O {
		c = 19619644
		goto a
	}
	be = 0
	dy = *(*int32)(unsafe.Add(a, _consts[147]))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dA = Fn4495(m, dy, dz, be)
	a = m.M
	c = be
	goto a
am:
	Fn5299(m, af)
	a = m.M
	goto ax
}
func Fn7603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, d, l, bP, Q, ae, af, n, aw, g, R, h, S, ax, T, ag int32
	var i, ay, ah, ai, o, az, aA, aj, z, aB, ak, U, aC, A, B, C int32
	var D, aD, aE, al, bQ, E, F, G, H, I, J, K, aF, aG, aH, bR int32
	var f, aI, aJ, bS, am, bT, an, aK, aL, bU, bV, aM, aN, ao, aO, aP int32
	var aQ, aR, aS, L, bW, aT, aU, ap, N, j, e, p, aV, aW, aX, q int32
	var bX, aY, aZ, a0, r, bY, a1, a2, a3, s, bZ, a4, a5, a6, t, b0 int32
	var a7, a8, a9, u, b1, ba, bb, bc, v, b2, bd, be, bf, c, bg, b3 int32
	var w, bh, b4, bi, bj, b5, bk, b6, b7, b8, b9, ca, x, bl, bm, aq int32
	var bn, bo, bp, bq, br, ar, bs, O, bt, bu, as, bv, bw, bx, by, bz int32
	var P, at, bA, bB, V, W, b, bC, bD, y int32
	var k, X, Y, bE, Z, bF, bG, au, bH, aa, ab, ac, bI, ad, bJ, bK float64
	var av, bL float64
	var bM, bN int64
	_ = ca
	bO = m.G0
	d = bO - 48
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ae = l1 + 16
	af = bP + l
i:
	n = 0
	aw = Fn4625(m, ae, l, l2, n, 19897352, n, 7, n, n, d)
	a = m.M
	if aw == n {
		y = n
		goto b
	}
	g = aw
	R = af
J:
	h = 0
	if R == h {
		E = h
		F = h
		G = h
		H = h
		I = h
		J = h
		K = h
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		ag = R
		goto j
	}
	ax = R + -1
	if ax != 0 {
		ag = ax
		goto j
	}
	T = 0
	A = T
	B = T
	C = T
	D = T
d:
	aD = 0
	E = A
	F = B
	G = S
	H = C
	I = D
	J = aD
	K = aD
f:
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	if aF != 0 {
		goto K
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	return y
I:
	Q = l1 + 16
	if Q == 0 {
		ae = Q
		af = l
		goto i
	}
	if 8 <= uint32(l) {
		ae = Q
		af = l
		goto i
	}
	g = Q
	R = l
	goto J
k:
	al = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if 1 < uint32(aE) {
		goto l
	}
	if al == 0 {
		goto l
	}
	E = o
	F = z
	G = S
	H = i
	I = U
	J = al
	K = 0
	goto f
j:
	i = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if i == 0 {
		ai = ag
		goto m
	}
	ay = ag + -1
	if ay != 0 {
		ai = ay
		goto m
	}
	ah = 0
	A = ah
	B = ah
	C = i
	D = ah
	goto d
m:
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o == 0 {
		aj = ai
		goto n
	}
	az = ai + -1
	if az != 0 {
		aj = az
		goto n
	}
	aA = 0
	A = o
	B = aA
	C = i
	D = aA
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if z == 0 {
		ak = aj
		goto o
	}
	aB = aj + -1
	if aB != 0 {
		ak = aB
		goto o
	}
	A = o
	B = z
	C = i
	D = 0
	goto d
o:
	U = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if U == 0 {
		aE = ak
		goto k
	}
	aC = ak + -1
	if aC != 0 {
		aE = aC
		goto k
	}
	A = o
	B = z
	C = i
	D = U
	goto d
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	E = o
	F = z
	G = S
	H = i
	I = U
	J = al
	K = bQ
	goto f
p:
	j = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if j != 0 {
		goto L
	}
	y = 0
	goto b
q:
	y = 0
	goto b
K:
	aG = d + 40
	aH = 0
	bR = m.G0
	f = bR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	aI = Fn5292(m, aF)
	a = m.M
	if aI == aH {
		goto e
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	bS = Fn1954(m, aI, 19707652, f+8)
	a = m.M
	if bS < aJ {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am == 0 {
		goto c
	}
	if am == 19619644 {
		goto c
	}
	bT = Fn3647(m, am, f+12)
	a = m.M
	if -1 < bT {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = aL
	if aL != 0 {
		goto e
	}
	Fn2323(m, an)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aR = -1
N:
	m.G0 = f + 16
	if aR < 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aS != 0 {
		N = aS
		goto p
	}
	L = Fn3310(m, 16897147)
	a = m.M
	if L != 0 {
		goto O
	}
	ap = 0
P:
	if ap != 0 {
		N = ap
		goto p
	}
	goto q
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aQ
	aR = base.B2i32(aQ != 0)
	goto N
M:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bU != 19619644 {
		goto g
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bV
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = aN
	if aN != 0 {
		goto g
	}
	Fn2323(m, 19619644)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP
	if aP != 0 {
		goto c
	}
	Fn2323(m, ao)
	a = m.M
	goto c
O:
	bW = Fn4799(m, L)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, L)
	a = m.M
r:
	ap = bW
	goto P
L:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	e = 0
	p = Fn1784(m, e)
	a = m.M
	if p == e {
		b = e
		goto a
	}
	if E != 0 {
		goto Q
	}
	q = p
R:
	if F != 0 {
		goto S
	}
	r = q
T:
	if H != 0 {
		goto U
	}
	s = r
V:
	if I != 0 {
		goto W
	}
	t = s
X:
	if J != 0 {
		goto Y
	}
	u = t
Z:
	if G != 0 {
		goto aa
	}
	v = u
ab:
	if K != 0 {
		goto ac
	}
	c = v
ad:
	k = *(*float64)(unsafe.Add(a, uint32(d)+40))
	if base.F64_ne(k, float64(0)) != 0 {
		goto ae
	}
	P = c
af:
	at = Fn7606(m, P, l0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		b = at
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		b = at
		goto a
	}
	V = P
	W = at
h:
	Fn2323(m, V)
	a = m.M
	b = W
a:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		y = b
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		y = b
		goto b
	}
	Fn2323(m, N)
	a = m.M
	y = b
	goto b
Q:
	aV = Fn7605(m, 16821643, p, E, 19674576, d+40)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto s
	}
	Fn2323(m, p)
	a = m.M
s:
	if aV == 0 {
		b = e
		goto a
	}
	q = aV
	goto R
S:
	bX = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aY = Fn7605(m, 16821767, q, F, bX, d+40)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2323(m, q)
	a = m.M
t:
	if aY == 0 {
		b = e
		goto a
	}
	r = aY
	goto T
U:
	bY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a1 = Fn7605(m, 16821813, r, H, bY, d+40)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto u
	}
	Fn2323(m, r)
	a = m.M
u:
	if a1 == 0 {
		b = e
		goto a
	}
	s = a1
	goto V
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	a4 = Fn7605(m, 16817295, s, I, bZ, d+40)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto v
	}
	Fn2323(m, s)
	a = m.M
v:
	if a4 == 0 {
		b = e
		goto a
	}
	t = a4
	goto X
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a7 = Fn7605(m, 16807337, t, J, b0, d+40)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto w
	}
	Fn2323(m, t)
	a = m.M
w:
	if a7 == 0 {
		b = e
		goto a
	}
	u = a7
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ba = Fn7605(m, 16801446, u, G, b1, d+40)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto x
	}
	Fn2323(m, u)
	a = m.M
x:
	if ba == 0 {
		b = e
		goto a
	}
	v = ba
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bd = Fn7605(m, 16813203, v, K, b2, d+40)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto y
	}
	Fn2323(m, v)
	a = m.M
y:
	if bd == 0 {
		b = e
		goto a
	}
	c = bd
	goto ad
ae:
	bM = base.I64_reinterpret_f64(k)
	bg = base.I32_wrap_i64(int64(uint64(bM)>>52)) & 2047
	if 1074 < uint32(bg) {
		bG = k
		goto z
	}
	if 1021 < uint32(bg) {
		goto ag
	}
	au = base.F64_mul(k, float64(0))
ah:
	if base.F64_ne(base.F64_abs(base.F64_sub(au, k)), float64(0.5)) != 0 {
		bL = au
		goto A
	}
	b3 = m.G0
	w = b3 - 16
	m.G0 = w
	bh = Fn540(m, c, 19674576, 52)
	a = m.M
	if bh != 19620436 {
		x = bh
		goto ai
	}
	b4 = 0
	bi = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[148])) = bj
	if bj != 0 {
		goto B
	}
	Fn2323(m, 19620436)
	a = m.M
B:
	b5 = *(*int32)(unsafe.Add(a, _consts[149]))
	bk = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+bk)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+bk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 17031053
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = Fn4454(m, b9, 17025835, w)
	a = m.M
	x = b4
ai:
	m.G0 = w + 16
	if x != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		b = e
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	aq = 0
	if bm == aq {
		V = c
		W = aq
		goto h
	}
	b = aq
	goto a
A:
	O = Fn1784(m, base.I32_trunc_sat_f64_s(bL))
	a = m.M
	if O != 0 {
		goto ak
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		b = e
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	as = 0
	if bu == as {
		V = c
		W = as
		goto h
	}
	b = as
	goto a
z:
	au = bG
	goto ah
ag:
	X = base.F64_abs(k)
	Y = base.F64_sub(base.F64_add(base.F64_add(X, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), X)
	if base.F64_gt(Y, float64(0.5)) == 0 {
		goto al
	}
	Z = base.F64_add(base.F64_add(X, Y), float64(-1))
C:
	if bM < 0 {
		goto am
	}
	bF = Z
an:
	bG = bF
	goto z
al:
	bE = base.F64_add(X, Y)
	if base.F64_le(Y, float64(-0.5)) == 0 {
		Z = bE
		goto C
	}
	Z = base.F64_add(bE, float64(1))
	goto C
am:
	bF = base.F64_neg(Z)
	goto an
aj:
	bn = Fn2345(m, x)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto D
	}
	Fn2323(m, x)
	a = m.M
D:
	if bn != -1 {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		b = e
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	ar = 0
	if br == ar {
		V = c
		W = ar
		goto h
	}
	b = ar
	goto a
ao:
	bH = base.F64_convert_i32_s(bn)
	aa = base.F64_mul(base.F64_add(k, bH), float64(0.5))
	bN = base.I64_reinterpret_f64(aa)
	bs = base.I32_wrap_i64(int64(uint64(bN)>>52)) & 2047
	if 1074 < uint32(bs) {
		bK = aa
		goto E
	}
	if 1021 < uint32(bs) {
		goto ap
	}
	av = base.F64_mul(aa, float64(0))
aq:
	bL = base.F64_sub(base.F64_add(av, av), bH)
	goto A
E:
	av = bK
	goto aq
ap:
	ab = base.F64_abs(aa)
	ac = base.F64_sub(base.F64_add(base.F64_add(ab, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), ab)
	if base.F64_gt(ac, float64(0.5)) == 0 {
		goto ar
	}
	ad = base.F64_add(base.F64_add(ab, ac), float64(-1))
F:
	if bN < 0 {
		goto as
	}
	bJ = ad
at:
	bK = bJ
	goto E
ar:
	bI = base.F64_add(ab, ac)
	if base.F64_le(ac, float64(-0.5)) == 0 {
		ad = bI
		goto F
	}
	ad = base.F64_add(bI, float64(1))
	goto F
as:
	bJ = base.F64_neg(ad)
	goto at
ak:
	bv = Fn547(m, c, O)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto G
	}
	Fn2323(m, O)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto H
	}
	Fn2323(m, c)
	a = m.M
H:
	if bv == 0 {
		b = e
		goto a
	}
	P = bv
	goto af
}
func Fn7696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, n, B, ag, C, D, ah, ai, aj, E, ak, bL, al, F, G, H int32
	var am, I, J, an, ao, ap, K, aq, bM, ar, L, N, as, at, bN, au int32
	var bO, bP, av, bQ, u, bR, bS, aw, ax, bT, O, v, ay, bU, g, az int32
	var d, aA, bV, aB, bW, bX, aC, bY, bZ, aD, aE, b0, b1, aF, b2, b3 int32
	var aG, aH, b, b4, b5, P, aI, b6, h, aJ, e, aK, b7, aL, b8, b9 int32
	var aM, ca, cb, aN, aO, cc, cd, aP, ce, cf, aQ, aR, c, aS, aT, aU int32
	var Q, cg, aV, aW, aX, aY, aZ, a0, ch, ci, a1, cj, ck, a2, cl, cm int32
	var a3, a4, a5, R, a6, a7, S, cn, T, U, w, x, a8, a9, ba, i int32
	var co, bb, y, cp, bc, o, cq, cr, p, cs, bd, z, V, ct, cu, cv int32
	var cw, be, q, cx, cy, r, bf, cz, cA, bg, cB, cC, bh, cD, cE, bi int32
	var W, cF, cG, cH, bj, cI, bk, bl, cJ, bm, bn, cK, cL, cM, cN, A int32
	var bo, bp, bq, br, X, s, bs, bt, bu, bv, bw, t, Y, cO, cP, cQ int32
	var cR, bx, cS, j, k, Z, by, bz, bA, bB, aa, bC, ab, ac, bD, bE int32
	var bF, ad, bG, cT, bH, ae, af, cU, l, bI, bJ, f int32
	_, _, _, _, _ = bZ, b3, cb, cf, cQ
	bK = m.G0
	n = bK - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 19900044 {
		goto y
	}
	ag = 19900044
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto z
	}
	D = B
A:
	if D != ag {
		goto B
	}
	G = 1
m:
	if G == 0 {
		goto h
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 19900044 {
		goto C
	}
	am = 19900044
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto D
	}
	J = H
E:
	if J != am {
		goto F
	}
	N = 1
n:
	if N == 0 {
		goto G
	}
C:
	as = 19619644
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if at == 0 {
		au = as
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	au = bN
H:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bO == 0 {
		av = as
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	av = bP
I:
	if au != av {
		goto J
	}
	bQ = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < u {
		i = bQ
		goto e
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = u + 1
	if u == 1073741823 {
		i = bR
		goto e
	}
	bS = 0
	aw = u + 2
	*(*int32)(unsafe.Add(a, _consts[10])) = aw
	ax = 19619644
	T = aw
	U = ax
	w = ax
	x = bS
K:
	if 1073741823 < T {
		goto o
	}
	a8 = T + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto o
	}
	Fn2323(m, U)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		i = x
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		i = x
		goto e
	}
	Fn2323(m, w)
	a = m.M
	i = x
e:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	y = co<<8 | bb
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	o = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[150])))
	if uint32(bc) < 3 {
		p = o
		goto f
	}
	if bb&3 != 0 {
		p = o
		goto f
	}
	cq = base.I32_rem_u_s(y, int32(100))
	if cq == 0 {
		goto L
	}
	p = o + 1
f:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	z = cs<<8 | bd
	V = y + -1
	ct = base.I32_div_s(V, int32(400))
	cu = base.I32_div_s(V, int32(-100))
	cv = base.I32_div_s(V, int32(4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	q = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[150])))
	if uint32(be) < 3 {
		r = q
		goto g
	}
	if bd&3 != 0 {
		r = q
		goto g
	}
	cx = base.I32_rem_u_s(z, int32(100))
	if cx == 0 {
		goto M
	}
	r = q + 1
g:
	bf = 18
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bf))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bf))))
	bg = 17
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bg))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	bh = 19
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bh))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	bi = (cz-cA)*60 + (cB-cC)*3600 + (cD - cE)
	W = z + -1
	cF = base.I32_div_s(W, int32(-4))
	cG = base.I32_div_s(W, int32(100))
	cH = base.I32_div_s(W, int32(-400))
	bj = 21
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bj))))
	bk = 8
	bl = 20
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bl))))
	bm = 16
	bn = 22
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bn))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bj))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bl))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bn))))
	A = cI<<(uint(bk)%32) | cJ<<(uint(bm)%32) | cK - (cL<<(uint(bk)%32) | cM<<(uint(bm)%32) | cN)
	if uint32(A) < 1000000 {
		X = A
		s = bi
		goto N
	}
	bo = 1000000
	bp = base.I32_div_s(A, bo)
	bq = bp*-1000000 + A
	br = bq >> 31
	X = br&bo + bq
	s = bp + bi + br
N:
	bs = cv + cp + cu + ct + p - cw + cF + cG + cH + (y-z)*365 - r
	if uint32(s) < 86400 {
		t = bs
		Y = s
		goto O
	}
	bt = 86400
	bu = base.I32_div_s(s, bt)
	bv = bu*-86400 + s
	bw = bv >> 31
	t = bu + bs + bw
	Y = bw&bt + bv
O:
	if uint32(t+999999999) < 1999999999 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 999999999
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = Fn4454(m, cP, 16935353, n)
	a = m.M
	f = cO
a:
	m.G0 = n + 16
	return f
h:
	bI = 19620436
	bJ = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < bJ {
		f = bI
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = bJ + 1
	f = bI
	goto a
i:
	G = F
	goto m
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aj < 1 {
		F = ai
		goto i
	}
	E = C + 16
	ak = aj
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL == ag {
		goto R
	}
	al = ak + -1
	if al == 0 {
		F = ai
		goto i
	}
	E = E + 4
	ak = al
	goto Q
S:
	F = 0
	goto i
B:
	ah = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ah != 0 {
		D = ah
		goto A
	}
	goto S
R:
	G = 1
	goto m
d:
	if l != 19620436 {
		f = l
		goto a
	}
	goto h
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 19897088 {
		goto T
	}
	bC = 19897088
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if ab != 0 {
		goto U
	}
	ac = aa
V:
	if ac != bC {
		goto W
	}
	af = 1
p:
	if af == 0 {
		goto h
	}
T:
	cU = Fn7591(m, l0, l1, -1)
	a = m.M
	l = cU
	goto d
j:
	N = L
	goto n
D:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ap < 1 {
		L = ao
		goto j
	}
	K = I + 16
	aq = ap
X:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if bM == am {
		goto Y
	}
	ar = aq + -1
	if ar == 0 {
		L = ao
		goto j
	}
	K = K + 4
	aq = ar
	goto X
Z:
	L = 0
	goto j
F:
	an = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if an != 0 {
		J = an
		goto E
	}
	goto Z
Y:
	N = 1
	goto n
J:
	if at != 0 {
		goto aa
	}
	O = 19619644
ab:
	v = 0
	ay = 16793667
	bU = m.G0
	g = bU - 48
	m.G0 = g
	az = 19619644
	if O == az {
		b = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l0
	d = Fn913(m, O, ay, 16963679, g+32)
	a = m.M
	if d != 19619644 {
		goto ac
	}
	b = d
b:
	m.G0 = g + 48
	if b == 0 {
		f = v
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if b4 != 0 {
		goto ad
	}
	P = 19619644
ae:
	aI = 16793667
	b6 = m.G0
	h = b6 - 48
	m.G0 = h
	aJ = 19619644
	if P == aJ {
		c = aJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	e = Fn913(m, P, aI, 16963679, h+32)
	a = m.M
	if e != 19619644 {
		goto af
	}
	c = e
c:
	m.G0 = h + 48
	if c != 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		f = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		f = v
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = v
	goto a
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	O = bT
	goto ab
ac:
	if d == 0 {
		b = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA == 19897088 {
		goto ah
	}
	bV = Fn2866(m, aA, 19897088)
	a = m.M
	if bV == 0 {
		goto ai
	}
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB != -1 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bW == 0 {
		goto ak
	}
	b = d
	goto b
q:
	Fn2323(m, d)
	a = m.M
	b = 0
	goto b
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b1
	aF = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	b3 = Fn4454(m, b2, 17024634, g+16)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		b = aF
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		b = aF
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	aC = 0
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	bZ = Fn4454(m, bY, 16958723, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		b = aC
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		goto q
	}
	b = aC
	goto b
aj:
	if uint32(aB+-1) <= 4294967293 {
		goto r
	}
	b = d
	goto b
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bX < 1 {
		goto r
	}
	b = d
	goto b
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	P = b5
	goto ae
ag:
	aU = 19619644
	if base.B2i32(b != aU)^base.B2i32(c == aU) != 0 {
		goto al
	}
	Q = 0
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cg, 16819634)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		f = Q
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		f = Q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = Q
	goto a
af:
	if e == 0 {
		c = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK == 19897088 {
		goto am
	}
	b7 = Fn2866(m, aK, 19897088)
	a = m.M
	if b7 == 0 {
		goto an
	}
am:
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL != -1 {
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if b8 == 0 {
		goto ap
	}
	c = e
	goto c
t:
	Fn2323(m, e)
	a = m.M
	c = 0
	goto c
an:
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cd
	aP = 0
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = Fn4454(m, ce, 17024634, h+16)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		c = aP
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		c = aP
		goto c
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	aM = 0
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	cb = Fn4454(m, ca, 16958723, h)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		c = aM
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO == 0 {
		goto t
	}
	c = aM
	goto c
ao:
	if uint32(aL+-1) <= 4294967293 {
		goto u
	}
	c = e
	goto c
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if b9 < 1 {
		goto u
	}
	c = e
	goto c
al:
	aZ = 0
	if b == c {
		S = aZ
		goto k
	}
	a0 = 12
	ch = *(*int32)(unsafe.Add(a, uint32(b+a0)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	if ch != ci {
		goto v
	}
	a1 = 16
	cj = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	if cj != ck {
		goto v
	}
	a2 = 20
	cl = *(*int32)(unsafe.Add(a, uint32(b+a2)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	if cl == cm {
		S = aZ
		goto k
	}
v:
	a3 = Fn7590(m, b, c)
	a = m.M
	if a3 != 0 {
		S = a3
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		goto w
	}
	Fn2323(m, b)
	a = m.M
w:
	R = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		f = R
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		f = R
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = R
	goto a
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	T = cn
	U = b
	w = c
	x = S
	goto K
L:
	cr = base.I32_rem_u_s(y, int32(400))
	if cr != 0 {
		p = o
		goto f
	}
	p = o + 1
	goto f
M:
	cy = base.I32_rem_u_s(z, int32(400))
	if cy != 0 {
		r = q
		goto g
	}
	r = q + 1
	goto g
P:
	if t|X|Y != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, _consts[151]))
	if cR == 19897088 {
		k = 19897396
		goto ar
	}
aq:
	bx = 0
	cS = *(*int32)(unsafe.Add(a, _consts[152]))
	j = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, 19897088, bx)
	a = m.M
	if j == bx {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+20))) = X
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(j+12))) = t
	*(*int32)(unsafe.Add(a, uint32(j+8))) = -1
	k = j
ar:
	if i == 0 {
		l = k
		goto d
	}
	Z = Fn7590(m, k, i)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto x
	}
	Fn2323(m, k)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		l = Z
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		l = Z
		goto d
	}
	Fn2323(m, i)
	a = m.M
	l = Z
	goto d
l:
	af = ae
	goto p
U:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bF < 1 {
		ae = bE
		goto l
	}
	ad = ab + 16
	bG = bF
as:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cT == bC {
		goto at
	}
	bH = bG + -1
	if bH == 0 {
		ae = bE
		goto l
	}
	ad = ad + 4
	bG = bH
	goto as
au:
	ae = 0
	goto l
W:
	bD = *(*int32)(unsafe.Add(a, uint32(ac+128)))
	if bD != 0 {
		ac = bD
		goto V
	}
	goto au
at:
	af = 1
	goto p
}
func Fn7711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var be, b, bf, bg, bh, n, bi, bj, bk, W, bl, bm, bn, bo, bp, r int32
	var H, X, bq, o, I, br, bs, Y, bt, bu, bv, Z, bw, aa, e, bx int32
	var by, ab, ac, ad, ae, af, ag, ah, s, ai, aj, bz, ak, J, al, bA int32
	var am, an, d, C, ao, bB, t, bC, bD, bE, bF, bG, bH, ap, aq, ar int32
	var as, at, au, bI, av, K, p, aw, ax, bJ, bK, bL, f, k, ay, bM int32
	var bN, az, bO, aA, bP, aB, l, aC, D, bQ, aD, E, aE, bR, aF, aG int32
	var bS, bT, c, g, bU, aH, aI, aJ, L, aK, aL, N, aM, O, bV, bW int32
	var aN, aO, aP, h, i, q, aQ, bX, bY, bZ, b0, b1, aR, b2, b3, F int32
	var aS, aT, aU, P, aV, aW, aX, Q, aY, b4, aZ, R, u, v, w, x int32
	var y, z, A, b5, a0, b6, S, B, b7, a1, a2, a3, G, a4, a5, a6 int32
	var a7, T, b8, a8, a9, ba, bb, b9, ca, U, bc, bd, V, j int32
	_, _, _, _, _ = bl, bo, bC, bL, ca
	be = m.G0
	b = be - 112
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&16 != 0 {
		goto t
	}
	bh = m.G0
	n = bh - 16
	m.G0 = n
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 != 19619644 {
		goto u
	}
	W = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(n))) = 16800189
	bl = Fn4454(m, bi, 16823403, n)
	a = m.M
	m.G0 = n + 16
	j = 0
b:
	m.G0 = b + 112
	return j
t:
	bm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&16 != 0 {
		goto w
	}
	bo = Fn4492(m)
	a = m.M
	r = -1
x:
	if r < 7 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if H&32 == 0 {
		goto y
	}
	if H&64 != 0 {
		goto z
	}
	X = 28
A:
	o = l1 + X
B:
	I = 7
	switch int32(uint32(H)>>2)&I + -1 {
	case 0:
		goto c
	case 1:
		goto C
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if br&-2048 == 55296 {
		e = I
		goto e
	}
	if r == 7 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if bs&-2048 != 55296 {
		goto D
	}
	e = 8
e:
	bx = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&16 != 0 {
		goto E
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	d = 0
l:
	if d == 0 {
		goto f
	}
	C = 84
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if bB&16 == 0 {
		goto F
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if t&32 != 0 {
		goto G
	}
F:
	bC = Fn4492(m)
	a = m.M
	p = -1
d:
	if p == 0 {
		f = d
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = Fn4454(m, bK, 16961908, b)
	a = m.M
	j = bJ
	goto b
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	W = bk
	goto v
g:
	k = Fn3380(m, f, b+108)
	a = m.M
	if k != 0 {
		goto H
	}
	ay = 0
	bM = *(*int32)(unsafe.Add(a, _consts[92]))
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if az == ay {
		aA = ay
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bO
I:
	bP = Fn4470(m, aA, bM)
	a = m.M
	if bP == 0 {
		goto h
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = Fn4454(m, b9, 16961908, b+16)
	a = m.M
h:
	U = 0
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		j = U
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		j = U
		goto b
	}
	V = U
n:
	Fn2323(m, f)
	a = m.M
	j = V
	goto b
w:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = bp
	goto x
y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = bq
	goto B
z:
	X = 20
	goto A
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		f = l1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
	f = l1
	goto g
C:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(o+14))))
	if bu&63488 == 55296 {
		e = I
		goto e
	}
	if r == 7 {
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(o+16))))
	if bv&63488 != 55296 {
		goto J
	}
	e = 8
	goto e
D:
	Y = 10
	if uint32(r) < uint32(Y) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o+40)))
	if bt&-2048 == 55296 {
		e = Y
		goto e
	}
	goto c
J:
	Z = 10
	if uint32(r) < uint32(Z) {
		goto c
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o+20))))
	if bw&63488 == 55296 {
		e = Z
		goto e
	}
	goto c
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ac&64 != 0 {
		ah = 127
		goto K
	}
	ad = 2
	ae = int32(uint32(ac)>>(uint(ad)%32)) & 7
	if ae == ad {
		goto L
	}
	af = 1114111
M:
	if ae == 1 {
		goto N
	}
	ag = af
O:
	ah = ag
K:
	s = Fn3297(m, ab, ah)
	a = m.M
	if s != 0 {
		goto P
	}
	d = 0
	goto l
L:
	af = 65535
	goto M
N:
	ag = 255
	goto O
P:
	ai = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if ai&32 == 0 {
		goto Q
	}
	if ai&64 != 0 {
		goto R
	}
	aj = 28
S:
	ak = s + aj
T:
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if J&32 == 0 {
		goto U
	}
	if J&64 != 0 {
		goto V
	}
	al = 28
W:
	am = l1 + al
X:
	an = int32(uint32(J)>>2) & 7 * ab
	if an == 0 {
		goto Y
	}
	base.MemoryCopy(m, ak, am, an)
Y:
	d = s
	goto l
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ak = bz
	goto T
R:
	aj = 20
	goto S
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	am = bA
	goto X
V:
	al = 20
	goto W
G:
	if e < 0 {
		goto Z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e < bD {
		goto aa
	}
Z:
	bE = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, bE, 16906276)
	a = m.M
	p = -1
	goto d
aa:
	if ao != 19646544 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF != 1 {
		goto i
	}
	if t&3 != 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == -1 {
		goto ab
	}
i:
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bH, 16927319)
	a = m.M
	p = -1
	goto d
ab:
	ap = t & 64
	if ap != 0 {
		au = 127
		goto ac
	}
	aq = 2
	ar = int32(uint32(t)>>(uint(aq)%32)) & 7
	if ar == aq {
		goto ad
	}
	as = 1114111
ae:
	if ar == 1 {
		goto af
	}
	at = as
ag:
	au = at
ac:
	if uint32(C) <= uint32(au) {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bI, 16906508)
	a = m.M
	p = -1
	goto d
ad:
	as = 65535
	goto ae
af:
	at = 255
	goto ag
ah:
	if ap != 0 {
		goto ai
	}
	av = 28
aj:
	K = d + av
	switch int32(uint32(t)>>2)&7 + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(K+e<<2))) = C
	p = 0
	goto d
ai:
	av = 20
	goto aj
al:
	*(*uint16)(unsafe.Add(a, uint32(K+e<<1))) = uint16(C)
	p = 0
	goto d
ak:
	*(*uint8)(unsafe.Add(a, uint32(K+e))) = uint8(C)
	p = 0
	goto d
H:
	aB = 7
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == aB {
		c = aB
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if aC == 45 {
		goto am
	}
	if aC != 87 {
		c = 8
		goto a
	}
	if uint32(l) < 8 {
		c = 7
		goto a
	}
	D = 7
an:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(k+D))))
	if uint32(bQ+-58) < 4294967286 {
		E = D
		goto ao
	}
	aD = D + 1
	if l != aD {
		D = aD
		goto an
	}
	E = l
ao:
	if uint32(E) < 9 {
		goto ap
	}
	aE = E&1 + 7
aq:
	c = aE
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bU = Fn7636(m, k, c, b+104, b+100, b+96)
	a = m.M
	if bU != 0 {
		goto m
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI <= c {
		aN = g
		aO = aH
		aP = aH
		goto ar
	}
	aJ = k + c
	L = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if -1 < L {
		N = 1
		goto as
	}
	if 4294967279 < uint32(L) {
		goto at
	}
	aK = 2
au:
	if L&-16 == -32 {
		goto av
	}
	aL = aK
aw:
	N = aL
as:
	aM = aI - (c + N)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	O = Fn7671(m, aJ+N, aM, b+92, b+88, b+84, b+80, b+76, b+72)
	a = m.M
	if O == -6 {
		goto h
	}
	if O < 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aN = bV
	aO = O
	aP = bW
ar:
	h = Fn7672(m, aO, aP, aN)
	a = m.M
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ != 24 {
		goto ax
	}
	if uint32(i+-1) < 12 {
		goto ay
	}
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = i
	v = q
	w = aQ
	x = bZ
	y = bY
	z = bX
	A = b0
j:
	if l0 != 19900044 {
		goto az
	}
	b5 = Fn7580(m, v, u, A, w, x, y, z, h, 0, 19900044)
	a = m.M
	G = b5
aA:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		j = G
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 == 0 {
		V = G
		goto n
	}
	j = G
	goto b
am:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	if bR != 87 {
		c = 10
		goto a
	}
	aF = 8
	if aF <= l {
		goto aB
	}
	c = -1
	goto a
ap:
	aE = E
	goto aq
aB:
	if l == 8 {
		c = aF
		goto a
	}
	aG = 8
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k+aG))))
	if bS != 45 {
		c = aG
		goto a
	}
	if l == 9 {
		c = -1
		goto a
	}
	if uint32(l) < 11 {
		goto aC
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(k+10))))
	if 4294967285 < uint32(bT+-58) {
		c = 8
		goto a
	}
aC:
	c = 10
	goto a
at:
	aK = 4
	goto au
av:
	aL = 3
	goto aw
k:
	T = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b8, 16981904)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		j = T
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		j = T
		goto b
	}
	V = T
	goto n
ay:
	if i != 2 {
		goto q
	}
	if q&3 != 0 {
		goto q
	}
	b1 = base.I32_rem_u_s(q, int32(400))
	aR = 29
	b2 = base.I32_rem_u_s(q, int32(100))
	if b2 != 0 {
		F = aR
		goto r
	}
	if b1 == 0 {
		F = aR
		goto r
	}
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[153])))
	F = b3
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if !(P <= F) {
		u = i
		v = q
		w = 24
		x = aU
		y = aT
		z = aS
		A = P
		goto j
	}
	if aU != 0 {
		goto k
	}
	if aT != 0 {
		goto k
	}
	if aS != 0 {
		goto k
	}
	aV = 1
	aW = 0
	aX = P + aV
	if !(F < aX) {
		Q = 0
		u = i
		v = q
		w = Q
		x = Q
		y = Q
		z = aW
		A = aX
		goto j
	}
	aY = 1
	b4 = base.B2i32(11 < uint32(i))
	if 11 < uint32(i) {
		goto aD
	}
	aZ = i + aY
aE:
	R = 0
	u = aZ
	v = q + b4
	w = R
	x = R
	y = R
	z = aW
	A = aV
	goto j
aD:
	aZ = aY
	goto aE
az:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = h
	*(*int32)(unsafe.Add(a, uint32(b+56))) = z
	*(*int32)(unsafe.Add(a, uint32(b+52))) = y
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	a0 = b + 32
	b6 = m.G0
	S = b6 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a0
	B = Fn5130(m, 16963165, a0)
	a = m.M
	if B != 0 {
		goto aF
	}
	a3 = 0
aG:
	m.G0 = S + 16
	G = a3
	goto aA
aF:
	b7 = Fn901(m, l0, B, 0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto s
	}
	Fn2323(m, B)
	a = m.M
s:
	a3 = b7
	goto aG
}
func Fn8093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, bj, b, Z, bk, bl, bm, s, aa, c, ab, bn, bo, bp, ac, J int32
	var ad, bq, t, ae, br, bs, bt, bu, bv, bw, af, ag, K, ah, L, ai int32
	var bx, by, bz, bA, aj, N, ak, al, am, an, ao, ap, u, O, aq, h int32
	var bB, v, w, bC, bD, p, bE, ar, x, as, at, n, bF, au, av, P int32
	var Q, aw, i, l, R, ax, bG, bH, ay, az, S, aA, aB, e, aC, aD int32
	var aE, bI, bJ, bK, bL, aF, bM, bN, T, aG, y, bO, bP, bQ, bR, aH int32
	var aI, bS, bT, f, z, aJ, bU, bV, bW, aK, bX, q, bY, aL, U, A int32
	var bZ, aM, b0, aN, V, B, b1, aO, C, b2, aP, j, k, aQ, b3, b4 int32
	var b5, b6, aR, aS, aT, D, aU, aV, aW, aX, E, b7, b8, aY, aZ, b9 int32
	var a0, a1, a2, W, ca, g, F, cb, cc, cd, r, a3, G, a4, a5, a6 int32
	var a7, o, H, a8, a9, I, ba, bb, bc, bd, X, be, d int32
	var bf, bg, bh, bi float64
	_, _, _, _, _ = bA, bE, bF, bN, b6
	Y = 0
	bj = m.G0
	b = bj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Z != 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	Fn4467(m, bl, 16905138)
	a = m.M
	d = -1
a:
	m.G0 = b + 144
	return d
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if bm == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	s = -1
	aa = 0
	c = Fn920(m, 19712992, b+92, -2147483647, aa)
	a = m.M
	if c == aa {
		d = s
		goto a
	}
	ab = 4
	bn = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if bo&ab != 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bp, 16890507)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = s
		goto a
	}
	J = -1
	ad = ac + J
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		d = J
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = J
	goto a
c:
	u = 0
	if l1 == u {
		O = u
		goto t
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l0+88)))
	bg = float64(1)
	if base.F64_gt(bf, bg) != 0 {
		goto u
	}
	bh = bg
v:
	O = base.I32_trunc_sat_f64_s(base.F64_mul(bh, base.F64_convert_i32_u(l1)))
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if O < aq {
		goto w
	}
	h = O
x:
	if 1029 < uint32(h+5) {
		goto y
	}
	i = h<<4 + 19674560
d:
	if i == 0 {
		o = u
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l != 0 {
		goto z
	}
	R = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R < bG {
		goto A
	}
	Fn4467(m, ax, 16798682)
	a = m.M
	e = R
e:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto n
	}
	Fn2323(m, i)
	a = m.M
n:
	if e == 0 {
		o = u
		goto m
	}
	aE = 0
	bI = Fn524(m, e, b+92, aE)
	a = m.M
	if bI == aE {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+54))))
	if bL != 0 {
		goto C
	}
	aF = 16932780
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = Fn4454(m, bM, 17023761, b+48)
	a = m.M
f:
	o = e
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto g
	}
	Fn2323(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto h
	}
	Fn2323(m, I)
	a = m.M
h:
	bc = -1
	if o == 0 {
		d = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		d = bc
		goto a
	}
	X = -1
	be = bd + X
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		d = X
		goto a
	}
	Fn2323(m, o)
	a = m.M
	d = X
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 140
	bq = m.G0
	t = bq - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 80
	ae = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&ae != 0 {
		goto E
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bu, 16900702)
	a = m.M
	af = bt
F:
	m.G0 = t + 16
	if af != 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = s
		goto a
	}
	K = -1
	ah = ag + K
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = K
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = K
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ai = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if bx&8 != 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = Fn4454(m, bz, 17023377, b+64)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = s
		goto a
	}
	N = -1
	ak = aj + N
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		d = N
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = N
	goto a
E:
	bv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bw = Fn4600(m, c, c+16, bv, 16890479, t+12, 0)
	a = m.M
	af = bw
	goto F
H:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
J:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
u:
	bh = bf
	goto v
w:
	h = aq
	goto x
y:
	if 2147483646 < uint32(h+1073741823) {
		goto K
	}
	bB = 0
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	if w == bB {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156]))) = bD + -1
	Fn2386(m, w)
	a = m.M
	x = w
M:
	as = h >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = h ^ as - as
	at = 8
	*(*int32)(unsafe.Add(a, uint32(x+at))) = int32(uint32(h)>>30)&2 | at
	i = x
	goto d
K:
	n = Fn2589(m, 20)
	a = m.M
	if n != 0 {
		goto N
	}
	bF = Fn4493(m)
	a = m.M
	i = 0
	goto d
L:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bE = Fn4493(m)
		a = m.M
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	ar = *(*int32)(unsafe.Add(a, _consts[154]))
	if 1073741823 < ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = ar + 1
O:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	x = p
	goto M
N:
	au = h >> 31
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	av = *(*int32)(unsafe.Add(a, _consts[154]))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = av + 1
P:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = int32(uint32(h)>>30)&2 | 16
	P = n + 12
	Q = h ^ au - au
Q:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q & 1073741823
	aw = int32(uint32(Q) >> 30)
	if aw != 0 {
		P = P + 4
		Q = aw
		goto Q
	}
	i = n
	goto d
z:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+54))))
	if bH != 0 {
		goto R
	}
	ay = 54352
S:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	S = Fn920(m, 19665168+ay, b+92, -2147483646, 0)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		e = S
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		e = S
		goto e
	}
	Fn2323(m, l)
	a = m.M
	e = S
	goto e
A:
	Fn4467(m, ax, 16930704)
	a = m.M
	e = R
	goto e
R:
	ay = 54380
	goto S
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = base.B2i32(T == 0)
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	if bO != bQ {
		goto U
	}
	bR = Fn8061(m, y, e, aG)
	a = m.M
	k = bR
V:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if b3&16 != 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	b6 = Fn4454(m, b5, 17023138, b)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	Fn519(m, b+92)
	a = m.M
	goto f
C:
	aF = 16983023
	goto D
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if T != 0 {
		goto X
	}
	aH = 19571608
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = b + 32
	bS = 0
	bT = m.G0
	f = bT - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if y == bS {
		goto Z
	}
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y | aK
	bX = Fn2368(m, z, f+12, 19709856, f+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if -1 < bX {
		goto aa
	}
	if q&1 != 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto o
	}
	Fn2323(m, q)
	a = m.M
o:
	U = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A&1 != 0 {
		j = U
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		j = U
		goto b
	}
	Fn2323(m, A)
	a = m.M
	j = U
b:
	m.G0 = f + 16
	k = j
	goto V
X:
	aH = 19571624
	goto Y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if aJ == 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bU != 0 {
		j = 0
		goto b
	}
ab:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, z, bW, 16896653)
	a = m.M
	j = bV
	goto b
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	aN = -2
	V = Fn922(m, z, b0&aN, q&aN, aI)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&1 != 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto p
	}
	Fn2323(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C&1 != 0 {
		j = V
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		j = V
		goto b
	}
	Fn2323(m, C)
	a = m.M
	j = V
	goto b
W:
	Fn519(m, b+92)
	a = m.M
	aT = l0 + 68
	D = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	if D == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	aW = 1
	aX = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aX < aW {
		goto ac
	}
	E = aW
	bi = base.F64_div(base.F64_convert_i32_s(T), base.F64_convert_i32_u(aX))
ad:
	*(*float64)(unsafe.Add(a, uint32(l0+88))) = bi
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if b7 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn815(m, b+88, e)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == aY {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	a0 = 16964269
	a1 = 16
	a2 = b + a1
	W = 0
	ca = m.G0
	g = ca - a1
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	F = Fn5126(m, a0, W)
	a = m.M
	if F < W {
		r = W
		goto k
	}
	if F != 0 {
		goto ae
	}
	r = 19619644
k:
	m.G0 = g + 16
	if r != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto f
ac:
	E = aG ^ 1
	bi = float64(0)
	goto ad
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		d = E
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		d = E
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = E
	goto a
af:
	a3 = l0 + 84
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	if G == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto l
	}
	Fn2323(m, G)
	a = m.M
l:
	goto q
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cb
	if F == 1 {
		cc = Fn5127(m, g+8, g+4)
		a = m.M
		r = cc
		goto k
	}
	cd = Fn5128(m, g+8, g+4, 0, F)
	a = m.M
	r = cd
	goto k
}
func Fn8797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, c, d, e, f, h, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, g, bF, a2, a3, bG, a4, a5, a6 int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, a7, b7, b8, b9, ca, cb int64
	var a8, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, a9, ba, bb, bc, i, j, bd int64
	var be, bf, k, bg, bh, bi, l, n, o, bj, cv, cw, cx, cy, af, ag int64
	var ah, b, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn, bo, ap, aq int64
	var ar, as, at, bp, bq, br, bs, bt, au, av, aw, ax, ay, bu, bv, bw int64
	var bx, by, az, aA, aB, aC, aD, bz, bA, bB, bC, bD, cz, bE int64
	aE = 48
	bH = *(*int64)(unsafe.Add(a, uint32(l0+aE)))
	aF = 56
	bI = *(*int64)(unsafe.Add(a, uint32(l0+aF)))
	aG = 64
	bJ = *(*int64)(unsafe.Add(a, uint32(l0+aG)))
	aH = 72
	bK = *(*int64)(unsafe.Add(a, uint32(l0+aH)))
	aI = 80
	bL = *(*int64)(unsafe.Add(a, uint32(l0+aI)))
	aJ = 88
	bM = *(*int64)(unsafe.Add(a, uint32(l0+aJ)))
	aK = 96
	bN = *(*int64)(unsafe.Add(a, uint32(l0+aK)))
	aL = 104
	bO = *(*int64)(unsafe.Add(a, uint32(l0+aL)))
	aM = 112
	bP = *(*int64)(unsafe.Add(a, uint32(l0+aM)))
	aN = 120
	bQ = *(*int64)(unsafe.Add(a, uint32(l0+aN)))
	aO = 128
	bR = *(*int64)(unsafe.Add(a, uint32(l0+aO)))
	aP = 136
	bS = *(*int64)(unsafe.Add(a, uint32(l0+aP)))
	aQ = 144
	bT = *(*int64)(unsafe.Add(a, uint32(l0+aQ)))
	aR = 152
	bU = *(*int64)(unsafe.Add(a, uint32(l0+aR)))
	aS = 160
	bV = *(*int64)(unsafe.Add(a, uint32(l0+aS)))
	aT = 168
	bW = *(*int64)(unsafe.Add(a, uint32(l0+aT)))
	aU = 176
	bX = *(*int64)(unsafe.Add(a, uint32(l0+aU)))
	aV = 184
	bY = *(*int64)(unsafe.Add(a, uint32(l0+aV)))
	aW = 192
	bZ = *(*int64)(unsafe.Add(a, uint32(l0+aW)))
	aX = 40
	b0 = *(*int64)(unsafe.Add(a, uint32(l0+aX)))
	aY = 32
	b1 = *(*int64)(unsafe.Add(a, uint32(l0+aY)))
	aZ = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(l0+aZ)))
	a0 = 16
	b3 = *(*int64)(unsafe.Add(a, uint32(l0+a0)))
	a1 = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(l0+a1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a7 = b5 ^ b6
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	c = l1 + a1
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ b7
	d = l1 + a0
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b3 ^ b8
	e = l1 + aZ
	b9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = b2 ^ b9
	f = l1 + aY
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b1 ^ ca
	h = l1 + aX
	cb = *(*int64)(unsafe.Add(a, uint32(h)))
	a8 = b0 ^ cb
	*(*int64)(unsafe.Add(a, uint32(h))) = a8
	p = l1 + aW
	cc = *(*int64)(unsafe.Add(a, uint32(p)))
	q = l1 + aV
	cd = *(*int64)(unsafe.Add(a, uint32(q)))
	r = l1 + aU
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	s = l1 + aT
	cf = *(*int64)(unsafe.Add(a, uint32(s)))
	t = l1 + aS
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	u = l1 + aR
	ch = *(*int64)(unsafe.Add(a, uint32(u)))
	v = l1 + aQ
	ci = *(*int64)(unsafe.Add(a, uint32(v)))
	w = l1 + aP
	cj = *(*int64)(unsafe.Add(a, uint32(w)))
	x = l1 + aO
	ck = *(*int64)(unsafe.Add(a, uint32(x)))
	y = l1 + aN
	cl = *(*int64)(unsafe.Add(a, uint32(y)))
	z = l1 + aM
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	A = l1 + aL
	cn = *(*int64)(unsafe.Add(a, uint32(A)))
	B = l1 + aK
	co = *(*int64)(unsafe.Add(a, uint32(B)))
	C = l1 + aJ
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	D = l1 + aI
	cq = *(*int64)(unsafe.Add(a, uint32(D)))
	E = l1 + aH
	cr = *(*int64)(unsafe.Add(a, uint32(E)))
	F = l1 + aG
	cs = *(*int64)(unsafe.Add(a, uint32(F)))
	G = l1 + aF
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	H = l1 + aE
	cu = *(*int64)(unsafe.Add(a, uint32(H)))
	J = bI ^ ct
	K = bJ ^ cs
	L = bK ^ cr
	N = bL ^ cq
	O = bM ^ cp
	P = bN ^ co
	Q = bO ^ cn
	R = bP ^ cm
	S = bQ ^ cl
	T = bR ^ ck
	U = bS ^ cj
	V = bT ^ ci
	W = bU ^ ch
	X = bV ^ cg
	Y = bW ^ cf
	Z = bX ^ ce
	aa = bY ^ cd
	ab = bZ ^ cc
	ac = a8
	ad = bH ^ cu
	ae = a7
	I = 0
	for {
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		ba = L ^ a9 ^ R ^ W ^ ab
		bb = *(*int64)(unsafe.Add(a, uint32(c)))
		bc = ad ^ bb ^ O ^ T ^ Y
		i = 1
		j = ba ^ base.I64_rotl(bc, i)
		*(*int64)(unsafe.Add(a, uint32(t))) = j ^ X
		*(*int64)(unsafe.Add(a, uint32(y))) = j ^ S
		*(*int64)(unsafe.Add(a, uint32(D))) = j ^ N
		*(*int64)(unsafe.Add(a, uint32(h))) = j ^ ac
		*(*int64)(unsafe.Add(a, uint32(l1))) = j ^ ae
		bd = *(*int64)(unsafe.Add(a, uint32(d)))
		be = J ^ bd ^ P ^ U ^ Z
		bf = ac ^ ae ^ N ^ S ^ X
		k = base.I64_rotl(be, i) ^ bf
		*(*int64)(unsafe.Add(a, uint32(s))) = k ^ Y
		*(*int64)(unsafe.Add(a, uint32(x))) = k ^ T
		*(*int64)(unsafe.Add(a, uint32(C))) = k ^ O
		*(*int64)(unsafe.Add(a, uint32(H))) = k ^ ad
		bg = k ^ bb
		*(*int64)(unsafe.Add(a, uint32(c))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(e)))
		bi = K ^ bh ^ Q ^ V ^ aa
		l = base.I64_rotl(bi, i) ^ bc
		*(*int64)(unsafe.Add(a, uint32(r))) = l ^ Z
		*(*int64)(unsafe.Add(a, uint32(w))) = l ^ U
		*(*int64)(unsafe.Add(a, uint32(B))) = l ^ P
		*(*int64)(unsafe.Add(a, uint32(G))) = l ^ J
		*(*int64)(unsafe.Add(a, uint32(d))) = l ^ bd
		n = base.I64_rotl(ba, i) ^ be
		*(*int64)(unsafe.Add(a, uint32(q))) = n ^ aa
		*(*int64)(unsafe.Add(a, uint32(v))) = n ^ V
		*(*int64)(unsafe.Add(a, uint32(A))) = n ^ Q
		*(*int64)(unsafe.Add(a, uint32(F))) = n ^ K
		*(*int64)(unsafe.Add(a, uint32(e))) = n ^ bh
		o = bi ^ base.I64_rotl(bf, i)
		*(*int64)(unsafe.Add(a, uint32(f))) = a9 ^ o
		*(*int64)(unsafe.Add(a, uint32(E))) = o ^ L
		*(*int64)(unsafe.Add(a, uint32(z))) = o ^ R
		*(*int64)(unsafe.Add(a, uint32(u))) = o ^ W
		*(*int64)(unsafe.Add(a, uint32(p))) = ab ^ o
		g = -96
		bj = bg
		for {
			bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
			a2 = 3
			a3 = l1 + bF<<(uint(a2)%32)
			cv = *(*int64)(unsafe.Add(a, uint32(a3)))
			cw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			*(*int64)(unsafe.Add(a, uint32(a3))) = base.I64_rotl(bj, cw)
			bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
			a4 = l1 + bG<<(uint(a2)%32)
			cx = *(*int64)(unsafe.Add(a, uint32(a4)))
			cy = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
			*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_rotl(cv, cy)
			a5 = g + 8
			if a5 != 0 {
				g = a5
				bj = cx
				continue
			}
			break
			break
		}
		af = *(*int64)(unsafe.Add(a, uint32(f)))
		ag = *(*int64)(unsafe.Add(a, uint32(c)))
		ah = *(*int64)(unsafe.Add(a, uint32(l1)))
		b = -1
		*(*int64)(unsafe.Add(a, uint32(f))) = af ^ ag&(ah^b)
		ai = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ah&(af^b) ^ ai
		aj = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = af&(ai^b) ^ aj
		*(*int64)(unsafe.Add(a, uint32(c))) = ag ^ ai&(aj^b)
		ak = *(*int64)(unsafe.Add(a, uint32(G)))
		al = *(*int64)(unsafe.Add(a, uint32(H)))
		am = *(*int64)(unsafe.Add(a, uint32(h)))
		bk = ak&(al^b) ^ am
		*(*int64)(unsafe.Add(a, uint32(h))) = bk
		an = *(*int64)(unsafe.Add(a, uint32(F)))
		bl = al ^ an&(ak^b)
		*(*int64)(unsafe.Add(a, uint32(H))) = bl
		ao = *(*int64)(unsafe.Add(a, uint32(E)))
		bm = ak ^ ao&(an^b)
		*(*int64)(unsafe.Add(a, uint32(G))) = bm
		bn = an ^ am&(ao^b)
		*(*int64)(unsafe.Add(a, uint32(F))) = bn
		bo = ao ^ al&(am^b)
		*(*int64)(unsafe.Add(a, uint32(E))) = bo
		ap = *(*int64)(unsafe.Add(a, uint32(B)))
		aq = *(*int64)(unsafe.Add(a, uint32(A)))
		ar = *(*int64)(unsafe.Add(a, uint32(z)))
		as = *(*int64)(unsafe.Add(a, uint32(C)))
		at = *(*int64)(unsafe.Add(a, uint32(D)))
		bp = ar ^ as&(at^b)
		*(*int64)(unsafe.Add(a, uint32(z))) = bp
		bq = aq ^ at&(ar^b)
		*(*int64)(unsafe.Add(a, uint32(A))) = bq
		br = ap ^ ar&(aq^b)
		*(*int64)(unsafe.Add(a, uint32(B))) = br
		bs = as ^ aq&(ap^b)
		*(*int64)(unsafe.Add(a, uint32(C))) = bs
		bt = at ^ ap&(as^b)
		*(*int64)(unsafe.Add(a, uint32(D))) = bt
		au = *(*int64)(unsafe.Add(a, uint32(w)))
		av = *(*int64)(unsafe.Add(a, uint32(v)))
		aw = *(*int64)(unsafe.Add(a, uint32(u)))
		ax = *(*int64)(unsafe.Add(a, uint32(x)))
		ay = *(*int64)(unsafe.Add(a, uint32(y)))
		bu = aw ^ ax&(ay^b)
		*(*int64)(unsafe.Add(a, uint32(u))) = bu
		bv = av ^ ay&(aw^b)
		*(*int64)(unsafe.Add(a, uint32(v))) = bv
		bw = au ^ aw&(av^b)
		*(*int64)(unsafe.Add(a, uint32(w))) = bw
		bx = ax ^ av&(au^b)
		*(*int64)(unsafe.Add(a, uint32(x))) = bx
		by = ay ^ au&(ax^b)
		*(*int64)(unsafe.Add(a, uint32(y))) = by
		az = *(*int64)(unsafe.Add(a, uint32(r)))
		aA = *(*int64)(unsafe.Add(a, uint32(q)))
		aB = *(*int64)(unsafe.Add(a, uint32(p)))
		aC = *(*int64)(unsafe.Add(a, uint32(s)))
		aD = *(*int64)(unsafe.Add(a, uint32(t)))
		bz = aB ^ aC&(aD^b)
		*(*int64)(unsafe.Add(a, uint32(p))) = bz
		bA = aA ^ aD&(aB^b)
		*(*int64)(unsafe.Add(a, uint32(q))) = bA
		bB = az ^ aB&(aA^b)
		*(*int64)(unsafe.Add(a, uint32(r))) = bB
		bC = aC ^ aA&(az^b)
		*(*int64)(unsafe.Add(a, uint32(s))) = bC
		bD = aD ^ az&(aC^b)
		*(*int64)(unsafe.Add(a, uint32(t))) = bD
		cz = *(*int64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[157])))
		bE = ah ^ (aj&(ag^b) ^ cz)
		*(*int64)(unsafe.Add(a, uint32(l1))) = bE
		a6 = I + 1
		if a6 != 24 {
			J = bm
			K = bn
			L = bo
			N = bt
			O = bs
			P = br
			Q = bq
			R = bp
			S = by
			T = bx
			U = bw
			V = bv
			W = bu
			X = bD
			Y = bC
			Z = bB
			aa = bA
			ab = bz
			ac = bk
			ad = bl
			ae = bE
			I = a6
			continue
		}
		break
		break
	}
	return
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bs, c, aK, aL, aM, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, aN int32
	var aO, O, g, bt, aP, aQ, bu, aR, aS, aT, aU, P int32
	var e, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, aV, aW, aX, aY, h int64
	var i, aZ, a0, a1, j, a2, a3, a4, k, l, n, a5, bQ, bR, bS, bT int64
	var al, am, an, b, ao, ap, a6, aq, ar, as, a7, at, a8, au, a9, ba int64
	var bb, av, aw, ax, ay, az, bc, bd, be, bf, bg, aA, aB, aC, aD, aE int64
	var bh, bi, bj, bk, bl, aF, aG, aH, aI, aJ, bm, bn, bo, bp, bq, bU int64
	var br, f int64
	bs = m.G0
	c = bs - 768
	m.G0 = c
	if uint32(l2) < uint32(l1) {
	} else {
		aK = base.I32_div_u_s(l2, l1)
		aL = 1
		if uint32(aL) < uint32(aK) {
			aM = aK
		} else {
			aM = aL
		}
		d = c + 456
		o = l0 + 192
		p = l0 + 152
		q = l0 + 112
		r = l0 + 72
		s = l0 + 184
		t = l0 + 144
		u = l0 + 104
		v = l0 + 64
		w = l0 + 176
		x = l0 + 136
		y = l0 + 96
		z = l0 + 56
		A = l0 + 168
		B = l0 + 128
		C = l0 + 88
		D = l0 + 48
		E = l0 + 160
		F = l0 + 120
		G = l0 + 80
		H = l0 + 40
		I = l0 + 32
		J = l0 + 8
		K = l0 + 16
		L = l0 + 24
		N = 0
		for {
			e = 0
			*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
			*(*int64)(unsafe.Add(a, uint32(d))) = e
			aN = 256
			aO = c + aN
			base.MemoryCopy(m, aO, l0, int32(200))
			base.MemoryCopy(m, c+512, aO, aN)
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, l3+N*l1, c+512, l1)
			}
			bv = *(*int64)(unsafe.Add(a, uint32(o)))
			bw = *(*int64)(unsafe.Add(a, uint32(p)))
			bx = *(*int64)(unsafe.Add(a, uint32(q)))
			by = *(*int64)(unsafe.Add(a, uint32(r)))
			bz = *(*int64)(unsafe.Add(a, uint32(s)))
			bA = *(*int64)(unsafe.Add(a, uint32(t)))
			bB = *(*int64)(unsafe.Add(a, uint32(u)))
			bC = *(*int64)(unsafe.Add(a, uint32(v)))
			bD = *(*int64)(unsafe.Add(a, uint32(w)))
			bE = *(*int64)(unsafe.Add(a, uint32(x)))
			bF = *(*int64)(unsafe.Add(a, uint32(y)))
			bG = *(*int64)(unsafe.Add(a, uint32(z)))
			bH = *(*int64)(unsafe.Add(a, uint32(A)))
			bI = *(*int64)(unsafe.Add(a, uint32(B)))
			bJ = *(*int64)(unsafe.Add(a, uint32(C)))
			bK = *(*int64)(unsafe.Add(a, uint32(D)))
			bL = *(*int64)(unsafe.Add(a, uint32(E)))
			bM = *(*int64)(unsafe.Add(a, uint32(F)))
			bN = *(*int64)(unsafe.Add(a, uint32(G)))
			bO = *(*int64)(unsafe.Add(a, uint32(H)))
			bP = *(*int64)(unsafe.Add(a, uint32(l0)))
			Q = bv
			R = bw
			S = bx
			T = by
			U = bz
			V = bA
			W = bB
			X = bC
			Y = bD
			Z = bE
			aa = bF
			ab = bG
			ac = bH
			ad = bI
			ae = bJ
			af = bK
			ag = bL
			ah = bM
			ai = bN
			aj = bO
			ak = bP
			O = 0
			for {
				aV = *(*int64)(unsafe.Add(a, uint32(I)))
				aW = T ^ aV ^ S ^ R ^ Q
				aX = *(*int64)(unsafe.Add(a, uint32(J)))
				aY = af ^ aX ^ ae ^ ad ^ ac
				h = 1
				i = aW ^ base.I64_rotl(aY, h)
				*(*int64)(unsafe.Add(a, uint32(E))) = i ^ ag
				*(*int64)(unsafe.Add(a, uint32(F))) = i ^ ah
				*(*int64)(unsafe.Add(a, uint32(G))) = i ^ ai
				*(*int64)(unsafe.Add(a, uint32(H))) = i ^ aj
				*(*int64)(unsafe.Add(a, uint32(l0))) = i ^ ak
				aZ = *(*int64)(unsafe.Add(a, uint32(K)))
				a0 = ab ^ aZ ^ aa ^ Z ^ Y
				a1 = aj ^ ak ^ ai ^ ah ^ ag
				j = base.I64_rotl(a0, h) ^ a1
				*(*int64)(unsafe.Add(a, uint32(A))) = j ^ ac
				*(*int64)(unsafe.Add(a, uint32(B))) = j ^ ad
				*(*int64)(unsafe.Add(a, uint32(C))) = j ^ ae
				*(*int64)(unsafe.Add(a, uint32(D))) = j ^ af
				a2 = j ^ aX
				*(*int64)(unsafe.Add(a, uint32(J))) = a2
				a3 = *(*int64)(unsafe.Add(a, uint32(L)))
				a4 = X ^ a3 ^ W ^ V ^ U
				k = base.I64_rotl(a4, h) ^ aY
				*(*int64)(unsafe.Add(a, uint32(w))) = k ^ Y
				*(*int64)(unsafe.Add(a, uint32(x))) = k ^ Z
				*(*int64)(unsafe.Add(a, uint32(y))) = k ^ aa
				*(*int64)(unsafe.Add(a, uint32(z))) = k ^ ab
				*(*int64)(unsafe.Add(a, uint32(K))) = k ^ aZ
				l = base.I64_rotl(aW, h) ^ a0
				*(*int64)(unsafe.Add(a, uint32(s))) = l ^ U
				*(*int64)(unsafe.Add(a, uint32(t))) = l ^ V
				*(*int64)(unsafe.Add(a, uint32(u))) = l ^ W
				*(*int64)(unsafe.Add(a, uint32(v))) = l ^ X
				*(*int64)(unsafe.Add(a, uint32(L))) = l ^ a3
				n = a4 ^ base.I64_rotl(a1, h)
				*(*int64)(unsafe.Add(a, uint32(I))) = aV ^ n
				*(*int64)(unsafe.Add(a, uint32(r))) = n ^ T
				*(*int64)(unsafe.Add(a, uint32(q))) = n ^ S
				*(*int64)(unsafe.Add(a, uint32(p))) = n ^ R
				*(*int64)(unsafe.Add(a, uint32(o))) = Q ^ n
				g = -96
				a5 = a2
				for {
					bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
					aP = 3
					aQ = l0 + bt<<(uint(aP)%32)
					bQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
					bR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
					*(*int64)(unsafe.Add(a, uint32(aQ))) = base.I64_rotl(a5, bR)
					bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
					aR = l0 + bu<<(uint(aP)%32)
					bS = *(*int64)(unsafe.Add(a, uint32(aR)))
					bT = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
					*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_rotl(bQ, bT)
					aS = g + 8
					if aS != 0 {
						g = aS
						a5 = bS
						continue
					}
					break
					break
				}
				al = *(*int64)(unsafe.Add(a, uint32(I)))
				am = *(*int64)(unsafe.Add(a, uint32(J)))
				an = *(*int64)(unsafe.Add(a, uint32(l0)))
				b = -1
				*(*int64)(unsafe.Add(a, uint32(I))) = al ^ am&(an^b)
				ao = *(*int64)(unsafe.Add(a, uint32(L)))
				*(*int64)(unsafe.Add(a, uint32(L))) = an&(al^b) ^ ao
				ap = *(*int64)(unsafe.Add(a, uint32(K)))
				*(*int64)(unsafe.Add(a, uint32(K))) = al&(ao^b) ^ ap
				*(*int64)(unsafe.Add(a, uint32(J))) = am ^ ao&(ap^b)
				a6 = an ^ ap&(am^b)
				*(*int64)(unsafe.Add(a, uint32(l0))) = a6
				aq = *(*int64)(unsafe.Add(a, uint32(z)))
				ar = *(*int64)(unsafe.Add(a, uint32(D)))
				as = *(*int64)(unsafe.Add(a, uint32(H)))
				a7 = aq&(ar^b) ^ as
				*(*int64)(unsafe.Add(a, uint32(H))) = a7
				at = *(*int64)(unsafe.Add(a, uint32(v)))
				a8 = ar ^ at&(aq^b)
				*(*int64)(unsafe.Add(a, uint32(D))) = a8
				au = *(*int64)(unsafe.Add(a, uint32(r)))
				a9 = aq ^ au&(at^b)
				*(*int64)(unsafe.Add(a, uint32(z))) = a9
				ba = at ^ as&(au^b)
				*(*int64)(unsafe.Add(a, uint32(v))) = ba
				bb = au ^ ar&(as^b)
				*(*int64)(unsafe.Add(a, uint32(r))) = bb
				av = *(*int64)(unsafe.Add(a, uint32(y)))
				aw = *(*int64)(unsafe.Add(a, uint32(u)))
				ax = *(*int64)(unsafe.Add(a, uint32(q)))
				ay = *(*int64)(unsafe.Add(a, uint32(C)))
				az = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = ax ^ ay&(az^b)
				*(*int64)(unsafe.Add(a, uint32(q))) = bc
				bd = aw ^ az&(ax^b)
				*(*int64)(unsafe.Add(a, uint32(u))) = bd
				be = av ^ ax&(aw^b)
				*(*int64)(unsafe.Add(a, uint32(y))) = be
				bf = ay ^ aw&(av^b)
				*(*int64)(unsafe.Add(a, uint32(C))) = bf
				bg = az ^ av&(ay^b)
				*(*int64)(unsafe.Add(a, uint32(G))) = bg
				aA = *(*int64)(unsafe.Add(a, uint32(x)))
				aB = *(*int64)(unsafe.Add(a, uint32(t)))
				aC = *(*int64)(unsafe.Add(a, uint32(p)))
				aD = *(*int64)(unsafe.Add(a, uint32(B)))
				aE = *(*int64)(unsafe.Add(a, uint32(F)))
				bh = aC ^ aD&(aE^b)
				*(*int64)(unsafe.Add(a, uint32(p))) = bh
				bi = aB ^ aE&(aC^b)
				*(*int64)(unsafe.Add(a, uint32(t))) = bi
				bj = aA ^ aC&(aB^b)
				*(*int64)(unsafe.Add(a, uint32(x))) = bj
				bk = aD ^ aB&(aA^b)
				*(*int64)(unsafe.Add(a, uint32(B))) = bk
				bl = aE ^ aA&(aD^b)
				*(*int64)(unsafe.Add(a, uint32(F))) = bl
				aF = *(*int64)(unsafe.Add(a, uint32(w)))
				aG = *(*int64)(unsafe.Add(a, uint32(s)))
				aH = *(*int64)(unsafe.Add(a, uint32(o)))
				aI = *(*int64)(unsafe.Add(a, uint32(A)))
				aJ = *(*int64)(unsafe.Add(a, uint32(E)))
				bm = aH ^ aI&(aJ^b)
				*(*int64)(unsafe.Add(a, uint32(o))) = bm
				bn = aG ^ aJ&(aH^b)
				*(*int64)(unsafe.Add(a, uint32(s))) = bn
				bo = aF ^ aH&(aG^b)
				*(*int64)(unsafe.Add(a, uint32(w))) = bo
				bp = aI ^ aG&(aF^b)
				*(*int64)(unsafe.Add(a, uint32(A))) = bp
				bq = aJ ^ aF&(aI^b)
				*(*int64)(unsafe.Add(a, uint32(E))) = bq
				bU = *(*int64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[157])))
				br = bU ^ a6
				*(*int64)(unsafe.Add(a, uint32(l0))) = br
				aT = O + 1
				if aT != 24 {
					Q = bm
					R = bh
					S = bc
					T = bb
					U = bn
					V = bi
					W = bd
					X = ba
					Y = bo
					Z = bj
					aa = be
					ab = a9
					ac = bp
					ad = bk
					ae = bf
					af = a8
					ag = bq
					ah = bl
					ai = bg
					aj = a7
					ak = br
					O = aT
					continue
				}
				break
				break
			}
			aU = N + 1
			if aU != aM {
				N = aU
				continue
			}
			break
			break
		}
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = f
	base.MemoryCopy(m, c, l0, int32(200))
	P = base.I32_rem_u_s(l2, l1)
	if P == 0 {
	} else {
		base.MemoryCopy(m, l3+l2-P, c, P)
	}
	m.G0 = c + 768
	return
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, c, d, e, f, h, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, g, bF, a2, a3, bG, a4, a5, a6 int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, a7, b7, b8, b9, ca, cb int64
	var a8, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, a9, ba, bb, bc, i, j, bd int64
	var be, bf, k, bg, bh, bi, l, n, o, bj, cv, cw, cx, cy, af, ag int64
	var ah, b, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn, bo, ap, aq int64
	var ar, as, at, bp, bq, br, bs, bt, au, av, aw, ax, ay, bu, bv, bw int64
	var bx, by, az, aA, aB, aC, aD, bz, bA, bB, bC, bD, cz, bE int64
	aE = 48
	bH = *(*int64)(unsafe.Add(a, uint32(l1+aE)))
	aF = 56
	bI = *(*int64)(unsafe.Add(a, uint32(l1+aF)))
	aG = 64
	bJ = *(*int64)(unsafe.Add(a, uint32(l1+aG)))
	aH = 72
	bK = *(*int64)(unsafe.Add(a, uint32(l1+aH)))
	aI = 80
	bL = *(*int64)(unsafe.Add(a, uint32(l1+aI)))
	aJ = 88
	bM = *(*int64)(unsafe.Add(a, uint32(l1+aJ)))
	aK = 96
	bN = *(*int64)(unsafe.Add(a, uint32(l1+aK)))
	aL = 104
	bO = *(*int64)(unsafe.Add(a, uint32(l1+aL)))
	aM = 112
	bP = *(*int64)(unsafe.Add(a, uint32(l1+aM)))
	aN = 120
	bQ = *(*int64)(unsafe.Add(a, uint32(l1+aN)))
	aO = 128
	bR = *(*int64)(unsafe.Add(a, uint32(l1+aO)))
	aP = 136
	bS = *(*int64)(unsafe.Add(a, uint32(l1+aP)))
	aQ = 144
	bT = *(*int64)(unsafe.Add(a, uint32(l1+aQ)))
	aR = 152
	bU = *(*int64)(unsafe.Add(a, uint32(l1+aR)))
	aS = 160
	bV = *(*int64)(unsafe.Add(a, uint32(l1+aS)))
	aT = 168
	bW = *(*int64)(unsafe.Add(a, uint32(l1+aT)))
	aU = 176
	bX = *(*int64)(unsafe.Add(a, uint32(l1+aU)))
	aV = 184
	bY = *(*int64)(unsafe.Add(a, uint32(l1+aV)))
	aW = 192
	bZ = *(*int64)(unsafe.Add(a, uint32(l1+aW)))
	aX = 40
	b0 = *(*int64)(unsafe.Add(a, uint32(l1+aX)))
	aY = 32
	b1 = *(*int64)(unsafe.Add(a, uint32(l1+aY)))
	aZ = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(l1+aZ)))
	a0 = 16
	b3 = *(*int64)(unsafe.Add(a, uint32(l1+a0)))
	a1 = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(l1+a1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a7 = b5 ^ b6
	*(*int64)(unsafe.Add(a, uint32(l2))) = a7
	c = l2 + a1
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ b7
	d = l2 + a0
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b3 ^ b8
	e = l2 + aZ
	b9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = b2 ^ b9
	f = l2 + aY
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b1 ^ ca
	h = l2 + aX
	cb = *(*int64)(unsafe.Add(a, uint32(h)))
	a8 = b0 ^ cb
	*(*int64)(unsafe.Add(a, uint32(h))) = a8
	p = l2 + aW
	cc = *(*int64)(unsafe.Add(a, uint32(p)))
	q = l2 + aV
	cd = *(*int64)(unsafe.Add(a, uint32(q)))
	r = l2 + aU
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	s = l2 + aT
	cf = *(*int64)(unsafe.Add(a, uint32(s)))
	t = l2 + aS
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	u = l2 + aR
	ch = *(*int64)(unsafe.Add(a, uint32(u)))
	v = l2 + aQ
	ci = *(*int64)(unsafe.Add(a, uint32(v)))
	w = l2 + aP
	cj = *(*int64)(unsafe.Add(a, uint32(w)))
	x = l2 + aO
	ck = *(*int64)(unsafe.Add(a, uint32(x)))
	y = l2 + aN
	cl = *(*int64)(unsafe.Add(a, uint32(y)))
	z = l2 + aM
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	A = l2 + aL
	cn = *(*int64)(unsafe.Add(a, uint32(A)))
	B = l2 + aK
	co = *(*int64)(unsafe.Add(a, uint32(B)))
	C = l2 + aJ
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	D = l2 + aI
	cq = *(*int64)(unsafe.Add(a, uint32(D)))
	E = l2 + aH
	cr = *(*int64)(unsafe.Add(a, uint32(E)))
	F = l2 + aG
	cs = *(*int64)(unsafe.Add(a, uint32(F)))
	G = l2 + aF
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	H = l2 + aE
	cu = *(*int64)(unsafe.Add(a, uint32(H)))
	J = bI ^ ct
	K = bJ ^ cs
	L = bK ^ cr
	N = bL ^ cq
	O = bM ^ cp
	P = bN ^ co
	Q = bO ^ cn
	R = bP ^ cm
	S = bQ ^ cl
	T = bR ^ ck
	U = bS ^ cj
	V = bT ^ ci
	W = bU ^ ch
	X = bV ^ cg
	Y = bW ^ cf
	Z = bX ^ ce
	aa = bY ^ cd
	ab = bZ ^ cc
	ac = a8
	ad = bH ^ cu
	ae = a7
	I = 0
	for {
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		ba = L ^ a9 ^ R ^ W ^ ab
		bb = *(*int64)(unsafe.Add(a, uint32(c)))
		bc = ad ^ bb ^ O ^ T ^ Y
		i = 1
		j = ba ^ base.I64_rotl(bc, i)
		*(*int64)(unsafe.Add(a, uint32(t))) = j ^ X
		*(*int64)(unsafe.Add(a, uint32(y))) = j ^ S
		*(*int64)(unsafe.Add(a, uint32(D))) = j ^ N
		*(*int64)(unsafe.Add(a, uint32(h))) = j ^ ac
		*(*int64)(unsafe.Add(a, uint32(l2))) = j ^ ae
		bd = *(*int64)(unsafe.Add(a, uint32(d)))
		be = J ^ bd ^ P ^ U ^ Z
		bf = ac ^ ae ^ N ^ S ^ X
		k = base.I64_rotl(be, i) ^ bf
		*(*int64)(unsafe.Add(a, uint32(s))) = k ^ Y
		*(*int64)(unsafe.Add(a, uint32(x))) = k ^ T
		*(*int64)(unsafe.Add(a, uint32(C))) = k ^ O
		*(*int64)(unsafe.Add(a, uint32(H))) = k ^ ad
		bg = k ^ bb
		*(*int64)(unsafe.Add(a, uint32(c))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(e)))
		bi = K ^ bh ^ Q ^ V ^ aa
		l = base.I64_rotl(bi, i) ^ bc
		*(*int64)(unsafe.Add(a, uint32(r))) = l ^ Z
		*(*int64)(unsafe.Add(a, uint32(w))) = l ^ U
		*(*int64)(unsafe.Add(a, uint32(B))) = l ^ P
		*(*int64)(unsafe.Add(a, uint32(G))) = l ^ J
		*(*int64)(unsafe.Add(a, uint32(d))) = l ^ bd
		n = base.I64_rotl(ba, i) ^ be
		*(*int64)(unsafe.Add(a, uint32(q))) = n ^ aa
		*(*int64)(unsafe.Add(a, uint32(v))) = n ^ V
		*(*int64)(unsafe.Add(a, uint32(A))) = n ^ Q
		*(*int64)(unsafe.Add(a, uint32(F))) = n ^ K
		*(*int64)(unsafe.Add(a, uint32(e))) = n ^ bh
		o = bi ^ base.I64_rotl(bf, i)
		*(*int64)(unsafe.Add(a, uint32(f))) = a9 ^ o
		*(*int64)(unsafe.Add(a, uint32(E))) = o ^ L
		*(*int64)(unsafe.Add(a, uint32(z))) = o ^ R
		*(*int64)(unsafe.Add(a, uint32(u))) = o ^ W
		*(*int64)(unsafe.Add(a, uint32(p))) = ab ^ o
		g = -96
		bj = bg
		for {
			bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
			a2 = 3
			a3 = l2 + bF<<(uint(a2)%32)
			cv = *(*int64)(unsafe.Add(a, uint32(a3)))
			cw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			*(*int64)(unsafe.Add(a, uint32(a3))) = base.I64_rotl(bj, cw)
			bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
			a4 = l2 + bG<<(uint(a2)%32)
			cx = *(*int64)(unsafe.Add(a, uint32(a4)))
			cy = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
			*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_rotl(cv, cy)
			a5 = g + 8
			if a5 != 0 {
				g = a5
				bj = cx
				continue
			}
			break
			break
		}
		af = *(*int64)(unsafe.Add(a, uint32(f)))
		ag = *(*int64)(unsafe.Add(a, uint32(c)))
		ah = *(*int64)(unsafe.Add(a, uint32(l2)))
		b = -1
		*(*int64)(unsafe.Add(a, uint32(f))) = af ^ ag&(ah^b)
		ai = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ah&(af^b) ^ ai
		aj = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = af&(ai^b) ^ aj
		*(*int64)(unsafe.Add(a, uint32(c))) = ag ^ ai&(aj^b)
		ak = *(*int64)(unsafe.Add(a, uint32(G)))
		al = *(*int64)(unsafe.Add(a, uint32(H)))
		am = *(*int64)(unsafe.Add(a, uint32(h)))
		bk = ak&(al^b) ^ am
		*(*int64)(unsafe.Add(a, uint32(h))) = bk
		an = *(*int64)(unsafe.Add(a, uint32(F)))
		bl = al ^ an&(ak^b)
		*(*int64)(unsafe.Add(a, uint32(H))) = bl
		ao = *(*int64)(unsafe.Add(a, uint32(E)))
		bm = ak ^ ao&(an^b)
		*(*int64)(unsafe.Add(a, uint32(G))) = bm
		bn = an ^ am&(ao^b)
		*(*int64)(unsafe.Add(a, uint32(F))) = bn
		bo = ao ^ al&(am^b)
		*(*int64)(unsafe.Add(a, uint32(E))) = bo
		ap = *(*int64)(unsafe.Add(a, uint32(B)))
		aq = *(*int64)(unsafe.Add(a, uint32(A)))
		ar = *(*int64)(unsafe.Add(a, uint32(z)))
		as = *(*int64)(unsafe.Add(a, uint32(C)))
		at = *(*int64)(unsafe.Add(a, uint32(D)))
		bp = ar ^ as&(at^b)
		*(*int64)(unsafe.Add(a, uint32(z))) = bp
		bq = aq ^ at&(ar^b)
		*(*int64)(unsafe.Add(a, uint32(A))) = bq
		br = ap ^ ar&(aq^b)
		*(*int64)(unsafe.Add(a, uint32(B))) = br
		bs = as ^ aq&(ap^b)
		*(*int64)(unsafe.Add(a, uint32(C))) = bs
		bt = at ^ ap&(as^b)
		*(*int64)(unsafe.Add(a, uint32(D))) = bt
		au = *(*int64)(unsafe.Add(a, uint32(w)))
		av = *(*int64)(unsafe.Add(a, uint32(v)))
		aw = *(*int64)(unsafe.Add(a, uint32(u)))
		ax = *(*int64)(unsafe.Add(a, uint32(x)))
		ay = *(*int64)(unsafe.Add(a, uint32(y)))
		bu = aw ^ ax&(ay^b)
		*(*int64)(unsafe.Add(a, uint32(u))) = bu
		bv = av ^ ay&(aw^b)
		*(*int64)(unsafe.Add(a, uint32(v))) = bv
		bw = au ^ aw&(av^b)
		*(*int64)(unsafe.Add(a, uint32(w))) = bw
		bx = ax ^ av&(au^b)
		*(*int64)(unsafe.Add(a, uint32(x))) = bx
		by = ay ^ au&(ax^b)
		*(*int64)(unsafe.Add(a, uint32(y))) = by
		az = *(*int64)(unsafe.Add(a, uint32(r)))
		aA = *(*int64)(unsafe.Add(a, uint32(q)))
		aB = *(*int64)(unsafe.Add(a, uint32(p)))
		aC = *(*int64)(unsafe.Add(a, uint32(s)))
		aD = *(*int64)(unsafe.Add(a, uint32(t)))
		bz = aB ^ aC&(aD^b)
		*(*int64)(unsafe.Add(a, uint32(p))) = bz
		bA = aA ^ aD&(aB^b)
		*(*int64)(unsafe.Add(a, uint32(q))) = bA
		bB = az ^ aB&(aA^b)
		*(*int64)(unsafe.Add(a, uint32(r))) = bB
		bC = aC ^ aA&(az^b)
		*(*int64)(unsafe.Add(a, uint32(s))) = bC
		bD = aD ^ az&(aC^b)
		*(*int64)(unsafe.Add(a, uint32(t))) = bD
		cz = *(*int64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[157])))
		bE = ah ^ (aj&(ag^b) ^ cz)
		*(*int64)(unsafe.Add(a, uint32(l2))) = bE
		a6 = I + 1
		if a6 != 24 {
			J = bm
			K = bn
			L = bo
			N = bt
			O = bs
			P = br
			Q = bq
			R = bp
			S = by
			T = bx
			U = bw
			V = bv
			W = bu
			X = bD
			Y = bC
			Z = bB
			aa = bA
			ab = bz
			ac = bk
			ad = bl
			ae = bE
			I = a6
			continue
		}
		break
		break
	}
	return
}
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aS, P, b, k, y, f, z, q, Q, R, A, r, S, T, d, aT int32
	var U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, af, ag, ah, B int32
	var aU, p, l, ai, aj, aV, C, aW, aX, D, aY, ak, aZ, a0, al, a1 int32
	var a2, e, am, a3, an, a4, a5, s, E, a6, a7, ao, ap, a8, a9, ba int32
	var F, bb, bc, bd, be, G, i, bf, aq, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, t, bs, bt, bu, bv, bw, H, bx, ar, by, bz int32
	var u, as, n, at, au, av, bA, bB, h, o, aw, bC, bD, bE, ax, bF int32
	var I, ay, bG, bH, bI, J, bJ, bK, az, bL, bM, bN, bO, bP, bQ, aA int32
	var bR, aB, bS, bT, bU, K, aC, aD, aE, j, bV, bW, bX, bY, bZ, b0 int32
	var b1, aF, b2, b3, b4, b5, aG, b6, b7, aH, b8, b9, aI, ca, aJ, cb int32
	var cc, c, cd, v int32
	var aK, aL, aM, L, aN, ce, N, w, aO, O, x int64
	var aP, cf, aQ, aR float32
	_, _ = aY, bE
	aS = m.G0
	P = 64
	b = aS - P
	m.G0 = b
	k = l0 + 492
	y = l0 + 480
	f = l5 + 12
	z = l1 + P
	q = l5 + 8
	Q = l1 + 56
	R = l0 + 488
	A = l0 + 496
	r = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	S = r + 130
	T = r + 129
	d = l3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = m.T0[aT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l4, b+56)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = 1
	X = U + 4
	if base.B2i32(uint32(X) < 5)&int32(base.Ui32(int32(29))>>(uint(X&255)%32)) != 0 {
		p = W
		goto c
	}
	if l6 == 2 {
		p = W
		goto c
	}
	Y = -1
	g = l0
r:
	Z = Y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if aa != 0 {
		Y = Z
		g = aa
		goto r
	}
	ab = 0
	ac = base.B2i32(l6 == ab) & base.B2i32(l0 == g)
	if ac != 0 {
		goto s
	}
	ad = 568
t:
	aK = *(*int64)(unsafe.Add(a, uint32(g+ad)))
	ae = V - d
	aL = base.I64_extend_i32_s(ae)
	if uint64(aL^-1) < uint64(aK) {
		p = ab
		goto c
	}
	af = g + 560
	ag = g + 568
	if ac != 0 {
		goto u
	}
	ah = ag
v:
	*(*int64)(unsafe.Add(a, uint32(ah))) = aK + aL
	aM = *(*int64)(unsafe.Add(a, uint32(ag)))
	L = *(*int64)(unsafe.Add(a, uint32(af)))
	aN = aM + L
	if L == 0 {
		goto w
	}
	aP = base.F32_div(base.F32_convert_i64_u(aN), base.F32_convert_i64_u(L))
x:
	ce = *(*int64)(unsafe.Add(a, uint32(g+584)))
	if uint64(aN) < uint64(ce) {
		B = 1
		goto y
	}
	cf = *(*float32)(unsafe.Add(a, uint32(g+580)))
	B = base.F32_le(aP, cf)
y:
	aU = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if uint32(aU) < 2 {
		p = B
		goto c
	}
	Fn8972(m, g, 17038680)
	a = m.M
	Fn8973(m, g, Z, d, V, ae, 6929, l6)
	a = m.M
	p = B
c:
	if p != 0 {
		goto z
	}
	l = l0
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l+516)))
	if ai != 0 {
		l = ai
		goto A
	}
	aj = 43
	aV = *(*int32)(unsafe.Add(a, uint32(l+576)))
	if aV == 0 {
		c = aj
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l+568)))
	w = *(*int64)(unsafe.Add(a, uint32(l+560)))
	if w == 0 {
		goto B
	}
	aQ = base.F32_div(base.F32_convert_i64_u(N+w), base.F32_convert_i64_u(w))
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(aQ)
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b+C))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aW = *(*int32)(unsafe.Add(a, _consts[161]))
	aX = m.G0
	D = aX - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	aY = Fn9572(m, aW, 16832426, b)
	a = m.M
	m.G0 = D + C
	c = aj
a:
	m.G0 = b + 64
	return c
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = cd
	goto f
z:
	switch U + 4 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		goto F
	case 4:
		goto G
	case 10:
		goto H
	case 11, 43:
		goto i
	case 13:
		goto I
	case 14:
		goto J
	}
	aF = 23
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b2 {
		c = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aF
	goto a
s:
	ad = 560
	goto t
u:
	ah = af
	goto v
w:
	aP = base.F32_div(base.F32_convert_i64_u(aM+22), float32(22))
	goto x
B:
	aQ = base.F32_div(base.F32_convert_i64_u(N+22), float32(22))
	goto C
j:
	c = 0
	goto a
k:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+32))))
	if b5 != 1 {
		goto K
	}
	aG = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b6 {
		c = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aG
	goto a
d:
	if j != 0 {
		goto L
	}
	c = 11
	goto a
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b3
	goto j
I:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	u = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+ar, by-ar)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(u)
	if u&255 == 0 {
		goto M
	}
	as = -1
	n = l0
N:
	at = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if au != 0 {
		as = at
		n = au
		goto N
	}
	av = n + 568
	aO = *(*int64)(unsafe.Add(a, uint32(av)))
	if aO == -1 {
		I = u
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = aO + 1
	bA = *(*int32)(unsafe.Add(a, uint32(n+576)))
	if uint32(bA) < 2 {
		I = u
		goto l
	}
	bB = m.G0
	h = bB - 48
	m.G0 = h
	o = n
O:
	aw = *(*int32)(unsafe.Add(a, uint32(o+516)))
	if aw != 0 {
		o = aw
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o+576)))
	if bC == 0 {
		goto P
	}
	O = *(*int64)(unsafe.Add(a, uint32(o+568)))
	x = *(*int64)(unsafe.Add(a, uint32(o+560)))
	if x == 0 {
		goto Q
	}
	aR = base.F32_div(base.F32_convert_i64_u(O+x), base.F32_convert_i64_u(x))
R:
	*(*int32)(unsafe.Add(a, uint32(h+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(h+24))) = base.F64_promote_f32(aR)
	*(*int64)(unsafe.Add(a, uint32(h+16))) = O
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	bD = *(*int32)(unsafe.Add(a, _consts[161]))
	bE = Fn9489(m, bD, 16832426, h)
	a = m.M
P:
	m.G0 = h + 48
	ax = 1
	Fn8973(m, n, at, b+55, b+56, ax, 6999, ax)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	I = bF
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != bG {
		J = ay
		goto m
	}
	bH = Fn8878(m, l5)
	a = m.M
	if bH != 0 {
		goto S
	}
	c = 1
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if t == bs {
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t+-1))))
	if bt == 32 {
		goto b
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if t != bu {
		H = t
		goto n
	}
	bv = Fn8878(m, l5)
	a = m.M
	if bv != 0 {
		goto U
	}
	c = 1
	goto a
E:
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + br
	goto i
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk != 0 {
		goto o
	}
	bl = Fn8878(m, l5)
	a = m.M
	if bl == 0 {
		goto V
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, bj, f, bm)
	a = m.M
	if uint32(bo) < 2 {
		goto W
	}
	bp = Fn8878(m, l5)
	a = m.M
	if bp != 0 {
		goto o
	}
V:
	c = 1
	goto a
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	e = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	if -1 < e {
		goto X
	}
	am = 14
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != a3 {
		c = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = am
	goto a
F:
	al = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != a1 {
		c = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = al
	goto a
G:
	ak = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != aZ {
		c = ak
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = a0
	c = ak
	goto a
X:
	if l2 != 0 {
		goto p
	}
	if e != 32 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if an == a4 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if a5 == 32 {
		goto b
	}
p:
	s = b + 60
	E = 0
	if e < E {
		G = E
		goto g
	}
	if 127 < uint32(e) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(e)
	i = 1
e:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) <= uint32(bf-aq) {
		goto Z
	}
	bg = Fn8878(m, l5)
	a = m.M
	if bg != 0 {
		goto e
	}
	c = 1
	goto a
g:
	i = G
	goto e
Y:
	if !(2047 < uint32(e)) {
		a6 = e&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(a6)
		a7 = int32(uint32(e)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a7)
		i = 2
		goto e
	}
	if !(65535 < uint32(e)) {
		ao = 63
		ap = 128
		a8 = e&ao | ap
		*(*uint8)(unsafe.Add(a, uint32(b+62))) = uint8(a8)
		a9 = int32(uint32(e)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a9)
		ba = int32(uint32(e)>>6)&ao | ap
		*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(ba)
		i = 3
		goto e
	}
	if 1114111 < uint32(e) {
		G = E
		goto g
	}
	v = 63
	F = 128
	bb = e&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(bb)
	bc = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bc)
	bd = int32(uint32(e)>>6)&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+62))) = uint8(bd)
	be = int32(uint32(e)>>12)&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(be)
	G = 4
	goto g
Z:
	if i == 0 {
		goto aa
	}
	base.MemoryCopy(m, aq, b+60, i)
aa:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + i
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = bi
	goto f
W:
	bq = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if bq != 0 {
		goto b
	}
	c = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	bx = 32
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bx)
	goto b
U:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bw
	goto n
M:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + az
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if bL != 0 {
		goto q
	}
	bM = Fn8878(m, y)
	a = m.M
	if bM == 0 {
		goto ab
	}
q:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, bK-az, k, bN)
	a = m.M
	if uint32(bP) < 2 {
		goto ac
	}
	bQ = Fn8878(m, y)
	a = m.M
	if bQ != 0 {
		goto q
	}
ab:
	c = 1
	goto a
Q:
	aR = base.F32_div(base.F32_convert_i64_u(O+22), float32(22))
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = bJ
	goto f
S:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	J = bI
	goto m
ac:
	aA = 1
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if aB != bS {
		K = aB
		goto ad
	}
	bT = Fn8878(m, y)
	a = m.M
	if bT == 0 {
		c = aA
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	K = bU
ad:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K + aC
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE == aD {
		c = aC
		goto a
	}
	j = Fn8879(m, l0, r, aE, 0)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if l5 != r+80 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+292)))
	if bW == 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bX == 0 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if bY == 0 {
		goto d
	}
h:
	if j == 0 {
		goto b
	}
	goto k
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b1 == 0 {
		goto d
	}
	goto h
ae:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bZ == 0 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b0 == 0 {
		goto h
	}
	goto d
L:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+35))))
	if b4 != 0 {
		goto k
	}
	c = 24
	goto a
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if b7 == 0 {
		goto ag
	}
	aH = 15
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b8 {
		c = aH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aH
	goto a
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if b9 != 0 {
		goto ah
	}
	aI = 16
	ca = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ca {
		c = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aI
	goto a
ah:
	aJ = 1
	cb = Fn8969(m, l0, j, 0, aJ)
	a = m.M
	if cb != 0 {
		c = aJ
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cc
	goto j
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, p, z, j, A, B, C, D, g, d, E, ap, F, q, G int32
	var H, I, e, J, K, aq, L, N, O, P, Q, R, ar, h, S, as int32
	var T, at, U, r, au, av, f, i, V, W, aw, s, ax, t, ay, X int32
	var u, az, Y, k, aA, aB, aC, aD, aE, aF, Z, aG, aa, aH, aI, aJ int32
	var aK, l, aL, aM, aN, aO, aP, ab, ac, v, aQ, aR, aS, aT, aU, aV int32
	var aW, ad, aX, ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, af, bc, bd, ag, c int32
	var ah, ai, aj, w, ak, be, x, n, y, o int64
	var al, bf, am, an float32
	_, _, _ = aq, au, ay
	ao = m.G0
	b = ao - 112
	m.G0 = b
	p = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4475
	z = *(*int32)(unsafe.Add(a, _consts[161]))
	j = l0 + 164
	A = 64
	B = l0 + 312
	C = l0 + 100
	D = l0 + A
	g = l0 + 636
	d = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	F = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, d, l2, b+100)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	G = 4
	H = F + G
	if uint32(G) < uint32(H) {
		goto g
	}
	if H != 1 {
		f = q
		goto h
	}
g:
	I = -1
	e = l0
i:
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if K != 0 {
		I = J
		e = K
		goto i
	}
	aq = base.B2i32(l0 == e)
	if l0 == e {
		goto j
	}
	L = 568
k:
	ah = *(*int64)(unsafe.Add(a, uint32(e+L)))
	N = q - d
	ai = base.I64_extend_i32_s(N)
	if uint64(ai^-1) < uint64(ah) {
		goto d
	}
	O = e + 560
	P = e + 568
	if l0 == e {
		goto l
	}
	Q = P
m:
	*(*int64)(unsafe.Add(a, uint32(Q))) = ah + ai
	aj = *(*int64)(unsafe.Add(a, uint32(P)))
	w = *(*int64)(unsafe.Add(a, uint32(O)))
	ak = aj + w
	if w == 0 {
		goto n
	}
	al = base.F32_div(base.F32_convert_i64_u(ak), base.F32_convert_i64_u(w))
o:
	be = *(*int64)(unsafe.Add(a, uint32(e+584)))
	if uint64(ak) < uint64(be) {
		R = 0
		goto p
	}
	bf = *(*float32)(unsafe.Add(a, uint32(e+580)))
	R = base.F32_le(al, bf) ^ 1
p:
	ar = *(*int32)(unsafe.Add(a, uint32(e+576)))
	if uint32(ar) < 2 {
		goto q
	}
	h = e
r:
	S = *(*int32)(unsafe.Add(a, uint32(h+516)))
	if S != 0 {
		h = S
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+576)))
	if as == 0 {
		goto s
	}
	x = *(*int64)(unsafe.Add(a, uint32(h+568)))
	n = *(*int64)(unsafe.Add(a, uint32(h+560)))
	if n == 0 {
		goto t
	}
	am = base.F32_div(base.F32_convert_i64_u(x+n), base.F32_convert_i64_u(n))
u:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(b+72))) = base.F64_promote_f32(am)
	*(*int64)(unsafe.Add(a, uint32(b+A))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	T = b + 48
	at = m.G0
	U = 16
	r = at - U
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = T
	au = Fn9572(m, z, 16832426, T)
	a = m.M
	m.G0 = r + U
s:
	Fn8973(m, e, J, d, q, N, 6618, 0)
	a = m.M
q:
	if R != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = av
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	switch F + 15 {
	case 0:
		goto v
	default:
		c = 9
	case 11:
		goto c
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 26:
		goto z
	case 28:
		goto A
	case 30:
		goto B
	}
a:
	m.G0 = b + 112
	return c
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch bb + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
F:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	d = ag
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = f
	c = 4
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	c = 0
	goto a
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ba == 0 {
		goto c
	}
	c = 6
	goto a
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if a9 == 0 {
		goto c
	}
	c = 5
	goto a
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = Fn8968(m, l0, a7, d, f)
	a = m.M
	if a8 != 0 {
		goto b
	}
	c = 1
	goto a
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = Fn8967(m, l0, a5, d, f)
	a = m.M
	if a6 != 0 {
		goto b
	}
	c = 1
	goto a
B:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+68))))
	if aQ != 0 {
		goto G
	}
H:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	aT = *(*int32)(unsafe.Add(a, uint32(v+56)))
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v, b+108, f, b+104, aS)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + ad
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[aZ].(func(*base.Module, int32, int32, int32))(m, aX, ae, aY-ae)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + -1
	if uint32(ad) < uint32(aU) {
		goto H
	}
	goto b
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if X == 0 {
		ab = f
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u+68))))
	if az != 0 {
		goto I
	}
	Y = l0 + 64
	k = l0 + 636
J:
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	aC = *(*int32)(unsafe.Add(a, uint32(u+56)))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, b+108, f, b+104, aB)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0+312))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF + Z
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, aG, aa, aH-aa)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + -1
	if uint32(Z) < uint32(aD) {
		goto J
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if aO != 2 {
		goto L
	}
	c = 35
	goto a
d:
	i = l0
M:
	V = *(*int32)(unsafe.Add(a, uint32(i+516)))
	if V != 0 {
		i = V
		goto M
	}
	W = 43
	aw = *(*int32)(unsafe.Add(a, uint32(i+576)))
	if aw == 0 {
		c = W
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(i+568)))
	o = *(*int64)(unsafe.Add(a, uint32(i+560)))
	if o == 0 {
		goto N
	}
	an = base.F32_div(base.F32_convert_i64_u(y+o), base.F32_convert_i64_u(o))
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(an)
	s = 16
	*(*int64)(unsafe.Add(a, uint32(b+s))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ax = m.G0
	t = ax - s
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	ay = Fn9572(m, z, 16832426, b)
	a = m.M
	m.G0 = t + s
	c = W
	goto a
j:
	L = 560
	goto k
l:
	Q = O
	goto m
n:
	al = base.F32_div(base.F32_convert_i64_u(aj+22), float32(22))
	goto o
t:
	am = base.F32_div(base.F32_convert_i64_u(x+22), float32(22))
	goto u
N:
	an = base.F32_div(base.F32_convert_i64_u(y+22), float32(22))
	goto O
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	c = 0
	goto a
I:
	l = l0 + 636
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, aM, d, f-d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + -1
	goto K
L:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = aP
	goto e
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, a3, d, f-d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + -1
	goto b
C:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if bd == 0 {
		goto F
	}
	c = 23
	goto a
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = bc
	c = 35
	goto a
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	c = 0
	goto a
}
