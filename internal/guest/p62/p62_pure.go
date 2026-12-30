//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, cp, 16915269)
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
	Fn3722(m, n)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, eJ, 16)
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
	aR = Fn2362(m, 4)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cJ, 16915269)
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
	Fn3722(m, q)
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
	eH = Fn1132(m, eG)
	a = m.M
	goto h
ae:
	Fn2365(m, f)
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
	d6 = Fn4137(m)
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
	Fn2365(m, f)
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
	Fn4116(m, cO, 16915269)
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
	Fn3722(m, t)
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
	cd = Fn2364(m, f, s<<3)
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
	Fn4734(m, 16797950, 17037819)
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
	c6 = Fn4805(m)
	a = m.M
	c7 = Fn3721(m, c6, 1)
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
	dh = Fn4805(m)
	a = m.M
	di = Fn3721(m, dh, 1)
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
	dm = Fn4117(m)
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
	Fn4116(m, cT, 16915269)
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
	Fn3722(m, u)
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
	bM = Fn759(m, dO)
	a = m.M
	if bM == w {
		x = w
		goto c
	}
	j = Fn3052(m, bM)
	a = m.M
	if j == 0 {
		x = w
		goto c
	}
	bN = l0 + 20
	dP = *(*int32)(unsafe.Add(a, uint32(bN)))
	dQ = Fn4699(m, dP, j)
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
	Fn2144(m, j)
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
	dW = Fn3506(m, j, 0, dR, dS, dT, dU, dV)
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
		d7 = Fn4137(m)
		a = m.M
		h = 0
		goto i
	}
	ai = ah + 12
	k = Fn4698(m, d5, ai)
	a = m.M
	if k != 0 {
		goto a9
	}
	d8 = Fn4137(m)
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
	eu = Fn3505(m, b6, ep, eq, er, es, et)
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
	*(*int32)(unsafe.Add(a, uint32(B))) = 16916986
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b5
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[2]))
	ez = Fn88(m, l0, ey, ex, 16867267, B)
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
func Fn457(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, ba, n, bb, O, ak, al, P, o, h, am, an, ao, bc, ap, bd int32
	var be, bf, b, aq, ar, i, bg, x, as, at, y, bh, z, au, av, A int32
	var bi, B, aw, ax, ay, C, bj, az, j, c, d, bk, Q, X, bl, aA int32
	var aB, aC, Y, Z, R, p, q, S, aD, bm, aE, aF, aG, bn, aH, aa int32
	var aI, ab, D, E, r, bo, F, s, aJ, aK, aL, bp, aM, bq, br, bs int32
	var e, aN, aO, k, bt, G, aP, aQ, H, bu, I, aR, aS, J, bv, K int32
	var aT, aU, aV, L, bw, aW, l, f, g, bx, T, ac, by, aX, aY, aZ int32
	var ad, ae, U, t, u, V, a0, bz, a1, a2, a3, bA, a4, af, a5, ag int32
	var W, N, v, bB, ah, bC, bD, a6, bE, ai, bF, a7, aj, a8, a9, bG int32
	var bH, bI, bJ int32
	w = l0 + 8
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	n = l0 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	O = l0 + 32
	ak = l0 + 2748
	al = l0 + 2708
	P = l0 + 476
	o = ba
	h = bb
f:
	if h == o {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(am) < 2147483647 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	D = o
	E = h
	r = -1
g:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r&255<<2)+uint32(_consts[3]))))
	if bo&4 != 0 {
		o = D
		h = E
		goto f
	}
	if r != 95 {
		a9 = r
		goto q
	}
	F = D
	s = E
r:
	if s == F {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aJ) < 2147483647 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	W = F
	N = s
	v = -1
h:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v&255<<2)+uint32(_consts[3]))))
	if bB&4 != 0 {
		o = W
		h = N
		goto f
	}
	if v == -1 {
		goto u
	}
	ah = N + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ah) < uint32(bC) {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bD != v&255 {
		goto w
	}
	a6 = l0 + 476
	bE = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bE + -1
u:
	ai = 0
	bF = m.G0
	a7 = 16
	aj = bF - a7
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	a8 = -1
	Fn485(m, l0, 16894548, a8, a8, ai)
	a = m.M
	m.G0 = aj + a7
	a9 = ai
q:
	return a9
w:
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	bJ = Fn12625(m, bI)
	a = m.M
	Fn4723(m, bJ, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = Fn12625(m, bG)
	a = m.M
	Fn4723(m, bH, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ap = -1
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if bd != 10 {
		D = o
		E = h
		r = ap
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bf == 0 {
		goto x
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	i = ar - b
	if b&3 == aq {
		goto j
	}
	if i == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg != 0 {
		goto y
	}
	p = b
	q = i
c:
	S = p
	aD = q
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bm != 0 {
		goto A
	}
	aF = S
B:
	if aF == 0 {
		o = ar
		h = b
		goto f
	}
	aG = 0
	bn = m.G0
	aH = 16
	aa = bn - aH
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	aI = -1
	Fn485(m, l0, 16841349, aI, aI, aG)
	a = m.M
	m.G0 = aa + aH
x:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	D = ab
	E = ab
	r = ap
	goto g
p:
	an = 1
	ao = h + an
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	*(*int32)(unsafe.Add(a, uint32(P))) = am + an
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = o
	E = ao
	r = bc
	goto g
i:
	aF = 0
	goto B
a:
	if j == 0 {
		goto i
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bk == 0 {
		Z = c
		R = d
		goto k
	}
	if uint32(d) < 4 {
		Z = c
		R = d
		goto k
	}
	Q = c
	X = d
C:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = bl ^ 0
	aB = -2139062144
	if (16843008-aA|aA)&aB != aB {
		p = Q
		q = X
		goto c
	}
	aC = Q + 4
	Y = X + -4
	if 3 < uint32(Y) {
		Q = aC
		X = Y
		goto C
	}
	Z = aC
	R = Y
k:
	if R == 0 {
		goto i
	}
	p = Z
	q = R
	goto c
j:
	j = base.B2i32(i != aq)
	c = b
	d = i
	goto a
y:
	x = i + -1
	as = 0
	at = base.B2i32(x != as)
	y = b + 1
	if y&3 == as {
		j = at
		c = y
		d = x
		goto a
	}
	if x == 0 {
		j = at
		c = y
		d = x
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh == 0 {
		p = y
		q = x
		goto c
	}
	z = i + -2
	au = 0
	av = base.B2i32(z != au)
	A = b + 2
	if A&3 == au {
		j = av
		c = A
		d = z
		goto a
	}
	if z == 0 {
		j = av
		c = A
		d = z
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bi == 0 {
		p = A
		q = z
		goto c
	}
	B = i + -3
	aw = 0
	ax = base.B2i32(B != aw)
	ay = 3
	C = b + ay
	if C&ay == aw {
		j = ax
		c = C
		d = B
		goto a
	}
	if B == 0 {
		j = ax
		c = C
		d = B
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bj == 0 {
		p = C
		q = B
		goto c
	}
	az = i + -4
	j = base.B2i32(az != 0)
	c = b + 4
	d = az
	goto a
A:
	aE = aD + -1
	if aE != 0 {
		S = S + 1
		aD = aE
		goto z
	}
	goto i
l:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	W = ag
	N = ag
	v = aM
	goto h
D:
	a3 = 0
	bA = m.G0
	a4 = 16
	af = bA - a4
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a3
	a5 = -1
	Fn485(m, l0, 16841349, a5, a5, a3)
	a = m.M
	m.G0 = af + a4
	goto l
s:
	aM = -1
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if bq != 10 {
		W = F
		N = s
		v = aM
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bs == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	k = aO - e
	if e&3 == aN {
		goto m
	}
	if k == 0 {
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bt != 0 {
		goto E
	}
	t = e
	u = k
d:
	V = t
	a0 = u
F:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bz != 0 {
		goto G
	}
	a2 = V
H:
	if a2 == 0 {
		F = aO
		s = e
		goto r
	}
	goto D
t:
	aK = 1
	aL = s + aK
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + aK
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = F
	N = aL
	v = bp
	goto h
e:
	a2 = 0
	goto H
b:
	if l == 0 {
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bx == 0 {
		ae = f
		U = g
		goto n
	}
	if uint32(g) < 4 {
		ae = f
		U = g
		goto n
	}
	T = f
	ac = g
I:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = by ^ 0
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		t = T
		u = ac
		goto d
	}
	aZ = T + 4
	ad = ac + -4
	if 3 < uint32(ad) {
		T = aZ
		ac = ad
		goto I
	}
	ae = aZ
	U = ad
n:
	if U == 0 {
		goto e
	}
	t = ae
	u = U
	goto d
m:
	l = base.B2i32(k != aN)
	f = e
	g = k
	goto b
E:
	G = k + -1
	aP = 0
	aQ = base.B2i32(G != aP)
	H = e + 1
	if H&3 == aP {
		l = aQ
		f = H
		g = G
		goto b
	}
	if G == 0 {
		l = aQ
		f = H
		g = G
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bu == 0 {
		t = H
		u = G
		goto d
	}
	I = k + -2
	aR = 0
	aS = base.B2i32(I != aR)
	J = e + 2
	if J&3 == aR {
		l = aS
		f = J
		g = I
		goto b
	}
	if I == 0 {
		l = aS
		f = J
		g = I
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bv == 0 {
		t = J
		u = I
		goto d
	}
	K = k + -3
	aT = 0
	aU = base.B2i32(K != aT)
	aV = 3
	L = e + aV
	if L&aV == aT {
		l = aU
		f = L
		g = K
		goto b
	}
	if K == 0 {
		l = aU
		f = L
		g = K
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bw == 0 {
		t = L
		u = K
		goto d
	}
	aW = k + -4
	l = base.B2i32(aW != 0)
	f = e + 4
	g = aW
	goto b
G:
	a1 = a0 + -1
	if a1 != 0 {
		V = V + 1
		a0 = a1
		goto F
	}
	goto e
	goto e
}
func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var G, bi, b, bj, bk, bl, bm, ao, bn, bo, bp, bq, ap, k, br, bs int32
	var bt, H, I, g, l, c, bu, bv, t, u, bw, bx, aq, ar, J, n int32
	var as, at, au, av, aw, K, ax, by, ay, bz, d, L, bA, bB, bC, bD int32
	var i, az, bE, aA, aB, aC, e, aD, v, N, w, O, aE, aF, bF, P int32
	var aG, bG, aH, Q, R, S, aI, T, aJ, bH, x, y, aK, U, o, V int32
	var j, z, W, aL, X, bI, aM, p, aN, aO, aP, bJ, bK, bL, aQ, bM int32
	var bN, bO, bP, Y, aR, aS, bQ, bR, bS, Z, aa, aT, q, r, aU, A int32
	var B, ab, ac, aV, aW, bT, ad, aX, bU, aY, C, ae, aZ, af, ag, a0 int32
	var bV, bW, a1, a2, a3, ah, ai, D, a4, bX, bY, aj, a5, bZ, b0, b1 int32
	var ak, al, b2, a6, b3, a7, b4, am, a8, an, a9, ba, b5, b6, bb, bc int32
	var bd, b7, b8, b9, ca, cb, cc, cd, ce, f, E, be, bf, h, F, bg int32
	var bh, s int32
	_, _, _, _ = bp, bt, bP, ce
	G = 0
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if l9 == G {
		goto b
	}
	if l11 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+84)))
	if bk&67108864 == 0 {
		goto b
	}
	if l10 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l11+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	if bm&67108864 == 0 {
		goto b
	}
	ao = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l10+ao)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if bo&ao != 0 {
		goto p
	}
b:
	bp = 0
	bq = m.G0
	ap = 16
	k = bq - ap
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16960969
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 787
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = Fn4108(m, br, bs, 16879944, k)
	a = m.M
	m.G0 = k + ap
	s = G
c:
	m.G0 = b + 80
	return s
p:
	H = 8
	I = *(*int32)(unsafe.Add(a, uint32(l11+H)))
	g = *(*int32)(unsafe.Add(a, uint32(l9+H)))
	l = *(*int32)(unsafe.Add(a, uint32(l10+H)))
	c = I + g + l
	if c != 0 {
		goto q
	}
	d = 20309452
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	L = 0
	if d == L {
		h = L
		goto d
	}
	if -1 < c {
		goto r
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bB, 16907759)
	a = m.M
	e = bA
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		f = L
		goto a
	}
	if 1 <= g {
		goto s
	}
	x = 0
h:
	if I < 1 {
		q = c
		r = x
		goto t
	}
	y = 16
	aK = e + y
	U = c
	o = x
	V = 0
u:
	j = *(*int32)(unsafe.Add(a, uint32(l11+y+V<<2)))
	if g < 1 {
		goto v
	}
	z = aK
	W = l9 + y
	aL = g
w:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bI = m.G0
	aM = 16
	p = bI - aM
	m.G0 = p
	aN = 4
	aO = *(*int32)(unsafe.Add(a, uint32(j+aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(X+aN)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if bJ&aM == 0 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if bK&16 == 0 {
		goto i
	}
	if X != j {
		goto x
	}
	Y = 0
j:
	m.G0 = p + 16
	if Y == 0 {
		goto y
	}
	aR = aL + -1
	if aR != 0 {
		z = z + 1
		W = W + 4
		aL = aR
		goto w
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d+y+o<<2))) = j
	bQ = 64
	*(*uint8)(unsafe.Add(a, uint32(aK+o))) = uint8(bQ)
	Z = U
	aa = o + 1
A:
	aT = V + 1
	if aT != I {
		U = Z
		o = aa
		V = aT
		goto u
	}
	q = Z
	r = aa
t:
	if l < 1 {
		goto k
	}
	if l == 1 {
		ae = r
		aZ = 0
		goto B
	}
	aU = 20
	A = r<<2 + d + aU
	B = l10 + aU
	ab = 0
C:
	ac = *(*int32)(unsafe.Add(a, uint32(B+-4)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aV {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV + 1
D:
	*(*int32)(unsafe.Add(a, uint32(A+-4))) = ac
	aW = e + r + ab
	bT = 128
	*(*uint8)(unsafe.Add(a, uint32(aW+16))) = uint8(bT)
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
E:
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	bU = 128
	*(*uint8)(unsafe.Add(a, uint32(aW+17))) = uint8(bU)
	aY = 8
	C = ab + 2
	if l&2147483646 != C {
		A = A + aY
		B = B + aY
		ab = C
		goto C
	}
	if l&1 == 0 {
		goto k
	}
	ae = r + C
	aZ = C
B:
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l10+af+aZ<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d+af+ae<<2))) = ag
	bV = 128
	*(*uint8)(unsafe.Add(a, uint32(e+af+ae))) = uint8(bV)
k:
	if l5&1 != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l6+8)))
	a1 = int32(uint32(bW) >> 1)
	if a1 == 0 {
		goto l
	}
	a2 = 16
	a3 = 0
	ah = a3
	ai = a3
G:
	D = l6 + a2 + ah<<1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a4 + -67 {
	case 0:
		goto H
	default:
		ak = 0
		al = a4
	case 17:
		goto I
	}
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(al&255)+uint32(_consts[6]))))
	a6 = ah + b2 + 1
	if a6 < a1 {
		ah = a6
		ai = ak
		goto G
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if q == b3 {
		bb = d
		bc = e
		goto J
	}
	a7 = 0
	b4 = Fn2591(m, b+76, q)
	a = m.M
	if b4 < a7 {
		f = a7
		goto a
	}
	am = b + 72
	a8 = Fn779(m, am, q)
	a = m.M
	if -1 < a8 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ba
	if ba != 0 {
		goto g
	}
	Fn2144(m, an)
	a = m.M
g:
	if a8 < 0 {
		f = 0
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = b6
	bc = b5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l12
	bd = 0
	b7 = Fn919(m, b+8)
	a = m.M
	if b7 < bd {
		f = bd
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	if l3 == b8 {
		goto K
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ca, 17026703)
	a = m.M
	f = b9
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		h = f
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		h = f
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		h = f
		goto d
	}
	Fn2144(m, E)
	a = m.M
	h = f
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		s = h
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		s = h
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		s = h
		goto c
	}
	Fn2144(m, F)
	a = m.M
	s = h
	goto c
q:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto e
	}
	if 20 < uint32(c) {
		goto L
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bv + c<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if u == bu {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = bx + -1
	Fn2197(m, u)
	a = m.M
	J = u
M:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	n = J
N:
	as = c << 2
	if as == 0 {
		goto O
	}
	base.MemoryFill(m, n+16, int32(0), as)
O:
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	K = n + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	ax = n + -4
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | by&3
	ay = at + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	d = n
	goto e
o:
	d = 0
	goto e
P:
	ar = Fn4137(m)
	a = m.M
	if ar != 0 {
		n = ar
		goto N
	}
	goto o
n:
	aq = Fn4222(m, 20216096, c)
	a = m.M
	if aq != 0 {
		J = aq
		goto M
	}
	goto o
L:
	if 536870907 < uint32(c) {
		goto P
	}
	goto n
r:
	if c == 0 {
		e = 20268832
		goto f
	}
	if !(uint32(c) < 2147483631) {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, bD, 16928966)
		a = m.M
		e = bC
		goto f
	}
	i = Fn2372(m, c+17)
	a = m.M
	if i == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < az {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = az + 1
R:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c+16))) = uint8(bE)
	aB = i
S:
	aC = aB
T:
	e = aC
	goto f
Q:
	aA = Fn4137(m)
	a = m.M
	if aA != 0 {
		aB = aA
		goto S
	}
	aC = 0
	goto T
s:
	if g == 1 {
		R = 0
		goto U
	}
	aD = 20
	v = d + aD
	N = 0
	w = l9 + aD
V:
	O = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = O
	aF = e + N
	bF = 32
	*(*uint8)(unsafe.Add(a, uint32(aF+16))) = uint8(bF)
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	bG = 32
	*(*uint8)(unsafe.Add(a, uint32(aF+17))) = uint8(bG)
	aH = 8
	Q = N + 2
	if g&2147483646 != Q {
		v = v + aH
		N = Q
		w = w + aH
		goto V
	}
	if g&1 == 0 {
		x = g
		goto h
	}
	R = Q
U:
	S = 16
	aI = R << 2
	T = *(*int32)(unsafe.Add(a, uint32(l9+S+aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d+S+aI))) = T
	bH = 32
	*(*uint8)(unsafe.Add(a, uint32(e+S+R))) = uint8(bH)
	x = g
	goto h
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bS = bR | 64
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bS)
	Z = U + -1
	aa = o
	goto A
i:
	aQ = 12
	bM = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	bN = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bM
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	bP = Fn4103(m, bO, 16856136, p)
	a = m.M
	Y = -1
	goto j
x:
	bL = Fn3168(m, X, j)
	a = m.M
	Y = bL
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = Fn4103(m, cd, 16929995, b)
	a = m.M
	f = cc
	goto a
I:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	aj = ai<<8 | bY
	if q <= aj {
		goto Z
	}
	a5 = e + a2 + aj
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	b0 = bZ | 16
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = 0
	al = b1
	goto m
H:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	ak = ai<<8 | bX
	al = 67
	goto m
K:
	cb = Fn921(m, b+8)
	a = m.M
	f = cb
	goto a
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bm = Fn1132(m, bl)
	a = m.M
	G = r
	H = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	m.G0 = e + 16
	return H
B:
	aw = 0
	b = Fn743(m, l2<<2, aw)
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
	Fn2144(m, E)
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
	Fn2144(m, F)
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
	Fn2144(m, C)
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
	Fn2144(m, D)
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
	Fn2144(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if cc != 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15]))) = b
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
	Fn2144(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	if ca != 0 {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))) = b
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
	Fn2144(m, h)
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
	br = Fn12679(m, l4, 16798100)
	a = m.M
	if br == 0 {
		R = aA
		goto m
	}
	bs = Fn12679(m, l4, 16918738)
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
	h = Fn3101(m, l4, e+12, 16999566, 16947580, l0, e+8, o, d, e+4)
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
	bO = Fn746(m, b, (o-ag)<<2)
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
	bt = Fn12679(m, l4, 16936858)
	a = m.M
	if bt == 0 {
		n = 3
		goto b
	}
	bu = Fn12679(m, l4, 16916140)
	a = m.M
	if bu == 0 {
		n = 4
		goto b
	}
	bv = Fn12679(m, l4, 16936819)
	a = m.M
	if bv == 0 {
		n = 5
		goto b
	}
	bw = Fn12679(m, l4, 16809078)
	a = m.M
	if bw == 0 {
		n = 6
		goto b
	}
	bx = Fn12679(m, l4, 16936836)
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
	bL = Fn3139(m, b, c, l0, f, d)
	a = m.M
	au = bL
	goto s
U:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bI - d<<2 + p
	bJ = Fn3138(m, b, c, l0, f, d)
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
	Fn3102(m, aX, 16999566, l0, o, d, 16947580)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto ap
	}
	bV = Fn3806(m, aY)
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
	bZ = Fn746(m, b, w)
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
	Fn2144(m, h)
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
	Fn2365(m, b)
	a = m.M
	goto t
r:
	goto J
I:
	Fn2365(m, b)
	a = m.M
	goto r
}
func Fn3154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var an, ao, ap, aq, p, bR, ar, q, as, E, at, F, r, bS, au, s int32
	var h, i, bT, G, H, av, aw, ax, bU, t, u, I, J, bV, e, K int32
	var ay, L, bW, az, N, aA, c, aB, j, aC, aD, aE, aF, O, P, v int32
	var aG, aH, aI, aJ, w, aK, Q, R, aL, S, aM, aN, aO, aP, aQ, aR int32
	var x, aS, T, aT, d, k, aU, bX, aV, bY, aW, U, V, W, bZ, b0 int32
	var aX, b1, aY, aZ, a0, a1, y, l, a2, a3, a4, a5, b2, a6, X, a7 int32
	var b3, b4, z, a8, a9, ba, bb, Y, Z, bc, bd, A, b5, be, n, bf int32
	var o, bg, bh, bi, aa, ab, ac, bj, B, C, bk, bl, bm, bn, bo, ad int32
	var bp, bq, br, bs, ae, bt, bu, f, bv, af, b6, bw, ag, ah, b7, b8 int32
	var b9, bx, by, ca, bz, ai, bA, bB, bC, bD, bE, bF, bG, bH, g, cb int32
	var bI, cc, cd, ce, aj, ak, bJ, bK, bL, al, bM, cf, bN, bO, b, D int32
	var bP, cg, bQ, am int32
	an = -1
	if l1 < l3 {
		b = an
		goto a
	}
	if 1 < l3 {
		goto k
	}
	if l3 != 1 {
		b = an
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 == 2147483647 {
		goto n
	}
	K = l0
	ay = l1
	L = 0
o:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if bW != e {
		N = L
		goto g
	}
	az = L + 1
	if az != l4 {
		N = az
		goto g
	}
	return l4
p:
	if l1 == 0 {
		goto c
	}
	D = l0
	bP = l1
q:
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if cg != ao {
		goto r
	}
	am = D
s:
	if am != 0 {
		goto t
	}
	return -1
a:
	return b
n:
	bC = 3
	bD = l1 & bC
	bE = 0
	if uint32(l1+-1) < uint32(bC) {
		bJ = bE
		bK = bE
		goto u
	}
	bF = 0
	bG = bF
	bH = bF
	g = l0
v:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = 4
	cc = *(*int32)(unsafe.Add(a, uint32(g+bI)))
	cd = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aj = bH + base.B2i32(cb == e) + base.B2i32(cc == e) + base.B2i32(cd == e) + base.B2i32(ce == e)
	ak = bG + bI
	if l1&-4 != ak {
		bG = ak
		bH = aj
		g = g + 16
		goto v
	}
	if bD == 0 {
		b = aj
		goto a
	}
	bJ = ak
	bK = aj
u:
	bL = bK
	al = l0 + bJ<<2
	bM = bD
w:
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	bN = bL + base.B2i32(cf == e)
	bO = bM + -1
	if bO != 0 {
		bL = bN
		al = al + 4
		bM = bO
		goto w
	}
	b = bN
	goto a
k:
	if l5 == 2 {
		goto x
	}
	if l1 < 2500 {
		goto h
	}
	if uint32(l3) < 6 {
		goto h
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto y
	}
h:
	c = l3 + -1
	aB = 2
	j = *(*int32)(unsafe.Add(a, uint32(l2+c<<(uint(aB)%32))))
	aC = 0
	if l3 == aB {
		aL = aC
		S = aC
		aM = c
		goto z
	}
	aD = -2
	aE = 0
	aF = aE
	O = aE
	P = l3 + aD
	v = l2
	aG = c
A:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if aH == j {
		goto B
	}
	aI = aG
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aJ == j {
		goto D
	}
	w = aI
E:
	aK = 1
	Q = int32(int64(aK<<(uint(aJ)%32)) | int64(int32(int64(aK<<(uint(aH)%32))|int64(aF))))
	R = O + 2
	if c&aD != R {
		aF = Q
		O = R
		P = P + -2
		v = v + 8
		aG = w
		goto A
	}
	if c&1 == 0 {
		aP = Q
		aQ = w
		goto F
	}
	aL = Q
	S = R
	aM = w
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l2+S<<2)))
	if aN == j {
		goto G
	}
	aO = aM
H:
	aP = int32(int64(int32(1)<<(uint(aN)%32)) | int64(aL))
	aQ = aO
F:
	aR = 0
	x = l1 - l3
	if x < aR {
		a3 = aR
		goto I
	}
	aS = int32(int64(aP) | int64(int32(1)<<(uint(j)%32)))
	T = l0 + c<<2
	aT = 0
	d = aT
	k = aT
J:
	aU = d << 2
	bX = *(*int32)(unsafe.Add(a, uint32(T+aU)))
	if bX == j {
		goto K
	}
	aV = d + 1
	if x < aV {
		y = d
		l = k
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T+aV<<2)))
	if int32(uint32(aS)>>(uint(bY)%32))&1 != 0 {
		goto L
	}
	aW = l3
M:
	y = aW + d
	l = k
d:
	a2 = y + 1
	if a2 <= x {
		d = a2
		k = l
		goto J
	}
	a3 = l
I:
	if l5 != 0 {
		goto N
	}
	a4 = a3
O:
	return a4
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 < 41 {
		u = l1
		goto b
	}
	as = q & 255
	if as == 0 {
		u = l1
		goto b
	}
	E = l1
P:
	at = E << 2
	F = 0
	if at == F {
		s = F
		goto e
	}
	r = at
Q:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+r))))
	if bS == as&255 {
		goto R
	}
	au = r + -1
	if au == 0 {
		s = F
		goto e
	}
	r = au
	goto Q
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 15 < l1 {
		goto p
	}
	ap = -1
	aq = l0 + l1<<2
	if uint32(aq) <= uint32(l0) {
		b = ap
		goto a
	}
	p = 0
S:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	if bR == ao {
		return p >> 2
	}
	ar = p + 4
	if uint32(l0+ar) < uint32(aq) {
		p = ar
		goto S
	}
	b = ap
	goto a
b:
	I = u << 2
T:
	if uint32(l0) < uint32(l0+I) {
		goto U
	}
	return -1
V:
	u = t
	goto b
W:
	h = s & -4
	i = (h - l0) >> 2
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT == q {
		b = i
		goto a
	}
	if E-i <= 40 {
		goto X
	}
	t = i
Y:
	if 40 < t {
		E = t
		goto P
	}
	goto V
Z:
	if s != 0 {
		goto W
	}
	return -1
e:
	goto Z
R:
	s = l0 + r + -1
	goto e
X:
	if i < 41 {
		u = i
		goto b
	}
	G = 0 - l0 + h
	H = h
aa:
	if uint32(H) <= uint32(h+-160) {
		goto ab
	}
	av = -4
	aw = G + av
	ax = H + av
	bU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bU != q {
		G = aw
		H = ax
		goto aa
	}
	return aw >> 2
ab:
	t = G >> 2
	goto Y
ac:
	return J >> 2
U:
	J = I + -4
	bV = *(*int32)(unsafe.Add(a, uint32(J+l0)))
	if bV != q {
		I = J
		goto T
	}
	goto ac
g:
	aA = ay + -1
	if aA != 0 {
		K = K + 4
		ay = aA
		L = N
		goto o
	}
	b = N
	goto a
x:
	be = 1
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = be << (uint(n) % 32)
	o = l3 + -1
	if o&be != 0 {
		goto ad
	}
	aa = o
	ab = o
	ac = bf
ae:
	if l3 == 2 {
		bs = ab
		ae = ac
		goto af
	}
	bj = 2
	B = aa<<(uint(bj)%32) + l2 + -4
	C = aa + bj
	bk = ab
	bl = ac
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bm == n {
		goto ah
	}
	bn = bk
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo == n {
		goto aj
	}
	ad = bn
ak:
	bp = 1
	bq = int32(int64(bp<<(uint(bo)%32)) | int64(int32(int64(bp<<(uint(bm)%32))|int64(bl))))
	br = C + -2
	if 2 < br {
		B = B + -8
		C = br
		bk = ad
		bl = bq
		goto ag
	}
	bs = ad
	ae = bq
af:
	bt = l1 - l3
	if 0 <= bt {
		goto al
	}
	return -1
y:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto am
	}
	if l5 != 1 {
		goto an
	}
	b2 = m.G0
	a6 = 96
	X = b2 - a6
	m.G0 = X
	a7 = X + 8
	Fn3239(m, l2, l3, a7)
	a = m.M
	b3 = Fn3240(m, l0, l1, a7)
	a = m.M
	m.G0 = X + a6
	return b3
B:
	aI = P
	goto C
D:
	w = c + (O ^ -2)
	goto E
G:
	aO = c + (S ^ -1)
	goto H
K:
	U = l2
	V = 1
	W = l0 + aU
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if bZ == b0 {
		goto ap
	}
	if l3 == V {
		goto i
	}
	aX = d + 1
	if x < aX {
		goto aq
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T+aX<<2)))
	if int32(uint32(aS)>>(uint(b1)%32))&1 == 0 {
		aY = l3
		goto ar
	}
aq:
	aY = aQ
ar:
	y = aY + d
	l = k
	goto d
L:
	aW = 0
	goto M
i:
	if l5 != 0 {
		b = d
		goto a
	}
	a1 = k + 1
	if a1 != l4 {
		goto as
	}
	return l4
ap:
	aZ = 4
	a0 = V + 1
	if l3 != a0 {
		U = U + aZ
		V = a0
		W = W + aZ
		goto ao
	}
	goto i
as:
	y = d + c
	l = a1
	goto d
N:
	a4 = -1
	goto O
am:
	b5 = Fn3238(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return b5
an:
	b4 = m.G0
	z = b4 - 96
	m.G0 = z
	a8 = z + 8
	Fn3239(m, l2, l3, a8)
	a = m.M
	a9 = Fn3240(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto at
	}
	A = 0
f:
	m.G0 = z + 96
	return A
at:
	if l4 == 1 {
		A = l4
		goto f
	}
	ba = 0
	bb = a9
	Y = 1
au:
	Z = ba + l3 + bb
	bc = Fn3240(m, l0+Z<<2, l1-Z, z+8)
	a = m.M
	if bc == -1 {
		goto av
	}
	bd = Y + 1
	if l4 == bd {
		A = l4
		goto f
	}
	ba = Z
	bb = bc
	Y = bd
	goto au
av:
	A = Y
	goto f
ad:
	bg = l3 + -2
	bh = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)))
	if bh == n {
		goto aw
	}
	bi = o
ax:
	aa = bg
	ab = bi
	ac = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	goto ae
aw:
	bi = bg
	goto ax
ah:
	bn = C + -3
	goto ai
aj:
	ad = C + -4
	goto ak
al:
	bu = l3<<2 + -4
	f = bt
ay:
	bv = f << 2
	af = l0 + bv
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b6 != n {
		goto az
	}
	bw = l3
	ag = l2 + bu
	ah = l0 + bu + bv
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b7 == b8 {
		goto aB
	}
	if f == 0 {
		goto aC
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	if int32(uint32(ae)>>(uint(b9)%32))&1 == 0 {
		ai = l3
		goto j
	}
aC:
	ai = bs
j:
	bA = -1
	bB = f - ai
	if 0 < bB {
		f = bB + bA
		goto ay
	}
	b = bA
	goto a
az:
	if f != 0 {
		goto aD
	}
	return -1
aE:
	b = f
	goto a
aB:
	bx = -4
	by = bw + -1
	if 1 < by {
		bw = by
		ag = ag + bx
		ah = ah + bx
		goto aA
	}
	goto aE
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	if int32(uint32(ae)>>(uint(ca)%32))&1 != 0 {
		goto aF
	}
	bz = l3
aG:
	ai = bz
	goto j
aF:
	bz = 0
	goto aG
t:
	return (am - l0) >> 2
c:
	am = 0
	goto s
r:
	bQ = bP + -1
	if bQ != 0 {
		D = D + 4
		bP = bQ
		goto q
	}
	goto c
	goto c
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		l = 20275416
		goto e
	case 1:
		goto N
	default:
	}
	if l0 != 0 {
		goto O
	}
	bP = 20303044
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
	b = 20275416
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
	Fn2144(m, lK)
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
	qe = *(*int32)(unsafe.Add(a, _consts[13]))
	qf = Fn4103(m, qe, 16944179, X)
	a = m.M
	goto h
n:
	qc = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, qc, 16902175)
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
	J = 20275416
	d4 = bQ
	bW = 0
	goto o
N:
	b2 = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	lN = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if lN != 20225472 {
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
		lR = *(*int32)(unsafe.Add(a, _consts[13]))
		lS = Fn4103(m, lR, 16944133, X+16)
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
	lZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, lZ, 16786371)
	a = m.M
	b = lY
	goto f
a1:
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ma, 16786321)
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
		l3 = Fn4137(m)
		a = m.M
		b = l3
		goto f
	}
	k = Fn2372(m, bo+aj*(n+1))
	a = m.M
	if k == 0 {
		l4 = Fn4137(m)
		a = m.M
		b = l4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20225472
	eI = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < eI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = eI + 1
a2:
	Fn2197(m, k)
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
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dl = Fn3182(m, l0)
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
	c3 = Fn3113(m, b, e, h)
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
	di = Fn3113(m, c, f, i)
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
	dn = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, dn, 16929449)
	a = m.M
	F = dm
	goto g
a8:
	co = 20275416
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
	ct = cs*24 + 20302276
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
	dr = Fn3056(m, cy, cz+cy*d, Y)
	a = m.M
	at = dr
	goto k
ba:
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cp = do
	goto bb
bc:
	E = Fn3042(m, Y, 127)
	a = m.M
	if E != 0 {
		goto bg
	}
	F = 0
	goto g
bd:
	ct = cs<<5 + 20301252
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
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, b4, as, t, at, f, C, b5, b6, b7, i, b8, b9, ca, au int32
	var cb, cc, cd, av, ce, cf, D, cg, ch, ci, o, O, cj, aw, ck, ax int32
	var ay, az, aA, u, aB, P, Q, aC, R, S, aD, aE, T, U, aF, cl int32
	var V, W, d, X, cm, v, Y, cn, co, E, cp, aG, Z, aa, aH, aI int32
	var aJ, ab, aK, cq, aL, ac, ad, cr, ae, cs, w, ct, x, af, aM, aN int32
	var c, ag, ah, cu, j, ai, cv, cw, cx, aO, aP, p, cy, aQ, aR, cz int32
	var aS, cA, aT, aU, cB, aV, aW, aX, cC, y, aY, aZ, a0, F, G, aj int32
	var a1, a2, a3, a4, cD, ak, a5, a6, a7, a8, a9, cE, ba, bb, cF, bc int32
	var al, am, cG, k, an, cH, cI, cJ, bd, be, q, cK, bf, bg, cL, bh int32
	var cM, bi, bj, cN, bk, bl, bm, cO, z, bn, bo, bp, H, I, ao, bq int32
	var br, cP, bs, bt, J, bu, bv, bw, r, ap, bx, by, aq, bz, bA, bB int32
	var cQ, cR, bC, cS, bD, cT, bE, cU, bF, K, bG, bH, bI, bJ, g, bK int32
	var bL, cV, bM, bN, cW, A, bO, bP, bQ, cX, cY, cZ, L, c0, bR, c1 int32
	var bS, h, bT, l, c2, ar, bU, c3, c4, e, bV, bW, N, c5, bX, bY int32
	var B, s, c6, bZ, b0, b1, n int32
	var b2, c7, c8, c9 int64
	_, _, _, _, _, _, _, _ = cb, cB, cN, cP, cZ, c3, c5, c6
	b3 = m.G0
	b = b3 - 64
	m.G0 = b
	if l3 != 0 {
		goto H
	}
	as = 0
I:
	if l3 != 0 {
		goto q
	}
	if l1 == 0 {
		goto q
	}
	if uint32(l2+-4) < 5 {
		f = l1
		goto J
	}
q:
	t = 0
	at = Fn4244(m, l1, l2, t, l3, 20229544, 4, 8, t, t, b+16)
	a = m.M
	if at == t {
		n = t
		goto b
	}
	f = at
J:
	C = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&16 != 0 {
		goto K
	}
	b7 = m.G0
	i = b7 - 16
	m.G0 = i
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if C != 20198636 {
		goto L
	}
	au = 16920033
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17048351
	*(*int32)(unsafe.Add(a, uint32(i))) = 16796292
	cb = Fn4103(m, b8, 16847981, i)
	a = m.M
	m.G0 = i + 16
	n = 0
b:
	m.G0 = b + 64
	return n
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	as = b4
	goto I
K:
	cc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	av = 12
	ce = *(*int32)(unsafe.Add(a, uint32(f+av)))
	cf = m.G0
	D = cf - 16
	m.G0 = D
	cg = Fn1653(m, ce, D+av)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ch == 0 {
		o = cg
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ci, 16791302)
	a = m.M
	o = -1
N:
	m.G0 = D + 16
	if o != -1 {
		goto O
	}
	O = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(cj+88)))
	if aw == O {
		ax = O
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = ck
P:
	if ax != 0 {
		n = O
		goto b
	}
O:
	ay = 20198636
	az = as + l2
	aA = az + -4
	if aA != 0 {
		goto Q
	}
	R = 0
	S = ay
r:
	aD = 20198636
	V = aD
	W = R
	d = aD
	X = S
s:
	cm = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == cm {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if Y != 0 {
		goto S
	}
R:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, co, 16865825)
	a = m.M
	n = cn
	goto b
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = ca
	goto M
t:
	U = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if U == 0 {
		aF = 20198636
		goto T
	}
	if uint32(aE) < 2 {
		goto U
	}
	aF = U
T:
	cl = *(*int32)(unsafe.Add(a, uint32(f+28)))
	V = cl
	W = u
	d = aF
	X = T
	goto s
Q:
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if u == 0 {
		P = aA
		goto V
	}
	aB = az + -5
	if aB == 0 {
		R = u
		S = ay
		goto r
	}
	P = aB
V:
	Q = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if Q == 0 {
		aE = P
		T = 20198636
		goto t
	}
	aC = P + -1
	if aC != 0 {
		aE = aC
		T = Q
		goto t
	}
	R = u
	S = Q
	goto r
U:
	V = 20198636
	W = u
	d = U
	X = T
	goto s
S:
	if d != 20198636 {
		goto W
	}
	h = 0
c:
	bT = v + 8
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	b2 = Fn5114(m)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	if b2 != c7 {
		goto X
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = c2 + 1
Y:
	c4 = Fn3420(m, v, cc, cd, C, o, W, X, h, V)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = e + 5576
	c8 = Fn5114(m)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if c8 != c9 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if bW == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = bW + -1
d:
	if h == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	n = c4
	goto b
W:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == 20193232 {
		ae = Y
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if cp&536870912 != 0 {
		ae = Y
		goto u
	}
	aG = 20193232
	Z = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if Z != 0 {
		goto aa
	}
	aa = E
ab:
	if aa != aG {
		goto ac
	}
	ad = 1
v:
	if ad == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ae = cr
u:
	cs = m.G0
	w = cs - 16
	m.G0 = w
	ct = *(*int32)(unsafe.Add(a, uint32(ae+3856)))
	x = Fn2166(m, ct, 16894582)
	a = m.M
	if x != 0 {
		goto ae
	}
	c = 0
g:
	m.G0 = w + 16
	if c == 0 {
		goto a
	}
	ag = 20281556
	ah = b + 52
	cu = m.G0
	j = cu - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai == 20193232 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if cv&536870912 != 0 {
		goto h
	}
	cw = Fn2627(m, ai, 20193232)
	a = m.M
	if cw != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	aj = -1
w:
	m.G0 = j + 16
	if -1 < aj {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		goto i
	}
a:
	L = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bR == L {
		bS = L
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = c1
ag:
	if bS != 0 {
		n = L
		goto b
	}
	h = L
	goto c
i:
	Fn2144(m, c)
	a = m.M
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[13]))
	cZ = Fn4103(m, cY, 16973388, b)
	a = m.M
	n = cX
	goto b
j:
	ad = ac
	goto v
aa:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aJ < 1 {
		ac = aI
		goto j
	}
	ab = Z + 16
	aK = aJ
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cq == aG {
		goto ai
	}
	aL = aK + -1
	if aL == 0 {
		ac = aI
		goto j
	}
	ab = ab + 4
	aK = aL
	goto ah
aj:
	ac = 0
	goto j
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aH != 0 {
		aa = aH
		goto ab
	}
	goto aj
ai:
	ad = 1
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	af = Fn869(m, x, 16871910, 16985065, w)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		c = af
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		c = af
		goto g
	}
	Fn2144(m, x)
	a = m.M
	c = af
	goto g
af:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 == a3 {
		goto e
	}
	cD = Fn2158(m, a4, 20294932, b+60)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	if a6 != 0 {
		goto x
	}
	Fn2144(m, ak)
	a = m.M
x:
	if -1 < cD {
		goto ak
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto a
	}
	goto i
h:
	cx = *(*int32)(unsafe.Add(a, _consts[21]))
	if cx != 20225472 {
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	if aO != -1 {
		aX = aO
		goto y
	}
al:
	aP = Fn2165(m, ag)
	a = m.M
	if aP != -1 {
		aX = aP
		goto y
	}
	p = Fn4125(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if cy == aQ {
		goto am
	}
	Fn4105(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	aj = -1
	goto w
y:
	cC = Fn1781(m, d, ag, aX, j+12)
	a = m.M
	if cC != -3 {
		goto an
	}
	F = 0
	G = -1
l:
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	aj = G
	goto w
am:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 20193232 {
		goto ao
	}
	aT = 17036955
	aU = aQ
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	cB = Fn4103(m, aU, aT, j)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
	goto k
ao:
	cz = Fn2627(m, aR, 20193232)
	a = m.M
	if cz != 0 {
		goto aq
	}
	aS = 17036996
ar:
	cA = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = aS
	aU = cA
	goto ap
aq:
	aS = 17036955
	goto ar
an:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if y == 0 {
		aY = 0
		F = aY
		G = aY
		goto l
	}
	aZ = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		F = y
		G = aZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	F = y
	G = aZ
	goto l
z:
	cP = Fn2158(m, c, 20290804, b+56)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto A
	}
	Fn2144(m, c)
	a = m.M
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu != 0 {
		goto as
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto a
	}
	Fn2144(m, J)
	a = m.M
	goto a
e:
	al = 20280032
	am = b + 60
	cG = m.G0
	k = cG - 16
	m.G0 = k
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if an == 20193232 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if cH&536870912 != 0 {
		goto m
	}
	cI = Fn2627(m, an, 20193232)
	a = m.M
	if cI != 0 {
		goto m
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	ao = -1
B:
	m.G0 = k + 16
	if 0 < ao {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br == 0 {
		goto i
	}
	goto a
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 != 20198636 {
		bc = a9
		goto at
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = bb
	if bb != 0 {
		goto e
	}
	Fn2144(m, 20198636)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = cF
at:
	if bc != 0 {
		goto z
	}
	goto e
m:
	cJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if cJ != 20225472 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, _consts[25]))
	if bd != -1 {
		bm = bd
		goto C
	}
au:
	be = Fn2165(m, al)
	a = m.M
	if be != -1 {
		bm = be
		goto C
	}
	q = Fn4125(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	if cK == bf {
		goto av
	}
	Fn4105(m, q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	ao = -1
	goto B
C:
	cO = Fn1781(m, d, al, bm, k+12)
	a = m.M
	if cO != -3 {
		goto aw
	}
	H = 0
	I = -1
o:
	*(*int32)(unsafe.Add(a, uint32(am))) = H
	ao = I
	goto B
av:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bg != 20193232 {
		goto ax
	}
	bi = 17036955
	bj = bf
ay:
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	cN = Fn4103(m, bj, bi, k)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto n
	}
	Fn2144(m, q)
	a = m.M
	goto n
ax:
	cL = Fn2627(m, bg, 20193232)
	a = m.M
	if cL != 0 {
		goto az
	}
	bh = 17036996
aA:
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = bh
	bj = cM
	goto ay
az:
	bh = 17036955
	goto aA
aw:
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == 0 {
		bn = 0
		H = bn
		I = bn
		goto o
	}
	bo = 1
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		H = z
		I = bo
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bp + 1
	H = z
	I = bo
	goto o
as:
	r = Fn862(m, bu, J)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = by
	if by != 0 {
		goto D
	}
	Fn2144(m, ap)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA
	if bA != 0 {
		goto E
	}
	Fn2144(m, aq)
	a = m.M
E:
	if r != 0 {
		goto aB
	}
	bB = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[26]))
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(cR+88)))
	if bC == bB {
		bD = bB
		goto aC
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = cS
aC:
	cT = Fn4118(m, bD, cQ)
	a = m.M
	if cT == 0 {
		goto a
	}
	bE = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = cU + 88
	K = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	if K == bE {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto p
	}
	Fn2144(m, K)
	a = m.M
p:
	goto a
aB:
	if r != 20198636 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = bJ
	if bJ != 0 {
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	goto a
aD:
	g = Fn3165(m, r, 0)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto F
	}
	Fn2144(m, r)
	a = m.M
F:
	if g == 0 {
		goto a
	}
	if o < 1 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o <= cV {
		goto aF
	}
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	A = *(*int32)(unsafe.Add(a, uint32(cW+o<<2+-4)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		h = A
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		h = A
		goto c
	}
	Fn2144(m, g)
	a = m.M
	h = A
	goto c
X:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	if ar != 0 {
		goto aH
	}
	bU = 1
aI:
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = uint8(bU)
	if ar == 0 {
		goto aJ
	}
	c3 = Fn4595(m, l+5576, -1, 1)
	a = m.M
aJ:
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = b2
	goto Y
aH:
	bU = ar
	goto aI
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	c5 = base.B2i32(N == 1)
	if N == 1 {
		goto aK
	}
	bX = N
aL:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = uint8(bX)
	if N == 1 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	if bY&1 == 0 {
		goto G
	}
	B = bY
aM:
	if B&2 == 0 {
		goto aN
	}
	Fn4674(m, bV, 1904, bV)
	a = m.M
	goto d
aK:
	bX = 0
	goto aL
G:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto G
aN:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	c6 = base.B2i32(s == B&255)
	if s == B&255 {
		goto aP
	}
	bZ = s
aQ:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = uint8(bZ)
	if s == B&255 {
		goto d
	}
	if s&1 != 0 {
		B = s
		goto aM
	}
	goto aO
aP:
	bZ = 0
	goto aQ
}
func Fn3867(m *base.Module, l0 int32, l1 int32) int32 {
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
	eD = Fn3828(m, s, eC+1)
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
	x = Fn3064(m, 16866371, cP)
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
	Fn4161(m, x, eH, eI, eJ+cQ, eK, eL+cQ)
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
	Fn2144(m, x)
	a = m.M
d:
	m.G0 = a8 + 16
	c = -1
	goto a
D:
	aO = d + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	w = Fn3916(m, d4, d3, 1)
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
	v = Fn3916(m, dB, dA, 1)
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
	u = Fn3916(m, c0, cZ, 1)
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
	c7 = Fn3828(m, e, c6+1)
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
	da = Fn3892(m, l0, ak, c9, d, 0)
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
	df = Fn3828(m, f, de+1)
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
	c3 = Fn3914(m, c2, u)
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
	ag = c3
	goto O
h:
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto S
	}
	bw = -1
	dm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dn = Fn3892(m, l0, as, dm, d+1, 0)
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
	dr = Fn3828(m, h, dq+1)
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
	dk = Fn3828(m, g, dj+1)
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
	dw = Fn3828(m, i, dv+bD)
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
	dz = Fn3853(m, l0, b+16, dy, 2)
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
	dI = Fn3828(m, j, dH+1)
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
	dN = Fn3828(m, k, dM+1)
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
	dQ = Fn3892(m, l0, aH, dP, d, 1)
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
	dU = Fn3828(m, l, dT+1)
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
	dE = Fn3914(m, dD, v)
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
	Fn2144(m, v)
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
	dZ = Fn3828(m, n, dY+b6)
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
	d2 = Fn3853(m, l0, b+144, d1, 2)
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
	eb = Fn3828(m, o, ea+1)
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
	eg = Fn3828(m, p, ef+1)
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
	ej = Fn3892(m, l0, aW, ei, d, 0)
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
	en = Fn3828(m, q, em+1)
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
	d7 = Fn3914(m, d6, w)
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
	Fn2144(m, w)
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
	es = Fn3828(m, r, er+cA)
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
	ev = Fn3853(m, l0, b+224, eu, 2)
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
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bh = 20299796
	ay = g + 4
	ex = m.G0
	ac = ex - ax
	m.G0 = ac
	ey = *(*int32)(unsafe.Add(a, _consts[28]))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+87))))
	if ez&ax != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[13]))
	eC = Fn4103(m, eB, 17050044, ac)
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
	if b != 20198636 {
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
	eG = Fn1799(m, bi, bh, ay)
	a = m.M
	az = eG
	goto I
J:
	Fn2144(m, ev)
	a = m.M
	v = eu
	goto h
aq:
	bl = 0
	bm = base.B2i32(l4 != bl) & base.B2i32(l4 != 20198636)
	if l5 == bl {
		goto K
	}
	if l5 == 20198636 {
		goto K
	}
	if bm == 0 {
		goto ar
	}
	bn = -1
	if b != 0 {
		goto as
	}
	eH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eH, 16925952)
	a = m.M
	aE = -1
L:
	if aE < 0 {
		c = bn
		goto a
	}
	bx = Fn4117(m)
	a = m.M
	if b != 0 {
		goto at
	}
	if bx != 0 {
		w = -1
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eI, 16902938)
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
	eM = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eM, 16925952)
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
	Fn2144(m, ag)
	a = m.M
z:
	ca = Fn4117(m)
	a = m.M
	if b != 0 {
		goto ay
	}
	if ca != 0 {
		z = -1
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eN, 16902938)
	a = m.M
	ce = -1
az:
	if ce < 0 {
		c = bW
		goto a
	}
ax:
	cf = Fn4117(m)
	a = m.M
	if b != 0 {
		goto aA
	}
	if cf != 0 {
		A = -1
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eO, 16902938)
	a = m.M
	cj = -1
aB:
	if cj < 0 {
		c = bW
		goto a
	}
N:
	aQ = 0
	r = Fn3052(m, 16897477)
	a = m.M
	if r == aQ {
		e = aQ
		goto u
	}
	R = Fn3052(m, 16888449)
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
	Fn2144(m, e)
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
	Fn2144(m, ai)
	a = m.M
A:
	if l3 == 0 {
		goto l
	}
	if l3 == 20198636 {
		goto l
	}
	eR = Fn5140(m, l3, 17056760, b)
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
	Fn2144(m, aj)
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
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eK, 16925952)
	a = m.M
	aJ = -1
P:
	if aJ < 0 {
		c = bH
		goto a
	}
	bR = Fn4117(m)
	a = m.M
	if b != 0 {
		goto aI
	}
	if bR != 0 {
		y = -1
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eL, 16902938)
	a = m.M
	bV = -1
aJ:
	if bV < 0 {
		c = bH
		goto a
	}
	goto N
ar:
	bC = Fn4117(m)
	a = m.M
	if b != 0 {
		goto aK
	}
	if bC != 0 {
		x = -1
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eJ, 16902938)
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
	h = Fn2167(m, b, 20302124)
	a = m.M
	if h == 0 {
		o = aC
		goto b
	}
	I = Fn2152(m, l4)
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
	Fn2144(m, h)
	a = m.M
	aE = -1
	goto L
b:
	aE = o
	goto L
aM:
	ad = Fn862(m, h, I)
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
	Fn2144(m, I)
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
	Fn2144(m, h)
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
	Fn2144(m, ad)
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
	J = Fn3052(m, 17053073)
	a = m.M
	if J == 0 {
		w = by
		goto i
	}
	aF = Fn1320(m, J, b, 1)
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
	Fn2144(m, J)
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
	K = Fn3052(m, 17052887)
	a = m.M
	if K == 0 {
		x = bD
		goto n
	}
	aG = Fn1320(m, K, b, 1)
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
	Fn2144(m, K)
	a = m.M
	x = aG
	goto n
aH:
	aH = -1
	i = Fn2167(m, b, 20302124)
	a = m.M
	if i == 0 {
		p = aH
		goto c
	}
	L = Fn2152(m, l4)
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
	Fn2144(m, i)
	a = m.M
	aJ = -1
	goto P
c:
	aJ = p
	goto P
aN:
	ae = Fn862(m, i, L)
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
	Fn2144(m, L)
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
	Fn2144(m, i)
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
	Fn2144(m, ae)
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
	N = Fn3052(m, 17056793)
	a = m.M
	if N == 0 {
		y = bS
		goto m
	}
	aK = Fn1320(m, N, b, 1)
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
	Fn2144(m, N)
	a = m.M
	y = aK
	goto m
aw:
	aL = -1
	j = Fn2167(m, b, 20302124)
	a = m.M
	if j == 0 {
		q = aL
		goto d
	}
	O = Fn2153(m, l5)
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
	Fn2144(m, j)
	a = m.M
	aN = -1
	goto M
d:
	aN = q
	goto M
aO:
	af = Fn862(m, j, O)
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
	Fn2144(m, O)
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
	Fn2144(m, j)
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
	Fn2144(m, af)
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
	P = Fn3052(m, 16998490)
	a = m.M
	if P == 0 {
		z = cb
		goto j
	}
	aO = Fn1320(m, P, b, 1)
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
	Fn2144(m, P)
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
	Q = Fn3052(m, 17063705)
	a = m.M
	if Q == 0 {
		A = cg
		goto k
	}
	aP = Fn1320(m, Q, b, 1)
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
	Fn2144(m, Q)
	a = m.M
	A = aP
	goto k
O:
	Fn2144(m, r)
	a = m.M
	e = cs
	goto u
aC:
	S = Fn4396(m, r)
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
	Fn2144(m, R)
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
	aS = Fn2167(m, S, R)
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
	Fn2144(m, S)
	a = m.M
	B = aS
	goto B
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	ah = Fn859(m, e, g+8, 2, 0)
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
	Fn2144(m, e)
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
	Fn2144(m, ah)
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
	if l1 == 20198636 {
		c = -1
		goto a
	}
	d = Fn2167(m, l1, 20279936)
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
	Fn2144(m, d)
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
	Fn2144(m, ak)
	a = m.M
D:
	cO = Fn4117(m)
	a = m.M
	if b != 0 {
		goto aR
	}
	if cO != 0 {
		C = -1
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eU, 16902938)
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
	Fn2144(m, f)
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
	Fn2144(m, ao)
	a = m.M
F:
	dI = Fn4117(m)
	a = m.M
	if b != 0 {
		goto aW
	}
	if dI != 0 {
		E = -1
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, e9, 16902938)
	a = m.M
	dM = -1
aX:
	if 0 <= dM {
		goto x
	}
	c = -1
	goto a
aQ:
	cT = 20285136
	if d != cT {
		goto aY
	}
	c3 = 1
aZ:
	if c3 != 0 {
		goto aa
	}
	c4 = 20279776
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
	e3 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, e3, 16925952)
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
	Fn2144(m, d)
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
	T = Fn3052(m, 16998158)
	a = m.M
	if T == 0 {
		C = cP
		goto o
	}
	aT = Fn1320(m, T, b, 1)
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
	Fn2144(m, T)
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
	Fn2144(m, d)
	a = m.M
	goto w
aY:
	cU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[29]))
	cV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if eV != cV {
		aW = cU
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, _consts[30]))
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
	eY = Fn12675(m, c0, c2, cY*cV)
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
	eX = *(*int32)(unsafe.Add(a, _consts[31]))
	c2 = eX
	goto bb
a9:
	c1 = 20
	goto ba
a0:
	c5 = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[32]))
	c6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if eZ != c6 {
		aZ = c5
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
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
	e2 = Fn12675(m, db, dd, c9*c6)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[34]))
	dd = e1
	goto bj
bh:
	dc = 20
	goto bi
a2:
	a0 = -1
	k = Fn2167(m, b, 20302124)
	a = m.M
	if k == 0 {
		s = a0
		goto e
	}
	U = Fn2152(m, d)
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
	Fn2144(m, k)
	a = m.M
	a2 = -1
	goto ab
e:
	a2 = s
	goto ab
bk:
	al = Fn862(m, k, U)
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
	Fn2144(m, U)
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
	Fn2144(m, k)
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
	Fn2144(m, al)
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
	Fn2144(m, d)
	a = m.M
ag:
	dq = Fn4117(m)
	a = m.M
	if b != 0 {
		goto bl
	}
	if dq != 0 {
		D = -1
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, e4, 16902938)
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
	V = Fn3052(m, 17022416)
	a = m.M
	if V == 0 {
		D = dr
		goto q
	}
	a4 = Fn1320(m, V, b, 1)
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
	Fn2144(m, V)
	a = m.M
	D = a4
	goto q
x:
	if l2 == 0 {
		goto y
	}
	if l2 == 20198636 {
		goto y
	}
	dY = Fn4117(m)
	a = m.M
	if b != 0 {
		goto bn
	}
	if dY != 0 {
		F = -1
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fb, 16902938)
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
	fa = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fa, 16925952)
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
	Fn2144(m, f)
	a = m.M
	c = a9
	goto a
Z:
	f = dB
	goto aU
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dz = Fn12692(m, dy, 46)
	a = m.M
	if dz != 0 {
		goto bs
	}
	dA = dy
bt:
	e6 = Fn3052(m, dA)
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
	W = Fn3052(m, 16998158)
	a = m.M
	if W == 0 {
		E = dJ
		goto p
	}
	a5 = Fn1320(m, W, b, 1)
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
	Fn2144(m, W)
	a = m.M
	E = a5
	goto p
bq:
	a6 = -1
	l = Fn2167(m, b, 20302124)
	a = m.M
	if l == 0 {
		t = a6
		goto f
	}
	X = Fn2152(m, f)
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
	Fn2144(m, l)
	a = m.M
	a8 = -1
	goto ah
f:
	a8 = t
	goto ah
bu:
	ap = Fn862(m, l, X)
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
	Fn2144(m, X)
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
	Fn2144(m, l)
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
	Fn2144(m, ap)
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
	Fn2144(m, f)
	a = m.M
	goto x
y:
	el = Fn4117(m)
	a = m.M
	if b != 0 {
		goto bv
	}
	if el != 0 {
		H = -1
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fe, 16902938)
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
	av = Fn873(m, 20290124, au+12, -2147483647, at)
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
	fc = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fc, 16925952)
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
	Fn2144(m, as)
	a = m.M
H:
	eg = Fn4117(m)
	a = m.M
	if b != 0 {
		goto bz
	}
	if eg != 0 {
		G = -1
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fd, 16902938)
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
	Y = Fn3052(m, 17053073)
	a = m.M
	if Y == 0 {
		F = dZ
		goto r
	}
	ba = Fn1320(m, Y, b, 1)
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
	Fn2144(m, Y)
	a = m.M
	F = ba
	goto r
by:
	bb = -1
	n = Fn2167(m, b, 20302124)
	a = m.M
	if n == 0 {
		u = bb
		goto g
	}
	Z = Fn2152(m, l2)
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
	Fn2144(m, n)
	a = m.M
	bd = -1
	goto ak
g:
	bd = u
	goto ak
bB:
	ar = Fn862(m, n, Z)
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
	Fn2144(m, Z)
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
	Fn2144(m, n)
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
	Fn2144(m, ar)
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
	aa = Fn3052(m, 16998465)
	a = m.M
	if aa == 0 {
		G = eh
		goto t
	}
	be = Fn1320(m, aa, b, 1)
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
	Fn2144(m, aa)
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
	ab = Fn3052(m, 17063705)
	a = m.M
	if ab == 0 {
		H = em
		goto s
	}
	bf = Fn1320(m, ab, b, 1)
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
	Fn2144(m, ab)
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
	Fn2144(m, av)
	a = m.M
	aw = at
	goto G
}
func Fn4169(m *base.Module, l0 int32) int32 {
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
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<3)+uint32(_consts[35]))))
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
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[35]))))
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
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2<<3)+uint32(_consts[35]))))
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
	c = Fn2363(m, 1, 56)
	a = m.M
	if c == 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[0]))
		bC = Fn1132(m, bB)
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
	aG = Fn2363(m, aF, bH)
	a = m.M
	if aG != 0 {
		w = aG
		x = aF
		goto f
	}
	bI = Fn4137(m)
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
	bL = Fn4137(m)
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
	bK = Fn4137(m)
	a = m.M
	y = -1
	goto i
H:
	aE = 0
	goto I
N:
	aJ = u * aH
	v = Fn2364(m, s, aJ)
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS<<3)+uint32(_consts[35]))))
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
func Fn4403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bZ, b, b0, b1, N, b2, b3, O, al, A, am, an, t, ao, ap, aq int32
	var b4, u, ar, as, d, b5, b6, at, h, au, b7, b8, av, b9, aw, o int32
	var ca, cb, ax, ay, cc, cd, ce, cf, az, cg, v, ch, B, C, ci, cj int32
	var aA, i, aB, P, aC, aD, aE, D, ck, cl, Q, aF, aG, aH, aI, aJ int32
	var aK, R, aL, cm, aM, cn, E, w, aN, c, co, cp, f, aO, S, T int32
	var cq, j, U, cr, cs, ct, aP, aQ, p, cu, aR, aS, cv, aT, cw, aU int32
	var aV, cx, aW, aX, aY, cy, x, aZ, a0, a1, F, G, V, a2, a3, a4 int32
	var a5, a6, a7, y, W, a8, a9, ba, bb, bc, bd, be, bf, cz, bg, cA int32
	var cB, bh, X, bi, cC, bj, cD, bk, cE, Y, cF, bl, cG, Z, bm, H int32
	var bn, bo, z, bp, bq, q, I, cH, br, cI, cJ, bs, bt, aa, ab, bu int32
	var bv, ac, bw, ad, ae, bx, by, bz, af, bA, cK, bB, ag, ah, bC, ai int32
	var cL, cM, cN, aj, bD, cO, r, bE, cP, cQ, k, bF, cR, J, bG, bH int32
	var K, bI, cS, cT, ak, bJ, cU, bK, cV, s, bL, cW, cX, l, bM, cY int32
	var bN, bO, bP, bQ, cZ, bR, bS, e, bT, bU, n, bV, bW, L, bX, bY int32
	var g int32
	_ = cx
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if b1&16 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	N = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[13]))
	b3 = m.G0
	O = b3 - 16
	m.G0 = O
	al = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	if A == N {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	t = Fn3064(m, 16977055, b)
	a = m.M
	if t == 0 {
		goto e
	}
	Fn4107(m, l0, b2, t)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	m.G0 = O + 16
	g = N
b:
	m.G0 = b + 96
	return g
J:
	if -1 < l6 {
		goto K
	}
	aq = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn3052(m, 17003481)
	a = m.M
	if u == aq {
		goto f
	}
	Fn4107(m, l0, b4, u)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	g = aq
	goto b
K:
	d = Fn4397(m, l0, l1, l3, l6)
	a = m.M
	if d == 0 {
		g = 0
		goto b
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(b6+56)))
	if at == b5 {
		goto r
	}
	h = at
L:
	au = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < au {
		goto s
	}
	if au != 1 {
		goto M
	}
	o = h
t:
	if o == 0 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if ca == cb {
		goto O
	}
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cd, 16893785)
	a = m.M
	g = cc
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l5 != 0 {
		goto P
	}
	w = 20198636
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		c = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	c = w
v:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(cp+3884)))
	if f == co {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
R:
	S = 20280032
	T = b + 88
	cq = m.G0
	j = cq - 16
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if U == 20193232 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if cr&536870912 != 0 {
		goto g
	}
	cs = Fn2627(m, U, 20193232)
	a = m.M
	if cs != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	V = -1
x:
	m.G0 = j + 16
	if -1 < V {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	Fn2144(m, f)
	a = m.M
y:
	e = 0
a:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		n = e
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		n = e
		goto h
	}
	Fn2144(m, c)
	a = m.M
	n = e
h:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	Fn2144(m, d)
	a = m.M
z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		g = n
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		g = n
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		g = n
		goto b
	}
	Fn2144(m, L)
	a = m.M
	g = n
	goto b
r:
	o = 0
	goto t
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw != 0 {
		h = aw
		goto L
	}
	goto r
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	av = b8 & -2
	b9 = *(*int32)(unsafe.Add(a, uint32(av+120)))
	if uint32(b7) < uint32(av+b9<<1+128) {
		goto s
	}
	o = h
	goto t
P:
	ce = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+87))))
	if cf&16 == 0 {
		w = l5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	az = 1
	cg = m.G0
	v = cg - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 64
	ch = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	if C == ch {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37]))) = cj + -1
	Fn2197(m, C)
	a = m.M
	i = C
U:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	aB = az
	P = i + 16
	aC = 0
V:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD + 4
	aE = 1
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC&aE != 0 {
		Q = aE
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D+4)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+85))))
	Q = int32(uint32(cl&64) >> 6)
W:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	aG = aB + -1
	if aG != 0 {
		aB = aG
		P = P + 4
		aC = Q
		goto V
	}
	if Q == 0 {
		E = i
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	R = i + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	aL = i + -4
	cm = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | cm&3
	aM = aH + 3824
	cn = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cn + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R
	E = i
A:
	m.G0 = v + 16
	if E != 0 {
		c = E
		goto v
	}
	n = 0
	goto h
Y:
	E = 0
	goto A
T:
	aA = Fn4222(m, 20216096, az)
	a = m.M
	if aA != 0 {
		i = aA
		goto U
	}
	goto Y
w:
	bg = 4
	cA = *(*int32)(unsafe.Add(a, uint32(c+bg)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if cB&bg == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bh < 1 {
		goto i
	}
	X = c + 16
	bi = bh
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	bj = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if cD&16 == 0 {
		goto aa
	}
	bk = bi + -1
	if bk == 0 {
		goto i
	}
	X = X + 4
	bi = bk
	goto Z
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		a7 = a4
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = a5 + 1
ac:
	a6 = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = a6
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	y = Fn859(m, f, b+76, 3, 0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a9
	if a9 != 0 {
		goto B
	}
	Fn2144(m, W)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto C
	}
	Fn2144(m, f)
	a = m.M
C:
	if y != 0 {
		goto ad
	}
	e = 0
	goto a
g:
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	if ct != 20225472 {
		goto ae
	}
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
	if aP != -1 {
		aY = aP
		goto D
	}
ae:
	aQ = Fn2165(m, S)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	p = Fn4125(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	if cu == aR {
		goto af
	}
	Fn4105(m, p)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	V = -1
	goto x
D:
	cy = Fn1781(m, l3, S, aY, j+12)
	a = m.M
	if cy != -3 {
		goto ag
	}
	F = 0
	G = -1
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = F
	V = G
	goto x
af:
	aS = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aS != 20193232 {
		goto ah
	}
	aU = 17036955
	aV = aR
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	cx = Fn4103(m, aV, aU, j)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto j
	}
	Fn2144(m, p)
	a = m.M
	goto j
ah:
	cv = Fn2627(m, aS, 20193232)
	a = m.M
	if cv != 0 {
		goto aj
	}
	aT = 17036996
ak:
	cw = *(*int32)(unsafe.Add(a, _consts[13]))
	aU = aT
	aV = cw
	goto ai
aj:
	aT = 17036955
	goto ak
ag:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == 0 {
		aZ = 0
		F = aZ
		G = aZ
		goto k
	}
	a0 = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		F = x
		G = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
	F = x
	G = a0
	goto k
ad:
	bc = Fn2163(m, y)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto E
	}
	Fn2144(m, y)
	a = m.M
E:
	bf = 0
	if bc < bf {
		e = bf
		goto a
	}
	if bc != 0 {
		goto w
	}
	cz = Fn4398(m, l1, l3, b, c, l6)
	a = m.M
	e = cz
	goto a
i:
	q = Fn1540(m, o, l2, d, c)
	a = m.M
	if q != 0 {
		goto al
	}
	e = 0
	goto a
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	Y = 0
	cF = *(*int32)(unsafe.Add(a, _consts[13]))
	bl = b + 48
	cG = m.G0
	Z = cG - 16
	m.G0 = Z
	bm = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bl
	if H == Y {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto l
	}
	Fn2144(m, H)
	a = m.M
l:
	z = Fn3064(m, 16849919, bl)
	a = m.M
	if z == 0 {
		goto m
	}
	Fn4107(m, l0, cF, z)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	m.G0 = Z + 16
	e = Y
	goto a
al:
	I = 0
	cH = Fn4404(m, l0, d, b+92)
	a = m.M
	if cH < I {
		goto c
	}
	br = 4
	cI = *(*int32)(unsafe.Add(a, uint32(c+br)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+87))))
	if cJ&br == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bs == 0 {
		goto F
	}
	if bs < 1 {
		goto n
	}
	bt = c + 16
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto am
	}
	ab = bt
	bu = 0
an:
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ac == 20198044 {
		goto ao
	}
	bw = 20198044
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ad != 0 {
		goto ap
	}
	ae = ac
aq:
	if ae != bw {
		goto ar
	}
	ah = 1
G:
	if ah == 0 {
		goto H
	}
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if ai == 20193232 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if cL&536870912 != 0 {
		goto o
	}
	cM = Fn2627(m, ai, 20193232)
	a = m.M
	if cM != 0 {
		goto o
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	aj = -1
as:
	if aj == 0 {
		goto H
	}
	K = aj >> 31
p:
	if K < 0 {
		goto c
	}
	bI = bu + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bI < cS {
		ab = ab + 4
		bu = bI
		goto an
	}
n:
	e = q
	goto a
c:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		e = I
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		e = I
		goto a
	}
	Fn2144(m, q)
	a = m.M
	e = I
	goto a
am:
	ak = bt
	bJ = 0
at:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bK = b + 16
	cV = m.G0
	s = cV - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bK
	bL = s + 12
	Fn2994(m, bL)
	a = m.M
	cW = Fn3065(m, bL, 16970236, bK)
	a = m.M
	if -1 < cW {
		goto au
	}
	Fn2998(m, s+12)
	a = m.M
	l = 0
av:
	m.G0 = s + 48
	if l == 0 {
		goto c
	}
	bM = Fn4404(m, l0, l, 0)
	a = m.M
	if bM != 0 {
		bN = bM
		goto aw
	}
	cY = Fn4405(m, l0, l, 20198636)
	a = m.M
	bN = cY
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto I
	}
	Fn2144(m, l)
	a = m.M
I:
	if bN < 0 {
		goto c
	}
	bQ = bJ + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bQ < cZ {
		ak = ak + 4
		bJ = bQ
		goto at
	}
	goto n
F:
	cT = Fn4405(m, l0, d, q)
	a = m.M
	if cT <= -1 {
		goto c
	}
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	bD = b + 32
	cO = m.G0
	r = cO - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bD
	bE = r + 12
	Fn2994(m, bE)
	a = m.M
	cP = Fn3065(m, bE, 16970236, bD)
	a = m.M
	if -1 < cP {
		goto ax
	}
	Fn2998(m, r+12)
	a = m.M
	k = 0
ay:
	m.G0 = r + 48
	if k == 0 {
		goto c
	}
	bF = Fn4404(m, l0, k, 0)
	a = m.M
	if bF != 0 {
		J = bF
		goto az
	}
	cR = Fn4405(m, l0, k, 20198636)
	a = m.M
	J = cR
az:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		K = J
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		K = J
		goto p
	}
	Fn2144(m, k)
	a = m.M
	K = J
	goto p
q:
	ah = ag
	goto G
ap:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if bz < 1 {
		ag = by
		goto q
	}
	af = ad + 16
	bA = bz
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if cK == bw {
		goto aB
	}
	bB = bA + -1
	if bB == 0 {
		ag = by
		goto q
	}
	af = af + 4
	bA = bB
	goto aA
aC:
	ag = 0
	goto q
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(ae+128)))
	if bx != 0 {
		ae = bx
		goto aq
	}
	goto aC
aB:
	ah = 1
	goto G
o:
	cN = Fn1831(m, bC, bv)
	a = m.M
	aj = cN
	goto as
ax:
	cQ = Fn3011(m, r+12)
	a = m.M
	k = cQ
	goto ay
au:
	cX = Fn3011(m, s+12)
	a = m.M
	l = cX
	goto av
}
func Fn5026(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, eK, eL, x, eM, bR, ao, bS, eN, eO, bT, bU, bV, bW, eP int32
	var bX, eQ, aM, e, eR, y, bY, eS, aN, eT, eU, eV, aO, bZ, b0, eW int32
	var U, aP, b1, b2, ap, b3, b4, b5, l, eX, z, b6, eY, aQ, eZ, e0 int32
	var e1, aR, b7, b8, e2, V, aS, b9, ca, aq, cb, cc, cd, n, e3, A int32
	var ce, e4, aT, e5, e6, e7, aU, cf, cg, e8, W, aV, ch, ci, ar, cj int32
	var ck, cl, o, e9, B, cm, fa, aW, fb, fc, fd, aX, cn, co, fe, X int32
	var aY, cp, cq, as, cr, cs, ct, p, ff, C, cu, fg, aZ, fh, fi, fj int32
	var a0, cv, cw, fk, Y, a1, cx, cy, at, cz, cA, cB, q, fl, D, cC int32
	var fm, a2, fn, fo, fp, a3, cD, cE, fq, Z, a4, cF, cG, au, cH, cI int32
	var cJ, r, fr, E, cK, fs, a5, ft, fu, fv, a6, cL, cM, fw, aa, a7 int32
	var cN, cO, av, cP, cQ, cR, s, fx, F, cS, fy, a8, fz, fA, fB, a9 int32
	var cT, cU, fC, ab, ba, cV, cW, aw, cX, cY, cZ, t, fD, G, c0, fE int32
	var bb, fF, fG, fH, bc, c1, c2, fI, ac, bd, c3, c4, ax, c5, c6, fJ int32
	var fK, H, c7, fL, be, fM, fN, fO, bf, c8, c9, fP, ad, bg, da, db int32
	var ay, fQ, I, fR, dc, az, dd, fS, fT, de, df, dg, dh, fU, di, fV int32
	var bh, f, fW, J, dj, fX, bi, fY, fZ, f0, bj, dk, dl, f1, ae, bk int32
	var dm, dn, aA, do, dp, f2, K, f3, dq, aB, dr, f4, f5, ds, dt, du int32
	var dv, f6, dw, f7, bl, g, f8, L, dx, f9, bm, ga, gb, gc, bn, dy int32
	var dz, gd, af, bo, dA, dB, aC, dC, dD, ge, N, gf, dE, aD, dF, gg int32
	var gh, dG, dH, dI, dJ, gi, dK, gj, bp, h, gk, O, dL, gl, bq, gm int32
	var gn, gp, br, dM, dN, gq, ag, bs, dO, dP, aE, dQ, dR, P, dS, gr int32
	var dT, bt, aF, bu, bv, dU, dV, bw, dW, u, v, gs, dX, dY, dZ, d0 int32
	var d1, ah, aG, d2, d3, d4, d5, d6, d7, i, gt, Q, d8, gu, bx, gv int32
	var gw, gx, by, d9, ea, gy, ai, bz, eb, ec, aH, ed, ee, gz, bA, gA int32
	var bB, w, gB, R, ef, gC, bC, gD, gE, gF, bD, eg, eh, gG, aj, bE int32
	var ei, ej, aI, ek, el, gH, gI, S, em, gJ, bF, gK, gL, gM, bG, en int32
	var eo, gN, ak, bH, ep, eq, aJ, bI, gO, j, gP, er, gQ, gR, gS, gT int32
	var gU, bJ, aK, gV, es, gW, gX, gY, gZ, g0, bK, et, al, eu, d, ev int32
	var g1, ew, ex, ey, ez, g2, bL, g3, g4, g5, bM, eA, eB, g6, k, g7 int32
	var T, eC, g8, bN, g9, ha, hb, bO, eD, eE, hc, am, bP, eF, eG, aL int32
	var eH, eI, bQ, eJ, hd, an int32
	_, _ = gU, g0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(c+3840)))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if eK == 0 {
		goto az
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	x = Fn1558(m, eL)
	a = m.M
	if x != 0 {
		goto aA
	}
	e = 0
z:
	if e == 0 {
		goto a
	}
	eR = m.G0
	y = eR - 16
	m.G0 = y
	bY = Fn3052(m, 16899350)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bY
	if bY != 0 {
		goto aB
	}
	ap = -1
e:
	m.G0 = y + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto A
	}
	Fn2144(m, e)
	a = m.M
A:
	if ap < 0 {
		goto a
	}
az:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if b5 == 0 {
		goto aC
	}
	l = Fn3047(m, b5, -1)
	a = m.M
	if l == 0 {
		goto a
	}
	eX = m.G0
	z = eX - 16
	m.G0 = z
	b6 = Fn3052(m, 16926706)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b6
	if b6 != 0 {
		goto aD
	}
	aq = -1
f:
	m.G0 = z + 16
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto B
	}
	Fn2144(m, l)
	a = m.M
B:
	if aq < 0 {
		goto a
	}
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if cd == 0 {
		goto aE
	}
	n = Fn3047(m, cd, -1)
	a = m.M
	if n == 0 {
		goto a
	}
	e3 = m.G0
	A = e3 - 16
	m.G0 = A
	ce = Fn3052(m, 16926700)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ce
	if ce != 0 {
		goto aF
	}
	ar = -1
g:
	m.G0 = A + 16
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto C
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto C
	}
	Fn2144(m, n)
	a = m.M
C:
	if ar < 0 {
		goto a
	}
aE:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if cl == 0 {
		goto aG
	}
	o = Fn3047(m, cl, -1)
	a = m.M
	if o == 0 {
		goto a
	}
	e9 = m.G0
	B = e9 - 16
	m.G0 = B
	cm = Fn3052(m, 16785159)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cm
	if cm != 0 {
		goto aH
	}
	as = -1
h:
	m.G0 = B + 16
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto D
	}
	Fn2144(m, o)
	a = m.M
D:
	if as < 0 {
		goto a
	}
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ct == 0 {
		goto aI
	}
	p = Fn3047(m, ct, -1)
	a = m.M
	if p == 0 {
		goto a
	}
	ff = m.G0
	C = ff - 16
	m.G0 = C
	cu = Fn3052(m, 16785069)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cu
	if cu != 0 {
		goto aJ
	}
	at = -1
i:
	m.G0 = C + 16
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto E
	}
	Fn2144(m, p)
	a = m.M
E:
	if at < 0 {
		goto a
	}
aI:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if cB == 0 {
		goto aK
	}
	q = Fn3047(m, cB, -1)
	a = m.M
	if q == 0 {
		goto a
	}
	fl = m.G0
	D = fl - 16
	m.G0 = D
	cC = Fn3052(m, 16785113)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cC
	if cC != 0 {
		goto aL
	}
	au = -1
j:
	m.G0 = D + 16
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto F
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto F
	}
	Fn2144(m, q)
	a = m.M
F:
	if au < 0 {
		goto a
	}
aK:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if cJ == 0 {
		goto aM
	}
	r = Fn3047(m, cJ, -1)
	a = m.M
	if r == 0 {
		goto a
	}
	fr = m.G0
	E = fr - 16
	m.G0 = E
	cK = Fn3052(m, 16785108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cK
	if cK != 0 {
		goto aN
	}
	av = -1
k:
	m.G0 = E + 16
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto G
	}
	Fn2144(m, r)
	a = m.M
G:
	if av < 0 {
		goto a
	}
aM:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if cR == 0 {
		goto aO
	}
	s = Fn3047(m, cR, -1)
	a = m.M
	if s == 0 {
		goto a
	}
	fx = m.G0
	F = fx - 16
	m.G0 = F
	cS = Fn3052(m, 16864676)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cS
	if cS != 0 {
		goto aP
	}
	aw = -1
l:
	m.G0 = F + 16
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto H
	}
	Fn2144(m, s)
	a = m.M
H:
	if aw < 0 {
		goto a
	}
aO:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if cZ == 0 {
		goto aQ
	}
	t = Fn3047(m, cZ, -1)
	a = m.M
	if t == 0 {
		goto a
	}
	fD = m.G0
	G = fD - 16
	m.G0 = G
	c0 = Fn3052(m, 16785093)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c0
	if c0 != 0 {
		goto aR
	}
	ax = -1
m:
	m.G0 = G + 16
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto I
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto I
	}
	Fn2144(m, t)
	a = m.M
I:
	if 0 <= ax {
		goto J
	}
a:
	an = -1
d:
	return an
aA:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if eM < 1 {
		goto K
	}
	bR = 0
	ao = bR
	bS = bR
aS:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+ao)))
	bT = Fn3047(m, eO, -1)
	a = m.M
	if bT != 0 {
		goto aT
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bV {
		aM = bU
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bW
	if bW != 0 {
		aM = bU
		goto n
	}
	Fn2144(m, x)
	a = m.M
	e = 0
	goto z
n:
	e = aM
	goto z
K:
	aM = x
	goto n
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(eP+ao))) = bT
	bX = bS + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if bX < eQ {
		ao = ao + 4
		bS = bX
		goto aS
	}
	goto K
aB:
	eS = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, eS, y+12)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if eT&32 != 0 {
		goto aU
	}
	if aN == 20193232 {
		goto aV
	}
	eU = Fn2627(m, aN, 20193232)
	a = m.M
	if eU == 0 {
		goto aW
	}
aV:
	eV = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eV, 16792923)
	a = m.M
	U = -1
L:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b1 {
		ap = U
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2
	if b2 != 0 {
		ap = U
		goto e
	}
	Fn2144(m, aP)
	a = m.M
	ap = U
	goto e
aU:
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
aX:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
aY:
	eW = Fn1792(m, b, aO, e)
	a = m.M
	U = eW
	goto L
aW:
	Fn4147(m, 16960634, 2799)
	a = m.M
	U = -1
	goto L
aD:
	eY = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, eY, z+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if eZ&32 != 0 {
		goto aZ
	}
	if aQ == 20193232 {
		goto a0
	}
	e0 = Fn2627(m, aQ, 20193232)
	a = m.M
	if e0 == 0 {
		goto a1
	}
a0:
	e1 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, e1, 16792923)
	a = m.M
	V = -1
M:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b9 {
		aq = V
		goto f
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca
	if ca != 0 {
		aq = V
		goto f
	}
	Fn2144(m, aS)
	a = m.M
	aq = V
	goto f
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
a2:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b8 + 1
a3:
	e2 = Fn1792(m, b, aR, l)
	a = m.M
	V = e2
	goto M
a1:
	Fn4147(m, 16960634, 2799)
	a = m.M
	V = -1
	goto M
aF:
	e4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, e4, A+12)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if e5&32 != 0 {
		goto a4
	}
	if aT == 20193232 {
		goto a5
	}
	e6 = Fn2627(m, aT, 20193232)
	a = m.M
	if e6 == 0 {
		goto a6
	}
a5:
	e7 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, e7, 16792923)
	a = m.M
	W = -1
N:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ch {
		ar = W
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ci
	if ci != 0 {
		ar = W
		goto g
	}
	Fn2144(m, aV)
	a = m.M
	ar = W
	goto g
a4:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cf + 1
a7:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cg + 1
a8:
	e8 = Fn1792(m, b, aU, n)
	a = m.M
	W = e8
	goto N
a6:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto N
aH:
	fa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fa, B+12)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if fb&32 != 0 {
		goto a9
	}
	if aW == 20193232 {
		goto ba
	}
	fc = Fn2627(m, aW, 20193232)
	a = m.M
	if fc == 0 {
		goto bb
	}
ba:
	fd = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fd, 16792923)
	a = m.M
	X = -1
O:
	aY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cp {
		as = X
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cq
	if cq != 0 {
		as = X
		goto h
	}
	Fn2144(m, aY)
	a = m.M
	as = X
	goto h
a9:
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bd:
	fe = Fn1792(m, b, aX, o)
	a = m.M
	X = fe
	goto O
bb:
	Fn4147(m, 16960634, 2799)
	a = m.M
	X = -1
	goto O
aJ:
	fg = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fg, C+12)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if fh&32 != 0 {
		goto be
	}
	if aZ == 20193232 {
		goto bf
	}
	fi = Fn2627(m, aZ, 20193232)
	a = m.M
	if fi == 0 {
		goto bg
	}
bf:
	fj = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fj, 16792923)
	a = m.M
	Y = -1
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cx {
		at = Y
		goto i
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cy
	if cy != 0 {
		at = Y
		goto i
	}
	Fn2144(m, a1)
	a = m.M
	at = Y
	goto i
be:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cv {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cv + 1
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
bi:
	fk = Fn1792(m, b, a0, p)
	a = m.M
	Y = fk
	goto P
bg:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Y = -1
	goto P
aL:
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fm, D+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if fn&32 != 0 {
		goto bj
	}
	if a2 == 20193232 {
		goto bk
	}
	fo = Fn2627(m, a2, 20193232)
	a = m.M
	if fo == 0 {
		goto bl
	}
bk:
	fp = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fp, 16792923)
	a = m.M
	Z = -1
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cF {
		au = Z
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cG
	if cG != 0 {
		au = Z
		goto j
	}
	Fn2144(m, a4)
	a = m.M
	au = Z
	goto j
bj:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD + 1
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cE + 1
bn:
	fq = Fn1792(m, b, a3, q)
	a = m.M
	Z = fq
	goto Q
bl:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto Q
aN:
	fs = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fs, E+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if ft&32 != 0 {
		goto bo
	}
	if a5 == 20193232 {
		goto bp
	}
	fu = Fn2627(m, a5, 20193232)
	a = m.M
	if fu == 0 {
		goto bq
	}
bp:
	fv = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fv, 16792923)
	a = m.M
	aa = -1
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		av = aa
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cO
	if cO != 0 {
		av = aa
		goto k
	}
	Fn2144(m, a7)
	a = m.M
	av = aa
	goto k
bo:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cL + 1
br:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bs:
	fw = Fn1792(m, b, a6, r)
	a = m.M
	aa = fw
	goto R
bq:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aa = -1
	goto R
aP:
	fy = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fy, F+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if fz&32 != 0 {
		goto bt
	}
	if a8 == 20193232 {
		goto bu
	}
	fA = Fn2627(m, a8, 20193232)
	a = m.M
	if fA == 0 {
		goto bv
	}
bu:
	fB = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fB, 16792923)
	a = m.M
	ab = -1
S:
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cV {
		aw = ab
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cW
	if cW != 0 {
		aw = ab
		goto l
	}
	Fn2144(m, ba)
	a = m.M
	aw = ab
	goto l
bt:
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cT + 1
bw:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
bx:
	fC = Fn1792(m, b, a9, s)
	a = m.M
	ab = fC
	goto S
bv:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ab = -1
	goto S
J:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	I = Fn1558(m, fQ)
	a = m.M
	if I != 0 {
		goto by
	}
	f = 0
T:
	if f == 0 {
		goto a
	}
	fW = m.G0
	J = fW - 16
	m.G0 = J
	dj = Fn3052(m, 16786657)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dj
	if dj != 0 {
		goto bz
	}
	aA = -1
o:
	m.G0 = J + 16
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto U
	}
	Fn2144(m, f)
	a = m.M
U:
	if aA < 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	K = Fn1558(m, f2)
	a = m.M
	if K != 0 {
		goto bA
	}
	g = 0
V:
	if g == 0 {
		goto a
	}
	f8 = m.G0
	L = f8 - 16
	m.G0 = L
	dx = Fn3052(m, 16786622)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dx
	if dx != 0 {
		goto bB
	}
	aC = -1
p:
	m.G0 = L + 16
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto W
	}
	Fn2144(m, g)
	a = m.M
W:
	if aC < 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	N = Fn1558(m, ge)
	a = m.M
	if N != 0 {
		goto bC
	}
	h = 0
X:
	if h == 0 {
		goto a
	}
	gk = m.G0
	O = gk - 16
	m.G0 = O
	dL = Fn3052(m, 16834879)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dL
	if dL != 0 {
		goto bD
	}
	aE = -1
q:
	m.G0 = O + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto Y
	}
	Fn2144(m, h)
	a = m.M
Y:
	if aE < 0 {
		goto a
	}
	P = Fn1776(m)
	a = m.M
	if P != 0 {
		goto bE
	}
	i = 0
Z:
	if i == 0 {
		goto a
	}
	gt = m.G0
	Q = gt - 16
	m.G0 = Q
	d8 = Fn3052(m, 16834869)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d8
	if d8 != 0 {
		goto bF
	}
	aH = -1
r:
	m.G0 = Q + 16
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto aa
	}
	Fn2144(m, i)
	a = m.M
aa:
	if aH < 0 {
		goto a
	}
	gz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[52]))
	if bA == gz {
		goto bG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gA != 0 {
		bB = bA
		goto bH
	}
bG:
	bB = 0
bH:
	if bB == 0 {
		goto bI
	}
	w = Fn3047(m, bB, -1)
	a = m.M
	if w == 0 {
		goto a
	}
	gB = m.G0
	R = gB - 16
	m.G0 = R
	ef = Fn3052(m, 16864709)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ef
	if ef != 0 {
		goto bJ
	}
	aI = -1
s:
	m.G0 = R + 16
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto ab
	}
	Fn2144(m, w)
	a = m.M
ab:
	if 0 <= aI {
		goto ac
	}
	goto a
aQ:
	fJ = 20198636
	fK = m.G0
	H = fK - 16
	m.G0 = H
	c7 = Fn3052(m, 16785093)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c7
	if c7 != 0 {
		goto bK
	}
	ay = -1
t:
	m.G0 = H + 16
	if ay < 0 {
		goto a
	}
	goto J
aR:
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fE, G+12)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if fF&32 != 0 {
		goto bL
	}
	if bb == 20193232 {
		goto bM
	}
	fG = Fn2627(m, bb, 20193232)
	a = m.M
	if fG == 0 {
		goto bN
	}
bM:
	fH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fH, 16792923)
	a = m.M
	ac = -1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c3 {
		ax = ac
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c4
	if c4 != 0 {
		ax = ac
		goto m
	}
	Fn2144(m, bd)
	a = m.M
	ax = ac
	goto m
bL:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c1 + 1
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c2 + 1
bP:
	fI = Fn1792(m, b, bc, t)
	a = m.M
	ac = fI
	goto ad
bN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ac = -1
	goto ad
bK:
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fL, H+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if fM&32 != 0 {
		goto bQ
	}
	if be == 20193232 {
		goto bR
	}
	fN = Fn2627(m, be, 20193232)
	a = m.M
	if fN == 0 {
		goto bS
	}
bR:
	fO = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, fO, 16792923)
	a = m.M
	ad = -1
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		ay = ad
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = db
	if db != 0 {
		ay = ad
		goto t
	}
	Fn2144(m, bg)
	a = m.M
	ay = ad
	goto t
bQ:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c8 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c8 + 1
bT:
	c9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < c9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = c9 + 1
bU:
	fP = Fn1792(m, b, bf, fJ)
	a = m.M
	ad = fP
	goto ae
bS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ad = -1
	goto ae
by:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if fR < 1 {
		goto af
	}
	dc = 0
	az = dc
	dd = dc
bV:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+az)))
	de = Fn3047(m, fT, -1)
	a = m.M
	if de != 0 {
		goto bW
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dg {
		bh = df
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dh
	if dh != 0 {
		bh = df
		goto u
	}
	Fn2144(m, I)
	a = m.M
	f = 0
	goto T
u:
	f = bh
	goto T
af:
	bh = I
	goto u
bW:
	fU = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(fU+az))) = de
	di = dd + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if di < fV {
		az = az + 4
		dd = di
		goto bV
	}
	goto af
bz:
	fX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, fX, J+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if fY&32 != 0 {
		goto bX
	}
	if bi == 20193232 {
		goto bY
	}
	fZ = Fn2627(m, bi, 20193232)
	a = m.M
	if fZ == 0 {
		goto bZ
	}
bY:
	f0 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, f0, 16792923)
	a = m.M
	ae = -1
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dm {
		aA = ae
		goto o
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dn
	if dn != 0 {
		aA = ae
		goto o
	}
	Fn2144(m, bk)
	a = m.M
	aA = ae
	goto o
bX:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dk {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dk + 1
b0:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dl + 1
b1:
	f1 = Fn1792(m, b, bj, f)
	a = m.M
	ae = f1
	goto ag
bZ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ae = -1
	goto ag
bA:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if f3 < 1 {
		goto ah
	}
	dq = 0
	aB = dq
	dr = dq
b2:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+aB)))
	ds = Fn3047(m, f5, -1)
	a = m.M
	if ds != 0 {
		goto b3
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		bl = dt
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		bl = dt
		goto v
	}
	Fn2144(m, K)
	a = m.M
	g = 0
	goto V
v:
	g = bl
	goto V
ah:
	bl = K
	goto v
b3:
	f6 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(f6+aB))) = ds
	dw = dr + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if dw < f7 {
		aB = aB + 4
		dr = dw
		goto b2
	}
	goto ah
bB:
	f9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, f9, L+12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if ga&32 != 0 {
		goto b4
	}
	if bm == 20193232 {
		goto b5
	}
	gb = Fn2627(m, bm, 20193232)
	a = m.M
	if gb == 0 {
		goto b6
	}
b5:
	gc = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, gc, 16792923)
	a = m.M
	af = -1
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dA {
		aC = af
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB
	if dB != 0 {
		aC = af
		goto p
	}
	Fn2144(m, bo)
	a = m.M
	aC = af
	goto p
b4:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dy {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dy + 1
b7:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dz + 1
b8:
	gd = Fn1792(m, b, bn, g)
	a = m.M
	af = gd
	goto ai
b6:
	Fn4147(m, 16960634, 2799)
	a = m.M
	af = -1
	goto ai
bC:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if gf < 1 {
		goto aj
	}
	dE = 0
	aD = dE
	dF = dE
b9:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+aD)))
	dG = Fn3047(m, gh, -1)
	a = m.M
	if dG != 0 {
		goto ca
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dI {
		bp = dH
		goto w
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ
	if dJ != 0 {
		bp = dH
		goto w
	}
	Fn2144(m, N)
	a = m.M
	h = 0
	goto X
w:
	h = bp
	goto X
aj:
	bp = N
	goto w
ca:
	gi = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(gi+aD))) = dG
	dK = dF + 1
	gj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if dK < gj {
		aD = aD + 4
		dF = dK
		goto b9
	}
	goto aj
bD:
	gl = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, gl, O+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if gm&32 != 0 {
		goto cb
	}
	if bq == 20193232 {
		goto cc
	}
	gn = Fn2627(m, bq, 20193232)
	a = m.M
	if gn == 0 {
		goto cd
	}
cc:
	gp = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, gp, 16792923)
	a = m.M
	ag = -1
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dO {
		aE = ag
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dP
	if dP != 0 {
		aE = ag
		goto q
	}
	Fn2144(m, bs)
	a = m.M
	aE = ag
	goto q
cb:
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dM + 1
ce:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dN + 1
cf:
	gq = Fn1792(m, b, br, h)
	a = m.M
	ag = gq
	goto ak
cd:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ag = -1
	goto ak
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if dS < 1 {
		goto cg
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	dT = dS
	bt = gr
ch:
	aF = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = Fn12697(m, aF, 61)
	a = m.M
	if bu != 0 {
		goto ci
	}
	bv = Fn3047(m, aF, -1)
	a = m.M
	if bv == 0 {
		goto c
	}
	dU = 20150616
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dV {
		u = dU
		v = bv
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dV + 1
	u = dU
	v = bv
al:
	gs = Fn1807(m, P, v, u)
	a = m.M
	if gs < 0 {
		ah = u
		aG = v
		goto am
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto an
	}
	Fn2144(m, v)
	a = m.M
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto ao
	}
	Fn2144(m, u)
	a = m.M
ao:
	d1 = dT + -1
	if d1 != 0 {
		dT = d1
		bt = bt + 4
		goto ch
	}
cg:
	i = P
	goto Z
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ap
	}
	Fn2144(m, P)
	a = m.M
ap:
	i = 0
	goto Z
am:
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		goto aq
	}
	Fn2144(m, aG)
	a = m.M
aq:
	if ah == 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d4 {
		goto c
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d5
	if d5 != 0 {
		goto c
	}
	Fn2144(m, ah)
	a = m.M
	goto c
ci:
	bw = Fn3047(m, aF, (bu-aF)>>2)
	a = m.M
	if bw == 0 {
		goto c
	}
	dW = Fn3047(m, bu+4, -1)
	a = m.M
	if dW != 0 {
		u = dW
		v = bw
		goto al
	}
	ah = 0
	aG = bw
	goto am
bF:
	gu = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, gu, Q+12)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if gv&32 != 0 {
		goto cj
	}
	if bx == 20193232 {
		goto ck
	}
	gw = Fn2627(m, bx, 20193232)
	a = m.M
	if gw == 0 {
		goto cl
	}
ck:
	gx = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, gx, 16792923)
	a = m.M
	ai = -1
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eb {
		aH = ai
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec
	if ec != 0 {
		aH = ai
		goto r
	}
	Fn2144(m, bz)
	a = m.M
	aH = ai
	goto r
cj:
	by = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d9 + 1
cm:
	ea = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ea + 1
cn:
	gy = Fn1792(m, b, by, i)
	a = m.M
	ai = gy
	goto ar
cl:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ai = -1
	goto ar
ac:
	bI = 20537608
	gO = m.G0
	j = gO - 32
	m.G0 = j
	gP = Fn2608(m, bI)
	a = m.M
	er = Fn1801(m, gP, 20294820)
	a = m.M
	if er != 0 {
		goto co
	}
	gQ = Fn4117(m)
	a = m.M
	if gQ != 0 {
		d = 0
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(j))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = gR
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[13]))
	gU = Fn4103(m, gT, 16858998, j)
	a = m.M
	d = gS
b:
	m.G0 = j + 32
	if d == 0 {
		goto a
	}
	ev = -1
	g1 = Fn5027(m, c, d)
	a = m.M
	if ev < g1 {
		goto cp
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		an = ev
		goto d
	}
	ex = -1
	ey = ew + ex
	*(*int32)(unsafe.Add(a, uint32(d))) = ey
	if ey != 0 {
		an = ex
		goto d
	}
	Fn2144(m, d)
	a = m.M
	return -1
bI:
	gH = 20198636
	gI = m.G0
	S = gI - 16
	m.G0 = S
	em = Fn3052(m, 16864709)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = em
	if em != 0 {
		goto cq
	}
	aJ = -1
x:
	m.G0 = S + 16
	if aJ < 0 {
		goto a
	}
	goto ac
bJ:
	gC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, gC, R+12)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+87))))
	if gD&32 != 0 {
		goto cr
	}
	if bC == 20193232 {
		goto cs
	}
	gE = Fn2627(m, bC, 20193232)
	a = m.M
	if gE == 0 {
		goto ct
	}
cs:
	gF = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, gF, 16792923)
	a = m.M
	aj = -1
as:
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ei {
		aI = aj
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ej
	if ej != 0 {
		aI = aj
		goto s
	}
	Fn2144(m, bE)
	a = m.M
	aI = aj
	goto s
cr:
	bD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eg {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eg + 1
cu:
	eh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eh {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eh + 1
cv:
	gG = Fn1792(m, b, bD, w)
	a = m.M
	aj = gG
	goto as
ct:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aj = -1
	goto as
cq:
	gJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, gJ, S+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if gK&32 != 0 {
		goto cw
	}
	if bF == 20193232 {
		goto cx
	}
	gL = Fn2627(m, bF, 20193232)
	a = m.M
	if gL == 0 {
		goto cy
	}
cx:
	gM = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, gM, 16792923)
	a = m.M
	ak = -1
at:
	bH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ep {
		aJ = ak
		goto x
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eq
	if eq != 0 {
		aJ = ak
		goto x
	}
	Fn2144(m, bH)
	a = m.M
	aJ = ak
	goto x
cw:
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cz:
	eo = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < eo {
		goto cA
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = eo + 1
cA:
	gN = Fn1792(m, b, bG, gH)
	a = m.M
	ak = gN
	goto at
cy:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ak = -1
	goto at
co:
	bJ = 0
	aK = Fn1656(m, er)
	a = m.M
	if aK < bJ {
		d = bJ
		goto b
	}
	gV = Fn2608(m, bI)
	a = m.M
	es = Fn1801(m, gV, 20294852)
	a = m.M
	if es != 0 {
		goto cB
	}
	gW = Fn4117(m)
	a = m.M
	if gW != 0 {
		d = bJ
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gX
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[13]))
	g0 = Fn4103(m, gZ, 16858998, j+16)
	a = m.M
	d = gY
	goto b
cB:
	bK = 0
	et = Fn1656(m, es)
	a = m.M
	if et < bK {
		d = bK
		goto b
	}
	al = Fn4222(m, bI, aK)
	a = m.M
	if al == 0 {
		d = bK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(al+8))) = et
	*(*int32)(unsafe.Add(a, uint32(al+12))) = -1
	if aK == 0 {
		goto au
	}
	eu = aK << 2
	if eu == 0 {
		goto au
	}
	base.MemoryFill(m, al+16, int32(0), eu)
au:
	d = al
	goto b
cp:
	ez = 20290096
	g2 = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = *(*int32)(unsafe.Add(a, uint32(g2+3840)))
	if bL != 0 {
		goto cC
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, g3, 16922840)
	a = m.M
	bM = -1
av:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aw
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aw
	}
	Fn2144(m, d)
	a = m.M
aw:
	if bM < 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if g6 == 0 {
		goto cD
	}
	k = 20150632
cE:
	if k == 0 {
		goto a
	}
	g7 = m.G0
	T = g7 - 16
	m.G0 = T
	eC = Fn3052(m, 16934218)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = eC
	if eC != 0 {
		goto cF
	}
	aL = -1
y:
	m.G0 = T + 16
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eI
	if eI != 0 {
		goto ax
	}
	Fn2144(m, k)
	a = m.M
ax:
	bQ = 0
	if aL < bQ {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if eJ == 0 {
		an = bQ
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(eJ+4)))
	if hd == 0 {
		an = bQ
		goto d
	}
	goto a
cG:
	bM = g5
	goto av
cC:
	if d == 0 {
		g4 = Fn1822(m, bL, ez, 0)
		a = m.M
		bM = g4 >> 31
		goto av
	}
	g5 = Fn1807(m, bL, ez, d)
	a = m.M
	goto cG
cD:
	k = 20150616
	goto cE
cF:
	g8 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, g8, T+12)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if g9&32 != 0 {
		goto cH
	}
	if bN == 20193232 {
		goto cI
	}
	ha = Fn2627(m, bN, 20193232)
	a = m.M
	if ha == 0 {
		goto cJ
	}
cI:
	hb = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, hb, 16792923)
	a = m.M
	am = -1
ay:
	bP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eF {
		aL = am
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eG
	if eG != 0 {
		aL = am
		goto y
	}
	Fn2144(m, bP)
	a = m.M
	aL = am
	goto y
cH:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eD {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eD + 1
cK:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eE + 1
cL:
	hc = Fn1792(m, b, bO, k)
	a = m.M
	am = hc
	goto ay
cJ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	am = -1
	goto ay
}
func Fn5652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, i, bH, ao, ap, bI, aq, v, ar, as, w, at, bJ, au, o, r int32
	var bK, bL, bM, av, bN, aw, ax, F, G, ay, bO, x, p, b, H, bP int32
	var bQ, az, I, J, s, K, aA, L, bR, j, N, bS, bT, O, aB, bU int32
	var P, bV, bW, Q, f, bX, bY, bZ, b0, b1, n, b2, aC, b3, b4, b5 int32
	var b6, b7, b8, b9, aD, ca, cb, cc, cd, ce, cf, g, R, cg, ch, S int32
	var aE, ci, T, cj, ck, U, l, cl, cm, cn, co, cp, V, cq, aF, cr int32
	var cs, ct, cu, y, aG, aH, W, cv, cw, X, c, cx, aI, cy, aJ, Y int32
	var aK, Z, aL, cz, cA, cB, cC, aM, aa, aN, ab, aO, aP, cD, z, t int32
	var cE, aQ, aR, cF, aS, cG, aT, aU, cH, aV, cI, aW, d, cJ, aX, cK int32
	var aY, aZ, ac, a0, a1, cL, cM, cN, a2, cO, cP, k, ad, a3, a4, cQ int32
	var cR, a5, cS, cT, cU, cV, a6, cW, cX, cY, cZ, a7, c0, c1, c2, c3 int32
	var c4, c5, c6, a8, c7, ae, A, af, a9, ba, c8, bb, c9, bc, bd, ag int32
	var ah, be, da, db, dc, dd, bf, bg, ai, bh, bi, de, B, df, bj, bk int32
	var dg, bl, dh, bm, bn, di, bo, dj, dk, h, dl, aj, bp, u, dm, dn int32
	var do, bq, dp, br, ak, bs, al, bt, dq, dr, ds, bu, dt, du, C, dv int32
	var bv, bw, dw, bx, dx, by, bz, dy, bA, dz, dA, dB, bB, dC, dD, dE int32
	var dF, am, dG, q, D, bC, bD, E, dH, dI, bE, an, bF, e int32
	_, _, _, _, _, _, _ = bY, cm, cB, cM, dc, dr, dC
	bG = m.G0
	i = bG - 16
	m.G0 = i
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bH == 0 {
		goto E
	}
	ao = Fn3114(m, l1, i)
	a = m.M
	if ao != 0 {
		goto F
	}
	ap = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bI + 88
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if v == ap {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
d:
	w = Fn3093(m, l1, 16999566, 16809078)
	a = m.M
	if w != 0 {
		goto G
	}
	e = -1
a:
	m.G0 = i + 16
	return e
k:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		e = p
		goto a
	}
	an = -1
	bF = bE + an
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		e = an
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = an
	goto a
l:
	if b == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto e
	}
	Fn2144(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	dH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if dH != 0 {
		goto H
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))) = b
I:
	e = -1
	goto a
n:
	dk = m.G0
	h = dk - 48
	m.G0 = h
	dl = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if dl != 0 {
		q = 0
		goto c
	}
	aj = -1
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	dm = Fn5677(m, bp, l1, u)
	a = m.M
	if dm < 0 {
		q = aj
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if dn < 4 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if do != 0 {
		goto K
	}
	ak = 1
	bs = 0
L:
	al = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bt = al + ak
	dq = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bt <= dq {
		C = al
		goto o
	}
	if al < ak^1073741823 {
		goto M
	}
	dr = Fn4137(m)
	a = m.M
	q = aj
c:
	m.G0 = h + 48
	e = q
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if G&32 == 0 {
		goto N
	}
	if G&64 != 0 {
		goto O
	}
	ay = 28
P:
	x = l1 + ay
Q:
	p = -1
	b = Fn743(m, F, 0)
	a = m.M
	if b == 0 {
		e = p
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if H == 0 {
		az = b
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bP == 0 {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H+20)))
	I = bQ
S:
	if F < 1 {
		aH = I
		goto T
	}
	J = x
	s = I
	K = x
	aA = F
	L = x
U:
	switch int32(uint32(G)>>2)&7 + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(j) < 65536 {
		g = j
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if N == 0 {
		O = b
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bS == 0 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N+20)))
	O = bT
q:
	aB = 0
	bU = Fn746(m, b, 9)
	a = m.M
	if bU < aB {
		f = aB
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if P == 0 {
		Q = b
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bV == 0 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Q = bW
r:
	f = Q + (s - O)
Y:
	if f == 0 {
		goto l
	}
	bX = 21852
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bX)
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[61]))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(j)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[61]))
	n = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>24)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(b2)
	aC = 4
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(j)>>20)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+aC))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(j)>>16)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+5))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, _consts[61]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(j)>>12)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+6))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, _consts[61]))
	aD = 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(j)>>(uint(aD)%32))&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+7))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, _consts[61]))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(j)>>(uint(aC)%32))&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+aD))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, _consts[61]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+j&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(ce)
	y = f + 10
s:
	aG = aA + -1
	if aG != 0 {
		J = J + 2
		s = y
		K = K + 1
		aA = aG
		L = L + 4
		goto U
	}
	aH = y
T:
	W = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if W == 0 {
		X = b
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cv == 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W+20)))
	X = cw
t:
	c = Fn744(m, b, aH-X)
	a = m.M
	if c == 0 {
		e = p
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if cx != 0 {
		goto ab
	}
	Y = 1
	aK = 0
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aL = Z + Y
	cz = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aL <= cz {
		z = Z
		goto u
	}
	if Z < Y^1073741823 {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = Fn1132(m, cA)
	a = m.M
	goto k
v:
	if 255 < r {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if bK < 4 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(r)
	bL = 140
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bL)
	av = 2
ae:
	bN = Fn5666(m, l0, i+7, av, au, r, o)
	a = m.M
	if o == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	if 0 <= bN {
		goto n
	}
	e = -1
	goto a
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	au = ao
	o = 0
	r = bJ
	goto v
G:
	at = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	au = w + 16
	o = w
	r = at
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	bM = 88
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bM)
	av = 5
	goto ae
N:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = bO
	goto Q
O:
	ay = 20
	goto P
p:
	I = az
	goto S
R:
	az = H + 16
	goto p
f:
	if uint32(g+-256) < 4294967041 {
		goto h
	}
	if 26 < uint32(g) {
		goto af
	}
	if int32(1)<<(uint(g)%32)&67118080 != 0 {
		goto h
	}
af:
	if g == 92 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(g)
	y = s + 1
	goto s
V:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	g = cf
	goto f
W:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	g = bR
	goto f
X:
	O = N + 16
	goto q
Z:
	Q = P + 16
	goto r
h:
	R = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if R == 0 {
		S = b
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cg == 0 {
		goto ag
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R+20)))
	S = ch
x:
	aE = 0
	ci = Fn746(m, b, 5)
	a = m.M
	if ci < aE {
		l = aE
		goto ah
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if T == 0 {
		U = b
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cj == 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T+20)))
	U = ck
y:
	l = U + (s - S)
ah:
	if l == 0 {
		goto l
	}
	cl = 30044
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cl)
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[61]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(g)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, _consts[61]))
	V = 15
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(g)>>8)&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(cq)
	aF = 4
	cr = *(*int32)(unsafe.Add(a, _consts[61]))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(g)>>(uint(aF)%32))&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+aF))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, _consts[61]))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+g&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+5))) = uint8(cu)
	y = l + 6
	goto s
ag:
	S = R + 16
	goto x
ai:
	U = T + 16
	goto y
aa:
	X = W + 16
	goto t
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cy = base.B2i32(aI == -1)
	if aI == -1 {
		goto aj
	}
	aJ = 1
ak:
	Y = aJ
	aK = cy
	goto ac
aj:
	aJ = 10
	goto ak
u:
	t = l0 + 32
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = cE + 16
	if aK == 0 {
		aU = z
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = z
	aR = aQ + z
	cF = -2
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(cF)
	*(*int64)(unsafe.Add(a, uint32(aR))) = -72340172838076674
	aS = l0 + 36
	cG = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cG + 9
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = aT
al:
	cH = 86
	*(*uint8)(unsafe.Add(a, uint32(aQ+aU))) = uint8(cH)
	aV = l0 + 36
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	aW = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if cJ != 0 {
		goto am
	}
	aZ = 0
	ac = d
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a1 = a0 + ac
	cL = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if a1 <= cL {
		goto z
	}
	if a0 < 1073741823-ac {
		goto ao
	}
	cM = Fn4137(m)
	a = m.M
	ae = -1
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= ae {
		goto ap
	}
	if 1073741823 < A {
		e = p
		goto a
	}
	af = -1
	a9 = A + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		e = af
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = af
	goto a
ad:
	cC = base.I32_div_s(aL, int32(2))
	aM = cC * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aM
	aa = l0 + 32
	aN = Fn779(m, aa, aM)
	a = m.M
	if -1 < aN {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	if aP != 0 {
		goto i
	}
	Fn2144(m, ab)
	a = m.M
i:
	if aN < 0 {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	z = cD
	goto u
am:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cK = base.B2i32(aX == -1)
	if aX == -1 {
		goto aq
	}
	aY = d
ar:
	aZ = cK
	ac = aY
	goto an
aq:
	aY = d + 9
	goto ar
z:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	k = cP + 16
	if aZ == 0 {
		goto as
	}
	ad = l0 + 36
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = a3
	a4 = k + a3
	cQ = -2
	*(*uint8)(unsafe.Add(a, uint32(a4)+8)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(a4))) = -72340172838076674
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR + 9
as:
	if 7 < d {
		goto at
	}
	if d < 1 {
		goto b
	}
	a5 = l0 + 36
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(k+cS))) = uint8(cT)
	if d == 1 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a5)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	*(*uint8)(unsafe.Add(a, uint32(k+cU+1))) = uint8(cV)
	if d == 2 {
		goto b
	}
	a6 = l0 + 36
	cW = *(*int32)(unsafe.Add(a, uint32(a6)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	*(*uint8)(unsafe.Add(a, uint32(k+cW+2))) = uint8(cX)
	if d == 3 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a6)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	*(*uint8)(unsafe.Add(a, uint32(k+cY+3))) = uint8(cZ)
	if d == 4 {
		goto b
	}
	a7 = l0 + 36
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	*(*uint8)(unsafe.Add(a, uint32(k+c0+4))) = uint8(c1)
	if d == 5 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	*(*uint8)(unsafe.Add(a, uint32(k+c2+5))) = uint8(c3)
	if d == 6 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	*(*uint8)(unsafe.Add(a, uint32(k+c4+6))) = uint8(c5)
b:
	a8 = l0 + 36
	c7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = c7 + d
	ae = d
	goto A
ao:
	cN = base.I32_div_s(a1, int32(2))
	a2 = cN * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = a2
	cO = Fn780(m, l0+32, a2)
	a = m.M
	if 0 <= cO {
		goto z
	}
	ae = -1
	goto A
at:
	if d == 0 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, k+c6, aW, d)
	goto b
ap:
	if 1073741823 < A {
		goto B
	}
	ba = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto B
	}
	Fn2144(m, c)
	a = m.M
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c8 != 0 {
		goto au
	}
	bd = 0
	ag = 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	be = ah + ag
	da = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if be <= da {
		B = ah
		goto C
	}
	if ah < ag^1073741823 {
		goto aw
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1132(m, db)
	a = m.M
	e = p
	goto a
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c9 = base.B2i32(bb == -1)
	if bb == -1 {
		goto ax
	}
	bc = 1
ay:
	bd = c9
	ag = bc
	goto av
ax:
	bc = 10
	goto ay
C:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = df + 16
	if bd == 0 {
		bn = B
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = B
	bk = bj + B
	dg = -2
	*(*uint8)(unsafe.Add(a, uint32(bk)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(bk))) = -72340172838076674
	bl = l0 + 36
	dh = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dh + 9
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = bm
az:
	di = 10
	*(*uint8)(unsafe.Add(a, uint32(bj+bn))) = uint8(di)
	bo = l0 + 36
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
	goto n
aw:
	dd = base.I32_div_s(be, int32(2))
	bf = dd * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bf
	bg = Fn779(m, t, bf)
	a = m.M
	if -1 < bg {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi
	if bi != 0 {
		goto j
	}
	Fn2144(m, ai)
	a = m.M
j:
	if bg < 0 {
		e = p
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	B = de
	goto C
J:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if dA != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	dB = 112
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dB)
	bB = h + 16
	dC = Fn4663(m, bB|1, 29, 17055605, h)
	a = m.M
	dD = Fn12685(m, bB)
	a = m.M
	am = dD
D:
	dG = Fn5649(m, l0, h+16, am)
	a = m.M
	q = dG >> 31
	goto c
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	dp = base.B2i32(bq == -1)
	if bq == -1 {
		goto aB
	}
	br = 1
aC:
	ak = br
	bs = dp
	goto L
aB:
	br = 10
	goto aC
o:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bv = dv + 16
	if bs == 0 {
		bz = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = C
	bw = bv + C
	dw = -2
	*(*uint8)(unsafe.Add(a, uint32(bw)+8)) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(bw))) = -72340172838076674
	bx = l0 + 36
	dx = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dx + 9
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = by
aD:
	dy = 148
	*(*uint8)(unsafe.Add(a, uint32(bv+bz))) = uint8(dy)
	bA = l0 + 36
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dz + 1
	q = 0
	goto c
M:
	ds = base.I32_div_s(bt, int32(2))
	bu = ds * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bu
	dt = Fn780(m, l0+32, bu)
	a = m.M
	if dt < 0 {
		q = aj
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	C = du
	goto o
aA:
	if !(255 < u) {
		*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(u)
		dE = 113
		*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dE)
		am = 2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = u
	dF = 114
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dF)
	am = 5
	goto D
m:
	goto I
H:
	Fn2365(m, b)
	a = m.M
	goto m
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = Fn4244(m, l1, l2, s, l3, 20446472, aA, aA, s, s, g+4)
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
	b = Fn571(m, W)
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
	f = 20252448
T:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
U:
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD == 20189268 {
		goto V
	}
	p = f
	bq = aD
W:
	if bq != 20182860 {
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
	Fn2144(m, p)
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
	c = Fn572(m, b)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
	a = m.M
	d = B
	goto a
V:
	aE = g + 12
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	if f != 0 {
		goto ab
	}
	Fn4147(m, 16960771, 604)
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
	e = Fn572(m, b)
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
	Fn2144(m, b)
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
	cv = Fn1648(m, o)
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
	aG = Fn507(m, f)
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
	Fn2144(m, i)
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
	Fn2144(m, aU)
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
	if cw != 20189268 {
		goto h
	}
	a0 = g + 12
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	if e != 0 {
		goto ap
	}
	Fn4147(m, 16960771, 604)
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
	x = Fn1648(m, o)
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
	Fn2144(m, e)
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
	a2 = Fn507(m, e)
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
	Fn2144(m, k)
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
	bj = Fn532(m, x, e)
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
	Fn2144(m, x)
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
	Fn2144(m, e)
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
	A = Fn572(m, b)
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
	if bA != 20182860 {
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
	Fn2144(m, c)
	a = m.M
E:
	r = base.F64_mul(r, cX)
	goto s
aa:
	cG = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	if ap == cG {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63]))) = cI + -1
	y = ap
F:
	Fn2197(m, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y+8))) = r
	bz = y
aE:
	d = bz
	goto a
aD:
	O = Fn2372(m, 16)
	a = m.M
	if O == 0 {
		cJ = Fn4137(m)
		a = m.M
		bz = cJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 20182860
	by = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < by {
		y = O
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = by + 1
	y = O
	goto F
aC:
	if bA != 20189268 {
		goto G
	}
	bD = g + 12
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	if c != 0 {
		goto aF
	}
	Fn4147(m, 16960771, 604)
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
	Fn2144(m, c)
	a = m.M
I:
	r = base.F64_mul(r, base.F64_convert_i32_s(as))
	goto s
G:
	cQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	if at == cQ {
		goto aG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62]))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63]))) = cS + -1
	z = at
J:
	Fn2197(m, z)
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
	Fn2144(m, c)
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
	bF = Fn507(m, c)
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
	Fn2144(m, l)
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
	bX = Fn532(m, q, c)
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
	Fn2144(m, q)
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
	Fn2144(m, c)
	a = m.M
N:
	if bX != 0 {
		ao = bX
		goto X
	}
	goto aB
aG:
	T = Fn2372(m, 16)
	a = m.M
	if T == 0 {
		cT = Fn4137(m)
		a = m.M
		q = cT
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 20182860
	bS = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bS {
		z = T
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = bS + 1
	z = T
	goto J
aM:
	n = 0
	goto c
ay:
	ca = Fn532(m, h, A)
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
	Fn2144(m, h)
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
	Fn2144(m, A)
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
	Fn2144(m, h)
	a = m.M
	n = aw
	goto c
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cp = Fn6206(m, l0, ar, at)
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
	Fn4147(m, 16960581, 265)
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
	k = 20198636
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aZ == 0 {
		r = k
		goto f
	}
	cF = Fn1799(m, aZ, k, D+12)
	a = m.M
	if cF != 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = Fn1807(m, cG, k, k)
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
	Fn2144(m, k)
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
	be = 20198636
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
	n = 20198636
X:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bK == 0 {
		w = n
		goto g
	}
	dd = Fn1799(m, bK, n, P+12)
	a = m.M
	if dd != 0 {
		goto Y
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	df = Fn1807(m, de, n, n)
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
	Fn2144(m, n)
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
	Fn2144(m, b)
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
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	if B == cy {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66]))) = cA + -1
	Fn2197(m, B)
	a = m.M
	o = B
ad:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Z = o + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = Z
	aS = o + -4
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | cB&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 20193444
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
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	if z == aA {
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67]))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68]))) = cu + -1
	Fn2197(m, z)
	a = m.M
	f = z
ag:
	if j != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
ai:
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aB = Fn4220(m, 20187664)
	a = m.M
	if aB == 0 {
		aF = aA
		goto s
	}
	f = aB
	goto ag
ah:
	aC = Fn2363(m, j, 4)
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
	Fn2144(m, f)
	a = m.M
t:
	cv = Fn4137(m)
	a = m.M
	aF = cv
	goto s
ac:
	aM = Fn4220(m, 20190240)
	a = m.M
	if aM != 0 {
		o = aM
		goto ad
	}
	Fn1777(m, 20193444)
	a = m.M
	aU = 0
	goto ae
q:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if dv == 0 {
		goto u
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[69]))
	if dx == dw {
		goto u
	}
	an = 0
	U = 20453936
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
	Fn2144(m, V)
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
	*(*int32)(unsafe.Add(a, uint32(ch+132))) = 2863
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
	Fn2144(m, b)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	b3 = 17037738
	am = 0
	do = m.G0
	g = do - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b3
	T = Fn4648(m, b3, am)
	a = m.M
	if T < am {
		h = am
		goto i
	}
	if T != 0 {
		goto al
	}
	h = 20198636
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
	Fn2144(m, h)
	a = m.M
	goto a
an:
	Fn6209(m, l0)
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
	Fn2144(m, c)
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
	Fn2144(m, i)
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
	Fn2144(m, b)
	a = m.M
	goto a
x:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if dh == 0 {
		goto y
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[69]))
	if dj == di {
		goto y
	}
	R = 20453936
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
	Fn2144(m, S)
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
	*(*int32)(unsafe.Add(a, uint32(bS+132))) = 2863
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
	Fn2144(m, b)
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
	Fn2144(m, Q)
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
	l = 20198636
as:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bn == 0 {
		c = l
		goto k
	}
	cY = Fn1799(m, bn, l, K+12)
	a = m.M
	if cY != 0 {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c0 = Fn1807(m, cZ, l, l)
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
	Fn2144(m, l)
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
	i = 20198636
av:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if c7&32 != 0 {
		goto aw
	}
	if aj == 20193232 {
		goto ax
	}
	c8 = Fn2627(m, aj, 20193232)
	a = m.M
	if c8 == 0 {
		goto ay
	}
ax:
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, c9, 16792923)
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
	Fn2144(m, c)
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
	Fn2144(m, i)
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
	cR = *(*int32)(unsafe.Add(a, _consts[69]))
	if cR == cQ {
		goto E
	}
	ae = 0
	H = 20453936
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
	Fn2144(m, I)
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
	*(*int32)(unsafe.Add(a, uint32(bk+132))) = 2863
aA:
	goto a
R:
	cE = Fn12685(m, aa)
	a = m.M
	aY = Fn3123(m, aa, cE, 16798100)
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
	bd = Fn3050(m, d, bc, 0, 16798100, 0)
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
	cX = Fn12685(m, af)
	a = m.M
	bm = Fn3123(m, af, cX, 16798100)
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
	bB = Fn3050(m, e, bA, 0, 16798100, 0)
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
	da = Fn1792(m, b, c, i)
	a = m.M
	ak = da
	goto B
ay:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ak = -1
	goto B
W:
	dc = Fn12685(m, l1)
	a = m.M
	bJ = Fn3123(m, l1, dc, 16798100)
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
		dq = Fn4649(m, g+8, g+4)
		a = m.M
		h = dq
		goto i
	}
	dr = Fn4650(m, g+8, g+4, 0, T)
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
	x = Fn861(m, p, h, 0)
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
	Fn2144(m, p)
	a = m.M
F:
	if x != 0 {
		goto aM
	}
	Fn5137(m, 16794284, 16961100, 518)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	du = Fn8305(m, dt, 0)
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
	Fn2144(m, h)
	a = m.M
G:
	if x == 0 {
		Fn6209(m, l0)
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
	Fn2144(m, x)
	a = m.M
	goto a
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a0, v, w, H, o, x, c, a1, a2, ad, a3, a4, i, I, a5, a6 int32
	var J, ae, a7, a8, a9, K, af, L, ag, ba, j, bb, bc, ah, bd, be int32
	var k, N, bf, bg, O, ai, p, P, aj, ak, bh, d, Q, al, am, an int32
	var y, R, bi, q, bj, bk, ao, bl, bm, l, S, bn, bo, T, ap, bp int32
	var bq, aq, br, bs, n, U, bt, bu, V, ar, as, at, bv, bw, au, bx int32
	var by, e, av, r, aw, bz, bA, bB, bC, z, A, W, bD, bE, bF, ax int32
	var bG, ay, az, aA, bH, bI, bJ, aB, bK, bL, f, aC, s, aD, bM, bN int32
	var bO, bP, B, C, X, bQ, bR, bS, aE, bT, aF, aG, aH, bU, bV, bW int32
	var aI, bX, bY, g, aJ, t, aK, bZ, b0, b1, b2, D, E, Y, b3, b4 int32
	var b5, aL, b6, aM, aN, aO, b7, b8, b9, aP, ca, cb, h, aQ, u, aR int32
	var cc, cd, ce, cf, F, G, Z, cg, ch, ci, aS, cj, aT, aU, aV, ck int32
	var b, aW, aa, ab, cl, aX, aY, aZ, ac int32
	if !(1 <= l3) {
		return 0
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = l4 + 12
	w = l4 + 16
	H = l3
	o = a0
x:
	x = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	c = x & 255
	if x < 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a1) < uint32(c) {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a2-ad {
		i = ad
		goto d
	}
z:
	a3 = Fn2996(m, l4, 1, c)
	a = m.M
	if 0 <= a3 {
		goto A
	}
	ae = -1
B:
	if ae < 0 {
		goto C
	}
	aa = -1
	ab = 1
e:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = cl + ab
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	aY = 0
	aZ = H + aa
	if aY < aZ {
		H = aZ
		o = aX
		goto x
	}
	ac = aY
f:
	return ac
y:
	if H != 1 {
		goto D
	}
	return -2
C:
	return -4
d:
	I = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a5 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(I+i<<2))) = c
	J = i
g:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = J + 1
	ae = 0
	goto B
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = a4
	goto d
F:
	*(*uint16)(unsafe.Add(a, uint32(I+i<<1))) = uint16(c)
	J = i
	goto g
E:
	*(*uint8)(unsafe.Add(a, uint32(I+i))) = uint8(c)
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	J = a6
	goto g
D:
	if uint32((x+55)&255) < 253 {
		goto G
	}
	if 4294967238 < uint32(x) {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if 160 < uint32(a7) {
		goto b
	}
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+20)))
	K = a9 + c<<3
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if uint32(L) < uint32(ag) {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	if uint32(ba) < uint32(L) {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(af+(L-ag)<<1))))
	if j == 65534 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bb) < uint32(j) {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bc-ah {
		k = ah
		goto h
	}
H:
	bd = Fn2996(m, l4, 1, j)
	a = m.M
	if 0 <= bd {
		goto I
	}
	ai = -1
J:
	if !(0 <= ai) {
		return -4
	}
i:
	aa = -2
	ab = 2
	goto e
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	P = c << 3
	aj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	if aj == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[71]))))
	if uint32(p) < uint32(ak) {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[72]))))
	if uint32(bh) < uint32(p) {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(aj+(p-ak)<<1))))
	if d == 65534 {
		goto c
	}
	Q = c*191 + p
	al = Q + -25849
	if 4966 <= uint32(al) {
		goto K
	}
	y = al
	R = 17850992
j:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(y)>>3)))))
	if int32(uint32(bi)>>(uint(y&7)%32))&1 == 0 {
		goto L
	}
	q = d | 131072
	bj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bj) < uint32(q) {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bk-ao {
		l = ao
		goto k
	}
M:
	bl = Fn2996(m, l4, 1, q)
	a = m.M
	if 0 <= bl {
		goto N
	}
	ap = -1
O:
	if 0 <= ap {
		goto i
	}
	return -4
h:
	N = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bf + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N+k<<2))) = j
	O = k
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = O + 1
	ai = 0
	goto J
I:
	be = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = be
	goto h
Q:
	*(*uint16)(unsafe.Add(a, uint32(N+k<<1))) = uint16(j)
	O = k
	goto l
P:
	*(*uint8)(unsafe.Add(a, uint32(N+k))) = uint8(j)
	bg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	O = bg
	goto l
c:
	as = 1
	at = c<<8 | p
	switch at + -34914 {
	case 0:
		goto R
	case 1:
		ac = as
		goto f
	case 2:
		goto S
	default:
	}
	switch at + -34979 {
	case 0:
		goto T
	default:
		ac = as
		goto f
	case 2:
		goto U
	}
K:
	am = Q + -37979
	if !(476 <= uint32(am)) {
		y = am
		R = 17851744
		goto j
	}
	an = Q + -47773
	if !(uint32(an) <= 995) {
		return -3
	}
	y = an
	R = 17851616
	goto j
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bp) < uint32(d) {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bq-aq {
		n = aq
		goto m
	}
V:
	br = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= br {
		goto W
	}
	ar = -1
X:
	if 0 <= ar {
		goto i
	}
	return -4
k:
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bn + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+l<<2))) = q
	T = l
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = T + 1
	ap = 0
	goto O
N:
	bm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = bm
	goto k
Z:
	*(*uint16)(unsafe.Add(a, uint32(S+l<<1))) = uint16(q)
	T = l
	goto n
Y:
	*(*uint8)(unsafe.Add(a, uint32(S+l))) = uint8(q)
	bo = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	T = bo
	goto n
m:
	U = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bt + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+n<<2))) = d
	V = n
o:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = V + 1
	ar = 0
	goto X
W:
	bs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bs
	goto m
ab:
	*(*uint16)(unsafe.Add(a, uint32(U+n<<1))) = uint16(d)
	V = n
	goto o
aa:
	*(*uint8)(unsafe.Add(a, uint32(U+n))) = uint8(d)
	bu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	V = bu
	goto o
a:
	aW = 2
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = b + aW
	aa = -2
	ab = aW
	goto e
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b8) < 780 {
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < b9-aP {
		h = aP
		goto p
	}
ac:
	ca = Fn2996(m, l4, 2, 780)
	a = m.M
	if 0 <= ca {
		goto ad
	}
	return -4
T:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bV) < 772 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bW-aI {
		g = aI
		goto q
	}
ae:
	bX = Fn2996(m, l4, 2, 772)
	a = m.M
	if 0 <= bX {
		goto af
	}
	return -4
S:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bI) < 780 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bJ-aB {
		f = aB
		goto r
	}
ag:
	bK = Fn2996(m, l4, 2, 780)
	a = m.M
	if 0 <= bK {
		goto ah
	}
	return -4
R:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) < 772 {
		goto ai
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bw-au {
		e = au
		goto s
	}
ai:
	bx = Fn2996(m, l4, 2, 772)
	a = m.M
	if 0 <= bx {
		goto aj
	}
	return -4
s:
	av = l4 + 4
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = l4 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch bz + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r+e<<2))) = 202
	z = e
	A = r
am:
	W = z + 1
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch bD + -1 {
	case 0:
		goto an
	case 1:
		ay = z
		az = A
		aA = W
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(A+W<<2))) = 772
	b = z
	goto a
aj:
	by = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = by
	goto s
t:
	bH = 772
	*(*uint16)(unsafe.Add(a, uint32(az+aA<<1))) = uint16(bH)
	b = ay
	goto a
al:
	ax = 1
	bG = 202
	*(*uint16)(unsafe.Add(a, uint32(r+e<<(uint(ax)%32)))) = uint16(bG)
	ay = e
	az = r
	aA = e + ax
	goto t
ak:
	bA = 202
	*(*uint8)(unsafe.Add(a, uint32(r+e))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	z = bB
	A = bC
	goto am
an:
	bE = 4
	*(*uint8)(unsafe.Add(a, uint32(A+W))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = bF
	goto a
r:
	aC = l4 + 4
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = l4 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch bM + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s+f<<2))) = 202
	B = f
	C = s
aq:
	X = B + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch bQ + -1 {
	case 0:
		goto ar
	case 1:
		aF = B
		aG = C
		aH = X
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(C+X<<2))) = 780
	b = B
	goto a
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = bL
	goto r
u:
	bU = 780
	*(*uint16)(unsafe.Add(a, uint32(aG+aH<<1))) = uint16(bU)
	b = aF
	goto a
ap:
	aE = 1
	bT = 202
	*(*uint16)(unsafe.Add(a, uint32(s+f<<(uint(aE)%32)))) = uint16(bT)
	aF = f
	aG = s
	aH = f + aE
	goto u
ao:
	bN = 202
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = bO
	C = bP
	goto aq
ar:
	bR = 12
	*(*uint8)(unsafe.Add(a, uint32(C+X))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = bS
	goto a
q:
	aJ = l4 + 4
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = l4 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch bZ + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = 234
	D = g
	E = t
au:
	Y = D + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch b3 + -1 {
	case 0:
		goto av
	case 1:
		aM = D
		aN = E
		aO = Y
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(E+Y<<2))) = 772
	b = D
	goto a
af:
	bY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = bY
	goto q
v:
	b7 = 772
	*(*uint16)(unsafe.Add(a, uint32(aN+aO<<1))) = uint16(b7)
	b = aM
	goto a
at:
	aL = 1
	b6 = 234
	*(*uint16)(unsafe.Add(a, uint32(t+g<<(uint(aL)%32)))) = uint16(b6)
	aM = g
	aN = t
	aO = g + aL
	goto v
as:
	b0 = 234
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = b1
	E = b2
	goto au
av:
	b4 = 4
	*(*uint8)(unsafe.Add(a, uint32(E+Y))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = b5
	goto a
p:
	aQ = l4 + 4
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = l4 + 8
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	switch cc + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+h<<2))) = 234
	F = h
	G = u
ay:
	Z = F + 1
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	switch cg + -1 {
	case 0:
		goto az
	case 1:
		aT = F
		aU = G
		aV = Z
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G+Z<<2))) = 780
	b = F
	goto a
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = cb
	goto p
w:
	ck = 780
	*(*uint16)(unsafe.Add(a, uint32(aU+aV<<1))) = uint16(ck)
	b = aT
	goto a
ax:
	aS = 1
	cj = 234
	*(*uint16)(unsafe.Add(a, uint32(u+h<<(uint(aS)%32)))) = uint16(cj)
	aT = h
	aU = u
	aV = h + aS
	goto w
aw:
	cd = 234
	*(*uint8)(unsafe.Add(a, uint32(u+h))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = ce
	G = cf
	goto ay
az:
	ch = 12
	*(*uint8)(unsafe.Add(a, uint32(G+Z))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = ci
	goto a
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = Fn4244(m, ae, l, l2, n, 20475224, n, 7, n, n, d)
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
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	if aF != 0 {
		goto K
	}
	Fn4734(m, 16797927, 16865884)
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
	aI = Fn4775(m, aF)
	a = m.M
	if aI == aH {
		goto e
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	bS = Fn1799(m, aI, 20285524, f+8)
	a = m.M
	if bS < aJ {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am == 0 {
		goto c
	}
	if am == 20198636 {
		goto c
	}
	bT = Fn3366(m, am, f+12)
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
	Fn2144(m, an)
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
	L = Fn3052(m, 16920845)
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
	if bU != 20198636 {
		goto g
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bV
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = aN
	if aN != 0 {
		goto g
	}
	Fn2144(m, 20198636)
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
	Fn2144(m, ao)
	a = m.M
	goto c
O:
	bW = Fn4396(m, L)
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
	Fn2144(m, L)
	a = m.M
r:
	ap = bW
	goto P
L:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	e = 0
	p = Fn1648(m, e)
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
	at = Fn6980(m, P, l0)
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
	Fn2144(m, V)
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
	Fn2144(m, N)
	a = m.M
	y = b
	goto b
Q:
	aV = Fn6979(m, 16845996, p, E, 20252448, d+40)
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
	Fn2144(m, p)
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
	aY = Fn6979(m, 16846120, q, F, bX, d+40)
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
	Fn2144(m, q)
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
	a1 = Fn6979(m, 16846166, r, H, bY, d+40)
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
	Fn2144(m, r)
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
	a4 = Fn6979(m, 16841830, s, I, bZ, d+40)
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
	Fn2144(m, s)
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
	a7 = Fn6979(m, 16809668, t, J, b0, d+40)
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
	Fn2144(m, t)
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
	ba = Fn6979(m, 16803841, u, G, b1, d+40)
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
	Fn2144(m, u)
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
	bd = Fn6979(m, 16837817, v, K, b2, d+40)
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
	Fn2144(m, v)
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
	bh = Fn524(m, c, 20252448, 52)
	a = m.M
	if bh != 20199428 {
		x = bh
		goto ai
	}
	b4 = 0
	bi = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[73])) = bj
	if bj != 0 {
		goto B
	}
	Fn2144(m, 20199428)
	a = m.M
B:
	b5 = *(*int32)(unsafe.Add(a, _consts[74]))
	bk = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+bk)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+bk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 17051450
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ca = Fn4103(m, b9, 17045799, w)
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
	O = Fn1648(m, base.I32_trunc_sat_f64_s(bL))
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
	bn = Fn2163(m, x)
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
	Fn2144(m, x)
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
	bv = Fn531(m, c, O)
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
	Fn2144(m, O)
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
	Fn2144(m, c)
	a = m.M
H:
	if bv == 0 {
		b = e
		goto a
	}
	P = bv
	goto af
}
func Fn7085(m *base.Module, l0 int32, l1 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, _consts[13]))
	if l1 != 20198636 {
		goto u
	}
	W = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(n))) = 16802756
	bl = Fn4103(m, bi, 16847981, n)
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
	bo = Fn4136(m)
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
	Fn4147(m, 16960939, 2441)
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
	bC = Fn4136(m)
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
	Fn2144(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = Fn4103(m, bK, 16983450, b)
	a = m.M
	j = bJ
	goto b
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	W = bk
	goto v
g:
	k = Fn3114(m, f, b+108)
	a = m.M
	if k != 0 {
		goto H
	}
	ay = 0
	bM = *(*int32)(unsafe.Add(a, _consts[75]))
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if az == ay {
		aA = ay
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bO
I:
	bP = Fn4118(m, aA, bM)
	a = m.M
	if bP == 0 {
		goto h
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = Fn4103(m, b9, 16983450, b+16)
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
	Fn2144(m, f)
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
	s = Fn3042(m, ab, ah)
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
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, bE, 16929449)
	a = m.M
	p = -1
	goto d
aa:
	if ao != 20225472 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bH, 16950517)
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
	Fn4116(m, bI, 16929681)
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
	bU = Fn7010(m, k, c, b+104, b+100, b+96)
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
	O = Fn7045(m, aJ+N, aM, b+92, b+88, b+84, b+80, b+76, b+72)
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
	h = Fn7046(m, aO, aP, aN)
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
	if l0 != 20477916 {
		goto az
	}
	b5 = Fn6954(m, v, u, A, w, x, y, z, h, 0, 20477916)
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
	Fn2144(m, h)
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
	Fn4116(m, b8, 17000975)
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
	Fn2144(m, h)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[76])))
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
	B = Fn4651(m, 16984605, a0)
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
	b7 = Fn861(m, l0, B, 0)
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
	Fn2144(m, B)
	a = m.M
s:
	a3 = b7
	goto aG
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cU, b, cV, H, aK, cW, cX, cY, cZ, c0, I, g, aL, c1, ac, aM int32
	var c2, c3, c4, c5, A, c6, J, aN, aO, r, s, c7, c8, aP, c9, da int32
	var db, dc, dd, de, aQ, aR, ad, aS, aT, aU, ae, af, df, dg, aV, aW int32
	var B, dh, di, K, L, dj, dk, aX, aY, ag, C, aZ, a0, a1, a2, a3 int32
	var ah, a4, dl, a5, dm, D, dn, ai, aj, ak, j, do, dp, dq, al, a6 int32
	var a7, c, am, a8, dr, h, a9, ba, bb, bc, t, bd, be, ds, N, dt int32
	var bf, du, dv, an, ao, bg, bh, bi, ap, bj, dw, bk, bl, bm, bn, bo int32
	var aq, bp, O, dx, P, dy, dz, dA, ar, as, bq, br, bs, at, bt, dB int32
	var bu, bv, bw, bx, by, u, bz, bA, dC, Q, bB, dD, dE, dF, au, av int32
	var bC, bD, bE, aw, bF, dG, bG, bH, i, bI, bJ, dH, dI, dJ, dK, n int32
	var dL, dM, R, S, dN, dO, bK, bL, ax, E, bM, bN, bO, bP, bQ, ay int32
	var bR, dP, bS, dQ, d, bT, az, bU, bV, bW, e, aA, T, dR, aB, bX int32
	var bY, dS, aC, bZ, b0, dT, o, v, U, dU, aD, dV, dW, b1, F, V int32
	var dX, b2, b3, b4, b5, b6, w, b7, b8, dY, b9, ca, cb, dZ, cc, d0 int32
	var W, p, cd, ce, aE, cf, cg, ch, d1, d2, d3, ci, cj, ck, k, cl int32
	var x, X, d4, aF, d5, d6, cm, G, Y, d7, cn, co, cp, cq, cr, y int32
	var cs, ct, d8, cu, cv, cw, d9, cx, ea, Z, q, cy, cz, aG, cA, cB int32
	var aH, cC, eb, ec, cD, ed, ee, cE, ef, eg, cF, l, cG, aI, cH, cI int32
	var eh, ei, cJ, cK, f, cL, ej, aa, aJ, cM, cN, ab, ek, cO, cP, cQ int32
	var cR, cS, el, cT, em, z int32
	_ = c0
	cU = m.G0
	b = cU - 16
	m.G0 = b
	if l2 == 0 {
		goto x
	}
	cV = m.G0
	H = cV - 16
	m.G0 = H
	aK = 1
	if l2 == 0 {
		I = aK
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cW == 20190240 {
		goto y
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	I = 0
i:
	m.G0 = H + 16
	if I == 0 {
		goto a
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 < g {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aL = 1
	c1 = m.G0
	ac = c1 - 16
	m.G0 = ac
	aM = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if c3&aM != 0 {
		goto A
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c5, 16924280)
	a = m.M
	B = c4
f:
	m.G0 = ac + 16
	if B == 0 {
		goto a
	}
z:
	if g != 0 {
		goto B
	}
	D = 20309452
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D == 0 {
		goto a
	}
	if g < 1 {
		goto l
	}
	dn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = dn
C:
	ak = aj << 2
	j = *(*int32)(unsafe.Add(a, uint32(l1+16+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	do = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if dp&16 != 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, dq, 16902766)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	if a7 != 0 {
		goto a
	}
	Fn2144(m, al)
	a = m.M
a:
	z = 0
b:
	m.G0 = b + 16
	return z
y:
	cX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if cX == 0 {
		I = aK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 16865080
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[13]))
	c0 = Fn4103(m, cZ, 16806929, H)
	a = m.M
	I = cY
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c6 = Fn4245(m, 16865080, A, aL, aL)
	a = m.M
	if c6 == 0 {
		B = 0
		goto f
	}
	J = 1
	if A < J {
		B = J
		goto f
	}
	aN = A & 3
	if uint32(A) < 4 {
		aS = 0
		aT = b
		goto E
	}
	aO = 0
	r = l1 + 28
	s = b
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	c8 = *(*int32)(unsafe.Add(a, uint32(r+-12)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	aP = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(s+aP)))
	da = *(*int32)(unsafe.Add(a, uint32(r+-8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(s+12)))
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	aQ = 16
	aR = s + aQ
	ad = aO + aP
	if A&2147483644 != ad {
		aO = ad
		r = r + aQ
		s = aR
		goto F
	}
	if aN == 0 {
		B = J
		goto f
	}
	aS = ad
	aT = aR
E:
	aU = aN
	ae = aS<<2 + l1 + 16
	af = aT
G:
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	aV = 4
	aW = aU + -1
	if aW != 0 {
		aU = aW
		ae = ae + aV
		af = af + aV
		goto G
	}
	B = J
	goto f
B:
	if !(-1 < g) {
		Fn4147(m, 16960884, 40)
		a = m.M
		D = 0
		goto j
	}
	if 20 < uint32(g) {
		goto H
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	K = di + g<<3
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	if L == dh {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9]))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = dk + -1
	Fn2197(m, L)
	a = m.M
	ag = L
I:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = -1
	C = ag
J:
	aZ = g << 2
	if aZ == 0 {
		goto K
	}
	base.MemoryFill(m, C+16, int32(0), aZ)
K:
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ah = C + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = ah
	a4 = C + -4
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | dl&3
	a5 = a0 + 3824
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ah
	D = C
	goto j
n:
	D = 0
	goto j
L:
	aY = Fn4137(m)
	a = m.M
	if aY != 0 {
		C = aY
		goto J
	}
	goto n
m:
	aX = Fn4222(m, 20216096, g)
	a = m.M
	if aX != 0 {
		ag = aX
		goto I
	}
	goto n
H:
	if 536870907 < uint32(g) {
		goto L
	}
	goto m
l:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	cF = 4
	l = *(*int32)(unsafe.Add(a, uint32(eg+cF)))
	cG = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+84)))
	cH = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aI&cF == cG {
		cK = cH
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l+444)))
	eh = *(*int32)(unsafe.Add(a, uint32(cI+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	cJ = eh + ei
	cK = cH + cJ<<2 + (cJ+3)&-4 + 4
M:
	f = Fn4221(m, cK, (int32(uint32(aI)>>14)&1+base.B2i32(aI&24 != cG))<<3)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cL + 1
N:
	Fn2197(m, f)
	a = m.M
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	if ej&4 == 0 {
		goto o
	}
	Fn1893(m, f, l)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto O
	}
	aJ = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		z = aJ
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		z = aJ
		goto b
	}
	Fn2144(m, aa)
	a = m.M
	z = aJ
	goto b
D:
	c = *(*int32)(unsafe.Add(a, uint32(j+8)))
	am = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if am&32 == 0 {
		goto P
	}
	if am&64 != 0 {
		goto Q
	}
	a8 = 28
R:
	h = j + a8
S:
	if c < 1 {
		goto T
	}
	a9 = int32(uint32(am)>>2)&7 + -1
	switch a9 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	bw = c & 3
	bx = 0
	if uint32(c) < 4 {
		bC = bx
		bD = bx
		goto W
	}
	by = 0
	u = h
	bz = by
	bA = by
X:
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = 46
	bB = 4
	dD = *(*int32)(unsafe.Add(a, uint32(u+bB)))
	dE = *(*int32)(unsafe.Add(a, uint32(u+8)))
	dF = *(*int32)(unsafe.Add(a, uint32(u+12)))
	au = bA + base.B2i32(dC == Q) + base.B2i32(dD == Q) + base.B2i32(dE == Q) + base.B2i32(dF == Q)
	av = bz + bB
	if c&2147483644 != av {
		u = u + 16
		bz = av
		bA = au
		goto X
	}
	if bw == 0 {
		i = au
		goto c
	}
	bC = av
	bD = au
W:
	bE = bw
	aw = h + bC<<2
	bF = bD
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = bF + base.B2i32(dG == 46)
	bH = bE + -1
	if bH != 0 {
		bE = bH
		aw = aw + 4
		bF = bG
		goto Y
	}
	i = bG
c:
	if i != 0 {
		goto Z
	}
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bI + 1
aa:
	bJ = b + 8
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dI = Fn3053(m, ai, dH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ+ak+16))) = dK
ab:
	cE = aj + 1
	if cE != g {
		aj = cE
		goto C
	}
	goto l
P:
	dr = *(*int32)(unsafe.Add(a, uint32(j+28)))
	h = dr
	goto S
Q:
	a8 = 20
	goto R
Z:
	n = i + 1
	if n != 0 {
		goto ac
	}
	d = 20309452
k:
	if d == 0 {
		goto ad
	}
	if 1 <= i {
		goto ae
	}
	bT = 0
	k = bT
	cl = bT
af:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if k != 0 {
		goto p
	}
	if c < X {
		goto p
	}
	d4 = Fn3182(m, x)
	a = m.M
	q = d4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if q != 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB
	if cB != 0 {
		goto a
	}
	aH = aG
r:
	Fn2144(m, aH)
	a = m.M
	z = 0
	goto b
U:
	bm = c & 3
	bn = 0
	if uint32(c) < 4 {
		bq = bn
		br = bn
		goto ah
	}
	bo = 0
	aq = bo
	bp = bo
ai:
	O = h + aq
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = 46
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	ar = bp + base.B2i32(dx == P) + base.B2i32(dy == P) + base.B2i32(dz == P) + base.B2i32(dA == P)
	as = aq + 4
	if c&2147483644 != as {
		aq = as
		bp = ar
		goto ai
	}
	if bm == 0 {
		i = ar
		goto c
	}
	bq = as
	br = ar
ah:
	bs = bm
	at = h + bq
	bt = br
aj:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = bt + base.B2i32(dB == 46)
	bv = bs + -1
	if bv != 0 {
		bs = bv
		at = at + 1
		bt = bu
		goto aj
	}
	i = bu
	goto c
V:
	ba = c & 3
	bb = 0
	if uint32(c) < 4 {
		bg = bb
		bh = bb
		goto ak
	}
	bc = 0
	t = h
	bd = bc
	be = bc
al:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	N = 46
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	bf = 4
	du = int32(*(*uint16)(unsafe.Add(a, uint32(t+bf))))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(t+6))))
	an = be + base.B2i32(ds == N) + base.B2i32(dt == N) + base.B2i32(du == N) + base.B2i32(dv == N)
	ao = bd + bf
	if c&2147483644 != ao {
		t = t + 8
		bd = ao
		be = an
		goto al
	}
	if ba == 0 {
		i = an
		goto c
	}
	bg = ao
	bh = an
ak:
	bi = ba
	ap = h + bg<<1
	bj = bh
am:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bk = bj + base.B2i32(dw == 46)
	bl = bi + -1
	if bl != 0 {
		bi = bl
		ap = ap + 2
		bj = bk
		goto am
	}
	i = bk
	goto c
ag:
	cC = b + 4
	eb = *(*int32)(unsafe.Add(a, uint32(cC)))
	ec = Fn3053(m, ai, eb, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC))) = ec
	cD = 16
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+cl<<2+cD))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ee+ak+cD))) = d
	goto ab
ae:
	bW = 0
	e = bW
	aA = bW
an:
	switch a9 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	aC = h + e<<2
	bZ = e + -1
aq:
	b0 = bZ + 1
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT != 46 {
		aC = aC + 4
		bZ = b0
		goto aq
	}
	o = b0
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if e != 0 {
		goto t
	}
	if o < U {
		goto t
	}
	dU = Fn3182(m, v)
	a = m.M
	p = dU
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if p != 0 {
		goto ar
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg
	if cg != 0 {
		goto a
	}
	aH = aE
	goto r
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bV
	if bV != 0 {
		goto a
	}
	aH = az
	goto r
ac:
	if !(-1 < n) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto k
	}
	if 20 < uint32(n) {
		goto as
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[8]))
	R = dM + n<<3
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	if S == dL {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))) = dO + -1
	Fn2197(m, S)
	a = m.M
	ax = S
at:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = -1
	E = ax
au:
	bM = n << 2
	if bM == 0 {
		goto av
	}
	base.MemoryFill(m, E+16, int32(0), bM)
av:
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+3836)))
	bP = bO + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ay = E + -8
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay
	bR = E + -4
	dP = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ | dP&3
	bS = bN + 3824
	dQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bO
	*(*int32)(unsafe.Add(a, uint32(bP))) = ay
	d = E
	goto k
w:
	d = 0
	goto k
aw:
	bL = Fn4137(m)
	a = m.M
	if bL != 0 {
		E = bL
		goto au
	}
	goto w
v:
	bK = Fn4222(m, 20216096, n)
	a = m.M
	if bK != 0 {
		ax = bK
		goto at
	}
	goto w
as:
	if 536870907 < uint32(n) {
		goto aw
	}
	goto v
ax:
	k = cj
	cl = i
	goto af
ap:
	aB = h + e<<1
	bX = e + -1
ay:
	bY = bX + 1
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if dS != 46 {
		aB = aB + 2
		bX = bY
		goto ay
	}
	o = bY
	goto s
ao:
	T = e
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	if dR != 46 {
		T = T + 1
		goto az
	}
	o = T + 0
	goto s
t:
	if e < 0 {
		goto aA
	}
	if o < U {
		goto aB
	}
	aD = U
aC:
	if -1 < aD {
		goto aD
	}
aA:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, dW, 16929449)
	a = m.M
	p = dV
	goto e
aD:
	b1 = 20275416
	if o < e {
		W = b1
		goto g
	}
	if U <= e {
		W = b1
		goto g
	}
	F = aD - e
	V = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if V&64 == 0 {
		goto aE
	}
	if V&32 == 0 {
		goto aF
	}
	b2 = v + 20
aG:
	b3 = b2 + e
	if F != 1 {
		goto aH
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	b5 = b4 & 255
	if b4 < 0 {
		goto aI
	}
	b6 = b5*24 + 20302276
aJ:
	p = b6
	goto e
aB:
	aD = o
	goto aC
g:
	p = W
	goto e
aE:
	ca = v + 28
	cb = int32(uint32(V)>>2) & 7
	if V&32 != 0 {
		cc = ca
		goto aK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = dZ
aK:
	d0 = Fn3056(m, cb, cc+cb*e, F)
	a = m.M
	W = d0
	goto g
aF:
	dX = *(*int32)(unsafe.Add(a, uint32(v+28)))
	b2 = dX
	goto aG
aH:
	w = Fn3042(m, F, 127)
	a = m.M
	if w != 0 {
		goto aL
	}
	p = 0
	goto e
aI:
	b6 = b5<<5 + 20301252
	goto aJ
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if b7&32 == 0 {
		goto aM
	}
	if b7&64 != 0 {
		goto aN
	}
	b8 = 28
aO:
	b9 = w + b8
aP:
	if F == 0 {
		W = w
		goto g
	}
	base.MemoryCopy(m, b9, b3, F)
	p = w
	goto e
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(w+28)))
	b9 = dY
	goto aP
aN:
	b8 = 20
	goto aO
ar:
	ch = b + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	d2 = Fn3053(m, ai, d1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+16+aA<<2))) = d3
	ci = 1
	cj = o + ci
	ck = aA + ci
	if ck != i {
		e = cj
		aA = ck
		goto an
	}
	goto ax
p:
	if k < 0 {
		goto aQ
	}
	if c < X {
		goto aR
	}
	aF = X
aS:
	if -1 < aF {
		goto aT
	}
aQ:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, d6, 16929449)
	a = m.M
	q = d5
	goto d
aT:
	cm = 20275416
	if c < k {
		Z = cm
		goto h
	}
	if X <= k {
		Z = cm
		goto h
	}
	G = aF - k
	Y = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if Y&64 == 0 {
		goto aU
	}
	if Y&32 == 0 {
		goto aV
	}
	cn = x + 20
aW:
	co = cn + k
	if G != 1 {
		goto aX
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	cq = cp & 255
	if cp < 0 {
		goto aY
	}
	cr = cq*24 + 20302276
aZ:
	q = cr
	goto d
aR:
	aF = c
	goto aS
h:
	q = Z
	goto d
aU:
	cv = x + 28
	cw = int32(uint32(Y)>>2) & 7
	if Y&32 != 0 {
		cx = cv
		goto a0
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = d9
a0:
	ea = Fn3056(m, cw, cx+cw*k, G)
	a = m.M
	Z = ea
	goto h
aV:
	d7 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	cn = d7
	goto aW
aX:
	y = Fn3042(m, G, 127)
	a = m.M
	if y != 0 {
		goto a1
	}
	q = 0
	goto d
aY:
	cr = cq<<5 + 20301252
	goto aZ
a1:
	cs = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if cs&32 == 0 {
		goto a2
	}
	if cs&64 != 0 {
		goto a3
	}
	ct = 28
a4:
	cu = y + ct
a5:
	if G == 0 {
		Z = y
		goto h
	}
	base.MemoryCopy(m, cu, co, G)
	q = y
	goto d
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	cu = d8
	goto a5
a3:
	ct = 20
	goto a4
O:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 4330
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aa
	ab = f + -8
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ek == 0 {
		goto a6
	}
	Fn2141(m, f, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	z = f
	goto b
a6:
	cO = *(*int32)(unsafe.Add(a, _consts[8]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+3836)))
	cQ = cP + 4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ab
	cS = f + -4
	el = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR | el&3
	cT = cO + 3824
	em = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ab
	goto a7
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4473
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 17063712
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
	au = Fn12717(m, z, 16856936, T)
	a = m.M
	m.G0 = r + U
s:
	Fn8346(m, e, J, d, q, N, 6618, 0)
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
	a8 = Fn8341(m, l0, a7, d, f)
	a = m.M
	if a8 != 0 {
		goto b
	}
	c = 1
	goto a
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = Fn8340(m, l0, a5, d, f)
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(an)
	s = 16
	*(*int64)(unsafe.Add(a, uint32(b+s))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ax = m.G0
	t = ax - s
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	ay = Fn12717(m, z, 16856936, b)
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
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bk, b, bl, B, C, bm, bn, u, bo, ac, D, ad, ae, Q, R, g int32
	var af, S, bp, h, T, bq, br, bs, ag, ah, l, bt, ai, aj, bu, ak int32
	var bv, al, am, bw, an, ao, ap, bx, v, aq, ar, as, E, F, w, by int32
	var at, bz, bA, au, n, bB, bC, bD, bE, o, av, aw, bF, bG, bH, bI int32
	var U, G, ax, bJ, d, bK, ay, p, H, az, c, aA, aB, bL, bM, bN int32
	var aC, bO, bP, i, aD, aE, bQ, bR, bS, bT, aF, x, V, bU, j, W int32
	var bV, bW, bX, aG, aH, q, bY, aI, aJ, bZ, aK, b0, aL, aM, b1, aN int32
	var aO, aP, b2, y, aQ, aR, aS, I, J, K, e, b3, b4, aT, L, b5 int32
	var b6, b7, b8, r, aU, aV, b9, ca, cb, cc, N, aW, cd, aX, f, ce int32
	var s, O, aY, P, aZ, a0, X, a1, Y, cf, cg, a2, ch, z, Z, a3 int32
	var aa, ci, cj, a4, ck, A, cl, k, cm, a5, a6, a7, a8, a9, ba, cn int32
	var bb, bc, bd, be, bf, bg, bh, bi int32
	var t, ab, bj, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR int64
	_, _, _, _ = bo, bw, bL, b1
	bk = m.G0
	b = bk - 128
	m.G0 = b
	t = base.I64_extend_i32_u(l2)
	if 1024 < uint64(t) {
		goto A
	}
	g = base.I32_wrap_i64(t)<<4 + 20252432
c:
	if g == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	af = 4
	S = b + af
	bp = m.G0
	h = bp - 16
	m.G0 = h
	T = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	if T == 20193232 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(T+84)))
	if bq&536870912 != 0 {
		goto f
	}
	br = Fn2627(m, T, 20193232)
	a = m.M
	if br != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	w = -1
o:
	m.G0 = h + 16
	if w < 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		goto D
	}
	at = 0
E:
	c = at
p:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	if -1 < w {
		goto F
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
G:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if 1073741823 < uint64(t) {
		goto H
	}
	bl = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	if C == bl {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))) = bn + -1
	Fn2197(m, C)
	a = m.M
	D = C
J:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = base.I32_wrap_i64(t)
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(D+ad))) = ad
	g = D
	goto c
H:
	if uint64(t) < 1152921504606846976 {
		goto K
	}
	ae = 3
L:
	Q = Fn1646(m, ae)
	a = m.M
	if Q != 0 {
		goto M
	}
	g = 0
	goto c
I:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bo = Fn4137(m)
		a = m.M
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = ac + 1
N:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	D = u
	goto J
M:
	ab = t
	R = Q + 12
O:
	*(*int32)(unsafe.Add(a, uint32(R))) = base.I32_wrap_i64(ab) & 1073741823
	bj = int64(uint64(ab) >> 30)
	if bj != 0 {
		ab = bj
		R = R + 4
		goto O
	}
	g = Q
	goto c
K:
	ae = 2
	goto L
C:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bA + 88
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bz
	if n == 0 {
		goto P
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[78]))
	if bC == 2 {
		goto Q
	}
	bD = 0
	bE = m.G0
	o = bE - 16
	m.G0 = o
	av = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bD
	aw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 127
	bF = *(*int32)(unsafe.Add(a, _consts[78]))
	if bF != 2 {
		goto R
	}
	Fn4273(m, aw)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = av
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bH == bG {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = o + 16
Q:
	bI = *(*int32)(unsafe.Add(a, _consts[81]))
	if bB == bI {
		goto G
	}
	U = 48
	G = b + U
	ax = 0
	bJ = m.G0
	d = bJ - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ax)
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bK)
	Fn11411(m, d+36, d+47)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = cr
	m.G0 = d + U
	cs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	c = n
	goto p
f:
	bs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bs != 20225472 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ag != -1 {
		ap = ag
		goto s
	}
S:
	ah = Fn2165(m, g)
	a = m.M
	if ah != -1 {
		ap = ah
		goto s
	}
	l = Fn4125(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if bt == ai {
		goto T
	}
	Fn4105(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	w = -1
	goto o
s:
	bx = Fn1781(m, l1, g, ap, h+12)
	a = m.M
	if bx != -3 {
		goto U
	}
	E = 0
	F = -1
h:
	*(*int32)(unsafe.Add(a, uint32(S))) = E
	w = F
	goto o
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aj != 20193232 {
		goto V
	}
	al = 17036955
	am = ai
W:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	bw = Fn4103(m, am, al, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
	goto g
V:
	bu = Fn2627(m, aj, 20193232)
	a = m.M
	if bu != 0 {
		goto X
	}
	ak = 17036996
Y:
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	al = ak
	am = bv
	goto W
X:
	ak = 17036955
	goto Y
U:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == 0 {
		aq = 0
		E = aq
		F = aq
		goto h
	}
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		E = v
		F = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	E = v
	F = ar
	goto h
D:
	at = by
	goto E
P:
	ay = 8
	p = b + ay
	H = Fn12722(m, ay)
	a = m.M
	if H != 0 {
		goto Z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11406(m, o+4)
	a = m.M
	goto r
aa:
	c = n
	goto p
Z:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(az)
	goto aa
F:
	bL = 0
	cA = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cA
	bM = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	if bM == 2 {
		aF = 20507444
		goto ab
	}
	bN = 20507440
	aC = b + 40
	bO = 0
	bP = m.G0
	i = bP - 32
	m.G0 = i
	aD = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bO
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aD
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bQ
	cB = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cB
	bR = *(*int32)(unsafe.Add(a, _consts[83]))
	if bR != 2 {
		goto ac
	}
	Fn4273(m, aE)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aD
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bT == bS {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = i + 32
	aF = 20507444
ab:
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	V = b + 40
	bU = m.G0
	j = bU - 16
	m.G0 = j
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if W == 20193232 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bV&536870912 != 0 {
		goto i
	}
	bW = Fn2627(m, W, 20193232)
	a = m.M
	if bW != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	K = -1
u:
	m.G0 = j + 16
	if K < 0 {
		goto ad
	}
	if K == 0 {
		goto ae
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
ac:
	Fn8670(m, bN, i+8)
	a = m.M
	goto t
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < Z {
		aa = Z
		goto ah
	}
	a3 = Z + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = a3
	aa = a3
ah:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[79]))
	if ci < cj {
		goto ai
	}
	Fn8601(m, 20214836)
	a = m.M
j:
	if e == 20214836 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ck == 20150792 {
		goto aj
	}
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = A + 1
	if A == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = A
	if A != 0 {
		goto e
	}
	Fn2144(m, 20150792)
	a = m.M
e:
	Fn9194(m, b+40, c)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl != 1 {
		goto ak
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto v
	}
	Fn2144(m, e)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
al:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if c != 20150616 {
		goto b
	}
	goto d
ae:
	if c == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < X {
		Y = X
		goto an
	}
	a1 = X + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = a1
	Y = a1
an:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[79]))
	if cf < cg {
		goto ao
	}
	Fn8601(m, 20214836)
	a = m.M
l:
	if c == 20214836 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ch == 20150792 {
		goto am
	}
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	if 1073741823 < z {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = z + 1
	if z == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	goto b
ad:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = b4 + 88
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b3
	if L == 0 {
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b6 == 2 {
		goto aq
	}
	b7 = 0
	b8 = m.G0
	r = b8 - 16
	m.G0 = r
	aU = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = b7
	aV = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 127
	b9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b9 != 2 {
		goto ar
	}
	Fn4273(m, aV)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aU
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cb == ca {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = r + 16
aq:
	cc = *(*int32)(unsafe.Add(a, _consts[81]))
	if b5 == cc {
		goto al
	}
	N = b + 88
	aW = 0
	cd = m.G0
	aX = 48
	f = cd - aX
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aW)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ce)
	Fn11411(m, f+36, f+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cF
	m.G0 = f + aX
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 88
	cG = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	if c == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
i:
	bX = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bX != 20225472 {
		goto at
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if aG != -1 {
		aP = aG
		goto x
	}
at:
	aH = Fn2165(m, x)
	a = m.M
	if aH != -1 {
		aP = aH
		goto x
	}
	q = Fn4125(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	if bY == aI {
		goto au
	}
	Fn4105(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	K = -1
	goto u
x:
	b2 = Fn1781(m, l1, x, aP, j+12)
	a = m.M
	if b2 != -3 {
		goto av
	}
	I = 0
	J = -1
n:
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	K = J
	goto u
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aJ != 20193232 {
		goto aw
	}
	aL = 17036955
	aM = aI
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	b1 = Fn4103(m, aM, aL, j)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
	goto m
aw:
	bZ = Fn2627(m, aJ, 20193232)
	a = m.M
	if bZ != 0 {
		goto ay
	}
	aK = 17036996
az:
	b0 = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = aK
	aM = b0
	goto ax
ay:
	aK = 17036955
	goto az
av:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if y == 0 {
		aQ = 0
		I = aQ
		J = aQ
		goto n
	}
	aR = 1
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		I = y
		J = aR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aS + 1
	I = y
	J = aR
	goto n
ap:
	s = b + 88
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11406(m, r+4)
	a = m.M
	goto w
aA:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aY)
	goto as
ao:
	if 1073741823 < Y {
		goto l
	}
	a2 = Y + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = a2
	if a2 != 0 {
		goto l
	}
	Fn2144(m, 20214836)
	a = m.M
	goto l
ai:
	if 1073741823 < aa {
		goto j
	}
	a4 = aa + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = a4
	if a4 != 0 {
		goto j
	}
	Fn2144(m, 20214836)
	a = m.M
	goto j
aj:
	if e == 20150616 {
		goto d
	}
	goto e
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cn
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto y
	}
	Fn2144(m, k)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto z
	}
	Fn2144(m, e)
	a = m.M
z:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
ak:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	Fn9195(m, b+40, b+4, b)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 1 {
		goto aB
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
	goto k
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, aE, b, aF, aG, J, aH, aI, h, K, L, aJ, aK, aL, aM, N int32
	var aN, aO, c, O, t, P, Q, R, aP, u, S, T, aQ, l, v, w int32
	var U, V, n, W, X, j, x, Y, aR, y, Z, aa, z, ab, aS, A int32
	var ac, ad, aT, o, ae, af, aU, i, B, ag, C, ah, aV, ai, D, E int32
	var aW, aX, aY, aZ, a0, F, aj, a1, p, ak, al, a2, a3, d, e, g int32
	var a4, a5, q, am, an, ao, k, ap, aq, ar, as, at, au, r, av, aw int32
	var ax, ay, s, G, az, H, a6, aA, aB, f, a7, a8, aC, a9, ba, I int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs int64
	_ = aD
	aD = 0
	aE = m.G0
	b = aE - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bb = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bb
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if aF == 2 {
		N = 20511580
		goto j
	}
	aG = 20511576
	J = b + 120
	aH = 0
	aI = m.G0
	h = aI - 32
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = aH
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	bc = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bc
	aK = *(*int32)(unsafe.Add(a, _consts[87]))
	if aK != 2 {
		goto k
	}
	Fn4273(m, L)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = K
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if aM == aL {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = h + 32
	N = 20511580
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+40, aN, N)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO != 1 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
k:
	Fn8670(m, aG, h+8)
	a = m.M
	goto d
m:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 92
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if uint32(t) < uint32(Q) {
		goto o
	}
	R = Q
p:
	if R == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	T = Fn9489(m, b+120, u)
	a = m.M
	if T != 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = aQ
t:
	v = 4
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto u
	}
	d = 0
	e = v
	g = w
b:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if bk != 1 {
		goto v
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto w
	}
	q = e
	am = d
x:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + -1
	if ao != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn8868(m, k+8)
	a = m.M
	if k == -1 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ap + -1
	if ap != 1 {
		goto c
	}
	Fn12725(m, k)
	a = m.M
c:
	aq = am + -1
	if aq != 0 {
		q = q + 4
		am = aq
		goto x
	}
w:
	if g != 0 {
		Fn12726(m, e)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
s:
	n = Fn12723(m, 16)
	a = m.M
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	W = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	X = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	j = W
	x = X
	Y = n
y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if uint32(aa) < uint32(Z) {
		goto z
	}
	ab = Z
A:
	if uint32(ab) <= uint32(z) {
		p = y
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aS+z<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z + 1
	ad = Fn9489(m, b+144, A)
	a = m.M
	if ad == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j != aT {
		F = Y
		goto f
	}
	o = b + 108
	ae = 1
	af = 4
	aU = m.G0
	i = aU - 16
	m.G0 = i
	B = ae + j
	if uint32(ae) <= uint32(B) {
		goto D
	}
	ag = 0
	Fn8633(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = c
	goto t
o:
	R = t
	goto p
u:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		d = 0
		e = v
		g = w
		goto b
	}
	Fn2144(m, l)
	a = m.M
	d = 0
	e = v
	g = w
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = j
	e = a3
	g = a2
	goto b
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	p = a1
	goto e
z:
	ab = aa
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(F+x))) = ad
	aj = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	j = aj
	x = x + 4
	Y = F
	goto y
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	F = a0
	goto f
D:
	C = 4
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = ah << 1
	if uint32(B) < uint32(ai) {
		goto F
	}
	D = B
G:
	if uint32(D) < uint32(C) {
		goto H
	}
	E = D
I:
	Fn8635(m, i+C, ah, aV, E, af, af)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aW != 1 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = ai
	goto G
H:
	E = C
	goto I
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ
	m.G0 = i + 16
	goto E
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	switch d {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if g != -1 {
		goto M
	}
	I = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
N:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 4, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		I = ax
		goto i
	}
	Fn12726(m, e)
	a = m.M
	I = ax
	goto i
K:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(r))) = 19591132
	if g != 0 {
		Fn12726(m, e)
		a = m.M
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
M:
	if 268435456 <= uint32(d) {
		goto P
	}
	ay = d << 3
	s = Fn12723(m, ay)
	a = m.M
	if s == 0 {
		goto O
	}
	G = e
	az = d
	H = s
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = 8
	Fn9431(m, b, a6+aA)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(H))) = br
	aB = az + -1
	if aB != 0 {
		G = G + 4
		az = aB
		H = H + aA
		goto R
	}
	Fn9373(m, b+120, s, d, 19774836, 2)
	a = m.M
	Fn12726(m, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+120)
	Fn8591(m, b+40, 16967997, b+80)
	a = m.M
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	a7 = 38
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bs
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == aC {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12726(m, ba)
	a = m.M
	goto a
	goto a
}
func Fn9695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bD, b, X, bE, bF, am, bG, bH, bI, g, Y, bJ, j, Z, bK, bL int32
	var bM, an, ao, p, bN, ap, aq, bO, ar, bP, as, at, bQ, au, av, aw int32
	var bR, A, ax, ay, az, H, I, B, bS, aA, bT, bU, aB, q, bV, bW int32
	var bX, bY, r, aC, aD, bZ, b0, b1, b2, J, aE, b3, aF, d, b4, s int32
	var K, aG, aH, t, aI, aa, b5, C, L, N, b6, aJ, aK, aL, c, aM int32
	var aN, b7, D, b8, b9, aO, aP, k, aQ, ca, aR, ab, cb, aS, aT, aU int32
	var cc, cd, aV, u, ce, cf, cg, ch, v, aW, aX, ci, cj, ck, cl, O int32
	var aY, cm, aZ, e, cn, co, h, ac, a0, cp, cq, cr, a1, a2, l, n int32
	var cs, P, ct, E, Q, cu, cv, cw, F, cx, cy, w, ad, a3, cz, cA int32
	var cB, a4, a5, f, cC, i, cD, cE, a6, a7, R, a8, a9, ba, ae, o int32
	var S, af, ag, cF, cG, cH, x, ah, bb, cI, cJ, cK, bc, bd, ai, be int32
	var y, cL, aj, bf, bg, T, cM, cN, cO, bh, bi, bj, z, bk, ak, cP int32
	var G, U, V, cQ, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var cR, cS, cT, cU, cV, cW, cX, cY, bu, cZ, c0, c1, c2, c3, c4, bv int64
	var W, c5, c6, c7, c8, c9, da, db, dc, bw, dd, de, df, dg, dh, bx int64
	var di, dj, al, dk, dl, by, dm, bz, bA, bB int64
	var bC, dn float64
	_ = bQ
	bD = m.G0
	b = bD - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto y
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bF, 16907809)
	a = m.M
	g = bE
e:
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	Y = b + 112
	bJ = m.G0
	j = bJ - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if Z == 20193232 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if bK&536870912 != 0 {
		goto f
	}
	bL = Fn2627(m, Z, 20193232)
	a = m.M
	if bL != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	B = -1
k:
	m.G0 = j + 16
	if B < 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B != 0 {
		goto B
	}
	aA = 0
C:
	c = aA
l:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	if 0 <= B {
		goto D
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 128
	return
E:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = base.I64_extend_i32_u(int32(4606)) << 32
	aH = 16
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu | base.I64_extend_i32_u(b+aH)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu | base.I64_extend_i32_u(b+24)
	t = l0 + 8
	aI = 16787275
	aa = b + 72
	b5 = m.G0
	C = b5 - aH
	m.G0 = C
	if aa&1 == 0 {
		goto F
	}
	L = Fn12722(m, 8)
	a = m.M
	if L == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = int32(uint32(aa) >> 1)
	aJ = 19578072
	aK = L
H:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aL)
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
y:
	if l2 != 0 {
		am = 0
		bG = Fn3050(m, l2, l3, 1, am, am)
		a = m.M
		g = bG
		goto e
	}
	if l3 == 0 {
		g = 20275416
		goto e
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bI, 16907861)
	a = m.M
	g = bH
	goto e
A:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = bU + 88
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT
	if q == 0 {
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, _consts[78]))
	if bW == 2 {
		goto J
	}
	bX = 0
	bY = m.G0
	r = bY - 16
	m.G0 = r
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bX
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 127
	bZ = *(*int32)(unsafe.Add(a, _consts[78]))
	if bZ != 2 {
		goto K
	}
	Fn4273(m, aD)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aC
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if b1 == b0 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = r + 16
J:
	b2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if bV == b2 {
		goto E
	}
	J = b + 80
	aE = 0
	b3 = m.G0
	aF = 48
	d = b3 - aF
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aE)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b4)
	Fn11411(m, d+36, d+47)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = cU
	m.G0 = d + aF
	cV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	c = q
	goto l
f:
	bM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bM != 20225472 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if an != -1 {
		aw = an
		goto o
	}
L:
	ao = Fn2165(m, g)
	a = m.M
	if ao != -1 {
		aw = ao
		goto o
	}
	p = Fn4125(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	if bN == ap {
		goto M
	}
	Fn4105(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	B = -1
	goto k
o:
	bR = Fn1781(m, X, g, aw, j+12)
	a = m.M
	if bR != -3 {
		goto N
	}
	H = 0
	I = -1
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = H
	B = I
	goto k
M:
	aq = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if aq != 20193232 {
		goto O
	}
	as = 17036955
	at = ap
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	bQ = Fn4103(m, at, as, j)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
	goto g
O:
	bO = Fn2627(m, aq, 20193232)
	a = m.M
	if bO != 0 {
		goto Q
	}
	ar = 17036996
R:
	bP = *(*int32)(unsafe.Add(a, _consts[13]))
	as = ar
	at = bP
	goto P
Q:
	ar = 17036955
	goto R
N:
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == 0 {
		ax = 0
		H = ax
		I = ax
		goto h
	}
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		H = A
		I = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
	H = A
	I = ay
	goto h
B:
	aA = bS
	goto C
I:
	s = b + 32
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto S
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11406(m, r+4)
	a = m.M
	goto n
T:
	c = q
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(K))) = 19765396
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aG)
	goto T
U:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8591(m, C+4, aI, aa)
	a = m.M
	N = Fn12722(m, 12)
	a = m.M
	if N == 0 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b6
	cZ = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(N))) = cZ
	aJ = 19577000
	aK = N
	goto H
D:
	if c == 0 {
		goto V
	}
	b7 = m.G0
	D = b7 - 16
	m.G0 = D
	if c != 0 {
		goto W
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	W = -1
p:
	m.G0 = D + 16
	if W != -1 {
		bi = g
		goto q
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = cd + 88
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cc
	if u == 0 {
		bi = u
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cf = *(*int32)(unsafe.Add(a, _consts[78]))
	if cf == 2 {
		goto X
	}
	cg = 0
	ch = m.G0
	v = ch - 16
	m.G0 = v
	aW = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cg
	aX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 127
	ci = *(*int32)(unsafe.Add(a, _consts[78]))
	if ci != 2 {
		goto Y
	}
	Fn4273(m, aX)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aW
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ck == cj {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = v + 16
X:
	cl = *(*int32)(unsafe.Add(a, _consts[81]))
	if ce == cl {
		goto Z
	}
	O = b + 80
	aY = 0
	cm = m.G0
	aZ = 48
	e = cm - aZ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aY)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cn)
	Fn11411(m, e+36, e+47)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = c8
	m.G0 = e + aZ
	co = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if co == 0 {
		l = u
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a0 == 0 {
		goto ab
	}
	m.T0[a0].(func(*base.Module, int32))(m, ac)
	a = m.M
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cp == 0 {
		l = h
		goto a
	}
	Fn12726(m, ac)
	a = m.M
	l = h
a:
	n = b + 72
	cs = m.G0
	P = cs - 48
	m.G0 = P
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ct == 20182860 {
		goto ac
	}
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = E + 1
	if E == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = E
	if E != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	bC = Fn1341(m, c)
	a = m.M
	if base.F64_eq(bC, float64(-1)) != 0 {
		goto ad
	}
ae:
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = bC
af:
	bw = 0
ag:
	*(*int64)(unsafe.Add(a, uint32(n))) = bw
	m.G0 = P + 48
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cx == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cy == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto ai
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 == 0 {
		goto aj
	}
	m.T0[a3].(func(*base.Module, int32))(m, ad)
	a = m.M
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cz != 0 {
		Fn12726(m, ad)
		a = m.M
	}
c:
	f = b + 72
	cC = m.G0
	i = cC - 48
	m.G0 = i
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&16 != 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = a6 + 1
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
am:
	R = Fn12722(m, 8)
	a = m.M
	if R == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a8)
	ag = a9
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	m.G0 = i + 48
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cF != 0 {
		goto ao
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bq = -2147483645
	br = cG
	bA = dh
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	bB = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
t:
	bq = bo
	br = bp
	bA = bz
	goto ap
ar:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	by = base.I64_extend_i32_u(int32(4606)) << 32
	bj = 16
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by | base.I64_extend_i32_u(b+bj)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by | base.I64_extend_i32_u(b+24)
	z = l0 + 8
	bk = 16787275
	ak = b + 72
	cP = m.G0
	G = cP - bj
	m.G0 = G
	if ak&1 == 0 {
		goto as
	}
	U = Fn12722(m, 8)
	a = m.M
	if U == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bk
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = int32(uint32(ak) >> 1)
	bl = 19578072
	bm = U
au:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bn)
	m.G0 = G + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
av:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bo = -2147483646
	bp = l
	bz = dl
	goto t
Z:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bo = -2147483648
	bp = bi
	bz = W
	goto t
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+84)))
	aO = b9 & 16777216
	if aO != 0 {
		k = c
		goto u
	}
	aP = Fn507(m, c)
	a = m.M
	if aP != 0 {
		k = aP
		goto u
	}
	W = -1
	goto p
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(aQ) {
		goto aw
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_s(ca * (1 - aQ&3))
	aS = 0
ax:
	if aO != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	c4 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if aS != 0 {
		goto ay
	}
	bv = c4
az:
	W = bv
	goto p
aw:
	aR = 8
	ab = 1
	cb = Fn1664(m, k, D+aR, aR, ab, ab, ab)
	a = m.M
	aS = int32(uint32(cb) >> 31)
	goto ax
ay:
	bv = -1
	goto az
Y:
	Fn11406(m, v+4)
	a = m.M
	goto r
aa:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(cq < cr) {
		Fn8601(m, h)
		a = m.M
		l = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		l = h
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		l = h
		goto a
	}
	Fn2144(m, h)
	a = m.M
	l = h
	goto a
ad:
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto ae
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[78]))
	if cv == 2 {
		goto aA
	}
	Fn8564(m, P+47)
	a = m.M
aA:
	cw = *(*int32)(unsafe.Add(a, _consts[81]))
	if cu != cw {
		goto aB
	}
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = dn
	goto af
aB:
	F = P + 8
	Fn8565(m, F, Q)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dc
	bw = 1
	goto ag
ai:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(cA < cB) {
		Fn8601(m, w)
		a = m.M
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto c
	}
	Fn2144(m, w)
	a = m.M
	goto c
aC:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	ba = Fn3114(m, c, i+44)
	a = m.M
	if ba == 0 {
		Fn8616(m, i+8)
		a = m.M
		dd = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dd
		ae = i + 16
		de = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = de
		df = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(ae)+16))
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dg
		ag = 1
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if o != 0 {
		goto aD
	}
	af = 1
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	ag = 0
	goto s
aD:
	S = Fn12722(m, o)
	a = m.M
	if S == 0 {
		goto aC
	}
	if o == 0 {
		af = S
		goto v
	}
	base.MemoryCopy(m, S, ba, o)
	af = S
	goto v
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cH == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto aE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if bb == 0 {
		goto aF
	}
	m.T0[bb].(func(*base.Module, int32))(m, ah)
	a = m.M
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cI != 0 {
		Fn12726(m, ah)
		a = m.M
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	bx = base.I64_extend_i32_u(b + 64)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4643))<<32 | bx
	Fn8591(m, b+72, 16777913, b+112)
	a = m.M
	y = Fn12723(m, 12)
	a = m.M
	if y == 0 {
		goto av
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cL
	di = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(y))) = di
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg
	if bg != 0 {
		goto w
	}
	Fn2144(m, aj)
	a = m.M
w:
	m.T0[l6].(func(*base.Module, int32))(m, b+8)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	al = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al | bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+112, 16779125, b+72)
	a = m.M
	T = Fn12723(m, 12)
	a = m.M
	if T == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cM
	dk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(T))) = dk
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN == 0 {
		goto aH
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn12725(m, cO)
	a = m.M
aH:
	Fn12726(m, y)
	a = m.M
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bh)
	bB = 1
	goto aq
aE:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(cJ < cK) {
		Fn8601(m, x)
		a = m.M
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
	goto d
aI:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8591(m, G+4, bk, ak)
	a = m.M
	V = Fn12722(m, 12)
	a = m.M
	if V == 0 {
		goto aI
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cQ
	dm = *(*int64)(unsafe.Add(a, uint32(G)+4))
	*(*int64)(unsafe.Add(a, uint32(V))) = dm
	bl = 19577000
	bm = V
	goto au
}
func Fn10035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, aE, b, aF, aG, J, aH, aI, h, K, L, aJ, aK, aL, aM, N int32
	var f, x, O, P, aN, d, Q, z, aO, A, aP, aQ, aR, aS, B, aT int32
	var aU, R, S, T, aV, H, g, aW, U, aX, e, V, C, aY, D, aZ int32
	var a0, a1, a2, E, a3, a4, W, X, Y, a5, a6, F, a7, a8, a9, Z int32
	var ba, bb, i, aa, ab, bc, bd, be, bf, ac, bg, bh, bi, j, bj, bk int32
	var bl, ad, bm, bn, k, ae, af, bo, bp, bq, br, ag, bs, bt, bu, ah int32
	var bv, bw, bx, ai, by, bz, l, aj, ak, bA, bB, bC, bD, al, bE, bF int32
	var bG, am, bH, bI, bJ, an, bK, bL, n, ao, ap, bM, bN, bO, bP, aq int32
	var bQ, bR, bS, ar, bT, bU, bV, as, bW, bX, bY, bZ, q, r, s, b0 int32
	var at, o, b1, b2, b3, y, b4, c, au, G int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, av, ct, cu, cv, t, cw, cx, aw int64
	var cy, cz, cA, cB, cC, cD, ax, cE, cF, cG, cH, cI, cJ, ay, cK, cL int64
	var cM, cN, az, cO, cP, cQ, cR, cS, cT, u, v, w, p, cU, cV, cW int64
	var cX, I, aA, aB, aC int64
	_, _, _, _, _ = aD, a7, bj, bv, bH
	aD = 0
	aE = m.G0
	b = aE - 208
	m.G0 = b
	b5 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b5
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if aF == 2 {
		N = 20506260
		goto l
	}
	aG = 20506256
	J = b + 160
	aH = 0
	aI = m.G0
	h = aI - 32
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = aH
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	b6 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b6
	aK = *(*int32)(unsafe.Add(a, _consts[89]))
	if aK != 2 {
		goto m
	}
	Fn4273(m, L)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = K
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if aM == aL {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 32
	N = 20506260
l:
	f = b + 160
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = 0
	aN = m.G0
	d = aN - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = P
	Q = Fn1799(m, x, O, d+44)
	a = m.M
	if Q < P {
		goto n
	}
	if Q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, z)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto p
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ca
	R = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	if T != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	m.G0 = d + 96
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if aV != 1 {
		goto r
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
s:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+174)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+182)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+190)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	G = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 208
	return
m:
	Fn8670(m, aG, h+8)
	a = m.M
	goto f
t:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aU)
	R = 0
	goto q
o:
	aT = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aT)
	goto c
n:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aQ = *(*int32)(unsafe.Add(a, _consts[78]))
	if aQ == 2 {
		goto v
	}
	Fn8564(m, d+95)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, _consts[81]))
	if aP == aR {
		goto t
	}
	Fn8565(m, d+56, A)
	a = m.M
w:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aS)
	B = d + 56
	cb = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ce
	goto c
u:
	Fn8566(m, d+56)
	a = m.M
	goto w
r:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		F = H
		goto g
	}
	if H&255 != 2 {
		F = H
		goto g
	}
	g = b + 120
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = 0
	aX = m.G0
	e = aX - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = U
	V = Fn1799(m, aW, O, e+44)
	a = m.M
	if V < U {
		goto x
	}
	if V == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, C)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aY == 0 {
		goto z
	}
	cj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cm
	W = 1
A:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, C)
	a = m.M
d:
	m.G0 = e + 96
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if a5 != 0 {
		goto s
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	F = a6
g:
	a7 = 0
	cr = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cr
	a8 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if a8 == 2 {
		ac = 20505220
		goto B
	}
	a9 = 20505216
	Z = b + 120
	ba = 0
	bb = m.G0
	i = bb - 32
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ba
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bc
	cs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cs
	bd = *(*int32)(unsafe.Add(a, _consts[91]))
	if bd != 2 {
		goto C
	}
	Fn4273(m, ab)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aa
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bf == be {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	ac = 20505220
B:
	Fn10122(m, b+160, x, ac)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bg != 1 {
		goto D
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+188))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	q = bh
	r = base.I32_wrap_i64(av)
	s = bi
	u = int64(uint64(av) >> 32)
	v = ct
	w = cu
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u<<32 | base.I64_extend_i32_u(r)
	G = 1
	goto e
E:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a4)
	W = 0
	goto A
y:
	a3 = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a3)
	goto d
x:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a0 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a0 == 2 {
		goto G
	}
	Fn8564(m, e+95)
	a = m.M
G:
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if aZ == a1 {
		goto E
	}
	Fn8565(m, e+56, D)
	a = m.M
H:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a2)
	E = e + 56
	cn = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cq
	goto d
F:
	Fn8566(m, e+56)
	a = m.M
	goto H
C:
	Fn8670(m, a9, i+8)
	a = m.M
	goto h
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	at = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j != 2 {
		p = t
		o = j
		goto a
	}
	if ah != 2 {
		p = t
		o = j
		goto a
	}
	if am != 2 {
		p = t
		o = j
		goto a
	}
	if ar != 2 {
		p = t
		o = j
		goto a
	}
	if as != 2 {
		p = t
		o = j
		goto a
	}
	if at != -1 {
		p = t
		o = j
		goto a
	}
	p = 0
	o = -1
a:
	Fn10121(m, b+40, l1, l2)
	a = m.M
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b1 == 0 {
		goto J
	}
	y = b + 40
K:
	cU = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	G = 1
	goto e
D:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bj = 0
	cw = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cw
	bk = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bk == 2 {
		ag = 20505268
		goto L
	}
	bl = 20505264
	ad = b + 120
	bm = 0
	bn = m.G0
	k = bn - 32
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bm
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ae
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bo
	cx = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cx
	bp = *(*int32)(unsafe.Add(a, _consts[93]))
	if bp != 2 {
		goto M
	}
	Fn4273(m, af)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ae
	br = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if br == bq {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = k + 32
	ag = 20505268
L:
	Fn10122(m, b+160, x, ag)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs != 1 {
		goto N
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+188))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	q = bt
	r = base.I32_wrap_i64(aw)
	s = bu
	u = int64(uint64(aw) >> 32)
	v = cy
	w = cz
	goto b
M:
	Fn8670(m, bl, k+8)
	a = m.M
	goto i
N:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bv = 0
	cC = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cC
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bw == 2 {
		al = 20505236
		goto O
	}
	bx = 20505232
	ai = b + 120
	by = 0
	bz = m.G0
	l = bz - 32
	m.G0 = l
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = by
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aj
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bA
	cD = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cD
	bB = *(*int32)(unsafe.Add(a, _consts[95]))
	if bB != 2 {
		goto P
	}
	Fn4273(m, ak)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aj
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bD == bC {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = l + 32
	al = 20505236
O:
	Fn10122(m, b+160, x, al)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE != 1 {
		goto Q
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+188))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	q = bF
	r = base.I32_wrap_i64(ax)
	s = bG
	u = int64(uint64(ax) >> 32)
	v = cE
	w = cF
	goto b
P:
	Fn8670(m, bx, l+8)
	a = m.M
	goto j
Q:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	am = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bH = 0
	cI = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cI
	bI = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bI == 2 {
		aq = 20505252
		goto R
	}
	bJ = 20505248
	an = b + 120
	bK = 0
	bL = m.G0
	n = bL - 32
	m.G0 = n
	ao = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bK
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ao
	bM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bM
	cJ = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cJ
	bN = *(*int32)(unsafe.Add(a, _consts[97]))
	if bN != 2 {
		goto S
	}
	Fn4273(m, ap)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ao
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bP == bO {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = n + 32
	aq = 20505252
R:
	Fn10122(m, b+160, x, aq)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bQ != 1 {
		goto T
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+188))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	q = bR
	r = base.I32_wrap_i64(ay)
	s = bS
	u = int64(uint64(ay) >> 32)
	v = cK
	w = cL
	goto b
S:
	Fn8670(m, bJ, n+8)
	a = m.M
	goto k
T:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn10117(m, b+160, l1)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 1 {
		az = *(*int64)(unsafe.Add(a, uint32(b)+168))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+196))
		cO = *(*int64)(unsafe.Add(a, uint32(b)+188))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+184))
		cP = *(*int64)(unsafe.Add(a, uint32(b)+176))
		q = bU
		r = base.I32_wrap_i64(az)
		s = bV
		u = int64(uint64(az) >> 32)
		v = cO
		w = cP
		goto b
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	as = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn10120(m, b+160, l1)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bW != 1 {
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+188))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+172)))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = bX
	r = bZ
	s = bY
	u = cT
	v = cR
	w = cS
	goto b
U:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(b2)
	if F&255 == 2 {
		goto W
	}
	au = F
X:
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cM
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = cG
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cv
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	G = 0
	goto e
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	Fn10118(m, b+80, l2)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if b3 == 0 {
		goto U
	}
	y = b + 80
	goto K
V:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	au = 0
	goto X
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, bW, b, bX, bY, s, ag, bZ, ah, b0, ai, aj, b1, ak, D, b2 int32
	var b3, b4, E, R, b5, b6, b7, al, b8, t, am, b9, an, ca, ao, ap int32
	var cb, aq, F, cc, cd, ce, G, S, cf, cg, H, w, ch, ci, ar, cj int32
	var u, as, ck, at, cl, au, av, cm, aw, I, cn, co, cp, J, T, cq int32
	var cr, K, x, cs, L, y, ct, cu, N, z, g, ax, ay, cv, az, cw int32
	var h, aA, aB, cx, aC, cy, aD, aE, aF, cz, cA, p, c, aG, O, cB int32
	var aH, cC, aI, aJ, aK, cD, aL, cE, aM, aN, aO, aP, aQ, cF, aR, aS int32
	var aT, aU, aV, aW, aX, U, aY, V, aZ, a0, cG, cH, a1, a2, W, a3 int32
	var a4, d, e, f, a5, cI, cJ, a6, cK, i, cL, j, cM, k, a7, cN int32
	var A, cO, a8, a9, ba, bb, bc, bd, q, X, cP, be, cQ, Y, Z, bf int32
	var cR, bg, bh, bi, bj, bk, aa, ab, cS, bl, cT, B, cU, r, bm, bn int32
	var bo, cV, bp, bq, P, br, cW, cX, cY, cZ, c0, ac, c1, c2, bs, bt int32
	var c3, c4, n, bu, bv, c5, c6, bw, bx, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, by, bz, bA int64
	var bB, bC, dl, bD, bE, bF, bG, bH, dm, dn, do, dp, dq, dr, ds, bI int64
	var dt, du, dv, dw, bJ, dx, dy, dz, dA, bK, bL, bM, bN, bO, v, C int64
	var dB, bP, bQ, bR, bS, o, l, bT, bU, bV, ad, ae, dC, Q int64
	_, _, _, _, _, _ = b0, ca, cl, cv, cx, cQ
	af = 0
	bW = m.G0
	b = bW - 80
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = m.G0
	s = bY - 48
	m.G0 = s
	ag = *(*int32)(unsafe.Add(a, _consts[98]))
	if ag == af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	R = af
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	m.G0 = s + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b5 == 1 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if bX == b7 {
		goto B
	}
	al = 0
	b8 = m.G0
	t = b8 - 48
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, _consts[98]))
	if am == al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	S = al
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	m.G0 = t + 48
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if cf == 1 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(cg)))
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = w + 1
	if w == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = w
	if w != 0 {
		goto e
	}
	Fn2144(m, H)
	a = m.M
e:
	ch = Fn8714(m, l1)
	a = m.M
	if ch != 0 {
		goto E
	}
	ci = Fn8715(m, l1)
	a = m.M
	if ci != 0 {
		goto F
	}
	ar = 0
	cj = m.G0
	u = cj - 48
	m.G0 = u
	as = *(*int32)(unsafe.Add(a, _consts[98]))
	if as == ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	T = ar
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	m.G0 = u + 48
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq == 1 {
		goto H
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(cr)))
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = x + 1
	if x == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	if x != 0 {
		goto f
	}
	Fn2144(m, K)
	a = m.M
f:
	if l2 != 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	if L&268435456 != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < y {
		N = L
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = y + 1
	if y == 1073741823 {
		N = L
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	if y != 0 {
		N = L
		goto g
	}
	Fn2144(m, 20225472)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	N = cu
g:
	if N&134217728 != 0 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741824 <= z {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = z + 1
	if z == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, 20154224)
	a = m.M
d:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	ay = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	dk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dk
	cv = 0
	by = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 80
	return
z:
	bZ = *(*int32)(unsafe.Add(a, _consts[98]))
	if bZ != 0 {
		goto l
	}
	ah = Fn882(m, 16987679, 1)
	a = m.M
	if ah == 0 {
		goto l
	}
	b0 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[98]))
	if ai != 0 {
		goto M
	}
	aj = ah
N:
	*(*int32)(unsafe.Add(a, _consts[98])) = aj
l:
	b1 = 0
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	if ak == b1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	R = 0
	goto i
M:
	aj = ai
	goto N
O:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b3 == 2 {
		goto Q
	}
	Fn8564(m, s+47)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if b2 == b4 {
		goto R
	}
	Fn8565(m, s+8, D)
	a = m.M
S:
	E = s + 8
	c8 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	R = 1
	goto i
R:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8566(m, s+8)
	a = m.M
	goto S
T:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw << 16
	goto c
n:
	cN = m.G0
	A = cN - 16
	m.G0 = A
	if 1 < uint32(p) {
		goto U
	}
	if p != 0 {
		goto o
	}
	o = 0
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	m.G0 = A + 16
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	if cT == 0 {
		bs = a7
		goto V
	}
	B = b + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cU = m.G0
	r = cU - 16
	m.G0 = r
	bm = l3 & 255
	switch bm {
	default:
		Q = l
		P = bm
	case 1:
		goto W
	case 2:
		goto X
	}
h:
	Fn10161(m, r+4, Q)
	a = m.M
	br = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cW != br {
		goto Y
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(cX)
	ac = br
p:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ac)
	m.G0 = r + 16
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if c1 != 1 {
		goto Z
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	bs = c2
V:
	bt = bs & 255
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[104]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[105])))
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu + 1
aa:
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = c3
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
K:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	cM = m.G0
	k = cM - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 48
	bK = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bK)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bK)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	cL = m.G0
	j = cL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 48
	bJ = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bJ)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bJ)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	cK = m.G0
	i = cK - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 48
	bI = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bI)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bI)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 10 <= uint32(p) {
		goto ac
	}
	aG = 1
	d = aG
	e = 0
	f = aG
a:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	a5 = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI != a5 {
		goto ad
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a7 = cJ
	goto n
J:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = cA
	c = l1 + 16
	goto q
I:
	Fn9641(m, b, l1)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF == -1 {
		p = aD
		c = aE
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cz
	dm = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto c
F:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 1
ae:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_extend_i32_u(l1)<<32 | 1
	goto c
E:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	dl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dl
	cx = 0
	bD = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az + 1
ag:
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_extend_i32_u(l1)<<32 | 1
	goto c
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b9 != 0 {
		goto r
	}
	an = Fn882(m, 16987679, 1)
	a = m.M
	if an == 0 {
		goto r
	}
	ca = 0
	ao = *(*int32)(unsafe.Add(a, _consts[98]))
	if ao != 0 {
		goto ah
	}
	ap = an
ai:
	*(*int32)(unsafe.Add(a, _consts[98])) = ap
r:
	cb = 0
	aq = *(*int32)(unsafe.Add(a, _consts[98]))
	if aq == cb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	S = 0
	goto j
ah:
	ap = ao
	goto ai
aj:
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto ak
	}
	cc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cd = *(*int32)(unsafe.Add(a, _consts[78]))
	if cd == 2 {
		goto al
	}
	Fn8564(m, t+47)
	a = m.M
al:
	ce = *(*int32)(unsafe.Add(a, _consts[81]))
	if cc == ce {
		goto am
	}
	Fn8565(m, t+8, F)
	a = m.M
an:
	G = t + 8
	dc = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	S = 1
	goto j
am:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8566(m, t+8)
	a = m.M
	goto an
G:
	ck = *(*int32)(unsafe.Add(a, _consts[98]))
	if ck != 0 {
		goto s
	}
	at = Fn882(m, 16987679, 1)
	a = m.M
	if at == 0 {
		goto s
	}
	cl = 0
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	if au != 0 {
		goto ao
	}
	av = at
ap:
	*(*int32)(unsafe.Add(a, _consts[98])) = av
s:
	cm = 0
	aw = *(*int32)(unsafe.Add(a, _consts[98]))
	if aw == cm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	T = 0
	goto k
ao:
	av = au
	goto ap
aq:
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto ar
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	co = *(*int32)(unsafe.Add(a, _consts[78]))
	if co == 2 {
		goto as
	}
	Fn8564(m, u+47)
	a = m.M
as:
	cp = *(*int32)(unsafe.Add(a, _consts[81]))
	if cn == cp {
		goto at
	}
	Fn8565(m, u+8, I)
	a = m.M
au:
	J = u + 8
	dg = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	T = 1
	goto k
at:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8566(m, u+8)
	a = m.M
	goto au
ac:
	O = 5
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aH = (cB + -48) & 255
	if !(uint32(aH) <= 9) {
		d = 1
		e = O
		f = 1
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aI = cC + -48
	if !(uint32(aI&255) <= 9) {
		d = 1
		e = O
		f = 1
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if !(uint32((aJ+-48)&255) <= 9) {
		d = 1
		e = O
		f = 1
		goto a
	}
	aK = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aL = cD + -48
	if 9 < uint32(aL&255) {
		d = aK
		e = O
		f = aK
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cE != 45 {
		d = 1
		e = 3
		f = 1
		goto a
	}
	aM = 6
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if !(uint32((aN+-48)&255) <= 9) {
		d = 1
		e = aM
		f = 1
		goto a
	}
	aO = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((aP+-48)&255) {
		d = aO
		e = aM
		f = aO
		goto a
	}
	aQ = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if cF != 45 {
		d = aQ
		e = 3
		f = aQ
		goto a
	}
	aR = 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if !(uint32((aS+-48)&255) <= 9) {
		d = 1
		e = aR
		f = 1
		goto a
	}
	aT = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((aU+-48)&255) {
		d = aT
		e = aR
		f = aT
		goto a
	}
	aV = 1
	aW = 20
	aX = aN*10 + aP + -16
	U = aX & 255
	if !(uint32(U) <= 12) {
		d = aV
		e = aW
		f = 1
		goto a
	}
	aY = 255
	V = aI&aY*100 + aH*1000 + (aJ*10+32)&254 + aL&aY
	aZ = int32(1) << (uint(U) % 32)
	if aZ&5546 != 0 {
		W = 31
		goto t
	}
	if aZ&2640 != 0 {
		goto av
	}
	if U != 2 {
		d = aV
		e = aW
		f = 1
		goto a
	}
	a0 = V & 65535
	cG = base.I32_rem_u_s(a0, int32(100))
	if cG == 0 {
		goto aw
	}
	a1 = V & 3
ax:
	if a1 != 0 {
		goto ay
	}
	a2 = 29
az:
	W = a2
t:
	a3 = aU + aS*10
	if uint32((a3+-17)&255) < uint32(W) {
		goto aA
	}
	a4 = 1
	d = a4
	e = 21
	f = a4
	goto a
aw:
	cH = base.I32_rem_u_s(a0, int32(400))
	a1 = cH
	goto ax
av:
	W = 30
	goto t
ay:
	a2 = 28
	goto az
aA:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aX)
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(V)
	d = 5
	e = a3 + -16
	f = 0
	goto a
ad:
	if 10 < uint32(p) {
		a7 = a5
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+2))
	bw = a6
	bx = int32(uint32(a6) >> 16)
	goto m
u:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	be = cP + -48
	if uint32(be&255) <= 9 {
		goto aB
	}
	o = 0
	goto b
v:
	bc = a9
	bd = 0
	q = ba
	X = bb
	goto u
o:
	a9 = c
	ba = p + -1
	bb = c + 1
	goto v
U:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cO + -43 {
	case 0:
	default:
		goto o
	case 2:
		goto aC
	}
	a9 = c + 1
	ba = p + -2
	bb = c + 2
	goto v
aC:
	a8 = 1
	bc = c + a8
	bd = a8
	q = p + -2
	X = c + 2
	goto u
aB:
	bL = base.I64_extend_i32_u(be) & 255
	cQ = base.B2i32(17 < uint32(q))
	if 17 < uint32(q) {
		goto aD
	}
	Y = q
aE:
	if Y == 0 {
		bO = bL
		goto w
	}
	Z = X
	bf = Y
	bM = bL
aF:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bg = cR + -48
	if uint32(bg&255) <= 9 {
		goto aG
	}
	o = 0
	goto b
w:
	if 17 < uint32(q) {
		goto aH
	}
	bi = 1
aI:
	bj = q + -18
	if uint32(q) < uint32(bj) {
		goto aJ
	}
	bk = bj
aK:
	aa = bk
	ab = bi
	v = bO
aL:
	if aa == 0 {
		goto aM
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bl = cS + -48
	if uint32(bl&255) <= 9 {
		goto aN
	}
	o = 0
	goto b
aD:
	Y = 18
	goto aE
aO:
	bO = bN
	goto w
aG:
	bN = bM*10 + base.I64_extend_i32_u(bg)&255
	bh = bf + -1
	if bh != 0 {
		Z = Z + 1
		bf = bh
		bM = bN
		goto aF
	}
	goto aO
aH:
	bi = X + 18
	goto aI
aJ:
	bk = 0
	goto aK
aM:
	if bd != 0 {
		goto aP
	}
	bR = 0
	if bR <= v {
		bS = v
		goto x
	}
	o = bR
	goto b
aN:
	C = 0
	Fn12736(m, A, v, C, 10, C)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if dB != C {
		o = C
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(A)))
	bQ = bP + base.I64_extend_i32_u(bl)&255
	if uint64(bP) <= uint64(bQ) {
		aa = aa + -1
		ab = ab + 1
		v = bQ
		goto aL
	}
	o = C
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	o = 1
	goto b
aP:
	if 9223372036854775808 < uint64(v) {
		o = 0
		goto b
	}
	bS = 0 - v
	goto x
Z:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	bw = c6
	bx = c5
	goto m
y:
	ac = 1
	goto p
W:
	ae = base.I64_rem_s(l, int64(1000))
	bp = base.I32_wrap_i64(ae) * 1000
	if ae < 0 {
		goto aQ
	}
	bq = bp
aR:
	dC = base.I64_div_s(l, int64(1000))
	Q = ae>>63 + dC
	P = bq
	goto h
X:
	if -1 < l {
		bT = l
		goto aS
	}
	if l == int64(-9223372036854775807-1) {
		goto aT
	}
	bT = 0 - l
aS:
	if uint64(bT) < 20000000001 {
		Q = l
		P = 0
		goto h
	}
	bU = 1000
	bV = base.I64_div_s(l, bU)
	ad = l - bV*bU
	bn = base.I32_wrap_i64(ad) * 1000
	if ad < 0 {
		goto aU
	}
	bo = bn
aV:
	Q = ad>>63 + bV
	P = bo
	goto h
aT:
	cV = 37
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(cV)
	goto y
aU:
	bo = bn + 1000000
	goto aV
aQ:
	bq = bp + 1000000
	goto aR
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cY|P == 0 {
		cZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
		*(*int32)(unsafe.Add(a, uint32(B)+2)) = cZ
		ac = 0
		goto p
	}
	c0 = 4
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(c0)
	goto y
}
func Fn10183(m *base.Module, l0 int32) int32 {
	a := m.M
	var a7, b, j, T, a8, L, B, a9, ba, bb, bc, p, N, U, bd, be int32
	var bf, V, W, q, r, X, Y, O, Z, aa, ab, ac, ad, ae, af, bg int32
	var ag, ah, ai, aj, ak, P, k, bh, al, Q, bi, bj, am, bk, bl, bm int32
	var f, bn, bo, bp, an, bq, br, l, ao, ap, bs, bt, bu, bv, aq, s int32
	var ar, t, bw, bx, as, C, by, bz, bA, bB, u, at, au, bC, bD, bE int32
	var bF, D, av, bG, aw, c, bH, v, E, ax, ay, az, aA, g, bI, bJ int32
	var aB, F, bK, bL, bM, bN, w, aC, aD, bO, bP, bQ, bR, G, aE, bS int32
	var aF, d, bT, x, H, aG, aH, aI, aJ, aK, aL, aM, bU, A, bV, bW int32
	var aN, aO, n, aP, bX, aQ, R, bY, aR, aS, aT, bZ, b0, aU, I, b1 int32
	var b2, b3, b4, y, aV, aW, b5, b6, b7, b8, J, aX, b9, aY, e, ca int32
	var o, cb, z, S, aZ, cc, cd, ce, a0, a1, h, a2, a3, a4, a5, i int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, a6, K, cG, cH, cI int64
	var cJ int64
	_ = bn
	a7 = m.G0
	b = a7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = Fn3114(m, l0, b+8)
	a = m.M
	if j != 0 {
		goto u
	}
	T = b + 120
	a8 = m.G0
	L = a8 - 16
	m.G0 = L
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ba = *(*int32)(unsafe.Add(a, _consts[78]))
	if ba == 2 {
		goto w
	}
	Fn8564(m, L+15)
	a = m.M
w:
	bb = *(*int32)(unsafe.Add(a, _consts[81]))
	if a9 == bb {
		goto x
	}
	Fn8565(m, T, B)
	a = m.M
y:
	m.G0 = L + 16
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bc == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U == 0 {
		goto A
	}
	m.T0[U].(func(*base.Module, int32))(m, N)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bd == 0 {
		goto c
	}
	Fn12726(m, N)
	a = m.M
	i = 0
b:
	m.G0 = b + 160
	return i
g:
	Fn11158(m, j, q, k, q, 19598680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = j + q
B:
	if j != r {
		goto C
	}
	i = 0
	goto b
x:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8566(m, T)
	a = m.M
	goto y
c:
	i = 0
	goto b
z:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(be < bf) {
		Fn8601(m, p)
		a = m.M
		i = 0
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
	goto c
D:
	k = P - j + 1
	if k == 0 {
		goto d
	}
	if uint32(k) < uint32(q) {
		goto E
	}
	if q == k {
		goto d
	}
	goto g
C:
	X = -1
	Y = r + X
	O = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if X < O {
		ak = O
		P = Y
		goto F
	}
	Z = r + -2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = base.I32_extend8_s(aa)
	if ab < -64 {
		goto G
	}
	ai = aa & 31
	aj = Z
H:
	ak = ai<<6 | O&63
	P = aj
F:
	if ak&2097119 != 69 {
		r = P
		goto B
	}
	goto D
G:
	ac = r + -3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = base.I32_extend8_s(ad)
	if ae < -64 {
		goto I
	}
	ag = ad & 15
	ah = ac
J:
	ai = ag<<6 | ab&63
	aj = ah
	goto H
I:
	af = r + -4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = bg&7<<6 | ae&63
	ah = af
	goto J
d:
	al = j + k
	Q = q - k
	if -1 < Q {
		goto K
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bj, 16907809)
	a = m.M
	f = bi
e:
	if f == 0 {
		goto L
	}
	bn = 0
	cf = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cf
	bo = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if bo == 2 {
		aq = 20507172
		goto M
	}
	bp = 20507168
	an = b + 112
	bq = 0
	br = m.G0
	l = br - 32
	m.G0 = l
	ao = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bq
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ao
	bs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bs
	cg = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cg
	bt = *(*int32)(unsafe.Add(a, _consts[107]))
	if bt != 2 {
		goto N
	}
	Fn4273(m, ap)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ao
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bv == bu {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = l + 32
	aq = 20507172
M:
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	t = Fn873(m, s, b+112, -2147483647, 0)
	a = m.M
	if t != 0 {
		goto i
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bx + 88
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bw
	if C == 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bz = *(*int32)(unsafe.Add(a, _consts[78]))
	if bz == 2 {
		goto Q
	}
	bA = 0
	bB = m.G0
	u = bB - 16
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bA
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 159
	bC = *(*int32)(unsafe.Add(a, _consts[78]))
	if bC != 2 {
		goto R
	}
	Fn4273(m, au)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = at
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bE == bD {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = u + 16
Q:
	bF = *(*int32)(unsafe.Add(a, _consts[81]))
	if by == bF {
		goto S
	}
	D = b + 120
	av = 0
	bG = m.G0
	aw = 48
	c = bG - aw
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(av)
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bH)
	Fn11411(m, c+36, c+47)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = ck
	m.G0 = c + aw
	cl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
i:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto k
	}
	Fn2144(m, s)
	a = m.M
k:
	if t != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	cp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
U:
	Fn8816(m, b+8)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	i = 0
	goto b
E:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j+k))))
	if bh < -64 {
		goto g
	}
	goto d
S:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	v = b + 48
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto V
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
	if al != 0 {
		am = 0
		bk = Fn3050(m, al, Q, 1, am, am)
		a = m.M
		f = bk
		goto e
	}
	if Q == 0 {
		f = 20275416
		goto e
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bm, 16907861)
	a = m.M
	f = bl
	goto e
N:
	Fn8670(m, bp, l+8)
	a = m.M
	goto h
R:
	Fn11406(m, u+4)
	a = m.M
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ax)
	goto i
T:
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = aA + 1
W:
	g = Fn862(m, 20189268, t)
	a = m.M
	if g == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, _consts[77])) = aK
	if aK != 0 {
		goto n
	}
	Fn2144(m, 20189268)
	a = m.M
n:
	if g == 0 {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	bU = m.G0
	A = bU - 16
	m.G0 = A
	if g != 0 {
		goto Z
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	K = -1
p:
	m.G0 = A + 16
	if K != -1 {
		goto q
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = b0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
	if I == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b2 == 2 {
		goto aa
	}
	b3 = 0
	b4 = m.G0
	y = b4 - 16
	m.G0 = y
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = b3
	aW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 159
	b5 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b5 != 2 {
		goto ab
	}
	Fn4273(m, aW)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aV
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if b7 == b6 {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = y + 16
aa:
	b8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if b1 != b8 {
		goto ac
	}
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = bJ + 88
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bI
	if F == 0 {
		goto ad
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = *(*int32)(unsafe.Add(a, _consts[78]))
	if bL == 2 {
		goto ae
	}
	bM = 0
	bN = m.G0
	w = bN - 16
	m.G0 = w
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bM
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 159
	bO = *(*int32)(unsafe.Add(a, _consts[78]))
	if bO != 2 {
		goto af
	}
	Fn4273(m, aD)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aC
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bQ == bP {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = w + 16
ae:
	bR = *(*int32)(unsafe.Add(a, _consts[81]))
	if bK == bR {
		goto ag
	}
	G = b + 120
	aE = 0
	bS = m.G0
	aF = 48
	d = bS - aF
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aE)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bT)
	Fn11411(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = cw
	m.G0 = d + aF
	cx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
ah:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto Y
ag:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	x = b + 80
	H = Fn12722(m, 8)
	a = m.M
	if H != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn11406(m, w+4)
	a = m.M
	goto s
ai:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = 19765396
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aG)
	goto ah
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		i = h
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		i = h
		goto b
	}
	Fn2144(m, g)
	a = m.M
	i = h
	goto b
ac:
	J = b + 120
	aX = 0
	b9 = m.G0
	aY = 48
	e = b9 - aY
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aX)
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ca)
	Fn11411(m, e+36, e+47)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = cJ
	m.G0 = e + aY
	o = 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cb == 0 {
		h = o
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if S == 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ == 0 {
		goto ak
	}
	m.T0[aZ].(func(*base.Module, int32))(m, S)
	a = m.M
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cc == 0 {
		h = o
		goto a
	}
	Fn12726(m, S)
	a = m.M
	h = o
	goto a
q:
	h = base.B2i32(uint64(K+-4301) < 18446744073709543015)
	goto a
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+84)))
	aN = bW & 16777216
	if aN != 0 {
		n = g
		goto t
	}
	aO = Fn507(m, g)
	a = m.M
	if aO != 0 {
		n = aO
		goto t
	}
	K = -1
	goto p
t:
	aP = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(aP) {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_s(bX * (1 - aP&3))
	aR = 0
am:
	if aN != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	cF = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aR != 0 {
		goto an
	}
	a6 = cF
ao:
	K = a6
	goto p
al:
	aQ = 8
	R = 1
	bY = Fn1664(m, n, A+aQ, aQ, R, R, R)
	a = m.M
	aR = int32(uint32(bY) >> 31)
	goto am
an:
	a6 = -1
	goto ao
ab:
	Fn11406(m, y+4)
	a = m.M
	goto r
aj:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(cd < ce) {
		Fn8601(m, z)
		a = m.M
		h = o
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		h = o
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		h = o
		goto a
	}
	Fn2144(m, z)
	a = m.M
	h = o
	goto a
}
func Fn10267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, j, bu, Y, b, Z, aa, bv, bw, bx, ab, ac, by, k, ad, G int32
	var ae, af, ag, ah, H, x, bz, bA, bB, e, ai, aj, ak, bC, al, am int32
	var bD, an, o, y, ao, bE, ap, bF, aq, ar, bG, bH, c, as, at, bI int32
	var au, z, bJ, av, I, aw, ax, ay, bK, bL, A, bM, bN, bO, bP, bQ int32
	var g, az, aA, bR, aB, bS, bT, B, aC, bU, bV, bW, bX, C, bY, p int32
	var h, aD, aE, bZ, aF, aG, aH, b0, b1, J, b2, l, b3, K, aI, aJ int32
	var b4, b5, b6, s, b7, D, L, N, n, aK, aL, O, aM, b8, aN, E int32
	var u, aO, aP, aQ, b9, P, ca, cb, cc, cd, ce, f, aR, aS, cf, aT int32
	var aU, cg, aV, Q, ch, R, S, ci, cj, ck, cl, t, cm, q, cn, co int32
	var cp, i, aW, aX, cq, aY, aZ, cr, d, T, a0, cs, U, a1, v, V int32
	var a2, ct, cu, cv, a3, a4, W, a5, a6, a7, F, cw, w, cx, a8, a9 int32
	var cy, ba, cz, cA, cB, cC, cD, cE, cF, cG, bb, bc, cH, r, cI, cJ int32
	var cK, cL, cM, cN, bd, cO, cP, cQ, cR, cS, cT, be int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, X, bf, bg int64
	var bh, bi, c7, c8, c9, da, db, dc, dd, de, df, dg, bj, bk, bl, bm int64
	var bn, dh, di, dj, dk, dl, dm, dn, do, dp, bo, bp, bq, br, bs, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	_, _ = bZ, cq
	bt = m.G0
	j = bt - 32
	m.G0 = j
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if bu != 0 {
		goto y
	}
	Y = 20
z:
	b = l1
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < Z {
		goto A
	}
	aa = 44
B:
	switch aa {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	case 15:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	case 18:
		goto T
	case 19:
		goto U
	case 20:
		goto V
	case 21:
		goto W
	case 22:
		goto X
	case 23:
		goto Y
	case 24:
		goto Z
	case 25:
		goto aa
	case 26:
		goto ab
	case 27:
		goto ac
	case 28:
		goto ad
	case 29:
		goto ae
	case 30:
		goto af
	case 31:
		goto ag
	case 32:
		goto ah
	case 33:
		goto ai
	case 34:
		goto aj
	case 35:
		goto ak
	case 36:
		goto al
	case 37:
		goto am
	case 38:
		goto an
	case 39:
		goto ao
	case 40:
		goto ap
	case 41:
		goto aq
	case 42:
		goto ar
	case 43:
		goto as
	case 44:
		goto at
	case 45:
		goto au
	case 46:
		goto av
	case 47:
		goto aw
	case 48:
		goto ax
	case 49:
		goto ay
	case 50:
		goto az
	case 51:
		goto aA
	case 52:
		goto aB
	case 53:
		goto aC
	case 54:
		goto aD
	case 55:
		goto aE
	case 56:
		goto aF
	case 57:
		goto aG
	case 58:
		goto aH
	case 59:
		goto aI
	case 60:
		goto aJ
	case 61:
		goto aK
	case 62:
		goto aL
	case 63:
		goto aM
	case 64:
		goto aN
	}
	Fn10330(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = j + 32
	return
y:
	Y = 16
	goto z
g:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
aP:
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cT)
	goto g
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+60))
	b = cS + 8
	goto f
aM:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10329(m, l0, cP, cQ, l3)
	a = m.M
	goto a
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	b = cO + 8
	goto f
aK:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	bd = b + 4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 31
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 8
	Fn10328(m, l0, bd, j+12)
	a = m.M
	goto a
aJ:
	Fn10327(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10326(m, l0, cM, l2, l3)
	a = m.M
	goto a
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10325(m, l0, cL, l2, l3)
	a = m.M
	goto a
aG:
	Fn10324(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aF:
	bb = 8
	bc = b + bb
	cH = m.G0
	r = cH - 48
	m.G0 = r
	cI = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	Fn10267(m, l0, cI+bb, l2, l3)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ == -1 {
		goto aQ
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10460(m, r+8, bc, cK)
	a = m.M
	Fn9637(m, l0)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
aQ:
	m.G0 = r + 48
	goto a
aE:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10322(m, l0, b+4, cG, l3)
	a = m.M
	goto a
aD:
	F = b + 4
	cw = m.G0
	w = cw - 48
	m.G0 = w
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if a8 == 2 {
		goto aR
	}
	a9 = a8
aS:
	if a9&1 != 0 {
		goto aT
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cy == 255 {
		goto d
	}
	ba = 8
	cz = *(*int32)(unsafe.Add(a, uint32(F)+16))
	Fn10267(m, w+ba, cz+ba, l2, l3)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cA != -1 {
		goto aU
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
h:
	m.G0 = w + 48
	goto a
aC:
	aZ = b + 4
	cr = m.G0
	d = cr - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if T == 0 {
		goto aV
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(a0)))
	Fn10267(m, d, cs+8, l2, l3)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == -1 {
		goto aW
	}
	dq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
i:
	m.G0 = d + 48
	goto a
aB:
	Fn10319(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aA:
	Fn10318(m, l0, b+4, l2, l3)
	a = m.M
	goto a
az:
	Fn10317(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ay:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = m.G0
	q = cm - 48
	m.G0 = q
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((cn+-1)&255) {
		goto aX
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(co)
aX:
	cp = Fn2184(m, t)
	a = m.M
	if cp != 0 {
		goto aY
	}
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto aZ
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aW + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	dp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dp
	cq = 0
	bo = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bs
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a1:
	m.G0 = q + 48
	goto a
ax:
	Fn10315(m, l0, b+4, l2)
	a = m.M
	goto a
aw:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10314(m, l0, b+4, cl)
	a = m.M
	goto a
av:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10313(m, l0, b+4, ck, l3)
	a = m.M
	goto a
au:
	Fn10312(m, l0, b+4, l2, l3)
	a = m.M
	goto a
at:
	Fn10311(m, l0, b, l2, l3)
	a = m.M
	goto a
as:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10310(m, l0, b+4, cj, l3)
	a = m.M
	goto a
ar:
	Fn10309(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aq:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10308(m, l0, b+4, ci, l3)
	a = m.M
	goto a
ap:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = m.G0
	f = ce - 48
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aR == 2 {
		goto a2
	}
	aS = aR
a3:
	Fn9636(m, f+8, cd, aS&1, cc)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cf == -1 {
		goto a4
	}
	dk = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
a5:
	m.G0 = f + 48
	goto a
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ca == 2 {
		goto aP
	}
	goto g
an:
	Fn10306(m, l0, b+4, l2, l3)
	a = m.M
	goto a
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10305(m, l0, b+4, b9, l3)
	a = m.M
	goto a
al:
	Fn10304(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ak:
	Fn10303(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aj:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E == 20214836 {
		goto a6
	}
	u = Fn12722(m, 72)
	a = m.M
	if u == 0 {
		goto a7
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
a8:
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 2147483711
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a9:
	goto a
ai:
	Fn10301(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ah:
	J = b + 4
	b2 = m.G0
	l = b2 - 48
	m.G0 = l
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	Fn10425(m, l+8, b3, l2)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aJ == -1 {
		goto ba
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b4
	dh = *(*int64)(unsafe.Add(a, uint32(l)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
j:
	m.G0 = l + 48
	goto a
ag:
	Fn10299(m, l0, b+4, l2, l3)
	a = m.M
	goto a
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10298(m, l0, b+4, b1, l3)
	a = m.M
	goto a
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10297(m, l0, b+4, b0, l3)
	a = m.M
	goto a
ad:
	aH = b + 4
	Fn10296(m, l0, aH, aH, l2, l3)
	a = m.M
	goto a
ac:
	aG = b + 4
	Fn10295(m, l0, aG, aG, l2, l3)
	a = m.M
	goto a
ab:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = m.G0
	p = bY - 48
	m.G0 = p
	if C == 20198636 {
		goto bb
	}
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto bc
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	dg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dg
	bZ = 0
	bj = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bn
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
be:
	m.G0 = p + 48
	goto a
aa:
	Fn10293(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Z:
	Fn10292(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Y:
	Fn10291(m, l0, b+4, l2, l3)
	a = m.M
	goto a
X:
	Fn10290(m, l0, b+4, l2, l3)
	a = m.M
	goto a
W:
	Fn10289(m, l0, b+4, l2, l3)
	a = m.M
	goto a
V:
	Fn10288(m, l0, b+4, l2, l3)
	a = m.M
	goto a
U:
	Fn10287(m, l0, b+4, l2, l3)
	a = m.M
	goto a
T:
	Fn10286(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	Fn10285(m, l0, b+4, l2, l3)
	a = m.M
	goto a
R:
	Fn10284(m, l0, b+8, l2, l3)
	a = m.M
	goto a
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10283(m, l0, b+8, bX, l3)
	a = m.M
	goto a
P:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10282(m, l0, bU, bV, bW, l3)
	a = m.M
	goto a
O:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = m.G0
	g = bQ - 48
	m.G0 = g
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if az == 2 {
		goto bf
	}
	aA = az
bg:
	Fn10073(m, g+8, bP, aA&1)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bR == -1 {
		goto bh
	}
	db = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
bi:
	m.G0 = g + 48
	goto a
N:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10280(m, l0, bN, l2, l3)
	a = m.M
	goto a
M:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bH = m.G0
	c = bH - 112
	m.G0 = c
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if as == 2 {
		goto bj
	}
	at = as
bk:
	Fn10190(m, c, l2, at&1)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI == -1 {
		goto bl
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
k:
	m.G0 = c + 112
	goto a
L:
	Fn10278(m, l0, b+4, l2, l3)
	a = m.M
	goto a
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bB = m.G0
	e = bB - 48
	m.G0 = e
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ai == 2 {
		goto bm
	}
	aj = ai
bn:
	ak = 1
	Fn10343(m, e+8, l2, aj&ak, bA&ak)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC == -1 {
		goto bo
	}
	cX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
b:
	m.G0 = e + 48
	goto a
J:
	Fn10276(m, l0, b+4, l2, l3)
	a = m.M
	goto a
I:
	Fn10275(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	Fn10274(m, l0, b+4, l2, l3)
	a = m.M
	goto a
G:
	ac = 8
	by = m.G0
	k = by - 48
	m.G0 = k
	Fn10363(m, k+ac, b+ac, l2, l3)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k)+20))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if af == -1 {
		goto bp
	}
	cU = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
bq:
	m.G0 = k + 48
	goto a
F:
	Fn10272(m, l0, b+4, l2, l3)
	a = m.M
	goto a
E:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw == 20198636 {
		goto br
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	Fn10267(m, l0, bx+8, l2, l3)
	a = m.M
bs:
	goto a
D:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10270(m, l0, bv, l2, l3)
	a = m.M
	goto a
C:
	Fn10269(m, l0, b+8, l2, l3)
	a = m.M
	goto a
A:
	aa = Z + -3
	goto B
br:
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741824 <= ab {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = ab + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto bs
bu:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if G != 0 {
		H = G
		goto l
	}
	ag = 20198636
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ah {
		H = ag
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = ah + 1
	H = ag
l:
	x = Fn2567(m, 3)
	a = m.M
	if x == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto bq
bm:
	aj = bz
	goto bn
bo:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bD {
	default:
	case 1:
		goto bv
	case 2:
		an = al
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if am != -2 {
		goto bw
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y < 1073741824 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto b
m:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(an)
	goto n
bv:
	if al&255 != 0 {
		goto n
	}
	an = 0
	goto m
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	if y == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
bw:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if bE == 0 {
		goto by
	}
	ap = Fn3049(m, o, ao)
	a = m.M
	if ap != 0 {
		aq = ap
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	if 4294967293 < uint32(am+ar) {
		goto b
	}
	Fn12725(m, o)
	a = m.M
	goto b
by:
	bF = Fn10346(m, o, ao)
	a = m.M
	aq = bF
	goto o
bj:
	at = bG
	goto bk
bl:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bJ {
	default:
	case 1:
		goto bz
	case 2:
		av = au
		goto p
	}
q:
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z < 0 {
		goto bA
	}
	aw = 2
bB:
	switch aw {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		A = I
		goto c
	}
	ax = Fn1669(m, X)
	a = m.M
	if ax != 0 {
		A = ax
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(av)
	goto q
bz:
	if au&255 != 0 {
		goto q
	}
	av = 0
	goto p
bE:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bi
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c7
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bh
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c8
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bg
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c9
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bf
	da = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = da
	bM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bM
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto k
bD:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	Fn8835(m, c+72, c+40)
	a = m.M
	if z == 0 {
		goto bF
	}
	Fn12725(m, I)
	a = m.M
bF:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bK != 0 {
		goto bE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	A = bL
	goto c
bC:
	ay = Fn1650(m, X)
	a = m.M
	if ay != 0 {
		A = ay
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	aw = z ^ -2147483648
	goto bB
bf:
	aA = bO
	goto bg
bh:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bT {
	default:
	case 1:
		goto bG
	case 2:
		goto r
	}
s:
	if bS&1 != 0 {
		goto bH
	}
	B = 20150632
bI:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto bi
r:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aB)
	goto s
bG:
	if aB&255 != 0 {
		goto s
	}
	goto r
bH:
	B = 20150616
	goto bI
bc:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741824 <= aF {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aF + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto be
bL:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if aI == 0 {
		goto bN
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[79]))
	if b5 < b6 {
		goto bO
	}
	Fn8971(m, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	O = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		aN = O
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = b8
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	goto j
bN:
	s = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if s != 0 {
		goto bQ
	}
	L = 1
t:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn12722(m, 72)
	a = m.M
	if n == 0 {
		goto bL
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
bR:
	aL = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto j
bQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	D = Fn12722(m, s)
	a = m.M
	if D == 0 {
		goto bM
	}
	if s == 0 {
		L = D
		goto t
	}
	base.MemoryCopy(m, D, b7, s)
	L = D
	goto t
a7:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	aQ = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < aQ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aQ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20214836
	goto a9
a2:
	aS = cb
	goto a3
a4:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cg {
	default:
	case 1:
		goto bT
	case 2:
		aV = aT
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aU != -2 {
		goto bU
	}
	S = Q
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	goto a5
u:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aV)
	goto v
bT:
	if aT&255 != 0 {
		goto v
	}
	aV = 0
	goto u
bV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+20))
	R = Fn740(m, Q, ch)
	a = m.M
	if R == 0 {
		goto bV
	}
	if aU < 1 {
		S = R
		goto w
	}
	Fn12725(m, Q)
	a = m.M
	S = R
	goto w
aZ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a1
aV:
	Fn8624(m, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if T == 1 {
		a7 = U
		goto x
	}
	v = U
	V = a0 + 4
	a2 = T<<2 + -4
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn10267(m, d, ct+8, d+44, l3)
	a = m.M
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[79]))
	if cu < cv {
		goto bY
	}
	Fn8601(m, v)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5 == -1 {
		goto bZ
	}
	du = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	goto i
b0:
	a7 = W
	goto x
bY:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
	goto e
bZ:
	a6 = a2 + -4
	if a6 != 0 {
		v = W
		V = V + 4
		a2 = a6
		goto bX
	}
	goto b0
d:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn10267(m, l0, cF+8, l2, l3)
	a = m.M
	goto h
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	Fn10267(m, l0, cE+8, l2, l3)
	a = m.M
	goto h
aR:
	a9 = cx
	goto aS
aU:
	Fn9637(m, w+8)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((cC+-1)&255) {
		goto d
	}
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cD)
	goto d
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, u, a9, g, ai, ba, l, bb, bc, aj, ak, bd, al, be, bf int32
	var am, bg, bh, B, R, S, T, p, n, o, h, C, an, A, q, bi int32
	var bj, e, v, ao, ap, U, bk, aq, w, bl, bm, bn, D, ar, as, E int32
	var bo, bp, V, x, W, at, au, av, aw, X, bq, ax, ay, F, az, Y int32
	var br, aA, aB, Z, G, aC, H, r, bs, c, bt, bu, aD, bv, k, aE int32
	var aF, bw, bx, aa, ab, aG, I, by, s, bz, J, ac, i, aH, aI, bA int32
	var bB, bC, f, aJ, aK, ad, bD, ae, aL, af, aM, aN, aO, aP, bE, bF int32
	var aQ, K, bG, bH, bI, bJ, y, aR, aS, bK, bL, bM, bN, L, aT, bO int32
	var aU, d, bP, z, N, aV, aW, aX, ag, aY, aZ, O, a0, a1, a2, a3 int32
	var bQ, t, bR, P, ah, j, a4, a5, bS, bT, a6, a7, Q, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN int64
	a8 = m.G0
	b = a8 - 256
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a9 != 2 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
w:
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = Fn862(m, ba, g)
	a = m.M
	if l == 0 {
		goto x
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if l == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	if l == 20198636 {
		goto z
	}
	Fn10356(m, l0, l1, b+88, l2, l3)
	a = m.M
A:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[79]))
	if bS < bT {
		goto B
	}
	Fn8601(m, l)
	a = m.M
a:
	m.G0 = b + 256
	return
h:
	if uint32(S) < 2 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aZ
	if aZ != 0 {
		goto i
	}
	Fn2144(m, ag)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2144(m, O)
	a = m.M
	goto a
j:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto h
x:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bF + 88
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE
	if K == 0 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[78]))
	if bH == 2 {
		goto D
	}
	bI = 0
	bJ = m.G0
	y = bJ - 16
	m.G0 = y
	aR = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bI
	aS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 255
	bK = *(*int32)(unsafe.Add(a, _consts[78]))
	if bK != 2 {
		goto E
	}
	Fn4273(m, aS)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aR
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bM == bL {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = y + 16
D:
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	if bG == bN {
		goto F
	}
	L = b + 216
	aT = 0
	bO = m.G0
	aU = 48
	d = bO - aU
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bP)
	Fn11411(m, d+36, d+47)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = cB
	m.G0 = d + aU
	goto f
v:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+15)))
	if aj == 2 {
		goto G
	}
	ak = aj
H:
	Fn10354(m, b+128, l2, bb&1, ak&3)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al == -1 {
		goto I
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	be = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto a
G:
	ak = bc
	goto H
I:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	am = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(am) < 2 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	B = bh
	R = bg
K:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto b
	}
	T = R * 24
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = b + 56
	o = b + 176
	h = b + 48 | 4
	switch S {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	C = b + 96
	an = T
	A = B
N:
	q = b + 88
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = m.G0
	e = bj - 64
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	U = Fn1799(m, bi, v, e+12)
	a = m.M
	if U < ap {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != 0 {
		goto Q
	}
	aq = 0
R:
	D = aq
l:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto m
	}
	Fn2144(m, v)
	a = m.M
m:
	if -1 < U {
		goto S
	}
	E = e + 24
	b1 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = b4
	X = 1
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	m.G0 = e + 64
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq != 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		f = ax
		goto c
	}
	ay = an + -24
	if ay != 0 {
		an = ay
		A = A + 24
		goto N
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by == -2 {
		goto U
	}
	Fn10460(m, l0, l1, I)
	a = m.M
V:
	goto h
J:
	B = u + 4
	R = am
	goto K
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	Fn10356(m, l0, l1, b+128, l2, l3)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aK {
		goto d
	}
	ad = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		ae = ad
		goto X
	}
	Fn2144(m, f)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = bD
X:
	if 1073741823 < ae {
		goto d
	}
	aL = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if uint32(S) < 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	if aN != 0 {
		goto o
	}
	Fn2144(m, af)
	a = m.M
o:
	if p == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
p:
	cu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	bC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW = bC
	aX = 1
	goto j
Y:
	cm = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(h))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ct
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bB
	goto p
T:
	ce = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(h))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cl
	bA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bA
	goto p
M:
	if p != 0 {
		goto Z
	}
	Z = 0
aa:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = T
	H = B
ab:
	r = b + 48
	bs = m.G0
	c = bs - 96
	m.G0 = c
	if Z == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn8989(m, c+8, H, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 0 {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
q:
	m.G0 = c + 96
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == -1 {
		goto ad
	}
	ca = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	if ab == -2 {
		goto r
	}
	aW = aa
	aX = ab
	goto j
L:
	F = b + 136
	az = T
	Y = B
ae:
	Fn10334(m, b+128, Y, p)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if br != 0 {
		goto Y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA != 0 {
		f = aA
		goto c
	}
	aB = az + -24
	if aB != 0 {
		az = aB
		Y = Y + 24
		goto ae
	}
	goto b
P:
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto af
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bm = *(*int32)(unsafe.Add(a, _consts[78]))
	if bm == 2 {
		goto ag
	}
	Fn8564(m, e+63)
	a = m.M
ag:
	bn = *(*int32)(unsafe.Add(a, _consts[81]))
	if bl == bn {
		goto ah
	}
	Fn8565(m, e+24, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
	D = w
	goto l
Q:
	aq = bk
	goto R
ah:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	Fn8566(m, e+24)
	a = m.M
	D = w
	goto l
S:
	if D == 0 {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	V = bp
	x = D
	W = bo << 4
aj:
	if W == 0 {
		goto ak
	}
	at = Fn8993(m, V, x)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto s
	}
	Fn2144(m, x)
	a = m.M
s:
	if at != 0 {
		V = V + 16
		x = at
		W = W + -16
		goto aj
	}
ai:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aw
	X = aw
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	X = 0
	goto n
Z:
	Z = b | 4
	goto aa
e:
	Fn8987(m, c+8, H, G)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv == 0 {
		goto al
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b8
	Fn10400(m, c+84, c+48)
	a = m.M
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	aF = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = b9
	bw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967296
	goto q
ac:
	Fn8988(m, c+8)
	a = m.M
	goto e
am:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto q
r:
	aG = aC + -24
	if aG != 0 {
		aC = aG
		H = H + 24
		goto ab
	}
	goto b
ad:
	if aa != 0 {
		f = aa
		goto c
	}
	goto r
U:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if s != 0 {
		goto ao
	}
	ac = 1
t:
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto ap
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
aq:
	aI = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto V
ap:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	J = Fn12722(m, s)
	a = m.M
	if J == 0 {
		goto ar
	}
	if s == 0 {
		ac = J
		goto t
	}
	base.MemoryCopy(m, J, bz, s)
	ac = J
	goto t
F:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	z = b + 216
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11406(m, y+4)
	a = m.M
	goto k
as:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 216
	cG = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cN
	bU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bU
	goto a
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bQ == -2 {
		goto at
	}
	Fn10460(m, l0, l1, g)
	a = m.M
au:
	goto A
at:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if t != 0 {
		goto av
	}
	ah = 1
u:
	j = Fn12722(m, 72)
	a = m.M
	if j == 0 {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
ax:
	a5 = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto au
aw:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	P = Fn12722(m, t)
	a = m.M
	if P == 0 {
		goto ay
	}
	if t == 0 {
		ah = P
		goto u
	}
	base.MemoryCopy(m, P, bR, t)
	ah = P
	goto u
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
}
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, b, a9, ba, bb, e, ae, af, bc, ag, bd, be, bf, ah, bg, bh int32
	var bi, l, bj, bk, bl, bm, bn, i, ai, aj, bo, bp, bq, br, ak, bs int32
	var bt, bu, al, am, bv, bw, bx, by, bz, S, T, an, t, bA, v, w int32
	var bB, bC, u, bD, ao, x, ap, n, bE, aq, U, V, ar, o, W, as int32
	var bF, at, X, au, av, y, bG, Y, Z, aw, aa, ax, ay, ab, z, bH int32
	var az, aA, aB, j, aC, bI, bJ, aD, A, bK, bL, bM, bN, p, aE, aF int32
	var bO, bP, bQ, bR, B, aG, bS, aH, c, bT, q, C, aI, aJ, aK, D int32
	var bU, bV, bW, bX, bY, bZ, k, aL, aM, b0, b1, b2, b3, aN, b4, b5 int32
	var b6, b7, b8, aO, E, b9, ca, cb, cc, r, aP, aQ, cd, ce, cf, cg int32
	var F, aR, ch, aS, d, ci, s, G, aT, H, cj, aU, aV, ck, cl, h int32
	var cm int32
	var cn, co, cp, cq, cr, aW, aX, aY, aZ, cs, ct, cu, cv, cw, cx, f int64
	var I, J, K, L, N, O, P, g, Q, R, a0, ac, ad, a1, a2, a3 int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a4, a5, a6, a7, cY, cZ int64
	var c0, c1 int64
	_, _, _, _ = bj, bD, bE, bV
	a8 = m.G0
	b = a8 - 160
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, _consts[118]))
	if a9 == 2 {
		ah = 20539516
		goto n
	}
	ba = 0
	bb = m.G0
	e = bb - 64
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ba
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 159
	bc = *(*int32)(unsafe.Add(a, _consts[118]))
	if bc != 2 {
		goto o
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20539516
	Fn4273(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = ae
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bd == ag {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = e + 64
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if be != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = bf
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10370(m, b, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh != 1 {
		goto q
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aZ
	cs = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aY
	ct = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aX
	cu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aW
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cv
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
a:
	m.G0 = b + 160
	return
r:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cl = m.G0
	h = cl - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 67
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19763364
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19763400
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8672(m, 19631636, 43, 19763348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a7
	cY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a6
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = a5
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a4
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	goto a
o:
	Fn10482(m, e+24, e+12)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if cn == 1 {
		co = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20539516
	goto d
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = 0
	cw = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cw
	bk = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if bk == 2 {
		ak = 20505700
		goto w
	}
	bl = 20505696
	bm = 0
	bn = m.G0
	i = bn - 32
	m.G0 = i
	ai = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bm
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bo
	cx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cx
	bp = *(*int32)(unsafe.Add(a, _consts[120]))
	if bp != 2 {
		goto x
	}
	Fn4273(m, aj)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ai
	br = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if br == bq {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 32
	ak = 20505700
w:
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = 8
	J = 4278190080
	K = 24
	L = 16711680
	N = 40
	O = 65280
	P = 56
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	bt = *(*int32)(unsafe.Add(a, _consts[121]))
	if bt == 2 {
		goto f
	}
	bu = 0
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bu
	am = Fn4272(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[121]))
	if bv != 2 {
		goto y
	}
	Fn4273(m, am)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = al
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bx == bw {
		goto g
	}
	Fn8563(m)
	a = m.M
f:
	Q = f<<(uint(P)%64) | f&O<<(uint(N)%64) | (f&L<<(uint(K)%64) | f&J<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&J | int64(uint64(f)>>(uint(K)%64))&L | (int64(uint64(f)>>(uint(N)%64))&O | int64(uint64(f)>>(uint(P)%64))))
	R = g<<(uint(P)%64) | g&O<<(uint(N)%64) | (g&L<<(uint(K)%64) | g&J<<(uint(I)%64)) | (int64(uint64(g)>>(uint(I)%64))&J | int64(uint64(g)>>(uint(K)%64))&L | (int64(uint64(g)>>(uint(N)%64))&O | int64(uint64(g)>>(uint(P)%64))))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if by != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	if b != 0 {
		goto A
	}
	Fn4147(m, 16960771, 1470)
	a = m.M
	S = 0
B:
	if S != 0 {
		j = S
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8670(m, bl, i+8)
	a = m.M
	goto e
g:
	goto f
y:
	Fn11485(m, al, am)
	a = m.M
	goto g
b:
	aC = Fn2180(m, l, bs, j, 0)
	a = m.M
	if aC != -1 {
		goto h
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = bJ + 88
	A = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bI
	if A == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bL = *(*int32)(unsafe.Add(a, _consts[78]))
	if bL == 2 {
		goto D
	}
	bM = 0
	bN = m.G0
	p = bN - 16
	m.G0 = p
	aE = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bM
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 159
	bO = *(*int32)(unsafe.Add(a, _consts[78]))
	if bO != 2 {
		goto E
	}
	Fn4273(m, aF)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aE
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if bQ == bP {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = p + 16
D:
	bR = *(*int32)(unsafe.Add(a, _consts[81]))
	if bK == bR {
		goto s
	}
	B = b + 80
	aG = 0
	bS = m.G0
	aH = 48
	c = bS - aH
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aG)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bT)
	Fn11411(m, c+36, c+47)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = cB
	m.G0 = c + aH
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	if aC != -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	D = b + 80
	cC = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cJ
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bU
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
z:
	if Q != 0 {
		goto H
	}
	a0 = base.I64_clz(R) + 64
I:
	T = base.I32_div_u_s((-99-base.I32_wrap_i64(a0))&255, int32(30))
	switch T {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W < T {
		goto L
	}
	as = 0
	bF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bF, 16908101)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	y = as
M:
	if y == 0 {
		goto u
	}
	if f|g == 0 {
		goto N
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = bG
	ac = Q
	ad = R
O:
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.I32_wrap_i64(ad) & 1073741823
	a1 = 30
	a2 = int64(uint64(ad)>>(uint(a1)%64)) | ac<<34
	a3 = int64(uint64(ac) >> (uint(a1) % 64))
	if a2|a3 != 0 {
		Y = Y + 4
		ac = a3
		ad = a2
		goto O
	}
N:
	Z = y + 8
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(uint32(aw) >> 3)
	if aa == 0 {
		goto k
	}
	ax = 3
	ay = aa << 2
	ab = aa<<(uint(ax)%32) | aw&ax
	z = 0
P:
	bH = *(*int32)(unsafe.Add(a, uint32(Z+ay+z)))
	if bH != 0 {
		goto Q
	}
	az = z + -4
	if ay+az != 0 {
		ab = ab + -8
		z = az
		goto P
	}
	aA = 1
R:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA
k:
	aB = Fn1662(m, y)
	a = m.M
	if aB == 0 {
		goto t
	}
	j = aB
	goto b
A:
	bz = Fn1661(m, b, 16, 1, 0)
	a = m.M
	S = bz
	goto B
K:
	if f|g == 0 {
		goto v
	}
	t = base.I32_wrap_i64(R) & 1073741823
	if 1024 < uint32(t) {
		goto S
	}
	o = t<<4 + 20252432
c:
	if o != 0 {
		j = o
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	if an != 0 {
		j = an
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a0 = base.I64_clz(Q)
	goto I
S:
	if 1073741823 < uint32(t) {
		goto T
	}
	bA = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if w == bA {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = bC + -1
	Fn2197(m, w)
	a = m.M
	x = w
V:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = t
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(x+ap))) = ap
	o = x
	goto c
T:
	n = Fn2372(m, 20)
	a = m.M
	if n != 0 {
		goto W
	}
	bE = Fn4137(m)
	a = m.M
	o = 0
	goto c
U:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bD = Fn4137(m)
		a = m.M
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = ao + 1
X:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	x = u
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	aq = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = aq + 1
Y:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 16
	U = t
	V = n + 12
Z:
	*(*int32)(unsafe.Add(a, uint32(V))) = U & 1073741823
	ar = int32(uint32(U) >> 30)
	if ar != 0 {
		U = ar
		V = V + 4
		goto Z
	}
	o = n
	goto c
L:
	at = 0
	X = Fn1646(m, T)
	a = m.M
	if X == at {
		au = W
		av = at
		goto aa
	}
	au = X + 12
	av = X
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	y = av
	goto M
Q:
	if z == 0 {
		goto k
	}
	aA = ab
	goto R
C:
	q = b + 80
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto ab
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11406(m, p+4)
	a = m.M
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
F:
	bV = 0
	cK = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cK
	bW = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if bW == 2 {
		aN = 20505716
		goto ad
	}
	bX = 20505712
	bY = 0
	bZ = m.G0
	k = bZ - 32
	m.G0 = k
	aL = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bY
	aM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b0
	cL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cL
	b1 = *(*int32)(unsafe.Add(a, _consts[125]))
	if b1 != 2 {
		goto ae
	}
	Fn4273(m, aM)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aL
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if b3 == b2 {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = k + 32
	aN = 20505716
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b6 = Fn2180(m, l, b4, b5, 0)
	a = m.M
	if b6 != -1 {
		goto ac
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = b8 + 88
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b7
	if E == 0 {
		goto af
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[78]))
	if ca == 2 {
		goto ag
	}
	cb = 0
	cc = m.G0
	r = cc - 16
	m.G0 = r
	aP = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cb
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 159
	cd = *(*int32)(unsafe.Add(a, _consts[78]))
	if cd != 2 {
		goto ah
	}
	Fn4273(m, aQ)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aP
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cf == ce {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = r + 16
ag:
	cg = *(*int32)(unsafe.Add(a, _consts[81]))
	if b9 == cg {
		goto r
	}
	F = b + 120
	aR = 0
	ch = m.G0
	aS = 48
	d = ch - aS
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aR)
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ci)
	Fn11411(m, d+36, d+47)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = cP
	m.G0 = d + aS
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H = b + 120
	cQ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cX
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cj
	goto G
ae:
	Fn8670(m, bX, k+8)
	a = m.M
	goto l
af:
	s = b + 120
	G = Fn12722(m, 8)
	a = m.M
	if G != 0 {
		goto aj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn11406(m, r+4)
	a = m.M
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(G))) = 19765396
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aT)
	goto ai
}
func Fn10505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c7, b, c8, a4, a5, c9, da, aj, a6, db, dc, a7, q, D, a8, a9 int32
	var ba, dd, de, P, x, bb, bc, bd, ak, i, r, E, df, be, al, dg int32
	var bf, dh, g, h, t, bg, di, dj, bh, j, k, l, y, bi, bj, am int32
	var bk, bl, bm, bn, bo, bp, bq, dk, br, bs, bt, bu, an, s, bv, dl int32
	var dm, Q, F, dn, do, f, c, dp, dq, bw, ao, ap, aq, dr, bx, ds int32
	var by, dt, bz, du, bA, dv, ar, d, bB, bC, dw, dx, R, dy, S, T int32
	var as, bD, u, bE, dz, at, au, av, aw, bF, ax, bG, bH, bI, bJ, bK int32
	var bL, bM, U, ay, az, aA, bN, bO, bP, aB, V, dA, W, dB, dC, dD int32
	var bQ, aC, bR, bS, bT, bU, aD, dE, bV, bW, bX, bY, aE, dF, bZ, dG int32
	var b0, dH, X, G, aF, H, b1, I, aG, b2, b3, z, b4, b5, Y, Z int32
	var aa, ab, b6, b7, b8, b9, ca, aH, cb, cc, aI, cd, ce, cf, cg, ch int32
	var ac, ci, cj, ck, cl, cm, aJ, ad, dI, ae, dJ, dK, dL, aK, aL, cn int32
	var co, cp, aM, cq, dM, cr, cs, J, ct, cu, cv, K, dN, n, aN, cw int32
	var cx, aO, e, cy, cz, dO, dP, af, dQ, ag, ah, aP, cA, v, cB, dR int32
	var aQ, aR, aS, aT, cC, aU, cD, cE, cF, dS, dT, dU, dV, dW, dX, aV int32
	var dY, w, ai, aW, cG, L, dZ, o, aX, cH, cI, d0, d1, cJ, aY, A int32
	var d2, cK, cL, cM, d3, aZ, cN, B, N, d4, d5, d6, cO, d7, d8, d9 int32
	var O, cP, ea, cQ, eb, cR, ec, cS, ed, cT, ee, cU, ef, cV, eg, cW int32
	var eh, cX, a0, p, ei, cY, a1, ej, ek, a2, cZ, c0, el, a3, em, c1 int32
	var en, c2, C, c3, c4, c5, c6 int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR float64
	c7 = m.G0
	b = c7 - 160
	m.G0 = b
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if a4 == 2 {
		goto K
	}
	a5 = a4
L:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	Fn10579(m, b+72, l2, a5&3, c9)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	da = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == -1 {
		goto M
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = er
	db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = db
	es = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = es
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
a:
	m.G0 = b + 160
	return
K:
	a5 = c8
	goto L
M:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dc {
	default:
	case 1:
		goto N
	case 2:
		a7 = aj
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D != -2 {
		goto O
	}
	Fn9641(m, b+72, q)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba == -1 {
		P = a8
		x = a9
		goto v
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ev
	dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto a
	}
w:
	Fn2144(m, q)
	a = m.M
	goto a
t:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a7)
	goto u
N:
	if aj&255 != 0 {
		goto u
	}
	a7 = 0
	goto t
v:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if bb == 0 {
		f = P
		c = x
		goto Q
	}
	bc = b + 8
	bd = 0
	ak = x + P
	if P != 0 {
		goto R
	}
	j = x
	k = bd
	l = 0
c:
	if j == ak {
		Q = k
		F = l
		goto m
	}
	y = ak
S:
	bi = -1
	bj = y + bi
	am = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if bi < am {
		an = bj
		s = am
		goto T
	}
	bk = y + -2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	bm = base.I32_extend8_s(bl)
	if bm < -64 {
		goto U
	}
	bt = bk
	bu = bl & 31
V:
	an = bt
	s = bu<<6 | am&63
T:
	if uint32(s+-9) < 5 {
		goto i
	}
	if s == 32 {
		goto i
	}
	if uint32(s) < 133 {
		goto d
	}
	bv = int32(uint32(s) >> 8)
	switch bv + -22 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto X
	case 26:
		goto Y
	default:
	}
	if bv != 0 {
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[126]))))
	if dm&1 == 0 {
		goto d
	}
i:
	if j != an {
		y = an
		goto S
	}
	Q = k
	F = l
m:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = Q - F
	*(*int32)(unsafe.Add(a, uint32(bc))) = x + F
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = dn
	c = do
Q:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if dp == 0 {
		goto g
	}
	if uint32(f) < 4 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&-2139062144 != 0 {
		goto h
	}
	bw = (c + 3) & -4
	if bw == c {
		goto aa
	}
	ao = bw - c
ab:
	ap = f + -4
	if uint32(ap) <= uint32(ao) {
		goto ac
	}
	aq = ao
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	if dr&-2139062144 != 0 {
		goto h
	}
	bx = aq + 4
	if uint32(bx) < uint32(ap) {
		aq = bx
		goto ad
	}
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(c+ap)))
	if ds&-2139062144 == 0 {
		goto g
	}
h:
	ar = Fn12723(m, 72)
	a = m.M
	if ar == 0 {
		goto ae
	}
	d = b + 144
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bB < 0 {
		goto af
	}
	bC = 3
ag:
	switch bC {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
e:
	bH = 72
	bI = b + bH
	Fn10560(m, bI, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2147483682
	base.MemoryCopy(m, ar, bI, bH)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
l:
	if D == -2 {
		goto P
	}
	if D < 1 {
		goto a
	}
	Fn12726(m, q)
	a = m.M
	goto a
O:
	de = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = de
	x = q
	goto v
R:
	i = x
	r = bd
ao:
	E = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if E <= -1 {
		goto ap
	}
	g = i + 1
	h = E & 255
n:
	t = g - i + r
	if uint32(h+-9) < 5 {
		goto j
	}
	if h == 32 {
		goto j
	}
	if uint32(h) < 133 {
		j = g
		k = t
		l = r
		goto c
	}
	bg = int32(uint32(h) >> 8)
	switch bg + -22 {
	case 0:
		goto aq
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		j = g
		k = t
		l = r
		goto c
	case 10:
		goto ar
	case 26:
		goto as
	default:
	}
	if bg != 0 {
		j = g
		k = t
		l = r
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[126]))))
	if di&1 == 0 {
		j = g
		k = t
		l = r
		goto c
	}
j:
	if g != ak {
		i = g
		r = t
		goto ao
	}
	bh = 0
	Q = bh
	F = bh
	goto m
ap:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	be = df & 63
	al = E & 31
	if !(4294967263 < uint32(E)) {
		g = i + 2
		h = al<<6 | be
		goto n
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bf = be<<6 | dg&63
	if !(4294967280 <= uint32(E)) {
		g = i + 3
		h = bf | al<<12
		goto n
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	g = i + 4
	h = bf<<6 | dh&63 | al<<18&1835008
	goto n
ar:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[126]))))
	if dj&2 == 0 {
		j = g
		k = t
		l = r
		goto c
	}
	goto j
as:
	if h != 12288 {
		j = g
		k = t
		l = r
		goto c
	}
	goto j
aq:
	if h != 5760 {
		j = g
		k = t
		l = r
		goto c
	}
	goto j
at:
	Q = k - j + y
	F = l
	goto m
U:
	bn = y + -3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bp = base.I32_extend8_s(bo)
	if bp < -64 {
		goto au
	}
	br = bn
	bs = bo & 15
av:
	bt = br
	bu = bs<<6 | bm&63
	goto V
au:
	bq = y + -4
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	br = bq
	bs = dk&7<<6 | bp&63
	goto av
d:
	goto at
X:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[126]))))
	if dl&2 != 0 {
		goto i
	}
	goto d
Y:
	if s == 12288 {
		goto i
	}
	goto d
W:
	if s == 5760 {
		goto i
	}
	goto d
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bJ|bK == 0 {
		goto o
	}
	if uint32(f) < 16 {
		goto aw
	}
	bL = 0
	bM = 3
	U = (c + bM) & -4
	ay = c - U
	az = f + ay
	aA = az & bM
	if c == U {
		bY = bL
		goto ax
	}
	bN = 0
	if 4294967292 < uint32(ay) {
		bR = bN
		bS = bN
		goto ay
	}
	bO = 0
	bP = bO
	aB = bO
az:
	V = c + aB
	dA = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	W = -65
	dB = int32(*(*int8)(unsafe.Add(a, uint32(V+1))))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(V+2))))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(V+3))))
	bQ = bP + base.B2i32(W < dA) + base.B2i32(W < dB) + base.B2i32(W < dC) + base.B2i32(W < dD)
	aC = aB + 4
	if aC != 0 {
		bP = bQ
		aB = aC
		goto az
	}
	bR = bQ
	bS = aC
ay:
	bT = bR
	bU = ay
	aD = c + bS
aA:
	dE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bV = bT + base.B2i32(-65 < dE)
	bW = 1
	bX = bU + bW
	if bX != 0 {
		bT = bV
		bU = bX
		aD = aD + bW
		goto aA
	}
	bY = bV
ax:
	if aA == 0 {
		X = bL
		goto p
	}
	aE = U + az&2147483644
	dF = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bZ = base.B2i32(-65 < dF)
	if aA == 1 {
		X = bZ
		goto p
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(aE)+1)))
	b0 = bZ + base.B2i32(-65 < dG)
	if aA == 2 {
		X = b0
		goto p
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(aE)+2)))
	X = b0 + base.B2i32(-65 < dH)
p:
	G = U
	aF = X + bY
	H = int32(uint32(az) >> 2)
aB:
	if H == 0 {
		ci = aF
		goto aC
	}
	b1 = 192
	if uint32(H) < uint32(b1) {
		goto aD
	}
	I = b1
aE:
	aG = I & 3
	b2 = I << 2
	b3 = b2 & 1008
	if b3 != 0 {
		goto aF
	}
	aH = 0
aG:
	cb = 16711935
	cc = int32(uint32((int32(uint32(aH)>>8)&cb+aH&cb)*65537)>>16) + aF
	if aG == 0 {
		G = G + b2
		aF = cc
		H = H - I
		goto aB
	}
	aI = G + I&252<<2
	cd = *(*int32)(unsafe.Add(a, uint32(aI)))
	ce = (int32(uint32(cd^-1)>>7) | int32(uint32(cd)>>6)) & 16843009
	if aG == 1 {
		ac = ce
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cg = (int32(uint32(cf^-1)>>7)|int32(uint32(cf)>>6))&16843009 + ce
	if aG == 2 {
		ac = cg
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ac = (int32(uint32(ch^-1)>>7)|int32(uint32(ch)>>6))&16843009 + cg
x:
	ci = int32(uint32((int32(uint32(ac)>>8)&459007+ac&16711935)*65537)>>16) + cc
aC:
	J = ci
q:
	if bK == 0 {
		goto aH
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(J) < uint32(ct) {
		goto aI
	}
aH:
	if bJ == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(J) <= uint32(cu) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 2147483680
	cv = 72
	K = b + cv
	dN = m.G0
	n = dN - 96
	m.G0 = n
	aN = Fn12722(m, cv)
	a = m.M
	if aN != 0 {
		goto aJ
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if f == 0 {
		goto g
	}
	by = f + -1
	dt = int32(*(*int8)(unsafe.Add(a, uint32(c+by))))
	if dt < 0 {
		goto h
	}
	if by == 0 {
		goto g
	}
	bz = f + -2
	du = int32(*(*int8)(unsafe.Add(a, uint32(c+bz))))
	if du < 0 {
		goto h
	}
	if bz == 0 {
		goto g
	}
	bA = f + -3
	dv = int32(*(*int8)(unsafe.Add(a, uint32(c+bA))))
	if dv < 0 {
		goto h
	}
	if bA == 0 {
		goto g
	}
	goto h
aa:
	ao = 4
	goto ab
ae:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
	goto e
y:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8633(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8633(m, 4, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + 1
	if bG < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	goto e
am:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
	if 0 <= bF {
		goto aK
	}
	goto y
al:
	bD = -1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dz != bD {
		goto aN
	}
	au = bE
	av = bD
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = eQ
	goto e
aj:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto aO
	}
	as = 4
A:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ew
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dw)
	goto e
af:
	bC = bB ^ -2147483648
	goto ag
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = R << 2
	T = Fn12722(m, S)
	a = m.M
	if T == 0 {
		goto aM
	}
	if S == 0 {
		as = T
		goto A
	}
	base.MemoryCopy(m, T, dy, S)
	as = T
	goto A
aN:
	if u == 0 {
		au = 1
		av = 0
		goto z
	}
	at = Fn12722(m, u)
	a = m.M
	if at == 0 {
		goto aL
	}
	if u == 0 {
		goto aP
	}
	base.MemoryCopy(m, at, bE, u)
aP:
	au = at
	av = u
	goto z
o:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dS == -1 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10379(m, b+16, dT, dU, c, f)
	a = m.M
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dV == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eK
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dW
	goto l
aw:
	if f != 0 {
		goto aR
	}
	J = 0
	goto q
aD:
	I = H
	goto aE
aF:
	z = G
	b4 = 0
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	Y = -1
	Z = 7
	aa = 6
	ab = 16843009
	b6 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = (int32(uint32(b5^Y)>>(uint(Z)%32))|int32(uint32(b5)>>(uint(aa)%32)))&ab + ((int32(uint32(b6^Y)>>(uint(Z)%32))|int32(uint32(b6)>>(uint(aa)%32)))&ab + ((int32(uint32(b7^Y)>>(uint(Z)%32))|int32(uint32(b7)>>(uint(aa)%32)))&ab + ((int32(uint32(b8^Y)>>(uint(Z)%32))|int32(uint32(b8)>>(uint(aa)%32)))&ab + b4)))
	ca = z + 16
	if ca != G+b3 {
		z = ca
		b4 = b9
		goto aS
	}
	aH = b9
	goto aG
aR:
	cj = f & 3
	ck = 0
	if uint32(f) < 4 {
		cn = ck
		co = ck
		goto aT
	}
	cl = 0
	cm = cl
	aJ = cl
aU:
	ad = c + aJ
	dI = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	ae = -65
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(ad+1))))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(ad+2))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(ad+3))))
	aK = cm + base.B2i32(ae < dI) + base.B2i32(ae < dJ) + base.B2i32(ae < dK) + base.B2i32(ae < dL)
	aL = aJ + 4
	if f&12 != aL {
		cm = aK
		aJ = aL
		goto aU
	}
	if cj == 0 {
		J = aK
		goto q
	}
	cn = aK
	co = aL
aT:
	cp = cn
	aM = c + co
	cq = cj
aV:
	dM = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	cr = cp + base.B2i32(-65 < dM)
	cs = cq + -1
	if cs != 0 {
		cp = cr
		aM = aM + 1
		cq = cs
		goto aV
	}
	J = cr
	goto q
aI:
	aO = Fn12723(m, 72)
	a = m.M
	if aO == 0 {
		goto aW
	}
	e = b + 144
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cy < 0 {
		goto aX
	}
	cz = 3
aY:
	switch cz {
	default:
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
f:
	cE = 72
	cF = b + cE
	Fn10560(m, cF, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2147483679
	base.MemoryCopy(m, aO, cF, cE)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto l
aJ:
	cw = n + 80
	Fn10559(m, cw, l2)
	a = m.M
	cx = n + 8
	Fn10560(m, cx, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = -1
	ex = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = eB
	base.MemoryCopy(m, aN, cx, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = n + 96
	goto l
aW:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	goto f
C:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8633(m, 4, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD + 1
	if cD < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	goto f
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC + 1
	if 0 <= cC {
		goto a6
	}
	goto C
a3:
	cA = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dR != cA {
		goto a9
	}
	aR = cB
	aS = cA
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto f
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	eR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = eR
	goto f
a1:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af != 0 {
		goto ba
	}
	aP = 4
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eC
	goto f
aZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dO)
	goto f
aX:
	cz = cy ^ -2147483648
	goto aY
ba:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = af << 2
	ah = Fn12722(m, ag)
	a = m.M
	if ah == 0 {
		goto a8
	}
	if ag == 0 {
		aP = ah
		goto E
	}
	base.MemoryCopy(m, ah, dQ, ag)
	aP = ah
	goto E
a9:
	if v == 0 {
		aR = 1
		aS = 0
		goto D
	}
	aQ = Fn12722(m, v)
	a = m.M
	if aQ == 0 {
		goto a7
	}
	if v == 0 {
		goto bb
	}
	base.MemoryCopy(m, aQ, cB, v)
bb:
	aR = aQ
	aS = v
	goto D
B:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if d0 != 0 {
		goto bc
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if d1 != 0 {
		goto bd
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if bb != 0 {
		goto be
	}
	aY = b + 56
	A = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if d2 != -2 {
		goto bf
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= cK {
		aZ = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cK + 1
	cN = A
bg:
	C = cN
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if D == -2 {
		goto bh
	}
	if 4294967293 < uint32(D+-1) {
		goto a
	}
	Fn12726(m, q)
	a = m.M
	goto a
aQ:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dX != 0 {
		goto B
	}
	aV = b + 72 | 4
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto bi
	}
	aW = 1
F:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483615
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cG = 72
	L = b + cG
	dZ = m.G0
	o = dZ - 96
	m.G0 = o
	aX = Fn12722(m, cG)
	a = m.M
	if aX != 0 {
		goto bj
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8633(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ai = Fn12722(m, w)
	a = m.M
	if ai == 0 {
		goto bk
	}
	if w == 0 {
		aW = ai
		goto F
	}
	base.MemoryCopy(m, ai, dY, w)
	aW = ai
	goto F
bj:
	cH = o + 80
	Fn10559(m, cH, l2)
	a = m.M
	cI = o + 8
	Fn10560(m, cI, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = -1
	eL = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = eP
	base.MemoryCopy(m, aX, cI, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 96
	goto l
be:
	if cJ&255 == 0 {
		goto bl
	}
	c1 = Fn3049(m, c, f)
	a = m.M
	if c1 != 0 {
		c2 = c1
		goto G
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10380(m, b+72, c, f)
	a = m.M
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ek&255 == 0 {
		goto bm
	}
	c0 = Fn3049(m, a2, cZ)
	a = m.M
	if c0 != 0 {
		a3 = c0
		goto H
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn9402(m, b+72, c, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if d4 == 0 {
		goto bn
	}
	if -1 < B {
		goto bo
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, d6, 16907809)
	a = m.M
	O = d5
s:
	if O != 0 {
		a1 = O
		goto I
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cN = aZ
	goto bg
bf:
	cL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cJ&255 == 0 {
		goto bp
	}
	cM = Fn3049(m, A, cL)
	a = m.M
	if cM != 0 {
		aZ = cM
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	d3 = Fn10346(m, A, cL)
	a = m.M
	aZ = d3
	goto r
I:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ej == 0 {
		C = a1
		goto k
	}
	Fn12726(m, N)
	a = m.M
	C = a1
	goto k
bn:
	if uint32(B+-2) < 62 {
		goto bq
	}
	cP = Fn3049(m, N, B)
	a = m.M
	if cP != 0 {
		cY = cP
		goto J
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if N != 0 {
		cO = 0
		d7 = Fn3050(m, N, B, 1, cO, cO)
		a = m.M
		O = d7
		goto s
	}
	if B == 0 {
		O = 20275416
		goto s
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, d9, 16907861)
	a = m.M
	O = d8
	goto s
br:
	a1 = cY
	goto I
bs:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto br
bq:
	ea = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = ea
	if cQ != 0 {
		p = cQ
		goto b
	}
	eb = 0
	cR = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = eb
	if cR != 0 {
		p = cR
		goto b
	}
	ec = 0
	cS = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ec
	if cS != 0 {
		p = cS
		goto b
	}
	ed = 0
	cT = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = ed
	if cT != 0 {
		p = cT
		goto b
	}
	ee = 0
	cU = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ee
	if cU != 0 {
		p = cU
		goto b
	}
	ef = 0
	cV = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = ef
	if cV != 0 {
		p = cV
		goto b
	}
	eg = 0
	cW = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = eg
	if cW != 0 {
		p = cW
		goto b
	}
	eh = 0
	cX = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = eh
	if cX != 0 {
		p = cX
		goto b
	}
	a0 = Fn12722(m, 40)
	a = m.M
	if a0 == 0 {
		goto bs
	}
	Fn11346(m, a0)
	a = m.M
	p = a0
b:
	ei = Fn11347(m, p, N, B, 0)
	a = m.M
	Fn11297(m, p)
	a = m.M
	cY = ei
	goto J
bt:
	em = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if em == 0 {
		C = a3
		goto k
	}
	Fn12726(m, a2)
	a = m.M
	C = a3
	goto k
H:
	goto bt
bm:
	el = Fn10346(m, a2, cZ)
	a = m.M
	a3 = el
	goto H
bu:
	C = c2
	goto k
G:
	goto bu
bl:
	en = Fn10346(m, c, f)
	a = m.M
	c2 = en
	goto G
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn10592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cm, y, cn, bc, b, bd, be, co, bf, cp, A, bg, au, bh, bi, bj int32
	var bk, av, P, I, cq, cr, Q, aw, h, R, ax, cs, ct, cu, cv, cw int32
	var bl, cx, bm, cy, c, cz, bn, S, cA, bo, ay, bp, bq, br, cB, cC int32
	var T, cD, cE, cF, z, cG, bs, cH, cI, U, bt, cJ, cK, i, V, az int32
	var aA, bu, j, W, aB, cL, k, X, aC, aD, bv, bw, l, Y, aE, aF int32
	var bx, n, Z, aG, aH, by, o, aa, aI, aJ, bz, p, ab, aK, aL, bA int32
	var q, ac, aM, cM, bB, bC, aN, cN, B, cO, bD, bE, cP, cQ, J, cR int32
	var ad, aO, r, ae, aP, bF, aQ, bG, cS, bH, cT, d, cU, cV, cW, bI int32
	var F, af, aR, G, ag, aS, cX, cY, bJ, cZ, c0, g, c1, bK, bL, c2 int32
	var bM, aT, c3, aU, aV, s, ah, aW, aX, bN, ai, c4, c5, C, aj, aY int32
	var ak, c6, c7, D, al, aZ, c8, c9, t, am, a0, da, bO, u, an, a1 int32
	var db, bP, dc, K, v, ao, a2, dd, w, ap, a3, de, aq, df, e, dg int32
	var dh, a4, bQ, di, a5, bR, bS, dj, f, a6, bT, dk, a7, bU, L, bV int32
	var a8, dl, dm, dn, bW, bX, a9, bY, bZ, b0, ar, do, N, dp, b1, b2 int32
	var dq, b3, dr, ds, dt, du, dv, dw, dx, b4, b5, dy, H, dz, dA, dB int32
	var dC, dD, b6, b7, b8, E, dE, O, as, b9, dF, dG, ca, dH, dI, dJ int32
	var cb, dK, dL, dM, x, at, ba, dN, cc, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, bb, cd, ce, cf, cg, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, ch, ci, cj, ck, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, cl, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int64
	_, _, _, _, _, _ = cL, cM, da, db, de, dN
	cm = m.G0
	y = cm - 32
	m.G0 = y
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if cn != 0 {
		goto U
	}
	bc = 20
V:
	b = l1
g:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < bd {
		goto W
	}
	be = 44
X:
	switch be {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 14:
		goto al
	case 15:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 23:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 26:
		goto aw
	case 27:
		goto ax
	case 28:
		goto ay
	case 29:
		goto az
	case 30:
		goto aA
	case 31:
		goto aB
	case 32:
		goto aC
	case 33:
		goto aD
	case 34:
		goto aE
	case 35:
		goto aF
	case 36:
		goto aG
	case 37:
		goto aH
	case 38:
		goto aI
	case 39:
		goto aJ
	case 40:
		goto aK
	case 41:
		goto aL
	case 42:
		goto aM
	case 43:
		goto aN
	case 44:
		goto aO
	case 45:
		goto aP
	case 46:
		goto aQ
	case 47:
		goto aR
	case 48:
		goto aS
	case 49:
		goto aT
	case 50:
		goto aU
	case 51:
		goto aV
	case 52:
		goto aW
	case 53:
		goto aX
	case 54:
		goto aY
	case 55:
		goto aZ
	case 56:
		goto a0
	case 57:
		goto a1
	case 58:
		goto a2
	case 59:
		goto a3
	case 60:
		goto a4
	case 61:
		goto a5
	case 62:
		goto a6
	case 63:
		goto a7
	case 64:
		goto a8
	}
	x = Fn12722(m, 72)
	a = m.M
	if x == 0 {
		goto a9
	}
	if l3 == 0 {
		ba = 1
		goto h
	}
	at = Fn12722(m, l3)
	a = m.M
	if at == 0 {
		goto ba
	}
	if l3 == 0 {
		ba = at
		goto h
	}
	base.MemoryCopy(m, at, l2, l3)
	ba = at
h:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(x))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	dN = 0
	fS = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = fV
	fW = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = fW
a:
	m.G0 = y + 32
	return
U:
	bc = 16
	goto V
i:
	dO = *(*int32)(unsafe.Add(a, uint32(cc)))
	b = dO + 8
	goto g
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = dM + 60
	goto i
a7:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn10714(m, l0, dL, l2, l3, l4)
	a = m.M
	goto a
a6:
	dK = *(*int32)(unsafe.Add(a, uint32(b+bc)))
	b = dK + 8
	goto g
a5:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	b6 = 4
	b7 = b + b6
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = y + 31
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = y + b6
	b8 = y + 12
	E = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if E == -1 {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	O = dE
bb:
	if O == 0 {
		goto d
	}
	if O <= -1 {
		goto bc
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if as == O {
		goto bd
	}
	b9 = as
be:
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if as != O {
		O = as
		goto bb
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if dF != 3 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)))
	dH = *(*int32)(unsafe.Add(a, uint32(ca)))
	dI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	Fn10592(m, l0, dG+8, dH, dI, dJ)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + -1
	if cb != 1 {
		goto bf
	}
	Fn9754(m, E)
	a = m.M
bf:
	goto a
a4:
	Fn10712(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10711(m, l0, dC, l2, l3, l4)
	a = m.M
	goto a
a2:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10710(m, l0, dB, l2, l3, l4)
	a = m.M
	goto a
a1:
	Fn10709(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
a0:
	b4 = 8
	b5 = b + b4
	dy = m.G0
	H = dy - 48
	m.G0 = H
	dz = *(*int32)(unsafe.Add(a, uint32(b5)+40))
	Fn10592(m, l0, dz+b4, l2, l3, l4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dA == -1 {
		goto bg
	}
	Fn10718(m, H+8, b5, l2, l3)
	a = m.M
	Fn9637(m, l0)
	a = m.M
	fN = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fR
bg:
	m.G0 = H + 48
	goto a
aZ:
	Fn10707(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aY:
	ar = b + 4
	do = m.G0
	N = do - 48
	m.G0 = N
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+20)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if b1 == 2 {
		goto bh
	}
	b2 = b1
bi:
	if b2&1 != 0 {
		goto bj
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if dq == 255 {
		goto e
	}
	b3 = 8
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	Fn10592(m, N+b3, dr+b3, l2, l3, l4)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ds != -1 {
		goto bk
	}
	dt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
j:
	m.G0 = N + 48
	goto a
aX:
	bS = b + 4
	dj = m.G0
	f = dj - 48
	m.G0 = f
	a6 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if a6 == 0 {
		goto bl
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bT)))
	Fn10592(m, f, dk+8, l2, l3, l4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU == -1 {
		goto bm
	}
	fF = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU
k:
	m.G0 = f + 48
	goto a
aW:
	aq = b + 4
	df = m.G0
	e = df - 128
	m.G0 = e
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	Fn10592(m, l0, dg+8, l2, l3, l4)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dh == -1 {
		goto b
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fr
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cl
	if base.I32_wrap_i64(cl) != 3 {
		goto bn
	}
	Fn10456(m, e+88, aq, 0, l0, l4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bQ == -1 {
		goto bo
	}
	fs = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ
	Fn9637(m, e+8)
	a = m.M
b:
	m.G0 = e + 128
	goto a
aV:
	bP = 0
	dc = m.G0
	K = dc - 48
	m.G0 = K
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(bP)
	v = Fn12722(m, 72)
	a = m.M
	if v == bP {
		goto bp
	}
	if l3 == 0 {
		a2 = 1
		goto l
	}
	ao = Fn12722(m, l3)
	a = m.M
	if ao == 0 {
		goto bq
	}
	if l3 == 0 {
		a2 = ao
		goto l
	}
	base.MemoryCopy(m, ao, l2, l3)
	a2 = ao
l:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	dd = 0
	fe = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = fi
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4294967296
	w = Fn12722(m, 72)
	a = m.M
	if w == dd {
		goto br
	}
	if l3 == 0 {
		a3 = 1
		goto m
	}
	ap = Fn12722(m, l3)
	a = m.M
	if ap == 0 {
		goto bs
	}
	if l3 == 0 {
		a3 = ap
		goto m
	}
	base.MemoryCopy(m, ap, l2, l3)
	a3 = ap
m:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(w))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	de = 0
	fj = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = fm
	fn = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = fn
	Fn9637(m, K+8)
	a = m.M
	m.G0 = K + 48
	goto a
aU:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(bO)
	u = Fn12722(m, 72)
	a = m.M
	if u == bO {
		goto bt
	}
	if l3 == 0 {
		a1 = 1
		goto n
	}
	an = Fn12722(m, l3)
	a = m.M
	if an == 0 {
		goto bu
	}
	if l3 == 0 {
		a1 = an
		goto n
	}
	base.MemoryCopy(m, an, l2, l3)
	a1 = an
n:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	db = 0
	e9 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = fc
	fd = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = fd
	goto a
aT:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((c8+-1)&255) {
		goto bv
	}
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(c9)
bv:
	t = Fn12722(m, 72)
	a = m.M
	if t == 0 {
		goto bw
	}
	if l3 == 0 {
		a0 = 1
		goto o
	}
	am = Fn12722(m, l3)
	a = m.M
	if am == 0 {
		goto bx
	}
	if l3 == 0 {
		a0 = am
		goto o
	}
	base.MemoryCopy(m, am, l2, l3)
	a0 = am
o:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	da = 0
	e4 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = e6
	e7 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = e7
	e8 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = e8
	goto a
aS:
	ak = Fn12722(m, 10)
	a = m.M
	if ak == 0 {
		goto by
	}
	c6 = 0
	c7 = int32(*(*uint16)(unsafe.Add(a, _consts[145])))
	*(*uint16)(unsafe.Add(a, uint32(ak)+8)) = uint16(c7)
	e3 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(ak))) = e3
	D = Fn12722(m, 72)
	a = m.M
	if D == c6 {
		goto bz
	}
	if l3 == 0 {
		aZ = 1
		goto p
	}
	al = Fn12722(m, l3)
	a = m.M
	if al == 0 {
		goto bA
	}
	if l3 == 0 {
		aZ = al
		goto p
	}
	base.MemoryCopy(m, al, l2, l3)
	aZ = al
p:
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(D))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aR:
	ai = Fn12722(m, 10)
	a = m.M
	if ai == 0 {
		goto bB
	}
	c4 = 0
	c5 = int32(*(*uint16)(unsafe.Add(a, _consts[147])))
	*(*uint16)(unsafe.Add(a, uint32(ai)+8)) = uint16(c5)
	e2 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = e2
	C = Fn12722(m, 72)
	a = m.M
	if C == c4 {
		goto bC
	}
	if l3 == 0 {
		aY = 1
		goto q
	}
	aj = Fn12722(m, l3)
	a = m.M
	if aj == 0 {
		goto bD
	}
	if l3 == 0 {
		aY = aj
		goto q
	}
	base.MemoryCopy(m, aj, l2, l3)
	aY = aj
q:
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(C))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aQ:
	Fn10698(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aP:
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto bE
	}
	if l3 == 0 {
		aW = 1
		goto r
	}
	ah = Fn12722(m, l3)
	a = m.M
	if ah == 0 {
		goto bF
	}
	if l3 == 0 {
		aW = ah
		goto r
	}
	base.MemoryCopy(m, ah, l2, l3)
	aW = ah
r:
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = -1
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aX)
	eX = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = e1
	goto a
aO:
	Fn10697(m, l0, b, l2, l3, l4)
	a = m.M
	goto a
aN:
	Fn10696(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aM:
	Fn10695(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aL:
	Fn10694(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aK:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	c0 = m.G0
	g = c0 - 48
	m.G0 = g
	Fn10729(m, g+8, l2, l3, cZ)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c1 == -1 {
		goto bG
	}
	eS = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
bH:
	m.G0 = g + 48
	goto a
aJ:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cX != 2 {
		goto bI
	}
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cY)
bI:
	bJ = Fn3049(m, l2, l3)
	a = m.M
	if bJ == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	goto a
aI:
	Fn10692(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aH:
	Fn10691(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aG:
	Fn10690(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aF:
	Fn10689(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aE:
	G = Fn12722(m, 72)
	a = m.M
	if G == 0 {
		goto bK
	}
	if l3 == 0 {
		aS = 1
		goto s
	}
	ag = Fn12722(m, l3)
	a = m.M
	if ag == 0 {
		goto bL
	}
	if l3 == 0 {
		aS = ag
		goto s
	}
	base.MemoryCopy(m, ag, l2, l3)
	aS = ag
s:
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 2147483711
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(G))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aD:
	cT = m.G0
	d = cT - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19599460
	cU = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 95
	if cU == 2 {
		goto t
	}
	Fn8829(m, d+48, 20539396, d)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cV != 1 {
		goto t
	}
	ch = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ck
	eO = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eO
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = cj
	eP = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eP
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = ci
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eQ
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = ch
	eR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eR
	cW = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cW
u:
	m.G0 = d + 96
	goto a
aC:
	aN = b + 4
	cN = m.G0
	B = cN - 48
	m.G0 = B
	cO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	Fn10728(m, B+8, cO, l2, l3)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bE == -1 {
		goto bM
	}
	eK = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
v:
	m.G0 = B + 48
	goto a
aB:
	Fn10685(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aA:
	Fn10684(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
az:
	Fn10683(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ay:
	bC = b + 4
	Fn10682(m, l0, bC, bC, l2, l3, l4)
	a = m.M
	goto a
ax:
	bB = b + 4
	Fn10681(m, l0, bB, bB, l2, l3, l4)
	a = m.M
	goto a
aw:
	q = Fn12722(m, 72)
	a = m.M
	if q == 0 {
		goto bN
	}
	if l3 == 0 {
		aM = 1
		goto w
	}
	ac = Fn12722(m, l3)
	a = m.M
	if ac == 0 {
		goto bO
	}
	if l3 == 0 {
		aM = ac
		goto w
	}
	base.MemoryCopy(m, ac, l2, l3)
	aM = ac
w:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cM = 0
	eF = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eI
	eJ = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = eJ
	goto a
av:
	p = Fn12722(m, 72)
	a = m.M
	if p == 0 {
		goto bP
	}
	if l3 == 0 {
		aK = 1
		goto x
	}
	ab = Fn12722(m, l3)
	a = m.M
	if ab == 0 {
		goto bQ
	}
	if l3 == 0 {
		aK = ab
		goto x
	}
	base.MemoryCopy(m, ab, l2, l3)
	aK = ab
x:
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aL)
	eA = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = eE
	goto a
au:
	o = Fn12722(m, 72)
	a = m.M
	if o == 0 {
		goto bR
	}
	if l3 == 0 {
		aI = 1
		goto y
	}
	aa = Fn12722(m, l3)
	a = m.M
	if aa == 0 {
		goto bS
	}
	if l3 == 0 {
		aI = aa
		goto y
	}
	base.MemoryCopy(m, aa, l2, l3)
	aI = aa
y:
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aJ)
	ev = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = ey
	ez = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = ez
	goto a
at:
	n = Fn12722(m, 72)
	a = m.M
	if n == 0 {
		goto bT
	}
	if l3 == 0 {
		aG = 1
		goto z
	}
	Z = Fn12722(m, l3)
	a = m.M
	if Z == 0 {
		goto bU
	}
	if l3 == 0 {
		aG = Z
		goto z
	}
	base.MemoryCopy(m, Z, l2, l3)
	aG = Z
z:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = -1
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aH)
	eq = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eq
	er = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = er
	es = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = es
	et = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = et
	eu = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = eu
	goto a
as:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(bw)
	l = Fn12722(m, 72)
	a = m.M
	if l == bw {
		goto bV
	}
	if l3 == 0 {
		aE = 1
		goto A
	}
	Y = Fn12722(m, l3)
	a = m.M
	if Y == 0 {
		goto bW
	}
	if l3 == 0 {
		aE = Y
		goto A
	}
	base.MemoryCopy(m, Y, l2, l3)
	aE = Y
A:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = -1
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aF)
	el = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = el
	em = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = em
	en = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = en
	eo = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = ep
	goto a
ar:
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto bX
	}
	if l3 == 0 {
		aC = 1
		goto B
	}
	X = Fn12722(m, l3)
	a = m.M
	if X == 0 {
		goto bY
	}
	if l3 == 0 {
		aC = X
		goto B
	}
	base.MemoryCopy(m, X, l2, l3)
	aC = X
B:
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aD)
	eg = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = ek
	goto a
aq:
	j = Fn12722(m, 72)
	a = m.M
	if j == 0 {
		goto bZ
	}
	if l3 == 0 {
		aB = 1
		goto C
	}
	W = Fn12722(m, l3)
	a = m.M
	if W == 0 {
		goto b0
	}
	if l3 == 0 {
		aB = W
		goto C
	}
	base.MemoryCopy(m, W, l2, l3)
	aB = W
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cL = 0
	eb = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ef
	goto a
ap:
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto b1
	}
	if l3 == 0 {
		az = 1
		goto D
	}
	V = Fn12722(m, l3)
	a = m.M
	if V == 0 {
		goto b2
	}
	if l3 == 0 {
		az = V
		goto D
	}
	base.MemoryCopy(m, V, l2, l3)
	az = V
D:
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aA)
	d6 = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ea
	goto a
ao:
	Fn10672(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
an:
	Fn10671(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
am:
	Fn10670(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
al:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn10669(m, l0, cJ, cK, l2, l3, l4)
	a = m.M
	goto a
ak:
	cF = m.G0
	z = cF - 48
	m.G0 = z
	Fn10725(m, z+8, l2, l3)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cG == -1 {
		goto b3
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d5
b4:
	m.G0 = z + 48
	goto a
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10667(m, l0, cE, l2, l3, l4)
	a = m.M
	goto a
ai:
	cy = m.G0
	c = cy - 112
	m.G0 = c
	Fn10724(m, c, l2, l3)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if cz == -1 {
		goto b5
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dW
E:
	m.G0 = c + 112
	goto a
ah:
	Fn10665(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ag:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cu != 2 {
		goto b6
	}
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cv)
b6:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cw == 0 {
		goto b7
	}
	bl = Fn3049(m, l2, l3)
	a = m.M
	if bl != 0 {
		bm = bl
		goto F
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ct = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn10663(m, l0, cs, ct, l2, l3, l4)
	a = m.M
	goto a
ae:
	Fn10662(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ad:
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(cr)
	if I != 0 {
		goto b8
	}
	aw = 1
G:
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto b9
	}
	if l3 == 0 {
		ax = 1
		goto H
	}
	R = Fn12722(m, l3)
	a = m.M
	if R == 0 {
		goto ca
	}
	if l3 == 0 {
		ax = R
		goto H
	}
	base.MemoryCopy(m, R, l2, l3)
	ax = R
H:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483634
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
ac:
	bf = 8
	cp = m.G0
	A = cp - 48
	m.G0 = A
	Fn10721(m, A+bf, b+bf, l2, l3, l4)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(A)+20))
	au = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bi == -1 {
		goto cb
	}
	dP = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi
cc:
	m.G0 = A + 48
	goto a
ab:
	Fn10659(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aa:
	cc = b + 16
	goto i
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10658(m, l0, co, l2, l3, l4)
	a = m.M
	goto a
Y:
	Fn10657(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
W:
	be = bd + -3
	goto X
cd:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if au != 0 {
		av = au
		goto I
	}
	bj = 20198636
	bk = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < bk {
		av = bj
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = bk + 1
	av = bj
I:
	P = Fn2567(m, 3)
	a = m.M
	if P == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto cc
ca:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn8633(m, 1, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Q = Fn12722(m, I)
	a = m.M
	if Q == 0 {
		goto ce
	}
	if I == 0 {
		aw = Q
		goto G
	}
	base.MemoryCopy(m, Q, cq, I)
	aw = Q
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	goto a
b7:
	cx = Fn10346(m, l2, l3)
	a = m.M
	bm = cx
	goto F
b5:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch cA {
	default:
	case 1:
		goto cf
	case 2:
		bo = bn
		goto J
	}
K:
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S < 0 {
		goto cg
	}
	bp = 2
ch:
	switch bp {
	default:
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		T = ay
		goto c
	}
	bq = Fn1669(m, bb)
	a = m.M
	if bq != 0 {
		T = bq
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bo)
	goto K
cf:
	if bn&255 != 0 {
		goto K
	}
	bo = 0
	goto J
ck:
	cd = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cg
	dX = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dX
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = cf
	dY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dY
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = ce
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dZ
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = cd
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d0
	cD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	goto E
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto E
cj:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	Fn8835(m, c+72, c+40)
	a = m.M
	if S == 0 {
		goto cl
	}
	Fn12725(m, ay)
	a = m.M
cl:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cB != 0 {
		goto ck
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	T = cC
	goto c
ci:
	br = Fn1650(m, bb)
	a = m.M
	if br != 0 {
		T = br
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	bp = S ^ -2147483648
	goto ch
b3:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+13)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch cI {
	default:
	case 1:
		goto cm
	case 2:
		goto L
	}
M:
	if cH&1 != 0 {
		goto cn
	}
	U = 20150632
co:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bt {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bt + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto b4
L:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bs)
	goto M
cm:
	if bs&255 != 0 {
		goto M
	}
	goto L
cn:
	U = 20150616
	goto co
b2:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn8633(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if bD == 0 {
		goto ct
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[79]))
	if cP < cQ {
		goto cu
	}
	Fn8971(m, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		bH = aQ
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
	cS = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = cS
cv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH
	goto v
ct:
	J = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if J != 0 {
		goto cw
	}
	aO = 1
N:
	r = Fn12722(m, 72)
	a = m.M
	if r == 0 {
		goto cr
	}
	if l3 == 0 {
		aP = 1
		goto O
	}
	ae = Fn12722(m, l3)
	a = m.M
	if ae == 0 {
		goto cq
	}
	if l3 == 0 {
		aP = ae
		goto O
	}
	base.MemoryCopy(m, ae, l2, l3)
	aP = ae
O:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto v
cw:
	cR = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ad = Fn12722(m, J)
	a = m.M
	if ad == 0 {
		goto cs
	}
	if J == 0 {
		aO = ad
		goto N
	}
	base.MemoryCopy(m, ad, cR, J)
	aO = ad
	goto N
t:
	bI = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	if bI != 0 {
		Fn10592(m, l0, bI+8, l2, l3, l4)
		a = m.M
		goto u
	}
	F = Fn12722(m, 72)
	a = m.M
	if F == 0 {
		goto cx
	}
	if l3 == 0 {
		aR = 1
		goto P
	}
	af = Fn12722(m, l3)
	a = m.M
	if af == 0 {
		goto cy
	}
	if l3 == 0 {
		aR = af
		goto P
	}
	base.MemoryCopy(m, af, l2, l3)
	aR = af
P:
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(F))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto u
cy:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch c2 {
	default:
	case 1:
		goto cz
	case 2:
		bM = bK
		goto Q
	}
R:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bL != -2 {
		goto cA
	}
	aV = aT
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
	goto bH
Q:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bM)
	goto R
cz:
	if bK&255 != 0 {
		goto R
	}
	bM = 0
	goto Q
cB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = Fn740(m, aT, c3)
	a = m.M
	if aU == 0 {
		goto cB
	}
	if bL < 1 {
		aV = aU
		goto S
	}
	Fn12725(m, aT)
	a = m.M
	aV = aU
	goto S
bF:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	fw = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fA
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+30)))
	switch di {
	default:
		goto b
	case 1:
		goto cC
	case 2:
		goto cD
	}
bo:
	if a4 == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	goto b
cC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn9637(m, e+48)
	a = m.M
	goto b
cD:
	Fn10456(m, e+88, aq, 0, l0, l4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bR != -1 {
		fB = *(*int64)(unsafe.Add(a, uint32(e)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(e)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(e)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(e)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
		*(*int32)(unsafe.Add(a, uint32(l0))) = bR
		Fn9637(m, e+48)
		a = m.M
		goto b
	}
	if a5 == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	goto b
bl:
	Fn8624(m, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if a6 == 1 {
		b0 = a7
		goto T
	}
	L = a7
	bV = a6<<2 + -4
	a8 = bT + 4
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	Fn10267(m, f, dl+8, f+44, l4)
	a = m.M
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[79]))
	if dm < dn {
		goto cF
	}
	Fn8601(m, L)
	a = m.M
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if bY == -1 {
		goto cG
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b0
	goto k
cH:
	b0 = a9
	goto T
cF:
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto f
	}
	Fn2144(m, L)
	a = m.M
	goto f
cG:
	bZ = bV + -4
	if bZ != 0 {
		L = a9
		bV = bZ
		a8 = a8 + 4
		goto cE
	}
	goto cH
e:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn10592(m, l0, dx+8, l2, l3, l4)
	a = m.M
	goto j
bj:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	Fn10592(m, l0, dw+8, l2, l3, l4)
	a = m.M
	goto j
bh:
	b2 = dp
	goto bi
bk:
	Fn9637(m, N+8)
	a = m.M
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((du+-1)&255) {
		goto e
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(dv)
	goto e
d:
	Fn8624(m, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b9 = O + 1
	goto be
ba:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, s, B, j, h, bH, bI, aH, t, bJ, d, Y, C, Z int32
	var bK, aI, bL, aJ, aK, aL, aa, bM, bN, aM, N, F, aN, g, l, n int32
	var bO, e, c, aO, aP, ab, aQ, aR, bP, bQ, bR, bS, o, bT, bU, bV int32
	var p, bW, aS, O, aT, aU, bX, u, ac, aV, aW, bY, aX, aY, ad, ae int32
	var bZ, b0, b1, b2, b3, i, v, af, b4, P, aZ, b5, w, ag, a0, a1 int32
	var b6, a2, a3, ah, ai, b7, b8, b9, ca, cb, cc, aj, ak, a4, al, am int32
	var a5, cd, a6, a7, a8, a9, ba, Q, R, bb, ce, bc, bd, q, an, ao int32
	var ap, be, cf, bf, bg, bh, bi, aq, x, D, cg, S, bj, ch, y, ar int32
	var bk, bl, ci, bm, bn, as, at, cj, ck, cl, cm, cn, co, G, H, k int32
	var cp, au, av, aw, cq, I, bo, ax, bp, bq, cr, cs, ay, T, f, br int32
	var ct, J, cu, cv, bs, cw, K, cx, bt, U, bu, cy, z, az, bv, bw int32
	var cz, bx, by, aA, aB, cA, cB, cC, cD, cE, cF, E, V, L, aC, aD int32
	var aE, bz, cG, bA, bB, bC, bD, W, aF, aG, A, r, bE, X, cH int32
	var cI int64
	_ = cp
	bF = m.G0
	b = bF - 48
	m.G0 = b
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+52)))
	if bG != 1 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if uint32(j) < uint32(h) {
		goto c
	}
	if uint32(s) < uint32(j) {
		goto c
	}
	if h == s {
		goto d
	}
	if h == 0 {
		goto v
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(B+h))))
	if bH <= -65 {
		goto c
	}
v:
	if j == s {
		goto d
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(B+j))))
	if -65 < bI {
		goto d
	}
c:
	Fn11158(m, B, s, h, j, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 48
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
d:
	aH = B + h
	t = j - h
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if C == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(C) < uint32(Z) {
		goto w
	}
	if C == Z {
		goto e
	}
x:
	Fn8634(m, Y, Z, 0, C, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if aM == 0 {
		goto m
	}
	if l2 != 0 {
		goto z
	}
	F = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Fn10951(m, b+24, aH, t)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN == -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if n == 0 {
		goto g
	}
	if uint32(n) < uint32(s) {
		goto A
	}
	if n == s {
		goto g
	}
B:
	Fn11158(m, B, s, 0, n, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = 0
	bL = Fn9155(m, Y, C)
	a = m.M
	if bL == aI {
		aM = aI
		goto C
	}
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aJ)
	aL = 46
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
p:
	Fn9372(m, d, d+8)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bM) < 4 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bN != 757952120 {
		goto p
	}
D:
	aM = base.B2i32(aa != 0)
C:
	m.G0 = d + 48
	goto y
w:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(Y+C))))
	if bK < -64 {
		goto x
	}
	goto e
f:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto n
h:
	if c == 0 {
		goto i
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(F+c))))
	if -65 < bU {
		goto i
	}
	bV = m.G0
	p = bV - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19575736
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19598160
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = Fn12723(m, l2)
	a = m.M
	if N == 0 {
		goto E
	}
	if l2 == 0 {
		F = N
		goto o
	}
	base.MemoryCopy(m, N, l1, l2)
	F = N
	goto o
g:
	e = n + 3
	c = e + t
	if uint32(c) <= uint32(l2) {
		goto F
	}
	aO = 0
	aP = c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	ab = b + 36
	aQ = 19598160
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bP != 1 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	Fn8618(m, aR, bQ, l2, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(B+n))))
	if bO < -64 {
		goto B
	}
	goto g
I:
	if e == 0 {
		goto h
	}
	if uint32(l2) <= uint32(e) {
		goto h
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(F+e))))
	if -65 < bR {
		goto h
	}
	bS = m.G0
	o = bS - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 91
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 20105056
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19598160
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(e) <= uint32(c) {
		goto I
	}
	aO = 1
	aP = e
	goto G
H:
	Fn8618(m, 0, aR, l2, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(e) < uint32(c) {
		goto J
	}
	if g == 0 {
		i = l2
		goto j
	}
	aS = 0
K:
	O = b + 12
	aT = g - aS
	aU = 1
	bX = m.G0
	u = bX - 16
	m.G0 = u
	ac = aT + l2
	if uint32(aT) <= uint32(ac) {
		goto L
	}
	aV = 0
	Fn8633(m, aV, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(i) < uint32(c) {
		goto M
	}
	v = l + g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != c {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) <= uint32(b4-e) {
		goto O
	}
	P = b + 12
	aZ = 1
	b5 = m.G0
	w = b5 - 16
	m.G0 = w
	ag = g + e
	if uint32(g) <= uint32(ag) {
		goto P
	}
	a0 = 0
	Fn8633(m, a0, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32(g) <= uint32(t) {
		i = l2
		goto j
	}
	aS = t
	goto K
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = b3
	goto j
L:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aX = 8
	aY = aW << 1
	if uint32(ac) < uint32(aY) {
		goto R
	}
	ad = ac
S:
	if uint32(ad) < uint32(aX) {
		goto T
	}
	ae = ad
U:
	Fn8635(m, u+4, aW, bY, ae, aU, aU)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bZ != 1 {
		goto V
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ad = aY
	goto S
T:
	ae = aX
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = ae
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b2
	m.G0 = u + 16
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	if aN == 0 {
		goto f
	}
	Fn12726(m, l)
	a = m.M
	goto f
a:
	if A == r {
		goto q
	}
	if q == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bE+r, bE+A, q)
q:
	X = r + q
	goto b
r:
	if f <= -1 {
		goto W
	}
	if v != ay {
		goto X
	}
	A = k
	r = T
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	ay = I
	T = k
	f = v - I
	br = base.B2i32(v == I)
	goto r
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ax = b + 36
	bp = 19778612
	bq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cr != 1 {
		goto Z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Fn8618(m, bq, cs, i, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	q = i - c
	if uint32(e) < uint32(c) {
		goto aa
	}
	aq = e
	x = l
ab:
	if v == x {
		A = c
		r = aq
		goto a
	}
	D = v - x
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(D) <= uint32(cg-i) {
		G = aq
		H = af
		goto s
	}
	S = b + 12
	bj = 1
	ch = m.G0
	y = ch - 16
	m.G0 = y
	ar = D + i
	if uint32(D) <= uint32(ar) {
		goto ac
	}
	bk = 0
	Fn8633(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a4 = g & 3
	if a4 != 0 {
		goto ad
	}
	ba = l
	Q = aj
ae:
	if uint32(g+-1) < 3 {
		X = Q
		goto b
	}
	R = 0
af:
	bb = ba + R
	ce = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ak+Q+R))) = ce
	bc = 4
	bd = R + bc
	if bb+bc != v {
		R = bd
		goto af
	}
	X = Q + bd
	goto b
O:
	if g == 0 {
		X = e
		goto b
	}
	aj = e
	ak = af
	goto t
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = cc
	ak = cb
	goto t
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a2 = 8
	a3 = a1 << 1
	if uint32(ag) < uint32(a3) {
		goto ah
	}
	ah = ag
ai:
	if uint32(ah) < uint32(a2) {
		goto aj
	}
	ai = ah
ak:
	Fn8635(m, w+4, a1, b6, ai, aZ, aZ)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b7 != 1 {
		goto al
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, b8, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ah = a3
	goto ai
aj:
	ai = a2
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ca
	m.G0 = w + 16
	goto ag
ad:
	al = l
	am = aj
	a5 = a4
am:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(cd)
	a6 = 1
	a7 = am + a6
	a8 = al + a6
	a9 = a5 + -1
	if a9 != 0 {
		al = a8
		am = a7
		a5 = a9
		goto am
	}
	ba = a8
	Q = a7
	goto ae
aa:
	if g == 0 {
		A = c
		r = e
		goto a
	}
	an = e
	ao = l
	ap = h ^ -1 + j
	be = g
an:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(af+an))) = uint8(cf)
	bf = ao + 1
	if ap == 0 {
		goto ao
	}
	bg = an + 1
	bh = -1
	bi = be + bh
	if bi == 0 {
		A = c
		r = bg
		goto a
	}
	an = bg
	ao = bf
	ap = ap + bh
	be = bi
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aq = c
	x = bf
	goto ab
s:
	k = D + c
	cp = base.B2i32(q == 0)
	if q == 0 {
		goto ap
	}
	base.MemoryCopy(m, H+k, H+c, q)
ap:
	if uint32(G) < uint32(k) {
		goto aq
	}
	ay = x
	T = G
	f = D
	br = 0
	goto r
ar:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = cn
	H = co
	goto s
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bm = 8
	bn = bl << 1
	if uint32(ar) < uint32(bn) {
		goto as
	}
	as = ar
at:
	if uint32(as) < uint32(bm) {
		goto au
	}
	at = as
av:
	Fn8635(m, y+4, bl, ci, at, bj, bj)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cj != 1 {
		goto aw
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	as = bn
	goto at
au:
	at = bm
	goto av
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cm
	m.G0 = y + 16
	goto ar
aq:
	au = x
	av = G
	aw = j + n + g + l - G - h - x + 2
ax:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(H+av))) = uint8(cq)
	I = au + 1
	if aw == 0 {
		goto Y
	}
	bo = av + 1
	if I != v {
		au = I
		av = bo
		aw = aw + -1
		goto ax
	}
	A = k
	r = bo
	goto a
Z:
	Fn8618(m, 0, bq, i, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn12726(m, K)
	a = m.M
	A = aF
	r = aG
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	aF = L
	aG = W
	goto k
W:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ct = m.G0
	J = ct - 16
	m.G0 = J
	if 1 <= uint32(f) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	cu = Fn12730(m, J+12, 4, f)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cu != 0 {
		goto az
	}
	bs = cv
aA:
	K = bs
aB:
	m.G0 = J + 16
	if K != 0 {
		goto aC
	}
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if f == 0 {
		goto aD
	}
	base.MemoryCopy(m, K, ay, f)
aD:
	if br == 0 {
		goto aE
	}
	aF = k
	aG = T
	goto k
ay:
	cw = Fn12722(m, f)
	a = m.M
	K = cw
	goto aB
az:
	bs = 0
	goto aA
aE:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = D + i
	if uint32(f) <= uint32(cx-bt) {
		E = T
		V = H
		goto u
	}
	U = b + 12
	bu = 1
	cy = m.G0
	z = cy - 16
	m.G0 = z
	az = f + bt
	if uint32(f) <= uint32(az) {
		goto aF
	}
	bv = 0
	Fn8633(m, bv, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = f + k
	if q == 0 {
		goto aG
	}
	base.MemoryCopy(m, V+L, V+k, q)
aG:
	if uint32(L) <= uint32(E) {
		aF = L
		aG = E
		goto k
	}
	if f == 0 {
		W = E
		goto l
	}
	aC = f + j + n + g + l - E - h - x + 2
	aD = E
	aE = K
	bz = f
aH:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(V+aD))) = uint8(cG)
	if aC == 0 {
		goto aI
	}
	bA = 1
	bB = aD + bA
	bC = -1
	bD = bz + bC
	if bD == 0 {
		W = bB
		goto l
	}
	aC = aC + bC
	aD = bB
	aE = aE + bA
	bz = bD
	goto aH
aJ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = cE
	V = cF
	goto u
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bx = 8
	by = bw << 1
	if uint32(az) < uint32(by) {
		goto aK
	}
	aA = az
aL:
	if uint32(aA) < uint32(bx) {
		goto aM
	}
	aB = aA
aN:
	Fn8635(m, z+4, bw, cz, aB, bu, bu)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cA != 1 {
		goto aO
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aA = by
	goto aL
aM:
	aB = bx
	goto aN
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cD
	m.G0 = z + 16
	goto aJ
aI:
	W = L
	goto l
}
func Fn11177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, b, T, as, at, U, au, V, av, bQ, aw, bR, c, bS, ax, ay int32
	var bT, az, aA, bU, aB, aC, bV, aD, aE, bW, o, aF, aG, bX, p, aH int32
	var bY, aI, aJ, bZ, g, w, q, aK, x, r, W, aL, aM, aN, aO, aP int32
	var y, aQ, aR, aS, aT, aU, b0, aV, aW, aX, aY, aZ, a0, a1, a2, b1 int32
	var h, X, Y, Z, aa int32
	var j, ab, ac, E, ad, s, F, a3, G, a4, e, a5, ae, t, a6, a7 int64
	var H, a8, a9, ba, bb, bc, bd, u, be, bf, I, bg, bh, bi, bj, bk int64
	var bl, v, bm, bn, J, bo, bp, bq, br, bs, bt, bu, d, af, b2, ag int64
	var bv, b3, bw, bx, by, bz, b4, bA, ah, z, bB, ai, aj, ak, K, al int64
	var k, bC, bD, L, am, bE, N, A, i, bF, bG, O, B, P, Q, C int64
	var bH, bI, f, bJ, R, an, bK, S, ao, ap, D, bL, bM, aq, l, bN int64
	var ar, n, bO int64
	_, _, _, _ = bS, bT, bU, bY
	bP = m.G0
	b = bP - 80
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ac == 0 {
		goto n
	}
	E = ac + j
	if uint64(E) < uint64(ac) {
		goto o
	}
	if uint64(j) < uint64(ab) {
		goto p
	}
	if 2305843009213693952 <= uint64(E) {
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(T)
	ad = j - ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	s = base.I64_clz(E)
	F = ad << (uint(s) % 64)
	a3 = int64(uint64(F) >> (uint(s) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	if a3 != ad {
		goto r
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	G = j << (uint(s) % 64)
	a4 = int64(uint64(G) >> (uint(s) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	if a4 != j {
		goto s
	}
	as = T - base.I32_wrap_i64(s)
	at = 80
	U = base.I32_div_s(base.I32_extend16_s(-96-as)*at+86960, int32(2126))
	if uint32(at) < uint32(U) {
		goto t
	}
	au = b + 32
	V = U << 4
	e = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[185])))
	a5 = 0
	ae = E << (uint(s) % 64)
	t = 32
	a6 = int64(uint64(ae) >> (uint(t) % 64))
	a7 = int64(uint64(e) >> (uint(t) % 64))
	H = 4294967295
	a8 = ae & H
	a9 = e & H
	ba = a8 * a9
	bb = int64(uint64(ba)>>(uint(t)%64)) + a8*a7
	bc = bb&H + a6*a9
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = a5*e + a5*ae + a6*a7 + int64(uint64(bb)>>(uint(t)%64)) + int64(uint64(bc)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(au))) = bc<<(uint(t)%64) | ba&H
	av = b + 16
	bd = 0
	u = 32
	be = int64(uint64(F) >> (uint(u) % 64))
	bf = int64(uint64(e) >> (uint(u) % 64))
	I = 4294967295
	bg = F & I
	bh = e & I
	bi = bg * bh
	bj = int64(uint64(bi)>>(uint(u)%64)) + bg*bf
	bk = bj&I + be*bh
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bd*e + bd*F + be*bf + int64(uint64(bj)>>(uint(u)%64)) + int64(uint64(bk)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(av))) = bk<<(uint(u)%64) | bi&I
	bl = 0
	v = 32
	bm = int64(uint64(G) >> (uint(v) % 64))
	bn = int64(uint64(e) >> (uint(v) % 64))
	J = 4294967295
	bo = G & J
	bp = e & J
	bq = bo * bp
	br = int64(uint64(bq)>>(uint(v)%64)) + bo*bn
	bs = br&J + bm*bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl*e + bl*G + bm*bn + int64(uint64(br)>>(uint(v)%64)) + int64(uint64(bs)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs<<(uint(v)%64) | bq&J
	bt = 1
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[186]))))
	aw = 0 - (as + bQ)
	bu = base.I64_extend_i32_u(aw)
	d = bt << (uint(bu) % 64)
	af = d + -1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ag = 63
	bv = b2 >> (uint(ag) % 64)
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	bw = int64(uint64(b3) >> (uint(ag) % 64))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[187]))))
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bA = int64(uint64(b4) >> (uint(ag) % 64))
	ah = bz + bA
	z = ah + bt
	c = base.I32_wrap_i64(int64(uint64(z) >> (uint(bu) % 64)))
	if uint32(c) < 10000 {
		goto u
	}
	if uint32(c) < 1000000 {
		goto v
	}
	if uint32(c) < 100000000 {
		goto w
	}
	bS = base.B2i32(uint32(c) < 1000000000)
	if uint32(c) < 1000000000 {
		goto x
	}
	ax = 9
y:
	if uint32(c) < 1000000000 {
		goto z
	}
	ay = 1000000000
A:
	w = ay
	q = ax
a:
	ai = z & af
	aj = bw + bx
	ak = base.I64_extend_i32_u(aw & 63)
	aK = q - bR + 1
	K = bv - by + z + 1
	x = 0
	r = w
	W = c
B:
	aL = l2 + x
	aM = base.I32_div_u_s(W, r)
	aN = aM + 48
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aN)
	aO = x + 1
	aP = W - aM*r
	al = base.I64_extend_i32_u(aP) << (uint(ak) % 64)
	k = al + ai
	if uint64(k) < uint64(K) {
		goto C
	}
	if q != x {
		goto D
	}
	y = x
	bC = ai
	bD = K & af
	L = 1
E:
	if y == 16 {
		goto F
	}
	aQ = 1
	am = 10
	bE = bC * am
	aR = base.I32_wrap_i64(int64(uint64(bE)>>(uint(ak)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+y+aQ))) = uint8(aR)
	N = L * am
	aS = y + aQ
	A = bD * am
	i = bE & af
	if uint64(A) <= uint64(i) {
		y = aS
		bC = i
		bD = A
		L = N
		goto E
	}
	bF = A - i
	aT = base.B2i32(uint64(bF) < uint64(d))
	bG = N * (z - aj)
	O = bG + N
	B = bG - N
	if uint64(B) <= uint64(i) {
		ar = i
		Z = aT
		goto g
	}
	if uint64(d) <= uint64(bF) {
		goto G
	}
	ar = i
	Z = aT
g:
	n = ar
	aa = Z
h:
	if uint64(O) <= uint64(n) {
		goto c
	}
	if aa != 0 {
		goto c
	}
	bO = n + d
	if uint64(bO) < uint64(O) {
		goto H
	}
	if uint64(O-n) < uint64(bO-O) {
		goto c
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 80
	return
t:
	bZ = m.G0
	g = bZ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bB | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bB | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19641100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bY = base.B2i32(uint32(c) < 100000)
	if uint32(c) < 100000 {
		goto I
	}
	aI = 5
J:
	if uint32(c) < 100000 {
		goto K
	}
	aJ = 100000
L:
	w = aJ
	q = aI
	goto a
s:
	aG = 0
	bX = m.G0
	p = bX - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 72
	aH = 19630184
	Fn9160(m, aG, p+8, aH, p+12, aH, aG, p, 19630464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aE = 0
	bW = m.G0
	o = bW - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 72
	aF = 19630184
	Fn9160(m, aE, o+8, aF, o+12, aF, aE, o, 19630464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19641256, 91, 19641304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8594(m, 19641352, 111, 19641408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19641424, 109, 19641480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19641212, 57, 19641240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8594(m, 19641164, 59, 19641196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8594(m, 19641056, 57, 19641148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(c) < 100 {
		goto M
	}
	bU = base.B2i32(uint32(c) < 1000)
	if uint32(c) < 1000 {
		goto N
	}
	aB = 3
O:
	if uint32(c) < 1000 {
		goto P
	}
	aC = 1000
Q:
	w = aC
	q = aB
	goto a
w:
	bT = base.B2i32(uint32(c) < 10000000)
	if uint32(c) < 10000000 {
		goto R
	}
	az = 7
S:
	if uint32(c) < 10000000 {
		goto T
	}
	aA = 10000000
U:
	w = aA
	q = az
	goto a
x:
	ax = 8
	goto y
z:
	ay = 100000000
	goto A
R:
	az = 6
	goto S
T:
	aA = 1000000
	goto U
M:
	bV = base.B2i32(9 < uint32(c))
	if 9 < uint32(c) {
		goto V
	}
	aD = 1
W:
	w = aD
	q = bV
	goto a
N:
	aB = 2
	goto O
P:
	aC = 100
	goto Q
V:
	aD = 10
	goto W
I:
	aI = 4
	goto J
K:
	aJ = 10000
	goto L
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto b
d:
	if uint64(R) <= uint64(l) {
		goto e
	}
	if Y != 0 {
		goto e
	}
	bN = l + f
	if uint64(bN) < uint64(R) {
		goto X
	}
	if uint64(R-l) < uint64(bN-R) {
		goto e
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	Y = X
	l = aq
	goto d
F:
	a2 = 17
	b1 = m.G0
	h = b1 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2
	bM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bM | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bM | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19641336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bI = K - k
	f = base.I64_extend_i32_u(r) << (uint(ak) % 64)
	aY = base.B2i32(uint64(bI) < uint64(f))
	bJ = z - aj
	R = bJ + 1
	an = bJ + -1
	if uint64(an) <= uint64(k) {
		X = aY
		aq = k
		goto f
	}
	if uint64(bI) < uint64(f) {
		X = aY
		aq = k
		goto f
	}
	bK = ai + f
	S = 0
	ao = k
	ap = bK + bw + bx - bA - bz + al
	aZ = aN
Y:
	D = ao + f
	if uint64(D) < uint64(an) {
		goto j
	}
	if uint64(ap) <= uint64(ah-aj-k+S) {
		goto j
	}
	X = 0
	aq = ao
	goto f
G:
	P = i
	Q = 0 - i
	aV = aR
Z:
	C = P + d
	if uint64(C) < uint64(B) {
		goto k
	}
	if uint64(d-B+P) <= uint64(B+Q) {
		goto k
	}
	ar = P
	Z = 0
	goto g
aa:
	Fn8594(m, 19762028, 51, 19641320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aU = 10
	b0 = base.I32_div_u_s(r, aU)
	if base.B2i32(uint32(r) < uint32(aU)) == 0 {
		x = aO
		r = b0
		W = aP
		goto B
	}
	goto aa
k:
	aW = aV + -1
	*(*uint8)(unsafe.Add(a, uint32(l2+aS))) = uint8(aW)
	bH = A - d + Q
	aX = base.B2i32(uint64(bH) < uint64(d))
	if uint64(B) <= uint64(C) {
		n = C
		aa = aX
		goto h
	}
	if uint64(bH) < uint64(d) {
		n = C
		aa = aX
		goto h
	}
	P = C
	Q = Q - d
	aV = aW
	goto Z
j:
	a0 = aZ + -1
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(a0)
	bL = ah + bv - by - (bK + al) + 2 + S
	a1 = base.B2i32(uint64(bL) < uint64(f))
	if uint64(an) <= uint64(D) {
		Y = a1
		l = D
		goto d
	}
	if uint64(bL) < uint64(f) {
		Y = a1
		l = D
		goto d
	}
	S = S - f
	ao = D
	ap = ap + f
	aZ = a0
	goto Y
e:
	if uint64(l) < 2 {
		goto ab
	}
	if uint64(l) <= uint64(K+-4) {
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ac:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	goto i
c:
	if uint64(n) < uint64(L*20) {
		goto ad
	}
	if uint64(n) <= uint64(A+L*-40) {
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + 2
	goto i
}
func Fn11507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, w, e, l, ai, aj, K, ak, p, cr, al, am, an, q, ao, L int32
	var N, x, ap, cs, g, ct, f, r, aq, cu, t, ar, O, P, as, at int32
	var au, av, Q, R, aw, ax, ay, cv, cw, cx, az, b, aA, aB, cy, aC int32
	var S, T, aD, U, aE, aF, cz, y, aG, z, aH, aI, cA, aJ, aK, aL int32
	var d, aM, V, W, aN, X, aO, aP, aQ, aR, aS, h, aT, Y, cB, aU int32
	var i, aV, cC, cD, cE, aW, c, aX, aY, cF, Z, u, aZ, aa, ab, a0 int32
	var a1, cG, v, a2, cH, a3, a4, ac, A, cI, cJ, cK, a5, cL, cM, a6 int32
	var cN, a7, a8, cO, a9, ba, cP, j, cQ, cR, k, cS int32
	var bb, cT, ad, ae, af, cU, bc, bd, B, be, cV, bf, cW, cX, cY, cZ int64
	var bg, bh, C, bi, bj, D, bk, n, bl, bm, E, bn, bo, bp, bq, F int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, c0, bJ, c1, bK, bL, c2, c3, bM, bN, bO, bP, bQ, bR, bS int64
	var c4, ag, ah, bT, c5, bU, c6, c7, c8, c9, bV, bW, G, bX, bY, H int64
	var bZ, o, b0, b1, I, b2, b3, b4, b5, J, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, da, co, db, cp int64
	var cq, dc, dd int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = s + 1
	if w == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e + 1
	ai = int32(uint32(l) >> 3)
	aj = ai * 7
	if uint32(e) < 8 {
		goto f
	}
	K = aj
g:
	if uint32(w) <= uint32(int32(uint32(K)>>1)) {
		goto h
	}
	ak = K + 1
	if uint32(ak) < uint32(w) {
		goto i
	}
	p = ak
j:
	if uint32(p) < 15 {
		goto k
	}
	if 536870911 < uint32(p) {
		goto l
	}
	cr = base.I32_div_u_s(p<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(cr+-1)) % 32)
m:
	bb = base.I64_extend_i32_u(q) * 12
	if base.I32_wrap_i64(int64(uint64(bb)>>32)) != 0 {
		goto a
	}
	ao = base.I32_wrap_i64(bb)
	if 4294967288 < uint32(ao) {
		goto a
	}
	L = (ao + 4) & -8
	N = q + 8
	x = L + N
	if uint32(x) < uint32(L) {
		goto a
	}
	if 2147483640 < uint32(x) {
		goto a
	}
	ap = Fn12723(m, x)
	a = m.M
	if ap != 0 {
		goto n
	}
	Fn11121(m, x, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cR = m.G0
	k = cR - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19643026
	cS = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G0
	j = cP - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19643026
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
h:
	if l != 0 {
		goto o
	}
	ba = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba - s
	goto b
f:
	K = e
	goto g
n:
	f = ap + L
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), N)
q:
	r = q + -1
	if uint32(q) < 9 {
		goto r
	}
	aq = int32(uint32(q)>>3) * 7
s:
	if s != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = cu
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq - s
	if e == 0 {
		goto b
	}
	aL = (e*12 + 19) & -8
	if e+aL == -9 {
		goto b
	}
	Fn12726(m, aK-aL)
	a = m.M
	return -1
l:
	cs = m.G0
	g = cs - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19643026
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 4
	am = 8
	if uint32(p) < uint32(al) {
		goto v
	}
	an = p&am + am
w:
	q = an
	goto m
i:
	p = w
	goto j
v:
	an = al
	goto w
r:
	aq = r
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int64)(unsafe.Add(a, uint32(t)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = s
	O = 0
	P = t
	af = (cT ^ -1) & -9187201950435737472
x:
	if af != 0 {
		R = O
		aw = P
		B = af
		goto y
	}
	as = O
	at = P
z:
	au = 8
	av = as + au
	Q = at + au
	cU = *(*int64)(unsafe.Add(a, uint32(Q)))
	bc = -9187201950435737472
	bd = cU & bc
	if bd == bc {
		as = av
		at = Q
		goto z
	}
	R = av
	aw = Q
	B = bd ^ -9187201950435737472
y:
	ax = int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>3) + R
	ay = t + (0-ax)*12
	cv = *(*int32)(unsafe.Add(a, uint32(ay+-12)))
	cw = *(*int32)(unsafe.Add(a, uint32(ay+-8)))
	be = 0
	cx = m.G0
	az = 80
	b = cx - az
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae ^ 8317987319222330741
	aA = 8
	aB = b + aA
	Fn9718(m, aB, cv+aA, cw)
	a = m.M
	cy = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cy)
	Fn9718(m, aB, b+79, 1)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + az
	bg = cX | cW<<56
	bh = cY ^ bg
	C = 16
	bi = bh + cZ
	bj = base.I64_rotl(bh, C) ^ bi
	D = 21
	bk = bf + cV
	n = 32
	bl = bj + base.I64_rotl(bk, n)
	bm = base.I64_rotl(bj, D) ^ bl
	E = 13
	bn = base.I64_rotl(bf, E) ^ bk
	bo = bi + bn
	bp = bm + (base.I64_rotl(bo, n) ^ 255)
	bq = base.I64_rotl(bm, C) ^ bp
	F = 17
	br = bo ^ base.I64_rotl(bn, F)
	bs = bl ^ bg + br
	bt = bq + base.I64_rotl(bs, n)
	bu = base.I64_rotl(bq, D) ^ bt
	bv = bs ^ base.I64_rotl(br, E)
	bw = bv + bp
	bx = bu + base.I64_rotl(bw, n)
	by = base.I64_rotl(bu, C) ^ bx
	bz = bw ^ base.I64_rotl(bv, F)
	bA = bz + bt
	bB = by + base.I64_rotl(bA, n)
	bC = base.I64_rotl(by, D) ^ bB
	bD = base.I64_rotl(bz, E) ^ bA
	bE = bD + bx
	bF = bC + base.I64_rotl(bE, n)
	bG = base.I64_rotl(bD, F) ^ bE
	bH = base.I64_rotl(bG, E) ^ (bG + bB)
	bI = bH + bF
	aC = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bC, C)^bF, D) ^ base.I64_rotl(bH, F) ^ base.I64_rotl(bI, n) ^ bI)
	S = r & aC
	c0 = *(*int64)(unsafe.Add(a, uint32(f+S)))
	bJ = c0 & -9187201950435737472
	if bJ != 0 {
		aE = S
		bL = bJ
		goto A
	}
	T = 8
	aD = S
B:
	U = (aD + T) & r
	c1 = *(*int64)(unsafe.Add(a, uint32(f+U)))
	bK = c1 & -9187201950435737472
	if bK == 0 {
		T = T + 8
		aD = U
		goto B
	}
	aE = U
	bL = bK
A:
	aF = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bL)))>>3) + aE) & r
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f+aF))))
	if cz < 0 {
		y = aF
		goto C
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(f)))
	y = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c2&-9187201950435737472))) >> 3)
C:
	aG = int32(uint32(aC) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(f+(y+-8)&r+8))) = uint8(aG)
	z = -12
	aH = f + y*z + z
	aI = t + ax*z + z
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cA
	c3 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = c3
	aJ = ar + -1
	if aJ != 0 {
		ar = aJ
		O = R
		P = aw
		af = (B + -1) & B
		goto x
	}
	aK = t
	goto u
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = 0
	V = ai + base.B2i32(l&7 != aM)
	if V == 1 {
		aR = aM
		goto D
	}
	W = 0
	aN = V & 1073741822
E:
	X = d + W
	bM = *(*int64)(unsafe.Add(a, uint32(X)))
	bN = -1
	bO = 7
	bP = 72340172838076673
	bQ = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(X))) = int64(uint64(bM^bN)>>(uint(bO)%64))&bP + (bM | bQ)
	aO = X + 8
	bR = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = int64(uint64(bR^bN)>>(uint(bO)%64))&bP + (bR | bQ)
	aP = W + 16
	aQ = aN + -2
	if aQ != 0 {
		W = aP
		aN = aQ
		goto E
	}
	if V&1 == 0 {
		goto F
	}
	aR = aP
D:
	aS = d + aR
	bS = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = int64(uint64(bS^-1)>>7)&72340172838076673 + (bS | 9187201950435737471)
F:
	if uint32(l) < 8 {
		goto G
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+l))) = c4
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 0
H:
	aT = h + 1
	Y = d + h
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cB != 128 {
		goto c
	}
	aU = -12
	i = d + aT*aU
	aV = d + (0-h)*12
I:
	cC = *(*int32)(unsafe.Add(a, uint32(aV+aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV+-8)))
	bT = 0
	cE = m.G0
	aW = 80
	c = cE - aW
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah ^ 8317987319222330741
	aX = 8
	aY = c + aX
	Fn9718(m, aY, cC+aX, cD)
	a = m.M
	cF = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cF)
	Fn9718(m, aY, c+79, 1)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aW
	bV = c7 | c6<<56
	bW = c8 ^ bV
	G = 16
	bX = bW + c9
	bY = base.I64_rotl(bW, G) ^ bX
	H = 21
	bZ = bU + c5
	o = 32
	b0 = bY + base.I64_rotl(bZ, o)
	b1 = base.I64_rotl(bY, H) ^ b0
	I = 13
	b2 = base.I64_rotl(bU, I) ^ bZ
	b3 = bX + b2
	b4 = b1 + (base.I64_rotl(b3, o) ^ 255)
	b5 = base.I64_rotl(b1, G) ^ b4
	J = 17
	b6 = b3 ^ base.I64_rotl(b2, J)
	b7 = b0 ^ bV + b6
	b8 = b5 + base.I64_rotl(b7, o)
	b9 = base.I64_rotl(b5, H) ^ b8
	ca = b7 ^ base.I64_rotl(b6, I)
	cb = ca + b4
	cc = b9 + base.I64_rotl(cb, o)
	cd = base.I64_rotl(b9, G) ^ cc
	ce = cb ^ base.I64_rotl(ca, J)
	cf = ce + b8
	cg = cd + base.I64_rotl(cf, o)
	ch = base.I64_rotl(cd, H) ^ cg
	ci = base.I64_rotl(ce, I) ^ cf
	cj = ci + cc
	ck = ch + base.I64_rotl(cj, o)
	cl = base.I64_rotl(ci, J) ^ cj
	cm = base.I64_rotl(cl, I) ^ (cl + cg)
	cn = cm + ck
	Z = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(ch, G)^ck, H) ^ base.I64_rotl(cm, J) ^ base.I64_rotl(cn, o) ^ cn)
	u = e & Z
	da = *(*int64)(unsafe.Add(a, uint32(d+u)))
	co = da & -9187201950435737472
	if co != 0 {
		cq = co
		a0 = u
		goto J
	}
	aZ = u
	aa = 8
K:
	ab = (aZ + aa) & e
	db = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	cp = db & -9187201950435737472
	if cp == 0 {
		aZ = ab
		aa = aa + 8
		goto K
	}
	cq = cp
	a0 = ab
J:
	a1 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cq)))>>3) + a0) & e
	cG = int32(*(*int8)(unsafe.Add(a, uint32(d+a1))))
	if cG < 0 {
		v = a1
		goto L
	}
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dc&-9187201950435737472))) >> 3)
L:
	if uint32((v-u^(h-u))&e) < 8 {
		goto M
	}
	a2 = d + v
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d+(v+-8)&e+8))) = uint8(a3)
	a4 = -12
	ac = d + v*a4
	A = ac + a4
	if cH == 255 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = ac + -8
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = ac + -4
	cN = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(a6))) = cM
	goto I
G:
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, d+8, d, l)
	goto d
O:
	if uint32(e) < 8 {
		goto P
	}
	a9 = aj
Q:
	ba = a9
	goto p
c:
	if h != e {
		h = aT
		goto H
	}
	goto O
N:
	a8 = 255
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a8)
	cO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cO
	dd = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dd
	goto c
M:
	a7 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a7)
	goto c
P:
	a9 = e
	goto Q
}
func Fn11509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, w, e, l, ai, aj, K, ak, p, ct, al, am, an, q, ao, L int32
	var N, x, ap, cu, g, cv, f, r, aq, cw, t, ar, O, P, as, at int32
	var au, av, Q, R, aw, ax, ay, cx, az, cy, aA, b, aB, aC, aD, S int32
	var T, aE, U, aF, aG, cz, y, aH, z, aI, aJ, cA, aK, aL, aM, d int32
	var aN, V, W, aO, X, aP, aQ, aR, aS, aT, h, aU, Y, cB, aV, i int32
	var aW, cC, aX, cD, aY, c, aZ, a0, Z, u, a1, aa, ab, a2, a3, cE int32
	var v, a4, cF, a5, a6, ac, A, cG, cH, cI, a7, cJ, cK, a8, cL, a9 int32
	var ba, cM, bb, bc, cN, j, cO, cP, k, cQ int32
	var bd, cR, ad, ae, af, cS, be, bf, B, bg, cT, bh, cU, cV, cW, cX int64
	var bi, bj, C, bk, bl, D, bm, n, bn, bo, E, bp, bq, br, bs, F int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, cY, bL, cZ, bM, bN, c0, c1, bO, bP, bQ, bR, bS, bT, bU int64
	var c2, ag, ah, bV, c3, bW, c4, c5, c6, c7, bX, bY, G, bZ, b0, H int64
	var b1, o, b2, b3, I, b4, b5, b6, b7, J, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, c8, cq, c9, cr int64
	var cs, da, db int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = s + 1
	if w == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e + 1
	ai = int32(uint32(l) >> 3)
	aj = ai * 7
	if uint32(e) < 8 {
		goto f
	}
	K = aj
g:
	if uint32(w) <= uint32(int32(uint32(K)>>1)) {
		goto h
	}
	ak = K + 1
	if uint32(ak) < uint32(w) {
		goto i
	}
	p = ak
j:
	if uint32(p) < 15 {
		goto k
	}
	if 536870911 < uint32(p) {
		goto l
	}
	ct = base.I32_div_u_s(p<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(ct+-1)) % 32)
m:
	bd = base.I64_extend_i32_u(q) * 12
	if base.I32_wrap_i64(int64(uint64(bd)>>32)) != 0 {
		goto a
	}
	ao = base.I32_wrap_i64(bd)
	if 4294967288 < uint32(ao) {
		goto a
	}
	L = (ao + 4) & -8
	N = q + 8
	x = L + N
	if uint32(x) < uint32(L) {
		goto a
	}
	if 2147483640 < uint32(x) {
		goto a
	}
	ap = Fn12723(m, x)
	a = m.M
	if ap != 0 {
		goto n
	}
	Fn11121(m, x, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cP = m.G0
	k = cP - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19643026
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G0
	j = cN - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19643026
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
h:
	if l != 0 {
		goto o
	}
	bc = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc - s
	goto b
f:
	K = e
	goto g
n:
	f = ap + L
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), N)
q:
	r = q + -1
	if uint32(q) < 9 {
		goto r
	}
	aq = int32(uint32(q)>>3) * 7
s:
	if s != 0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = cw
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq - s
	if e == 0 {
		goto b
	}
	aM = (e*12 + 19) & -8
	if e+aM == -9 {
		goto b
	}
	Fn12726(m, aL-aM)
	a = m.M
	return -1
l:
	cu = m.G0
	g = cu - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19643026
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 4
	am = 8
	if uint32(p) < uint32(al) {
		goto v
	}
	an = p&am + am
w:
	q = an
	goto m
i:
	p = w
	goto j
v:
	an = al
	goto w
r:
	aq = r
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int64)(unsafe.Add(a, uint32(t)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = s
	O = 0
	P = t
	af = (cR ^ -1) & -9187201950435737472
x:
	if af != 0 {
		R = O
		aw = P
		B = af
		goto y
	}
	as = O
	at = P
z:
	au = 8
	av = as + au
	Q = at + au
	cS = *(*int64)(unsafe.Add(a, uint32(Q)))
	be = -9187201950435737472
	bf = cS & be
	if bf == be {
		as = av
		at = Q
		goto z
	}
	R = av
	aw = Q
	B = bf ^ -9187201950435737472
y:
	ax = int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>3) + R
	ay = t + (0-ax)*12
	cx = *(*int32)(unsafe.Add(a, uint32(ay+-12)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+-8)))
	bg = 0
	cy = m.G0
	aA = 80
	b = cy - aA
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aB = 8
	aC = b + aB
	Fn9718(m, aC, b+76, 4)
	a = m.M
	Fn9718(m, aC, cx+aB, az)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + aA
	bi = cV | cU<<56
	bj = cW ^ bi
	C = 16
	bk = bj + cX
	bl = base.I64_rotl(bj, C) ^ bk
	D = 21
	bm = bh + cT
	n = 32
	bn = bl + base.I64_rotl(bm, n)
	bo = base.I64_rotl(bl, D) ^ bn
	E = 13
	bp = base.I64_rotl(bh, E) ^ bm
	bq = bk + bp
	br = bo + (base.I64_rotl(bq, n) ^ 255)
	bs = base.I64_rotl(bo, C) ^ br
	F = 17
	bt = bq ^ base.I64_rotl(bp, F)
	bu = bn ^ bi + bt
	bv = bs + base.I64_rotl(bu, n)
	bw = base.I64_rotl(bs, D) ^ bv
	bx = bu ^ base.I64_rotl(bt, E)
	by = bx + br
	bz = bw + base.I64_rotl(by, n)
	bA = base.I64_rotl(bw, C) ^ bz
	bB = by ^ base.I64_rotl(bx, F)
	bC = bB + bv
	bD = bA + base.I64_rotl(bC, n)
	bE = base.I64_rotl(bA, D) ^ bD
	bF = base.I64_rotl(bB, E) ^ bC
	bG = bF + bz
	bH = bE + base.I64_rotl(bG, n)
	bI = base.I64_rotl(bF, F) ^ bG
	bJ = base.I64_rotl(bI, E) ^ (bI + bD)
	bK = bJ + bH
	aD = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bE, C)^bH, D) ^ base.I64_rotl(bJ, F) ^ base.I64_rotl(bK, n) ^ bK)
	S = r & aD
	cY = *(*int64)(unsafe.Add(a, uint32(f+S)))
	bL = cY & -9187201950435737472
	if bL != 0 {
		aF = S
		bN = bL
		goto A
	}
	T = 8
	aE = S
B:
	U = (aE + T) & r
	cZ = *(*int64)(unsafe.Add(a, uint32(f+U)))
	bM = cZ & -9187201950435737472
	if bM == 0 {
		T = T + 8
		aE = U
		goto B
	}
	aF = U
	bN = bM
A:
	aG = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bN)))>>3) + aF) & r
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f+aG))))
	if cz < 0 {
		y = aG
		goto C
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(f)))
	y = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c0&-9187201950435737472))) >> 3)
C:
	aH = int32(uint32(aD) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f+(y+-8)&r+8))) = uint8(aH)
	z = -12
	aI = f + y*z + z
	aJ = t + ax*z + z
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cA
	c1 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = c1
	aK = ar + -1
	if aK != 0 {
		ar = aK
		O = R
		P = aw
		af = (B + -1) & B
		goto x
	}
	aL = t
	goto u
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = 0
	V = ai + base.B2i32(l&7 != aN)
	if V == 1 {
		aS = aN
		goto D
	}
	W = 0
	aO = V & 1073741822
E:
	X = d + W
	bO = *(*int64)(unsafe.Add(a, uint32(X)))
	bP = -1
	bQ = 7
	bR = 72340172838076673
	bS = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(X))) = int64(uint64(bO^bP)>>(uint(bQ)%64))&bR + (bO | bS)
	aP = X + 8
	bT = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = int64(uint64(bT^bP)>>(uint(bQ)%64))&bR + (bT | bS)
	aQ = W + 16
	aR = aO + -2
	if aR != 0 {
		W = aQ
		aO = aR
		goto E
	}
	if V&1 == 0 {
		goto F
	}
	aS = aQ
D:
	aT = d + aS
	bU = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = int64(uint64(bU^-1)>>7)&72340172838076673 + (bU | 9187201950435737471)
F:
	if uint32(l) < 8 {
		goto G
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+l))) = c2
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 0
H:
	aU = h + 1
	Y = d + h
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cB != 128 {
		goto c
	}
	aV = -12
	i = d + aU*aV
	aW = d + (0-h)*12
I:
	cC = *(*int32)(unsafe.Add(a, uint32(aW+aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+-8)))
	bV = 0
	cD = m.G0
	aY = 80
	c = cD - aY
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bV
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bV
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aX
	aZ = 8
	a0 = c + aZ
	Fn9718(m, a0, c+76, 4)
	a = m.M
	Fn9718(m, a0, cC+aZ, aX)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aY
	bX = c5 | c4<<56
	bY = c6 ^ bX
	G = 16
	bZ = bY + c7
	b0 = base.I64_rotl(bY, G) ^ bZ
	H = 21
	b1 = bW + c3
	o = 32
	b2 = b0 + base.I64_rotl(b1, o)
	b3 = base.I64_rotl(b0, H) ^ b2
	I = 13
	b4 = base.I64_rotl(bW, I) ^ b1
	b5 = bZ + b4
	b6 = b3 + (base.I64_rotl(b5, o) ^ 255)
	b7 = base.I64_rotl(b3, G) ^ b6
	J = 17
	b8 = b5 ^ base.I64_rotl(b4, J)
	b9 = b2 ^ bX + b8
	ca = b7 + base.I64_rotl(b9, o)
	cb = base.I64_rotl(b7, H) ^ ca
	cc = b9 ^ base.I64_rotl(b8, I)
	cd = cc + b6
	ce = cb + base.I64_rotl(cd, o)
	cf = base.I64_rotl(cb, G) ^ ce
	cg = cd ^ base.I64_rotl(cc, J)
	ch = cg + ca
	ci = cf + base.I64_rotl(ch, o)
	cj = base.I64_rotl(cf, H) ^ ci
	ck = base.I64_rotl(cg, I) ^ ch
	cl = ck + ce
	cm = cj + base.I64_rotl(cl, o)
	cn = base.I64_rotl(ck, J) ^ cl
	co = base.I64_rotl(cn, I) ^ (cn + ci)
	cp = co + cm
	Z = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cj, G)^cm, H) ^ base.I64_rotl(co, J) ^ base.I64_rotl(cp, o) ^ cp)
	u = e & Z
	c8 = *(*int64)(unsafe.Add(a, uint32(d+u)))
	cq = c8 & -9187201950435737472
	if cq != 0 {
		cs = cq
		a2 = u
		goto J
	}
	a1 = u
	aa = 8
K:
	ab = (a1 + aa) & e
	c9 = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	cr = c9 & -9187201950435737472
	if cr == 0 {
		a1 = ab
		aa = aa + 8
		goto K
	}
	cs = cr
	a2 = ab
J:
	a3 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cs)))>>3) + a2) & e
	cE = int32(*(*int8)(unsafe.Add(a, uint32(d+a3))))
	if cE < 0 {
		v = a3
		goto L
	}
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(da&-9187201950435737472))) >> 3)
L:
	if uint32((v-u^(h-u))&e) < 8 {
		goto M
	}
	a4 = d + v
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d+(v+-8)&e+8))) = uint8(a5)
	a6 = -12
	ac = d + v*a6
	A = ac + a6
	if cF == 255 {
		goto N
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = ac + -8
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(a7))) = cI
	cK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = ac + -4
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(a8))) = cK
	goto I
G:
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, d+8, d, l)
	goto d
O:
	if uint32(e) < 8 {
		goto P
	}
	bb = aj
Q:
	bc = bb
	goto p
c:
	if h != e {
		h = aU
		goto H
	}
	goto O
N:
	ba = 255
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(ba)
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cM
	db = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = db
	goto c
M:
	a9 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a9)
	goto c
P:
	bb = e
	goto Q
}
func Fn12163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bR, b, d, bS, f, bT, c, bU, y, K, aj, bV, p, bW, V, L int32
	var bX, aR, ak, bY, aS, bZ, g, aT, b0, b1, z, aU, A, aV, al, b2 int32
	var aW, aX, aY, am, aZ, an, q, ao, b3, b4, b5, b6, b7, W, b8, b9 int32
	var j, X, a0, ca, cb, cc, B, N, ap, cd, r, ce, Y, O, cf, a1 int32
	var aq, cg, a2, ch, Z, ci, C, P, ar, cj, s, ck, aa, Q, cl, a3 int32
	var as, cm, a4, cn, ab, co, D, R, at, cp, t, cq, ac, S, cr, a5 int32
	var au, cs, a6, ct, e, cu, a7, E, cv, ad, a8, cw, x, av, a9, ba int32
	var cx, bb, bc, aw, ax, cy, cz, cA, cB, cC, k, ay, bd, cD, be, bf int32
	var cE, cF, cG, bg, F, bh, G, bi, az, cH, bj, bk, bl, aA, bm, aB int32
	var u, aC, cI, bn, cJ, ae, cK, cL, cM, cN, cO, H, T, aD, cP, v int32
	var cQ, af, U, cR, bo, aE, cS, bp, cT, h, bq, cU, cV, br, I, bs int32
	var J, bt, aF, cW, bu, bv, bw, aG, bx, aH, w, aI, cX, by, cY, ag int32
	var cZ, i, aJ, bz, bA, bB, o, l, aK, aL, aM, c0, aN, bC, c1, aO int32
	var c2, bD, bE, c3, bF, bG, c4, bH, bI, c5, bJ, bK, c6, bL, bM, c7 int32
	var bN, bO, c8, bP, n, c9, ah, aP, da, ai, aQ, db int32
	var dc, dd, de, df, dg, dh, bQ, di, dj, dk, dl, dm, dn int64
	bR = m.G0
	b = bR - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bS != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	f = d + 80
	bT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bT == c {
		goto L
	}
M:
	bU = m.G0
	y = bU - 16
	m.G0 = y
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(bV)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	if p == 0 {
		goto j
	}
	if uint32(p) < uint32(K) {
		goto N
	}
	if p == K {
		goto j
	}
O:
	Fn8634(m, aj, K, p, K, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aJ == 0 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if aJ != 1 {
		goto Q
	}
	switch bA + -43 {
	case 0, 2:
		goto a
	default:
	}
Q:
	bB = base.B2i32(bA == 43)
	o = bz + bB
	l = aJ - bB
	if uint32(l) < 9 {
		goto R
	}
	aK = l
	aL = o
	aM = 0
S:
	if aK == 0 {
		n = aM
		goto c
	}
	bQ = base.I64_extend_i32_u(aM) * 10
	if base.I32_wrap_i64(int64(uint64(bQ)>>32)) != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aN = c0 + -48
	if 9 < uint32(aN) {
		goto a
	}
	bC = aN + base.I32_wrap_i64(bQ)
	if uint32(aN) <= uint32(bC) {
		aK = aK + -1
		aL = aL + 1
		aM = bC
		goto S
	}
a:
	if c != 0 {
		goto T
	}
	aQ = 1
z:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
A:
	db = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = db + 1
	m.G0 = b + 48
	return
B:
	cc = m.G0
	B = cc - 16
	m.G0 = B
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(cd)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	if r == 0 {
		goto k
	}
	if uint32(r) < uint32(N) {
		goto U
	}
	if r == N {
		goto k
	}
V:
	Fn8634(m, ap, N, r, N, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	de = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = df
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	i = a0
	goto b
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	dd = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	j = l1 + 4
	if b8 == c {
		a0 = j
		goto C
	}
	X = d + 68
	goto B
K:
	b7 = m.G0
	W = b7 - 16
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(W+15)
	Fn8594(m, 16780778, W, 19780900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	dc = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	a0 = l1 + 4
	goto C
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == A {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)+88))
	al = *(*int32)(unsafe.Add(a, uint32(z)+84))
	b2 = Fn11568(m, l1)
	a = m.M
	if b2 != 10 {
		goto W
	}
	if al == -1 {
		goto X
	}
	aW = 1
	aX = aW
	aY = al + aW
Y:
	am = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(am) {
		goto Z
	}
	an = 1
D:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = aY
	q = an + aU
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = q
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto l
	}
	if uint32(q) < uint32(A) {
		goto aa
	}
	if q == A {
		goto l
	}
ab:
	Fn8634(m, ao, A, q, A, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if uint32(g+-9) < 5 {
		goto e
	}
	if g == 32 {
		goto e
	}
	if uint32(g) < 133 {
		goto d
	}
	aT = int32(uint32(g) >> 8)
	switch aT + -22 {
	case 0:
		goto ad
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto ae
	case 26:
		goto af
	default:
	}
	if aT != 0 {
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g&255)+uint32(_consts[126]))))
	if b1&1 == 0 {
		goto d
	}
	goto e
j:
	if p == K {
		goto ag
	}
	V = aj + p
	L = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if L <= -1 {
		goto ah
	}
	g = L & 255
m:
	m.G0 = y + 16
	goto ac
N:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aj+p))))
	if bW < -64 {
		goto O
	}
	goto j
ai:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	g = aS<<6 | bZ&63 | ak<<18&1835008
	goto m
ag:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aR = bX & 63
	ak = L & 31
	if !(4294967263 < uint32(L)) {
		g = ak<<6 | aR
		goto m
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	aS = aR<<6 | bY&63
	if 4294967280 <= uint32(L) {
		goto ai
	}
	g = aS | ak<<12
	goto m
ae:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g&255)+uint32(_consts[126]))))
	if b0&2 == 0 {
		goto d
	}
	goto e
af:
	if g != 12288 {
		goto d
	}
	goto e
ad:
	if g != 5760 {
		goto d
	}
	goto e
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b5 != c {
		goto M
	}
	goto d
g:
	goto aj
X:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if aV != -1 {
		aX = aV + 1
		aY = al
		goto Y
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if !(2048 <= uint32(am)) {
		an = 2
		goto D
	}
	if uint32(am) < 65536 {
		goto ak
	}
	aZ = 4
al:
	an = aZ
	goto D
ak:
	aZ = 3
	goto al
l:
	if q == A {
		goto g
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(ao+q))))
	if -1 < b4 {
		goto g
	}
	goto g
aa:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(ao+q))))
	if b3 < -64 {
		goto ab
	}
	goto l
n:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	dg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dh
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cN
	if cL == c {
		i = j
		goto b
	}
am:
	cO = m.G0
	H = cO - 16
	m.G0 = H
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(cP)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	if v == 0 {
		goto o
	}
	if uint32(v) < uint32(T) {
		goto an
	}
	if v == T {
		goto o
	}
ao:
	Fn8634(m, aD, T, v, T, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto n
aq:
	if uint32(Z) <= 47 {
		goto n
	}
	ci = m.G0
	C = ci - 16
	m.G0 = C
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(cj)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	if s == 0 {
		goto p
	}
	if uint32(s) < uint32(P) {
		goto ar
	}
	if s == P {
		goto p
	}
as:
	Fn8634(m, ar, P, s, P, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if r == N {
		goto at
	}
	Y = ap + r
	O = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if O <= -1 {
		goto au
	}
	Z = O & 255
q:
	m.G0 = B + 16
	goto aq
U:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ap+r))))
	if ce < -64 {
		goto V
	}
	goto k
av:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	Z = a2<<6 | ch&63 | aq<<18&1835008
	goto q
at:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(B+4)
	Fn8594(m, 16778016, B+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	a1 = cf & 63
	aq = O & 31
	if !(4294967263 < uint32(O)) {
		Z = aq<<6 | a1
		goto q
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	a2 = a1<<6 | cg&63
	if 4294967280 <= uint32(O) {
		goto av
	}
	Z = a2 | aq<<12
	goto q
aw:
	if 57 < uint32(ab) {
		goto n
	}
	co = m.G0
	D = co - 16
	m.G0 = D
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(cp)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	if t == 0 {
		goto r
	}
	if uint32(t) < uint32(R) {
		goto ax
	}
	if t == R {
		goto r
	}
ay:
	Fn8634(m, at, R, t, R, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if s == P {
		goto az
	}
	aa = ar + s
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if Q <= -1 {
		goto aA
	}
	ab = Q & 255
s:
	m.G0 = C + 16
	goto aw
ar:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ar+s))))
	if ck < -64 {
		goto as
	}
	goto p
aB:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	ab = a4<<6 | cn&63 | as<<18&1835008
	goto s
az:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(C+4)
	Fn8594(m, 16778016, C+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	a3 = cl & 63
	as = Q & 31
	if !(4294967263 < uint32(Q)) {
		ab = as<<6 | a3
		goto s
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	a4 = a3<<6 | cm&63
	if 4294967280 <= uint32(Q) {
		goto aB
	}
	ab = a4 | as<<12
	goto s
t:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(E) <= uint32(cv-ad) {
		goto E
	}
	a8 = 1
	cw = m.G0
	x = cw - 16
	m.G0 = x
	av = E + ad
	if uint32(E) <= uint32(av) {
		goto aC
	}
	a9 = 0
	Fn8633(m, a9, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 2048 <= uint32(e) {
		goto aE
	}
	E = 2
	goto t
aF:
	cu = base.B2i32(uint32(e) < 128)
	if cu == 0 {
		goto aD
	}
	E = 1
	goto t
r:
	if t == R {
		goto aG
	}
	ac = at + t
	S = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if S <= -1 {
		goto aH
	}
	e = S & 255
u:
	m.G0 = D + 16
	goto aF
ax:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(at+t))))
	if cq < -64 {
		goto ay
	}
	goto r
aI:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	e = a6<<6 | ct&63 | au<<18&1835008
	goto u
aG:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(D+4)
	Fn8594(m, 16778016, D+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	a5 = cr & 63
	au = S & 31
	if !(4294967263 < uint32(S)) {
		e = au<<6 | a5
		goto u
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	a6 = a5<<6 | cs&63
	if 4294967280 <= uint32(S) {
		goto aI
	}
	e = a6 | au<<12
	goto u
aE:
	if uint32(e) < 65536 {
		goto aJ
	}
	a7 = 4
aK:
	E = a7
	goto t
aJ:
	a7 = 3
	goto aK
E:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	k = cC + ad
	if uint32(e) < 128 {
		goto aL
	}
	ay = e&63 | -128
	bd = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ay)
	cD = bd | 192
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cD)
v:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = E + ad
	bg = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh == G {
		ae = bg
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+88))
	az = *(*int32)(unsafe.Add(a, uint32(F)+84))
	cH = Fn11568(m, l1)
	a = m.M
	if cH != 10 {
		goto aN
	}
	if az == -1 {
		goto aO
	}
	bj = 1
	bk = bj
	bl = az + bj
aP:
	aA = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aA) {
		goto aQ
	}
	aB = 1
F:
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = bl
	u = aB + bh
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = u
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto w
	}
	if uint32(u) < uint32(G) {
		goto aR
	}
	if u == G {
		goto w
	}
aS:
	Fn8634(m, aC, G, u, G, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto E
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	cx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bb = 8
	bc = ba << 1
	if uint32(av) < uint32(bc) {
		goto aU
	}
	aw = av
aV:
	if uint32(aw) < uint32(bb) {
		goto aW
	}
	ax = aw
aX:
	Fn12063(m, x+4, ba, cx, ax, a8, a8)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cy != 1 {
		goto aY
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, cz, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aw = bc
	goto aV
aW:
	ax = bb
	goto aX
aY:
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cB
	m.G0 = x + 16
	goto aT
aL:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(e)
	goto v
aM:
	be = int32(uint32(e) >> 12)
	bf = bd&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ay)
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bf)
		cE = be | 224
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cE)
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bf)
	cF = be&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cF)
	cG = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cG)
	goto v
G:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if cK != c {
		goto B
	}
	goto ap
aZ:
	if ae == 0 {
		goto G
	}
	Fn11567(m, l1)
	a = m.M
	goto G
h:
	goto aZ
aO:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if bi != -1 {
		bk = bi + 1
		bl = az
		goto aP
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if !(2048 <= uint32(aA)) {
		aB = 2
		goto F
	}
	if uint32(aA) < 65536 {
		goto a0
	}
	bm = 4
a1:
	aB = bm
	goto F
a0:
	bm = 3
	goto a1
w:
	if u == G {
		ae = bg
		goto h
	}
	bn = 1
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(aC+u))))
	if -1 < cJ {
		ae = bn
		goto h
	}
	ae = bn
	goto h
aR:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aC+u))))
	if cI < -64 {
		goto aS
	}
	goto w
a2:
	i = j
	goto b
f:
	br = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bs == J {
		ag = br
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(I)+84))
	cW = Fn11568(m, l1)
	a = m.M
	if cW != 10 {
		goto a3
	}
	if aF == -1 {
		goto a4
	}
	bu = 1
	bv = bu
	bw = aF + bu
a5:
	aG = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aG) {
		goto a6
	}
	aH = 1
H:
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = bw
	w = aH + bs
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = w
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		goto x
	}
	if uint32(w) < uint32(J) {
		goto a7
	}
	if w == J {
		goto x
	}
a8:
	Fn8634(m, aI, J, w, J, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if uint32(h+-9) < 5 {
		goto f
	}
	if h == 32 {
		goto f
	}
	if uint32(h) < 133 {
		i = j
		goto b
	}
	bq = int32(uint32(h) >> 8)
	switch bq + -22 {
	case 0:
		goto ba
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		i = j
		goto b
	case 10:
		goto bb
	case 26:
		goto bc
	default:
	}
	if bq != 0 {
		i = j
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[126]))))
	if cU&1 == 0 {
		i = j
		goto b
	}
	goto f
o:
	if v == T {
		goto bd
	}
	af = aD + v
	U = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if U <= -1 {
		goto be
	}
	h = U & 255
y:
	m.G0 = H + 16
	goto a9
an:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(aD+v))))
	if cQ < -64 {
		goto ao
	}
	goto o
bf:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	h = bp<<6 | cT&63 | aE<<18&1835008
	goto y
bd:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(H+4)
	Fn8594(m, 16778016, H+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bo = cR & 63
	aE = U & 31
	if !(4294967263 < uint32(U)) {
		h = aE<<6 | bo
		goto y
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bp = bo<<6 | cS&63
	if 4294967280 <= uint32(U) {
		goto bf
	}
	h = bp | aE<<12
	goto y
bb:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[126]))))
	if cV&2 == 0 {
		i = j
		goto b
	}
	goto f
bc:
	if h != 12288 {
		i = j
		goto b
	}
	goto f
ba:
	if h != 5760 {
		i = j
		goto b
	}
	goto f
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cZ != c {
		goto am
	}
	goto a2
bg:
	if ag == 0 {
		goto I
	}
	Fn11567(m, l1)
	a = m.M
	goto I
i:
	goto bg
a4:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if bt != -1 {
		bv = bt + 1
		bw = aF
		goto a5
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if !(2048 <= uint32(aG)) {
		aH = 2
		goto H
	}
	if uint32(aG) < 65536 {
		goto bh
	}
	bx = 4
bi:
	aH = bx
	goto H
bh:
	bx = 3
	goto bi
x:
	if w == J {
		ag = br
		goto i
	}
	by = 1
	cY = int32(*(*int8)(unsafe.Add(a, uint32(aI+w))))
	if -1 < cY {
		ag = by
		goto i
	}
	ag = by
	goto i
a7:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aI+w))))
	if cX < -64 {
		goto a8
	}
	goto x
bj:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c != 0 {
		goto bk
	}
	aP = 1
J:
	di = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto A
R:
	if l == 0 {
		n = 0
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aO = c1 + -48
	if 9 < uint32(aO) {
		goto a
	}
	if l == 1 {
		n = aO
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bD = c2 + -48
	if 9 < uint32(bD) {
		goto a
	}
	bE = bD + aO*10
	if l == 2 {
		n = bE
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bF = c3 + -48
	if 9 < uint32(bF) {
		goto a
	}
	bG = bF + bE*10
	if l == 3 {
		n = bG
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	bH = c4 + -48
	if 9 < uint32(bH) {
		goto a
	}
	bI = bH + bG*10
	if l == 4 {
		n = bI
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	bJ = c5 + -48
	if 9 < uint32(bJ) {
		goto a
	}
	bK = bJ + bI*10
	if l == 5 {
		n = bK
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	bL = c6 + -48
	if 9 < uint32(bL) {
		goto a
	}
	bM = bL + bK*10
	if l == 6 {
		n = bM
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	bN = c7 + -48
	if 9 < uint32(bN) {
		goto a
	}
	bO = bN + bM*10
	if l == 7 {
		n = bO
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	bP = c8 + -48
	if 9 < uint32(bP) {
		goto a
	}
	n = bP + bO*10
	goto c
bl:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = Fn12723(m, c)
	a = m.M
	if ah == 0 {
		goto bl
	}
	if c == 0 {
		aP = ah
		goto J
	}
	base.MemoryCopy(m, ah, c9, c)
	aP = ah
	goto J
T:
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = Fn12723(m, c)
	a = m.M
	if ai == 0 {
		goto bj
	}
	if c == 0 {
		aQ = ai
		goto z
	}
	base.MemoryCopy(m, ai, da, c)
	aQ = ai
	goto z
}
func Fn12286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a4, b, d, c, a5, e, w, a6, as, O, a7, at, a8, z, A, B int32
	var a9, h, au, P, av, ba, aw, bb, bc, bd, ax, be, ay, bf, bg, bh int32
	var az, bi, bj, i, bk, bl, aA, g, Q, t, o, C, bm, aB, j, aC int32
	var R, aD, bn, aE, bo, k, bp, aF, D, S, p, T, U, E, bq, q int32
	var V, aG, aH, br, aI, W, aJ, X, bs, bt, bu, bv, aK, Y, Z, F int32
	var u, aL, v, G, bw, r, aM, aa, aN, bx, by, l, bz, aO, ab, n int32
	var H, ac, bA, I, bB, s, ad, aP, aQ, bC, aR, ae, aS, af, bD, bE int32
	var bF, bG, bH, bI, ag, J, ah, ai, aj, aT, x, K, aU, ak, al, am int32
	var an, aV, aW, aX, aY, aZ, ao, f, a0, a1, bJ, y, bK, bL, a2, bM int32
	var L, bN, bO, ap, aq, ar, bP, bQ, a3, N int32
	var bR, bS int64
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto u
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a5 == 91 {
		goto v
	}
u:
	e = d
w:
	if e == d+c {
		goto x
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if w <= -1 {
		goto y
	}
	z = e + 1
	A = w & 255
c:
	switch A {
	case 0, 9, 10, 13, 32, 35, 47, 58, 60, 62, 63, 64, 91, 92, 93, 94, 124:
		goto z
	default:
		e = z
		goto w
	}
a:
	m.G0 = N + 32
	return
f:
	Fn12726(m, d)
	a = m.M
	N = a3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bQ < 1 {
		N = b
		goto a
	}
	a3 = b
	goto f
g:
	ap = f
	aq = f
	ar = L
	goto d
A:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	N = b
	goto a
h:
	if f != 0 {
		goto D
	}
	a1 = 0
	ap = a1
	aq = a1
	ar = 1
	goto d
i:
	al = 0
	if c == al {
		ao = al
		goto j
	}
	am = ak
	an = d
	aV = c
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aW != aX {
		goto F
	}
	aY = 1
	aZ = aV + -1
	if aZ != 0 {
		am = am + aY
		an = an + aY
		aV = aZ
		goto E
	}
	ao = al
j:
	if ao == 0 {
		goto C
	}
	f = aU
	a0 = ak
	goto h
e:
	if x != c {
		f = x
		a0 = K
		goto h
	}
	aU = x
	ak = K
	goto i
k:
	if o == 0 {
		x = g
		K = Q
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.I32_extend8_s(C) <= -1 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&28)+uint32(_consts[188])))
	if int32(uint32(bm)>>(uint(C)%32))&1 != 0 {
		goto l
	}
	aB = 1
	j = aB
G:
	if o != j {
		goto H
	}
	D = 0
	S = t
	p = o
	T = aB
m:
	U = Fn12723(m, g)
	a = m.M
	if U == 0 {
		goto A
	}
	if g == 0 {
		goto I
	}
	base.MemoryCopy(m, U, Q, g)
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	E = b + 12
	bq = m.G0
	q = bq - 16
	m.G0 = q
	V = p + g
	if uint32(p) <= uint32(V) {
		goto J
	}
	aG = 0
	Fn8633(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aA = 3
	g = aA
	Q = B*aA + 19762264
	t = d + 1
	o = c + -1
	goto k
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 <= bl {
		a3 = b
		goto f
	}
	N = b
	goto a
K:
	Fn11158(m, d, c, 1, ax, 20105512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11158(m, d, c, 1, 0, 20105512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = m.G0
	i = bj - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19778828
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+c+-1))))
	if bc == 93 {
		goto N
	}
	bd = 1279
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bd)
	goto b
z:
	bb = 1535
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bb)
	goto b
x:
	if c != 0 {
		goto O
	}
	x = 0
	K = 1
	goto e
y:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	as = a6 & 63
	O = w & 31
	if !(4294967263 < uint32(w)) {
		z = e + 2
		A = O<<6 | as
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	at = as<<6 | a7&63
	if !(4294967280 <= uint32(w)) {
		z = e + 3
		A = at | O<<12
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	z = e + 4
	A = at<<6 | a8&63 | O<<18&1835008
	goto c
O:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.I32_extend8_s(B) <= -1 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&28)+uint32(_consts[188])))
	if int32(uint32(a9)>>(uint(B)%32))&1 != 0 {
		goto n
	}
	h = 1
P:
	if c != h {
		goto Q
	}
	aU = c
	ak = d
	goto i
o:
	if uint32(c) <= uint32(aw) {
		goto M
	}
	g = h
	Q = d
	t = au
	o = c - h
	goto k
R:
	aw = h + -1
	goto o
Q:
	au = d + h
	P = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if !(-1 < P) {
		aw = h + -1
		goto o
	}
	av = 1
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>3)&536870908)+uint32(_consts[188])))
	if int32(uint32(ba)>>(uint(P)%32))&av == 0 {
		h = h + av
		goto P
	}
	goto R
N:
	ax = c + -1
	if ax == 0 {
		goto L
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if be <= -65 {
		goto K
	}
	ay = 1
	Fn12299(m, b+12, d+ay, c+-2)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bf == ay {
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bg)
		bh = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bh)
		goto b
	}
	az = b + 13
	bR = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = bS
	bi = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	goto b
l:
	aF = 3
	D = o + -1
	S = C*aF + 19762264
	p = aF
	T = t + 1
	goto m
p:
	if uint32(o) <= uint32(aE) {
		goto S
	}
	D = o - j
	S = t
	p = j
	T = aC
	goto m
T:
	aE = j + -1
	goto p
H:
	aC = t + j
	R = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	if !(-1 < R) {
		aE = j + -1
		goto p
	}
	aD = 1
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>3)&536870908)+uint32(_consts[188])))
	if int32(uint32(bn)>>(uint(R)%32))&aD == 0 {
		j = j + aD
		goto G
	}
	goto T
S:
	bo = m.G0
	k = bo - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto V
	}
	base.MemoryCopy(m, Y+aK, S, p)
V:
	Z = aK + p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if D == 0 {
		ai = Z
		aj = Y
		goto q
	}
	F = Z
	u = D
	aL = Y
	v = T
W:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.I32_extend8_s(G) <= -1 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>3)&28)+uint32(_consts[188])))
	if int32(uint32(bw)>>(uint(G)%32))&1 != 0 {
		goto r
	}
	r = 1
X:
	if u != r {
		goto Y
	}
	ab = v
	n = u
	H = 0
	ac = 1
s:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(n) <= uint32(bA-F) {
		ag = F
		J = aL
		goto t
	}
	I = b + 12
	bB = m.G0
	s = bB - 16
	m.G0 = s
	ad = n + F
	if uint32(n) <= uint32(ad) {
		goto Z
	}
	aP = 0
	Fn8633(m, aP, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aI = aH << 1
	if uint32(V) < uint32(aI) {
		goto aa
	}
	W = V
ab:
	aJ = 8
	if uint32(aJ) < uint32(W) {
		goto ac
	}
	X = aJ
ad:
	Fn11395(m, q+4, aH, br, X)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bs != 1 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	W = aI
	goto ab
ac:
	X = W
	goto ad
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bv
	m.G0 = q + 16
	goto U
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT != -1 {
		ap = ai
		aq = aT
		ar = aj
		goto d
	}
	x = ai
	K = aj
	goto e
af:
	ai = ah
	aj = J
	goto q
r:
	aO = 3
	ab = G*aO + 19762264
	n = aO
	H = u + -1
	ac = v + 1
	goto s
ag:
	if uint32(u) <= uint32(r+-1) {
		goto ah
	}
	ab = v
	n = r
	H = u - r
	ac = aM
	goto s
Y:
	aM = v + r
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if aa <= -1 {
		goto ai
	}
	aN = 1
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>3)&536870908)+uint32(_consts[188])))
	if int32(uint32(bx)>>(uint(aa)%32))&aN == 0 {
		r = r + aN
		goto X
	}
ai:
	goto ag
ah:
	by = m.G0
	l = by - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19778828
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if n == 0 {
		goto aj
	}
	base.MemoryCopy(m, J+ag, ab, n)
aj:
	ah = ag + n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	if H != 0 {
		F = ah
		u = H
		aL = J
		v = ac
		goto W
	}
	goto af
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = bI
	J = bH
	goto t
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aR = aQ << 1
	if uint32(ad) < uint32(aR) {
		goto al
	}
	ae = ad
am:
	aS = 8
	if uint32(aS) < uint32(ae) {
		goto an
	}
	af = aS
ao:
	Fn11395(m, s+4, aQ, bC, af)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bD != 1 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ae = aR
	goto am
an:
	af = ae
	goto ao
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bG
	m.G0 = s + 16
	goto ak
F:
	ao = aW - aX
	goto j
D:
	bJ = m.G0
	y = bJ - 16
	m.G0 = y
	if 1 <= uint32(f) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	bK = Fn12730(m, y+12, 4, f)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bK != 0 {
		goto ar
	}
	a2 = bL
as:
	L = a2
at:
	m.G0 = y + 16
	if L == 0 {
		goto B
	}
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, L, a0, f)
	goto g
aq:
	bM = Fn12722(m, f)
	a = m.M
	L = bM
	goto at
ar:
	a2 = 0
	goto as
}
func Fn12726(m *base.Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto c
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[189]))
	if uint32(c) < uint32(aK) {
		goto c
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[190]))
	if c == aL {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto m
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, _consts[191])) = aN & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto c
	}
	if p&2 != 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, _consts[192]))
	if d != aS {
		goto o
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[192])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[193]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[193])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[190]))
	if b == aV {
		ad = 0
		*(*int32)(unsafe.Add(a, _consts[194])) = ad
		*(*int32)(unsafe.Add(a, _consts[190])) = ad
		return
	}
c:
	return
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[195])))
	if c != aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[195]))) = f
	if f != 0 {
		goto f
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[196])) = aQ & base.I32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
q:
	f = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[194])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto r
	}
	U = S
	V = c + 20
s:
	s = U
	t = V
	k = s
	E = t
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto q
	}
	U = T
	V = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
v:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	L = i & 248
	ao = L + 20543744
	ap = *(*int32)(unsafe.Add(a, _consts[191]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = int32(int64(ap) | int64(aq))
	N = ao
y:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = u
	return
e:
	if v == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[195])))
	if d != a0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[195]))) = g
	if g != 0 {
		goto i
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[196])) = a2 & base.I32_rotl(int32(-2), am)
	goto b
A:
	g = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ae = *(*int32)(unsafe.Add(a, _consts[190]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[190])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[194]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[194])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		return
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto C
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, _consts[191])) = aZ & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto E
	}
	ai = ag
	aj = d + 20
F:
	w = ai
	x = aj
	n = w
	I = x
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto A
	}
	ai = ah
	aj = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		q = 31
		goto J
	}
	ar = base.I32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[196]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195]))) = b
	*(*int32)(unsafe.Add(a, _consts[196])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 20544008
L:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
M:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[198]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto N
	}
	aJ = aH
O:
	*(*int32)(unsafe.Add(a, _consts[198])) = aJ
	goto c
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	N = a4
	goto y
P:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto M
K:
	if q == 31 {
		goto Q
	}
	av = 25 - int32(uint32(q)>>1)
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	P = i << (uint(av) % 32)
	o = a5
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto P
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto L
Q:
	av = 0
	goto R
N:
	aJ = aI
	goto O
}
