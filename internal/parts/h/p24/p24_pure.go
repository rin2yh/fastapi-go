//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p23"
	"unsafe"
)

func Fn205(m *base.Module, l0 int32) int32 {
	a := m.M
	var cj, d, aq, ar, l, x, as, at, ck, au, av, aw, ax, cl, y, cm int32
	var K, cn, ay, az, n, z, aA, aB, co, aC, aD, aE, aF, cp, cq, aG int32
	var cr, cs, ct, L, cu, aH, cv, aI, aJ, aK, cw, cx, cy, N, cz, aL int32
	var cA, aM, A, aN, cB, cC, aO, aP, O, cD, P, aQ, cE, aR, cF, aS int32
	var cG, aT, aU, cH, aV, cI, cJ, aW, cK, cL, cM, Q, cN, aX, cO, aY int32
	var aZ, a0, a1, o, B, a2, a3, cP, a4, a5, a6, a7, cQ, R, S, cR int32
	var p, C, a8, a9, cS, ba, bb, bc, bd, cT, cU, cV, T, be, U, q int32
	var D, bf, bg, cW, bh, bi, bj, bk, cX, cY, cZ, V, c0, c1, c2, bl int32
	var bm, c3, c4, c5, W, c6, bn, c7, bo, bp, bq, X, br, r, bs, Y int32
	var Z, s, aa, ab, c8, bt, c9, bu, da, bv, bw, db, dc, t, bx, by int32
	var bz, bA, dd, de, df, ac, dg, bB, dh, bC, bD, bE, b, g, ad, di int32
	var dj, ae, dk, af, h, dl, c, bF, bG, e, bH, E, F, dm, G, dn int32
	var do, dp, dq, bI, dr, ds, bJ, dt, ag, bK, H, bL, bM, du, dv, bN int32
	var u, dw, dx, ah, dy, dz, dA, i, dB, ai, bO, j, aj, ak, bP, dC int32
	var bQ, dD, dE, dF, dG, dH, bR, bS, bT, dI, bU, dJ, dK, k, dL, bV int32
	var bW, bX, dM, dN, dO, al, dP, dQ, dR, bY, dS, bZ, dT, dU, dV, am int32
	var dW, b0, dX, b1, b2, dY, b3, b4, b5, b6, dZ, I, d0, d1, b7, an int32
	var d2, b8, d3, d4, v, b9, ao, ap, ca, d5, J, d6, d7, d8, cb, cc int32
	var d9, ea, cd, ce, eb, cf, ec, cg, ed, ee, ef, ch, w, f, ci, eg int32
	_, _, _, _, _, _, _, _, _ = cE, c1, dc, dj, dk, dl, d2, d9, ee
	cj = m.G0
	d = cj - 16
	m.G0 = d
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto B
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		f = y
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cn == 0 {
		goto l
	}
	ay = l0 + 88
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + 1
	if az == 4000 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto C
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cl, 16891482)
	a = m.M
	goto k
B:
	x = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(l+788)))
	at = 8192
	if uint32(as+at) < uint32(x) {
		ax = 0
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if ck != 0 {
		av = 1
		aw = as
		goto E
	}
	Fn4007(m, l)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l+788)))
	av = base.B2i32(uint32(x) <= uint32(au+at))
	aw = au
E:
	ax = av & base.B2i32(uint32(aw+-16384) <= uint32(x))
D:
	m.G0 = x
	if ax == 0 {
		goto k
	}
	goto j
a:
	ci = l0 + 88
	eg = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = eg + -1
	m.G0 = d + 16
	return f
l:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aW != cK {
		Q = aW
		goto F
	}
	cL = Fn64(m, l0)
	a = m.M
	if cL < 0 {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = cM
F:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cN+Q<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cO != 9 {
		aY = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	aY = aX
H:
	aZ = aY
I:
	if aZ == 0 {
		goto d
	}
	a0 = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + 1
	if a1 == 4000 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto J
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq != 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aG != cr {
		L = aG
		goto L
	}
	cs = Fn64(m, l0)
	a = m.M
	if cs < 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = ct
L:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(cu+L<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cv != 9 {
		aI = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aI = aH
N:
	aJ = aI
O:
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != cw {
		N = aK
		goto P
	}
	cx = Fn64(m, l0)
	a = m.M
	if cx < 0 {
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = cy
P:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cz+N<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cA != 10 {
		aM = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N + 1
	aM = aL
R:
	A = aM
S:
	if A == 0 {
		goto e
	}
	aN = 0
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aO = 16
	aP = *(*int32)(unsafe.Add(a, uint32(A+aO)))
	O = -5
	cD = m.G0
	P = cD - aO
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aN
	if aP == O {
		goto T
	}
	aQ = aP + 1
U:
	cE = Fn89(m, l0, cB, cC, aQ, O, -5, 16778065, aN)
	a = m.M
	m.G0 = P + 16
	aR = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if aS == aR {
		aT = aR
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = cG
V:
	if aT == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K
	aU = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH + -1
	f = y
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cp, 16891482)
	a = m.M
	goto o
C:
	z = m.G0
	aA = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aB = 8192
	if uint32(aA+aB) < uint32(z) {
		aF = 0
		goto W
	}
	co = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if co != 0 {
		aD = 1
		aE = aA
		goto X
	}
	Fn4007(m, n)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aD = base.B2i32(uint32(z) <= uint32(aC+aB))
	aE = aC
X:
	aF = aD & base.B2i32(uint32(aE+-16384) <= uint32(z))
W:
	m.G0 = z
	if aF == 0 {
		goto o
	}
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K
	aV = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + -1
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		f = y
		goto a
	}
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = 0
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto S
T:
	aQ = O
	goto U
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K
	f = y
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto I
p:
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cR != 0 {
		w = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S == 4000 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto Y
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cQ, 16891482)
	a = m.M
	goto p
J:
	B = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(o+788)))
	a3 = 8192
	if uint32(a2+a3) < uint32(B) {
		a7 = 0
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if cP != 0 {
		a5 = 1
		a6 = a2
		goto aa
	}
	Fn4007(m, o)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o+788)))
	a5 = base.B2i32(uint32(B) <= uint32(a4+a3))
	a6 = a4
aa:
	a7 = a5 & base.B2i32(uint32(a6+-16384) <= uint32(B))
Z:
	m.G0 = B
	if a7 == 0 {
		goto p
	}
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(R))) = w + -1
	goto d
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU == 0 {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	w = cV + -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cT, 16891482)
	a = m.M
	goto r
Y:
	C = m.G0
	a8 = *(*int32)(unsafe.Add(a, uint32(p+788)))
	a9 = 8192
	if uint32(a8+a9) < uint32(C) {
		bd = 0
		goto ac
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if cS != 0 {
		bb = 1
		bc = a8
		goto ad
	}
	Fn4007(m, p)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(p+788)))
	bb = base.B2i32(uint32(C) <= uint32(ba+a9))
	bc = ba
ad:
	bd = bb & base.B2i32(uint32(bc+-16384) <= uint32(C))
ac:
	m.G0 = C
	if bd == 0 {
		goto r
	}
	goto q
ab:
	T = Fn356(m, l0)
	a = m.M
	be = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(be)))
	if T == 0 {
		ch = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = U + 1
	if U == 4000 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto ae
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	w = ch + -1
	goto b
u:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY != 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = Fn2579(m, 4)
	a = m.M
	if V != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = Fn1228(m, c0)
	a = m.M
c:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ch = ef + -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cX, 16891482)
	a = m.M
	goto u
ae:
	D = m.G0
	bf = *(*int32)(unsafe.Add(a, uint32(q+788)))
	bg = 8192
	if uint32(bf+bg) < uint32(D) {
		bk = 0
		goto ag
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if cW != 0 {
		bi = 1
		bj = bf
		goto ah
	}
	Fn4007(m, q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(q+788)))
	bi = base.B2i32(uint32(D) <= uint32(bh+bg))
	bj = bh
ah:
	bk = bi & base.B2i32(uint32(bj+-16384) <= uint32(D))
ag:
	m.G0 = D
	if bk == 0 {
		goto u
	}
	goto t
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c2 != 0 {
		goto c
	}
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	if bm != c3 {
		W = bm
		goto ai
	}
	c4 = Fn64(m, l0)
	a = m.M
	if c4 < 0 {
		goto aj
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = c5
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(c6+W<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if c7 != bl {
		bo = 0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bo = bn
ak:
	bp = bo
al:
	if bp == 0 {
		goto v
	}
	bq = Fn356(m, l0)
	a = m.M
	if bq == 0 {
		goto v
	}
	X = 0
	br = 1
	r = V
	bs = bq
	Y = X
	Z = X
	s = br
	aa = X
	ab = br
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c8 == 0 {
		goto w
	}
	bt = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(c9+88)))
	if bu == bt {
		bv = bt
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bv = da
an:
	if bv == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, r)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	di = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto ao
	}
	dj = Fn4493(m)
	a = m.M
	c = 0
g:
	if c == 0 {
		goto ap
	}
	if b < 1 {
		goto x
	}
	bF = b & 3
	if uint32(b) < 4 {
		bK = 0
		goto aq
	}
	bG = 0
	e = bG
	bH = bG
ar:
	E = 4
	F = c + E
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = g + e
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(dm+e))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	dp = *(*int32)(unsafe.Add(a, uint32(G+E)))
	*(*int32)(unsafe.Add(a, uint32(do+e+E))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	bI = 8
	dr = *(*int32)(unsafe.Add(a, uint32(G+bI)))
	*(*int32)(unsafe.Add(a, uint32(dq+e+bI))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	bJ = 12
	dt = *(*int32)(unsafe.Add(a, uint32(G+bJ)))
	*(*int32)(unsafe.Add(a, uint32(ds+e+bJ))) = dt
	ag = bH + E
	if b&2147483644 != ag {
		e = e + 16
		bH = ag
		goto ar
	}
	if bF == 0 {
		goto x
	}
	bK = ag
aq:
	H = bK << 2
	bL = bF
as:
	bM = 4
	du = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	dv = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(du+H))) = dv
	bN = bL + -1
	if bN != 0 {
		H = H + bM
		bL = bN
		goto as
	}
x:
	Fn2582(m, g)
	a = m.M
	u = l0 + 88
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dw + -1
	if c != 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ah = Fn3888(m, 1, dx)
	a = m.M
	if ah != 0 {
		goto au
	}
	k = 0
h:
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	bV = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if k == 0 {
		w = bV
		goto b
	}
	bW = 12
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+bW)))
	if bX != dM {
		al = bX
		goto av
	}
	dN = Fn64(m, l0)
	a = m.M
	if dN < 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = dO
av:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+al<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR != bW {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
y:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dS != 0 {
		w = bY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bY + -1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bZ != dT {
		am = bZ
		goto ax
	}
	dU = Fn64(m, l0)
	a = m.M
	if dU < 0 {
		goto ay
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = dV
ax:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW+am<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if dX != 10 {
		b1 = 0
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am + 1
	b1 = b0
az:
	b2 = b1
aA:
	if b2 == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 11 < dY {
		goto aB
	}
	b3 = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 16892989
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = 16842889
	dZ = m.G0
	I = dZ - 16
	m.G0 = I
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if d0 == b4 {
		goto aC
	}
	d1 = Fn4469(m)
	a = m.M
	if d1 != 0 {
		goto z
	}
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	an = 0
	d2 = Fn89(m, l0, b5, an, an, an, -1, b6, d)
	a = m.M
z:
	m.G0 = I + 16
	cd = b4
aE:
	ce = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*int32)(unsafe.Add(a, uint32(eb+88)))
	if cf == ce {
		cg = ce
		goto aF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	cg = ec
aF:
	if cg == 0 {
		f = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto a
v:
	b = 0
	g = V
	ad = cZ
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = 0
	goto al
w:
	if s+-1 == ab {
		goto aG
	}
	t = r
	bx = ab
aH:
	*(*int32)(unsafe.Add(a, uint32(t+aa))) = bs
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = 12
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+bz)))
	if bA != dd {
		ac = bA
		goto aI
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aJ
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = df
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(dg+ac<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dh != bz {
		bC = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	bC = bB
aK:
	bD = bC
aL:
	if bD == 0 {
		b = s
		g = t
		ad = by
		goto f
	}
	bE = Fn356(m, l0)
	a = m.M
	if bE == 0 {
		b = s
		g = t
		ad = by
		goto f
	}
	r = t
	bs = bE
	Y = Y + 2
	Z = Z + 8
	s = s + 1
	aa = aa + 4
	ab = bx
	goto am
aG:
	bw = Fn2581(m, r, Z)
	a = m.M
	if bw != 0 {
		t = bw
		bx = Y
		goto aH
	}
	Fn2582(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1228(m, db)
	a = m.M
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto aL
ap:
	Fn2582(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = Fn1228(m, ed)
	a = m.M
	goto c
ao:
	if b != 0 {
		goto aM
	}
	ae = 0
aN:
	if !(uint32(ae) < 4294967284) {
		dk = Fn4493(m)
		a = m.M
		c = 0
		goto g
	}
	af = ae + 12
	h = Fn5197(m, di, af)
	a = m.M
	if h != 0 {
		goto aO
	}
	dl = Fn4493(m)
	a = m.M
	c = 0
	goto g
aM:
	ae = b<<2 + -4
	goto aN
aO:
	if af == 0 {
		goto aP
	}
	base.MemoryFill(m, h, int32(0), af)
aP:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	c = h
	goto g
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3888(m, dz+1, dA)
	a = m.M
	if i != 0 {
		goto aQ
	}
	k = 0
	goto h
au:
	dy = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = T
	k = ah
	goto h
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = T
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai < 2 {
		goto A
	}
	if ai == 2 {
		bS = 1
		goto aR
	}
	bO = ai + -1
	j = 4
	aj = 0
aS:
	ak = 4
	bP = i + ak
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = c + ak
	dD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(dC+j))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bP)))
	dG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+j)))
	*(*int32)(unsafe.Add(a, uint32(dF+j+ak))) = dH
	bR = aj + 2
	if bO&-2 != bR {
		j = j + 8
		aj = bR
		goto aS
	}
	if bO&1 == 0 {
		goto A
	}
	bS = aj + 3
aR:
	bT = 4
	dI = *(*int32)(unsafe.Add(a, uint32(i+bT)))
	bU = bS << 2
	dJ = *(*int32)(unsafe.Add(a, uint32(c+bT)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+bU+-4)))
	*(*int32)(unsafe.Add(a, uint32(dI+bU))) = dK
A:
	k = i
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto y
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = 0
	goto aA
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ea == 0 {
		f = k
		goto a
	}
	cd = k
	goto aE
aD:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if b8 != 0 {
		v = b8
		goto aT
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+(b7+-1)<<2)))
	v = d4
aT:
	b9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if b9 != -1 {
		goto aU
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != ca {
		goto aV
	}
	J = 0
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	d7 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	d8 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	cb = d6 + 1
	if cb != 0 {
		goto aW
	}
	cc = -1
aX:
	d9 = Fn89(m, l0, b5, d7, J, d8, cc, b6, d)
	a = m.M
	goto z
aU:
	J = b9 + 1
	goto i
aV:
	if ca == 0 {
		J = ap - 0
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ao+2708)))
	J = ap - d5
	goto i
aW:
	cc = cb
	goto aX
}
func Fn286(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, ai, q, C, aj, ak, bJ, al, am, an, ao, bK, bL, bM, ap, aq int32
	var Q, r, D, ar, as, bN, at, au, av, aw, bO, bP, bQ, ax, bR, bS int32
	var bT, R, bU, ay, bV, az, s, aA, S, t, E, aB, aC, bW, aD, aE int32
	var aF, aG, bX, bY, bZ, b0, aH, b1, b2, b3, F, b4, T, j, U, c int32
	var aI, b, V, W, u, aJ, v, G, aK, aL, b5, aM, aN, aO, aP, b6 int32
	var b7, b8, aQ, b9, aR, ca, cb, cc, X, cd, aS, ce, aT, f, w, cf int32
	var aU, k, aV, cg, ch, aW, aX, ci, cj, ck, cl, cm, cn, x, y, co int32
	var aY, cp, aZ, cq, a0, a1, cr, a2, cs, ct, cu, cv, Y, cw, Z, l int32
	var cx, g, a3, h, a4, H, I, cy, J, cz, cA, cB, cC, a5, cD, cE int32
	var a6, cF, aa, a7, K, a8, a9, cG, cH, ba, ab, cI, bb, cJ, cK, cL int32
	var ac, cM, bc, cN, bd, z, cO, cP, cQ, cR, ad, be, cS, cT, bf, cU int32
	var cV, cW, cX, A, cY, cZ, bg, c0, bh, c1, bi, c2, c3, bj, bk, bl int32
	var ae, bm, bn, c4, c5, c6, c7, c8, d, bo, L, c9, B, N, bp, bq int32
	var da, br, bs, bt, bu, db, dc, bv, dd, de, df, af, dg, bw, dh, bx int32
	var e, O, di, by, n, dj, dk, dl, bz, bA, dm, bB, bC, dn, do, bD int32
	var dp, dq, dr, ds, P, i, dt, du, bE, dv, bF, dw, bG, dx, dy, bH int32
	var bI, ag, o, p int32
	_, _, _, _, _, _, _ = b2, cv, cw, cx, cQ, c6, dj
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto A
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto B
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ag = bM
k:
	o = ag
	p = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = o + -1
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bK, 16891482)
	a = m.M
	goto j
A:
	C = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(C) {
		ao = 0
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bJ != 0 {
		am = 1
		an = aj
		goto D
	}
	Fn4007(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q+788)))
	am = base.B2i32(uint32(C) <= uint32(al+ak))
	an = al
D:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(C))
C:
	m.G0 = C
	if ao == 0 {
		goto j
	}
	goto i
B:
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq == 4000 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP == 0 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = bQ
a:
	bo = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bo
	L = bo
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c9 != 0 {
		o = L
		p = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = L + 1
	if L == 4000 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto H
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bO, 16891482)
	a = m.M
	goto m
E:
	D = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(r+788)))
	as = 8192
	if uint32(ar+as) < uint32(D) {
		aw = 0
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if bN != 0 {
		au = 1
		av = ar
		goto J
	}
	Fn4007(m, r)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r+788)))
	au = base.B2i32(uint32(D) <= uint32(at+as))
	av = at
J:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(D))
I:
	m.G0 = D
	if aw == 0 {
		goto m
	}
	goto l
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bR {
		R = ax
		goto K
	}
	bS = Fn64(m, l0)
	a = m.M
	if bS < 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = bT
K:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bU+R<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bV != 59 {
		az = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
	az = ay
M:
	s = az
N:
	aA = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	if s == 0 {
		d = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = S + 1
	if S == 4000 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto O
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto N
p:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = bZ + -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bX, 16891482)
	a = m.M
	goto p
O:
	E = m.G0
	aB = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aC = 8192
	if uint32(aB+aC) < uint32(E) {
		aG = 0
		goto Q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if bW != 0 {
		aE = 1
		aF = aB
		goto R
	}
	Fn4007(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aE = base.B2i32(uint32(E) <= uint32(aD+aC))
	aF = aD
R:
	aG = aE & base.B2i32(uint32(aF+-16384) <= uint32(E))
Q:
	m.G0 = E
	if aG == 0 {
		goto p
	}
	goto o
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = Fn2579(m, 4)
	a = m.M
	if aH == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		b1 = *(*int32)(unsafe.Add(a, _consts[0]))
		b2 = Fn1228(m, b1)
		a = m.M
		b3 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		d = b3 + -1
		goto a
	}
	F = l0 + 60
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b4 != 0 {
		goto S
	}
	T = 0
	j = l0 + 88
	U = l0 + 8
	c = aH
	aI = b0
	b = T
	V = T
	W = T
	u = 1
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	if aJ == 4000 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto U
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = c8 + -1
	goto a
V:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = Fn1228(m, c5)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = c7 + -1
	goto a
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b7 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = Fn296(m, l0)
	a = m.M
	if aQ != 0 {
		a2 = aQ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b9 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aR != ca {
		X = aR
		goto W
	}
	cb = Fn64(m, l0)
	a = m.M
	if cb < 0 {
		goto X
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = cc
W:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cd+X<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ce != 60 {
		aT = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	aT = aS
Y:
	f = aT
Z:
	if f == 0 {
		goto e
	}
	w = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aU = Fn793(m, cf)
	a = m.M
	if aU == w {
		x = w
		goto c
	}
	k = Fn3310(m, aU)
	a = m.M
	if k == 0 {
		x = w
		goto c
	}
	aV = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = Fn5198(m, cg, k)
	a = m.M
	if -1 < ch {
		goto aa
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		x = w
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		x = w
		goto c
	}
	Fn2323(m, k)
	a = m.M
	y = 0
ab:
	if y == 0 {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if co == 0 {
		a2 = y
		goto s
	}
ac:
	aY = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if aZ == aY {
		a0 = aY
		goto ad
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = cq
ad:
	if a0 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	a1 = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cr + -1
af:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI
	cu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto ag
	}
	cv = Fn4493(m)
	a = m.M
	g = 0
f:
	if g == 0 {
		goto ah
	}
	if b < 1 {
		goto t
	}
	if uint32(b) < 4 {
		a7 = 0
		goto ai
	}
	a3 = 0
	h = a3
	a4 = a3
aj:
	H = 4
	I = g + H
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	J = c + h
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(cy+h))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(J+H)))
	*(*int32)(unsafe.Add(a, uint32(cA+h+H))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = 8
	cD = *(*int32)(unsafe.Add(a, uint32(J+a5)))
	*(*int32)(unsafe.Add(a, uint32(cC+h+a5))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = 12
	cF = *(*int32)(unsafe.Add(a, uint32(J+a6)))
	*(*int32)(unsafe.Add(a, uint32(cE+h+a6))) = cF
	aa = a4 + H
	if b&2147483644 != aa {
		h = h + 16
		a4 = aa
		goto aj
	}
	if b&3 == 0 {
		goto t
	}
	a7 = aa
ai:
	K = a7 << 2
	a8 = W & 3
ak:
	a9 = 4
	cG = *(*int32)(unsafe.Add(a, uint32(g+a9)))
	cH = *(*int32)(unsafe.Add(a, uint32(c+K)))
	*(*int32)(unsafe.Add(a, uint32(cG+K))) = cH
	ba = a8 + -1
	if ba != 0 {
		K = K + a9
		a8 = ba
		goto ak
	}
t:
	Fn2582(m, c)
	a = m.M
	ab = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI + -1
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != cJ {
		ac = bb
		goto al
	}
	cK = Fn64(m, l0)
	a = m.M
	if cK < 0 {
		goto am
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(cM+ac<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cN != 61 {
		bd = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	bd = bc
an:
	z = bd
ao:
	if z != 0 {
		goto ap
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = cO
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, b6, 16891482)
	a = m.M
	goto r
U:
	G = m.G0
	aK = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aL = 8192
	if uint32(aK+aL) < uint32(G) {
		aP = 0
		goto aq
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if b5 != 0 {
		aN = 1
		aO = aK
		goto ar
	}
	Fn4007(m, v)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aN = base.B2i32(uint32(G) <= uint32(aM+aL))
	aO = aM
ar:
	aP = aN & base.B2i32(uint32(aO+-16384) <= uint32(G))
aq:
	m.G0 = G
	if aP == 0 {
		goto r
	}
	goto q
u:
	if b != u {
		ae = c
		bm = u
		goto as
	}
	bl = Fn2581(m, c, u<<3)
	a = m.M
	if bl == 0 {
		goto V
	}
	ae = bl
	bm = u << 1
as:
	*(*int32)(unsafe.Add(a, uint32(ae+V))) = bk
	bn = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	c = ae
	aI = c4
	b = b + bn
	V = V + 4
	W = W + bn
	u = bm
	goto T
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ct + -1
	if y != 0 {
		bk = y
		goto u
	}
	goto af
s:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + -1
	bk = a2
	goto u
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto Z
c:
	y = x
	goto ab
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cl = *(*int32)(unsafe.Add(a, uint32(f+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	cn = Fn3791(m, k, 0, ci, cj, ck, cl, cm)
	a = m.M
	x = cn
	goto c
ap:
	ad = 0
	be = Fn149(m, l0, s, g, z, ad)
	a = m.M
	if be == ad {
		A = ad
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cT = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bf = 20
	cU = *(*int32)(unsafe.Add(a, uint32(z+bf)))
	cV = *(*int32)(unsafe.Add(a, uint32(z+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	cX = Fn3789(m, be, cS, cT, cU, cV, cW)
	a = m.M
	A = cX
at:
	if A == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY != 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	o = cZ + -1
	p = A
	goto b
ah:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = Fn1228(m, cP)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = cR + -1
	goto a
ag:
	if b != 0 {
		goto au
	}
	Y = 0
av:
	if !(uint32(Y) < 4294967284) {
		cw = Fn4493(m)
		a = m.M
		g = 0
		goto f
	}
	Z = Y + 12
	l = Fn5197(m, cu, Z)
	a = m.M
	if l != 0 {
		goto aw
	}
	cx = Fn4493(m)
	a = m.M
	g = 0
	goto f
au:
	Y = b<<2 + -4
	goto av
aw:
	if Z == 0 {
		goto ax
	}
	base.MemoryFill(m, l, int32(0), Z)
ax:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	g = l
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto ao
v:
	bg = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bh == bg {
		bi = bg
		goto ay
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = c1
ay:
	if bi != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
		c2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		ag = c2 + -1
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bj = c3 + -1
	if A == 0 {
		L = bj
		goto G
	}
	o = bj
	p = A
	goto b
w:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dc != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != dd {
		af = bv
		goto az
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aA
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = df
az:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(dg+af<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dh != 3 {
		bx = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	bx = bw
aB:
	e = bx
aC:
	if e == 0 {
		goto g
	}
	O = 0
	di = *(*int32)(unsafe.Add(a, uint32(e+4)))
	by = Fn793(m, di)
	a = m.M
	if by == O {
		P = O
		goto d
	}
	n = Fn442(m, l0, e)
	a = m.M
	if n != 0 {
		goto aD
	}
	dj = Fn90(m, l0)
	a = m.M
	i = 0
h:
	if i == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dt != 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	o = du + -1
	p = i
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, db, 16891482)
	a = m.M
	goto w
H:
	N = m.G0
	bp = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bq = 8192
	if uint32(bp+bq) < uint32(N) {
		bu = 0
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if da != 0 {
		bs = 1
		bt = bp
		goto aF
	}
	Fn4007(m, B)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bs = base.B2i32(uint32(N) <= uint32(br+bq))
	bt = br
aF:
	bu = bs & base.B2i32(uint32(bt+-16384) <= uint32(N))
aE:
	m.G0 = N
	if bu == 0 {
		goto w
	}
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	ag = bI
	goto k
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bH = dy + -1
	if i != 0 {
		o = bH
		p = i
		goto b
	}
	bI = bH
	goto y
g:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bI = dx + -1
	goto y
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto aC
x:
	bE = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bF == bE {
		bG = bE
		goto aH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	bG = dw
aH:
	if bG == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	i = P
	goto h
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dl = Fn5198(m, dk, n)
	a = m.M
	if -1 < dl {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		P = O
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		P = O
		goto d
	}
	Fn2323(m, n)
	a = m.M
	i = 0
	goto h
aI:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dm != 117 {
		bC = 0
		goto z
	}
	bB = Fn75(m, l0, 16783728)
	a = m.M
	if bB != 0 {
		bC = bB
		goto z
	}
	i = 0
	goto h
z:
	dn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	do = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bD = 20
	dp = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	dq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	dr = *(*int32)(unsafe.Add(a, uint32(l0+bD)))
	ds = Fn3791(m, n, bC, dn, do, dp, dq, dr)
	a = m.M
	P = ds
	goto d
}
func Fn320(m *base.Module, l0 int32) {
	a := m.M
	var cG, f, aj, ak, n, s, al, am, cH, an, ao, ap, aq, cI, cJ, ar int32
	var h, as, at, cK, cL, cM, au, F, av, cN, aw, cO, cP, G, cQ, cR int32
	var cS, d, ax, cT, ay, cU, cV, cW, H, cX, az, cY, aA, aB, cZ, aC int32
	var c0, aD, c1, c2, c3, aE, aF, c4, I, aG, aH, aI, aJ, c5, aK, c6 int32
	var aL, c7, aM, c8, aN, aO, c9, da, t, db, u, dc, dd, de, df, aP int32
	var aQ, dg, dh, di, aR, J, aS, dj, dk, dl, K, dm, dn, do, aT, c int32
	var aU, dp, aV, aW, dq, dr, ds, L, dt, aX, du, aY, aZ, a0, a1, o int32
	var v, a2, a3, dv, a4, a5, a6, a7, dw, dx, dy, N, dz, a8, w, O int32
	var P, Q, R, a9, S, x, ba, y, bb, bc, bd, dA, be, p, e, bf int32
	var dB, dC, T, dD, U, i, dE, j, bg, dF, dG, bh, dH, bi, bj, g int32
	var bk, z, A, dI, B, dJ, dK, dL, dM, bl, dN, dO, bm, dP, V, bn int32
	var C, bo, bp, dQ, dR, bq, br, dS, bs, dT, dU, dV, W, dW, bt, dX int32
	var bu, bv, dY, bw, dZ, d0, bx, d1, by, d2, X, bz, bA, bB, bC, d3 int32
	var bD, d4, bE, d5, bF, d6, q, bG, d7, d8, d9, Y, ea, bH, eb, bI int32
	var bJ, ec, bK, ed, ee, bL, ef, bM, eg, Z, bN, bO, bP, bQ, eh, bR int32
	var ei, bS, ej, bT, ek, el, bU, bV, em, en, eo, aa, ep, bW, eq, bX int32
	var bY, er, D, k, es, et, eu, ev, ew, ex, ey, bZ, ez, b0, eA, b1 int32
	var eB, eC, b2, b3, eD, eE, r, eF, E, eG, eH, eI, eJ, b4, b5, b6 int32
	var eK, eL, b7, ab, b8, eM, eN, eO, ac, eP, eQ, eR, eS, eT, eU, ad int32
	var b9, eV, eW, eX, ae, eY, eZ, b, ca, e0, cb, e1, e2, e3, af, e4 int32
	var cc, e5, cd, ce, cf, e6, e7, cg, e8, ch, e9, ag, ci, cj, ck, cl int32
	var fa, cm, fb, cn, fc, co, fd, l, fe, cp, cq, ff, fg, fh, cr, cs int32
	var ct, fi, cu, ah, cv, fj, cw, fk, cx, fl, fm, fn, fo, ai, cy, cz int32
	var cA, cB, fp, cC, fq, cD, fr, cE, cF, fs int32
	_, _, _, _, _, _, _, _, _ = c5, dC, dD, dE, dG, d3, eh, fa, fp
	cG = m.G0
	f = cG - 32
	m.G0 = f
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	if ak == 4000 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		goto a
	}
	ar = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto E
	}
	cK = Fn5331(m)
	a = m.M
	cL = Fn4006(m, cK, 1)
	a = m.M
	if cL == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto e
	}
	au = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	av = Fn224(m, l0)
	a = m.M
	if av != 0 {
		d = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	cN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cN != 0 {
		goto e
	}
	aw = Fn225(m, l0)
	a = m.M
	if aw != 0 {
		d = aw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	cO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cO != 0 {
		goto e
	}
	cP = Fn70(m, l0, 7)
	a = m.M
	if cP == 0 {
		goto g
	}
	G = Fn354(m, l0)
	a = m.M
	if G == 0 {
		goto g
	}
	cQ = Fn70(m, l0, 8)
	a = m.M
	if cQ == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cR == 0 {
		d = G
		goto f
	}
	cS = Fn4469(m)
	a = m.M
	if cS == 0 {
		d = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	d = 0
f:
	ax = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cT + -1
	if d == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ay != cU {
		H = ay
		goto G
	}
	cV = Fn64(m, l0)
	a = m.M
	if cV < 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = cW
G:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(cX+H<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(az)))
	if cY != 11 {
		aA = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aA = az
I:
	aB = aA
J:
	if aB == 0 {
		goto h
	}
	cZ = Fn165(m, l0)
	a = m.M
	if cZ == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+32)))
	c0 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
	c3 = Fn142(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c3
	aE = 16
	aF = f + aE
	c4 = m.G0
	I = c4 - aE
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aF
	aG = -5
	if aD == aG {
		goto K
	}
	aH = aD + 1
L:
	aI = -5
	if aC == aI {
		goto M
	}
	aJ = aC + 1
N:
	c5 = Fn89(m, l0, c2, c1, aH, c0, aJ, 16926935, aF)
	a = m.M
	m.G0 = I + 16
	aK = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(c6+88)))
	if aL == aK {
		aM = aK
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = c7
O:
	if aM == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	cF = l0 + 88
	fs = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = fs + -1
	m.G0 = f + 32
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cI, 16891482)
	a = m.M
	goto q
D:
	s = m.G0
	al = *(*int32)(unsafe.Add(a, uint32(n+788)))
	am = 8192
	if uint32(al+am) < uint32(s) {
		aq = 0
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if cH != 0 {
		ao = 1
		ap = al
		goto Q
	}
	Fn4007(m, n)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ao = base.B2i32(uint32(s) <= uint32(an+am))
	ap = an
Q:
	aq = ao & base.B2i32(uint32(ap+-16384) <= uint32(s))
P:
	m.G0 = s
	if aq == 0 {
		goto q
	}
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c8 != 0 {
		goto a
	}
	aN = l0 + 88
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO + 1
	if aO == 4000 {
		goto R
	}
	c9 = Fn5331(m)
	a = m.M
	da = Fn4006(m, c9, 1)
	a = m.M
	if da == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	t = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if db != 0 {
		c = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != dc {
		goto r
	}
	dd = Fn64(m, l0)
	a = m.M
	if -1 < dd {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
s:
	c = 0
c:
	aU = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dp + -1
	if c == 0 {
		goto d
	}
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	if aW != dq {
		L = aW
		goto U
	}
	dr = Fn64(m, l0)
	a = m.M
	if dr < 0 {
		goto V
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = ds
U:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(dt+L<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(aX)))
	if du != aV {
		aY = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aY = aX
W:
	aZ = aY
X:
	if aZ == 0 {
		goto d
	}
	a0 = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + 1
	if a1 == 4000 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto Y
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = 0
	goto J
K:
	aH = aG
	goto L
M:
	aJ = aI
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d6 != 0 {
		goto a
	}
	q = Fn165(m, l0)
	a = m.M
	if q == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bG != d7 {
		Y = bG
		goto Z
	}
	d8 = Fn64(m, l0)
	a = m.M
	if d8 < 0 {
		goto aa
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = d9
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(ea+Y<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if eb != 11 {
		bI = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bI = bH
ab:
	bJ = bI
ac:
	if bJ == 0 {
		goto i
	}
	ec = Fn165(m, l0)
	a = m.M
	if ec == 0 {
		goto i
	}
	bK = 0
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	ee = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bL = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ef = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(q+32)))
	eg = m.G0
	Z = eg - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bK
	bN = -5
	if bL == bN {
		goto ad
	}
	bO = bL + 1
ae:
	bP = -5
	if bM == bP {
		goto af
	}
	bQ = bM + 1
ag:
	eh = Fn89(m, l0, ed, ee, bO, ef, bQ, 16856472, bK)
	a = m.M
	m.G0 = Z + 16
	bR = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if bS == bR {
		bT = bR
		goto ah
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bT = ej
ah:
	if bT == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
r:
	df = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(df+u<<2)))
	aQ = 16
	dg = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	dh = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	di = Fn70(m, l0, aQ)
	a = m.M
	if di == 0 {
		goto u
	}
	aR = Fn210(m, l0)
	a = m.M
	if aR == 0 {
		goto u
	}
	J = Fn76(m, l0)
	a = m.M
	if J == 0 {
		c = t
		goto c
	}
	aS = 20
	dj = *(*int32)(unsafe.Add(a, uint32(J+aS)))
	dk = *(*int32)(unsafe.Add(a, uint32(J+24)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	K = Fn3794(m, aR, 1, dh, dg, dj, dk, dl)
	a = m.M
	if K == 0 {
		goto ai
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dm == 0 {
		c = K
		goto c
	}
ai:
	dn = Fn4469(m)
	a = m.M
	if dn == 0 {
		c = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto s
T:
	de = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if de != 0 {
		c = t
		goto c
	}
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	do = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if do != 0 {
		c = t
		goto c
	}
	aT = Fn171(m, l0)
	a = m.M
	if aT != 0 {
		c = aT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto s
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto X
v:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dx != 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2579(m, 4)
	a = m.M
	if N == 0 {
		goto aj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dz != 0 {
		goto w
	}
	a8 = Fn256(m, l0)
	a = m.M
	if a8 != 0 {
		goto ak
	}
	p = N
	e = 0
	bf = dy
al:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bf
	dB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto am
	}
	dC = Fn4493(m)
	a = m.M
	j = 0
j:
	if j != 0 {
		goto an
	}
	bg = p
ao:
	Fn2582(m, bg)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = Fn1228(m, dF)
	a = m.M
w:
	bh = l0 + 88
	dH = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dH + -1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dw, 16891482)
	a = m.M
	goto v
Y:
	v = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(o+788)))
	a3 = 8192
	if uint32(a2+a3) < uint32(v) {
		a7 = 0
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if dv != 0 {
		a5 = 1
		a6 = a2
		goto aq
	}
	Fn4007(m, o)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o+788)))
	a5 = base.B2i32(uint32(v) <= uint32(a4+a3))
	a6 = a4
aq:
	a7 = a5 & base.B2i32(uint32(a6+-16384) <= uint32(v))
ap:
	m.G0 = v
	if a7 == 0 {
		goto v
	}
	goto t
an:
	if e < 1 {
		goto x
	}
	bi = e & 3
	if uint32(e) < 4 {
		bn = 0
		goto ar
	}
	bj = 0
	g = bj
	bk = bj
as:
	z = 4
	A = j + z
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	B = p + g
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(dI+g))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	dL = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(dK+g+z))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	bl = 8
	dN = *(*int32)(unsafe.Add(a, uint32(B+bl)))
	*(*int32)(unsafe.Add(a, uint32(dM+g+bl))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = 12
	dP = *(*int32)(unsafe.Add(a, uint32(B+bm)))
	*(*int32)(unsafe.Add(a, uint32(dO+g+bm))) = dP
	V = bk + z
	if e&2147483644 != V {
		g = g + 16
		bk = V
		goto as
	}
	if bi == 0 {
		goto x
	}
	bn = V
ar:
	C = bn << 2
	bo = bi
at:
	bp = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(j+bp)))
	dR = *(*int32)(unsafe.Add(a, uint32(p+C)))
	*(*int32)(unsafe.Add(a, uint32(dQ+C))) = dR
	bq = bo + -1
	if bq != 0 {
		C = C + bp
		bo = bq
		goto at
	}
x:
	Fn2582(m, p)
	a = m.M
	br = l0 + 88
	dS = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = dS + -1
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bs != dT {
		W = bs
		goto au
	}
	dU = Fn64(m, l0)
	a = m.M
	if dU < 0 {
		goto av
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = dV
au:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(dW+W<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dX != 11 {
		bu = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bu = bt
aw:
	bv = bu
ax:
	if bv == 0 {
		goto d
	}
	dY = Fn165(m, l0)
	a = m.M
	if dY == 0 {
		goto d
	}
	bw = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	d0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bx = *(*int32)(unsafe.Add(a, uint32(c+24)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	by = *(*int32)(unsafe.Add(a, uint32(c+32)))
	d2 = m.G0
	X = d2 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	bz = -5
	if bx == bz {
		goto ay
	}
	bA = bx + 1
az:
	bB = -5
	if by == bB {
		goto aA
	}
	bC = by + 1
aB:
	d3 = Fn89(m, l0, dZ, d0, bA, d1, bC, 16926980, bw)
	a = m.M
	m.G0 = X + 16
	bD = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bE == bD {
		bF = bD
		goto aC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = d5
aC:
	if bF == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ak:
	w = 0
	O = w
	P = w
	Q = w
	R = w
	a9 = a8
	S = 1
	x = N
aD:
	if O == S {
		goto aE
	}
	y = x
	bb = S
aF:
	*(*int32)(unsafe.Add(a, uint32(y+P))) = a9
	bc = 8
	bd = O + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l0+bc)))
	be = Fn256(m, l0)
	a = m.M
	if be != 0 {
		O = bd
		P = P + 4
		Q = Q + 2
		R = R + bc
		a9 = be
		S = bb
		x = y
		goto aD
	}
	p = y
	e = bd
	bf = dA
	goto al
aE:
	ba = Fn2581(m, x, R)
	a = m.M
	if ba == 0 {
		bg = x
		goto ao
	}
	y = ba
	bb = Q
	goto aF
am:
	if e != 0 {
		goto aG
	}
	T = 0
aH:
	if !(uint32(T) < 4294967284) {
		dD = Fn4493(m)
		a = m.M
		j = 0
		goto j
	}
	U = T + 12
	i = Fn5197(m, dB, U)
	a = m.M
	if i != 0 {
		goto aI
	}
	dE = Fn4493(m)
	a = m.M
	j = 0
	goto j
aG:
	T = e<<2 + -4
	goto aH
aI:
	if U == 0 {
		goto aJ
	}
	base.MemoryFill(m, i, int32(0), U)
aJ:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = i
	goto j
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = 0
	goto ax
ay:
	bA = bz
	goto az
aA:
	bC = bB
	goto aB
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ek = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ek != 0 {
		goto a
	}
	el = Fn355(m, l0)
	a = m.M
	if el == 0 {
		goto k
	}
	bU = Fn192(m, l0)
	a = m.M
	if bU == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	em = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bV != em {
		aa = bV
		goto aK
	}
	en = Fn64(m, l0)
	a = m.M
	if en < 0 {
		goto aL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = eo
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(ep+aa<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if eq != 22 {
		bX = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bX = bW
aM:
	bY = bX
aN:
	if bY == 0 {
		goto k
	}
	er = m.G0
	D = er - 16
	m.G0 = D
	k = Fn145(m, bU, 0)
	a = m.M
	if k != 0 {
		goto aO
	}
	es = Fn4469(m)
	a = m.M
	if es == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
y:
	m.G0 = D + 16
	bZ = 0
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(ez+88)))
	if b0 == bZ {
		b1 = bZ
		goto aP
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = eA
aP:
	if b1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = 0
	goto ac
ad:
	bO = bN
	goto ae
af:
	bQ = bP
	goto ag
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	eB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eB != 0 {
		goto a
	}
	eC = Fn355(m, l0)
	a = m.M
	if eC == 0 {
		goto l
	}
	b2 = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 + 1
	if b3 == 4000 {
		goto aQ
	}
	eD = Fn5331(m)
	a = m.M
	eE = Fn4006(m, eD, 1)
	a = m.M
	if eE == 0 {
		goto aR
	}
aQ:
	Fn95(m, l0)
	a = m.M
aR:
	r = 0
	eF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eF != 0 {
		b = r
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != eG {
		goto z
	}
	eH = Fn64(m, l0)
	a = m.M
	if -1 < eH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	b = 0
b:
	ca = l0 + 88
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e0 + -1
	if b == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cb != e1 {
		af = cb
		goto aT
	}
	e2 = Fn64(m, l0)
	a = m.M
	if e2 < 0 {
		goto aU
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = e3
aT:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(e4+af<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if e5 != 22 {
		cd = 0
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	cd = cc
aV:
	ce = cd
aW:
	if ce == 0 {
		goto l
	}
	cf = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[2]))
	e7 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+32)))
	e9 = m.G0
	ag = e9 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cf
	ci = -5
	if cg == ci {
		goto aX
	}
	cj = cg + 1
aY:
	ck = -5
	if ch == ck {
		goto aZ
	}
	cl = ch + 1
a0:
	fa = Fn89(m, l0, e6, e7, cj, e8, cl, 16902950, cf)
	a = m.M
	m.G0 = ag + 16
	cm = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(fb+88)))
	if cn == cm {
		co = cm
		goto a1
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	co = fc
a1:
	if co == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bY = 0
	goto aN
aO:
	et = *(*int32)(unsafe.Add(a, uint32(k+32)))
	eu = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ev = *(*int32)(unsafe.Add(a, uint32(k+24)))
	ew = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ex = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = Fn142(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = ey
	Fn198(m, l0, ex, ew, ev, eu, et, 16834110, D)
	a = m.M
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	fd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fd != 0 {
		goto a
	}
	l = Fn192(m, l0)
	a = m.M
	if l == 0 {
		goto n
	}
	fe = Fn319(m, l0)
	a = m.M
	if fe == 0 {
		goto n
	}
	cp = l0 + 88
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq + 1
	if cq == 4000 {
		goto a2
	}
	ff = Fn5331(m)
	a = m.M
	fg = Fn4006(m, ff, 1)
	a = m.M
	if fg == 0 {
		goto a3
	}
a2:
	Fn95(m, l0)
	a = m.M
a3:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fh != 0 {
		goto A
	}
	cr = l0 + 8
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = Fn297(m, l0)
	a = m.M
	if ct != 0 {
		ah = ct
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	fi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fi != 0 {
		goto A
	}
	cu = Fn192(m, l0)
	a = m.M
	if cu != 0 {
		ah = cu
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cs
A:
	ah = 0
B:
	cv = l0 + 88
	fj = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fj + -1
	if ah == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l+32)))
	fk = *(*int32)(unsafe.Add(a, uint32(l+28)))
	cx = *(*int32)(unsafe.Add(a, uint32(l+24)))
	fl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fm = *(*int32)(unsafe.Add(a, _consts[2]))
	fn = Fn142(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	fo = m.G0
	ai = fo - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = f
	cy = -5
	if cx == cy {
		goto a4
	}
	cz = cx + 1
a5:
	cA = -5
	if cw == cA {
		goto a6
	}
	cB = cw + 1
a7:
	fp = Fn89(m, l0, fm, fl, cz, fk, cB, 16790024, f)
	a = m.M
	m.G0 = ai + 16
	cC = 0
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int32)(unsafe.Add(a, uint32(fq+88)))
	if cD == cC {
		cE = cC
		goto a8
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	cE = fr
a8:
	if cE == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
z:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eJ+E<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	eK = Fn70(m, l0, 588)
	a = m.M
	if eK == 0 {
		goto o
	}
	eL = Fn70(m, l0, 650)
	a = m.M
	if eL == 0 {
		goto o
	}
	b7 = Fn165(m, l0)
	a = m.M
	if b7 == 0 {
		goto o
	}
	ab = Fn76(m, l0)
	a = m.M
	if ab == 0 {
		b = r
		goto b
	}
	b8 = 20
	eM = *(*int32)(unsafe.Add(a, uint32(ab+b8)))
	eN = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	eO = *(*int32)(unsafe.Add(a, uint32(l0+b8)))
	ac = Fn3784(m, b7, b6, b5, eM, eN, eO)
	a = m.M
	if ac == 0 {
		goto a9
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eP == 0 {
		b = ac
		goto b
	}
a9:
	eQ = Fn4469(m)
	a = m.M
	if eQ == 0 {
		b = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
aS:
	eI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eI != 0 {
		b = r
		goto b
	}
	goto z
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	eR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eR != 0 {
		b = r
		goto b
	}
	eS = Fn70(m, l0, 588)
	a = m.M
	if eS == 0 {
		goto C
	}
	eT = Fn192(m, l0)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eU != 0 {
		goto C
	}
	ad = Fn76(m, l0)
	a = m.M
	if ad == 0 {
		b = r
		goto b
	}
	b9 = 20
	eV = *(*int32)(unsafe.Add(a, uint32(ad+b9)))
	eW = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	eX = *(*int32)(unsafe.Add(a, uint32(l0+b9)))
	ae = Fn3783(m, eT, b6, b5, eV, eW, eX)
	a = m.M
	if ae == 0 {
		goto ba
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eY == 0 {
		b = ae
		goto b
	}
ba:
	eZ = Fn4469(m)
	a = m.M
	if eZ == 0 {
		b = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto m
aU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ce = 0
	goto aW
aX:
	cj = ci
	goto aY
aZ:
	cl = ck
	goto a0
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto a
a4:
	cz = cy
	goto a5
a6:
	cB = cA
	goto a7
}
func Fn341(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, s, ah, ai, k, t, aj, ak, cO, al, am, an, ao, cP, cQ, c int32
	var cR, ap, aq, l, u, ar, as, cS, at, au, av, aw, cT, cU, ax, v int32
	var cV, cW, cX, B, cY, ay, cZ, az, aA, aB, aC, n, w, aD, aE, c0 int32
	var aF, aG, aH, aI, c1, c2, aJ, C, c3, c4, c5, D, c6, aK, c7, aL int32
	var aM, aN, c8, c9, aO, aP, da, db, dc, E, dd, aQ, de, aR, F, aS int32
	var aT, o, x, aU, aV, df, aW, aX, aY, aZ, dg, dh, a0, G, di, dj int32
	var dk, H, dl, a1, dm, a2, I, dn, a3, do, dp, dq, J, dr, a4, ds int32
	var a5, K, a6, dt, a7, du, a8, y, dv, dw, p, a9, ba, dx, z, dy int32
	var dz, bb, L, dA, bc, dB, dC, q, bd, N, O, be, dD, A, dE, dF int32
	var dG, bf, bg, dH, bh, dI, bi, dJ, bj, bk, dK, dL, bl, dM, dN, dO int32
	var P, dP, bm, dQ, bn, bo, bp, bq, dR, dS, r, dT, Q, dU, dV, dW int32
	var dX, br, dY, dZ, bs, R, d0, S, bt, d1, d2, d3, T, d4, d5, b int32
	var bu, d6, bv, d7, d8, d9, U, ea, bw, eb, bx, h, by, ec, ed, bz int32
	var bA, ee, bB, ef, V, bC, bD, bE, bF, eg, bG, eh, bH, ei, bI, ej int32
	var bJ, ek, el, em, W, en, bK, eo, bL, bM, bN, bO, ep, eq, er, bP int32
	var bQ, bR, es, bS, X, bT, et, eu, bU, ev, ew, ex, Y, ey, bV, ez int32
	var bW, i, bX, bY, eA, eB, eC, bZ, b0, b1, eD, b2, Z, b3, eE, b4 int32
	var eF, eG, b5, b6, eH, b7, eI, aa, b8, b9, ca, cb, eJ, cc, eK, cd int32
	var eL, ce, cf, eM, cg, eN, eO, ch, eP, eQ, eR, ab, eS, ci, eT, cj int32
	var ck, cl, cm, eU, eV, eW, cn, co, ac, eX, eY, eZ, e0, ad, e1, e2 int32
	var e3, j, cp, e4, cq, e5, cr, e6, e7, e8, ae, e9, cs, fa, ct, cu int32
	var cv, cw, fb, fc, fd, af, fe, cx, ff, cy, cz, cA, fg, cB, ag, fh int32
	var d, fi, cC, fj, cD, fk, cE, fl, fm, fn, e, fo, cF, fp, cG, fq int32
	var cH, fr, fs, cI, ft, f, fu, cJ, fv, cK, fw, cL, g, cM, fx int32
	_, _, _, _ = dA, dH, eg, eJ
	cN = m.G0
	s = cN - 16
	m.G0 = s
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto H
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cQ != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cR == 0 {
		goto m
	}
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cP, 16891482)
	a = m.M
	goto l
H:
	t = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(t) {
		ao = 0
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if cO != 0 {
		am = 1
		an = aj
		goto K
	}
	Fn4007(m, k)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k+788)))
	am = base.B2i32(uint32(t) <= uint32(al+ak))
	an = al
K:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(t))
J:
	m.G0 = t
	if ao == 0 {
		goto l
	}
	goto k
c:
	cM = l0 + 88
	fx = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fx + -1
	m.G0 = s + 16
	return g
a:
	g = 0
	goto c
m:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ch != eP {
		ab = ch
		goto L
	}
	eQ = Fn64(m, l0)
	a = m.M
	if eQ < 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = eR
L:
	eS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(eS+ab<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eT != 16 {
		cj = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	cj = ci
N:
	ck = cj
O:
	if ck == 0 {
		goto o
	}
	cl = l0 + 88
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm + 1
	if cm == 4000 {
		goto P
	}
	eU = Fn5331(m)
	a = m.M
	eV = Fn4006(m, eU, 1)
	a = m.M
	if eV == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	eW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eW != 0 {
		goto e
	}
	cn = l0 + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ac = Fn372(m, l0)
	a = m.M
	if ac == 0 {
		goto p
	}
	eX = Fn70(m, l0, 12)
	a = m.M
	if eX == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eY == 0 {
		j = ac
		goto f
	}
	eZ = Fn4469(m)
	a = m.M
	if eZ == 0 {
		j = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	j = 0
f:
	cp = l0 + 88
	e4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = e4 + -1
	if j == 0 {
		goto o
	}
	cq = Fn332(m, l0)
	a = m.M
	if cq != 0 {
		goto R
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e5 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cr != e6 {
		ae = cr
		goto S
	}
	e7 = Fn64(m, l0)
	a = m.M
	if e7 < 0 {
		goto T
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = e8
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(e9+ae<<2)))
	fa = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fa != 16 {
		ct = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	ct = cs
U:
	cu = ct
V:
	if cu == 0 {
		goto q
	}
	cv = 12
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+cv)))
	if cw != fb {
		af = cw
		goto W
	}
	fc = Fn64(m, l0)
	a = m.M
	if fc < 0 {
		goto X
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = fd
W:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(fe+af<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ff != cv {
		cy = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	cy = cx
Y:
	cz = cy
Z:
	if cz == 0 {
		goto q
	}
	cA = Fn339(m, l0)
	a = m.M
	if cA != 0 {
		goto aa
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg != 0 {
		goto a
	}
	cB = Fn377(m, l0)
	a = m.M
	if cB == 0 {
		goto ab
	}
	ag = 0
	fh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn5197(m, fh, 12)
	a = m.M
	if d == ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ag
ac:
	if d == 0 {
		goto ad
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fi == 0 {
		g = d
		goto c
	}
ad:
	cC = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int32)(unsafe.Add(a, uint32(fj+88)))
	if cD == cC {
		cE = cC
		goto ae
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	cE = fk
ae:
	if cE == 0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		goto b
	}
	ax = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(ax)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != cV {
		B = v
		goto af
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto ag
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cX
af:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cY+B<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ != 16 {
		az = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	az = ay
ah:
	aA = az
ai:
	if aA == 0 {
		goto s
	}
	aB = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	if aC == 4000 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto aj
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cT, 16891482)
	a = m.M
	goto r
I:
	u = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(l+788)))
	as = 8192
	if uint32(ar+as) < uint32(u) {
		aw = 0
		goto ak
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if cS != 0 {
		au = 1
		av = ar
		goto al
	}
	Fn4007(m, l)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l+788)))
	au = base.B2i32(uint32(u) <= uint32(at+as))
	av = at
al:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(u))
ak:
	m.G0 = u
	if aw == 0 {
		goto r
	}
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	eO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eO != 0 {
		goto a
	}
	goto m
b:
	cg = l0 + 88
	eN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eN + -1
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cf = l0 + 88
	eM = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = eM + -1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(ax))) = v
	dL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dL != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bl != dM {
		P = bl
		goto am
	}
	dN = Fn64(m, l0)
	a = m.M
	if dN < 0 {
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = dO
am:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(dP+P<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dQ != 16 {
		bn = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	bn = bm
ao:
	bo = bn
ap:
	if bo == 0 {
		goto i
	}
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto aq
	}
	dR = Fn5331(m)
	a = m.M
	dS = Fn4006(m, dR, 1)
	a = m.M
	if dS == 0 {
		goto ar
	}
aq:
	Fn95(m, l0)
	a = m.M
ar:
	r = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dT != 0 {
		b = r
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != dU {
		goto v
	}
	dV = Fn64(m, l0)
	a = m.M
	if -1 < dV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = r
d:
	bu = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = d6 + -1
	if b == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != d7 {
		U = bv
		goto at
	}
	d8 = Fn64(m, l0)
	a = m.M
	if d8 < 0 {
		goto au
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = d9
at:
	ea = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(ea+U<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if eb != 22 {
		bx = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bx = bw
av:
	h = bx
aw:
	if h == 0 {
		goto i
	}
	by = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	ed = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bz = 16
	bA = *(*int32)(unsafe.Add(a, uint32(h+bz)))
	ee = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ef = m.G0
	V = ef - bz
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = by
	bC = -5
	if bA == bC {
		goto ax
	}
	bD = bA + 1
ay:
	bE = -5
	if bB == bE {
		goto az
	}
	bF = bB + 1
aA:
	eg = Fn89(m, l0, ec, ed, bD, ee, bF, 16887664, by)
	a = m.M
	m.G0 = V + 16
	bG = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(eh+88)))
	if bH == bG {
		bI = bG
		goto aB
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = ei
aB:
	if bI != 0 {
		goto h
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = 0
	goto ai
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c2 != 0 {
		goto g
	}
	aJ = l0 + 8
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != c3 {
		D = C
		goto aC
	}
	c4 = Fn64(m, l0)
	a = m.M
	if c4 < 0 {
		goto aD
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = c5
aC:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(c6+D<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if c7 != 11 {
		aL = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aL = aK
aE:
	aM = aL
aF:
	if aM == 0 {
		goto aG
	}
	aN = l0 + 88
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8 + -1
aH:
	p = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = 17003150
	dx = m.G0
	z = dx - 16
	m.G0 = z
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy == p {
		goto aI
	}
	dz = Fn4469(m)
	a = m.M
	if dz != 0 {
		goto x
	}
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	L = 0
	dA = Fn89(m, l0, a9, L, L, L, -1, ba, p)
	a = m.M
x:
	m.G0 = z + 16
	bh = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bi == bh {
		bj = bh
		goto aK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = dJ
aK:
	if bj != 0 {
		goto h
	}
	bk = l0 + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dK + -1
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, c1, 16891482)
	a = m.M
	goto w
aj:
	w = m.G0
	aD = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aE = 8192
	if uint32(aD+aE) < uint32(w) {
		aI = 0
		goto aL
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if c0 != 0 {
		aG = 1
		aH = aD
		goto aM
	}
	Fn4007(m, n)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aG = base.B2i32(uint32(w) <= uint32(aF+aE))
	aH = aF
aM:
	aI = aG & base.B2i32(uint32(aH+-16384) <= uint32(w))
aL:
	m.G0 = w
	if aI == 0 {
		goto w
	}
	goto t
y:
	y = l0 + 88
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dw + -1
	goto aH
g:
	a7 = l0 + 88
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = du + -1
	goto s
aG:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c9 != 0 {
		goto g
	}
	aO = 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	if aP != da {
		E = aP
		goto aN
	}
	db = Fn64(m, l0)
	a = m.M
	if db < 0 {
		goto aO
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dc
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dd+E<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if de != aO {
		aR = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aR = aQ
aP:
	F = aR
aQ:
	if F == 0 {
		goto g
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto z
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto aR
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = 0
	goto aF
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto aQ
A:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh != 0 {
		goto B
	}
	a0 = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	di = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != di {
		H = G
		goto aS
	}
	dj = Fn64(m, l0)
	a = m.M
	if dj < 0 {
		goto aT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = dk
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dl+H<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dm != 11 {
		a2 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	a2 = a1
aU:
	I = a2
aV:
	if I != 0 {
		a8 = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	dn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dn != 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a3 != do {
		J = a3
		goto aW
	}
	dp = Fn64(m, l0)
	a = m.M
	if dp < 0 {
		goto aX
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = dq
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(dr+J<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ds != 35 {
		a5 = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	a5 = a4
aY:
	K = a5
aZ:
	if K != 0 {
		a8 = K
		goto y
	}
B:
	a6 = l0 + 88
	dt = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt + -1
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dg, 16891482)
	a = m.M
	goto A
aR:
	x = m.G0
	aU = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aV = 8192
	if uint32(aU+aV) < uint32(x) {
		aZ = 0
		goto a0
	}
	df = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if df != 0 {
		aX = 1
		aY = aU
		goto a1
	}
	Fn4007(m, o)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aX = base.B2i32(uint32(x) <= uint32(aW+aV))
	aY = aW
a1:
	aZ = aX & base.B2i32(uint32(aY+-16384) <= uint32(x))
a0:
	m.G0 = x
	if aZ == 0 {
		goto A
	}
	goto z
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto aZ
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bc != 0 {
		q = bc
		goto a2
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+(bb+-1)<<2)))
	q = dC
a2:
	bd = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if bd != -1 {
		goto a3
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != be {
		goto a4
	}
	A = 0
j:
	dE = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	dF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dG = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bf = dE + 1
	if bf != 0 {
		goto a5
	}
	bg = -1
a6:
	dH = Fn89(m, l0, a9, dF, A, dG, bg, ba, p)
	a = m.M
	goto x
a3:
	A = bd + 1
	goto j
a4:
	if be == 0 {
		A = O - 0
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(N+2708)))
	A = O - dD
	goto j
a5:
	bg = bf
	goto a6
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	ej = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ej != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != ek {
		W = bJ
		goto a7
	}
	el = Fn64(m, l0)
	a = m.M
	if el < 0 {
		goto a8
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = em
a7:
	en = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(en+W<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if eo != 16 {
		bL = 0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bL = bK
a9:
	bM = bL
ba:
	if bM == 0 {
		goto b
	}
	bN = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO + 1
	if bO == 4000 {
		goto bb
	}
	ep = Fn5331(m)
	a = m.M
	eq = Fn4006(m, ep, 1)
	a = m.M
	if eq == 0 {
		goto bc
	}
bb:
	Fn95(m, l0)
	a = m.M
bc:
	er = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if er != 0 {
		goto C
	}
	bP = l0 + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn336(m, l0)
	a = m.M
	if bR != 0 {
		X = bR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	es = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if es != 0 {
		goto C
	}
	bS = Fn70(m, l0, 12)
	a = m.M
	if bS != 0 {
		X = bS
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bQ
C:
	X = 0
D:
	bT = l0 + 88
	et = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = et + -1
	if X == 0 {
		goto b
	}
	eu = Fn332(m, l0)
	a = m.M
	if eu == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bU != ev {
		Y = bU
		goto bd
	}
	ew = Fn64(m, l0)
	a = m.M
	if ew < 0 {
		goto be
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = ex
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(ey+Y<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ez != 16 {
		bW = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bW = bV
bf:
	i = bW
bg:
	if i == 0 {
		goto b
	}
	bX = l0 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY + 1
	if bY == 4000 {
		goto bh
	}
	eA = Fn5331(m)
	a = m.M
	eB = Fn4006(m, eA, 1)
	a = m.M
	if eB == 0 {
		goto bi
	}
bh:
	Fn95(m, l0)
	a = m.M
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eC != 0 {
		goto E
	}
	bZ = l0 + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn336(m, l0)
	a = m.M
	if b1 != 0 {
		Z = b1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	eD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eD != 0 {
		goto E
	}
	b2 = Fn70(m, l0, 12)
	a = m.M
	if b2 != 0 {
		Z = b2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b0
E:
	Z = 0
F:
	b3 = l0 + 88
	eE = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = eE + -1
	if Z == 0 {
		goto b
	}
	b4 = 0
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	eG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b5 = 16
	b6 = *(*int32)(unsafe.Add(a, uint32(i+b5)))
	eH = *(*int32)(unsafe.Add(a, uint32(i+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	eI = m.G0
	aa = eI - b5
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b4
	b8 = -5
	if b6 == b8 {
		goto bj
	}
	b9 = b6 + 1
bk:
	ca = -5
	if b7 == ca {
		goto bl
	}
	cb = b7 + 1
bm:
	eJ = Fn89(m, l0, eF, eG, b9, eH, cb, 16911804, b4)
	a = m.M
	m.G0 = aa + 16
	cc = 0
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*int32)(unsafe.Add(a, uint32(eK+88)))
	if cd == cc {
		ce = cc
		goto bn
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ce = eL
bn:
	if ce == 0 {
		goto b
	}
	goto h
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = 0
	goto ap
v:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(dX+Q<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(br+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(br+12)))
	bs = Fn74(m, l0)
	a = m.M
	if bs == 0 {
		goto bo
	}
	R = Fn76(m, l0)
	a = m.M
	if R == 0 {
		b = r
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	S = 0
	bt = 20
	d1 = *(*int32)(unsafe.Add(a, uint32(R+bt)))
	d2 = *(*int32)(unsafe.Add(a, uint32(R+24)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+bt)))
	T = Fn3802(m, d0, S, S, dZ, dY, d1, d2, d3)
	a = m.M
	if T == S {
		goto bp
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d4 == 0 {
		b = T
		goto d
	}
bp:
	d5 = Fn4469(m)
	a = m.M
	if d5 == 0 {
		b = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto d
as:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		b = r
		goto d
	}
	goto v
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	b = r
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto aw
ax:
	bD = bC
	goto ay
az:
	bF = bE
	goto aA
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = 0
	goto ba
be:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto bg
bj:
	b9 = b8
	goto bk
bl:
	cb = ca
	goto bm
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
aa:
	fr = Fn377(m, l0)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fs == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
R:
	fl = Fn377(m, l0)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fm == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ck = 0
	goto O
p:
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e0 != 0 {
		goto e
	}
	ad = Fn372(m, l0)
	a = m.M
	if ad == 0 {
		goto G
	}
	e1 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if e1 == 0 {
		goto G
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e2 == 0 {
		j = ad
		goto f
	}
	e3 = Fn4469(m)
	a = m.M
	if e3 == 0 {
		j = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = co
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = 0
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cz = 0
	goto Z
br:
	fn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, fn, 12)
	a = m.M
	if e == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e+8))) = fl
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cq
bs:
	if e == 0 {
		goto bt
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fo == 0 {
		g = e
		goto c
	}
bt:
	cF = 0
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*int32)(unsafe.Add(a, uint32(fp+88)))
	if cG == cF {
		cH = cF
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = fq
bu:
	if cH == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bq:
	cI = 0
	ft = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, ft, 12)
	a = m.M
	if f == cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(f+8))) = fr
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cA
bv:
	if f == 0 {
		goto bw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fu == 0 {
		g = f
		goto c
	}
bw:
	cJ = 0
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(fv+88)))
	if cK == cJ {
		cL = cJ
		goto bx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = fw
bx:
	if cL == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
}
func Fn356(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, c, ak, al, l, z, am, an, cE, ao, ap, aq, ar, cF, cG, as int32
	var cH, at, au, cI, cJ, cK, av, cL, cM, aw, n, cN, ax, cO, cP, ay int32
	var H, az, cQ, e, cR, cS, aA, cT, cU, aB, cV, cW, aC, I, aD, J int32
	var aE, cX, cY, cZ, K, c0, h, c1, c2, aF, aG, c3, c4, aH, c5, c6 int32
	var c7, c8, aI, o, c9, aJ, aK, p, A, aL, aM, da, aN, aO, aP, aQ int32
	var db, aR, aS, dc, aT, L, dd, de, df, N, dg, aU, dh, aV, aW, O int32
	var di, aX, dj, aY, dk, aZ, dl, a0, a1, dm, dn, a2, a3, do, a4, a5 int32
	var dp, q, a6, a7, dq, dr, ds, a8, dt, du, a9, dv, P, dw, ba, Q int32
	var dx, bb, dy, B, bc, dz, bd, be, R, dA, S, bf, T, bg, bh, r int32
	var bi, dB, bj, bk, dC, dD, dE, dF, dG, d, C, dH, bl, dI, bm, dJ int32
	var bn, bo, dK, s, dL, bp, bq, dM, dN, dO, br, bs, dP, dQ, U, bt int32
	var dR, dS, dT, bu, dU, bv, bw, dV, dW, dX, dY, V, bx, dZ, d0, d1 int32
	var by, d2, bz, bA, d3, bB, d4, d5, bC, bD, d6, bE, d7, bF, d8, d9 int32
	var ea, W, eb, bG, ec, bH, bI, bJ, ed, ee, ef, X, eg, i, eh, ei int32
	var bK, bL, ej, ek, bM, el, em, en, eo, bN, t, ep, u, bO, bP, eq int32
	var er, es, bQ, et, eu, bR, ev, Y, ew, bS, Z, ex, bT, ey, D, bU int32
	var ez, eA, bV, aa, eB, ab, bW, ac, bX, bY, v, bZ, eC, b0, b1, eD int32
	var eE, eF, eG, eH, f, E, eI, b2, eJ, b3, eK, b4, b5, eL, eM, b6 int32
	var eN, b7, eO, eP, eQ, ad, eR, b8, eS, b9, ca, cb, eT, eU, eV, ae int32
	var eW, j, eX, eY, cc, cd, eZ, e0, ce, e1, e2, e3, e4, cf, w, e5 int32
	var x, cg, ch, e6, e7, e8, ci, e9, fa, cj, fb, af, fc, ck, ag, fd int32
	var cl, fe, F, cm, ff, fg, cn, ah, fh, ai, co, aj, cp, cq, y, cr int32
	var fi, cs, ct, fj, fk, fl, fm, fn, g, G, fo, cu, fp, cv, fq, cw int32
	var cx, fr, fs, ft, k, cy, fu, cz, fv, cA, fw, cB, fx, fy, cC, fz int32
	var fA, b int32
	cD = m.G0
	c = cD - 16
	m.G0 = c
	ak = l0 + 88
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	if al == 4000 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto K
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cG == 0 {
		goto L
	}
	as = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + -1
	b = 0
a:
	m.G0 = c + 16
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cF, 16891482)
	a = m.M
	goto o
K:
	z = m.G0
	am = *(*int32)(unsafe.Add(a, uint32(l+788)))
	an = 8192
	if uint32(am+an) < uint32(z) {
		ar = 0
		goto M
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if cE != 0 {
		ap = 1
		aq = am
		goto N
	}
	Fn4007(m, l)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ap = base.B2i32(uint32(z) <= uint32(ao+an))
	aq = ao
N:
	ar = ap & base.B2i32(uint32(aq+-16384) <= uint32(z))
M:
	m.G0 = z
	if ar == 0 {
		goto o
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != cI {
		av = au
		goto O
	}
	cJ = Fn64(m, l0)
	a = m.M
	if cJ < 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = cK
O:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+av<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	if aw == 0 {
		goto p
	}
	n = aw
Q:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if cN != 1104 {
		goto R
	}
	ax = 8
	cO = *(*int32)(unsafe.Add(a, uint32(n+ax)))
	*(*int32)(unsafe.Add(a, uint32(l0+ax))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(c+at))) = cP
	H = 1
q:
	if H == 0 {
		goto S
	}
	az = l0 + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ + -1
T:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = fA
	goto a
S:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != cR {
		goto r
	}
	cS = Fn64(m, l0)
	a = m.M
	if -1 < cS {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cT + -1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = -1
	goto q
p:
	H = 0
	goto q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ay != 0 {
		n = ay
		goto Q
	}
	goto p
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		aB = l0 + 88
		cV = *(*int32)(unsafe.Add(a, uint32(aB)))
		*(*int32)(unsafe.Add(a, uint32(aB))) = cV + -1
		b = 0
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(cW+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	aD = 12
	J = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if aE != cX {
		K = aE
		goto U
	}
	cY = Fn64(m, l0)
	a = m.M
	if cY < 0 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = cZ
U:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(c0+K<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c1 != 1 {
		aI = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aF = Fn793(m, c2)
	a = m.M
	if aF != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
f:
	if o != 0 {
		goto X
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = c9
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	dL = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dL == 0 {
		bC = s
		goto Y
	}
	if s != 0 {
		goto t
	}
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto Z
	}
	dM = Fn5331(m)
	a = m.M
	dN = Fn4006(m, dM, 1)
	a = m.M
	if dN == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dO != 0 {
		goto c
	}
	br = l0 + 8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	dP = Fn70(m, l0, 16)
	a = m.M
	if dP == 0 {
		goto d
	}
	dQ = Fn74(m, l0)
	a = m.M
	if dQ == 0 {
		goto d
	}
	U = Fn70(m, l0, 11)
	a = m.M
	if U == 0 {
		goto d
	}
	bt = Fn165(m, l0)
	a = m.M
	if bt == 0 {
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	dS = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dT = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bu = -5
	dU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dU == 28 {
		goto ab
	}
	bv = 16901484
ac:
	bw = 0
	Fn198(m, l0, dR, dS, dT, bu, bu, bv, bw)
	a = m.M
	dV = Fn4469(m)
	a = m.M
	if dV == bw {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	bB = l0 + 88
	d4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bC = d5
Y:
	if bC == 0 {
		goto ad
	}
ae:
	bD = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = d6 + -1
	b = 0
	goto a
b:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, ft, 16)
	a = m.M
	if k != 0 {
		goto af
	}
ag:
	cC = l0 + 88
	fz = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz + -1
	goto T
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != d8 {
		W = bF
		goto ah
	}
	d9 = Fn64(m, l0)
	a = m.M
	if d9 < 0 {
		goto ai
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = ea
ah:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(eb+W<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ec != 16 {
		bH = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bH = bG
aj:
	bI = bH
ak:
	if bI == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != ed {
		X = bJ
		goto al
	}
	ee = Fn64(m, l0)
	a = m.M
	if ee < 0 {
		goto am
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = ef
al:
	eg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(eg+X<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if eh != 1 {
		bN = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	ei = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = Fn793(m, ei)
	a = m.M
	if bK != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
h:
	if t == 0 {
		goto u
	}
	ep = m.G0
	u = ep - 16
	m.G0 = u
	bO = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP + 1
	if bP == 4000 {
		goto ao
	}
	eq = Fn5331(m)
	a = m.M
	er = Fn4006(m, eq, 1)
	a = m.M
	if er == 0 {
		goto ap
	}
ao:
	Fn95(m, l0)
	a = m.M
ap:
	es = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if es != 0 {
		D = 0
		goto i
	}
	bQ = l0 + 8
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eu = Fn70(m, l0, 22)
	a = m.M
	if eu == 0 {
		goto w
	}
	bR = Fn269(m, l0)
	a = m.M
	if bR == 0 {
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < ev {
		Z = bR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = 16893040
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 13
	Y = 0
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	bS = Fn88(m, l0, ew, Y, 16842889, u)
	a = m.M
	if bS == Y {
		bT = Y
		goto ar
	}
	Z = bS
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex == 0 {
		D = Z
		goto i
	}
	bT = Z
ar:
	ey = Fn4469(m)
	a = m.M
	if ey == 0 {
		D = bT
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
as:
	D = 0
i:
	bU = l0 + 88
	ez = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ez + -1
	m.G0 = u + 16
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
au:
	b6 = l0 + 88
	eN = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = eN + -1
	b = 0
	goto a
t:
	bE = l0 + 88
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d7 + -1
	b = 0
	goto a
X:
	aJ = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK == 4000 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto av
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto f
s:
	o = aI
	goto f
W:
	aG = Fn75(m, l0, aF)
	a = m.M
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		o = 0
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aH = 20
	c5 = *(*int32)(unsafe.Add(a, uint32(h+aH)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	c8 = Fn3795(m, aG, 1, c3, c4, c5, c6, c7)
	a = m.M
	aI = c8
	goto s
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		goto aw
	}
	aS = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dc + -1
	s = aR
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, db, 16891482)
	a = m.M
	goto y
av:
	A = m.G0
	aL = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aM = 8192
	if uint32(aL+aM) < uint32(A) {
		aQ = 0
		goto ax
	}
	da = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if da != 0 {
		aO = 1
		aP = aL
		goto ay
	}
	Fn4007(m, p)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aO = base.B2i32(uint32(A) <= uint32(aN+aM))
	aP = aN
ay:
	aQ = aO & base.B2i32(uint32(aP+-16384) <= uint32(A))
ax:
	m.G0 = A
	if aQ == 0 {
		goto y
	}
	goto x
aw:
	aT = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != dd {
		N = L
		goto az
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aA
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = df
az:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(dg+N<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dh != 11 {
		aV = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N + 1
	aV = aU
aB:
	aW = aV
aC:
	if aW == 0 {
		goto z
	}
	O = Fn165(m, l0)
	a = m.M
	if O == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if di != 0 {
		goto aD
	}
	aX = l0 + 88
	dj = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = dj + -1
	a5 = O
aE:
	dp = m.G0
	q = dp - 16
	m.G0 = q
	a6 = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	if a7 == 4000 {
		goto aF
	}
	dq = Fn5331(m)
	a = m.M
	dr = Fn4006(m, dq, 1)
	a = m.M
	if dr == 0 {
		goto aG
	}
aF:
	Fn95(m, l0)
	a = m.M
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ds != 0 {
		B = 0
		goto j
	}
	a8 = l0 + 8
	dt = *(*int32)(unsafe.Add(a, uint32(a8)))
	du = Fn70(m, l0, 22)
	a = m.M
	if du == 0 {
		goto A
	}
	a9 = Fn165(m, l0)
	a = m.M
	if a9 == 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < dv {
		Q = a9
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = 16893040
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 13
	P = 0
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = Fn88(m, l0, dw, P, 16842889, q)
	a = m.M
	if ba == P {
		bb = P
		goto aI
	}
	Q = ba
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dx == 0 {
		B = Q
		goto j
	}
	bb = Q
aI:
	dy = Fn4469(m)
	a = m.M
	if dy == 0 {
		B = bb
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aJ:
	B = 0
j:
	bc = l0 + 88
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dz + -1
	m.G0 = q + 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		s = bd
		goto g
	}
	be = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < be {
		r = be
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + dA + -4
	bf = R
aK:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bg+-4) < 3 {
		goto aL
	}
	if bg != 0 {
		r = T
		goto B
	}
aL:
	bh = bf + -1
	if 0 < bh {
		S = S + -4
		bf = bh
		goto aK
	}
	r = T
B:
	if r != 0 {
		goto aM
	}
	bi = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dB + -1
	b = 0
	goto a
C:
	a3 = l0 + 88
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = do + -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		s = a4
		goto g
	}
	a5 = a2
	goto aE
aD:
	aY = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(dk+88)))
	if aZ == aY {
		a0 = aY
		goto aN
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = dl
aN:
	if a0 == 0 {
		a2 = O
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a1 = l0 + 88
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + -1
	dn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dn == 0 {
		goto ae
	}
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	a2 = 0
	goto C
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto aC
A:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dt
	goto aJ
aM:
	bj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bk = 20
	dC = *(*int32)(unsafe.Add(a, uint32(r+bk)))
	dD = *(*int32)(unsafe.Add(a, uint32(r+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	if bj != 0 {
		goto aO
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dG, 16848371)
	a = m.M
	C = dF
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C == 0 {
		goto aP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dH == 0 {
		goto b
	}
aP:
	bl = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bm == bl {
		bn = bl
		goto aQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = dJ
aQ:
	if bn == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = l0 + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dK + -1
	b = 0
	goto a
aO:
	d = Fn5197(m, dE, 32)
	a = m.M
	if d == 0 {
		C = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+28))) = dD
	*(*int32)(unsafe.Add(a, uint32(d+24))) = dC
	*(*int32)(unsafe.Add(a, uint32(d+20))) = I
	*(*int32)(unsafe.Add(a, uint32(d+16))) = J
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bj
	C = d
	goto D
d:
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		goto c
	}
	dX = Fn70(m, l0, 35)
	a = m.M
	if dX == 0 {
		goto e
	}
	dY = Fn74(m, l0)
	a = m.M
	if dY == 0 {
		goto e
	}
	V = Fn70(m, l0, 11)
	a = m.M
	if V == 0 {
		goto e
	}
	bx = Fn165(m, l0)
	a = m.M
	if bx == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	d0 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	d1 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	by = -5
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d2 == 28 {
		goto aR
	}
	bz = 16936961
aS:
	bA = 0
	Fn198(m, l0, dZ, d0, d1, by, by, bz, bA)
	a = m.M
	d3 = Fn4469(m)
	a = m.M
	if d3 == bA {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
ab:
	bv = 16901443
	goto ac
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bs
	goto c
aR:
	bz = 16936923
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 != eO {
		ad = b7
		goto aU
	}
	eP = Fn64(m, l0)
	a = m.M
	if eP < 0 {
		goto aV
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = eQ
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eR+ad<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eS != 35 {
		b9 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad + 1
	b9 = b8
aW:
	ca = b9
aX:
	if ca == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cb != eT {
		ae = cb
		goto aY
	}
	eU = Fn64(m, l0)
	a = m.M
	if eU < 0 {
		goto aZ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = eV
aY:
	eW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(eW+ae<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if eX != 1 {
		cf = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	eY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cc = Fn793(m, eY)
	a = m.M
	if cc != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
l:
	if w == 0 {
		goto k
	}
	e5 = m.G0
	x = e5 - 16
	m.G0 = x
	cg = l0 + 88
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch + 1
	if ch == 4000 {
		goto a1
	}
	e6 = Fn5331(m)
	a = m.M
	e7 = Fn4006(m, e6, 1)
	a = m.M
	if e7 == 0 {
		goto a2
	}
a1:
	Fn95(m, l0)
	a = m.M
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e8 != 0 {
		F = 0
		goto m
	}
	ci = l0 + 8
	e9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	fa = Fn70(m, l0, 22)
	a = m.M
	if fa == 0 {
		goto F
	}
	cj = Fn165(m, l0)
	a = m.M
	if cj == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < fb {
		ag = cj
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = 16893040
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 13
	af = 0
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	ck = Fn88(m, l0, fc, af, 16842889, x)
	a = m.M
	if ck == af {
		cl = af
		goto a4
	}
	ag = ck
a3:
	fd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fd == 0 {
		F = ag
		goto m
	}
	cl = ag
a4:
	fe = Fn4469(m)
	a = m.M
	if fe == 0 {
		F = cl
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a5:
	F = 0
m:
	cm = l0 + 88
	ff = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ff + -1
	m.G0 = x + 16
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg != 0 {
		goto k
	}
	cn = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah+-1 < cn {
		y = cn
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = ah<<2 + fh + -4
	co = ah
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cp+-4) < 3 {
		goto a7
	}
	if cp != 0 {
		y = aj
		goto G
	}
a7:
	cq = co + -1
	if 0 < cq {
		ai = ai + -4
		co = cq
		goto a6
	}
	y = aj
G:
	if y != 0 {
		goto a8
	}
	cr = l0 + 88
	fi = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = fi + -1
	b = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	eM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eM == 0 {
		goto aT
	}
	goto au
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto h
v:
	t = bN
	goto h
an:
	bL = Fn75(m, l0, bK)
	a = m.M
	if bL == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		t = 0
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ek = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bM = 20
	el = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	em = *(*int32)(unsafe.Add(a, uint32(i+24)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	eo = Fn3795(m, bL, 1, ej, ek, el, em, en)
	a = m.M
	bN = eo
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et
	goto as
at:
	bV = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa+-1 < bV {
		v = bV
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = aa<<2 + eB + -4
	bW = aa
a9:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bX+-4) < 3 {
		goto ba
	}
	if bX != 0 {
		v = ac
		goto H
	}
ba:
	bY = bW + -1
	if 0 < bY {
		ab = ab + -4
		bW = bY
		goto a9
	}
	v = ac
H:
	if v == 0 {
		bZ = l0 + 88
		eC = *(*int32)(unsafe.Add(a, uint32(bZ)))
		*(*int32)(unsafe.Add(a, uint32(bZ))) = eC + -1
		b = 0
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b1 = 20
	eD = *(*int32)(unsafe.Add(a, uint32(v+b1)))
	eE = *(*int32)(unsafe.Add(a, uint32(v+24)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+b1)))
	if b0 != 0 {
		goto bb
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eH, 16901353)
	a = m.M
	E = eG
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if E == 0 {
		goto bc
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eI == 0 {
		goto b
	}
bc:
	b2 = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if b3 == b2 {
		b4 = b2
		goto bd
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = eK
bd:
	if b4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = l0 + 88
	eL = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eL + -1
	b = 0
	goto a
bb:
	f = Fn5197(m, eF, 32)
	a = m.M
	if f == 0 {
		E = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = eE
	*(*int32)(unsafe.Add(a, uint32(f+24))) = eD
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+16))) = J
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b0
	E = f
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = 0
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto l
E:
	w = cf
	goto l
a0:
	cd = Fn75(m, l0, cc)
	a = m.M
	if cd == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ce = 20
	e1 = *(*int32)(unsafe.Add(a, uint32(j+ce)))
	e2 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+ce)))
	e4 = Fn3795(m, cd, 1, eZ, e0, e1, e2, e3)
	a = m.M
	cf = e4
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ci))) = e9
	goto a5
a8:
	cs = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ct = 20
	fj = *(*int32)(unsafe.Add(a, uint32(y+ct)))
	fk = *(*int32)(unsafe.Add(a, uint32(y+24)))
	fl = *(*int32)(unsafe.Add(a, uint32(l0+ct)))
	if cs != 0 {
		goto be
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fn, 16936839)
	a = m.M
	G = fm
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if G == 0 {
		goto bf
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fo == 0 {
		goto b
	}
bf:
	cu = 0
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(fp+88)))
	if cv == cu {
		cw = cu
		goto bg
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = fq
bg:
	if cw == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = l0 + 88
	fr = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fr + -1
	b = 0
	goto a
be:
	g = Fn5197(m, fl, 32)
	a = m.M
	if g == 0 {
		G = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*int32)(unsafe.Add(a, uint32(g+28))) = fk
	*(*int32)(unsafe.Add(a, uint32(g+24))) = fj
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F
	*(*int32)(unsafe.Add(a, uint32(g+4))) = cs
	G = g
	goto J
af:
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(k+cy))) = fs
	fu = *(*int32)(unsafe.Add(a, uint32(l0+cy)))
	cz = fu + e<<2
	fv = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 28
	fw = *(*int32)(unsafe.Add(a, uint32(fv+cA)))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fw
	*(*int32)(unsafe.Add(a, uint32(k))) = 1104
	cB = 8
	fx = *(*int32)(unsafe.Add(a, uint32(l0+cB)))
	*(*int32)(unsafe.Add(a, uint32(k+cB))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(fy+cA))) = k
	goto ag
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, g, as, y, bZ, at, au, Q, z, b0, av, A, B, b1, aw, ax int32
	var R, S, ay, T, b2, az, U, aA, f, C, aB, aC, aD, aE, V, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, W, X, Y, aM, aN, aO, aP, aQ int32
	var aR, aS, F, Z, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, aa, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ab, ac, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ad, ae, r, bk, bl, bm, bn, bo, bp, bq, af, br int32
	var bs, ag, bt, bu, bv, i, ah, cc, J, cd, ce, cf, bw, cg, bx, ai int32
	var by, bz, bA, bB, bC, bD, K, bE, aj, L, ch, ci, cj, ck, ak, al int32
	var bF, bG, bH, am, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, an, cr, bU, bV, bW, ao, ap, O, j, k, P, bX, cs, bY, aq int32
	ar = -1
	if l1 < l3 {
		b = ar
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = ar
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	S = l0
	ay = l1
	T = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b2 != R&255 {
		U = T
		goto h
	}
	az = T + 1
	if az != l4 {
		U = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	aq = P
w:
	if aq != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = R & 255
	bE = bD
	aj = bD
z:
	L = l0 + aj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ak = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	al = aj + 4
	if l1&-4 != al {
		bE = ak
		aj = al
		goto z
	}
	if bB == 0 {
		b = ak
		goto a
	}
	bF = ak
	bG = al
y:
	bH = bF
	am = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bJ = bH + base.B2i32(cl == R&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		am = am + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Y = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	V = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	W = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	X = D + 2
	if f&aC != X {
		V = V + -2
		D = X
		aF = W
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = W
		aR = E
		goto J
	}
	Y = X
	aM = W
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	Z = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	Q = 0
	if l1 == Q {
		A = Q
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = Q
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		S = S + 1
		ay = aA
		T = U
		goto r
	}
	b = U
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ad = bf
	ae = q
ad:
	if l3 == 2 {
		ag = ad
		bt = ae
		goto ae
	}
	r = bj
	bk = ad
	bl = ae
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	af = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = af
		goto af
	}
	ag = bs
	bt = af
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	aa = b8 - a6
	m.G0 = aa
	a7 = aa + 8
	Fn667(m, l2, l3, a7)
	a = m.M
	b9 = Fn668(m, l0, l1, a7)
	a = m.M
	m.G0 = aa + a6
	return b9
F:
	aJ = V
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Y ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn666(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn667(m, l2, l3, a8)
	a = m.M
	a9 = Fn668(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ab = 1
at:
	ac = ba + l3 + bb
	bc = Fn668(m, l0+ac, l1-ac, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ab + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ac
	bb = bc
	ab = bd
	goto at
au:
	I = ab
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ad = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	ae = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	af = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ah = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cf)%32))&1 == 0 {
		ai = l3
		goto l
	}
aB:
	ai = bt
l:
	by = -1
	bz = i - ai
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	ai = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return aq - l0
d:
	aq = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		ap = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		O = d
		goto m
	}
	N = c
	an = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = an
		goto c
	}
	bW = N + 4
	ao = an + -4
	if 3 < uint32(ao) {
		N = bW
		an = ao
		goto aG
	}
	ap = bW
	O = ao
m:
	if O == 0 {
		goto d
	}
	j = ap
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, g, as, y, bZ, at, au, R, z, b0, av, A, B, b1, aw, ax int32
	var S, T, ay, U, b2, az, V, aA, f, C, aB, aC, aD, aE, W, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, X, Y, Z, aM, aN, aO, aP, aQ int32
	var aR, aS, F, aa, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, ab, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ac, ad, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ae, af, r, bk, bl, bm, bn, bo, bp, bq, ag, br int32
	var bs, ah, bt, bu, bv, i, ai, cc, J, cd, ce, cf, bw, cg, bx, aj int32
	var by, bz, bA, bB, bC, bD, K, bE, ak, L, ch, ci, cj, ck, al, am int32
	var bF, bG, bH, an, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, ao, cr, bU, bV, bW, ap, aq, O, j, k, P, bX, cs, bY, ar int32
	Q = -1
	if l1 < l3 {
		b = Q
		goto a
	}
	if l5|l4 == 0 {
		b = Q
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = Q
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	T = l0
	ay = l1
	U = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b2 != S&255 {
		V = U
		goto h
	}
	az = U + 1
	if az != l4 {
		V = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	ar = P
w:
	if ar != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = S & 255
	bE = bD
	ak = bD
z:
	L = l0 + ak
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	al = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	am = ak + 4
	if l1&-4 != am {
		bE = al
		ak = am
		goto z
	}
	if bB == 0 {
		b = al
		goto a
	}
	bF = al
	bG = am
y:
	bH = bF
	an = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bJ = bH + base.B2i32(cl == S&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		an = an + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Z = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	W = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	X = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	Y = D + 2
	if f&aC != Y {
		W = W + -2
		D = Y
		aF = X
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = X
		aR = E
		goto J
	}
	Z = Y
	aM = X
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Z))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	aa = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	R = 0
	if l1 == R {
		A = R
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = R
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		T = T + 1
		ay = aA
		U = V
		goto r
	}
	b = V
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ae = bf
	af = q
ad:
	if l3 == 2 {
		ah = ae
		bt = af
		goto ae
	}
	r = bj
	bk = ae
	bl = af
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	ag = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = ag
		goto af
	}
	ah = bs
	bt = ag
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	ab = b8 - a6
	m.G0 = ab
	a7 = ab + 8
	Fn765(m, l2, l3, a7)
	a = m.M
	b9 = Fn766(m, l0, l1, a7)
	a = m.M
	m.G0 = ab + a6
	return b9
F:
	aJ = W
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Z ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn764(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn765(m, l2, l3, a8)
	a = m.M
	a9 = Fn766(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ac = 1
at:
	ad = ba + l3 + bb
	bc = Fn766(m, l0+ad, l1-ad, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ac + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ad
	bb = bc
	ac = bd
	goto at
au:
	I = ac
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ae = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	af = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	ag = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ai = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cf)%32))&1 == 0 {
		aj = l3
		goto l
	}
aB:
	aj = bt
l:
	by = -1
	bz = i - aj
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	aj = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return ar - l0
d:
	ar = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		aq = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		aq = c
		O = d
		goto m
	}
	N = c
	ao = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = ao
		goto c
	}
	bW = N + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		N = bW
		ao = ap
		goto aG
	}
	aq = bW
	O = ap
m:
	if O == 0 {
		goto d
	}
	j = aq
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, g, as, y, bZ, at, au, R, z, b0, av, A, B, b1, aw, ax int32
	var S, T, ay, U, b2, az, V, aA, f, C, aB, aC, aD, aE, W, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, X, Y, Z, aM, aN, aO, aP, aQ int32
	var aR, aS, F, aa, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, ab, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ac, ad, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ae, af, r, bk, bl, bm, bn, bo, bp, bq, ag, br int32
	var bs, ah, bt, bu, bv, i, ai, cc, J, cd, ce, cf, bw, cg, bx, aj int32
	var by, bz, bA, bB, bC, bD, K, bE, ak, L, ch, ci, cj, ck, al, am int32
	var bF, bG, bH, an, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, ao, cr, bU, bV, bW, ap, aq, O, j, k, P, bX, cs, bY, ar int32
	Q = -1
	if l1 < l3 {
		b = Q
		goto a
	}
	if l5|l4 == 0 {
		b = Q
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = Q
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	T = l0
	ay = l1
	U = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b2 != S&255 {
		V = U
		goto h
	}
	az = U + 1
	if az != l4 {
		V = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	ar = P
w:
	if ar != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = S & 255
	bE = bD
	ak = bD
z:
	L = l0 + ak
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	al = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	am = ak + 4
	if l1&-4 != am {
		bE = al
		ak = am
		goto z
	}
	if bB == 0 {
		b = al
		goto a
	}
	bF = al
	bG = am
y:
	bH = bF
	an = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bJ = bH + base.B2i32(cl == S&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		an = an + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Z = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	W = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	X = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	Y = D + 2
	if f&aC != Y {
		W = W + -2
		D = Y
		aF = X
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = X
		aR = E
		goto J
	}
	Z = Y
	aM = X
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Z))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	aa = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	R = 0
	if l1 == R {
		A = R
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = R
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		T = T + 1
		ay = aA
		U = V
		goto r
	}
	b = V
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ae = bf
	af = q
ad:
	if l3 == 2 {
		ah = ae
		bt = af
		goto ae
	}
	r = bj
	bk = ae
	bl = af
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	ag = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = ag
		goto af
	}
	ah = bs
	bt = ag
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	ab = b8 - a6
	m.G0 = ab
	a7 = ab + 8
	Fn830(m, l2, l3, a7)
	a = m.M
	b9 = Fn831(m, l0, l1, a7)
	a = m.M
	m.G0 = ab + a6
	return b9
F:
	aJ = W
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Z ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn829(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn830(m, l2, l3, a8)
	a = m.M
	a9 = Fn831(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ac = 1
at:
	ad = ba + l3 + bb
	bc = Fn831(m, l0+ad, l1-ad, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ac + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ad
	bb = bc
	ac = bd
	goto at
au:
	I = ac
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ae = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	af = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	ag = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ai = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cf)%32))&1 == 0 {
		aj = l3
		goto l
	}
aB:
	aj = bt
l:
	by = -1
	bz = i - aj
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	aj = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return ar - l0
d:
	ar = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		aq = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		aq = c
		O = d
		goto m
	}
	N = c
	ao = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = ao
		goto c
	}
	bW = N + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		N = bW
		ao = ap
		goto aG
	}
	aq = bW
	O = ap
m:
	if O == 0 {
		goto d
	}
	j = aq
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, o, N, X, Y, Z, bd, be, bf, aa, ab, p, ac, ad, bg, bh int32
	var bi, bj, v, g, w, ae, af, O, ag, ah, ai, aj, h, ak, al, n int32
	var d, am, bk, bl, bm, i, x, e, an, ao, f, P, ap, k, q, j int32
	var aq, ar, as, Q, at, R, S, T, au, y, av, aw, ax, U, r, ay int32
	var bn, bo, z, s, az, bp, aA, aB, aC, A, bq, b, aD, aE, aF, aG int32
	var B, aH, br, aI, bs, bt, bu, C, aJ, c, aK, aL, aM, aN, D, aO int32
	var bv, aP, bw, bx, V, aQ, aR, aS, t, aT, E, F, aU, G, aV, H int32
	var aW, aX, I, aY, aZ, J, a0, a1, a2, W, a3, K, a4, a5, a6, a7 int32
	var L, a8, a9, u, ba, bb, l int32
	_, _, _ = bo, bt, bx
	bc = m.G0
	o = bc - 32
	m.G0 = o
	if l3 != 0 {
		goto v
	}
	N = 0
	i = N
	x = N
	e = N
j:
	if l1 < 0 {
		f = 0
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < an {
		goto x
	}
	ao = an
y:
	f = ao
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < P {
		goto z
	}
	ap = P
A:
	if l2 < f {
		goto B
	}
	k = ap
C:
	q = k - f
	j = i - q
	if P != 0-j {
		goto D
	}
	if e == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	as = l0 + 12
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	if Q != 0 {
		goto E
	}
	l = 0
a:
	m.G0 = o + 32
	return l
v:
	if l3 != 0 {
		goto F
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if Z == X {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if bd != 0 {
		n = X
		goto b
	}
G:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, Y, bf, 16896653)
	a = m.M
	d = be
e:
	if d == 0 {
		l = -1
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&2 == 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = am
	x = bm
	e = d
	goto j
b:
	d = n
	goto e
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aa == 19608672 {
		goto I
	}
	if aa != 19637168 {
		goto J
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ab {
		n = l3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab + 1
	d = l3
	goto e
J:
	p = Fn591(m, l3)
	a = m.M
	if p != 0 {
		goto K
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = Fn4473(m, ad, bg)
	a = m.M
	if bh == ac {
		n = ac
		goto b
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, ad, bj, 16903921)
	a = m.M
	d = bi
	goto e
K:
	v = 0
	g = Fn1692(m, v)
	a = m.M
	if g == v {
		h = v
		goto c
	}
	w = Fn1709(m, g, p)
	a = m.M
	if w != 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		h = v
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	O = 0
	if af == O {
		ai = O
		aj = g
		goto k
	}
	h = O
c:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		n = h
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		n = h
		goto b
	}
	Fn2323(m, p)
	a = m.M
	n = h
	goto b
k:
	Fn2323(m, aj)
	a = m.M
	h = ai
	goto c
L:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(ag <= 1073741823) {
		h = g
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		h = g
		goto c
	}
	ai = g
	aj = w
	goto k
H:
	i = am
	x = d + 16
	e = d
	goto j
x:
	ao = l1
	goto y
D:
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = q << 2
	if r != 0 {
		goto M
	}
	s = o
l:
	if -1 < j {
		goto N
	}
	az = l0 + 8
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = (bp - k) << 2
	if aA == 0 {
		goto O
	}
	aB = 2
	aC = U + k<<(uint(aB)%32)
	base.MemoryCopy(m, aC+j<<(uint(aB)%32), aC, aA)
O:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	b = bq + j
	if A < b {
		goto m
	}
	if A < 33 {
		goto P
	}
	if b < A>>1 {
		goto m
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
f:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = bu
g:
	if i < 1 {
		goto n
	}
	if i == 1 {
		aY = 0
		aZ = f
		goto Q
	}
	aT = 0
	E = t + f<<2
	F = x
	aU = aT
R:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	H = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if H == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
p:
	*(*int32)(unsafe.Add(a, uint32(E+4))) = H
	aX = 8
	I = aU + -2
	if aT-i&2147483646 != I {
		E = E + aX
		F = F + aX
		aU = I
		goto R
	}
	if i&1 == 0 {
		goto n
	}
	aY = 0 - I
	aZ = f - I
Q:
	J = *(*int32)(unsafe.Add(a, uint32(x+aY<<2)))
	if J == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
q:
	*(*int32)(unsafe.Add(a, uint32(t+aZ<<2))) = J
n:
	a1 = 0
	if q+-1 < a1 {
		L = a1
		goto r
	}
	a2 = 2
	W = k<<(uint(a2)%32) - f<<(uint(a2)%32) + s + -4
	a3 = q
S:
	K = *(*int32)(unsafe.Add(a, uint32(W)))
	if K == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2323(m, K)
	a = m.M
h:
	a6 = 0
	a7 = a3 + -1
	if a6 < a7 {
		W = W + -4
		a3 = a7
		goto S
	}
	L = a6
r:
	if s == o {
		u = L
		goto T
	}
	a8 = L
	a9 = s
U:
	Fn2582(m, a9)
	a = m.M
	u = a8
T:
	if e == 0 {
		l = u
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		l = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		l = u
		goto a
	}
	Fn2323(m, e)
	a = m.M
	l = u
	goto a
z:
	ap = l2
	goto A
B:
	k = f
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	at = l0 + 8
	R = *(*int32)(unsafe.Add(a, uint32(at)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	if R+-1 < S {
		goto V
	}
	T = R<<2 + Q + -4
	au = R
W:
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	if y == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto i
	}
	Fn2323(m, y)
	a = m.M
i:
	ax = au + -1
	if 0 < ax {
		T = T + -4
		au = ax
		goto W
	}
V:
	Fn2582(m, Q)
	a = m.M
	l = S
	goto a
M:
	if uint32(r) < 33 {
		z = o
		goto s
	}
	ay = Fn2579(m, r)
	a = m.M
	if ay != 0 {
		z = ay
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1228(m, bn)
	a = m.M
	a8 = -1
	a9 = 0
	goto U
s:
	if r == 0 {
		s = z
		goto l
	}
	base.MemoryCopy(m, z, U+f<<2, r)
	s = z
	goto l
N:
	if i == q {
		t = U
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aJ + j
	if C < c {
		goto t
	}
	if C < 33 {
		goto X
	}
	if c < C>>1 {
		goto t
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aQ = (aJ - k) << 2
	if aQ == 0 {
		t = V
		goto g
	}
	aR = 2
	aS = V + k<<(uint(aR)%32)
	base.MemoryCopy(m, aS+j<<(uint(aR)%32), aS, aQ)
	t = V
	goto g
m:
	aD = 3
	aE = -4
	aF = (b + b>>(uint(aD)%32) + 6) & aE
	if aF-b < j {
		goto Y
	}
	aG = aF
Z:
	if b != 0 {
		goto aa
	}
	B = 0
ab:
	if 536870911 < uint32(B) {
		goto ac
	}
	aH = l0 + 12
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = Fn2581(m, br, B<<2)
	a = m.M
	if aI != 0 {
		goto ad
	}
ac:
	if A <= b {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = B
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto f
Y:
	aG = (b + aD) & aE
	goto Z
aa:
	B = aG
	goto ab
ae:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = Fn1228(m, bs)
	a = m.M
	goto f
t:
	aK = 3
	aL = -4
	aM = (c + c>>(uint(aK)%32) + 6) & aL
	if aM-c < j {
		goto af
	}
	aN = aM
ag:
	if c != 0 {
		goto ah
	}
	D = 0
ai:
	if 536870911 < uint32(D) {
		goto aj
	}
	aO = l0 + 12
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn2581(m, bv, D<<2)
	a = m.M
	if aP != 0 {
		goto ak
	}
aj:
	if C <= c {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	goto u
af:
	aN = (c + aK) & aL
	goto ag
ah:
	D = aN
	goto ai
al:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1228(m, bw)
	a = m.M
	L = -1
	goto r
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aZ, ca, c, O, a0, cb, l, ao, cc, a1, b, v, P, a2, Q, a3 int32
	var cd, a4, a5, ce, a6, a7, cf, a8, a9, R, ba, bb, S, ap, aq, ar int32
	var bc, cg, w, T, U, as, bd, be, bf, bg, d, f, at, bh, bi, ch int32
	var V, x, y, z, A, au, B, av, C, W, D, e, bj, X, n, bk int32
	var ci, o, aw, bl, ax, cj, ay, bm, az, aA, bn, bo, bp, bq, br, Y int32
	var bs, ck, cl, cm, aB, Z, aC, bt, E, aD, F, bu, bv, aa, r, bw int32
	var G, aE, aF, bx, cn, aG, co, cp, cq, s, cr, ab, h, H, by, bz int32
	var t, bA, bB, bC, bD, cs, ct, bE, bF, cu, cv, p, ac, aH, aI, bG int32
	var aJ, bH, bI, ad, aK, cw, bJ, bK, i, bL, aL, cx, cy, cz, ae, af int32
	var cA, cB, I, cC, bM, ag, aM, bN, bO, aN, ah, aO, J, bP, bQ, ai int32
	var aP, aQ, K, L, j, bR, bS, cD, aj, cE, ak, cF, bT, al, cG, aR int32
	var u, bU, bV, bW, bX, aS, bY, bZ, b0, aT, b1, b2, cH, N, aU, b3 int32
	var am, cI, cJ, b4, cK, cL, cM, k, aV, cN, cO, b5, b6, g int32
	var aW, cP, aX, an, q, b7, b8, aY, b9 int64
	_, _, _ = cq, cC, cO
	aZ = 0
	ca = m.G0
	c = ca - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	if 36 < l2 {
		goto o
	}
	if base.B2i32(l2 != 0)&base.B2i32(l2 < 2) != 0 {
		goto o
	}
	O = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a0 != 0 {
		goto G
	}
	b = l0
	v = O
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l2 != 0 {
		goto H
	}
	a2 = 48
	if P&255 == a2 {
		goto I
	}
	w = 10
	T = b
	U = P
p:
	if U&255 == 95 {
		aP = w
		aQ = T
		goto q
	}
	bd = w
	be = T
	bf = U
	bg = base.I32_popcnt(w)
J:
	d = bd
	f = be
	at = bf
	bh = 1
	bi = bg
K:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(at&255)+uint32(_consts[6]))))
	if d <= ch {
		aP = d
		aQ = f
		goto q
	}
	V = 0
	y = V
	A = at
	B = V
	C = V
	D = V
	x = y
	z = A
	au = B
	av = C
	W = D
r:
	if au&1 == 0 {
		goto L
	}
	if av&255 != 95 {
		e = W
		goto s
	}
	aP = d
	aQ = f + x + -1
q:
	K = aP
	L = aQ
	j = 0
f:
	if l1 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
M:
	if j == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	if l0&3 == 0 {
		u = l0
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cD != 0 {
		goto N
	}
	aU = l0 - l0
O:
	b3 = 200
	if uint32(aU) < uint32(b3) {
		goto P
	}
	am = b3
Q:
	if -1 < am {
		goto R
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cJ, 16884045)
	a = m.M
	k = cI
j:
	if k != 0 {
		goto S
	}
	g = 0
a:
	m.G0 = c + 32
	return g
G:
	l = l0 + 1
	ao = a0
T:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ao&255<<2)+uint32(_consts[7]))))
	if cc&8 == 0 {
		goto U
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 0 {
		l = l + 1
		ao = a1
		goto T
	}
	b = l + 0
	v = O
	goto e
o:
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cb, 16980930)
	a = m.M
	g = aZ
	goto a
U:
	switch ao&255 + -43 {
	case 0:
		b = l
		v = O
		goto e
	default:
	case 2:
		goto V
	}
	b = l + -1
	v = O
	goto e
V:
	b = l
	v = 1
	goto e
k:
	bd = as
	be = b
	bf = 48
	bg = 1
	goto J
W:
	bc = b + 3
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	w = R
	T = bc
	U = cg
	goto p
l:
	d = S
	f = ap
	at = aq
	bh = ar
	bi = base.I32_popcnt(S)
	goto K
m:
	ba = b + 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bb == 95 {
		goto W
	}
	S = R
	ap = ba
	aq = bb
	ar = 1
	goto l
t:
	a9 = 2
	if (a8|32)&255 != 98 {
		as = a9
		goto k
	}
	R = a9
	goto m
X:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	a8 = cf
	goto t
u:
	a7 = 8
	if (a6|32)&255 != 111 {
		as = a7
		goto k
	}
	R = a7
	goto m
Y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	a6 = ce
	goto u
v:
	a5 = 16
	if (a4|32)&255 == 120 {
		R = a5
		goto m
	}
	as = a5
	goto k
H:
	a3 = 48
	if P&255 == a3 {
		goto Z
	}
	w = l2
	T = b
	U = P
	goto p
I:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch Q + -66 {
	case 0, 32:
		a8 = Q
		goto t
	default:
		S = 10
		ap = b
		aq = a2
		ar = 0
		goto l
	case 13, 45:
		a6 = Q
		goto u
	case 22, 54:
		a4 = Q
		goto v
	}
Z:
	switch l2 + -2 {
	case 0:
		goto X
	default:
		S = l2
		ap = b
		aq = a3
		ar = 1
		goto l
	case 6:
		goto Y
	case 14:
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	a4 = cd
	goto v
aa:
	o = f + X
	aw = 0
	if z&255 != 95 {
		goto ab
	}
	K = d
	L = o + -1
	j = aw
	goto f
s:
	bj = 1
	X = x + bj
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+x+bj))))
	bk = base.B2i32(n == 95)
	if n == 95 {
		y = X
		A = n
		B = bk
		C = z
		D = e
		x = y
		z = A
		au = B
		av = C
		W = D
		goto r
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))))
	if ci < d {
		y = X
		A = n
		B = bk
		C = z
		D = e
		x = y
		z = A
		au = B
		av = C
		W = D
		goto r
	}
	goto aa
L:
	e = W + 1
	goto s
ab:
	if X == 0 {
		K = d
		L = o
		j = aw
		goto f
	}
	if n == 0 {
		az = o
		goto w
	}
	bl = n
	ax = o
ac:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bl&255<<2)+uint32(_consts[7]))))
	if cj&8 != 0 {
		goto ad
	}
	K = d
	L = ax
	j = aw
	goto f
w:
	if 1 < uint32(bi) {
		goto ae
	}
	aA = c + 28
	bn = d
	bo = 29 - e
	bp = -1
af:
	bq = bo + e
	br = 1
	Y = bp + br
	bs = bn >> (uint(br) % 32)
	if bs != 0 {
		bn = bs
		bo = bq
		bp = Y
		goto af
	}
	ck = base.I32_div_s(int32(2147483618), Y)
	if e <= ck {
		goto ag
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cm, 16786471)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac != 0 {
		goto ah
	}
	g = 0
	goto a
ai:
	az = ay
	goto w
ad:
	ay = ax + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bm != 0 {
		bl = bm
		ax = ay
		goto ac
	}
	goto ai
ae:
	if e < 641 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[9])))
	if aG < 1 {
		goto x
	}
	if e <= aG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = Fn4454(m, cp, 16792748, c+16)
	a = m.M
	g = co
	goto a
ag:
	aB = base.I32_div_s(bq, int32(30))
	Z = Fn1781(m, aB)
	a = m.M
	if Z == 0 {
		*(*int32)(unsafe.Add(a, uint32(aA))) = 0
		goto g
	}
	aC = Z + 12
	bt = o + -1
	if uint32(bt) < uint32(f) {
		G = aC
		goto y
	}
	E = 0
	aD = bt
	F = aC
	aW = 0
aj:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bu == 95 {
		aa = E
		r = F
		an = aW
		goto z
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[6]))))
	aX = cP<<(uint(base.I64_extend_i32_u(E))%64) | aW
	bv = Y + E
	if 30 <= bv {
		goto ak
	}
	aa = bv
	r = F
	an = aX
z:
	bw = aD + -1
	if uint32(f) <= uint32(bw) {
		E = aa
		aD = bw
		F = r
		aW = an
		goto aj
	}
	if aa == 0 {
		G = r
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(an)
	G = r + 4
y:
	if aB <= (G-aC)>>2 {
		goto al
	}
	aE = G
	aF = G - Z + -8
am:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	bx = 4
	if aF>>2 < aB {
		aE = aE + bx
		aF = aF + bx
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	goto g
ak:
	*(*int32)(unsafe.Add(a, uint32(F))) = base.I32_wrap_i64(aX) & 1073741823
	aa = Y + E + -30
	r = F + 4
	an = int64(uint64(aX) >> 30)
	goto z
n:
	Fn1834(m, f, o, e, d, c+28)
	a = m.M
	goto g
x:
	if d != 10 {
		goto n
	}
	if uint32(e) < 6001 {
		goto n
	}
	s = 0
	cr = m.G0
	ab = cr - 16
	m.G0 = ab
	h = Fn4798(m, 16876086)
	a = m.M
	if h == s {
		p = s
		goto b
	}
	H = Fn3307(m, f, o-f)
	a = m.M
	if H != 0 {
		goto an
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		p = s
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		p = s
		goto b
	}
	Fn2323(m, h)
	a = m.M
	p = s
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	m.G0 = ab + 16
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	t = Fn913(m, h, 16877331, 16963679, ab)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto A
	}
	Fn2323(m, H)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto B
	}
	Fn2323(m, h)
	a = m.M
B:
	if t == 0 {
		p = s
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+87))))
	if ct&1 != 0 {
		p = t
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto C
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto C
	}
	Fn2323(m, t)
	a = m.M
C:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cv, 16787983)
	a = m.M
	p = cu
	goto b
ah:
	aH = ac + 8
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bG = 1
	if bh|base.B2i32(aI&3 == bG) != bG {
		K = 0
		L = az
		j = ac
		goto f
	}
	aJ = int32(uint32(aI) >> 3)
	if aJ == 0 {
		goto D
	}
	bH = 3
	bI = aJ << 2
	ad = 0
	aK = aJ<<(uint(bH)%32) | aI&bH
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(aH+bI+ad)))
	if cw != 0 {
		goto ap
	}
	bJ = ad + -4
	if bI+bJ != 0 {
		ad = bJ
		aK = aK + -8
		goto ao
	}
	bK = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK
D:
	i = Fn1803(m, ac)
	a = m.M
	if v == 0 {
		ai = i
		goto E
	}
	bL = i + 8
	aL = *(*int32)(unsafe.Add(a, uint32(bL)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cx != 1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = 2 - aL&3 | aL&-8
	ai = i
E:
	if l1 == 0 {
		g = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	g = ai
	goto a
ap:
	if ad == 0 {
		goto D
	}
	bK = aK
	goto aq
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(i+12)))
	q = 0 - base.I64_extend_i32_s(cy*(1-aL&3))
	if 1029 < uint64(q+5) {
		goto as
	}
	J = base.I32_wrap_i64(q)<<4 + 19674560
h:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto F
	}
	Fn2323(m, i)
	a = m.M
F:
	ai = J
	goto E
as:
	if uint64(q+-1073741824) < 18446744071562067969 {
		goto at
	}
	cz = 0
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	if af == cz {
		goto au
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11]))) = cB + -1
	Fn2386(m, af)
	a = m.M
	ag = af
av:
	aM = base.I32_wrap_i64(q)
	bN = aM >> 31
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = aM ^ bN - bN
	bO = 8
	*(*int32)(unsafe.Add(a, uint32(ag+bO))) = int32(uint32(aM)>>30)&2 | bO
	J = ag
	goto h
at:
	b7 = q >> 63
	b8 = q ^ b7 - b7
	if uint64(b8) < 1152921504606846976 {
		goto aw
	}
	aN = 3
ax:
	ah = Fn1781(m, aN)
	a = m.M
	if ah != 0 {
		goto ay
	}
	J = 0
	goto h
au:
	I = Fn2589(m, 16)
	a = m.M
	if I == 0 {
		cC = Fn4493(m)
		a = m.M
		J = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19610276
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bM {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bM + 1
az:
	Fn2386(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 1
	ag = I
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = aN<<3 | base.I32_wrap_i64(int64(uint64(q)>>62))&2
	aO = ah + 12
	aY = b8
aA:
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.I32_wrap_i64(aY) & 1073741823
	b9 = int64(uint64(aY) >> 30)
	if b9 != 0 {
		aO = aO + 4
		aY = b9
		goto aA
	}
	J = ah
	goto h
aw:
	aN = 2
	goto ax
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aV = 0
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	cO = Fn4454(m, cN, 16958333, c)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		g = aV
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		g = aV
		goto a
	}
	Fn2323(m, k)
	a = m.M
	g = aV
	goto a
d:
	aU = N - l0
	goto O
c:
	bU = u + -5
	bV = u + -4
aB:
	bW = 4
	bX = bU + bW
	aS = bV + bW
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	bZ = -2139062144
	if (16843008-bY|bY)&bZ == bZ {
		bU = bX
		bV = aS
		goto aB
	}
	b0 = bX
	aT = aS
aC:
	b1 = 1
	b2 = b0 + b1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cH != 0 {
		b0 = b2
		aT = aT + b1
		goto aC
	}
	N = b2
	goto d
N:
	aj = l0 + 1
	if aj&3 == 0 {
		u = aj
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cE == 0 {
		N = aj
		goto d
	}
	ak = l0 + 2
	if ak&3 == 0 {
		u = ak
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cF == 0 {
		N = ak
		goto d
	}
	bT = 3
	al = l0 + bT
	if al&bT == 0 {
		u = al
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cG == 0 {
		N = al
		goto d
	}
	aR = l0 + 4
	if aR&3 != 0 {
		N = aR
		goto d
	}
	u = aR
	goto c
P:
	am = aU
	goto Q
R:
	if l0 != 0 {
		b4 = 0
		cK = Fn3308(m, l0, am, 1, b4, b4)
		a = m.M
		k = cK
		goto j
	}
	if am == 0 {
		k = 19697544
		goto j
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cM, 16884097)
	a = m.M
	k = cL
	goto j
}
func Fn2102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dm, b, P, aY, Q, R, aZ, a0, a1, S, a2, dn, a3, T, U, V int32
	var a4, W, X, a5, a6, a7, Y, a8, do, a9, Z, aa, ba, i, ab, dp int32
	var c, ac, bb, bc, bd, be, ad, bf, dq, bg, dr, j, bh, bi, bj, bk int32
	var ae, bl, ds, bm, dt, d, bn, bo, af, bp, bq, br, bs, ag, du, dv int32
	var k, ah, ai, dw, bt, dx, bu, dy, bv, bw, bx, dz, u, A, aj, dA int32
	var by, dB, B, ak, bz, bA, bB, v, al, bC, bD, dC, am, an, ao, ap int32
	var dD, bE, n, bF, f, bG, h, bH, aq, C, dE, bI, ar, as, bJ, bK int32
	var bL, at, bM, dF, bN, au, av, dG, dH, bO, w, dI, dJ, dK, dL, s int32
	var bP, dM, bQ, dN, bR, bS, bT, bU, bV, bW, bX, dO, D, aw, dP, dQ int32
	var dR, ax, bY, bZ, b0, x, b1, b2, dS, E, F, dT, dU, b3, b4, b5 int32
	var ay, b6, b7, o, dV, dW, dX, dY, b8, b9, ca, cb, az, cc, dZ, cd int32
	var d0, G, p, aA, ce, d1, d2, cf, d3, d4, d5, d6, d7, cg, ch, ci int32
	var cj, aB, ck, d8, cl, d9, ea, aC, cm, cn, co, cp, cq, cr, aD, eb int32
	var ec, l, aE, aF, ed, cs, ee, ct, ef, cu, cv, cw, eg, y, H, aG int32
	var eh, cx, ei, I, aH, cy, cz, cA, z, aI, cB, cC, ej, aJ, aK, aL int32
	var aM, ek, cD, q, cE, cF, r, cG, el, em, cH, cI, cJ, cK, cL, cM int32
	var cN, aN, cO, aO, aP, cP, cQ, cR, aQ, cS, en, cT, aR, aS, aT, cU int32
	var cV, cW, aU, aV, g, cX, eo, cY, cZ, c0, c1, c2, c3, c4, aW, c5 int32
	var ep, c6, eq, J, t, K, L, c7, c8, c9, da, db, dc, dd, de, N int32
	var df, dg, aX, O, dh, di, dj, dk, dl, e int32
	_, _, _ = dG, dK, dL
	dm = m.G0
	b = dm - 32
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P == 19613376 {
		goto L
	}
	aY = 19613376
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if Q != 0 {
		goto M
	}
	R = P
N:
	if R != aY {
		goto O
	}
	U = 1
r:
	if U == 0 {
		goto s
	}
L:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 19613376 {
		goto P
	}
	a4 = 19613376
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto Q
	}
	X = V
R:
	if X != a4 {
		goto S
	}
	aa = 1
t:
	if aa == 0 {
		goto s
	}
P:
	ba = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+ba)))
	ab = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	c = Fn2003(m, dp, ab)
	a = m.M
	if c == ab {
		e = ab
		goto a
	}
	ac = 0
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+3836)))
	bd = bc + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ad = c + -8
	*(*int32)(unsafe.Add(a, uint32(be))) = ad
	bf = c + -4
	dq = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = be | dq&3
	bg = bb + 3824
	dr = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	j = Fn2863(m, 19634640, ac)
	a = m.M
	if j == ac {
		d = ac
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(j+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j+20))) = j + 32
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 0
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+3836)))
	bj = bi + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ae = j + -8
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	bl = j + -4
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | ds&3
	bm = bh + 3824
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dt + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	d = j
T:
	if d != 0 {
		goto U
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn <= 1073741823 {
		goto V
	}
	e = 0
a:
	m.G0 = b + 32
	return e
u:
	Fn2323(m, dk)
	a = m.M
	e = dl
	goto a
b:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto v
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto v
	}
	Fn2323(m, c)
	a = m.M
v:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto h
	}
	Fn2323(m, N)
	a = m.M
h:
	aX = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O == aX {
		e = aX
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dh {
		e = aX
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = di
	dj = 0
	if di != 0 {
		e = dj
		goto a
	}
	dk = O
	dl = dj
	goto u
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aN == 19613064 {
		goto W
	}
	cO = 19613064
	aO = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	if aO != 0 {
		goto X
	}
	aP = aN
Y:
	if aP != cO {
		goto Z
	}
	aS = 1
x:
	if aS == 0 {
		aU = l0
		goto aa
	}
W:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if cU == 19614240 {
		goto ab
	}
	cV = l0
ac:
	if cU == 19611248 {
		goto ad
	}
	cW = cV
ae:
	aU = cW
aa:
	aV = 0
	g = Fn2863(m, 19634640, aV)
	a = m.M
	if g == aV {
		J = aV
		goto e
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(g+96))) = cX
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	if aU == cX {
		goto y
	}
	eo = Fn2673(m, g, aU)
	a = m.M
	if eo == 0 {
		goto y
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		J = cY
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		J = cY
		goto e
	}
	Fn2323(m, g)
	a = m.M
	t = 0
af:
	if t != 0 {
		goto ag
	}
	e = 0
	goto a
i:
	U = T
	goto r
M:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if a1 < 1 {
		T = a0
		goto i
	}
	S = Q + 16
	a2 = a1
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if dn == aY {
		goto ai
	}
	a3 = a2 + -1
	if a3 == 0 {
		T = a0
		goto i
	}
	S = S + 4
	a2 = a3
	goto ah
aj:
	T = 0
	goto i
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(R+128)))
	if aZ != 0 {
		R = aZ
		goto N
	}
	goto aj
ai:
	U = 1
	goto r
j:
	aa = Z
	goto t
Q:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if a7 < 1 {
		Z = a6
		goto j
	}
	Y = W + 16
	a8 = a7
ak:
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	if do == a4 {
		goto al
	}
	a9 = a8 + -1
	if a9 == 0 {
		Z = a6
		goto j
	}
	Y = Y + 4
	a8 = a9
	goto ak
am:
	Z = 0
	goto j
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if a5 != 0 {
		X = a5
		goto R
	}
	goto am
al:
	aa = 1
	goto t
U:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bp = b + 12
	bq = b + 20
	br = b + 16
	bs = b + 8
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ag == 19614240 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	if du&536870912 != 0 {
		goto k
	}
	dv = Fn2866(m, ag, 19614240)
	a = m.M
	if dv != 0 {
		goto k
	}
	bF = 0
an:
	if bF == 0 {
		goto ao
	}
ap:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aq:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C == 19614240 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if dE&536870912 != 0 {
		goto l
	}
	bI = 19614240
	ar = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if ar != 0 {
		goto as
	}
	as = C
at:
	if as != bI {
		goto au
	}
	av = 1
z:
	if av != 0 {
		goto l
	}
	dG = 0
	dH = m.G0
	bO = 16
	w = dH - bO
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2497
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	dK = Fn4459(m, dI, dJ, 16855515, w)
	a = m.M
	m.G0 = w + bO
av:
	bP = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, uint32(dM+88)))
	if bQ == bP {
		bR = bP
		goto aw
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = dN
aw:
	if bR != 0 {
		goto b
	}
ax:
	dS = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	if F == dS {
		goto ay
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = dU + -1
	Fn2386(m, F)
	a = m.M
	o = F
az:
	*(*int32)(unsafe.Add(a, uint32(o+20))) = h
	*(*int32)(unsafe.Add(a, uint32(o+16))) = f
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	dV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+85))))
	if dW&64 != 0 {
		goto aA
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+85))))
	if dY&64 == 0 {
		G = o
		goto f
	}
aA:
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+3836)))
	ca = b9 + 4
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	az = o + -8
	*(*int32)(unsafe.Add(a, uint32(cb))) = az
	cc = o + -4
	dZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb | dZ&3
	cd = b8 + 3824
	d0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = b9
	*(*int32)(unsafe.Add(a, uint32(ca))) = az
	p = o
aB:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if p == aA {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ce == 19634640 {
		goto aC
	}
	d1 = Fn2866(m, ce, 19634640)
	a = m.M
	if d1 == 0 {
		goto aD
	}
aC:
	d2 = Fn2691(m, d, p)
	a = m.M
	aC = d2
A:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto B
	}
	Fn2323(m, p)
	a = m.M
B:
	if aC < 0 {
		goto b
	}
m:
	co = b + 12
	cp = b + 20
	cq = b + 16
	cr = b + 8
	aD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aD == 19614240 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if eb&536870912 != 0 {
		goto n
	}
	ec = Fn2866(m, aD, 19614240)
	a = m.M
	if ec != 0 {
		goto n
	}
	cE = 0
aE:
	if cE != 0 {
		goto ap
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	cF = 0
	r = Fn920(m, 19714744, b+24, -2147483647, cF)
	a = m.M
	if r == cF {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cG == 19634640 {
		goto C
	}
	el = Fn2866(m, cG, 19634640)
	a = m.M
	if el != 0 {
		goto C
	}
	Fn4503(m, 16937459, 3172)
	a = m.M
	cH = -1
aF:
	if -1 < cH {
		goto aG
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto b
	}
	Fn2323(m, r)
	a = m.M
	goto b
V:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		e = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = 0
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if ah == 0 {
		goto aH
	}
	ai = 0
	if k < ai {
		n = ai
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if dw <= k {
		n = ai
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i+24)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
	bu = ah + 4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bv = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu+dy<<(uint(bv)%32)+k))))
	bx = *(*int32)(unsafe.Add(a, uint32(int32(int64(bt)+int64(int32(1)<<(uint(dx)%32)))+bw<<3+20)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu+bw<<(uint(bv)%32))))
	am = bx + 12
	an = k
	ao = dz
	ap = bx
D:
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = an + 1
	if bq == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ap
aI:
	if br == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ao
aJ:
	bE = 1
	if bs == 0 {
		n = bE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dD
	n = bE
c:
	bF = n
	goto an
aH:
	u = 0
	if k < u {
		n = u
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if aj <= k {
		n = u
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	by = int32(int64(A)+int64(int32(1)<<(uint(dA)%32))) + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	if dB == 0 {
		goto aK
	}
	B = by + k<<3
	ak = k
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bz != 0 {
		goto aM
	}
	bA = ak + 1
	if aj != bA {
		B = B + 8
		ak = bA
		goto aL
	}
	n = u
	goto c
aK:
	v = by + k*12
	al = k
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bC != 0 {
		goto aO
	}
	bD = al + 1
	if aj != bD {
		v = v + 12
		al = bD
		goto aN
	}
	n = u
	goto c
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	am = bB + 12
	an = ak
	ao = bz
	ap = bB
	goto D
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	am = v
	an = al
	ao = bC
	ap = dC
	goto D
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bS + 1
aQ:
	bT = Fn2344(m, s, h, 2)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto E
	}
	Fn2323(m, s)
	a = m.M
E:
	if bT < 0 {
		goto b
	}
	if bT == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto F
	}
	Fn2323(m, h)
	a = m.M
F:
	dO = m.G0
	D = dO - 16
	m.G0 = D
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if dP&32 != 0 {
		goto aR
	}
	if aw == 19614240 {
		goto aS
	}
	dQ = Fn2866(m, aw, 19614240)
	a = m.M
	if dQ == 0 {
		goto aT
	}
aS:
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dR, 16855102)
	a = m.M
	x = -1
g:
	m.G0 = D + 16
	if x < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
	goto m
l:
	dL = Fn1934(m, c, f, aq, b+24)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto aP
	}
	goto av
o:
	av = au
	goto z
as:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if bL < 1 {
		au = bK
		goto o
	}
	at = ar + 16
	bM = bL
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if dF == bI {
		goto aV
	}
	bN = bM + -1
	if bN == 0 {
		au = bK
		goto o
	}
	at = at + 4
	bM = bN
	goto aU
aW:
	au = 0
	goto o
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(as+128)))
	if bJ != 0 {
		as = bJ
		goto at
	}
	goto aW
aV:
	av = 1
	goto z
aR:
	ax = Fn1934(m, c, f, aq, D+12)
	a = m.M
	if ax == -3 {
		x = -1
		goto g
	}
	bY = -1
	if ax == bY {
		goto aX
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bZ != 0 {
		goto aY
	}
aX:
	Fn4463(m, f)
	a = m.M
	x = bY
	goto g
aT:
	Fn4503(m, 16937485, 2946)
	a = m.M
	x = -1
	goto g
aY:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if b0 == 0 {
		goto aZ
	}
	Fn1942(m, b0, 2, c, f, 0)
	a = m.M
aZ:
	Fn1972(m, c, aq, ax, bZ)
	a = m.M
	x = 0
	goto g
f:
	p = G
	goto aB
ay:
	b3 = Fn4590(m, 19637168, 2)
	a = m.M
	if b3 != 0 {
		o = b3
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto G
	}
	Fn2323(m, f)
	a = m.M
G:
	ay = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		G = ay
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		G = ay
		goto f
	}
	Fn2323(m, h)
	a = m.M
	G = ay
	goto f
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cf == 19635216 {
		goto a0
	}
	d3 = Fn2866(m, cf, 19635216)
	a = m.M
	if d3 == 0 {
		goto H
	}
a0:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4 != 1 {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d5 != 19635216 {
		goto p
	}
	d6 = Fn4594(m, d)
	a = m.M
	if d6 != 0 {
		goto p
	}
	d7 = Fn4594(m, p)
	a = m.M
	if d7 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+3836)))
	ci = ch + 4
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = d + -8
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	ck = d + -4
	d8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj | d8&3
	cl = cg + 3824
	d9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci))) = aB
p:
	ea = Fn2691(m, d, p)
	a = m.M
	aC = ea
	goto A
H:
	Fn4503(m, 16937459, 3121)
	a = m.M
	aC = -1
	goto A
n:
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if aE == 0 {
		goto a1
	}
	aF = 0
	if l < aF {
		q = aF
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ed <= l {
		q = aF
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i+24)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cs+5))))
	ct = aE + 4
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cu = 2
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ct+ef<<(uint(cu)%32)+l))))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(int64(cs)+int64(int32(1)<<(uint(ee)%32)))+cv<<3+20)))
	eg = *(*int32)(unsafe.Add(a, uint32(ct+cv<<(uint(cu)%32))))
	aJ = cw + 12
	aK = l
	aL = eg
	aM = cw
I:
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aK + 1
	if cp == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = aM
a2:
	if cq == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = aL
a3:
	cD = 1
	if cr == 0 {
		q = cD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ek
	q = cD
d:
	cE = q
	goto aE
a1:
	y = 0
	if l < y {
		q = y
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if aG <= l {
		q = y
		goto d
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	cx = int32(int64(H)+int64(int32(1)<<(uint(eh)%32))) + 20
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(H+6))))
	if ei == 0 {
		goto a4
	}
	I = cx + l<<3
	aH = l
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if cy != 0 {
		goto a6
	}
	cz = aH + 1
	if aG != cz {
		I = I + 8
		aH = cz
		goto a5
	}
	q = y
	goto d
a4:
	z = cx + l*12
	aI = l
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cB != 0 {
		goto a8
	}
	cC = aI + 1
	if aG != cC {
		z = z + 12
		aI = cC
		goto a7
	}
	q = y
	goto d
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = cA + 12
	aK = aH
	aL = cy
	aM = cA
	goto I
a8:
	ej = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = z
	aK = aI
	aL = cB
	aM = ej
	goto I
aG:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto J
	}
	Fn2323(m, c)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		e = d
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		e = d
		goto a
	}
	dk = r
	dl = d
	goto u
C:
	em = Fn2674(m, d, r)
	a = m.M
	cH = em
	goto aF
q:
	aS = aR
	goto x
X:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if cR < 1 {
		aR = cQ
		goto q
	}
	aQ = aO + 16
	cS = cR
a9:
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if en == cO {
		goto ba
	}
	cT = cS + -1
	if cT == 0 {
		aR = cQ
		goto q
	}
	aQ = aQ + 4
	cS = cT
	goto a9
bb:
	aR = 0
	goto q
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if cP != 0 {
		aP = cP
		goto Y
	}
	goto bb
ba:
	aS = 1
	goto x
ab:
	cV = aT
	goto ac
ad:
	cW = aT
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = 0
	L = Fn920(m, 19722308, b+24, -2147483646, K)
	a = m.M
	if L != 0 {
		goto bc
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		e = K
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		e = K
		goto a
	}
	Fn2323(m, t)
	a = m.M
	e = K
	goto a
e:
	t = J
	goto af
y:
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+3836)))
	c3 = c2 + 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aW = g + -8
	*(*int32)(unsafe.Add(a, uint32(c4))) = aW
	c5 = g + -4
	ep = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 | ep&3
	c6 = c1 + 3824
	eq = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = eq + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c2
	*(*int32)(unsafe.Add(a, uint32(c3))) = aW
	J = g
	goto e
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	if da != 0 {
		goto K
	}
	Fn2323(m, L)
	a = m.M
K:
	e = t
	goto a
}
func Fn2504(m *base.Module) {
	a := m.M
	var cs, b, be, ct, bf, aq, ar, bg, bh, cu, cv, bi, bj, cw, as, bk int32
	var cx, cy, cz, bl, w, cA, cB, cC, cD, bm, c, bn, cE, bo, bp, cF int32
	var cG, bq, br, at, p, bs, q, bt, cH, x, au, cI, cJ, bu, cK, bv int32
	var cL, bw, bx, av, by, aw, r, bz, d, bA, cM, bB, cN, ax, cO, cP int32
	var e, ay, bC, az, cQ, bD, bE, i, j, aA, bF, bG, y, aB, s, aC int32
	var aD, cR, cS, cT, cU, bH, cV, cW, cX, cY, aE, bI, k, aF, f, cZ int32
	var bJ, bK, l, t, bL, bM, bN, c0, bO, z, A, aG, aH, c1, c2, c3 int32
	var c4, bP, aI, c5, c6, c7, c8, aJ, bQ, bR, c9, bS, bT, bU, bV, g int32
	var da, bW, aK, bX, aL, db, B, n, aM, bY, bZ, C, aN, u, aO, aP int32
	var dc, dd, de, df, b0, dg, dh, di, dj, b1, h, dk, b2, aQ, b3, aR int32
	var dl, D, o, aS, b4, b5, E, aT, v, aU, aV, dm, dn, do, dp, b6 int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, b7, b8, dz, aW, b9, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, F, dL, ca, dM, G int32
	var dN, dO, dP, aX, dQ, H, I, cb, dR, aY, dS, J, K, cc, dT, aZ int64
	var dU, L, N, cd, dV, a0, dW, O, P, ce, dX, a1, dY, Q, R, cf int64
	var dZ, a2, d0, S, T, cg, d1, a3, d2, U, V, ch, d3, a4, d4, W int64
	var X, ci, d5, d6, d7, a5, d8, Y, Z, cj, d9, a6, ea, aa, ab, ck int64
	var eb, a7, ec, ac, ad, cl, ed, a8, ee, ae, af, cm, ef, eg, eh, a9 int64
	var ei, ag, ah, cn, ej, ba, ek, ai, aj, co, el, bb, em, ak, al, cp int64
	var en, bc, eo, am, an, cq, ep, bd, eq, ao, ap, cr, er int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ct, cu, cv, cw, cz, cR, cS, cT, cU, cV, cW, cX, cY, c0, c1, c2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c3, c4, c5, c6, c7, c8, c9, dc, dd, de, df, dg, dh, di, dj, dm
	_, _, _, _, _, _, _, _, _, _, _ = dn, do, dp, dq, dr, ds, dt, dz, dD, dE, dF
	cs = m.G0
	b = cs - 80
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	if be == 1 {
		G = b
		goto g
	}
	if be == 19624704 {
		G = b
		goto g
	}
	ct = 19927872
	bf = 10000
	aq = 0
A:
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	if ar != 0 {
		goto B
	}
	bg = 1
C:
	*(*int32)(unsafe.Add(a, _consts[16])) = bg
	if ar == 0 {
		goto D
	}
	bh = aq + -1
	if uint32(aq) < 2 {
		goto E
	}
	cu = Fn9168(m)
	a = m.M
F:
	if uint32(bh) < 100 {
		goto G
	}
	bi = 100
H:
	bj = bf + -1
	if bj != 0 {
		bf = bj
		aq = bi
		goto A
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
D:
	cw = 0
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	if as != 0 {
		goto I
	}
	bk = 19624704
J:
	*(*int32)(unsafe.Add(a, _consts[15])) = bk
	if as != 0 {
		ca = b
		goto K
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cx != 1 {
		F = b
		goto k
	}
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cy&1 != 0 {
		F = b
		goto k
	}
	cz = 0
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(bl)
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn2442(m, w, bl)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[20]))
	if cA != 0 {
		goto L
	}
	Fn2428(m, 19626840)
	a = m.M
L:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[21]))
	if cC == cB {
		goto a
	}
	Fn2442(m, w, 1)
	a = m.M
	if w == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	if bm == 0 {
		goto l
	}
	c = bm
M:
	bn = *(*int32)(unsafe.Add(a, uint32(c+188)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c+192))))
	if cE != 1 {
		goto N
	}
	if c == 17089216 {
		goto f
	}
	Fn2497(m, c)
	a = m.M
	if c == 17089216 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if bp == c {
		goto e
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[19]))
	if c != cG {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bp
O:
	bq = bo + 16
	br = bq
	at = cF
P:
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	if p == c {
		goto Q
	}
	if p != 0 {
		br = p + 188
		at = p
		goto P
	}
Q:
	if p != c {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+188)))
	if at == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at+188))) = bs
m:
	q = (c + -1) & -4194304
	if q == 0 {
		goto e
	}
	bt = q + int32(uint32(c-q)>>15)*60
	cH = *(*int32)(unsafe.Add(a, uint32(bt+128)))
	x = bt - cH
	au = x + 124
	cI = *(*int32)(unsafe.Add(a, uint32(q+120)))
	if cI != 19624704 {
		goto S
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+138))))
	if cJ != 0 {
		goto T
	}
	bu = x + 144
	cK = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	*(*int32)(unsafe.Add(a, uint32(bu))) = c
	bv = x + 148
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	bw = cL + -1
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(bw)
	if bw&65535 != 0 {
		goto e
	}
	Fn2432(m, au)
	a = m.M
f:
	if bn != 0 {
		c = bn
		goto M
	}
l:
	bx = 0
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	if av == bx {
		bR = bx
		goto U
	}
	by = 0
	aw = by
	r = by
V:
	bz = r << 2
	d = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23])))
	if d == 0 {
		aJ = aw
		goto W
	}
	bA = d + 24
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cM == 0 {
		aE = r
		goto n
	}
	bB = d + 20
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 2 < uint32(cN+-3) {
		aE = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23]))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(bA)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cP = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	dN = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	e = cO << 22
	ay = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if 2 < uint32(bC+-3) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az != 0 {
		j = az
		goto o
	}
	if 524287 < uint32(e) {
		goto X
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cQ != 0 {
		goto Y
	}
	bD = 4096
Z:
	i = bD
h:
	if uint32(e) < uint32(i^-1) {
		goto aa
	}
	j = e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aA != ax {
		goto ab
	}
	y = ax
	aB = j
	s = j
ac:
	if bC != 4 {
		goto ad
	}
	if y == 0 {
		goto c
	}
	if uint32(s) < 1073741824 {
		goto c
	}
	aC = y
	aD = s
ae:
	if aC == 0 {
		goto p
	}
	cR = 0
	dP = *(*int64)(unsafe.Add(a, _consts[25]))
	aX = dP + -1073741824
	*(*int64)(unsafe.Add(a, _consts[25])) = aX
	dQ = *(*int64)(unsafe.Add(a, _consts[26]))
	H = dQ
af:
	if aX <= H {
		goto ag
	}
	cS = 0
	I = *(*int64)(unsafe.Add(a, _consts[26]))
	if I == H {
		goto ah
	}
	cb = I
ai:
	*(*int64)(unsafe.Add(a, _consts[26])) = cb
	if I != H {
		H = I
		goto af
	}
ag:
	cT = 0
	dR = *(*int64)(unsafe.Add(a, _consts[27]))
	aY = dR + -1073741824
	*(*int64)(unsafe.Add(a, _consts[27])) = aY
	dS = *(*int64)(unsafe.Add(a, _consts[28]))
	J = dS
aj:
	if aY <= J {
		goto p
	}
	cU = 0
	K = *(*int64)(unsafe.Add(a, _consts[28]))
	if K == J {
		goto ak
	}
	cc = K
al:
	*(*int64)(unsafe.Add(a, _consts[28])) = cc
	if K != J {
		J = K
		goto aj
	}
p:
	bH = 1073741824
	if aD < bH {
		aC = aC + bH
		aD = aD + -1073741824
		goto ae
	}
c:
	aE = aw
n:
	bI = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if 2 < uint32(bI+-3) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if aF != 0 {
		t = aF
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if 524287 < uint32(f) {
		goto am
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cZ != 0 {
		goto an
	}
	bJ = 4096
ao:
	l = bJ
i:
	if uint32(l^-1) <= uint32(f) {
		t = f
		goto q
	}
	t = (f + l + -1) & (0 - l)
q:
	bL = 0
	bM = d - k
	if aF != 0 {
		goto ap
	}
	bN = bM
aq:
	c0 = base.B2i32(d == k)
	if d == k {
		goto ar
	}
	bO = bN
as:
	z = t + bO
	if d == k {
		goto at
	}
	A = k
au:
	if bI != 4 {
		goto av
	}
	if A == 0 {
		goto d
	}
	if uint32(z) < 1073741824 {
		goto d
	}
	aG = z
	aH = A
aw:
	if aH == 0 {
		goto r
	}
	c1 = 0
	dX = *(*int64)(unsafe.Add(a, _consts[25]))
	a1 = dX + -1073741824
	*(*int64)(unsafe.Add(a, _consts[25])) = a1
	dY = *(*int64)(unsafe.Add(a, _consts[26]))
	Q = dY
ax:
	if a1 <= Q {
		goto ay
	}
	c2 = 0
	R = *(*int64)(unsafe.Add(a, _consts[26]))
	if R == Q {
		goto az
	}
	cf = R
aA:
	*(*int64)(unsafe.Add(a, _consts[26])) = cf
	if R != Q {
		Q = R
		goto ax
	}
ay:
	c3 = 0
	dZ = *(*int64)(unsafe.Add(a, _consts[27]))
	a2 = dZ + -1073741824
	*(*int64)(unsafe.Add(a, _consts[27])) = a2
	d0 = *(*int64)(unsafe.Add(a, _consts[28]))
	S = d0
aB:
	if a2 <= S {
		goto r
	}
	c4 = 0
	T = *(*int64)(unsafe.Add(a, _consts[28]))
	if T == S {
		goto aC
	}
	cg = T
aD:
	*(*int64)(unsafe.Add(a, _consts[28])) = cg
	if T != S {
		S = T
		goto aB
	}
r:
	bP = 1073741824
	if aG < bP {
		aG = aG + -1073741824
		aH = aH + bP
		goto aw
	}
d:
	aJ = aE
W:
	bQ = r + 1
	if bQ != av {
		aw = aJ
		r = bQ
		goto V
	}
	bR = aJ
U:
	c9 = 0
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	if bS == av {
		goto aE
	}
	bT = bS
aF:
	*(*int32)(unsafe.Add(a, _consts[22])) = bT
	bU = 1
	Fn2472(m, bU, bU)
	a = m.M
	bV = 0
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bV
	if g == bV {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	d5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	bW = 3988
	aK = b + 32
	bX = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if 2 < uint32(bX+-3) {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 0 {
		n = aL
		goto s
	}
	db = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if db != 0 {
		goto aG
	}
	B = 4096
aH:
	if uint32(bW) < uint32(B^-1) {
		goto aI
	}
	n = bW
s:
	aM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aM != g {
		goto aJ
	}
	C = g
	aN = n
	u = n
aK:
	if bX != 4 {
		goto aL
	}
	if C == 0 {
		goto b
	}
	if uint32(u) < 1073741824 {
		goto b
	}
	aO = C
	aP = u
aM:
	if aO == 0 {
		goto t
	}
	dc = 0
	d7 = *(*int64)(unsafe.Add(a, _consts[25]))
	a5 = d7 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[25])) = a5
	d8 = *(*int64)(unsafe.Add(a, _consts[26]))
	Y = d8
aN:
	if a5 <= Y {
		goto aO
	}
	dd = 0
	Z = *(*int64)(unsafe.Add(a, _consts[26]))
	if Z == Y {
		goto aP
	}
	cj = Z
aQ:
	*(*int64)(unsafe.Add(a, _consts[26])) = cj
	if Z != Y {
		Y = Z
		goto aN
	}
aO:
	de = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[27]))
	a6 = d9 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[27])) = a6
	ea = *(*int64)(unsafe.Add(a, _consts[28]))
	aa = ea
aR:
	if a6 <= aa {
		goto t
	}
	df = 0
	ab = *(*int64)(unsafe.Add(a, _consts[28]))
	if ab == aa {
		goto aS
	}
	ck = ab
aT:
	*(*int64)(unsafe.Add(a, _consts[28])) = ck
	if ab != aa {
		aa = ab
		goto aR
	}
t:
	b0 = 1073741824
	if aP < b0 {
		aO = aO + b0
		aP = aP + -1073741824
		goto aM
	}
b:
	b1 = 0
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b1
	if h == b1 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dk
	ef = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eg
	b2 = 3988
	aQ = b + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if 2 < uint32(b3+-3) {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR != 0 {
		o = aR
		goto u
	}
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dl != 0 {
		goto aU
	}
	D = 4096
aV:
	if uint32(b2) < uint32(D^-1) {
		goto aW
	}
	o = b2
u:
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aS != h {
		goto aX
	}
	E = h
	aT = o
	v = o
aY:
	if b3 != 4 {
		goto aZ
	}
	if E == 0 {
		goto a
	}
	if uint32(v) < 1073741824 {
		goto a
	}
	aU = E
	aV = v
a0:
	if aU == 0 {
		goto v
	}
	dm = 0
	eh = *(*int64)(unsafe.Add(a, _consts[25]))
	a9 = eh + -1073741824
	*(*int64)(unsafe.Add(a, _consts[25])) = a9
	ei = *(*int64)(unsafe.Add(a, _consts[26]))
	ag = ei
a1:
	if a9 <= ag {
		goto a2
	}
	dn = 0
	ah = *(*int64)(unsafe.Add(a, _consts[26]))
	if ah == ag {
		goto a3
	}
	cn = ah
a4:
	*(*int64)(unsafe.Add(a, _consts[26])) = cn
	if ah != ag {
		ag = ah
		goto a1
	}
a2:
	do = 0
	ej = *(*int64)(unsafe.Add(a, _consts[27]))
	ba = ej + -1073741824
	*(*int64)(unsafe.Add(a, _consts[27])) = ba
	ek = *(*int64)(unsafe.Add(a, _consts[28]))
	ai = ek
a5:
	if ba <= ai {
		goto v
	}
	dp = 0
	aj = *(*int64)(unsafe.Add(a, _consts[28]))
	if aj == ai {
		goto a6
	}
	co = aj
a7:
	*(*int64)(unsafe.Add(a, _consts[28])) = co
	if aj != ai {
		ai = aj
		goto a5
	}
v:
	b6 = 1073741824
	if aV < b6 {
		aU = aU + b6
		aV = aV + -1073741824
		goto a0
	}
a:
	du = *(*int32)(unsafe.Add(a, _consts[31]))
	if du != 0 {
		goto a8
	}
	Fn2428(m, 19626420)
	a = m.M
a8:
	dv = *(*int32)(unsafe.Add(a, _consts[32]))
	if dv != 0 {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, _consts[33]))
	if dw != 0 {
		goto ba
	}
	Fn2428(m, 19626440)
	a = m.M
ba:
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[34]))
	if dy == dx {
		goto bb
	}
a9:
	b7 = 0
	Fn2492(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if b8 == 1 {
		goto j
	}
	if b8 == 19624704 {
		goto j
	}
	Fn2450(m, 19927864)
	a = m.M
	dz = 0
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
	if aW != 0 {
		goto bc
	}
	b9 = 19624704
bd:
	*(*int32)(unsafe.Add(a, _consts[35])) = b9
	if aW != 0 {
		goto be
	}
	Fn2493(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(dA) < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
be:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = dB
j:
	dC = Fn2494(m)
	a = m.M
	if dC != 0 {
		goto bf
	}
	dD = 0
	ep = *(*int64)(unsafe.Add(a, _consts[37]))
	bd = ep + 1
	*(*int64)(unsafe.Add(a, _consts[37])) = bd
	eq = *(*int64)(unsafe.Add(a, _consts[38]))
	ao = eq
bg:
	if bd <= ao {
		goto bh
	}
	dE = 0
	ap = *(*int64)(unsafe.Add(a, _consts[38]))
	if ap == ao {
		goto bi
	}
	cr = ap
bj:
	*(*int64)(unsafe.Add(a, _consts[38])) = cr
	if ap != ao {
		ao = ap
		goto bg
	}
bh:
	dF = 0
	er = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = er + 1
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = dG + 1
bf:
	dH = *(*int32)(unsafe.Add(a, _consts[19]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Fn2491(m, dI+480)
	a = m.M
	Fn2528(m, 19620544, b7, b7)
	a = m.M
bb:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b))) = dK
	Fn2464(m, 17032672, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(dJ)
	F = b
k:
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(dL) < 2 {
		G = F
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	ca = F
K:
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dM
	G = ca
g:
	m.G0 = G + 80
	return
B:
	bg = ar
	goto C
E:
	cv = Fn9187(m, 0)
	a = m.M
	goto F
G:
	bi = bh
	goto H
I:
	bk = as
	goto J
N:
	Fn2497(m, c)
	a = m.M
	goto f
e:
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs
	goto m
S:
	Fn2431(m, au, q, c)
	a = m.M
	goto e
T:
	Fn2430(m, au, c)
	a = m.M
	goto f
X:
	if 2097152 <= uint32(e) {
		goto bk
	}
	i = 65536
	goto h
Y:
	bD = 65536
	goto Z
bk:
	if !(8388608 <= uint32(e)) {
		i = 262144
		goto h
	}
	if uint32(e) < 33554432 {
		goto bl
	}
	bE = 4194304
bm:
	i = bE
	goto h
bl:
	bE = 1048576
	goto bm
aa:
	j = (e + i + -1) & (0 - i)
	goto o
ab:
	bF = ax - aA
	if az != 0 {
		goto bn
	}
	bG = bF
bo:
	y = aA
	aB = j - bF
	s = bG + j
	goto ac
bn:
	bG = 0
	goto bo
ad:
	if y == 0 {
		goto c
	}
	if aB == 0 {
		goto w
	}
	cV = 0
	dT = *(*int64)(unsafe.Add(a, _consts[25]))
	aZ = dT - base.I64_extend_i32_u(aB)
	*(*int64)(unsafe.Add(a, _consts[25])) = aZ
	dU = *(*int64)(unsafe.Add(a, _consts[26]))
	L = dU
bp:
	if aZ <= L {
		goto w
	}
	cW = 0
	N = *(*int64)(unsafe.Add(a, _consts[26]))
	if N == L {
		goto bq
	}
	cd = N
br:
	*(*int64)(unsafe.Add(a, _consts[26])) = cd
	if N != L {
		L = N
		goto bp
	}
w:
	if s == 0 {
		goto c
	}
	cX = 0
	dV = *(*int64)(unsafe.Add(a, _consts[27]))
	a0 = dV - base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, _consts[27])) = a0
	dW = *(*int64)(unsafe.Add(a, _consts[28]))
	O = dW
bs:
	if a0 <= O {
		goto c
	}
	cY = 0
	P = *(*int64)(unsafe.Add(a, _consts[28]))
	if P == O {
		goto bt
	}
	ce = P
bu:
	*(*int64)(unsafe.Add(a, _consts[28])) = ce
	if P != O {
		O = P
		goto bs
	}
	goto c
ah:
	cb = aX
	goto ai
ak:
	cc = aY
	goto al
bq:
	cd = aZ
	goto br
bt:
	ce = a0
	goto bu
am:
	if 2097152 <= uint32(f) {
		goto bv
	}
	l = 65536
	goto i
an:
	bJ = 65536
	goto ao
bv:
	if !(8388608 <= uint32(f)) {
		l = 262144
		goto i
	}
	if uint32(f) < 33554432 {
		goto bw
	}
	bK = 4194304
bx:
	l = bK
	goto i
bw:
	bK = 1048576
	goto bx
ap:
	bN = bL
	goto aq
ar:
	bO = bL
	goto as
at:
	A = d
	goto au
av:
	if A == 0 {
		goto d
	}
	if d == k {
		goto by
	}
	aI = bM
bz:
	if t == aI {
		goto x
	}
	c5 = 0
	d1 = *(*int64)(unsafe.Add(a, _consts[25]))
	a3 = d1 - base.I64_extend_i32_u(t-aI)
	*(*int64)(unsafe.Add(a, _consts[25])) = a3
	d2 = *(*int64)(unsafe.Add(a, _consts[26]))
	U = d2
bA:
	if a3 <= U {
		goto x
	}
	c6 = 0
	V = *(*int64)(unsafe.Add(a, _consts[26]))
	if V == U {
		goto bB
	}
	ch = V
bC:
	*(*int64)(unsafe.Add(a, _consts[26])) = ch
	if V != U {
		U = V
		goto bA
	}
x:
	if z == 0 {
		goto d
	}
	c7 = 0
	d3 = *(*int64)(unsafe.Add(a, _consts[27]))
	a4 = d3 - base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(a, _consts[27])) = a4
	d4 = *(*int64)(unsafe.Add(a, _consts[28]))
	W = d4
bD:
	if a4 <= W {
		goto d
	}
	c8 = 0
	X = *(*int64)(unsafe.Add(a, _consts[28]))
	if X == W {
		goto bE
	}
	ci = X
bF:
	*(*int64)(unsafe.Add(a, _consts[28])) = ci
	if X != W {
		W = X
		goto bD
	}
	goto d
az:
	cf = a1
	goto aA
aC:
	cg = a2
	goto aD
by:
	aI = 0
	goto bz
bB:
	ch = a3
	goto bC
bE:
	ci = a4
	goto bF
aE:
	bT = bR
	goto aF
aG:
	B = 65536
	goto aH
aI:
	n = (B + 3987) & (0 - B)
	goto s
aJ:
	bY = g - aM
	if aL != 0 {
		goto bG
	}
	bZ = bY
bH:
	C = aM
	aN = n - bY
	u = bZ + n
	goto aK
bG:
	bZ = 0
	goto bH
aL:
	if C == 0 {
		goto b
	}
	if aN == 0 {
		goto y
	}
	dg = 0
	eb = *(*int64)(unsafe.Add(a, _consts[25]))
	a7 = eb - base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, _consts[25])) = a7
	ec = *(*int64)(unsafe.Add(a, _consts[26]))
	ac = ec
bI:
	if a7 <= ac {
		goto y
	}
	dh = 0
	ad = *(*int64)(unsafe.Add(a, _consts[26]))
	if ad == ac {
		goto bJ
	}
	cl = ad
bK:
	*(*int64)(unsafe.Add(a, _consts[26])) = cl
	if ad != ac {
		ac = ad
		goto bI
	}
y:
	if u == 0 {
		goto b
	}
	di = 0
	ed = *(*int64)(unsafe.Add(a, _consts[27]))
	a8 = ed - base.I64_extend_i32_u(u)
	*(*int64)(unsafe.Add(a, _consts[27])) = a8
	ee = *(*int64)(unsafe.Add(a, _consts[28]))
	ae = ee
bL:
	if a8 <= ae {
		goto b
	}
	dj = 0
	af = *(*int64)(unsafe.Add(a, _consts[28]))
	if af == ae {
		goto bM
	}
	cm = af
bN:
	*(*int64)(unsafe.Add(a, _consts[28])) = cm
	if af != ae {
		ae = af
		goto bL
	}
	goto b
aP:
	cj = a5
	goto aQ
aS:
	ck = a6
	goto aT
bJ:
	cl = a7
	goto bK
bM:
	cm = a8
	goto bN
aU:
	D = 65536
	goto aV
aW:
	o = (D + 3987) & (0 - D)
	goto u
aX:
	b4 = h - aS
	if aR != 0 {
		goto bO
	}
	b5 = b4
bP:
	E = aS
	aT = o - b4
	v = b5 + o
	goto aY
bO:
	b5 = 0
	goto bP
aZ:
	if E == 0 {
		goto a
	}
	if aT == 0 {
		goto z
	}
	dq = 0
	el = *(*int64)(unsafe.Add(a, _consts[25]))
	bb = el - base.I64_extend_i32_u(aT)
	*(*int64)(unsafe.Add(a, _consts[25])) = bb
	em = *(*int64)(unsafe.Add(a, _consts[26]))
	ak = em
bQ:
	if bb <= ak {
		goto z
	}
	dr = 0
	al = *(*int64)(unsafe.Add(a, _consts[26]))
	if al == ak {
		goto bR
	}
	cp = al
bS:
	*(*int64)(unsafe.Add(a, _consts[26])) = cp
	if al != ak {
		ak = al
		goto bQ
	}
z:
	if v == 0 {
		goto a
	}
	ds = 0
	en = *(*int64)(unsafe.Add(a, _consts[27]))
	bc = en - base.I64_extend_i32_u(v)
	*(*int64)(unsafe.Add(a, _consts[27])) = bc
	eo = *(*int64)(unsafe.Add(a, _consts[28]))
	am = eo
bT:
	if bc <= am {
		goto a
	}
	dt = 0
	an = *(*int64)(unsafe.Add(a, _consts[28]))
	if an == am {
		goto bU
	}
	cq = an
bV:
	*(*int64)(unsafe.Add(a, _consts[28])) = cq
	if an != am {
		am = an
		goto bT
	}
	goto a
a3:
	cn = a9
	goto a4
a6:
	co = ba
	goto a7
bR:
	cp = bb
	goto bS
bU:
	cq = bc
	goto bV
bc:
	b9 = aW
	goto bd
bi:
	cr = bd
	goto bj
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, b, S, T, U, c, f, ba, V, t, q, u, p, v, W, X int32
	var n, r, Y, w, x, Z, aa, ab, y, ac, bb, ad, z, A, ae, af int32
	var B, C, ag, ah, ai, D, aj, bc, ak, E, F, al, bd, be, am, an int32
	var h, ao, ap, aq, G, ar, bf, s, H, g, as, at, bg, au, I, av int32
	var J, bh, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, K, aG, aH, aI int32
	var i, aJ, d, bi, l, bj, aK, aL, o, bk, aM, bl, aN, L, aO, aP int32
	var aQ, aR, N, aS, O, aT, bm, P, aU, aV, j, aW, aX, Q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, bn, a6, bo, a7, bp, R, bq, a8, br, e int32
	var bs, bt, bu, bv, bw, bx, by, bz, k int64
	_ = bl
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	if l0 != l1 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = l0 + 8
	U = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	f = l0 + 32
	if c != f {
		V = c
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if ba < 1 {
		t = c
		goto v
	}
	bs = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	V = b
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	t = V
v:
	if S < 1 {
		goto w
	}
	q = S
	u = t
x:
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	if p == 0 {
		n = q
		goto c
	}
	if p == 19635428 {
		n = q
		goto c
	}
	v = q + -1
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		n = v
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		n = v
		goto c
	}
	Fn2323(m, p)
	a = m.M
	n = v
c:
	if 0 < n {
		q = n
		u = u + 8
		goto x
	}
w:
	if c == f {
		goto y
	}
	Fn2582(m, t)
	a = m.M
y:
	e = 0
a:
	m.G0 = b + 64
	return e
t:
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 19634640 {
		goto e
	}
	if r == 19635216 {
		goto e
	}
	Y = 19634640
	w = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if w != 0 {
		goto z
	}
	x = r
A:
	if x != Y {
		goto B
	}
	A = 1
j:
	if A != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = 19635216
	B = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	if B != 0 {
		goto C
	}
	C = ae
D:
	if C != af {
		goto E
	}
	F = 1
k:
	if F == 0 {
		goto F
	}
e:
	al = 12
	bd = *(*int32)(unsafe.Add(a, uint32(l1+al)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	if bd>>3 <= be {
		goto G
	}
	am = Fn2705(m, l0, l1)
	a = m.M
	if am != 0 {
		h = am
		goto f
	}
	e = -1
	goto a
d:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(int32(uint32(bq)>>2)) < uint32(bp-R) {
		goto H
	}
	e = 0
	goto a
F:
	aI = -1
	i = Fn591(m, l1)
	a = m.M
	if i == 0 {
		e = aI
		goto a
	}
	aJ = Fn592(m, i)
	a = m.M
	if aJ == 0 {
		goto l
	}
	d = aJ
I:
	bi = m.G0
	l = bi - 16
	m.G0 = l
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj != 19646544 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aK != -1 {
		aP = aK
		goto m
	}
J:
	aL = Fn2347(m, d)
	a = m.M
	if aL != -1 {
		aP = aL
		goto m
	}
	o = Fn4477(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if bk == aM {
		goto K
	}
	Fn4456(m, o)
	a = m.M
	j = -1
b:
	m.G0 = l + 16
	if -1 < j {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto n
	}
	Fn2323(m, i)
	a = m.M
n:
	Q = -1
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		e = Q
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		e = Q
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = Q
	goto a
g:
	A = z
	goto j
z:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ab < 1 {
		z = aa
		goto g
	}
	y = w + 16
	ac = ab
M:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if bb == Y {
		goto N
	}
	ad = ac + -1
	if ad == 0 {
		z = aa
		goto g
	}
	y = y + 4
	ac = ad
	goto M
O:
	z = 0
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if Z != 0 {
		x = Z
		goto A
	}
	goto O
N:
	A = 1
	goto j
h:
	F = E
	goto k
C:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if ai < 1 {
		E = ah
		goto h
	}
	D = B + 16
	aj = ai
P:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if bc == af {
		goto Q
	}
	ak = aj + -1
	if ak == 0 {
		E = ah
		goto h
	}
	D = D + 4
	aj = ak
	goto P
R:
	E = 0
	goto h
E:
	ag = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ag != 0 {
		C = ag
		goto D
	}
	goto R
Q:
	F = 1
	goto k
f:
	ao = h + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap < 0 {
		goto o
	}
	aq = l0 + 12
	G = 0
	ar = ap
S:
	bf = *(*int32)(unsafe.Add(a, uint32(h+20)))
	s = bf + G<<3
	H = G
T:
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
		goto U
	}
	if g != 19635428 {
		goto V
	}
U:
	as = H + 1
	if as <= ar {
		s = s + 8
		H = as
		goto T
	}
o:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
	goto d
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		h = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	h = l1
	goto f
W:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	K = -1
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		e = K
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		e = K
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = K
	goto a
V:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
X:
	bg = *(*int32)(unsafe.Add(a, uint32(s+4)))
	au = Fn2663(m, l0, g, bg, b)
	a = m.M
	if au < 0 {
		goto W
	}
	if au == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	av = -1
	*(*int32)(unsafe.Add(a, uint32(I+4))) = av
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 19635428
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bh + av
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	if ax != 0 {
		goto i
	}
	Fn2323(m, J)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	aA = H + 1
	aB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aA <= aB {
		G = aA
		ar = aB
		goto S
	}
	goto o
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto r
	}
	Fn2323(m, i)
	a = m.M
r:
	a5 = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if a6 == a5 {
		a7 = a5
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = bo
Y:
	if a7 != 0 {
		e = aI
		goto a
	}
	goto d
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto s
	}
	Fn2323(m, d)
	a = m.M
s:
	a2 = Fn592(m, i)
	a = m.M
	if a2 != 0 {
		d = a2
		goto I
	}
	goto l
m:
	aQ = 0
	aR = Fn2663(m, l0, d, aP, l+12)
	a = m.M
	if aQ <= aR {
		goto Z
	}
	j = -1
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	bl = Fn4454(m, aM, 17017394, l)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		j = -1
		goto b
	}
	L = -1
	aO = aN + L
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		j = L
		goto b
	}
	Fn2323(m, o)
	a = m.M
	j = L
	goto b
Z:
	if aR == 0 {
		j = aQ
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(N+4))) = aS
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 19635428
	aT = l0 + 12
	bm = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bm + aS
	P = 1
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		j = P
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	if aV != 0 {
		j = P
		goto b
	}
	Fn2323(m, O)
	a = m.M
	j = P
	goto b
H:
	if 50000 < R {
		goto aa
	}
	a8 = 2
ab:
	br = Fn2658(m, l0, R<<(uint(a8)%32))
	a = m.M
	e = br
	goto a
aa:
	a8 = 1
	goto ab
}
func Fn2888(m *base.Module, l0 int32) {
	a := m.M
	var aU, k, b, aV, aW, aX, J, aY, K, L, t, N, O, u, l, aZ int32
	var a0, P, Q, R, v, S, w, a1, T, U, a2, a3, a4, V, a5, a6 int32
	var a7, W, x, a8, y, a9, ba, bb, X, Y, Z, aa, f, g, bc, ab int32
	var ac, bd, be, bf, ad, ae, af, bg, bh, bi, ag, bj, bk, ah, bl, bm int32
	var ai, bn, aj, ak, al, am, h, i, bo, an, bp, bq, br, ao, ap, aq int32
	var bs, bt, bu, ar, bv, bw, bx, by, bz, bA, as, at, c, au, j, av int32
	var bB, bC, bD, bE, bF, z, n, bG, aw, A, bH, B, ax, d, C, ay int32
	var bI, bJ, bK, bL, bM, az, e, aA, bN, bO, bP, aB, bQ, bR, bS, bT int32
	var D, o, aC, aD, aE, E, aF, F, G, bU, bV, bW, H, p, bX, bY int32
	var aG, aH, aI, q, r, aJ, aK, s, aL, aM, aN, aO, aP, I, aQ, bZ int32
	var aR, b0, b1, aS, aT int32
	_ = bL
	aU = m.G0
	k = aU - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aV&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if aW == 0 {
		goto j
	}
	aX = Fn2331(m, l0)
	a = m.M
	if aX < 0 {
		goto a
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if J == 0 {
		goto k
	}
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aY {
		goto a
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if K != 1168 {
		O = b
		u = K
		goto l
	}
	L = b
m:
	t = *(*int32)(unsafe.Add(a, uint32(L+128)))
	N = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if N == 1168 {
		L = t
		goto m
	}
	O = t
	u = N
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aZ&2 == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O+84)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	if a0&512 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
a:
	m.G0 = k + 16
	return
i:
	R = l0 + -8
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	if v == 0 {
		goto o
	}
	S = -4
	w = l0 + S
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	T = a1 & S
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = v + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2&3 | T
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	V = a4 + 3824
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a5 + -1
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 & 1
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if a7 != 1168 {
		y = b
		goto p
	}
	W = b
q:
	x = *(*int32)(unsafe.Add(a, uint32(W+128)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if a8 == 1168 {
		W = x
		goto q
	}
	y = x
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if a9 != 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+188)))
	ah = base.B2i32(ba != 0)
s:
	bl = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if bl == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y+104)))
	if bm != 0 {
		goto e
	}
	Fn3649(m, l0)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if ai == 0 {
		goto t
	}
	bn = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	i = l0 + -4
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = am | bo&3
	an = aj + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = h
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn < bq {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = br & -4
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap + 4
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs&3 | ao
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = bu + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bv + -1
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bw & 1
t:
	if ah == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if bx == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(y+104)))
	if by != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+104)))
	as = l0 + bA
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto d
	}
	c = at
u:
	au = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	if j == 19619644 {
		B = c
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if -1 < bB {
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if bC&2 == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = Fn2834(m, bD, j)
	a = m.M
	z = bE + 24
w:
	n = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if bG != c {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = n
x:
	*(*int32)(unsafe.Add(a, uint32(au))) = 19619644
	aw = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A+24))) = n
y:
	if n == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n+20))) = A
z:
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	B = bH
v:
	if B != 0 {
		c = B
		goto u
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ax != 1168 {
		F = ax
		G = b
		goto A
	}
	d = b
B:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay+86))))
	if bI&128 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = Fn4454(m, bK, 16972574, k)
	a = m.M
	az = bJ
D:
	if C < 1 {
		goto g
	}
	e = az
	aA = C
E:
	bN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bN != 16 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if bO&1 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aB = l0 + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if bQ&16 == 0 {
		D = aB
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+20)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = aB + (bS*bT+3)&-4
F:
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	aE = aA + -1
	if aE != 0 {
		e = e + 20
		aA = aE
		goto E
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aF = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if aF == 1168 {
		d = E
		goto B
	}
	F = aF
	G = E
A:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if bU&16 == 0 {
		goto G
	}
	Fn2068(m, l0)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if aL&16384 == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	I = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = l0 + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bZ&3
	aR = aM + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
H:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if b1&2 == 0 {
		goto I
	}
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	if aL&512 != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto a
	}
	Fn2323(m, s)
	a = m.M
	goto a
n:
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
r:
	bb = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	g = l0 + -4
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa | bc&3
	ab = 1
	ac = X + 3824
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd + ab
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
	be = Fn2331(m, l0)
	a = m.M
	if be < bb {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bf & -4
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = ae + 4
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bg&3 | ad
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = bi + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + -1
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bk & 1
	ah = ab
	goto s
f:
	bF = *(*int32)(unsafe.Add(a, uint32(av+104)))
	z = j + bF
	goto w
C:
	bM = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	az = d + bM
	goto D
G:
	bV = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if bV == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G+144)))
	if bW != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H+144)))
	if p != 0 {
		goto J
	}
	q = 0
K:
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto c
J:
	if -1 < p {
		aI = p
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(H+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = aG >> 31
	aI = (bX+bY*(aG^aH-aH)+3)&-4 + p
L:
	q = l0 + aI
	goto K
I:
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, h, o, aU, w, G, H, p, T, U, k, I, f, aV, aW, aX int32
	var i, aY, aZ, a0, V, a1, x, W, l, a2, a3, y, X, a4, a5, J int32
	var a6, a7, K, Y, Z, d, L, N, a8, aa, z, ab, ac, q, ad, a9 int32
	var ae, A, af, ag, r, ah, ba, ai, B, aj, C, O, ak, s, al, D int32
	var bb, bc, bd, g, am, be, bf, bg, P, an, ao, E, ap, j, t, bh int32
	var bi, bj, bk, bl, bm, u, n, Q, bn, bo, aq, ar, as, bp, bq, v int32
	var at, br, au, F, av, aw, ax, e, ay, az, R, aA, aB, bs, bt, aC int32
	var aD, b, aE, bu, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var bv, aQ, bw, aR, aS, c int32
	_, _, _ = a1, bd, bg
	aT = m.G0
	h = aT - 48
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l1 + 16
	H = aU + o
j:
	p = 0
	T = 2
	U = Fn4625(m, G, o, l2, p, 19643264, T, T, p, p, h+32)
	a = m.M
	if U == p {
		c = p
		goto a
	}
	k = U
	I = H + -2
t:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&16 != 0 {
		goto u
	}
	aX = m.G0
	i = aX - 16
	m.G0 = i
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	if f != 19619644 {
		goto v
	}
	V = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(i))) = 16822677
	a1 = Fn4454(m, aY, 16823403, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = h + 48
	return c
s:
	w = l1 + 16
	if w == 0 {
		G = w
		H = o
		goto j
	}
	if o == 2 {
		k = w
		I = 0
		goto t
	}
	G = w
	H = o
	goto j
u:
	x = *(*int32)(unsafe.Add(a, uint32(k+4)))
	W = 0
	if I == W {
		u = f
		n = W
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if l != 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	j = a2
	t = 0
e:
	if j == 0 {
		goto k
	}
	if j == 19619644 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&16 != 0 {
		u = j
		n = t
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bk, 16878554)
	a = m.M
	c = bj
	goto a
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	V = a0
	goto w
d:
	Q = 19619644
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(bo+56)))
	if aq == bn {
		e = Q
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar == 1 {
		e = Q
		goto f
	}
	as = ar & -2
	bp = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bp == 19605664 {
		goto y
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	v = 0
z:
	if v != 0 {
		goto A
	}
	at = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	au = br + 88
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if F == at {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	if aw != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
g:
	e = Q
f:
	ay = 19642872
	az = 0
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	aA = *(*int32)(unsafe.Add(a, _consts[44]))
	if R&4 == az {
		aD = aA
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	bs = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = bs + bt
	aD = aA + aC<<2 + (aC+3)&-4 + 4
B:
	b = Fn4589(m, aD, (int32(uint32(R)>>14)&1+base.B2i32(R&24 != az))<<3)
	a = m.M
	if b == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ay
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < aE {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aE + 1
C:
	Fn2386(m, b)
	a = m.M
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bu&4 == 0 {
		goto l
	}
	Fn2054(m, b, ay)
	a = m.M
l:
	if b == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	if n == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	if x == aI {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = x
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
G:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = b + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = b + -4
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bv&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	aQ = aL + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = S
D:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		c = b
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		c = b
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = b
	goto a
k:
	u = f
	n = t
	goto d
H:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bm, 16901026)
	a = m.M
	c = bl
	goto a
x:
	if I == 1 {
		y = 0
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = a3
I:
	X = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(l+X)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&X == 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if J == 0 {
		j = y
		t = 0
		goto e
	}
	if J < 1 {
		j = y
		t = l
		goto e
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = l + 16
	Y = J
	Z = a6
J:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	if L != a8 {
		goto K
	}
	aa = d + 28
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	if z == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= ab {
		g = z
		goto b
	}
	C = z
	O = ab
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
	g = C
b:
	if g != 19642484 {
		goto M
	}
h:
	am = 0
	if Z == am {
		E = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = Fn4454(m, bf, 16842056, h)
	a = m.M
	c = be
	goto a
N:
	j = y
	t = l
	goto e
c:
	ap = Y + -1
	if ap != 0 {
		K = K + 4
		Y = ap
		Z = E
		goto J
	}
	goto N
M:
	P = 1
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		E = P
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		E = P
		goto c
	}
	Fn2323(m, g)
	a = m.M
	E = P
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = Fn4454(m, bc, 16959534, h+16)
	a = m.M
	c = bb
	goto a
i:
	if D != 0 {
		g = D
		goto b
	}
	c = 0
	goto a
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ak == 0 {
		goto h
	}
	s = Fn888(m, ak)
	a = m.M
	if s == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
p:
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	D = s
	goto i
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	if L != a9 {
		goto Q
	}
	ae = d + 16
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	if A == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af < 1073741824 {
		C = A
		O = af
		goto o
	}
	g = A
	goto b
L:
	ac = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ac == 0 {
		goto h
	}
	q = Fn888(m, ac)
	a = m.M
	if q == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = q
	D = q
	goto i
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	if L != ba {
		goto O
	}
	ai = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	if B == 0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= aj {
		g = B
		goto b
	}
	C = B
	O = aj
	goto o
R:
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ag == 0 {
		goto h
	}
	r = Fn888(m, ag)
	a = m.M
	if r == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	D = r
	goto i
A:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
S:
	e = v
	goto f
y:
	bq = *(*int32)(unsafe.Add(a, uint32(as+52)))
	v = bq
	goto z
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var by, o, C, al, p, bz, am, J, D, K, L, N, E, O, an, ao int32
	var g, P, q, bA, bB, bC, h, bD, bE, bF, ap, bG, Q, aq, R, S int32
	var ar, T, v, U, as, V, F, at, au, W, av, X, Y, Z, aw, aa int32
	var ax, ay, az, ab, aA, aB, bH, aC, r, s, w, t, x, aD, ac, aE int32
	var aF, bI, bJ, aG, ad, aH, bK, i, bL, bM, bN, bO, aI, aJ, aK, aL int32
	var bP, bQ, aM, bR, u, ae, j, y, aN, aO, af, ag, aP, aQ, aR, aS int32
	var aT, k, aU, aV, c, bS, z, bT, aW, aX, ah, bU, aY, aZ, A, a0 int32
	var ai, bV, a1, a2, a3, bW, bX, B, a4, bY, a5, G, a6, a7, a8, l int32
	var a9, bZ, f, aj, ba, bb, b0, b1, bc, bd, b, be, b2, bf, bg, bh int32
	var bi, H, bj, I, bk, bl, bm, bn, ak, bo, b3, bp, b4, b5, bq, br int32
	var n, bs, bt, bu, bv, d, bw, bx, e int32
	_ = bG
	by = m.G0
	o = by - 32
	m.G0 = o
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	al = 1
	if C < al {
		goto u
	}
	p = al
v:
	if l2 == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	am = bz + p
	K = am
	L = l1 + 16
	N = am + -1
i:
	E = 0
	O = 1
	an = Fn4625(m, L, C, l2, E, 19643932, O, O, E, O, o)
	a = m.M
	if an == E {
		e = E
		goto b
	}
	ao = K
	g = an
	P = N
x:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if bB&16 != 0 {
		goto y
	}
	bC = m.G0
	h = bC - 16
	m.G0 = h
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	if q != 19619644 {
		goto z
	}
	ap = 16896318
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(h))) = 16847979
	bG = Fn4454(m, bD, 16823403, h)
	a = m.M
	m.G0 = h + 16
	e = 0
b:
	m.G0 = o + 32
	return e
u:
	p = C
	goto v
w:
	J = p + -1
	D = l1 + 16
	if D == 0 {
		K = p
		L = D
		N = J
		goto i
	}
	if 0 < C {
		ao = p
		g = D
		P = J
		goto x
	}
	K = p
	L = D
	N = J
	goto i
y:
	Q = 0
	aq = 19642484
	if P != 0 {
		goto B
	}
	X = Q
	Y = aq
	Z = 19619644
j:
	aw = 0
	r = X
	s = Y
	w = Z
	t = aw
	x = aw
e:
	aD = 0
	ac = 1
	aE = 2147483647
	if l1 == aD {
		goto C
	}
	aF = 4
	bI = *(*int32)(unsafe.Add(a, uint32(l1+aF)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if bJ&aF != 0 {
		goto D
	}
C:
	Fn4503(m, 16937735, 557)
	a = m.M
	i = 0
E:
	if i == 0 {
		e = aD
		goto b
	}
	if r == 0 {
		goto k
	}
	if t == 0 {
		goto k
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bM, 16998221)
	a = m.M
	d = bL
a:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		e = d
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		e = d
		goto b
	}
	Fn2323(m, i)
	a = m.M
	e = d
	goto b
z:
	bE = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	ap = bF
	goto A
l:
	ay = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ay == 0 {
		aA = 0
		goto m
	}
	az = 0
	ab = Fn2345(m, ay)
	a = m.M
	if ab < az {
		e = az
		goto b
	}
	if 2 <= uint32(ax) {
		aA = ab
		goto m
	}
	r = aa
	s = F
	w = v
	t = ab
	x = 0
	goto e
B:
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if R != 0 {
		goto F
	}
	T = P
	v = 19619644
G:
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if U != 0 {
		goto H
	}
	V = T
	F = 19642484
I:
	at = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if at != 0 {
		goto J
	}
	aa = 0
	ax = V
	goto l
F:
	S = 0
	ar = ao + -2
	if ar == S {
		r = Q
		s = aq
		w = R
		t = S
		x = S
		goto e
	}
	T = ar
	v = R
	goto G
H:
	as = T + -1
	if as == 0 {
		X = Q
		Y = U
		Z = v
		goto j
	}
	V = as
	F = U
	goto I
J:
	au = 0
	W = Fn2345(m, at)
	a = m.M
	if W < au {
		e = au
		goto b
	}
	av = V + -1
	if av != 0 {
		aa = W
		ax = av
		goto l
	}
	X = W
	Y = F
	Z = v
	goto j
m:
	aB = 0
	bH = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aC = Fn2345(m, bH)
	a = m.M
	if aC < aB {
		e = aB
		goto b
	}
	r = aa
	s = F
	w = v
	t = aA
	x = aC
	goto e
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aE < aG {
		goto K
	}
	ad = aG
L:
	if ac < ad {
		goto M
	}
	aH = ac
N:
	bK = Fn2802(m, l1+20, aH-ac)
	a = m.M
	i = bK
	goto E
K:
	ad = aE
	goto L
M:
	aH = ad
	goto N
k:
	if t|r == 0 {
		goto O
	}
	if x != 0 {
		bN = 0
		bO = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, bO, 16997561)
		a = m.M
		d = bN
		goto a
	}
O:
	aI = 0
	if w == 19619644 {
		c = aI
		goto P
	}
	aJ = 0
	aK = 16995964
	aL = Fn9540(m, aK)
	a = m.M
	if -1 < aL {
		goto Q
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, bQ, 16876201)
	a = m.M
	u = bP
R:
	if u == 0 {
		d = aJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = u
	ae = 0
	j = Fn4798(m, 16879333)
	a = m.M
	if j == ae {
		k = ae
		goto c
	}
	y = Fn2348(m, j, 16872422)
	a = m.M
	if y != 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		k = ae
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	af = 0
	if aO == af {
		aT = af
		goto n
	}
	k = af
c:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	if k == 0 {
		d = aJ
		goto a
	}
	c = k
P:
	bS = *(*int32)(unsafe.Add(a, uint32(i+8)))
	switch bS {
	case 0:
		A = aI
		goto p
	case 1:
		goto T
	default:
	}
	if c == 0 {
		A = i
		goto p
	}
	ah = 0
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bU, 17000564)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		d = ah
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		d = ah
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = ah
	goto a
Q:
	aM = 0
	bR = Fn3308(m, aK, aL, 1, aM, aM)
	a = m.M
	u = bR
	goto R
n:
	Fn2323(m, j)
	a = m.M
	k = aT
	goto c
S:
	ag = Fn899(m, y, o+24, 2, 0)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2323(m, y)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		k = ag
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		k = ag
		goto c
	}
	aT = ag
	goto n
p:
	a0 = 0
	ai = 19619644
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	if a1 == a0 {
		l = ai
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if a2 == 1 {
		l = ai
		goto f
	}
	a3 = a2 & -2
	bW = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if bW == 19605664 {
		goto U
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	B = 0
V:
	if B != 0 {
		goto W
	}
	a4 = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = bY + 88
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	if G == a4 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2323(m, G)
	a = m.M
g:
	l = ai
f:
	a9 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	aj = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ba = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aj&4 == a9 {
		bd = ba
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+444)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	bc = b0 + b1
	bd = ba + bc<<2 + (bc+3)&-4 + 4
X:
	b = Fn4589(m, bd, (int32(uint32(aj)>>14)&1+base.B2i32(aj&24 != a9))<<3)
	a = m.M
	if b == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
Y:
	Fn2386(m, b)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if b2&4 == 0 {
		goto r
	}
	Fn2054(m, b, f)
	a = m.M
r:
	if b == 0 {
		n = a0
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bf + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if c == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
s:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if A == bh {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bi + 1
t:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aa:
	I = 0
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+3836)))
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = b + -8
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = b + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn | b3&3
	*(*uint8)(unsafe.Add(a, uint32(b+38))) = uint8(base.B2i32(x != H))
	*(*uint8)(unsafe.Add(a, uint32(b+37))) = uint8(base.B2i32(t != H))
	*(*uint8)(unsafe.Add(a, uint32(b+36))) = uint8(base.B2i32(r != H))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = I
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	bp = bk + 3824
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	b5 = Fn2354(m, b, 16943095, l)
	a = m.M
	if b5 <= -1 {
		goto ab
	}
	n = b
d:
	if c == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		d = n
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		d = n
		goto a
	}
	Fn2323(m, l)
	a = m.M
	d = n
	goto a
T:
	z = 0
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bT, 16924151)
	a = m.M
	if c == z {
		d = z
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		d = z
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		d = z
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = z
	goto a
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
ac:
	l = B
	goto f
U:
	bX = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	B = bX
	goto V
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		n = I
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		n = I
		goto d
	}
	Fn2323(m, b)
	a = m.M
	n = I
	goto d
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, g, as, y, bZ, at, au, Q, z, b0, av, A, B, b1, aw, ax int32
	var R, S, ay, T, b2, az, U, aA, f, C, aB, aC, aD, aE, V, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, W, X, Y, aM, aN, aO, aP, aQ int32
	var aR, aS, F, Z, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, aa, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ab, ac, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ad, ae, r, bk, bl, bm, bn, bo, bp, bq, af, br int32
	var bs, ag, bt, bu, bv, i, ah, cc, J, cd, ce, cf, bw, cg, bx, ai int32
	var by, bz, bA, bB, bC, bD, K, bE, aj, L, ch, ci, cj, ck, ak, al int32
	var bF, bG, bH, am, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, an, cr, bU, bV, bW, ao, ap, O, j, k, P, bX, cs, bY, aq int32
	ar = -1
	if l1 < l3 {
		b = ar
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = ar
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	S = l0
	ay = l1
	T = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b2 != R&255 {
		U = T
		goto h
	}
	az = T + 1
	if az != l4 {
		U = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	aq = P
w:
	if aq != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = R & 255
	bE = bD
	aj = bD
z:
	L = l0 + aj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ak = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	al = aj + 4
	if l1&-4 != al {
		bE = ak
		aj = al
		goto z
	}
	if bB == 0 {
		b = ak
		goto a
	}
	bF = ak
	bG = al
y:
	bH = bF
	am = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bJ = bH + base.B2i32(cl == R&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		am = am + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Y = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	V = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	W = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	X = D + 2
	if f&aC != X {
		V = V + -2
		D = X
		aF = W
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = W
		aR = E
		goto J
	}
	Y = X
	aM = W
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	Z = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	Q = 0
	if l1 == Q {
		A = Q
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = Q
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		S = S + 1
		ay = aA
		T = U
		goto r
	}
	b = U
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ad = bf
	ae = q
ad:
	if l3 == 2 {
		ag = ad
		bt = ae
		goto ae
	}
	r = bj
	bk = ad
	bl = ae
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	af = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = af
		goto af
	}
	ag = bs
	bt = af
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	aa = b8 - a6
	m.G0 = aa
	a7 = aa + 8
	Fn3509(m, l2, l3, a7)
	a = m.M
	b9 = Fn3510(m, l0, l1, a7)
	a = m.M
	m.G0 = aa + a6
	return b9
F:
	aJ = V
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Y ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn3508(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn3509(m, l2, l3, a8)
	a = m.M
	a9 = Fn3510(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ab = 1
at:
	ac = ba + l3 + bb
	bc = Fn3510(m, l0+ac, l1-ac, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ab + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ac
	bb = bc
	ab = bd
	goto at
au:
	I = ab
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ad = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	ae = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	af = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ah = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cf)%32))&1 == 0 {
		ai = l3
		goto l
	}
aB:
	ai = bt
l:
	by = -1
	bz = i - ai
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	ai = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return aq - l0
d:
	aq = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		ap = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		O = d
		goto m
	}
	N = c
	an = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = an
		goto c
	}
	bW = N + 4
	ao = an + -4
	if 3 < uint32(ao) {
		N = bW
		an = ao
		goto aG
	}
	ap = bW
	O = ao
m:
	if O == 0 {
		goto d
	}
	j = ap
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bq, c, W, au, s, t, j, B, av, aw, ax, C, br, ay, az int32
	var aA, g, D, E, F, aB, X, aC, aD, u, G, v, k, aE, aF, aG int32
	var H, bs, aH, aI, aJ, I, J, h, K, aK, bt, b, L, Y, Z, aa int32
	var aL, aM, aN, aO, aP, w, bu, aQ, aR, aS, i, aT, bv, N, bw, aU int32
	var aV, l, aW, O, x, ab, ac, bx, aX, aY, ad, e, n, y, ae, aZ int32
	var a0, a1, a2, o, by, P, af, a3, Q, z, R, ag, ah, p, bz, bA int32
	var a4, a5, S, bB, bC, a6, ai, bD, T, a7, a8, a9, aj, ak, ba, bb int32
	var U, bE, bc, V, bd, be, al, bf, am, bF, bG, bg, bh, bi, bj, A int32
	var bH, an, q, bk, ao, r, bI, bJ, bl, bm, ap, bn, aq, bK, bL, bo int32
	var bp, ar, as, d int32
	var f int64
	_, _, _ = br, bs, bt
	at = 0
	bq = m.G0
	c = bq - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	W = 1
	au = W
	s = at
	t = W
	j = W
	B = at
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2+au))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+s+B))))
	if uint32(av) < uint32(aw) {
		goto m
	}
	if av == aw {
		goto n
	}
	ax = 1
	g = t
	D = t + ax
	E = ax
	F = 0
c:
	aB = D + F
	if aB < l3 {
		au = aB
		s = g
		t = D
		j = E
		B = F
		goto l
	}
	X = 1
	aC = 0
	aD = X
	u = X
	G = aC
	v = aC
	k = X
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2+v+G))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aD))))
	if uint32(aF) <= uint32(aE) {
		goto p
	}
	aG = u + G + 1
	I = aG
	J = 0
	h = v
	K = aG - v
d:
	aK = I + J
	if aK < l3 {
		aD = aK
		u = I
		G = J
		v = h
		k = K
		goto o
	}
	bt = base.B2i32(h < g)
	if h < g {
		goto q
	}
	b = h
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	if h < g {
		goto s
	}
	L = K
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	Y = 0
	if b == Y {
		w = Y
		goto e
	}
	Z = l2
	aa = l2 + L
	aL = b
u:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aM != aN {
		goto v
	}
	aO = 1
	aP = aL + -1
	if aP != 0 {
		Z = Z + aO
		aa = aa + aO
		aL = aP
		goto u
	}
	w = Y
e:
	bu = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	if w == 0 {
		i = L
		goto w
	}
	aQ = l3 - b
	if aQ < b {
		goto x
	}
	aR = aQ
y:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	i = aS
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	aT = l3 + -1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aT))))
	N = 0
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l2+-2+N))))
	if (bw^bv)&63 != 0 {
		goto A
	}
	aU = 1 - N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	l = aU
B:
	aW = 255
	if uint32(l3) < uint32(aW) {
		goto C
	}
	O = aW
D:
	f = base.I64_extend_i32_u(O) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	x = c + 32
	ab = l3 - O
	ac = O + -1
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ab))))
	*(*uint8)(unsafe.Add(a, uint32(x+bx&63))) = uint8(ac)
	aX = ab + 1
	if aX < l3 {
		ab = aX
		ac = ac + -1
		goto E
	}
	aY = l + b
	if l3 < aY {
		goto F
	}
	ad = aY
G:
	e = l0 + l1
	n = -1
	y = l0 + l3 + n
	if w != 0 {
		goto H
	}
	if uint32(e) <= uint32(y) {
		d = n
		goto a
	}
	ae = l3 - i
	if ae < b {
		goto I
	}
	aZ = ae
J:
	a0 = 1
	a1 = aZ - b + a0
	a2 = 0
	o = y
f:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x+by&63))))
	af = o + P
	if P != 0 {
		goto K
	}
	a3 = 5
L:
	switch a3 {
	case 0:
		o = af
		goto f
	default:
		d = n
	case 5:
		goto M
	}
a:
	m.G0 = c + 96
	return d
m:
	aA = t + B + 1
	g = s
	D = aA
	E = aA - s
	F = 0
	goto c
n:
	C = B + 1
	br = base.B2i32(C == j)
	if C == j {
		goto N
	}
	ay = C
O:
	if C == j {
		goto P
	}
	az = 0
Q:
	g = s
	D = az + t
	E = j
	F = ay
	goto c
N:
	ay = 0
	goto O
P:
	az = j
	goto Q
p:
	if aF != aE {
		goto R
	}
	H = G + 1
	bs = base.B2i32(H == k)
	if H == k {
		goto S
	}
	aH = H
T:
	if H == k {
		goto U
	}
	aI = 0
V:
	I = aI + u
	J = aH
	h = v
	K = k
	goto d
R:
	aJ = 1
	I = u + aJ
	J = 0
	h = u
	K = aJ
	goto d
S:
	aH = 0
	goto T
U:
	aI = k
	goto V
q:
	b = g
	goto r
s:
	L = E
	goto t
v:
	w = aM - aN
	goto e
x:
	aR = b
	goto y
W:
	l = l3
	goto B
A:
	aV = N + -1
	if 0 < aT+aV {
		N = aV
		goto z
	}
	goto W
C:
	O = l3
	goto D
F:
	ad = l3
	goto G
g:
	d = Q + (a2 - l3) + 1 - l0
	goto a
H:
	if uint32(e) <= uint32(y) {
		d = n
		goto a
	}
	if i < l {
		goto X
	}
	ak = i
Y:
	ba = 0 - l3
	if b < l3 {
		goto Z
	}
	bb = -1
	U = y
h:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x+bE&63))))
	V = U + bc
	if bc != 0 {
		goto aa
	}
	bd = 17
ab:
	switch bd {
	case 0:
		U = V
		goto h
	default:
		d = bb
		goto a
	case 17:
		goto ac
	}
I:
	aZ = b
	goto J
M:
	Q = af
	z = 0
	R = o + (a0 - l3) + P
	ag = o + (a2 - b) + P + 1
ad:
	if z < b {
		goto ae
	}
	ah = z
af:
	if l3 <= ah {
		goto i
	}
	p = ah
ag:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2+p))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(R+p))))
	if bz != bA {
		goto ah
	}
	a4 = p + 1
	if l3 == a4 {
		goto i
	}
	p = a4
	goto ag
K:
	a3 = base.B2i32(uint32(e) <= uint32(af))
	goto L
j:
	if uint32(aj) < uint32(e) {
		o = aj
		goto f
	}
	d = n
	goto a
ai:
	aj = a9
	goto j
i:
	if b <= z {
		goto g
	}
	S = z
aj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+S))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R+S))))
	if bB != bC {
		goto ak
	}
	a6 = S + 1
	if b == a6 {
		goto g
	}
	S = a6
	goto aj
ae:
	ah = b
	goto af
ah:
	if p < ad {
		goto al
	}
	a5 = ag + p
am:
	aj = a5
	goto j
al:
	a5 = Q + l
	goto am
ak:
	ai = Q + i
	if uint32(e) <= uint32(ai) {
		d = n
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x+bD&63))))
	if T < a1 {
		goto an
	}
	a7 = T
ao:
	if T != 0 {
		goto ap
	}
	a8 = 0
aq:
	a9 = ai + a8
	if T == 0 {
		Q = a9
		z = ae
		R = R + i
		ag = ag + i
		goto ad
	}
	goto ai
an:
	a7 = a1
	goto ao
ap:
	a8 = a7
	goto aq
X:
	ak = l
	goto Y
b:
	d = as - l0
	goto a
Z:
	bj = -1
	A = y
k:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x+bH&63))))
	q = A + an
	if an != 0 {
		goto ar
	}
	bk = 17
as:
	switch bk {
	case 0:
		A = q
		goto k
	default:
		d = bj
		goto a
	case 17:
		goto at
	}
ac:
	be = V + ba + 1
	al = be
	bf = b
	am = l2
au:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bF != bG {
		goto av
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		as = be
		goto b
	}
	al = al + bg
	bf = bh
	am = am + bg
	goto au
aa:
	bd = base.B2i32(uint32(e) <= uint32(V))
	goto ab
av:
	bi = V + ak
	if uint32(bi) < uint32(e) {
		U = bi
		goto h
	}
	d = bb
	goto a
at:
	ao = q + ba + 1
	r = 0
aw:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b+r))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+(1-l3)+b+an+r))))
	if bI == bJ {
		goto ax
	}
	if b+r < ad {
		goto ay
	}
	bl = q + r + 1
az:
	ar = bl
aA:
	if uint32(ar) < uint32(e) {
		A = ar
		goto k
	}
	d = bj
	goto a
ar:
	bk = base.B2i32(uint32(e) <= uint32(q))
	goto as
aB:
	if b < 1 {
		as = ao
		goto b
	}
	ap = ao
	bn = b
	aq = l2
aC:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bK != bL {
		goto aD
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		as = ao
		goto b
	}
	ap = ap + bo
	bn = bp
	aq = aq + bo
	goto aC
ax:
	bm = r + 1
	if l3-b != bm {
		r = bm
		goto aw
	}
	goto aB
ay:
	bl = q + l
	goto az
aD:
	ar = q + ak
	goto aA
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, P, bA, y, Q, k, au, av, aw, bB, bC, z, bD, bE, bF, R int32
	var ax, bG, ay, bH, az, h, l, A, aA, bI, f, r, S, B, s, T int32
	var U, V, aB, W, bJ, bK, bL, C, aC, aD, bM, X, Y, D, E, aE int32
	var aF, Z, aG, F, aH, bN, aa, ab, aI, aJ, ac, aK, G, aL, bO, ad int32
	var ae, aM, aN, af, aO, H, aP, bP, ag, ah, aQ, e, I, aR, aS, bQ int32
	var aT, aU, aV, aW, aX, aY, aZ, t, a0, a1, bR, a2, ai, a3, bS, a4 int32
	var a5, u, a6, a7, n, a8, aj, a9, ba, bb, ak, v, J, K, L, o int32
	var bT, bU, bV, c, bW, bc, bd, bX, bY, al, bZ, b0, b1, b2, b, be int32
	var bf, b3, i, am, an, w, g, x, b4, b5, b6, j, b7, p, bg, ao int32
	var bh, ap, b8, bi, bj, aq, bk, ar, bl, bm, bn, N, O, bo, b9, as int32
	var bp, bq, br, at, bs, ca, bt, bu, bv, q, bw, bx, by, cb, cc, d int32
	bz = m.G0
	P = bz - 16
	m.G0 = P
	if l3 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = bA
j:
	k = 0
	au = Fn4625(m, l1, l2, k, l3, 19647884, k, 1, k, k, P+12)
	a = m.M
	if au == k {
		d = k
		goto a
	}
	av = au
	aw = Q
q:
	if l2 == 0-aw {
		h = 8
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = m.G0
	z = bC - 16
	m.G0 = z
	bD = Fn1789(m, bB, z+12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bE == 0 {
		R = bD
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, bF, 16788227)
	a = m.M
	R = -1
r:
	m.G0 = z + 16
	if R != -1 {
		h = R
		goto f
	}
	ax = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	if ay == ax {
		az = ax
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bH
s:
	if az == 0 {
		h = -1
		goto f
	}
	d = 0
a:
	m.G0 = P + 16
	return d
t:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = 0
	if l1 == y {
		Q = y
		goto j
	}
	if uint32(l2) < 2 {
		av = l1
		aw = y
		goto q
	}
	Q = y
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if A&32 == 0 {
		goto u
	}
	if A&64 != 0 {
		goto v
	}
	aA = 28
w:
	f = l0 + aA
x:
	if l < 1 {
		goto y
	}
	r = int32(uint32(A)>>2) & 7
	if h < 1 {
		goto z
	}
	S = 0
	B = S
	s = S
	T = f
	U = f
	V = S
	aB = l
	W = f
A:
	switch r + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	C = bL
k:
	if C == 9 {
		goto D
	}
	if s == 2147483647 {
		goto c
	}
	aC = 1
	aD = s + aC
	switch C + -10 {
	case 0, 3:
		goto E
	default:
		Y = B + aC
		D = aD
		E = V
	}
l:
	aE = aB + -1
	if aE != 0 {
		B = Y
		s = D
		T = T + 1
		U = U + 2
		V = E
		aB = aE
		W = W + 4
		goto A
	}
	e = D
	I = E
g:
	if I != 0 {
		goto F
	}
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aR != 19646544 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS <= 1073741823 {
		goto H
	}
	u = l0
e:
	d = u
	goto a
u:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = bI
	goto x
v:
	aA = 20
	goto w
c:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, cc, 16876284)
	a = m.M
	d = cb
	goto a
F:
	if r == 2 {
		goto I
	}
	a6 = 1114111
J:
	if r == 1 {
		goto K
	}
	a7 = a6
L:
	if A&64 != 0 {
		goto M
	}
	n = a7
N:
	if e != 0 {
		goto O
	}
	b = 19697544
b:
	if b != 0 {
		goto P
	}
	d = 0
	goto a
z:
	switch r + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	aN = 0
	af = f
	aO = l
	H = aN
	aP = aN
S:
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	if bP != 9 {
		goto T
	}
	ag = H
	ah = 1
U:
	aQ = aO + -1
	if aQ != 0 {
		af = af + 4
		aO = aQ
		H = ag
		aP = ah
		goto S
	}
	e = ag
	I = ah
	goto g
B:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	C = bK
	goto k
C:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	C = bJ
	goto k
D:
	bM = base.I32_rem_s(B, h)
	X = h - bM
	if X^2147483647 < s {
		goto c
	}
	Y = X + B
	D = X + s
	E = 1
	goto l
E:
	Y = 0
	D = aD
	E = V
	goto l
R:
	aJ = 0
	ac = f
	aK = l
	G = aJ
	aL = aJ
V:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bO != 9 {
		goto W
	}
	ad = G
	ae = 1
X:
	aM = aK + -1
	if aM != 0 {
		ac = ac + 2
		aK = aM
		G = ad
		aL = ae
		goto V
	}
	e = ad
	I = ae
	goto g
Q:
	aF = 0
	Z = f
	aG = l
	F = aF
	aH = aF
Y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN != 9 {
		goto Z
	}
	aa = F
	ab = 1
aa:
	aI = aG + -1
	if aI != 0 {
		Z = Z + 1
		aG = aI
		F = aa
		aH = ab
		goto Y
	}
	e = aa
	I = ab
	goto g
Z:
	if F == 2147483647 {
		goto c
	}
	aa = F + 1
	ab = aH
	goto aa
W:
	if G == 2147483647 {
		goto c
	}
	ad = G + 1
	ae = aL
	goto X
T:
	if H == 2147483647 {
		goto c
	}
	ag = H + 1
	ah = aP
	goto U
G:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if bQ&16 != 0 {
		goto ab
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	u = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS + 1
	u = l0
	goto e
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aU&64 != 0 {
		aZ = 127
		goto ac
	}
	aV = 2
	aW = int32(uint32(aU)>>(uint(aV)%32)) & 7
	if aW == aV {
		goto ad
	}
	aX = 1114111
ae:
	if aW == 1 {
		goto af
	}
	aY = aX
ag:
	aZ = aY
ac:
	t = Fn3297(m, aT, aZ)
	a = m.M
	if t != 0 {
		goto ah
	}
	u = 0
	goto e
ad:
	aX = 65535
	goto ae
af:
	aY = 255
	goto ag
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if a0&32 == 0 {
		goto ai
	}
	if a0&64 != 0 {
		goto aj
	}
	a1 = 28
ak:
	a2 = t + a1
al:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ai&32 == 0 {
		goto am
	}
	if ai&64 != 0 {
		goto an
	}
	a3 = 28
ao:
	a4 = l0 + a3
ap:
	a5 = int32(uint32(ai)>>2) & 7 * aT
	if a5 == 0 {
		goto aq
	}
	base.MemoryCopy(m, a2, a4, a5)
aq:
	u = t
	goto e
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(t+28)))
	a2 = bR
	goto al
aj:
	a1 = 20
	goto ak
am:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = bS
	goto ap
an:
	a3 = 20
	goto ao
P:
	be = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if be&32 == 0 {
		goto ar
	}
	if be&64 != 0 {
		goto as
	}
	bf = 28
at:
	i = b + bf
au:
	am = 0
	an = r + -1
	w = am
	g = am
	x = am
av:
	switch an {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	j = b6
m:
	if j != 9 {
		goto ay
	}
	if h < 1 {
		N = g
		O = x
		goto h
	}
	b7 = base.I32_rem_s(x, h)
	p = h - b7
	switch an {
	default:
	case 1:
		goto az
	case 2:
		goto t
	case 3:
		goto aA
	}
	if p == 0 {
		goto d
	}
	base.MemoryFill(m, i+g, int32(32), p)
d:
	N = p + g
	O = p + x
h:
	bo = w + 1
	if bo != l {
		w = bo
		g = N
		x = O
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch b9 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		d = b
		goto a
	}
I:
	a6 = 65535
	goto J
K:
	a7 = 255
	goto L
M:
	n = 127
	goto N
O:
	if 128 <= uint32(n) {
		goto aD
	}
	a8 = 1
	v = 20
	J = a8
	K = 0
	L = 64
	o = a8
i:
	if -1 < e {
		goto aE
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bU, 16782917)
	a = m.M
	b = bT
	goto b
aF:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, b2, 16782867)
	a = m.M
	b = b1
	goto b
aD:
	aj = 28
	if !(256 <= uint32(n)) {
		a9 = 1
		ba = 0
		v = aj
		J = a9
		K = ba
		L = ba
		o = a9
		goto i
	}
	if !(65536 <= uint32(n)) {
		bb = 0
		v = aj
		J = bb
		K = 1
		L = bb
		o = 2
		goto i
	}
	if 1114112 <= uint32(n) {
		goto aF
	}
	ak = 0
	v = aj
	J = ak
	K = ak
	L = ak
	o = 4
	goto i
aE:
	if !(uint32(e) < uint32(int32(uint32(v^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		bV = Fn4493(m)
		a = m.M
		b = bV
		goto b
	}
	c = Fn2589(m, v+o*(e+1))
	a = m.M
	if c == 0 {
		bW = Fn4493(m)
		a = m.M
		b = bW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = bc + 1
aG:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	bd = c + 16
	bX = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bX&-256 | o<<2 | L | 32
	if !(127 < uint32(n)) {
		bY = 0
		*(*uint8)(unsafe.Add(a, uint32(c+20+e))) = uint8(bY)
		b = c
		goto b
	}
	al = c + 28
	if J != 0 {
		bZ = 0
		*(*uint8)(unsafe.Add(a, uint32(al+e))) = uint8(bZ)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		b = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if K != 0 {
		b0 = 0
		*(*uint16)(unsafe.Add(a, uint32(al+e<<1))) = uint16(b0)
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(al+e<<2))) = 0
	b = c
	goto b
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = b3
	goto au
as:
	bf = 20
	goto at
ax:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1))))
	j = b5
	goto m
aw:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	j = b4
	goto m
ay:
	switch an {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i+g<<2))) = j
n:
	bm = 1
	bn = g + bm
	switch j + -10 {
	case 0, 3:
		goto aJ
	default:
		N = bn
		O = x + bm
		goto h
	}
aA:
	bj = 2
	aq = i + g<<(uint(bj)%32)
	bk = aq + p<<(uint(bj)%32)
	if uint32(bk) <= uint32(aq) {
		goto d
	}
	ar = aq
aK:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 32
	bl = ar + 4
	if uint32(bl) < uint32(bk) {
		ar = bl
		goto aK
	}
	goto d
az:
	bg = 1
	ao = i + g<<(uint(bg)%32)
	bh = ao + p<<(uint(bg)%32)
	if uint32(bh) <= uint32(ao) {
		goto d
	}
	ap = ao
aL:
	b8 = 32
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(b8)
	bi = ap + 2
	if uint32(bi) < uint32(bh) {
		ap = bi
		goto aL
	}
	goto d
aI:
	*(*uint16)(unsafe.Add(a, uint32(i+g<<1))) = uint16(j)
	goto n
aH:
	*(*uint8)(unsafe.Add(a, uint32(i+g))) = uint8(j)
	goto n
aJ:
	N = bn
	O = 0
	goto h
o:
	Fn2323(m, b)
	a = m.M
	d = by
	goto a
aC:
	at = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if at&28 == 4 {
		goto aM
	}
	d = b
	goto a
aB:
	as = 19697544
	if b == as {
		d = as
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		d = as
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = 19697544
	if bq == 0 {
		by = br
		goto o
	}
	d = br
	goto a
aM:
	if at&32 == 0 {
		goto aN
	}
	if at&64 != 0 {
		goto aO
	}
	bs = 28
aP:
	bt = b + bs
aQ:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto aR
	}
	q = bv*24 + 19724404
aS:
	if b == q {
		d = q
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		d = q
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		d = q
		goto a
	}
	by = q
	goto o
aN:
	ca = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bt = ca
	goto aQ
aO:
	bs = 20
	goto aP
aR:
	q = bv<<5 + 19723380
	goto aS
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, c, aZ, e, aa, ab, q, a0, a1, a2, i, a3, a4, a5, ac, a6 int32
	var r, a7, a8, a9, j, ba, bb, bc, ad, bd, k, l, be, s, t, bf int32
	var bg, ae, f, af, ag, ah, ai, aj, B, ak, bh, al, bi, b, C, bj int32
	var bk, am, an, bl, bm, ao, D, E, ap, bn, u, aq, bo, v, ar, as int32
	var at, F, w, x, y, bp, bq, br, G, d, bs, bt, bu, H, n, au int32
	var av, I, bv, bw, bx, aw, ax, by, J, ay, az, aA, aB, aC, bz, K int32
	var aD, bA, z, aE, bB, aF, L, N, O, bC, bD, bE, P, o, bF, Q int32
	var bG, bH, bI, aG, aH, bJ, R, aI, aJ, aK, bK, bL, aL, bM, g, bN int32
	var aM, bO, S, aN, bP, A, bQ, bR, bS, T, p, U, V, bT, bU, bV int32
	var aO, aP, bW, W, aQ, aR, X, Y, bX, bY, bZ, aS, aT, b0, Z, b1 int32
	var aU, aV, b2, aW, aX, h int32
	_, _ = a6, bd
	aY = m.G0
	c = aY - 16
	m.G0 = c
	if uint32(l2+-1) < 3 {
		goto t
	}
	aZ = Fn4626(m, 16811237, l2, 1, 3)
	a = m.M
	if aZ == 0 {
		goto c
	}
t:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = 0
	if l2 < 2 {
		k = aa
		l = aa
		goto d
	}
	ab = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&16 != 0 {
		goto u
	}
	a2 = m.G0
	i = a2 - 16
	m.G0 = i
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if q != 19619644 {
		goto v
	}
	ac = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(i))) = 16811237
	a6 = Fn4454(m, a3, 16823403, i)
	a = m.M
	m.G0 = i + 16
	h = 0
b:
	m.G0 = c + 16
	return h
c:
	h = 0
	goto b
d:
	be = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	if t == be {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = bg + -1
	Fn2386(m, t)
	a = m.M
	f = t
y:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	B = f + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = f + -4
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bh&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = af
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = af
	al = ag + 3824
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	b = f
z:
	if b == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 0 {
		goto A
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bj&16 != 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bk, 16789520)
	a = m.M
a:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
u:
	if l2 != 2 {
		goto C
	}
	k = q
	l = 0
	goto d
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ac = a5
	goto w
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		k = q
		l = r
		goto d
	}
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	if r != 19619644 {
		goto D
	}
	ad = 16896318
E:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16982293
	*(*int32)(unsafe.Add(a, uint32(j))) = 16811237
	bd = Fn4454(m, ba, 16823403, j)
	a = m.M
	m.G0 = j + 16
	h = 0
	goto b
D:
	bb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ad = bc
	goto E
x:
	ae = Fn4588(m, 19611248)
	a = m.M
	if ae != 0 {
		f = ae
		goto y
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto z
A:
	if C == 19611248 {
		goto e
	}
	if C == 19614240 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bL, 16795598)
	a = m.M
	goto a
B:
	am = 8
	an = *(*int32)(unsafe.Add(a, uint32(e+am)))
	bl = *(*int32)(unsafe.Add(a, uint32(k+am)))
	if an != bl {
		bm = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, bm, 16874550)
		a = m.M
		goto a
	}
	ao = 16
	D = *(*int32)(unsafe.Add(a, uint32(k+ao)))
	E = *(*int32)(unsafe.Add(a, uint32(e+ao)))
	if E&32 == 0 {
		goto F
	}
	if E&64 != 0 {
		goto G
	}
	ap = 28
H:
	u = e + ap
I:
	if D&32 == 0 {
		goto J
	}
	if D&64 != 0 {
		goto K
	}
	aq = 28
L:
	v = k + aq
M:
	if an < 1 {
		goto f
	}
	ar = 2
	as = 7
	at = -1
	F = 0
	w = F
	x = F
	y = F
N:
	switch int32(uint32(E)>>(uint(ar)%32))&as + at {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(u+y)))
	G = br
g:
	d = Fn1784(m, G)
	a = m.M
	if d == 0 {
		goto a
	}
	switch int32(uint32(D)>>(uint(ar)%32))&as + at {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v+y)))
	H = bu
h:
	n = Fn1784(m, H)
	a = m.M
	if n != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	u = bn
	goto I
G:
	ap = 20
	goto H
J:
	bo = *(*int32)(unsafe.Add(a, uint32(k+28)))
	v = bo
	goto M
K:
	aq = 20
	goto L
f:
	if l == 0 {
		h = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if K&32 == 0 {
		goto T
	}
	if K&64 != 0 {
		goto U
	}
	aD = 28
V:
	z = l + aD
W:
	aE = l + 8
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bB < 1 {
		h = b
		goto b
	}
	aF = 0
	L = aF
	N = aF
	O = z
X:
	switch int32(uint32(K)>>2)&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bE
i:
	o = Fn1784(m, P)
	a = m.M
	if o == 0 {
		goto a
	}
	bF = 19619644
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bG&32 != 0 {
		goto aa
	}
	if Q == 19614240 {
		goto ab
	}
	bH = Fn2866(m, Q, 19614240)
	a = m.M
	if bH == 0 {
		goto ac
	}
ab:
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bI, 16789825)
	a = m.M
	R = -1
j:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto k
	}
	Fn2323(m, o)
	a = m.M
k:
	if R < 0 {
		goto a
	}
	aK = L + 1
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bK <= aK {
		h = b
		goto b
	}
	L = aK
	N = N + 2
	O = O + 4
	goto X
P:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(u+w))))
	G = bq
	goto g
O:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(u+x))))
	G = bp
	goto g
R:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v+w))))
	H = bt
	goto h
Q:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v+x))))
	H = bs
	goto h
S:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if bv&32 != 0 {
		goto ad
	}
	if I == 19614240 {
		goto ae
	}
	bw = Fn2866(m, I, 19614240)
	a = m.M
	if bw == 0 {
		goto af
	}
ae:
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bx, 16789825)
	a = m.M
	J = -1
l:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	if J < 0 {
		goto a
	}
	aC = x + 1
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aC < bz {
		w = w + 2
		x = aC
		y = y + 4
		goto N
	}
	goto f
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
ah:
	by = Fn1946(m, b, d, n)
	a = m.M
	J = by
	goto l
af:
	Fn4503(m, 16937485, 2799)
	a = m.M
	J = -1
	goto l
T:
	bA = *(*int32)(unsafe.Add(a, uint32(l+28)))
	z = bA
	goto W
U:
	aD = 20
	goto V
Z:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(z+N))))
	P = bD
	goto i
Y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z+L))))
	P = bC
	goto i
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aH + 1
aj:
	bJ = Fn1946(m, b, o, bF)
	a = m.M
	R = bJ
	goto j
ac:
	Fn4503(m, 16937485, 2799)
	a = m.M
	R = -1
	goto j
e:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	bM = Fn1938(m, e, c+4, c+12, c+8, aL)
	a = m.M
	if bM == 0 {
		h = b
		goto b
	}
ak:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bN+84)))
	if aM&268435456 == 0 {
		goto al
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bO == 1 {
		goto am
	}
	aU = 16983472
	aV = 19583232
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn4467(m, b2, aU)
	a = m.M
	goto a
o:
	b1 = Fn1938(m, e, c+4, c+12, c+8, 0)
	a = m.M
	if b1 != 0 {
		goto ak
	}
	h = b
	goto b
al:
	if aM&16777216 != 0 {
		goto ao
	}
	aU = 16808808
	aV = 19583208
	goto an
am:
	S = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if S&32 == 0 {
		goto ap
	}
	if S&64 != 0 {
		goto aq
	}
	aN = 28
ar:
	A = g + aN
as:
	switch int32(uint32(S)>>2)&7 + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	T = bS
p:
	p = Fn1784(m, T)
	a = m.M
	if p == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if bT&32 != 0 {
		goto av
	}
	if V == 19614240 {
		goto aw
	}
	bU = Fn2866(m, V, 19614240)
	a = m.M
	if bU == 0 {
		goto ax
	}
aw:
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bV, 16789825)
	a = m.M
	W = -1
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto r
	}
	Fn2323(m, p)
	a = m.M
r:
	if W <= -1 {
		goto a
	}
	goto o
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(g+28)))
	A = bP
	goto as
aq:
	aN = 20
	goto ar
au:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	T = bR
	goto p
at:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = bQ
	goto p
av:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
az:
	bW = Fn1946(m, b, p, U)
	a = m.M
	W = bW
	goto q
ax:
	Fn4503(m, 16937485, 2799)
	a = m.M
	W = -1
	goto q
ao:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if bX&32 != 0 {
		goto aA
	}
	if Y == 19614240 {
		goto aB
	}
	bY = Fn2866(m, Y, 19614240)
	a = m.M
	if bY == 0 {
		goto aC
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bZ, 16789825)
	a = m.M
	Z = -1
s:
	if Z < 0 {
		goto a
	}
	goto o
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aE:
	b0 = Fn1946(m, b, g, X)
	a = m.M
	Z = b0
	goto s
aC:
	Fn4503(m, 16937485, 2799)
	a = m.M
	Z = -1
	goto s
}
func Fn3649(m *base.Module, l0 int32) {
	a := m.M
	var bs, l, Z, aa, bt, bu, bv, ab, n, bw, bx, by, bz, bA, bB, bC int32
	var ac, B, ad, ae, bD, af, f, ag, b, ah, bE, C, ai, h, aj, bF int32
	var bG, bH, bI, ak, D, al, am, bJ, an, bK, E, r, bL, ao, F, bM int32
	var G, ap, g, bN, H, aq, ar, bO, bP, bQ, bR, as, I, at, au, bS int32
	var av, aw, ax, ay, az, aA, aB, aC, d, aD, bT, bU, aE, aF, bV, bW int32
	var s, t, bX, bY, aG, aH, J, o, aI, aJ, aK, aL, aM, K, aN, bZ int32
	var aO, b0, e, aP, aQ, b1, b2, aR, aS, i, aT, j, aU, b3, b4, b5 int32
	var b6, aV, L, aW, aX, b7, aY, b8, N, u, b9, aZ, O, ca, P, Q int32
	var cb, a0, R, cc, cd, a1, v, a2, a3, c, p, a4, k, a5, ce, cf int32
	var cg, ch, a6, S, a7, a8, ci, a9, cj, T, w, ck, ba, U, bb, q int32
	var V, bc, bd, be, cl, cm, bf, bg, W, bh, x, y, bi, X, cn, z int32
	var co, bj, Y, bk, bl, bm, bn, bo, cp, cq, bp, A, bq, br int32
	_, _ = bu, by
	bs = m.G0
	l = bs - 16
	m.G0 = l
	if l0 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+104)))
	if aa == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto w
	}
h:
	bu = 0
	bv = m.G0
	ab = 16
	n = bv - ab
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = 16937649
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1044
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	by = Fn4459(m, bw, bx, 16855515, n)
	a = m.M
	m.G0 = n + ab
a:
	m.G0 = l + 16
	return
w:
	bz = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bA&2 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ac = bC + -1
	B = bB + ac*28
	ad = B + 91548
	if 10 < uint32(ac) {
		goto x
	}
	ae = B + 97240
y:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	if bD == l0 {
		goto z
	}
	af = ae
A:
	f = af + 24
B:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag == 0 {
		goto a
	}
	b = ag
c:
	ah = b + 12
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bE != 0 {
		g = b
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C == 19649924 {
		goto k
	}
	if C == 19649256 {
		goto k
	}
	if C != 19649712 {
		g = b
		goto j
	}
k:
	ai = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	if h == 19619644 {
		G = b
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(aj+84)))
	if -1 < bF {
		goto l
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bG&2 == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = *(*int32)(unsafe.Add(a, uint32(h+180)))
	ak = bI + -1
	D = bH + ak*28
	al = D + 91548
	if 10 < uint32(ak) {
		goto D
	}
	am = D + 97240
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	if bJ == h {
		goto F
	}
	an = am
G:
	E = an + 24
H:
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL != b {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = r
I:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19619644
	ao = b + 20
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	if F == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F+24))) = r
J:
	if r == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r+20))) = F
K:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bM
C:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ap
	if G == ap {
		goto m
	}
	g = G
j:
	bN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bN != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 19649256 {
		b = g
		goto c
	}
	if H == 19649712 {
		b = g
		goto c
	}
	if H == 19649924 {
		b = g
		goto c
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+104)))
	if ar == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	if -1 < bO {
		goto n
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bP&2 == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	as = bR + -1
	I = bQ + as*28
	at = I + 91548
	if 10 < uint32(as) {
		goto L
	}
	au = I + 97240
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	if bS == l0 {
		goto N
	}
	av = au
O:
	aw = av + 24
P:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto a
	}
	ay = 0
	az = ay
	aA = ay
	aB = ax
Q:
	aC = az + -1
	d = aA + 2
	aD = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	if aD != 0 {
		az = aC
		aA = d
		aB = aD
		goto Q
	}
	if aC == 0 {
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = bU + 88
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	if d != 0 {
		goto R
	}
	e = 19731580
d:
	if e == 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		goto o
	}
	aQ = e + 16
	c = aP
	p = 0
T:
	a4 = c + 8
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	if k == 19619644 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5+84)))
	if -1 < ce {
		goto p
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if cf&2 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = *(*int32)(unsafe.Add(a, uint32(k+180)))
	a6 = ch + -1
	S = cg + a6*28
	a7 = S + 91548
	if 10 < uint32(a6) {
		goto V
	}
	a8 = S + 97240
W:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[55])))
	if ci == k {
		goto X
	}
	a9 = a8
Y:
	T = a9 + 24
Z:
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if ck != c {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = w
aa:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19619644
	ba = c + 20
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	if U == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U+24))) = w
ab:
	if w == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w+20))) = U
ac:
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
U:
	bb = c + 12
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V < 1 {
		goto ad
	}
	if 1073741823 < uint32(V) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
ae:
	bc = 2
	bd = aQ + p<<(uint(bc)%32)
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = q
	be = p + bc
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if cl != 0 {
		W = be
		goto q
	}
	x = be
r:
	if x < 1 {
		goto o
	}
	y = aQ
	bi = 0
af:
	X = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if X == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn903(m, X, cn)
	a = m.M
	if z != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	co = m.G0
	bj = 16
	Y = co - bj
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	Fn4472(m, 16960841, l, 0)
	a = m.M
	m.G0 = Y + bj
b:
	bm = bi + 2
	if bm < x {
		y = y + 8
		bi = bm
		goto af
	}
o:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = cq + 88
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aF
	if A == cp {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto e
	}
	Fn2323(m, A)
	a = m.M
e:
	goto a
i:
	f = l0 + aa
	goto B
x:
	ae = ad
	goto y
z:
	af = ad
	goto A
l:
	bK = *(*int32)(unsafe.Add(a, uint32(aj+104)))
	E = h + bK
	goto H
D:
	am = al
	goto E
F:
	an = al
	goto G
n:
	aw = l0 + ar
	goto P
L:
	au = at
	goto M
N:
	av = at
	goto O
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+104)))
	aR = l0 + b2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto ah
	}
	i = aS
ai:
	aT = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	if j == 19619644 {
		P = i
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if -1 < b3 {
		goto t
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if b4&2 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = *(*int32)(unsafe.Add(a, uint32(j+180)))
	aV = b6 + -1
	L = b5 + aV*28
	aW = L + 91548
	if 10 < uint32(aV) {
		goto ak
	}
	aX = L + 97240
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	if b7 == j {
		goto am
	}
	aY = aX
an:
	N = aY + 24
ao:
	u = *(*int32)(unsafe.Add(a, uint32(i+24)))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b9 != i {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = u
ap:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 19619644
	aZ = i + 20
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if O == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O+24))) = u
aq:
	if u == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u+20))) = O
ar:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = ca
aj:
	if P != 0 {
		i = P
		goto ai
	}
ah:
	Q = 0
	cb = m.G0
	a0 = 16
	R = cb - a0
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	Fn4472(m, 16815167, Q, Q)
	a = m.M
	m.G0 = R + a0
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = cd + 88
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aF
	if v == cc {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto f
	}
	Fn2323(m, v)
	a = m.M
f:
	goto a
R:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(d) {
		goto as
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	s = bW + d<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if t == bV {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11]))) = bY + -1
	Fn2386(m, t)
	a = m.M
	J = t
at:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	o = J
au:
	aI = d << 2
	if aI == 0 {
		goto av
	}
	base.MemoryFill(m, o+16, int32(0), aI)
av:
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	K = o + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = o + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bZ&3
	aO = aJ + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	e = o
	goto d
v:
	e = 0
	goto d
aw:
	aH = Fn4493(m)
	a = m.M
	if aH != 0 {
		o = aH
		goto au
	}
	goto v
u:
	aG = Fn4590(m, 19637168, d)
	a = m.M
	if aG != 0 {
		J = aG
		goto at
	}
	goto v
as:
	if 536870907 < uint32(d) {
		goto aw
	}
	goto u
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(aU+104)))
	N = j + b8
	goto ao
ak:
	aX = aW
	goto al
am:
	aY = aW
	goto an
p:
	cj = *(*int32)(unsafe.Add(a, uint32(a5+104)))
	T = k + cj
	goto Z
V:
	a8 = a7
	goto W
X:
	a9 = a7
	goto Y
q:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh != 0 {
		c = bh
		p = W
		goto T
	}
	x = W
	goto r
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	if cm == 0 {
		x = p
		goto r
	}
	W = p
	goto q
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto b
	}
	Fn2323(m, z)
	a = m.M
	goto b
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a8, b, a9, ba, I, bb, k, ab, ac, bc, e, bd, r, be, bf int32
	var bg, bh, bi, ad, bj, ae, bk, bl, af, bm, bn, d, bo, bp, bq, br int32
	var ag, ah, ai, aj, s, t, ak, al, bs, bt, i, am, an, l, ao, ap int32
	var bu, f, bv, u, bw, bx, by, bz, bA, aq, bB, ar, bC, bD, as, bE int32
	var bF, h, J, bG, bH, bI, at, bJ, au, v, w, av, aw, bK, bL, K int32
	var bM, n, ax, ay, bN, g, bO, x, bP, bQ, bR, bS, bT, az, bU, aA int32
	var bV, bW, aB, bX, bY, q, bZ, y, b0, b1, b2, b3, aC, aD, b4, L int32
	var z, aE, aF, b5, b6, b7, b8, aG, N, aH, aI, b9, O, P, aJ, ca int32
	var A, cb, cc, cd, ce, aK, aL, cf, Q, B, aM, aN, cg, ch, o, aO int32
	var aP, ci, aQ, R, aR, aS, cj, S, T, ck, C, cl, cm, cn, co, aT int32
	var aU, cp, U, D, aV, aW, cq, cr, p, aX, aY, cs, aZ, V, a0, a1 int32
	var ct, W, X, cu, E, cv, cw, cx, cy, a2, a3, cz, Y, F, a4, a5 int32
	var cA, cB, cC, cD, cE, cF, cG, j, G, H, a6, Z, a7, c int32
	_, _, _, _, _, _, _, _, _, _ = bi, bm, bA, bE, bT, bX, b3, ce, co, cy
	aa = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	ba = Fn2340(m, l1, a9, b+28)
	a = m.M
	if aa <= ba {
		goto B
	}
	c = -1
a:
	m.G0 = b + 32
	return c
B:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I == 0 {
		bb = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bb, 16822812)
		a = m.M
		c = -1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(k+788)))
	if uint32(ab) <= uint32(b) {
		d = I
		goto n
	}
	if uint32(b) < uint32(ab+-16384) {
		d = I
		goto n
	}
	ac = 16908032
	bc = m.G0
	e = bc - 112
	m.G0 = e
	bd = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if uint32(e) < uint32(bd) {
		goto C
	}
	r = k + 44
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if be != 0 {
		ae = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	bg = base.I32_div_s(bf-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
	bi = Fn4459(m, k, bh, 16832682, e+16)
	a = m.M
	ad = -1
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + ad
	ae = ad
D:
	m.G0 = e + 112
	if ae != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = bn
n:
	bo = base.B2i32(d == 19619644)
	if d == 19619644 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bp == 19646544 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bq, 16835296)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		goto E
	}
	c = -1
	goto a
C:
	bk = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	bl = base.I32_div_s(bk-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	af = e + 32
	bm = Fn9512(m, af, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if bo == 0 {
		goto F
	}
	s = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
f:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+620)))
	bt = Fn2340(m, l1, bs, b+28)
	a = m.M
	if 0 <= bt {
		goto G
	}
	c = -1
	goto a
F:
	br = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ag = Fn1701(m, br, d)
	a = m.M
	if ag < 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if ag < 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		s = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
	s = d
	goto p
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto H
	}
	if i != 19619644 {
		goto I
	}
H:
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
c:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bL = Fn2340(m, l1, bK, b+28)
	a = m.M
	if 0 <= bL {
		goto J
	}
	c = -1
	goto a
I:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(ao) <= uint32(b) {
		h = i
		goto q
	}
	if uint32(b) < uint32(ao+-16384) {
		h = i
		goto q
	}
	ap = 16908032
	bu = m.G0
	f = bu - 112
	m.G0 = f
	bv = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(f) < uint32(bv) {
		goto K
	}
	u = l + 44
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if bw != 0 {
		ar = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	bx = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ap
	by = base.I32_div_s(bx-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = by
	bz = *(*int32)(unsafe.Add(a, _consts[56]))
	bA = Fn4459(m, l, bz, 16832682, f+16)
	a = m.M
	aq = -1
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bB + aq
	ar = aq
L:
	m.G0 = f + 112
	if ar != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = bF
q:
	J = b + 24
	bG = base.B2i32(h == 19619644)
	if h == 19619644 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bH == 19646544 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bI, 16835296)
	a = m.M
	v = -1
i:
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto c
	}
	Fn2323(m, w)
	a = m.M
	goto c
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	bD = base.I32_div_s(bC-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	as = f + 32
	bE = Fn9512(m, as, 80, 16832638, f)
	a = m.M
	Fn5245(m, 16868904, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if bG != 0 {
		at = 0
		*(*int32)(unsafe.Add(a, uint32(J))) = at
		v = at
		goto i
	}
	bJ = Fn5198(m, l3, h)
	a = m.M
	if !(0 <= bJ) {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		v = -1
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
M:
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	v = 0
	goto i
J:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		bM = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bM, 16822769)
		a = m.M
		c = -1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(ax) <= uint32(b) {
		q = K
		goto s
	}
	if uint32(b) < uint32(ax+-16384) {
		q = K
		goto s
	}
	ay = 16908032
	bN = m.G0
	g = bN - 112
	m.G0 = g
	bO = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(g) < uint32(bO) {
		goto N
	}
	x = n + 44
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if bP != 0 {
		aA = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ay
	bR = base.I32_div_s(bQ-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, _consts[56]))
	bT = Fn4459(m, n, bS, 16832682, g+16)
	a = m.M
	az = -1
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + az
	aA = az
O:
	m.G0 = g + 112
	if aA != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = bY
s:
	bZ = m.G0
	y = bZ - 16
	m.G0 = y
	b0 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if b1&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = Fn4454(m, b2, 16962100, y)
	a = m.M
	L = -1
t:
	m.G0 = y + 16
	if L != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto j
	}
	Fn2323(m, z)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b6 = Fn2340(m, l1, b5, b+28)
	a = m.M
	if 0 <= b6 {
		goto Q
	}
	c = -1
	goto a
N:
	bV = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ay
	bW = base.I32_div_s(bV-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	aB = g + 32
	bX = Fn9512(m, aB, 80, 16832638, g)
	a = m.M
	Fn5245(m, 16868904, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aC = -1
	aD = Fn1791(m, q)
	a = m.M
	if aD != aC {
		goto R
	}
	b4 = Fn4469(m)
	a = m.M
	if b4 != 0 {
		L = aC
		goto t
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aD
	L = 0
	goto t
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b7 == 0 {
		b8 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, b8, 16822722)
		a = m.M
		c = -1
		goto a
	}
	aG = 0
	N = m.G0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+788)))
	if uint32(aI) <= uint32(N) {
		O = aG
		goto u
	}
	if uint32(N) < uint32(aI+-16384) {
		O = aG
		goto u
	}
	b9 = Fn4010(m, aH, 16908032)
	a = m.M
	O = base.B2i32(b9 != 0)
u:
	m.G0 = N
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = 16
	ca = m.G0
	A = ca - aJ
	m.G0 = A
	cb = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&1 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = Fn4454(m, cd, 16962100, A)
	a = m.M
	Q = -1
v:
	m.G0 = A + 16
	if Q != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto k
	}
	Fn2323(m, B)
	a = m.M
k:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	ch = Fn2340(m, l1, cg, b+28)
	a = m.M
	if 0 <= ch {
		goto T
	}
	c = -1
	goto a
S:
	aK = -1
	aL = Fn1791(m, P)
	a = m.M
	if aL != aK {
		goto U
	}
	cf = Fn4469(m)
	a = m.M
	if cf != 0 {
		Q = aK
		goto v
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aL
	Q = 0
	goto v
T:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto V
	}
	if o != 19619644 {
		goto W
	}
V:
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
d:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	cr = Fn2340(m, l1, cq, b+28)
	a = m.M
	if 0 <= cr {
		goto X
	}
	c = -1
	goto a
W:
	aQ = 0
	R = m.G0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+788)))
	if uint32(aS) <= uint32(R) {
		S = aQ
		goto w
	}
	if uint32(R) < uint32(aS+-16384) {
		S = aQ
		goto w
	}
	cj = Fn4010(m, aR, 16908032)
	a = m.M
	S = base.B2i32(cj != 0)
w:
	m.G0 = R
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = m.G0
	C = ck - 16
	m.G0 = C
	cl = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if cm&1 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	co = Fn4454(m, cn, 16962100, C)
	a = m.M
	U = -1
x:
	m.G0 = C + 16
	if U != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto d
	}
	Fn2323(m, D)
	a = m.M
	goto d
Y:
	aT = -1
	aU = Fn1791(m, T)
	a = m.M
	if aU != aT {
		goto Z
	}
	cp = Fn4469(m)
	a = m.M
	if cp != 0 {
		U = aT
		goto x
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aU
	U = 0
	goto x
X:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto aa
	}
	if p != 19619644 {
		goto ab
	}
aa:
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
e:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto ac
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cG, 16822687)
	a = m.M
	G = cF
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G != 0 {
		c = 0
		goto a
	}
	goto b
ab:
	aZ = 0
	V = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+788)))
	if uint32(a1) <= uint32(V) {
		W = aZ
		goto z
	}
	if uint32(V) < uint32(a1+-16384) {
		W = aZ
		goto z
	}
	ct = Fn4010(m, a0, 16908032)
	a = m.M
	W = base.B2i32(ct != 0)
z:
	m.G0 = V
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = m.G0
	E = cu - 16
	m.G0 = E
	cv = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&1 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	cy = Fn4454(m, cx, 16962100, E)
	a = m.M
	Y = -1
A:
	m.G0 = E + 16
	if Y != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto e
	}
	Fn2323(m, F)
	a = m.M
	goto e
ad:
	a2 = -1
	a3 = Fn1791(m, X)
	a = m.M
	if a3 != a2 {
		goto ae
	}
	cz = Fn4469(m)
	a = m.M
	if cz != 0 {
		Y = a2
		goto A
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a3
	Y = 0
	goto A
ac:
	j = Fn5197(m, l3, 24)
	a = m.M
	if j == 0 {
		G = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j+20))) = cE
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cD
	*(*int32)(unsafe.Add(a, uint32(j+12))) = cC
	*(*int32)(unsafe.Add(a, uint32(j+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(j+4))) = cA
	G = j
	goto y
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		c = -1
		goto a
	}
	Z = -1
	a7 = a6 + Z
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		c = Z
		goto a
	}
	Fn2323(m, H)
	a = m.M
	c = Z
	goto a
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bz, c, f, i, bA, bB, bC, j, bD, ak, al, bE, bF, bG, am, bH int32
	var bI, bJ, z, an, bK, d, g, ao, bL, q, ap, bM, bN, bO, bP, bQ int32
	var A, bR, bS, aq, bT, bU, bV, bW, ar, as, bX, bY, bZ, r, at, b0 int32
	var B, au, b1, b2, av, aw, b3, C, ax, D, E, b4, ay, az, b5, aA int32
	var b6, b7, k, b8, s, b9, aB, ca, cb, aC, cc, aD, cd, aE, ce, F int32
	var cf, cg, ch, G, ci, l, aF, H, I, aG, J, cj, aH, ck, cl, cm int32
	var t, aI, u, aJ, cn, K, aK, co, cp, aL, aM, cq, L, aN, N, aO int32
	var cr, aP, aQ, cs, aR, ct, cu, aS, cv, cw, aT, aU, aV, aW, aX, cx int32
	var cy, aY, O, P, aZ, cz, Q, e, R, a0, cA, a1, cB, a2, cC, S int32
	var T, U, a3, cD, a4, cE, a5, cF, V, W, X, a6, cG, a7, cH, a8 int32
	var cI, Y, a9, Z, cJ, cK, cL, ba, v, bb, cM, aa, bc, cN, cO, bd int32
	var be, cP, ab, bf, w, bg, cQ, ac, bh, cR, cS, bi, bj, cT, ad, bk int32
	var cU, cV, n, cW, x, cX, bl, cY, cZ, bm, c0, bn, c1, bo, c2, ae int32
	var c3, c4, c5, af, o, c6, y, c7, bp, c8, c9, bq, da, br, db, bs int32
	var dc, ag, dd, de, df, ah, bt, dg, dh, di, dj, h, dk, dl, dm, bu int32
	var dn, ai, bv, do, dp, bw, bx, dq, aj, by, dr, ds, b, p int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bC, bG, bJ, bP, bT, cb, ch, cL, cZ, c5, c9, df
	bz = m.G0
	c = bz - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if f <= i {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = Fn4454(m, bB, 16923099, c)
	a = m.M
	p = bA
b:
	m.G0 = c + 64
	return p
A:
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if -1 < f {
		goto n
	}
	if i == f {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	al = bD
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	bG = Fn4454(m, bF, 16923031, c+48)
	a = m.M
	p = bE
	goto b
o:
	if i != f {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if j <= am {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = Fn4454(m, bI, 16906870, c+16)
	a = m.M
	p = bH
	goto b
n:
	if -1 < j {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if j == ak {
		goto o
	}
	al = ak
	goto B
p:
	z = 0
	an = 16861844
	bK = m.G0
	d = bK - 112
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(ao) <= uint32(d) {
		A = z
		goto q
	}
	if uint32(d) < uint32(ao+-16384) {
		A = z
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(d) < uint32(bL) {
		goto C
	}
	q = g + 44
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	bM = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	bN = base.I32_div_s(bM-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[56]))
	bP = Fn4459(m, g, bO, 16832682, d+16)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ + -1
D:
	A = base.B2i32(ap == 0)
q:
	m.G0 = d + 112
	if A != 0 {
		p = z
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bU + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	default:
	}
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ds, 16853068)
	a = m.M
	b = dr
a:
	p = b
	goto b
C:
	bR = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	bS = base.I32_div_s(bR-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	aq = d + 32
	bT = Fn9512(m, aq, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 0 {
		goto M
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < dk {
		goto N
	}
M:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dm, 16810165)
	a = m.M
	b = dl
	goto a
K:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto r
	}
	c6 = m.G0
	y = c6 - 16
	m.G0 = y
	c7 = Fn3447(m, o, 16943626)
	a = m.M
	if c7 == 0 {
		goto O
	}
	bp = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	c9 = Fn4454(m, c8, 16810086, bp)
	a = m.M
	ah = bp
s:
	m.G0 = y + 16
	if ah != 0 {
		goto r
	}
	b = 0
	goto a
J:
	if l1 != 0 {
		goto P
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cV, 16892665)
	a = m.M
	b = cU
	goto a
I:
	N = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aO == N {
		aP = N
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cr
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aQ == 0 {
		aR = N
		goto R
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cs
R:
	if aP == aR {
		goto S
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cu, 16810012)
	a = m.M
	b = ct
	goto a
H:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == D {
		ay = D
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	ay = b4
T:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az == 0 {
		aA = D
		goto U
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = b5
U:
	if ay == aA {
		goto V
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b7, 16809950)
	a = m.M
	b = b6
	goto a
G:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 0 {
		goto W
	}
	ax = 1
X:
	b = ax
	goto a
F:
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if as == 19619644 {
		b = ar
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bX == 19571784 {
		b = ar
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bZ, 16896270)
	a = m.M
	b = bY
	goto a
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = Fn3909(m, bV)
	a = m.M
	b = bW
	goto a
W:
	at = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b0 < at {
		C = at
		goto c
	}
	B = r + 8
	au = 0
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	b2 = Fn3900(m, b1, 1)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	av = 1
	aw = au + av
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 <= aw {
		C = av
		goto c
	}
	B = B + 4
	au = aw
	goto Y
c:
	ax = C
	goto X
Z:
	C = 0
	goto c
V:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		l = E
		goto t
	}
	b8 = m.G0
	s = b8 - 16
	m.G0 = s
	b9 = Fn3447(m, k, 16943626)
	a = m.M
	if b9 == 0 {
		goto aa
	}
	aB = 0
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = Fn4454(m, ca, 16810086, aB)
	a = m.M
	G = aB
u:
	m.G0 = s + 16
	if G != 0 {
		goto ab
	}
	b = 0
	goto a
t:
	if l == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF < 1 {
		goto d
	}
	H = aF
	I = l + 8
	aG = 0
ac:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if cj != 22 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aH == 19619644 {
		t = H
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ck == 19571784 {
		t = H
		goto e
	}
ad:
	cl = Fn3909(m, J)
	a = m.M
	if cl != 0 {
		goto ae
	}
	b = 0
	goto a
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = ci
	goto t
aa:
	aC = 16896318
	cc = Fn3447(m, k, aC)
	a = m.M
	if cc != 0 {
		F = aC
		goto f
	}
	aD = 16885565
	cd = Fn3447(m, k, aD)
	a = m.M
	if cd != 0 {
		F = aD
		goto f
	}
	aE = 16891682
	ce = Fn3447(m, k, aE)
	a = m.M
	if ce != 0 {
		F = aE
		goto f
	}
	G = 1
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = Fn4454(m, cg, 16791590, s)
	a = m.M
	G = cf
	goto u
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto af
	}
	aN = 1
ag:
	b = aN
	goto a
e:
	aI = aG + 1
	if aI < t {
		H = t
		I = I + 4
		aG = aI
		goto ac
	}
	goto d
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	t = cm
	goto e
af:
	aJ = 1
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if cn < aJ {
		L = aJ
		goto g
	}
	K = u + 8
	aK = 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	cp = Fn3900(m, co, 0)
	a = m.M
	if cp == 0 {
		goto ai
	}
	aL = 1
	aM = aK + aL
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if cq <= aM {
		L = aL
		goto g
	}
	K = K + 4
	aK = aM
	goto ah
g:
	aN = L
	goto ag
ai:
	L = 0
	goto g
S:
	aS = l0 + 4
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	cw = Fn3896(m, cv, 1)
	a = m.M
	if cw == 0 {
		b = 0
		goto a
	}
	aT = aS
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 23 {
		goto ak
	}
	if aV != 26 {
		goto al
	}
	aW = l0 + 12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto v
	}
	aY = -1
	O = aX
	P = 8
am:
	aZ = aY + 1
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz <= aZ {
		goto v
	}
	Q = 16896318
	e = *(*int32)(unsafe.Add(a, uint32(O+P)))
	R = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a0&64 == R {
		S = R
		goto w
	}
	cA = Fn9540(m, Q)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cA != a1 {
		S = R
		goto w
	}
	if a0&32 == 0 {
		goto an
	}
	a2 = e + 20
ao:
	cC = Fn9530(m, a2, Q, a1)
	a = m.M
	S = base.B2i32(cC == 0)
w:
	if S != 0 {
		Z = Q
		goto h
	}
	T = 16885565
	U = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a3&64 == U {
		V = U
		goto x
	}
	cD = Fn9540(m, T)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cD != a4 {
		V = U
		goto x
	}
	if a3&32 == 0 {
		goto ap
	}
	a5 = e + 20
aq:
	cF = Fn9530(m, a5, T, a4)
	a = m.M
	V = base.B2i32(cF == 0)
x:
	if V != 0 {
		Z = T
		goto h
	}
	W = 16891682
	X = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a6&64 == X {
		Y = X
		goto y
	}
	cG = Fn9540(m, W)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cG != a7 {
		Y = X
		goto y
	}
	if a6&32 == 0 {
		goto ar
	}
	a8 = e + 20
as:
	cI = Fn9530(m, a8, W, a7)
	a = m.M
	Y = base.B2i32(cI == 0)
y:
	if Y != 0 {
		Z = W
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if a9 != 0 {
		aY = aZ
		O = a9
		P = P + 4
		goto am
	}
v:
	ba = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v != 0 {
		goto at
	}
	bf = 1
au:
	if bf == 0 {
		b = ba
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if w != 0 {
		goto av
	}
	bk = 1
aw:
	b = bk
	goto a
al:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cy, 16988496)
	a = m.M
	b = cx
	goto a
ak:
	aT = aU + 4
	goto aj
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	cL = Fn4454(m, cK, 16791590, c+32)
	a = m.M
	b = cJ
	goto a
h:
	goto ax
an:
	cB = *(*int32)(unsafe.Add(a, uint32(e+28)))
	a2 = cB
	goto ao
ap:
	cE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	a5 = cE
	goto aq
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(e+28)))
	a8 = cH
	goto as
at:
	bb = 1
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM < bb {
		ab = bb
		goto i
	}
	aa = v + 8
	bc = 0
ay:
	cN = *(*int32)(unsafe.Add(a, uint32(aa)))
	cO = Fn3900(m, cN, ba)
	a = m.M
	if cO == 0 {
		goto az
	}
	bd = 1
	be = bc + bd
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if cP <= be {
		ab = bd
		goto i
	}
	aa = aa + 4
	bc = be
	goto ay
i:
	bf = ab
	goto au
az:
	ab = 0
	goto i
av:
	bg = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cQ < bg {
		ad = bg
		goto j
	}
	ac = w + 8
	bh = 0
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	cS = Fn3900(m, cR, 0)
	a = m.M
	if cS == 0 {
		goto aB
	}
	bi = 1
	bj = bh + bi
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if cT <= bj {
		ad = bi
		goto j
	}
	ac = ac + 4
	bh = bj
	goto aA
j:
	bk = ad
	goto aw
aB:
	ad = 0
	goto j
P:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		b = 1
		goto a
	}
	cW = m.G0
	x = cW - 16
	m.G0 = x
	cX = Fn3447(m, n, 16943626)
	a = m.M
	if cX == 0 {
		goto aC
	}
	bl = 0
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = Fn4454(m, cY, 16810086, bl)
	a = m.M
	af = bl
z:
	m.G0 = x + 16
	b = af
	goto a
aC:
	bm = 16896318
	c0 = Fn3447(m, n, bm)
	a = m.M
	if c0 != 0 {
		ae = bm
		goto k
	}
	bn = 16885565
	c1 = Fn3447(m, n, bn)
	a = m.M
	if c1 != 0 {
		ae = bn
		goto k
	}
	bo = 16891682
	c2 = Fn3447(m, n, bo)
	a = m.M
	if c2 != 0 {
		ae = bo
		goto k
	}
	af = 1
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = Fn4454(m, c4, 16791590, x)
	a = m.M
	af = c3
	goto z
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bt != 0 {
		goto aD
	}
	b = 1
	goto a
O:
	bq = 16896318
	da = Fn3447(m, o, bq)
	a = m.M
	if da != 0 {
		ag = bq
		goto l
	}
	br = 16885565
	db = Fn3447(m, o, br)
	a = m.M
	if db != 0 {
		ag = br
		goto l
	}
	bs = 16891682
	dc = Fn3447(m, o, bs)
	a = m.M
	if dc != 0 {
		ag = bs
		goto l
	}
	ah = 1
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[3]))
	df = Fn4454(m, de, 16791590, y)
	a = m.M
	ah = dd
	goto s
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dg == 0 {
		dh = 0
		di = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, di, 16865084)
		a = m.M
		b = dh
		goto a
	}
	dj = Fn3900(m, bt, 0)
	a = m.M
	b = dj
	goto a
N:
	if h != 0 {
		goto aE
	}
	by = 1
aF:
	b = by
	goto a
aE:
	bu = 1
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if dn < bu {
		aj = bu
		goto m
	}
	ai = h + 8
	bv = 0
aG:
	do = *(*int32)(unsafe.Add(a, uint32(ai)))
	dp = Fn3900(m, do, 0)
	a = m.M
	if dp == 0 {
		goto aH
	}
	bw = 1
	bx = bv + bw
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if dq <= bx {
		aj = bw
		goto m
	}
	ai = ai + 4
	bv = bx
	goto aG
m:
	by = aj
	goto aF
aH:
	aj = 0
	goto m
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, e, i, j, f, g, k, c int32
	if l0 == 0 {
		return 1
	}
	d = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < d {
		c = d
		goto a
	}
	b = l0 + 8
	e = 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Fn3900(m, i, l1)
	a = m.M
	if j == 0 {
		goto c
	}
	f = 1
	g = e + f
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= g {
		c = f
		goto a
	}
	b = b + 4
	e = g
	goto b
a:
	return c
c:
	c = 0
	goto a
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, b, f, aa, A, bn, bo, o, g, ab, ac, ad, ae, O, af, bp int32
	var ag, bq, c, br, B, ah, bs, bt, ai, P, bu, Q, R, p, bv, q int32
	var C, bw, bx, by, bz, bA, aj, ak, bB, bC, bD, u, e, al, bE, bF int32
	var D, E, bG, bH, am, an, S, v, ao, ap, aq, ar, as, T, at, bI int32
	var au, bJ, d, av, aw, F, h, bK, r, U, bL, bM, bN, bO, ax, ay int32
	var s, bP, az, bQ, aA, V, aB, aC, bR, t, aD, bS, bT, aE, bU, bV int32
	var bW, bX, bY, aF, aG, aH, aI, W, aJ, bZ, aK, b0, b1, X, aL, b2 int32
	var aM, b3, b4, Y, aN, G, aO, aP, w, aQ, aR, aS, b5, b6, i, aT int32
	var aU, aV, b7, b8, b9, ca, aW, aX, aY, cb, cc, cd, ce, aZ, a0, x int32
	var H, cf, a1, I, cg, a2, a3, a4, a5, ch, ci, cj, ck, a6, a7, a8 int32
	var cl, cm, y, z, j, k, l, J, cn, a9, K, co, ba, bb, bc, bd int32
	var cp, cq, cr, cs, be, bf, bg, ct, cu, cv, cw, L, bh, bi, bj, bk int32
	var cx, cy, N, Z, cz, cA, n, bl int32
	_, _, _, _, _, _, _, _, _, _ = bz, bD, bQ, b8, cc, ci, cm, cq, cu, cy
	bm = m.G0
	b = bm - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if f != 0 {
		goto C
	}
	n = 19731580
a:
	m.G0 = b + 32
	return n
C:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1 | aa
	A = 0
	bn = Fn2368(m, l0, b+28, 19712808, b+24)
	a = m.M
	if bn < A {
		j = A
		k = A
		l = A
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 0
	g = Fn2863(m, 19634640, o)
	a = m.M
	if g == o {
		c = o
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	O = g + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = O
	af = g + -4
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bp&3
	ag = ab + 3824
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = O
	c = g
D:
	if c == 0 {
		j = o
		k = o
		l = o
		goto m
	}
	br = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ah+85))))
	if bs&8 == br {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[58])))
	if ai != 0 {
		goto F
	}
E:
	P = 0
	bu = Fn889(m, B, 19638760, P, P, P)
	a = m.M
	e = bu
G:
	if e != 0 {
		goto H
	}
	al = 0
	y = al
	z = al
c:
	j = y
	k = c
	l = z
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J&1 != 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto n
	}
	Fn2323(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K&1 != 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto o
	}
	Fn2323(m, K)
	a = m.M
o:
	if k == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[59]))
	if bd == 0 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, _consts[60]))
	cq = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, k, 1, cp)
	a = m.M
I:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+24)))
	m.T0[cs].(func(*base.Module, int32))(m, k)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	if bg == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, _consts[60]))
	cu = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, ct)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+24)))
	m.T0[cw].(func(*base.Module, int32))(m, j)
	a = m.M
g:
	L = 0
	if l == L {
		n = L
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		n = L
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		n = L
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[59]))
	if bk == bj {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, _consts[60]))
	cy = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, cx)
	a = m.M
K:
	N = l
	Z = bj
p:
	cz = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+24)))
	m.T0[cA].(func(*base.Module, int32))(m, N)
	a = m.M
	n = Z
	goto a
F:
	Q = 19638760
	R = 0
	p = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, R, R, R)
	a = m.M
	bv = m.G0
	q = bv - 64
	m.G0 = q
	C = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if p != 0 {
		goto L
	}
	if C == 0 {
		goto M
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bw != 0 {
		u = 0
		goto d
	}
M:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	bz = Fn4459(m, B, by, 16854222, q+16)
	a = m.M
	u = bx
d:
	m.G0 = q + 64
	e = u
	goto G
L:
	if C == 0 {
		u = p
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bA == 0 {
		u = p
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto q
	}
	Fn2323(m, p)
	a = m.M
q:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = Q
	bD = Fn4489(m, B, bC, 16794399, q+48)
	a = m.M
	u = bB
	goto d
H:
	if f != 0 {
		goto N
	}
	d = 19731580
h:
	if d == 0 {
		y = e
		z = 0
		goto c
	}
	if f < 1 {
		goto i
	}
	av = bo & -2
	bl = 16
	aw = f
	F = bl
O:
	h = *(*int32)(unsafe.Add(a, uint32(l2+F)))
	bK = m.G0
	r = bK - 16
	m.G0 = r
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U == 19634640 {
		goto e
	}
	if U == 19635216 {
		goto e
	}
	bL = Fn2866(m, U, 19634640)
	a = m.M
	if bL != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bN = Fn2866(m, bM, 19635216)
	a = m.M
	if bN != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	t = -1
b:
	m.G0 = r + 16
	if t != 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aD == 19634640 {
		goto Q
	}
	bS = Fn2866(m, aD, 19634640)
	a = m.M
	if bS == 0 {
		goto R
	}
Q:
	bT = Fn2691(m, c, h)
	a = m.M
	X = bT
r:
	if X == 0 {
		goto S
	}
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aL == 0 {
		goto T
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if b2 != 0 {
		y = e
		z = d
		goto c
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aM = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	b4 = m.G0
	Y = b4 - 16
	m.G0 = Y
	aN = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b
	if G == aM {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto j
	}
	Fn2323(m, G)
	a = m.M
j:
	w = Fn3324(m, 17017696, b)
	a = m.M
	if w == 0 {
		goto k
	}
	Fn4458(m, l0, b3, w)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto k
	}
	Fn2323(m, w)
	a = m.M
k:
	m.G0 = Y + 16
	y = e
	z = d
	goto c
N:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto h
	}
	if 20 < uint32(f) {
		goto U
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	D = bF + f<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	if E == bE {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11]))) = bH + -1
	Fn2386(m, E)
	a = m.M
	S = E
V:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	v = S
W:
	ao = f << 2
	if ao == 0 {
		goto X
	}
	base.MemoryFill(m, v+16, int32(0), ao)
X:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3836)))
	ar = aq + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	T = v + -8
	*(*int32)(unsafe.Add(a, uint32(as))) = T
	at = v + -4
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as | bI&3
	au = ap + 3824
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = T
	d = v
	goto h
t:
	d = 0
	goto h
Y:
	an = Fn4493(m)
	a = m.M
	if an != 0 {
		v = an
		goto W
	}
	goto t
s:
	am = Fn4590(m, 19637168, f)
	a = m.M
	if am != 0 {
		S = am
		goto V
	}
	goto t
U:
	if 536870907 < uint32(f) {
		goto Y
	}
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H&1 != 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	a1 = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto v
	}
	Fn2323(m, H)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I&1 != 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto w
	}
	Fn2323(m, I)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a5 == 0 {
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, _consts[60]))
	ci = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, ch)
	a = m.M
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+24)))
	m.T0[ck].(func(*base.Module, int32))(m, c)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		n = x
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		n = x
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a8 == 0 {
		N = e
		Z = x
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, _consts[60]))
	cm = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, cl)
	a = m.M
	N = e
	Z = x
	goto p
i:
	x = d
	goto u
S:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS & -2
	if aS == 1 {
		goto aa
	}
	b5 = Fn899(m, av, b+12, 3, 0)
	a = m.M
	i = b5
ab:
	if i == 0 {
		y = e
		z = d
		goto c
	}
	if i != e {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, _consts[59]))
	if aV == 0 {
		goto ad
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[60]))
	b8 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, b7)
	a = m.M
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+24)))
	m.T0[ca].(func(*base.Module, int32))(m, i)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	if aY == 0 {
		goto ae
	}
	cb = *(*int32)(unsafe.Add(a, _consts[60]))
	cc = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, cb)
	a = m.M
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+24)))
	m.T0[ce].(func(*base.Module, int32))(m, d)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aZ + 1
af:
	x = 19619644
	goto u
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bO != 19646544 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ax != -1 {
		aC = ax
		goto A
	}
ag:
	ay = Fn2347(m, h)
	a = m.M
	if ay != -1 {
		aC = ay
		goto A
	}
	s = Fn4477(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	if bP == az {
		goto ah
	}
	Fn4456(m, s)
	a = m.M
	t = -1
	goto b
A:
	bR = Fn2663(m, c, h, aC, r+12)
	a = m.M
	t = bR
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	bQ = Fn4454(m, az, 17017394, r)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		t = -1
		goto b
	}
	V = -1
	aB = aA + V
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		t = V
		goto b
	}
	Fn2323(m, s)
	a = m.M
	t = V
	goto b
R:
	aE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aE == 19635216 {
		goto ai
	}
	bU = Fn2866(m, aE, 19635216)
	a = m.M
	if bU == 0 {
		goto B
	}
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV != 1 {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bW != 19635216 {
		goto l
	}
	bX = Fn4594(m, c)
	a = m.M
	if bX != 0 {
		goto l
	}
	bY = Fn4594(m, h)
	a = m.M
	if bY == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+3836)))
	aH = aG + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	W = c + -8
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	aJ = c + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI | bZ&3
	aK = aF + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
l:
	b1 = Fn2691(m, c, h)
	a = m.M
	X = b1
	goto r
B:
	Fn4503(m, 16937459, 3121)
	a = m.M
	X = -1
	goto r
aa:
	b6 = Fn899(m, av, b+bl, 2, 0)
	a = m.M
	i = b6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d+F))) = i
	a0 = aw + -1
	if a0 != 0 {
		aw = a0
		F = F + 4
		goto O
	}
	goto i
	goto i
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, g, b, h, A, aq, ar, B, as, at, C, au, av, aw, ax, i int32
	var ay, D, E, s, F, az, t, G, aA, aB, H, aC, aD, I, J, aE int32
	var K, aF, aG, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, e, u, aU, aV, N, O, aW, l, aX, n, o, P, d, aY, Q int32
	var R, S, T, U, aZ, V, W, c, v, X, w, Y, p, a0, q, Z int32
	var aa, a1, a2, a3, a4, a5, ab, ac, ad, ae, a6, a7, af, a8, a9, ag int32
	var ba, bb, j, bc, r, bd, ah, ai, x, aj, be, y, ak, bf, bg, bh int32
	var bi, z, bj, al, am, bk, an, k, f, bl, bm, ao, bn, bo, bp, bq int32
	ap = m.G0
	g = ap - 16
	m.G0 = g
	b = l0 & -2
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 19618264 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A+8)))
	B = ar & 655
	switch B + -128 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		i = 149
		goto f
	default:
	}
	if B != 8 {
		goto n
	}
	if l3 != 1 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	if at != b {
		goto o
	}
	C = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if au != C {
		goto o
	}
	i = 157
f:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	ay = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ay)
b:
	m.G0 = g + 16
	return
w:
	bp = 163
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bp)
	bq = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bq)
	goto b
a:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bm)
	ao = l2 + 2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn&7<<1)+uint32(_consts[62]))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(bo)
	goto b
u:
	if h != 19605664 {
		goto x
	}
	D = 7
	E = 24
	s = *(*int32)(unsafe.Add(a, uint32(b+E)))
	F = *(*int32)(unsafe.Add(a, uint32(s+E)))
	if F&12 != 0 {
		t = D
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(s+36)))
	if az != 0 {
		t = D
		goto p
	}
	t = (F ^ -1) << 3 & 8
p:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	if aA != 0 {
		goto y
	}
	H = 1
z:
	if H == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if aC != 627 {
		goto a
	}
	switch t {
	case 0:
		goto A
	default:
		I = -1
	case 8:
		goto a
	}
B:
	J = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if uint32(J) < 2 {
		goto a
	}
	aE = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = J
	if I == l3 {
		goto C
	}
	K = -91
D:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	goto b
n:
	i = 163
	goto f
v:
	if l3 != 2 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	if aw != b {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	if ax != 2 {
		goto i
	}
	i = 153
	goto f
o:
	i = 150
	goto f
i:
	i = 148
	goto f
x:
	aF = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if -1 < aF {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aG&1 == 0 {
		goto F
	}
	if l3 != 1 {
		goto j
	}
	L = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	if aH&255 != L {
		goto j
	}
	if b != 19646544 {
		goto G
	}
	aI = 166
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aI)
	aJ = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aJ)
	goto b
y:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	H = base.B2i32(aB != 0)
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	I = aD
	goto B
C:
	K = -92
	goto D
c:
	if f == 0 {
		goto b
	}
	goto a
E:
	if h != 19579712 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	af = a7 & 655
	switch af + -4 {
	case 0:
		goto I
	case 1, 2, 3:
		goto J
	case 4:
		goto K
	default:
	}
	switch af + -128 {
	case 0:
		j = 159
		goto g
	default:
	case 2:
		goto L
	}
J:
	j = 163
g:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	bc = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bc)
	goto b
q:
	Fn2323(m, c)
	a = m.M
	f = ae
	goto c
M:
	a3 = 144
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = a4
	a5 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a5)
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = 0
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	ad = 0
	if ac != 0 {
		f = ad
		goto c
	}
	ae = ad
	goto q
d:
	a1 = 163
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	a2 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a2)
	goto b
F:
	if h != 19638356 {
		goto d
	}
	aR = 156
	aS = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	if aS != aT {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	u = -1
	aU = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if aU != 136 {
		f = u
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if aV&512 == 0 {
		c = e
		goto e
	}
	N = 12
	O = g + N
	aW = m.G0
	l = aW - 16
	m.G0 = l
	aX = Fn2868(m, b, 19701172, l+N)
	a = m.M
	if O == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
N:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 1 {
		d = 0
		goto k
	}
	if n&1 != 0 {
		goto O
	}
	d = n
k:
	m.G0 = l + 16
	if d == 0 {
		c = e
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aY == 19605664 {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		c = e
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		goto r
	}
	c = e
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		goto Q
	}
	if c == 0 {
		f = u
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = u
		goto c
	}
	w = -1
	Y = X + w
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ae = w
		goto q
	}
	f = w
	goto c
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if aO == 0 {
		goto d
	}
	aP = 147
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	aQ = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aQ)
	goto b
G:
	if b == 19638356 {
		aK = 168
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
		aL = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aL)
		goto b
	}
	if b != 19637168 {
		goto j
	}
	aM = 167
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aM)
	aN = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aN)
	goto b
O:
	o = n & -2
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		d = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	d = o
	goto k
r:
	Fn2323(m, d)
	a = m.M
	c = e
	goto e
P:
	S = 24
	T = *(*int32)(unsafe.Add(a, uint32(d+S)))
	U = *(*int32)(unsafe.Add(a, uint32(T+S)))
	if U&12 != 0 {
		goto s
	}
	if U&1 == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T+36)))
	if aZ == 0 {
		c = d
		goto e
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		c = e
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = e
		goto e
	}
	goto r
Q:
	if c == 0 {
		goto d
	}
	p = 0
	if c == p {
		q = p
		goto l
	}
	if v == 0 {
		q = p
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if a0 != v {
		q = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+468))) = c
	q = 1
l:
	if q != 0 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
H:
	if h != 19577000 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bd != 19605664 {
		goto a
	}
	ah = 7
	ai = 24
	x = *(*int32)(unsafe.Add(a, uint32(r+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(x+ai)))
	if aj&12 != 0 {
		y = ah
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(x+36)))
	if be != 0 {
		y = ah
		goto t
	}
	y = (aj ^ -1) << 3 & 8
t:
	ak = -1
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	bh = Fn5355(m, bg)
	a = m.M
	if bh == bf {
		k = ak
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r+68)))
	if bi != 627 {
		k = ak
		goto h
	}
	z = -1
	switch y {
	case 0:
		goto R
	default:
		al = z
	case 8:
		k = z
		goto h
	}
S:
	am = Fn1568(m, r)
	a = m.M
	if uint32(am) < 2 {
		k = z
		goto h
	}
	bk = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = am
	if al == l3+1 {
		goto T
	}
	an = -110
U:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(an)
	k = 0
h:
	f = k
	goto c
L:
	j = 160
	goto g
K:
	if l3 != 2 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[68])))
	if a9 != b {
		goto m
	}
	ag = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ag))))
	if ba&255 != ag {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1&-2+4)))
	if bb != 19608672 {
		goto m
	}
	j = 158
	goto g
I:
	if l3 != 1 {
		goto a
	}
	j = 161
	goto g
m:
	j = 162
	goto g
R:
	bj = *(*int32)(unsafe.Add(a, uint32(x+28)))
	al = bj
	goto S
T:
	an = -111
	goto U
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bk, b, bl, ao, ap, r, aq, A, B, bm, bn, ar, as, at, bo int32
	var C, bp, bq, br, D, au, bs, av, bt, aw, ax, bu, e, bv, bw, bx int32
	var E, by, ay, az, aA, aB, bz, T, U, aC, bA, F, aD, aE, bB, aF int32
	var s, aG, aH, aI, bC, aJ, bD, aK, bE, bF, t, V, aL, bG, bH, bI int32
	var f, aM, n, c, W, bJ, bK, aN, aO, aP, bL, bM, u, bN, bO, bP int32
	var X, bQ, bR, G, bS, bT, bU, aQ, aR, o, bV, aS, H, I, bW, aT int32
	var bX, aU, aV, v, aW, bY, bZ, Y, b0, Z, aX, p, aa, b1, b2, aY int32
	var aZ, a0, ab, a1, ac, ad, b3, J, K, a2, a3, i, ae, b4, a4, b5 int32
	var j, a5, L, N, b6, a6, b7, a7, a8, w, a9, b8, b9, af, ca, ag int32
	var ba, k, ah, cb, cc, bb, bc, ai, aj, bd, cd, be, q, x, ce, bf int32
	var cf, g, ak, cg, ch, O, ci, cj, ck, bg, cl, h, al, cm, cn, P int32
	var co, cp, cq, bh, y, cr, cs, am, ct, cu, Q, cv, cw, cx, cy, cz int32
	var cA, d, R, bi, bj, S, cB, cC, l, cD int32
	var z int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bH, bO, bR, bT, bV, b4, ch, cj, cn, cp, cr, cu, cw, cx, cA
	an = 0
	bk = m.G0
	b = bk - 176
	m.G0 = b
	if l3 == an {
		ao = an
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ao = bl
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	ap = l2 + -1
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(ap) < 3 {
		A = l1
		goto E
	}
n:
	r = 0
	aq = Fn4625(m, l1, l2, r, l3, 19853280, 1, 3, r, r, b+108)
	a = m.M
	if aq == r {
		l = r
		goto b
	}
	A = aq
E:
	B = 0
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = Fn524(m, bm, b+64, B)
	a = m.M
	if bn != 0 {
		l = B
		goto b
	}
	ar = 16384
	as = ap + ao
	if as != 0 {
		goto F
	}
	t = ar
	V = 15
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aL == 19619052 {
		goto p
	}
	bG = Fn2866(m, aL, 19619052)
	a = m.M
	if bG != 0 {
		goto p
	}
	bH = Fn4492(m)
	a = m.M
	f = 0
G:
	aM = 1
	if uint32(aM) < uint32(t) {
		goto H
	}
	n = aM
I:
	c = Fn774(m, n, 0)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if W == 0 {
		aN = c
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W+20)))
	aO = bK
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2129
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2130
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = Fn8721(m, b+120, V, 16983231, 56)
	a = m.M
	switch u + 4 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
	bO = Fn8724(m, b+120)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u == -6 {
		goto N
	}
	X = bP
O:
	if X != 0 {
		G = X
		goto e
	}
	switch u + 5 {
	case 0:
		G = 16868017
		goto e
	default:
	case 2:
		goto P
	case 3:
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16939092
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	bR = Fn4454(m, bQ, 16834682, b)
	a = m.M
	d = c
a:
	if d == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if R == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto l
	}
	Fn2323(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69])))
	if cB != 0 {
		goto R
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70]))) = d
S:
	l = 0
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cD == 0 {
		goto T
	}
	Fn519(m, b+64)
	a = m.M
T:
	m.G0 = b + 176
	return l
F:
	at = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if at != 0 {
		goto U
	}
	ax = 15
V:
	bu = *(*int32)(unsafe.Add(a, uint32(A+8)))
	e = Fn509(m, bu)
	a = m.M
	if e == 0 {
		goto W
	}
	if e != 0 {
		goto X
	}
	Fn4503(m, 16937622, 714)
	a = m.M
s:
	aF = -1
Y:
	s = aF
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto u
	}
	Fn2323(m, e)
	a = m.M
u:
	if s != -1 {
		goto Z
	}
W:
	aI = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aJ == aI {
		aK = aI
		goto aa
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bD
aa:
	if aK == 0 {
		goto v
	}
	l = B
	goto b
U:
	bo = m.G0
	C = bo - 16
	m.G0 = C
	bp = Fn1789(m, at, C+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bq == 0 {
		D = bp
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, br, 16788227)
	a = m.M
	D = -1
ab:
	m.G0 = C + 16
	if D != -1 {
		goto ac
	}
	au = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if av == au {
		aw = au
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bt
ad:
	if aw != 0 {
		l = B
		goto b
	}
ac:
	if as == 1 {
		t = ar
		V = D
		goto o
	}
	ax = D
	goto V
v:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bF, 16885021)
	a = m.M
	l = bE
	goto b
Z:
	if -1 < s {
		t = s
		V = ax
		goto o
	}
	goto v
X:
	bv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&1 == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bx, 16928100)
		a = m.M
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(E)) {
		by = *(*int32)(unsafe.Add(a, uint32(e+12)))
		s = by * (1 - E&3)
		goto t
	}
	ay = 3
	az = int32(uint32(E) >> (uint(ay) % 32))
	aA = E & ay
	aB = az<<2 + e
	bz = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	T = bz
	U = aB + 4
	aC = az + -1
ae:
	if 3 < uint32(T) {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	F = bA | T<<30
	aD = aC + -1
	if 0 < aD {
		T = F
		U = U + -4
		aC = aD
		goto ae
	}
	if F < 0 {
		goto af
	}
	s = F * (1 - aA)
	goto t
m:
	bB = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, bB, 16800745)
	a = m.M
	goto s
af:
	if uint32(aA) < 2 {
		goto m
	}
	aE = -2147483648
	if F == aE {
		aF = aE
		goto Y
	}
	goto m
p:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = bI
	goto G
H:
	n = t
	goto I
q:
	aO = aN
	goto K
J:
	aN = W + 16
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	bU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bU != 0 {
		ab = n
		a1 = 1
		goto ag
	}
	if 2147418111 < uint32(t) {
		goto f
	}
	aQ = 65536
	aR = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if aR^2147483647 < aQ {
		goto ah
	}
	o = aR + aQ
	aS = 256
	H = c + aS
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		aT = aS
		goto ai
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aT = bW
ai:
	if o <= aT {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if bX == 0 {
		v = o
		goto aj
	}
	aU = base.I32_div_s(o, int32(4))
	if aU^2147483647 < o {
		goto ak
	}
	aV = aU
al:
	v = aV + o
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if I == 0 {
		goto am
	}
	if aW == 0 {
		goto an
	}
	bY = Fn673(m, I, v)
	a = m.M
	if bY == 0 {
		goto g
	}
	p = -1
d:
	if p != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if aa == 0 {
		aY = c
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if b1 == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	aZ = b2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ + n
	a0 = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	ab = n + a0
	a1 = 2
ag:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, ac)
	a = m.M
	ad = Fn8722(m, b+120, 4)
	a = m.M
	if ac != 0 {
		goto aq
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bN, 16939311)
	a = m.M
	d = c
	goto a
e:
	bS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16939092
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bT = Fn4454(m, bS, 16830555, b+16)
	a = m.M
	d = c
	goto a
N:
	X = 16875404
	goto O
Q:
	G = 16890529
	goto e
P:
	G = 16939073
	goto e
f:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cz, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	cA = Fn8724(m, b+120)
	a = m.M
	d = c
	goto a
ar:
	p = 0
	goto d
ah:
	bV = Fn4493(m)
	a = m.M
	p = -1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = o
	goto ar
ak:
	aV = 0
	goto al
am:
	if aW == 0 {
		goto as
	}
	Y = Fn670(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	if Y != 0 {
		goto at
	}
	p = -1
	goto d
an:
	bZ = Fn816(m, H, v)
	a = m.M
	if bZ == 0 {
		goto g
	}
	p = -1
	goto d
x:
	base.MemoryCopy(m, aX, c, int32(256))
	goto g
as:
	Z = Fn770(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	if Z != 0 {
		goto au
	}
	p = -1
	goto d
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aX = b0
	goto x
au:
	aX = Z + 16
	goto x
w:
	aZ = aY
	goto ap
ao:
	aY = aa + 16
	goto w
av:
	switch ad + 5 {
	case 0, 5, 6:
		goto aw
	case 1:
		goto y
	default:
		y = ad
	}
ax:
	cr = Fn8724(m, b+120)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if y == -6 {
		goto ay
	}
	am = cs
az:
	if am != 0 {
		Q = am
		goto h
	}
	switch y + 5 {
	case 0:
		Q = 16868017
		goto h
	default:
	case 2:
		goto aA
	case 3:
		goto aB
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16939325
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	cu = Fn4454(m, ct, 16834682, b+32)
	a = m.M
	d = c
	goto a
aq:
	Fn5299(m, ac)
	a = m.M
	goto av
y:
	cx = Fn8724(m, b+120)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cy, 16939311)
	a = m.M
	d = c
	goto a
aw:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 != 0 {
		be = ab
		q = ad
		goto z
	}
	J = ab
	K = a1
aC:
	a2 = 16
	if uint32(K) < uint32(a2) {
		goto aD
	}
	a3 = a2
aE:
	i = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[71])))
	if J^2147483647 < i {
		goto f
	}
	if i == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if i < 0 {
		goto aF
	}
	if ae^2147483647 < i {
		goto aG
	}
	j = ae + i
aH:
	a5 = 256
	L = c + a5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		a6 = a5
		goto aI
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	a6 = b6
aI:
	if j <= a6 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if b7 == 0 {
		w = j
		goto aJ
	}
	a7 = base.I32_div_s(j, int32(4))
	if a7^2147483647 < j {
		goto aK
	}
	a8 = a7
aL:
	w = a8 + j
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if N == 0 {
		goto aM
	}
	if a9 == 0 {
		goto aN
	}
	b8 = Fn673(m, N, w)
	a = m.M
	if b8 == 0 {
		goto i
	}
	k = -1
c:
	if k != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ah == 0 {
		bb = c
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if cb == 0 {
		goto aO
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bc = cc
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc + J
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, ai)
	a = m.M
	aj = Fn8722(m, b+120, 4)
	a = m.M
	if ai != 0 {
		goto aQ
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	x = Fn8724(m, b+120)
	a = m.M
	if q == 1 {
		goto aR
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bf = 16939325
	cf = m.G0
	g = cf - 32
	m.G0 = g
	if q == -6 {
		goto aS
	}
	ak = ce
aT:
	if ak != 0 {
		O = ak
		goto j
	}
	switch q + 5 {
	case 0:
		O = 16868017
		goto j
	default:
	case 2:
		goto aU
	case 3:
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	ch = Fn4454(m, cg, 16834682, g)
	a = m.M
aW:
	m.G0 = g + 32
	d = c
	goto a
aX:
	be = bd
	q = aj
	goto z
aD:
	a3 = K
	goto aE
A:
	k = 0
	goto c
aF:
	a4 = ae + i
	if -1 < a4 {
		j = a4
		goto aH
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b5, 16883831)
	a = m.M
	k = -1
	goto c
aG:
	b4 = Fn4493(m)
	a = m.M
	k = -1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = j
	goto A
aK:
	a8 = 0
	goto aL
aM:
	if a9 == 0 {
		goto aY
	}
	af = Fn670(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	if af != 0 {
		goto aZ
	}
	k = -1
	goto c
aN:
	b9 = Fn816(m, L, w)
	a = m.M
	if b9 == 0 {
		goto i
	}
	k = -1
	goto c
C:
	base.MemoryCopy(m, ba, c, int32(256))
	goto i
aY:
	ag = Fn770(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	if ag != 0 {
		goto a0
	}
	k = -1
	goto c
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(af+20)))
	ba = ca
	goto C
a0:
	ba = ag + 16
	goto C
B:
	bc = bb
	goto aP
aO:
	bb = ah + 16
	goto B
a1:
	switch aj + 5 {
	case 0, 5, 6:
		goto a2
	case 1:
		goto y
	default:
		y = aj
		goto ax
	}
aQ:
	Fn5299(m, ai)
	a = m.M
	goto a1
a2:
	bd = i + J
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cd == 0 {
		J = bd
		K = K + 1
		goto aC
	}
	goto aX
aR:
	if x == 0 {
		goto a3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bg = 16862867
	cl = m.G0
	h = cl - 32
	m.G0 = h
	if x == -6 {
		goto a4
	}
	al = ck
a5:
	if al != 0 {
		P = al
		goto k
	}
	switch x + 5 {
	case 0:
		P = 16868017
		goto k
	default:
	case 2:
		goto a6
	case 3:
		goto a7
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	cn = Fn4454(m, cm, 16834682, h)
	a = m.M
a8:
	m.G0 = h + 32
	d = c
	goto a
j:
	ci = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	cj = Fn4454(m, ci, 16830555, g+16)
	a = m.M
	goto aW
aS:
	ak = 16875404
	goto aT
aV:
	O = 16890529
	goto j
aU:
	O = 16939073
	goto j
a3:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bh = Fn776(m, c, be-cq)
	a = m.M
	if bh != 0 {
		l = bh
		goto b
	}
	d = 0
	goto a
k:
	co = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	cp = Fn4454(m, co, 16830555, h+16)
	a = m.M
	goto a8
a4:
	al = 16875404
	goto a5
a7:
	P = 16890529
	goto k
a6:
	P = 16939073
	goto k
h:
	cv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16939325
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	cw = Fn4454(m, cv, 16830555, b+48)
	a = m.M
	d = c
	goto a
ay:
	am = 16875404
	goto az
aB:
	Q = 16890529
	goto h
aA:
	Q = 16939073
	goto h
r:
	goto S
R:
	Fn2582(m, d)
	a = m.M
	goto r
}
func Fn6180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, x, J, K, L, y, r, t, u, v, o, aq, ar, as, f, at int32
	var N, O, au, av, z, aw, ax, ay, az, b, s, A, P, Q, aA, g int32
	var aB, R, B, c, S, p, aC, aD, aE, aF, aG, aH, aI, C, T, aJ int32
	var aK, aL, aM, aN, j, U, V, aO, W, aP, h, aQ, X, Y, D, d int32
	var Z, q, E, aR, aS, aa, k, ab, ac, aT, ad, aU, i, ae, af, F int32
	var e, ag, G, H, aV, aW, aX, n, ah, ai, aj, ak, al, am, an, w int32
	var aY, aZ, l, ao, ap int32
	_ = aJ
	if l3 != 0 {
		goto j
	}
	b = 19697544
a:
	if b == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = s & 32
	P = int32(uint32(s)>>2) & 7
	switch P + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if A == 0 {
		goto n
	}
	if s&64 != 0 {
		goto o
	}
	ad = 28
p:
	i = b + ad
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 34
	ae = 1
	if l2 < ae {
		ap = ae
		goto r
	}
	af = *(*int32)(unsafe.Add(a, _consts[72]))
	F = l0
	e = 1
	ag = l2
	G = l0
	H = l0
s:
	switch P + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	n = aX
f:
	switch n + -8 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto g
	case 4:
		goto y
	case 5:
		goto z
	case 26:
		goto A
	default:
	}
	if n != 92 {
		goto g
	}
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ah)%32)))) = 395136991324
	l = e + ah
b:
	ao = ag + -1
	if ao != 0 {
		F = F + 4
		e = l
		ag = ao
		G = G + 1
		H = H + 2
		goto s
	}
	ap = l
r:
	*(*int32)(unsafe.Add(a, uint32(i+ap<<2))) = 34
k:
	return b
j:
	if 128 <= uint32(l1) {
		goto B
	}
	I = 1
	r = 20
	t = I
	u = 0
	v = 64
	o = I
e:
	if -1 < l3 {
		goto C
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ar, 16782917)
	a = m.M
	b = aq
	goto a
D:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, az, 16782867)
	a = m.M
	b = ay
	goto a
B:
	x = 28
	if !(256 <= uint32(l1)) {
		J = 1
		K = 0
		r = x
		t = J
		u = K
		v = K
		o = J
		goto e
	}
	if !(65536 <= uint32(l1)) {
		L = 0
		r = x
		t = L
		u = 1
		v = L
		o = 2
		goto e
	}
	if 1114112 <= uint32(l1) {
		goto D
	}
	y = 0
	r = x
	t = y
	u = y
	v = y
	o = 4
	goto e
C:
	if !(uint32(l3) < uint32(int32(uint32(r^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		as = Fn4493(m)
		a = m.M
		b = as
		goto a
	}
	f = Fn2589(m, r+o*(l3+1))
	a = m.M
	if f == 0 {
		at = Fn4493(m)
		a = m.M
		b = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19646544
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = N + 1
E:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l3
	O = f + 16
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = au&-256 | o<<2 | v | 32
	if !(127 < uint32(l1)) {
		av = 0
		*(*uint8)(unsafe.Add(a, uint32(f+20+l3))) = uint8(av)
		b = f
		goto a
	}
	z = f + 28
	if t != 0 {
		aw = 0
		*(*uint8)(unsafe.Add(a, uint32(z+l3))) = uint8(aw)
		*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
		b = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
	if u != 0 {
		ax = 0
		*(*uint16)(unsafe.Add(a, uint32(z+l3<<1))) = uint16(ax)
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+l3<<2))) = 0
	b = f
	goto a
m:
	if A == 0 {
		goto F
	}
	if s&64 != 0 {
		goto G
	}
	W = 28
H:
	h = b + W
I:
	aQ = 34
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aQ)
	X = 1
	if l2 < X {
		ac = X
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	D = l0
	d = 1
	Z = l2
K:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	switch q + -8 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto h
	case 4:
		goto O
	case 5:
		goto P
	case 26:
		goto Q
	default:
	}
	if q != 92 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6029404
	k = d + 2
c:
	ab = Z + -1
	if ab != 0 {
		D = D + 2
		d = k
		Z = ab
		goto K
	}
	ac = k
J:
	aT = 34
	*(*uint16)(unsafe.Add(a, uint32(h+ac<<1))) = uint16(aT)
	return b
l:
	if A == 0 {
		goto R
	}
	if s&64 != 0 {
		goto S
	}
	Q = 28
T:
	g = b + Q
U:
	aB = 34
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aB)
	R = 1
	if l2 < R {
		V = R
		goto V
	}
	B = l0
	c = 1
	S = l2
W:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch p + -8 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto i
	case 4:
		goto aa
	case 5:
		goto ab
	case 26:
		goto ac
	default:
	}
	if p != 92 {
		goto i
	}
	aC = 23644
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aC)
	j = c + 2
d:
	U = S + -1
	if U != 0 {
		B = B + 1
		c = j
		S = U
		goto W
	}
	V = j
V:
	aO = 34
	*(*uint8)(unsafe.Add(a, uint32(g+V))) = uint8(aO)
	return b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = aA
	goto U
S:
	Q = 20
	goto T
i:
	if 31 < uint32(p) {
		goto ad
	}
	C = g + c
	*(*int32)(unsafe.Add(a, uint32(C))) = 808482140
	T = 4
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(p)>>(uint(T)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(C+T))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[72]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(C+5))) = uint8(aN)
	j = c + 6
	goto d
Y:
	aI = 29788
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aI)
	j = c + 2
	goto d
ab:
	aH = 29276
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aH)
	j = c + 2
	goto d
Z:
	aG = 28252
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aG)
	j = c + 2
	goto d
aa:
	aF = 26204
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aF)
	j = c + 2
	goto d
X:
	aE = 25180
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aE)
	j = c + 2
	goto d
ac:
	aD = 8796
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aD)
	j = c + 2
	goto d
ad:
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(p)
	j = c + 1
	goto d
F:
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = aP
	goto I
G:
	W = 20
	goto H
h:
	if 31 < uint32(q) {
		goto ae
	}
	E = h + d<<1
	*(*int64)(unsafe.Add(a, uint32(E))) = 13511005048209500
	aR = int32(*(*int8)(unsafe.Add(a, uint32(Y+int32(uint32(q)>>4)))))
	*(*uint16)(unsafe.Add(a, uint32(E+8))) = uint16(aR)
	aS = int32(*(*int8)(unsafe.Add(a, uint32(Y+q&15))))
	*(*uint16)(unsafe.Add(a, uint32(E+10))) = uint16(aS)
	k = d + 6
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7602268
	k = d + 2
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7471196
	k = d + 2
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7209052
	k = d + 2
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6684764
	k = d + 2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6422620
	k = d + 2
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 2228316
	k = d + 2
	goto c
ae:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(h+d<<(uint(aa)%32)))) = uint16(q)
	k = d + aa
	goto c
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = aU
	goto q
o:
	ad = 20
	goto p
u:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	n = aW
	goto f
t:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	n = aV
	goto f
g:
	if 31 < uint32(n) {
		goto af
	}
	w = i + e<<2
	*(*int64)(unsafe.Add(a, uint32(w))) = 502511173724
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 206158430256
	aY = int32(*(*int8)(unsafe.Add(a, uint32(af+int32(uint32(n)>>4)))))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = aY
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(af+n&15))))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = aZ
	l = e + 6
	goto b
w:
	an = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(an)%32)))) = 498216206428
	l = e + an
	goto b
z:
	am = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(am)%32)))) = 489626271836
	l = e + am
	goto b
x:
	al = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(al)%32)))) = 472446402652
	l = e + al
	goto b
y:
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ak)%32)))) = 438086664284
	l = e + ak
	goto b
v:
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(aj)%32)))) = 420906795100
	l = e + aj
	goto b
A:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ai)%32)))) = 146028888156
	l = e + ai
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(i+e<<2))) = n
	l = e + 1
	goto b
}
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, aY, b, aZ, af, I, n, ag, ah, k, ai, a0, a1, aj, ak, al int32
	var am, J, an, K, A, ao, ap, aq, a2, a3, L, ar, as, at, au, av int32
	var N, aw, ax, a4, ay, O, az, P, o, h, p, aA, B, Q, aB, c int32
	var aC, aD, i, a5, q, aE, aF, a6, a7, a8, R, a9, d, S, ba, bb int32
	var aG, C, bc, T, e, U, V, W, aH, j, bd, be, bf, bg, r, aI int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, D, aJ, aK, f, E, s, aL int32
	var bq, aM, br, F, bs, t, u, bt, bu, aN, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, v, bG, G, X, bH, bI, aO, l, w, aP, aQ int32
	var H, Y, Z, aR, bJ, aa, aS, ab, aT, aU, bK, aV, aW, x, aX, bL int32
	var bM, bN, y, ac, bO, bP, ad, bQ, g, bR int32
	var z int64
	_ = a7
	ae = 0
	aY = m.G0
	b = aY - 96
	m.G0 = b
	if l3 == ae {
		af = ae
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	af = aZ
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	if l1 == I {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		k = l1
		goto u
	}
c:
	n = 0
	ag = 1
	ah = Fn4625(m, l1, l2, n, l3, 19870100, ag, ag, n, n, b+64)
	a = m.M
	if ah == n {
		g = n
		goto a
	}
	k = ah
u:
	ai = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = Fn524(m, a0, b+16, ai)
	a = m.M
	if a1 != 0 {
		g = ai
		goto a
	}
	aj = af + l2
	ak = aj + -1
	if ak != 0 {
		goto v
	}
	O = 0
d:
	az = 0
	P = O
	o = az
	h = az
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = int32(uint32(p+3)>>2) * 5
	if h != 0 {
		goto w
	}
	B = aA
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 1 {
		goto y
	}
	aB = Q
z:
	if h != 0 {
		goto A
	}
	c = Q
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		i = B
		goto f
	}
	aD = base.I32_rem_s(p, int32(4))
	if aD == 0 {
		i = B
		goto f
	}
	i = aD + B + -4
f:
	if c == 0 {
		q = i
		goto g
	}
	if i < 1 {
		q = i
		goto g
	}
	a5 = base.I32_div_u_s(i+-1, c)
	q = a5 + i
g:
	if -1 < q {
		goto C
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 19619052 {
		goto h
	}
	a6 = Fn2866(m, aF, 19619052)
	a = m.M
	if a6 != 0 {
		goto h
	}
	a7 = Fn4492(m)
	a = m.M
	R = 0
D:
	if R == 0 {
		g = aE
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn4467(m, a9, 16981316)
	a = m.M
	g = aE
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bR == 0 {
		goto E
	}
	Fn519(m, b+16)
	a = m.M
E:
	m.G0 = b + 96
	return g
v:
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if al != 0 {
		goto F
	}
	K = ak
	A = 0
G:
	ao = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ao == 0 {
		as = K
		goto i
	}
	ap = 0
	aq = Fn1806(m, ao, b+12, 4, 31)
	a = m.M
	if aq < ap {
		L = ap
		goto j
	}
	if uint32(aq) < 5 {
		L = 1
		goto j
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4467(m, a3, 16800829)
	a = m.M
	L = a2
j:
	if L != 0 {
		goto H
	}
	g = 0
	goto a
F:
	am = 0
	J = Fn2345(m, al)
	a = m.M
	if J < am {
		g = am
		goto a
	}
	an = aj + -2
	if an == 0 {
		O = J
		goto d
	}
	K = an
	A = J
	goto G
i:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if au == at {
		aw = at
		goto k
	}
	av = 0
	N = Fn2345(m, au)
	a = m.M
	if N < av {
		g = av
		goto a
	}
	if 2 <= uint32(as) {
		aw = N
		goto k
	}
	P = A
	o = N
	h = 0
	goto e
H:
	ar = K + -1
	if ar == 0 {
		O = A
		goto d
	}
	as = ar
	goto i
k:
	ax = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ay = Fn2345(m, a4)
	a = m.M
	if ay < ax {
		g = ax
		goto a
	}
	P = A
	o = aw
	h = ay
	goto e
w:
	B = aA + 4
	goto x
y:
	aB = 2
	goto z
A:
	c = aB
	goto B
C:
	d = Fn774(m, q, 0)
	a = m.M
	if d != 0 {
		goto I
	}
	g = 0
	goto a
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = a8
	goto D
I:
	S = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if S == 0 {
		aG = d
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if ba == 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S+20)))
	C = bb
K:
	if h == 0 {
		T = C
		goto L
	}
	bc = 32316
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bc)
	T = C + 2
L:
	if p < 4 {
		f = T
		E = aC
		s = p
		goto M
	}
	e = T
	U = aC
	V = p
N:
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = 8
	j = int32(uint32((W^base.I32_rotr(W, int32(16)))&-16711936)>>(uint(aH)%32)) ^ base.I32_rotr(W, aH)
	if j != 0 {
		goto O
	}
	bd = 122
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bd)
	D = e + 1
m:
	aJ = U + 4
	aK = V + -4
	if 7 < V {
		e = D
		U = aJ
		V = aK
		goto N
	}
	f = D
	E = aJ
	s = aK
M:
	if s < 1 {
		v = f
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if s != 1 {
		goto P
	}
	F = aL << 16
o:
	if o == 0 {
		goto p
	}
	if F != 0 {
		goto p
	}
	bs = 122
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bs)
	v = f + 1
n:
	if h == 0 {
		G = v
		goto Q
	}
	bG = 15998
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bG)
	G = v + 2
Q:
	if c == 0 {
		y = G
		goto b
	}
	if q == 0 {
		y = G
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if X == 0 {
		aO = d
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bH == 0 {
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X+20)))
	l = bI
S:
	w = G - l
	if uint32(w) <= uint32(c) {
		aW = w
		goto T
	}
	aP = base.I32_div_u_s(w+-1, c)
	aQ = aP + w
	H = aP * c
	if H == 0 {
		goto r
	}
	Y = w - H
	Z = l + aQ - Y
	aR = l + H
	if Y == 0 {
		goto U
	}
	base.MemoryCopy(m, Z, aR, Y)
U:
	bJ = 10
	*(*uint8)(unsafe.Add(a, uint32(Z+-1))) = uint8(bJ)
	if H == c {
		goto r
	}
	aa = 0 - c
	aS = Z
	ab = aR + aa
V:
	aT = aS + aa
	aU = aT + -1
	if c == 0 {
		goto W
	}
	base.MemoryCopy(m, aU, ab, c)
W:
	bK = 10
	*(*uint8)(unsafe.Add(a, uint32(aT+-2))) = uint8(bK)
	aV = ab + aa
	if aV != l {
		aS = aU
		ab = aV
		goto V
	}
r:
	aW = aQ
T:
	x = l + aW
	if h == 0 {
		y = x
		goto b
	}
	aX = x + -2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bL != 10 {
		y = x
		goto b
	}
	bM = 126
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bM)
	bN = 10
	*(*uint8)(unsafe.Add(a, uint32(x+-3))) = uint8(bN)
	y = x
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if ac == 0 {
		ad = d
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bO == 0 {
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = bP
s:
	bQ = Fn776(m, d, y-ad)
	a = m.M
	g = bQ
	goto a
l:
	C = aG
	goto K
J:
	aG = S + 16
	goto l
O:
	if P == 0 {
		goto Y
	}
	if j == 538976288 {
		be = 121
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(be)
		D = e + 1
		goto m
	}
Y:
	bf = base.I32_div_u_s(j, int32(52200625))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bg)
	r = 85
	aI = base.I32_div_u_s(j, r)
	bh = base.I32_rem_u_s(aI, r)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(bi)
	bj = base.I32_div_u_s(j, int32(7225))
	bk = base.I32_rem_u_s(bj, r)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(bl)
	bm = base.I32_div_u_s(j, int32(614125))
	bn = base.I32_rem_u_s(bm, r)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j-aI*r)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(bp)
	D = e + 5
	goto m
P:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	aM = bq<<8 | aL<<16
	if uint32(s) < 3 {
		F = aM
		goto o
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	F = aM | br
	goto o
p:
	t = F << 8
	if o != 0 {
		goto Z
	}
	u = s + 1
aa:
	if uint32(u) < 5 {
		goto ab
	}
	bt = base.I32_rem_u_s(t, int32(85))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(bu)
ac:
	aN = 85
	bv = base.I32_div_u_s(t, aN)
	bw = base.I32_rem_u_s(bv, aN)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(bx)
ad:
	by = base.I32_div_u_s(t, int32(7225))
	bz = base.I32_rem_u_s(by, int32(85))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(bA)
ae:
	bB = base.I32_div_u_s(t, int32(52200625))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bC)
	bD = base.I32_div_u_s(t, int32(614125))
	bE = base.I32_rem_u_s(bD, int32(85))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(bF)
	v = f + u
	goto n
af:
	if uint32(u) < 3 {
		goto ae
	}
	goto ad
ab:
	if u != 4 {
		goto af
	}
	goto ac
Z:
	u = 5
	goto aa
q:
	l = aO
	goto S
R:
	aO = X + 16
	goto q
X:
	ad = ac + 16
	goto s
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bD, b, bE, ar, as, bF, A, at, au, B, av, k, Z, bG, N int32
	var bH, bI, aw, bJ, bK, bL, ax, bM, ay, bN, bO, bP, bQ, bR, C, az int32
	var aA, bS, bT, v, bU, bV, bW, r, bX, bY, bZ, aB, b0, aC, b1, b2 int32
	var aD, aE, aF, b3, aG, b4, aH, aa, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, b5, b6, b7, aS, ab, O, aT, aU, aV, f, aW, b8, e, D int32
	var aX, aY, ac, b9, ca, aZ, ad, a0, g, P, ae, w, c, s, j, a1 int32
	var Q, a2, a3, cb, cc, cd, af, ce, cf, a4, cg, ch, a5, a6, a7, l int32
	var n, a8, ci, E, a9, ba, F, cj, G, bb, bc, H, ck, I, bd, be int32
	var bf, J, cl, bg, o, h, i, cm, R, ag, cn, bh, bi, bj, ah, ai int32
	var S, x, y, T, bk, co, bl, bm, cp, bn, cq, cr, cs, aj, ct, cu int32
	var cv, U, cw, ak, bo, z, bp, cx, cy, cz, al, cA, cB, cC, cD, t int32
	var am, bq, br, cE, cF, bs, cG, cH, cI, an, cJ, p, q, u, bt, V int32
	var bu, bv, bw, bx, ao, cK, cL, ap, cM, W, by, bz, X, cN, cO, K int32
	var bA, bB, bC, d, cP, cQ int32
	var L, cR, cS, cT, cU, cV, Y int64
	_, _, _, _, _, _, _, _, _, _ = bR, b0, b6, cc, ch, cr, cv, cw, cy, cH
	aq = 0
	bD = m.G0
	b = bD - 176
	m.G0 = b
	if l3 == aq {
		ar = aq
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ar = bE
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	cR = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	if l1 == as {
		goto k
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		B = l1
		goto C
	}
k:
	A = 0
	at = 1
	au = Fn4625(m, l1, l2, A, l3, 19870264, at, at, A, A, b+128)
	a = m.M
	if au == A {
		d = A
		goto a
	}
	B = au
C:
	av = 0
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = b + 80
	bG = m.G0
	N = bG - 16
	m.G0 = N
	if k != 0 {
		goto D
	}
	Fn519(m, Z)
	a = m.M
	C = 1
g:
	m.G0 = N + 16
	if C == 0 {
		d = av
		goto a
	}
	az = ar + l2
	aA = az + -1
	if aA != 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aK = bS
	aL = bT
	aM = 17565248
	aN = 0
F:
	O = aK
	aT = aL
	aU = aM
	aV = aN
	f = 0
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW == 0 {
		goto H
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
H:
	b8 = base.I32_div_u_s(O+4, int32(5))
	e = Fn774(m, b8<<2, 0)
	a = m.M
	if e != 0 {
		goto I
	}
	D = 0
	if f == D {
		d = D
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		d = D
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY == 0 {
		bC = D
		goto l
	}
	d = D
a:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cP == 0 {
		goto J
	}
	Fn519(m, b+80)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cQ == 0 {
		goto K
	}
	Fn519(m, b+32)
	a = m.M
K:
	m.G0 = b + 176
	return d
D:
	bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aw&64 != 0 {
		goto M
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bK, 16808561)
	a = m.M
	C = bJ
	goto g
L:
	ay = 0
	bN = Fn524(m, k, Z, ay)
	a = m.M
	if bN != 0 {
		goto N
	}
	C = 131072
	goto g
M:
	if aw&32 == 0 {
		goto O
	}
	ax = k + 20
P:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bM
	C = 1
	goto g
O:
	bL = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ax = bL
	goto P
N:
	bO = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = Fn4454(m, bQ, 17025393, N)
	a = m.M
	C = ay
	goto g
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aR == 19619052 {
		goto n
	}
	b5 = Fn2866(m, aR, 19619052)
	a = m.M
	if b5 != 0 {
		goto n
	}
	b6 = Fn4492(m)
	a = m.M
	aS = 0
Q:
	ab = Fn6658(m, aS, v, 85, -1)
	a = m.M
	if ab == 0 {
		d = 0
		goto a
	}
	O = aO
	aT = aP
	aU = ab + 16
	aV = aQ
	f = ab
	goto G
E:
	v = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if v == 0 {
		aD = aA
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+87))))
	if bV&8 != 0 {
		goto R
	}
	bW = m.G0
	r = bW - 16
	m.G0 = r
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	if v != 19619644 {
		goto S
	}
	aB = 16896318
T:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17022604
	*(*int32)(unsafe.Add(a, uint32(r))) = 16981342
	b0 = Fn4454(m, bX, 16823403, r)
	a = m.M
	m.G0 = r + 16
	d = av
	goto a
o:
	aE = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if aE == 0 {
		goto U
	}
	aF = 0
	b3 = Fn524(m, aE, b+32, aF)
	a = m.M
	if b3 != 0 {
		d = aF
		goto a
	}
	if uint32(aD) < 2 {
		aa = 0
		goto V
	}
U:
	aG = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aH = Fn2345(m, b4)
	a = m.M
	if aH < aG {
		d = aG
		goto a
	}
	aa = aH
V:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v != 0 {
		aO = aI
		aP = aJ
		aQ = aa
		goto m
	}
	aK = aI
	aL = aJ
	aM = 17565248
	aN = aa
	goto F
R:
	aC = az + -2
	if aC != 0 {
		aD = aC
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = b1
	aP = b2
	aQ = 0
	goto m
S:
	bY = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	aB = bZ
	goto T
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aS = b7
	goto Q
l:
	Fn2323(m, f)
	a = m.M
	d = bC
	goto a
I:
	ac = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if ac == 0 {
		aZ = e
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if b9 == 0 {
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = ca
X:
	if O < 1 {
		bv = ad
		goto q
	}
	a0 = 0
	g = O
	P = aT
	ae = 1
	w = a0
	c = ad
	s = a0
r:
	if ae&1 == 0 {
		Q = 84
		goto Y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+j))))
	if 84 < uint32(a1) {
		goto Z
	}
	Q = a1
Y:
	if w != 4 {
		goto aa
	}
	if 50529027 < uint32(s) {
		goto ab
	}
	a2 = s * 85
	if uint32(a2) <= uint32(Q^-1) {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a3 == 19619052 {
		goto s
	}
	cb = Fn2866(m, a3, 19619052)
	a = m.M
	if cb != 0 {
		goto s
	}
	cc = Fn4492(m)
	a = m.M
	af = 0
ad:
	if af == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a4 = cf - g
	cg = base.I32_rem_s(a4, int32(5))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 - cg
	ch = Fn4454(m, ce, 16919385, b)
	a = m.M
c:
	if e == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if W == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto h
	}
	Fn2323(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	cN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	if cN != 0 {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70]))) = e
af:
	K = 0
	if f == K {
		d = K
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		d = K
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		d = K
		goto a
	}
	bC = K
	goto l
p:
	ad = aZ
	goto X
W:
	aZ = ac + 16
	goto p
q:
	if f == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if ao == 0 {
		ap = e
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if cK == 0 {
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	ap = cL
u:
	cM = Fn776(m, e, bv-ap)
	a = m.M
	d = cM
	goto a
ah:
	bv = q
	goto q
d:
	bt = P + 1
	V = g + -1
	bu = base.B2i32(0 < V)
	if 0 < V {
		g = V
		P = bt
		ae = bu
		w = p
		c = q
		s = u
		goto r
	}
	if p != 0 {
		g = V
		P = bt
		ae = bu
		w = p
		c = q
		s = u
		goto r
	}
	goto ah
e:
	am = 0
	if aV != 0 {
		goto ai
	}
	p = 0
	q = t
	u = am
	goto d
aa:
	p = w + 1
	q = c
	u = Q + s*85
	goto d
ac:
	U = 1
	cw = base.B2i32(g < U)
	if g < U {
		goto aj
	}
	ak = U
ak:
	bo = ak + 3
	if bo == 0 {
		goto al
	}
	z = Q + a2
	if -3 < g {
		goto am
	}
	t = c
	goto e
Z:
	if aW == 0 {
		goto v
	}
	a5 = int32(1) << (uint(j&7) % 32)
	a6 = b + 144 + int32(uint32(j)>>3)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a5&a7 != 0 {
		p = w
		q = c
		u = s
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = 0
	if l&3 == a8 {
		goto w
	}
	if n == 0 {
		goto w
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ci != j&255 {
		goto an
	}
	x = l
	y = n
f:
	T = x
	bk = y
ao:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if co != j&255 {
		goto ap
	}
	bm = T
aq:
	if bm == 0 {
		goto v
	}
	cp = int32(int64(a7) | int64(a5))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cp)
	p = w
	q = c
	u = s
	goto d
s:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = cd
	goto ad
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bn == 19619052 {
		goto x
	}
	cq = Fn2866(m, bn, 19619052)
	a = m.M
	if cq != 0 {
		goto x
	}
	cr = Fn4492(m)
	a = m.M
	aj = 0
ar:
	if aj == 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu - g
	cv = Fn4454(m, ct, 16915119, b+16)
	a = m.M
	goto c
j:
	bm = 0
	goto aq
b:
	if o == 0 {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cm == j&255 {
		ai = h
		S = i
		goto y
	}
	if uint32(i) < 4 {
		ai = h
		S = i
		goto y
	}
	R = h
	ag = i
as:
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = cn ^ j&255*16843009
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		x = R
		y = ag
		goto f
	}
	bj = R + 4
	ah = ag + -4
	if 3 < uint32(ah) {
		R = bj
		ag = ah
		goto as
	}
	ai = bj
	S = ah
y:
	if S == 0 {
		goto j
	}
	x = ai
	y = S
	goto f
w:
	o = base.B2i32(n != a8)
	h = l
	i = n
	goto b
an:
	E = n + -1
	a9 = 0
	ba = base.B2i32(E != a9)
	F = l + 1
	if F&3 == a9 {
		o = ba
		h = F
		i = E
		goto b
	}
	if E == 0 {
		o = ba
		h = F
		i = E
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cj == j&255 {
		x = F
		y = E
		goto f
	}
	G = n + -2
	bb = 0
	bc = base.B2i32(G != bb)
	H = l + 2
	if H&3 == bb {
		o = bc
		h = H
		i = G
		goto b
	}
	if G == 0 {
		o = bc
		h = H
		i = G
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ck == j&255 {
		x = H
		y = G
		goto f
	}
	I = n + -3
	bd = 0
	be = base.B2i32(I != bd)
	bf = 3
	J = l + bf
	if J&bf == bd {
		o = be
		h = J
		i = I
		goto b
	}
	if I == 0 {
		o = be
		h = J
		i = I
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cl == j&255 {
		x = J
		y = I
		goto f
	}
	bg = n + -4
	o = base.B2i32(bg != 0)
	h = l + 4
	i = bg
	goto b
ap:
	bl = bk + -1
	if bl != 0 {
		T = T + 1
		bk = bl
		goto ao
	}
	goto j
x:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = cs
	goto ar
am:
	cB = int32(uint32(z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cB)
	if g != -2 {
		goto at
	}
	t = c + 1
	goto e
al:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bp == 19619052 {
		goto z
	}
	cx = Fn2866(m, bp, 19619052)
	a = m.M
	if cx != 0 {
		goto z
	}
	cy = Fn4492(m)
	a = m.M
	al = 0
au:
	if al == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn4467(m, cA, 16849052)
	a = m.M
	goto c
aj:
	ak = g
	goto ak
z:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = cz
	goto au
at:
	cC = int32(uint32(z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cC)
	if bo == 2 {
		t = c + 2
		goto e
	}
	cD = int32(uint32(z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cD)
	if g == 0 {
		t = c + 3
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	t = c + 4
	goto e
ai:
	if !(g < U) {
		p = 0
		q = t
		u = am
		goto d
	}
	bq = 1 - ak
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[80])))
	cE = base.I32_div_u_s(z&(int32(-1)<<(uint(bq<<3)%32)), br)
	cF = base.I32_div_u_s(z, br)
	if cE == cF {
		p = 0
		q = t
		u = am
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bs == 19619052 {
		goto A
	}
	cG = Fn2866(m, bs, 19619052)
	a = m.M
	if cG != 0 {
		goto A
	}
	cH = Fn4492(m)
	a = m.M
	an = 0
av:
	if an == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn4467(m, cJ, 16805849)
	a = m.M
	goto c
A:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	an = cI
	goto av
ag:
	ap = ao + 16
	goto u
t:
	goto af
ae:
	Fn2582(m, e)
	a = m.M
	goto t
}
func Fn6760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var g, B, C, D, o, E, at, b, p, F, G, au, av, H, I, c int32
	var J, aw, K, L, N, q, h, O, r, s, t, i, P, j, k, u int32
	var Q, l, ax, R, S, T, U, V, ay, W, az, X, d, e, aA, Y int32
	var Z, aB, aC, aD, aa, aE, aF, ab, v, w, aG, aH, ac, x, y, aI int32
	var aJ, aK, aL, ad, aM, aN, aO, aP, aQ, aR, aS, aT, ae, aU, af, aV int32
	var ag, aW, ah, ai, aX, aY, aj, aZ, a0, a1, a2, a3, a4, ak, a5, al int32
	var a6, a7, a8, a9, z, f, am, an, ao, ba, bb, bc, ap, aq, bd, be int32
	var bf, ar, as, A int32
	var n int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aF, aH, aJ, aL, aN, aP, aS, aY, a0, bb, bc, be, bf
	g = l2
	B = l6
	C = l7
	D = l10
	o = l11
	E = 0
	at = m.G0
	b = at - 240
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&4 == E {
		I = F
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	au = *(*int32)(unsafe.Add(a, uint32(G+16)))
	av = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = au + av
	I = F + H<<2 + (H+3)&-4 + 4
l:
	c = Fn4589(m, I, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != E))<<3)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
m:
	Fn2386(m, c)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aw&4 == 0 {
		goto g
	}
	Fn2054(m, c, l0)
	a = m.M
g:
	if c == 0 {
		goto b
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if h == K {
		j = q
		k = h
		goto d
	}
	if h != q&255 {
		j = q
		k = h
		goto d
	}
	O = 1
	r = L + O
	s = N + O
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if i == 0 {
		j = t
		k = i
		goto d
	}
	P = 1
	if i == t&255 {
		r = r + P
		s = s + P
		goto n
	}
	j = t
	k = i
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = u
	Q = c + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.B2i32(k-j&255 == u)
	l = c + -8
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax == u {
		goto o
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 240
	return A
b:
	A = 0
	goto e
p:
	X = *(*int32)(unsafe.Add(a, uint32(Q)))
	d = X & -3
	if g < 1 {
		goto q
	}
	if d == 1 {
		goto r
	}
	e = 32
s:
	if uint32(g) <= uint32(e) {
		goto t
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aA = base.B2i32(d == 1)
	if d == 1 {
		goto u
	}
	Y = 16823285
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if d == 1 {
		goto w
	}
	Z = 32
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn4454(m, aB, 16933527, b)
	a = m.M
a:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
o:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	V = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | ay&3
	W = R + 3824
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	goto p
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aD == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if uint32(aa) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16780479
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = Fn4454(m, aE, 16914485, b+112)
	a = m.M
	goto a
r:
	e = 64
	goto s
u:
	Y = 16938803
	goto v
w:
	Z = 64
	goto x
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if ab == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if v == 0 {
		goto i
	}
	if d == 1 {
		goto y
	}
	w = 8
z:
	if !(uint32(v) <= uint32(w)) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16792204
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
		aG = *(*int32)(unsafe.Add(a, _consts[3]))
		aH = Fn4454(m, aG, 16914485, b+96)
		a = m.M
		goto a
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	if ac == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if x == 0 {
		goto f
	}
	if d == 1 {
		goto A
	}
	y = 8
B:
	if uint32(x) <= uint32(y) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16853341
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = Fn4454(m, aI, 16914485, b+80)
	a = m.M
	goto a
y:
	w = 16
	goto z
f:
	if uint32(B) < 256 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16784321
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1095216660480
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = Fn4454(m, aK, 16783429, b+16)
	a = m.M
	goto a
A:
	y = 16
	goto B
C:
	ad = -256
	if !(uint32(ad) < uint32(C+ad)) {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16874336
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1095216660481
		aM = *(*int32)(unsafe.Add(a, _consts[3]))
		aN = Fn4454(m, aM, 16783429, b+32)
		a = m.M
		goto a
	}
	if !(uint32(D) < 256) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16874331
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1095216660480
		aO = *(*int32)(unsafe.Add(a, _consts[3]))
		aP = Fn4454(m, aO, 16783429, b+48)
		a = m.M
		goto a
	}
	if o < 0 {
		goto D
	}
	if uint32(o) <= uint32(e) {
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16883377
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = Fn4454(m, aR, 16783429, b+64)
	a = m.M
	goto a
E:
	if uint64(l9) < 281474976710656 {
		goto F
	}
	if d == 0 {
		aT = *(*int32)(unsafe.Add(a, _consts[50]))
		Fn4467(m, aT, 16905698)
		a = m.M
		goto a
	}
F:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if ab == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ae == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, b+224, aU, ae)
j:
	if ac == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if af == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	base.MemoryCopy(m, b+208, aV, af)
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(g)
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
	*(*uint16)(unsafe.Add(a, uint32(b)+194)) = uint16(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l8
	*(*uint8)(unsafe.Add(a, uint32(b)+179)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+178)) = uint8(B)
	aW = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 224
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X != 1 {
		goto G
	}
	ai = Fn8833(m, b+176, base.B2i32(l12 != 0), ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ai
	if ai == 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[0]))
		aY = Fn1228(m, aX)
		a = m.M
		goto a
	}
H:
	if l1 == 0 {
		A = c
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&16 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a3, 16880272)
	a = m.M
	goto a
G:
	aj = Fn8820(m, b+176, base.B2i32(l12 != 0), ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aj
	if aj != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1228(m, aZ)
	a = m.M
	goto a
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(a4+80)))
	if ak != 0 {
		goto J
	}
	al = 0
K:
	if al == 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, a6, 16928316)
		a = m.M
		goto a
	}
	a7 = Fn524(m, l1, b+132, 0)
	a = m.M
	if a7 == -1 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a8 < 2 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, a9, 16863129)
	a = m.M
	Fn519(m, b+132)
	a = m.M
	goto a
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = base.B2i32(a5 != 0)
	goto K
L:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z < 2049 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ba != 1 {
		goto N
	}
	bb = Fn8834(m, am, ao, an)
	a = m.M
	if f != 0 {
		goto O
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn519(m, b+132)
	a = m.M
	A = c
	goto e
M:
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bd != 1 {
		goto P
	}
	be = Fn8834(m, ap, aq, z)
	a = m.M
	goto c
N:
	bc = Fn8821(m, am, ao, an)
	a = m.M
	if f != 0 {
		goto Q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto c
O:
	Fn5299(m, f)
	a = m.M
	goto R
Q:
	Fn5299(m, f)
	a = m.M
	goto c
P:
	bf = Fn8821(m, ap, aq, z)
	a = m.M
	goto c
}
func Fn7052(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, l, E, W, X, Y, b, z, F, G, H, I, c, n, o, p int32
	var q, r, s, t, k, u, d, e, f, g, h, i, y, J, K, j int32
	var L, A, N, B, O, P, Z, Q, C, R, aa, ab, D, ac, ad, ae int32
	var af, v, w, ag, S, T, U, ah, x int32
	_, _ = X, ad
	V = m.G0
	l = V - 256
	m.G0 = l
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19619052 {
		goto c
	}
	W = Fn2866(m, E, 19619052)
	a = m.M
	if W != 0 {
		goto c
	}
	X = Fn4492(m)
	a = m.M
	b = 0
f:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	F = Fn2580(m, z, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	G = -1
	if F == z {
		x = G
		goto a
	}
	H = b + 4
	I = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	c = Fn2580(m, I, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if c == 0 {
		x = G
		goto a
	}
	n = 3086
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	o = 3087
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	p = 3088
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	q = 3089
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	r = 3090
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	s = 3091
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = 3092
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17827612
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 16840261
	u = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d+72))) = n
	*(*int32)(unsafe.Add(a, uint32(d+68))) = o
	*(*int32)(unsafe.Add(a, uint32(d+64))) = p
	*(*int32)(unsafe.Add(a, uint32(d+60))) = q
	*(*int32)(unsafe.Add(a, uint32(d+56))) = r
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	*(*int32)(unsafe.Add(a, uint32(d+48))) = t
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 17827620
	*(*int32)(unsafe.Add(a, uint32(d+76))) = k
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 16850119
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e+112))) = n
	*(*int32)(unsafe.Add(a, uint32(e+108))) = o
	*(*int32)(unsafe.Add(a, uint32(e+104))) = p
	*(*int32)(unsafe.Add(a, uint32(e+100))) = q
	*(*int32)(unsafe.Add(a, uint32(e+96))) = r
	*(*int32)(unsafe.Add(a, uint32(e+92))) = s
	*(*int32)(unsafe.Add(a, uint32(e+88))) = t
	*(*int32)(unsafe.Add(a, uint32(e+84))) = 17827628
	*(*int32)(unsafe.Add(a, uint32(e+116))) = k
	*(*int32)(unsafe.Add(a, uint32(e+80))) = 16983053
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f+152))) = n
	*(*int32)(unsafe.Add(a, uint32(f+148))) = o
	*(*int32)(unsafe.Add(a, uint32(f+144))) = p
	*(*int32)(unsafe.Add(a, uint32(f+140))) = q
	*(*int32)(unsafe.Add(a, uint32(f+136))) = r
	*(*int32)(unsafe.Add(a, uint32(f+132))) = s
	*(*int32)(unsafe.Add(a, uint32(f+128))) = t
	*(*int32)(unsafe.Add(a, uint32(f+124))) = 17827636
	*(*int32)(unsafe.Add(a, uint32(f+156))) = k
	*(*int32)(unsafe.Add(a, uint32(f+120))) = 16982372
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = n
	*(*int32)(unsafe.Add(a, uint32(g+188))) = o
	*(*int32)(unsafe.Add(a, uint32(g+184))) = p
	*(*int32)(unsafe.Add(a, uint32(g+180))) = q
	*(*int32)(unsafe.Add(a, uint32(g+176))) = r
	*(*int32)(unsafe.Add(a, uint32(g+172))) = s
	*(*int32)(unsafe.Add(a, uint32(g+168))) = t
	*(*int32)(unsafe.Add(a, uint32(g+164))) = 17827644
	*(*int32)(unsafe.Add(a, uint32(g+196))) = k
	*(*int32)(unsafe.Add(a, uint32(g+160))) = 16981995
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h+232))) = n
	*(*int32)(unsafe.Add(a, uint32(h+228))) = o
	*(*int32)(unsafe.Add(a, uint32(h+224))) = p
	*(*int32)(unsafe.Add(a, uint32(h+220))) = q
	*(*int32)(unsafe.Add(a, uint32(h+216))) = r
	*(*int32)(unsafe.Add(a, uint32(h+212))) = s
	*(*int32)(unsafe.Add(a, uint32(h+208))) = t
	*(*int32)(unsafe.Add(a, uint32(h+204))) = 17827652
	*(*int32)(unsafe.Add(a, uint32(h+236))) = k
	*(*int32)(unsafe.Add(a, uint32(h+200))) = 16982131
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(i+272))) = n
	*(*int32)(unsafe.Add(a, uint32(i+268))) = o
	*(*int32)(unsafe.Add(a, uint32(i+264))) = p
	*(*int32)(unsafe.Add(a, uint32(i+260))) = q
	*(*int32)(unsafe.Add(a, uint32(i+256))) = r
	*(*int32)(unsafe.Add(a, uint32(i+252))) = s
	*(*int32)(unsafe.Add(a, uint32(i+248))) = t
	*(*int32)(unsafe.Add(a, uint32(i+276))) = k
	*(*int32)(unsafe.Add(a, uint32(i+244))) = 17827660
	*(*int32)(unsafe.Add(a, uint32(i+240))) = 16784131
	y = *(*int32)(unsafe.Add(a, uint32(H)))
	if y < 1 {
		goto d
	}
	J = y & 7
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(y) < 8 {
		N = 0
		goto g
	}
	j = K
	L = 0
h:
	*(*int32)(unsafe.Add(a, uint32(j+316))) = b
	*(*int32)(unsafe.Add(a, uint32(j+276))) = b
	*(*int32)(unsafe.Add(a, uint32(j+236))) = b
	*(*int32)(unsafe.Add(a, uint32(j+196))) = b
	*(*int32)(unsafe.Add(a, uint32(j+156))) = b
	*(*int32)(unsafe.Add(a, uint32(j+116))) = b
	*(*int32)(unsafe.Add(a, uint32(j+76))) = b
	*(*int32)(unsafe.Add(a, uint32(j+36))) = b
	A = L + 8
	if y&2147483640 != A {
		j = j + 320
		L = A
		goto h
	}
	if J == 0 {
		goto d
	}
	N = A
g:
	B = N*40 + K + 36
	O = J
i:
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	P = O + -1
	if P != 0 {
		B = B + 40
		O = P
		goto i
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z < 1 {
		x = k
		goto a
	}
	Q = 0
	C = Q
	R = Q
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, l, int32(0), int32(256))
	ab = 24432
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l))) = 1634557791
	D = aa + C
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = Fn9535(m, l|6, ac)
	a = m.M
	if D != 0 {
		goto k
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, af, 16840984)
	a = m.M
	w = ae
e:
	ag = Fn5134(m, l0, l, w)
	a = m.M
	if w == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if T != 0 {
		goto b
	}
	Fn2323(m, w)
	a = m.M
b:
	if ag <= -1 {
		x = -1
		goto a
	}
	U = R + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if U < ah {
		C = C + 12
		R = U
		goto j
	}
	x = 0
a:
	m.G0 = l + 256
	return x
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Y
	goto f
k:
	v = Fn4588(m, 19576388)
	a = m.M
	if v == 0 {
		w = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(v+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(v+8))) = D
	w = v
	goto e
}
func Fn7095(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, h, z, Y, Z, aa, d, A, b, B, e, C, D, E, F, g int32
	var i, j, k, l, n, G, H, o, I, J, p, q, u, K, L, f int32
	var N, v, O, w, P, Q, ab, R, x, S, ac, ad, y, ae, af, ag int32
	var ah, r, s, ai, T, U, V, aj, t int32
	var c, W int64
	_, _ = Z, af
	X = m.G0
	h = X - 256
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19619052 {
		goto c
	}
	Y = Fn2866(m, z, 19619052)
	a = m.M
	if Y != 0 {
		goto c
	}
	Z = Fn4492(m)
	a = m.M
	d = 0
f:
	A = 11
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	b = Fn2580(m, A, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	B = -1
	if b == 0 {
		t = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17842176
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 16980450
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 18029232
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 18025232
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 16784155
	*(*int32)(unsafe.Add(a, uint32(b+116))) = 18003808
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 18003232
	*(*int32)(unsafe.Add(a, uint32(b+108))) = 16840378
	*(*int32)(unsafe.Add(a, uint32(b+104))) = e
	*(*int32)(unsafe.Add(a, uint32(b+100))) = 18001184
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 16849901
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 17981552
	*(*int32)(unsafe.Add(a, uint32(b+88))) = e
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 16849920
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 17975392
	*(*int32)(unsafe.Add(a, uint32(b+76))) = e
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 16849941
	*(*int32)(unsafe.Add(a, uint32(b+68))) = e
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 17972656
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 16850007
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 17916032
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 16850026
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 17909120
	C = 40
	*(*int32)(unsafe.Add(a, uint32(b+C))) = e
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16850047
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 17902672
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16853408
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17856592
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	D = 12
	*(*int32)(unsafe.Add(a, uint32(b+D))) = 16982777
	E = d + 4
	F = 7
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	g = Fn2580(m, F, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = g
	if g == e {
		t = B
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 3126
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3127
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = 16813598
	j = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k+68))) = c
	*(*int32)(unsafe.Add(a, uint32(k+64))) = 3128
	*(*int64)(unsafe.Add(a, uint32(k+56))) = c
	*(*int32)(unsafe.Add(a, uint32(k+52))) = 3129
	*(*int64)(unsafe.Add(a, uint32(k+44))) = c
	*(*int32)(unsafe.Add(a, uint32(k+76))) = i
	*(*int32)(unsafe.Add(a, uint32(k+40))) = 16982630
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l+108))) = c
	*(*int32)(unsafe.Add(a, uint32(l+104))) = 3130
	*(*int64)(unsafe.Add(a, uint32(l+96))) = c
	*(*int32)(unsafe.Add(a, uint32(l+92))) = 3131
	*(*int64)(unsafe.Add(a, uint32(l+84))) = c
	*(*int32)(unsafe.Add(a, uint32(l+116))) = i
	*(*int32)(unsafe.Add(a, uint32(l+80))) = 16850112
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(n+148))) = c
	G = 3132
	*(*int32)(unsafe.Add(a, uint32(n+144))) = G
	*(*int64)(unsafe.Add(a, uint32(n+136))) = c
	H = 3133
	*(*int32)(unsafe.Add(a, uint32(n+132))) = H
	*(*int64)(unsafe.Add(a, uint32(n+124))) = c
	*(*int32)(unsafe.Add(a, uint32(n+156))) = i
	*(*int32)(unsafe.Add(a, uint32(n+120))) = 16981967
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(o+188))) = c
	I = 3134
	*(*int32)(unsafe.Add(a, uint32(o+184))) = I
	*(*int64)(unsafe.Add(a, uint32(o+176))) = c
	J = 3135
	*(*int32)(unsafe.Add(a, uint32(o+172))) = J
	*(*int64)(unsafe.Add(a, uint32(o+164))) = c
	*(*int32)(unsafe.Add(a, uint32(o+196))) = i
	*(*int32)(unsafe.Add(a, uint32(o+160))) = 16981982
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p+228))) = c
	*(*int32)(unsafe.Add(a, uint32(p+224))) = I
	*(*int64)(unsafe.Add(a, uint32(p+216))) = c
	*(*int32)(unsafe.Add(a, uint32(p+212))) = J
	W = 2000
	*(*int64)(unsafe.Add(a, uint32(p+204))) = W
	*(*int32)(unsafe.Add(a, uint32(p+236))) = i
	*(*int32)(unsafe.Add(a, uint32(p+200))) = 16982268
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(q+268))) = c
	*(*int64)(unsafe.Add(a, uint32(q+256))) = c
	*(*int64)(unsafe.Add(a, uint32(q+244))) = W
	*(*int32)(unsafe.Add(a, uint32(q+264))) = G
	*(*int32)(unsafe.Add(a, uint32(q+276))) = i
	*(*int32)(unsafe.Add(a, uint32(q+252))) = H
	*(*int32)(unsafe.Add(a, uint32(q+240))) = 16982253
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u < 1 {
		goto d
	}
	K = u & 7
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(u) < 8 {
		O = 0
		goto g
	}
	f = L
	N = 0
h:
	*(*int32)(unsafe.Add(a, uint32(f+316))) = d
	*(*int32)(unsafe.Add(a, uint32(f+276))) = d
	*(*int32)(unsafe.Add(a, uint32(f+236))) = d
	*(*int32)(unsafe.Add(a, uint32(f+196))) = d
	*(*int32)(unsafe.Add(a, uint32(f+156))) = d
	*(*int32)(unsafe.Add(a, uint32(f+116))) = d
	*(*int32)(unsafe.Add(a, uint32(f+76))) = d
	*(*int32)(unsafe.Add(a, uint32(f+36))) = d
	v = N + 8
	if u&2147483640 != v {
		f = f + 320
		N = v
		goto h
	}
	if K == 0 {
		goto d
	}
	O = v
g:
	w = O*40 + L + 36
	P = K
i:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	Q = P + -1
	if Q != 0 {
		w = w + 40
		P = Q
		goto i
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 <= ab {
		goto j
	}
	t = 0
a:
	m.G0 = h + 256
	return t
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = aa
	goto f
j:
	R = 0
	x = R
	S = R
k:
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	base.MemoryFill(m, h, int32(0), int32(256))
	ad = 24432
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1634557791
	y = ac + x
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	af = Fn9535(m, h|6, ae)
	a = m.M
	if y != 0 {
		goto l
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ah, 16840984)
	a = m.M
	s = ag
e:
	ai = Fn5134(m, l0, h, s)
	a = m.M
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, s)
	a = m.M
b:
	if ai <= -1 {
		t = -1
		goto a
	}
	V = S + 1
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < aj {
		x = x + 12
		S = V
		goto k
	}
	t = 0
	goto a
l:
	r = Fn4588(m, 19576388)
	a = m.M
	if r == 0 {
		s = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(r+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(r+8))) = y
	s = r
	goto e
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bm, av, B, aw, C, j, h, ax, bn, bo, ay, bp, bq, k, T, br int32
	var bs, U, az, aA, aB, D, bt, bu, aC, bv, bw, l, V, bx, by, W int32
	var aD, aE, aF, bz, E, bA, bB, aG, bC, bD, n, X, bE, bF, Y, aH int32
	var aI, e, f, aJ, aK, bG, o, bH, bI, aL, bJ, bK, p, Z, bL, bM int32
	var aa, aM, aN, aO, bN, aP, F, bO, bP, aQ, bQ, bR, q, ab, bS, bT int32
	var ac, aR, ad, aS, aT, bU, aU, r, bV, bW, aV, bX, bY, s, ae, bZ int32
	var b0, af, aW, g, i, b1, G, ag, H, b2, b3, aX, b4, b5, t, ah int32
	var b6, b7, ai, aY, I, b8, b9, aZ, ca, cb, u, aj, cc, cd, ak, a0 int32
	var c, d, a1, a2, ce, v, cf, cg, a3, ch, ci, w, al, cj, ck, am int32
	var a4, a5, a6, cl, x, cm, cn, a7, co, cp, y, an, cq, cr, ao, a8 int32
	var a9, ba, cs, bb, J, ct, cu, bc, cv, cw, z, ap, cx, cy, aq, bd int32
	var Q, be, bf, cz, K, L, ar, as, cA, cB, bg, cC, cD, A, bh, N int32
	var cE, cF, cG, O, P, at, cH, cI, au, bi, R, S, cJ, bj, bk, bl int32
	var b int32
	if !(1 <= l3) {
		return 0
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = l1 + 4
	B = l4 + 20
	aw = l4 + 8
	C = l3
	j = bm
M:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ax = base.I32_extend8_s(h)
	if ax < 0 {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bn) < uint32(h) {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bo-ay {
		k = ay
		goto k
	}
O:
	bp = Fn3247(m, l4, 1, h)
	a = m.M
	if 0 <= bp {
		goto P
	}
	az = -1
Q:
	if az < 0 {
		goto R
	}
	R = -1
	S = 1
i:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bj = cJ + S
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj
	bk = 0
	bl = C + R
	if bk < bl {
		C = bl
		j = bj
		goto M
	}
	b = bk
a:
	return b
N:
	switch h + -142 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	if C != 1 {
		goto U
	}
	return -2
R:
	return -4
k:
	T = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	br = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch br + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(T+k<<2))) = h
	U = k
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = U + 1
	az = 0
	goto Q
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = bq
	goto k
W:
	*(*uint16)(unsafe.Add(a, uint32(T+k<<1))) = uint16(h)
	U = k
	goto l
V:
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(h)
	bs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	U = bs
	goto l
b:
	R = -2
	S = 2
	goto i
c:
	R = -3
	S = 3
	goto i
T:
	if 3 <= uint32(C) {
		goto X
	}
	return -2
S:
	if C == 1 {
		return -2
	}
	aA = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+aA))))
	if 62 < uint32((aB+95)&255) {
		b = aA
		goto a
	}
	D = aB + 65216
	bt = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bt) < uint32(D) {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bu-aC {
		l = aC
		goto m
	}
Y:
	bv = Fn3247(m, l4, 1, D)
	a = m.M
	if 0 <= bv {
		goto Z
	}
	aD = -1
aa:
	if 0 <= aD {
		goto b
	}
	return -4
m:
	V = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bx + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+l<<2))) = D
	W = l
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = W + 1
	aD = 0
	goto aa
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = bw
	goto m
ac:
	*(*uint16)(unsafe.Add(a, uint32(V+l<<1))) = uint16(D)
	W = l
	goto n
ab:
	*(*uint8)(unsafe.Add(a, uint32(V+l))) = uint8(D)
	by = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	W = by
	goto n
X:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if bz != 2000 {
		goto j
	}
	if aF&255 != 253 {
		goto j
	}
	if aE&255 != 187 {
		goto j
	}
	E = 39709
	bA = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bA) < uint32(E) {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bB-aG {
		n = aG
		goto o
	}
ad:
	bC = Fn3247(m, l4, 1, E)
	a = m.M
	if 0 <= bC {
		goto ae
	}
	aH = -1
af:
	if 0 <= aH {
		goto c
	}
	return -4
j:
	aI = 255
	e = (aE ^ -128) & aI
	f = (aF ^ 128) & aI << 3
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	if aJ == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	if uint32(e) < uint32(aK) {
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	if uint32(bG) < uint32(e) {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+(e-aK)<<1))))
	if o == 65534 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bH) < uint32(o) {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bI-aL {
		p = aL
		goto p
	}
ag:
	bJ = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= bJ {
		goto ah
	}
	aM = -1
ai:
	if 0 <= aM {
		goto c
	}
	return -4
o:
	X = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bE + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(X+n<<2))) = E
	Y = n
q:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = Y + 1
	aH = 0
	goto af
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bD
	goto o
ak:
	*(*uint16)(unsafe.Add(a, uint32(X+n<<1))) = uint16(E)
	Y = n
	goto q
aj:
	*(*uint8)(unsafe.Add(a, uint32(X+n))) = uint8(E)
	bF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Y = bF
	goto q
d:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	if aN == 0 {
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	if uint32(e) < uint32(aO) {
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	if uint32(bN) < uint32(e) {
		goto e
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aN+(e-aO)<<1))))
	if aP == 65534 {
		goto e
	}
	F = aP | 131072
	bO = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bO) < uint32(F) {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bP-aQ {
		q = aQ
		goto r
	}
al:
	bQ = Fn3247(m, l4, 1, F)
	a = m.M
	if 0 <= bQ {
		goto am
	}
	aR = -1
an:
	if 0 <= aR {
		goto c
	}
	return -4
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bL + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Z+p<<2))) = o
	aa = p
s:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aa + 1
	aM = 0
	goto ai
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = bK
	goto p
ap:
	*(*uint16)(unsafe.Add(a, uint32(Z+p<<1))) = uint16(o)
	aa = p
	goto s
ao:
	*(*uint8)(unsafe.Add(a, uint32(Z+p))) = uint8(o)
	bM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aa = bM
	goto s
e:
	ad = 1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	if aS == 0 {
		b = ad
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	if uint32(e) < uint32(aT) {
		b = ad
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
	if uint32(bU) < uint32(e) {
		b = ad
		goto a
	}
	aU = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(aS+(e-aT)<<(uint(aU)%32)))))
	if r == 65534 {
		b = aU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bV) < uint32(r) {
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bW-aV {
		s = aV
		goto t
	}
aq:
	bX = Fn3247(m, l4, 1, r)
	a = m.M
	if 0 <= bX {
		goto ar
	}
	aW = -1
as:
	if 0 <= aW {
		goto c
	}
	return -4
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bS + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ab+q<<2))) = F
	ac = q
u:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ac + 1
	aR = 0
	goto an
am:
	bR = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = bR
	goto r
au:
	*(*uint16)(unsafe.Add(a, uint32(ab+q<<1))) = uint16(F)
	ac = q
	goto u
at:
	*(*uint8)(unsafe.Add(a, uint32(ab+q))) = uint8(F)
	bT = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ac = bT
	goto u
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bZ + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ae+s<<2))) = r
	af = s
v:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = af + 1
	aW = 0
	goto as
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = bY
	goto t
aw:
	*(*uint16)(unsafe.Add(a, uint32(ae+s<<1))) = uint16(r)
	af = s
	goto v
av:
	*(*uint8)(unsafe.Add(a, uint32(ae+s))) = uint8(r)
	b0 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	af = b0
	goto v
U:
	g = ax & 127
	i = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	b1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b1 != 2000 {
		goto w
	}
	G = 2
	if g != 46 {
		goto ax
	}
	if i&255 == 161 {
		b = G
		goto a
	}
ax:
	if g != 47 {
		goto ay
	}
	if i&255 == 254 {
		b = G
		goto a
	}
ay:
	ag = i & 255
	if g != 79 {
		goto az
	}
	if base.B2i32(ag == 212)|base.B2i32(ag == 254) != 0 {
		b = G
		goto a
	}
az:
	if g != 116 {
		goto aA
	}
	if ag == 167 {
		b = G
		goto a
	}
aA:
	if g != 126 {
		goto w
	}
	if uint32((i+6)&255) < 5 {
		b = G
		goto a
	}
w:
	if g != 33 {
		goto x
	}
	if i&255 != 192 {
		goto x
	}
	H = 65340
	b2 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(b2) < uint32(H) {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < b3-aX {
		t = aX
		goto y
	}
aB:
	b4 = Fn3247(m, l4, 1, H)
	a = m.M
	if 0 <= b4 {
		goto aC
	}
	aY = -1
aD:
	if 0 <= aY {
		goto b
	}
	return -4
x:
	if g != 34 {
		goto z
	}
	if i&255 != 178 {
		goto z
	}
	I = 65374
	b8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(b8) < uint32(I) {
		goto aE
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < b9-aZ {
		u = aZ
		goto A
	}
aE:
	ca = Fn3247(m, l4, 1, I)
	a = m.M
	if 0 <= ca {
		goto aF
	}
	a0 = -1
aG:
	if 0 <= a0 {
		goto b
	}
	return -4
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch b6 + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah+t<<2))) = H
	ai = t
B:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ai + 1
	aY = 0
	goto aD
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = b5
	goto y
aI:
	*(*uint16)(unsafe.Add(a, uint32(ah+t<<1))) = uint16(H)
	ai = t
	goto B
aH:
	*(*uint8)(unsafe.Add(a, uint32(ah+t))) = uint8(H)
	b7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ai = b7
	goto B
z:
	c = (i ^ -128) & 255
	d = g << 3
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if a1 == 0 {
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
	if uint32(c) < uint32(a2) {
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	if uint32(ce) < uint32(c) {
		goto f
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(a1+(c-a2)<<1))))
	if v == 65534 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cf) < uint32(v) {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cg-a3 {
		w = a3
		goto C
	}
aJ:
	ch = Fn3247(m, l4, 1, v)
	a = m.M
	if 0 <= ch {
		goto aK
	}
	a4 = -1
aL:
	if 0 <= a4 {
		goto b
	}
	return -4
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cc + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aj+u<<2))) = I
	ak = u
D:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ak + 1
	a0 = 0
	goto aG
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = cb
	goto A
aN:
	*(*uint16)(unsafe.Add(a, uint32(aj+u<<1))) = uint16(I)
	ak = u
	goto D
aM:
	*(*uint8)(unsafe.Add(a, uint32(aj+u))) = uint8(I)
	cd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ak = cd
	goto D
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if a5 == 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	if uint32(c) < uint32(a6) {
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))))
	if uint32(cl) < uint32(c) {
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(a5+(c-a6)<<1))))
	if x == 65534 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cm) < uint32(x) {
		goto aO
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cn-a7 {
		y = a7
		goto E
	}
aO:
	co = Fn3247(m, l4, 1, x)
	a = m.M
	if 0 <= co {
		goto aP
	}
	a8 = -1
aQ:
	if 0 <= a8 {
		goto b
	}
	return -4
C:
	al = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cj + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+w<<2))) = v
	am = w
F:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = am + 1
	a4 = 0
	goto aL
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	w = ci
	goto C
aS:
	*(*uint16)(unsafe.Add(a, uint32(al+w<<1))) = uint16(v)
	am = w
	goto F
aR:
	*(*uint8)(unsafe.Add(a, uint32(al+w))) = uint8(v)
	ck = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	am = ck
	goto F
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	if a9 == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	if uint32(c) < uint32(ba) {
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	if uint32(cs) < uint32(c) {
		goto h
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(a9+(c-ba)<<1))))
	if bb == 65534 {
		goto h
	}
	J = bb | 131072
	ct = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ct) < uint32(J) {
		goto aT
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cu-bc {
		z = bc
		goto G
	}
aT:
	cv = Fn3247(m, l4, 1, J)
	a = m.M
	if 0 <= cv {
		goto aU
	}
	bd = -1
aV:
	if 0 <= bd {
		goto b
	}
	return -4
E:
	an = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cq + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(an+y<<2))) = x
	ao = y
H:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ao + 1
	a8 = 0
	goto aQ
aP:
	cp = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = cp
	goto E
aX:
	*(*uint16)(unsafe.Add(a, uint32(an+y<<1))) = uint16(x)
	ao = y
	goto H
aW:
	*(*uint8)(unsafe.Add(a, uint32(an+y))) = uint8(x)
	cr = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ao = cr
	goto H
h:
	Q = 1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if be == 0 {
		b = Q
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	if uint32(c) < uint32(bf) {
		b = Q
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	if uint32(cz) < uint32(c) {
		b = Q
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(be+(c-bf)<<2)))
	if K == 65534 {
		b = Q
		goto a
	}
	L = int32(uint32(K) >> 16)
	ar = K & 65535
	if uint32(ar) < uint32(L) {
		goto aY
	}
	as = ar
aZ:
	cA = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cA) < uint32(as) {
		goto a0
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1 < cB-bg {
		A = bg
		goto I
	}
a0:
	cC = Fn3247(m, l4, 2, as)
	a = m.M
	if 0 <= cC {
		goto a1
	}
	return -4
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cx + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ap+z<<2))) = J
	aq = z
J:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aq + 1
	bd = 0
	goto aV
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = cw
	goto G
a3:
	*(*uint16)(unsafe.Add(a, uint32(ap+z<<1))) = uint16(J)
	aq = z
	goto J
a2:
	*(*uint8)(unsafe.Add(a, uint32(ap+z))) = uint8(J)
	cy = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aq = cy
	goto J
I:
	bh = l4 + 4
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch cE + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N+A<<2))) = L
	O = A
	P = N
K:
	at = O + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch cH + -1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(P+at<<2))) = ar
	au = O
L:
	bi = 2
	*(*int32)(unsafe.Add(a, uint32(B))) = au + bi
	R = -2
	S = bi
	goto i
aY:
	as = L
	goto aZ
a1:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	A = cD
	goto I
a5:
	*(*uint16)(unsafe.Add(a, uint32(N+A<<1))) = uint16(L)
	O = A
	P = N
	goto K
a4:
	*(*uint8)(unsafe.Add(a, uint32(N+A))) = uint8(L)
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	O = cF
	P = cG
	goto K
a7:
	*(*uint16)(unsafe.Add(a, uint32(P+at<<1))) = uint16(K)
	au = O
	goto L
a6:
	*(*uint8)(unsafe.Add(a, uint32(P+at))) = uint8(K)
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	au = cI
	goto L
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cR, b, cS, cT, cU, cV, ae, cW, af, cX, cY, bm, cZ, bn, c0, c1 int32
	var c2, c3, c4, bo, n, d, ag, bp, t, bq, u, br, v, ah, k, ai int32
	var bs, aj, ak, al, c5, bt, bu, c6, c7, c8, w, am, bv, c9, da, db int32
	var dc, dd, de, an, ao, df, dg, bw, bx, dh, di, dj, x, dk, ap, aq int32
	var by, y, z, A, dl, o, bz, dm, bA, dn, ar, do, dp, B, as, bB int32
	var dq, dr, ds, dt, du, dv, at, dw, C, dx, au, av, dy, bC, p, aw int32
	var bD, dz, q, bE, dA, bF, dB, ax, dC, N, ay, dD, dE, dF, dG, O int32
	var bG, dH, az, dI, bH, bI, aA, aB, bJ, dJ, aC, dK, bK, aD, dL, aE int32
	var e, dM, D, dN, bL, E, aF, P, dO, bM, dP, aG, dQ, bN, dR, bO int32
	var dS, aH, dT, aI, bP, bQ, Q, f, bR, aJ, dU, aK, dV, bS, bT, aL int32
	var aM, bU, dW, aN, dX, bV, aO, dY, aP, g, dZ, F, d0, bW, G, aQ int32
	var R, d1, bX, d2, aR, d3, bY, d4, bZ, d5, aS, d6, aT, b0, b1, S int32
	var h, aU, b2, aV, d7, aW, d8, b3, b4, aX, aY, b5, d9, aZ, ea, b6 int32
	var a0, eb, a1, i, ec, H, ed, b7, I, a2, T, ee, b8, ef, a3, eg int32
	var b9, eh, ca, ei, a4, ej, a5, cb, cc, U, j, cd, ek, ce, el, cf int32
	var cg, em, J, en, V, W, eo, ep, ch, l, ci, a6, cj, ck, cl, X int32
	var eq, er, a7, cm, cn, co, cp, cq, cr, a8, cs, es, ct, et, a9, K int32
	var cu, cv, cw, cx, cy, cz, c, ba, bb, eu, Y, cA, cB, cC, bc, bd int32
	var ev, Z, cD, cE, cF, be, bf, ew, aa, cG, cH, cI, r int32
	var ex, ey, ez, eA, L, cJ, bg, ab, bh, cK, s, cL, cM, bi, cN, eB int64
	var cO, bj, ac, bk, cP, ad, bl, eC, eD, cQ, eE int64
	_, _ = c3, dE
	cR = m.G0
	b = cR - 49264
	m.G0 = b
	if uint32(l2+-3) < 2 {
		goto w
	}
	cS = Fn4626(m, 16795766, l2, 3, 4)
	a = m.M
	if cS != 0 {
		goto w
	}
	r = 0
b:
	m.G0 = b + 49264
	return r
w:
	cT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 < l2 {
		goto N
	}
	d = 0
x:
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ag
	bp = 0
	t = Fn7225(m, cV, b+8252, b+36960)
	a = m.M
	if t < bp {
		c = bp
		goto a
	}
	bq = 0
	u = Fn7225(m, cU, b+4152, b+24656)
	a = m.M
	if u < bq {
		c = bq
		goto a
	}
	br = 0
	v = Fn7225(m, cT, b+52, b+12352)
	a = m.M
	if v < br {
		c = br
		goto a
	}
	if uint32(t) < uint32(u) {
		goto O
	}
	ah = t
P:
	if uint32(ah) < uint32(v) {
		goto Q
	}
	k = ah
R:
	if d != 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, ai)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = bs
	if t != 0 {
		goto T
	}
	aj = bs
U:
	if u != 0 {
		goto V
	}
	ak = 0
W:
	if v != 0 {
		goto X
	}
	al = 0
Y:
	c5 = m.G0
	bt = c5 - 16
	m.G0 = bt
	bu = 0
	c6 = Fn9171(m, k, aj, ak, al, bu, bu)
	a = m.M
	m.G0 = bt + 16
	if ai != 0 {
		goto Z
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = 0
aa:
	bb = b + 36960 + ba
	eu = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if eu < 0 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bb)))
	if Y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto g
	}
	Fn2323(m, Y)
	a = m.M
g:
	cC = ba + 12
	if cC != 12300 {
		ba = cC
		goto aa
	}
ab:
	bc = 0
ac:
	bd = b + 24656 + bc
	ev = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if ev < 0 {
		goto ad
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bd)))
	if Z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto h
	}
	Fn2323(m, Z)
	a = m.M
h:
	cF = bc + 12
	if cF != 12300 {
		bc = cF
		goto ac
	}
ad:
	be = 0
ae:
	bf = b + 12352 + be
	ew = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	if ew < 0 {
		r = c
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if aa == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto i
	}
	Fn2323(m, aa)
	a = m.M
i:
	cI = be + 12
	if cI != 12300 {
		be = cI
		goto ae
	}
	r = c
	goto b
y:
	O = 0
	bG = b + 36960
	dH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if dH < O {
		aE = O
		goto z
	}
	az = b + 8256
	dI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	bH = az + dI<<2
	if uint32(bH) <= uint32(az) {
		aE = 0
		goto z
	}
	bI = 0
	aA = bI
	aB = bI
af:
	bJ = bG + aB*12
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aC = az
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dK == dJ {
		goto ah
	}
	bK = aC + 4
	if uint32(bK) < uint32(bH) {
		aC = bK
		goto ag
	}
	aD = aA
ai:
	dL = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	if -1 < dL {
		aA = aD
		aB = aB + 1
		goto af
	}
	aE = aD
z:
	e = Fn1692(m, aE)
	a = m.M
	if e == 0 {
		Q = O
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if 0 <= dM {
		goto aj
	}
	f = e
j:
	bR = b + 24656
	aJ = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if dU < aJ {
		aP = aJ
		goto A
	}
	aK = b + 4156
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	bS = aK + dV<<2
	if uint32(bS) <= uint32(aK) {
		aP = 0
		goto A
	}
	bT = 0
	aL = bT
	aM = bT
ak:
	bU = bR + aM*12
	dW = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	aN = aK
al:
	dX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if dX == dW {
		goto am
	}
	bV = aN + 4
	if uint32(bV) < uint32(bS) {
		aN = bV
		goto al
	}
	aO = aL
an:
	dY = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	if -1 < dY {
		aL = aO
		aM = aM + 1
		goto ak
	}
	aP = aO
A:
	g = Fn1692(m, aP)
	a = m.M
	if g == 0 {
		S = aJ
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if 0 <= dZ {
		goto ao
	}
	h = g
k:
	aU = b + 52
	b2 = b + 12352
	aV = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if d7 < aV {
		a1 = aV
		goto B
	}
	aW = b + 56
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b3 = aW + d8<<2
	if uint32(b3) <= uint32(aW) {
		a1 = 0
		goto B
	}
	b4 = 0
	aX = b4
	aY = b4
ap:
	b5 = b2 + aY*12
	d9 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	aZ = aW
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ea == d9 {
		goto ar
	}
	b6 = aZ + 4
	if uint32(b6) < uint32(b3) {
		aZ = b6
		goto aq
	}
	a0 = aX
as:
	eb = *(*int32)(unsafe.Add(a, uint32(b5+20)))
	if -1 < eb {
		aX = a0
		aY = aY + 1
		goto ap
	}
	a1 = a0
B:
	i = Fn1692(m, a1)
	a = m.M
	if i == 0 {
		U = aV
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if 0 <= ec {
		goto at
	}
	j = i
l:
	cd = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if ce == cd {
		cf = cd
		goto au
	}
	el = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	cf = el
au:
	if cf != 0 {
		K = O
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	cg = 3
	em = m.G0
	J = em - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	en = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	if W == en {
		goto aw
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110]))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111]))) = ep + -1
	Fn2386(m, W)
	a = m.M
	l = W
ax:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	ci = cg
	a6 = l + 16
	cj = 0
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ck + 4
	cl = 1
	X = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cj&cl != 0 {
		a7 = cl
		goto az
	}
	eq = *(*int32)(unsafe.Add(a, uint32(X+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+85))))
	a7 = int32(uint32(er&64) >> 6)
az:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	cn = ci + -1
	if cn != 0 {
		ci = cn
		a6 = a6 + 4
		cj = a7
		goto ay
	}
	if a7 == 0 {
		a9 = l
		goto C
	}
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+3836)))
	cq = cp + 4
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = l + -8
	*(*int32)(unsafe.Add(a, uint32(cr))) = a8
	cs = l + -4
	es = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr | es&3
	ct = co + 3824
	et = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = et + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq))) = a8
	a9 = l
C:
	m.G0 = J + 16
	K = a9
av:
	if f == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto n
	}
	Fn2323(m, h)
	a = m.M
n:
	if j == 0 {
		c = K
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		c = K
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		c = K
		goto a
	}
	Fn2323(m, j)
	a = m.M
	c = K
	goto a
aB:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dG, 16884622)
	a = m.M
	r = dF
	goto b
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ae == 19619644 {
		d = 0
		goto x
	}
	cW = Fn5436(m, b+24, ae, 3, 1000000000)
	a = m.M
	if -1 < cW {
		goto aC
	}
	af = 0
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*int32)(unsafe.Add(a, uint32(cY+88)))
	if bm == af {
		bn = af
		goto aD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = cZ
aD:
	c0 = Fn4470(m, bn, cX)
	a = m.M
	if c0 == 0 {
		r = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	c3 = Fn4454(m, c2, 16953321, b+16)
	a = m.M
	r = c1
	goto b
aC:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+24))
	c4 = m.G0
	bo = 16
	n = c4 - bo
	m.G0 = n
	Fn5442(m, ex, n+8, n+4, 3)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ey
	ez = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ez
	m.G0 = n + bo
	eA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if eA <= -1 {
		goto aB
	}
	d = b + 32
	goto x
O:
	ah = u
	goto P
Q:
	k = v
	goto R
f:
	if -1 < N {
		goto y
	}
	ay = 0
	dD = *(*int32)(unsafe.Add(a, _consts[112]))
	dE = Fn4495(m, dD, ay, ay)
	a = m.M
	c = ay
	goto a
S:
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dj = m.G0
	x = dj - 16
	m.G0 = x
	dk = Fn9177(m, 19551284, x)
	a = m.M
	if dk != 0 {
		s = 0
		goto o
	}
	cJ = 9223372036854775807
	bg = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(bg+9223372036) < 18446744073 {
		goto aE
	}
	ab = bg>>63 ^ cJ
aF:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bh = base.I64_extend_i32_s(ap)
	if ap < 1 {
		goto aG
	}
	if ab <= bh^9223372036854775807 {
		goto p
	}
	s = cJ
o:
	if L < 1 {
		goto aH
	}
	cL = 9223372036854775807
	if s <= L^cL {
		goto q
	}
	bi = cL
D:
	m.G0 = x + 16
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, aq)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = by
	if t != 0 {
		goto aI
	}
	y = by
aJ:
	if u != 0 {
		goto aK
	}
	z = 0
aL:
	if v != 0 {
		goto aM
	}
	A = 0
aN:
	dl = m.G0
	o = dl - 16
	m.G0 = o
	if d == 0 {
		goto aO
	}
	cN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cN) < 1000000 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	ar = -1
E:
	m.G0 = o + 16
	if aq != 0 {
		goto aQ
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aj = b + 8252
	goto U
V:
	ak = b + 4152
	goto W
X:
	al = b + 52
	goto Y
aR:
	c7 = *(*int32)(unsafe.Add(a, _consts[107]))
	if c7 != 27 {
		N = c6
		goto f
	}
aS:
	c8 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	am = w + 12
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	if bv&16 == c8 {
		goto aT
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c9 & -17
	Fn4587(m, w)
	a = m.M
aT:
	if bv&8 == 0 {
		goto F
	}
	da = Fn4669(m, w)
	a = m.M
	if 0 <= da {
		goto F
	}
	an = -1
G:
	if an != 0 {
		goto aU
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, ao)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = df
	dg = m.G0
	bw = dg - 16
	m.G0 = bw
	bx = 0
	dh = Fn9171(m, k, aj, ak, al, bx, bx)
	a = m.M
	m.G0 = bw + 16
	if ao != 0 {
		goto aV
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn5299(m, ai)
	a = m.M
	goto aR
aU:
	c = 0
	goto a
F:
	db = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dc = Fn5362(m)
	a = m.M
	if dc == 0 {
		goto H
	}
	dd = Fn5336(m)
	a = m.M
	if db != dd {
		goto H
	}
	de = Fn7546(m, w)
	a = m.M
	if !(0 <= de) {
		an = -1
		goto G
	}
H:
	an = 0
	goto G
aW:
	di = *(*int32)(unsafe.Add(a, _consts[107]))
	if di != 27 {
		N = dh
		goto f
	}
	goto aS
aV:
	Fn5299(m, ao)
	a = m.M
	goto aW
aE:
	ab = bg * 1000000000
	goto aF
p:
	s = ab + bh
	goto o
aG:
	if ap == 0 {
		goto p
	}
	cK = int64(-9223372036854775807 - 1)
	if ab < cK-bh {
		s = cK
		goto o
	}
	goto p
q:
	bi = s + L
	goto D
aH:
	if L == 0 {
		goto q
	}
	cM = int64(-9223372036854775807 - 1)
	if s < cM-L {
		bi = cM
		goto D
	}
	goto q
aI:
	y = b + 8252
	goto aJ
aK:
	z = b + 4152
	goto aL
aM:
	A = b + 52
	goto aN
aO:
	bA = 0
	dn = Fn9171(m, k, y, z, A, bA, bA)
	a = m.M
	ar = dn
	goto E
aP:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	eB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eB
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = base.I32_wrap_i64(cN) * 1000
	dm = Fn9171(m, k, y, z, A, o, bz)
	a = m.M
	ar = dm
	goto E
aX:
	do = *(*int32)(unsafe.Add(a, _consts[107]))
	if do != 27 {
		N = ar
		goto f
	}
aY:
	dp = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	as = B + 12
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB&16 == dp {
		goto aZ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dq & -17
	Fn4587(m, B)
	a = m.M
aZ:
	if bB&8 == 0 {
		goto I
	}
	dr = Fn4669(m, B)
	a = m.M
	if 0 <= dr {
		goto I
	}
	at = -1
J:
	if at == 0 {
		goto a0
	}
	c = 0
	goto a
aQ:
	Fn5299(m, aq)
	a = m.M
	goto aX
a1:
	N = ax
	goto f
a0:
	dw = m.G0
	C = dw - 16
	m.G0 = C
	dx = Fn9177(m, 19551284, C)
	a = m.M
	if dx != 0 {
		ad = 0
		goto r
	}
	cO = 9223372036854775807
	bj = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(bj+9223372036) < 18446744073 {
		goto a2
	}
	ac = bj>>63 ^ cO
a3:
	au = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bk = base.I64_extend_i32_s(au)
	if au < 1 {
		goto a4
	}
	if ac <= bk^9223372036854775807 {
		goto s
	}
	ad = cO
r:
	m.G0 = C + 16
	bl = bi - ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	if -1 < bl {
		goto a5
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto y
I:
	ds = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dt = Fn5362(m)
	a = m.M
	if dt == 0 {
		goto K
	}
	du = Fn5336(m)
	a = m.M
	if ds != du {
		goto K
	}
	dv = Fn7546(m, B)
	a = m.M
	if !(0 <= dv) {
		at = -1
		goto J
	}
K:
	at = 0
	goto J
a2:
	ac = bj * 1000000000
	goto a3
s:
	ad = ac + bk
	goto r
a4:
	if au == 0 {
		goto s
	}
	cP = int64(-9223372036854775807 - 1)
	if ac < cP-bk {
		ad = cP
		goto r
	}
	goto s
a5:
	dy = m.G0
	bC = 16
	p = dy - bC
	m.G0 = p
	Fn5442(m, bl, p+8, p+4, 1)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = eC
	eD = int64(*(*int32)(unsafe.Add(a, uint32(p)+4)))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = eD
	m.G0 = p + bC
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, aw)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = bD
	dz = m.G0
	q = dz - 16
	m.G0 = q
	if d == bD {
		goto a6
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cQ) < 1000000 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	ax = -1
L:
	m.G0 = q + 16
	if aw != 0 {
		goto a8
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bF = 0
	dB = Fn9171(m, k, y, z, A, bF, bF)
	a = m.M
	ax = dB
	goto L
a7:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bE
	eE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eE
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_wrap_i64(cQ) * 1000
	dA = Fn9171(m, k, y, z, A, q, bE)
	a = m.M
	ax = dA
	goto L
a9:
	dC = *(*int32)(unsafe.Add(a, _consts[107]))
	if dC == 27 {
		goto aY
	}
	goto a1
a8:
	Fn5299(m, aw)
	a = m.M
	goto a9
ah:
	aD = aA + 1
	goto ai
c:
	f = Q
	goto j
aj:
	D = b + 8256
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if !(uint32(D) < uint32(D+dN<<2)) {
		f = e
		goto j
	}
	bL = 0
	E = bL
	aF = bL
ba:
	P = bG + aF*12
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	bM = D + dO<<2
	if uint32(bM) <= uint32(D) {
		aH = E
		goto t
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aG = D
bb:
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dQ == dP {
		goto bc
	}
	bN = aG + 4
	if uint32(bM) <= uint32(bN) {
		aH = E
		goto t
	}
	aG = bN
	goto bb
bd:
	aI = 0
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		Q = aI
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		Q = aI
		goto c
	}
	Fn2323(m, e)
	a = m.M
	Q = aI
	goto c
be:
	f = e
	goto j
t:
	dT = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if -1 < dT {
		E = aH
		aF = aF + 1
		goto ba
	}
	goto be
bc:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	dS = Fn1697(m, e, E, dR)
	a = m.M
	if dS < bO {
		goto bd
	}
	aH = E + 1
	goto t
am:
	aO = aL + 1
	goto an
d:
	h = S
	goto k
ao:
	F = b + 4156
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if !(uint32(F) < uint32(F+d0<<2)) {
		h = g
		goto k
	}
	bW = 0
	G = bW
	aQ = bW
bf:
	R = bR + aQ*12
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	bX = F + d1<<2
	if uint32(bX) <= uint32(F) {
		aS = G
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aR = F
bg:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == d2 {
		goto bh
	}
	bY = aR + 4
	if uint32(bX) <= uint32(bY) {
		aS = G
		goto u
	}
	aR = bY
	goto bg
bi:
	aT = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		S = aT
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		S = aT
		goto d
	}
	Fn2323(m, g)
	a = m.M
	S = aT
	goto d
bj:
	h = g
	goto k
u:
	d6 = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if -1 < d6 {
		G = aS
		aQ = aQ + 1
		goto bf
	}
	goto bj
bh:
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	d5 = Fn1697(m, g, G, d4)
	a = m.M
	if d5 < bZ {
		goto bi
	}
	aS = G + 1
	goto u
ar:
	a0 = aX + 1
	goto as
e:
	j = U
	goto l
at:
	H = b + 56
	ed = *(*int32)(unsafe.Add(a, uint32(aU)))
	if !(uint32(H) < uint32(H+ed<<2)) {
		j = i
		goto l
	}
	b7 = 0
	I = b7
	a2 = b7
bk:
	T = b2 + a2*12
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	b8 = H + ee<<2
	if uint32(b8) <= uint32(H) {
		a4 = I
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(T+4)))
	a3 = H
bl:
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eg == ef {
		goto bm
	}
	b9 = a3 + 4
	if uint32(b8) <= uint32(b9) {
		a4 = I
		goto v
	}
	a3 = b9
	goto bl
bn:
	a5 = 0
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		U = a5
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		U = a5
		goto e
	}
	Fn2323(m, i)
	a = m.M
	U = a5
	goto e
bo:
	j = i
	goto l
v:
	ej = *(*int32)(unsafe.Add(a, uint32(T+20)))
	if -1 < ej {
		I = a4
		a2 = a2 + 1
		goto bk
	}
	goto bo
bm:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	ei = Fn1697(m, i, I, eh)
	a = m.M
	if ei < ca {
		goto bn
	}
	a4 = I + 1
	goto v
M:
	a9 = 0
	goto C
aw:
	ch = Fn4590(m, 19637168, cg)
	a = m.M
	if ch != 0 {
		l = ch
		goto ax
	}
	goto M
	goto M
}
func Fn7665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, S, s, t, T, U, V, u, W, bK, X, v, w, Y, Z, bL int32
	var aa, bM, bN, ab, ac, x, ad, ae, l, af, y, ag, ah, ai, n, aj int32
	var ak, al, am, bO, z, an, A, bP, g, d, ao, bQ, ap, bR, bS, aq int32
	var bT, bU, ar, as, bV, bW, at, bX, bY, au, av, c, bZ, b0, B, aw int32
	var C, b1, h, e, ax, b2, ay, b3, b4, az, b5, b6, aA, aB, b7, b8 int32
	var aC, b9, ca, aD, aE, b, D, aF, E, F, aG, aH, aI, G, aJ, cb int32
	var aK, H, I, J, aL, K, L, aM, aN, aO, N, aP, cc, aQ, O, P int32
	var aR, cd, ce, aS, cf, cg, aT, ch, ci, aU, Q, aV, aW, o, aX, R int32
	var aY, aZ, a0, p, a1, a2, a3, a4, a5, cj, a6, ck, cl, a7, cm, cn int32
	var co, a8, cp, cq, a9, cr, cs, ba, bb, ct, bc, q, cu, bd, cv, cw int32
	var cx, cy, i, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, cz, cA, bo int32
	var bp, bq, j, br, bs, bt, bu, bv, bw, f, bx, by, bz, bA, bB, bC int32
	var bD, k, bE, bF, bG, bH, bI, bJ int32
	_, _, _, _ = bU, bY, b6, ca
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 19898828 {
		goto t
	}
	S = 19898828
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto u
	}
	t = r
v:
	if t != S {
		goto w
	}
	w = 1
i:
	if w == 0 {
		return 19620436
	}
t:
	Y = 19619644
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z == 0 {
		aa = Y
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = bL
x:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bM == 0 {
		ab = Y
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = bN
y:
	if aa != ab {
		goto z
	}
	ac = 13
	x = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	ad = 16
	ae = -16711936
	l = 8
	af = int32(uint32((x^base.I32_rotr(x, ad))&ae)>>(uint(l)%32)) ^ base.I32_rotr(x, l)
	y = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ag = int32(uint32((y^base.I32_rotr(y, ad))&ae)>>(uint(l)%32)) ^ base.I32_rotr(y, l)
	if af != ag {
		bB = ag
		bC = af
		goto j
	}
	ah = 17
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0+ah))))
	n = 8
	aj = 65535
	ak = (ai<<(uint(n)%32) | int32(uint32(ai)>>(uint(n)%32))) & aj
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ah))))
	am = (al<<(uint(n)%32) | int32(uint32(al)>>(uint(n)%32))) & aj
	if ak != am {
		bB = am
		bC = ak
		goto j
	}
	k = 0
A:
	switch l2 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	}
	if k < 0 {
		goto G
	}
	bG = 19571624
H:
	return bG
e:
	w = v
	goto i
u:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if V < 1 {
		v = U
		goto e
	}
	u = s + 16
	W = V
I:
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if bK == S {
		goto J
	}
	X = W + -1
	if X == 0 {
		v = U
		goto e
	}
	u = u + 4
	W = X
	goto I
K:
	v = 0
	goto e
w:
	T = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if T != 0 {
		t = T
		goto v
	}
	goto K
J:
	w = 1
	goto i
j:
	if uint32(bC) < uint32(bB) {
		goto L
	}
	bD = 1
M:
	k = bD
	goto A
z:
	if Z == 0 {
		z = 19619644
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = bO
N:
	an = 16793667
	A = 19619644
	bP = m.G0
	g = bP - 48
	m.G0 = g
	if z == A {
		c = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	d = Fn913(m, z, an, 16963679, g+32)
	a = m.M
	if d != 19619644 {
		goto O
	}
	c = d
b:
	m.G0 = g + 48
	if c == 0 {
		return 0
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bZ == 0 {
		B = 19619644
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	B = b0
P:
	aw = 16793667
	C = 19619644
	b1 = m.G0
	h = b1 - 48
	m.G0 = h
	if B == C {
		b = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	e = Fn913(m, B, aw, 16963679, h+32)
	a = m.M
	if e != 19619644 {
		goto Q
	}
	b = e
c:
	m.G0 = h + 48
	if b != 0 {
		goto R
	}
	f = 0
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if b == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	return f
O:
	if d == 0 {
		c = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao == 19897088 {
		goto S
	}
	bQ = Fn2866(m, ao, 19897088)
	a = m.M
	if bQ == 0 {
		goto T
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ap != -1 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bR == 0 {
		goto V
	}
	c = d
	goto b
l:
	Fn2323(m, d)
	a = m.M
	c = 0
	goto b
T:
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bW
	at = 0
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = Fn4454(m, bX, 17024634, g+16)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		c = at
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = at
		goto b
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	aq = 0
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	bU = Fn4454(m, bT, 16958723, g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		c = aq
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		goto l
	}
	c = aq
	goto b
U:
	if uint32(ap+-1) <= 4294967293 {
		goto m
	}
	c = d
	goto b
V:
	bS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bS < 1 {
		goto m
	}
	c = d
	goto b
R:
	if c == b {
		goto W
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if D == 19897088 {
		goto X
	}
	aF = 19897088
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if E != 0 {
		goto Y
	}
	F = D
Z:
	if F != aF {
		goto aa
	}
	I = 1
n:
	if I == 0 {
		goto d
	}
X:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J == 19897088 {
		goto ab
	}
	aL = 19897088
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if K != 0 {
		goto ac
	}
	L = J
ad:
	if L != aL {
		goto ae
	}
	P = 1
o:
	if P == 0 {
		goto d
	}
ab:
	aR = 12
	cd = *(*int32)(unsafe.Add(a, uint32(c+aR)))
	ce = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	if cd != ce {
		goto d
	}
	aS = 16
	cf = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+aS)))
	if cf != cg {
		goto d
	}
	aT = 20
	ch = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+aT)))
	if ch != ci {
		goto d
	}
W:
	aU = 13
	Q = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	aV = 16
	aW = -16711936
	o = 8
	aX = int32(uint32((Q^base.I32_rotr(Q, aV))&aW)>>(uint(o)%32)) ^ base.I32_rotr(Q, o)
	R = *(*int32)(unsafe.Add(a, uint32(l1+aU)))
	aY = int32(uint32((R^base.I32_rotr(R, aV))&aW)>>(uint(o)%32)) ^ base.I32_rotr(R, o)
	if aX != aY {
		bo = aX
		bp = aY
		goto p
	}
	aZ = 17
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+aZ))))
	p = 8
	a1 = 65535
	a2 = (a0<<(uint(p)%32) | int32(uint32(a0)>>(uint(p)%32))) & a1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aZ))))
	a4 = (a3<<(uint(p)%32) | int32(uint32(a3)>>(uint(p)%32))) & a1
	if a2 != a4 {
		bo = a2
		bp = a4
		goto p
	}
	j = 0
af:
	switch l2 {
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
	}
	if j < 0 {
		goto al
	}
	bt = 19571624
am:
	f = bt
	goto a
Q:
	if e == 0 {
		b = e
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ax == 19897088 {
		goto an
	}
	b2 = Fn2866(m, ax, 19897088)
	a = m.M
	if b2 == 0 {
		goto ao
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay != -1 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if b3 == 0 {
		goto aq
	}
	b = e
	goto c
q:
	Fn2323(m, e)
	a = m.M
	b = 0
	goto c
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b8
	aC = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ca = Fn4454(m, b9, 17024634, h+16)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		b = aC
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		b = aC
		goto c
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	az = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	b6 = Fn4454(m, b5, 16958723, h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		b = az
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB == 0 {
		goto q
	}
	b = az
	goto c
ap:
	if uint32(ay+-1) <= 4294967293 {
		goto r
	}
	b = e
	goto c
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if b4 < 1 {
		goto r
	}
	b = e
	goto c
p:
	if uint32(bo) < uint32(bp) {
		goto ar
	}
	bq = 1
as:
	j = bq
	goto af
d:
	if c == 19619644 {
		goto s
	}
	if b == 19619644 {
		goto s
	}
	a5 = 15
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a5))))
	a6 = 16
	ck = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a5))))
	a7 = 13
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a7))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	co = *(*int32)(unsafe.Add(a, uint32(b+a6)))
	a8 = 14
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a8))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a8))))
	a9 = 12
	cr = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	cs = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	ba = cj - (ck + cl) + (cm-cn)*3600 + co + (cp-cq)*60 + (cr-cs)*86400
	if ba != 0 {
		i = ba
		goto at
	}
	bb = 17
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bb))))
	bc = 8
	q = 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q))))
	bd = 18
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bd))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bb))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bd))))
	i = ct<<(uint(bc)%32) | cu<<(uint(q)%32) | cv - (cw<<(uint(bc)%32) | cx<<(uint(q)%32) | cy)
at:
	switch l2 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	}
	if i < 0 {
		goto az
	}
	bg = 19571624
aA:
	f = bg
	goto a
g:
	I = H
	goto n
Y:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aI < 1 {
		H = aH
		goto g
	}
	G = E + 16
	aJ = aI
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if cb == aF {
		goto aC
	}
	aK = aJ + -1
	if aK == 0 {
		H = aH
		goto g
	}
	G = G + 4
	aJ = aK
	goto aB
aD:
	H = 0
	goto g
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(F+128)))
	if aG != 0 {
		F = aG
		goto Z
	}
	goto aD
aC:
	I = 1
	goto n
h:
	P = O
	goto o
ac:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aO < 1 {
		O = aN
		goto h
	}
	N = K + 16
	aP = aO
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if cc == aL {
		goto aF
	}
	aQ = aP + -1
	if aQ == 0 {
		O = aN
		goto h
	}
	N = N + 4
	aP = aQ
	goto aE
aG:
	O = 0
	goto h
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if aM != 0 {
		L = aM
		goto ad
	}
	goto aG
aF:
	P = 1
	goto o
s:
	switch l2 + -2 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cA, 16819769)
	a = m.M
	f = cz
	goto a
ay:
	if -1 < i {
		goto aJ
	}
	bj = 19571624
aK:
	f = bj
	goto a
au:
	if i < 1 {
		goto aL
	}
	bi = 19571624
aM:
	f = bi
	goto a
ax:
	if 0 < i {
		goto aN
	}
	bh = 19571624
aO:
	f = bh
	goto a
aw:
	if i != 0 {
		goto aP
	}
	bf = 19571624
aQ:
	f = bf
	goto a
av:
	if i != 0 {
		goto aR
	}
	be = 19571608
aS:
	f = be
	goto a
aR:
	be = 19571624
	goto aS
aP:
	bf = 19571608
	goto aQ
az:
	bg = 19571608
	goto aA
aN:
	bh = 19571608
	goto aO
aL:
	bi = 19571608
	goto aM
aJ:
	bj = 19571608
	goto aK
aI:
	bm = 19571608
	bn = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < bn {
		f = bm
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = bn + 1
	f = bm
	goto a
aH:
	bk = 19571624
	bl = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < bl {
		f = bk
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bl + 1
	f = bk
	goto a
ar:
	bq = -1
	goto as
ak:
	if -1 < j {
		goto aT
	}
	bw = 19571624
aU:
	f = bw
	goto a
ag:
	if j < 1 {
		goto aV
	}
	bv = 19571624
aW:
	f = bv
	goto a
aj:
	if 0 < j {
		goto aX
	}
	bu = 19571624
aY:
	f = bu
	goto a
ai:
	if j != 0 {
		goto aZ
	}
	bs = 19571624
a0:
	f = bs
	goto a
ah:
	if j != 0 {
		goto a1
	}
	br = 19571608
a2:
	f = br
	goto a
a1:
	br = 19571624
	goto a2
aZ:
	bs = 19571608
	goto a0
al:
	bt = 19571608
	goto am
aX:
	bu = 19571608
	goto aY
aV:
	bv = 19571608
	goto aW
aT:
	bw = 19571608
	goto aU
L:
	bD = -1
	goto M
F:
	if -1 < k {
		goto a3
	}
	bJ = 19571624
a4:
	return bJ
B:
	if k < 1 {
		goto a5
	}
	bI = 19571624
a6:
	return bI
E:
	if 0 < k {
		goto a7
	}
	bH = 19571624
a8:
	return bH
D:
	if k != 0 {
		goto a9
	}
	bF = 19571624
ba:
	return bF
C:
	if k != 0 {
		goto bb
	}
	bE = 19571608
bc:
	return bE
bb:
	bE = 19571624
	goto bc
a9:
	bF = 19571608
	goto ba
G:
	bG = 19571608
	goto H
a7:
	bH = 19571608
	goto a8
a5:
	bI = 19571608
	goto a6
a3:
	bJ = 19571608
	goto a4
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b5, f, b6, F, N, s, am, an, ao, ap, aq, G, O, ar, P int32
	var Q, as, at, au, R, av, b7, aw, S, T, q, U, b8, w, ax, ay int32
	var b9, ca, cb, cc, cd, az, aA, V, g, W, aB, ce, aC, cf, x, aD int32
	var aE, aF, aG, cg, aH, ch, aI, ci, aJ, cj, t, ck, y, aK, cl, cm int32
	var z, aL, cn, co, A, X, aM, cp, cq, cr, cs, ct, B, aN, cu, cv int32
	var cw, cx, cy, cz, C, aO, cA, cB, D, aP, cC, cD, E, Y, aQ, cE int32
	var cF, cG, aR, aS, aT, aU, aV, cH, l, aW, d, aX, cI, aY, cJ, cK int32
	var aZ, cL, cM, a0, a1, cN, cO, a2, cP, cQ, a3, a4, b, a5, a6, r int32
	var a7, a8, Z, a9, aa, ab, ba, bb, bc, ac, bd, cR, be, ad, ae, af int32
	var cS, cT, bf, bg, c, bh, bi, cU, cV, bj, cW, cX, bk, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, bl, bm, bn, bo, ag, bp, bq, br, n, bs int32
	var bt, bu, bv, H, bw, ah, bx, by, ai, bz, bA, bB, e int32
	var bC, h, bD, bE, bF, bG, o, I, bH, bI, bJ, bK, bL, bM, u, J int64
	var aj, bN, bO, bP, i, bQ, j, bR, bS, bT, bU, p, K, bV, bW, bX int64
	var bY, bZ, b0, v, L, ak, b1, b2, b3, k, b4 int64
	_, _, _, _, _, _, _, _, _ = cd, cm, cr, cy, cB, cG, cM, cQ, cT
	al = 0
	b5 = m.G0
	f = b5 - 32
	m.G0 = f
	if l3 == al {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	N = b6
j:
	s = 0
	am = Fn4625(m, l1, l2, s, l3, 19900692, s, 1, s, s, f+20)
	a = m.M
	if am == s {
		e = s
		goto a
	}
	an = am
	ao = N
D:
	ap = 1
	if l2 == 0-ao {
		q = 19619644
		U = ap
		goto k
	}
	aq = 19619644
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if G == aq {
		q = aq
		U = ap
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if O == 19896592 {
		goto E
	}
	ar = 19896592
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if P != 0 {
		goto F
	}
	Q = O
G:
	if Q != ar {
		goto H
	}
	T = 1
l:
	if T == 0 {
		goto I
	}
E:
	q = G
	U = 0
k:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if b8 == 0 {
		ax = al
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w != 19619644 {
		goto K
	}
	ax = w
J:
	az = 0
	aA = ax
L:
	V = az
	g = aA
m:
	switch V {
	case 0:
		goto M
	default:
	}
	if g != q {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto n
	}
	Fn2323(m, g)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU <= 1073741823 {
		goto O
	}
	e = l0
a:
	m.G0 = f + 32
	return e
C:
	F = 0
	if l1 == F {
		N = F
		goto j
	}
	if uint32(l2) < 2 {
		an = l1
		ao = F
		goto D
	}
	N = F
	goto j
I:
	b9 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ca
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = Fn4454(m, cc, 17026917, f+16)
	a = m.M
	e = cb
	goto a
g:
	T = S
	goto l
F:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if au < 1 {
		S = at
		goto g
	}
	R = P + 16
	av = au
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b7 == ar {
		goto Q
	}
	aw = av + -1
	if aw == 0 {
		S = at
		goto g
	}
	R = R + 4
	av = aw
	goto P
R:
	S = 0
	goto g
H:
	as = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	if as != 0 {
		Q = as
		goto G
	}
	goto R
Q:
	T = 1
	goto l
K:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
S:
	az = 1
	aA = w
	goto L
T:
	V = 1
	g = aR
	goto m
M:
	W = 0
	aB = l0 + 13
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = l0 + 14
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	x = ce<<8 | cf
	aD = l0 + 15
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = 16
	aG = l0 + aF
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = l0 + 17
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = l0 + 18
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = l0 + 19
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	ck = m.G0
	y = ck - aF
	m.G0 = y
	aK = -10000
	if uint32(aK) < uint32(x+aK) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	cm = Fn4454(m, cl, 16933465, y)
	a = m.M
	h = -1
V:
	bD = -1
	bE = Fn7729(m, h)
	a = m.M
	if bE == bD {
		i = bD
		goto c
	}
	bF = -1
	bG = bE - h
	o = h - bG
	I = Fn7729(m, o)
	a = m.M
	if I == bF {
		i = bF
		goto c
	}
	if I != h {
		goto W
	}
	if t != 0 {
		goto X
	}
	bH = -86400
Y:
	bI = o + bH
	bJ = Fn7729(m, bI)
	a = m.M
	if bJ == -1 {
		i = -1
		goto c
	}
	bK = bJ - bI
	if bG != bK {
		bL = bK
		goto o
	}
	i = o
c:
	m.G0 = y + 16
	if i == -1 {
		e = W
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	B = cs<<8 | ct
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cy = base.B2i32(t == 0)
	cz = m.G0
	C = cz - 16
	m.G0 = C
	aO = -10000
	if uint32(aO) < uint32(B+aO) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	cA = *(*int32)(unsafe.Add(a, _consts[3]))
	cB = Fn4454(m, cA, 16933465, C)
	a = m.M
	j = -1
aa:
	bR = -1
	bS = Fn7729(m, j)
	a = m.M
	if bS == bR {
		k = bR
		goto d
	}
	bT = -1
	bU = bS - j
	p = j - bU
	K = Fn7729(m, p)
	a = m.M
	if K == bT {
		k = bT
		goto d
	}
	if K != j {
		goto ab
	}
	if t == 0 {
		goto ac
	}
	bV = -86400
ad:
	bW = p + bV
	bX = Fn7729(m, bW)
	a = m.M
	if bX == -1 {
		k = -1
		goto d
	}
	bY = bX - bW
	if bU != bY {
		bZ = bY
		goto p
	}
	k = p
d:
	m.G0 = C + 16
	if k == -1 {
		e = W
		goto a
	}
	if t == base.B2i32(i < k) {
		goto ae
	}
	b4 = i
af:
	aR = Fn7724(m, b4+-62135683200)
	a = m.M
	if aR != 0 {
		goto T
	}
	e = W
	goto a
U:
	z = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[115])))
	if uint32(aE) < 3 {
		A = z
		goto e
	}
	if x&3 != 0 {
		A = z
		goto e
	}
	aL = x & 65535
	cn = base.I32_rem_u_s(aL, int32(100))
	if cn == 0 {
		goto ag
	}
	A = z + 1
e:
	X = x + -1
	aM = X & 65535
	cp = base.I32_div_u_s(aM, int32(100))
	cq = base.I32_div_u_s(aM, int32(400))
	bC = 60
	h = ((base.I64_extend_i32_s(cg+X*365+int32(uint32(X)>>2)-cp+cq+A)*24+base.I64_extend_i32_u(ch))*bC+base.I64_extend_i32_u(ci))*bC + base.I64_extend_i32_u(cj)
	goto V
ag:
	co = base.I32_rem_u_s(aL, int32(400))
	if co != 0 {
		A = z
		goto e
	}
	A = z + 1
	goto e
o:
	bM = -1
	u = h - bL
	J = Fn7729(m, u)
	a = m.M
	if J == bM {
		i = bM
		goto c
	}
	cr = base.B2i32(J == h)
	if J == h {
		goto ah
	}
	aj = o
ai:
	if I == h {
		i = aj
		goto c
	}
	if J == h {
		i = aj
		goto c
	}
	if o < u {
		goto aj
	}
	bN = u
ak:
	if u < o {
		goto al
	}
	bO = u
am:
	if t != 0 {
		goto an
	}
	bP = bO
ao:
	i = bP
	goto c
W:
	bL = I - o
	goto o
X:
	bH = 86400
	goto Y
ah:
	aj = u
	goto ai
aj:
	bN = o
	goto ak
al:
	bO = o
	goto am
an:
	bP = bN
	goto ao
Z:
	D = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[115])))
	if uint32(aN) < 3 {
		E = D
		goto f
	}
	if B&3 != 0 {
		E = D
		goto f
	}
	aP = B & 65535
	cC = base.I32_rem_u_s(aP, int32(100))
	if cC == 0 {
		goto ap
	}
	E = D + 1
f:
	Y = B + -1
	aQ = Y & 65535
	cE = base.I32_div_u_s(aQ, int32(100))
	cF = base.I32_div_u_s(aQ, int32(400))
	bQ = 60
	j = ((base.I64_extend_i32_s(cu+Y*365+int32(uint32(Y)>>2)-cE+cF+E)*24+base.I64_extend_i32_u(cv))*bQ+base.I64_extend_i32_u(cw))*bQ + base.I64_extend_i32_u(cx)
	goto aa
ap:
	cD = base.I32_rem_u_s(aP, int32(400))
	if cD != 0 {
		E = D
		goto f
	}
	E = D + 1
	goto f
p:
	b0 = -1
	v = j - bZ
	L = Fn7729(m, v)
	a = m.M
	if L == b0 {
		k = b0
		goto d
	}
	cG = base.B2i32(L == j)
	if L == j {
		goto aq
	}
	ak = p
ar:
	if K == j {
		k = ak
		goto d
	}
	if L == j {
		k = ak
		goto d
	}
	if p < v {
		goto as
	}
	b1 = v
at:
	if v < p {
		goto au
	}
	b2 = v
av:
	if t == 0 {
		goto aw
	}
	b3 = b2
ax:
	k = b3
	goto d
ab:
	bZ = K - p
	goto p
ac:
	bV = 86400
	goto ad
aq:
	ak = v
	goto ar
as:
	b1 = p
	goto at
au:
	b2 = p
	goto av
aw:
	b3 = b1
	goto ax
ae:
	b4 = k
	goto af
N:
	aV = 16793667
	cH = m.G0
	l = cH - 48
	m.G0 = l
	aW = 19619644
	if g == aW {
		b = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = l0
	d = Fn913(m, g, aV, 16963679, l+32)
	a = m.M
	if d != 19619644 {
		goto ay
	}
	b = d
b:
	m.G0 = l + 48
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	r = 0
	if b == r {
		e = r
		goto a
	}
	if b != 19619644 {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = a8
	if a8 != 0 {
		goto r
	}
	Fn2323(m, 19619644)
	a = m.M
r:
	V = 0
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU + 1
	e = l0
	goto a
ay:
	if d == 0 {
		b = d
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aX == 19897088 {
		goto aA
	}
	cI = Fn2866(m, aX, 19897088)
	a = m.M
	if cI == 0 {
		goto aB
	}
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aY != -1 {
		goto aC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cJ == 0 {
		goto aD
	}
	b = d
	goto b
s:
	Fn2323(m, d)
	a = m.M
	b = 0
	goto b
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cO
	a2 = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = Fn4454(m, cP, 17024634, l+16)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		b = a2
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		b = a2
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aZ = 0
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	cM = Fn4454(m, cL, 16958723, l)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		b = aZ
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		goto s
	}
	b = aZ
	goto b
aC:
	if uint32(aY+-1) <= 4294967293 {
		goto t
	}
	b = d
	goto b
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cK < 1 {
		goto t
	}
	b = d
	goto b
az:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z == 19897088 {
		goto u
	}
	a9 = 19897088
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if aa != 0 {
		goto aE
	}
	ab = Z
aF:
	if ab != a9 {
		goto aG
	}
	ae = 1
v:
	if ae != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	af = 0
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = Fn4454(m, cS, 16895883, f)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		e = af
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	if bg != 0 {
		e = af
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = af
	goto a
u:
	c = Fn7591(m, l0, b, -1)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	if bi != 0 {
		goto w
	}
	Fn2323(m, b)
	a = m.M
w:
	if c == 0 {
		e = r
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if cU != 0 {
		goto aH
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bj = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	bk = 16
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c+bk))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = Fn7580(m, cV<<(uint(bj)%32)|cW, cX, cY, cZ, c0, c1, c2<<(uint(bj)%32)|c3<<(uint(bk)%32)|c4, 19896428, c5, c6)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto x
	}
	Fn2323(m, c)
	a = m.M
x:
	if bl != 0 {
		n = bl
		goto y
	}
	e = r
	goto a
h:
	ae = ad
	goto v
aE:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if bc < 1 {
		ad = bb
		goto h
	}
	ac = aa + 16
	bd = bc
aI:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cR == a9 {
		goto aJ
	}
	be = bd + -1
	if be == 0 {
		ad = bb
		goto h
	}
	ac = ac + 4
	bd = be
	goto aI
aK:
	ad = 0
	goto h
aG:
	ba = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if ba != 0 {
		ab = ba
		goto aF
	}
	goto aK
aJ:
	ae = 1
	goto v
y:
	if U == 0 {
		goto aL
	}
	bs = Fn7725(m, n)
	a = m.M
	if bs != 0 {
		H = bs
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		e = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu == 0 {
		bB = r
		goto z
	}
	e = r
	goto a
aH:
	bo = c + 24
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 19896428
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = br
	if br != 0 {
		goto A
	}
	Fn2323(m, ag)
	a = m.M
A:
	n = c
	goto y
z:
	Fn2323(m, n)
	a = m.M
	e = bB
	goto a
i:
	bw = n + 24
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto B
	}
	Fn2323(m, ah)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	ai = Fn920(m, 19712608, f+24, -2147483646, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		e = ai
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		e = ai
		goto a
	}
	bB = ai
	goto z
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		H = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
	H = q
	goto i
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dW, c, bp, dX, ap, bq, d, dY, dZ, d0, d1, C, br, d2, e, d3 int32
	var d4, aq, d5, bs, bt, D, Q, d6, bu, r, bv, d7, d8, bw, d9, bx int32
	var ea, by, eb, bz, ag, bA, bB, ec, J, ar, ed, ee, ef, eg, bC, bD int32
	var K, eh, bE, ei, bF, as, bG, bH, ej, E, bI, bJ, at, R, f, ek int32
	var el, j, bK, em, bL, bM, bN, h, k, en, bO, au, av, ah, S, aw int32
	var bP, bQ, L, bR, eo, bS, s, bT, ep, eq, bU, er, bV, es, bW, et int32
	var bX, ai, bY, bZ, eu, N, ax, ev, ew, ex, ey, b0, b1, O, ez, b2 int32
	var eA, b3, ay, b4, b5, eB, F, b6, b7, az, aA, G, b8, b9, ca, cb int32
	var aB, aC, aD, cc, l, cd, T, ce, aE, cf, U, cg, ch, ci, aF, cj int32
	var aG, ck, cl, cm, cn, aH, aI, u, co, cp, cq, cr, cs, aJ, aK, aL int32
	var ct, n, cu, V, cv, aM, cw, W, cx, cy, cz, aN, cA, aO, cB, cC int32
	var cD, cE, aP, aQ, v, cF, cG, cH, eC, eD, cI, cJ, aR, aS, cK, cL int32
	var cM, aT, cN, eE, cO, aU, aV, cP, cQ, aW, aX, aY, cR, o, cS, X int32
	var cT, aZ, cU, Y, cV, cW, cX, a0, cY, a1, cZ, c0, c1, c2, a2, a3 int32
	var w, c3, aj, a4, eF, g, a5, eG, Z, eH, eI, eJ, c4, c5, c6, c7 int32
	var P, a6, eK, a7, eL, eM, c8, c9, a8, da, db, eN, eO, x, dc, dd int32
	var y, aa, eP, ab, ak, de, eQ, eR, eS, H, eT, eU, eV, eW, eX, eY int32
	var eZ, al, df, dg, i, e0, e1, dh, e2, e3, am, e4, e5, e6, e7, e8 int32
	var e9, an, di, fa, fb, dj, I, fc, dk, dl, dm, dn, fd, do, a9, ba int32
	var bb, dp, p, dq, ac, dr, bc, ds, ad, dt, du, dv, bd, dw, be, dx int32
	var dy, dz, dA, bf, bg, z, dB, dC, bh, bi, bj, dD, q, dE, ae, dF int32
	var bk, dG, af, dH, dI, dJ, bl, dK, bm, dL, dM, dN, dO, bn, bo, A int32
	var dP, b, dQ, dR, dS, dT, ao, dU, B int32
	var fe, dV, ff, fg, fh, fi, fj, fk, fl, fm, t int64
	_, _, _ = ei, eA, eY
	dW = m.G0
	c = dW - 16
	m.G0 = c
	if l2 == 2 {
		goto A
	}
	bp = 2
	dX = Fn4626(m, 16872344, l2, bp, bp)
	a = m.M
	if dX != 0 {
		goto A
	}
	B = 0
b:
	m.G0 = c + 16
	return B
A:
	ap = 0
	bq = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+bq)))
	dY = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	if !(dZ < ap) {
		d0 = 0
		d1 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, d1, 16807187)
		a = m.M
		B = d0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2349(m, C, 19704332)
	a = m.M
	if e == br {
		B = ap
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 == d4 {
		goto ak
	}
	aq = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, d5, 16893789)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		B = aq
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		B = aq
		goto b
	}
	Fn2323(m, e)
	a = m.M
	B = aq
	goto b
ak:
	D = e + 12
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if d6 == 0 {
		goto j
	}
	bu = 0
	r = Fn3633(m, 19649256, d, bu)
	a = m.M
	if r != 0 {
		goto al
	}
	bv = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(d8+88)))
	if bw == bv {
		bx = bv
		goto am
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = d9
am:
	ea = Fn4470(m, bx, d7)
	a = m.M
	if ea == 0 {
		b = bu
		goto a
	}
	by = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = eb + 88
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if ag == by {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		goto j
	}
	Fn2323(m, ag)
	a = m.M
j:
	R = e + 16
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	fe = *(*int64)(unsafe.Add(a, uint32(e+24)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dV = *(*int64)(unsafe.Add(a, uint32(ek+8)))
	if uint64(dV) <= uint64(fe) {
		goto an
	}
	if f == 0 {
		goto ao
	}
	el = m.G0
	j = el - 64
	m.G0 = j
	bK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bK == 19634640 {
		goto B
	}
	em = Fn2866(m, bK, 19634640)
	a = m.M
	if em != 0 {
		goto B
	}
	Fn4503(m, 16937459, 3052)
	a = m.M
	bR = -1
ap:
	m.G0 = j + 64
	if bR < 0 {
		b = 0
		goto a
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dV
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aA = 0
	G = Fn920(m, 19703856, c+8, -2147483646, aA)
	a = m.M
	if G == aA {
		b = aA
		goto a
	}
	if G != 19571608 {
		goto aq
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, _consts[113])) = ca
	if ca != 0 {
		goto C
	}
	Fn2323(m, 19571608)
	a = m.M
C:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb != 0 {
		aC = cb
		goto D
	}
	aB = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	if aB != 0 {
		aC = aB
		goto D
	}
	co = -1
ar:
	if co < 0 {
		b = b8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571608
	b = b8
a:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto E
	}
	Fn2323(m, e)
	a = m.M
E:
	if b == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	if dT != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao == 0 {
		B = ap
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU + 1
as:
	B = ao
	goto b
al:
	ec = m.G0
	J = ec - 16
	m.G0 = J
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ar == 19634640 {
		goto p
	}
	if ar == 19635216 {
		goto p
	}
	ed = Fn2866(m, ar, 19634640)
	a = m.M
	if ed != 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ef = Fn2866(m, ee, 19635216)
	a = m.M
	if ef != 0 {
		goto p
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	E = -1
k:
	m.G0 = J + 16
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto F
	}
	Fn2323(m, r)
	a = m.M
F:
	at = 0
	if E < at {
		b = at
		goto a
	}
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571608
	b = at
	goto a
p:
	eg = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if eg != 19646544 {
		goto at
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bC != -1 {
		bH = bC
		goto G
	}
at:
	bD = Fn2347(m, r)
	a = m.M
	if bD != -1 {
		bH = bD
		goto G
	}
	K = Fn4477(m)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	if eh == bE {
		goto au
	}
	Fn4456(m, K)
	a = m.M
	E = -1
	goto k
G:
	ej = Fn2663(m, Q, r, bH, J+12)
	a = m.M
	E = ej
	goto k
au:
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	ei = Fn4454(m, bE, 17017394, J)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		E = -1
		goto k
	}
	as = -1
	bG = bF + as
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		E = as
		goto k
	}
	Fn2323(m, K)
	a = m.M
	E = as
	goto k
an:
	if f == 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if eo == 0 {
		goto o
	}
	bS = 0
	s = Fn3633(m, 19649256, d, bS)
	a = m.M
	if s != 0 {
		goto av
	}
	bT = 0
	ep = *(*int32)(unsafe.Add(a, _consts[5]))
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(eq+88)))
	if bU == bT {
		bV = bT
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = er
aw:
	es = Fn4470(m, bV, ep)
	a = m.M
	if es == 0 {
		b = bS
		goto a
	}
	bW = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = et + 88
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW
	if ai == bW {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto t
	}
	Fn2323(m, ai)
	a = m.M
t:
	goto o
B:
	bL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bM = f + 8
	bN = f + 20
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = f + 32
	if h != k {
		bO = h
		goto ax
	}
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if en < 1 {
		au = h
		goto ay
	}
	ff = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fm
	bO = j
ax:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(f+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(bM))) = t
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	au = bO
ay:
	if bL < 1 {
		goto az
	}
	av = au
	ah = bL
aA:
	S = *(*int32)(unsafe.Add(a, uint32(av)))
	if S == 0 {
		L = ah
		goto q
	}
	if S == 19635428 {
		L = ah
		goto q
	}
	aw = ah + -1
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		L = aw
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		L = aw
		goto q
	}
	Fn2323(m, S)
	a = m.M
	L = aw
q:
	if 0 < L {
		av = av + 8
		ah = L
		goto aA
	}
az:
	if h == k {
		goto aB
	}
	Fn2582(m, au)
	a = m.M
aB:
	bR = 0
	goto ap
av:
	eu = m.G0
	N = eu - 16
	m.G0 = N
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax == 19634640 {
		goto r
	}
	if ax == 19635216 {
		goto r
	}
	ev = Fn2866(m, ax, 19634640)
	a = m.M
	if ev != 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ex = Fn2866(m, ew, 19635216)
	a = m.M
	if ex != 0 {
		goto r
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	F = -1
l:
	m.G0 = N + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto H
	}
	Fn2323(m, s)
	a = m.M
H:
	az = 0
	if F < az {
		b = az
		goto a
	}
	if F == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571624
	b = az
	goto a
r:
	ey = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ey != 19646544 {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if b0 != -1 {
		b5 = b0
		goto I
	}
aC:
	b1 = Fn2347(m, s)
	a = m.M
	if b1 != -1 {
		b5 = b1
		goto I
	}
	O = Fn4477(m)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if ez == b2 {
		goto aD
	}
	Fn4456(m, O)
	a = m.M
	F = -1
	goto l
I:
	eB = Fn2663(m, f, s, b5, N+12)
	a = m.M
	F = eB
	goto l
aD:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = O
	eA = Fn4454(m, b2, 17017394, N)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		F = -1
		goto l
	}
	ay = -1
	b4 = b3 + ay
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		F = ay
		goto l
	}
	Fn2323(m, O)
	a = m.M
	F = ay
	goto l
aq:
	if G != 19571624 {
		goto aE
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < cq {
		goto J
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, _consts[114])) = cr
	if cr != 0 {
		goto J
	}
	Fn2323(m, 19571624)
	a = m.M
J:
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if cs != 0 {
		aK = cs
		goto K
	}
	aJ = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	if aJ != 0 {
		aK = aJ
		goto K
	}
	cF = -1
aF:
	if cF < 0 {
		b = cp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571624
	b = cp
	goto a
D:
	aD = -1
	cc = 0
	l = Fn3643(m, aC, cc)
	a = m.M
	if l == cc {
		u = aD
		goto c
	}
	cd = 0
	T = Fn2236(m, 19920776, l, cd, cd)
	a = m.M
	if T != 0 {
		goto aG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		u = aD
		goto c
	}
	aE = -1
	cf = ce + aE
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf == 0 {
		aH = l
		aI = aE
		goto u
	}
	u = aE
c:
	co = u
	goto ar
u:
	Fn2323(m, aH)
	a = m.M
	u = aI
	goto c
aG:
	U = Fn3643(m, d, T)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto L
	}
	Fn2323(m, T)
	a = m.M
L:
	if U != 0 {
		goto aH
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		u = aD
		goto c
	}
	aF = -1
	cj = ci + aF
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj == 0 {
		aH = l
		aI = aF
		goto u
	}
	u = aF
	goto c
aH:
	aG = Fn2690(m, aC, U)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto M
	}
	Fn2323(m, l)
	a = m.M
M:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		u = aG
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		u = aG
		goto c
	}
	aH = U
	aI = aG
	goto u
aE:
	if G == 19620436 {
		goto aI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto N
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cH
	if cH != 0 {
		goto N
	}
	Fn2323(m, G)
	a = m.M
N:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn4467(m, eD, 16925758)
	a = m.M
	b = eC
	goto a
K:
	aL = -1
	ct = 0
	n = Fn3643(m, aK, ct)
	a = m.M
	if n == ct {
		v = aL
		goto d
	}
	cu = 0
	V = Fn2236(m, 19920776, n, cu, cu)
	a = m.M
	if V != 0 {
		goto aJ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		v = aL
		goto d
	}
	aM = -1
	cw = cv + aM
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw == 0 {
		aP = n
		aQ = aM
		goto v
	}
	v = aM
d:
	cF = v
	goto aF
v:
	Fn2323(m, aP)
	a = m.M
	v = aQ
	goto d
aJ:
	W = Fn3643(m, d, V)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto O
	}
	Fn2323(m, V)
	a = m.M
O:
	if W != 0 {
		goto aK
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		v = aL
		goto d
	}
	aN = -1
	cA = cz + aN
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA == 0 {
		aP = n
		aQ = aN
		goto v
	}
	v = aN
	goto d
aK:
	aO = Fn2690(m, aK, W)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto P
	}
	Fn2323(m, n)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		v = aO
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		v = aO
		goto d
	}
	aP = W
	aQ = aO
	goto v
aI:
	cI = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, _consts[118])) = cJ
	if cJ != 0 {
		goto Q
	}
	Fn2323(m, 19620436)
	a = m.M
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if aR != 0 {
		goto aL
	}
	aS = d
aM:
	if aS != C {
		goto aN
	}
	aV = 1
R:
	if aV == 0 {
		goto aO
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if cQ != 0 {
		aX = cQ
		goto S
	}
	aW = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		aX = aW
		goto S
	}
	c3 = -1
aP:
	if c3 < 0 {
		b = cP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571608
	b = cP
	goto a
aO:
	aj = 0
	a4 = c + 4
	eF = m.G0
	g = eF - 16
	m.G0 = g
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == aj {
		y = aj
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if eG == 0 {
		goto T
	}
	Z = Fn3643(m, d, 0)
	a = m.M
	if Z != 0 {
		goto aQ
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	eJ = Fn4474(m, eI)
	a = m.M
	if eJ == eH {
		goto U
	}
	Fn4479(m)
	a = m.M
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if c7 == 0 {
		y = aj
		goto e
	}
	P = Fn2682(m, c7)
	a = m.M
	if P != 0 {
		goto aR
	}
	y = -1
e:
	m.G0 = g + 16
	if y != 0 {
		b = aj
		goto a
	}
	aa = 0
	eP = m.G0
	ab = eP - 16
	m.G0 = ab
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == aa {
		goto aS
	}
	H = Fn2348(m, C, 16941501)
	a = m.M
	if H != 0 {
		goto aT
	}
	i = 0
m:
	m.G0 = ab + 16
	if i == 0 {
		b = aa
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&2 == 0 {
		goto aU
	}
	dh = i + 8
	e2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if e2 < 1 {
		goto V
	}
	am = 0
aV:
	e4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+87))))
	if e5&2 != 0 {
		goto aW
	}
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, e7, 16785342)
	a = m.M
	I = e6
W:
	if I == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = Fn617(m, fc, d, I)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto X
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto X
	}
	Fn2323(m, I)
	a = m.M
X:
	if 1 <= dk {
		goto aX
	}
	if dk < 0 {
		goto f
	}
	dn = am + 1
	fd = *(*int32)(unsafe.Add(a, uint32(dh)))
	if fd <= dn {
		goto V
	}
	am = dn
	goto aV
w:
	aV = aU
	goto R
aL:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if cM < 1 {
		aU = cL
		goto w
	}
	aT = aR + 16
	cN = cM
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eE == C {
		goto aZ
	}
	cO = cN + -1
	if cO == 0 {
		aU = cL
		goto w
	}
	aT = aT + 4
	cN = cO
	goto aY
a0:
	aU = base.B2i32(C == 19638760)
	goto w
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(aS+128)))
	if cK != 0 {
		aS = cK
		goto aM
	}
	goto a0
aZ:
	aV = 1
	goto R
S:
	aY = -1
	cR = 0
	o = Fn3643(m, aX, cR)
	a = m.M
	if o == cR {
		w = aY
		goto g
	}
	cS = 0
	X = Fn2236(m, 19920776, o, cS, cS)
	a = m.M
	if X != 0 {
		goto a1
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		w = aY
		goto g
	}
	aZ = -1
	cU = cT + aZ
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU == 0 {
		a2 = o
		a3 = aZ
		goto x
	}
	w = aZ
g:
	c3 = w
	goto aP
x:
	Fn2323(m, a2)
	a = m.M
	w = a3
	goto g
a1:
	Y = Fn3643(m, d, X)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto Y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto Y
	}
	Fn2323(m, X)
	a = m.M
Y:
	if Y != 0 {
		goto a2
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		w = aY
		goto g
	}
	a0 = -1
	cY = cX + a0
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY == 0 {
		a2 = o
		a3 = a0
		goto x
	}
	w = a0
	goto g
a2:
	a1 = Fn2690(m, aX, Y)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	Fn2323(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		w = a1
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		w = a1
		goto g
	}
	a2 = Y
	a3 = a1
	goto x
a3:
	if c4 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19571608
	y = 1
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	y = -1
	goto e
aQ:
	c4 = Fn2687(m, a5, Z)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6
	if c6 != 0 {
		goto aa
	}
	Fn2323(m, Z)
	a = m.M
aa:
	if -1 < c4 {
		goto a3
	}
	goto U
aR:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a6
	eK = Fn2692(m, P, g+8, g+12, g+4)
	a = m.M
	if eK == a6 {
		x = a6
		goto n
	}
	a7 = -1
a4:
	eL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eM = Fn3647(m, eL, g)
	a = m.M
	if eM < 0 {
		x = a7
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c8 == 0 {
		goto ab
	}
	c9 = Fn616(m, d, c8)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = db
	if db != 0 {
		goto ac
	}
	Fn2323(m, a8)
	a = m.M
ac:
	if c9 < 0 {
		x = a7
		goto n
	}
	if c9 == 0 {
		goto ab
	}
	eN = Fn8471(m, e+12, d)
	a = m.M
	if eN < 0 {
		x = a7
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19571608
	x = 1
n:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		y = x
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		y = x
		goto e
	}
	Fn2323(m, P)
	a = m.M
	y = x
	goto e
a5:
	x = 0
	goto n
ab:
	eO = Fn2692(m, P, g+8, g+12, g+4)
	a = m.M
	if eO != 0 {
		goto a4
	}
	goto a5
aS:
	de = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if de == 0 {
		goto a6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(de+4)))
	if eQ != 0 {
		i = 0
		goto m
	}
a6:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, ak, eS, 16896653)
	a = m.M
	i = eR
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	eT = Fn2373(m, H)
	a = m.M
	if eT != 0 {
		goto a7
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	eY = Fn4459(m, ak, eX, 16904163, ab)
	a = m.M
	al = eW
a8:
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		i = al
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		i = al
		goto m
	}
	Fn2323(m, H)
	a = m.M
	i = al
	goto m
a7:
	eZ = Fn910(m, ak, H, aa, aa)
	a = m.M
	al = eZ
	goto a8
f:
	b = i
	goto a
V:
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	if dC != 0 {
		bi = dC
		goto ad
	}
	bh = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		bi = bh
		goto ad
	}
	dP = -1
a9:
	if dP < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571624
	goto f
aU:
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, e3, 16785171)
	a = m.M
	goto f
aX:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if do != 0 {
		ba = do
		goto ae
	}
	a9 = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		ba = a9
		goto ae
	}
	dB = -1
ba:
	if dB < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19571608
	goto f
aW:
	e8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(e8) <= uint32(am) {
		goto bb
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	an = *(*int32)(unsafe.Add(a, uint32(e9+am<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		dj = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = di + 1
	I = an
	goto W
af:
	I = dj
	goto W
bb:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[119]))
	Fn4462(m, fb, 19697728)
	a = m.M
	dj = fa
	goto af
ae:
	bb = -1
	dp = 0
	p = Fn3643(m, ba, dp)
	a = m.M
	if p == dp {
		z = bb
		goto h
	}
	dq = 0
	ac = Fn2236(m, 19920776, p, dq, dq)
	a = m.M
	if ac != 0 {
		goto bc
	}
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		z = bb
		goto h
	}
	bc = -1
	ds = dr + bc
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds == 0 {
		bf = p
		bg = bc
		goto y
	}
	z = bc
h:
	dB = z
	goto ba
y:
	Fn2323(m, bf)
	a = m.M
	z = bg
	goto h
bc:
	ad = Fn3643(m, d, ac)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto ag
	}
	Fn2323(m, ac)
	a = m.M
ag:
	if ad != 0 {
		goto bd
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		z = bb
		goto h
	}
	bd = -1
	dw = dv + bd
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw == 0 {
		bf = p
		bg = bd
		goto y
	}
	z = bd
	goto h
bd:
	be = Fn2690(m, ba, ad)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto ah
	}
	Fn2323(m, p)
	a = m.M
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		z = be
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		z = be
		goto h
	}
	bf = ad
	bg = be
	goto y
ad:
	bj = -1
	dD = 0
	q = Fn3643(m, bi, dD)
	a = m.M
	if q == dD {
		A = bj
		goto i
	}
	dE = 0
	ae = Fn2236(m, 19920776, q, dE, dE)
	a = m.M
	if ae != 0 {
		goto be
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		A = bj
		goto i
	}
	bk = -1
	dG = dF + bk
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG == 0 {
		bn = q
		bo = bk
		goto z
	}
	A = bk
i:
	dP = A
	goto a9
z:
	Fn2323(m, bn)
	a = m.M
	A = bo
	goto i
be:
	af = Fn3643(m, d, ae)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto ai
	}
	Fn2323(m, ae)
	a = m.M
ai:
	if af != 0 {
		goto bf
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		A = bj
		goto i
	}
	bl = -1
	dK = dJ + bl
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK == 0 {
		bn = q
		bo = bl
		goto z
	}
	A = bl
	goto i
bf:
	bm = Fn2690(m, bi, af)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto aj
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto aj
	}
	Fn2323(m, q)
	a = m.M
aj:
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		A = bm
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dO
	if dO != 0 {
		A = bm
		goto i
	}
	bn = af
	bo = bm
	goto z
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dE, h, dF, dG, f, ar, aU, t, aV, aW, aX, dH, aY, aZ, a0, a1 int32
	var a2, a3, a4, u, d, a5, dI, a6, O, a7, a8, dJ, P, Q, dK, dL int32
	var a9, g, ba, bb, bc, bd, be, as, bf, dM, bg, dN, b, bh, dO, bi int32
	var R, bj, bk, bl, bm, dP, bn, dQ, bo, S, bp, bq, br, bs, bt, bu int32
	var bv, bw, v, dR, e, bx, by, at, bz, bA, bB, c, bC, dS, bD, T int32
	var bE, bF, dT, bG, dU, bH, U, bI, bJ, bK, bL, bM, bN, dV, dW, V int32
	var dX, au, dY, bO, bP, bQ, i, dZ, av, bR, bS, w, x, d0, bT, bU int32
	var bV, d1, d2, W, d3, aw, d4, bW, bX, bY, j, d5, ax, bZ, b0, y int32
	var d6, d7, X, d8, ay, d9, b1, b2, b3, k, ea, az, b4, b5, z, eb int32
	var ec, Y, ed, aA, ee, b6, b7, b8, l, ef, aB, b9, ca, A, eg, eh int32
	var Z, ei, aC, ej, cb, cc, cd, n, ek, aD, ce, cf, B, el, em, aa int32
	var en, aE, eo, cg, ch, ci, o, ep, aF, cj, ck, C, eq, cl, cm, cn int32
	var er, co, cp, D, es, cq, cr, cs, E, et, ct, cu, cv, eu, cw, cx int32
	var cy, ev, cz, cA, cB, cC, ew, cD, cE, cF, ex, ab, cG, ac, ey, F int32
	var ez, aG, cH, cI, ad, cJ, eA, ae, cK, af, eB, G, eC, aH, cL, cM int32
	var ag, cN, eD, ah, cO, ai, eE, H, eF, aI, cP, cQ, aj, cR, eG, ak int32
	var cS, cT, al, eH, I, eI, aJ, cU, cV, J, eJ, eK, eL, cW, cX, eM int32
	var cY, cZ, aK, eN, c0, c1, c2, p, eO, c3, c4, c5, eP, eQ, eR, am int32
	var q, K, eS, eT, c6, c7, c8, eU, aL, an, L, eV, eW, c9, da, ao int32
	var eX, eY, ap, eZ, aM, e0, db, dc, dd, r, e1, aN, de, df, N, e2 int32
	var e3, dg, dh, s, di, e4, e5, dj, e6, dk, e7, e8, e9, dl, fa, dm int32
	var dn, do, dp, aO, fb, dq, aP, aq, dr, ds, dt, du, aQ, fc, dv, aR int32
	var dw, dx, fd, aS, fe, dy, aT, dz, dA, dB, dC int32
	var ff, fg, dD int64
	_ = eJ
	dE = m.G0
	h = dE - 16
	m.G0 = h
	Fn5162(m, h, l1)
	a = m.M
	if l2 == 0 {
		goto aj
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if dF == 0 {
		goto ak
	}
aj:
	ff = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
b:
	m.G0 = h + 16
	return
ak:
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	if dG == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965695
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
		goto b
	}
	f = Fn1927(m)
	a = m.M
	if f == 0 {
		goto C
	}
	ar = 17256016
	aU = 16783275
al:
	t = Fn4886(m, l1, ar, 0)
	a = m.M
	if t != 0 {
		goto am
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		u = aV
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX == 0 {
		goto D
	}
	u = aV
d:
	d = u
an:
	if d != 0 {
		goto ao
	}
	a5 = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = dI + 88
	O = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	if O == a5 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	if a8 != 0 {
		goto l
	}
	Fn2323(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ao:
	dJ = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	if Q == dJ {
		goto ap
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53]))) = dL + -1
	Fn2386(m, Q)
	a = m.M
	g = Q
aq:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+3836)))
	bd = bc + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	as = g + -8
	*(*int32)(unsafe.Add(a, uint32(be))) = as
	bf = g + -4
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = be | dM&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ba
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ba
	bg = bb + 3824
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dN + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = as
	b = g
ar:
	if b != 0 {
		goto as
	}
	bh = 0
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = dO + 88
	R = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	if R == bh {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		goto m
	}
	Fn2323(m, R)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto E
	}
	Fn2323(m, d)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
C:
	u = 0
	goto d
at:
	d = f
	goto an
au:
	a3 = ar + 36
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		ar = a3
		aU = a4
		goto al
	}
	goto at
D:
	Fn2323(m, f)
	a = m.M
	goto C
am:
	dH = Fn2031(m, f, aU, t)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto F
	}
	Fn2323(m, t)
	a = m.M
F:
	if -1 < dH {
		goto au
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		u = a0
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		u = a0
		goto d
	}
	goto D
as:
	dP = Fn2031(m, b, 16881181, d)
	a = m.M
	if -1 < dP {
		goto av
	}
	bn = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = dQ + 88
	S = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	if S == bn {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto n
	}
	Fn2323(m, S)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto G
	}
	Fn2323(m, d)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu != 0 {
		goto H
	}
	Fn2323(m, b)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ap:
	a9 = Fn4588(m, 19611248)
	a = m.M
	if a9 != 0 {
		g = a9
		goto aq
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto ar
av:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto I
	}
	Fn2323(m, d)
	a = m.M
I:
	v = 0
	dR = m.G0
	e = dR - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19048400
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19064202
	bx = Fn1692(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bx
	if bx == v {
		c = v
		goto J
	}
	by = Fn5097(m, e+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA
	if bA != 0 {
		goto K
	}
	Fn2323(m, at)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bB == 0 {
		c = by
		goto J
	}
	Fn2582(m, bB)
	a = m.M
	c = by
J:
	m.G0 = e + 48
	if c != 0 {
		goto aw
	}
	bC = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = dS + 88
	T = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	if T == bC {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		goto c
	}
	Fn2323(m, T)
	a = m.M
c:
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	if bN != 0 {
		goto L
	}
	Fn2323(m, b)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16779569
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ax:
	dV = 16781528
	dW = m.G0
	V = dW - 16
	m.G0 = V
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if dX == 0 {
		goto ay
	}
	au = Fn5823(m, dV, V+12)
	a = m.M
	if au != 0 {
		goto az
	}
	w = 0
e:
	m.G0 = V + 16
	if w == 0 {
		goto a
	}
	x = Fn1784(m, 0)
	a = m.M
	if x != 0 {
		goto aA
	}
	bV = 0
aB:
	if bV == 0 {
		goto a
	}
	d1 = 16870736
	d2 = m.G0
	W = d2 - 16
	m.G0 = W
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if d3 == 0 {
		goto aC
	}
	aw = Fn5823(m, d1, W+12)
	a = m.M
	if aw != 0 {
		goto aD
	}
	y = 0
f:
	m.G0 = W + 16
	if y == 0 {
		goto a
	}
	d6 = 16870736
	d7 = m.G0
	X = d7 - 16
	m.G0 = X
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if d8 == 0 {
		goto aE
	}
	ay = Fn5823(m, d6, X+12)
	a = m.M
	if ay != 0 {
		goto aF
	}
	z = 0
g:
	m.G0 = X + 16
	if z == 0 {
		goto a
	}
	eb = 17038680
	ec = m.G0
	Y = ec - 16
	m.G0 = Y
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ed == 0 {
		goto aG
	}
	aA = Fn5823(m, eb, Y+12)
	a = m.M
	if aA != 0 {
		goto aH
	}
	A = 0
h:
	m.G0 = Y + 16
	if A == 0 {
		goto a
	}
	eg = 17000552
	eh = m.G0
	Z = eh - 16
	m.G0 = Z
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ei == 0 {
		goto aI
	}
	aC = Fn5823(m, eg, Z+12)
	a = m.M
	if aC != 0 {
		goto aJ
	}
	B = 0
i:
	m.G0 = Z + 16
	if B == 0 {
		goto a
	}
	el = 16938716
	em = m.G0
	aa = em - 16
	m.G0 = aa
	en = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if en == 0 {
		goto aK
	}
	aE = Fn5823(m, el, aa+12)
	a = m.M
	if aE != 0 {
		goto aL
	}
	C = 0
j:
	m.G0 = aa + 16
	if C == 0 {
		goto a
	}
	eq = m.G0
	cl = eq - 16
	m.G0 = cl
	cm = 19619644
	cn = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = cn + 1
aM:
	er = Fn2031(m, b, 16947299, cm)
	a = m.M
	co = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = cp
	if cp != 0 {
		goto M
	}
	Fn2323(m, cm)
	a = m.M
M:
	m.G0 = cl + 16
	if base.B2i32(er == 0) == 0 {
		goto a
	}
	D = Fn1784(m, 3)
	a = m.M
	if D != 0 {
		goto aN
	}
	cs = 0
aO:
	if cs == 0 {
		goto a
	}
	E = Fn1784(m, 15)
	a = m.M
	if E != 0 {
		goto aP
	}
	cv = 0
aQ:
	if cv == 0 {
		goto a
	}
	eu = m.G0
	cw = eu - 16
	m.G0 = cw
	cx = 19619644
	cy = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cy {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = cy + 1
aR:
	ev = Fn2031(m, b, 16957654, cx)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = cA
	if cA != 0 {
		goto N
	}
	Fn2323(m, cx)
	a = m.M
N:
	m.G0 = cw + 16
	if base.B2i32(ev == 0) == 0 {
		goto a
	}
	cB = 19619644
	cC = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = cC + 1
aS:
	ew = Fn2031(m, b, 16945029, cB)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = cE
	if cE != 0 {
		goto O
	}
	Fn2323(m, cB)
	a = m.M
O:
	if base.B2i32(ew == 0) == 0 {
		goto a
	}
	cF = 16967363
	ex = m.G0
	ab = ex - 16
	m.G0 = ab
	cG = Fn9306(m, 16967367)
	a = m.M
	if cG == 0 {
		goto P
	}
	ac = Fn5823(m, cG, ab+12)
	a = m.M
	if ac == 0 {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	F = Fn3305(m, ac, ey)
	a = m.M
	if F != 0 {
		goto aT
	}
	Fn4479(m)
	a = m.M
	Fn2578(m, ac)
	a = m.M
P:
	ez = Fn2031(m, b, cF, 19619644)
	a = m.M
	ad = ez
o:
	m.G0 = ab + 16
	if base.B2i32(ad == 0) == 0 {
		goto a
	}
	cJ = 16970772
	eA = m.G0
	ae = eA - 16
	m.G0 = ae
	cK = Fn9306(m, 16970776)
	a = m.M
	if cK == 0 {
		goto Q
	}
	af = Fn5823(m, cK, ae+12)
	a = m.M
	if af == 0 {
		goto Q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	G = Fn3305(m, af, eB)
	a = m.M
	if G != 0 {
		goto aU
	}
	Fn4479(m)
	a = m.M
	Fn2578(m, af)
	a = m.M
Q:
	eC = Fn2031(m, b, cJ, 19619644)
	a = m.M
	ag = eC
p:
	m.G0 = ae + 16
	if base.B2i32(ag == 0) == 0 {
		goto a
	}
	cN = 16971327
	eD = m.G0
	ah = eD - 16
	m.G0 = ah
	cO = Fn9306(m, 16971331)
	a = m.M
	if cO == 0 {
		goto R
	}
	ai = Fn5823(m, cO, ah+12)
	a = m.M
	if ai == 0 {
		goto R
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	H = Fn3305(m, ai, eE)
	a = m.M
	if H != 0 {
		goto aV
	}
	Fn4479(m)
	a = m.M
	Fn2578(m, ai)
	a = m.M
R:
	eF = Fn2031(m, b, cN, 19619644)
	a = m.M
	aj = eF
q:
	m.G0 = ah + 16
	if base.B2i32(aj == 0) == 0 {
		goto a
	}
	cR = 16943423
	eG = m.G0
	ak = eG - 16
	m.G0 = ak
	cS = 16943427
	cT = Fn9306(m, cS)
	a = m.M
	if cT == 0 {
		goto S
	}
	al = Fn5823(m, cT, ak+12)
	a = m.M
	if al == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	I = Fn3305(m, al, eH)
	a = m.M
	if I != 0 {
		goto aW
	}
	Fn4479(m)
	a = m.M
	Fn2578(m, al)
	a = m.M
S:
	eI = Fn2031(m, b, cR, 19619644)
	a = m.M
	J = eI
r:
	if J != 0 {
		goto aX
	}
	eJ = Fn9310(m, cS)
	a = m.M
aX:
	m.G0 = ak + 16
	if base.B2i32(J == 0) == 0 {
		goto a
	}
	eK = Fn2031(m, b, 16903133, 19619644)
	a = m.M
	if eK != 0 {
		goto a
	}
	eL = Fn2031(m, b, 16779183, 19619644)
	a = m.M
	if eL != 0 {
		goto a
	}
	cW = 19619644
	cX = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = cX + 1
aY:
	eM = Fn2031(m, b, 16840345, cW)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, _consts[54])) = cZ
	if cZ != 0 {
		goto T
	}
	Fn2323(m, cW)
	a = m.M
T:
	if base.B2i32(eM == 0) == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[125]))
	if aK == 0 {
		goto U
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eN == 0 {
		goto U
	}
	c0 = Fn3305(m, aK, -1)
	a = m.M
	if c0 != 0 {
		p = c0
		goto s
	}
	c5 = 0
aZ:
	if c5 == 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1+212)))
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[126]))
	if eR == eQ {
		goto a0
	}
	am = 19925792
a1:
	q = 0
	K = Fn2236(m, am, q, q, q)
	a = m.M
	if K == q {
		ao = q
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(am)))
	eT = Fn2031(m, b, eS, K)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto V
	}
	Fn2323(m, K)
	a = m.M
V:
	if eT <= -1 {
		ao = q
		goto t
	}
	c8 = am + 16
	eU = *(*int32)(unsafe.Add(a, uint32(c8)))
	if eU != 0 {
		am = c8
		goto a1
	}
a0:
	if eP != 0 {
		goto a2
	}
	aL = 19926000
a3:
	an = 0
	L = Fn2236(m, aL, an, an, an)
	a = m.M
	if L == an {
		ao = 0
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	eW = Fn2031(m, b, eV, L)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c9 {
		goto W
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	if da != 0 {
		goto W
	}
	Fn2323(m, L)
	a = m.M
W:
	ao = int32(uint32(eW^-1) >> 31)
t:
	if ao == 0 {
		goto a
	}
	eX = 17038680
	eY = m.G0
	ap = eY - 16
	m.G0 = ap
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if eZ == 0 {
		goto a4
	}
	aM = Fn5823(m, eX, ap+12)
	a = m.M
	if aM != 0 {
		goto a5
	}
	N = 0
k:
	m.G0 = ap + 16
	if N == 0 {
		goto a
	}
	e2 = Fn2031(m, b, 16881358, 19619644)
	a = m.M
	if e2 < 0 {
		goto a
	}
	e3 = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+56)))
	if dh == e3 {
		goto a6
	}
	s = dh
a7:
	di = int32(*(*int8)(unsafe.Add(a, uint32(s+38))))
	if 2 < di {
		goto a8
	}
	if di == 1 {
		goto X
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s+28)))
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	dj = e5 & -2
	e6 = *(*int32)(unsafe.Add(a, uint32(dj+120)))
	if uint32(dj+e6<<1+128) <= uint32(e4) {
		goto X
	}
a8:
	dk = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if dk != 0 {
		s = dk
		goto a7
	}
a6:
	e7 = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+3844)))
	dl = e8
a9:
	fa = Fn2031(m, b, 16941341, dl)
	a = m.M
	if -1 < fa {
		goto ba
	}
a:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto Y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto Y
	}
	Fn2323(m, c)
	a = m.M
Y:
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < do {
		goto Z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	if dp != 0 {
		goto Z
	}
	Fn2323(m, b)
	a = m.M
Z:
	aO = 0
	fb = m.G0
	dq = 16
	aP = fb - dq
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aO
	Fn4472(m, 16874765, aO, aO)
	a = m.M
	m.G0 = aP + dq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16815782
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aw:
	dT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dT == 19578504 {
		goto ax
	}
	bG = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = dU + 88
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	if U == bG {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto u
	}
	Fn2323(m, U)
	a = m.M
u:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
ba:
	aq = Fn4013(m, c, b, b)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto aa
	}
	Fn2323(m, c)
	a = m.M
aa:
	if aq != 0 {
		goto bb
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = du
	if du != 0 {
		goto ab
	}
	Fn2323(m, b)
	a = m.M
ab:
	aQ = 0
	fc = m.G0
	dv = 16
	aR = fc - dv
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aQ
	Fn4472(m, 16874807, aQ, aQ)
	a = m.M
	m.G0 = aR + dv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16875122
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
v:
	dZ = Fn2031(m, b, 16898062, i)
	a = m.M
	av = base.B2i32(dZ == 0)
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		w = av
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		w = av
		goto e
	}
	Fn2323(m, i)
	a = m.M
	w = av
	goto e
ay:
	bP = 19619644
	bQ = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < bQ {
		i = bP
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = bQ + 1
	i = bP
	goto v
az:
	dY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bO = Fn3305(m, au, dY)
	a = m.M
	Fn2578(m, au)
	a = m.M
	if bO != 0 {
		i = bO
		goto v
	}
	w = 0
	goto e
aA:
	d0 = Fn2031(m, b, 16966500, x)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto ac
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto ac
	}
	Fn2323(m, x)
	a = m.M
ac:
	bV = base.B2i32(d0 == 0)
	goto aB
w:
	d5 = Fn2031(m, b, 16945133, j)
	a = m.M
	ax = base.B2i32(d5 == 0)
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		y = ax
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		y = ax
		goto f
	}
	Fn2323(m, j)
	a = m.M
	y = ax
	goto f
aC:
	bX = 19619644
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < bY {
		j = bX
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = bY + 1
	j = bX
	goto w
aD:
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bW = Fn3305(m, aw, d4)
	a = m.M
	Fn2578(m, aw)
	a = m.M
	if bW != 0 {
		j = bW
		goto w
	}
	y = 0
	goto f
x:
	ea = Fn2031(m, b, 16945094, k)
	a = m.M
	az = base.B2i32(ea == 0)
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		z = az
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		z = az
		goto g
	}
	Fn2323(m, k)
	a = m.M
	z = az
	goto g
aE:
	b2 = 19619644
	b3 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < b3 {
		k = b2
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = b3 + 1
	k = b2
	goto x
aF:
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b1 = Fn3305(m, ay, d9)
	a = m.M
	Fn2578(m, ay)
	a = m.M
	if b1 != 0 {
		k = b1
		goto x
	}
	z = 0
	goto g
y:
	ef = Fn2031(m, b, 16967400, l)
	a = m.M
	aB = base.B2i32(ef == 0)
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		A = aB
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		A = aB
		goto h
	}
	Fn2323(m, l)
	a = m.M
	A = aB
	goto h
aG:
	b7 = 19619644
	b8 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < b8 {
		l = b7
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = b8 + 1
	l = b7
	goto y
aH:
	ee = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	b6 = Fn3305(m, aA, ee)
	a = m.M
	Fn2578(m, aA)
	a = m.M
	if b6 != 0 {
		l = b6
		goto y
	}
	A = 0
	goto h
z:
	ek = Fn2031(m, b, 16967380, n)
	a = m.M
	aD = base.B2i32(ek == 0)
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		B = aD
		goto i
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		B = aD
		goto i
	}
	Fn2323(m, n)
	a = m.M
	B = aD
	goto i
aI:
	cc = 19619644
	cd = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < cd {
		n = cc
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = cd + 1
	n = cc
	goto z
aJ:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cb = Fn3305(m, aC, ej)
	a = m.M
	Fn2578(m, aC)
	a = m.M
	if cb != 0 {
		n = cb
		goto z
	}
	B = 0
	goto i
A:
	ep = Fn2031(m, b, 16957590, o)
	a = m.M
	aF = base.B2i32(ep == 0)
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		C = aF
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	if ck != 0 {
		C = aF
		goto j
	}
	Fn2323(m, o)
	a = m.M
	C = aF
	goto j
aK:
	ch = 19619644
	ci = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < ci {
		o = ch
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = ci + 1
	o = ch
	goto A
aL:
	eo = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cg = Fn3305(m, aE, eo)
	a = m.M
	Fn2578(m, aE)
	a = m.M
	if cg != 0 {
		o = cg
		goto A
	}
	C = 0
	goto j
aN:
	es = Fn2031(m, b, 16957477, D)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto ad
	}
	Fn2323(m, D)
	a = m.M
ad:
	cs = base.B2i32(es == 0)
	goto aO
aP:
	et = Fn2031(m, b, 16957442, E)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto ae
	}
	Fn2323(m, E)
	a = m.M
ae:
	cv = base.B2i32(et == 0)
	goto aQ
aT:
	Fn2578(m, ac)
	a = m.M
	aG = Fn2031(m, b, cF, F)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cH {
		ad = aG
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cI
	if cI != 0 {
		ad = aG
		goto o
	}
	Fn2323(m, F)
	a = m.M
	ad = aG
	goto o
aU:
	Fn2578(m, af)
	a = m.M
	aH = Fn2031(m, b, cJ, G)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		ag = aH
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		ag = aH
		goto p
	}
	Fn2323(m, G)
	a = m.M
	ag = aH
	goto p
aV:
	Fn2578(m, ai)
	a = m.M
	aI = Fn2031(m, b, cN, H)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		aj = aI
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		aj = aI
		goto q
	}
	Fn2323(m, H)
	a = m.M
	aj = aI
	goto q
aW:
	Fn2578(m, al)
	a = m.M
	aJ = Fn2031(m, b, cR, I)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		J = aJ
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		J = aJ
		goto r
	}
	Fn2323(m, I)
	a = m.M
	J = aJ
	goto r
s:
	eO = Fn2031(m, b, 16874754, p)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto af
	}
	Fn2323(m, p)
	a = m.M
af:
	c5 = base.B2i32(eO == 0)
	goto aZ
U:
	c1 = 19619644
	c2 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < c2 {
		p = c1
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c2 + 1
	p = c1
	goto s
a2:
	aL = 19925984
	goto a3
B:
	e1 = Fn2031(m, b, 16973661, r)
	a = m.M
	aN = base.B2i32(e1 == 0)
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		N = aN
		goto k
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		N = aN
		goto k
	}
	Fn2323(m, r)
	a = m.M
	N = aN
	goto k
a4:
	dc = 19619644
	dd = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < dd {
		r = dc
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = dd + 1
	r = dc
	goto B
a5:
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	db = Fn3305(m, aM, e0)
	a = m.M
	Fn2578(m, aM)
	a = m.M
	if db != 0 {
		r = db
		goto B
	}
	N = 0
	goto k
X:
	e9 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	dl = e9
	goto a9
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto ag
	}
	Fn2323(m, aq)
	a = m.M
ag:
	fd = Fn4888(m, l1, d)
	a = m.M
	if -1 < fd {
		goto bc
	}
	aS = 0
	fe = m.G0
	dy = 16
	aT = fe - dy
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aS
	Fn4472(m, 16805243, aS, aS)
	a = m.M
	m.G0 = aT + dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dz {
		goto ah
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	if dA != 0 {
		goto ah
	}
	Fn2323(m, b)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16805213
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC
	if dC != 0 {
		goto ai
	}
	Fn2323(m, b)
	a = m.M
ai:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto b
}
func Fn8715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, aS, t, E, v, f, F, q, e, aT, aU, aV, w, x, n, G int32
	var aW, H, aX, I, aY, J, aZ, K, a0, L, a1, N, a2, O, a3, o int32
	var P, u, y, p, a4, Q, a5, R, S, a6, T, U, a7, V, W, a8 int32
	var a9, ba, X, bb, bc, bd, be, Y, bf, bg, r, bh, z, Z, bi, aa int32
	var s, bj, ab, ac, bk, ad, bl, ae, bm, bn, bo, bp, af, bq, br, ag int32
	var ah, A, bs, ai, bt, j, b, aj, ak, al, bu, bv, am, bw, bx, an int32
	var ao, by, bz, bA, bB, ap, aq, ar, g, bC, bD, bE, bF, bG, bH, as int32
	var bI, bJ, bK, at, B, bL, au, bM, bN, k, c, av, aw, ax, bO, bP int32
	var ay, bQ, bR, az, aA, bS, bT, bU, bV, aB, aC, aD, h, bW, bX, bY int32
	var bZ, b0, b1, aE, b2, b3, b4, aF, b5, aG, C, b6, aH, b7, b8, l int32
	var d, aI, aJ, aK, b9, ca, aL, cb, cc, aM, aN, cd, ce, cf, cg, aO int32
	var aP, aQ, i, ch, ci, cj, ck, cl, cm, aR, cn, co, cp int32
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(D) < 259 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = D
	f = aS
j:
	if f == 0 {
		r = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = F + f
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e != aT {
		r = f
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if e != aU {
		r = f
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if e != aV {
		r = f
		goto b
	}
	w = F
	x = 2
k:
	n = w + f
	G = n + 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if e != aW {
		o = G
		goto a
	}
	H = n + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if e != aX {
		o = H
		goto a
	}
	I = n + 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e != aY {
		o = I
		goto a
	}
	J = n + 6
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e != aZ {
		o = J
		goto a
	}
	K = n + 7
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if e != a0 {
		o = K
		goto a
	}
	L = n + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if e != a1 {
		o = L
		goto a
	}
	N = n + 9
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if e != a2 {
		o = N
		goto a
	}
	O = w + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+10))))
	if e != a3 {
		goto l
	}
	if uint32(x) < 250 {
		w = O
		x = x + 8
		goto k
	}
l:
	o = O + f + 2
a:
	P = o - (q + 258) + 258
	if uint32(P) < uint32(v) {
		goto m
	}
	u = v
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if uint32(u) < 3 {
		z = y
		Z = f
		goto d
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = y + p
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(a4+y))) = uint8(p)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = Q + p
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+a5))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = S + p
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	T = u + -3
	*(*uint8)(unsafe.Add(a, uint32(S+a6))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = R
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(T&255)+uint32(_consts[129]))))
	V = 2
	W = l0 + 1176 + a7<<(uint(V)%32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	a9 = a8 + p
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	X = l0 + 2440 + ba<<(uint(V)%32)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bc = bb + p
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bd - U
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Y = U + be
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if bf != bg {
		goto c
	}
	ag = Y
o:
	ah = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if A < ah {
		ai = ah
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = bs + A
p:
	Fn8732(m, l0, ai, ag-A, 0)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bt
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if aj != 16 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + al
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(ak+bu))) = uint8(bv)
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + al
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bw))) = uint8(bx)
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = uint16(an)
	ap = an
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ap
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aq) < uint32(ar) {
		goto t
	}
	g = ar
u:
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bC, bD, g)
v:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE + g
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF + g
	bG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bG + g
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bH - g
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as - g
	if as != g {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if bK != 0 {
		goto c
	}
	return 0
w:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = at
	if l1 != 4 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if B < 0 {
		au = at
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = bL + B
y:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8732(m, l0, au, bM-B, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bN
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if av != 16 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + ax
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+bO))) = uint8(bP)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bQ))) = uint8(bR)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = uint16(az)
	aB = az
A:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = aB
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aC) < uint32(aD) {
		goto C
	}
	h = aD
D:
	if h == 0 {
		goto f
	}
	if h == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, bW, bX, h)
E:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bY + h
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ + h
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b0 + h
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b1 - h
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE - h
	if aE != h {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b4 != 0 {
		goto F
	}
	aF = 2
G:
	return aF
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bi+Z))))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = z + s
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+z))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = ac + s
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(ac+bk))) = uint8(ab)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = ad + s
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(ad+bl))) = uint8(aa)
	ae = l0 + 148 + aa<<2
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bn = bm + s
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bo + -1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	af = bp + s
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if bq != br {
		goto c
	}
	ag = af
	goto o
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	z = bh
	Z = r
	goto d
i:
	Fn8710(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto H
	}
	if !(259 <= uint32(t)) {
		return 0
	}
H:
	if t == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(t) < 3 {
		r = E
		goto b
	}
	v = t
	f = E
	goto j
m:
	u = P
	goto n
q:
	if aj < 8 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+by))) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	ap = bB + -8
	goto r
t:
	g = aq
	goto u
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if b5 == 0 {
		goto g
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if C < aG {
		aH = aG
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = b6 + C
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8732(m, l0, aH, b7-C, 0)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b8
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	if aI != 16 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ + aK
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+b9))) = uint8(ca)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cb))) = uint8(cc)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = uint16(aM)
	aO = aM
K:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))) = aO
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aP) < uint32(aQ) {
		goto M
	}
	i = aQ
N:
	if i == 0 {
		goto h
	}
	if i == 0 {
		goto O
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ch, ci, i)
O:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cj + i
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ck + i
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cl + i
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cm - i
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR - i
	if aR != i {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
h:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	if cp != 0 {
		goto g
	}
	return 0
z:
	if av < 8 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+bS))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	aB = bV + -8
	goto A
C:
	h = aC
	goto D
F:
	aF = 3
	goto G
g:
	return 1
J:
	if aI < 8 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cd))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	aO = cg + -8
	goto K
M:
	i = aP
	goto N
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, n, J, K, L, o, b, p, q, r, d, N, O, e, j, P int32
	var aT, k, Q, aU, R, S, s, T, U, aV, V, aW, aX, W, aY, t int32
	var X, c, aZ, Y, Z, aa, u, ab, ac, a0, ad, a1, a2, ae, a3, v int32
	var l, af, a4, ag, w, x, ah, ai, a5, aj, a6, a7, ak, y, f, z int32
	var al, am, an, a8, ao, a9, ba, ap, bb, bc, aq, ar, A, B, as, at int32
	var bd, au, be, bf, av, C, g, D, aw, ax, ay, bg, az, bh, bi, aA int32
	var bj, bk, aB, E, F, aC, aD, bl, aE, bm, bn, aF, G, h, H, aG int32
	var aH, aI, bo, aJ, bp, bq, aK, br, bs, i, bt, aL, aM, aN, aO, aP int32
	var aQ, aR, aS int32
	_ = bt
	I = 0
	if l2 < I {
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if n != 0 {
		goto d
	}
	J = 3
e:
	if n != 0 {
		goto f
	}
	K = 138
g:
	L = l0 + 2684
	o = I
	b = n
	p = J
	q = K
	r = -1
	d = 0
h:
	N = 1
	O = o + N
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1+O<<2)+2)))
	j = d + N
	if q <= j {
		goto b
	}
	if b != e {
		goto b
	}
	aP = p
	aQ = q
	aR = r
	aS = j
i:
	if o != l2 {
		o = O
		b = e
		p = aP
		q = aQ
		r = aR
		d = aS
		goto h
	}
c:
	return
d:
	J = 4
	goto e
f:
	K = 7
	goto g
b:
	if p <= j {
		goto j
	}
	P = L + b<<2
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	k = aT
	Q = j
k:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	S = int32(int64(aU) | int64(R<<(uint(k)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(S)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if k <= 16-s {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + U
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(T+aV))) = uint8(S)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + U
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(V+aW))) = uint8(aX)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	aY = int32(uint32(R) >> (uint(16-W) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(aY)
	t = s + W + -16
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = t
	X = Q + -1
	if X != 0 {
		k = t
		Q = X
		goto k
	}
n:
	if e != 0 {
		goto o
	}
	aN = 3
	aO = 138
p:
	aP = aN
	aQ = aO
	aR = b
	aS = 0
	goto i
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if b == 0 {
		goto q
	}
	if b != r {
		goto r
	}
	l = c
	af = j
s:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	w = int32(int64(a4) | int64(ag<<(uint(l)%32)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if l <= 16-x {
		goto t
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(w)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ah+a5))) = uint8(w)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + ai
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(aj+a6))) = uint8(a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	y = int32(uint32(ag) >> (uint(16-ak) % 32))
	f = x + ak + -16
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = f
	z = af + 65533
	if f < 15 {
		goto v
	}
	al = int32(int64(y) | int64(z<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + an
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+a8))) = uint8(al)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + an
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+a9))) = uint8(ba)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	bb = int32(uint32(z&65535) >> (uint(16-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(bb)
	i = ap + -14
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = i
	goto n
l:
	t = k + s
	goto m
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	if 9 < d {
		goto w
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	A = int32(int64(aq) | int64(ar<<(uint(c)%32)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if c <= 16-B {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(A)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+bd))) = uint8(A)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(au+be))) = uint8(bf)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	C = int32(uint32(ar) >> (uint(16-av) % 32))
	g = B + av + -16
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = g
	D = d + 65534
	if g < 14 {
		goto z
	}
	aw = int32(int64(C) | int64(D<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ax+bg))) = uint8(aw)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + ay
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bh))) = uint8(bi)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	bj = int32(uint32(D&65535) >> (uint(16-aA) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(bj)
	i = aA + -13
	goto a
r:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))))
	Y = L + b<<2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aa = int32(int64(aZ) | int64(Z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(aa)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if c <= 16-u {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + ac
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+a0))) = uint8(aa)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+a1))) = uint8(a2)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	a3 = int32(uint32(Z) >> (uint(16-ae) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(a3)
	v = u + ae + -16
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = v
	l = v
	af = d
	goto s
A:
	v = c + u
	goto B
t:
	y = w
	f = l + x
	goto u
v:
	bc = int32(int64(y) | int64(z<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(bc)
	i = f + 2
	goto a
w:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	E = int32(int64(aq) | int64(aB<<(uint(c)%32)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if c <= 16-F {
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(E)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bl))) = uint8(E)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bm))) = uint8(bn)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	G = int32(uint32(aB) >> (uint(16-aF) % 32))
	h = F + aF + -16
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = h
	H = d + 65526
	if h < 10 {
		goto E
	}
	aG = int32(int64(G) | int64(H<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bo))) = uint8(aG)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bp))) = uint8(bq)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	br = int32(uint32(H&65535) >> (uint(16-aK) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(br)
	i = aK + -9
	goto a
x:
	C = A
	g = c + B
	goto y
z:
	bk = int32(int64(C) | int64(D<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(bk)
	i = g + 3
	goto a
C:
	G = E
	h = c + F
	goto D
E:
	bs = int32(int64(G) | int64(H<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = uint16(bs)
	i = h + 7
	goto a
o:
	bt = base.B2i32(b == e)
	if b == e {
		goto F
	}
	aL = 7
G:
	if b == e {
		goto H
	}
	aM = 4
I:
	aN = aM
	aO = aL
	goto p
F:
	aL = 6
	goto G
H:
	aM = 3
	goto I
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, b, N, aF, c, w, x, O, P, y, aG, aH, aI, Q, R, aJ int32
	var aK, aL, S, T, aM, aN, aO, U, V, aP, aQ, aR, W, z, A, X int32
	var Y, B, aS, aT, aU, Z, aa, aV, aW, aX, ab, ac, aY, aZ, a0, ad int32
	var ae, a1, a2, a3, af, C, a4, f, E, ag, F, ah, ai, aj, ak, D int32
	var al, G, am, v, an, a5, g, ao, a6, k, H, ap, I, a7, h, aq int32
	var a8, l int32
	var n, ar, as, at, a9, ba, bb, bc, au, o, p, q, av, aw, ax, d int64
	var i, ay, J, r, az, K, s, t, bd, be, bf, bg, aA, aB, aC, j int64
	var aD, L, u, e, bh, bi, bj, bk int64
	aE = m.G0
	b = aE - 448
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	if 64 < uint32(l2) {
		N = 0
		aF = m.G0
		c = aF - 160
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = 1541459225
		ar = 2270897968188319884
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = ar
		as = 5840696474933916986
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = as
		at = 4354685563809803909
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = at
		*(*int64)(unsafe.Add(a, uint32(c)+92)) = 7640891574408236313
		*(*int64)(unsafe.Add(a, uint32(c)+84)) = ar
		*(*int64)(unsafe.Add(a, uint32(c)+76)) = as
		*(*int64)(unsafe.Add(a, uint32(c)+68)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1795745351
		Fn8827(m, c, c+64, N, N, l2, l1)
		a = m.M
		a9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(c)+72))
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(c)+80))
		*(*int64)(unsafe.Add(a, uint32(c)+144)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(c)+152)) = bc
		base.MemoryCopy(m, b+384, c+128, int32(32))
		Fn8841(m, c+128, 32)
		a = m.M
		au = 64
		Fn8841(m, c, au)
		a = m.M
		Fn8841(m, c+64, au)
		a = m.M
		m.G0 = c + 160
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+384, l1, l2)
		}
	}
	o = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	w = -64
	for {
		x = b + 320 + w
		O = 64
		P = x + O
		y = b + 384 + w
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(y+O))))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		aI = aG ^ aH
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aI)
		Q = 65
		R = x + Q
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+Q))))
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		aL = aJ ^ aK
		*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aL)
		S = 66
		T = x + S
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(y+S))))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		aO = aM ^ aN
		*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aO)
		U = 67
		V = x + U
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(y+U))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		aR = aP ^ aQ
		*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aR)
		W = w + 4
		if W != 0 {
			w = W
			continue
		}
		break
		break
	}
	p = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	z = -64
	for {
		A = b + 256 + z
		X = 64
		Y = A + X
		B = b + 384 + z
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(B+X))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		aU = aS ^ aT
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aU)
		Z = 65
		aa = A + Z
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+Z))))
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aX = aV ^ aW
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aX)
		ab = 66
		ac = A + ab
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(B+ab))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a0 = aY ^ aZ
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a0)
		ad = 67
		ae = A + ad
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B+ad))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a3 = a1 ^ a2
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a3)
		af = z + 4
		if af != 0 {
			z = af
			continue
		}
		break
		break
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 1541459225
	av = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(b+244))) = av
	aw = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(b+236))) = aw
	ax = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(b+228))) = ax
	*(*int64)(unsafe.Add(a, uint32(b+220))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(b+212))) = av
	*(*int64)(unsafe.Add(a, uint32(b+204))) = aw
	*(*int64)(unsafe.Add(a, uint32(b+196))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 1795745351
	if l4 != 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
		E = b + 320
		ay = 0
		for {
			ag = 0
			J = ay + 64
			Fn8817(m, b+128, b+192, ag, ag, i+J&4294967232, E)
			a = m.M
			if base.I64_extend_i32_u(int32(1))<<6 != J {
				E = E + 64
				ay = J
				continue
			}
			break
			break
		}
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
		F = int32(uint32(l4) >> 6)
		ah = F + -1
		ai = 0
		aj = l4 & 63
		ak = base.B2i32(F != ai) & base.B2i32(aj == ai)
		if ak != 0 {
			D = ah
		} else {
			D = F
		}
		al = D << 6
		if D == 0 {
		} else {
			G = l3
			az = 0
			for {
				am = 0
				K = az + 64
				Fn8817(m, b+64, b+192, am, am, 64+K&4294967232, G)
				a = m.M
				if base.I64_extend_i32_u(D)<<6 != K {
					G = G + 64
					az = K
					continue
				}
				break
				break
			}
		}
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		if ak != 0 {
			v = l4 - ah<<6
		} else {
			v = aj
		}
		an = 0
		a5 = m.G0
		g = a5 - 64
		m.G0 = g
		t = 0
		*(*int64)(unsafe.Add(a, uint32(g)+56)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+48)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(g))) = t
		if v == an {
		} else {
			base.MemoryCopy(m, g, l3+al+v-v, v)
		}
		Fn8817(m, b, b+192, 1, an, base.I64_extend_i32_u(al)+64+base.I64_extend_i32_u(v), g)
		a = m.M
		Fn8841(m, g, 64)
		a = m.M
		m.G0 = g + 64
	} else {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
		C = 64
		a4 = m.G0
		f = a4 - C
		m.G0 = f
		*(*int64)(unsafe.Add(a, uint32(f)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+48)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(f))) = d
		base.MemoryCopy(m, f, b+384-C, C)
		Fn8817(m, b+128, b+192, 1, 0, d+base.I64_extend_i32_u(C), f)
		a = m.M
		Fn8841(m, f, 64)
		a = m.M
		m.G0 = f + 64
	}
	ao = 32
	a6 = m.G0
	k = a6 - ao
	m.G0 = k
	bd = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b+200)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b+216)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bg
	base.MemoryCopy(m, b+320, k, ao)
	Fn8841(m, k, 32)
	a = m.M
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 1541459225
	aA = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(b+244))) = aA
	aB = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(b+236))) = aB
	aC = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(b+228))) = aC
	*(*int64)(unsafe.Add(a, uint32(b+220))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(b+212))) = aA
	*(*int64)(unsafe.Add(a, uint32(b+204))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+196))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 1795745351
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	H = b + 256
	aD = 0
	for {
		ap = 0
		L = aD + 64
		Fn8817(m, b+128, b+192, ap, ap, j+L&4294967232, H)
		a = m.M
		if base.I64_extend_i32_u(int32(1))<<6 != L {
			H = H + 64
			aD = L
			continue
		}
		break
		break
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	I = 32
	a7 = m.G0
	h = a7 - 64
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	base.MemoryCopy(m, h, b+352-I, I)
	Fn8817(m, b, b+192, 1, 0, 64+base.I64_extend_i32_u(I), h)
	a = m.M
	Fn8841(m, h, 64)
	a = m.M
	m.G0 = h + 64
	aq = 32
	a8 = m.G0
	l = a8 - aq
	m.G0 = l
	bh = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b+200)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b+216)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bk
	base.MemoryCopy(m, l0, l, aq)
	Fn8841(m, l, 32)
	a = m.M
	m.G0 = l + 32
	m.G0 = b + 448
	return
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var aC, O, f, g, p, q, n, X, aD, a4, a5, a6, B, C, r, j int32
	var e, h, s, k, a, aa, b, v, d, l, u, w, A, i, aE, a7 int32
	var aF, a8, aG, a9, aH, ba, x, aI, aJ, aK, y, H, bb, bc, aL, ab int32
	var aM, ac, L, o, N, J, aN, I, bd, be, bf, Y, Z, aO, aP, bg int32
	var bh, bi, aQ, aR, bj, bk, ad, bl, ae, af, ag, E, F, aS, aT, aU int32
	var aV, z, aW, D, ah, aX, ai, aj, P, aY, aZ, a0, t, G, bm, bn int32
	var bo, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, Q, R, S, T, U, K, V, W, bp, a1, a2, a3 int32
	aC = 0
	O = l0 + 72
	f = l1
	g = 1
	p = aC
	q = aC
a:
	n = f + 2
	X = f + 3
	aD = int32(*(*uint8)(unsafe.Add(c, uint32(X))))
	switch aD + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		f = n
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto v
	default:
	}
	if aD != 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	a6 = int32(*(*uint8)(unsafe.Add(c, uint32(O+a5))))
	switch a6 + -3 {
	case 0:
		U = g
		K = p
		V = q
		W = n
		goto i
	default:
		f = n
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto q
	case 6, 7:
		goto y
	case 8, 14:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 18:
		goto C
	case 19, 21, 26:
		goto h
	}
r:
	f = a3
	g = a1
	p = a
	q = a2
	goto a
i:
	if l2 <= K {
		f = W
		g = U
		p = K
		q = V
		goto a
	}
	bp = 0
	*(*uint8)(unsafe.Add(c, uint32(l3+K<<4+12))) = uint8(bp)
	f = W
	g = U
	p = K
	q = V
	goto a
g:
	f = Q + 4
	g = R
	p = S
	q = T
	goto a
b:
	j = f
	h = B
	k = g
	aa = p
	v = q
	l = n
	w = X
	i = C
	r = j
	e = h
	s = k
	a = aa
	b = v
	d = l
	u = w
	A = i
c:
	switch A {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	default:
	}
	if s != 2 {
		goto k
	}
	E = d
	F = b
d:
	aU = E
	aV = e
	z = F
	aW = 0
M:
	ah = aU
	ai = aV
	P = aW
	D = ah
	aX = ai
	aj = P
s:
	switch aj {
	case 0:
		goto N
	default:
	}
	if a < l2 {
		goto O
	}
P:
	ah = aX
	P = 0
	D = ah
	aj = P
	goto s
h:
	if g != 0 {
		f = n
		goto a
	}
	B = n
	C = 3
	goto b
x:
	if g != 0 {
		f = X
		goto a
	}
	B = X
	C = 1
	goto b
q:
	if g != 0 {
		Q = f
		R = g
		S = p
		T = q
		goto g
	}
	B = n
	C = 2
	goto b
v:
	a4 = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if 253 < uint32(a4) {
		f = n
		goto a
	}
	goto h
Q:
	B = n
	C = 7
	goto b
R:
	B = n
	C = 6
	goto b
B:
	B = n
	C = 5
	goto b
A:
	B = n
	C = 4
	goto b
z:
	B = n
	C = 9
	goto b
y:
	B = n
	C = 8
	goto b
w:
	B = n
	C = 0
	goto b
C:
	switch g + -1 {
	case 0:
		goto R
	case 1:
		goto Q
	default:
		f = n
		goto a
	}
l:
	j = aw
	h = ax
	k = ay
	v = az
	l = aA
	w = aB
	i = 0
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
m:
	j = aq
	h = ar
	k = as
	v = at
	l = au
	w = av
	i = 4
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
n:
	j = ak
	h = al
	k = am
	v = an
	l = ao
	w = ap
	i = 5
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
S:
	j = x
	h = y
	k = H
	l = y
	i = 8
	r = j
	e = h
	s = k
	d = l
	A = i
	goto c
t:
	j = d
	h = o
	k = aS
	l = aT
	w = J
	i = 2
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
T:
	j = d
	h = o
	k = I
	l = o
	w = J
	i = 1
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
k:
	return a
U:
	aU = r
	aV = d
	z = b
	aW = 1
	goto M
o:
	h = ae
	aa = af
	v = ag
	i = 6
	e = h
	a = aa
	b = v
	A = i
	goto c
L:
	switch s + -1 {
	case 0:
		ae = d
		af = a
		ag = b
		goto o
	case 1:
		goto U
	default:
		f = d
		g = s
		p = a
		q = b
		goto a
	}
K:
	if l2 <= a {
		E = e
		F = b
		goto d
	}
	aO = l3 + a<<4
	aP = aO + 12
	bg = int32(*(*uint8)(unsafe.Add(c, uint32(aP))))
	if bg == 0 {
		E = e
		F = b
		goto d
	}
	bh = *(*int32)(unsafe.Add(c, uint32(aO+4)))
	if e == bh {
		goto p
	}
	bi = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if bi != 32 {
		goto p
	}
	aQ = int32(*(*uint8)(unsafe.Add(c, uint32(r+5))))
	switch aQ + -220 {
	case 0, 1, 2, 3:
		ad = 8
		goto u
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		E = e
		F = b
		goto d
	case 35:
		goto V
	default:
	}
	if aQ != 0 {
		E = e
		F = b
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(c, uint32(r+4))))
	if aR == 32 {
		goto p
	}
	bj = int32(*(*uint8)(unsafe.Add(c, uint32(O+aR))))
	ad = bj
u:
	if ad != b {
		E = e
		F = b
		goto d
	}
p:
	bl = 0
	*(*uint8)(unsafe.Add(c, uint32(aP))) = uint8(bl)
	E = e
	F = b
	goto d
W:
	f = y
	g = 0
	p = a
	q = b
	goto a
J:
	o = d + 2
	N = 0
	J = d + 3
	aN = int32(*(*uint8)(unsafe.Add(c, uint32(J))))
	switch aN + -216 {
	case 0, 1, 2, 3:
		aS = N
		aT = d
		goto t
	case 4, 5, 6, 7:
		f = o
		g = N
		p = a
		q = b
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		Y = N
		Z = d
		goto j
	case 39:
		goto X
	default:
	}
	if aN != 0 {
		Y = N
		Z = d
		goto j
	}
	I = 0
	bd = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	be = int32(*(*uint8)(unsafe.Add(c, uint32(O+bd))))
	switch be + -3 {
	case 0:
		U = I
		K = a
		V = b
		W = o
		goto i
	default:
		f = o
		g = I
		p = a
		q = b
		goto a
	case 2:
		aw = d
		ax = o
		ay = I
		az = b
		aA = o
		aB = J
		goto l
	case 3:
		goto T
	case 4:
		aS = I
		aT = o
		goto t
	case 8, 14:
		goto k
	case 9:
		aq = d
		ar = o
		as = I
		at = b
		au = o
		av = J
		goto m
	case 10:
		ak = d
		al = o
		am = I
		an = b
		ao = o
		ap = J
		goto n
	case 19, 21, 26:
		Y = I
		Z = o
		goto j
	}
Y:
	if l2 <= a {
		goto Z
	}
	*(*int32)(unsafe.Add(c, uint32(l3+a<<4+8))) = d
Z:
	ae = e
	af = a + 1
	ag = 13
	goto o
e:
	E = d
	F = L
	goto d
I:
	if s == 2 {
		goto aa
	}
	aM = 13
	if l2 <= a {
		L = aM
		goto e
	}
	ac = 4
	*(*int32)(unsafe.Add(c, uint32(l3+a<<(uint(ac)%32)+ac))) = r + ac
	L = aM
	goto e
H:
	if s == 2 {
		goto ab
	}
	aL = 12
	if l2 <= a {
		L = aL
		goto e
	}
	ab = 4
	*(*int32)(unsafe.Add(c, uint32(l3+a<<(uint(ab)%32)+ab))) = r + ab
	L = aL
	goto e
f:
	aI = 1
	aJ = x + 3
	aK = int32(*(*uint8)(unsafe.Add(c, uint32(aJ))))
	if uint32(aK+-216) < 4 {
		Q = x
		R = aI
		S = a
		T = b
		goto g
	}
	y = x + 2
	if aK != 0 {
		f = y
		g = aI
		p = a
		q = b
		goto a
	}
	H = 1
	bb = int32(*(*uint8)(unsafe.Add(c, uint32(y))))
	bc = int32(*(*uint8)(unsafe.Add(c, uint32(O+bb))))
	switch bc + -3 {
	case 0:
		U = H
		K = a
		V = b
		W = y
		goto i
	default:
		f = y
		g = H
		p = a
		q = b
		goto a
	case 2:
		aw = x
		ax = y
		ay = H
		az = b
		aA = y
		aB = u
		goto l
	case 3:
		a1 = H
		a2 = b
		a3 = aJ
		goto r
	case 4:
		Q = x
		R = H
		S = a
		T = b
		goto g
	case 6, 7:
		goto S
	case 8, 14:
		goto k
	case 9:
		aq = x
		ar = y
		as = H
		at = b
		au = y
		av = u
		goto m
	case 10:
		ak = x
		al = y
		am = H
		an = b
		ao = y
		ap = u
		goto n
	case 18:
		goto W
	}
G:
	if a < l2 {
		goto ac
	}
	x = e
	goto f
F:
	if l2 <= a {
		goto ad
	}
	aG = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aG))) = e
	a9 = 1
	*(*uint8)(unsafe.Add(c, uint32(aG+12))) = uint8(a9)
ad:
	x = r + 4
	goto f
E:
	if a < l2 {
		goto ae
	}
	x = u
	goto f
D:
	if s != 0 {
		f = d
		g = s
		p = a
		q = b
		goto a
	}
	if l2 <= a {
		goto af
	}
	aE = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aE))) = d
	a7 = 1
	*(*uint8)(unsafe.Add(c, uint32(aE+12))) = uint8(a7)
af:
	x = d
	goto f
ae:
	aF = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aF))) = d
	a8 = 1
	*(*uint8)(unsafe.Add(c, uint32(aF+12))) = uint8(a8)
	x = u
	goto f
ac:
	aH = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aH))) = e
	ba = 1
	*(*uint8)(unsafe.Add(c, uint32(aH+12))) = uint8(ba)
	x = e
	goto f
ab:
	if b != 12 {
		L = b
		goto e
	}
	if l2 <= a {
		goto ag
	}
	*(*int32)(unsafe.Add(c, uint32(l3+a<<4+8))) = d
ag:
	ae = e
	af = a + 1
	ag = 12
	goto o
aa:
	if b == 13 {
		goto Y
	}
	L = b
	goto e
j:
	j = d
	h = o
	k = Y
	l = Z
	w = J
	i = 3
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
X:
	bf = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if 253 < uint32(bf) {
		f = o
		g = N
		p = a
		q = b
		goto a
	}
	Y = N
	Z = d
	goto j
V:
	bk = int32(*(*uint8)(unsafe.Add(c, uint32(r+4))))
	if uint32(bk) < 254 {
		E = e
		F = b
		goto d
	}
	ad = 0
	goto u
ah:
	ai = t
	P = 1
	aX = ai
	aj = P
	goto s
ai:
	j = D
	h = t
	k = G
	v = z
	l = t
	i = 7
	r = j
	e = h
	s = k
	b = v
	d = l
	A = i
	goto c
aj:
	j = D
	h = t
	k = G
	v = z
	l = t
	i = 9
	r = j
	e = h
	s = k
	b = v
	d = l
	A = i
	goto c
N:
	aY = 2
	aZ = D + 3
	a0 = int32(*(*uint8)(unsafe.Add(c, uint32(aZ))))
	if uint32(a0+-216) < 4 {
		Q = D
		R = aY
		S = a
		T = z
		goto g
	}
	t = D + 2
	if a0 != 0 {
		f = t
		g = aY
		p = a
		q = z
		goto a
	}
	G = 2
	bm = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	bn = int32(*(*uint8)(unsafe.Add(c, uint32(O+bm))))
	switch bn + -3 {
	case 0:
		U = G
		K = a
		V = z
		W = t
		goto i
	default:
		f = t
		g = G
		p = a
		q = z
		goto a
	case 2:
		aw = D
		ax = t
		ay = G
		az = z
		aA = t
		aB = u
		goto l
	case 3:
		a1 = G
		a2 = z
		a3 = aZ
		goto r
	case 4:
		Q = D
		R = G
		S = a
		T = z
		goto g
	case 6, 7:
		goto ah
	case 8, 14:
		goto aj
	case 9:
		aq = D
		ar = t
		as = G
		at = z
		au = t
		av = u
		goto m
	case 10:
		ak = D
		al = t
		am = G
		an = z
		ao = t
		ap = u
		goto n
	case 18:
		goto ai
	}
O:
	bo = 0
	*(*uint8)(unsafe.Add(c, uint32(l3+a<<4+12))) = uint8(bo)
	goto P
}
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, bl, b, bm, bn, bo, bp, D, bq, br, bs, bt, am, bu, i, bv int32
	var an, E, ao, c, ap, aq, q, bw, w, ar, bx, by, as, bz, F, bA int32
	var bB, G, at, au, bC, av, j, aw, H, bD, k, e, x, I, bE, ax int32
	var bF, bG, ay, bH, az, aA, aB, J, aC, K, L, N, l, aD, bI, aE int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aF, O, aG, aH, aI, P, bR, y int32
	var bS, aJ, Q, aK, aL, aM, R, bT, z, f, bU, aN, S, T, g, aO int32
	var bV, U, aP, V, aQ, d, aR, aS, r, bW, A, aT, bX, bY, aU, bZ int32
	var W, b0, b1, X, aV, b2, b3, aW, b4, b5, b6, aX, b7, n, aY, b8 int32
	var Y, h, aZ, b9, ca, Z, a0, s, a1, a2, t, cb, B, a3, cc, cd int32
	var a4, ce, aa, cf, cg, ab, a5, ch, ac, a6, a7, ci, ad, cj, ck, o int32
	var a8, ae, a9, af, ba, bb, cl, bc, ag, u, bd, cm, cn, p, be, bf int32
	var co, v, cp, ah, bg, bh, cq, ai, bi, cr, cs, aj, bj, ak, ct, cu int32
	var C int32
	var bk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bD, bG, bK, bP, bV, b0, b8, ca, cf, cm, cs, cu
	al = 0
	bl = m.G0
	b = bl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bn&15 == al {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[135]))
	if bp == 19951440 {
		goto p
	}
	D = 19951440
	*(*int32)(unsafe.Add(a, _consts[135])) = D
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = bq
	*(*int32)(unsafe.Add(a, _consts[137])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[138])) = 16777216
	br = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[140])) = br
	*(*int32)(unsafe.Add(a, _consts[141])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[142])) = D
	*(*int32)(unsafe.Add(a, _consts[143])) = D
p:
	bs = *(*int32)(unsafe.Add(a, _consts[144]))
	if bo&2147483647 == bs {
		goto h
	}
	C = 63
b:
	m.G0 = b + 32
	return C
h:
	if l2 == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(bt) <= 999999999) {
		C = 28
		goto b
	}
q:
	Fn9351(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = base.B2i32(i == i)
	if i == i {
		goto t
	}
	an = i
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	if bv == 0 {
		goto s
	}
	k = l0 + 8
	e = bu
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = x & 128
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = x & 15
	if ax != 0 {
		goto v
	}
	K = 0
	L = 0
j:
	N = l1 + 4
w:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == l {
		goto x
	}
	aD = l
y:
	*(*int32)(unsafe.Add(a, uint32(N))) = aD
	if l != l {
		goto w
	}
	if ax == 0 {
		goto k
	}
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
k:
	if bE != 0 {
		goto z
	}
	if -1 < l {
		goto c
	}
z:
	Fn9345(m, N, 1, I^128)
	a = m.M
c:
	bI = 2
	aE = b + 4
	bJ = *(*int32)(unsafe.Add(a, _consts[135]))
	if bJ == 19951440 {
		goto A
	}
	bK = Fn9334(m, 19951440)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL
B:
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(bI)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bM != 1 {
		goto C
	}
	bN = 1
	bO = *(*int32)(unsafe.Add(a, _consts[135]))
	if bO == 19951440 {
		goto D
	}
	bP = Fn9334(m, 19951440)
	a = m.M
D:
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(bN)
C:
	if l2 == 0 {
		goto E
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bQ) {
		P = 28
		goto F
	}
E:
	aF = 0
	O = Fn9566(m, k, e, b, l2, 2)
	a = m.M
	aG = aF - O
	if O&-17 != -27 {
		goto G
	}
	aH = aG
H:
	if O != -73 {
		goto I
	}
	aI = aG
J:
	P = aI
F:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if bR != e {
		z = P
		goto l
	}
	y = P
K:
	if y == 27 {
		goto L
	}
	if y != 0 {
		z = y
		goto l
	}
L:
	if l2 == 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bS) {
		R = 28
		goto N
	}
M:
	aJ = 0
	Q = Fn9566(m, k, e, b, l2, 2)
	a = m.M
	aK = aJ - Q
	if Q&-17 != -27 {
		goto O
	}
	aL = aK
P:
	if Q != -73 {
		goto Q
	}
	aM = aK
R:
	R = aM
N:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT == e {
		y = R
		goto K
	}
	z = R
l:
	if z == 27 {
		goto S
	}
	f = z
T:
	if am == 0 {
		goto U
	}
	if f != 11 {
		S = f
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bU == e {
		goto W
	}
	aN = 0
X:
	S = aN
V:
	T = l0 + 12
Y:
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	if g == g {
		goto Z
	}
	aO = g
aa:
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if g != g {
		goto Y
	}
	if g != -2147483647 {
		v = S
		goto a
	}
	bV = Fn9567(m, T, 1, 0)
	a = m.M
	v = S
a:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cp&15 != 0 {
		goto ab
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah != 0 {
		goto ac
	}
	bg = 10
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	bh = 0
	if ah == bh {
		ai = bh
		goto ae
	}
ab:
	cq = Fn9359(m, l1, 0)
	a = m.M
	ai = cq
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 2 < uint32(bi) {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, _consts[135]))
	if cr == 19951440 {
		goto ag
	}
	cs = Fn9334(m, 19951440)
	a = m.M
ag:
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(bi)
af:
	if ai != 0 {
		goto ah
	}
	aj = v
ai:
	if aj != 11 {
		C = aj
		goto b
	}
	Fn9351(m)
	a = m.M
	bj = 11
	ak = 1
aj:
	if 2 < uint32(ak) {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, _consts[135]))
	if ct == 19951440 {
		goto al
	}
	cu = Fn9334(m, 19951440)
	a = m.M
al:
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(ak)
ak:
	C = bj
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E != 0 {
		goto am
	}
	ao = 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	c = l0 + 32
	if E == 0 {
		goto ao
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 1 {
		goto ap
	}
	aq = ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
ar:
	q = 2
	bw = m.G0
	w = bw - 16
	m.G0 = w
	ar = -100
as:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by != q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	as = ar + 2
	if as != 0 {
		ar = as
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz != q {
		goto d
	}
at:
	F = 0
	bA = Fn9566(m, c, q, F, F, F)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB == q {
		goto at
	}
d:
	m.G0 = w + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto au
	}
	at = 2
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if G != 0 {
		goto ar
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bC != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
ax:
	av = b + 20
ay:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == j {
		goto az
	}
	aw = j
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if j != j {
		goto ay
	}
	H = 2
	if j != H {
		k = av
		e = H
		goto i
	}
	bD = Fn9567(m, c, 1, 0)
	a = m.M
	k = av
	e = H
	goto i
t:
	an = i + 1
	goto u
am:
	ao = E
	goto an
ap:
	aq = 2
	goto aq
au:
	at = G
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(au))) = b + 8
	goto ax
az:
	aw = 0
	goto aA
v:
	bF = *(*int32)(unsafe.Add(a, _consts[135]))
	if bF == 19951440 {
		goto aB
	}
	bG = Fn9334(m, 19951440)
	a = m.M
aB:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[144]))
	if ay&1073741823 != bH {
		goto c
	}
	if x&3 != 1 {
		goto aC
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if az != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az + -1
		goto c
	}
aC:
	if I == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = l1 + 16
aD:
	aA = ay << 1 & (x << 29) >> 31 & 2147483647
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	aC = 19951440
	if J == 19951512 {
		K = aA
		L = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J+-4))) = aB
	K = aA
	L = aC
	goto j
x:
	aD = K
	goto y
G:
	aH = aF
	goto H
I:
	aI = aH
	goto J
O:
	aL = aJ
	goto P
Q:
	aM = aL
	goto R
S:
	f = 0
	goto T
U:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U != 0 {
		goto aE
	}
	aP = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	if U != 0 {
		goto aG
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if V != 0 {
		goto aH
	}
	aQ = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	d = l0 + 32
	if V == 0 {
		goto aJ
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR == 1 {
		goto aK
	}
	aS = aR
aL:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
aM:
	r = 2
	bW = m.G0
	A = bW - 16
	m.G0 = A
	aT = -100
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX != r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY != r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	aU = aT + 2
	if aU != 0 {
		aT = aU
		goto aN
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ != r {
		goto e
	}
aO:
	W = 0
	b0 = Fn9566(m, d, r, W, W, W)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 == r {
		goto aO
	}
e:
	m.G0 = A + 16
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != 0 {
		goto aP
	}
	aV = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if X != 0 {
		goto aM
	}
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b2 != b+8 {
		goto aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b5 != b+8 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == n {
		goto aT
	}
	aY = n
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if n != n {
		goto f
	}
	if n != 2 {
		goto aV
	}
	b8 = Fn9567(m, d, 1, 0)
	a = m.M
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == 0 {
		v = f
		goto a
	}
aW:
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	if h == h {
		goto aX
	}
	aZ = h
aY:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ
	if h != h {
		goto aW
	}
	if h != 1 {
		v = f
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ca = Fn9567(m, b9, 1, 0)
	a = m.M
	v = f
	goto a
W:
	aN = 11
	goto X
Z:
	aO = g + -1
	goto aa
aE:
	aP = U
	goto aF
aG:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z != 0 {
		goto aZ
	}
	a0 = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if Z == 0 {
		goto a1
	}
	s = b + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 1 {
		goto a2
	}
	a2 = a1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
a4:
	t = 2
	cb = m.G0
	B = cb - 16
	m.G0 = B
	a3 = -100
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if cc != t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd != t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	a4 = a3 + 2
	if a4 != 0 {
		a3 = a4
		goto a5
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if ce != t {
		goto g
	}
a6:
	aa = 0
	cf = Fn9566(m, s, t, aa, aa, aa)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if cg == t {
		goto a6
	}
g:
	m.G0 = B + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab != 0 {
		goto a7
	}
	a5 = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	if ab != 0 {
		goto a4
	}
a1:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ch&15 != 0 {
		goto a9
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac != 0 {
		goto ba
	}
	a6 = 10
bb:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	a7 = 0
	if ac == a7 {
		ad = a7
		goto bc
	}
a9:
	ci = Fn9359(m, l1, 0)
	a = m.M
	ad = ci
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cj != 0 {
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ck&8 != 0 {
		goto n
	}
bd:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == o {
		goto be
	}
	a8 = o
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a8
	if o != o {
		goto bd
	}
n:
	if ad != 0 {
		goto bg
	}
	ae = f
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == 0 {
		goto bi
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af < 1 {
		bc = a9
		goto bj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ba == af {
		goto bk
	}
	bb = ba
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = cl
bj:
	ag = bc + 12
bm:
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	if u == u {
		goto bn
	}
	bd = u
bo:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	if u != u {
		goto bm
	}
	cm = Fn9567(m, ag, 1, 0)
	a = m.M
o:
	if ae == 11 {
		goto bp
	}
	bf = ae
bq:
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = bf
	ak = co
	goto aj
aH:
	aQ = V
	goto aI
aK:
	aS = 2
	goto aL
aP:
	aV = X
	goto aQ
aR:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aW == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b4
	goto m
aS:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7
	goto f
aT:
	aY = 0
	goto aU
aX:
	aZ = h + -1
	goto aY
aZ:
	a0 = Z
	goto a0
a2:
	a2 = 2
	goto a3
a7:
	a5 = ab
	goto a8
ba:
	a6 = ac
	goto bb
be:
	a8 = o + 1
	goto bf
bg:
	ae = ad
	goto bh
bi:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cn&8 != 0 {
		goto o
	}
br:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == p {
		goto bs
	}
	be = p
bt:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	if p != p {
		goto br
	}
	goto o
bk:
	bb = af | -2147483648
	goto bl
bn:
	bd = 0
	goto bo
bs:
	be = p + -1
	goto bt
bp:
	bf = 0
	goto bq
ac:
	bg = ah
	goto ad
ah:
	aj = ai
	goto ai
}
