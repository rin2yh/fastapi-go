//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cl, 16915269)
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
	Fn3722(m, l)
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
	Fn4734(m, 16797950, 17037819)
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
	cE = Fn89(m, l0, cB, cC, aQ, O, -5, 16781635, aN)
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
	Fn4116(m, cp, 16915269)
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
	Fn3722(m, n)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cQ, 16915269)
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
	Fn3722(m, o)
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
	Fn4116(m, cT, 16915269)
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
	Fn3722(m, p)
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
	Fn4734(m, 16797950, 17037819)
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
	V = Fn2362(m, 4)
	a = m.M
	if V != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = Fn1132(m, c0)
	a = m.M
c:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ch = ef + -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cX, 16915269)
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
	Fn3722(m, q)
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
	Fn2365(m, r)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	di = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto ao
	}
	dj = Fn4137(m)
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
	Fn2365(m, g)
	a = m.M
	u = l0 + 88
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dw + -1
	if c != 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ah = Fn3603(m, 1, dx)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16916741
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = 16867267
	dZ = m.G0
	I = dZ - 16
	m.G0 = I
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if d0 == b4 {
		goto aC
	}
	d1 = Fn4117(m)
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
	bw = Fn2364(m, r, Z)
	a = m.M
	if bw != 0 {
		t = bw
		bx = Y
		goto aH
	}
	Fn2365(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1132(m, db)
	a = m.M
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto aL
ap:
	Fn2365(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = Fn1132(m, ed)
	a = m.M
	goto c
ao:
	if b != 0 {
		goto aM
	}
	ae = 0
aN:
	if !(uint32(ae) < 4294967284) {
		dk = Fn4137(m)
		a = m.M
		c = 0
		goto g
	}
	af = ae + 12
	h = Fn4698(m, di, af)
	a = m.M
	if h != 0 {
		goto aO
	}
	dl = Fn4137(m)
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
	i = Fn3603(m, dz+1, dA)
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
func Fn294(m *base.Module, l0 int32) int32 {
	a := m.M
	var aQ, aR, t, H, aS, aT, c2, aU, aV, aW, aX, c3, I, c4, aa, c5 int32
	var c6, c7, c8, aY, aZ, a0, a1, a2, c9, da, db, ab, dc, a3, dd, a4 int32
	var ac, a5, a6, u, J, a7, a8, de, a9, ba, bb, bc, df, dg, dh, bd int32
	var b, di, ad, c, v, be, j, d, ae, af, w, bf, x, K, bg, bh int32
	var dj, bi, bj, bk, bl, dk, dl, dm, dn, bm, do, dp, dq, ag, dr, bn int32
	var ds, bo, g, dt, o, du, dv, y, bp, bq, dw, br, dx, dy, p, bs int32
	var dz, dA, bt, bu, dB, dC, dD, dE, dF, dG, f, dH, dI, bv, dJ, bw int32
	var dK, bx, dL, ah, dM, z, L, by, bz, dN, bA, bB, bC, bD, dO, dP int32
	var N, dQ, dR, dS, dT, bE, ai, bF, aj, bG, dU, dV, dW, ak, dX, bH int32
	var dY, bI, bJ, bK, bL, dZ, d0, d1, bM, bN, bO, d2, bP, O, bQ, d3 int32
	var bR, d4, d5, d6, al, d7, bS, d8, bT, am, d9, bU, bV, ea, eb, ec int32
	var bW, ed, bX, bY, an, ee, ef, h, bZ, eg, eh, q, ei, b0, ej, ek int32
	var el, ao, em, b1, en, b2, ap, b3, aq, eo, ar, b4, as, b5, b6, A int32
	var b7, b8, b9, ca, ep, k, B, at, cb, eq, er, es, cc, et, eu, ev int32
	var cd, ew, ex, ey, ce, cf, l, ez, cg, P, ch, eA, eB, ci, eC, eD int32
	var au, Q, R, S, eE, eF, cj, T, eG, eH, av, r, eI, ck, eJ, cl int32
	var eK, cm, eL, eM, cn, eN, eO, co, eP, eQ, aw, C, eR, eS, ax, eT int32
	var ay, s, eU, e, cp, n, cq, U, V, eV, W, eW, eX, eY, eZ, cr int32
	var e0, e1, cs, e2, az, ct, X, cu, cv, e3, e4, cw, cx, e5, cy, aA int32
	var aB, e6, aC, cz, aD, cA, cB, D, cC, cD, cE, e7, E, cF, aE, cG int32
	var cH, cI, e8, cJ, cK, e9, fa, aF, cL, cM, aG, fb, aH, cN, cO, aI int32
	var Y, aJ, fc, cP, cQ, fd, fe, cR, cS, F, ff, fg, fh, fi, fj, fk int32
	var aK, aL, fl, fm, Z, aM, G, fn, cT, fo, cU, fp, cV, aN, aO, cW int32
	var cX, aP, cY, cZ, fq, fr, fs, c0, ft, i, c1, fu int32
	_, _, _, _ = eS, eT, eU, fs
	aQ = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	if aR == 4000 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto P
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 != 0 {
		i = I
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != c5 {
		goto n
	}
	c6 = Fn64(m, l0)
	a = m.M
	if -1 < c6 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = I
a:
	c1 = l0 + 88
	fu = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fu + -1
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, c3, 16915269)
	a = m.M
	goto m
P:
	H = m.G0
	aS = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aT = 8192
	if uint32(aS+aT) < uint32(H) {
		aX = 0
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if c2 != 0 {
		aV = 1
		aW = aS
		goto S
	}
	Fn3722(m, t)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aV = base.B2i32(uint32(H) <= uint32(aU+aT))
	aW = aU
S:
	aX = aV & base.B2i32(uint32(aW+-16384) <= uint32(H))
R:
	m.G0 = H
	if aX == 0 {
		goto m
	}
	goto l
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(c8+aa<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(aY+a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	if a2 != c9 {
		ab = a2
		goto T
	}
	da = Fn64(m, l0)
	a = m.M
	if da < 0 {
		goto U
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = db
T:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dc+ab<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if dd != 11 {
		a4 = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	a4 = a3
V:
	ac = a4
W:
	if ac == 0 {
		goto o
	}
	a5 = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 + 1
	if a6 == 4000 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto X
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c7 != 0 {
		i = I
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	i = I
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto W
q:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dg != 0 {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = Fn2362(m, 4)
	a = m.M
	if bd == 0 {
		goto r
	}
	b = l0 + 60
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if di != 0 {
		goto g
	}
	ad = 0
	c = l0 + 88
	v = l0 + 8
	be = dh
	j = bd
	d = ad
	ae = ad
	af = ad
	w = 1
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	if bf == 4000 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto Z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, df, 16915269)
	a = m.M
	goto q
X:
	J = m.G0
	a7 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a8 = 8192
	if uint32(a7+a8) < uint32(J) {
		bc = 0
		goto aa
	}
	de = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if de != 0 {
		ba = 1
		bb = a7
		goto ab
	}
	Fn3722(m, u)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	ba = base.B2i32(uint32(J) <= uint32(a9+a8))
	bb = a9
ab:
	bc = ba & base.B2i32(uint32(bb+-16384) <= uint32(J))
aa:
	m.G0 = J
	if bc == 0 {
		goto q
	}
	goto p
g:
	c0 = l0 + 88
	ft = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ft + -1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = Fn1132(m, fr)
	a = m.M
	goto g
ac:
	Fn2365(m, j)
	a = m.M
	goto r
t:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if dl == 0 {
		goto ad
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = dm
f:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = C + -1
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = be
	eR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto af
	}
	eS = Fn4137(m)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto u
	}
	if d < 1 {
		goto v
	}
	if uint32(d) < 4 {
		ct = 0
		goto ag
	}
	cp = 0
	n = cp
	cq = cp
ah:
	U = 4
	V = e + U
	eV = *(*int32)(unsafe.Add(a, uint32(V)))
	W = j + n
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eV+n))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	eY = *(*int32)(unsafe.Add(a, uint32(W+U)))
	*(*int32)(unsafe.Add(a, uint32(eX+n+U))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = 8
	e0 = *(*int32)(unsafe.Add(a, uint32(W+cr)))
	*(*int32)(unsafe.Add(a, uint32(eZ+n+cr))) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	cs = 12
	e2 = *(*int32)(unsafe.Add(a, uint32(W+cs)))
	*(*int32)(unsafe.Add(a, uint32(e1+n+cs))) = e2
	az = cq + U
	if d&2147483644 != az {
		n = n + 16
		cq = az
		goto ah
	}
	if d&3 == 0 {
		goto v
	}
	ct = az
ag:
	X = ct << 2
	cu = af & 3
ai:
	cv = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(e+cv)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	*(*int32)(unsafe.Add(a, uint32(e3+X))) = e4
	cw = cu + -1
	if cw != 0 {
		X = X + cv
		cu = cw
		goto ai
	}
v:
	Fn2365(m, j)
	a = m.M
	cx = l0 + 88
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = e5 + cy
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB+cy < aA {
		D = aA
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = aB<<2 + e6 + -4
	cz = aB
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cA+-4) < 3 {
		goto ak
	}
	if cA != 0 {
		D = aD
		goto w
	}
ak:
	cB = cz + -1
	if 0 < cB {
		aC = aC + -4
		cz = cB
		goto aj
	}
	D = aD
w:
	if D == 0 {
		i = aA
		goto a
	}
	cC = 20
	cD = *(*int32)(unsafe.Add(a, uint32(D+cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(D+24)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	if e != 0 {
		goto al
	}
	G = 0
x:
	if G == 0 {
		goto am
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fn == 0 {
		i = G
		goto a
	}
am:
	cT = 0
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if cU == cT {
		cV = cT
		goto an
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = fp
an:
	if cV == 0 {
		i = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dk, 16915269)
	a = m.M
	goto t
Z:
	K = m.G0
	bg = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bh = 8192
	if uint32(bg+bh) < uint32(K) {
		bl = 0
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if dj != 0 {
		bj = 1
		bk = bg
		goto ap
	}
	Fn3722(m, x)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bj = base.B2i32(uint32(K) <= uint32(bi+bh))
	bk = bi
ap:
	bl = bj & base.B2i32(uint32(bk+-16384) <= uint32(K))
ao:
	m.G0 = K
	if bl == 0 {
		goto t
	}
	goto s
u:
	goto ac
y:
	if d != w {
		aP = j
		cY = w
		goto aq
	}
	cX = Fn2364(m, j, w<<3)
	a = m.M
	if cX == 0 {
		goto u
	}
	aP = cX
	cY = w << 1
aq:
	*(*int32)(unsafe.Add(a, uint32(aP+ae))) = cW
	cZ = 1
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	be = fq
	j = aP
	d = d + cZ
	ae = ae + 4
	af = af + cZ
	w = cY
	goto Y
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + -1
	cW = aN
	goto y
ad:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bm != do {
		ag = bm
		goto ar
	}
	dp = Fn64(m, l0)
	a = m.M
	if dp < 0 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dq
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(dr+ag<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ds != 63 {
		bo = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bo = bn
at:
	g = bo
au:
	if g == 0 {
		goto av
	}
	dt = m.G0
	o = dt - 16
	m.G0 = o
	du = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dv = Fn760(m, du, o+8, o+12)
	a = m.M
	if dv != -1 {
		goto aw
	}
	f = 0
e:
	m.G0 = o + 16
	if f == 0 {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if dH != 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = f
	aO = dI
	goto i
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if r != 0 {
		aN = r
		aO = aw
		goto i
	}
	C = aw
	goto f
A:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = co
	aO = eP + -1
	goto i
ay:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + -1
	if f != 0 {
		cW = f
		goto y
	}
	goto ae
av:
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if dM != 0 {
		C = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	if ah == 4000 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto az
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto au
z:
	bv = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bw == bv {
		bx = bv
		goto aA
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = dK
aA:
	if bx == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dL = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = dL
	goto f
aw:
	y = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	if bq < 1 {
		br = y
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bp+bq<<6+2776)))
	br = dw
aB:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn440(m, l0, br, dx, dy, g)
	a = m.M
	if p == 0 {
		f = y
		goto e
	}
	bs = l0 + 20
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	dA = Fn4699(m, dz, p)
	a = m.M
	if -1 < dA {
		goto aC
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		f = y
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		f = y
		goto e
	}
	Fn2144(m, p)
	a = m.M
	f = y
	goto e
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+24)))
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	dG = Fn3506(m, p, 0, dB, dC, dD, dE, dF)
	a = m.M
	f = dG
	goto e
C:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if dP != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != dQ {
		goto D
	}
	dR = Fn64(m, l0)
	a = m.M
	if -1 < dR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	eN = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = eN + -1
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dO, 16915269)
	a = m.M
	goto C
az:
	L = m.G0
	by = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bz = 8192
	if uint32(by+bz) < uint32(L) {
		bD = 0
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if dN != 0 {
		bB = 1
		bC = by
		goto aF
	}
	Fn3722(m, z)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bB = base.B2i32(uint32(L) <= uint32(bA+bz))
	bC = bA
aF:
	bD = bB & base.B2i32(uint32(bC+-16384) <= uint32(L))
aE:
	m.G0 = L
	if bD == 0 {
		goto C
	}
	goto B
D:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(dT+N<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	bF = 12
	aj = *(*int32)(unsafe.Add(a, uint32(bE+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	if bG != dU {
		ak = bG
		goto aG
	}
	dV = Fn64(m, l0)
	a = m.M
	if dV < 0 {
		goto aH
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = dW
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(dX+ak<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dY != 25 {
		bI = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bI = bH
aI:
	bJ = bI
aJ:
	if bJ == 0 {
		goto c
	}
	bK = l0 + 88
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + 1
	if bL == 4000 {
		goto aK
	}
	dZ = Fn4805(m)
	a = m.M
	d0 = Fn3721(m, dZ, 1)
	a = m.M
	if d0 == 0 {
		goto aL
	}
aK:
	Fn95(m, l0)
	a = m.M
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d1 != 0 {
		goto E
	}
	bM = l0 + 8
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn297(m, l0)
	a = m.M
	if bO != 0 {
		O = bO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d2 != 0 {
		goto E
	}
	bP = Fn192(m, l0)
	a = m.M
	if bP != 0 {
		O = bP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bN
E:
	O = 0
F:
	bQ = l0 + 88
	d3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d3 + -1
	if O == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != d4 {
		al = bR
		goto aM
	}
	d5 = Fn64(m, l0)
	a = m.M
	if d5 < 0 {
		goto aN
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = d6
aM:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(d7+al<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if d8 != 22 {
		bT = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	bT = bS
aO:
	am = bT
aP:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d9 != 0 {
		goto c
	}
	bU = l0 + 88
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV + 1
	if bV == 4000 {
		goto aQ
	}
	ea = Fn4805(m)
	a = m.M
	eb = Fn3721(m, ea, 1)
	a = m.M
	if eb == 0 {
		goto aR
	}
aQ:
	Fn95(m, l0)
	a = m.M
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ec != 0 {
		h = 0
		goto j
	}
	bW = l0 + 8
	ed = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = Fn70(m, l0, 54)
	a = m.M
	if bX == 0 {
		goto G
	}
	bY = Fn74(m, l0)
	a = m.M
	if bY == 0 {
		goto G
	}
	an = Fn138(m, l0, bX, bY)
	a = m.M
	if an == 0 {
		goto aS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ee == 0 {
		h = an
		goto j
	}
aS:
	ef = Fn4117(m)
	a = m.M
	if ef == 0 {
		h = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aT:
	h = 0
j:
	bZ = l0 + 88
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg + -1
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	if eh != 0 {
		goto c
	}
	q = Fn294(m, l0)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	if ei != 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ej = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b0 != ej {
		ao = b0
		goto aU
	}
	ek = Fn64(m, l0)
	a = m.M
	if ek < 0 {
		goto aV
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = el
aU:
	em = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(em+ao<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if en != 26 {
		b2 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao + 1
	b2 = b1
aW:
	ap = b2
aX:
	if ap == 0 {
		goto c
	}
	b3 = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq+-1 < b3 {
		A = b3
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq<<2 + eo + -4
	b4 = aq
aY:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	b5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(b5+-4) < 3 {
		goto aZ
	}
	if b5 != 0 {
		A = as
		goto H
	}
aZ:
	b6 = b4 + -1
	if 0 < b6 {
		ar = ar + -4
		b4 = b6
		goto aY
	}
	A = as
H:
	if A == 0 {
		goto b
	}
	b7 = 20
	b8 = *(*int32)(unsafe.Add(a, uint32(A+b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+b7)))
	if h == 0 {
		goto a0
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	k = *(*int32)(unsafe.Add(a, uint32(ep+4)))
	B = *(*int32)(unsafe.Add(a, uint32(k+16)))
	at = B & 32
	switch int32(uint32(B)>>2)&7 + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	if at == 0 {
		goto a3
	}
	if B&64 != 0 {
		goto a4
	}
	cd = 28
a5:
	ew = *(*int32)(unsafe.Add(a, uint32(k+cd)))
	l = ew
d:
	if q != 0 {
		goto a6
	}
	cg = 0
a7:
	P = Fn3502(m, O, l, cg, aj, ai, b8, b9, ca)
	a = m.M
	if am != 0 {
		goto a8
	}
	r = P
I:
	if r == 0 {
		goto a9
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)))
	if eI == 0 {
		co = r
		goto A
	}
a9:
	ck = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if cl == ck {
		cm = ck
		goto ba
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	cm = eK
ba:
	if cm == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	if dS != 0 {
		goto b
	}
	goto D
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	eL = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if eL == 0 {
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	if eM != 0 {
		goto b
	}
	cn = Fn295(m, l0)
	a = m.M
	if cn != 0 {
		co = cn
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = 0
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto aP
G:
	*(*int32)(unsafe.Add(a, uint32(bW))) = ed
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto aX
a0:
	if q != 0 {
		goto bb
	}
	ce = 114
bc:
	if am != 0 {
		goto bd
	}
	cf = -1
be:
	l = cf
	goto d
a2:
	if at == 0 {
		goto bf
	}
	if B&64 != 0 {
		goto bg
	}
	cc = 28
bh:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(k+cc))))
	l = et
	goto d
a1:
	if at == 0 {
		goto bi
	}
	if B&64 != 0 {
		goto bj
	}
	cb = 28
bk:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(k+cb))))
	l = eq
	goto d
bi:
	er = *(*int32)(unsafe.Add(a, uint32(k+28)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	l = es
	goto d
bj:
	cb = 20
	goto bk
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu))))
	l = ev
	goto d
bg:
	cc = 20
	goto bh
a3:
	ex = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	l = ey
	goto d
a4:
	cd = 20
	goto a5
bb:
	ce = -1
	goto bc
bd:
	cf = ce
	goto be
a6:
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = ez
	goto a7
a8:
	if P == 0 {
		r = P
		goto I
	}
	if h == 0 {
		goto bl
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	eA = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	eB = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	au = h + 4
	Q = eB
	R = eA
J:
	S = 0
	eE = *(*int32)(unsafe.Add(a, uint32(au)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cj = Fn3506(m, eE, S, aj, ai+1, Q, R+-1, eF)
	a = m.M
	if cj == S {
		av = S
		goto K
	}
	T = Fn3442(m, 2, ca)
	a = m.M
	if T == 0 {
		av = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T+12))) = P
	*(*int32)(unsafe.Add(a, uint32(T+8))) = cj
	eG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eH = Fn3504(m, T, aj, ai, Q, R, eG)
	a = m.M
	av = eH
K:
	r = av
	goto I
bl:
	if q != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(q)))
		eC = *(*int32)(unsafe.Add(a, uint32(ci+24)))
		eD = *(*int32)(unsafe.Add(a, uint32(ci+20)))
		au = q + 4
		Q = eD
		R = eC + 1
		goto J
	}
	au = ap + 32
	Q = b8
	R = b9
	goto J
af:
	if d != 0 {
		goto bm
	}
	ax = 0
bn:
	if !(uint32(ax) < 4294967284) {
		eT = Fn4137(m)
		a = m.M
		e = 0
		goto h
	}
	ay = ax + 12
	s = Fn4698(m, eR, ay)
	a = m.M
	if s != 0 {
		goto bo
	}
	eU = Fn4137(m)
	a = m.M
	e = 0
	goto h
bm:
	ax = d<<2 + -4
	goto bn
bo:
	if ay == 0 {
		goto bp
	}
	base.MemoryFill(m, s, int32(0), ay)
bp:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 8
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	e = s
	goto h
al:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 <= E {
		goto bq
	}
	aG = 0
br:
	if aG == E {
		F = e
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aH = Fn3442(m, aG, fb)
	a = m.M
	if aH != 0 {
		goto bs
	}
	G = 0
	goto x
bq:
	cF = 0
	aE = e + 8
	cG = E
bt:
	cH = 1
	cI = *(*int32)(unsafe.Add(a, uint32(aE)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e8 != 22 {
		aF = cH
		goto M
	}
	cJ = 4
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cK+cJ)))
	if e9 != 20225472 {
		aF = cH
		goto M
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	aF = base.B2i32(fa != 0)
M:
	cL = aF + cF
	cM = cG + -1
	if cM != 0 {
		cF = cL
		aE = aE + 4
		cG = cM
		goto bt
	}
	aG = cL
	goto br
L:
	ff = *(*int32)(unsafe.Add(a, uint32(F)))
	switch ff {
	case 0:
		goto k
	case 1:
		goto bu
	default:
	}
bv:
	fk = Fn140(m, l0, F, a1, aZ, cD, cE, e7)
	a = m.M
	aK = fk
bw:
	aL = 0
	if aK == aL {
		aM = aL
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = Fn4698(m, fm, 8)
	a = m.M
	if Z == 0 {
		aM = aL
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = fl
	aM = Z
N:
	G = aM
	goto x
bs:
	if E < 1 {
		goto bx
	}
	cN = 8
	cO = E
	aI = e + cN
	Y = 0
by:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fc != 22 {
		goto O
	}
	cP = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ+cP)))
	fd = *(*int32)(unsafe.Add(a, uint32(cQ+cP)))
	if fd != 20225472 {
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if fe == 0 {
		cR = Y
		goto bz
	}
O:
	*(*int32)(unsafe.Add(a, uint32(aH+cN+Y<<2))) = aJ
	cR = Y + 1
bz:
	cS = cO + -1
	if cS != 0 {
		cO = cS
		aI = aI + 4
		Y = cR
		goto by
	}
bx:
	F = aH
	goto L
k:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	fj = Fn3504(m, F, a1, aZ, cD, cE, fi)
	a = m.M
	aK = fj
	goto bw
bu:
	fg = *(*int32)(unsafe.Add(a, uint32(F+8)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh != 22 {
		goto bv
	}
	goto k
	goto k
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
	Fn4734(m, 16797950, 17037819)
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
	cK = Fn4805(m)
	a = m.M
	cL = Fn3721(m, cK, 1)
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
	cS = Fn4117(m)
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
	c5 = Fn89(m, l0, c2, c1, aH, c0, aJ, 16950133, aF)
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
	Fn4116(m, cI, 16915269)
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
	Fn3722(m, n)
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
	c9 = Fn4805(m)
	a = m.M
	da = Fn3721(m, c9, 1)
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
	Fn4734(m, 16797950, 17037819)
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
	eh = Fn89(m, l0, ed, ee, bO, ef, bQ, 16880927, bK)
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
	K = Fn3509(m, aR, 1, dh, dg, dj, dk, dl)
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
	dn = Fn4117(m)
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
	N = Fn2362(m, 4)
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
	dC = Fn4137(m)
	a = m.M
	j = 0
j:
	if j != 0 {
		goto an
	}
	bg = p
ao:
	Fn2365(m, bg)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = Fn1132(m, dF)
	a = m.M
w:
	bh = l0 + 88
	dH = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dH + -1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dw, 16915269)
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
	Fn3722(m, o)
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
	Fn2365(m, p)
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
	d3 = Fn89(m, l0, dZ, d0, bA, d1, bC, 16950178, bw)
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
	ba = Fn2364(m, x, R)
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
		dD = Fn4137(m)
		a = m.M
		j = 0
		goto j
	}
	U = T + 12
	i = Fn4698(m, dB, U)
	a = m.M
	if i != 0 {
		goto aI
	}
	dE = Fn4137(m)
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
	es = Fn4117(m)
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
	eD = Fn4805(m)
	a = m.M
	eE = Fn3721(m, eD, 1)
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
	fa = Fn89(m, l0, e6, e7, cj, e8, cl, 16926501, cf)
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
	Fn198(m, l0, ex, ew, ev, eu, et, 16858568, D)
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
	ff = Fn4805(m)
	a = m.M
	fg = Fn3721(m, ff, 1)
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
	fp = Fn89(m, l0, fm, fl, cz, fk, cB, 16793073, f)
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
	ac = Fn3499(m, b7, b6, b5, eM, eN, eO)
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
	eQ = Fn4117(m)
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
	ae = Fn3498(m, eT, b6, b5, eV, eW, eX)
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
	eZ = Fn4117(m)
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
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, aZ, F, p, X, G, Y, Z, H, aa, a0, u, ab, a1, a2 int32
	var a3, a4, a5, h, I, v, a6, ac, c, a7, a8, d, w, a9, ba, bb int32
	var bc, j, ad, bd, ae, af, ag, i, ah, ai, aj, ak, k, al, be, q int32
	var r, am, an, J, K, bf, bg, ao, ap, aq, ar, as, at, au, av, l int32
	var n, bh, bi, aw, bj, bk, ax, bl, bm, ay, bn, bo, L, az, N, o int32
	var x, bp, aA, bq, br, bs, aB, f, g, aC, aD, aE, aF, aG, O, y int32
	var z, bt, s, A, bu, bv, bw, P, aH, Q, aI, bx, aJ, aK, aL, aM int32
	var aN, by, aO, R, B, S, C, D, aP, bz, aQ, E, bA, aR, T, aS int32
	var aT, aU, bB, U, aV, aW, aX, e, V, W, t int32
	aY = m.G0
	b = aY - 1120
	m.G0 = b
	if l3 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aZ + l2
d:
	p = 0
	X = Fn4244(m, l1, l2, p, l3, 20153176, 1, 2, p, p, b)
	a = m.M
	if X == p {
		t = p
		goto b
	}
	G = X
	Y = F
m:
	Z = 1
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = 0
	if Y == Z {
		u = aa
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	u = a0
n:
	if H == 20198636 {
		h = aa
		I = Z
		goto e
	}
	ab = 0
	a1 = Fn516(m, H, b+52, ab)
	a = m.M
	if a1 != 0 {
		t = ab
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 == 256 {
		goto o
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a4, 16900221)
	a = m.M
	V = b + 52
	W = a3
f:
	Fn515(m, V)
	a = m.M
	t = W
b:
	m.G0 = b + 1120
	return t
l:
	if l1 == 0 {
		F = l2
		goto d
	}
	if 2 <= uint32(l2+-1) {
		F = l2
		goto d
	}
	G = l1
	Y = l2
	goto m
e:
	if u == 0 {
		goto p
	}
	v = 0
	a6 = Fn516(m, u, b+8, v)
	a = m.M
	if a6 == v {
		goto g
	}
	if I != 0 {
		t = v
		goto b
	}
	V = b + 52
	W = v
	goto f
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = a5
	I = base.B2i32(H == 0)
	goto e
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < c {
		goto q
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a8, 16907705)
	a = m.M
	e = a7
a:
	if I != 0 {
		goto r
	}
	Fn515(m, b+52)
	a = m.M
r:
	if u == 0 {
		t = e
		goto b
	}
	V = b + 8
	W = e
	goto f
p:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	goto g
q:
	d = Fn2147(m, 20152128)
	a = m.M
	if d == 0 {
		e = 0
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = w
	if -1 < c {
		goto s
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ba, 16907759)
	a = m.M
	i = a9
c:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		e = w
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai == 0 {
		aX = w
		goto h
	}
	e = w
	goto a
s:
	if c == 0 {
		i = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bc, 16928966)
		a = m.M
		i = bb
		goto c
	}
	j = Fn2372(m, c+17)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = ad + 1
v:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(bd)
	af = j
w:
	ag = af
x:
	i = ag
	goto c
u:
	ae = Fn4137(m)
	a = m.M
	if ae != 0 {
		af = ae
		goto w
	}
	ag = 0
	goto x
h:
	Fn2144(m, d)
	a = m.M
	e = aX
	goto a
t:
	aj = 20
	ak = 16
	k = i + ak
	*(*int32)(unsafe.Add(a, uint32(d+aj))) = k
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = k
	al = 8
	be = *(*int32)(unsafe.Add(a, uint32(i+al)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = be
	*(*int32)(unsafe.Add(a, uint32(d+al))) = c
	q = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	if c != 0 {
		goto y
	}
	e = d
	goto a
i:
	if h == 0 {
		goto z
	}
	N = -256
	o = b + 96
A:
	x = h + N
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x+256))))
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	aA = 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(x+257))))
	*(*int32)(unsafe.Add(a, uint32(o+aA))) = bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x+258))))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(x+259))))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bs
	aB = N + aA
	if aB != 0 {
		N = aB
		o = o + 16
		goto A
	}
B:
	if r < 1 {
		goto j
	}
	aF = r & 3
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) < 4 {
		aH = 0
		goto C
	}
	O = 0
D:
	y = b + 96
	z = aG + O
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	s = 2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(y+bt<<(uint(s)%32)))) = A
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	*(*int32)(unsafe.Add(a, uint32(y+bu<<(uint(s)%32)))) = A
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(z+s))))
	*(*int32)(unsafe.Add(a, uint32(y+bv<<(uint(s)%32)))) = A
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	*(*int32)(unsafe.Add(a, uint32(y+bw<<(uint(s)%32)))) = A
	P = O + 4
	if r&2147483644 != P {
		O = P
		goto D
	}
	if aF == 0 {
		goto j
	}
	aH = P
C:
	Q = aG + aH
	aI = aF
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aJ = -1
	*(*int32)(unsafe.Add(a, uint32(b+96+bx<<2))) = aJ
	aK = aI + aJ
	if aK != 0 {
		Q = Q + 1
		aI = aK
		goto E
	}
j:
	if c != 0 {
		goto F
	}
	e = d
	goto a
y:
	am = c & 3
	if am != 0 {
		goto G
	}
	as = k
	at = c
	au = q
H:
	if 4 <= uint32(c) {
		goto I
	}
	e = d
	goto a
G:
	an = am
	J = k
	K = q
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bg)
	ao = 1
	ap = J + ao
	aq = K + ao
	ar = an + -1
	if ar != 0 {
		an = ar
		J = ap
		K = aq
		goto J
	}
	as = ap
	at = c & -4
	au = aq
	goto H
I:
	av = at + 4
	l = as
	n = au
K:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+bh))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bi)
	aw = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n+aw))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	*(*uint8)(unsafe.Add(a, uint32(l+aw))) = uint8(bk)
	ax = 2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+ax))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	*(*uint8)(unsafe.Add(a, uint32(l+ax))) = uint8(bm)
	ay = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n+ay))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+bn))))
	*(*uint8)(unsafe.Add(a, uint32(l+ay))) = uint8(bo)
	L = 4
	az = av + -4
	if L < az {
		av = az
		l = l + L
		n = n + L
		goto K
	}
	e = d
	goto a
z:
	f = 0
	g = b + 96
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + aC
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(g+aD))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+aC))) = f + 1
	aE = f + aD
	if aE != 256 {
		f = aE
		g = g + 32
		goto L
	}
	goto B
F:
	if c&1 != 0 {
		goto M
	}
	R = q
	B = k
	S = c
k:
	if c == 1 {
		aU = B
		goto N
	}
	C = R
	D = B
	aP = S + 2
O:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+96+bz<<2)))
	if aQ == -1 {
		E = D
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aQ)
	E = D + 1
P:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+bA<<2)))
	if aR == -1 {
		T = E
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aR)
	T = E + 1
Q:
	aS = 2
	aT = aP + -2
	if aS < aT {
		C = C + aS
		D = T
		aP = aT
		goto O
	}
	aU = T
N:
	bB = Fn644(m, d, aU-k)
	a = m.M
	if bB <= -1 {
		goto R
	}
	e = d
	goto a
M:
	aL = q + 1
	aM = -1
	aN = c + aM
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+by<<2)))
	if aO == aM {
		R = aL
		B = k
		S = aN
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(i+16))) = uint8(aO)
	R = aL
	B = i + 17
	S = aN
	goto k
R:
	U = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		e = U
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		e = U
		goto a
	}
	aX = U
	goto h
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(at&255)+uint32(_consts[8]))))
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
	Fn2144(m, j)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cJ, 16907809)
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
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ao&255<<2)+uint32(_consts[9]))))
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
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cb, 17000037)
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
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))))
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
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bl&255<<2)+uint32(_consts[9]))))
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
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cm, 16789635)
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
	cn = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[11])))
	if aG < 1 {
		goto x
	}
	if e <= aG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	cq = Fn4103(m, cp, 16795842, c+16)
	a = m.M
	g = co
	goto a
ag:
	aB = base.I32_div_s(bq, int32(30))
	Z = Fn1646(m, aB)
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
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[8]))))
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
	Fn1689(m, f, o, e, d, c+28)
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
	h = Fn4395(m, 16900213)
	a = m.M
	if h == s {
		p = s
		goto b
	}
	H = Fn3049(m, f, o-f)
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
	Fn2144(m, h)
	a = m.M
	p = s
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	m.G0 = ab + 16
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	t = Fn869(m, h, 16901493, 16985065, ab)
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
	Fn2144(m, H)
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
	Fn2144(m, h)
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
	Fn2144(m, t)
	a = m.M
C:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cv, 16791098)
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
	i = Fn1662(m, ac)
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
	J = base.I32_wrap_i64(q)<<4 + 20252432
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
	Fn2144(m, i)
	a = m.M
F:
	ai = J
	goto E
as:
	if uint64(q+-1073741824) < 18446744071562067969 {
		goto at
	}
	cz = 0
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	if af == cz {
		goto au
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14]))) = cB + -1
	Fn2197(m, af)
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
	ah = Fn1646(m, aN)
	a = m.M
	if ah != 0 {
		goto ay
	}
	J = 0
	goto h
au:
	I = Fn2372(m, 16)
	a = m.M
	if I == 0 {
		cC = Fn4137(m)
		a = m.M
		J = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20189268
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bM {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bM + 1
az:
	Fn2197(m, I)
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
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	cO = Fn4103(m, cN, 16979875, c)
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
	Fn2144(m, k)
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
		cK = Fn3050(m, l0, am, 1, b4, b4)
		a = m.M
		k = cK
		goto j
	}
	if am == 0 {
		k = 20275416
		goto j
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cM, 16907861)
	a = m.M
	k = cL
	goto j
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var do, d, Q, aP, Y, aQ, aR, aS, aT, dp, dq, aU, aV, dr, ds, aW int32
	var Z, aa, dt, r, du, aX, R, dv, dw, u, dx, w, aY, dy, dz, aZ int32
	var ab, dA, K, x, dB, i, S, dC, ac, a0, dD, dE, dF, a1, a2, ad int32
	var a3, dG, dH, v, ae, e, af, a4, ag, ah, a5, a6, a7, ai, a8, dI int32
	var a9, aj, ak, dJ, ba, al, am, bb, bc, bd, be, dK, dL, bf, bg, dM int32
	var dN, bh, an, ao, dO, s, dP, bi, T, dQ, dR, g, bj, dS, bk, bl int32
	var bm, bn, b, ap, bo, aq, bp, ar, as, bq, br, at, bs, dT, bt, bu int32
	var U, y, dU, l, au, dV, bv, bw, bx, dW, by, bz, dX, dY, dZ, d0 int32
	var av, bA, bB, d1, d2, bC, bD, bE, bF, z, A, d3, n, aw, d4, bG int32
	var bH, bI, d5, bJ, bK, d6, d7, d8, d9, ax, bL, bM, ea, eb, bN, bO int32
	var bP, bQ, B, V, C, ec, o, ay, ed, bR, bS, bT, ee, bU, bV, ef int32
	var eg, eh, ei, az, bW, bX, ej, ek, bY, bZ, b0, b1, D, E, el, p int32
	var aA, em, b2, b3, b4, en, b5, b6, eo, ep, eq, er, aB, b7, b8, es int32
	var et, b9, ca, cb, cc, F, f, W, cd, h, ce, cf, eu, L, ev, cg int32
	var ch, G, ew, ci, cj, ex, ck, ey, cl, cm, ez, cn, co, cp, cq, cr int32
	var aC, cs, aD, eA, eB, eC, N, aE, ct, cu, cv, cw, cx, aF, aG, cy int32
	var cz, cA, aH, cB, eD, cC, aI, aJ, cD, cE, eE, eF, aK, cF, cG, cH int32
	var cI, cJ, cK, q, eG, O, eH, cL, cM, H, eI, cN, cO, eJ, cP, eK int32
	var cQ, cR, eL, cS, cT, cU, cV, cW, aL, cX, aM, eM, eN, eO, P, cY int32
	var cZ, c0, j, aN, c1, c2, c3, c4, I, eP, t, eQ, c5, c6, c7, c8 int32
	var eR, c9, da, eS, eT, db, eU, eV, eW, dc, dd, de, df, J, c, aO int32
	var dg, dh, X, eX, di, dj, dk, dl, dm, eY, dn, eZ, k int32
	_, _, _, _, _, _ = dD, dE, dG, dH, ez, eL
	do = m.G0
	d = do - 16
	m.G0 = d
	if l0 != 20193232 {
		goto O
	}
	Q = 0
	aP = 20193232
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = 1
	aR = int32(uint32(Y)>>14)&aQ + base.B2i32(Y&24 != Q)
	aS = 3
	aT = aR << (uint(aS) % 32)
	dp = *(*int32)(unsafe.Add(a, _consts[17]))
	dq = *(*int32)(unsafe.Add(a, _consts[18]))
	aU = (dp + dq*aQ + aS) & -4
	if Y&4 == Q {
		Z = aU
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	dr = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	ds = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aW = dr + ds
	Z = aU + aW<<2 + (aW+3)&-4 + 4
P:
	aa = Fn2372(m, Z+aT)
	a = m.M
	if aa != 0 {
		goto Q
	}
	dt = Fn4137(m)
	a = m.M
	u = dt
R:
	if u == 0 {
		k = Q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(u+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	e = u
S:
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af == 20193232 {
		goto u
	}
	a4 = 20193232
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ag != 0 {
		goto T
	}
	ah = af
U:
	if ah != a4 {
		goto V
	}
	ak = 1
v:
	if ak != 0 {
		goto u
	}
	b = e
	ap = 1
w:
	bo = b + 4
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aq == 20193232 {
		goto x
	}
	bp = 20193232
	ar = *(*int32)(unsafe.Add(a, uint32(aq+172)))
	if ar != 0 {
		goto W
	}
	as = aq
X:
	if as != bp {
		goto Y
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bu != 20190240 {
		goto Z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U != 20190240 {
		goto aa
	}
	y = 0
	dU = m.G0
	l = dU - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	au = 8
	dV = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	bv = base.I32_div_s(dV*3+1, int32(2))
	if au < bv {
		goto ab
	}
	bw = au
ac:
	bx = (32 - base.I32_clz(bw+-1)) & 255
	dW = *(*int32)(unsafe.Add(a, uint32(b+24)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dW+4))))
	if uint32(by) < uint32(bx) {
		goto ad
	}
	bz = by
ae:
	dX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+6))))
	dZ = Fn1830(m, b, bz, base.B2i32(dY != 0))
	a = m.M
	if dZ != 0 {
		goto af
	}
ag:
	d0 = Fn1785(m, l1, l+8, l+4, l+12, l)
	a = m.M
	if d0 != 0 {
		goto ah
	}
	z = b
f:
	m.G0 = l + 16
	c = z
d:
	if c != 0 {
		goto ai
	}
	k = 0
a:
	m.G0 = d + 16
	return k
O:
	dx = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85))))
	if dy&8 == dx {
		goto aj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+dz)))
	if aZ != 0 {
		goto ak
	}
aj:
	ab = 0
	dA = Fn850(m, w, l0, ab, ab, ab)
	a = m.M
	ae = dA
al:
	if ae != 0 {
		e = ae
		goto S
	}
	k = 0
	goto a
Q:
	if aR == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
am:
	r = aa + aT
	du = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if du&64 == 0 {
		goto an
	}
	Fn4218(m, r)
	a = m.M
an:
	aX = Z + -8
	if aX == 0 {
		goto ao
	}
	base.MemoryFill(m, r+8, int32(0), aX)
ao:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aP
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	dv = *(*int32)(unsafe.Add(a, _consts[18]))
	if dv != 0 {
		goto ap
	}
	if 1073741823 < R {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = R + 1
aq:
	Fn2197(m, r)
	a = m.M
ar:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if dw&4 == 0 {
		goto as
	}
	Fn1893(m, r, aP)
	a = m.M
as:
	u = r
	goto R
ap:
	if 1073741823 < R {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = R + 1
at:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = Q
	goto ar
ak:
	K = 0
	x = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, K, K, K)
	a = m.M
	dB = m.G0
	i = dB - 64
	m.G0 = i
	S = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if x != 0 {
		goto au
	}
	if S == 0 {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if dC != 0 {
		v = 0
		goto e
	}
av:
	ac = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == ac {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
	dD = Fn4108(m, w, a0, 16878702, i+16)
	a = m.M
	v = ac
e:
	m.G0 = i + 64
	ae = v
	goto al
au:
	if S == 0 {
		v = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if dF == 0 {
		v = x
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto z
	}
	Fn2144(m, x)
	a = m.M
z:
	ad = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == ad {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l0
	dG = Fn4133(m, w, a3, 16797469, i+48)
	a = m.M
	v = ad
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	dE = Fn4108(m, w, a0, 16878656, i)
	a = m.M
	v = ac
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	dH = Fn4133(m, w, a3, 16797426, i+32)
	a = m.M
	v = ad
	goto e
k:
	I = 0
	eP = m.G0
	t = eP - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	eQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	c5 = base.I32_div_s(eQ*3+1, int32(2))
	c6 = 8
	if c6 < c5 {
		goto ay
	}
	c7 = c6
az:
	c8 = (32 - base.I32_clz(c7+-1)) & 255
	eR = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(eR+4))))
	if uint32(c9) < uint32(c8) {
		goto aA
	}
	da = c9
aB:
	eS = Fn1830(m, b, da, 0)
	a = m.M
	if eS != 0 {
		goto aC
	}
aD:
	eT = Fn2472(m, l1, t+12, t+8, t+4)
	a = m.M
	if eT != 0 {
		goto aE
	}
	J = b
g:
	m.G0 = t + 16
	c = J
	goto d
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		c = b
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		c = b
		goto d
	}
	Fn2144(m, f)
	a = m.M
	c = b
	goto d
b:
	aN = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		k = aN
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		k = aN
		goto a
	}
	Fn2144(m, j)
	a = m.M
	k = aN
	goto a
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	if dJ != 0 {
		goto aF
	}
	b = e
	ap = 1
	goto w
o:
	ak = aj
	goto v
T:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if a7 < 1 {
		aj = a6
		goto o
	}
	ai = ag + 16
	a8 = a7
aG:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dI == a4 {
		goto aH
	}
	a9 = a8 + -1
	if a9 == 0 {
		aj = a6
		goto o
	}
	ai = ai + 4
	a8 = a9
	goto aG
aI:
	aj = 0
	goto o
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+128)))
	if a5 != 0 {
		ah = a5
		goto U
	}
	goto aI
aH:
	ak = 1
	goto v
aF:
	ba = 20193232
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[16]))
	bb = 1
	bc = int32(uint32(am)>>14)&bb + base.B2i32(am&24 != al)
	bd = 3
	be = bc << (uint(bd) % 32)
	dK = *(*int32)(unsafe.Add(a, _consts[17]))
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	bf = (dK + dL*bb + bd) & -4
	if am&4 == al {
		an = bf
		goto aJ
	}
	bg = *(*int32)(unsafe.Add(a, _consts[19]))
	dM = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	dN = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	bh = dM + dN
	an = bf + bh<<2 + (bh+3)&-4 + 4
aJ:
	ao = Fn2372(m, an+be)
	a = m.M
	if ao != 0 {
		goto aK
	}
	dO = Fn4137(m)
	a = m.M
	g = dO
aL:
	if g == 0 {
		j = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bj
	dS = Fn1825(m, g, e, 1, bj)
	a = m.M
	if -1 < dS {
		goto aM
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		j = e
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		j = e
		goto b
	}
	Fn2144(m, g)
	a = m.M
	j = e
	goto b
aK:
	if bc == 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
aN:
	s = ao + be
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if dP&64 == 0 {
		goto aO
	}
	Fn4218(m, s)
	a = m.M
aO:
	bi = an + -8
	if bi == 0 {
		goto aP
	}
	base.MemoryFill(m, s+8, int32(0), bi)
aP:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = ba
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	dQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if dQ != 0 {
		goto aQ
	}
	if 1073741823 < T {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = T + 1
aR:
	Fn2197(m, s)
	a = m.M
aS:
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if dR&4 == 0 {
		goto aT
	}
	Fn1893(m, s, ba)
	a = m.M
aT:
	g = s
	goto aL
aQ:
	if 1073741823 < T {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = T + 1
aU:
	Fn2197(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = al
	goto aS
aM:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto A
	}
	Fn2144(m, e)
	a = m.M
A:
	b = g
	ap = 0
	goto w
p:
	f = Fn571(m, l1)
	a = m.M
	if f == 0 {
		j = b
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W != 20190240 {
		goto aV
	}
	cd = Fn597(m, f, d+12)
	a = m.M
	if cd < 1 {
		cw = cd
		goto aW
	}
aX:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
aZ:
	eu = m.G0
	L = eu - 16
	m.G0 = L
	ev = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ev != 20225472 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cg != -1 {
		aD = cg
		goto B
	}
a0:
	ch = Fn2165(m, h)
	a = m.M
	if ch != -1 {
		aD = ch
		goto B
	}
	G = Fn4125(m)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	if ew == ci {
		goto a1
	}
	Fn4105(m, G)
	a = m.M
q:
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto C
	}
	Fn2144(m, h)
	a = m.M
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cr {
		N = -1
		goto l
	}
	aC = -1
	cs = cr + aC
	*(*int32)(unsafe.Add(a, uint32(l2))) = cs
	if cs != 0 {
		N = aC
		goto l
	}
	Fn2144(m, l2)
	a = m.M
	N = aC
l:
	m.G0 = L + 16
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cu
	if cu != 0 {
		goto D
	}
	Fn2144(m, aE)
	a = m.M
D:
	if N < 0 {
		goto c
	}
	cv = Fn597(m, f, d+12)
	a = m.M
	if 0 < cv {
		goto aX
	}
	cw = cv
aW:
	if cw != 0 {
		goto c
	}
	goto n
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V != 20190240 {
		goto a2
	}
	C = 0
	ec = m.G0
	o = ec - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	ay = 8
	ed = *(*int32)(unsafe.Add(a, uint32(l1+ay)))
	bR = base.I32_div_s(ed*3+1, int32(2))
	if ay < bR {
		goto a3
	}
	bS = ay
a4:
	bT = (32 - base.I32_clz(bS+-1)) & 255
	ee = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ee+4))))
	if uint32(bU) < uint32(bT) {
		goto a5
	}
	bV = bU
a6:
	ef = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef+6))))
	eh = Fn1830(m, b, bV, base.B2i32(eg != 0))
	a = m.M
	if eh != 0 {
		goto a7
	}
a8:
	ei = Fn1785(m, l1, o+8, o+4, o+12, o)
	a = m.M
	if ei != 0 {
		goto a9
	}
	D = b
h:
	m.G0 = o + 16
	c = D
	goto d
r:
	goto y
W:
	br = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if br < 1 {
		goto r
	}
	at = ar + 16
	bs = br
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if dT == bp {
		goto y
	}
	bt = bs + -1
	if bt == 0 {
		goto r
	}
	at = at + 4
	bs = bt
	goto ba
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(as+128)))
	if bq != 0 {
		as = bq
		goto X
	}
	goto r
Z:
	if bu != 20193232 {
		goto p
	}
	goto x
aa:
	if U != 20193232 {
		goto bb
	}
	A = 0
	d3 = m.G0
	n = d3 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aw = 8
	d4 = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	bG = base.I32_div_s(d4*3+1, int32(2))
	if aw < bG {
		goto bc
	}
	bH = aw
bd:
	bI = (32 - base.I32_clz(bH+-1)) & 255
	d5 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d5+4))))
	if uint32(bJ) < uint32(bI) {
		goto be
	}
	bK = bJ
bf:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+6))))
	d8 = Fn1830(m, b, bK, base.B2i32(d7 != 0))
	a = m.M
	if d8 != 0 {
		goto bg
	}
bh:
	d9 = Fn1785(m, l1, n+8, n+4, n+12, n)
	a = m.M
	if d9 != 0 {
		goto bi
	}
	B = b
i:
	m.G0 = n + 16
	c = B
	goto d
E:
	Fn2144(m, b)
	a = m.M
	z = y
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		z = y
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF != 0 {
		z = y
		goto f
	}
	goto E
ab:
	bw = bv
	goto ac
ad:
	bz = bx
	goto ae
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		z = y
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		z = y
		goto f
	}
	goto E
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
bk:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB + 1
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	d2 = Fn1806(m, b, av, d1, l2)
	a = m.M
	if d2 == 0 {
		goto ag
	}
	goto bj
bb:
	if U == 20213584 {
		goto k
	}
	if U != 20214160 {
		goto p
	}
	goto k
F:
	Fn2144(m, b)
	a = m.M
	B = A
	goto i
bg:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bP {
		B = A
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	if bQ != 0 {
		B = A
		goto i
	}
	goto F
bc:
	bH = bG
	goto bd
be:
	bK = bI
	goto bf
bm:
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		B = A
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		B = A
		goto i
	}
	goto F
bi:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL + 1
bn:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bM + 1
bo:
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	eb = Fn1806(m, b, ax, ea, l2)
	a = m.M
	if eb == 0 {
		goto bh
	}
	goto bm
a2:
	if V != 20193232 {
		goto bp
	}
	E = 0
	el = m.G0
	p = el - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	aA = 8
	em = *(*int32)(unsafe.Add(a, uint32(l1+aA)))
	b2 = base.I32_div_s(em*3+1, int32(2))
	if aA < b2 {
		goto bq
	}
	b3 = aA
br:
	b4 = (32 - base.I32_clz(b3+-1)) & 255
	en = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(en+4))))
	if uint32(b5) < uint32(b4) {
		goto bs
	}
	b6 = b5
bt:
	eo = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+6))))
	eq = Fn1830(m, b, b6, base.B2i32(ep != 0))
	a = m.M
	if eq != 0 {
		goto bu
	}
bv:
	er = Fn1785(m, l1, p+8, p+4, p+12, p)
	a = m.M
	if er != 0 {
		goto bw
	}
	F = b
j:
	m.G0 = p + 16
	c = F
	goto d
G:
	Fn2144(m, b)
	a = m.M
	D = C
	goto h
a7:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b0 {
		D = C
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	if b1 != 0 {
		D = C
		goto h
	}
	goto G
a3:
	bS = bR
	goto a4
a5:
	bV = bT
	goto a6
bx:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		D = C
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		D = C
		goto h
	}
	goto G
a9:
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bW {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bW + 1
by:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bX {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bX + 1
bz:
	ej = *(*int32)(unsafe.Add(a, uint32(o)))
	ek = Fn1806(m, b, az, ej, l2)
	a = m.M
	if ek == 0 {
		goto a8
	}
	goto bx
bp:
	if V == 20213584 {
		goto k
	}
	if V == 20214160 {
		goto k
	}
	goto p
H:
	Fn2144(m, b)
	a = m.M
	F = E
	goto j
bu:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cb {
		F = E
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	if cc != 0 {
		F = E
		goto j
	}
	goto H
bq:
	b3 = b2
	goto br
bs:
	b6 = b4
	goto bt
bA:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		F = E
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		F = E
		goto j
	}
	goto H
bw:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b7 + 1
bB:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8 + 1
bC:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	et = Fn1806(m, b, aB, es, l2)
	a = m.M
	if et == 0 {
		goto bv
	}
	goto bA
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		j = b
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		j = b
		goto b
	}
	Fn2144(m, f)
	a = m.M
	j = b
	goto b
aV:
	if W == 20193232 {
		goto I
	}
	cx = 20193232
	aF = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if aF != 0 {
		goto bD
	}
	aG = W
bE:
	if aG != cx {
		goto bF
	}
	aJ = 1
J:
	if aJ != 0 {
		goto I
	}
	cD = Fn597(m, f, d+4)
	a = m.M
	if cD < 0 {
		goto c
	}
	cE = cD
bG:
	if cE == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = Fn510(m, b, eE, l2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cF {
		goto K
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cG
	if cG != 0 {
		goto K
	}
	Fn2144(m, aK)
	a = m.M
K:
	if eF <= -1 {
		goto c
	}
	cH = Fn597(m, f, d+4)
	a = m.M
	if 0 <= cH {
		cE = cH
		goto bG
	}
	goto c
B:
	eA = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eA != 20193444 {
		goto bH
	}
	eB = Fn1805(m, b, h, aD, l2)
	a = m.M
	N = eB
	goto l
a1:
	cj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cj != 20193232 {
		goto bI
	}
	cl = 17036955
	cm = ci
bJ:
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = G
	ez = Fn4103(m, cm, cl, L)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto q
	}
	Fn2144(m, G)
	a = m.M
	goto q
bI:
	ex = Fn2627(m, cj, 20193232)
	a = m.M
	if ex != 0 {
		goto bK
	}
	ck = 17036996
bL:
	ey = *(*int32)(unsafe.Add(a, _consts[12]))
	cl = ck
	cm = ey
	goto bJ
bK:
	ck = 17036955
	goto bL
bH:
	eC = Fn1806(m, b, h, aD, l2)
	a = m.M
	N = eC
	goto l
I:
	cI = Fn597(m, f, d+8)
	a = m.M
	if cI < 0 {
		goto c
	}
	cJ = cI
bM:
	if cJ == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cK + 1
bN:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eG = m.G0
	O = eG - 16
	m.G0 = O
	eH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if eH != 20225472 {
		goto bO
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cL != -1 {
		aM = cL
		goto L
	}
bO:
	cM = Fn2165(m, q)
	a = m.M
	if cM != -1 {
		aM = cM
		goto L
	}
	H = Fn4125(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(H+4)))
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	if eI == cN {
		goto bP
	}
	Fn4105(m, H)
	a = m.M
s:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto M
	}
	Fn2144(m, q)
	a = m.M
M:
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cW {
		P = -1
		goto m
	}
	aL = -1
	cX = cW + aL
	*(*int32)(unsafe.Add(a, uint32(l2))) = cX
	if cX != 0 {
		P = aL
		goto m
	}
	Fn2144(m, l2)
	a = m.M
	P = aL
m:
	m.G0 = O + 16
	if P <= -1 {
		goto c
	}
	cY = Fn597(m, f, d+8)
	a = m.M
	if 0 <= cY {
		cJ = cY
		goto bM
	}
	goto c
t:
	aJ = aI
	goto J
bD:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if cA < 1 {
		aI = cz
		goto t
	}
	aH = aF + 16
	cB = cA
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eD == cx {
		goto bR
	}
	cC = cB + -1
	if cC == 0 {
		aI = cz
		goto t
	}
	aH = aH + 4
	cB = cC
	goto bQ
bS:
	aI = 0
	goto t
bF:
	cy = *(*int32)(unsafe.Add(a, uint32(aG+128)))
	if cy != 0 {
		aG = cy
		goto bE
	}
	goto bS
bR:
	aJ = 1
	goto J
L:
	eM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eM != 20193444 {
		goto bT
	}
	eN = Fn1805(m, b, q, aM, l2)
	a = m.M
	P = eN
	goto m
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cO != 20193232 {
		goto bU
	}
	cQ = 17036955
	cR = cN
bV:
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = H
	eL = Fn4103(m, cR, cQ, O)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	if cT != 0 {
		goto s
	}
	Fn2144(m, H)
	a = m.M
	goto s
bU:
	eJ = Fn2627(m, cO, 20193232)
	a = m.M
	if eJ != 0 {
		goto bW
	}
	cP = 17036996
bX:
	eK = *(*int32)(unsafe.Add(a, _consts[12]))
	cQ = cP
	cR = eK
	goto bV
bW:
	cP = 17036955
	goto bX
bT:
	eO = Fn1806(m, b, q, aM, l2)
	a = m.M
	P = eO
	goto m
N:
	Fn2144(m, b)
	a = m.M
	J = I
	goto g
aC:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < de {
		J = I
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	if df != 0 {
		J = I
		goto g
	}
	goto N
ay:
	c7 = c5
	goto az
aA:
	da = c8
	goto aB
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dc {
		J = I
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	if dd != 0 {
		J = I
		goto g
	}
	goto N
aE:
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < db {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = db + 1
bZ:
	eU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eW = Fn1806(m, b, eU, eV, l2)
	a = m.M
	if eW == 0 {
		goto aD
	}
	goto bY
ai:
	if ap != 0 {
		goto b0
	}
	aO = Fn862(m, l0, c)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		k = aO
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		k = aO
		goto a
	}
	Fn2144(m, c)
	a = m.M
	k = aO
	goto a
b0:
	X = c + -8
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX != 0 {
		goto b1
	}
	di = *(*int32)(unsafe.Add(a, _consts[10]))
	dj = *(*int32)(unsafe.Add(a, uint32(di+3836)))
	dk = dj + 4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = X
	dm = c + -4
	eY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl | eY&3
	dn = di + 3824
	eZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk))) = X
b1:
	k = c
	goto a
}
func Fn1939(m *base.Module, l0 int32, l1 int32) int32 {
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
	if P == 20192368 {
		goto L
	}
	aY = 20192368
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
	if V == 20192368 {
		goto P
	}
	a4 = 20192368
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
	c = Fn1844(m, dp, ab)
	a = m.M
	if c == ab {
		e = ab
		goto a
	}
	ac = 0
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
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
	j = Fn2624(m, 20213584, ac)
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
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, dk)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, N)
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
	if aN == 20192056 {
		goto W
	}
	cO = 20192056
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
	if cU == 20193232 {
		goto ab
	}
	cV = l0
ac:
	if cU == 20190240 {
		goto ad
	}
	cW = cV
ae:
	aU = cW
aa:
	aV = 0
	g = Fn2624(m, 20213584, aV)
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
	eo = Fn2452(m, g, aU)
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
	Fn2144(m, g)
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
	if ag == 20193232 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	if du&536870912 != 0 {
		goto k
	}
	dv = Fn2627(m, ag, 20193232)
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
	if C == 20193232 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if dE&536870912 != 0 {
		goto l
	}
	bI = 20193232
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2497
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, _consts[6]))
	dK = Fn4108(m, dI, dJ, 16879944, w)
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
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	if F == dS {
		goto ay
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = dU + -1
	Fn2197(m, F)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	if ce == 20213584 {
		goto aC
	}
	d1 = Fn2627(m, ce, 20213584)
	a = m.M
	if d1 == 0 {
		goto aD
	}
aC:
	d2 = Fn2470(m, d, p)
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
	Fn2144(m, p)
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
	if aD == 20193232 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if eb&536870912 != 0 {
		goto n
	}
	ec = Fn2627(m, aD, 20193232)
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
	r = Fn873(m, 20292616, b+24, -2147483647, cF)
	a = m.M
	if r == cF {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cG == 20213584 {
		goto C
	}
	el = Fn2627(m, cG, 20213584)
	a = m.M
	if el != 0 {
		goto C
	}
	Fn4147(m, 16960608, 3172)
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
	Fn2144(m, r)
	a = m.M
	goto b
V:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		e = 0
		goto a
	}
	Fn2144(m, c)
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
	bT = Fn2162(m, s, h, 2)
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
	Fn2144(m, s)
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
	Fn2144(m, h)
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
	if aw == 20193232 {
		goto aS
	}
	dQ = Fn2627(m, aw, 20193232)
	a = m.M
	if dQ == 0 {
		goto aT
	}
aS:
	dR = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, dR, 16879578)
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
	Fn2144(m, f)
	a = m.M
	goto m
l:
	dL = Fn1781(m, c, f, aq, b+24)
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
	ax = Fn1781(m, c, f, aq, D+12)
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
	Fn4112(m, f)
	a = m.M
	x = bY
	goto g
aT:
	Fn4147(m, 16960634, 2946)
	a = m.M
	x = -1
	goto g
aY:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if b0 == 0 {
		goto aZ
	}
	Fn1789(m, b0, 2, c, f, 0)
	a = m.M
aZ:
	Fn1815(m, c, aq, ax, bZ)
	a = m.M
	x = 0
	goto g
f:
	p = G
	goto aB
ay:
	b3 = Fn4222(m, 20216096, 2)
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
	Fn2144(m, f)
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
	Fn2144(m, h)
	a = m.M
	G = ay
	goto f
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cf == 20214160 {
		goto a0
	}
	d3 = Fn2627(m, cf, 20214160)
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
	if d5 != 20214160 {
		goto p
	}
	d6 = Fn4225(m, d)
	a = m.M
	if d6 != 0 {
		goto p
	}
	d7 = Fn4225(m, p)
	a = m.M
	if d7 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ea = Fn2470(m, d, p)
	a = m.M
	aC = ea
	goto A
H:
	Fn4147(m, 16960608, 3121)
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
	Fn2144(m, c)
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
	em = Fn2453(m, d, r)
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
	L = Fn873(m, 20300180, b+24, -2147483646, K)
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
	Fn2144(m, t)
	a = m.M
	e = K
	goto a
e:
	t = J
	goto af
y:
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, L)
	a = m.M
K:
	e = t
	goto a
}
func Fn2292(m *base.Module) {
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
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	if be == 1 {
		G = b
		goto g
	}
	if be == 20203648 {
		G = b
		goto g
	}
	ct = 20517120
	bf = 10000
	aq = 0
A:
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	if ar != 0 {
		goto B
	}
	bg = 1
C:
	*(*int32)(unsafe.Add(a, _consts[25])) = bg
	if ar == 0 {
		goto D
	}
	bh = aq + -1
	if uint32(aq) < 2 {
		goto E
	}
	cu = Fn12314(m)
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
	Fn2215(m, 21, 17058115, 0)
	a = m.M
D:
	cw = 0
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	if as != 0 {
		goto I
	}
	bk = 20203648
J:
	*(*int32)(unsafe.Add(a, _consts[24])) = bk
	if as != 0 {
		ca = b
		goto K
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if cx != 1 {
		F = b
		goto k
	}
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if cy&1 != 0 {
		F = b
		goto k
	}
	cz = 0
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bl)
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn2230(m, w, bl)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	if cA != 0 {
		goto L
	}
	Fn2216(m, 20205784)
	a = m.M
L:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[30]))
	if cC == cB {
		goto a
	}
	Fn2230(m, w, 1)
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
	if c == 17113984 {
		goto f
	}
	Fn2285(m, c)
	a = m.M
	if c == 17113984 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if bp == c {
		goto e
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	if c != cG {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = bp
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
	if cI != 20203648 {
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
	Fn2220(m, au)
	a = m.M
f:
	if bn != 0 {
		c = bn
		goto M
	}
l:
	bx = 0
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	if av == bx {
		bR = bx
		goto U
	}
	by = 0
	aw = by
	r = by
V:
	bz = r << 2
	d = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32]))) = 0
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
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	dP = *(*int64)(unsafe.Add(a, _consts[34]))
	aX = dP + -1073741824
	*(*int64)(unsafe.Add(a, _consts[34])) = aX
	dQ = *(*int64)(unsafe.Add(a, _consts[35]))
	H = dQ
af:
	if aX <= H {
		goto ag
	}
	cS = 0
	I = *(*int64)(unsafe.Add(a, _consts[35]))
	if I == H {
		goto ah
	}
	cb = I
ai:
	*(*int64)(unsafe.Add(a, _consts[35])) = cb
	if I != H {
		H = I
		goto af
	}
ag:
	cT = 0
	dR = *(*int64)(unsafe.Add(a, _consts[36]))
	aY = dR + -1073741824
	*(*int64)(unsafe.Add(a, _consts[36])) = aY
	dS = *(*int64)(unsafe.Add(a, _consts[37]))
	J = dS
aj:
	if aY <= J {
		goto p
	}
	cU = 0
	K = *(*int64)(unsafe.Add(a, _consts[37]))
	if K == J {
		goto ak
	}
	cc = K
al:
	*(*int64)(unsafe.Add(a, _consts[37])) = cc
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	dX = *(*int64)(unsafe.Add(a, _consts[34]))
	a1 = dX + -1073741824
	*(*int64)(unsafe.Add(a, _consts[34])) = a1
	dY = *(*int64)(unsafe.Add(a, _consts[35]))
	Q = dY
ax:
	if a1 <= Q {
		goto ay
	}
	c2 = 0
	R = *(*int64)(unsafe.Add(a, _consts[35]))
	if R == Q {
		goto az
	}
	cf = R
aA:
	*(*int64)(unsafe.Add(a, _consts[35])) = cf
	if R != Q {
		Q = R
		goto ax
	}
ay:
	c3 = 0
	dZ = *(*int64)(unsafe.Add(a, _consts[36]))
	a2 = dZ + -1073741824
	*(*int64)(unsafe.Add(a, _consts[36])) = a2
	d0 = *(*int64)(unsafe.Add(a, _consts[37]))
	S = d0
aB:
	if a2 <= S {
		goto r
	}
	c4 = 0
	T = *(*int64)(unsafe.Add(a, _consts[37]))
	if T == S {
		goto aC
	}
	cg = T
aD:
	*(*int64)(unsafe.Add(a, _consts[37])) = cg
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
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	if bS == av {
		goto aE
	}
	bT = bS
aF:
	*(*int32)(unsafe.Add(a, _consts[31])) = bT
	bU = 1
	Fn2260(m, bU, bU)
	a = m.M
	bV = 0
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = bV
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
	db = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	d7 = *(*int64)(unsafe.Add(a, _consts[34]))
	a5 = d7 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[34])) = a5
	d8 = *(*int64)(unsafe.Add(a, _consts[35]))
	Y = d8
aN:
	if a5 <= Y {
		goto aO
	}
	dd = 0
	Z = *(*int64)(unsafe.Add(a, _consts[35]))
	if Z == Y {
		goto aP
	}
	cj = Z
aQ:
	*(*int64)(unsafe.Add(a, _consts[35])) = cj
	if Z != Y {
		Y = Z
		goto aN
	}
aO:
	de = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[36]))
	a6 = d9 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[36])) = a6
	ea = *(*int64)(unsafe.Add(a, _consts[37]))
	aa = ea
aR:
	if a6 <= aa {
		goto t
	}
	df = 0
	ab = *(*int64)(unsafe.Add(a, _consts[37]))
	if ab == aa {
		goto aS
	}
	ck = ab
aT:
	*(*int64)(unsafe.Add(a, _consts[37])) = ck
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
	h = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = b1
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
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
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
	eh = *(*int64)(unsafe.Add(a, _consts[34]))
	a9 = eh + -1073741824
	*(*int64)(unsafe.Add(a, _consts[34])) = a9
	ei = *(*int64)(unsafe.Add(a, _consts[35]))
	ag = ei
a1:
	if a9 <= ag {
		goto a2
	}
	dn = 0
	ah = *(*int64)(unsafe.Add(a, _consts[35]))
	if ah == ag {
		goto a3
	}
	cn = ah
a4:
	*(*int64)(unsafe.Add(a, _consts[35])) = cn
	if ah != ag {
		ag = ah
		goto a1
	}
a2:
	do = 0
	ej = *(*int64)(unsafe.Add(a, _consts[36]))
	ba = ej + -1073741824
	*(*int64)(unsafe.Add(a, _consts[36])) = ba
	ek = *(*int64)(unsafe.Add(a, _consts[37]))
	ai = ek
a5:
	if ba <= ai {
		goto v
	}
	dp = 0
	aj = *(*int64)(unsafe.Add(a, _consts[37]))
	if aj == ai {
		goto a6
	}
	co = aj
a7:
	*(*int64)(unsafe.Add(a, _consts[37])) = co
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
	du = *(*int32)(unsafe.Add(a, _consts[40]))
	if du != 0 {
		goto a8
	}
	Fn2216(m, 20205364)
	a = m.M
a8:
	dv = *(*int32)(unsafe.Add(a, _consts[41]))
	if dv != 0 {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, _consts[42]))
	if dw != 0 {
		goto ba
	}
	Fn2216(m, 20205384)
	a = m.M
ba:
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[43]))
	if dy == dx {
		goto bb
	}
a9:
	b7 = 0
	Fn2280(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if b8 == 1 {
		goto j
	}
	if b8 == 20203648 {
		goto j
	}
	Fn2238(m, 20517112)
	a = m.M
	dz = 0
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	if aW != 0 {
		goto bc
	}
	b9 = 20203648
bd:
	*(*int32)(unsafe.Add(a, _consts[44])) = b9
	if aW != 0 {
		goto be
	}
	Fn2281(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(dA) < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
be:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = dB
j:
	dC = Fn2282(m)
	a = m.M
	if dC != 0 {
		goto bf
	}
	dD = 0
	ep = *(*int64)(unsafe.Add(a, _consts[46]))
	bd = ep + 1
	*(*int64)(unsafe.Add(a, _consts[46])) = bd
	eq = *(*int64)(unsafe.Add(a, _consts[47]))
	ao = eq
bg:
	if bd <= ao {
		goto bh
	}
	dE = 0
	ap = *(*int64)(unsafe.Add(a, _consts[47]))
	if ap == ao {
		goto bi
	}
	cr = ap
bj:
	*(*int64)(unsafe.Add(a, _consts[47])) = cr
	if ap != ao {
		ao = ap
		goto bg
	}
bh:
	dF = 0
	er = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = er + 1
	dG = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = dG + 1
bf:
	dH = *(*int32)(unsafe.Add(a, _consts[28]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Fn2279(m, dI+480)
	a = m.M
	Fn2316(m, 20199488, b7, b7)
	a = m.M
bb:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b))) = dK
	Fn2252(m, 17053487, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(dJ)
	F = b
k:
	dL = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(dL) < 2 {
		G = F
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 1
	ca = F
K:
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dM
	G = ca
g:
	m.G0 = G + 80
	return
B:
	bg = ar
	goto C
E:
	cv = Fn12334(m, 0)
	a = m.M
	goto F
G:
	bi = bh
	goto H
I:
	bk = as
	goto J
N:
	Fn2285(m, c)
	a = m.M
	goto f
e:
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs
	goto m
S:
	Fn2219(m, au, q, c)
	a = m.M
	goto e
T:
	Fn2218(m, au, c)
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
	dT = *(*int64)(unsafe.Add(a, _consts[34]))
	aZ = dT - base.I64_extend_i32_u(aB)
	*(*int64)(unsafe.Add(a, _consts[34])) = aZ
	dU = *(*int64)(unsafe.Add(a, _consts[35]))
	L = dU
bp:
	if aZ <= L {
		goto w
	}
	cW = 0
	N = *(*int64)(unsafe.Add(a, _consts[35]))
	if N == L {
		goto bq
	}
	cd = N
br:
	*(*int64)(unsafe.Add(a, _consts[35])) = cd
	if N != L {
		L = N
		goto bp
	}
w:
	if s == 0 {
		goto c
	}
	cX = 0
	dV = *(*int64)(unsafe.Add(a, _consts[36]))
	a0 = dV - base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, _consts[36])) = a0
	dW = *(*int64)(unsafe.Add(a, _consts[37]))
	O = dW
bs:
	if a0 <= O {
		goto c
	}
	cY = 0
	P = *(*int64)(unsafe.Add(a, _consts[37]))
	if P == O {
		goto bt
	}
	ce = P
bu:
	*(*int64)(unsafe.Add(a, _consts[37])) = ce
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
	d1 = *(*int64)(unsafe.Add(a, _consts[34]))
	a3 = d1 - base.I64_extend_i32_u(t-aI)
	*(*int64)(unsafe.Add(a, _consts[34])) = a3
	d2 = *(*int64)(unsafe.Add(a, _consts[35]))
	U = d2
bA:
	if a3 <= U {
		goto x
	}
	c6 = 0
	V = *(*int64)(unsafe.Add(a, _consts[35]))
	if V == U {
		goto bB
	}
	ch = V
bC:
	*(*int64)(unsafe.Add(a, _consts[35])) = ch
	if V != U {
		U = V
		goto bA
	}
x:
	if z == 0 {
		goto d
	}
	c7 = 0
	d3 = *(*int64)(unsafe.Add(a, _consts[36]))
	a4 = d3 - base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(a, _consts[36])) = a4
	d4 = *(*int64)(unsafe.Add(a, _consts[37]))
	W = d4
bD:
	if a4 <= W {
		goto d
	}
	c8 = 0
	X = *(*int64)(unsafe.Add(a, _consts[37]))
	if X == W {
		goto bE
	}
	ci = X
bF:
	*(*int64)(unsafe.Add(a, _consts[37])) = ci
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
	eb = *(*int64)(unsafe.Add(a, _consts[34]))
	a7 = eb - base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, _consts[34])) = a7
	ec = *(*int64)(unsafe.Add(a, _consts[35]))
	ac = ec
bI:
	if a7 <= ac {
		goto y
	}
	dh = 0
	ad = *(*int64)(unsafe.Add(a, _consts[35]))
	if ad == ac {
		goto bJ
	}
	cl = ad
bK:
	*(*int64)(unsafe.Add(a, _consts[35])) = cl
	if ad != ac {
		ac = ad
		goto bI
	}
y:
	if u == 0 {
		goto b
	}
	di = 0
	ed = *(*int64)(unsafe.Add(a, _consts[36]))
	a8 = ed - base.I64_extend_i32_u(u)
	*(*int64)(unsafe.Add(a, _consts[36])) = a8
	ee = *(*int64)(unsafe.Add(a, _consts[37]))
	ae = ee
bL:
	if a8 <= ae {
		goto b
	}
	dj = 0
	af = *(*int64)(unsafe.Add(a, _consts[37]))
	if af == ae {
		goto bM
	}
	cm = af
bN:
	*(*int64)(unsafe.Add(a, _consts[37])) = cm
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
	el = *(*int64)(unsafe.Add(a, _consts[34]))
	bb = el - base.I64_extend_i32_u(aT)
	*(*int64)(unsafe.Add(a, _consts[34])) = bb
	em = *(*int64)(unsafe.Add(a, _consts[35]))
	ak = em
bQ:
	if bb <= ak {
		goto z
	}
	dr = 0
	al = *(*int64)(unsafe.Add(a, _consts[35]))
	if al == ak {
		goto bR
	}
	cp = al
bS:
	*(*int64)(unsafe.Add(a, _consts[35])) = cp
	if al != ak {
		ak = al
		goto bQ
	}
z:
	if v == 0 {
		goto a
	}
	ds = 0
	en = *(*int64)(unsafe.Add(a, _consts[36]))
	bc = en - base.I64_extend_i32_u(v)
	*(*int64)(unsafe.Add(a, _consts[36])) = bc
	eo = *(*int64)(unsafe.Add(a, _consts[37]))
	am = eo
bT:
	if bc <= am {
		goto a
	}
	dt = 0
	an = *(*int64)(unsafe.Add(a, _consts[37]))
	if an == am {
		goto bU
	}
	cq = an
bV:
	*(*int64)(unsafe.Add(a, _consts[37])) = cq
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
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn4244(m, L, C, l2, E, 20222860, O, O, E, O, o)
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
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 20198636 {
		goto z
	}
	ap = 16920033
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17048390
	*(*int32)(unsafe.Add(a, uint32(h))) = 16872519
	bG = Fn4103(m, bD, 16847981, h)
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
	aq = 20221412
	if P != 0 {
		goto B
	}
	X = Q
	Y = aq
	Z = 20198636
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
	Fn4147(m, 16960884, 557)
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
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bM, 17016869)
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
	Fn2144(m, i)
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
	ab = Fn2163(m, ay)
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
	v = 20198636
G:
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if U != 0 {
		goto H
	}
	V = T
	F = 20221412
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
	W = Fn2163(m, at)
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
	aC = Fn2163(m, bH)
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
	bK = Fn2575(m, l1+20, aH-ac)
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
		bO = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bO, 17016245)
		a = m.M
		d = bN
		goto a
	}
O:
	aI = 0
	if w == 20198636 {
		c = aI
		goto P
	}
	aJ = 0
	aK = 17014689
	aL = Fn12685(m, aK)
	a = m.M
	if -1 < aL {
		goto Q
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bQ, 16900328)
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
	j = Fn4395(m, 16903456)
	a = m.M
	if j == ae {
		k = ae
		goto c
	}
	y = Fn2166(m, j, 16896752)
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
	Fn2144(m, u)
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
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bU, 17019309)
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
	Fn2144(m, c)
	a = m.M
	d = ah
	goto a
Q:
	aM = 0
	bR = Fn3050(m, aK, aL, 1, aM, aM)
	a = m.M
	u = bR
	goto R
n:
	Fn2144(m, j)
	a = m.M
	k = aT
	goto c
S:
	ag = Fn859(m, y, o+24, 2, 0)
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
	Fn2144(m, y)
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
	ai = 20198636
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
	if bW == 20184656 {
		goto U
	}
	Fn4147(m, 16961025, 405)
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
	Fn2144(m, G)
	a = m.M
g:
	l = ai
f:
	a9 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[52])))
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
	b = Fn4221(m, bd, (int32(uint32(aj)>>14)&1+base.B2i32(aj&24 != a9))<<3)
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
	Fn2197(m, b)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if b2&4 == 0 {
		goto r
	}
	Fn1893(m, b, f)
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
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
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
	b5 = Fn2170(m, b, 16966638, l)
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
	Fn2144(m, c)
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
	Fn2144(m, l)
	a = m.M
	d = n
	goto a
T:
	z = 0
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bT, 16947399)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
	n = I
	goto d
}
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, T, U, V, l, n, f, W, X, Y, o, k, p, Z, aH, c int32
	var h, q, aa, aI, b, e, d, aJ, aK, aL, r, aM, aN, aO, s, ab int32
	var i, t, aP, aQ, aR, u, aS, aT, aU, v, ac, w, x, aV, aW, y int32
	var ad, ae, z, A, aX, aY, af, ag, ah, B, C, aZ, a0, ai, aj, ak int32
	var al, D, E, F, G, am, a1, a2, a3, H, a4, an, ao, ap, aq, ar int32
	var I, J, a5, a6, as, at, au, av, K, L, a7, a8, aw, ax, N, O int32
	var P, ay, az, aA, aB, aC, Q, aD, aE, R, S, a9, ba, aF, aG, g int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j < l3 {
		l = j
		goto c
	}
	if l3 <= -1 {
		goto j
	}
	l = l3
c:
	n = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = l - f
	X = j + l2
	if n < X {
		goto k
	}
	Y = n
l:
	if l2 < 0 {
		goto m
	}
	o = l2
n:
	if W < o {
		g = n
		goto a
	}
	k = 1
	if f == 0 {
		g = k
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto o
	}
	if p&64 != 0 {
		goto p
	}
	Z = 28
q:
	c = l0 + Z
r:
	h = int32(uint32(p)>>2) & 7
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if q&32 == 0 {
		goto s
	}
	if q&64 != 0 {
		goto t
	}
	aa = 28
u:
	b = l1 + aa
v:
	e = int32(uint32(q)>>2) & 7
	if 0 < l4 {
		goto w
	}
	d = o
x:
	switch h + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+d<<2)))
	r = aL
d:
	switch e + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aO
e:
	if r != s {
		goto b
	}
	ab = -1
	i = f + ab
	t = d + i
	switch h + ab {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+t<<2)))
	u = aR
f:
	switch e + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	v = aU
g:
	if u != v {
		goto b
	}
	if h == e {
		goto G
	}
	if i < 2 {
		g = k
		goto a
	}
	switch h + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	switch e + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	aD = 4
	aE = f + -2
	R = d<<2 + c + aD
	S = b + aD
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if a9 != ba {
		goto b
	}
	aF = 4
	aG = aE + -1
	if aG != 0 {
		aE = aG
		R = R + aF
		S = S + aF
		goto L
	}
	g = k
a:
	return g
j:
	T = j + l3
	U = 0
	if U < T {
		goto M
	}
	V = U
N:
	l = V
	goto c
M:
	V = T
	goto N
k:
	Y = X
	goto l
m:
	o = Y
	goto n
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = aH
	goto r
p:
	Z = 20
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b = aI
	goto v
t:
	aa = 20
	goto u
w:
	d = W
	goto x
z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1))))
	r = aK
	goto d
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	r = aJ
	goto d
B:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = aN
	goto e
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = aM
	goto e
b:
	g = 0
	goto a
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t<<1))))
	u = aQ
	goto f
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	u = aP
	goto f
F:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	v = aT
	goto g
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	v = aS
	goto g
G:
	ax = h * f
	N = 0
	if ax == N {
		Q = N
		goto h
	}
	O = c + h*d
	P = b
	ay = ax
O:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if az != aA {
		goto P
	}
	aB = 1
	aC = ay + -1
	if aC != 0 {
		O = O + aB
		P = P + aB
		ay = aC
		goto O
	}
	Q = N
h:
	return base.B2i32(Q == 0)
I:
	ak = 2
	al = 1
	D = b + 4
	E = d<<(uint(al)%32) + c + ak
	F = b + ak
	G = b + al
	am = f + -2
Q:
	switch e + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	H = a3
i:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if H != a4 {
		goto b
	}
	an = 2
	ao = 1
	ap = am + -1
	if ap != 0 {
		D = D + 4
		E = E + an
		F = F + an
		G = G + ao
		am = ap
		goto Q
	}
	g = ao
	goto a
H:
	switch e + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	ah = f + -2
	B = d + c + 1
	C = b + 4
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aZ != a0 {
		goto b
	}
	ai = 1
	aj = ah + -1
	if aj != 0 {
		ah = aj
		B = B + ai
		C = C + 4
		goto V
	}
	g = ai
	goto a
U:
	ae = f + -2
	z = d + c + 1
	A = b + 2
W:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != aY {
		goto b
	}
	af = 1
	ag = ae + -1
	if ag != 0 {
		ae = ag
		z = z + af
		A = A + 2
		goto W
	}
	g = af
	goto a
T:
	ac = e ^ -1 + f
	w = c + (d + e)
	x = b + e
X:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aV != aW {
		goto b
	}
	y = 1
	ad = ac + -1
	if ad != 0 {
		ac = ad
		w = w + y
		x = x + y
		goto X
	}
	g = y
	goto a
R:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a2
	goto i
S:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	H = a1
	goto i
K:
	au = 2
	av = f + -2
	K = d<<(uint(au)%32) + c + 4
	L = b + au
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if a7 != a8 {
		goto b
	}
	aw = av + -1
	if aw != 0 {
		av = aw
		K = K + 4
		L = L + 2
		goto Y
	}
	g = k
	goto a
J:
	aq = 2
	ar = e ^ -1 + f
	I = c + (d<<(uint(aq)%32) + e<<(uint(aq)%32))
	J = b + e
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a5 != a6 {
		goto b
	}
	as = 1
	at = ar + -1
	if at != 0 {
		ar = at
		I = I + 4
		J = J + as
		goto Z
	}
	g = as
	goto a
P:
	Q = az - aA
	goto h
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn4245(m, 16835838, l2, 1, 3)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 20198636 {
		goto v
	}
	ac = 16920033
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(i))) = 16835838
	a6 = Fn4103(m, a3, 16847981, i)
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
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if t == be {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54]))) = bg + -1
	Fn2197(m, t)
	a = m.M
	f = t
y:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	B = f + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = f + -4
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bh&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = af
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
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
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bk, 16792598)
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
	Fn2144(m, b)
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
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	if r != 20198636 {
		goto D
	}
	ad = 16920033
E:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17001364
	*(*int32)(unsafe.Add(a, uint32(j))) = 16835838
	bd = Fn4103(m, ba, 16847981, j)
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
	ae = Fn4220(m, 20190240)
	a = m.M
	if ae != 0 {
		f = ae
		goto y
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto z
A:
	if C == 20190240 {
		goto e
	}
	if C == 20193232 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bL, 16798609)
	a = m.M
	goto a
B:
	am = 8
	an = *(*int32)(unsafe.Add(a, uint32(e+am)))
	bl = *(*int32)(unsafe.Add(a, uint32(k+am)))
	if an != bl {
		bm = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bm, 16898820)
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
	d = Fn1648(m, G)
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
	n = Fn1648(m, H)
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
	Fn2144(m, d)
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
	o = Fn1648(m, P)
	a = m.M
	if o == 0 {
		goto a
	}
	bF = 20198636
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if bG&32 != 0 {
		goto aa
	}
	if Q == 20193232 {
		goto ab
	}
	bH = Fn2627(m, Q, 20193232)
	a = m.M
	if bH == 0 {
		goto ac
	}
ab:
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bI, 16792923)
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
	Fn2144(m, o)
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
	if I == 20193232 {
		goto ae
	}
	bw = Fn2627(m, I, 20193232)
	a = m.M
	if bw == 0 {
		goto af
	}
ae:
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bx, 16792923)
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
	Fn2144(m, d)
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
	Fn2144(m, n)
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
	by = Fn1792(m, b, d, n)
	a = m.M
	J = by
	goto l
af:
	Fn4147(m, 16960634, 2799)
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
	aH = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = aH + 1
aj:
	bJ = Fn1792(m, b, o, bF)
	a = m.M
	R = bJ
	goto j
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto j
e:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	bM = Fn1785(m, e, c+4, c+12, c+8, aL)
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
	aU = 17002447
	aV = 20162240
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn4116(m, b2, aU)
	a = m.M
	goto a
o:
	b1 = Fn1785(m, e, c+4, c+12, c+8, 0)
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
	aU = 16811137
	aV = 20162216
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
	p = Fn1648(m, T)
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
	if V == 20193232 {
		goto aw
	}
	bU = Fn2627(m, V, 20193232)
	a = m.M
	if bU == 0 {
		goto ax
	}
aw:
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bV, 16792923)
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
	Fn2144(m, p)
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
	bW = Fn1792(m, b, p, U)
	a = m.M
	W = bW
	goto q
ax:
	Fn4147(m, 16960634, 2799)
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
	if Y == 20193232 {
		goto aB
	}
	bY = Fn2627(m, Y, 20193232)
	a = m.M
	if bY == 0 {
		goto aC
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bZ, 16792923)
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
	b0 = Fn1792(m, b, g, X)
	a = m.M
	Z = b0
	goto s
aC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto s
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = Fn2158(m, l1, a9, b+28)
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
		bb = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bb, 16847295)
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
	ac = 16931221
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
	bi = Fn4108(m, k, bh, 16857192, e+16)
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
	bo = base.B2i32(d == 20198636)
	if d == 20198636 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bp == 20225472 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bq, 16859658)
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
	bm = Fn12657(m, af, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, af)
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
	Fn2144(m, t)
	a = m.M
f:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+620)))
	bt = Fn2158(m, l1, bs, b+28)
	a = m.M
	if 0 <= bt {
		goto G
	}
	c = -1
	goto a
F:
	br = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ag = Fn1567(m, br, d)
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
	Fn2144(m, d)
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
	if i != 20198636 {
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
	Fn2144(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
c:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bL = Fn2158(m, l1, bK, b+28)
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
	ap = 16931221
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
	bA = Fn4108(m, l, bz, 16857192, f+16)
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
	bG = base.B2i32(h == 20198636)
	if h == 20198636 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bH == 20225472 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bI, 16859658)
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
	Fn2144(m, w)
	a = m.M
	goto c
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	bD = base.I32_div_s(bC-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	as = f + 32
	bE = Fn12657(m, as, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, as)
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
	bJ = Fn4699(m, l3, h)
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
		bM = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bM, 16847252)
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
	ay = 16931221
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
	bT = Fn4108(m, n, bS, 16857192, g+16)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = Fn4103(m, b2, 16983642, y)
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
	Fn2144(m, z)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b6 = Fn2158(m, l1, b5, b+28)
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
	bX = Fn12657(m, aB, 80, 16857148, g)
	a = m.M
	Fn4734(m, 16893317, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aC = -1
	aD = Fn1655(m, q)
	a = m.M
	if aD != aC {
		goto R
	}
	b4 = Fn4117(m)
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
		b8 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, b8, 16847205)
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
	b9 = Fn3723(m, aH, 16931221)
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
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = Fn4103(m, cd, 16983642, A)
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
	Fn2144(m, B)
	a = m.M
k:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	ch = Fn2158(m, l1, cg, b+28)
	a = m.M
	if 0 <= ch {
		goto T
	}
	c = -1
	goto a
S:
	aK = -1
	aL = Fn1655(m, P)
	a = m.M
	if aL != aK {
		goto U
	}
	cf = Fn4117(m)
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
	if o != 20198636 {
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
	Fn2144(m, o)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
d:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	cr = Fn2158(m, l1, cq, b+28)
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
	cj = Fn3723(m, aR, 16931221)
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
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = Fn4103(m, cn, 16983642, C)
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
	Fn2144(m, D)
	a = m.M
	goto d
Y:
	aT = -1
	aU = Fn1655(m, T)
	a = m.M
	if aU != aT {
		goto Z
	}
	cp = Fn4117(m)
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
	if p != 20198636 {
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
	Fn2144(m, p)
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
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cG, 16847170)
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
	ct = Fn3723(m, a0, 16931221)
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
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	cy = Fn4103(m, cx, 16983642, E)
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
	Fn2144(m, F)
	a = m.M
	goto e
ad:
	a2 = -1
	a3 = Fn1655(m, X)
	a = m.M
	if a3 != a2 {
		goto ae
	}
	cz = Fn4117(m)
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
	j = Fn4698(m, l3, 24)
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
	Fn2144(m, H)
	a = m.M
	c = Z
	goto a
}
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = Fn4103(m, bB, 16946347, c)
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
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = Fn4103(m, bF, 16946279, c+48)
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
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = Fn4103(m, bI, 16930043, c+16)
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
	an = 16886299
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
	bP = Fn4108(m, g, bO, 16857192, d+16)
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
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ds, 16877567)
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
	bT = Fn12657(m, aq, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, aq)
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
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dm, 16834787)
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
	c7 = Fn3172(m, o, 16967169)
	a = m.M
	if c7 == 0 {
		goto O
	}
	bp = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[5]))
	c9 = Fn4103(m, c8, 16834708, bp)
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
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cV, 16916417)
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
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cu, 16834634)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b7, 16834572)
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
	if as == 20198636 {
		b = ar
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bX == 20150792 {
		b = ar
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bZ, 16919985)
	a = m.M
	b = bY
	goto a
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = Fn3624(m, bV)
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
	b2 = Fn3615(m, b1, 1)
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
	b9 = Fn3172(m, k, 16967169)
	a = m.M
	if b9 == 0 {
		goto aa
	}
	aB = 0
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = Fn4103(m, ca, 16834708, aB)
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
	if aH == 20198636 {
		t = H
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ck == 20150792 {
		t = H
		goto e
	}
ad:
	cl = Fn3624(m, J)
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
	aC = 16920033
	cc = Fn3172(m, k, aC)
	a = m.M
	if cc != 0 {
		F = aC
		goto f
	}
	aD = 16909273
	cd = Fn3172(m, k, aD)
	a = m.M
	if cd != 0 {
		F = aD
		goto f
	}
	aE = 16915469
	ce = Fn3172(m, k, aE)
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
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = Fn4103(m, cg, 16794648, s)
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
	cp = Fn3615(m, co, 0)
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
	cw = Fn3611(m, cv, 1)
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
	Q = 16920033
	e = *(*int32)(unsafe.Add(a, uint32(O+P)))
	R = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a0&64 == R {
		S = R
		goto w
	}
	cA = Fn12685(m, Q)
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
	cC = Fn12675(m, a2, Q, a1)
	a = m.M
	S = base.B2i32(cC == 0)
w:
	if S != 0 {
		Z = Q
		goto h
	}
	T = 16909273
	U = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a3&64 == U {
		V = U
		goto x
	}
	cD = Fn12685(m, T)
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
	cF = Fn12675(m, a5, T, a4)
	a = m.M
	V = base.B2i32(cF == 0)
x:
	if V != 0 {
		Z = T
		goto h
	}
	W = 16915469
	X = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a6&64 == X {
		Y = X
		goto y
	}
	cG = Fn12685(m, W)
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
	cI = Fn12675(m, a8, W, a7)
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
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cy, 17007320)
	a = m.M
	b = cx
	goto a
ak:
	aT = aU + 4
	goto aj
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = Fn4103(m, cK, 16794648, c+32)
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
	cO = Fn3615(m, cN, ba)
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
	cS = Fn3615(m, cR, 0)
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
	cX = Fn3172(m, n, 16967169)
	a = m.M
	if cX == 0 {
		goto aC
	}
	bl = 0
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	cZ = Fn4103(m, cY, 16834708, bl)
	a = m.M
	af = bl
z:
	m.G0 = x + 16
	b = af
	goto a
aC:
	bm = 16920033
	c0 = Fn3172(m, n, bm)
	a = m.M
	if c0 != 0 {
		ae = bm
		goto k
	}
	bn = 16909273
	c1 = Fn3172(m, n, bn)
	a = m.M
	if c1 != 0 {
		ae = bn
		goto k
	}
	bo = 16915469
	c2 = Fn3172(m, n, bo)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	c5 = Fn4103(m, c4, 16794648, x)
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
	bq = 16920033
	da = Fn3172(m, o, bq)
	a = m.M
	if da != 0 {
		ag = bq
		goto l
	}
	br = 16909273
	db = Fn3172(m, o, br)
	a = m.M
	if db != 0 {
		ag = br
		goto l
	}
	bs = 16915469
	dc = Fn3172(m, o, bs)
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
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	df = Fn4103(m, de, 16794648, y)
	a = m.M
	ah = dd
	goto s
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dg == 0 {
		dh = 0
		di = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, di, 16889494)
		a = m.M
		b = dh
		goto a
	}
	dj = Fn3615(m, bt, 0)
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
	dp = Fn3615(m, do, 0)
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
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn3615(m, i, l1)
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
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = 20309452
a:
	m.G0 = b + 32
	return n
C:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1 | aa
	A = 0
	bn = Fn2179(m, l0, b+28, 20290680, b+24)
	a = m.M
	if bn < A {
		j = A
		k = A
		l = A
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 0
	g = Fn2624(m, 20213584, o)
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
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bu = Fn850(m, B, 20217688, P, P, P)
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
	Fn2144(m, J)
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
	Fn2144(m, K)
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
	Q = 20217688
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
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	bz = Fn4108(m, B, by, 16878702, q+16)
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
	Fn2144(m, p)
	a = m.M
q:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = Q
	bD = Fn4133(m, B, bC, 16797469, q+48)
	a = m.M
	u = bB
	goto d
H:
	if f != 0 {
		goto N
	}
	d = 20309452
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
	if U == 20213584 {
		goto e
	}
	if U == 20214160 {
		goto e
	}
	bL = Fn2627(m, U, 20213584)
	a = m.M
	if bL != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bN = Fn2627(m, bM, 20214160)
	a = m.M
	if bN != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	t = -1
b:
	m.G0 = r + 16
	if t != 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aD == 20213584 {
		goto Q
	}
	bS = Fn2627(m, aD, 20213584)
	a = m.M
	if bS == 0 {
		goto R
	}
Q:
	bT = Fn2470(m, c, h)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2144(m, G)
	a = m.M
j:
	w = Fn3064(m, 17037333, b)
	a = m.M
	if w == 0 {
		goto k
	}
	Fn4107(m, l0, b3, w)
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
	Fn2144(m, w)
	a = m.M
k:
	m.G0 = Y + 16
	y = e
	z = d
	goto c
N:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto h
	}
	if 20 < uint32(f) {
		goto U
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	D = bF + f<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	if E == bE {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14]))) = bH + -1
	Fn2197(m, E)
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
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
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
	an = Fn4137(m)
	a = m.M
	if an != 0 {
		v = an
		goto W
	}
	goto t
s:
	am = Fn4222(m, 20216096, f)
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
	Fn2144(m, H)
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
	Fn2144(m, I)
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
	b5 = Fn859(m, av, b+12, 3, 0)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = aZ + 1
af:
	x = 20198636
	goto u
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bO != 20225472 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ax != -1 {
		aC = ax
		goto A
	}
ag:
	ay = Fn2165(m, h)
	a = m.M
	if ay != -1 {
		aC = ay
		goto A
	}
	s = Fn4125(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	if bP == az {
		goto ah
	}
	Fn4105(m, s)
	a = m.M
	t = -1
	goto b
A:
	bR = Fn2442(m, c, h, aC, r+12)
	a = m.M
	t = bR
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	bQ = Fn4103(m, az, 17037031, r)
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
	Fn2144(m, s)
	a = m.M
	t = V
	goto b
R:
	aE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aE == 20214160 {
		goto ai
	}
	bU = Fn2627(m, aE, 20214160)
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
	if bW != 20214160 {
		goto l
	}
	bX = Fn4225(m, c)
	a = m.M
	if bX != 0 {
		goto l
	}
	bY = Fn4225(m, h)
	a = m.M
	if bY == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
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
	b1 = Fn2470(m, c, h)
	a = m.M
	X = b1
	goto r
B:
	Fn4147(m, 16960608, 3121)
	a = m.M
	X = -1
	goto r
aa:
	b6 = Fn859(m, av, b+bl, 2, 0)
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
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bA, e, aj, ak, H, bB, al, I, J, bC, y, bD, am, bE, p, an int32
	var ao, q, z, ap, aq, ar, K, as, bF, bG, at, au, bH, r, bI, bJ int32
	var bK, bL, bM, h, A, n, bN, i, L, N, av, aw, ax, O, ay, bO int32
	var az, P, Q, aA, B, aB, bP, s, bQ, C, D, bR, bS, aC, j, aD int32
	var R, aE, aF, aG, E, bT, bU, S, aH, aI, aJ, aK, aL, aM, T, aN int32
	var bV, aO, bW, f, U, aP, aQ, t, bX, V, aR, aS, d, aT, aU, aV int32
	var bY, bZ, b0, b1, aW, u, b2, v, aX, aY, aZ, W, a0, a1, b3, b4 int32
	var b5, b6, o, a2, b7, b8, b9, k, a3, g, a4, X, a5, a6, ca, cb int32
	var cc, cd, ce, a7, a8, a9, cf, cg, ch, ci, w, cj, ba, Y, Z, bb int32
	var bc, bd, aa, be, ck, bf, ab, ac, ad, bg, cl, cm, x, F, bh, cn int32
	var co, cp, l, cq, cr, cs, ct, cu, cv, cw, G, bi, bj, b, bk, bl int32
	var cx, cy, cz, cA, cB, bm, ae, bn, bo, cC, cD, cE, cF, bp, cG, cH int32
	var cI, cJ, bq, af, br, bs, cK, cL, cM, cN, ag, bt, ah, bu, ai, bv int32
	var bw, bx, cO, cP, cQ, cR, by, bz, c int32
	_, _, _, _, _, _, _, _, _, _, _ = bZ, b4, cb, ce, cg, cv, cB, cD, cJ, cL, cP
	bA = m.G0
	e = bA - 64
	m.G0 = e
	if l1 != 20198636 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = aj + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20198636
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ak + 1
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 20198636
u:
	c = 0
a:
	m.G0 = e + 64
	return c
r:
	H = 0
	if l1 == H {
		h = H
		goto b
	}
	if l2 == 0 {
		h = H
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	if al&67108864 == 0 {
		goto v
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = Fn3721(m, J, 2)
	a = m.M
	if bC == I {
		goto w
	}
	y = J + 88
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	bE = *(*int32)(unsafe.Add(a, _consts[56]))
	p = Fn3052(m, 16924155)
	a = m.M
	if p == am {
		goto h
	}
	Fn4107(m, J, bE, p)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	q = 0
	Fn4119(m, 16924106, q)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if z == q {
		h = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		h = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		h = q
		goto b
	}
	Fn2144(m, z)
	a = m.M
	A = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bN = 0
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	if A == bN {
		goto x
	}
	if n == i {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if L != 0 {
		goto z
	}
	N = n
A:
	if N != i {
		goto B
	}
	Q = 1
l:
	if Q == 0 {
		goto C
	}
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aA {
		w = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
	w = l1
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	cj = 0
	ba = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ba {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ba + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 20198636
	c = cj
	goto a
b:
	A = h
	goto i
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if bH&64 != 0 {
		goto E
	}
	r = l1
F:
	bI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+84)))
	if -1 < bJ {
		goto e
	}
	if -1 < al {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if bK&1073741824 == 0 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if bL&64 == 0 {
		goto e
	}
	bM = Fn2627(m, r, l2)
	a = m.M
	A = bM
	goto i
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ar < 1 {
		h = I
		goto b
	}
	K = l2 + 16
	as = ar
G:
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	bG = Fn4118(m, l1, bF)
	a = m.M
	if bG != 0 {
		goto H
	}
	at = as + -1
	if at == 0 {
		h = I
		goto b
	}
	K = K + 4
	as = at
	goto G
H:
	A = 1
	goto i
e:
	h = base.B2i32(r == l2)
	goto b
E:
	r = au
	goto F
x:
	if n == i {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if Y != 0 {
		goto J
	}
	Z = n
K:
	if Z != i {
		goto L
	}
	ac = 1
m:
	if ac == 0 {
		goto M
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l2
	ad = -1
	bg = e + 32
	cl = 0
	cm = m.G0
	x = cm - 16
	m.G0 = x
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == cl {
		goto N
	}
	l = Fn2166(m, l1, 16796133)
	a = m.M
	if l != 0 {
		goto O
	}
	b = 0
c:
	m.G0 = x + 16
	if b == 0 {
		c = ad
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bk == 20216096 {
		goto P
	}
	bl = 12
	cx = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cy = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+bl)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cx
	cA = *(*int32)(unsafe.Add(a, _consts[12]))
	cB = Fn4103(m, cA, 16850789, e+16)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		c = ad
		goto a
	}
	ae = -1
	bn = bm + ae
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if bn != 0 {
		c = ae
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[59]))
	if bo == 0 {
		goto Q
	}
	cC = *(*int32)(unsafe.Add(a, _consts[60]))
	cD = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cC)
	a = m.M
Q:
	cE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	m.T0[cF].(func(*base.Module, int32))(m, b)
	a = m.M
	c = ae
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	B = -1
	aB = 1
	bP = m.G0
	s = bP - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e + 48
	bQ = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	if D == bQ {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63]))) = bS + -1
	Fn2197(m, D)
	a = m.M
	j = D
S:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	aD = aB
	R = j + 16
	aE = 0
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF + 4
	aG = 1
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE&aG != 0 {
		S = aG
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+85))))
	S = int32(uint32(bU&64) >> 6)
U:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	aI = aD + -1
	if aI != 0 {
		aD = aI
		R = R + 4
		aE = S
		goto T
	}
	if S == 0 {
		f = j
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = j + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = T
	aN = j + -4
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bV&3
	aO = aJ + 3824
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	f = j
n:
	m.G0 = s + 16
	if f == 0 {
		c = B
		goto a
	}
	U = 0
	aP = Fn3052(m, 17063712)
	a = m.M
	if aP == U {
		d = U
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
W:
	t = Fn2574(m, aP, f)
	a = m.M
	if t == 0 {
		d = U
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[61]))
	V = Fn864(m, bX, t)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		d = V
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		d = V
		goto f
	}
	Fn2144(m, t)
	a = m.M
	d = V
f:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, _consts[59]))
	if aV == 0 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
	bZ = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, bY)
	a = m.M
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	m.T0[b1].(func(*base.Module, int32))(m, f)
	a = m.M
o:
	if d == 0 {
		c = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aW != 0 {
		o = aW
		goto p
	}
	u = Fn4125(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn1401(m, b2&-2)
	a = m.M
	if v != 0 {
		goto Y
	}
	if u == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
Z:
	if v != 0 {
		o = v
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		c = B
		goto a
	}
	W = -1
	a0 = aZ + W
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = W
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a1 == 0 {
		goto aa
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[60]))
	b4 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, b3)
	a = m.M
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	m.T0[b6].(func(*base.Module, int32))(m, d)
	a = m.M
	c = W
	goto a
j:
	Q = P
	goto l
z:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ax < 1 {
		P = aw
		goto j
	}
	O = L + 16
	ay = ax
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if bO == i {
		goto ac
	}
	az = ay + -1
	if az == 0 {
		P = aw
		goto j
	}
	O = O + 4
	ay = az
	goto ab
ad:
	P = base.B2i32(i == 20217688)
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if av != 0 {
		N = av
		goto A
	}
	goto ad
ac:
	Q = 1
	goto l
ae:
	f = 0
	goto n
R:
	aC = Fn4222(m, 20216096, aB)
	a = m.M
	if aC != 0 {
		j = aC
		goto S
	}
	goto ae
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b9 == 20184124 {
		goto af
	}
	Fn4147(m, 16961259, 86)
	a = m.M
	g = 0
q:
	if g != 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		c = B
		goto a
	}
	X = -1
	a5 = a4 + X
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		c = X
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a6 == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	cb = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, ca)
	a = m.M
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+24)))
	m.T0[cd].(func(*base.Module, int32))(m, d)
	a = m.M
	c = X
	goto a
g:
	goto Z
Y:
	Fn4105(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = v
	*(*int32)(unsafe.Add(a, uint32(v+12))) = l0
	goto g
ag:
	ce = Fn1100(m, d, g)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		w = d
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		w = d
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a9 == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, _consts[60]))
	cg = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cf)
	a = m.M
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	m.T0[ci].(func(*base.Module, int32))(m, g)
	a = m.M
	w = d
	goto d
af:
	k = Fn4220(m, 20429180)
	a = m.M
	if k == 0 {
		g = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+16))) = b8 - b7&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(k+12))) = o
	Fn4215(m, k)
	a = m.M
	g = k
	goto q
M:
	by = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = by + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20198636
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto u
k:
	ac = ab
	goto m
J:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if bd < 1 {
		ab = bc
		goto k
	}
	aa = Y + 16
	be = bd
am:
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ck == i {
		goto an
	}
	bf = be + -1
	if bf == 0 {
		ab = bc
		goto k
	}
	aa = aa + 4
	be = bf
	goto am
ao:
	ab = base.B2i32(i == 20217688)
	goto k
L:
	bb = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	if bb != 0 {
		Z = bb
		goto K
	}
	goto ao
an:
	ac = 1
	goto m
N:
	bh = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if bh == 0 {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if cn != 0 {
		b = 0
		goto c
	}
ap:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, F, cp, 16920368)
	a = m.M
	b = co
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bg
	cq = Fn2184(m, l)
	a = m.M
	if cq != 0 {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	cv = Fn4108(m, F, cu, 16927714, x)
	a = m.M
	G = ct
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		b = G
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		b = G
		goto c
	}
	Fn2144(m, l)
	a = m.M
	b = G
	goto c
aq:
	cw = Fn868(m, F, l, 17037674, bg)
	a = m.M
	G = cw
	goto ar
P:
	bp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 < bp {
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	cJ = Fn4103(m, cI, 16942262, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		c = ad
		goto a
	}
	af = -1
	br = bq + af
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		c = af
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	if bs == 0 {
		goto at
	}
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	cL = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cK)
	a = m.M
at:
	cM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	m.T0[cN].(func(*base.Module, int32))(m, b)
	a = m.M
	c = af
	goto a
as:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
av:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	ai = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bv {
		c = ai
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	if bw != 0 {
		c = ai
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	if bx == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, _consts[60]))
	cP = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cO)
	a = m.M
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+24)))
	m.T0[cR].(func(*base.Module, int32))(m, b)
	a = m.M
	c = ai
	goto a
}
func Fn4009(m *base.Module, l0 int32) {
	return
}
func Fn4049(m *base.Module, l0 int32) int32 {
	a := m.M
	var b8, c, b9, ca, b, cb, cc, cd, aB, ce, i, r, s, aa, d, aC int32
	var cf, H, cg, I, ch, aD, J, ci, ab, j, aE, aF, aG, aH, ac, aI int32
	var aJ, aK, ad, aL, aM, cj, t, aN, ck, cl, ae, cm, cn, co, u, aO int32
	var aP, cp, aQ, v, af, e, aR, cq, K, cr, L, cs, aS, N, ct, ag int32
	var k, aT, aU, aV, aW, ah, aX, aY, aZ, ai, a0, a1, cu, w, a2, cv int32
	var cw, aj, cx, cy, cz, x, a3, a4, cA, a5, y, ak, f, a6, cB, O int32
	var cC, P, cD, a7, Q, cE, al, l, a8, a9, ba, bb, am, bc, bd, be int32
	var an, bf, bg, cF, z, bh, cG, cH, ao, cI, cJ, cK, R, bi, bj, bk int32
	var cL, n, bl, bm, A, ap, g, bn, cM, S, cN, T, cO, bo, U, cP int32
	var aq, o, bp, bq, br, bs, ar, bt, bu, bv, as, bw, bx, cQ, B, by int32
	var cR, cS, at, cT, cU, cV, C, bz, bA, cW, bB, D, au, h, bC, cX int32
	var V, cY, W, cZ, bD, X, c0, av, p, bE, bF, bG, bH, aw, bI, bJ int32
	var bK, ax, bL, bM, c1, E, bN, c2, c3, ay, c4, c5, c6, F, bO, bP int32
	var c7, bQ, q, bR, bS, bT, bU, bV, bW, bX, bY, c8, c9, bZ, da, db int32
	var dc, b0, az, dd, b1, Y, b2, b3, de, df, b4, Z, b5, b6, G int32
	var b7, aA int64
	_, _, _, _, _, _, _, _, _, _, _ = cc, cn, co, cy, cz, cJ, cK, cU, cV, c5, c6
	b8 = m.G0
	c = b8 - 16
	m.G0 = c
	if l0 == 0 {
		goto x
	}
	if l0 != 20198636 {
		goto y
	}
x:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ca, 16958685)
	a = m.M
	G = b9
m:
	m.G0 = c + 16
	return G
y:
	b = Fn2359(m, 1, 24)
	a = m.M
	if b == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = Fn1132(m, cb)
		a = m.M
		G = 0
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(cd+84)))
	if aB&1073741824 != 0 {
		goto u
	}
	if -1 < aB {
		goto z
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+87))))
	if ce&64 != 0 {
		goto u
	}
z:
	i = Fn2166(m, l0, 16917849)
	a = m.M
	if i != 0 {
		goto A
	}
	q = 16913243
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bR == 0 {
		goto B
	}
	Fn2361(m, bR)
	a = m.M
B:
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bS == 0 {
		goto C
	}
	Fn2361(m, bS)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bT == 0 {
		goto D
	}
	Fn2361(m, bT)
	a = m.M
D:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bU == 0 {
		goto E
	}
	Fn2361(m, bU)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bV == 0 {
		goto F
	}
	Fn2361(m, bV)
	a = m.M
F:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	bX = q
G:
	Fn2361(m, b)
	a = m.M
	bY = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[64]))
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = c9 + 88
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	Fn4116(m, c8, bX)
	a = m.M
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = dc + 88
	az = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = db
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(az+32))) = uint8(dd)
	b1 = az + 28
	Y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = da
	if Y == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto n
	}
	Fn2144(m, Y)
	a = m.M
n:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = df + 88
	Z = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = az
	if Z == de {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto o
	}
	Fn2144(m, Z)
	a = m.M
o:
	G = bY
	goto m
u:
	bW = Fn4050(m, b, l0)
	a = m.M
	if bW == 0 {
		G = b
		goto m
	}
	bX = bW
	goto G
A:
	r = 1
	s = Fn2166(m, i, 16966629)
	a = m.M
	if s == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	aa = 0
	d = Fn3114(m, s, c+12)
	a = m.M
	if d == aa {
		u = aa
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d&3 == 0 {
		j = d
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cf != 0 {
		goto H
	}
	aN = d - d
I:
	if aC == aN {
		goto J
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cl, 16867209)
	a = m.M
	u = ck
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = u
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		aQ = u
		goto K
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto L
	}
	Fn2144(m, s)
	a = m.M
L:
	cp = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = cp
K:
	if aQ == 0 {
		n = r
		goto b
	}
	v = Fn2166(m, i, 16966590)
	a = m.M
	if v == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	af = 0
	e = Fn3114(m, v, c+12)
	a = m.M
	if e == af {
		x = af
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&3 == 0 {
		k = e
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cq != 0 {
		goto M
	}
	a2 = e - e
N:
	if aR == a2 {
		goto O
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cw, 16867209)
	a = m.M
	x = cv
q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		a5 = x
		goto P
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto Q
	}
	Fn2144(m, v)
	a = m.M
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a5 = cA
P:
	if a5 == 0 {
		n = r
		goto b
	}
	y = Fn2166(m, i, 16966638)
	a = m.M
	if y == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ak = 0
	f = Fn3114(m, y, c+12)
	a = m.M
	if f == ak {
		R = ak
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&3 == 0 {
		l = f
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cB != 0 {
		goto R
	}
	bh = f - f
S:
	if a6 == bh {
		goto T
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cH, 16867209)
	a = m.M
	R = cG
r:
	bi = b + 12
	*(*int32)(unsafe.Add(a, uint32(bi))) = R
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto v
	}
	Fn2144(m, y)
	a = m.M
v:
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	n = base.B2i32(cL == 0)
b:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto w
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	if n == 0 {
		goto U
	}
	q = 16790470
	goto a
J:
	ae = Fn2358(m, aC+1)
	a = m.M
	if ae != 0 {
		goto V
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = Fn1132(m, cm)
	a = m.M
	u = aa
	goto p
f:
	aN = t - d
	goto I
c:
	aE = j + -5
	aF = j + -4
W:
	aG = 4
	aH = aE + aG
	ac = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = ac
		goto W
	}
	aK = aH
	ad = ac
X:
	aL = 1
	aM = aK + aL
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cj != 0 {
		aK = aM
		ad = ad + aL
		goto X
	}
	t = aM
	goto f
H:
	H = d + 1
	if H&3 == 0 {
		j = H
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cg == 0 {
		t = H
		goto f
	}
	I = d + 2
	if I&3 == 0 {
		j = I
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch == 0 {
		t = I
		goto f
	}
	aD = 3
	J = d + aD
	if J&aD == 0 {
		j = J
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ci == 0 {
		t = J
		goto f
	}
	ab = d + 4
	if ab&3 != 0 {
		t = ab
		goto f
	}
	j = ab
	goto c
V:
	co = Fn12680(m, ae, d)
	a = m.M
	u = ae
	goto p
O:
	aj = Fn2358(m, aR+1)
	a = m.M
	if aj != 0 {
		goto Y
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1132(m, cx)
	a = m.M
	x = af
	goto q
g:
	a2 = w - e
	goto N
d:
	aT = k + -5
	aU = k + -4
Z:
	aV = 4
	aW = aT + aV
	ah = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = ah
		goto Z
	}
	aZ = aW
	ai = ah
aa:
	a0 = 1
	a1 = aZ + a0
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cu != 0 {
		aZ = a1
		ai = ai + a0
		goto aa
	}
	w = a1
	goto g
M:
	K = e + 1
	if K&3 == 0 {
		k = K
		goto d
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cr == 0 {
		w = K
		goto g
	}
	L = e + 2
	if L&3 == 0 {
		k = L
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cs == 0 {
		w = L
		goto g
	}
	aS = 3
	N = e + aS
	if N&aS == 0 {
		k = N
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ct == 0 {
		w = N
		goto g
	}
	ag = e + 4
	if ag&3 != 0 {
		w = ag
		goto g
	}
	k = ag
	goto d
Y:
	cz = Fn12680(m, aj, e)
	a = m.M
	x = aj
	goto q
T:
	ao = Fn2358(m, a6+1)
	a = m.M
	if ao != 0 {
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = Fn1132(m, cI)
	a = m.M
	R = ak
	goto r
h:
	bh = z - f
	goto S
e:
	a8 = l + -5
	a9 = l + -4
ac:
	ba = 4
	bb = a8 + ba
	am = a9 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = -2139062144
	if (16843008-bc|bc)&bd == bd {
		a8 = bb
		a9 = am
		goto ac
	}
	be = bb
	an = am
ad:
	bf = 1
	bg = be + bf
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cF != 0 {
		be = bg
		an = an + bf
		goto ad
	}
	z = bg
	goto h
R:
	O = f + 1
	if O&3 == 0 {
		l = O
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cC == 0 {
		z = O
		goto h
	}
	P = f + 2
	if P&3 == 0 {
		l = P
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cD == 0 {
		z = P
		goto h
	}
	a7 = 3
	Q = f + a7
	if Q&a7 == 0 {
		l = Q
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cE == 0 {
		z = Q
		goto h
	}
	al = f + 4
	if al&3 != 0 {
		z = al
		goto h
	}
	l = al
	goto e
ab:
	cK = Fn12680(m, ao, f)
	a = m.M
	R = ao
	goto r
U:
	A = Fn2166(m, l0, 16899916)
	a = m.M
	if A == 0 {
		q = 16913165
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ap = 0
	g = Fn3114(m, A, c+12)
	a = m.M
	if g == ap {
		C = ap
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&3 == 0 {
		o = g
		goto i
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cM != 0 {
		goto ae
	}
	by = g - g
af:
	if bn == by {
		goto ag
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cS, 16867209)
	a = m.M
	C = cR
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		bB = C
		goto ah
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto ai
	}
	Fn2144(m, A)
	a = m.M
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bB = cW
ah:
	if bB != 0 {
		goto aj
	}
	q = 16930236
	goto a
ag:
	at = Fn2358(m, bn+1)
	a = m.M
	if at != 0 {
		goto ak
	}
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = Fn1132(m, cT)
	a = m.M
	C = ap
	goto s
j:
	by = B - g
	goto af
i:
	bp = o + -5
	bq = o + -4
al:
	br = 4
	bs = bp + br
	ar = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = ar
		goto al
	}
	bv = bs
	as = ar
am:
	bw = 1
	bx = bv + bw
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cQ != 0 {
		bv = bx
		as = as + bw
		goto am
	}
	B = bx
	goto j
ae:
	S = g + 1
	if S&3 == 0 {
		o = S
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cN == 0 {
		B = S
		goto j
	}
	T = g + 2
	if T&3 == 0 {
		o = T
		goto i
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cO == 0 {
		B = T
		goto j
	}
	bo = 3
	U = g + bo
	if U&bo == 0 {
		o = U
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cP == 0 {
		B = U
		goto j
	}
	aq = g + 4
	if aq&3 != 0 {
		B = aq
		goto j
	}
	o = aq
	goto i
ak:
	cV = Fn12680(m, at, g)
	a = m.M
	C = at
	goto s
aj:
	D = Fn2166(m, l0, 16784748)
	a = m.M
	if D == 0 {
		q = 16913115
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	au = 0
	h = Fn3114(m, D, c+12)
	a = m.M
	if h == au {
		F = au
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h&3 == 0 {
		p = h
		goto k
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cX != 0 {
		goto an
	}
	bN = h - h
ao:
	if bC == bN {
		goto ap
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c3, 16867209)
	a = m.M
	F = c2
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = F
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		bQ = F
		goto aq
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto ar
	}
	Fn2144(m, D)
	a = m.M
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bQ = c7
aq:
	if bQ != 0 {
		G = b
		goto m
	}
	q = 16784771
	goto a
ap:
	ay = Fn2358(m, bC+1)
	a = m.M
	if ay != 0 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = Fn1132(m, c4)
	a = m.M
	F = au
	goto t
l:
	bN = E - h
	goto ao
k:
	bE = p + -5
	bF = p + -4
at:
	bG = 4
	bH = bE + bG
	aw = bF + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aw
		goto at
	}
	bK = bH
	ax = aw
au:
	bL = 1
	bM = bK + bL
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c1 != 0 {
		bK = bM
		ax = ax + bL
		goto au
	}
	E = bM
	goto l
an:
	V = h + 1
	if V&3 == 0 {
		p = V
		goto k
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cY == 0 {
		E = V
		goto l
	}
	W = h + 2
	if W&3 == 0 {
		p = W
		goto k
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cZ == 0 {
		E = W
		goto l
	}
	bD = 3
	X = h + bD
	if X&bD == 0 {
		p = X
		goto k
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if c0 == 0 {
		E = X
		goto l
	}
	av = h + 4
	if av&3 != 0 {
		E = av
		goto l
	}
	p = av
	goto k
as:
	c6 = Fn12680(m, ay, h)
	a = m.M
	F = ay
	goto t
}
func Fn4507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, g, Q, a6, h, A, i, R, p, S, e, c, T, U, B, V int32
	var W, X, Y, q, j, Z, r, a7, a8, aa, a9, ba, C, ab, ac, ad int32
	var ae, af, D, E, ag, ah, bb, ai, aj, s, bc, t, ak, al, am, F int32
	var an, ao, ap, aq, u, k, ar, v, bd, be, as, bf, bg, G, at, au int32
	var av, aw, ax, H, I, ay, az, bh, aA, aB, w, bi, aC, aD, aE, aF int32
	var bj, bk, bl, x, bm, aG, l, bn, n, aH, aI, b, bo, J, bp, y int32
	var bq, aJ, aK, br, bs, bt, aL, bu, aM, aN, K, d, L, N, O, aO int32
	var bv, bw, z, aP, aQ, P, aR, aS, o, aT, aU, bx, aV, aW, by, aX int32
	var bz, aY, bA, bB, aZ, bC, a0, bD, bE, bF, a1, a2, a3, bG, bH, bI int32
	var a4, f int32
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	Q = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = a6 & -2
	A = *(*int32)(unsafe.Add(a, uint32(h+112)))
	i = *(*int32)(unsafe.Add(a, uint32(A+68)))
	R = i + Q
	p = h + 128
	S = l2 - p
	e = S >> 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	T = e * c
	U = R + T
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(c) < 3 {
		s = B
		goto f
	}
	V = c + -2
	W = 3
	X = V & W
	if uint32((c+-3)&255) < uint32(W) {
		ad = Q
		ae = U
		af = B
		goto o
	}
	Y = i + T
	q = 0
	j = 32
	Z = B
p:
	r = Y + q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	aa = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+aa))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	C = int32(int64(a7<<(uint(j)%32)) | int64(int32(int64(a8<<(uint(j+-8)%32))|int64(int32(int64(a9<<(uint(j+-16)%32))|int64(int32(int64(ba<<(uint(j+-24)%32))|int64(Z))))))))
	ab = q + aa
	if V&-4 != ab {
		q = ab
		j = j + 32
		Z = C
		goto p
	}
	if X == 0 {
		s = C
		goto f
	}
	ac = q + 6
	ad = ac
	ae = ac + Y
	af = C
o:
	D = ad<<3 + -8
	E = ae + 1
	ag = af
	ah = X
q:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = int32(int64(bb<<(uint(D)%32)) | int64(ag))
	aj = ah + -1
	if aj != 0 {
		D = D + 8
		E = E + 1
		ag = ai
		ah = aj
		goto q
	}
	s = ai
f:
	if s != 0 {
		goto r
	}
	t = -1
s:
	ak = l3 - p
	al = ak >> 1 * c
	am = R + al
	F = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(c) < 3 {
		w = F
		goto g
	}
	an = c + -2
	ao = 3
	ap = an & ao
	if uint32((c+-3)&255) < uint32(ao) {
		av = 2
		aw = am
		ax = F
		goto t
	}
	aq = i + al
	u = 0
	k = 32
	ar = F
u:
	v = aq + u
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	as = 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v+as))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	G = int32(int64(bd<<(uint(k)%32)) | int64(int32(int64(be<<(uint(k+-8)%32))|int64(int32(int64(bf<<(uint(k+-16)%32))|int64(int32(int64(bg<<(uint(k+-24)%32))|int64(ar))))))))
	at = u + as
	if an&-4 != at {
		u = at
		k = k + 32
		ar = G
		goto u
	}
	if ap == 0 {
		w = G
		goto g
	}
	au = u + 6
	av = au
	aw = au + aq
	ax = G
t:
	H = av<<3 + -8
	I = aw + 1
	ay = ax
	az = ap
v:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = int32(int64(bh<<(uint(H)%32)) | int64(ay))
	aB = az + -1
	if aB != 0 {
		H = H + 8
		I = I + 1
		ay = aA
		az = aB
		goto v
	}
	w = aA
g:
	if w != 0 {
		goto w
	}
	aC = -1
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC != t {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p+ak))))
	if aE == 244 {
		goto h
	}
	if aE != 128 {
		goto b
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(A+72)))
	if aF == 0 {
		goto y
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aF+e))))
	x = bj
z:
	if -1 < base.I32_extend8_s(x) {
		K = x
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if bm == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aG != 0 {
		b = aG
		goto j
	}
	l = Fn4125(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Fn1401(m, bn&-2)
	a = m.M
	if n != 0 {
		goto A
	}
	if l == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
B:
	if n != 0 {
		b = n
		goto j
	}
	f = -1
a:
	m.G0 = g + 16
	return f
r:
	bc = *(*int32)(unsafe.Add(a, uint32(h+44)))
	t = s + bc + -2
	goto s
w:
	bi = *(*int32)(unsafe.Add(a, uint32(h+44)))
	aC = w + bi + -2
	goto x
b:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i+e*bG+1))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bI == 237 {
		goto C
	}
	a4 = bH
D:
	f = a4 & 255
	goto a
y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[65]))))
	x = bk | bl
	goto z
i:
	if K&255 == 0 {
		goto b
	}
	d = Fn1648(m, t)
	a = m.M
	if d != 0 {
		goto E
	}
	f = -1
	goto a
d:
	K = x & 127
	goto i
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if bo == 0 {
		goto d
	}
	J = l0 + 52
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 5
	y = l0 + 48
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
F:
	aK = b + 20
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	br = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, br, b, 2, 20198636)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	aL = -1
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bu + aL
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if bt != 0 {
		f = aL
		goto a
	}
	goto d
c:
	goto B
A:
	Fn4105(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = n
	*(*int32)(unsafe.Add(a, uint32(n+12))) = l1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	L = p + S
	N = K
G:
	O = N & 255
	if uint32(O) < 16 {
		goto H
	}
	aO = 4
	bv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aO)%32)))+uint32(_consts[66]))))
	z = bv + aO
I:
	aP = base.I32_rotl(int32(-2), z)
	aQ = Fn4501(m, aD, l0, g+8, -2147483646, base.I32_extend8_s(z), 5)
	a = m.M
	if aQ == 0 {
		goto l
	}
	if -1 < aQ {
		goto J
	}
	P = -1
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		f = P
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		f = P
		goto a
	}
	Fn2144(m, d)
	a = m.M
	f = P
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
H:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[66]))))
	z = bw
	goto I
l:
	a1 = N & aP
	if a1&255 != 0 {
		N = a1
		goto G
	}
	goto K
J:
	o = *(*int32)(unsafe.Add(a, uint32(h+112)))
	aT = *(*int32)(unsafe.Add(a, uint32(o+72)))
	if aT == 0 {
		goto L
	}
	aU = aT + e
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = bx & aP
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	if aV&255 == 0 {
		goto m
	}
e:
	goto l
m:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if by != 253 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o+68)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+e*bz+1))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[67]))))
	if bA == 0 {
		goto n
	}
	bB = 9
	*(*uint16)(unsafe.Add(a, uint32(L+2))) = uint16(bB)
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+68)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ + e*bC + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bD != 237 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o+76)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+e))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bF)
	goto e
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o+21))))
	if int32(1)<<(uint(z)%32)&aW != aW {
		goto e
	}
	goto m
C:
	a4 = -19
	goto D
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, b, cb, cc, cd, ce, f, e, at, au, av, aw, ax, ay, L, az int32
	var cf, c, N, cg, aA, aB, O, ch, aC, v, ci, cj, ck, cl, cm, cn int32
	var co, cp, aD, cq, P, q, Q, cr, R, cs, ct, aE, aF, cu, aG, w int32
	var aH, aI, x, cv, k, l, aJ, aK, r, aL, S, cw, aM, y, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aN, cF, T, aO, aP, n, U, aQ, aR, cG int32
	var cH, aS, V, aT, cI, aU, z, aV, aW, h, A, aX, W, cJ, aY, B int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, X, a0, a1, o, Y, a2 int32
	var a3, cT, cU, a4, Z, a5, cV, a6, C, a7, a8, i, D, aa, a9, cW int32
	var s, cX, cY, ab, ba, bb, bc, bd, E, be, bf, cZ, bg, c0, bh, F int32
	var bi, bj, bk, bl, ac, bm, ad, bn, bo, t, c1, c2, bp, bq, j, br int32
	var ae, bs, af, bt, bu, bv, c3, c4, ag, c5, G, bw, bx, by, ah, bz int32
	var ai, bA, bB, bC, bD, c6, bE, bF, H, bG, aj, ak, al, bH, bI, bJ int32
	var am, bK, c7, bL, an, ao, c8, d, u, bM, bN, c9, I, da, db, dc int32
	var J, bO, bP, dd, bQ, bR, de, df, dg, bS, bT, ap, bU, bV, bW, K int32
	var bX, bY, aq, bZ, b0, b1, b2, dh, g, b3, di, dj, b4, dk, ar, b5 int32
	var b6, dl, b7, dm, as, b8, b9, p int32
	_, _, _, _, _ = ce, cm, cB, cO, dg
	ca = m.G0
	b = ca - 32
	m.G0 = b
	cb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&16 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	cd = *(*int32)(unsafe.Add(a, _consts[12]))
	ce = Fn4103(m, cd, 16977092, b)
	a = m.M
	p = -1
b:
	m.G0 = b + 32
	return p
N:
	f = Fn2362(m, 12)
	a = m.M
	if f == 0 {
		goto O
	}
	e = Fn2362(m, 8208)
	a = m.M
	if e != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
u:
	Fn2365(m, f)
	a = m.M
O:
	cf = Fn4137(m)
	a = m.M
	c = cf
Q:
	if c == 0 {
		p = -1
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	cg = *(*int32)(unsafe.Add(a, _consts[68]))
	if l0 != cg {
		r = N
		goto c
	}
	aA = 0
	aB = 20299824
	O = b + 28
	ch = m.G0
	aC = 16
	v = ch - aC
	m.G0 = v
	ci = *(*int32)(unsafe.Add(a, _consts[69]))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&aC != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	cm = Fn4103(m, cl, 17050044, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	P = -1
v:
	m.G0 = v + 16
	if P < 0 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		k = aA
		l = q
		goto x
	}
	if q == 20198636 {
		k = aA
		l = q
		goto x
	}
	Q = 0
	cr = Fn2158(m, q, 20288696, b+24)
	a = m.M
	if cr < Q {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		x = Q
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+87))))
	if ct&16 == 0 {
		x = Q
		goto e
	}
	aE = Fn3114(m, R, 0)
	a = m.M
	if aE != 0 {
		x = aE
		goto e
	}
w:
	aF = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cu + 88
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
	x = 0
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = x
	l = cv
x:
	if l == 0 {
		r = k
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		r = k
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		r = k
		goto c
	}
	Fn2144(m, l)
	a = m.M
	r = k
c:
	aL = 20297172
	S = b + 28
	cw = m.G0
	aM = 16
	y = cw - aM
	m.G0 = y
	cx = *(*int32)(unsafe.Add(a, _consts[70]))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if cy&aM != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[12]))
	cB = Fn4103(m, cA, 17050044, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	T = -1
y:
	m.G0 = y + 16
	if T < 0 {
		V = N
		goto g
	}
	aO = 17063712
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP != 0 {
		goto T
	}
	h = 0
	A = aO
h:
	aX = 20297196
	W = b + 28
	cJ = m.G0
	aY = 16
	B = cJ - aY
	m.G0 = B
	cK = *(*int32)(unsafe.Add(a, _consts[71]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if cL&aY != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	cO = Fn4103(m, cN, 17050044, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	X = -1
z:
	m.G0 = B + 16
	if X < 0 {
		Z = 0
		goto i
	}
	a0 = 17063712
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a1 != 0 {
		goto V
	}
	i = 0
	D = a0
j:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	a9 = 16
	cW = m.G0
	s = cW - a9
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = 20198636
	cX = Fn5019(m, 16925345, 16984738, s)
	a = m.M
	if cX < aa {
		ab = aa
		goto W
	}
	cY = Fn84(m, l0, 256, l1, r, A, D, l2, b+20, b+a9, c)
	a = m.M
	ab = cY
W:
	m.G0 = s + 16
	if h == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
m:
	if ab != 0 {
		goto X
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cZ != 11 {
		bk = -1
		goto Y
	}
	bg = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = c0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if F == bg {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto n
	}
	Fn2144(m, F)
	a = m.M
n:
	bk = 11
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == 0 {
		goto Z
	}
	ac = bl
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	Fn2365(m, ac)
	a = m.M
	if bm != 0 {
		ac = bm
		goto aa
	}
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo
	if bo != 0 {
		goto A
	}
	Fn2144(m, ad)
	a = m.M
A:
	Fn2365(m, c)
	a = m.M
	p = bk
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8192
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	at = e + 16
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
	au = 8
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e+au))) = av
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(f+aw))) = e
	*(*int32)(unsafe.Add(a, uint32(e+aw))) = (e+23)&-8 - at
	ax = Fn1558(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+au))) = ax
	if ax != 0 {
		c = f
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		goto u
	}
	L = ay
ab:
	az = *(*int32)(unsafe.Add(a, uint32(L+8)))
	Fn2365(m, L)
	a = m.M
	if az != 0 {
		L = az
		goto ab
	}
	goto u
R:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(cp+3840)))
	if aD == 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = cn
		goto v
	}
	cq = Fn1799(m, aD, aB, O)
	a = m.M
	P = cq
	goto v
g:
	aT = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = cI + 88
	z = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	if z == aT {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto o
	}
	Fn2144(m, z)
	a = m.M
o:
	h = V
	A = 17063712
	goto h
S:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(cE+3840)))
	if aN == 0 {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = cC
		goto y
	}
	cF = Fn1799(m, aN, aL, S)
	a = m.M
	T = cF
	goto y
T:
	n = Fn2152(m, aP)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aR
	if aR != 0 {
		goto B
	}
	Fn2144(m, U)
	a = m.M
B:
	if n == 0 {
		V = 0
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if cH&16 == 0 {
		h = n
		A = aO
		goto h
	}
	aS = Fn3114(m, n, 0)
	a = m.M
	if aS != 0 {
		h = n
		A = aS
		goto h
	}
	V = n
	goto g
i:
	a5 = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = cV + 88
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	if C == a5 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto p
	}
	Fn2144(m, C)
	a = m.M
p:
	i = Z
	D = 17063712
	goto j
U:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cR+3840)))
	if aZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = cP
		goto z
	}
	cS = Fn1799(m, aZ, aX, W)
	a = m.M
	X = cS
	goto z
V:
	o = Fn2152(m, a1)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3
	if a3 != 0 {
		goto C
	}
	Fn2144(m, Y)
	a = m.M
C:
	if o == 0 {
		Z = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if cU&16 == 0 {
		i = o
		D = a0
		goto j
	}
	a4 = Fn3114(m, o, 0)
	a = m.M
	if a4 != 0 {
		i = o
		D = a4
		goto j
	}
	Z = o
	goto i
X:
	t = Fn3052(m, 16965734)
	a = m.M
	if t != 0 {
		goto ac
	}
	j = 0
ad:
	if j != 0 {
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br == 0 {
		goto af
	}
	ae = br
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	Fn2365(m, ae)
	a = m.M
	if bs != 0 {
		ae = bs
		goto ag
	}
af:
	af = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto D
	}
	Fn2144(m, af)
	a = m.M
D:
	Fn2365(m, c)
	a = m.M
	p = -1
	goto b
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bv == 20198044 {
		goto E
	}
	c3 = Fn2627(m, bv, 20198044)
	a = m.M
	if c3 != 0 {
		goto E
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	ag = 0
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = Fn4839(m, ab, l1, ag, ag, l2, c, c5, 1)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
ai:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by == 0 {
		goto aj
	}
	ah = by
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	Fn2365(m, ah)
	a = m.M
	if bz != 0 {
		ah = bz
		goto ak
	}
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB
	if bB != 0 {
		goto F
	}
	Fn2144(m, ai)
	a = m.M
F:
	Fn2365(m, c)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto G
	}
	Fn2144(m, j)
	a = m.M
G:
	if G != 0 {
		goto al
	}
	c6 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = bE + 88
	H = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c6
	bG = *(*int32)(unsafe.Add(a, uint32(H+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if ak != 0 {
		goto am
	}
	al = bG
an:
	if al != aj {
		goto ao
	}
	ao = 1
H:
	if ao == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn3165(m, c8, 1)
	a = m.M
	if d == 0 {
		goto a
	}
	u = Fn2167(m, H, 20293544)
	a = m.M
	if u != 0 {
		goto ap
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN == 0 {
		goto d
	}
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		goto I
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bV
	if bV != 0 {
		goto I
	}
	Fn2144(m, ap)
	a = m.M
I:
	bW = bE + 88
	K = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	if K == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto q
	}
	Fn2144(m, K)
	a = m.M
q:
	p = -1
	goto b
ac:
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn4359(m, c1, t)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto J
	}
	Fn2144(m, t)
	a = m.M
J:
	j = c2
	goto ad
E:
	c4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ag = c4
	goto ah
al:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto K
	}
	Fn2144(m, aq)
	a = m.M
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto L
	}
	Fn2144(m, G)
	a = m.M
L:
	dh = m.G0
	g = dh - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	di = Fn4110(m, b3)
	a = m.M
	dj = Fn5009(m, 20299796, g+8)
	a = m.M
	if -1 < dj {
		goto aq
	}
	Fn4127(m)
	a = m.M
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b4 == 0 {
		goto r
	}
	dk = Fn1327(m, b4)
	a = m.M
	if -1 < dk {
		goto ar
	}
	Fn4127(m)
	a = m.M
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b6
	if b6 != 0 {
		goto r
	}
	Fn2144(m, ar)
	a = m.M
r:
	dl = Fn5009(m, 20299852, g+12)
	a = m.M
	if -1 < dl {
		goto as
	}
	Fn4127(m)
	a = m.M
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b7 == 0 {
		goto s
	}
	dm = Fn1327(m, b7)
	a = m.M
	if -1 < dm {
		goto at
	}
	Fn4127(m)
	a = m.M
at:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b9
	if b9 != 0 {
		goto s
	}
	Fn2144(m, as)
	a = m.M
s:
	Fn4100(m, b3, di)
	a = m.M
	m.G0 = g + 16
	p = 0
	goto b
t:
	ao = an
	goto H
am:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bJ < 1 {
		an = bI
		goto t
	}
	am = ak + 16
	bK = bJ
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c7 == aj {
		goto av
	}
	bL = bK + -1
	if bL == 0 {
		an = bI
		goto t
	}
	am = am + 4
	bK = bL
	goto au
aw:
	an = base.B2i32(aj == 20217688)
	goto t
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bH != 0 {
		al = bH
		goto an
	}
	goto aw
av:
	ao = 1
	goto H
d:
	Fn2144(m, d)
	a = m.M
	goto a
ap:
	c9 = m.G0
	I = c9 - 16
	m.G0 = I
	da = Fn1653(m, u, I+12)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if db == 0 {
		J = da
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, dc, 16791302)
	a = m.M
	J = -1
ax:
	m.G0 = I + 16
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	Fn2144(m, u)
	a = m.M
M:
	if J < 1 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J <= dd {
		goto az
	}
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR == 0 {
		goto d
	}
	goto a
az:
	de = *(*int32)(unsafe.Add(a, uint32(d+12)))
	df = *(*int32)(unsafe.Add(a, uint32(de+J<<2+-4)))
	dg = Fn2171(m, H, 20300620, df)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = Fn4244(m, l1, l2, r, l3, 20431152, 1, 3, r, r, b+108)
	a = m.M
	if aq == r {
		l = r
		goto b
	}
	A = aq
E:
	B = 0
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = Fn516(m, bm, b+64, B)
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
	if aL == 20198044 {
		goto p
	}
	bG = Fn2627(m, aL, 20198044)
	a = m.M
	if bG != 0 {
		goto p
	}
	bH = Fn4136(m)
	a = m.M
	f = 0
G:
	aM = 1
	if uint32(aM) < uint32(t) {
		goto H
	}
	n = aM
I:
	c = Fn743(m, n, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2127
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2128
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = Fn8094(m, b+120, V, 17002206, 56)
	a = m.M
	switch u + 4 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
	bO = Fn8097(m, b+120)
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
		G = 16892430
		goto e
	default:
	case 2:
		goto P
	case 3:
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16962212
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	bR = Fn4103(m, bQ, 16859088, b)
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
	Fn2144(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	if cB != 0 {
		goto R
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[73]))) = d
S:
	l = 0
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cD == 0 {
		goto T
	}
	Fn515(m, b+64)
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
	e = Fn507(m, bu)
	a = m.M
	if e == 0 {
		goto W
	}
	if e != 0 {
		goto X
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, e)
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
	bp = Fn1653(m, at, C+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bq == 0 {
		D = bp
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, br, 16791302)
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
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bF, 16908729)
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
		bx = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bx, 16951298)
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
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bB, 16803312)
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
	bY = Fn643(m, I, v)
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
	Fn4764(m, ac)
	a = m.M
	ad = Fn8095(m, b+120, 4)
	a = m.M
	if ac != 0 {
		goto aq
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bN, 16962431)
	a = m.M
	d = c
	goto a
e:
	bS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16962212
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bT = Fn4103(m, bS, 16855065, b+16)
	a = m.M
	d = c
	goto a
N:
	X = 16899531
	goto O
Q:
	G = 16914299
	goto e
P:
	G = 16962193
	goto e
f:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cz, 17512544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	cA = Fn8097(m, b+120)
	a = m.M
	d = c
	goto a
ar:
	p = 0
	goto d
ah:
	bV = Fn4137(m)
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
	Y = Fn640(m, 0, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	if Y != 0 {
		goto at
	}
	p = -1
	goto d
an:
	bZ = Fn779(m, H, v)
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
	Z = Fn740(m, 0, v)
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
	cr = Fn8097(m, b+120)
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
		Q = 16892430
		goto h
	default:
	case 2:
		goto aA
	case 3:
		goto aB
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16962445
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	cu = Fn4103(m, ct, 16859088, b+32)
	a = m.M
	d = c
	goto a
aq:
	Fn4781(m, ac)
	a = m.M
	goto av
y:
	cx = Fn8097(m, b+120)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cy, 16962431)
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
	i = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[74])))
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
	b8 = Fn643(m, N, w)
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
	Fn4764(m, ai)
	a = m.M
	aj = Fn8095(m, b+120, 4)
	a = m.M
	if ai != 0 {
		goto aQ
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	x = Fn8097(m, b+120)
	a = m.M
	if q == 1 {
		goto aR
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bf = 16962445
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
		O = 16892430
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
	ch = Fn4103(m, cg, 16859088, g)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b5, 16907595)
	a = m.M
	k = -1
	goto c
aG:
	b4 = Fn4137(m)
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
	af = Fn640(m, 0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	if af != 0 {
		goto aZ
	}
	k = -1
	goto c
aN:
	b9 = Fn779(m, L, w)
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
	ag = Fn740(m, 0, w)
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
	Fn4781(m, ai)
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
	bg = 16887322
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
		P = 16892430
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
	cn = Fn4103(m, cm, 16859088, h)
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
	cj = Fn4103(m, ci, 16855065, g+16)
	a = m.M
	goto aW
aS:
	ak = 16899531
	goto aT
aV:
	O = 16914299
	goto j
aU:
	O = 16962193
	goto j
a3:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bh = Fn744(m, c, be-cq)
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
	cp = Fn4103(m, co, 16855065, h+16)
	a = m.M
	goto a8
a4:
	al = 16899531
	goto a5
a7:
	P = 16914299
	goto k
a6:
	P = 16962193
	goto k
h:
	cv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16962445
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	cw = Fn4103(m, cv, 16855065, b+48)
	a = m.M
	d = c
	goto a
ay:
	am = 16899531
	goto az
aB:
	Q = 16914299
	goto h
aA:
	Q = 16962193
	goto h
r:
	goto S
R:
	Fn2365(m, d)
	a = m.M
	goto r
}
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32 {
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
	c = Fn4221(m, I, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != E))<<3)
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
	Fn2197(m, c)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aw&4 == 0 {
		goto g
	}
	Fn1893(m, c, l0)
	a = m.M
g:
	if c == 0 {
		goto b
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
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
	Y = 16847863
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if d == 1 {
		goto w
	}
	Z = 32
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = Fn4103(m, aB, 16956910, b)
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
	Fn2144(m, c)
	a = m.M
	goto b
o:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16783998
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = Fn4103(m, aE, 16937768, b+112)
	a = m.M
	goto a
r:
	e = 64
	goto s
u:
	Y = 16961903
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16795318
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
		aG = *(*int32)(unsafe.Add(a, _consts[5]))
		aH = Fn4103(m, aG, 16937768, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16877819
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = Fn4103(m, aI, 16937768, b+80)
	a = m.M
	goto a
y:
	w = 16
	goto z
f:
	if uint32(B) < 256 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16787702
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1095216660480
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = Fn4103(m, aK, 16786781, b+16)
	a = m.M
	goto a
A:
	y = 16
	goto B
C:
	ad = -256
	if !(uint32(ad) < uint32(C+ad)) {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16898644
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1095216660481
		aM = *(*int32)(unsafe.Add(a, _consts[5]))
		aN = Fn4103(m, aM, 16786781, b+32)
		a = m.M
		goto a
	}
	if !(uint32(D) < 256) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16898639
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1095216660480
		aO = *(*int32)(unsafe.Add(a, _consts[5]))
		aP = Fn4103(m, aO, 16786781, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16907141
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = Fn4103(m, aR, 16786781, b+64)
	a = m.M
	goto a
E:
	if uint64(l9) < 281474976710656 {
		goto F
	}
	if d == 0 {
		aT = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aT, 16929046)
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
	ai = Fn8206(m, b+176, base.B2i32(l12 != 0), ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ai
	if ai == 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[0]))
		aY = Fn1132(m, aX)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a3, 16904423)
	a = m.M
	goto a
G:
	aj = Fn8193(m, b+176, base.B2i32(l12 != 0), ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aj
	if aj != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1132(m, aZ)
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
		a6 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, a6, 16951514)
		a = m.M
		goto a
	}
	a7 = Fn516(m, l1, b+132, 0)
	a = m.M
	if a7 == -1 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a8 < 2 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4116(m, a9, 16887575)
	a = m.M
	Fn515(m, b+132)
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
	Fn4764(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ba != 1 {
		goto N
	}
	bb = Fn8207(m, am, ao, an)
	a = m.M
	if f != 0 {
		goto O
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn515(m, b+132)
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
	be = Fn8207(m, ap, aq, z)
	a = m.M
	goto c
N:
	bc = Fn8194(m, am, ao, an)
	a = m.M
	if f != 0 {
		goto Q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto c
O:
	Fn4781(m, f)
	a = m.M
	goto R
Q:
	Fn4781(m, f)
	a = m.M
	goto c
P:
	bf = Fn8194(m, ap, aq, z)
	a = m.M
	goto c
}
func Fn6477(m *base.Module, l0 int32) int32 {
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
	if z == 20198044 {
		goto c
	}
	Y = Fn2627(m, z, 20198044)
	a = m.M
	if Y != 0 {
		goto c
	}
	Z = Fn4136(m)
	a = m.M
	d = 0
f:
	A = 11
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	b = Fn2363(m, A, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	B = -1
	if b == 0 {
		t = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17866368
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 16999549
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 18053424
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 18049424
	*(*int32)(unsafe.Add(a, uint32(b+120))) = 16787536
	*(*int32)(unsafe.Add(a, uint32(b+116))) = 18028000
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 18027424
	*(*int32)(unsafe.Add(a, uint32(b+108))) = 16864727
	*(*int32)(unsafe.Add(a, uint32(b+104))) = e
	*(*int32)(unsafe.Add(a, uint32(b+100))) = 18025376
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 16874407
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 18005744
	*(*int32)(unsafe.Add(a, uint32(b+88))) = e
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 16874426
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 17999584
	*(*int32)(unsafe.Add(a, uint32(b+76))) = e
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 16874447
	*(*int32)(unsafe.Add(a, uint32(b+68))) = e
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 17996848
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 16874513
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 17940224
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 16874532
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 17933312
	C = 40
	*(*int32)(unsafe.Add(a, uint32(b+C))) = e
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16874553
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 17926864
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 16877925
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17880784
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	D = 12
	*(*int32)(unsafe.Add(a, uint32(b+D))) = 17001819
	E = d + 4
	F = 7
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	g = Fn2363(m, F, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = g
	if g == e {
		t = B
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 3124
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3125
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = 16838212
	j = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k+68))) = c
	*(*int32)(unsafe.Add(a, uint32(k+64))) = 3126
	*(*int64)(unsafe.Add(a, uint32(k+56))) = c
	*(*int32)(unsafe.Add(a, uint32(k+52))) = 3127
	*(*int64)(unsafe.Add(a, uint32(k+44))) = c
	*(*int32)(unsafe.Add(a, uint32(k+76))) = i
	*(*int32)(unsafe.Add(a, uint32(k+40))) = 17001672
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l+108))) = c
	*(*int32)(unsafe.Add(a, uint32(l+104))) = 3128
	*(*int64)(unsafe.Add(a, uint32(l+96))) = c
	*(*int32)(unsafe.Add(a, uint32(l+92))) = 3129
	*(*int64)(unsafe.Add(a, uint32(l+84))) = c
	*(*int32)(unsafe.Add(a, uint32(l+116))) = i
	*(*int32)(unsafe.Add(a, uint32(l+80))) = 16874618
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(n+148))) = c
	G = 3130
	*(*int32)(unsafe.Add(a, uint32(n+144))) = G
	*(*int64)(unsafe.Add(a, uint32(n+136))) = c
	H = 3131
	*(*int32)(unsafe.Add(a, uint32(n+132))) = H
	*(*int64)(unsafe.Add(a, uint32(n+124))) = c
	*(*int32)(unsafe.Add(a, uint32(n+156))) = i
	*(*int32)(unsafe.Add(a, uint32(n+120))) = 17001038
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(o+188))) = c
	I = 3132
	*(*int32)(unsafe.Add(a, uint32(o+184))) = I
	*(*int64)(unsafe.Add(a, uint32(o+176))) = c
	J = 3133
	*(*int32)(unsafe.Add(a, uint32(o+172))) = J
	*(*int64)(unsafe.Add(a, uint32(o+164))) = c
	*(*int32)(unsafe.Add(a, uint32(o+196))) = i
	*(*int32)(unsafe.Add(a, uint32(o+160))) = 17001053
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p+228))) = c
	*(*int32)(unsafe.Add(a, uint32(p+224))) = I
	*(*int64)(unsafe.Add(a, uint32(p+216))) = c
	*(*int32)(unsafe.Add(a, uint32(p+212))) = J
	W = 2000
	*(*int64)(unsafe.Add(a, uint32(p+204))) = W
	*(*int32)(unsafe.Add(a, uint32(p+236))) = i
	*(*int32)(unsafe.Add(a, uint32(p+200))) = 17001339
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(q+268))) = c
	*(*int64)(unsafe.Add(a, uint32(q+256))) = c
	*(*int64)(unsafe.Add(a, uint32(q+244))) = W
	*(*int32)(unsafe.Add(a, uint32(q+264))) = G
	*(*int32)(unsafe.Add(a, uint32(q+276))) = i
	*(*int32)(unsafe.Add(a, uint32(q+252))) = H
	*(*int32)(unsafe.Add(a, uint32(q+240))) = 17001324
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
	af = Fn12680(m, h|6, ae)
	a = m.M
	if y != 0 {
		goto l
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ah, 16865333)
	a = m.M
	s = ag
e:
	ai = Fn4654(m, l0, h, s)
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
	Fn2144(m, s)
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
	r = Fn4220(m, 20155396)
	a = m.M
	if r == 0 {
		s = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(r+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(r+8))) = y
	s = r
	goto e
}
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bp = Fn2996(m, l4, 1, h)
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
	bv = Fn2996(m, l4, 1, D)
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
	bC = Fn2996(m, l4, 1, E)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if aJ == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	if uint32(e) < uint32(aK) {
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))))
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
	bJ = Fn2996(m, l4, 1, o)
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
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if aN == 0 {
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	if uint32(e) < uint32(aO) {
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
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
	bQ = Fn2996(m, l4, 1, F)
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
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	if aS == 0 {
		b = ad
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	if uint32(e) < uint32(aT) {
		b = ad
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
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
	bX = Fn2996(m, l4, 1, r)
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
	b4 = Fn2996(m, l4, 1, H)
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
	ca = Fn2996(m, l4, 1, I)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if a1 == 0 {
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	if uint32(c) < uint32(a2) {
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))))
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
	ch = Fn2996(m, l4, 1, v)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if a5 == 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))))
	if uint32(c) < uint32(a6) {
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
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
	co = Fn2996(m, l4, 1, x)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if a9 == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
	if uint32(c) < uint32(ba) {
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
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
	cv = Fn2996(m, l4, 1, J)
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
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if be == 0 {
		b = Q
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	if uint32(c) < uint32(bf) {
		b = Q
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))))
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
	cC = Fn2996(m, l4, 2, as)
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
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if r == 20476700 {
		goto t
	}
	S = 20476700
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
		return 20199428
	}
t:
	Y = 20198636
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
	bG = 20150632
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
		z = 20198636
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = bO
N:
	an = 16796775
	A = 20198636
	bP = m.G0
	g = bP - 48
	m.G0 = g
	if z == A {
		c = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	d = Fn869(m, z, an, 16985065, g+32)
	a = m.M
	if d != 20198636 {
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
		B = 20198636
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	B = b0
P:
	aw = 16796775
	C = 20198636
	b1 = m.G0
	h = b1 - 48
	m.G0 = h
	if B == C {
		b = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	e = Fn869(m, B, aw, 16985065, h+32)
	a = m.M
	if e != 20198636 {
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
f:
	return f
O:
	if d == 0 {
		c = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao == 20474960 {
		goto S
	}
	bQ = Fn2627(m, ao, 20474960)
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
	Fn2144(m, d)
	a = m.M
	c = 0
	goto b
T:
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bW
	at = 0
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	bY = Fn4103(m, bX, 17044639, g+16)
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
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = Fn4103(m, bT, 16980265, g)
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
	if D == 20474960 {
		goto X
	}
	aF = 20474960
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
	if J == 20474960 {
		goto ab
	}
	aL = 20474960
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
	bt = 20150632
am:
	f = bt
	goto a
Q:
	if e == 0 {
		b = e
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ax == 20474960 {
		goto an
	}
	b2 = Fn2627(m, ax, 20474960)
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
	Fn2144(m, e)
	a = m.M
	b = 0
	goto c
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b8
	aC = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	ca = Fn4103(m, b9, 17044639, h+16)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = Fn4103(m, b5, 16980265, h)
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
	if c == 20198636 {
		goto s
	}
	if b == 20198636 {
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
	bg = 20150632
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
	cA = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cA, 16844202)
	a = m.M
	f = cz
	goto a
ay:
	if -1 < i {
		goto aJ
	}
	bj = 20150632
aK:
	f = bj
	goto a
au:
	if i < 1 {
		goto aL
	}
	bi = 20150632
aM:
	f = bi
	goto a
ax:
	if 0 < i {
		goto aN
	}
	bh = 20150632
aO:
	f = bh
	goto a
aw:
	if i != 0 {
		goto aP
	}
	bf = 20150632
aQ:
	f = bf
	goto a
av:
	if i != 0 {
		goto aR
	}
	be = 20150616
aS:
	f = be
	goto a
aR:
	be = 20150632
	goto aS
aP:
	bf = 20150616
	goto aQ
az:
	bg = 20150616
	goto aA
aN:
	bh = 20150616
	goto aO
aL:
	bi = 20150616
	goto aM
aJ:
	bj = 20150616
	goto aK
aI:
	bm = 20150616
	bn = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bn {
		f = bm
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bn + 1
	f = bm
	goto a
aH:
	bk = 20150632
	bl = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < bl {
		f = bk
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = bl + 1
	f = bk
	goto a
ar:
	bq = -1
	goto as
ak:
	if -1 < j {
		goto aT
	}
	bw = 20150632
aU:
	f = bw
	goto a
ag:
	if j < 1 {
		goto aV
	}
	bv = 20150632
aW:
	f = bv
	goto a
aj:
	if 0 < j {
		goto aX
	}
	bu = 20150632
aY:
	f = bu
	goto a
ai:
	if j != 0 {
		goto aZ
	}
	bs = 20150632
a0:
	f = bs
	goto a
ah:
	if j != 0 {
		goto a1
	}
	br = 20150616
a2:
	f = br
	goto a
a1:
	br = 20150632
	goto a2
aZ:
	bs = 20150616
	goto a0
al:
	bt = 20150616
	goto am
aX:
	bu = 20150616
	goto aY
aV:
	bv = 20150616
	goto aW
aT:
	bw = 20150616
	goto aU
L:
	bD = -1
	goto M
F:
	if -1 < k {
		goto a3
	}
	bJ = 20150632
a4:
	return bJ
B:
	if k < 1 {
		goto a5
	}
	bI = 20150632
a6:
	return bI
E:
	if 0 < k {
		goto a7
	}
	bH = 20150632
a8:
	return bH
D:
	if k != 0 {
		goto a9
	}
	bF = 20150632
ba:
	return bF
C:
	if k != 0 {
		goto bb
	}
	bE = 20150616
bc:
	return bE
bb:
	bE = 20150632
	goto bc
a9:
	bF = 20150616
	goto ba
G:
	bG = 20150616
	goto H
a7:
	bH = 20150616
	goto a8
a5:
	bI = 20150616
	goto a6
a3:
	bJ = 20150616
	goto a4
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, k, s, at, l, b1, b2, au, d, b3, b4, av, b5, b6, K, aw int32
	var b7, z, b8, L, b9, ax, ay, N, az, aA, ca, O, cb, aB, cc, cd int32
	var ce, cf, A, P, e, cg, ch, ci, cj, ck, cl, cm, Q, B, R, S int32
	var aC, aD, aE, T, aF, cn, aG, U, V, aH, co, aI, aJ, cp, cq, cr int32
	var cs, C, t, n, o, aK, ct, b, aL, W, aM, cu, cv, aN, X, aO int32
	var cw, c, Y, aP, aQ, aR, aS, aT, p, aU, cx, cy, cz, cA, Z, aa int32
	var aV, aW, aX, ab, aY, cB, aZ, a0, u, a1, a2, f, cC, cD, D, E int32
	var cE, cF, a3, a4, ac, v, a5, a6, a7, a8, a9, ad, ba, cG, bb, cH int32
	var q, ae, bc, bd, af, g, ag, ah, w, ai, cI, cJ, r, F, x, be int32
	var bf, bg, cK, bh, bi, bj, cL, bk, bl, bm, bn, bo, cM, cN, cO, aj int32
	var G, bp, bq, br, bs, ak, bt, cP, bu, cQ, bv, h, al, cR, cS, cT int32
	var cU, am, cV, cW, H, I, cX, cY, bw, i, bx, by, bz, bA, bB, an int32
	var bC, cZ, bD, c0, ao, c1, bE, bF, c2, c3, ap, J, bG, bH, bI, bJ int32
	var aq, bK, c4, bL, c5, bM, ar, y, bN, bO, as, bP, bQ, bR, c6, c7 int32
	var c8, bS, bT, bU, bV, bW, bX, bY, bZ, j int32
	_ = cf
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = -1
	l = s + at
	if at < l {
		goto z
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b2, 16792166)
	a = m.M
	j = b1
b:
	m.G0 = k + 16
	return j
z:
	au = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	if d != 0 {
		goto A
	}
	av = 0
B:
	if av == 0 {
		b5 = 0
		b6 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, b6, 16927788)
		a = m.M
		j = b5
		goto b
	}
	K = 0
	aw = 20498752
	b7 = m.G0
	z = b7 - 16
	m.G0 = z
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if b8&2 == K {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if L == 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if b9 == aw {
		A = L
		goto j
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if ay < 2 {
		goto i
	}
	N = ax + 20
	az = ay + -1
D:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	if ca&2 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(aA+448)))
	if O == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cb == aw {
		A = O
		goto j
	}
k:
	aB = az + -1
	if aB != 0 {
		N = N + 4
		az = aB
		goto D
	}
i:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	cf = Fn4103(m, ce, 16923199, z)
	a = m.M
	A = cd
j:
	m.G0 = z + 16
	if A == 0 {
		j = K
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if P == 0 {
		j = K
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if l == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au+l<<2)))
	if cg != e {
		goto l
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ci, 16947741)
	a = m.M
	j = ch
	goto b
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+64)))
	av = base.B2i32(b4 != 0)
	goto B
l:
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
E:
	cj = Fn1785(m, l2, k+4, k+12, k+8, 0)
	a = m.M
	if cj == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ck != e {
		goto E
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cm, 16792547)
	a = m.M
	j = cl
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if Q == B {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto F
	}
	S = Q
G:
	if S != B {
		goto H
	}
	V = 1
o:
	if V != 0 {
		goto n
	}
	aI = 0
I:
	aJ = 0
	C = d
	t = aJ
	n = aI
	o = aJ
J:
	aK = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, aK)
	a = m.M
	if b == aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aL + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	W = 1
	if l1 == 0 {
		goto L
	}
	aM = 4
	cu = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&aM != 0 {
		goto M
	}
L:
	Fn4147(m, 16960884, 557)
	a = m.M
	c = 0
N:
	if c == 0 {
		goto O
	}
	Y = s + -2
	if 1 <= Y {
		goto P
	}
	u = 0
p:
	if l == 0 {
		goto q
	}
	if n <= 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if n < l {
		goto Q
	}
	a2 = 0
R:
	f = a1 + a2
	if f != 0 {
		goto S
	}
	q = 20309452
f:
	if q == 0 {
		goto T
	}
	if f < 1 {
		bm = n
		goto U
	}
	ae = 16
	bc = c + ae
	bd = 0
	af = q + ae
	g = bd
	ag = bd
	ah = t + ae
	w = n
V:
	if a1 <= ag {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if l <= g {
		r = ai
		F = g
		x = w
		goto g
	}
	if ai != e {
		r = ai
		F = g
		x = w
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bc+g<<2)))
	r = cI
	F = g + 1
	x = w + -1
g:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
X:
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	bf = 4
	bg = ag + 1
	if bg < f {
		af = af + bf
		g = F
		ag = bg
		ah = ah + bf
		w = x
		goto V
	}
	bm = x
U:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bm + u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	if o == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cM == 0 {
		goto r
	}
	if o == 0 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&32 != 0 {
		goto Z
	}
Y:
	Fn4147(m, 16960634, 4552)
	a = m.M
	h = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	if l2 == 0 {
		y = h
		goto d
	}
	if h == 0 {
		y = h
		goto d
	}
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l2 == 0 {
		goto ab
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al+84)))
	if cR&536870912 != 0 {
		goto ac
	}
ab:
	if al == 20193232 {
		goto ad
	}
	cS = Fn2627(m, al, 20193232)
	a = m.M
	if cS == 0 {
		goto s
	}
ad:
	cT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cT, 16792923)
	a = m.M
	am = -1
t:
	if am != 0 {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = cV
d:
	if y != 0 {
		goto u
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
e:
	Fn2144(m, b)
	a = m.M
a:
	j = 0
	goto b
af:
	cp = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = cs
	t = cr
	n = cp
	o = cq
	goto J
n:
	aH = 0
	co = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if co == aH {
		goto af
	}
	aI = aH
	goto I
h:
	V = U
	goto o
F:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aE < 1 {
		U = aD
		goto h
	}
	T = R + 16
	aF = aE
ag:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if cn == B {
		goto ah
	}
	aG = aF + -1
	if aG == 0 {
		U = aD
		goto h
	}
	T = T + 4
	aF = aG
	goto ag
ai:
	U = base.B2i32(B == 20217688)
	goto h
H:
	aC = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aC != 0 {
		S = aC
		goto G
	}
	goto ai
ah:
	V = 1
	goto o
O:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto a
	}
	goto e
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s < aN {
		goto aj
	}
	X = aN
ak:
	if W < X {
		goto al
	}
	aO = W
am:
	cw = Fn2575(m, l1+20, aO-W)
	a = m.M
	c = cw
	goto N
aj:
	X = s
	goto ak
al:
	aO = X
	goto am
P:
	aP = 3
	aQ = Y & aP
	aR = 0
	if uint32(s+-3) < uint32(aP) {
		aV = aR
		aW = aR
		goto an
	}
	aS = 0
	aT = aS
	p = c + 28
	aU = aS
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	cy = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	cz = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aT + base.B2i32(cx == e) + base.B2i32(cy == e) + base.B2i32(cz == e) + base.B2i32(cA == e)
	aa = aU + 4
	if Y&2147483644 != aa {
		aT = Z
		p = p + 16
		aU = aa
		goto ao
	}
	if aQ == 0 {
		u = Z
		goto p
	}
	aV = Z
	aW = aa
an:
	aX = aV
	ab = aW<<2 + c + 16
	aY = aQ
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = aX + base.B2i32(cB == e)
	a0 = aY + -1
	if a0 != 0 {
		aX = aZ
		ab = ab + 4
		aY = a0
		goto ap
	}
	u = aZ
	goto p
T:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	if bX == 0 {
		goto e
	}
	goto a
q:
	if t != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	goto c
Q:
	a2 = l - n
	goto R
S:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		q = 0
		goto f
	}
	if 20 < uint32(f) {
		goto ar
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	D = cD + f<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	if E == cC {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14]))) = cF + -1
	Fn2197(m, E)
	a = m.M
	ac = E
as:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = -1
	v = ac
at:
	a5 = f << 2
	if a5 == 0 {
		goto au
	}
	base.MemoryFill(m, v+16, int32(0), a5)
au:
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = v + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad
	ba = v + -4
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | cG&3
	bb = a6 + 3824
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	q = v
	goto f
x:
	q = 0
	goto f
av:
	a4 = Fn4137(m)
	a = m.M
	if a4 != 0 {
		v = a4
		goto at
	}
	goto x
w:
	a3 = Fn4222(m, 20216096, f)
	a = m.M
	if a3 != 0 {
		ac = a3
		goto as
	}
	goto x
ar:
	if 536870907 < uint32(f) {
		goto av
	}
	goto w
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc+g<<2)))
	r = cJ
	F = g + 1
	x = w
	goto g
aq:
	cK = Fn566(m, t, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u + n
	bh = b + 12
	*(*int32)(unsafe.Add(a, uint32(bh))) = cK
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cL != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl == 0 {
		goto e
	}
	goto a
u:
	as = 0
	bP = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(b+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bR+85))))
	if c6&bP == as {
		bS = as
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bQ+c7)))
	bS = c8
aw:
	if bS != 0 {
		goto ax
	}
	bT = as
ay:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = bT
	j = b
	goto b
az:
	if l2 == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if c3&32 != 0 {
		goto aB
	}
aA:
	Fn4147(m, 16960634, 4552)
	a = m.M
	ar = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ar
	y = ar
	goto d
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF == 0 {
		goto e
	}
	goto a
r:
	if l2 != 0 {
		goto aD
	}
	cW = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	if I == cW {
		goto aE
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54]))) = cY + -1
	Fn2197(m, I)
	a = m.M
	i = I
aF:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+3836)))
	bA = bz + 4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	an = i + -8
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = i + -4
	cZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB | cZ&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bx
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bx
	bD = by + 3824
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA))) = an
	ao = i
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	y = ao
	goto d
Z:
	aj = 0
	G = Fn1844(m, o, aj)
	a = m.M
	if G == aj {
		bv = aj
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ak = G + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	bt = G + -4
	cP = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | cP&3
	bu = bp + 3824
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bv = G
aH:
	h = bv
	goto aa
ac:
	cU = Fn1825(m, h, l2, 1, 0)
	a = m.M
	am = cU
	goto t
s:
	Fn4147(m, 16960634, 4369)
	a = m.M
	am = -1
	goto t
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c1 != 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	goto u
aE:
	bw = Fn4220(m, 20190240)
	a = m.M
	if bw != 0 {
		i = bw
		goto aF
	}
	Fn1777(m, 20193444)
	a = m.M
	ao = 0
	goto aG
aB:
	ap = 0
	J = Fn1844(m, l2, ap)
	a = m.M
	if J == ap {
		bM = ap
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, _consts[10]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aq = J + -8
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = J + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | c4&3
	bL = bG + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = aq
	bM = J
aI:
	ar = bM
	goto aC
ax:
	bT = 4263
	goto ay
}
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, bX, bY, ad, aG, aH, t, H, u, v, ae, bZ, aI, aJ, aK, w int32
	var b0, aL, aM, aN, b1, f, I, J, K, l, aO, af, aP, aQ, x, L int32
	var y, z, ag, b2, aR, aS, aT, A, b3, aU, aV, b4, g, aW, N, O int32
	var P, n, aX, b5, e, d, o, ah, ai, aj, aY, aZ, a0, a1, a2, ak int32
	var a3, a4, al, Q, am, a5, a6, an, a7, a8, a9, ba, bb, bc, bd, B int32
	var C, p, q, be, ao, ap, b6, bf, bg, bh, bi, D, b7, bj, bk, aq int32
	var R, ar, S, as, bl, bm, E, F, r, s, bn, at, au, b8, bo, bp int32
	var bq, br, G, b9, bs, bt, av, T, aw, U, ax, bu, bv, ay, V, az int32
	var bw, bx, aA, by, aB, bz, bA, bB, bC, W, X, ca, b, Y, cb, c int32
	var cc, h, cd, i, ce, j, cf, k int32
	var bD, bE, bF, Z, cg, ch, ci, cj, aC, bG, bH, ck, bI, bJ, bK, aa int64
	var cl, cm, cn, co, aD, bL, bM, cp, bN, aE, bO, ab, bP, bQ, ac, bR int64
	var bS, bT, bU, bV, bW int64
	_, _, _, _, _ = b0, b3, b5, b7, b9
	switch l4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	ad = 1
	aG = 0
	aH = ad
	t = ad
	H = aG
	u = ad
	v = aG
j:
	ae = v + H
	if uint32(l4) <= uint32(ae) {
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aH))))
	aI = bZ & 255
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ae))))
	if uint32(aI) < uint32(aJ) {
		goto l
	}
	if aI == aJ {
		goto m
	}
	aK = 1
	I = t + aK
	J = 0
	K = aK
	l = t
a:
	aO = I + J
	if uint32(aO) < uint32(l4) {
		aH = aO
		t = I
		H = J
		u = K
		v = l
		goto j
	}
	af = 1
	aP = 0
	aQ = af
	x = af
	L = aP
	y = af
	z = aP
n:
	ag = z + L
	if uint32(l4) <= uint32(ag) {
		goto o
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aQ))))
	aR = b2 & 255
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ag))))
	if uint32(aS) < uint32(aR) {
		goto p
	}
	if aR == aS {
		goto q
	}
	aT = 1
	N = x + aT
	O = 0
	P = aT
	n = x
b:
	aX = N + O
	if uint32(aX) < uint32(l4) {
		aQ = aX
		x = N
		L = O
		y = P
		z = n
		goto n
	}
	b5 = base.B2i32(uint32(n) < uint32(l))
	if uint32(n) < uint32(l) {
		goto r
	}
	e = n
s:
	if uint32(l4) < uint32(e) {
		goto t
	}
	if uint32(n) < uint32(l) {
		goto u
	}
	d = P
v:
	o = d + e
	if uint32(o) < uint32(d) {
		goto c
	}
	if uint32(l4) < uint32(o) {
		goto c
	}
	ah = 0
	if e == ah {
		ak = ah
		goto d
	}
	ai = l3
	aj = l3 + d
	aY = e
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aZ != a0 {
		goto x
	}
	a1 = 1
	a2 = aY + -1
	if a2 != 0 {
		ai = ai + a1
		aj = aj + a1
		aY = a2
		goto w
	}
	ak = ah
d:
	if ak == 0 {
		goto y
	}
	a3 = 3
	a4 = l4 & a3
	if uint32(a3) <= uint32(l4+-1) {
		goto z
	}
	a5 = 0
	bG = 0
A:
	a6 = a4
	an = l3 + a5
	bH = bG
B:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(an))))
	bI = int64(1)<<(uint(ck)%64) | bH
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		an = an + 1
		bH = bI
		goto B
	}
	bJ = bI
C:
	a8 = l4 - e
	if uint32(a8) < uint32(e) {
		goto D
	}
	a9 = a8
E:
	ba = -1
	bz = ba
	bA = a9 + 1
	bB = ba
	bC = e
	bO = bJ
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bY)
	return
h:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aF)
	bX = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
k:
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bD | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bD | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19631540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = t + H + 1
	I = aN
	J = 0
	K = aN - v
	l = v
	goto a
m:
	w = H + 1
	b0 = base.B2i32(w == u)
	if w == u {
		goto G
	}
	aL = w
H:
	if w == u {
		goto I
	}
	aM = 0
J:
	I = aM + t
	J = aL
	K = u
	l = v
	goto a
G:
	aL = 0
	goto H
I:
	aM = w
	goto J
p:
	aW = x + L + 1
	N = aW
	O = 0
	P = aW - z
	n = z
	goto b
o:
	b4 = m.G0
	g = b4 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	bE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bE | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bE | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19631540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	A = L + 1
	b3 = base.B2i32(A == y)
	if A == y {
		goto K
	}
	aU = A
L:
	if A == y {
		goto M
	}
	aV = 0
N:
	N = aV + x
	O = aU
	P = y
	n = z
	goto b
K:
	aU = 0
	goto L
M:
	aV = A
	goto N
O:
	cf = m.G0
	k = cf - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	bW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bW | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bW | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19631556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ce = m.G0
	j = ce - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	bV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bV | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bV | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19631572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cd = m.G0
	i = cd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	bU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bU | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19631572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cc = m.G0
	h = cc - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	bT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bT | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19631556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 19631588
	cb = m.G0
	c = cb - 32
	m.G0 = c
	if uint32(l4) < uint32(d) {
		goto S
	}
	if uint32(l4) < uint32(o) {
		goto T
	}
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(o) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = 0
	X = 19631604
	ca = m.G0
	b = ca - 32
	m.G0 = b
	if uint32(l4) < uint32(W) {
		goto V
	}
	if uint32(l4) < uint32(e) {
		goto W
	}
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(W) <= uint32(e) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = l
	goto s
u:
	d = K
	goto v
y:
	bb = l4 + -1
	bc = 1
	bd = 0
	B = bd
	C = bc
	p = bc
	q = bd
Y:
	be = p + B
	if uint32(l4) <= uint32(be) {
		as = q
		goto Z
	}
	ao = l4 - B + (p ^ -1)
	if uint32(l4) <= uint32(ao) {
		goto O
	}
	ap = bb - (B + q)
	if uint32(l4) <= uint32(ap) {
		goto P
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ao))))
	bf = b6 & 255
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ap))))
	if uint32(bf) < uint32(bg) {
		goto aa
	}
	if bf == bg {
		goto ab
	}
	bh = 1
	aq = 0
	R = bh
	ar = p + bh
	S = p
e:
	if R != d {
		B = aq
		C = R
		p = ar
		q = S
		goto Y
	}
	as = S
Z:
	bl = 1
	bm = 0
	E = bm
	F = bl
	r = bl
	s = bm
ac:
	bn = r + E
	if uint32(l4) <= uint32(bn) {
		ax = s
		goto ad
	}
	at = l4 - E + (r ^ -1)
	if uint32(l4) <= uint32(at) {
		goto R
	}
	au = bb - (E + s)
	if uint32(l4) <= uint32(au) {
		goto Q
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+at))))
	bo = b8 & 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	if uint32(bp) < uint32(bo) {
		goto ae
	}
	if bo == bp {
		goto af
	}
	bq = 1
	av = 0
	T = bq
	aw = r + bq
	U = r
f:
	if T != d {
		E = av
		F = T
		r = aw
		s = U
		goto ac
	}
	ax = U
ad:
	if uint32(ax) < uint32(as) {
		goto ag
	}
	bu = ax
ah:
	if d != 0 {
		goto ai
	}
	aB = 0
	aE = 0
g:
	bz = l4
	bA = aB
	bB = 0
	bC = l4 - bu
	bO = aE
	goto F
x:
	ak = aZ - a0
	goto d
z:
	al = 0
	bF = 0
aj:
	Z = 1
	Q = l3 + al
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aC = Z<<(uint(cg)%64) | (Z<<(uint(ch)%64) | (Z<<(uint(ci)%64) | (Z<<(uint(cj)%64) | bF)))
	am = al + 4
	if l4&-4 != am {
		al = am
		bF = aC
		goto aj
	}
	if a4 == 0 {
		bJ = aC
		goto C
	}
	a5 = am
	bG = aC
	goto A
D:
	a9 = e
	goto E
ab:
	D = B + 1
	b7 = base.B2i32(D == C)
	if D == C {
		goto ak
	}
	bj = D
al:
	if D == C {
		goto am
	}
	bk = 0
an:
	aq = bj
	R = C
	ar = bk + p
	S = q
	goto e
aa:
	bi = be + 1
	aq = 0
	R = bi - q
	ar = bi
	S = q
	goto e
ak:
	bj = 0
	goto al
am:
	bk = D
	goto an
af:
	G = E + 1
	b9 = base.B2i32(G == F)
	if G == F {
		goto ao
	}
	bs = G
ap:
	if G == F {
		goto aq
	}
	bt = 0
ar:
	av = bs
	T = F
	aw = bt + r
	U = s
	goto f
ae:
	br = bn + 1
	av = 0
	T = br - s
	aw = br
	U = s
	goto f
ao:
	bs = 0
	goto ap
aq:
	bt = G
	goto ar
ag:
	bu = as
	goto ah
ai:
	bv = d & 3
	if 4 <= uint32(d) {
		goto as
	}
	bw = 0
	bL = 0
at:
	bx = bv
	aA = l3 + bw
	bM = bL
au:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bN = int64(1)<<(uint(cp)%64) | bM
	by = bx + -1
	if by != 0 {
		bx = by
		aA = aA + 1
		bM = bN
		goto au
	}
	aB = d
	aE = bN
	goto g
as:
	ay = 0
	bK = 0
av:
	aa = 1
	V = l3 + ay
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(V))))
	aD = aa<<(uint(cl)%64) | (aa<<(uint(cm)%64) | (aa<<(uint(cn)%64) | (aa<<(uint(co)%64) | bK)))
	az = ay + 4
	if d&-4 != az {
		ay = az
		bK = aD
		goto av
	}
	if bv == 0 {
		aB = d
		aE = aD
		goto g
	}
	bw = az
	bL = aD
	goto at
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bR | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b6, b, d, b7, I, b8, b9, aT, ca, ao, K, cb, cc, cd, e, L int32
	var aU, ce, cf, cg, aV, ch, ap, N, ci, cj, ck, f, O, aW, cl, cm int32
	var cn, co, aX, cp, cq, J, cr, aY, g, P, aZ, a0, aq, ar, a1, a2 int32
	var a3, as, a4, cs, a5, at, au, a6, av, a7, aw, ax, a8, a9, ba, ay int32
	var bb, ct, bc, az, aA, bd, aB, be, aC, aD, bf, bg, bh, aE, bi, cu int32
	var bj, aF, aG, bk, aH, bl, aI, aJ, bm, bn, bo, aK, bp, cv, bq, aL int32
	var aM, h, cw, cx, i, br, Q, cy, cz, cA, R, bs, cB, cC, cD, cE int32
	var cF, cG, cH, j, cI, cJ, cK, bt, bu, bv, cL, bw, cM, k, cN, cO int32
	var cP, bx, by, bz, cQ, bA, l, cR, cS, n, bB, S, cT, cU, cV, T int32
	var bC, cW, cX, o, cY, cZ, p, bD, U, c0, c1, c2, V, bE, c3, c4 int32
	var q, c5, c6, r, bF, W, c7, c8, c9, X, bG, da, db, s, dc, dd int32
	var t, bH, Y, de, df, dg, Z, bI, dh, di, u, dj, dk, v, bJ, aa int32
	var dl, dm, dn, ab, bK, do, dp, w, dq, dr, x, bL, ac, ds, dt, du int32
	var ad, bM, dv, dw, y, dx, dy, z, bN, ae, dz, dA, dB, af, bO, dC int32
	var dD, bP, aN, bQ, aO, aP, bR, bS, bT, aQ, bU, dE, bV, aR, aS, A int32
	var dF, dG, B, bW, ag, dH, dI, dJ, ah, bX, dK, dL, C, dM, dN, D int32
	var bY, ai, dO, dP, dQ, aj, bZ, dR, dS, E, dT, dU, F, b0, ak, dV int32
	var dW, dX, al, b1, dY, dZ, G, d0, d1, H, b2, am, d2, d3, d4, an int32
	var b3, d5, d6, c int32
	var b4, d7, d8, d9, ea, eb, ec, ed, ee, ef, b5, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa int64
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if I&16777216 == 0 {
		goto x
	}
	c = 2
a:
	m.G0 = b + 112
	return c
x:
	if I&268435456 != 0 {
		c = 9
		goto a
	}
	if I&134217728 != 0 {
		c = 10
		goto a
	}
	if I&33554432 != 0 {
		c = 12
		goto a
	}
	if I&67108864 != 0 {
		c = 13
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn586(m, b9, d, b8)
	a = m.M
	if -1 < aT {
		goto y
	}
	ca = m.G0
	ao = ca - 16
	m.G0 = ao
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		b4 = 0
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cc = *(*int32)(unsafe.Add(a, _consts[100]))
	if cc == 2 {
		goto A
	}
	Fn8564(m, ao+15)
	a = m.M
A:
	cd = *(*int32)(unsafe.Add(a, _consts[101]))
	if cb == cd {
		goto B
	}
	Fn8565(m, b+80, K)
	a = m.M
	b4 = 1
z:
	*(*int64)(unsafe.Add(a, uint32(b+72))) = b4
	m.G0 = ao + 16
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if d7 != 1 {
		goto C
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
D:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ce)
	Fn8711(m, b)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = Fn586(m, cg, d, cf)
	a = m.M
	if -1 < aV {
		goto F
	}
	ch = m.G0
	ap = ch - 16
	m.G0 = ap
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		b5 = 0
		goto G
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = *(*int32)(unsafe.Add(a, _consts[100]))
	if cj == 2 {
		goto H
	}
	Fn8564(m, ap+15)
	a = m.M
H:
	ck = *(*int32)(unsafe.Add(a, _consts[101]))
	if ci == ck {
		goto I
	}
	Fn8565(m, b+80, N)
	a = m.M
	b5 = 1
G:
	*(*int64)(unsafe.Add(a, uint32(b+72))) = b5
	m.G0 = ap + 16
	eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if eg != 1 {
		goto J
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
K:
	el = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eo
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cl)
	Fn8711(m, b)
	a = m.M
L:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+87)))
	if cn&32 == 0 {
		goto M
	}
	c = 17
	goto a
N:
	c = 19
	goto a
C:
	e = b + 40
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if aT == 1 {
		goto N
	}
	goto E
B:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto D
O:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aU)
	goto P
J:
	f = b + 40
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if aV != 1 {
		goto L
	}
	c = 20
	goto a
I:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto K
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aW)
	goto R
M:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if aX == 20193232 {
		g = l1
		goto b
	}
	cp = Fn2627(m, aX, 20193232)
	a = m.M
	if cp != 0 {
		g = l1
		goto b
	}
	cq = 0
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= J {
		g = cq
		goto b
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = J + 1
	if J == 1073741823 {
		g = cr
		goto b
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = J
	if J != 0 {
		g = aY
		goto b
	}
	Fn2144(m, 20193232)
	a = m.M
	g = aY
b:
	if g != 0 {
		c = 18
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == 20150792 {
		c = 3
		goto a
	}
	aZ = 5
	if P == 20182860 {
		c = aZ
		goto a
	}
	a0 = 20182860
	aq = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if aq != 0 {
		goto S
	}
	ar = P
T:
	if ar != a0 {
		goto U
	}
	au = 1
h:
	if au != 0 {
		c = aZ
		goto a
	}
	a6 = 11
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av == 20152128 {
		c = a6
		goto a
	}
	a7 = 20152128
	aw = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if aw != 0 {
		goto V
	}
	ax = av
W:
	if ax != a7 {
		goto X
	}
	aA = 1
i:
	if aA != 0 {
		c = a6
		goto a
	}
	bd = 14
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == 20213584 {
		c = bd
		goto a
	}
	be = 20213584
	aC = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	if aC != 0 {
		goto Y
	}
	aD = aB
Z:
	if aD != be {
		goto aa
	}
	aG = 1
j:
	if aG != 0 {
		c = bd
		goto a
	}
	bk = 15
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH == 20214160 {
		c = bk
		goto a
	}
	bl = 20214160
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aI != 0 {
		goto ab
	}
	aJ = aH
ac:
	if aJ != bl {
		goto ad
	}
	aM = 1
k:
	if aM != 0 {
		c = bk
		goto a
	}
	h = b + 72
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = m.G0
	i = cx - 48
	m.G0 = i
	br = Fn585(m, d, cw)
	a = m.M
	if -1 < br {
		goto ae
	}
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cz = *(*int32)(unsafe.Add(a, _consts[100]))
	if cz == 2 {
		goto ag
	}
	Fn8564(m, i+47)
	a = m.M
ag:
	cA = *(*int32)(unsafe.Add(a, _consts[101]))
	if cy == cA {
		goto ah
	}
	Fn8565(m, i+8, Q)
	a = m.M
ai:
	R = i + 8
	ep = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = es
	bs = 1
aj:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	m.G0 = i + 48
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cB != 0 {
		goto ak
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if cC == 0 {
		goto l
	}
	c = 16
	goto a
c:
	au = at
	goto h
S:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if a3 < 1 {
		at = a2
		goto c
	}
	as = aq + 16
	a4 = a3
al:
	cs = *(*int32)(unsafe.Add(a, uint32(as)))
	if cs == a0 {
		goto am
	}
	a5 = a4 + -1
	if a5 == 0 {
		at = a2
		goto c
	}
	as = as + 4
	a4 = a5
	goto al
an:
	at = 0
	goto c
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(ar+128)))
	if a1 != 0 {
		ar = a1
		goto T
	}
	goto an
am:
	au = 1
	goto h
d:
	aA = az
	goto i
V:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if ba < 1 {
		az = a9
		goto d
	}
	ay = aw + 16
	bb = ba
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ct == a7 {
		goto ap
	}
	bc = bb + -1
	if bc == 0 {
		az = a9
		goto d
	}
	ay = ay + 4
	bb = bc
	goto ao
aq:
	az = 0
	goto d
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax+128)))
	if a8 != 0 {
		ax = a8
		goto W
	}
	goto aq
ap:
	aA = 1
	goto i
e:
	aG = aF
	goto j
Y:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if bh < 1 {
		aF = bg
		goto e
	}
	aE = aC + 16
	bi = bh
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cu == be {
		goto as
	}
	bj = bi + -1
	if bj == 0 {
		aF = bg
		goto e
	}
	aE = aE + 4
	bi = bj
	goto ar
at:
	aF = 0
	goto e
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(aD+128)))
	if bf != 0 {
		aD = bf
		goto Z
	}
	goto at
as:
	aG = 1
	goto j
f:
	aM = aL
	goto k
ab:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if bo < 1 {
		aL = bn
		goto f
	}
	aK = aI + 16
	bp = bo
au:
	cv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cv == bl {
		goto av
	}
	bq = bp + -1
	if bq == 0 {
		aL = bn
		goto f
	}
	aK = aK + 4
	bp = bq
	goto au
aw:
	aL = 0
	goto f
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(aJ+128)))
	if bm != 0 {
		aJ = bm
		goto ac
	}
	goto aw
av:
	aM = 1
	goto k
ah:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(base.B2i32(br == 1))
	bs = 0
	goto aj
af:
	Fn8566(m, i+8)
	a = m.M
	goto ai
l:
	cD = Fn8714(m, d)
	a = m.M
	if cD == 0 {
		goto ax
	}
	c = 21
	goto a
ak:
	Fn8711(m, b+72)
	a = m.M
	goto l
ax:
	cE = Fn8715(m, d)
	a = m.M
	if cE != 0 {
		c = 22
		goto a
	}
	cF = Fn8716(m, d)
	a = m.M
	if cF != 0 {
		c = 23
		goto a
	}
	cG = Fn8717(m, d)
	a = m.M
	if cG != 0 {
		c = 24
		goto a
	}
	cH = m.G0
	j = cH - 48
	m.G0 = j
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if cI == 3 {
		bt = 20514352
		goto ay
	}
	Fn8547(m, j+8)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cJ != 0 {
		goto az
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = cK
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != bv {
		goto aA
	}
	bw = 1
aB:
	m.G0 = j + 48
	if bw != 0 {
		c = 25
		goto a
	}
	cM = m.G0
	k = cM - 48
	m.G0 = k
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if cN == 3 {
		bx = 20514768
		goto aC
	}
	Fn8545(m, k+8)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cO != 0 {
		goto aD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = cP
aC:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by != bz {
		goto aE
	}
	bA = 1
aF:
	m.G0 = k + 48
	if bA == 0 {
		goto aG
	}
	c = 26
	goto a
az:
	Fn8602(m, j+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cL = Fn2627(m, bu, bv)
	a = m.M
	bw = base.B2i32(cL != 0)
	goto aB
aG:
	l = b + 72
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cS = m.G0
	n = cS - 48
	m.G0 = n
	bB = Fn585(m, d, cR)
	a = m.M
	if -1 < bB {
		goto aH
	}
	S = Fn4125(m)
	a = m.M
	if S == 0 {
		goto aI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cU = *(*int32)(unsafe.Add(a, _consts[100]))
	if cU == 2 {
		goto aJ
	}
	Fn8564(m, n+47)
	a = m.M
aJ:
	cV = *(*int32)(unsafe.Add(a, _consts[101]))
	if cT == cV {
		goto aK
	}
	Fn8565(m, n+8, S)
	a = m.M
aL:
	T = n + 8
	et = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ew
	bC = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bC)
	m.G0 = n + 48
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cW != 0 {
		goto aN
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if cX == 0 {
		goto m
	}
	c = 6
	goto a
aD:
	Fn8602(m, k+16, 19579831, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cQ = Fn2627(m, by, bz)
	a = m.M
	bA = base.B2i32(cQ != 0)
	goto aF
aK:
	Fn8570(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(base.B2i32(bB == 1))
	bC = 0
	goto aM
aI:
	Fn8566(m, n+8)
	a = m.M
	goto aL
m:
	o = b + 72
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = m.G0
	p = cZ - 48
	m.G0 = p
	bD = Fn585(m, d, cY)
	a = m.M
	if -1 < bD {
		goto aO
	}
	U = Fn4125(m)
	a = m.M
	if U == 0 {
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c1 = *(*int32)(unsafe.Add(a, _consts[100]))
	if c1 == 2 {
		goto aQ
	}
	Fn8564(m, p+47)
	a = m.M
aQ:
	c2 = *(*int32)(unsafe.Add(a, _consts[101]))
	if c0 == c2 {
		goto aR
	}
	Fn8565(m, p+8, U)
	a = m.M
aS:
	V = p + 8
	ex = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eA
	bE = 1
aT:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bE)
	m.G0 = p + 48
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if c3 != 0 {
		goto aU
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if c4 == 0 {
		goto n
	}
	c = 7
	goto a
aN:
	Fn8711(m, b+72)
	a = m.M
	goto m
aR:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(base.B2i32(bD == 1))
	bE = 0
	goto aT
aP:
	Fn8566(m, p+8)
	a = m.M
	goto aS
n:
	q = b + 72
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c6 = m.G0
	r = c6 - 48
	m.G0 = r
	bF = Fn585(m, d, c5)
	a = m.M
	if -1 < bF {
		goto aV
	}
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto aW
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c8 = *(*int32)(unsafe.Add(a, _consts[100]))
	if c8 == 2 {
		goto aX
	}
	Fn8564(m, r+47)
	a = m.M
aX:
	c9 = *(*int32)(unsafe.Add(a, _consts[101]))
	if c7 == c9 {
		goto aY
	}
	Fn8565(m, r+8, W)
	a = m.M
aZ:
	X = r + 8
	eB = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eE
	bG = 1
a0:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bG)
	m.G0 = r + 48
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if da != 0 {
		goto a1
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if db == 0 {
		goto o
	}
	c = 33
	goto a
aU:
	Fn8711(m, b+72)
	a = m.M
	goto n
aY:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(base.B2i32(bF == 1))
	bG = 0
	goto a0
aW:
	Fn8566(m, r+8)
	a = m.M
	goto aZ
o:
	s = b + 72
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dd = m.G0
	t = dd - 48
	m.G0 = t
	bH = Fn585(m, d, dc)
	a = m.M
	if -1 < bH {
		goto a2
	}
	Y = Fn4125(m)
	a = m.M
	if Y == 0 {
		goto a3
	}
	de = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	df = *(*int32)(unsafe.Add(a, _consts[100]))
	if df == 2 {
		goto a4
	}
	Fn8564(m, t+47)
	a = m.M
a4:
	dg = *(*int32)(unsafe.Add(a, _consts[101]))
	if de == dg {
		goto a5
	}
	Fn8565(m, t+8, Y)
	a = m.M
a6:
	Z = t + 8
	eF = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = eI
	bI = 1
a7:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bI)
	m.G0 = t + 48
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dh != 0 {
		goto a8
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if di == 0 {
		goto p
	}
	c = 29
	goto a
a1:
	Fn8711(m, b+72)
	a = m.M
	goto o
a5:
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(base.B2i32(bH == 1))
	bI = 0
	goto a7
a3:
	Fn8566(m, t+8)
	a = m.M
	goto a6
p:
	u = b + 72
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dk = m.G0
	v = dk - 48
	m.G0 = v
	bJ = Fn585(m, d, dj)
	a = m.M
	if -1 < bJ {
		goto a9
	}
	aa = Fn4125(m)
	a = m.M
	if aa == 0 {
		goto ba
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dm = *(*int32)(unsafe.Add(a, _consts[100]))
	if dm == 2 {
		goto bb
	}
	Fn8564(m, v+47)
	a = m.M
bb:
	dn = *(*int32)(unsafe.Add(a, _consts[101]))
	if dl == dn {
		goto bc
	}
	Fn8565(m, v+8, aa)
	a = m.M
bd:
	ab = v + 8
	eJ = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eM
	bK = 1
be:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bK)
	m.G0 = v + 48
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if do != 0 {
		goto bf
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dp == 0 {
		goto q
	}
	c = 30
	goto a
a8:
	Fn8711(m, b+72)
	a = m.M
	goto p
bc:
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(base.B2i32(bJ == 1))
	bK = 0
	goto be
ba:
	Fn8566(m, v+8)
	a = m.M
	goto bd
q:
	w = b + 72
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dr = m.G0
	x = dr - 48
	m.G0 = x
	bL = Fn585(m, d, dq)
	a = m.M
	if -1 < bL {
		goto bg
	}
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto bh
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dt = *(*int32)(unsafe.Add(a, _consts[100]))
	if dt == 2 {
		goto bi
	}
	Fn8564(m, x+47)
	a = m.M
bi:
	du = *(*int32)(unsafe.Add(a, _consts[101]))
	if ds == du {
		goto bj
	}
	Fn8565(m, x+8, ac)
	a = m.M
bk:
	ad = x + 8
	eN = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eQ
	bM = 1
bl:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bM)
	m.G0 = x + 48
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dv != 0 {
		goto bm
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dw == 0 {
		goto r
	}
	c = 31
	goto a
bf:
	Fn8711(m, b+72)
	a = m.M
	goto q
bj:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(base.B2i32(bL == 1))
	bM = 0
	goto bl
bh:
	Fn8566(m, x+8)
	a = m.M
	goto bk
r:
	y = b + 72
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dy = m.G0
	z = dy - 48
	m.G0 = z
	bN = Fn585(m, d, dx)
	a = m.M
	if -1 < bN {
		goto bn
	}
	ae = Fn4125(m)
	a = m.M
	if ae == 0 {
		goto bo
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dA = *(*int32)(unsafe.Add(a, _consts[100]))
	if dA == 2 {
		goto bp
	}
	Fn8564(m, z+47)
	a = m.M
bp:
	dB = *(*int32)(unsafe.Add(a, _consts[101]))
	if dz == dB {
		goto bq
	}
	Fn8565(m, z+8, ae)
	a = m.M
br:
	af = z + 8
	eR = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eU
	bO = 1
bs:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bO)
	m.G0 = z + 48
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dC != 0 {
		goto bt
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dD == 0 {
		goto s
	}
	c = 32
	goto a
bm:
	Fn8711(m, b+72)
	a = m.M
	goto r
bq:
	Fn8570(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(base.B2i32(bN == 1))
	bO = 0
	goto bs
bo:
	Fn8566(m, z+8)
	a = m.M
	goto br
s:
	bP = 34
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN == 20158236 {
		c = bP
		goto a
	}
	bQ = 20158236
	aO = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	if aO != 0 {
		goto bu
	}
	aP = aN
bv:
	if aP != bQ {
		goto bw
	}
	aS = 1
t:
	if aS != 0 {
		c = bP
		goto a
	}
	A = b + 72
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dG = m.G0
	B = dG - 48
	m.G0 = B
	bW = Fn585(m, d, dF)
	a = m.M
	if -1 < bW {
		goto bx
	}
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto by
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[100]))
	if dI == 2 {
		goto bz
	}
	Fn8564(m, B+47)
	a = m.M
bz:
	dJ = *(*int32)(unsafe.Add(a, _consts[101]))
	if dH == dJ {
		goto bA
	}
	Fn8565(m, B+8, ag)
	a = m.M
bB:
	ah = B + 8
	eV = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eY
	bX = 1
bC:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bX)
	m.G0 = B + 48
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dK != 0 {
		goto bD
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dL == 0 {
		goto u
	}
	c = 35
	goto a
bt:
	Fn8711(m, b+72)
	a = m.M
	goto s
g:
	aS = aR
	goto t
bu:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if bT < 1 {
		aR = bS
		goto g
	}
	aQ = aO + 16
	bU = bT
bE:
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dE == bQ {
		goto bF
	}
	bV = bU + -1
	if bV == 0 {
		aR = bS
		goto g
	}
	aQ = aQ + 4
	bU = bV
	goto bE
bG:
	aR = 0
	goto g
bw:
	bR = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if bR != 0 {
		aP = bR
		goto bv
	}
	goto bG
bF:
	aS = 1
	goto t
bA:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(base.B2i32(bW == 1))
	bX = 0
	goto bC
by:
	Fn8566(m, B+8)
	a = m.M
	goto bB
u:
	C = b + 72
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dN = m.G0
	D = dN - 48
	m.G0 = D
	bY = Fn585(m, d, dM)
	a = m.M
	if -1 < bY {
		goto bH
	}
	ai = Fn4125(m)
	a = m.M
	if ai == 0 {
		goto bI
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dP = *(*int32)(unsafe.Add(a, _consts[100]))
	if dP == 2 {
		goto bJ
	}
	Fn8564(m, D+47)
	a = m.M
bJ:
	dQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if dO == dQ {
		goto bK
	}
	Fn8565(m, D+8, ai)
	a = m.M
bL:
	aj = D + 8
	eZ = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = e2
	bZ = 1
bM:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bZ)
	m.G0 = D + 48
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dR != 0 {
		goto bN
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dS == 0 {
		goto v
	}
	c = 36
	goto a
bD:
	Fn8711(m, b+72)
	a = m.M
	goto u
bK:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(base.B2i32(bY == 1))
	bZ = 0
	goto bM
bI:
	Fn8566(m, D+8)
	a = m.M
	goto bL
v:
	E = b + 72
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dU = m.G0
	F = dU - 48
	m.G0 = F
	b0 = Fn585(m, d, dT)
	a = m.M
	if -1 < b0 {
		goto bO
	}
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto bP
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dW = *(*int32)(unsafe.Add(a, _consts[100]))
	if dW == 2 {
		goto bQ
	}
	Fn8564(m, F+47)
	a = m.M
bQ:
	dX = *(*int32)(unsafe.Add(a, _consts[101]))
	if dV == dX {
		goto bR
	}
	Fn8565(m, F+8, ak)
	a = m.M
bS:
	al = F + 8
	e3 = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = e6
	b1 = 1
bT:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b1)
	m.G0 = F + 48
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dY != 0 {
		goto bU
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if dZ == 0 {
		goto w
	}
	c = 37
	goto a
bN:
	Fn8711(m, b+72)
	a = m.M
	goto v
bR:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(base.B2i32(b0 == 1))
	b1 = 0
	goto bT
bP:
	Fn8566(m, F+8)
	a = m.M
	goto bS
w:
	G = b + 72
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d1 = m.G0
	H = d1 - 48
	m.G0 = H
	b2 = Fn585(m, d, d0)
	a = m.M
	if -1 < b2 {
		goto bV
	}
	am = Fn4125(m)
	a = m.M
	if am == 0 {
		goto bW
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d3 = *(*int32)(unsafe.Add(a, _consts[100]))
	if d3 == 2 {
		goto bX
	}
	Fn8564(m, H+47)
	a = m.M
bX:
	d4 = *(*int32)(unsafe.Add(a, _consts[101]))
	if d2 == d4 {
		goto bY
	}
	Fn8565(m, H+8, am)
	a = m.M
bZ:
	an = H + 8
	e7 = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fa
	b3 = 1
b0:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(b3)
	m.G0 = H + 48
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if d5 != 0 {
		goto b1
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if d6 != 0 {
		goto b2
	}
	c = 39
	goto a
bU:
	Fn8711(m, b+72)
	a = m.M
	goto w
bY:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(base.B2i32(b2 == 1))
	b3 = 0
	goto b0
bW:
	Fn8566(m, H+8)
	a = m.M
	goto bZ
b1:
	Fn8711(m, b+72)
	a = m.M
	c = 39
	goto a
b2:
	c = 38
	goto a
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, ag, ah, ai, au, av, aw, ax, W, X, R, S, o, p, q, r int64
	var s, t, u, T, U, h, ay, az, aA, b, v, w, x, y, z, A int64
	var B, aB, aC, c, i, aD, aj, aE, d, C, D, E, F, G, H, I int64
	var ak, aF, e, j, al, am, aG, f, J, K, L, N, O, P, Q, aH int64
	var g, k, an, n, V, Y, Z, aa, ab, ac, ad, ae, l int64
	var ao, ap, af, aq, ar, as int32
	at = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ag = (at + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		if 16 < uint32(l2) {
			aj = *(*int64)(unsafe.Add(a, uint32(l0)))
			ap = l1 + l2 + -16
			aE = *(*int64)(unsafe.Add(a, uint32(ap)))
			d = aj ^ aE
			C = 56
			D = 65280
			E = 40
			F = 16711680
			G = 24
			H = 4278190080
			I = 8
			ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			aF = *(*int64)(unsafe.Add(a, uint32(ap)+8))
			e = ak ^ aF
			j = (d<<(uint(C)%64) | d&D<<(uint(E)%64) | (d&F<<(uint(G)%64) | d&H<<(uint(I)%64)) | (int64(uint64(d)>>(uint(I)%64))&H | int64(uint64(d)>>(uint(G)%64))&F | (int64(uint64(d)>>(uint(E)%64))&D | int64(uint64(d)>>(uint(C)%64))))) * (e ^ -1)
			al = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			af = l1
			aq = l2
			am = base.I64_rotl(j<<(uint(C)%64)|j&D<<(uint(E)%64)|(j&F<<(uint(G)%64)|j&H<<(uint(I)%64))|(int64(uint64(j)>>(uint(I)%64))&H|int64(uint64(j)>>(uint(G)%64))&F|(int64(uint64(j)>>(uint(E)%64))&D|int64(uint64(j)>>(uint(C)%64))))^(al+ag)^(e<<(uint(C)%64)|e&D<<(uint(E)%64)|(e&F<<(uint(G)%64)|e&H<<(uint(I)%64))|(int64(uint64(e)>>(uint(I)%64))&H|int64(uint64(e)>>(uint(G)%64))&F|(int64(uint64(e)>>(uint(E)%64))&D|int64(uint64(e)>>(uint(C)%64)))))*d, int64(23))
			for {
				aG = *(*int64)(unsafe.Add(a, uint32(af)))
				f = aj ^ aG
				J = 56
				K = 65280
				L = 40
				N = 16711680
				O = 24
				P = 4278190080
				Q = 8
				aH = *(*int64)(unsafe.Add(a, uint32(af)+8))
				g = ak ^ aH
				k = (f<<(uint(J)%64) | f&K<<(uint(L)%64) | (f&N<<(uint(O)%64) | f&P<<(uint(Q)%64)) | (int64(uint64(f)>>(uint(Q)%64))&P | int64(uint64(f)>>(uint(O)%64))&N | (int64(uint64(f)>>(uint(L)%64))&K | int64(uint64(f)>>(uint(J)%64))))) * (g ^ -1)
				an = base.I64_rotl(k<<(uint(J)%64)|k&K<<(uint(L)%64)|(k&N<<(uint(O)%64)|k&P<<(uint(Q)%64))|(int64(uint64(k)>>(uint(Q)%64))&P|int64(uint64(k)>>(uint(O)%64))&N|(int64(uint64(k)>>(uint(L)%64))&K|int64(uint64(k)>>(uint(J)%64))))^(am+al)^(g<<(uint(J)%64)|g&K<<(uint(L)%64)|(g&N<<(uint(O)%64)|g&P<<(uint(Q)%64))|(int64(uint64(g)>>(uint(Q)%64))&P|int64(uint64(g)>>(uint(O)%64))&N|(int64(uint64(g)>>(uint(L)%64))&K|int64(uint64(g)>>(uint(J)%64)))))*f, int64(23))
				ar = 16
				as = aq + -16
				if uint32(ar) < uint32(as) {
					af = af + ar
					aq = as
					am = an
					continue
				}
				break
				break
			}
			n = an
		} else {
			az = *(*int64)(unsafe.Add(a, uint32(l0)))
			aA = *(*int64)(unsafe.Add(a, uint32(l1)))
			b = az ^ aA
			v = 56
			w = 65280
			x = 40
			y = 16711680
			z = 24
			A = 4278190080
			B = 8
			aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			aC = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
			c = aB ^ aC
			i = (b<<(uint(v)%64) | b&w<<(uint(x)%64) | (b&y<<(uint(z)%64) | b&A<<(uint(B)%64)) | (int64(uint64(b)>>(uint(B)%64))&A | int64(uint64(b)>>(uint(z)%64))&y | (int64(uint64(b)>>(uint(x)%64))&w | int64(uint64(b)>>(uint(v)%64))))) * (c ^ -1)
			aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			n = base.I64_rotl(i<<(uint(v)%64)|i&w<<(uint(x)%64)|(i&y<<(uint(z)%64)|i&A<<(uint(B)%64))|(int64(uint64(i)>>(uint(B)%64))&A|int64(uint64(i)>>(uint(z)%64))&y|(int64(uint64(i)>>(uint(x)%64))&w|int64(uint64(i)>>(uint(v)%64))))^(aD+ag)^(c<<(uint(v)%64)|c&w<<(uint(x)%64)|(c&y<<(uint(z)%64)|c&A<<(uint(B)%64))|(int64(uint64(c)>>(uint(B)%64))&A|int64(uint64(c)>>(uint(z)%64))&y|(int64(uint64(c)>>(uint(x)%64))&w|int64(uint64(c)>>(uint(v)%64)))))*b, int64(23))
		}
	} else {
		if 1 < uint32(l2) {
			ao = l1 + l2
			if 3 < uint32(l2) {
				aw = int64(*(*uint32)(unsafe.Add(a, uint32(ao+-4))))
				ax = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				W = ax
				X = aw
			} else {
				au = int64(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
				av = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
				W = av
				X = au
			}
		} else {
			ah = 0
			if l2 != 1 {
				W = ah
				X = ah
			} else {
				ai = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
				W = ai
				X = ai
			}
		}
		R = *(*int64)(unsafe.Add(a, uint32(l0)))
		S = R ^ W
		o = 56
		p = 65280
		q = 40
		r = 16711680
		s = 24
		t = 4278190080
		u = 8
		T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		U = T ^ X
		h = (S<<(uint(o)%64) | S&p<<(uint(q)%64) | (S&r<<(uint(s)%64) | S&t<<(uint(u)%64)) | (int64(uint64(R)>>(uint(u)%64))&t | int64(uint64(R)>>(uint(s)%64))&r | (int64(uint64(R)>>(uint(q)%64))&p | int64(uint64(R)>>(uint(o)%64))))) * (U ^ -1)
		ay = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		n = base.I64_rotl(h<<(uint(o)%64)|h&p<<(uint(q)%64)|(h&r<<(uint(s)%64)|h&t<<(uint(u)%64))|(int64(uint64(h)>>(uint(u)%64))&t|int64(uint64(h)>>(uint(s)%64))&r|(int64(uint64(h)>>(uint(q)%64))&p|int64(uint64(h)>>(uint(o)%64))))^(ay+ag)^(U<<(uint(o)%64)|U&p<<(uint(q)%64)|(U&r<<(uint(s)%64)|U&t<<(uint(u)%64))|(int64(uint64(T)>>(uint(u)%64))&t|int64(uint64(T)>>(uint(s)%64))&r|(int64(uint64(T)>>(uint(q)%64))&p|int64(uint64(T)>>(uint(o)%64)))))*S, int64(23))
	}
	V = n ^ 255
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	l = (V<<(uint(Y)%64) | V&Z<<(uint(aa)%64) | (V&ab<<(uint(ac)%64) | V&ad<<(uint(ae)%64)) | (int64(uint64(n)>>(uint(ae)%64))&ad | int64(uint64(n)>>(uint(ac)%64))&ab | (int64(uint64(n)>>(uint(aa)%64))&Z | int64(uint64(n)>>(uint(Y)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l<<(uint(Y)%64) | l&Z<<(uint(aa)%64) | (l&ab<<(uint(ac)%64) | l&ad<<(uint(ae)%64)) | (int64(uint64(l)>>(uint(ae)%64))&ad | int64(uint64(l)>>(uint(ac)%64))&ab | (int64(uint64(l)>>(uint(aa)%64))&Z | int64(uint64(l)>>(uint(Y)%64)))) ^ V*3278503208170049880
	return
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, ac, b, ad, ae, w, af, ag, d, x, y, ah, ai, aj, ak, z int32
	var al, am, e, an, ao, ap, aq, ar, j, as, at, au, av, aw, A, ax int32
	var ay, f, B, C, az, aA, aB, aC, D, aD, aE, c, aF, E, F, aG int32
	var aH, aI, aJ, l, aK, aL, aM, G, H, I, n, J, K, i, s, aN int32
	var L, aO, aP, g, aQ, N, O, t, P, Q, o, p, R, u, S, h int32
	var q, v, aR, aS, r, T, U, V, k, W, aT, aU, X, Y, Z, aa int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by int64
	_, _, _ = ab, au, aL
	ab = 0
	ac = m.G0
	b = ac - 240
	m.G0 = b
	aV = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aV
	ad = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 239
	if ad == 2 {
		z = 20512556
		goto m
	}
	ae = 20512552
	w = b + 128
	af = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = af
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	aW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	ai = *(*int32)(unsafe.Add(a, _consts[105]))
	if ai != 2 {
		goto n
	}
	Fn4273(m, y)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = x
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if ak == aj {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = d + 32
	z = 20512556
m:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+24, al, z)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am != 1 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
n:
	Fn8670(m, ae, d+8)
	a = m.M
	goto g
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9426(m, b+24, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 1 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a3
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
f:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto a
	}
q:
	Fn2144(m, e)
	a = m.M
	goto a
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	Fn9427(m, b+152, b+4)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if as != 1 {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
	goto f
r:
	at = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	au = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a9
	av = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 239
	if av == 2 {
		D = 20512572
		goto s
	}
	aw = 20512568
	A = b + 128
	ax = 0
	ay = m.G0
	f = ay - 32
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = ax
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	ba = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ba
	aA = *(*int32)(unsafe.Add(a, _consts[109]))
	if aA != 2 {
		goto t
	}
	Fn4273(m, C)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = B
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aC == aB {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = f + 32
	D = 20512572
s:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn9338(m, b+24, e, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE != 1 {
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, aU)
	a = m.M
	goto h
t:
	Fn8670(m, aw, f+8)
	a = m.M
	goto i
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	Fn9226(m, b+24, b+128, l2, l3)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF == 0 {
		goto w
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
c:
	s = 0
	Fn9428(m, b+192, b, s)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if aN == s {
		goto x
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + -1
	if V != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn8868(m, k+8)
	a = m.M
	if k == -1 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W + -1
	if W != 1 {
		goto j
	}
	Fn12725(m, k)
	a = m.M
j:
	goto b
y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		i = n
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		i = n
		goto c
	}
	Fn2144(m, c)
	a = m.M
	i = n
	goto c
v:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aG == 3 {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	switch aH {
	default:
	case 2:
		goto z
	case 3:
		goto k
	}
	aI = 0
	aJ = 2
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(aJ)
	l = Fn12722(m, 112)
	a = m.M
	if l == aI {
		goto A
	}
	aK = 32
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	aL = 0
	aM = 3
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(aM)
	*(*int32)(unsafe.Add(a, _consts[111])) = l
k:
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H <= -1 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	i = I
	goto c
z:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if L == 0 {
		o = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9429(m, b+24, aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto B
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+8)
	p = b + 128
	R = 16967977
	u = b + 24
	S = 1
	if u&S == 0 {
		goto C
	}
	h = int32(uint32(u) >> 1)
	if h == 0 {
		v = S
		goto l
	}
	q = Fn12722(m, h)
	a = m.M
	if q == 0 {
		goto D
	}
	if h == 0 {
		v = q
		goto l
	}
	base.MemoryCopy(m, q, R, h)
	v = q
l:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p))) = h
E:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bv
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bw
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aS)
	bx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	r = Fn12722(m, 112)
	a = m.M
	if r != 0 {
		goto F
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	Fn9226(m, b+24, b+128, l2, l3)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aQ != 1 {
		goto G
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
G:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		o = t
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		o = t
		goto e
	}
	Fn2144(m, g)
	a = m.M
	o = t
	goto e
D:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8591(m, p, R, u)
	a = m.M
	goto E
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto a
	}
	goto q
F:
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	base.MemoryCopy(m, r+8, b+24, int32(104))
	goto H
}
func Fn9529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, b, D, P, j, Q, R, a4, d, S, e, a5, a6, s, T, g int32
	var a7, c, a8, a9, v, ba, U, V, E, W, bb, bc, o, F, w, bd int32
	var X, Y, Z, aa, be, G, x, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var ab, ac, bo, bp, bq, br, ad, ae, k, bs, t, bt, bu, af, ag, l int32
	var ah, bv, ai, H, bw, aj, ak, al, bx, by, am, y, an, bz, bA, bB int32
	var p, ao, ap, bC, bD, bE, bF, aq, bG, bH, z, bI, ar, A, as, bJ int32
	var at, f, bK, bL, i, au, I, u, av, bM, bN, bO, aw, ax, n, B int32
	var ay, az, aA, aB, bP, bQ, h, aC, aD, aE, aF, aG, aH, aI, J, aJ int32
	var aK, K, C, L, aL, aM, aN, aO, aP, aQ, aR, aS, bR, q, N, aT int32
	var bS, bT, bU, aU, aV, bV, bW, aW, aX, aY, aZ int32
	var O, bX, bY, bZ, b0, b1, b2, b3, b4, a0, r, b5, b6, b7, b8, b9 int64
	var ca, a1, a2, cb int64
	a3 = m.G0
	b = a3 - 160
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(P) < uint32(Q) {
		goto t
	}
	R = Q
u:
	if uint32(R) <= uint32(D) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = *(*int32)(unsafe.Add(a, uint32(a4+D<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
v:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+87)))
	if a6&16 != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741824 <= s {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = s + 1
	if s == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, 20225472)
	a = m.M
d:
	T = 8
	g = b + T
	a7 = m.G0
	c = a7 - 80
	m.G0 = c
	Fn9706(m, c+T, d)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if bX != 1 {
		goto x
	}
	bY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	E = 1
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	m.G0 = c + 80
	W = 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb != W {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bc == 0 {
		k = j
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto A
	}
	m.T0[w].(func(*base.Module, int32))(m, F)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bd == 0 {
		k = w
		goto b
	}
	Fn12726(m, F)
	a = m.M
	k = w
b:
	bs = m.G0
	t = bs - 16
	m.G0 = t
	if d != 0 {
		goto B
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	r = -1
h:
	m.G0 = t + 16
	if r != -1 {
		goto C
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	am = by + 88
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bx
	if y == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bz = *(*int32)(unsafe.Add(a, _consts[100]))
	if bz == 2 {
		goto D
	}
	bA = 0
	bB = m.G0
	p = bB - 16
	m.G0 = p
	ao = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = bA
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 159
	bC = *(*int32)(unsafe.Add(a, _consts[100]))
	if bC != 2 {
		goto E
	}
	Fn4273(m, ap)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = ao
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bE == bD {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = p + 16
D:
	bF = *(*int32)(unsafe.Add(a, _consts[101]))
	if an != bF {
		goto F
	}
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 160
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto k
t:
	R = P
	goto u
m:
	cb = *(*int64)(unsafe.Add(a, uint32(e)))
	if cb == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bR == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if N == 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if aT == 0 {
		goto H
	}
	m.T0[aT].(func(*base.Module, int32))(m, N)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bS != 0 {
		Fn12726(m, N)
		a = m.M
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+37)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(bW)
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		L = K
		goto o
	}
	C = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		L = C
		goto o
	}
	Fn2144(m, d)
	a = m.M
	L = C
o:
	aL = aK | aH&255
	aM = 0
	if aJ != 0 {
		goto I
	}
	aW = aM
	aX = aI
	aY = aL
	aZ = J
	goto l
p:
	aH = aC
	aI = aD
	J = aE
	aJ = aF
	aK = aG
	goto n
J:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bQ = m.G0
	h = bQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 159
	a1 = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a1)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a1)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = bP
	aX = X
	aY = d
	aZ = Y
	goto l
i:
	az = base.I32_wrap_i64(r)
	aA = az >> 31
	aB = az ^ aA - aA
	aC = aB
	aD = 2
	aE = k
	aF = 0
	aG = aB & -256
	goto p
a:
	B = Fn12723(m, 8)
	a = m.M
	if B == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(B))) = 19592370
	ay = 0
	aH = ay
	aI = n
	J = B
	aJ = 1
	aK = ay
	goto n
N:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[106]))
	if bN < bO {
		goto O
	}
	Fn8601(m, i)
	a = m.M
	n = i
	goto a
q:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if av == 0 {
		goto P
	}
	m.T0[av].(func(*base.Module, int32))(m, I)
	a = m.M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bM == 0 {
		n = u
		goto a
	}
	Fn12726(m, I)
	a = m.M
	n = u
	goto a
F:
	A = b + 112
	as = 0
	bJ = m.G0
	at = 48
	f = bJ - at
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(as)
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bK)
	Fn11411(m, f+36, f+47)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = ca
	m.G0 = f + at
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == 0 {
		n = an
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if au == 0 {
		goto N
	}
	I = au
	u = i
	goto q
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = ar
	aD = W
	aE = j
	aF = 0
	aG = ar & -256
	goto p
z:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[106]))
	if bq < br {
		goto Q
	}
	Fn8601(m, o)
	a = m.M
	k = j
	goto b
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = Fn3114(m, d, b+8)
	a = m.M
	if Y != 0 {
		goto M
	}
	Z = b + 85
	aa = b + 56
	be = m.G0
	G = be - 16
	m.G0 = G
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bg = *(*int32)(unsafe.Add(a, _consts[100]))
	if bg == 2 {
		goto S
	}
	Fn8564(m, G+15)
	a = m.M
S:
	bh = *(*int32)(unsafe.Add(a, _consts[101]))
	if bf == bh {
		goto T
	}
	Fn8565(m, aa, x)
	a = m.M
U:
	m.G0 = G + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto r
	}
	Fn2144(m, d)
	a = m.M
r:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bp)
	aN = bi
	aO = bj
	aP = bk
	aQ = bl
	a2 = b3
	aR = bm
	aS = bn
	goto m
V:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if !(4294967295 < uint64(O)) {
		*(*uint32)(unsafe.Add(a, uint32(g)+4)) = uint32(O)
		E = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	a8 = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if a8 != 0 {
		goto W
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b1
	v = Fn12722(m, 12)
	a = m.M
	if v == 0 {
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ba
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(v))) = b2
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	V = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(U)
	E = V
	goto g
T:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8566(m, aa)
	a = m.M
	goto U
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	Fn2144(m, o)
	a = m.M
	k = j
	goto b
C:
	if -2147483648 <= r {
		goto X
	}
	aq = 19642038
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 144
	bG = Fn8815(m, b+8, aq, 38)
	a = m.M
	if bG != 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	z = Fn12723(m, 12)
	a = m.M
	if z == 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bI
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(z))) = b6
	I = z
	u = 19765956
	goto q
B:
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+84)))
	af = bu & 16777216
	if af != 0 {
		l = d
		goto s
	}
	ag = Fn507(m, d)
	a = m.M
	if ag != 0 {
		l = ag
		goto s
	}
	r = -1
	goto h
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(ah) {
		goto Z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_s(bv * (1 - ah&3))
	aj = 0
aa:
	if af != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aj != 0 {
		goto ab
	}
	a0 = b4
ac:
	r = a0
	goto h
Z:
	ai = 8
	H = 1
	bw = Fn1664(m, l, t+ai, ai, H, H, H)
	a = m.M
	aj = int32(uint32(bw) >> 31)
	goto aa
ab:
	a0 = -1
	goto ac
E:
	Fn11406(m, p+4)
	a = m.M
	goto j
X:
	if r < 2147483648 {
		goto i
	}
	aq = 19642000
	goto Y
O:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		n = i
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		n = i
		goto a
	}
	Fn2144(m, i)
	a = m.M
	n = i
	goto a
I:
	aN = aM
	aO = 19578072
	aP = J
	aQ = 1
	a2 = 0
	aR = L
	aS = aL
	goto m
G:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[106]))
	if !(bT < bU) {
		Fn8601(m, q)
		a = m.M
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
}
func Fn10106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, aL, b, aM, aN, F, aO, aP, f, G, H, aQ, aR, aS, aT, I int32
	var aU, aV, d, aW, aX, aY, J, aZ, a0, g, K, L, a1, a2, a3, a4 int32
	var B, p, C, a5, h, D, a6, a7, a8, N, O, l, a9, P, Q, ba int32
	var R, bb, S, T, bc, U, V, W, bd, q, X, Y, Z, t, u, v int32
	var e, r, be, bf, bg, aa, bh, bi, i, ab, ac, bj, bk, bl, bm, ad int32
	var bn, bo, bp, ae, w, bq, br, bs, bt, n, af, ag, bu, bv, bw, bx int32
	var x, ah, by, ai, c, bz, o, y, aj, bA, bB, bC, bD, bE, z, bF int32
	var ak, al, am, an, ao, ap, aq, bG, bH, ar, bI, bJ, j, s, as, at int32
	var bK, E, A, bL, bM, bN, bO, bP, bQ, bR, bS, au, bT, bU, bV, av int32
	var bW, bX, k, aw, ax, bY, bZ, b0, b1, ay, b2, b3, az, aA, b4, b5 int32
	var b6, aB, aC, aD, aE, aF, aG, aH, aI int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, aJ, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	_, _, _, _, _ = aK, aW, bc, be, bT
	aK = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	b7 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b7
	aM = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if aM == 2 {
		I = 20507188
		goto t
	}
	aN = 20507184
	F = b + 96
	aO = 0
	aP = m.G0
	f = aP - 32
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aO
	H = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aQ
	b8 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	if aR != 2 {
		goto u
	}
	Fn4273(m, H)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = G
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aT == aS {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = f + 32
	I = 20507188
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+8, aU, I)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != 1 {
		goto v
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
u:
	Fn8670(m, aN, f+8)
	a = m.M
	goto i
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = 0
	cd = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cd
	aX = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if aX == 2 {
		B = 20507236
		goto w
	}
	aY = 20507232
	J = b + 8
	aZ = 0
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aZ
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a1
	ce = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ce
	a2 = *(*int32)(unsafe.Add(a, _consts[116]))
	if a2 != 2 {
		goto x
	}
	Fn4273(m, L)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = K
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if a4 == a3 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 32
	B = 20507236
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	C = b + 8
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if D == 20193232 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if a6&536870912 != 0 {
		goto c
	}
	a7 = Fn2627(m, D, 20193232)
	a = m.M
	if a7 != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	v = -1
k:
	m.G0 = h + 16
	if v < 0 {
		goto y
	}
	if v == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	be = 0
	cf = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cf
	bf = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if bf == 2 {
		ad = 20507204
		goto A
	}
	bg = 20507200
	aa = b + 96
	bh = 0
	bi = m.G0
	i = bi - 32
	m.G0 = i
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = bh
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bj
	cg = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cg
	bk = *(*int32)(unsafe.Add(a, _consts[118]))
	if bk != 2 {
		goto B
	}
	Fn4273(m, ac)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = ab
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bm == bl {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 32
	ad = 20507204
A:
	Fn9344(m, b+8, d, ad)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn != 1 {
		goto C
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[106]))
	if b4 < b5 {
		goto D
	}
	Fn8601(m, e)
	a = m.M
b:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI == 0 {
		goto m
	}
	goto a
x:
	Fn8670(m, aY, g+8)
	a = m.M
	goto j
m:
	Fn2144(m, d)
	a = m.M
	goto a
f:
	Fn8594(m, 19779544, 81, 19598696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto n
	}
	Fn2144(m, j)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto a
	}
	goto m
C:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	s = Fn3114(m, j, b+96)
	a = m.M
	if s != 0 {
		goto H
	}
	as = 16
	at = b + as
	bK = m.G0
	E = bK - as
	m.G0 = E
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[100]))
	if bM == 2 {
		goto J
	}
	Fn8564(m, E+15)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, _consts[101]))
	if bL == bN {
		goto K
	}
	Fn8565(m, at, A)
	a = m.M
L:
	m.G0 = E + 16
	cr = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ct
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
	goto e
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = b + 65
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(aq)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bH
	ar = b + 93
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bJ)
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+52)
	Fn8591(m, b+8, 16780778, b+96)
	a = m.M
	z = Fn12723(m, 12)
	a = m.M
	if z == 0 {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	cq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cq
	ak = 0
	al = z
	am = ak
	an = 19578056
	ao = 1
	aJ = 0
	ap = ak
	goto o
y:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bp + 88
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo
	if w == 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, _consts[100]))
	if br == 2 {
		goto O
	}
	bs = 0
	bt = m.G0
	n = bt - 16
	m.G0 = n
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = bs
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 111
	bu = *(*int32)(unsafe.Add(a, _consts[100]))
	if bu != 2 {
		goto P
	}
	Fn4273(m, ag)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = af
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bw == bv {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = n + 16
O:
	bx = *(*int32)(unsafe.Add(a, _consts[101]))
	if bq == bx {
		goto F
	}
	x = b + 64
	ah = 0
	by = m.G0
	ai = 48
	c = by - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bz)
	Fn11411(m, c+36, c+47)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = co
	m.G0 = c + ai
Q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	al = bC
	am = bA
	an = bB
	ao = bD
	aJ = cp
	ap = bE
	goto o
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a8 != 20225472 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if N != -1 {
		W = N
		goto q
	}
R:
	O = Fn2165(m, p)
	a = m.M
	if O != -1 {
		W = O
		goto q
	}
	l = Fn4125(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if a9 == P {
		goto S
	}
	Fn4105(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	v = -1
	goto k
q:
	bd = Fn1781(m, d, p, W, h+12)
	a = m.M
	if bd != -3 {
		goto T
	}
	t = 0
	u = -1
h:
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	v = u
	goto k
S:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q != 20193232 {
		goto U
	}
	S = 17036955
	T = P
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	bc = Fn4103(m, T, S, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
	goto g
U:
	ba = Fn2627(m, Q, 20193232)
	a = m.M
	if ba != 0 {
		goto W
	}
	R = 17036996
X:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	S = R
	T = bb
	goto V
W:
	R = 17036955
	goto X
T:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		X = 0
		t = X
		u = X
		goto h
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		t = q
		u = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	t = q
	u = Y
	goto h
B:
	Fn8670(m, bg, i+8)
	a = m.M
	goto l
N:
	o = b + 64
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto Y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, n+4)
	a = m.M
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aj)
	goto Q
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	switch bQ + -7 {
	case 0:
		goto Z
	default:
		goto f
	case 2:
		goto aa
	}
K:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8566(m, at)
	a = m.M
	goto L
r:
	bT = 0
	cw = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cw
	bU = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if bU == 2 {
		ay = 20507220
		goto ab
	}
	bV = 20507216
	av = b + 96
	bW = 0
	bX = m.G0
	k = bX - 32
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = bW
	ax = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aw
	bY = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bY
	cx = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cx
	bZ = *(*int32)(unsafe.Add(a, _consts[120]))
	if bZ != 2 {
		goto ac
	}
	Fn4273(m, ax)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = aw
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if b1 == b0 {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = k + 32
	ay = 20507220
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn10083(m, b+8, d, b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b3 != 1 {
		goto G
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	goto M
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = *(*int32)(unsafe.Add(a, uint32(s+3)))
	if bR^1764585326|(bS^1868983913) != 0 {
		goto f
	}
	au = 0
	goto r
aa:
	cu = *(*int64)(unsafe.Add(a, uint32(s)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if base.B2i32(cu^7380952483053726071|(cv^111) == 0) == 0 {
		goto f
	}
	au = 1
	goto r
ac:
	Fn8670(m, bV, k+8)
	a = m.M
	goto s
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, aL, b, aM, aN, F, aO, aP, i, G, H, aQ, aR, aS, aT, I int32
	var aU, k, J, c, aV, aW, K, t, aX, aY, aZ, a0, l, L, N, a1 int32
	var a2, a3, a4, u, O, a5, P, d, a6, n, v, Q, R, S, a7, a8 int32
	var a9, T, U, w, V, W, o, X, f, Y, Z, aa, ba, s, bb, bc int32
	var ab, ac, j, ad, bd, ae, C, be, af, ag, ah, bf, bg, ai, x, bh int32
	var bi, bj, bk, p, aj, ak, bl, bm, bn, bo, al, q, bp, g, am, y int32
	var bq, an, br, z, bs, ao, ap, aq, ar, A, as, bt, at, e, bu, bv int32
	var r, D, au, bw, bx, by, av, aw, E, h, ax, ay, bz, az, aA, aB int32
	var aC int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, aD, B, aE, bT, bU, bV, bW, bX, bY, bZ, b0, b1, aF int64
	var aG, aH, aI, aJ int64
	_, _ = aK, bz
	aK = 0
	aL = m.G0
	b = aL - 128
	m.G0 = b
	bA = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bA
	aM = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 127
	if aM == 2 {
		I = 20507716
		goto m
	}
	aN = 20507712
	F = b + 72
	aO = 0
	aP = m.G0
	i = aP - 32
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aO
	H = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aQ
	bB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bB
	aR = *(*int32)(unsafe.Add(a, _consts[122]))
	if aR != 2 {
		goto n
	}
	Fn4273(m, H)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = G
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aT == aS {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = i + 32
	I = 20507716
m:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	c = Fn873(m, k, b+72, -2147483647, 0)
	a = m.M
	if c != 0 {
		goto e
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aW + 88
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aV
	if t == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aY = *(*int32)(unsafe.Add(a, _consts[100]))
	if aY == 2 {
		goto q
	}
	aZ = 0
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aZ
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a1 != 2 {
		goto r
	}
	Fn4273(m, N)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = L
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if a3 == a2 {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = l + 16
q:
	a4 = *(*int32)(unsafe.Add(a, _consts[101]))
	if aX == a4 {
		goto s
	}
	u = b + 80
	O = 0
	a5 = m.G0
	P = 48
	d = a5 - P
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(O)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a6)
	Fn11411(m, d+36, d+47)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bF
	m.G0 = d + P
	bG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
e:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	if c != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
a:
	m.G0 = b + 128
	return
n:
	Fn8670(m, aN, i+8)
	a = m.M
	goto d
s:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = b + 40
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, l+4)
	a = m.M
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	goto e
v:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 != 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = T + 1
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
y:
	w = Fn12723(m, 8)
	a = m.M
	if w == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(V)
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 12
	bU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bW
	bs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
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
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ax {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ax + 1
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	ay = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b1
	bz = 0
	aF = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
z:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	A = b + 80
	as = 0
	bt = m.G0
	at = 48
	e = bt - at
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(as)
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bu)
	Fn11411(m, e+36, e+47)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = b0
	m.G0 = e + at
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if au == 0 {
		goto E
	}
	m.T0[au].(func(*base.Module, int32))(m, D)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bw == 0 {
		goto b
	}
	Fn12726(m, D)
	a = m.M
	goto b
F:
	if B != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if W != 2 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
H:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	ba = m.G0
	s = ba - 16
	m.G0 = s
	if f != 0 {
		goto J
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	B = -1
j:
	m.G0 = s + 16
	if B != -1 {
		goto F
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bg + 88
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf
	if x == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bi = *(*int32)(unsafe.Add(a, _consts[100]))
	if bi == 2 {
		goto K
	}
	bj = 0
	bk = m.G0
	p = bk - 16
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = bj
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 127
	bl = *(*int32)(unsafe.Add(a, _consts[100]))
	if bl != 2 {
		goto L
	}
	Fn4273(m, ak)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = aj
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bn == bm {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = p + 16
K:
	bo = *(*int32)(unsafe.Add(a, _consts[101]))
	if bh != bo {
		goto C
	}
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	al = 8
	q = b + al
	bp = m.G0
	g = bp - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	am = 12
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aE | base.I64_extend_i32_u(g+am)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aE | base.I64_extend_i32_u(g+al)
	Fn8591(m, g+36, 16778685, g+16)
	a = m.M
	y = Fn12722(m, am)
	a = m.M
	if y != 0 {
		goto M
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+84)))
	ab = bc & 16777216
	if ab != 0 {
		j = f
		goto l
	}
	ac = Fn507(m, f)
	a = m.M
	if ac != 0 {
		j = ac
		goto l
	}
	B = -1
	goto j
l:
	ad = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(ad) {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_s(bd * (1 - ad&3))
	af = 0
O:
	if ab != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	bS = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if af != 0 {
		goto P
	}
	aD = bS
Q:
	B = aD
	goto j
N:
	ae = 8
	C = 1
	be = Fn1664(m, j, s+ae, ae, C, C, C)
	a = m.M
	af = int32(uint32(be) >> 31)
	goto O
P:
	aD = -1
	goto Q
L:
	Fn11406(m, p+4)
	a = m.M
	goto k
M:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bq
	bT = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(y))) = bT
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(an)
	m.G0 = g + 48
	goto A
D:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[106]))
	if !(bx < by) {
		Fn8601(m, r)
		a = m.M
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto b
	}
	Fn2144(m, r)
	a = m.M
	goto b
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var ca, y, cb, cc, B, cd, C, ce, cf, k, D, E, F, G, H, I int64
	var cg, J, b, K, ch, L, N, d, O, P, Q, ci, R, S, cj, T int64
	var U, V, W, X, ck, Y, Z, cl, aa, ab, ac, ad, ae, cm, af, ag int64
	var cn, ah, ai, aj, ak, al, co, am, an, cp, ao, ap, aq, ar, as, cq int64
	var at, au, cr, av, aw, ax, ay, az, aA, aB, aC, aD, q, aE, aF, aG int64
	var aH, cs, aI, e, aJ, ct, aK, aL, i, aM, aN, aO, cu, aP, aQ, cv int64
	var aR, aS, aT, aU, aV, cw, aW, aX, cx, aY, aZ, a0, a1, a2, cy, a3 int64
	var a4, cz, a5, a6, a7, a8, a9, ba, bb, h, cA, bc, l, bd, cB, be int64
	var bf, s, bg, bh, bi, cC, bj, bk, cD, bl, bm, bn, bo, bp, cE, bq int64
	var n, br, cF, bs, bt, t, bu, bv, bw, cG, bx, by, cH, bz, bA, bB int64
	var bC, bD, cI, bE, o, bF, cJ, bG, bH, u, bI, bJ, bK, cK, bL, bM int64
	var cL, bN, bO, bP, bQ, bR, cM, bS, p, bT, cN, bU, bV, v, bW, bX int64
	var cO, bY, bZ, cP, b0, b1, b2, b3, w, x int64
	var c, b4, b5, z, b6, b7, f, b8, b9, A, g, r, j int32
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = ca + l2
	if 128 < uint32(l1) {
		cc = *(*int64)(unsafe.Add(a, uint32(l3)+24))
		B = cc + l2
		cd = *(*int64)(unsafe.Add(a, uint32(l3)+16))
		C = cd + l2
		if uint32(l1) <= 256 {
			b6 = l0
			b7 = l1
			aA = l2
			aB = y
			aC = B
			aD = C
		} else {
			ce = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			cf = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			k = *(*int64)(unsafe.Add(a, uint32(l3)))
			c = l0
			b4 = l1
			D = l2
			E = y
			F = B
			G = C
			H = ce + l2
			I = cf + l2
			for {
				cg = *(*int64)(unsafe.Add(a, uint32(c+88)))
				J = cg ^ k
				b = 32
				K = int64(uint64(J) >> (uint(b) % 64))
				ch = *(*int64)(unsafe.Add(a, uint32(c+40)))
				L = ch ^ H
				N = int64(uint64(L) >> (uint(b) % 64))
				d = 4294967295
				O = J & d
				P = L & d
				Q = K*N ^ O*P ^ base.I64_rotl(O*N^K*P, b)
				ci = *(*int64)(unsafe.Add(a, uint32(c+80)))
				R = ci ^ k
				S = int64(uint64(R) >> (uint(b) % 64))
				cj = *(*int64)(unsafe.Add(a, uint32(c+32)))
				T = cj ^ I
				U = int64(uint64(T) >> (uint(b) % 64))
				V = R & d
				W = T & d
				X = S*U ^ V*W ^ base.I64_rotl(V*U^S*W, b)
				ck = *(*int64)(unsafe.Add(a, uint32(c+72)))
				Y = ck ^ k
				Z = int64(uint64(Y) >> (uint(b) % 64))
				cl = *(*int64)(unsafe.Add(a, uint32(c+24)))
				aa = cl ^ F
				ab = int64(uint64(aa) >> (uint(b) % 64))
				ac = Y & d
				ad = aa & d
				ae = Z*ab ^ ac*ad ^ base.I64_rotl(ac*ab^Z*ad, b)
				cm = *(*int64)(unsafe.Add(a, uint32(c+64)))
				af = cm ^ k
				ag = int64(uint64(af) >> (uint(b) % 64))
				cn = *(*int64)(unsafe.Add(a, uint32(c+16)))
				ah = cn ^ G
				ai = int64(uint64(ah) >> (uint(b) % 64))
				aj = af & d
				ak = ah & d
				al = ag*ai ^ aj*ak ^ base.I64_rotl(aj*ai^ag*ak, b)
				co = *(*int64)(unsafe.Add(a, uint32(c+56)))
				am = co ^ k
				an = int64(uint64(am) >> (uint(b) % 64))
				cp = *(*int64)(unsafe.Add(a, uint32(c+8)))
				ao = cp ^ E
				ap = int64(uint64(ao) >> (uint(b) % 64))
				aq = am & d
				ar = ao & d
				as = an*ap ^ aq*ar ^ base.I64_rotl(aq*ap^an*ar, b)
				cq = *(*int64)(unsafe.Add(a, uint32(c+48)))
				at = k ^ cq
				au = int64(uint64(at) >> (uint(b) % 64))
				cr = *(*int64)(unsafe.Add(a, uint32(c)))
				av = cr ^ D
				aw = int64(uint64(av) >> (uint(b) % 64))
				ax = at & d
				ay = av & d
				az = au*aw ^ ax*ay ^ base.I64_rotl(ax*aw^au*ay, b)
				b5 = c + 96
				z = b4 + -96
				if 256 < uint32(z) {
					c = b5
					b4 = z
					D = az
					E = as
					F = ae
					G = al
					H = Q
					I = X
					continue
				}
				break
				break
			}
			b6 = b5
			b7 = z
			aA = X ^ az
			aB = Q ^ as
			aC = ae
			aD = al
		}
		q = *(*int64)(unsafe.Add(a, uint32(l3)))
		f = b6
		b8 = b7
		aE = aA
		aF = aB
		aG = aC
		aH = aD
		for {
			cs = *(*int64)(unsafe.Add(a, uint32(f+56)))
			aI = cs ^ q
			e = 32
			aJ = int64(uint64(aI) >> (uint(e) % 64))
			ct = *(*int64)(unsafe.Add(a, uint32(f+24)))
			aK = ct ^ aG
			aL = int64(uint64(aK) >> (uint(e) % 64))
			i = 4294967295
			aM = aI & i
			aN = aK & i
			aO = aJ*aL ^ aM*aN ^ base.I64_rotl(aM*aL^aJ*aN, e)
			cu = *(*int64)(unsafe.Add(a, uint32(f+48)))
			aP = cu ^ q
			aQ = int64(uint64(aP) >> (uint(e) % 64))
			cv = *(*int64)(unsafe.Add(a, uint32(f+16)))
			aR = cv ^ aH
			aS = int64(uint64(aR) >> (uint(e) % 64))
			aT = aP & i
			aU = aR & i
			aV = aQ*aS ^ aT*aU ^ base.I64_rotl(aT*aS^aQ*aU, e)
			cw = *(*int64)(unsafe.Add(a, uint32(f+40)))
			aW = cw ^ q
			aX = int64(uint64(aW) >> (uint(e) % 64))
			cx = *(*int64)(unsafe.Add(a, uint32(f+8)))
			aY = cx ^ aF
			aZ = int64(uint64(aY) >> (uint(e) % 64))
			a0 = aW & i
			a1 = aY & i
			a2 = aX*aZ ^ a0*a1 ^ base.I64_rotl(a0*aZ^aX*a1, e)
			cy = *(*int64)(unsafe.Add(a, uint32(f+32)))
			a3 = q ^ cy
			a4 = int64(uint64(a3) >> (uint(e) % 64))
			cz = *(*int64)(unsafe.Add(a, uint32(f)))
			a5 = cz ^ aE
			a6 = int64(uint64(a5) >> (uint(e) % 64))
			a7 = a3 & i
			a8 = a5 & i
			a9 = a4*a6 ^ a7*a8 ^ base.I64_rotl(a7*a6^a4*a8, e)
			b9 = f + 64
			A = b8 + -64
			if 128 < uint32(A) {
				f = b9
				b8 = A
				aE = a9
				aF = a2
				aG = aO
				aH = aV
				continue
			}
			break
			break
		}
		g = b9
		r = A
		ba = aV ^ a9
		bb = aO ^ a2
		h = q
	} else {
		cb = *(*int64)(unsafe.Add(a, uint32(l3)))
		g = l0
		r = l1
		ba = l2
		bb = y
		h = cb
	}
	j = g + r
	cA = *(*int64)(unsafe.Add(a, uint32(j+-8)))
	bc = cA ^ h
	l = 32
	bd = int64(uint64(bc) >> (uint(l) % 64))
	cB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	be = cB ^ bb
	bf = int64(uint64(be) >> (uint(l) % 64))
	s = 4294967295
	bg = bc & s
	bh = be & s
	bi = bd*bf ^ bg*bh ^ base.I64_rotl(bg*bf^bd*bh, l)
	cC = *(*int64)(unsafe.Add(a, uint32(j+-16)))
	bj = h ^ cC
	bk = int64(uint64(bj) >> (uint(l) % 64))
	cD = *(*int64)(unsafe.Add(a, uint32(g)))
	bl = cD ^ ba
	bm = int64(uint64(bl) >> (uint(l) % 64))
	bn = bj & s
	bo = bl & s
	bp = bk*bm ^ bn*bo ^ base.I64_rotl(bn*bm^bk*bo, l)
	if uint32(r) <= 31 {
		w = bp
		x = bi
	} else {
		cE = *(*int64)(unsafe.Add(a, uint32(j+-24)))
		bq = cE ^ h
		n = 32
		br = int64(uint64(bq) >> (uint(n) % 64))
		cF = *(*int64)(unsafe.Add(a, uint32(g)+24))
		bs = cF ^ bi
		bt = int64(uint64(bs) >> (uint(n) % 64))
		t = 4294967295
		bu = bq & t
		bv = bs & t
		bw = br*bt ^ bu*bv ^ base.I64_rotl(bu*bt^br*bv, n)
		cG = *(*int64)(unsafe.Add(a, uint32(j+-32)))
		bx = cG ^ h
		by = int64(uint64(bx) >> (uint(n) % 64))
		cH = *(*int64)(unsafe.Add(a, uint32(g)+16))
		bz = cH ^ bp
		bA = int64(uint64(bz) >> (uint(n) % 64))
		bB = bx & t
		bC = bz & t
		bD = by*bA ^ bB*bC ^ base.I64_rotl(bB*bA^by*bC, n)
		if uint32(r) < 64 {
			w = bD
			x = bw
		} else {
			cI = *(*int64)(unsafe.Add(a, uint32(j+-40)))
			bE = cI ^ h
			o = 32
			bF = int64(uint64(bE) >> (uint(o) % 64))
			cJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
			bG = cJ ^ bw
			bH = int64(uint64(bG) >> (uint(o) % 64))
			u = 4294967295
			bI = bE & u
			bJ = bG & u
			bK = bF*bH ^ bI*bJ ^ base.I64_rotl(bI*bH^bF*bJ, o)
			cK = *(*int64)(unsafe.Add(a, uint32(j+-48)))
			bL = cK ^ h
			bM = int64(uint64(bL) >> (uint(o) % 64))
			cL = *(*int64)(unsafe.Add(a, uint32(g)+32))
			bN = cL ^ bD
			bO = int64(uint64(bN) >> (uint(o) % 64))
			bP = bL & u
			bQ = bN & u
			bR = bM*bO ^ bP*bQ ^ base.I64_rotl(bP*bO^bM*bQ, o)
			if uint32(r) < 96 {
				w = bR
				x = bK
			} else {
				cM = *(*int64)(unsafe.Add(a, uint32(j+-56)))
				bS = cM ^ h
				p = 32
				bT = int64(uint64(bS) >> (uint(p) % 64))
				cN = *(*int64)(unsafe.Add(a, uint32(g)+56))
				bU = cN ^ bK
				bV = int64(uint64(bU) >> (uint(p) % 64))
				v = 4294967295
				bW = bS & v
				bX = bU & v
				cO = *(*int64)(unsafe.Add(a, uint32(j+-64)))
				bY = cO ^ h
				bZ = int64(uint64(bY) >> (uint(p) % 64))
				cP = *(*int64)(unsafe.Add(a, uint32(g)+48))
				b0 = cP ^ bR
				b1 = int64(uint64(b0) >> (uint(p) % 64))
				b2 = bY & v
				b3 = b0 & v
				w = bZ*b1 ^ b2*b3 ^ base.I64_rotl(b2*b1^bZ*b3, p)
				x = bT*bV ^ bW*bX ^ base.I64_rotl(bW*bV^bT*bX, p)
			}
		}
	}
	return w ^ x
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, k, bG, ai, b, aj, ak, bH, bI, bJ, al, am, bK, l, an, J int32
	var ao, ap, aq, ar, K, z, bL, bM, bN, i, as, at, au, bO, av, aw int32
	var bP, ax, p, A, ay, bQ, az, bR, aA, aB, bS, bT, c, aC, aD, bU int32
	var aE, B, bV, aF, L, aG, aH, aI, bW, bX, C, bY, bZ, b0, b1, b2 int32
	var b3, n, b4, N, aJ, aK, b5, aL, aM, aN, O, b6, g, b7, P, aO int32
	var aP, b8, b9, ca, u, cb, D, Q, R, aQ, aR, S, aS, cc, aT, cd int32
	var d, ce, cf, cg, aU, T, aV, ch, v, U, aW, aX, ci, f, cj, ck int32
	var cl, cm, cn, aY, co, cp, j, cq, aZ, a0, cr, a1, V, cs, W, X int32
	var ct, r, E, cu, cv, Y, a2, a3, cw, s, F, cx, cy, Z, a4, a5 int32
	var cz, o, cA, cB, aa, a6, a7, cC, G, cD, e, cE, cF, ab, a8, cG int32
	var ac, a9, ba, cH, h, ad, bb, cI, ae, bc, w, af, bd, cJ, cK, cL int32
	var be, bf, ag, bg, bh, bi, H, cM, x, cN, bj, bk, cO, bl, cP, cQ int32
	var cR, cS, cT, cU, cV, bm, bn, cW, t, cX, cY, cZ, c0, c1, bo, bp int32
	var q, c2, y, I, bq, c3, c4, c5, c6, c7, br, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, ah, bs, bt int64
	var bu, bv, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, bw, bx int64
	var by, bz, dB, dC, dD, dE, bA, bB, bC, bD, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, bE, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo int64
	_, _ = b5, cC
	bF = m.G0
	k = bF - 32
	m.G0 = k
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if bG != 0 {
		goto z
	}
	ai = 20
A:
	b = l1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < aj {
		goto B
	}
	ak = 44
C:
	switch ak {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	case 18:
		goto U
	case 19:
		goto V
	case 20:
		goto W
	case 21:
		goto X
	case 22:
		goto Y
	case 23:
		goto Z
	case 24:
		goto aa
	case 25:
		goto ab
	case 26:
		goto ac
	case 27:
		goto ad
	case 28:
		goto ae
	case 29:
		goto af
	case 30:
		goto ag
	case 31:
		goto ah
	case 32:
		goto ai
	case 33:
		goto aj
	case 34:
		goto ak
	case 35:
		goto al
	case 36:
		goto am
	case 37:
		goto an
	case 38:
		goto ao
	case 39:
		goto ap
	case 40:
		goto aq
	case 41:
		goto ar
	case 42:
		goto as
	case 43:
		goto at
	case 44:
		goto au
	case 45:
		goto av
	case 46:
		goto aw
	case 47:
		goto ax
	case 48:
		goto ay
	case 49:
		goto az
	case 50:
		goto aA
	case 51:
		goto aB
	case 52:
		goto aC
	case 53:
		goto aD
	case 54:
		goto aE
	case 55:
		goto aF
	case 56:
		goto aG
	case 57:
		goto aH
	case 58:
		goto aI
	case 59:
		goto aJ
	case 60:
		goto aK
	case 61:
		goto aL
	case 62:
		goto aM
	case 63:
		goto aN
	case 64:
		goto aO
	}
	Fn10558(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = k + 32
	return
z:
	ai = 16
	goto A
aO:
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+60))
	b = db + 8
	goto h
aN:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn10557(m, l0, c9, l2, l3)
	a = m.M
	goto a
aM:
	c8 = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	b = c8 + 8
	goto h
aL:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	bo = b + 4
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 31
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = k + 8
	bp = k + 12
	q = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if q == -1 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	y = c2
aP:
	if y == 0 {
		goto e
	}
	if y <= -1 {
		goto aQ
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == y {
		goto aR
	}
	bq = I
aS:
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if I != y {
		y = I
		goto aP
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if c3 != 3 {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Fn10249(m, l0, c4+8, c6, c7)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = br + -1
	if br != 1 {
		goto aT
	}
	Fn9754(m, q)
	a = m.M
aT:
	goto a
aK:
	Fn10555(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10554(m, l0, c0, l2, l3)
	a = m.M
	goto a
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10553(m, l0, cZ, l2, l3)
	a = m.M
	goto a
aH:
	Fn10552(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aG:
	bm = 8
	bn = b + bm
	cW = m.G0
	t = cW - 48
	m.G0 = t
	cX = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	Fn10249(m, l0, cX+bm, l2, l3)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cY == -1 {
		goto aU
	}
	Fn10607(m, t+8, bn, l2)
	a = m.M
	Fn9637(m, l0)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
aU:
	m.G0 = t + 48
	goto a
aF:
	Fn10550(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aE:
	H = b + 4
	cM = m.G0
	x = cM - 48
	m.G0 = x
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+20)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bj == 2 {
		goto aV
	}
	bk = bj
aW:
	if bk&1 != 0 {
		goto aX
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cO == 255 {
		goto f
	}
	bl = 8
	cP = *(*int32)(unsafe.Add(a, uint32(H)+16))
	Fn10249(m, x+bl, cP+bl, l2, l3)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if cQ != -1 {
		goto aY
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
i:
	m.G0 = x + 48
	goto a
aD:
	ba = b + 4
	cH = m.G0
	h = cH - 48
	m.G0 = h
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if ad == 0 {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	Fn10249(m, h, cI+8, l2, l3)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == -1 {
		goto a0
	}
	ec = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
j:
	m.G0 = h + 48
	goto a
aC:
	G = b + 4
	cD = m.G0
	e = cD - 128
	m.G0 = e
	cE = *(*int32)(unsafe.Add(a, uint32(G)+20))
	Fn10249(m, l0, cE+8, l2, l3)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cF == -1 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dY
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
	if base.I32_wrap_i64(bE) != 3 {
		goto a1
	}
	Fn10456(m, e+88, G, 0, l0, l3)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if a8 == -1 {
		goto a2
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
	Fn9637(m, e+8)
	a = m.M
b:
	m.G0 = e + 128
	goto a
aB:
	Fn10546(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aA:
	Fn10545(m, l0, b+4, l2, l3)
	a = m.M
	goto a
az:
	cz = m.G0
	o = cz - 96
	m.G0 = o
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((cA+-1)&255) {
		goto a3
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cB)
a3:
	aa = Fn12722(m, 72)
	a = m.M
	if aa != 0 {
		goto a4
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cw = m.G0
	s = cw - 96
	m.G0 = s
	F = Fn12722(m, 10)
	a = m.M
	if F == 0 {
		goto a5
	}
	cx = 0
	cy = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(cy)
	dP = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(F))) = dP
	Z = Fn12722(m, 72)
	a = m.M
	if Z == cx {
		goto a6
	}
	a4 = s + 80
	Fn10559(m, a4, l2)
	a = m.M
	a5 = s + 8
	Fn10560(m, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(s)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 45097156611
	base.MemoryCopy(m, Z, a5, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = s + 96
	goto a
ax:
	ct = m.G0
	r = ct - 96
	m.G0 = r
	E = Fn12722(m, 10)
	a = m.M
	if E == 0 {
		goto a7
	}
	cu = 0
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(cv)
	dO = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(E))) = dO
	Y = Fn12722(m, 72)
	a = m.M
	if Y == cu {
		goto a8
	}
	a2 = r + 80
	Fn10559(m, a2, l2)
	a = m.M
	a3 = r + 8
	Fn10560(m, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 45097156611
	base.MemoryCopy(m, Y, a3, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = r + 96
	goto a
aw:
	Fn10541(m, l0, b+4, l2, l3)
	a = m.M
	goto a
av:
	Fn10540(m, l0, b+4, l2, l3)
	a = m.M
	goto a
au:
	Fn10539(m, l0, b, l2, l3)
	a = m.M
	goto a
at:
	Fn10538(m, l0, b+4, l2, l3)
	a = m.M
	goto a
as:
	Fn10537(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ar:
	Fn10536(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aq:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	cp = m.G0
	j = cp - 48
	m.G0 = j
	Fn10598(m, j+8, l2, co)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cq == -1 {
		goto a9
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dN
ba:
	m.G0 = j + 48
	goto a
ap:
	ci = m.G0
	f = ci - 80
	m.G0 = f
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cj != 2 {
		goto bb
	}
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ck)
bb:
	Fn10563(m, f+40, l2)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if cl == 0 {
		goto bc
	}
	bA = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = bD
	dF = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dF
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = bC
	dG = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dG
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = bB
	dH = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dH
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = bA
	dI = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dI
	cm = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cm
	aY = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = f + 80
	goto a
ao:
	Fn10533(m, l0, b+4, l2, l3)
	a = m.M
	goto a
an:
	Fn10532(m, l0, b+4, l2, l3)
	a = m.M
	goto a
am:
	Fn10531(m, l0, b+4, l2, l3)
	a = m.M
	goto a
al:
	Fn10530(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ak:
	ch = m.G0
	v = ch - 96
	m.G0 = v
	U = Fn12722(m, 72)
	a = m.M
	if U != 0 {
		goto be
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cd = m.G0
	d = cd - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19599460
	ce = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 127
	if ce == 2 {
		goto k
	}
	Fn8829(m, d+48, 20539396, d)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cf != 1 {
		goto k
	}
	bw = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bz
	dB = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dB
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = by
	dC = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dC
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bx
	dD = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dD
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = bw
	dE = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dE
	cg = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cg
l:
	m.G0 = d + 128
	goto a
ai:
	O = b + 4
	b6 = m.G0
	g = b6 - 96
	m.G0 = g
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	Fn10595(m, g+8, b7, l2)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aP == -1 {
		goto bf
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b8
	dy = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
m:
	m.G0 = g + 96
	goto a
ah:
	Fn10526(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ag:
	Fn10525(m, l0, b+4, l2, l3)
	a = m.M
	goto a
af:
	Fn10524(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ae:
	aN = b + 4
	Fn10523(m, l0, aN, aN, l2, l3)
	a = m.M
	goto a
ad:
	aM = b + 4
	Fn10522(m, l0, aM, aM, l2, l3)
	a = m.M
	goto a
ac:
	b3 = m.G0
	n = b3 - 96
	m.G0 = n
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b4 == -2147483648 {
		goto bg
	}
	N = Fn12722(m, 72)
	a = m.M
	if N == 0 {
		goto bh
	}
	aJ = n + 80
	Fn10559(m, aJ, l2)
	a = m.M
	aK = n + 8
	Fn10560(m, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = -1
	b5 = 0
	dt = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = dx
	base.MemoryCopy(m, N, aK, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
bi:
	m.G0 = n + 96
	goto a
ab:
	Fn10520(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aa:
	Fn10519(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Z:
	Fn10518(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Y:
	Fn10517(m, l0, b+4, l2, l3)
	a = m.M
	goto a
X:
	Fn10516(m, l0, b+4, l2, l3)
	a = m.M
	goto a
W:
	Fn10515(m, l0, b+4, l2, l3)
	a = m.M
	goto a
V:
	Fn10514(m, l0, b+4, l2, l3)
	a = m.M
	goto a
U:
	Fn10513(m, l0, b+4, l2, l3)
	a = m.M
	goto a
T:
	Fn10512(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	Fn10511(m, l0, b+8, l2, l3)
	a = m.M
	goto a
R:
	Fn10510(m, l0, b+8, l2, l3)
	a = m.M
	goto a
Q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn10509(m, l0, b1, b2, l2, l3)
	a = m.M
	goto a
P:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn10508(m, l0, b0, l2, l3)
	a = m.M
	goto a
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10507(m, l0, bZ, l2, l3)
	a = m.M
	goto a
N:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bT = m.G0
	c = bT - 112
	m.G0 = c
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aC == 2 {
		goto bj
	}
	aD = aC
bk:
	Fn10581(m, c, l2, aD&1)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU == -1 {
		goto bl
	}
	dk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
n:
	m.G0 = c + 112
	goto a
M:
	Fn10505(m, l0, b+4, l2, l3)
	a = m.M
	goto a
L:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bN = m.G0
	i = bN - 48
	m.G0 = i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if as == 2 {
		goto bm
	}
	at = as
bn:
	au = 1
	Fn10579(m, i+8, l2, at&au, bM&au)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bO == -1 {
		goto bo
	}
	df = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
c:
	m.G0 = i + 48
	goto a
K:
	Fn10503(m, l0, b+4, l2, l3)
	a = m.M
	goto a
J:
	Fn10502(m, l0, b+4, l2, l3)
	a = m.M
	goto a
I:
	Fn10501(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	am = 8
	bK = m.G0
	l = bK - 48
	m.G0 = l
	Fn10574(m, l+am, b+am, l2, l3)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ap == -1 {
		goto bp
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
bq:
	m.G0 = l + 48
	goto a
G:
	Fn10499(m, l0, b+4, l2, l3)
	a = m.M
	goto a
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bI == -2147483648 {
		goto br
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	Fn10249(m, l0, bJ+8, l2, l3)
	a = m.M
bs:
	goto a
E:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10497(m, l0, bH, l2, l3)
	a = m.M
	goto a
D:
	Fn10496(m, l0, b+8, l2, l3)
	a = m.M
	goto a
B:
	ak = aj + -3
	goto C
br:
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741824 <= al {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = al + 1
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
	if J != 0 {
		K = J
		goto o
	}
	aq = 20198636
	ar = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < ar {
		K = aq
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ar + 1
	K = aq
o:
	z = Fn2567(m, 3)
	a = m.M
	if z == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto bq
bm:
	at = bL
	goto bn
bo:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bP {
	default:
	case 1:
		goto bv
	case 2:
		ax = av
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw != -2 {
		goto bw
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A < 1073741824 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto c
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ax)
	goto q
bv:
	if av&255 != 0 {
		goto q
	}
	ax = 0
	goto p
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	if A == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
	goto c
bw:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if bQ == 0 {
		goto by
	}
	az = Fn3049(m, p, ay)
	a = m.M
	if az != 0 {
		aA = az
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	if 4294967293 < uint32(aw+aB) {
		goto c
	}
	Fn12725(m, p)
	a = m.M
	goto c
by:
	bR = Fn10346(m, p, ay)
	a = m.M
	aA = bR
	goto r
bj:
	aD = bS
	goto bk
bl:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bV {
	default:
	case 1:
		goto bz
	case 2:
		aF = aE
		goto s
	}
t:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B < 0 {
		goto bA
	}
	aG = 2
bB:
	switch aG {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		C = L
		goto d
	}
	aH = Fn1669(m, ah)
	a = m.M
	if aH != 0 {
		C = aH
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aF)
	goto t
bz:
	if aE&255 != 0 {
		goto t
	}
	aF = 0
	goto s
bE:
	bs = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bv
	dp = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dp
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bu
	dq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dq
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bt
	dr = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bs
	ds = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ds
	bY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bY
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	goto n
bD:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	Fn8835(m, c+72, c+40)
	a = m.M
	if B == 0 {
		goto bF
	}
	Fn12725(m, L)
	a = m.M
bF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bW != 0 {
		goto bE
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	C = bX
	goto d
bC:
	aI = Fn1650(m, ah)
	a = m.M
	if aI != 0 {
		C = aI
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	aG = B ^ -2147483648
	goto bB
bh:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741824 <= aL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = aL + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto bi
bH:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn8633(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if aO == 0 {
		goto bJ
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[106]))
	if b9 < ca {
		goto bK
	}
	Fn8971(m, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	S = *(*int32)(unsafe.Add(a, uint32(P)))
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		aT = S
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aS + 1
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	aT = cc
bL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	goto m
bJ:
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if u != 0 {
		goto bM
	}
	Q = 1
u:
	R = Fn12722(m, 72)
	a = m.M
	if R == 0 {
		goto bH
	}
	aQ = g + 80
	Fn10559(m, aQ, l2)
	a = m.M
	aR = g + 8
	Fn10560(m, aR, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483587
	base.MemoryCopy(m, R, aR, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
bM:
	cb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	D = Fn12722(m, u)
	a = m.M
	if D == 0 {
		goto bI
	}
	if u == 0 {
		Q = D
		goto u
	}
	base.MemoryCopy(m, D, cb, u)
	Q = D
	goto u
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	if aU != 0 {
		Fn10249(m, l0, aU+8, l2, l3)
		a = m.M
		goto l
	}
	T = Fn12722(m, 72)
	a = m.M
	if T != 0 {
		goto bN
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn10559(m, d, l2)
	a = m.M
	aV = d + 48
	Fn10560(m, aV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2147483710
	base.MemoryCopy(m, T, aV, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto l
be:
	aW = v + 80
	Fn10559(m, aW, l2)
	a = m.M
	aX = v + 8
	Fn10560(m, aX, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 2147483711
	base.MemoryCopy(m, U, aX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = v + 96
	goto a
bc:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cn
	aY = -1
	goto bd
a9:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cr {
	default:
	case 1:
		goto bO
	case 2:
		a1 = aZ
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a0 != -2 {
		goto bP
	}
	X = V
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	goto ba
v:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a1)
	goto w
bO:
	if aZ&255 != 0 {
		goto w
	}
	a1 = 0
	goto v
bQ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = Fn740(m, V, cs)
	a = m.M
	if W == 0 {
		goto bQ
	}
	if a0 < 1 {
		X = W
		goto x
	}
	Fn12725(m, V)
	a = m.M
	X = W
	goto x
a8:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	goto a
a4:
	a6 = o + 80
	Fn10559(m, a6, l2)
	a = m.M
	a7 = o + 8
	Fn10560(m, a7, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = -1
	cC = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = dU
	base.MemoryCopy(m, aa, a7, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 96
	goto bR
a1:
	d3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d7
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+30)))
	switch cG {
	default:
		goto b
	case 1:
		goto bS
	case 2:
		goto bT
	}
a2:
	if ab == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto b
bS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn9637(m, e+48)
	a = m.M
	goto b
bT:
	Fn10456(m, e+88, G, 0, l0, l3)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if a9 != -1 {
		d8 = *(*int64)(unsafe.Add(a, uint32(e)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(e)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(e)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(e)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
		*(*int32)(unsafe.Add(a, uint32(l0))) = a9
		Fn9637(m, e+48)
		a = m.M
		goto b
	}
	if ac == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto b
aZ:
	Fn8624(m, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if ad == 1 {
		bi = ae
		goto y
	}
	w = ae
	af = bb + 4
	bd = ad<<2 + -4
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	cJ = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn10267(m, h, cJ+8, h+44, l3)
	a = m.M
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[106]))
	if cK < cL {
		goto bV
	}
	Fn8601(m, w)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg == -1 {
		goto bW
	}
	eg = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	goto j
bX:
	bi = ag
	goto y
bV:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
	goto g
bW:
	bh = bd + -4
	if bh != 0 {
		w = ag
		af = af + 4
		bd = bh
		goto bU
	}
	goto bX
f:
	cV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn10249(m, l0, cV+8, l2, l3)
	a = m.M
	goto i
aX:
	cU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	Fn10249(m, l0, cU+8, l2, l3)
	a = m.M
	goto i
aV:
	bk = cN
	goto aW
aY:
	Fn9637(m, x+8)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((cS+-1)&255) {
		goto f
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cT)
	goto f
e:
	Fn8624(m, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bq = y + 1
	goto aS
}
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, b, aQ, u, aR, B, p, Q, aS, R, aT, S, H, h, l, v int32
	var aU, T, I, aV, U, aW, c, d, o, V, aX, aY, W, i, j, k int32
	var s, X, Y, J, Z, aa, ab, ac, ad, ae, af, aZ, ag, ah, ai, aj int32
	var K, n, ak, a0, a1, C, w, a2, a3, a4, L, N, a5, a6, a7, q int32
	var a8, D, a9, x, E, ba, bb, bc, y, bd, r, be, F, bf, z, G int32
	var bg, bh, bi, A, bj, bk, bl, e, al, am, bm, an, bn, t, O, ao int32
	var bo, bp, bq, ap, aq, f, ar, as, br, g, at, au, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, av, bF, bG, bH int64
	var bI, aw, bJ, ax, ay, az, aA, aB, bK, aC, aD, aE, aF, aG, bL, aH int64
	var aI, aJ, aK, aL int64
	var aM, bM, P, aN, bN, aO, bO, bP float64
	_, _, _, _ = aR, bm, br, bs
	aP = m.G0
	b = aP - 112
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aQ == 20182860 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = u + 1
	if u == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = u
	if u != 0 {
		goto g
	}
	Fn2144(m, 20182860)
	a = m.M
g:
	if l2 != 0 {
		goto q
	}
	aR = 0
	bt = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn10174(m, b+8, l1, b+64)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == -1 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	by = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
c:
	m.G0 = b + 112
	return
h:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	au = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bL
	bs = 0
	aH = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bn == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if ao == 0 {
		goto v
	}
	m.T0[ao].(func(*base.Module, int32))(m, O)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bo != 0 {
		Fn12726(m, O)
		a = m.M
	}
d:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	as = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	bK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bK
	br = 0
	aC = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
o:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
y:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bl == 20150792 {
		goto z
	}
	an = 1
	goto o
A:
	r = b + 8
	be = m.G0
	F = be - 48
	m.G0 = F
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf == 20182860 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = z + 1
	if z == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = z
	if z != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	aO = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(aO, float64(-1)) != 0 {
		goto C
	}
D:
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = aO
E:
	aw = 0
F:
	*(*int64)(unsafe.Add(a, uint32(r))) = aw
	m.G0 = F + 48
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = base.B2i32(bk != 20150792)
	goto o
q:
	q = b + 8
	a8 = m.G0
	D = a8 - 48
	m.G0 = D
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a9 == 20182860 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = x + 1
	if x == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = x
	if x != 0 {
		goto j
	}
	Fn2144(m, 20182860)
	a = m.M
j:
	aN = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(aN, float64(-1)) != 0 {
		goto H
	}
I:
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aN
J:
	av = 0
K:
	*(*int64)(unsafe.Add(a, uint32(q))) = av
	m.G0 = D + 48
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd == 0 {
		goto y
	}
	goto n
r:
	if p == 0 {
		goto A
	}
	S = 0
	H = p + B
	if B != 0 {
		goto L
	}
	i = p
	j = S
	k = 0
a:
	if i == H {
		C = j
		w = k
		goto k
	}
	s = H
M:
	X = -1
	Y = s + X
	J = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if X < J {
		K = Y
		n = J
		goto N
	}
	Z = s + -2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = base.I32_extend8_s(aa)
	if ab < -64 {
		goto O
	}
	ai = Z
	aj = aa & 31
P:
	K = ai
	n = aj<<6 | J&63
N:
	if uint32(n+-9) < 5 {
		goto e
	}
	if n == 32 {
		goto e
	}
	if uint32(n) < 133 {
		goto b
	}
	ak = int32(uint32(n) >> 8)
	switch ak + -22 {
	case 0:
		goto Q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto R
	case 26:
		goto S
	default:
	}
	if ak != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[155]))))
	if a1&1 == 0 {
		goto b
	}
e:
	if i != K {
		s = K
		goto M
	}
	C = j
	w = k
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C - w
	*(*int32)(unsafe.Add(a, uint32(b))) = p + w
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10633(m, b+8, a2, a3)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a4 != 1 {
		goto T
	}
	Fn10201(m, b+52, p, B)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == -1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10633(m, b+64, N, a5)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a6 == 0 {
		goto U
	}
	if L == 0 {
		goto h
	}
	Fn12726(m, N)
	a = m.M
	goto h
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
V:
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
L:
	h = p
	l = S
W:
	v = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if v <= -1 {
		goto X
	}
	c = h + 1
	d = v & 255
l:
	o = c - h + l
	if uint32(d+-9) < 5 {
		goto f
	}
	if d == 32 {
		goto f
	}
	if uint32(d) < 133 {
		i = c
		j = o
		k = l
		goto a
	}
	V = int32(uint32(d) >> 8)
	switch V + -22 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		i = c
		j = o
		k = l
		goto a
	case 10:
		goto Z
	case 26:
		goto aa
	default:
	}
	if V != 0 {
		i = c
		j = o
		k = l
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d&255)+uint32(_consts[155]))))
	if aX&1 == 0 {
		i = c
		j = o
		k = l
		goto a
	}
f:
	if c != H {
		h = c
		l = o
		goto W
	}
	W = 0
	C = W
	w = W
	goto k
X:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	T = aU & 63
	I = v & 31
	if !(4294967263 < uint32(v)) {
		c = h + 2
		d = I<<6 | T
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	U = T<<6 | aV&63
	if !(4294967280 <= uint32(v)) {
		c = h + 3
		d = U | I<<12
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	c = h + 4
	d = U<<6 | aW&63 | I<<18&1835008
	goto l
Z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d&255)+uint32(_consts[155]))))
	if aY&2 == 0 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
aa:
	if d != 12288 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
Y:
	if d != 5760 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
ab:
	C = j - i + s
	w = k
	goto k
O:
	ac = s + -3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = base.I32_extend8_s(ad)
	if ae < -64 {
		goto ac
	}
	ag = ac
	ah = ad & 15
ad:
	ai = ag
	aj = ah<<6 | ab&63
	goto P
ac:
	af = s + -4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = af
	ah = aZ&7<<6 | ae&63
	goto ad
b:
	goto ab
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[155]))))
	if a0&2 != 0 {
		goto e
	}
	goto b
S:
	if n == 12288 {
		goto e
	}
	goto b
Q:
	if n == 5760 {
		goto e
	}
	goto b
m:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
T:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+16))
	P = bM
	goto m
U:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		P = aM
		goto m
	}
	Fn12726(m, N)
	a = m.M
	P = aM
	goto m
H:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bb = *(*int32)(unsafe.Add(a, _consts[100]))
	if bb == 2 {
		goto ae
	}
	Fn8564(m, D+47)
	a = m.M
ae:
	bc = *(*int32)(unsafe.Add(a, _consts[101]))
	if ba != bc {
		goto af
	}
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bN = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = bN
	goto J
af:
	y = D + 8
	Fn8565(m, y, E)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bE
	av = 1
	goto K
C:
	G = Fn4125(m)
	a = m.M
	if G == 0 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[100]))
	if bh == 2 {
		goto ag
	}
	Fn8564(m, F+47)
	a = m.M
ag:
	bi = *(*int32)(unsafe.Add(a, _consts[101]))
	if bg != bi {
		goto ah
	}
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bO = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = bO
	goto E
ah:
	A = F + 8
	Fn8565(m, A, G)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bI
	aw = 1
	goto F
z:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto ai
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	am = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	bm = 0
	ax = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
ai:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[106]))
	if !(bp < bq) {
		Fn8601(m, t)
		a = m.M
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
	goto d
w:
	Fn11121(m, 72, 8)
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
}
func Fn10665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cN, b, cO, cP, aP, aQ, aR, ai, i, r, C, cQ, aS, aj, cR, aT int32
	var cS, e, h, u, aU, cT, cU, aV, j, k, l, y, aW, aX, ak, aY int32
	var aZ, a0, a1, a2, a3, a4, cV, a5, a6, a7, a8, al, s, a9, cW, cX int32
	var R, D, cY, cZ, d, c, c0, c1, ba, am, an, ao, c2, bb, c3, bc int32
	var c4, bd, c5, be, c6, v, S, ap, bf, bg, bh, bi, T, aq, ar, as int32
	var bj, bk, bl, at, U, c7, V, c8, c9, da, bm, au, bn, bo, bp, bq int32
	var av, db, br, bs, bt, bu, aw, dc, bv, dd, bw, de, W, E, ax, F int32
	var bx, G, ay, by, bz, z, bA, bB, X, Y, Z, aa, bC, bD, bE, bF int32
	var bG, az, bH, bI, aA, bJ, bK, bL, bM, bN, ab, bO, bP, bQ, bR, bS int32
	var aB, ac, df, ad, dg, dh, di, aC, aD, bT, bU, bV, aE, bW, dj, bX int32
	var bY, H, bZ, b0, I, f, ae, aF, b1, t, af, aG, dk, dl, dm, dn int32
	var do, dp, x, dq, ag, aH, b2, J, g, ah, aI, b3, dr, ds, b4, dt int32
	var du, b5, dv, dw, dx, K, A, L, dy, dz, dA, b6, dB, dC, dD, N int32
	var b7, dE, b8, dF, b9, dG, ca, dH, cb, dI, cc, dJ, cd, dK, ce, dL int32
	var cf, aJ, n, dM, cg, aK, dN, B, O, dO, dP, dQ, ch, dR, dS, dT int32
	var P, ci, dU, cj, dV, ck, dW, cl, dX, cm, dY, cn, dZ, co, d0, cp int32
	var d1, cq, aL, o, d2, cr, aM, d3, cs, d4, ct, d5, cu, d6, cv, d7 int32
	var cw, d8, cx, d9, cy, ea, cz, eb, cA, aN, p, ec, cB, ed, ee, cC int32
	var ef, eg, eh, Q, cD, ei, cE, ej, cF, ek, cG, el, cH, em, cI, en int32
	var cJ, eo, cK, ep, cL, aO, q, eq, cM, w int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI int64
	cN = m.G0
	b = cN - 96
	m.G0 = b
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cO != 2 {
		goto I
	}
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cP)
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if aP == 0 {
		d = l3
		c = l2
		goto J
	}
	aQ = b + 8
	aR = 0
	ai = l2 + l3
	if l3 != 0 {
		goto K
	}
	j = l2
	k = aR
	l = 0
f:
	if j == ai {
		R = k
		D = l
		goto m
	}
	y = ai
L:
	aW = -1
	aX = y + aW
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if aW < ak {
		al = aX
		s = ak
		goto M
	}
	aY = y + -2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	a0 = base.I32_extend8_s(aZ)
	if a0 < -64 {
		goto N
	}
	a7 = aY
	a8 = aZ & 31
O:
	al = a7
	s = a8<<6 | ak&63
M:
	if uint32(s+-9) < 5 {
		goto j
	}
	if s == 32 {
		goto j
	}
	if uint32(s) < 133 {
		goto g
	}
	a9 = int32(uint32(s) >> 8)
	switch a9 + -22 {
	case 0:
		goto P
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto g
	case 10:
		goto Q
	case 26:
		goto R
	default:
	}
	if a9 != 0 {
		goto g
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[155]))))
	if cX&1 == 0 {
		goto g
	}
j:
	if j != al {
		y = al
		goto L
	}
	R = k
	D = l
m:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = R - D
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l2 + D
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = cY
	c = cZ
J:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if c0 == 0 {
		goto h
	}
	if uint32(d) < 4 {
		goto S
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c1&-2139062144 != 0 {
		goto i
	}
	ba = (c + 3) & -4
	if ba == c {
		goto T
	}
	am = ba - c
U:
	an = d + -4
	if uint32(an) <= uint32(am) {
		goto V
	}
	ao = am
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	if c2&-2139062144 != 0 {
		goto i
	}
	bb = ao + 4
	if uint32(bb) < uint32(an) {
		ao = bb
		goto W
	}
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+an)))
	if c3&-2139062144 == 0 {
		goto h
	}
i:
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto X
	}
	if l3 == 0 {
		ap = 1
		goto v
	}
	S = Fn12723(m, l3)
	a = m.M
	if S == 0 {
		goto Y
	}
	if l3 == 0 {
		ap = S
		goto v
	}
	base.MemoryCopy(m, S, l2, l3)
	ap = S
v:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
k:
	m.G0 = b + 96
	return
K:
	i = l2
	r = aR
Z:
	C = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if C <= -1 {
		goto aa
	}
	e = i + 1
	h = C & 255
n:
	u = e - i + r
	if uint32(h+-9) < 5 {
		goto l
	}
	if h == 32 {
		goto l
	}
	if uint32(h) < 133 {
		j = e
		k = u
		l = r
		goto f
	}
	aU = int32(uint32(h) >> 8)
	switch aU + -22 {
	case 0:
		goto ab
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		j = e
		k = u
		l = r
		goto f
	case 10:
		goto ac
	case 26:
		goto ad
	default:
	}
	if aU != 0 {
		j = e
		k = u
		l = r
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[155]))))
	if cT&1 == 0 {
		j = e
		k = u
		l = r
		goto f
	}
l:
	if e != ai {
		i = e
		r = u
		goto Z
	}
	aV = 0
	R = aV
	D = aV
	goto m
aa:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aS = cQ & 63
	aj = C & 31
	if !(4294967263 < uint32(C)) {
		e = i + 2
		h = aj<<6 | aS
		goto n
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aT = aS<<6 | cR&63
	if !(4294967280 <= uint32(C)) {
		e = i + 3
		h = aT | aj<<12
		goto n
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	e = i + 4
	h = aT<<6 | cS&63 | aj<<18&1835008
	goto n
ac:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h&255)+uint32(_consts[155]))))
	if cU&2 == 0 {
		j = e
		k = u
		l = r
		goto f
	}
	goto l
ad:
	if h != 12288 {
		j = e
		k = u
		l = r
		goto f
	}
	goto l
ab:
	if h != 5760 {
		j = e
		k = u
		l = r
		goto f
	}
	goto l
ae:
	R = k - j + y
	D = l
	goto m
N:
	a1 = y + -3
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = base.I32_extend8_s(a2)
	if a3 < -64 {
		goto af
	}
	a5 = a1
	a6 = a2 & 15
ag:
	a7 = a5
	a8 = a6<<6 | a0&63
	goto O
af:
	a4 = y + -4
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
	a6 = cV&7<<6 | a3&63
	goto ag
g:
	goto ae
Q:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[155]))))
	if cW&2 != 0 {
		goto j
	}
	goto g
R:
	if s == 12288 {
		goto j
	}
	goto g
P:
	if s == 5760 {
		goto j
	}
	goto g
ah:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf|bg == 0 {
		goto o
	}
	if uint32(d) < 16 {
		goto ai
	}
	bh = 0
	bi = 3
	T = (c + bi) & -4
	aq = c - T
	ar = d + aq
	as = ar & bi
	if c == T {
		bu = bh
		goto aj
	}
	bj = 0
	if 4294967292 < uint32(aq) {
		bn = bj
		bo = bj
		goto ak
	}
	bk = 0
	bl = bk
	at = bk
al:
	U = c + at
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	V = -65
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(U+1))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(U+2))))
	da = int32(*(*int8)(unsafe.Add(a, uint32(U+3))))
	bm = bl + base.B2i32(V < c7) + base.B2i32(V < c8) + base.B2i32(V < c9) + base.B2i32(V < da)
	au = at + 4
	if au != 0 {
		bl = bm
		at = au
		goto al
	}
	bn = bm
	bo = au
ak:
	bp = bn
	bq = aq
	av = c + bo
am:
	db = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	br = bp + base.B2i32(-65 < db)
	bs = 1
	bt = bq + bs
	if bt != 0 {
		bp = br
		bq = bt
		av = av + bs
		goto am
	}
	bu = br
aj:
	if as == 0 {
		W = bh
		goto p
	}
	aw = T + ar&2147483644
	dc = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bv = base.B2i32(-65 < dc)
	if as == 1 {
		W = bv
		goto p
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	bw = bv + base.B2i32(-65 < dd)
	if as == 2 {
		W = bw
		goto p
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	W = bw + base.B2i32(-65 < de)
p:
	E = T
	ax = W + bu
	F = int32(uint32(ar) >> 2)
an:
	if F == 0 {
		bO = ax
		goto ao
	}
	bx = 192
	if uint32(F) < uint32(bx) {
		goto ap
	}
	G = bx
aq:
	ay = G & 3
	by = G << 2
	bz = by & 1008
	if bz != 0 {
		goto ar
	}
	az = 0
as:
	bH = 16711935
	bI = int32(uint32((int32(uint32(az)>>8)&bH+az&bH)*65537)>>16) + ax
	if ay == 0 {
		E = E + by
		ax = bI
		F = F - G
		goto an
	}
	aA = E + G&252<<2
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bK = (int32(uint32(bJ^-1)>>7) | int32(uint32(bJ)>>6)) & 16843009
	if ay == 1 {
		ab = bK
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bM = (int32(uint32(bL^-1)>>7)|int32(uint32(bL)>>6))&16843009 + bK
	if ay == 2 {
		ab = bM
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ab = (int32(uint32(bN^-1)>>7)|int32(uint32(bN)>>6))&16843009 + bM
w:
	bO = int32(uint32((int32(uint32(ab)>>8)&459007+ab&16711935)*65537)>>16) + bI
ao:
	H = bO
q:
	if bg == 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(H) < uint32(bZ) {
		goto au
	}
at:
	if bf == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(H) <= uint32(b0) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483680
	I = b + 16
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto av
	}
	if l3 == 0 {
		aF = 1
		goto x
	}
	ae = Fn12722(m, l3)
	a = m.M
	if ae == 0 {
		goto aw
	}
	if l3 == 0 {
		aF = ae
		goto x
	}
	base.MemoryCopy(m, ae, l2, l3)
	aF = ae
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	er = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto k
S:
	if d == 0 {
		goto h
	}
	bc = d + -1
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(c+bc))))
	if c4 < 0 {
		goto i
	}
	if bc == 0 {
		goto h
	}
	bd = d + -2
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(c+bd))))
	if c5 < 0 {
		goto i
	}
	if bd == 0 {
		goto h
	}
	be = d + -3
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(c+be))))
	if c6 < 0 {
		goto i
	}
	if be == 0 {
		goto h
	}
	goto i
T:
	am = 4
	goto U
Y:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dk == -1 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10379(m, b+56, dl, dm, c, d)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dn == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ew = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eD
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = do
	goto k
ai:
	if d != 0 {
		goto ay
	}
	H = 0
	goto q
ap:
	G = F
	goto aq
ar:
	z = E
	bA = 0
az:
	bB = *(*int32)(unsafe.Add(a, uint32(z+12)))
	X = -1
	Y = 7
	Z = 6
	aa = 16843009
	bC = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	bF = (int32(uint32(bB^X)>>(uint(Y)%32))|int32(uint32(bB)>>(uint(Z)%32)))&aa + ((int32(uint32(bC^X)>>(uint(Y)%32))|int32(uint32(bC)>>(uint(Z)%32)))&aa + ((int32(uint32(bD^X)>>(uint(Y)%32))|int32(uint32(bD)>>(uint(Z)%32)))&aa + ((int32(uint32(bE^X)>>(uint(Y)%32))|int32(uint32(bE)>>(uint(Z)%32)))&aa + bA)))
	bG = z + 16
	if bG != E+bz {
		z = bG
		bA = bF
		goto az
	}
	az = bF
	goto as
ay:
	bP = d & 3
	bQ = 0
	if uint32(d) < 4 {
		bT = bQ
		bU = bQ
		goto aA
	}
	bR = 0
	bS = bR
	aB = bR
aB:
	ac = c + aB
	df = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	ad = -65
	dg = int32(*(*int8)(unsafe.Add(a, uint32(ac+1))))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(ac+2))))
	di = int32(*(*int8)(unsafe.Add(a, uint32(ac+3))))
	aC = bS + base.B2i32(ad < df) + base.B2i32(ad < dg) + base.B2i32(ad < dh) + base.B2i32(ad < di)
	aD = aB + 4
	if d&12 != aD {
		bS = aC
		aB = aD
		goto aB
	}
	if bP == 0 {
		H = aC
		goto q
	}
	bT = aC
	bU = aD
aA:
	bV = bT
	aE = c + bU
	bW = bP
aC:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bX = bV + base.B2i32(-65 < dj)
	bY = bW + -1
	if bY != 0 {
		bV = bX
		aE = aE + 1
		bW = bY
		goto aC
	}
	H = bX
	goto q
au:
	t = Fn12723(m, 72)
	a = m.M
	if t == 0 {
		goto aD
	}
	if l3 == 0 {
		aG = 1
		goto z
	}
	af = Fn12723(m, l3)
	a = m.M
	if af == 0 {
		goto aE
	}
	if l3 == 0 {
		aG = af
		goto z
	}
	base.MemoryCopy(m, af, l2, l3)
	aG = af
z:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto k
aw:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if dr != 0 {
		goto aF
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if ds != 0 {
		goto aG
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if aP != 0 {
		goto aH
	}
	if b4&255 == 0 {
		goto aI
	}
	if -1 < l3 {
		goto aJ
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, du, 16907809)
	a = m.M
	K = dt
r:
	if K != 0 {
		w = K
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if dp != 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if x != 0 {
		goto aK
	}
	aH = 1
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483615
	J = b + 16
	g = Fn12722(m, 72)
	a = m.M
	if g == b2 {
		goto aL
	}
	if l3 == 0 {
		aI = 1
		goto B
	}
	ah = Fn12722(m, l3)
	a = m.M
	if ah == 0 {
		goto aM
	}
	if l3 == 0 {
		aI = ah
		goto B
	}
	base.MemoryCopy(m, ah, l2, l3)
	aI = ah
B:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	eE = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto k
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = Fn12723(m, x)
	a = m.M
	if ag == 0 {
		goto ah
	}
	if x == 0 {
		aH = ag
		goto A
	}
	base.MemoryCopy(m, ag, dq, x)
	aH = ag
	goto A
aM:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto k
aH:
	if b4&255 == 0 {
		goto aN
	}
	if -1 < d {
		goto aO
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ee, 16907809)
	a = m.M
	Q = ed
s:
	if Q != 0 {
		w = Q
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if uint32(l3+-2) < 62 {
		goto aP
	}
	cs = Fn3049(m, l2, l3)
	a = m.M
	if cs != 0 {
		cB = cs
		goto C
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10380(m, b+16, c, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if dO == 0 {
		goto aQ
	}
	if -1 < B {
		goto aR
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dQ, 16907809)
	a = m.M
	P = dP
t:
	if P != 0 {
		aM = P
		goto D
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn9402(m, b+16, c, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if dy == 0 {
		goto aS
	}
	if -1 < A {
		goto aT
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dA, 16907809)
	a = m.M
	N = dz
u:
	if N != 0 {
		aK = N
		goto E
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if l2 != 0 {
		b5 = 0
		dv = Fn3050(m, l2, l3, 1, b5, b5)
		a = m.M
		K = dv
		goto r
	}
	if l3 == 0 {
		K = 20275416
		goto r
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dx, 16907861)
	a = m.M
	K = dw
	goto r
E:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dN == 0 {
		w = aK
		goto a
	}
	Fn12726(m, L)
	a = m.M
	w = aK
	goto a
aS:
	if uint32(A+-2) < 62 {
		goto aU
	}
	b7 = Fn3049(m, L, A)
	a = m.M
	if b7 != 0 {
		cg = b7
		goto F
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if L != 0 {
		b6 = 0
		dB = Fn3050(m, L, A, 1, b6, b6)
		a = m.M
		N = dB
		goto u
	}
	if A == 0 {
		N = 20275416
		goto u
	}
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dD, 16907861)
	a = m.M
	N = dC
	goto u
aV:
	aK = cg
	goto E
aW:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto aV
aU:
	dE = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = dE
	if b8 != 0 {
		n = b8
		goto b
	}
	dF = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = dF
	if b9 != 0 {
		n = b9
		goto b
	}
	dG = 0
	ca = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = dG
	if ca != 0 {
		n = ca
		goto b
	}
	dH = 0
	cb = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = dH
	if cb != 0 {
		n = cb
		goto b
	}
	dI = 0
	cc = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = dI
	if cc != 0 {
		n = cc
		goto b
	}
	dJ = 0
	cd = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = dJ
	if cd != 0 {
		n = cd
		goto b
	}
	dK = 0
	ce = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = dK
	if ce != 0 {
		n = ce
		goto b
	}
	dL = 0
	cf = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = dL
	if cf != 0 {
		n = cf
		goto b
	}
	aJ = Fn12722(m, 40)
	a = m.M
	if aJ == 0 {
		goto aW
	}
	Fn11346(m, aJ)
	a = m.M
	n = aJ
b:
	dM = Fn11347(m, n, L, A, 0)
	a = m.M
	Fn11297(m, n)
	a = m.M
	cg = dM
	goto F
D:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d3 == 0 {
		w = aM
		goto a
	}
	Fn12726(m, O)
	a = m.M
	w = aM
	goto a
aQ:
	if uint32(B+-2) < 62 {
		goto aX
	}
	ci = Fn3049(m, O, B)
	a = m.M
	if ci != 0 {
		cr = ci
		goto G
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if O != 0 {
		ch = 0
		dR = Fn3050(m, O, B, 1, ch, ch)
		a = m.M
		P = dR
		goto t
	}
	if B == 0 {
		P = 20275416
		goto t
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dT, 16907861)
	a = m.M
	P = dS
	goto t
aY:
	aM = cr
	goto D
aZ:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto aY
aX:
	dU = 0
	cj = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = dU
	if cj != 0 {
		o = cj
		goto c
	}
	dV = 0
	ck = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = dV
	if ck != 0 {
		o = ck
		goto c
	}
	dW = 0
	cl = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = dW
	if cl != 0 {
		o = cl
		goto c
	}
	dX = 0
	cm = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = dX
	if cm != 0 {
		o = cm
		goto c
	}
	dY = 0
	cn = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = dY
	if cn != 0 {
		o = cn
		goto c
	}
	dZ = 0
	co = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = dZ
	if co != 0 {
		o = co
		goto c
	}
	d0 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = d0
	if cp != 0 {
		o = cp
		goto c
	}
	d1 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = d1
	if cq != 0 {
		o = cq
		goto c
	}
	aL = Fn12722(m, 40)
	a = m.M
	if aL == 0 {
		goto aZ
	}
	Fn11346(m, aL)
	a = m.M
	o = aL
c:
	d2 = Fn11347(m, o, O, B, 0)
	a = m.M
	Fn11297(m, o)
	a = m.M
	cr = d2
	goto G
a0:
	w = cB
	goto a
a1:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto a0
aP:
	d4 = 0
	ct = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = d4
	if ct != 0 {
		p = ct
		goto d
	}
	d5 = 0
	cu = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = d5
	if cu != 0 {
		p = cu
		goto d
	}
	d6 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = d6
	if cv != 0 {
		p = cv
		goto d
	}
	d7 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = d7
	if cw != 0 {
		p = cw
		goto d
	}
	d8 = 0
	cx = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = d8
	if cx != 0 {
		p = cx
		goto d
	}
	d9 = 0
	cy = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = d9
	if cy != 0 {
		p = cy
		goto d
	}
	ea = 0
	cz = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ea
	if cz != 0 {
		p = cz
		goto d
	}
	eb = 0
	cA = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = eb
	if cA != 0 {
		p = cA
		goto d
	}
	aN = Fn12722(m, 40)
	a = m.M
	if aN == 0 {
		goto a1
	}
	Fn11346(m, aN)
	a = m.M
	p = aN
d:
	ec = Fn11347(m, p, l2, l3, 0)
	a = m.M
	Fn11297(m, p)
	a = m.M
	cB = ec
	goto C
aN:
	if uint32(d+-2) < 62 {
		goto a2
	}
	cD = Fn3049(m, c, d)
	a = m.M
	if cD != 0 {
		cM = cD
		goto H
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if c != 0 {
		cC = 0
		ef = Fn3050(m, c, d, 1, cC, cC)
		a = m.M
		Q = ef
		goto s
	}
	if d == 0 {
		Q = 20275416
		goto s
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, eh, 16907861)
	a = m.M
	Q = eg
	goto s
a3:
	w = cM
	goto a
a4:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto a3
a2:
	ei = 0
	cE = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = ei
	if cE != 0 {
		q = cE
		goto e
	}
	ej = 0
	cF = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = ej
	if cF != 0 {
		q = cF
		goto e
	}
	ek = 0
	cG = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = ek
	if cG != 0 {
		q = cG
		goto e
	}
	el = 0
	cH = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = el
	if cH != 0 {
		q = cH
		goto e
	}
	em = 0
	cI = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = em
	if cI != 0 {
		q = cI
		goto e
	}
	en = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = en
	if cJ != 0 {
		q = cJ
		goto e
	}
	eo = 0
	cK = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = eo
	if cK != 0 {
		q = cK
		goto e
	}
	ep = 0
	cL = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = ep
	if cL != 0 {
		q = cL
		goto e
	}
	aO = Fn12722(m, 40)
	a = m.M
	if aO == 0 {
		goto a4
	}
	Fn11346(m, aO)
	a = m.M
	q = aO
e:
	eq = Fn11347(m, q, c, d, 0)
	a = m.M
	Fn11297(m, q)
	a = m.M
	cM = eq
	goto H
}
func Fn11388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, ai, t, aj, d, u, bz, ak, al, am, an, ao, v, o, bA, B int32
	var ap, aq, ar, as, bB, w, c, C, at, au, av, aw, bC, g, ax, D int32
	var ay, p, e, az, aA, Q, x, E, aB, aC, aD, aE, R, aF, aG, aH int32
	var aI, F, bD, b, aJ, G, aK, S, aL, aM, bE, T, aN, aO, aP, aQ int32
	var bF, U, aR, aS, aT, aU, aV, aW, aX, aY, bG, bH, V, H, aZ, bI int32
	var h, bJ, i, I, W, f, J, bK, k, X, a0, bL, a1, Y, bM, bN int32
	var bO, bP, a2, a3, K, y, z, bQ, a4, L, a5, Z, bR, aa, l, ab int32
	var a6, a7, bS, j, bT, a8, ac, bU, ad, N, a9, ae, bV, n, ba, bb int32
	var q, r, s, bW int32
	var bX, bc, O, bd, bY, be, bf, bg, bh, af, bi, bj, bk, bl, ag, bm int64
	var bn, bZ, b0, bo, bp, bq, b1, b2, br, ah, bs, b3, b4, bt, bu, P int64
	var bv, bw, bx, by, b5 int64
	A = l3 + -1
	if l3 == 0 {
		goto k
	}
	ai = l3 + -2
	if l3 == 1 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = t - l3
	d = aj + 1
	if 1073741823 < uint32(d) {
		goto c
	}
	u = d << 2
	if 2147483645 <= uint32(u) {
		goto c
	}
	if d != 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = bz
	W = 0
	f = 4
	J = t
n:
	if J != I {
		goto o
	}
	bK = m.G0
	k = bK - 16
	m.G0 = k
	X = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = a0 << 1
	if uint32(X) < uint32(a1) {
		goto p
	}
	Y = X
q:
	Fn11364(m, k+X, a0, bL, Y)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bM != 1 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bJ = m.G0
	i = bJ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	by = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = by | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = by | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19762088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = m.G0
	h = bI - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	bx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bx | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bx | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19762072)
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
m:
	ak = 2
	al = *(*int32)(unsafe.Add(a, uint32(l2+A<<(uint(ak)%32))))
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2+ai<<(uint(ak)%32)))))
	am = 1
	if u != 0 {
		goto s
	}
	v = 0
d:
	o = Fn12723(m, v)
	a = m.M
	if o == 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o+-4))))
	if bA&3 == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, o, int32(0), v)
b:
	if o == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = 2
	aq = l3 << (uint(ap) % 32)
	ar = l3 & 1
	as = l3 & 536870910
	O = base.I64_extend_i32_u(al)
	bd = O << 32
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 0
	c = t
	C = B + (t<<(uint(ap)%32) - aq)
	at = d
u:
	if c != 0 {
		goto v
	}
	Fn8672(m, 19631636, 43, 19762104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bc = base.I64_extend_i32_u(u) * base.I64_extend_i32_u(am)
	an = base.I32_wrap_i64(bc)
	if uint32(am|u) < 65536 {
		v = an
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(bc)>>32)) != 0 {
		goto w
	}
	ao = an
x:
	v = ao
	goto d
w:
	ao = -1
	goto x
v:
	if c == 1 {
		goto y
	}
	au = B + c<<2
	av = *(*int32)(unsafe.Add(a, uint32(au+-4)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(au+-8))))
	if uint32(w) < uint32(al) {
		goto z
	}
	aw = -1
	be = base.I64_extend_i32_u(av) + base.I64_extend_i32_u(w)
	if 4294967295 < uint64(be) {
		p = aw
		goto e
	}
	ax = aw
	af = be
A:
	bi = 0 - bd + af<<32 + bY
	D = ax
	bj = af
B:
	bk = bi + bd
	if uint64(base.I64_extend_i32_u(D)*bX) <= uint64(bk) {
		p = D
		goto e
	}
	ay = D + -1
	bl = bj + O
	if uint64(bl) < 4294967296 {
		bi = bk
		D = ay
		bj = bl
		goto B
	}
	p = ay
e:
	e = at + -1
	if uint32(c) < uint32(e) {
		goto C
	}
	az = e << 2
	if c == e {
		V = p
		goto f
	}
	aA = B + az
	ag = base.I64_extend_i32_u(p)
	Q = 0
	bm = 4294967295
	if A == Q {
		bs = bm
		aF = Q
		goto D
	}
	x = C
	E = l2
	bn = bm
	aB = Q
E:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bo = -8589934591
	bp = bn + bZ - ag*b0 + bo
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(bp)
	aC = 4
	aD = x + aC
	bq = 32
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(aD))))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(E+aC))))
	br = int64(uint64(bp)>>(uint(bq)%64)) + b1 - ag*b2 + bo
	*(*uint32)(unsafe.Add(a, uint32(aD))) = uint32(br)
	ah = int64(uint64(br) >> (uint(bq) % 64))
	aE = 8
	R = aB + 2
	if as != R {
		x = x + aE
		E = E + aE
		bn = ah
		aB = R
		goto E
	}
	if ar == 0 {
		bu = ah
		goto F
	}
	bs = ah
	aF = R
D:
	aG = aF << 2
	aH = aA + aG
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aG))))
	bt = bs + b3 - ag*b4 + -8589934591
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(bt)
	bu = int64(uint64(bt) >> 32)
F:
	if uint32(base.I32_wrap_i64(bu)^-1) <= uint32(w) {
		V = p
		goto f
	}
	if A != 0 {
		goto G
	}
	aI = 0
	aV = aI
	aW = aI
H:
	aX = aV << 2
	aY = aA + aX
	bG = *(*int32)(unsafe.Add(a, uint32(l2+aX)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bG + bH + aW
I:
	V = p + -1
f:
	*(*int32)(unsafe.Add(a, uint32(o+az))) = V
	H = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aZ = *(*int32)(unsafe.Add(a, uint32(B+H<<2)))
	if e == 0 {
		I = bB
		W = aZ
		f = o
		J = H
		goto n
	}
	w = aZ
	c = H
	C = C + -4
	at = e
	goto u
z:
	bg = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(av)
	bh = base.I64_div_u_s(bg, O)
	ax = base.I32_wrap_i64(bh)
	af = bg - bh*O
	goto A
y:
	bC = m.G0
	g = bC - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bf | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19762120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aJ = 0
	G = aJ
	aK = aJ
J:
	S = C + G
	aL = l2 + G
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aM + bE
	aN = T + aK
	*(*int32)(unsafe.Add(a, uint32(S))) = aN
	aO = 4
	aP = S + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aL+aO)))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ + bF
	aR = 1
	aS = U + (base.B2i32(uint32(T) < uint32(aM))|base.B2i32(uint32(aN) < uint32(T)))&aR
	*(*int32)(unsafe.Add(a, uint32(aP))) = aS
	aT = (base.B2i32(uint32(U) < uint32(aQ)) | base.B2i32(uint32(aS) < uint32(U))) & aR
	aU = G + 8
	if aq&-8 != aU {
		G = aU
		aK = aT
		goto J
	}
	if ar == 0 {
		goto I
	}
	aV = as
	aW = aT
	goto H
C:
	F = 19762136
	bD = m.G0
	b = bD - 32
	m.G0 = b
	if uint32(c) < uint32(e) {
		goto K
	}
	if uint32(c) < uint32(c) {
		goto L
	}
	P = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(c) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	bQ = *(*int32)(unsafe.Add(a, uint32(y+z<<2+-4)))
	if bQ != 0 {
		l = z
		goto h
	}
	a4 = 2
	L = K << (uint(a4) % 32)
	a5 = K + a4
N:
	if L != -4 {
		goto O
	}
	aa = 0
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	l = aa
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(int32(uint32(ab)>>2)) <= uint32(l) {
		goto i
	}
	if uint32(ab) < uint32(l) {
		goto Q
	}
	if ab == 0 {
		goto i
	}
	if l != 0 {
		goto R
	}
	Fn12726(m, y)
	a = m.M
	a8 = 4
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
i:
	ac = 0
	if d != 0 {
		goto T
	}
	q = 0
	r = f
	s = ac
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bW
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b5
	return
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a3+J<<2))) = W
	K = J
	y = a3
	goto g
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+I<<2))) = W
	K = I
	y = a2
	goto g
p:
	Y = a1
	goto q
r:
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bP
	m.G0 = k + 16
	goto U
V:
	if uint32(z) < uint32(Z) {
		l = z
		goto h
	}
	aa = Z
	goto P
O:
	Z = a5 + -1
	bR = *(*int32)(unsafe.Add(a, uint32(y+L)))
	if bR == 0 {
		L = L + -4
		a5 = Z
		goto N
	}
	goto V
Q:
	bS = m.G0
	j = bS - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19771872
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a6 = l << 2
	a7 = Fn12728(m, y, a6)
	a = m.M
	if a7 != 0 {
		a8 = a7
		goto S
	}
	Fn8571(m, 4, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8571(m, 4, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bU = *(*int32)(unsafe.Add(a, uint32(f+d<<2+-4)))
	if bU != 0 {
		q = d
		r = f
		s = d
		goto a
	}
	ad = 2
	N = t<<(uint(ad)%32) - l3<<(uint(ad)%32)
	a9 = aj + ad
X:
	if N == -4 {
		goto Y
	}
	ae = a9 + -1
	bV = *(*int32)(unsafe.Add(a, uint32(f+N)))
	if bV != 0 {
		goto Z
	}
	N = N + -4
	a9 = ae
	goto X
aa:
	ba = n << 2
	bb = Fn12728(m, f, ba)
	a = m.M
	if bb == 0 {
		goto W
	}
	q = n
	r = bb
	s = n
	goto a
j:
	Fn12726(m, f)
	a = m.M
	q = 0
	r = 4
	s = ac
	goto a
Z:
	if uint32(ae) < uint32(d) {
		goto ab
	}
	n = d
ac:
	if uint32(n) < uint32(int32(uint32(d)>>2)) {
		goto ad
	}
	q = d
	r = f
	s = n
	goto a
Y:
	if int32(uint32(d)>>2) != 0 {
		goto j
	}
	q = d
	r = f
	s = ac
	goto a
ad:
	if n != 0 {
		goto aa
	}
	goto j
ab:
	n = ae
	goto ac
}
func Fn11586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, v, w, x, y, e, z, i, O, P, j, Q, R, S, k int32
	var T, U, V, W, X, Y, Z, aa, ab, A, f, B, l, ac, C, ad int32
	var n, ae, af, ag, o, ah, ai, aj, ak, al, am, an, ao, ap, D, g int32
	var E, p, aq, F, ar, q, as, at, au, r, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, G, h, H, s, aE, I, aF, t, aG, aH, aI, u, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, J, K, L, d, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, c int32
	var bn, bo, bp, bq int64
	N = m.G0
	b = N - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v + -7
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	switch x {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	}
	y = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	O = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, 20090020, 4)
	a = m.M
	if O != 0 {
		c = y
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto p
	}
	j = 1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, j)
	a = m.M
	if Q != 0 {
		c = j
		goto a
	}
	R = Fn11666(m, l0, l1)
	a = m.M
	if R == 0 {
		goto b
	}
	c = j
a:
	m.G0 = b + 32
	return c & 1
o:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, 20090038, 17)
	a = m.M
	c = bm
	goto a
n:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, bf, 20089959, 11)
	a = m.M
	c = bi
	goto a
m:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, bb, 20089953, 6)
	a = m.M
	c = be
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, 20090024, 5)
	a = m.M
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	a1 = Fn8678(m, b+16, 20090029, 9, b, 4959)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	L = J | K
	if J != 1 {
		c = L
		goto a
	}
	if K&1 != 0 {
		c = L
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if a2&128 != 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 19630533, 2)
	a = m.M
	c = a6
	goto a
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, 20087277, 10)
	a = m.M
	c = aV
	goto a
j:
	G = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aE = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 20087264, 10)
	a = m.M
	if aE != 0 {
		c = G
		goto a
	}
	I = l0 + 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto r
	}
	t = 1
	aG = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630311, t)
	a = m.M
	if aG != 0 {
		c = t
		goto a
	}
	aH = Fn12090(m, I, l1)
	a = m.M
	if aH == 0 {
		goto c
	}
	c = t
	goto a
i:
	D = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aq = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, 20089970, 12)
	a = m.M
	if aq != 0 {
		c = D
		goto a
	}
	F = l0 + 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ar&128 != 0 {
		goto s
	}
	q = 1
	as = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, q)
	a = m.M
	if as != 0 {
		c = q
		goto a
	}
	at = Fn12089(m, F, l1)
	a = m.M
	if at == 0 {
		goto d
	}
	c = q
	goto a
h:
	A = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ac = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, 20089937, 7)
	a = m.M
	if ac != 0 {
		c = A
		goto a
	}
	C = l0 + 4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ad&128 != 0 {
		goto t
	}
	n = 1
	ae = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, n)
	a = m.M
	if ae != 0 {
		c = n
		goto a
	}
	af = Fn12088(m, C, l1)
	a = m.M
	if af == 0 {
		goto e
	}
	c = n
	goto a
f:
	x = 0
	goto g
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19775928, 1)
	a = m.M
	c = ab
	goto a
p:
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if S != 0 {
		c = y
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	T = Fn11666(m, l0, b+16)
	a = m.M
	if T != 0 {
		c = k
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630309, 2)
	a = m.M
	if X != 0 {
		c = k
		goto a
	}
	goto b
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19775928, 1)
	a = m.M
	c = ap
	goto a
t:
	ag = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if ag != 0 {
		c = A
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	ah = Fn12088(m, C, b+16)
	a = m.M
	if ah != 0 {
		c = o
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630309, 2)
	a = m.M
	if al != 0 {
		c = o
		goto a
	}
	goto e
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19775928, 1)
	a = m.M
	c = aD
	goto a
s:
	au = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if au != 0 {
		c = D
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	av = Fn12089(m, F, b+16)
	a = m.M
	if av != 0 {
		c = r
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19630309, 2)
	a = m.M
	if az != 0 {
		c = r
		goto a
	}
	goto d
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, 19775928, 1)
	a = m.M
	c = aR
	goto a
r:
	aI = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630312, 2)
	a = m.M
	if aI != 0 {
		c = G
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aJ = Fn12090(m, I, b+16)
	a = m.M
	if aJ != 0 {
		c = u
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, 19630309, 2)
	a = m.M
	if aN != 0 {
		c = u
		goto a
	}
	goto c
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 19774971, 1)
	a = m.M
	c = ba
	goto a
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bo, b, d, A, B, h, e, I, al, am, an, ao, ap, bp, bq, o int32
	var J, aq, br, ar, K, as, bs, bt, bu, bv, bw, at, bx, by, bz, t int32
	var au, av, aw, L, g, u, ax, c, ay, bA, az, aA, aB, N, bB, aC int32
	var aD, bC, bD, i, O, P, aE, aF, v, Q, aG, aH, w, R, aI, bE int32
	var S, T, aJ, aK, x, U, aL, V, y, W, aM, j, aN, aO, aP, aQ int32
	var bF, aR, C, X, aS, aT, bG, Y, aU, bH, aV, aW, bI, bJ, bK, p int32
	var Z, aX, bL, aY, aa, bM, bN, bO, bP, bQ, aZ, D, bR, bS, bT, a0 int32
	var a1, bU, ab, a2, a3, q, a4, bV, bW, a5, r, s, a6, bX, bY, ac int32
	var a7, a8, bZ, b0, b1, k, b2, l, b3, n, b4, f, a9, ba, z int32
	var bb, E, bc, bd, ad, ae, b5, b6, b7, b8, F, be, bf, af, ag, b9 int64
	var ca, cb, cc, G, bg, bh, ah, ai, cd, ce, cf, cg, H, bi, bj, aj int64
	var ak, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, bk, bl int64
	var bm, bn int64
	bo = m.G0
	b = bo - 96
	m.G0 = b
	if l3 == 0 {
		ba = b
		goto d
	}
	d = l1 + 436
	A = l1 + 484
	B = l2
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if 2147483646 < uint32(e) {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(B+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+764))
	if uint32(al) < uint32(e) {
		goto r
	}
	am = e
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+764)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	if uint32(e) < uint32(an) {
		goto t
	}
	ao = e
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if h != ap {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	if h != bp {
		goto e
	}
	bq = m.G0
	o = bq - 16
	m.G0 = o
	J = 4
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	br = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ar = aq << 1
	if uint32(J) < uint32(ar) {
		goto w
	}
	K = J
x:
	as = 4
	Fn11529(m, o+J, aq, br, K, as, as)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bs != 1 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = z + 96
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	z = ba
	goto a
z:
	ba = b
	goto d
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	if e == 0 {
		q = av
		goto g
	}
	aw = 0
	L = I
	g = av
	u = aw
	ax = aw
A:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ax&1 != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(ay) <= uint32(g) {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	az = *(*int32)(unsafe.Add(a, uint32(bA+g*20)+8))
	aA = 0
	aB = base.B2i32(az != aA)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	if az == aA {
		O = aB
		P = N
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if bB&255 == 1 {
		goto b
	}
	O = aB
	P = N
h:
	if c == 0 {
		goto D
	}
	aE = b + 48
	E = 1
	bc = 0
	aF = c + -1
	v = aF & 127
	if v&64 == 0 {
		goto E
	}
	ad = 0
	ae = E << (uint(base.I64_extend_i32_u(v+-64)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aE))) = ad
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = ae
	Q = l1 + int32(uint32(aF&128)>>3)
	b5 = *(*int64)(unsafe.Add(a, uint32(Q)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(Q))) = b5 | b6
	aG = Q + 8
	b7 = *(*int64)(unsafe.Add(a, uint32(aG)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aG))) = b7 | b8
D:
	aH = b + 32
	F = 1
	be = 0
	w = c & 127
	if w&64 == 0 {
		goto F
	}
	af = 0
	ag = F << (uint(base.I64_extend_i32_u(w+-64)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(aH))) = af
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ag
	R = l1 + int32(uint32(c)>>3)&16
	b9 = *(*int64)(unsafe.Add(a, uint32(R)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(R))) = b9 | ca
	aI = R + 8
	cb = *(*int64)(unsafe.Add(a, uint32(aI)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aI))) = cb | cc
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	if bE == 0 {
		goto G
	}
	if 25 < uint32((c+-65)&255) {
		goto H
	}
	T = c | 32
I:
	aJ = b + 16
	G = 1
	bg = 0
	aK = T + -1
	x = aK & 127
	if x&64 == 0 {
		goto J
	}
	ah = 0
	ai = G << (uint(base.I64_extend_i32_u(x+-64)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ah
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ai
	U = l1 + int32(uint32(aK&128)>>3)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ce = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = cd | ce
	aL = U + 8
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = cf | cg
	V = T
K:
	H = 1
	bi = 0
	y = V & 127
	if y&64 == 0 {
		goto L
	}
	aj = 0
	ak = H << (uint(base.I64_extend_i32_u(y+-64)) % 64)
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	W = l1 + int32(uint32(V)>>3)&16
	ch = *(*int64)(unsafe.Add(a, uint32(b)))
	ci = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = ch | ci
	aM = W + 8
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = cj | ck
G:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(j) <= uint32(g) {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aO = aN + g*20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aQ == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	C = aQ
O:
	if uint32(aR) <= uint32(C) {
		goto P
	}
	X = bF + C*9
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(c) <= uint32(aS) {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)+5))
	if aT != 0 {
		C = aT
		goto O
	}
c:
	if 2147483646 < uint32(u) {
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	if j != bJ {
		aZ = aN
		goto m
	}
	bK = m.G0
	p = bK - 16
	m.G0 = p
	Z = 4
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = aX << 1
	if uint32(Z) < uint32(aY) {
		goto S
	}
	aa = Z
T:
	Fn11030(m, p+Z, aX, bL, aa, 4, 20)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bM != 1 {
		goto U
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11033(m, l1+32, I, e)
	a = m.M
	goto f
v:
	bz = m.G0
	t = bz - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 68
	au = 19630168
	Fn9160(m, 0, t+8, au, t+12, au, 19767064, 95, 19767112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	z = b
	goto a
r:
	am = al
	goto s
t:
	ao = an
	goto u
e:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(bw+h<<2))) = e
	at = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = at
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	if by != 0 {
		goto V
	}
	goto f
w:
	K = ar
	goto x
y:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bv
	m.G0 = o + 16
	goto e
b:
	a9 = B + 12
	if a9 != l2+l3*12 {
		B = a9
		h = at
		goto p
	}
	goto z
R:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(u)
	b4 = m.G0
	f = b4 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(f))) = 19622664
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19622648
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 72
	bn = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bn)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bn)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19622716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b3 = m.G0
	n = b3 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	bm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bm | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bm | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	bl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bl | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bl | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b1 = m.G0
	k = b1 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	bk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bk | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bk | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a4) <= uint32(q) {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+q*20)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = bW
Y:
	if uint32(r) <= uint32(s) {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+s<<3)+4))
	if a6 != 0 {
		s = a6
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != bX {
		ac = a5
		goto aa
	}
	Fn11044(m, d+36)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ac = bY
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r + 1
	a7 = ac + r<<3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = h
	if s != 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a8) <= uint32(q) {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+q*20)+8)) = r
ad:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b0 == -1 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	z = b
	goto a
ae:
	q = ab
	goto g
C:
	bD = m.G0
	i = bD - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	bb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19767128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aC = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if bC != aC {
		O = aC
		P = aD
		goto h
	}
	goto b
E:
	if v == 0 {
		ad = E
		ae = bc
		goto i
	}
	bd = base.I64_extend_i32_u(v)
	ad = E << (uint(bd) % 64)
	ae = int64(uint64(E)>>(uint(base.I64_extend_i32_u(64-v))%64)) | bc<<(uint(bd)%64)
	goto i
F:
	if w == 0 {
		af = F
		ag = be
		goto j
	}
	bf = base.I64_extend_i32_u(w)
	af = F << (uint(bf) % 64)
	ag = int64(uint64(F)>>(uint(base.I64_extend_i32_u(64-w))%64)) | be<<(uint(bf)%64)
	goto j
H:
	if uint32((c+-97)&255) < 26 {
		goto af
	}
	S = c
ag:
	if S != 0 {
		T = S
		goto I
	}
	V = 0
	goto K
af:
	S = c & 95
	goto ag
J:
	if x == 0 {
		ah = G
		ai = bg
		goto k
	}
	bh = base.I64_extend_i32_u(x)
	ah = G << (uint(bh) % 64)
	ai = int64(uint64(G)>>(uint(base.I64_extend_i32_u(64-x))%64)) | bg<<(uint(bh)%64)
	goto k
L:
	if y == 0 {
		aj = H
		ak = bi
		goto l
	}
	bj = base.I64_extend_i32_u(y)
	aj = H << (uint(bj) % 64)
	ak = int64(uint64(H)>>(uint(base.I64_extend_i32_u(64-y))%64)) | bi<<(uint(bj)%64)
	goto l
n:
	a2 = 1
	a3 = L + a2
	if a3 != I+e {
		L = a3
		g = ab
		u = u + a2
		ax = O
		goto A
	}
	goto ae
o:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 1 {
		ab = aW
		goto n
	}
	goto c
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+c))))
	Y = aP + bG
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	if uint32(aU) <= uint32(Y) {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	aV = bH + Y<<2
	goto o
Q:
	if c != aS {
		goto c
	}
	aV = X + 1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+444)) = j + 1
	D = aZ + j*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	Fn11119(m, b+72, d, g, c, j)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR == -1 {
		goto ah
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	z = b
	goto a
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aZ = bQ
	goto m
S:
	aa = aY
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bP
	m.G0 = p + 16
	goto ai
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+6)))
	if bT != 1 {
		goto aj
	}
	if uint32((c+-65)&255) < 26 {
		goto ak
	}
	if uint32((c+-97)&255) < 26 {
		goto al
	}
	a0 = c
am:
	a1 = a0
an:
	Fn11119(m, b+72, d, g, a1, j)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bU != -1 {
		co = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0))) = cq
		z = b
		goto a
	}
aj:
	ab = j
	goto n
ak:
	a1 = c | 32
	goto an
al:
	a0 = c & 95
	goto am
Z:
	Fn8611(m, s, r, 19623096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8611(m, q, a4, 19623080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(ac+s<<3)+4)) = r
	goto ad
ac:
	Fn8611(m, q, a8, 19623112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, d, ae, s, af, c, A, t, B, ag, ah, ai, aj, ak, al int32
	var C, f, am, u, D, h, E, k, v, F, an, G, l, H, ao, ap int32
	var I, aq, ar, J, as, at, au, av, aw, ax, g, ay, w, K, i, L int32
	var n, x, N, az, aA, O, o, P, aB, aC, Q, aD, aE, R, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, p, S, y, a1, T, a2, U, j, q, z, V, W int32
	var X, a3, a4, a5, e int32
	var Y, Z, aa, a6, ab, a7, ac, r int64
	ad = m.G0
	b = ad - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ae {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	}
	s = d + 4
	af = m.G0
	c = af - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t == B {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4637))<<(uint(Y)%64) | base.I64_extend_i32_u(c+4)
	Z = base.I64_extend_i32_u(int32(4968)) << (uint(Y) % 64)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+3)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z | base.I64_extend_i32_u(c+2)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = Fn8682(m, ag, ah, 16779201, c+8)
	a = m.M
	C = ai
n:
	m.G0 = c + 32
	e = C
a:
	m.G0 = b + 64
	return e
b:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(S)+12))
	a1 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, 19776068, 6)
	a = m.M
	if a1 != 0 {
		e = 1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = 0
	j = T
	q = U
	z = U
c:
	if j == T+a2<<2 {
		goto q
	}
	V = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = j + 4
	if W == 0 {
		j = X
		q = V
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(q&255)*1103806595072 | base.I64_extend_i32_u(W)
	if z == 0 {
		goto d
	}
	a3 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, 19774836, 2)
	a = m.M
	if a3 == 0 {
		goto d
	}
r:
	e = 1
	goto a
l:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(b+56)
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = Fn8682(m, aY, aZ, 17041412, b+16)
	a = m.M
	e = a0
	goto a
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, 19776074, 4)
	a = m.M
	e = aW
	goto a
j:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	r = base.I64_extend_i32_u(int32(4637)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r | base.I64_extend_i32_u(b+52)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = Fn8682(m, aQ, aR, 16779160, b+16)
	a = m.M
	e = aS
	goto a
i:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+52)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = Fn8682(m, aJ, aK, 17041869, b+16)
	a = m.M
	e = aL
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 178956971 <= uint32(g) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = g * 12
	if w != 0 {
		goto s
	}
	i = 4
	L = 0
t:
	if g != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
v:
	if L != 0 {
		Fn12726(m, i)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+16)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8682(m, aD, aE, 17041281, b+56)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF == 0 {
		e = R
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12726(m, aG)
	a = m.M
	e = R
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 8
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4637))<<(uint(ab)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4976))<<(uint(ab)%64) | base.I64_extend_i32_u(b+52)
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn8682(m, av, aw, 16779204, b+16)
	a = m.M
	e = ax
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 178956971 <= uint32(f) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = f * 12
	if u != 0 {
		goto w
	}
	h = 4
	E = 0
x:
	if f != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
z:
	if E != 0 {
		Fn12726(m, h)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+16)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = Fn8682(m, aq, ar, 17041334, b+56)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == 0 {
		e = J
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12726(m, at)
	a = m.M
	e = J
	goto a
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4637))<<(uint(aa)%64) | base.I64_extend_i32_u(c+4)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4968))<<(uint(aa)%64) | base.I64_extend_i32_u(c+3)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = Fn8682(m, aj, ak, 16779204, c+8)
	a = m.M
	C = al
	goto n
w:
	D = Fn12723(m, u)
	a = m.M
	if D == 0 {
		goto o
	}
	h = D
	E = f
	goto x
y:
	k = h
	v = am
	F = f
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4975))<<32 | base.I64_extend_i32_u(b+52)
	Fn8591(m, b+16, 16780778, b+56)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = a6
	G = F + -1
	if G != 0 {
		k = k + 12
		v = v + 8
		F = G
		goto A
	}
	Fn11759(m, b+16, h, f)
	a = m.M
	l = h
	H = f
B:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn12726(m, ap)
		a = m.M
	}
	I = H + -1
	if I != 0 {
		l = l + 12
		H = I
		goto B
	}
	goto z
s:
	K = Fn12723(m, w)
	a = m.M
	if K == 0 {
		goto p
	}
	i = K
	L = g
	goto t
u:
	n = i
	x = ay
	N = g
C:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(b+52)
	Fn8591(m, b+16, 16780778, b+56)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = a7
	O = N + -1
	if O != 0 {
		n = n + 12
		x = x + 4
		N = O
		goto C
	}
	Fn11759(m, b+16, i, g)
	a = m.M
	o = i
	P = g
D:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(o+4)))
		Fn12726(m, aC)
		a = m.M
	}
	Q = P + -1
	if Q != 0 {
		o = o + 12
		P = Q
		goto D
	}
	goto v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4977))<<32 | base.I64_extend_i32_u(b+56)
	a5 = Fn8682(m, p, S, 16780778, b+16)
	a = m.M
	if a5 != 0 {
		goto r
	}
	j = X
	q = V
	z = z + 1
	goto c
q:
	a4 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	e = a4
	goto a
}
func Fn11925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, e, l, n, o, K, L, N, O, P, Q, p, q, r, f int32
	var R, S, T, U, V, W, X, Y, Z, s, aa, ab, ac, ad, ae, t int32
	var af, ag, u, v, w, g, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, x, y, z, h, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, A, B, C, i, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, D, aY, aZ, E, d, a0, j int32
	var a1, F, G, H, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, I, bi, bj, bk, bl, k, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, c int32
	var bB int64
	J = m.G0
	b = J - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 0 {
		goto b
	}
	n = 4
c:
	switch n {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + o
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19776164, 15)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = Fn8678(m, b+16, 19778178, 3, b+o, 5001)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	r = p | q
	if p != 1 {
		c = r
		goto a
	}
	if q&1 != 0 {
		c = r
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if R&128 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19630533, 2)
	a = m.M
	c = V
a:
	m.G0 = b + 32
	return c & 1
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, 19778239, 9)
	a = m.M
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	aY = Fn8678(m, b+8, 19778194, 7, e+12, 5002)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aZ == D {
		goto i
	}
	c = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19778221, 18)
	a = m.M
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aK = Fn8678(m, b+16, 19778194, 7, b+8, 5003)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	C = A | B
	if A != 1 {
		c = C
		goto a
	}
	if B&1 != 0 {
		c = C
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if aL&128 != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 19630533, 2)
	a = m.M
	c = aP
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 19778208, 13)
	a = m.M
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	av = Fn8678(m, b+16, 19778194, 7, b+8, 5003)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	z = x | y
	if x != 1 {
		c = z
		goto a
	}
	if y&1 != 0 {
		c = z
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if aw&128 != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19630533, 2)
	a = m.M
	c = aA
	goto a
d:
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + s
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 19778181, 13)
	a = m.M
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = 7
	af = Fn8678(m, b+16, 19778194, t, e+4, 5002)
	a = m.M
	ag = Fn8678(m, af, 19778201, t, b+s, 4711)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	w = u | v
	if u != 1 {
		c = w
		goto a
	}
	if v&1 != 0 {
		c = w
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if ah&128 != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630533, 2)
	a = m.M
	c = al
	goto a
b:
	n = l ^ -2147483648
	goto c
h:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, 19774971, 1)
	a = m.M
	c = Z
	goto a
l:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19774971, 1)
	a = m.M
	c = ap
	goto a
k:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19774971, 1)
	a = m.M
	c = aE
	goto a
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, 19774971, 1)
	a = m.M
	c = aT
	goto a
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if a0&128 != 0 {
		goto m
	}
	j = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E & j
	if F != 0 {
		goto n
	}
	G = 19630303
o:
	if F != 0 {
		goto p
	}
	H = 3
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, G, H)
	a = m.M
	if a4 != 0 {
		c = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a5, 20110390, 4)
	a = m.M
	if a8 != 0 {
		c = j
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, 19776222, 2)
	a = m.M
	if bc != 0 {
		c = j
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = Fn9162(m, bd, be, bf, bg)
	a = m.M
	if bh != 0 {
		c = j
		goto a
	}
r:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bs&128 != 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, 19630533, 2)
	a = m.M
	c = bw
	goto a
m:
	I = 1
	if E&I != 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, 19630306, 3)
	a = m.M
	if bl != 0 {
		c = I
		goto a
	}
t:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(k)
	bB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	bm = Fn9216(m, b+16, 20110390, 4)
	a = m.M
	if bm != 0 {
		c = k
		goto a
	}
	bn = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if bn != 0 {
		c = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = Fn9162(m, bo, bp, b+16, 19630584)
	a = m.M
	if bq != 0 {
		c = k
		goto a
	}
	br = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if br == 0 {
		goto r
	}
	c = 1
	goto a
n:
	G = 19774836
	goto o
p:
	H = 2
	goto q
s:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, bx, 19774971, 1)
	a = m.M
	c = bA
	goto a
}
func Fn12047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, b, d, z, A, h, e, H, ak, al, am, an, ao, bn, bo, o int32
	var I, ap, bp, aq, J, ar, bq, br, bs, bt, bu, as, bv, bw, bx, t int32
	var at, au, av, K, g, u, aw, c, ax, by, ay, az, aA, L, bz, aB int32
	var aC, bA, bB, i, N, O, aD, aE, v, P, aF, aG, w, Q, aH, bC int32
	var R, S, aI, aJ, x, T, aK, U, y, V, aL, j, aM, aN, aO, aP int32
	var bD, aQ, B, W, aR, aS, bE, X, aT, bF, aU, aV, bG, bH, bI, p int32
	var Y, aW, bJ, aX, Z, bK, bL, bM, bN, bO, aY, C, bP, bQ, bR, aZ int32
	var a0, bS, aa, a1, a2, q, a3, bT, bU, a4, r, s, a5, bV, bW, ab int32
	var a6, a7, bX, bY, bZ, k, b0, l, b1, n, b2, f, a8 int32
	var a9, D, ba, bb, ac, ad, b3, b4, b5, b6, E, bc, bd, ae, af, b7 int64
	var b8, b9, ca, F, be, bf, ag, ah, cb, cc, cd, ce, G, bg, bh, ai int64
	var aj, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, bi, bj int64
	var bk, bl int64
	bm = m.G0
	b = bm - 96
	m.G0 = b
	d = l1 + 436
	z = l1 + 484
	A = l2
	h = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if 2147483646 < uint32(e) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+764))
	if uint32(ak) < uint32(e) {
		goto q
	}
	al = e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+764)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	if uint32(e) < uint32(am) {
		goto s
	}
	an = e
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if h != ao {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	if h != bn {
		goto d
	}
	bo = m.G0
	o = bo - 16
	m.G0 = o
	I = 4
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = ap << 1
	if uint32(I) < uint32(aq) {
		goto v
	}
	J = I
w:
	ar = 4
	Fn11529(m, o+I, ap, bp, J, ar, ar)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bq != 1 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	if e == 0 {
		q = au
		goto f
	}
	av = 0
	K = H
	g = au
	u = av
	aw = av
z:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aw&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(ax) <= uint32(g) {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	ay = *(*int32)(unsafe.Add(a, uint32(by+g*20)+8))
	az = 0
	aA = base.B2i32(ay != az)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	if ay == az {
		N = aA
		O = L
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if bz&255 == 1 {
		goto b
	}
	N = aA
	O = L
g:
	if c == 0 {
		goto C
	}
	aD = b + 48
	D = 1
	ba = 0
	aE = c + -1
	v = aE & 127
	if v&64 == 0 {
		goto D
	}
	ac = 0
	ad = D << (uint(base.I64_extend_i32_u(v+-64)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(aD))) = ac
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = ad
	P = l1 + int32(uint32(aE&128)>>3)
	b3 = *(*int64)(unsafe.Add(a, uint32(P)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(P))) = b3 | b4
	aF = P + 8
	b5 = *(*int64)(unsafe.Add(a, uint32(aF)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aF))) = b5 | b6
C:
	aG = b + 32
	E = 1
	bc = 0
	w = c & 127
	if w&64 == 0 {
		goto E
	}
	ae = 0
	af = E << (uint(base.I64_extend_i32_u(w+-64)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aG))) = ae
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = af
	Q = l1 + int32(uint32(c)>>3)&16
	b7 = *(*int64)(unsafe.Add(a, uint32(Q)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(Q))) = b7 | b8
	aH = Q + 8
	b9 = *(*int64)(unsafe.Add(a, uint32(aH)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aH))) = b9 | ca
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	if bC == 0 {
		goto F
	}
	if 25 < uint32((c+-65)&255) {
		goto G
	}
	S = c | 32
H:
	aI = b + 16
	F = 1
	be = 0
	aJ = S + -1
	x = aJ & 127
	if x&64 == 0 {
		goto I
	}
	ag = 0
	ah = F << (uint(base.I64_extend_i32_u(x+-64)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(aI))) = ag
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ah
	T = l1 + int32(uint32(aJ&128)>>3)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = cb | cc
	aK = T + 8
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ce = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = cd | ce
	U = S
J:
	G = 1
	bg = 0
	y = U & 127
	if y&64 == 0 {
		goto K
	}
	ai = 0
	aj = G << (uint(base.I64_extend_i32_u(y+-64)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	V = l1 + int32(uint32(U)>>3)&16
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	cg = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V))) = cf | cg
	aL = V + 8
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = ch | ci
F:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(j) <= uint32(g) {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aN = aM + g*20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO != 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aP == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	B = aP
N:
	if uint32(aQ) <= uint32(B) {
		goto O
	}
	W = bD + B*9
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if uint32(c) <= uint32(aR) {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(W)+5))
	if aS != 0 {
		B = aS
		goto N
	}
c:
	if 2147483646 < uint32(u) {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	if j != bH {
		aY = aM
		goto l
	}
	bI = m.G0
	p = bI - 16
	m.G0 = p
	Y = 4
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = aW << 1
	if uint32(Y) < uint32(aX) {
		goto R
	}
	Z = Y
S:
	Fn11030(m, p+Y, aW, bJ, Z, 4, 20)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bK != 1 {
		goto T
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bL, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11033(m, l1+32, H, e)
	a = m.M
	goto e
u:
	bx = m.G0
	t = bx - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 68
	at = 19630168
	Fn9160(m, 0, t+8, at, t+12, at, 19767064, 95, 19767112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
q:
	al = ak
	goto r
s:
	an = am
	goto t
d:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(bu+h<<2))) = e
	as = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = as
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+5)))
	if bw != 0 {
		goto U
	}
	goto e
v:
	J = aq
	goto w
x:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bt
	m.G0 = o + 16
	goto d
b:
	a8 = A + 16
	if a8 != l2+l3<<4 {
		A = a8
		h = as
		goto o
	}
	goto y
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(u)
	b2 = m.G0
	f = b2 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(f))) = 19622664
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19622648
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 72
	bl = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bl)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bl)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19622716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b1 = m.G0
	n = b1 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	bk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bk | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bk | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b0 = m.G0
	l = b0 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bj | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bZ = m.G0
	k = bZ - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	bi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bi | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bi | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a3) <= uint32(q) {
		goto W
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+q*20)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = bU
X:
	if uint32(r) <= uint32(s) {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+s<<3)+4))
	if a5 != 0 {
		s = a5
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != bV {
		ab = a4
		goto Z
	}
	Fn11044(m, d+36)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ab = bW
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r + 1
	a6 = ab + r<<3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = h
	if s != 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(a7) <= uint32(q) {
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bX+q*20)+8)) = r
ac:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY == -1 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto a
ad:
	q = aa
	goto f
B:
	bB = m.G0
	i = bB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	a9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a9 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a9 | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19767128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if bA != aB {
		N = aB
		O = aC
		goto g
	}
	goto b
D:
	if v == 0 {
		ac = D
		ad = ba
		goto h
	}
	bb = base.I64_extend_i32_u(v)
	ac = D << (uint(bb) % 64)
	ad = int64(uint64(D)>>(uint(base.I64_extend_i32_u(64-v))%64)) | ba<<(uint(bb)%64)
	goto h
E:
	if w == 0 {
		ae = E
		af = bc
		goto i
	}
	bd = base.I64_extend_i32_u(w)
	ae = E << (uint(bd) % 64)
	af = int64(uint64(E)>>(uint(base.I64_extend_i32_u(64-w))%64)) | bc<<(uint(bd)%64)
	goto i
G:
	if uint32((c+-97)&255) < 26 {
		goto ae
	}
	R = c
af:
	if R != 0 {
		S = R
		goto H
	}
	U = 0
	goto J
ae:
	R = c & 95
	goto af
I:
	if x == 0 {
		ag = F
		ah = be
		goto j
	}
	bf = base.I64_extend_i32_u(x)
	ag = F << (uint(bf) % 64)
	ah = int64(uint64(F)>>(uint(base.I64_extend_i32_u(64-x))%64)) | be<<(uint(bf)%64)
	goto j
K:
	if y == 0 {
		ai = G
		aj = bg
		goto k
	}
	bh = base.I64_extend_i32_u(y)
	ai = G << (uint(bh) % 64)
	aj = int64(uint64(G)>>(uint(base.I64_extend_i32_u(64-y))%64)) | bg<<(uint(bh)%64)
	goto k
m:
	a1 = 1
	a2 = K + a1
	if a2 != H+e {
		K = a2
		g = aa
		u = u + a1
		aw = N
		goto z
	}
	goto ad
n:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 1 {
		aa = aV
		goto m
	}
	goto c
M:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+c))))
	X = aO + bE
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	if uint32(aT) <= uint32(X) {
		goto V
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	aU = bF + X<<2
	goto n
P:
	if c != aR {
		goto c
	}
	aU = W + 1
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+444)) = j + 1
	C = aY + j*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	Fn11119(m, b+72, d, g, c, j)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bP == -1 {
		goto ag
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto a
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aY = bO
	goto l
R:
	Z = aX
	goto S
T:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	m.G0 = p + 16
	goto ah
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+6)))
	if bR != 1 {
		goto ai
	}
	if uint32((c+-65)&255) < 26 {
		goto aj
	}
	if uint32((c+-97)&255) < 26 {
		goto ak
	}
	aZ = c
al:
	a0 = aZ
am:
	Fn11119(m, b+72, d, g, a0, j)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bS != -1 {
		cm = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0))) = co
		goto a
	}
ai:
	aa = j
	goto m
aj:
	a0 = c | 32
	goto am
ak:
	aZ = c & 95
	goto al
Y:
	Fn8611(m, s, r, 19623096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8611(m, q, a3, 19623080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(ab+s<<3)+4)) = r
	goto ac
ab:
	Fn8611(m, q, a7, 19623112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, N, y, h, c, aw, j, A, ax, ay, q, O, P, Q, R, S int32
	var k, r, B, s, T, U, V, W, f, X, Y, az, aA, aB, aC, C int32
	var D, b, e, t, aD, aE, aF, Z, aG, aa, ab, aH, aI, z, u, l int32
	var E, aJ, aK, v, ac, ad, ae, af, ag, n, w, F, x, ah, ai, g int32
	var aj, ak, aL, aM, aN, aO, G, H, i, I, al, am, an, aP, J, ao int32
	var ap, p, K, aq, ar, as, aQ, L, o, aR, at, au, av int32
	_, _, _, _, _, _ = ax, aA, aE, aH, aJ, aM
	d = l0 + l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&1 != 0 {
		b = l0
		e = l1
		goto a
	}
	if N&2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y + l1
	c = l0 - y
	aw = *(*int32)(unsafe.Add(a, _consts[164]))
	if c == aw {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(y) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != A {
		goto m
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ay & base.I32_rotl(int32(-2), int32(uint32(y)>>3))
	b = c
	e = h
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&2 != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[166]))
	if d != aD {
		goto o
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	Z = aF + e
	*(*int32)(unsafe.Add(a, _consts[167])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z | 1
	aG = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == aG {
		aa = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = aa
		*(*int32)(unsafe.Add(a, _consts[164])) = aa
		return
	}
e:
	return
c:
	if q == 0 {
		b = c
		e = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = X << 2
	az = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	if c != az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169]))) = f
	if f != 0 {
		goto f
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = aB & base.I32_rotl(int32(-2), X)
	b = c
	e = h
	goto a
q:
	f = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	b = c
	e = h
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 3
	if V&W != W {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V & -2
	*(*int32)(unsafe.Add(a, _consts[168])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		O = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
		f = j
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == 0 {
		goto r
	}
	R = P
	S = c + 20
s:
	r = R
	s = S
	k = r
	B = s
g:
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if T != 0 {
		r = T
		s = k + 20
		k = r
		B = s
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U != 0 {
		r = U
		s = k + 16
		k = r
		B = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	f = k
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q == 0 {
		goto q
	}
	R = Q
	S = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = f
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == 0 {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = f
	b = c
	e = h
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aC != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
v:
	if f == 0 {
		b = c
		e = h
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	I = i & 248
	al = I + 20543744
	am = *(*int32)(unsafe.Add(a, _consts[165]))
	an = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if am&an != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(am) | int64(an))
	J = al
y:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ab {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = u
	return
d:
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = aj << 2
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169])))
	if d != aL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169]))) = g
	if g != 0 {
		goto i
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = aN & base.I32_rotl(int32(-2), aj)
	goto b
A:
	g = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ab = *(*int32)(unsafe.Add(a, _consts[164]))
	if d == ab {
		aH = 0
		*(*int32)(unsafe.Add(a, _consts[164])) = b
		aI = *(*int32)(unsafe.Add(a, _consts[168]))
		z = aI + e
		*(*int32)(unsafe.Add(a, _consts[168])) = z
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 1
		*(*int32)(unsafe.Add(a, uint32(b+z))) = z
		return
	}
	u = t&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(t) {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != E {
		goto C
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aK & base.I32_rotl(int32(-2), int32(uint32(t)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	g = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	goto b
D:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad == 0 {
		goto E
	}
	af = ad
	ag = d + 20
F:
	w = af
	x = ag
	n = w
	F = x
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		w = ah
		x = n + 20
		n = w
		F = x
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai != 0 {
		w = ai
		x = n + 16
		n = w
		F = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = n
	goto d
E:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		goto A
	}
	af = ae
	ag = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aO != d {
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
		p = 31
		goto J
	}
	ao = base.I32_clz(int32(uint32(i) >> 8))
	ap = 1
	p = int32(uint32(i)>>(uint(38-ao)%32))&ap | ao<<(uint(ap)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	K = p << 2
	aq = *(*int32)(unsafe.Add(a, _consts[170]))
	ar = int32(1) << (uint(p) % 32)
	if aq&ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169]))) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = int32(int64(aq) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + 20544008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	return
x:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	J = aP
	goto y
K:
	if p == 31 {
		goto L
	}
	as = 25 - int32(uint32(p)>>1)
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	L = i << (uint(as) % 32)
	o = aQ
N:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&-8 == i {
		goto O
	}
	at = o + int32(uint32(L)>>29)&4
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au != 0 {
		L = L << 1
		o = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	return
L:
	as = 0
	goto M
O:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	goto e
}
