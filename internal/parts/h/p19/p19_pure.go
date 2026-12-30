//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p18"
	"math"
	"unsafe"
)

func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cS, d, s, cT, E, ac, ad, F, aB, G, H, I, aC, aD, w, cU int32
	var cV, cW, n, cX, cY, cZ, aE, c0, e, c1, J, c2, K, c3, aF, L int32
	var c4, ae, t, aG, aH, aI, aJ, af, aK, aL, aM, ag, aN, aO, c5, x int32
	var aP, c6, c7, aQ, N, c8, c9, da, o, db, dc, dd, aR, de, aS, f int32
	var df, O, dg, P, dh, aT, Q, di, ah, u, aU, aV, aW, aX, ai, aY int32
	var aZ, a0, aj, a1, a2, dj, y, a3, dk, dl, a4, k, c, z, dm, dn int32
	var do, ak, al, dp, a5, a6, a7, a8, a9, ba, dq, dr, bb, bc, ds, dt int32
	var bd, g, du, dv, dw, be, bf, bg, bh, R, dx, h, dy, bi, dz, bj int32
	var dA, dB, dC, dD, dE, am, bk, dF, dG, bl, dH, dI, bm, p, bn, bo int32
	var an, bp, bq, dJ, br, bs, dK, bt, dL, S, v, bu, dM, ao, bv, bw int32
	var dN, dO, dP, dQ, bx, dR, dS, dT, A, by, bz, i, bA, dU, bB, dV int32
	var bC, bD, dW, dX, bE, dY, bF, dZ, d0, d1, ap, d2, bG, d3, bH, T int32
	var bI, bJ, d4, bK, d5, bL, d6, bM, d7, bN, bO, d8, d9, ea, aq, bP int32
	var ar, eb, ec, ed, ee, bQ, bR, ef, as, at, bS, B, eg, eh, bT, ei int32
	var bU, ej, ek, bV, bW, q, U, el, bX, bY, bZ, b0, b1, em, au, av int32
	var b2, en, V, b3, b4, W, b5, b6, C, b7, eo, b8, ep, b9, eq, er int32
	var ca, j, cb, cc, es, et, cd, eu, ce, ev, ew, ex, ey, ez, eA, cf int32
	var cg, aw, ch, l, ci, eB, eC, cj, ck, r, X, eD, cl, cm, cn, co int32
	var cp, eE, ax, ay, cq, eF, Y, cr, cs, Z, ct, cu, D, cv, eG, cw int32
	var eH, cx, eI, cy, cz, cA, cB, eJ, aa, eK, eL, eM, eN, eO, eP, cC int32
	var cD, eQ, cE, eR, cF, cG, eS, eT, cH, eU, cI, eV, cJ, eW, cK, ab int32
	var cL, cM, az, cN, cO, aA, cP, cQ, cR, b int32
	_, _, _, _, _, _, _ = c0, de, dE, dT, ea, er, ez
	cS = m.G0
	d = cS - 64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto K
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ac = l1 + 16
	ad = cT + s
t:
	F = 0
	aB = Fn4625(m, ac, s, l2, F, 19574248, F, 3, F, F, d+8)
	a = m.M
	if aB != 0 {
		G = aB
		H = ad
		goto u
	}
	b = -1
a:
	m.G0 = d + 64
	return b
u:
	if H != 0 {
		goto L
	}
	a4 = 0
M:
	k = 0
	c = a4
	z = 0
v:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dm < 1 {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dn, 16923658)
	a = m.M
	b = -1
	goto a
K:
	E = l1 + 16
	if E == 0 {
		ac = E
		ad = s
		goto t
	}
	if 4 <= uint32(s) {
		ac = E
		ad = s
		goto t
	}
	G = E
	H = s
	goto u
L:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if I == 0 {
		aD = H
		goto O
	}
	aC = H + -1
	if aC == 0 {
		a4 = I
		goto M
	}
	aD = aC
O:
	w = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if w != 0 {
		goto P
	}
	aQ = 0
Q:
	N = *(*int32)(unsafe.Add(a, uint32(G+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&16 != 0 {
		goto R
	}
	da = m.G0
	o = da - 16
	m.G0 = o
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	if N != 19619644 {
		goto S
	}
	aR = 16896318
T:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(o))) = 16780998
	de = Fn4454(m, db, 16823403, o)
	a = m.M
	m.G0 = o + 16
	b = -1
	goto a
P:
	cU = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+87))))
	if cV&16 != 0 {
		goto U
	}
	cW = m.G0
	n = cW - 16
	m.G0 = n
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	if w != 19619644 {
		goto V
	}
	aE = 16896318
W:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(n))) = 16780998
	c0 = Fn4454(m, cX, 16823403, n)
	a = m.M
	m.G0 = n + 16
	b = -1
	goto a
U:
	e = Fn3380(m, w, d+20)
	a = m.M
	if e == 0 {
		goto X
	}
	if e&3 == 0 {
		t = e
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c1 != 0 {
		goto Y
	}
	aP = e - e
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aP == c6 {
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c7, 16842662)
	a = m.M
X:
	b = -1
	goto a
V:
	cY = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	aE = cZ
	goto W
aa:
	if uint32(aD) <= 1 {
		k = e
		c = I
		z = 0
		goto v
	}
	aQ = e
	goto Q
c:
	aP = x - e
	goto Z
b:
	aG = t + -5
	aH = t + -4
ab:
	aI = 4
	aJ = aG + aI
	af = aH + aI
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	aL = -2139062144
	if (16843008-aK|aK)&aL == aL {
		aG = aJ
		aH = af
		goto ab
	}
	aM = aJ
	ag = af
ac:
	aN = 1
	aO = aM + aN
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c5 != 0 {
		aM = aO
		ag = ag + aN
		goto ac
	}
	x = aO
	goto c
Y:
	J = e + 1
	if J&3 == 0 {
		t = J
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c2 == 0 {
		x = J
		goto c
	}
	K = e + 2
	if K&3 == 0 {
		t = K
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c3 == 0 {
		x = K
		goto c
	}
	aF = 3
	L = e + aF
	if L&aF == 0 {
		t = L
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c4 == 0 {
		x = L
		goto c
	}
	ae = e + 4
	if ae&3 != 0 {
		x = ae
		goto c
	}
	t = ae
	goto b
R:
	aS = -1
	f = Fn3380(m, N, d+4)
	a = m.M
	if f == 0 {
		b = aS
		goto a
	}
	if f&3 == 0 {
		u = f
		goto d
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if df != 0 {
		goto ad
	}
	a3 = f - f
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 == dk {
		k = aQ
		c = I
		z = f
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dl, 16842662)
	a = m.M
	b = aS
	goto a
S:
	dc = *(*int32)(unsafe.Add(a, uint32(N+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+12)))
	aR = dd
	goto T
e:
	a3 = y - f
	goto ae
d:
	aU = u + -5
	aV = u + -4
af:
	aW = 4
	aX = aU + aW
	ai = aV + aW
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	aZ = -2139062144
	if (16843008-aY|aY)&aZ == aZ {
		aU = aX
		aV = ai
		goto af
	}
	a0 = aX
	aj = ai
ag:
	a1 = 1
	a2 = a0 + a1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dj != 0 {
		a0 = a2
		aj = aj + a1
		goto ag
	}
	y = a2
	goto e
ad:
	O = f + 1
	if O&3 == 0 {
		u = O
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dg == 0 {
		y = O
		goto e
	}
	P = f + 2
	if P&3 == 0 {
		u = P
		goto d
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dh == 0 {
		y = P
		goto e
	}
	aT = 3
	Q = f + aT
	if Q&aT == 0 {
		u = Q
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if di == 0 {
		y = Q
		goto e
	}
	ah = f + 4
	if ah&3 != 0 {
		y = ah
		goto e
	}
	u = ah
	goto d
N:
	do = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if do == 0 {
		goto ah
	}
	ak = l0 + 28
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dp = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a6
	if a6 != 0 {
		goto w
	}
	Fn2323(m, al)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = 16
	a9 = a7 + a8
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a9
	*(*int32)(unsafe.Add(a, uint32(l0+a8))) = a9
	ba = 8
	dq = *(*int32)(unsafe.Add(a, uint32(a7+ba)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = dq
	*(*int32)(unsafe.Add(a, uint32(l0+ba))) = 0
ah:
	if c != 0 {
		goto ai
	}
	if k|z != 0 {
		goto aj
	}
	b = 0
	goto a
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if ds&16 == 0 {
		goto ak
	}
	if k != 0 {
		goto al
	}
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dt, 16880698)
	a = m.M
	b = -1
	goto a
aj:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto am
	}
	bb = 16788860
an:
	Fn4467(m, dr, bb)
	a = m.M
	b = -1
	goto a
am:
	bb = 16788893
	goto an
ak:
	if k|z == 0 {
		goto ao
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto ap
	}
	br = 16788860
aq:
	Fn4467(m, dJ, br)
	a = m.M
	b = -1
	goto a
al:
	bd = -1
	g = Fn3357(m, c, k, z)
	a = m.M
	if g == 0 {
		b = bd
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if du != 1 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if dv != 19575216 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dw == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = g
		be = 16
		bf = g + be
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = bf
		*(*int32)(unsafe.Add(a, uint32(l0+be))) = bf
		bg = 8
		bh = *(*int32)(unsafe.Add(a, uint32(g+bg)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = bh
		*(*int32)(unsafe.Add(a, uint32(l0+bg))) = bh
		b = 0
		goto a
	}
x:
	R = 0
	dx = m.G0
	h = dx - 64
	m.G0 = h
	dy = Fn524(m, g, h+20, R)
	a = m.M
	if dy == R {
		goto ar
	}
	bi = 4
	dz = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	bj = 12
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bj)))
	dB = *(*int32)(unsafe.Add(a, uint32(g+bi)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dA
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = Fn4454(m, dD, 16831523, h)
	a = m.M
	p = R
h:
	m.G0 = h + 64
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	if p == 0 {
		b = bd
		goto a
	}
	an = 0
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		b = an
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		b = an
		goto a
	}
	Fn2323(m, p)
	a = m.M
	b = an
	goto a
ar:
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if !(am <= 2147483630-bk) {
		Fn519(m, h+20)
		a = m.M
		dF = Fn4493(m)
		a = m.M
		p = dF
		goto h
	}
	dG = Fn674(m, l0, bk+am)
	a = m.M
	if !(-1 < dG) {
		Fn519(m, h+20)
		a = m.M
		p = R
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bl == 0 {
		goto as
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	base.MemoryCopy(m, dH+am, dI, bl)
as:
	Fn519(m, h+20)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm + 1
at:
	p = l0
	goto h
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(bc+48)))
	if bs == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bs+132)))
	if dK == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	dL = m.G0
	S = dL - 16
	m.G0 = S
	v = Fn509(m, c)
	a = m.M
	if v != 0 {
		goto au
	}
	i = -1
j:
	m.G0 = S + 16
	if i != -1 {
		goto av
	}
	bA = 0
	dU = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = *(*int32)(unsafe.Add(a, uint32(dU+88)))
	if bB == bA {
		bC = bA
		goto aw
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = dV
aw:
	if bC == 0 {
		goto z
	}
	bD = 0
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = *(*int32)(unsafe.Add(a, uint32(dX+88)))
	if bE == bD {
		bF = bD
		goto ax
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dY
ax:
	dZ = Fn4470(m, bF, dW)
	a = m.M
	if dZ != 0 {
		goto ay
	}
	b = -1
	goto a
ap:
	br = 16788893
	goto aq
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(d4+80)))
	if bK != 0 {
		goto az
	}
	bL = 0
aA:
	if bL == 0 {
		goto aB
	}
	d6 = Fn524(m, c, d+20, 284)
	a = m.M
	if 0 <= d6 {
		goto aC
	}
	b = -1
	goto a
ay:
	bG = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = d3 + 88
	T = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	if T == bG {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto k
	}
	Fn2323(m, T)
	a = m.M
k:
	goto i
aD:
	if i != 0 {
		goto aE
	}
	b = 0
	goto a
z:
	d0 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d0, 16787689)
	a = m.M
	b = -1
	goto a
av:
	if -1 < i {
		goto aD
	}
	goto z
au:
	bu = Fn1792(m, v)
	a = m.M
	if bu != -1 {
		A = bu
		goto A
	}
	dM = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if bv == dM {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if bw == 0 {
		goto f
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	dP = Fn4470(m, bw, dO)
	a = m.M
	if dP == dN {
		goto f
	}
	Fn4460(m, ao)
	a = m.M
	if bt != 0 {
		goto aF
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dQ&3 == 2 {
		goto aG
	}
	bx = 2147483647
aH:
	A = bx
A:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		i = A
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		i = A
		goto j
	}
	Fn2323(m, v)
	a = m.M
	i = A
	goto j
f:
	A = -1
	goto A
aF:
	dR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	dT = Fn4459(m, ao, bt, 16846570, S)
	a = m.M
	goto f
aG:
	bx = -2147483648
	goto aH
aE:
	d1 = Fn674(m, l0, i)
	a = m.M
	if d1 != 0 {
		b = -1
		goto a
	}
	ap = 0
	if i == ap {
		b = ap
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryFill(m, d2, int32(0), i)
	b = ap
	goto a
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bP == 19608672 {
		goto aI
	}
	if bP != 19637168 {
		goto l
	}
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eb = Fn674(m, l0, ar)
	a = m.M
	if 0 <= eb {
		goto aJ
	}
	b = -1
	goto a
az:
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = base.B2i32(d5 != 0)
	goto aA
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d7 = Fn674(m, l0, bM)
	a = m.M
	if 0 <= d7 {
		goto aK
	}
	aq = -1
B:
	Fn519(m, d+20)
	a = m.M
	b = aq
	goto a
aK:
	bN = -1
	bO = 20
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+bO)))
	d9 = Fn2171(m, d8, d+bO, bM, 67)
	a = m.M
	if !(d9 <= bN) {
		aq = 0
		goto B
	}
	ea = Fn674(m, l0, 0)
	a = m.M
	aq = bN
	goto B
l:
	j = Fn591(m, c)
	a = m.M
	if j != 0 {
		goto aL
	}
	cb = -1
	cc = 0
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = *(*int32)(unsafe.Add(a, uint32(et+88)))
	if cd == cc {
		ce = cc
		goto aM
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ce = eu
aM:
	ev = Fn4470(m, ce, es)
	a = m.M
	if ev == 0 {
		b = cb
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	ez = Fn4454(m, ey, 16780935, d)
	a = m.M
	b = cb
	goto a
aJ:
	ec = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+87))))
	if ed&2 == 0 {
		goto aN
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bQ = ee
aO:
	bR = 0
	if ar < 1 {
		b = bR
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = bQ
	at = ef
	bS = ar
aP:
	B = *(*int32)(unsafe.Add(a, uint32(as)))
	eg = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eg == 19610276 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eh == 0 {
		goto l
	}
	bT = 0
	ei = Fn674(m, l0, bT)
	a = m.M
	if bT <= ei {
		goto l
	}
	b = -1
	goto a
aN:
	bQ = c + 16
	goto aO
aQ:
	bU = d + 20
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	if B != 0 {
		goto aR
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	C = -1
C:
	if C != -1 {
		goto aS
	}
	b7 = 0
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = *(*int32)(unsafe.Add(a, uint32(eo+88)))
	if b8 == b7 {
		b9 = b7
		goto aT
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	b9 = ep
aT:
	if b9 == 0 {
		goto D
	}
aU:
	er = Fn674(m, l0, 0)
	a = m.M
	b = -1
	goto a
aV:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(C)
	ca = bS + -1
	if ca != 0 {
		as = as + 4
		at = at + 1
		bS = ca
		goto aP
	}
	b = bR
	goto a
D:
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eq, 17018645)
	a = m.M
	goto aU
aS:
	if uint32(C) < 256 {
		goto aV
	}
	goto D
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+84)))
	bV = ek & 16777216
	if bV != 0 {
		q = B
		goto E
	}
	bW = Fn509(m, B)
	a = m.M
	if bW != 0 {
		q = bW
		goto E
	}
	C = -1
	goto C
E:
	U = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 15 < uint32(U) {
		goto aW
	}
	el = *(*int32)(unsafe.Add(a, uint32(q+12)))
	W = el * (1 - U&3)
m:
	if bV != 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	C = W
	goto C
aW:
	bX = 3
	bY = int32(uint32(U) >> (uint(bX) % 32))
	bZ = U & bX
	b0 = 1 - bZ
	b1 = bY<<2 + q
	em = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	au = em
	av = b1 + 4
	b2 = bY + -1
aX:
	if 4 <= uint32(au) {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(av)))
	V = en | au<<30
	b3 = b2 + -1
	if 0 < b3 {
		au = V
		av = av + -4
		b2 = b3
		goto aX
	}
	if V < 0 {
		goto aY
	}
	W = V * b0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(bU))) = b0
	W = -1
	goto m
aY:
	if uint32(bZ) < 2 {
		goto o
	}
	b4 = -2147483648
	if V == b4 {
		W = b4
		goto m
	}
	goto o
aL:
	eA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(eA+112)))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cg == 0 {
		goto aZ
	}
	aw = l0 + 8
	ch = l0 + 20
	l = cg
a0:
	ci = d + 20
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	if l != 0 {
		goto a1
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	D = -1
F:
	if D != -1 {
		goto a2
	}
	cv = 0
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = *(*int32)(unsafe.Add(a, uint32(eG+88)))
	if cw == cv {
		cx = cv
		goto a3
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	cx = eH
a3:
	if cx != 0 {
		goto a4
	}
a5:
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eI, 17018645)
	a = m.M
a4:
	cy = -1
	cz = 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto G
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto G
	}
	Fn2323(m, l)
	a = m.M
G:
	if cz != 0 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	aa = eJ + 1
	eK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eK <= aa {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aa
	eL = *(*int32)(unsafe.Add(a, uint32(ch)))
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(eL+aa))) = uint8(eM)
H:
	eO = *(*int32)(unsafe.Add(a, uint32(ch)))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*uint8)(unsafe.Add(a, uint32(eO+eP+-1))) = uint8(cy)
	cC = m.T0[cf].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cC != 0 {
		l = cC
		goto a0
	}
aZ:
	cD = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = *(*int32)(unsafe.Add(a, uint32(eQ+88)))
	if cE == cD {
		cF = cD
		goto a8
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	cF = eR
a8:
	if cF == 0 {
		goto g
	}
	cG = 0
	eS = *(*int32)(unsafe.Add(a, _consts[6]))
	eT = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = *(*int32)(unsafe.Add(a, uint32(eT+88)))
	if cH == cG {
		cI = cG
		goto a9
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	cI = eU
a9:
	eV = Fn4470(m, cI, eS)
	a = m.M
	if eV == 0 {
		goto p
	}
	cJ = 0
	eW = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = eW + 88
	ab = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ
	if ab == cJ {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto g
	}
	Fn2323(m, ab)
	a = m.M
g:
	az = 0
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		b = az
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO == 0 {
		cR = az
		goto I
	}
	b = az
	goto a
I:
	Fn2323(m, j)
	a = m.M
	b = cR
	goto a
p:
	aA = -1
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		b = aA
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		b = aA
		goto a
	}
	cR = aA
	goto I
a2:
	if 256 <= uint32(D) {
		goto a5
	}
	cy = D
	cz = 0
	goto a6
a1:
	eB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+84)))
	cj = eC & 16777216
	if cj != 0 {
		r = l
		goto J
	}
	ck = Fn509(m, l)
	a = m.M
	if ck != 0 {
		r = ck
		goto J
	}
	D = -1
	goto F
J:
	X = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 15 < uint32(X) {
		goto ba
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Z = eD * (1 - X&3)
q:
	if cj != 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto r
	}
	Fn2323(m, r)
	a = m.M
r:
	D = Z
	goto F
ba:
	cl = 3
	cm = int32(uint32(X) >> (uint(cl) % 32))
	cn = X & cl
	co = 1 - cn
	cp = cm<<2 + r
	eE = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	ax = eE
	ay = cp + 4
	cq = cm + -1
bb:
	if 4 <= uint32(ax) {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	Y = eF | ax<<30
	cr = cq + -1
	if 0 < cr {
		ax = Y
		ay = ay + -4
		cq = cr
		goto bb
	}
	if Y < 0 {
		goto bc
	}
	Z = Y * co
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(ci))) = co
	Z = -1
	goto q
bc:
	if uint32(cn) < 2 {
		goto s
	}
	cs = -2147483648
	if Y == cs {
		Z = cs
		goto q
	}
	goto s
a7:
	eN = Fn674(m, l0, aa)
	a = m.M
	if eN < 0 {
		goto p
	}
	goto H
	goto H
}
func Fn983(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b2, c, aD, J, b3, l, aE, aF, b4, b5, b6, aG, b7, aH, b8 int32
	var aI, aJ, K, b9, n, aK, aL, ca, cb, cc, aM, aN, cd, ce, p, h int32
	var aO, cf, aP, aQ, o, cg, ch, aR, aS, ci, j, L, aT, aU, aV, N int32
	var aW, O, aX, aY, cj, i, P, Q, aZ, ck, a0, R, cl, a1, a2, a3 int32
	var S, T, a4, a5, q, a6, a7, r, s, a8, t, U, cm, V, a9, W int32
	var X, Y, Z, aa, ba, bb, bc, u, cn, bd, be, co, bf, bg, ab, bh int32
	var ac, bi, bj, bk, ad, d, g, cp, cq, b, bl, bm, cr, cs, ct, v int32
	var ae, cu, af, ag, w, bn, x, y, z, bo, A, B, C, bp, bq, br int32
	var bs, bt, cv, k, ah, bu, ai, aj, bv, ak, al, bw, am, cw, cx, cy int32
	var cz, cA, cB, bx, cC, cD, an, by, ao, bz, ap, bA, aq, bB, ar, bC int32
	var cE, bD, bE, as, bF, cF, bG, at, D, bH, bI, bJ, E, F, au, cG int32
	var cH, bK, av, cI, cJ, aw, cK, G, cL, bL, cM, cN, cO, bM, bN, bO int32
	var bP, bQ, H, ax, ay, bR, bS, cP, I, bT, bU, cQ, bV, bW, az, aA int32
	var cR, cS, cT, bX, aB, bY, bZ, b0, cU, cV, e, f int32
	var cW, b1 int64
	_, _ = ch, cs
	aC = 0
	b2 = m.G0
	c = b2 - 16
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	J = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if J+-1 < aC {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	l = J<<2 + aD + 12
	aE = J
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if b4 != 19646544 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = Fn3312(m, b3, b5, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	aG = aE + -1
	if 0 < aG {
		l = l + -4
		aE = aG
		goto q
	}
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aH = 0
	b8 = Fn984(m, b7, aH)
	a = m.M
	if b8 < aH {
		e = c
		f = aC
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	K = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if K+-1 < aI {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	n = K<<2 + aJ + 12
	aK = K
s:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if ca != 19646544 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = Fn3312(m, b9, cb, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	aM = aK + -1
	if 0 < aM {
		n = n + -4
		aK = aM
		goto s
	}
r:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	if aN != 0 {
		goto t
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return f
b:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cV, 16787248)
	a = m.M
	e = c
	f = cU
	goto a
i:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	b = Fn2329(m, 19578504, int32(uint32(cq)>>1))
	a = m.M
	if b != 0 {
		goto u
	}
	if g == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	cs = Fn1228(m, cr)
	a = m.M
	e = d
	f = 0
	goto a
v:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[9])))
	if ce != 0 {
		d = c
		g = aI
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn2589(m, 49)
	a = m.M
	if h == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aO {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aO + 1
x:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 32
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(h+48))) = uint8(cf)
	aQ = h
y:
	o = aQ
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o != 0 {
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = Fn1228(m, cg)
	a = m.M
	e = c
	f = 0
	goto a
t:
	cd = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	goto v
w:
	aP = Fn4493(m)
	a = m.M
	if aP != 0 {
		aQ = aP
		goto y
	}
	o = 0
	goto z
A:
	aR = o + 16
	aS = p + 8
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ci < 1 {
		bf = o
		bg = aR
		goto j
	}
	j = 0
	L = aR
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = L - aT
	aV = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if aU < aV {
		i = L
		goto C
	}
	N = c + 12
	aW = Fn816(m, N, aV<<1)
	a = m.M
	if -1 < aW {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto d
	}
	Fn2323(m, O)
	a = m.M
d:
	if aW < 0 {
		bk = c
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = cj + (aU + -16) + 16
C:
	P = p + 16 + j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aZ = 120
	if Q&aZ != aZ {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Q)
	Z = i + 1
E:
	aa = *(*int32)(unsafe.Add(a, uint32(aS)))
	ba = j + 1
	if ba < aa {
		goto F
	}
	bb = ba
G:
	bc = bb + -1
	if j == bc {
		goto e
	}
	u = j
H:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(p+17+u))))
	if cn <= -1 {
		goto I
	}
	bd = u + 1
	if bc == bd {
		goto e
	}
	u = bd
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		goto K
	}
	e = c
	f = 0
	goto a
k:
	e = bk
	f = 0
	goto a
j:
	ab = c + 12
	bh = Fn816(m, ab, bg-bf+-16)
	a = m.M
	if -1 < bh {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj
	if bj != 0 {
		goto f
	}
	Fn2323(m, ac)
	a = m.M
f:
	if bh == 0 {
		goto J
	}
	bk = c
	goto k
L:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = co
	bg = Z
	goto j
D:
	ck = Q&7 | 232
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ck)
	a0 = 1
	R = i + a0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch int32(uint32(cl)>>3)&15 + -11 {
	case 0:
		r = a0
		goto g
	case 1:
		goto M
	case 2, 3:
		goto N
	default:
	}
	r = 0
g:
	s = r << 1
O:
	a8 = 1
	if 64 <= uint32(s) {
		goto P
	}
	W = s
	X = R
	Y = a8
l:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
	Z = R + Y
	goto E
M:
	r = 2
	goto g
N:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	a2 = a1 & 63
	if a1&64 == 0 {
		q = a2
		goto Q
	}
	a3 = a2
	S = 6
	T = p + 18 + j
R:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a5 = int32(int64(a4&63<<(uint(S)%32)) | int64(a3))
	if a4&64 != 0 {
		a3 = a5
		S = S + 6
		T = T + 1
		goto R
	}
	q = a5
Q:
	a6 = 1
	a7 = int32(uint32(q) >> (uint(a6) % 32))
	if q&a6 == 0 {
		r = a7
		goto g
	}
	if a7 != 0 {
		s = q
		goto O
	}
	W = 0
	X = R
	Y = 1
	goto l
P:
	t = s
	U = a8
S:
	cm = t&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(i+U))) = uint8(cm)
	V = U + 1
	a9 = int32(uint32(t) >> 6)
	if 4095 < uint32(t) {
		t = a9
		U = V
		goto S
	}
	W = a9
	X = i + V
	Y = V
	goto l
e:
	goto L
F:
	bb = aa
	goto G
I:
	be = u + 1
	if be < aa {
		j = be
		L = Z
		goto B
	}
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = ad
	d = c
	g = ad
	goto i
u:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	v = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	if 1 <= v {
		goto T
	}
	ae = 0
	bq = ae
	br = ae
	bs = ae
U:
	bt = l0 + 56
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cv != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
V:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
W:
	ai = b + 80
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
X:
	ak = b + 84
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bw + 1
Y:
	am = b + 88
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	cx = Fn3312(m, k, cw, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	cz = Fn3312(m, k, cy, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	cB = Fn3312(m, k, cA, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	bx = 24
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b+bx))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = cD
	an = *(*int32)(unsafe.Add(a, uint32(l0+bx)))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = ar
	cE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = cE
	cW = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = cW
	bD = l0 + 56
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bE
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bF {
		bG = bE
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bF + 1
	cF = *(*int32)(unsafe.Add(a, uint32(bD)))
	bG = cF
ae:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = br
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = as
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bs
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bq
	*(*int32)(unsafe.Add(a, uint32(b+52))) = v + bG + 10
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = at
	if at == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))) = at + 1
af:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b+96))) = b1
	*(*int64)(unsafe.Add(a, uint32(b+104))) = b1
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = D
	*(*int32)(unsafe.Add(a, uint32(b+124))) = D
	bH = b + 128
	bI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	if bJ == D {
		goto ag
	}
	base.MemoryCopy(m, bH, bI+16, bJ)
ag:
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E < 1 {
		av = D
		goto m
	}
	F = b + 129
	au = 0
ah:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(F+-1))))
	if cG != 128 {
		goto ai
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cH&7 != 4 {
		av = au
		goto m
	}
ai:
	bK = au + 1
	if E != bK {
		F = F + 2
		au = bK
		goto ah
	}
	av = E
m:
	*(*int32)(unsafe.Add(a, uint32(b+120))) = av
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))))
	cJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cI != 0 {
		goto aj
	}
	aw = 7
	bM = aw
	bN = aw
	bO = aw
ak:
	bP = E + -1
	if bP < 1 {
		goto al
	}
	if cJ&384 != 0 {
		goto am
	}
	bQ = 3
an:
	H = 0
ao:
	ax = bH + H<<1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[13]))))
	if ay != 70 {
		goto n
	}
	bS = ax + 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if cP&255 == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(bQ)
n:
	if bR == 0 {
		bT = H
		goto ap
	}
	switch ay + -74 {
	case 0:
		I = bO
		goto h
	default:
	case 25, 26, 27, 28:
		goto aq
	case 54:
		goto ar
	}
	I = bN
h:
	*(*uint16)(unsafe.Add(a, uint32(ax+2))) = uint16(I)
	bT = H + bR
ap:
	bU = bT + 1
	if bU < bP {
		H = bU
		goto ao
	}
al:
	cQ = 0
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[14]))))
	if bW == cQ {
		goto as
	}
	az = bW
	aA = bV + 5724
at:
	if az&1 == 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	if !(-1 < cS) {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(d))) = 16970139
		cT = m.G0
		bX = 16
		aB = cT - bX
		m.G0 = aB
		*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
		Fn4472(m, 16960295, d, 0)
		a = m.M
		m.G0 = aB + bX
	}
au:
	bY = int32(uint32(az)>>1) & 127
	if bY != 0 {
		az = bY
		aA = aA + 4
		goto at
	}
as:
	if g == 0 {
		e = d
		f = b
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		e = d
		f = b
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		e = d
		f = b
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = d
	f = b
	goto a
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	af = 0
	ag = cu + 16
	w = af
	bn = v
	x = af
	y = af
av:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if z&32 == 0 {
		goto aw
	}
	bo = 1
	A = int32(uint32(z)>>6)&bo + w
	B = x + bo
	C = y
o:
	bp = bn + -1
	if bp != 0 {
		ag = ag + 1
		w = A
		bn = bp
		x = B
		y = C
		goto av
	}
	bq = A
	br = B
	bs = C
	goto U
aw:
	if z&64 != 0 {
		A = w + 1
		B = x
		C = y
		goto o
	}
	A = w
	B = x
	C = y + int32(uint32(z)>>7)
	goto o
aj:
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[15]))))
	bL = 3
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[16]))))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[17]))))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[18]))))
	bM = cL<<(uint(bL)%32) | cM
	bN = 9
	bO = cN<<(uint(bL)%32) | cO
	goto ak
am:
	bQ = 2
	goto an
aq:
	I = 21845
	goto h
ar:
	I = bM
	goto h
}
func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, cN, aA, k, cO, s, L, t, cP, u, aB, aC, aD, cQ, l, aE int32
	var B, cR, aF, cS, N, aG, aH, aI, g, aJ, c, aK, aL, i, O, aM int32
	var aN, aO, aP, P, aQ, aR, cT, cU, aS, aT, aU, p, d, aV, v, C int32
	var Q, cV, cW, aW, aX, cX, cY, cZ, c0, aY, c1, c2, R, c3, c4, c5 int32
	var S, aZ, c6, a0, a1, a2, T, a3, a4, a5, w, a6, x, D, U, c7 int32
	var c8, a7, a8, c9, da, db, dc, a9, dd, de, V, df, dg, dh, W, ba int32
	var di, bb, E, X, bc, bd, be, bf, bg, q, bh, n, dj, f, Y, j int32
	var bi, bj, Z, bk, bl, bm, bn, bo, bp, bq, aa, ab, br, bs, bt, dk int32
	var bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, e, ac, bO, ad, dl, bP, F, ae, bQ, bR, bS int32
	var bT, af, bU, bV, G, bW, dm, ag, bX, dn, bY, ah, bZ, b0, b1, b2 int32
	var ai, b3, b4, H, b5, b6, b7, aj, b8, b9, ca, cb, cc, ak, cd, ce int32
	var cf, cg, I, ch, ci, cj, y int32
	var ck, o, b, cl, do, al, am, cm, cn, co, cp, an, cq, cr, cs, ct int64
	var J, cu, cv, ao, ap, cw, cx, cy, cz, cA, aq, cB, cC, ar, cD, as int64
	var at, au, K, cE, av, cF, aw, cG, ax, cH, ay, z, cI, dp, r, cJ int64
	var cK, cL, az, cM int64
	_, _ = cP, cU
	A = 0
	cN = m.G0
	aA = 16
	k = cN - aA
	m.G0 = k
	cO = m.G0
	s = cO - aA
	m.G0 = s
	L = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if L != 0 {
		goto m
	}
	t = Fn2579(m, 16)
	a = m.M
	if t == 0 {
		goto n
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(t))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = t
	aC = t
o:
	aD = l0 + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = Fn770(m, l0+128, cQ<<1)
	a = m.M
	if l != 0 {
		goto p
	}
	g = 0
b:
	m.G0 = s + 16
	if g == 0 {
		y = A
		goto c
	}
	aJ = l1 + 1
	if 268435455 < uint32(aJ) {
		goto e
	}
	c = Fn2579(m, aJ<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	aK = 1
	if l1 < aK {
		goto f
	}
	aL = l1 & 7
	if uint32(l1) < 8 {
		aP = aK
		goto q
	}
	i = c
	O = 0
r:
	aM = i + 64
	o = -2
	*(*int64)(unsafe.Add(a, uint32(aM))) = o
	*(*int64)(unsafe.Add(a, uint32(i+56))) = o
	*(*int64)(unsafe.Add(a, uint32(i+48))) = o
	*(*int64)(unsafe.Add(a, uint32(i+40))) = o
	*(*int64)(unsafe.Add(a, uint32(i+32))) = o
	*(*int64)(unsafe.Add(a, uint32(i+24))) = o
	*(*int64)(unsafe.Add(a, uint32(i+16))) = o
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(i+aN))) = o
	aO = O + aN
	if l1&2147483640 != aO {
		i = aM
		O = aO
		goto r
	}
	if aL == 0 {
		goto f
	}
	aP = O + 9
q:
	P = c + aP<<3
	aQ = aL
s:
	*(*int64)(unsafe.Add(a, uint32(P))) = -2
	aR = aQ + -1
	if aR != 0 {
		P = P + 8
		aQ = aR
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
t:
	if l1 < 1 {
		ac = 0
		goto u
	}
	aU = 0
	p = aU
	d = aU
v:
	aV = p << 3
	b = *(*int64)(unsafe.Add(a, uint32(c+aV)))
	v = k + 14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0+p<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(C)
	Q = C & 255
	if 232 < uint32(Q) {
		goto w
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cV)
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if a2 == 67 {
		goto x
	}
	bf = a2
	bg = 0
	q = p
	bh = a1
y:
	n = bf & 255
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))))
	f = q + dj + 1
	if b == -2 {
		e = d
		goto a
	}
	Y = bh & 255
	j = bg | Y
	switch n + -14 {
	case 0:
		goto z
	default:
	case 13:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	case 19, 89, 90:
		e = d
		goto a
	case 43:
		goto D
	case 52:
		goto E
	case 54:
		goto F
	case 56:
		goto G
	case 60, 61:
		goto H
	case 62:
		goto I
	case 65:
		goto J
	case 77:
		goto K
	case 85, 86, 87, 88:
		goto L
	case 91:
		goto M
	case 102:
		goto N
	}
	bt = 2147483647
	if n < 0 {
		h = bt
		goto h
	}
	if 254 < uint32(n) {
		goto O
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))))
	if n != dk {
		h = bt
		goto h
	}
O:
	bu = Fn4144(m, n, j)
	a = m.M
	bv = Fn4145(m, n, j)
	a = m.M
	if bu|bv < 0 {
		goto P
	}
	bw = bv - bu
Q:
	h = bw
h:
	if -1 < h {
		goto R
	}
	bx = (0 - h) & 7
	if bx != 0 {
		goto S
	}
	bC = h
	aq = b
T:
	if 4294967288 < uint32(h) {
		z = aq
		goto d
	}
	bD = bC
	cB = aq
U:
	cC = cB >> 24
	bE = bD + 8
	if bE != 0 {
		bD = bE
		cB = cC
		goto U
	}
	z = cC
d:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = z
	e = d
a:
	if f < l1 {
		p = f
		d = e
		goto v
	}
	ac = e
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = bO + 16
	dl = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	bP = ad + dl
	if uint32(bP) <= uint32(ad) {
		ch = ac
		goto V
	}
	F = ad
	ae = ac
W:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bR = bQ & 63
	if bQ&64 == 0 {
		G = F
		bW = bR
		goto X
	}
	bS = F
	bT = bR
Y:
	af = bS + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bV = bT<<6 | bU&63
	if bU&64 != 0 {
		bS = af
		bT = bV
		goto Y
	}
	G = af
	bW = bV
X:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if dm&64 == 0 {
		bY = G
		goto Z
	}
	ag = G
aa:
	bX = ag + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	if dn&64 != 0 {
		ag = bX
		goto aa
	}
	bY = bX
Z:
	ah = bY + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	b0 = bZ & 63
	if bZ&64 == 0 {
		H = ah
		b5 = b0
		goto ab
	}
	b1 = ah
	b2 = b0
ac:
	ai = b1 + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b4 = b2<<6 | b3&63
	if b3&64 != 0 {
		b1 = ai
		b2 = b4
		goto ac
	}
	H = ai
	b5 = b4
ab:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	b7 = b6 & 63
	if b6&64 == 0 {
		cc = H
		ak = b7
		goto ad
	}
	aj = H
	b8 = b7
ae:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	ca = b8<<6 | b9&63
	cb = aj + 1
	if b9&64 != 0 {
		aj = cb
		b8 = ca
		goto ae
	}
	cc = cb
	ak = ca
ad:
	cd = cc + 2
	cI = *(*int64)(unsafe.Add(a, uint32(c+bW<<3)))
	if cI == -2 {
		I = ae
		goto i
	}
	ce = c + b5<<3
	dp = *(*int64)(unsafe.Add(a, uint32(ce)))
	if dp != -2 {
		I = ae
		goto i
	}
	cf = 1
	cg = ak >> (uint(cf) % 32)
	if cg != 0 {
		goto af
	}
	cK = 5
	cL = 0
ag:
	if ak&cf != 0 {
		goto ah
	}
	az = cL
ai:
	if 1152921504606846975 < uint64(az) {
		goto aj
	}
	cM = az<<3 | 2
ak:
	*(*int64)(unsafe.Add(a, uint32(ce))) = cM
	I = 1
i:
	if uint32(cd) < uint32(bP) {
		F = cd
		ae = I
		goto W
	}
	ch = I
V:
	if ch != 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	y = c
c:
	m.G0 = k + 16
	return y
m:
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	if u == 0 {
		aC = L
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	g = u
	goto b
n:
	cP = Fn4493(m)
	a = m.M
	g = 0
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE < 1 {
		goto al
	}
	B = 0
am:
	Fn4939(m, s+14, l0, B)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	aF = B << 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l+16+aF))) = uint16(cS)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[13]))))
	if N == 0 {
		goto k
	}
	aG = N << 1
	if aG == 0 {
		goto k
	}
	base.MemoryFill(m, l+18+aF, int32(0), aG)
k:
	aH = B + N + 1
	if aH < aE {
		B = aH
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(aC))) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	g = l
	goto b
e:
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	cU = Fn1228(m, cT)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		y = A
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		y = A
		goto c
	}
	Fn2323(m, g)
	a = m.M
	y = A
	goto c
w:
	switch C&255 + -253 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		R = Q
	}
ap:
	if R != 237 {
		S = R
		goto aq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+76)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+p))))
	S = c5
aq:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[20]))))
	if aZ != 0 {
		a0 = aZ
		goto ar
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))))
	a0 = c6
ar:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a0)
	goto g
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aY = *(*int32)(unsafe.Add(a, uint32(c0+68)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+p*c1+1))))
	R = c2
	goto ap
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aW = 8
	aX = *(*int32)(unsafe.Add(a, uint32(cW+int32(uint32(C)>>(uint(aW)%32))<<2+aW)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aX+17))))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cZ)
	goto g
x:
	T = c + 8 + aV
	a3 = 0
	a4 = p
	a5 = a1
as:
	w = k + 12
	a6 = 1
	x = a4 + a6
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x<<(uint(a6)%32)+128))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(D)
	U = D & 255
	if 232 < uint32(U) {
		goto at
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c7)
l:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(T))) = b
	X = 8
	bc = 255
	bd = a3<<(uint(X)%32) | a5&bc
	be = int32(uint32(E) >> (uint(X) % 32))
	if E&bc == 67 {
		T = T + X
		a3 = bd
		a4 = x
		a5 = be
		goto as
	}
	bf = E
	bg = bd << 8
	q = x
	bh = be
	goto y
at:
	switch D&255 + -253 {
	case 0:
		goto au
	case 1:
		goto av
	default:
		V = U
	}
aw:
	if V != 237 {
		W = V
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+76)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+x))))
	W = dh
ax:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[20]))))
	if ba != 0 {
		bb = ba
		goto ay
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[19]))))
	bb = di
ay:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bb)
	goto l
au:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc+68)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a9+x*dd+1))))
	V = de
	goto aw
av:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	a7 = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(c8+int32(uint32(D)>>(uint(a7)%32))<<2+a7)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+17))))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(db)
	goto l
D:
	bs = 3
	if 1152921504606846975 < uint64(b) {
		goto az
	}
	cy = b>>(uint(base.I64_extend_i32_u(j*bs+-3))%64)&7 | b<<3
aA:
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(bs)%32)))) = cy
	e = d
	goto a
N:
	bq = 3
	aa = 7
	ab = j*bq + -3
	br = base.I32_wrap_i64(b)
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(bq)%32)))) = base.I64_extend_i32_u(int32(int64(int32(int64(aa<<(uint(ab)%32))^int64(int32(-1)))&br)|int64(br&aa<<(uint(ab)%32)))&-8 | base.I32_wrap_i64(b>>(uint(base.I64_extend_i32_u(ab))%64))&aa)
	e = d
	goto a
J:
	if Y&1 == 0 {
		cx = b
		goto aB
	}
	ao = -1
	if ao < b {
		goto aC
	}
	ap = ao
aD:
	if 1152921504606846975 < uint64(ap) {
		goto aE
	}
	cw = ap<<3 | 4
aF:
	cx = cw
aB:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cx
	e = d
	goto a
K:
	cs = -1
	ct = 3
	if 1152921504606846975 < uint64(b) {
		goto aG
	}
	J = b<<(uint(ct)%64) | ct
aH:
	if 1152921504606846975 < uint64(J) {
		goto aI
	}
	cu = J<<3 | 4
aJ:
	if Y&1 != 0 {
		goto aK
	}
	cv = J
aL:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cv
	e = d
	goto a
C:
	if 1152921504606846975 < uint64(b) {
		goto aM
	}
	cr = b<<3 | 4
aN:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cr
	e = d
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = b >> 3
	e = d
	goto a
B:
	if 1152921504606846975 < uint64(b) {
		goto aO
	}
	cq = b<<3 | 2
aP:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cq
	e = d
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = b >> 6
	e = d
	goto a
F:
	cp = 3
	if 1152921504606846975 < uint64(b) {
		goto aQ
	}
	an = b<<(uint(cp)%64) | cp
aR:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = an
	bp = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(bp)%32)+q<<(uint(bp)%32)+16))) = an
	e = d
	goto a
z:
	cn = -1
	if cn < b {
		goto aS
	}
	co = cn
aT:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = co
	e = d
	goto a
G:
	al = -1
	if al < b {
		goto aU
	}
	am = al
aV:
	if 1152921504606846975 < uint64(am) {
		goto aW
	}
	cm = am<<3 | 1
aX:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cm
	e = d
	goto a
H:
	bl = f - j
	bm = c + bl<<3
	do = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = b
	if do == -2 {
		goto aY
	}
	bn = d
aZ:
	if bl < q {
		goto a0
	}
	bo = d
a1:
	e = bo
	goto a
I:
	bk = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(bk)%32)+q<<(uint(bk)%32)+8))) = b
	e = d
	goto a
M:
	Z = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(Z)%32)+q<<(uint(Z)%32)+16))) = b
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(Z)%32)))) = b
	e = d
	goto a
L:
	bi = 3
	bj = c + f<<(uint(bi)%32)
	cl = b >> 3
	*(*int64)(unsafe.Add(a, uint32(bj+j<<(uint(bi)%32)))) = cl
	*(*int64)(unsafe.Add(a, uint32(bj))) = cl
	e = d
	goto a
aY:
	bn = 1
	goto aZ
a0:
	bo = bn
	goto a1
aU:
	am = b&-8 | 1
	goto aV
aW:
	cm = al
	goto aX
aS:
	co = b&-8 | 1
	goto aT
aQ:
	an = -1
	goto aR
aO:
	cq = -1
	goto aP
aM:
	cr = -1
	goto aN
aG:
	J = cs
	goto aH
aI:
	cu = cs
	goto aJ
aK:
	cv = cu
	goto aL
aC:
	ap = b&-8 | 3
	goto aD
aE:
	cw = ao
	goto aF
az:
	cy = -1
	goto aA
R:
	if h == 0 {
		z = b
		goto d
	}
	bF = h & 3
	if bF != 0 {
		goto a2
	}
	bL = h
	at = b
a3:
	if uint32(h) < 4 {
		z = at
		goto d
	}
	bM = bL + 4
	au = at
a4:
	K = -1
	cE = 3
	if 1152921504606846975 < uint64(au) {
		goto a5
	}
	av = au<<(uint(cE)%64) | cE
a6:
	cF = 3
	if 1152921504606846975 < uint64(av) {
		goto a7
	}
	aw = av<<(uint(cF)%64) | cF
a8:
	cG = 3
	if 1152921504606846975 < uint64(aw) {
		goto a9
	}
	ax = aw<<(uint(cG)%64) | cG
ba:
	cH = 3
	if 1152921504606846975 < uint64(ax) {
		goto bb
	}
	ay = ax<<(uint(cH)%64) | cH
bc:
	bN = bM + -4
	if 4 < bN {
		bM = bN
		au = ay
		goto a4
	}
	z = ay
	goto d
P:
	bw = 2147483647
	goto Q
S:
	by = h
	bz = bx
	cz = b
bd:
	bA = by + 1
	cA = cz >> 3
	bB = bz + -1
	if bB != 0 {
		by = bA
		bz = bB
		cz = cA
		goto bd
	}
	bC = bA
	aq = cA
	goto T
a2:
	bG = h
	bH = bF
	ar = b
be:
	cD = 3
	if 1152921504606846975 < uint64(ar) {
		goto bf
	}
	as = ar<<(uint(cD)%64) | cD
bg:
	bI = -1
	bJ = bG + bI
	bK = bH + bI
	if bK != 0 {
		bG = bJ
		bH = bK
		ar = as
		goto be
	}
	bL = bJ
	at = as
	goto a3
bf:
	as = -1
	goto bg
a5:
	av = K
	goto a6
a7:
	aw = K
	goto a8
a9:
	ax = K
	goto ba
bb:
	ay = K
	goto bc
af:
	r = cI
bh:
	if int64(7)<<(uint(base.I64_extend_i32_u(cg*3+-3))%64) < r {
		r = r >> 3
		goto bh
	}
	if 1152921504606846975 < uint64(r) {
		goto bi
	}
	cJ = r<<3 | 5
bj:
	cK = cJ
	cL = r
	goto ag
bi:
	cJ = -1
	goto bj
ah:
	az = cK
	goto ai
aj:
	cM = -1
	goto ak
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, s, ap, h, f, cF, cG, cH, cI, t, u, cJ, cK, aq, n, cL int32
	var ar, O, c, b, cM, cN, cO, cP, v, w, cQ, cR, as, o, cS, at int32
	var P, d, au, av, aw, ax, i, cT, x, j, ay, y, z, az, aA, aB int32
	var aC, Q, aD, aE, k, aF, A, B, aG, aH, aI, aJ, R, aK, aL, aM int32
	var aN, cU, cV, aO, S, g, cW, cX, cY, cZ, C, D, c0, c1, aP, p int32
	var c2, aQ, T, e, aR, aS, aT, aU, aV, aW, aX, E, aY, aZ, a0, a1 int32
	var a2, a3, F, a4, a5, c3, q, U, a6, c4, c5, c6, c7, c8, c9, V int32
	var a7, a8, a9, ba, bb, bc, l, W, X, G, bd, be, r, bf, Y, H int32
	var bg, bh, bi, bj, bk, da, bl, bm, bn, bo, db, Z, aa, bp, bq, br int32
	var bs, dc, bt, bu, ab, I, bv, bw, bx, by, bz, dd, bA, bB, de, bC int32
	var bD, bE, df, bF, dg, bG, bH, ac, bI, bJ, bK, bL, dh, di, ad, bM int32
	var bN, bO, bP, bQ, J, bR, bS, K, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, ae, b5, af, b6, b7, ag, L, dj, b8, b9, ca, ah int32
	var cb, cc, ai, N, dk, cd, ce, cf int32
	var aj, cg, dl, ch, ci, dm, cj, ck, cl, cm, dn, ak, cn, do, co, cp int64
	var dp, cq, cr, al, cs, dq, ct, cu, dr, cv, ds, cw, cx, dt, am, du int64
	var cy, cz, dv, cA, dw, cB, an, cC, dx, cD, dy, dz, cE, dA, dB, dC int64
	_, _, _, _, _, _ = cH, cL, cO, cS, cY, c2
	ao = 8
	s = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	h = int32(uint32(ap) >> 3)
	f = h + 1
	if f < 536870909 {
		goto w
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cG, 16845704)
	a = m.M
	c = cF
b:
	if c == 0 {
		goto a
	}
	b = int32(uint32(s) >> 3)
	if b < 536870909 {
		goto x
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cN, 16845704)
	a = m.M
	d = cM
c:
	if d != 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf
	return cf
w:
	cH = base.B2i32(1 < uint32(f))
	if 1 < uint32(f) {
		goto d
	}
	cI = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	if u == cI {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = cK + -1
	Fn2386(m, u)
	a = m.M
	O = u
z:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = f<<3 | base.B2i32(f == 0)
	c = O
	goto b
d:
	if 1 < uint32(f) {
		goto A
	}
	aq = 1
B:
	n = Fn2589(m, aq<<2+12)
	a = m.M
	if n == 0 {
		cL = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = ar + 1
C:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	O = n
	goto z
A:
	aq = f
	goto B
y:
	aw = 12
	ax = l1 + aw
	i = b + -1
	cT = *(*int32)(unsafe.Add(a, uint32(ax+i<<2)))
	x = base.I32_clz(cT) + -2
	j = d + aw
	if b == 0 {
		goto e
	}
	aj = base.I64_extend_i32_u(x)
	if i != 0 {
		goto D
	}
	cm = 0
	aD = 0
E:
	aE = aD << 2
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(ax+aE))))
	*(*int32)(unsafe.Add(a, uint32(j+aE))) = base.I32_wrap_i64(dn<<(uint(aj)%64)|cm) & 1073741823
e:
	k = c + 12
	if h == 0 {
		goto F
	}
	ak = base.I64_extend_i32_u(x)
	if h != 1 {
		goto G
	}
	cs = 0
	aK = 0
H:
	aL = aK << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+aL))))
	ct = dq<<(uint(ak)%64) | cs&4294967295
	*(*int32)(unsafe.Add(a, uint32(k+aL))) = base.I32_wrap_i64(ct) & 1073741823
	cu = int64(uint64(ct) >> 30)
I:
	aM = base.I32_wrap_i64(cu)
	if aM != 0 {
		aO = aM
		goto f
	}
F:
	aN = 2
	cU = *(*int32)(unsafe.Add(a, uint32(k+h<<(uint(aN)%32)+-4)))
	cV = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(aN)%32))))
	if uint32(cV) <= uint32(cU) {
		aO = 0
		goto f
	}
	S = h
J:
	g = S - b
	if g < 536870909 {
		goto K
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cX, 16845704)
	a = m.M
	e = cW
g:
	if e != 0 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	cO = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto i
	}
	cP = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if w == cP {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = cR + -1
	Fn2386(m, w)
	a = m.M
	P = w
M:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = b<<3 | base.B2i32(b == 0)
	d = P
	goto c
i:
	if 1 < uint32(b) {
		goto N
	}
	as = 1
O:
	o = Fn2589(m, as<<2+12)
	a = m.M
	if o == 0 {
		cS = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = at + 1
P:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	P = o
	goto M
N:
	as = b
	goto O
D:
	ay = 16
	y = l1 + ay
	z = d + ay
	cg = 0
	az = 0
Q:
	aA = -4
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(y+aA))))
	ch = 4294967295
	ci = dl<<(uint(aj)%64) | cg&ch
	aB = 1073741823
	*(*int32)(unsafe.Add(a, uint32(z+aA))) = base.I32_wrap_i64(ci) & aB
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	cj = 30
	ck = dm<<(uint(aj)%64) | int64(uint64(ci)>>(uint(cj)%64))&ch
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(ck) & aB
	cl = int64(uint64(ck) >> (uint(cj) % 64))
	aC = 8
	Q = az + 2
	if b&536870910 != Q {
		y = y + aC
		z = z + aC
		cg = cl
		az = Q
		goto Q
	}
	if s&8 == 0 {
		goto e
	}
	cm = cl
	aD = Q
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(k+h<<2))) = aO
	S = f
	goto J
G:
	aF = 16
	A = l0 + aF
	B = c + aF
	cn = 0
	aG = 0
R:
	aH = -4
	do = int64(*(*uint32)(unsafe.Add(a, uint32(A+aH))))
	co = 4294967295
	cp = do<<(uint(ak)%64) | cn&co
	aI = 1073741823
	*(*int32)(unsafe.Add(a, uint32(B+aH))) = base.I32_wrap_i64(cp) & aI
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	cq = 30
	cr = dp<<(uint(ak)%64) | int64(uint64(cp)>>(uint(cq)%64))&co
	*(*int32)(unsafe.Add(a, uint32(B))) = base.I32_wrap_i64(cr) & aI
	al = int64(uint64(cr) >> (uint(cq) % 64))
	aJ = 8
	R = aG + 2
	if h&536870910 != R {
		A = A + aJ
		B = B + aJ
		cn = al
		aG = R
		goto R
	}
	if ap&8 == 0 {
		cu = al
		goto I
	}
	cs = al
	aK = R
	goto H
L:
	aV = e + 12
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = g << 2
	aX = k + aW
	if uint32(aX) <= uint32(k) {
		goto j
	}
	E = 2
	aY = b << (uint(E) % 32)
	aZ = s & 8
	a0 = b & 536870910
	a1 = (b + -2) << (uint(E) % 32)
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(j+a1))))
	a2 = i << (uint(E) % 32)
	a3 = *(*int32)(unsafe.Add(a, uint32(j+a2)))
	cv = base.I64_extend_i32_u(a3)
	F = c + (S<<(uint(E)%32) - aY)
	a4 = aX
	a5 = aV + aW
S:
	c3 = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	U = q + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a6&16 == c3 {
		goto T
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 & -17
	Fn4587(m, q)
	a = m.M
T:
	if a6&8 == 0 {
		goto k
	}
	c5 = Fn4669(m, q)
	a = m.M
	if 0 <= c5 {
		goto k
	}
	V = -1
l:
	if V == 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
K:
	cY = base.B2i32(1 < uint32(g))
	if 1 < uint32(g) {
		goto o
	}
	cZ = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if D == cZ {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))) = c1 + -1
	Fn2386(m, D)
	a = m.M
	T = D
V:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = g<<3 | base.B2i32(g == 0)
	e = T
	goto g
o:
	if 1 < uint32(g) {
		goto W
	}
	aP = 1
X:
	p = Fn2589(m, aP<<2+12)
	a = m.M
	if p == 0 {
		c2 = Fn4493(m)
		a = m.M
		e = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aQ + 1
Y:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	T = p
	goto V
W:
	aP = g
	goto X
j:
	if b == 0 {
		goto p
	}
	an = base.I64_extend_i32_u(x)
	if i != 0 {
		goto Z
	}
	b0 = b
	b1 = 0
aa:
	b2 = b0<<2 + -4
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(k+b2))))
	dC = int64(uint64(base.I64_extend_i32_u(b1)<<30|dB) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(j+b2))) = uint32(dC)
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto q
	}
	Fn2323(m, c)
	a = m.M
q:
	ae = d + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = int32(uint32(b5) >> 3)
	if af == 0 {
		goto r
	}
	b6 = 3
	b7 = af << 2
	ag = af<<(uint(b6)%32) | b5&b6
	L = 0
ab:
	dj = *(*int32)(unsafe.Add(a, uint32(ae+b7+L)))
	if dj != 0 {
		goto ac
	}
	b8 = L + -4
	if b7+b8 != 0 {
		ag = ag + -8
		L = b8
		goto ab
	}
	b9 = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	ca = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = int32(uint32(ca) >> 3)
	if ah == 0 {
		goto s
	}
	cb = 3
	cc = ah<<2 + 8
	ai = ah<<(uint(cb)%32) | ca&cb
	N = 0
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(e+cc+N)))
	if dk != 0 {
		goto af
	}
	cd = N + -4
	if cc+cd != 8 {
		ai = ai + -8
		N = cd
		goto ae
	}
	ce = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ce
s:
	return e
U:
	l = a4 + -4
	W = *(*int32)(unsafe.Add(a, uint32(l+aY)))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l+a2))))
	cw = base.I64_extend_i32_u(W)<<30 | ds
	cx = base.I64_div_u_s(cw, cv)
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l+a1))))
	X = base.I32_wrap_i64(cw - cx*cv)
	G = base.I32_wrap_i64(cx)
ah:
	if uint64(base.I64_extend_i32_u(G)*dr) <= uint64(base.I64_extend_i32_u(X)<<30|dt) {
		r = G
		goto ai
	}
	bd = G + -1
	be = X + a3
	if uint32(be) < 1073741824 {
		X = be
		G = bd
		goto ah
	}
	r = bd
ai:
	if b == 0 {
		goto aj
	}
	am = base.I64_extend_i32_u(r)
	if i != 0 {
		goto ak
	}
	bf = 0
	bp = bf
	bq = bf
al:
	br = bq << 2
	bs = l + br
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(j+br))))
	cB = base.I64_extend_i32_s(dc+bp) - dw*am
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.I32_wrap_i64(cB) & 1073741823
	bt = base.I32_wrap_i64(int64(uint64(cB) >> 30))
am:
	if -1 < W+bt {
		ad = r
		goto t
	}
	if i != 0 {
		goto an
	}
	bu = 0
	bI = bu
	bJ = bu
ao:
	bK = bI << 2
	bL = l + bK
	dh = *(*int32)(unsafe.Add(a, uint32(bL)))
	di = *(*int32)(unsafe.Add(a, uint32(j+bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = (dh + bJ + di) & 1073741823
u:
	ad = r + -1
t:
	bM = -4
	bN = a5 + bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	if uint32(k) < uint32(l) {
		F = F + bM
		a4 = l
		a5 = bN
		goto S
	}
	goto j
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	c7 = Fn5362(m)
	a = m.M
	if c7 == 0 {
		goto v
	}
	c8 = Fn5336(m)
	a = m.M
	if c6 != c8 {
		goto v
	}
	c9 = Fn7546(m, q)
	a = m.M
	if !(0 <= c9) {
		V = -1
		goto l
	}
v:
	V = 0
	goto l
an:
	ab = 0
	I = ab
	bv = ab
	bw = ab
ap:
	bx = F + I
	by = 8
	bz = bx + by
	dd = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = d + I
	bB = 12
	de = *(*int32)(unsafe.Add(a, uint32(bA+bB)))
	bC = dd + bw + de
	bD = 1073741823
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC & bD
	bE = bx + bB
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = 30
	dg = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	bG = df + int32(uint32(bC)>>(uint(bF)%32)) + dg
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG & bD
	bH = int32(uint32(bG) >> (uint(bF) % 32))
	ac = bv + 2
	if a0 != ac {
		I = I + by
		bv = ac
		bw = bH
		goto ap
	}
	if aZ == 0 {
		goto u
	}
	bI = ac
	bJ = bH
	goto ao
aj:
	if W < 0 {
		goto u
	}
	ad = r
	goto t
ak:
	Y = 0
	H = Y
	bg = Y
	bh = Y
aq:
	bi = F + H
	bj = 8
	bk = bi + bj
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = d + H
	bm = 12
	du = int64(*(*uint32)(unsafe.Add(a, uint32(bl+bm))))
	cy = base.I64_extend_i32_s(da+bg) - du*am
	bn = 1073741823
	*(*int32)(unsafe.Add(a, uint32(bk))) = base.I32_wrap_i64(cy) & bn
	bo = bi + bm
	db = *(*int32)(unsafe.Add(a, uint32(bo)))
	cz = 30
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(bl+16))))
	cA = base.I64_extend_i32_s(db+base.I32_wrap_i64(int64(uint64(cy)>>(uint(cz)%64)))) - dv*am
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.I32_wrap_i64(cA) & bn
	Z = base.I32_wrap_i64(int64(uint64(cA) >> (uint(cz) % 64)))
	aa = bh + 2
	if a0 != aa {
		H = H + bj
		bg = Z
		bh = aa
		goto aq
	}
	if aZ == 0 {
		bt = Z
		goto am
	}
	bp = Z
	bq = aa
	goto al
Z:
	bO = -1
	bP = int32(int64(bO<<(uint(x)%32)) ^ int64(bO))
	bQ = b<<2 + 4
	J = d + bQ
	bR = b & 536870910
	bS = b
	K = c + bQ
	bT = 0
ar:
	bU = 4
	cC = 30
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(K+bU))))
	cD = base.I64_extend_i32_u(bT)<<(uint(cC)%64) | dx
	dy = int64(uint64(cD) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(J+bU))) = uint32(dy)
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	cE = base.I64_extend_i32_u(base.I32_wrap_i64(cD)&bP)<<(uint(cC)%64) | dz
	dA = int64(uint64(cE) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(dA)
	bV = base.I32_wrap_i64(cE) & bP
	bW = -8
	bX = -2
	bY = bS + bX
	bZ = bR + bX
	if bZ != 0 {
		J = J + bW
		bR = bZ
		bS = bY
		K = K + bW
		bT = bV
		goto ar
	}
	if s&8 == 0 {
		goto p
	}
	b0 = bY
	b1 = bV
	goto aa
ac:
	if L == 0 {
		goto r
	}
	b9 = ag
	goto ad
af:
	if N == 0 {
		goto s
	}
	ce = ai
	goto ag
}
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l0 != 19614240 {
		goto O
	}
	Q = 0
	aP = 19614240
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = 1
	aR = int32(uint32(Y)>>14)&aQ + base.B2i32(Y&24 != Q)
	aS = 3
	aT = aR << (uint(aS) % 32)
	dp = *(*int32)(unsafe.Add(a, _consts[25]))
	dq = *(*int32)(unsafe.Add(a, _consts[26]))
	aU = (dp + dq*aQ + aS) & -4
	if Y&4 == Q {
		Z = aU
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, _consts[27]))
	dr = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	ds = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aW = dr + ds
	Z = aU + aW<<2 + (aW+3)&-4 + 4
P:
	aa = Fn2589(m, Z+aT)
	a = m.M
	if aa != 0 {
		goto Q
	}
	dt = Fn4493(m)
	a = m.M
	u = dt
R:
	if u == 0 {
		k = Q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(u+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	e = u
S:
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af == 19614240 {
		goto u
	}
	a4 = 19614240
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
	if aq == 19614240 {
		goto x
	}
	bp = 19614240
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
	if bu != 19611248 {
		goto Z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U != 19611248 {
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
	dZ = Fn1988(m, b, bz, base.B2i32(dY != 0))
	a = m.M
	if dZ != 0 {
		goto af
	}
ag:
	d0 = Fn1938(m, l1, l+8, l+4, l+12, l)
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
	w = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dA = Fn889(m, w, l0, ab, ab, ab)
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
	du = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if du&64 == 0 {
		goto an
	}
	Fn4586(m, r)
	a = m.M
an:
	aX = Z + -8
	if aX == 0 {
		goto ao
	}
	base.MemoryFill(m, r+8, int32(0), aX)
ao:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aP
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	if dv != 0 {
		goto ap
	}
	if 1073741823 < R {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = R + 1
aq:
	Fn2386(m, r)
	a = m.M
ar:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dw&4 == 0 {
		goto as
	}
	Fn2054(m, r, aP)
	a = m.M
as:
	u = r
	goto R
ap:
	if 1073741823 < R {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = R + 1
at:
	Fn2386(m, r)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == ac {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
	dD = Fn4459(m, w, a0, 16854222, i+16)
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
	Fn2323(m, x)
	a = m.M
z:
	ad = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == ad {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l0
	dG = Fn4489(m, w, a3, 16794399, i+48)
	a = m.M
	v = ad
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	dE = Fn4459(m, w, a0, 16854176, i)
	a = m.M
	v = ac
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	dH = Fn4489(m, w, a3, 16794356, i+32)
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
	eS = Fn1988(m, b, da, 0)
	a = m.M
	if eS != 0 {
		goto aC
	}
aD:
	eT = Fn2693(m, l1, t+12, t+8, t+4)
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
	Fn2323(m, f)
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
	Fn2323(m, j)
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
	ba = 19614240
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[24]))
	bb = 1
	bc = int32(uint32(am)>>14)&bb + base.B2i32(am&24 != al)
	bd = 3
	be = bc << (uint(bd) % 32)
	dK = *(*int32)(unsafe.Add(a, _consts[25]))
	dL = *(*int32)(unsafe.Add(a, _consts[26]))
	bf = (dK + dL*bb + bd) & -4
	if am&4 == al {
		an = bf
		goto aJ
	}
	bg = *(*int32)(unsafe.Add(a, _consts[27]))
	dM = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	dN = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	bh = dM + dN
	an = bf + bh<<2 + (bh+3)&-4 + 4
aJ:
	ao = Fn2589(m, an+be)
	a = m.M
	if ao != 0 {
		goto aK
	}
	dO = Fn4493(m)
	a = m.M
	g = dO
aL:
	if g == 0 {
		j = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bj
	dS = Fn1983(m, g, e, 1, bj)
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
	Fn2323(m, g)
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
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dP&64 == 0 {
		goto aO
	}
	Fn4586(m, s)
	a = m.M
aO:
	bi = an + -8
	if bi == 0 {
		goto aP
	}
	base.MemoryFill(m, s+8, int32(0), bi)
aP:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = ba
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	dQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if dQ != 0 {
		goto aQ
	}
	if 1073741823 < T {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = T + 1
aR:
	Fn2386(m, s)
	a = m.M
aS:
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dR&4 == 0 {
		goto aT
	}
	Fn2054(m, s, ba)
	a = m.M
aT:
	g = s
	goto aL
aQ:
	if 1073741823 < T {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = T + 1
aU:
	Fn2386(m, s)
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
	Fn2323(m, e)
	a = m.M
A:
	b = g
	ap = 0
	goto w
p:
	f = Fn591(m, l1)
	a = m.M
	if f == 0 {
		j = b
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W != 19611248 {
		goto aV
	}
	cd = Fn626(m, f, d+12)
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
	if ev != 19646544 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cg != -1 {
		aD = cg
		goto B
	}
a0:
	ch = Fn2347(m, h)
	a = m.M
	if ch != -1 {
		aD = ch
		goto B
	}
	G = Fn4477(m)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	if ew == ci {
		goto a1
	}
	Fn4456(m, G)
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
	Fn2323(m, h)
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
	Fn2323(m, l2)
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
	Fn2323(m, aE)
	a = m.M
D:
	if N < 0 {
		goto c
	}
	cv = Fn626(m, f, d+12)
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
	if V != 19611248 {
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
	eh = Fn1988(m, b, bV, base.B2i32(eg != 0))
	a = m.M
	if eh != 0 {
		goto a7
	}
a8:
	ei = Fn1938(m, l1, o+8, o+4, o+12, o)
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
	if bu != 19614240 {
		goto p
	}
	goto x
aa:
	if U != 19614240 {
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
	d8 = Fn1988(m, b, bK, base.B2i32(d7 != 0))
	a = m.M
	if d8 != 0 {
		goto bg
	}
bh:
	d9 = Fn1938(m, l1, n+8, n+4, n+12, n)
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
	Fn2323(m, b)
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
	d2 = Fn1962(m, b, av, d1, l2)
	a = m.M
	if d2 == 0 {
		goto ag
	}
	goto bj
bb:
	if U == 19634640 {
		goto k
	}
	if U != 19635216 {
		goto p
	}
	goto k
F:
	Fn2323(m, b)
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
	eb = Fn1962(m, b, ax, ea, l2)
	a = m.M
	if eb == 0 {
		goto bh
	}
	goto bm
a2:
	if V != 19614240 {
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
	eq = Fn1988(m, b, b6, base.B2i32(ep != 0))
	a = m.M
	if eq != 0 {
		goto bu
	}
bv:
	er = Fn1938(m, l1, p+8, p+4, p+12, p)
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
	Fn2323(m, b)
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
	ek = Fn1962(m, b, az, ej, l2)
	a = m.M
	if ek == 0 {
		goto a8
	}
	goto bx
bp:
	if V == 19634640 {
		goto k
	}
	if V == 19635216 {
		goto k
	}
	goto p
H:
	Fn2323(m, b)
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
	et = Fn1962(m, b, aB, es, l2)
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
	Fn2323(m, f)
	a = m.M
	j = b
	goto b
aV:
	if W == 19614240 {
		goto I
	}
	cx = 19614240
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
	cD = Fn626(m, f, d+4)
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
	eF = Fn512(m, b, eE, l2)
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
	Fn2323(m, aK)
	a = m.M
K:
	if eF <= -1 {
		goto c
	}
	cH = Fn626(m, f, d+4)
	a = m.M
	if 0 <= cH {
		cE = cH
		goto bG
	}
	goto c
B:
	eA = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eA != 19614452 {
		goto bH
	}
	eB = Fn1961(m, b, h, aD, l2)
	a = m.M
	N = eB
	goto l
a1:
	cj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cj != 19614240 {
		goto bI
	}
	cl = 17017318
	cm = ci
bJ:
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = G
	ez = Fn4454(m, cm, cl, L)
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
	Fn2323(m, G)
	a = m.M
	goto q
bI:
	ex = Fn2866(m, cj, 19614240)
	a = m.M
	if ex != 0 {
		goto bK
	}
	ck = 17017359
bL:
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = ck
	cm = ey
	goto bJ
bK:
	ck = 17017318
	goto bL
bH:
	eC = Fn1962(m, b, h, aD, l2)
	a = m.M
	N = eC
	goto l
I:
	cI = Fn626(m, f, d+8)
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
	if eH != 19646544 {
		goto bO
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cL != -1 {
		aM = cL
		goto L
	}
bO:
	cM = Fn2347(m, q)
	a = m.M
	if cM != -1 {
		aM = cM
		goto L
	}
	H = Fn4477(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(H+4)))
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	if eI == cN {
		goto bP
	}
	Fn4456(m, H)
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
	Fn2323(m, q)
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
	Fn2323(m, l2)
	a = m.M
	P = aL
m:
	m.G0 = O + 16
	if P <= -1 {
		goto c
	}
	cY = Fn626(m, f, d+8)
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
	if eM != 19614452 {
		goto bT
	}
	eN = Fn1961(m, b, q, aM, l2)
	a = m.M
	P = eN
	goto m
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cO != 19614240 {
		goto bU
	}
	cQ = 17017318
	cR = cN
bV:
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = H
	eL = Fn4454(m, cR, cQ, O)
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
	Fn2323(m, H)
	a = m.M
	goto s
bU:
	eJ = Fn2866(m, cO, 19614240)
	a = m.M
	if eJ != 0 {
		goto bW
	}
	cP = 17017359
bX:
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = cP
	cR = eK
	goto bV
bW:
	cP = 17017318
	goto bX
bT:
	eO = Fn1962(m, b, q, aM, l2)
	a = m.M
	P = eO
	goto m
N:
	Fn2323(m, b)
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
	eW = Fn1962(m, b, eU, eV, l2)
	a = m.M
	if eW == 0 {
		goto aD
	}
	goto bY
ai:
	if ap != 0 {
		goto b0
	}
	aO = Fn903(m, l0, c)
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
	Fn2323(m, c)
	a = m.M
	k = aO
	goto a
b0:
	X = c + -8
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX != 0 {
		goto b1
	}
	di = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, c, bI, p, bJ, u, U, bK, bL, V, W, X, bM, Y, bN, Z int32
	var l, bO, bP, bQ, bR, bS, d, bT, bU, bV, aa, q, bW, bX, E, ab int32
	var F, ac, G, bY, ad, ae, bZ, H, I, af, ag, ah, b0, ai, b1, aj int32
	var n, b2, b3, b4, b5, b6, h, b7, r, b8, b9, ak, al, j, am, ca int32
	var an, J, cb, ao, ap, aq, ar, as, at, cc, au, cd, av, ce, cf, cg int32
	var ch, f, ci, v, cj, ck, cl, aw, ax, cm, ay, az, aA, cn, aB, aC int32
	var aD, co, aE, cp, aF, cq, cr, cs, ct, g, cu, cv, cw, w, cx, aG int32
	var aH, aI, aJ, cy, K, L, aK, cz, x, aL, aM, cA, aN, y, aO, aP int32
	var aQ, cB, aR, cC, aS, aT, cD, cE, cF, cG, e, cH, cI, cJ, aU, s int32
	var cK, cL, N, aV, O, aW, P, cM, cN, aX, aY, aZ, k, a0, a1, a2 int32
	var cO, a3, cP, a4, a5, cQ, cR, cS, cT, a6, cU, a7, cV, a8, cW, cX int32
	var cY, cZ, c0, c1, i, a9, c2, o, ba, bb, c3, bc, c4, bd, c5, be int32
	var c6, c7, c8, c9, da, bf, bg, db, dc, dd, de, bh, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, z, do, dp, dq, bi, dr, ds, dt, A, du, Q int32
	var bj, dv, bk, dw, bl, dx, dy, dz, dA, bm, dB, bn, dC, dD, bo, dE int32
	var bp, dF, bq, br, bs, dG, dH, bt, dI, bu, dJ, bv, dK, dL, bw, dM int32
	var bx, dN, R, S, by, dO, bz, B, bA, bB, dP, dQ, dR, dS, dT, dU int32
	var b int32
	var dV, bC, C, bD, dW, bE, t, bF, dX, dY int64
	var D, dZ, d0, d1, bG, T float64
	_, _, _, _, _ = di, dl, dQ, dS, dU
	bH = m.G0
	c = bH - 96
	m.G0 = c
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch bI + -63 {
	case 0:
		goto B
	default:
	case 3, 9, 10, 13:
		goto C
	case 15:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 27:
		goto G
	case 35, 41, 42, 45:
		goto H
	case 36:
		goto I
	case 37, 38, 39:
		goto J
	case 47:
		goto K
	case 50:
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	dT = *(*int32)(unsafe.Add(a, _consts[30]))
	dU = Fn4454(m, dT, 16925106, c)
	a = m.M
b:
	b = -1
a:
	m.G0 = c + 96
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	dS = Fn4454(m, dR, 17026550, c+16)
	a = m.M
	goto b
c:
	bn = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = *(*int32)(unsafe.Add(a, uint32(dD+88)))
	if bo == bn {
		bp = bn
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	bp = dE
N:
	dF = Fn4470(m, bp, dC)
	a = m.M
	if dF == 0 {
		goto O
	}
	R = 19583208
	S = 17026592
l:
	by = 0
	dO = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = dO + 88
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if B == by {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto f
	}
	Fn2323(m, B)
	a = m.M
f:
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	dQ = Fn4454(m, dP, S, c+32)
	a = m.M
	goto b
P:
	bm = 0
	dB = Fn1462(m, D, l1, 1)
	a = m.M
	if bm <= dB {
		b = bm
		goto a
	}
	goto c
E:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	do = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if dp&1 == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if dq&3 != 2 {
		goto m
	}
	bi = Fn1789(m, l2, z+12)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dr == 0 {
		A = bi
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ds, 16876685)
	a = m.M
	A = bi
n:
	if A != -1 {
		goto Q
	}
	du = Fn4469(m)
	a = m.M
	if du != 0 {
		Q = 0
		goto R
	}
Q:
	Q = A
R:
	m.G0 = z + 16
	if Q != 0 {
		goto S
	}
	bj = 0
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bk == bj {
		bl = bj
		goto T
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	bl = dw
T:
	if bl != 0 {
		goto c
	}
S:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if dx&1 != 0 {
		goto U
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+8))))
	if dz&1 == 0 {
		goto V
	}
U:
	dA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dA, 16795957)
	a = m.M
	goto b
I:
	df = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+87))))
	if dg&8 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	di = Fn4454(m, dh, 17026592, c+48)
	a = m.M
	goto b
B:
	bf = -1
	bg = Fn2345(m, l2)
	a = m.M
	if bg < 0 {
		b = bf
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if db&1 != 0 {
		goto X
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+8))))
	if dd&1 == 0 {
		goto Y
	}
X:
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, de, 16795957)
	a = m.M
	b = bf
	goto a
G:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
	switch c1 + -100 {
	case 0, 2:
		goto Z
	default:
		goto M
	}
J:
	D = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		goto aa
	}
	a6 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, uint32(cU+88)))
	if a7 == a6 {
		a8 = a6
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = cV
ab:
	if a8 != 0 {
		goto c
	}
aa:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if cW&1 != 0 {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+8))))
	if cY&1 == 0 {
		goto ad
	}
ac:
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cZ, 16795957)
	a = m.M
	goto b
D:
	e = Fn509(m, l2)
	a = m.M
	if e == 0 {
		goto ae
	}
	if e != 0 {
		goto af
	}
	Fn4503(m, 16937622, 816)
	a = m.M
	k = -1
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	if k != -1 {
		a5 = k
		goto ag
	}
ae:
	a2 = 0
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO+88)))
	if a3 == a2 {
		a4 = a2
		goto ah
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = cP
ah:
	if a4 != 0 {
		goto c
	}
	a5 = -1
ag:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if cQ&1 != 0 {
		goto ai
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+8))))
	if cS&1 == 0 {
		goto aj
	}
ai:
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cT, 16795957)
	a = m.M
	goto b
K:
	g = Fn509(m, l2)
	a = m.M
	if g == 0 {
		goto ak
	}
	if g != 0 {
		goto al
	}
	Fn4503(m, 16937622, 714)
	a = m.M
p:
	aN = -1
am:
	y = aN
q:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	if y != -1 {
		aT = y
		goto an
	}
ak:
	aQ = 0
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if aR == aQ {
		aS = aQ
		goto ao
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	aS = cC
ao:
	if aS != 0 {
		goto c
	}
	aT = -1
an:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if cD&1 != 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+8))))
	if cF&1 == 0 {
		goto aq
	}
ap:
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cG, 16795957)
	a = m.M
	goto b
F:
	f = Fn509(m, l2)
	a = m.M
	if f == 0 {
		goto ar
	}
	ci = m.G0
	v = ci - 16
	m.G0 = v
	if f != 0 {
		goto as
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	t = -1
g:
	m.G0 = v + 16
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
s:
	if t != -1 {
		bF = t
		goto at
	}
ar:
	aD = 0
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = *(*int32)(unsafe.Add(a, uint32(co+88)))
	if aE == aD {
		aF = aD
		goto au
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = cp
au:
	if aF != 0 {
		goto c
	}
	bF = -1
at:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if cq&1 != 0 {
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+8))))
	if cs&1 == 0 {
		goto aw
	}
av:
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ct, 16795957)
	a = m.M
	goto b
L:
	h = Fn509(m, l2)
	a = m.M
	if h == 0 {
		goto ax
	}
	b7 = m.G0
	r = b7 - 16
	m.G0 = r
	if h != 0 {
		goto ay
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	C = -1
t:
	m.G0 = r + 16
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto u
	}
	Fn2323(m, h)
	a = m.M
u:
	if C != -1 {
		bD = C
		goto az
	}
ax:
	at = 0
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if au == at {
		av = at
		goto aA
	}
	cd = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = cd
aA:
	if av != 0 {
		goto c
	}
	bD = -1
az:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if ce&1 != 0 {
		goto aB
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+8))))
	if cg&1 == 0 {
		goto aC
	}
aB:
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ch, 16795957)
	a = m.M
	goto b
C:
	d = Fn509(m, l2)
	a = m.M
	if d == 0 {
		goto aD
	}
	if d != 0 {
		goto aE
	}
	Fn4503(m, 16937622, 763)
	a = m.M
h:
	H = -1
v:
	I = H
aF:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	Fn2323(m, d)
	a = m.M
w:
	if I != -1 {
		n = I
		goto aG
	}
aD:
	ah = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if ai == ah {
		aj = ah
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = b1
aH:
	if aj != 0 {
		goto c
	}
	n = -1
aG:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if b2&1 != 0 {
		goto aI
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+8))))
	if b4&1 == 0 {
		goto aJ
	}
aI:
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b5, 16795957)
	a = m.M
	goto b
H:
	p = Fn509(m, l2)
	a = m.M
	if p == 0 {
		goto aK
	}
	bJ = m.G0
	u = bJ - 16
	m.G0 = u
	U = Fn1789(m, p, u+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bK == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bL, 16876685)
	a = m.M
aL:
	m.G0 = u + 16
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto x
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto x
	}
	Fn2323(m, p)
	a = m.M
x:
	if U != -1 {
		l = U
		goto aM
	}
aK:
	X = 0
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if Y == X {
		Z = X
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = bN
aN:
	if Z != 0 {
		goto c
	}
	l = -1
aM:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bO&1 != 0 {
		goto aO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+8))))
	if bQ&1 == 0 {
		goto aP
	}
aO:
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bR, 16795957)
	a = m.M
	goto b
aP:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch bS + -98 {
	case 0:
		goto aQ
	default:
	case 6:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	b = 0
	goto a
aR:
	if uint32(l+-32768) < 4294901760 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(l)
	b = 0
	goto a
aQ:
	if uint32(l+-128) < 4294967040 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	b = 0
	goto a
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&1 == 0 {
		bV = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, bV, 16928100)
		a = m.M
		goto h
	}
	aa = 8
	q = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	if !(uint32(aa) < uint32(q&-5)) {
		bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
		I = bW * (1 - q&3)
		goto aF
	}
	if q&3 == 2 {
		bX = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bX, 16788142)
		a = m.M
		goto h
	}
	E = int32(uint32(q) >> 3)
	ab = *(*int32)(unsafe.Add(a, uint32(d+E<<2+8)))
	if uint32(q) < 16 {
		H = ab
		goto v
	}
	F = E<<2 + d + 4
	ac = E + -1
	G = ab
aS:
	if 3 < uint32(G) {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	ad = bY | G<<30
	ae = ac + -1
	if 0 < ae {
		F = F + -4
		ac = ae
		G = ad
		goto aS
	}
	H = ad
	goto v
aT:
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bZ, 16876634)
	a = m.M
	goto h
aJ:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch b6 + -66 {
	case 0:
		goto aU
	default:
	case 6:
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = 0
	goto a
aV:
	if 65535 < uint32(n) {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(n)
	b = 0
	goto a
aU:
	if 255 < uint32(n) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	b = 0
	goto a
ay:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+84)))
	ak = b9 & 16777216
	if ak != 0 {
		j = h
		goto y
	}
	al = Fn509(m, h)
	a = m.M
	if al != 0 {
		j = al
		goto y
	}
	C = -1
	goto t
y:
	am = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(am) {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_s(ca * (1 - am&3))
	ao = 0
aX:
	if ak != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	dV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if ao != 0 {
		goto aY
	}
	bC = dV
aZ:
	C = bC
	goto t
aW:
	an = 8
	J = 1
	cb = Fn1805(m, j, r+an, an, J, J, J)
	a = m.M
	ao = int32(uint32(cb) >> 31)
	goto aX
aY:
	bC = -1
	goto aZ
aC:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bD
	b = 0
	goto a
as:
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if ck&1 == 0 {
		cl = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, cl, 16928100)
		a = m.M
		t = -1
		goto g
	}
	aw = 8
	ax = *(*int32)(unsafe.Add(a, uint32(f+aw)))
	if !(uint32(aw) < uint32(ax&-5)) {
		cm = *(*int32)(unsafe.Add(a, uint32(f+12)))
		t = base.I64_extend_i32_u(cm * (1 - ax&3))
		goto g
	}
	ay = 8
	az = 1
	aA = 0
	cn = Fn1805(m, f, v+ay, ay, az, aA, az)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if cn < aA {
		goto a0
	}
	bE = dW
a1:
	t = bE
	goto g
a0:
	bE = -1
	goto a1
aw:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bF
	b = 0
	goto a
al:
	cu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&1 == 0 {
		cw = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, cw, 16928100)
		a = m.M
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(w)) {
		cx = *(*int32)(unsafe.Add(a, uint32(g+12)))
		y = cx * (1 - w&3)
		goto q
	}
	aG = 3
	aH = int32(uint32(w) >> (uint(aG) % 32))
	aI = w & aG
	aJ = aH<<2 + g
	cy = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	K = cy
	L = aJ + 4
	aK = aH + -1
a2:
	if 3 < uint32(K) {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	x = cz | K<<30
	aL = aK + -1
	if 0 < aL {
		K = x
		L = L + -4
		aK = aL
		goto a2
	}
	if x < 0 {
		goto a3
	}
	y = x * (1 - aI)
	goto q
j:
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cA, 16800745)
	a = m.M
	goto p
a3:
	if uint32(aI) < 2 {
		goto j
	}
	aM = -2147483648
	if x == aM {
		aN = aM
		goto am
	}
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	b = 0
	goto a
af:
	cH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+87))))
	if cI&1 == 0 {
		cJ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, cJ, 16928100)
		a = m.M
		k = -1
		goto d
	}
	aU = 8
	s = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	if !(uint32(aU) < uint32(s&-5)) {
		cK = *(*int32)(unsafe.Add(a, uint32(e+12)))
		k = cK * (1 - s&3)
		goto d
	}
	if s&3 == 2 {
		cL = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, cL, 16800790)
		a = m.M
		k = -1
		goto d
	}
	N = int32(uint32(s) >> 3)
	aV = *(*int32)(unsafe.Add(a, uint32(e+N<<2+8)))
	if uint32(s) < 16 {
		aZ = aV
		goto z
	}
	O = N<<2 + e + 4
	aW = N + -1
	P = aV
a4:
	if uint32(P) < 4 {
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cM, 16800863)
	a = m.M
	k = -1
	goto d
z:
	k = aZ
	goto d
a6:
	aZ = aX
	goto z
a5:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	aX = cN | P<<30
	aY = aW + -1
	if 0 < aY {
		O = O + -4
		aW = aY
		P = aX
		goto a4
	}
	goto a6
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	b = 0
	goto a
ad:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch c0 + -100 {
	case 0:
	default:
		goto P
	case 2:
		goto a7
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = D
	b = 0
	goto a
a7:
	*(*float32)(unsafe.Add(a, uint32(l1))) = base.F32_demote_f64(D)
	b = 0
	goto a
Z:
	i = c + 80
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a9 == 19579228 {
		goto a8
	}
	c2 = Fn2866(m, a9, 19579228)
	a = m.M
	if c2 == 0 {
		goto a9
	}
a8:
	dX = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(i))) = dY
k:
	bG = *(*float64)(unsafe.Add(a, uint32(c)+88))
	T = *(*float64)(unsafe.Add(a, uint32(c)+80))
	if base.F64_ne(T, float64(-1)) != 0 {
		goto ba
	}
	bc = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = *(*int32)(unsafe.Add(a, uint32(c4+88)))
	if bd == bc {
		be = bc
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = c5
bb:
	if be != 0 {
		goto c
	}
ba:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if c6&1 != 0 {
		goto bc
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+8))))
	if c8&1 == 0 {
		goto bd
	}
bc:
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c9, 16795957)
	a = m.M
	goto b
a9:
	o = Fn1056(m, l2)
	a = m.M
	if o == 0 {
		goto be
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(o+16)))
	d0 = *(*float64)(unsafe.Add(a, uint32(o+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto A
	}
	Fn2323(m, o)
	a = m.M
A:
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = dZ
	*(*float64)(unsafe.Add(a, uint32(i))) = d0
	goto k
be:
	c3 = Fn4469(m)
	a = m.M
	if c3 != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(i))) = -4616189618054758400
		goto k
	}
	d1 = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(i))) = d1
	goto k
bd:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
	if da == 100 {
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bG
		*(*float64)(unsafe.Add(a, uint32(l1))) = T
		b = 0
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(l1)+4)) = base.F32_demote_f64(bG)
	*(*float32)(unsafe.Add(a, uint32(l1))) = base.F32_demote_f64(T)
	b = 0
	goto a
Y:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(bg != bh))
	b = bh
	goto a
W:
	dj = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if dj != 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
		dk = *(*int32)(unsafe.Add(a, _consts[2]))
		dl = Fn4454(m, dk, 17026550, c+64)
		a = m.M
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dm)
	b = 0
	goto a
m:
	dt = Fn1793(m, l2)
	a = m.M
	A = dt
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	b = 0
	goto a
O:
	bq = 17026550
	br = 19583232
	bs = 0
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if bt == bs {
		bu = bs
		goto bf
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = dI
bf:
	dJ = Fn4470(m, bu, dG)
	a = m.M
	if dJ != 0 {
		R = br
		S = bq
		goto l
	}
	bv = 0
	dK = *(*int32)(unsafe.Add(a, _consts[2]))
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*int32)(unsafe.Add(a, uint32(dL+88)))
	if bw == bv {
		bx = bv
		goto bg
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = dM
bg:
	dN = Fn4470(m, bx, dK)
	a = m.M
	if dN == 0 {
		goto b
	}
	R = br
	S = bq
	goto l
}
func Fn2428(m *base.Module, l0 int32) {
	a := m.M
	var bn, b, bo, D, af, E, ag, ah, ai, e, bp, aj, u, F, ak, al int32
	var am, G, bq, H, an, ao, I, br, ap, J, aq, ar, as, f, bs, at int32
	var v, K, au, av, aw, L, ax, ay, az, w, aA, bt, N, bu, bv, bw int32
	var bx, by, bz, bA, bB, aB, bC, aC, j, bD, aD, aE, g, x, aF, aG int32
	var O, aH, aI, P, aJ, Q, R, S, aK, T, U, d, aL, k, bE, aM int32
	var aN, bF, aO, l, bG, aP, aQ, bH, aR, n, bI, aS, aT, bJ, aU, o int32
	var bK, aV, aW, bL, aX, p, bM, aY, aZ, bN, a0, q, bO, a1, a2, bP int32
	var a3, r, bQ, a4, a5, bR, s, a6, bS, a7, a8, bT, y, a9, ba, bU int32
	var c, bV, bW, bX, h, z, bY, bZ, V, i, W, bb, A, B, X, b0 int32
	var bc, t, Y, bd, b1, be, bf, Z, aa, bg, bh, bi, C, b2, ab, ac int32
	var b3, b4, b5, b6, b7, b8, ad, b9, ca, cb, cc, cd, ce, cf, cg, bj int32
	var ch, ci, bk, bl, cj, ae, ck, cl, cm, cn, co, cp, cq, cr, bm, cs int32
	var ct, cu int64
	_, _, _ = bB, cg, cr
	bn = m.G0
	b = bn - 208
	m.G0 = b
	bo = 95
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 7165064744916576621
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D == 0 {
		goto v
	}
	af = b + 48
	E = 64
w:
	ag = E + -1
	ah = 1
	ai = E + ah
	e = af + ah
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bp == 0 {
		goto x
	}
	if 2 < uint32(ai) {
		af = e
		E = ag
		goto w
	}
x:
	if uint32(ai) < 3 {
		G = e
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj&255 == 0 {
		G = e
		goto f
	}
	u = 0
	F = ag
	ak = aj
y:
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(ak)
	al = u + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D+1+u))))
	if am == 0 {
		goto z
	}
	if 1 < uint32(F) {
		u = al
		F = F + -1
		ak = am
		goto y
	}
z:
	G = e + al
f:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bq)
v:
	H = Fn2506(m, b+48, b+128, 65)
	a = m.M
	if H == 0 {
		goto A
	}
	if H != 0 {
		goto B
	}
	an = 44
C:
	if 0 < H {
		goto D
	}
	ao = an
E:
	w = ao
F:
	if w == 44 {
		goto g
	}
	if w != 0 {
		goto a
	}
	aC = w
G:
	j = aC
H:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+128+j))))
	if bD == 0 {
		goto I
	}
	aD = 64
	aE = j + 1
	if aE != aD {
		j = aE
		goto H
	}
	g = aD
J:
	if g == 1 {
		R = 0
		goto K
	}
	x = 0
L:
	aF = b + 48 + x
	aG = b + 128 + x
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if uint32((O+-97)&255) < 26 {
		goto M
	}
	aH = O
N:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aH)
	aI = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aI))))
	if uint32((P+-97)&255) < 26 {
		goto O
	}
	aJ = P
P:
	*(*uint8)(unsafe.Add(a, uint32(aF+aI))) = uint8(aJ)
	Q = x + 2
	if g&-2 != Q {
		x = Q
		goto L
	}
	if g&1 == 0 {
		T = g
		goto h
	}
	R = Q
K:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+128+R))))
	if uint32((S+-97)&255) < 26 {
		goto Q
	}
	aK = S
R:
	*(*uint8)(unsafe.Add(a, uint32(b+48+R))) = uint8(aK)
	T = g
h:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b+48+T))) = uint8(U)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if d == U {
		goto b
	}
	aL = d
	k = U
S:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))))
	if aL&255 != bE {
		goto T
	}
	aM = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+k+aM))))
	if aN != 0 {
		aL = aN
		k = k + aM
		goto S
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))))
	if bF == 0 {
		goto b
	}
T:
	aO = d
	l = 0
U:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))))
	if aO&255 != bG {
		goto V
	}
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+l+aP))))
	if aQ != 0 {
		aO = aQ
		l = l + aP
		goto U
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))))
	if bH == 0 {
		goto b
	}
V:
	aR = d
	n = 0
W:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))))
	if aR&255 != bI {
		goto X
	}
	aS = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+n+aS))))
	if aT != 0 {
		aR = aT
		n = n + aS
		goto W
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))))
	if bJ == 0 {
		goto b
	}
X:
	aU = d
	o = 0
Y:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))))
	if aU&255 != bK {
		goto Z
	}
	aV = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+o+aV))))
	if aW != 0 {
		aU = aW
		o = o + aV
		goto Y
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))))
	if bL == 0 {
		goto b
	}
Z:
	aX = d
	p = 0
aa:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))))
	if aX&255 != bM {
		goto ab
	}
	aY = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+p+aY))))
	if aZ != 0 {
		aX = aZ
		p = p + aY
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[40]))))
	if bN == 0 {
		goto d
	}
ab:
	a0 = d
	q = 0
ac:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[41]))))
	if a0&255 != bO {
		goto ad
	}
	a1 = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+q+a1))))
	if a2 != 0 {
		a0 = a2
		q = q + a1
		goto ac
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[42]))))
	if bP == 0 {
		goto d
	}
ad:
	a3 = d
	r = 0
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[43]))))
	if a3&255 != bQ {
		goto af
	}
	a4 = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+r+a4))))
	if a5 != 0 {
		a3 = a5
		r = r + a4
		goto ae
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[44]))))
	if bR == 0 {
		goto d
	}
af:
	s = 0
	a6 = d
ag:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[45]))))
	if a6&255 != bS {
		goto i
	}
	a7 = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+s+a7))))
	if a8 != 0 {
		s = s + a7
		a6 = a8
		goto ag
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[46]))))
	if bT != 0 {
		goto i
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
a:
	m.G0 = b + 208
	return
ah:
	ct = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ct, int64(32))
	aA = b + 32
	bt = m.G0
	N = bt - 16
	m.G0 = N
	bu = *(*int32)(unsafe.Add(a, _consts[47]))
	if bu != 0 {
		goto ai
	}
	Fn2428(m, 19626440)
	a = m.M
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[48]))
	if bv != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, _consts[49]))
	if bw != 0 {
		goto aj
	}
	Fn2428(m, 19626400)
	a = m.M
aj:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[50]))
	if by == bx {
		goto k
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	if bA < bz {
		goto j
	}
	bB = 0
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aB + 1
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	if bC < aB {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aA
	Fn2429(m, 17032128, 17036986, aA)
	a = m.M
k:
	m.G0 = N + 16
	aC = ax
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 1
	goto a
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I == 0 {
		goto g
	}
	br = 95
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 7165064744916576621
	ap = b + 48
	J = 64
ak:
	aq = J + -1
	ar = 1
	as = J + ar
	f = ap + ar
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bs == 0 {
		goto al
	}
	if 2 < uint32(as) {
		ap = f
		J = aq
		goto ak
	}
al:
	if uint32(as) < 3 {
		L = f
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if at&255 == 0 {
		L = f
		goto l
	}
	v = 0
	K = aq
	au = at
am:
	*(*uint8)(unsafe.Add(a, uint32(f+v))) = uint8(au)
	av = v + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I+1+v))))
	if aw == 0 {
		goto an
	}
	if 1 < uint32(K) {
		v = av
		K = K + -1
		au = aw
		goto am
	}
an:
	L = f + av
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ax)
	ay = Fn2506(m, b+48, b+128, 65)
	a = m.M
	if 1 <= ay {
		goto ah
	}
	if ay != 0 {
		goto ao
	}
	az = 44
ap:
	w = az
	goto F
B:
	an = 6
	goto C
D:
	ao = 0
	goto E
ao:
	az = 6
	goto ap
I:
	if j != 0 {
		g = j
		goto J
	}
	T = 0
	goto h
M:
	aH = O + -32
	goto N
O:
	aJ = P + -32
	goto P
Q:
	aK = S + -32
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934593
	goto a
i:
	y = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = a9
	ba = b + 44
	bU = m.G0
	c = bU - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn9520(m, c, 0)
	a = m.M
	cu = Fn9522(m, c, 10, 1, 2147483648)
	a = m.M
	if ba == a9 {
		goto aq
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(ba))) = y + (bV - bW) + bX
aq:
	m.G0 = c + 128
	h = base.I32_wrap_i64(cu)
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, _consts[53]))
	if bY != 0 {
		goto m
	}
	switch z + -9 {
	case 0, 14:
		goto ar
	default:
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = bZ
	C = h
as:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if b2 != 0 {
		goto m
	}
	if 37 < uint32(z) {
		goto e
	}
	ab = z
n:
	ac = ab * 20
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50]))) = C
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[54])))
	switch b3 + -30 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
e:
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 1
	if z != 2 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b6 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = m.G0
	ad = b8 - 16
	m.G0 = ad
	b9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b9 != 0 {
		goto av
	}
	Fn2428(m, 19626440)
	a = m.M
av:
	ca = *(*int32)(unsafe.Add(a, _consts[48]))
	if ca != 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, _consts[49]))
	if cb != 0 {
		goto aw
	}
	Fn2428(m, 19626400)
	a = m.M
aw:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[50]))
	if cd == cc {
		goto q
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[51]))
	if cf < ce {
		goto p
	}
	cg = 0
	bj = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = bj + 1
	ch = *(*int32)(unsafe.Add(a, _consts[51]))
	if ch < bj {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b
	Fn2429(m, 17032128, 17036535, b)
	a = m.M
q:
	m.G0 = ad + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ar:
	V = 0
	if V < h {
		goto ax
	}
	i = V
ay:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch bb + -71 {
	case 0:
		goto az
	default:
	case 4:
		A = i
		B = V
		goto c
	case 6:
		goto aA
	case 13:
		goto aB
	}
	bc = bb
	t = W
	Y = int32(uint32(i+1023) >> 10)
	bd = 0
aC:
	switch bc&255 + -66 {
	case 0:
		be = 1
		goto r
	default:
		Z = t
	case 7:
		goto aD
	}
s:
	aa = 2097151
	if uint32(Y) < uint32(aa) {
		goto aE
	}
	bg = aa
aF:
	if bd != 0 {
		goto aG
	}
	bh = bg
aH:
	bi = Z
	C = bh
	goto as
ax:
	i = h
	goto ay
c:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bc = b0
	t = X
	Y = A
	bd = B
	goto aC
aA:
	A = i << 10
	B = base.B2i32(4194303 < h)
	goto c
aB:
	A = i << 30
	B = base.B2i32(3 < h)
	goto c
az:
	A = i << 20
	B = base.B2i32(4095 < h)
	goto c
r:
	bf = t + be
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	Z = bf
	goto s
aD:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if b1 != 66 {
		Z = t
		goto s
	}
	be = 2
	goto r
aE:
	bg = Y
	goto aF
aG:
	bh = aa
	goto aH
au:
	b5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if C < b5 {
		ab = 30
		goto n
	}
	goto e
at:
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b4 < C {
		ab = 31
		goto n
	}
	goto e
o:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	bk = 16
	bl = b + bk
	cj = m.G0
	ae = cj - bk
	m.G0 = ae
	ck = *(*int32)(unsafe.Add(a, _consts[47]))
	if ck != 0 {
		goto aI
	}
	Fn2428(m, 19626440)
	a = m.M
aI:
	cl = *(*int32)(unsafe.Add(a, _consts[48]))
	if cl != 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, _consts[49]))
	if cm != 0 {
		goto aJ
	}
	Fn2428(m, 19626400)
	a = m.M
aJ:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	if co == cn {
		goto u
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[51]))
	if cq < cp {
		goto t
	}
	cr = 0
	bm = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = bm + 1
	cs = *(*int32)(unsafe.Add(a, _consts[51]))
	if cs < bm {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bl
	Fn2429(m, 17032128, 17036535, bl)
	a = m.M
u:
	m.G0 = ae + 16
	goto a
	goto a
}
func Fn2466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n int32
	_ = l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 0 {
		goto c
	}
	Fn2428(m, 19626440)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if g != 0 {
		goto d
	}
	Fn2428(m, 19626400)
	a = m.M
d:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	if i == h {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if k < j {
		goto a
	}
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = c + 1
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	if n < c {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	Fn2429(m, 17032128, l0, l1)
	a = m.M
b:
	m.G0 = b + 16
	return
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var cy, c, aD, n, cz, cA, cB, cC, aE, cD, Q, G, R, S, aF, aG int32
	var aH, T, aI, cE, aJ, U, V, aK, aL, aM, cF, r, d, f, l, W int32
	var X, Y, aN, aO, cG, y, cH, H, I, cI, cJ, aP, s, aQ, Z, aR int32
	var aS, aT, J, cK, cL, aa, aU, aV, aW, aX, aY, aZ, ab, a0, cM, a1 int32
	var cN, e, a2, ac, a3, cO, p, K, cP, z, cQ, cR, cS, A, a4, a5 int32
	var a6, cT, a7, a8, a9, ba, L, ad, ae, bb, bc, B, bd, v, o, be int32
	var bf, cU, cV, af, cW, bg, bh, cX, N, bi, bj, bk, cY, C, cZ, bl int32
	var bm, ag, bn, c0, bo, c1, bp, ah, bq, br, bs, ai, c2, c3, c4, c5 int32
	var c6, bt, c7, D, c8, bu, bv, q, bw, c9, bx, da, by, bz, bA, db int32
	var dc, dd, de, bB, bC, aj, bD, bE, O, bF, b, bG, ak, bH, df, bI int32
	var dg, bJ, dh, al, di, bK, am, bL, dj, bM, dk, bN, dl, an, bO, ao int32
	var bP, dm, bQ, dn, bR, do, ap, bS, aq, bT, dp, bU, dq, bV, dr, ar int32
	var ds, as, dt, du, dv, bW, bX, dw, at, bY, au, bZ, dx, b0, dy, b1 int32
	var dz, av, dA, w, dB, E, dC, b2, b3, t, dD, dE, b4, dF, dG, aw int32
	var dH, dI, b5, b6, ax, b7, b8, u, b9, ay, ca, dJ, cb, dK, cc, dL int32
	var az, aA, cd, F, dM, ce, cf, cg, aB, ch, dN, ci, dO, cj, dP, aC int32
	var dQ, dR, dS, dT, ck, dU, cl, dV, cm, cn, g, h, i, j, k, P int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, x int32
	var dW, dX, dY, dZ, d0, d1 int64
	_, _, _, _, _, _ = cZ, c8, de, dC, dI, dT
	cy = m.G0
	c = cy - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	aD = 19619644
	if l5 == aD {
		x = aD
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l6 == 0 {
		goto h
	}
	if l6 == 19619644 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+84)))
	if cA&536870912 != 0 {
		goto h
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cC, 16895431)
	a = m.M
	x = cB
c:
	m.G0 = c + 64
	return x
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + 1
V:
	cD = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	if Q == G {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto X
	}
	S = Q
Y:
	if S != G {
		goto Z
	}
	V = 1
s:
	if V == 0 {
		goto aa
	}
W:
	aK = Fn2333(m, l2)
	a = m.M
	if aK != 0 {
		goto ab
	}
	W = cD
	X = 0
	Y = l2
t:
	aN = 0
	g = aN
	h = aN
	i = W
	j = X
	k = Y
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		goto i
	}
	Fn2323(m, P)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	if k == 0 {
		x = h
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		x = h
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		x = h
		goto c
	}
	Fn2323(m, k)
	a = m.M
	x = h
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aO = 3
	cG = m.G0
	y = cG - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c + 32
	cH = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	if I == cH {
		goto ad
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58]))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59]))) = cJ + -1
	Fn2386(m, I)
	a = m.M
	s = I
ae:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	aQ = aO
	Z = s + 16
	aR = 0
af:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aS + 4
	aT = 1
	J = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aR&aT != 0 {
		aa = aT
		goto ag
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+85))))
	aa = int32(uint32(cL&64) >> 6)
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(Z))) = J
	aV = aQ + -1
	if aV != 0 {
		aQ = aV
		Z = Z + 4
		aR = aa
		goto af
	}
	if aa == 0 {
		e = s
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+3836)))
	aY = aX + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	ab = s + -8
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ab
	a0 = s + -4
	cM = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ | cM&3
	a1 = aW + 3824
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab
	e = s
u:
	m.G0 = y + 16
	if e != 0 {
		goto ai
	}
	a2 = 0
	g = l
	h = a2
	i = a2
	j = d
	k = f
	goto a
v:
	l = Fn1784(m, l4)
	a = m.M
	if l != 0 {
		goto ac
	}
	W = 0
	X = d
	Y = f
	goto t
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = cF
	d = aK
	f = l2
	goto v
aa:
	aL = Fn903(m, l1, l2)
	a = m.M
	if aL == 0 {
		goto aj
	}
	r = l1
	d = l2
	f = aL
	goto v
m:
	V = U
	goto s
X:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aH < 1 {
		U = aG
		goto m
	}
	T = R + 16
	aI = aH
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if cE == G {
		goto al
	}
	aJ = aI + -1
	if aJ == 0 {
		U = aG
		goto m
	}
	T = T + 4
	aI = aJ
	goto ak
am:
	U = base.B2i32(G == 19638760)
	goto m
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aF != 0 {
		S = aF
		goto Y
	}
	goto am
al:
	V = 1
	goto s
aj:
	aM = 0
	W = aM
	X = l2
	Y = aM
	goto t
ai:
	ac = base.B2i32(l6 != 0) & base.B2i32(l6 != 19619644)
	if ac != 1 {
		goto an
	}
	a3 = 0
	cO = Fn3705(m, n, l6, e, a3)
	a = m.M
	switch cO + 1 {
	case 0:
		g = l
		h = a3
		i = e
		j = d
		k = f
		goto a
	default:
	case 2:
		goto f
	}
an:
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	K = c + 60
	cP = m.G0
	z = cP - 16
	m.G0 = z
	cQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cQ == 19655544 {
		goto ao
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cR, 16926775)
	a = m.M
ap:
	B = -1
g:
	m.G0 = z + 16
	if 0 <= B {
		goto aq
	}
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
ar:
	e = 0
	goto u
ad:
	aP = Fn4590(m, 19637168, aO)
	a = m.M
	if aP != 0 {
		s = aP
		goto ae
	}
	goto ar
b:
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
f:
	cm = 19619644
	cn = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < cn {
		g = l
		h = cm
		i = e
		j = d
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = cn + 1
	g = l
	h = cm
	i = e
	j = d
	k = f
	goto a
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bd != 0 {
		goto as
	}
	v = 19619644
at:
	if v == 19619644 {
		goto w
	}
	o = Fn2349(m, v, 19704816)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto x
	}
	Fn2323(m, v)
	a = m.M
x:
	if o != 0 {
		goto au
	}
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
ao:
	cS = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = *(*int32)(unsafe.Add(a, uint32(A+136)))
	if a4 == cS {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if a5 == 0 {
		goto y
	}
	dW = *(*int64)(unsafe.Add(a, uint32(p+24)))
	dX = *(*int64)(unsafe.Add(a, uint32(A+152)))
	if dW != dX {
		goto y
	}
	dY = *(*int64)(unsafe.Add(a, uint32(p+32)))
	dZ = *(*int64)(unsafe.Add(a, uint32(A+144)))
	if dY == dZ {
		ad = a5
		goto z
	}
y:
	a6 = 12
	cT = *(*int32)(unsafe.Add(a, uint32(a4+a6)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a7
	a8 = Fn4680(m, cT, p, z+a6)
	a = m.M
	if a8 < a7 {
		goto aw
	}
	if a8 == 1 {
		goto ax
	}
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 != 0 {
		ad = a9
		goto z
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	B = ba
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto ap
A:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bc {
		B = bb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc + 1
	B = bb
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad
	ae = ad
	goto A
ax:
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	d0 = *(*int64)(unsafe.Add(a, uint32(A+152)))
	*(*int64)(unsafe.Add(a, uint32(p+24))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(A+144)))
	*(*int64)(unsafe.Add(a, uint32(p+32))) = d1
	if L != 0 {
		ae = L
		goto A
	}
	B = 0
	goto g
n:
	bG = 16838532
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bH&64 == ak {
		al = ak
		goto B
	}
	df = Fn9540(m, bG)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if df != bI {
		al = ak
		goto B
	}
	if bH&32 == 0 {
		goto ay
	}
	bJ = b + 20
az:
	dh = Fn9530(m, bJ, bG, bI)
	a = m.M
	al = base.B2i32(dh == 0)
B:
	if al == 0 {
		goto aA
	}
	di = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, di, r, f)
	a = m.M
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(n+3848)))
	if c7 == 0 {
		goto D
	}
	D = Fn4741(m, 19723932)
	a = m.M
	if D == 0 {
		goto D
	}
	c8 = Fn2340(m, D, 19709940, c+60)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto E
	}
	Fn2323(m, D)
	a = m.M
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if q != 0 {
		goto aB
	}
D:
	bw = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = *(*int32)(unsafe.Add(a, uint32(c9+88)))
	if bx == bw {
		by = bw
		goto aC
	}
	da = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = da
aC:
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	if bz == 0 {
		goto b
	}
	O = bz
o:
	bF = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 19619644
	b = O
	goto n
w:
	cY = *(*int32)(unsafe.Add(a, uint32(n+3848)))
	if cY == 0 {
		goto F
	}
	C = Fn4741(m, 19723932)
	a = m.M
	if C == 0 {
		goto F
	}
	cZ = Fn2340(m, C, 19712104, c+60)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto G
	}
	Fn2323(m, C)
	a = m.M
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ag != 0 {
		goto aE
	}
F:
	bn = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bo == bn {
		bp = bn
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	bp = c1
aF:
	if bp == 0 {
		goto p
	}
	goto b
as:
	v = bd
	goto at
au:
	cU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+87))))
	if cV&2 != 0 {
		goto aG
	}
	af = 0
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cW, 16785207)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		g = l
		h = af
		i = e
		j = d
		k = f
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		g = l
		h = af
		i = e
		j = d
		k = f
		goto a
	}
	Fn2323(m, o)
	a = m.M
	g = l
	h = af
	i = e
	j = d
	k = f
	goto a
aG:
	if o == 19619644 {
		goto w
	}
	cX = Fn3706(m, r, d, l4, l5, l3, 16807855, o, c+52, c+60)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if cX != 0 {
		goto aH
	}
	if 1073741823 < N {
		goto H
	}
	bi = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto H
	}
	Fn2323(m, o)
	a = m.M
H:
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
aH:
	if 1073741823 < N {
		goto I
	}
	bj = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto I
	}
	Fn2323(m, o)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bk == 0 {
		goto C
	}
	b = bk
	goto n
aI:
	c6 = Fn3706(m, r, d, l4, l5, l3, 16807874, ai, c+52, c+56)
	a = m.M
	if c6 == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bt != 0 {
		b = bt
		goto n
	}
	goto C
J:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c5, 16785283)
	a = m.M
	g = l
	h = c4
	i = e
	j = d
	k = f
	goto a
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if c3&2 != 0 {
		goto aI
	}
	goto J
p:
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	if bs == 0 {
		goto J
	}
	ai = bs
	goto K
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63]))) = ag
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		ai = ag
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	if br != 0 {
		goto p
	}
	Fn2323(m, ah)
	a = m.M
	goto p
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if db&16 != 0 {
		goto aJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	de = Fn4454(m, dd, 17024162, c+16)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto b
	}
	Fn2323(m, q)
	a = m.M
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
aJ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))) = q
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		O = q
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bE
	if bE != 0 {
		O = q
		goto o
	}
	Fn2323(m, aj)
	a = m.M
	O = q
	goto o
aA:
	bK = 16892375
	am = 0
	bL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bL&64 == am {
		an = am
		goto L
	}
	dj = Fn9540(m, bK)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dj != bM {
		an = am
		goto L
	}
	if bL&32 == 0 {
		goto aK
	}
	bN = b + 20
aL:
	dl = Fn9530(m, bN, bK, bM)
	a = m.M
	an = base.B2i32(dl == 0)
L:
	if an != 0 {
		goto f
	}
	bO = 16801439
	ao = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bP&64 == ao {
		ap = ao
		goto M
	}
	dm = Fn9540(m, bO)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dm != bQ {
		ap = ao
		goto M
	}
	if bP&32 == 0 {
		goto aM
	}
	bR = b + 20
aN:
	do = Fn9530(m, bR, bO, bQ)
	a = m.M
	ap = base.B2i32(do == 0)
M:
	if ap != 0 {
		goto d
	}
	bS = 16868997
	aq = 0
	bT = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bT&64 == aq {
		ar = aq
		goto N
	}
	dp = Fn9540(m, bS)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dp != bU {
		ar = aq
		goto N
	}
	if bT&32 == 0 {
		goto aO
	}
	bV = b + 20
aP:
	dr = Fn9530(m, bV, bS, bU)
	a = m.M
	ar = base.B2i32(dr == 0)
N:
	if ar != 0 {
		goto d
	}
	if ac == 0 {
		goto aQ
	}
	ds = 19571608
	as = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if dt&32 != 0 {
		goto aR
	}
	if as == 19614240 {
		goto aS
	}
	du = Fn2866(m, as, 19614240)
	a = m.M
	if du == 0 {
		goto aT
	}
aS:
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dv, 16789825)
	a = m.M
	at = -1
O:
	if at < 0 {
		g = l
		h = 0
		i = e
		j = d
		k = f
		goto a
	}
aQ:
	bY = 16911917
	au = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bZ&64 == au {
		av = au
		goto P
	}
	dx = Fn9540(m, bY)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dx != b0 {
		av = au
		goto P
	}
	if bZ&32 == 0 {
		goto aU
	}
	b1 = b + 20
aV:
	dz = Fn9530(m, b1, bY, b0)
	a = m.M
	av = base.B2i32(dz == 0)
P:
	if av == 0 {
		goto aW
	}
	if l6 == 0 {
		goto aX
	}
	if l6 != 19619644 {
		aA = l6
		goto q
	}
aX:
	dA = m.G0
	w = dA - 16
	m.G0 = w
	dB = Fn4732(m, n)
	a = m.M
	if dB == 0 {
		goto Q
	}
	E = Fn4741(m, 19723932)
	a = m.M
	if E == 0 {
		goto Q
	}
	dC = Fn2340(m, E, 19717836, w+12)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto R
	}
	Fn2323(m, E)
	a = m.M
R:
	t = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if t != 0 {
		goto aY
	}
Q:
	dD = Fn4469(m)
	a = m.M
	if dD != 0 {
		u = 0
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	u = dE
e:
	m.G0 = w + 16
	if u != 0 {
		aA = u
		goto q
	}
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bJ = dg
	goto az
aK:
	dk = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bN = dk
	goto aL
d:
	ck = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l8 == 19619644 {
		goto aZ
	}
	cl = l8
a0:
	dV = Fn3709(m, dU, r, d, f, l3, l4, l, l7, cl, l5)
	a = m.M
	if dV < 0 {
		g = l
		h = ck
		i = e
		j = d
		k = f
		goto a
	}
	goto f
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bR = dn
	goto aN
aO:
	dq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bV = dq
	goto aP
aR:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
a1:
	bX = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = bX + 1
a2:
	dw = Fn1946(m, l6, e, ds)
	a = m.M
	at = dw
	goto O
aT:
	Fn4503(m, 16937485, 2799)
	a = m.M
	at = -1
	goto O
a3:
	cg = 16792123
	aB = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ch&64 == aB {
		aC = aB
		goto S
	}
	dN = Fn9540(m, cg)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dN != ci {
		aC = aB
		goto S
	}
	if ch&32 == 0 {
		goto a4
	}
	cj = b + 20
a5:
	dP = Fn9530(m, cj, cg, ci)
	a = m.M
	aC = base.B2i32(dP == 0)
S:
	if aC != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dQ
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[66]))
	dT = Fn4454(m, dS, 16962362, c)
	a = m.M
	g = l
	h = dR
	i = e
	j = d
	k = f
	goto a
q:
	cd = 0
	F = Fn2799(m, d, r)
	a = m.M
	dM = Fn3705(m, n, aA, F, 1)
	a = m.M
	if F == cd {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto r
	}
	Fn2323(m, F)
	a = m.M
r:
	switch dM {
	case 0:
		goto d
	case 1:
		goto f
	default:
		g = l
		h = cd
		i = e
		j = d
		k = f
		goto a
	}
aW:
	b9 = 16899927
	ay = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ca&64 == ay {
		az = ay
		goto T
	}
	dJ = Fn9540(m, b9)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dJ != cb {
		az = ay
		goto T
	}
	if ca&32 == 0 {
		goto a6
	}
	cc = b + 20
a7:
	dL = Fn9530(m, cc, b9, cb)
	a = m.M
	az = base.B2i32(dL == 0)
T:
	if az == 0 {
		goto a3
	}
	if ac == 0 {
		goto d
	}
	aA = l6
	goto q
aU:
	dy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	b1 = dy
	goto aV
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b4+87))))
	if dF&32 != 0 {
		goto a8
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	aw = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = Fn4454(m, dH, 17023190, w)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		u = aw
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		u = aw
		goto e
	}
	Fn2323(m, t)
	a = m.M
	u = aw
	goto e
a8:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))) = t
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b8
	if b8 != 0 {
		goto U
	}
	Fn2323(m, ax)
	a = m.M
U:
	u = t
	goto e
a6:
	dK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cc = dK
	goto a7
a4:
	dO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cj = dO
	goto a5
aZ:
	cl = ck
	goto a0
}
func Fn3840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, dQ, i, ad, bC, dR, dS, dT, bD, dU, dV, v, bE, dW, dX, bF int32
	var aG, bG, aH, dY, bH, aI, dZ, ae, aJ, d0, aK, bI, d1, bJ, d2, I int32
	var aL, bK, d3, bL, d4, bM, d5, w, bN, d6, d7, bO, d8, d9, g, ea int32
	var bP, J, eb, ec, aM, ed, aN, af, ee, bQ, ef, aO, eg, bR, K, eh int32
	var ei, aP, ej, aQ, ag, ek, bS, el, bT, bU, em, bV, L, en, eo, aR int32
	var ep, aS, ah, eq, bW, er, bX, bY, es, bZ, et, b0, eu, x, b1, ev int32
	var ew, b2, ex, b3, ey, ai, aT, ez, eA, b4, eB, n, eC, c, eD, b5 int32
	var eE, b6, b7, N, eF, eG, b8, eH, eI, y, aU, eJ, eK, aV, b9, aj int32
	var ak, e, l, ca, cb, cc, aW, eL, O, cd, eM, ce, eN, cf, o, aX int32
	var eO, al, aY, eP, eQ, cg, eR, p, eS, b, am, j, eT, aZ, f, eU int32
	var eV, ch, t, eW, eX, eY, ci, eZ, e0, z, a0, e1, e2, a1, a2, cj int32
	var ck, P, e3, A, cl, a3, a4, a5, cm, cn, co, a6, cp, e4, cq, a7 int32
	var a8, q, cr, e5, e6, Q, e7, cs, ct, an, cu, cv, e8, e9, fa, R int32
	var fb, cw, cx, ao, fc, cy, a9, ba, bb, cz, cA, cB, bc, cC, fd, cD int32
	var bd, be, fe, ff, cE, bf, bg, bh, cF, cG, cH, bi, cI, fg, cJ, bj int32
	var bk, r, cK, fh, fi, S, fj, cL, cM, ap, cN, cO, fk, fl, fm, T int32
	var fn, cP, cQ, aq, fo, B, cR, bl, bm, bn, cS, cT, cU, bo, cV, fp int32
	var cW, bp, bq, s, cX, fq, fr, U, fs, cY, cZ, ar, c0, c1, ft, fu int32
	var fv, V, fw, c2, c3, as, u, fx, fy, fz, c4, fA, fB, C, br, fC int32
	var fD, bs, bt, c5, c6, c7, c8, fE, at, fF, fG, h, D, E, c9, da int32
	var db, dc, au, dd, de, av, fH, fI, d, df, dg, dh, di, fJ, dj, dk int32
	var dl, dm, dn, fK, fL, W, fM, do, dp, aw, ax, dq, dr, ds, dt, X int32
	var fN, fO, du, fP, fQ, F, bu, fR, fS, bv, dv, dw, dx, dy, fT, fU int32
	var Y, fV, dz, dA, ay, dB, dC, dD, Z, fW, fX, dE, fY, fZ, G, bw int32
	var f0, f1, bx, dF, f2, dG, aa, f3, f4, by, f5, bz, az, f6, dH, f7 int32
	var dI, dJ, f8, aA, f9, ga, ab, gb, dK, ac, gc, gd, bA, ge, bB, aB int32
	var gf, dL, gg, dM, dN, aC, dO, dP, aD, gh, gi, k int32
	var aE, aF int64
	_, _, _, _, _, _ = ef, el, er, eT, f7, gg
	H = 0
	dQ = m.G0
	i = dQ - 48
	m.G0 = i
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = ad + 41388
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[67]))))
	if dR == 4 {
		goto at
	}
	dS = Fn5066(m, bC, 1589, bC)
	a = m.M
	if dS < 0 {
		k = H
		goto c
	}
at:
	if l1 != 0 {
		goto au
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = 12
	dU = *(*int32)(unsafe.Add(a, uint32(dT+bD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	dV = m.G0
	v = dV - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	bE = v + bD
	Fn3245(m, bE)
	a = m.M
	dW = Fn3325(m, bE, 17019260, i)
	a = m.M
	if -1 < dW {
		goto av
	}
	Fn3249(m, v+12)
	a = m.M
	bF = 0
aw:
	m.G0 = v + 48
	k = bF
c:
	m.G0 = i + 48
	return k
au:
	aG = Fn5319(m)
	a = m.M
	if aG != 0 {
		goto ax
	}
	aL = 0
ay:
	if aL == 0 {
		goto az
	}
	bK = 0
	if aL < bK {
		k = bK
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = 12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+bL)))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d4
	bM = i + 32
	d5 = m.G0
	w = d5 - 48
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bM
	bN = w + bL
	Fn3245(m, bN)
	a = m.M
	d6 = Fn3325(m, bN, 17019260, bM)
	a = m.M
	if -1 < d6 {
		goto aA
	}
	Fn3249(m, w+12)
	a = m.M
	bO = 0
aB:
	m.G0 = w + 48
	k = bO
	goto c
av:
	dX = Fn3264(m, v+12)
	a = m.M
	bF = dX
	goto aw
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68])))
	g = Fn2349(m, d8, d9)
	a = m.M
	if g != 0 {
		goto aC
	}
	ea = Fn4477(m)
	a = m.M
	bP = Fn5319(m)
	a = m.M
	if bP == 0 {
		goto d
	}
	J = Fn1956(m, bP, 19698520)
	a = m.M
	if J == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+87))))
	if ec&2 == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aM+-1 < 0 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aN = aM<<2 + ed + -4
	af = aM
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ee == l0 {
		goto aE
	}
	bQ = af + -1
	if bQ < 1 {
		goto d
	}
	aN = aN + -4
	af = bQ
	goto aD
ax:
	bG = Fn1956(m, aG, 19698520)
	a = m.M
	if bG != 0 {
		ae = bG
		goto aF
	}
	aH = -1
	dY = Fn4469(m)
	a = m.M
	if dY != 0 {
		I = aH
		goto k
	}
	bH = 0
	aI = Fn1692(m, bH)
	a = m.M
	if aI == bH {
		I = aH
		goto k
	}
	dZ = Fn1960(m, aG, 19698520, aI)
	a = m.M
	if dZ < 0 {
		I = aH
		goto k
	}
	ae = aI
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if aJ+-1 < 0 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	aK = aJ<<2 + d0 + -4
	bI = aJ
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if d1 == l0 {
		I = 1
		goto k
	}
	bJ = bI + -1
	if 1 <= bJ {
		aK = aK + -4
		bI = bJ
		goto aH
	}
aG:
	d2 = Fn1701(m, ae, l0)
	a = m.M
	I = d2 >> 31
k:
	aL = I
	goto ay
aA:
	d7 = Fn3264(m, w+12)
	a = m.M
	bO = d7
	goto aB
aC:
	aO = Fn581(m, g)
	a = m.M
	if -1 < aO {
		goto aI
	}
	eg = Fn4477(m)
	a = m.M
	bR = Fn5319(m)
	a = m.M
	if bR == 0 {
		goto e
	}
	K = Fn1956(m, bR, 19698520)
	a = m.M
	if K == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+87))))
	if ei&2 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aP+-1 < 0 {
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aQ = aP<<2 + ej + -4
	ag = aP
aJ:
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ek == l0 {
		goto aK
	}
	bS = ag + -1
	if bS < 1 {
		goto e
	}
	aQ = aQ + -4
	ag = bS
	goto aJ
aL:
	k = H
	goto c
d:
	Fn4456(m, ea)
	a = m.M
	goto aL
aE:
	ef = Fn1707(m, J, af+-1, af, 0)
	a = m.M
	goto d
aI:
	if aO != 0 {
		goto aM
	}
	em = Fn4477(m)
	a = m.M
	bV = Fn5319(m)
	a = m.M
	if bV == 0 {
		goto f
	}
	L = Fn1956(m, bV, 19698520)
	a = m.M
	if L == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+87))))
	if eo&2 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aR+-1 < 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aS = aR<<2 + ep + -4
	ah = aR
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eq == l0 {
		goto aO
	}
	bW = ah + -1
	if bW < 1 {
		goto f
	}
	aS = aS + -4
	ah = bW
	goto aN
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		k = H
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		k = H
		goto c
	}
	Fn2323(m, g)
	a = m.M
	k = H
	goto c
e:
	Fn4456(m, eg)
	a = m.M
	goto aP
aK:
	el = Fn1707(m, K, ag+-1, ag, 0)
	a = m.M
	goto e
aM:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	ey = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	if aT == ey {
		goto aQ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69]))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70]))) = eA + -1
	n = aT
aR:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n+28))) = 127
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(n+32))) = uint8(eC)
	c = n
aS:
	if c == 0 {
		goto a
	}
	eD = Fn9540(m, b3)
	a = m.M
	b5 = c + 20
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = 0
	b7 = Fn3392(m, c, b3, eD, 1, b6, b6)
	a = m.M
	if -1 < b7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eE
aT:
	if b7 < 0 {
		goto a
	}
	N = 40
	eF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(eF) < uint32(N) {
		goto aU
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < eG-b8 {
		y = b8
		goto D
	}
aU:
	eH = Fn3247(m, c, 1, N)
	a = m.M
	if 0 <= eH {
		goto aV
	}
	b9 = -1
aW:
	if b9 < 0 {
		goto a
	}
	aj = l1 + -1
	ak = 0
aX:
	e = Fn508(m, g, ak)
	a = m.M
	if e == 0 {
		goto a
	}
	l = Fn2349(m, l0, e)
	a = m.M
	if l != 0 {
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb == 0 {
		ab = e
		goto i
	}
a:
	gb = Fn4477(m)
	a = m.M
	dK = Fn5319(m)
	a = m.M
	if dK == 0 {
		goto g
	}
	ac = Fn1956(m, dK, 19698520)
	a = m.M
	if ac == 0 {
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+87))))
	if gd&2 == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bA+-1 < 0 {
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bB = bA<<2 + ge + -4
	aB = bA
aZ:
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gf == l0 {
		goto a0
	}
	dL = aB + -1
	if dL < 1 {
		goto g
	}
	bB = bB + -4
	aB = dL
	goto aZ
a1:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto E
	}
	Fn2323(m, g)
	a = m.M
E:
	es = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = 12
	et = *(*int32)(unsafe.Add(a, uint32(es+bZ)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = et
	b0 = i + 16
	eu = m.G0
	x = eu - 48
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b0
	b1 = x + bZ
	Fn3245(m, b1)
	a = m.M
	ev = Fn3325(m, b1, 17019819, b0)
	a = m.M
	if -1 < ev {
		goto a2
	}
	Fn3249(m, x+12)
	a = m.M
	b2 = 0
a3:
	m.G0 = x + 48
	k = b2
	goto c
f:
	Fn4456(m, em)
	a = m.M
	goto a1
aO:
	er = Fn1707(m, L, ah+-1, ah, 0)
	a = m.M
	goto f
a2:
	ew = Fn3264(m, x+12)
	a = m.M
	b2 = ew
	goto a3
aQ:
	b4 = Fn2579(m, 36)
	a = m.M
	if b4 != 0 {
		n = b4
		goto aR
	}
	eB = Fn4493(m)
	a = m.M
	c = eB
	goto aS
D:
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch eJ + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aU+y<<2))) = N
	aV = y
F:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aV + 1
	b9 = 0
	goto aW
aV:
	eI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = eI
	goto D
a5:
	*(*uint16)(unsafe.Add(a, uint32(aU+y<<1))) = uint16(N)
	aV = y
	goto F
a4:
	*(*uint8)(unsafe.Add(a, uint32(aU+y))) = uint8(N)
	eK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aV = eK
	goto F
i:
	Fn2323(m, ab)
	a = m.M
	goto a
a6:
	Z = 41
	fW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(fW) < uint32(Z) {
		goto a7
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < fX-dE {
		G = dE
		goto G
	}
a7:
	fY = Fn3247(m, c, 1, Z)
	a = m.M
	if 0 <= fY {
		goto a8
	}
	dF = -1
a9:
	if dF < 0 {
		goto a
	}
	f2 = Fn4477(m)
	a = m.M
	dG = Fn5319(m)
	a = m.M
	if dG == 0 {
		goto h
	}
	aa = Fn1956(m, dG, 19698520)
	a = m.M
	if aa == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+87))))
	if f4&2 == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if by+-1 < 0 {
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	bz = by<<2 + f5 + -4
	az = by
ba:
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if f6 == l0 {
		goto bb
	}
	dH = az + -1
	if dH < 1 {
		goto h
	}
	bz = bz + -4
	az = dH
	goto ba
aY:
	cc = l + 4
	aW = *(*int32)(unsafe.Add(a, uint32(cc)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if eL&6 == 0 {
		goto bc
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	cd = O + 41388
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[67]))))
	if eM == 4 {
		goto bd
	}
	ce = 0
	eN = Fn5066(m, cd, 1589, cd)
	a = m.M
	if eN < ce {
		d = ce
		goto j
	}
bd:
	cf = 0
	o = Fn581(m, l)
	a = m.M
	if o < cf {
		d = cf
		goto j
	}
	if o == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	aX = 0
	eO = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[69])))
	if aY == eO {
		goto be
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[69]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[70]))) = eQ + -1
	p = aY
bf:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(p))) = aF
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 127
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(p+32))) = uint8(eS)
	b = p
bg:
	if b == 0 {
		D = aX
		E = aX
		goto I
	}
	am = 0
	j = Fn508(m, l, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
	if j == am {
		D = am
		E = am
		goto I
	}
	eT = base.B2i32(o == 1)
	if o == 1 {
		f = 0
		goto J
	}
	aZ = Fn508(m, l, o+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aZ
	if aZ != 0 {
		f = aZ
		goto J
	}
	h = 0
b:
	D = h
	E = j
I:
	if E == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto m
	}
	Fn2323(m, E)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto n
	}
	Fn2323(m, D)
	a = m.M
n:
	if b == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dd {
		goto o
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	if de != 0 {
		goto o
	}
	Fn2323(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	if fH != 0 {
		goto bh
	}
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69]))) = b
bi:
	d = aX
j:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto L
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto L
	}
	Fn2323(m, l)
	a = m.M
L:
	if d != 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di == 0 {
		ab = e
		goto i
	}
	goto a
l:
	if ch != 0 {
		goto bk
	}
	u = 41
bl:
	if uint32(u) < 1114112 {
		goto bm
	}
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, fx, 17019123)
	a = m.M
	bt = -1
M:
	if bt < 0 {
		h = f
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto N
	}
	Fn2323(m, j)
	a = m.M
N:
	if f == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	fE = Fn3264(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	if fF != 0 {
		goto bn
	}
	fG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69]))) = b
bo:
	d = fE
	goto j
bp:
	cE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	bg = *(*int32)(unsafe.Add(a, uint32(cE+172)))
	if bg != 0 {
		goto bq
	}
	bh = cE
br:
	if bh != bf {
		goto bs
	}
	bk = 1
O:
	if bk == 0 {
		goto bt
	}
	r = Fn3840(m, j, aj)
	a = m.M
	if r == 0 {
		h = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cK != 19646544 {
		goto bu
	}
	fh = Fn3254(m, b, r)
	a = m.M
	ap = fh
q:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto P
	}
	Fn2323(m, r)
	a = m.M
P:
	if ap <= -1 {
		h = f
		goto b
	}
bv:
	if o == 1 {
		goto l
	}
	fo = Fn3257(m, b, 17032464, 2)
	a = m.M
	if fo < 0 {
		h = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	bm = *(*int32)(unsafe.Add(a, uint32(cR+172)))
	if bm != 0 {
		goto bw
	}
	bn = cR
bx:
	if bn != bl {
		goto by
	}
	bq = 1
Q:
	if bq == 0 {
		goto bz
	}
	s = Fn3840(m, B, aj)
	a = m.M
	if s == 0 {
		h = f
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cX != 19646544 {
		goto bA
	}
	fq = Fn3254(m, b, s)
	a = m.M
	ar = fq
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto R
	}
	Fn2323(m, s)
	a = m.M
R:
	if ar <= -1 {
		h = f
		goto b
	}
	goto l
H:
	ff = Fn2334(m, l)
	a = m.M
	d = ff
	goto j
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71])))
	ba = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if ba != 0 {
		goto bB
	}
	bb = aW
bC:
	if bb != a9 {
		goto bD
	}
	be = 1
S:
	if be == 0 {
		goto H
	}
	fe = Fn3840(m, l, aj)
	a = m.M
	d = fe
	goto j
be:
	cg = Fn2579(m, 36)
	a = m.M
	if cg != 0 {
		p = cg
		goto bf
	}
	eR = Fn4493(m)
	a = m.M
	b = eR
	goto bg
J:
	eU = *(*int32)(unsafe.Add(a, uint32(cc)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+84)))
	ch = eV & 33554432
	if ch != 0 {
		goto bE
	}
	t = 40
bF:
	if uint32(t) < 1114112 {
		goto bG
	}
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eW, 17019123)
	a = m.M
	a2 = -1
T:
	if a2 < 0 {
		h = f
		goto b
	}
	if uint32(o) < 3 {
		goto bp
	}
	cj = 2
	if uint32(o) < uint32(cj) {
		goto bH
	}
	ck = cj
bI:
	P = 0
bJ:
	if P == 0 {
		goto bK
	}
	e3 = Fn3257(m, b, 17032464, 2)
	a = m.M
	if e3 < 0 {
		h = f
		goto b
	}
bK:
	A = *(*int32)(unsafe.Add(a, uint32(i+40+P)))
	cl = *(*int32)(unsafe.Add(a, uint32(A+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cl+172)))
	if a4 != 0 {
		goto bL
	}
	a5 = cl
bM:
	if a5 != a3 {
		goto bN
	}
	a8 = 1
U:
	if a8 == 0 {
		goto bO
	}
	q = Fn3840(m, A, aj)
	a = m.M
	if q == 0 {
		h = f
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cr != 19646544 {
		goto bP
	}
	e5 = Fn3254(m, b, q)
	a = m.M
	an = e5
s:
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto V
	}
	Fn2323(m, q)
	a = m.M
V:
	if an <= -1 {
		h = f
		goto b
	}
bQ:
	if P != 0 {
		goto bR
	}
	fc = Fn3257(m, b, 17000610, 5)
	a = m.M
	if fc < 0 {
		h = f
		goto b
	}
bR:
	cy = P + 4
	if ck<<2 != cy {
		P = cy
		goto bJ
	}
	goto l
bE:
	t = 91
	goto bF
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eX) < uint32(t) {
		goto bS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eY-ci {
		z = ci
		goto W
	}
bS:
	eZ = Fn3247(m, b, 1, t)
	a = m.M
	if 0 <= eZ {
		goto bT
	}
	a2 = -1
	goto T
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch e1 + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a0+z<<2))) = t
	a1 = z
X:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a1 + 1
	a2 = 0
	goto T
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	z = e0
	goto W
bV:
	*(*uint16)(unsafe.Add(a, uint32(a0+z<<1))) = uint16(t)
	a1 = z
	goto X
bU:
	*(*uint8)(unsafe.Add(a, uint32(a0+z))) = uint8(t)
	e2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a1 = e2
	goto X
bH:
	ck = o
	goto bI
bO:
	if A != 0 {
		goto bW
	}
	e8 = Fn3257(m, b, 16979853, 6)
	a = m.M
	ao = e8
t:
	if ao < 0 {
		h = f
		goto b
	}
	goto bQ
u:
	a8 = a7
	goto U
bL:
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if co < 1 {
		a7 = cn
		goto u
	}
	a6 = a4 + 16
	cp = co
bX:
	e4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e4 == a3 {
		goto bY
	}
	cq = cp + -1
	if cq == 0 {
		a7 = cn
		goto u
	}
	a6 = a6 + 4
	cp = cq
	goto bX
bZ:
	a7 = base.B2i32(a3 == 19638760)
	goto u
bN:
	cm = *(*int32)(unsafe.Add(a, uint32(a5+128)))
	if cm != 0 {
		a5 = cm
		goto bM
	}
	goto bZ
bY:
	a8 = 1
	goto U
bP:
	if cr == 19610276 {
		e6 = Fn1829(m, b, q, 10, 0)
		a = m.M
		an = e6
		goto s
	}
	Q = Fn2333(m, q)
	a = m.M
	if Q == 0 {
		an = -1
		goto s
	}
	e7 = Fn3254(m, b, Q)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto Y
	}
	Fn2323(m, Q)
	a = m.M
Y:
	an = e7
	goto s
bW:
	e9 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if e9 == 19610276 {
		fa = Fn1829(m, b, A, 10, 0)
		a = m.M
		ao = fa
		goto t
	}
	R = Fn2334(m, A)
	a = m.M
	if R == 0 {
		ao = -1
		goto t
	}
	fb = Fn3254(m, b, R)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto Z
	}
	Fn2323(m, R)
	a = m.M
Z:
	ao = fb
	goto t
v:
	be = bd
	goto S
bB:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if cB < 1 {
		bd = cA
		goto v
	}
	bc = ba + 16
	cC = cB
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fd == a9 {
		goto b1
	}
	cD = cC + -1
	if cD == 0 {
		bd = cA
		goto v
	}
	bc = bc + 4
	cC = cD
	goto b0
b2:
	bd = base.B2i32(a9 == 19638760)
	goto v
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(bb+128)))
	if cz != 0 {
		bb = cz
		goto bC
	}
	goto b2
b1:
	be = 1
	goto S
bt:
	if j != 0 {
		goto b3
	}
	fk = Fn3257(m, b, 16979853, 6)
	a = m.M
	aq = fk
w:
	if aq < 0 {
		h = f
		goto b
	}
	goto bv
x:
	bk = bj
	goto O
bq:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if cH < 1 {
		bj = cG
		goto x
	}
	bi = bg + 16
	cI = cH
b4:
	fg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fg == bf {
		goto b5
	}
	cJ = cI + -1
	if cJ == 0 {
		bj = cG
		goto x
	}
	bi = bi + 4
	cI = cJ
	goto b4
b6:
	bj = base.B2i32(bf == 19638760)
	goto x
bs:
	cF = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if cF != 0 {
		bh = cF
		goto br
	}
	goto b6
b5:
	bk = 1
	goto O
bu:
	if cK == 19610276 {
		fi = Fn1829(m, b, r, 10, 0)
		a = m.M
		ap = fi
		goto q
	}
	S = Fn2333(m, r)
	a = m.M
	if S == 0 {
		ap = -1
		goto q
	}
	fj = Fn3254(m, b, S)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto aa
	}
	Fn2323(m, S)
	a = m.M
aa:
	ap = fj
	goto q
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if fl == 19610276 {
		fm = Fn1829(m, b, j, 10, 0)
		a = m.M
		aq = fm
		goto w
	}
	T = Fn2334(m, j)
	a = m.M
	if T == 0 {
		aq = -1
		goto w
	}
	fn = Fn3254(m, b, T)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto ab
	}
	Fn2323(m, T)
	a = m.M
ab:
	aq = fn
	goto w
bz:
	if B != 0 {
		goto b7
	}
	ft = Fn3257(m, b, 16979853, 6)
	a = m.M
	as = ft
y:
	if as < 0 {
		h = f
		goto b
	}
	goto l
z:
	bq = bp
	goto Q
bw:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if cU < 1 {
		bp = cT
		goto z
	}
	bo = bm + 16
	cV = cU
b8:
	fp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fp == bl {
		goto b9
	}
	cW = cV + -1
	if cW == 0 {
		bp = cT
		goto z
	}
	bo = bo + 4
	cV = cW
	goto b8
ca:
	bp = base.B2i32(bl == 19638760)
	goto z
by:
	cS = *(*int32)(unsafe.Add(a, uint32(bn+128)))
	if cS != 0 {
		bn = cS
		goto bx
	}
	goto ca
b9:
	bq = 1
	goto Q
bA:
	if cX == 19610276 {
		fr = Fn1829(m, b, s, 10, 0)
		a = m.M
		ar = fr
		goto r
	}
	U = Fn2333(m, s)
	a = m.M
	if U == 0 {
		ar = -1
		goto r
	}
	fs = Fn3254(m, b, U)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto ac
	}
	Fn2323(m, U)
	a = m.M
ac:
	ar = fs
	goto r
b7:
	fu = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if fu == 19610276 {
		fv = Fn1829(m, b, B, 10, 0)
		a = m.M
		as = fv
		goto y
	}
	V = Fn2334(m, B)
	a = m.M
	if V == 0 {
		as = -1
		goto y
	}
	fw = Fn3254(m, b, V)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto ad
	}
	Fn2323(m, V)
	a = m.M
ad:
	as = fw
	goto y
bk:
	u = 93
	goto bl
bm:
	fy = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(fy) < uint32(u) {
		goto cb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < fz-c4 {
		C = c4
		goto ae
	}
cb:
	fA = Fn3247(m, b, 1, u)
	a = m.M
	if 0 <= fA {
		goto cc
	}
	bt = -1
	goto M
ae:
	br = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch fC + -1 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(br+C<<2))) = u
	bs = C
af:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bs + 1
	bt = 0
	goto M
cc:
	fB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = fB
	goto ae
ce:
	*(*uint16)(unsafe.Add(a, uint32(br+C<<1))) = uint16(u)
	bs = C
	goto af
cd:
	*(*uint8)(unsafe.Add(a, uint32(br+C))) = uint8(u)
	fD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bs = fD
	goto af
bn:
	Fn2582(m, b)
	a = m.M
	goto bo
K:
	goto bi
bh:
	Fn2582(m, b)
	a = m.M
	goto K
bj:
	if ak == 0 {
		goto ag
	}
	fJ = Fn3257(m, c, 17032464, 2)
	a = m.M
	if -1 < fJ {
		goto ag
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ah
	}
	Fn2323(m, e)
	a = m.M
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto a
	}
	ab = d
	goto i
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dn != 19646544 {
		goto cf
	}
	fK = Fn3254(m, c, e)
	a = m.M
	aw = fK
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < aw {
		goto cg
	}
	if 1073741823 < ax {
		goto ai
	}
	dq = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto ai
	}
	Fn2323(m, e)
	a = m.M
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		ab = d
		goto i
	}
	goto a
cf:
	if dn == 19610276 {
		fL = Fn1829(m, c, e, 10, 0)
		a = m.M
		aw = fL
		goto A
	}
	W = Fn2333(m, e)
	a = m.M
	if W == 0 {
		aw = -1
		goto A
	}
	fM = Fn3254(m, c, W)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp != 0 {
		goto aj
	}
	Fn2323(m, W)
	a = m.M
aj:
	aw = fM
	goto A
cg:
	if 1073741823 < ax {
		goto ak
	}
	dt = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ak
	}
	Fn2323(m, e)
	a = m.M
ak:
	X = 61
	fN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(fN) < uint32(X) {
		goto ch
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	du = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < fO-du {
		F = du
		goto al
	}
ch:
	fP = Fn3247(m, c, 1, X)
	a = m.M
	if 0 <= fP {
		goto ci
	}
	dv = -1
cj:
	if -1 < dv {
		goto ck
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx == 0 {
		ab = d
		goto i
	}
	goto a
ck:
	dy = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dy != 19646544 {
		goto cl
	}
	fT = Fn3254(m, c, d)
	a = m.M
	ay = fT
B:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto am
	}
	Fn2323(m, d)
	a = m.M
am:
	if ay < 0 {
		goto a
	}
	dD = ak + 1
	if dD != aO {
		ak = dD
		goto aX
	}
	goto a6
al:
	bu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch fR + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bu+F<<2))) = X
	bv = F
an:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bv + 1
	dv = 0
	goto cj
ci:
	fQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	F = fQ
	goto al
cn:
	*(*uint16)(unsafe.Add(a, uint32(bu+F<<1))) = uint16(X)
	bv = F
	goto an
cm:
	*(*uint8)(unsafe.Add(a, uint32(bu+F))) = uint8(X)
	fS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bv = fS
	goto an
cl:
	if dy == 19610276 {
		fU = Fn1829(m, c, d, 10, 0)
		a = m.M
		ay = fU
		goto B
	}
	Y = Fn2333(m, d)
	a = m.M
	if Y == 0 {
		ay = -1
		goto B
	}
	fV = Fn3254(m, c, Y)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	if dA != 0 {
		goto ao
	}
	Fn2323(m, Y)
	a = m.M
ao:
	ay = fV
	goto B
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch f0 + -1 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+G<<2))) = Z
	bx = G
ap:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bx + 1
	dF = 0
	goto a9
a8:
	fZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = fZ
	goto G
cp:
	*(*uint16)(unsafe.Add(a, uint32(bw+G<<1))) = uint16(Z)
	bx = G
	goto ap
co:
	*(*uint8)(unsafe.Add(a, uint32(bw+G))) = uint8(Z)
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bx = f1
	goto ap
cq:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto aq
	}
	Fn2323(m, g)
	a = m.M
aq:
	f8 = Fn3264(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	if f9 != 0 {
		goto cr
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69]))) = c
cs:
	k = f8
	goto c
h:
	Fn4456(m, f2)
	a = m.M
	goto cq
bb:
	f7 = Fn1707(m, aa, az+-1, az, 0)
	a = m.M
	goto h
cr:
	Fn2582(m, c)
	a = m.M
	goto cs
ct:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ar
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ar
	}
	Fn2323(m, g)
	a = m.M
ar:
	if c == 0 {
		goto as
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dP
	if dP != 0 {
		goto C
	}
	Fn2323(m, aC)
	a = m.M
C:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	gh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[70])))
	if gh != 0 {
		goto cu
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c))) = gi
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69]))) = c
cv:
	k = 0
	goto c
g:
	Fn4456(m, gb)
	a = m.M
	goto ct
a0:
	gg = Fn1707(m, ac, aB+-1, aB, 0)
	a = m.M
	goto g
as:
	goto cv
cu:
	Fn2582(m, c)
	a = m.M
	goto as
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, a0, f, v, ab, a1, N, ac, a2, a3, a4, a5, a6, Y, a7 int32
	var a8, ad, a9, ba, O, bb, r, bc, w, bd, be, ae, af, P, bf, x int32
	var ag, k, ah, bg, bh, ai, aj, Q, bi, s, bj, y, bk, bl, ak, al int32
	var R, bm, h, bn, z, bo, bp, am, an, bq, A, br, bs, ao, ap, aq int32
	var l, ar, bt, bu, as, at, S, bv, e, bw, B, bx, by, au, av, bz int32
	var C, bA, bB, aw, ax, bC, D, bD, bE, ay, az, bF, E, bG, bH, aA int32
	var aB, T, bI, F, aC, n, aD, bJ, bK, aE, aF, U, bL, i, bM, G int32
	var bN, bO, aG, aH, aI, o, aJ, bP, bQ, aK, aL, V, bR, t, bS, H int32
	var bT, bU, aM, aN, p, q, b, bV, I, bW, bX, aO, aP, bY, J, bZ int32
	var b0, aQ, aR, b1, K, b2, b3, aS, aT, b4, L, b5, b6, aU, aV, c int32
	var d, aW, aX, g, j, u, W, aY, aZ, X int32
	_, _ = a5, a9
	if l1 == 0 {
		return 19619644
	}
	Z = 16855291
	aa = 0
	a0 = m.G0
	f = a0 - 112
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(v+788)))
	if uint32(ab) <= uint32(f) {
		Y = aa
		goto h
	}
	if uint32(f) < uint32(ab+-16384) {
		Y = aa
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if uint32(f) < uint32(a1) {
		goto s
	}
	N = v + 44
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if ac != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(v+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	a3 = base.I32_div_s(a2-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	a5 = Fn4459(m, v, a4, 16832682, f+16)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 + -1
t:
	Y = base.B2i32(ac == 0)
h:
	m.G0 = f + 112
	if Y != 0 {
		return 0
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ba + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	default:
		b = 0
	}
b:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	I = Fn1784(m, bV)
	a = m.M
	if I == 0 {
		g = b
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bX = Fn2355(m, b, bW, I)
	a = m.M
	if bX < 0 {
		c = b
		d = I
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	if aP != 0 {
		goto i
	}
	Fn2323(m, I)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	J = Fn1784(m, bY)
	a = m.M
	if J == 0 {
		g = b
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b0 = Fn2355(m, b, bZ, J)
	a = m.M
	if b0 < 0 {
		c = b
		d = J
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		goto j
	}
	Fn2323(m, J)
	a = m.M
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	K = Fn1784(m, b1)
	a = m.M
	if K == 0 {
		g = b
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	b3 = Fn2355(m, b, b2, K)
	a = m.M
	if b3 < 0 {
		c = b
		d = K
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto k
	}
	Fn2323(m, K)
	a = m.M
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	L = Fn1784(m, b4)
	a = m.M
	if L == 0 {
		g = b
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	b6 = Fn2355(m, b, b5, L)
	a = m.M
	if b6 < 0 {
		c = b
		d = L
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	if aV != 0 {
		goto l
	}
	Fn2323(m, L)
	a = m.M
l:
	X = b
g:
	return X
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(v+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	a8 = base.I32_div_s(a7-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	ad = f + 32
	a9 = Fn9512(m, ad, 80, 16832638, f)
	a = m.M
	Fn5245(m, 16868904, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 0
	if u == W {
		X = W
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		X = W
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		X = W
		goto g
	}
	Fn2323(m, u)
	a = m.M
	return 0
d:
	u = j
	goto f
c:
	j = g
	goto d
a:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		u = c
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		u = c
		goto f
	}
	Fn2323(m, d)
	a = m.M
	u = c
	goto f
e:
	Fn2323(m, q)
	a = m.M
	b = p
	goto b
B:
	V = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	t = Fn2865(m, bR, V, V)
	a = m.M
	if t == V {
		j = V
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = Fn3824(m, l0, bS, 1602)
	a = m.M
	if H == 0 {
		g = t
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bU = Fn2355(m, t, bT, H)
	a = m.M
	if bU == -1 {
		c = t
		d = H
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		b = t
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		b = t
		goto b
	}
	p = t
	q = H
	goto e
A:
	U = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	i = Fn2865(m, bL, U, U)
	a = m.M
	if i == U {
		j = U
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = Fn3862(m, l0, bM)
	a = m.M
	if G == 0 {
		g = i
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	bO = Fn2355(m, i, bN, G)
	a = m.M
	if bO == -1 {
		c = i
		d = G
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	if aH != 0 {
		goto m
	}
	Fn2323(m, G)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aI != 0 {
		goto C
	}
	o = 19619644
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
E:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	bQ = Fn2355(m, i, bP, o)
	a = m.M
	if bQ == -1 {
		c = i
		d = o
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		b = i
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL == 0 {
		p = i
		q = o
		goto e
	}
	b = i
	goto b
z:
	T = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	F = Fn2865(m, bI, T, T)
	a = m.M
	if F == T {
		j = T
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 0 {
		goto F
	}
	n = 19619644
G:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	bK = Fn2355(m, F, bJ, n)
	a = m.M
	if bK == -1 {
		c = F
		d = n
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		b = F
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF == 0 {
		p = F
		q = n
		goto e
	}
	b = F
	goto b
y:
	S = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	e = Fn2865(m, bv, S, S)
	a = m.M
	if e == S {
		j = S
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = Fn3825(m, l0, bw)
	a = m.M
	if B == 0 {
		g = e
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+656)))
	by = Fn2355(m, e, bx, B)
	a = m.M
	if by == -1 {
		c = e
		d = B
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto n
	}
	Fn2323(m, B)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	C = Fn3824(m, l0, bz, 1602)
	a = m.M
	if C == 0 {
		g = e
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bB = Fn2355(m, e, bA, C)
	a = m.M
	if bB == -1 {
		c = e
		d = C
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto o
	}
	Fn2323(m, C)
	a = m.M
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = Fn3824(m, l0, bC, 1599)
	a = m.M
	if D == 0 {
		g = e
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+808)))
	bE = Fn2355(m, e, bD, D)
	a = m.M
	if bE == -1 {
		c = e
		d = D
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		goto p
	}
	Fn2323(m, D)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	E = Fn3824(m, l0, bF, 1602)
	a = m.M
	if E == 0 {
		g = e
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+812)))
	bH = Fn2355(m, e, bG, E)
	a = m.M
	if bH == -1 {
		c = e
		d = E
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		b = e
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB == 0 {
		p = e
		q = E
		goto e
	}
	b = e
	goto b
x:
	R = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	h = Fn2865(m, bm, R, R)
	a = m.M
	if h == R {
		j = R
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = Fn3824(m, l0, bn, 1592)
	a = m.M
	if z == 0 {
		g = h
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	bp = Fn2355(m, h, bo, z)
	a = m.M
	if bp == -1 {
		c = h
		d = z
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto q
	}
	Fn2323(m, z)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	A = Fn3824(m, l0, bq, 1602)
	a = m.M
	if A == 0 {
		g = h
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bs = Fn2355(m, h, br, A)
	a = m.M
	if bs == -1 {
		c = h
		d = A
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	if ap != 0 {
		goto r
	}
	Fn2323(m, A)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aq != 0 {
		goto I
	}
	l = 19619644
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+900)))
	bu = Fn2355(m, h, bt, l)
	a = m.M
	if bu == -1 {
		c = h
		d = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		b = h
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at == 0 {
		p = h
		q = l
		goto e
	}
	b = h
	goto b
w:
	Q = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	s = Fn2865(m, bi, Q, Q)
	a = m.M
	if s == Q {
		j = Q
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = Fn3824(m, l0, bj, 1602)
	a = m.M
	if y == 0 {
		g = s
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bl = Fn2355(m, s, bk, y)
	a = m.M
	if bl == -1 {
		c = s
		d = y
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ak {
		b = s
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al == 0 {
		p = s
		q = y
		goto e
	}
	b = s
	goto b
v:
	P = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	x = Fn2865(m, bf, P, P)
	a = m.M
	if x == P {
		j = P
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag != 0 {
		goto L
	}
	k = 19619644
M:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
N:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	bh = Fn2355(m, x, bg, k)
	a = m.M
	if bh == -1 {
		c = x
		d = k
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		b = x
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj == 0 {
		p = x
		q = k
		goto e
	}
	b = x
	goto b
u:
	O = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	r = Fn2865(m, bb, O, O)
	a = m.M
	if r == O {
		j = O
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = Fn3825(m, l0, bc)
	a = m.M
	if w == 0 {
		g = r
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	be = Fn2355(m, r, bd, w)
	a = m.M
	if be == -1 {
		c = r
		d = w
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		b = r
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af == 0 {
		p = r
		q = w
		goto e
	}
	b = r
	goto b
L:
	k = ag
	goto M
I:
	l = aq
	goto J
F:
	n = aC
	goto G
C:
	o = aI
	goto D
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dn, k, aw, do, dp, z, ax, dq, v, dr, ds, dt, du, dv, dw, dx int32
	var dy, aY, dz, dA, dB, dC, dD, c, aZ, dE, ay, dF, w, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, a0, dO, dP, dQ, dR, dS, b, a1, dT, dU, az int32
	var dV, x, dW, dX, dY, dZ, d0, d1, d2, d3, a2, d4, d5, d6, d7, d8 int32
	var d, d9, a3, aA, a4, ea, aB, eb, ec, T, ed, U, V, a5, a6, W int32
	var a7, ee, a8, X, a9, ba, bb, I, ef, Y, aC, eg, eh, bc, bd, be int32
	var ei, bf, ej, bg, E, ek, el, em, bh, Z, bi, en, J, bj, bk, eo int32
	var ep, aD, eq, bl, bm, K, er, aa, aE, es, et, bn, bo, bp, eu, bq int32
	var ev, br, F, ew, ex, ey, bs, ab, bt, ez, L, bu, bv, eA, eB, aF int32
	var eC, bw, ac, i, e, eD, eE, eF, eG, aG, bx, aH, by, ad, eH, ae int32
	var af, bz, bA, ag, bB, eI, bC, ah, bD, bE, bF, j, l, eJ, eK, eL int32
	var eM, ai, bG, bH, N, r, bI, bJ, bK, bL, bM, bN, A, eN, aj, eO int32
	var ak, eP, al, eQ, aI, G, bO, bP, bQ, bR, aJ, bS, bT, bU, aK, bV int32
	var bW, eR, O, bX, eS, eT, eU, bY, B, f, eV, P, aL, bZ, eW, eX int32
	var eY, eZ, e0, e1, b0, e2, b1, e3, b2, e4, am, e5, an, e6, b3, ao int32
	var e7, aM, H, b4, b5, b6, b7, aN, b8, b9, ca, aO, cb, cc, e8, Q int32
	var R, cd, e9, fa, fb, fc, ce, cf, fd, cg, ch, fe, C, ci, cj, ck int32
	var cl, cm, cn, ff, co, aP, fg, fh, cp, cq, cr, cs, ct, cu, cv, fi int32
	var fj, aQ, aR, cw, cx, s, t, u, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, n, o, p, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, fk int32
	var cS, ap, cT, cU, fl, aS, y, S, cV, cW, cX, aq, cY, cZ, c0, c1 int32
	var aT, c2, c3, D, aU, ar, fm, as, at, c4, c5, au, c6, fn, c7, av int32
	var c8, c9, aV, da, db, dc, dd, de, df, g, h, dg, dh, di, dj, dk int32
	var dl, dm, aW, aX, q int32
	_, _, _, _, _, _ = dv, dC, dK, dR, d0, d7
	dn = m.G0
	k = dn - 32
	m.G0 = k
	if uint32(l2) < 2 {
		goto af
	}
	aw = 0
	do = Fn4626(m, 16784315, l2, aw, 1)
	a = m.M
	if do == aw {
		q = aw
		goto b
	}
af:
	if l2 < 1 {
		z = 0
		goto ag
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = dp
ag:
	ax = 19721952
	dq = m.G0
	v = dq - 32
	m.G0 = v
	dr = *(*int32)(unsafe.Add(a, _consts[73]))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+87))))
	if ds&16 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = Fn4454(m, du, 17030080, v)
	a = m.M
	c = dt
C:
	m.G0 = v + 32
	if c != 0 {
		goto ai
	}
	q = 0
b:
	m.G0 = k + 32
	return q
ai:
	if c != 19619644 {
		goto aj
	}
	aZ = 0
	dE = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4467(m, dE, 16864061)
	a = m.M
	g = aZ
	h = aZ
a:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto D
	}
	Fn2323(m, c)
	a = m.M
D:
	if g == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	if h != 0 {
		goto ak
	}
	q = 0
	goto b
ah:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(dy+3840)))
	if aY == 0 {
		dz = *(*int32)(unsafe.Add(a, _consts[66]))
		Fn4467(m, dz, 16899179)
		a = m.M
		c = dw
		goto C
	}
	dA = Fn1954(m, aY, ax, v+28)
	a = m.M
	if dA != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ax
	dB = *(*int32)(unsafe.Add(a, _consts[66]))
	dC = Fn4454(m, dB, 16946412, v+16)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	c = dD
	goto C
p:
	Fn2323(m, aX)
	a = m.M
	q = aW
	goto b
aj:
	ay = 19721980
	dF = m.G0
	w = dF - 32
	m.G0 = w
	dG = *(*int32)(unsafe.Add(a, _consts[74]))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+87))))
	if dH&16 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = Fn4454(m, dJ, 17030080, w)
	a = m.M
	b = dI
E:
	m.G0 = w + 32
	if b == 0 {
		a1 = 0
		g = a1
		h = a1
		goto a
	}
	if b != 19619644 {
		goto an
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4467(m, dU, 16784405)
	a = m.M
	g = 19619644
	h = dT
	goto a
am:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dN+3840)))
	if a0 == 0 {
		dO = *(*int32)(unsafe.Add(a, _consts[66]))
		Fn4467(m, dO, 16899179)
		a = m.M
		b = dL
		goto E
	}
	dP = Fn1954(m, a0, ay, w+28)
	a = m.M
	if dP != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ay
	dQ = *(*int32)(unsafe.Add(a, _consts[66]))
	dR = Fn4454(m, dQ, 16946412, w+16)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(w)+28))
	b = dS
	goto E
an:
	az = 19721924
	dV = m.G0
	x = dV - 32
	m.G0 = x
	dW = *(*int32)(unsafe.Add(a, _consts[75]))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+87))))
	if dX&16 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = Fn4454(m, dZ, 17030080, x)
	a = m.M
	d = dY
F:
	m.G0 = x + 32
	if d == 0 {
		g = b
		h = 0
		goto a
	}
	if d != 19619644 {
		goto aq
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4467(m, d9, 16835503)
	a = m.M
	g = b
	h = 19619644
	goto a
ap:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d3+3840)))
	if a2 == 0 {
		d4 = *(*int32)(unsafe.Add(a, _consts[66]))
		Fn4467(m, d4, 16899179)
		a = m.M
		d = d1
		goto F
	}
	d5 = Fn1954(m, a2, az, x+28)
	a = m.M
	if d5 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d6 = *(*int32)(unsafe.Add(a, _consts[66]))
	d7 = Fn4454(m, d6, 16946412, x+16)
	a = m.M
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d = d8
	goto F
aq:
	if z != 0 {
		goto as
	}
	a3 = 19619644
at:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a3
	aA = 16
	a4 = k + aA
	ea = m.G0
	aB = ea - aA
	m.G0 = aB
	eb = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a4
	ec = Fn5582(m, eb, 16784206, 16963679, a4)
	a = m.M
	m.G0 = aB + aA
	if ec < 0 {
		g = b
		h = d
		goto a
	}
	T = 0
	ed = m.G0
	U = ed - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = d
	V = Fn920(m, 19712252, U+12, -2147483647, T)
	a = m.M
	if V != 0 {
		goto au
	}
	W = -1
q:
	m.G0 = U + 16
	if -1 < W {
		goto l
	}
	a7 = 0
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = ee + 88
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if X == a7 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ba
	if ba != 0 {
		goto l
	}
	Fn2323(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c
	bb = 0
	I = Fn920(m, 19711984, k+28, -2147483647, bb)
	a = m.M
	if I == bb {
		goto f
	}
	ef = m.G0
	Y = ef - 16
	m.G0 = Y
	aC = Fn1789(m, I, Y+12)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if eg == 0 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, eh, 16876685)
	a = m.M
av:
	m.G0 = Y + 16
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto G
	}
	Fn2323(m, I)
	a = m.M
G:
	if -1 < aC {
		goto aw
	}
	be = 0
	ei = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if bf == be {
		bg = be
		goto ax
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = ej
ax:
	if bg != 0 {
		g = b
		h = d
		goto a
	}
aw:
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if -1 < ek {
		goto ay
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)+56))
	Z = el
H:
	if -1 < Z {
		bi = Z
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 8
	bi = -1
az:
	if aC != bi {
		goto c
	}
	en = m.G0
	J = en - 32
	m.G0 = J
	bj = Fn9199(m, aC, J+8)
	a = m.M
	if bj != 0 {
		aD = bj
		goto r
	}
	bk = 59
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if eo != 2 {
		aD = bk
		goto r
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ep&36 != 0 {
		aD = bk
		goto r
	}
	bl = 1
aA:
	m.G0 = J + 32
	if bl == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = b
	bm = 0
	K = Fn920(m, 19711984, k+28, -2147483647, bm)
	a = m.M
	if K == bm {
		goto f
	}
	er = m.G0
	aa = er - 16
	m.G0 = aa
	aE = Fn1789(m, K, aa+12)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if es == 0 {
		goto aB
	}
	et = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, et, 16876685)
	a = m.M
aB:
	m.G0 = aa + 16
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto I
	}
	Fn2323(m, K)
	a = m.M
I:
	if -1 < aE {
		goto aC
	}
	bp = 0
	eu = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = *(*int32)(unsafe.Add(a, uint32(eu+88)))
	if bq == bp {
		br = bp
		goto aD
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = ev
aD:
	if br != 0 {
		g = b
		h = d
		goto a
	}
aC:
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	ew = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if -1 < ew {
		goto aE
	}
	ex = *(*int32)(unsafe.Add(a, uint32(F)+56))
	ab = ex
J:
	if -1 < ab {
		bt = ab
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 8
	bt = -1
aF:
	if aE != bt {
		goto c
	}
	ez = m.G0
	L = ez - 32
	m.G0 = L
	bu = Fn9199(m, aE, L+8)
	a = m.M
	if bu != 0 {
		aF = bu
		goto s
	}
	bv = 59
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if eA != 2 {
		aF = bv
		goto s
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if eB&36 != 0 {
		aF = bv
		goto s
	}
	bw = 1
aG:
	m.G0 = L + 32
	if bw == 0 {
		goto c
	}
	ac = 0
	i = Fn2349(m, c, 19710824)
	a = m.M
	if i == ac {
		goto K
	}
	e = Fn2349(m, c, 19711096)
	a = m.M
	if e == 0 {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD+87))))
	if eE&16 != 0 {
		goto aH
	}
	n = e
	o = ac
	p = 0
e:
	if i == 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto t
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto t
	}
	Fn2323(m, i)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto u
	}
	Fn2323(m, p)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto v
	}
	Fn2323(m, n)
	a = m.M
v:
	if o == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	cR = 0
	fk = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = fk + 88
	ap = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR
	if ap == cR {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		goto c
	}
	Fn2323(m, ap)
	a = m.M
c:
	if z == 0 {
		goto aI
	}
	if b != 0 {
		goto aJ
	}
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fl, 16902401)
	a = m.M
	aU = -1
L:
	if aU != 0 {
		g = b
		h = d
		goto a
	}
aI:
	ar = 0
	fm = m.G0
	as = fm - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b
	at = Fn920(m, 19712252, as+12, -2147483647, ar)
	a = m.M
	if at != 0 {
		goto aK
	}
	au = -1
w:
	m.G0 = as + 16
	if -1 < au {
		goto m
	}
	c6 = 0
	fn = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = fn + 88
	av = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6
	if av == c6 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c9
	if c9 != 0 {
		goto m
	}
	Fn2323(m, av)
	a = m.M
m:
	aV = Fn1422(m, c, -1)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto M
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto M
	}
	Fn2323(m, c)
	a = m.M
M:
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	if dd != 0 {
		goto N
	}
	Fn2323(m, b)
	a = m.M
N:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		q = aV
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df == 0 {
		aW = aV
		aX = d
		goto p
	}
	q = aV
	goto b
as:
	a3 = z
	goto at
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		W = T
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	if a6 != 0 {
		W = T
		goto q
	}
	Fn2323(m, V)
	a = m.M
	W = T
	goto q
ay:
	em = Fn9469(m, E)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if em == 0 {
		Z = bh
		goto H
	}
	Fn9470(m, E)
	a = m.M
	Z = bh
	goto H
r:
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aD
	bl = eq
	goto aA
aE:
	ey = Fn9469(m, F)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if ey == 0 {
		ab = bs
		goto J
	}
	Fn9470(m, F)
	a = m.M
	ab = bs
	goto J
s:
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = aF
	bw = eC
	goto aG
K:
	cI = 0
	n = cI
	o = ac
	p = cI
	goto e
aH:
	eF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+87))))
	if eG&16 == 0 {
		n = e
		o = ac
		p = 0
		goto e
	}
	aG = 0
	bx = Fn3380(m, i, aG)
	a = m.M
	if bx == 0 {
		cw = aG
		goto O
	}
	aH = 0
	by = Fn3380(m, e, aH)
	a = m.M
	if by == 0 {
		s = aH
		t = aH
		u = aG
		goto g
	}
	ad = 0
	eH = m.G0
	ae = eH - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b
	af = Fn920(m, 19712252, ae+12, -2147483647, ad)
	a = m.M
	if af != 0 {
		goto aL
	}
	ag = -1
x:
	m.G0 = ae + 16
	if -1 < ag {
		goto n
	}
	bB = 0
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = eI + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	if ah == bB {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bE
	if bE != 0 {
		goto n
	}
	Fn2323(m, ah)
	a = m.M
n:
	if z != 0 {
		goto aM
	}
	bY = 17038680
	B = 0
aN:
	f = Fn499(m, E, F, bY)
	a = m.M
	if f != 0 {
		goto aO
	}
	eV = 0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = P + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bZ&16 == eV {
		goto aP
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW & -17
	Fn4587(m, P)
	a = m.M
aP:
	if bZ&8 == 0 {
		goto P
	}
	eX = Fn4669(m, P)
	a = m.M
	if 0 <= eX {
		goto P
	}
Q:
	b0 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b1 = *(*int32)(unsafe.Add(a, uint32(e2+88)))
	if b1 == b0 {
		b2 = b0
		goto aQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = e3
aQ:
	if b2 == 0 {
		goto aR
	}
	aQ = B
	aR = 0
R:
	s = aQ
	t = 0
	u = aR
g:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto S
	}
	Fn2323(m, i)
	a = m.M
S:
	if t == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto y
	}
	Fn2323(m, t)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto T
	}
	Fn2323(m, e)
	a = m.M
T:
	if u == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto z
	}
	Fn2323(m, u)
	a = m.M
z:
	if s == 0 {
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cH
	if cH != 0 {
		goto A
	}
	Fn2323(m, s)
	a = m.M
A:
	g = b
	h = d
	goto a
O:
	cx = 0
	s = cx
	t = cx
	u = cw
	goto g
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		ag = ad
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bA
	if bA != 0 {
		ag = ad
		goto x
	}
	Fn2323(m, af)
	a = m.M
	ag = ad
	goto x
aM:
	bF = 0
	j = Fn2349(m, b, 19710824)
	a = m.M
	if j == 0 {
		n = e
		o = bF
		p = 0
		goto e
	}
	l = Fn2349(m, b, 19711096)
	a = m.M
	if l == 0 {
		n = e
		o = bF
		p = j
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+87))))
	if eK&16 == 0 {
		n = e
		o = l
		p = j
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l+4)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL+87))))
	if eM&16 == 0 {
		n = e
		o = l
		p = j
		goto e
	}
	ai = 0
	bG = Fn3380(m, j, ai)
	a = m.M
	if bG == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	bH = Fn3380(m, l, 0)
	a = m.M
	if bH == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	N = Fn2333(m, z)
	a = m.M
	if N == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	r = Fn3357(m, N, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto U
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto U
	}
	Fn2323(m, j)
	a = m.M
U:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto V
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto V
	}
	Fn2323(m, l)
	a = m.M
V:
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		goto W
	}
	Fn2323(m, N)
	a = m.M
W:
	if r == 0 {
		cw = 0
		goto O
	}
	A = r + 16
	if A&3 == 0 {
		G = A
		goto h
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if eN != 0 {
		goto aS
	}
	bX = A - A
aT:
	eS = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bX == eS {
		bY = A
		B = r
		goto aN
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eU, 16808353)
	a = m.M
	aQ = r
	aR = eT
	goto R
i:
	bX = O - A
	goto aT
h:
	bO = G + -5
	bP = G + -4
aU:
	bQ = 4
	bR = bO + bQ
	aJ = bP + bQ
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bT = -2139062144
	if (16843008-bS|bS)&bT == bT {
		bO = bR
		bP = aJ
		goto aU
	}
	bU = bR
	aK = aJ
aV:
	bV = 1
	bW = bU + bV
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eR != 0 {
		bU = bW
		aK = aK + bV
		goto aV
	}
	O = bW
	goto i
aS:
	aj = r + 17
	if aj&3 == 0 {
		G = aj
		goto h
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eO == 0 {
		O = aj
		goto i
	}
	ak = r + 18
	if ak&3 == 0 {
		G = ak
		goto h
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eP == 0 {
		O = ak
		goto i
	}
	al = r + 19
	if al&3 == 0 {
		G = al
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eQ == 0 {
		O = al
		goto i
	}
	aI = r + 20
	if aI&3 != 0 {
		O = aI
		goto i
	}
	G = aI
	goto h
aR:
	cv = 0
	fi = *(*int32)(unsafe.Add(a, _consts[78]))
	fj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, fj, fi, cv)
	a = m.M
	aQ = B
	aR = cv
	goto R
aO:
	if f&3 == 0 {
		H = f
		goto j
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e4 != 0 {
		goto aW
	}
	R = f - f
aX:
	if R != 0 {
		goto aY
	}
	cd = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[79]))
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, fa, e9, cd)
	a = m.M
	C = cd
X:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto Y
	}
	Fn2323(m, i)
	a = m.M
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto Z
	}
	Fn2323(m, e)
	a = m.M
Z:
	if B == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto B
	}
	Fn2323(m, B)
	a = m.M
B:
	Fn2582(m, f)
	a = m.M
	if C == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	ff = m.G0
	co = 16
	aP = ff - co
	m.G0 = aP
	fg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = k
	fh = Fn5582(m, fg, 16791930, 16963679, k)
	a = m.M
	m.G0 = aP + co
	if fh < 0 {
		g = b
		h = d
		goto a
	}
aZ:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	Fn2323(m, c)
	a = m.M
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	if cs != 0 {
		goto ab
	}
	Fn2323(m, b)
	a = m.M
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		q = C
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu == 0 {
		aW = C
		aX = d
		goto p
	}
	q = C
	goto b
P:
	eY = *(*int32)(unsafe.Add(a, uint32(P+8)))
	eZ = Fn5362(m)
	a = m.M
	if eZ == 0 {
		goto ac
	}
	e0 = Fn5336(m)
	a = m.M
	if eY != e0 {
		goto ac
	}
	e1 = Fn7546(m, P)
	a = m.M
	if !(0 <= e1) {
		goto Q
	}
ac:
	goto Q
aY:
	if -1 < R {
		goto a0
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, fc, 16876194)
	a = m.M
	C = fb
	goto X
k:
	R = Q - f
	goto aX
j:
	b4 = H + -5
	b5 = H + -4
a1:
	b6 = 4
	b7 = b4 + b6
	aN = b5 + b6
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b9 = -2139062144
	if (16843008-b8|b8)&b9 == b9 {
		b4 = b7
		b5 = aN
		goto a1
	}
	ca = b7
	aO = aN
a2:
	cb = 1
	cc = ca + cb
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if e8 != 0 {
		ca = cc
		aO = aO + cb
		goto a2
	}
	Q = cc
	goto k
aW:
	am = f + 1
	if am&3 == 0 {
		H = am
		goto j
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if e5 == 0 {
		Q = am
		goto k
	}
	an = f + 2
	if an&3 == 0 {
		H = an
		goto j
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if e6 == 0 {
		Q = an
		goto k
	}
	b3 = 3
	ao = f + b3
	if ao&b3 == 0 {
		H = ao
		goto j
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if e7 == 0 {
		Q = ao
		goto k
	}
	aM = f + 4
	if aM&3 != 0 {
		Q = aM
		goto k
	}
	H = aM
	goto j
a0:
	ce = R + -1
	if ce != 0 {
		goto a3
	}
	ch = 0
a4:
	fe = Fn3339(m, f, ch, bx, by)
	a = m.M
	C = fe
	goto X
a3:
	cf = R + -2
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cf+f))))
	if fd == 13 {
		goto a5
	}
	cg = ce
a6:
	ch = cg
	goto a4
a5:
	cg = cf
	goto a6
aJ:
	aS = -1
	y = Fn2349(m, b, 19724252)
	a = m.M
	if y == 0 {
		D = aS
		goto d
	}
	S = Fn2333(m, z)
	a = m.M
	if S != 0 {
		goto a7
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		D = aS
		goto d
	}
	cW = -1
	cX = cV + cW
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		D = cW
		goto d
	}
	Fn2323(m, y)
	a = m.M
	aU = -1
	goto L
d:
	aU = D
	goto L
a7:
	aq = Fn903(m, y, S)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto ad
	}
	Fn2323(m, S)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto ae
	}
	Fn2323(m, y)
	a = m.M
ae:
	if aq == 0 {
		D = aS
		goto d
	}
	aT = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c2 {
		D = aT
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c3
	if c3 != 0 {
		D = aT
		goto d
	}
	Fn2323(m, aq)
	a = m.M
	D = aT
	goto d
aK:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		au = ar
		goto w
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		au = ar
		goto w
	}
	Fn2323(m, at)
	a = m.M
	au = ar
	goto w
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		q = 0
		goto b
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	dm = 0
	if dl != 0 {
		q = dm
		goto b
	}
	aW = dm
	aX = h
	goto p
}
func Fn4048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cI, b, cJ, cK, k, cL, g, aA, cM, aB, aC, aD, cN, cO, cP, aE int32
	var cQ, aF, cR, l, aG, cS, cT, h, F, aH, aI, aJ, cU, cV, cW, cX int32
	var aK, aL, aM, aN, cY, cZ, c0, c1, c2, aO, aP, c3, G, aQ, aR, aS int32
	var c4, c5, c6, c7, c8, aT, aU, aV, c9, da, aW, db, Y, c, R, dc int32
	var aX, aY, aZ, dd, de, df, dg, Z, dh, n, a0, di, dj, a1, dk, f int32
	var a2, dl, a3, aa, a4, a5, a6, H, dm, dn, ab, a7, a8, i, a9, ac int32
	var ba, do, bb, I, S, dp, bc, bd, be, bf, ad, dq, J, dr, ds, bg int32
	var bh, dt, o, p, ae, T, du, bi, dv, dw, bj, bk, dx, bl, U, V int32
	var bm, af, ag, bn, bo, bp, ah, bq, dy, br, ai, aj, bs, bt, bu, ak int32
	var al, bv, bw, bx, am, by, dz, bz, an, ao, dA, q, dB, r, ap, dC int32
	var dD, dE, dF, bA, bB, s, dG, bC, dH, bD, aq, bE, bF, dI, j, K int32
	var bG, bH, bI, dJ, dK, dL, dM, L, t, bJ, bK, bL, dN, dO, dP, dQ int32
	var N, bM, dR, ar, bN, as, at, bO, bP, bQ, au, bR, dS, bS, av, aw int32
	var dT, W, bT, dU, dV, bU, bV, bW, u, dW, dX, bX, bY, dY, dZ, O int32
	var bZ, d0, d1, b0, d2, b1, d3, b2, b3, X, b4, b5, d4, b6, d5, v int32
	var b7, d6, d7, b8, b9, d8, P, ca, d9, ax, ay, cb, cc, w, Q, cd int32
	var ea, x, ce, eb, ec, cf, cg, ed, y, ch, ee, ef, ci, cj, ck, eg int32
	var z, cl, eh, ei, cm, cn, ej, A, co, ek, el, cp, cq, em, B, cr int32
	var en, eo, cs, d, ep, eq, er, ct, es, C, et, cu, cv, cw, cx, cy int32
	var eu, ev, ew, ex, D, cz, cA, cB, ey, ez, eA, eB, E, cC, cD, cE int32
	var eC, eD, eE, eF, az, cF, cG, cH, eG, eH, eI, eJ, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cO, cV, cZ, c5, de, dr, dH, dK, dO, dV, ev, ez, eD, eH
	cI = m.G0
	b = cI - 144
	m.G0 = b
	cJ = Fn2340(m, l1, l2, b+140)
	a = m.M
	if cJ == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	e = cK
a:
	m.G0 = b + 144
	return e
F:
	k = 0
	cL = Fn2340(m, l1, 19702160, b+136)
	a = m.M
	if cL < k {
		e = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if cM&16 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	if aD == 0 {
		aE = aA
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, _consts[81]))
	cO = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cN)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aE = cP
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	m.T0[cQ].(func(*base.Module, int32))(m, g)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT != 0 {
		c = aT
		goto I
	}
v:
	aU = 16979124
	aV = Fn9540(m, aU)
	a = m.M
	if -1 < aV {
		goto J
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, da, 16876201)
	a = m.M
	Y = c9
K:
	if Y == 0 {
		e = k
		goto a
	}
	c = Y
I:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	dc = Fn2340(m, l1, 19703684, b+128)
	a = m.M
	if -1 < dc {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		e = R
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		e = R
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aZ == 0 {
		goto M
	}
	dd = *(*int32)(unsafe.Add(a, _consts[81]))
	de = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, dd)
	a = m.M
M:
	df = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+24)))
	m.T0[dg].(func(*base.Module, int32))(m, c)
	a = m.M
	e = R
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	aF = b + 112
	cR = m.G0
	l = cR - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	aG = l + 12
	Fn3245(m, aG)
	a = m.M
	cS = Fn3325(m, aG, 16946424, aF)
	a = m.M
	if -1 < cS {
		goto N
	}
	Fn3249(m, l+12)
	a = m.M
	h = 0
O:
	m.G0 = l + 48
	if h != 0 {
		goto P
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		e = k
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aJ == 0 {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, _consts[81]))
	cV = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, F, 1, cU)
	a = m.M
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+24)))
	m.T0[cX].(func(*base.Module, int32))(m, F)
	a = m.M
	e = k
	goto a
P:
	aK = Fn4741(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		aO = aK
		goto R
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	if aN == 0 {
		goto T
	}
	cY = *(*int32)(unsafe.Add(a, _consts[81]))
	cZ = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, cY)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	m.T0[c1].(func(*base.Module, int32))(m, h)
	a = m.M
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aO = c2
R:
	if aO != 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aP == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if c3 == 0 {
		goto m
	}
U:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, _consts[80]))
	if aS == 0 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[81]))
	c5 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, G, 1, c4)
	a = m.M
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	m.T0[c7].(func(*base.Module, int32))(m, G)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	e = c8
	goto a
N:
	cT = Fn3264(m, l+12)
	a = m.M
	h = cT
	goto O
J:
	aW = 0
	db = Fn3308(m, aU, aV, 1, aW, aW)
	a = m.M
	Y = db
	goto K
L:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	dh = m.G0
	n = dh - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	a0 = n + 12
	Fn3245(m, a0)
	a = m.M
	di = Fn3325(m, a0, 17009921, b)
	a = m.M
	if -1 < di {
		goto X
	}
	Fn3249(m, n+12)
	a = m.M
	a1 = 0
Y:
	m.G0 = n + 48
	d = a1
c:
	if d == 0 {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	er = 0
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	es = *(*int32)(unsafe.Add(a, _consts[82]))
	C = Fn4499(m, ct, es, d, ep, eq, l2)
	a = m.M
	if C == er {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Fn4458(m, ct, et, C)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto n
	}
	Fn2323(m, C)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[80]))
	if cy == 0 {
		goto Z
	}
	eu = *(*int32)(unsafe.Add(a, _consts[81]))
	ev = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, eu)
	a = m.M
Z:
	ew = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+24)))
	m.T0[ex].(func(*base.Module, int32))(m, d)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, _consts[80]))
	if cB == 0 {
		goto aa
	}
	ey = *(*int32)(unsafe.Add(a, _consts[81]))
	ez = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, D, 1, ey)
	a = m.M
aa:
	eA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+24)))
	m.T0[eB].(func(*base.Module, int32))(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, _consts[80]))
	if cE == 0 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, _consts[81]))
	eD = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, E, 1, eC)
	a = m.M
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(E+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+24)))
	m.T0[eF].(func(*base.Module, int32))(m, E)
	a = m.M
p:
	az = 0
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		e = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		e = az
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, _consts[80]))
	if cH == 0 {
		goto ac
	}
	eG = *(*int32)(unsafe.Add(a, _consts[81]))
	eH = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, eG)
	a = m.M
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+24)))
	m.T0[eJ].(func(*base.Module, int32))(m, c)
	a = m.M
	e = az
	goto a
W:
	dk = m.G0
	f = dk - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a2 = Fn2340(m, Z, 19713196, f+12)
	a = m.M
	if a2 < 1 {
		i = a2
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = Fn2345(m, dl)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a5
	if a5 != 0 {
		goto x
	}
	Fn2323(m, aa)
	a = m.M
x:
	if a3 < 1 {
		i = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	a6 = Fn2340(m, Z, 19718204, f+8)
	a = m.M
	if a6 < 1 {
		i = a6
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+87))))
	if dn&16 != 0 {
		goto ad
	}
	ab = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		i = ab
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		i = ab
		goto d
	}
	Fn2323(m, H)
	a = m.M
	i = ab
d:
	m.G0 = f + 16
	if i < 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ac = 0
	if a9 == ac {
		ae = ac
		goto q
	}
	ba = Fn5356(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(ba+188)))
	if do != 0 {
		ae = ac
		goto q
	}
	bb = 0
	I = Fn3334(m, a9, bb)
	a = m.M
	if I != 0 {
		goto ae
	}
	T = -1
af:
	if T < 0 {
		goto b
	}
	if T != 0 {
		goto ag
	}
	bM = 1
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dR != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ar == 19619052 {
		goto ai
	}
	bN = 19619052
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if as != 0 {
		goto aj
	}
	at = ar
ak:
	if at != bN {
		goto al
	}
	aw = 1
y:
	if aw == 0 {
		goto e
	}
ai:
	dT = m.G0
	W = dT - 16
	m.G0 = W
	bT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bT == 19619052 {
		goto z
	}
	dU = Fn2866(m, bT, 19619052)
	a = m.M
	if dU != 0 {
		goto z
	}
	dV = Fn4492(m)
	a = m.M
	O = 0
r:
	m.G0 = W + 16
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O != 0 {
		goto e
	}
	bZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	d1 = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d1+88)))
	if b0 == bZ {
		b1 = bZ
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = d2
am:
	d3 = Fn4470(m, b1, d0)
	a = m.M
	if d3 == 0 {
		goto b
	}
	b2 = 0
	b3 = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	if X == b2 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		goto e
	}
	Fn2323(m, X)
	a = m.M
e:
	if bM != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	b6 = b + 96
	d5 = m.G0
	v = d5 - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b6
	b7 = v + 12
	Fn3245(m, b7)
	a = m.M
	d6 = Fn3325(m, b7, 17012480, b6)
	a = m.M
	if -1 < d6 {
		goto ao
	}
	Fn3249(m, v+12)
	a = m.M
	b8 = 0
ap:
	m.G0 = v + 48
	d = b8
	goto c
X:
	dj = Fn3264(m, n+12)
	a = m.M
	a1 = dj
	goto Y
ad:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = H
	i = 1
	goto d
q:
	T = ae
	goto af
ae:
	S = Fn9558(m, I, 47)
	a = m.M
	if S != 0 {
		goto aq
	}
	o = bb
	p = 0
f:
	Fn2582(m, I)
	a = m.M
	Fn2582(m, p)
	a = m.M
	ae = o
	goto q
aq:
	dp = Fn9553(m, S+4, 17088140)
	a = m.M
	if dp != 0 {
		be = S
		goto A
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	bd = Fn9558(m, I, 47)
	a = m.M
	if bd != 0 {
		be = bd
		goto A
	}
	o = bc
	p = 0
	goto f
A:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(ba+288)))
	if ad == 0 {
		o = bf
		p = 0
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dq != 0 {
		bg = 0
		bh = ad
		goto B
	}
	J = Fn2579(m, 16384)
	a = m.M
	if J != 0 {
		goto ar
	}
	dr = Fn4493(m)
	a = m.M
	o = -1
	p = 0
	goto f
as:
	o = 0
	p = J
	goto f
B:
	dt = Fn9553(m, bh, I)
	a = m.M
	o = base.B2i32(dt == 0)
	p = bg
	goto f
ar:
	ds = Fn5849(m, J, 4096)
	a = m.M
	if ds == 0 {
		goto as
	}
	bg = J
	bh = J
	goto B
ag:
	du = 0
	bi = b + 124
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(dw+3840)))
	if bj != 0 {
		goto at
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	bl = bk
au:
	if bl < 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U == 0 {
		N = du
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if V == 19634640 {
		q = U
		goto j
	}
	if V == 19635216 {
		q = U
		goto j
	}
	bm = 19634640
	af = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if af != 0 {
		goto av
	}
	ag = V
aw:
	if ag != bm {
		goto ax
	}
	aj = 1
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj != 0 {
		q = bs
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bu = 19635216
	ak = *(*int32)(unsafe.Add(a, uint32(bt+172)))
	if ak != 0 {
		goto ay
	}
	al = bt
az:
	if al != bu {
		goto aA
	}
	ao = 1
D:
	if ao != 0 {
		goto aB
	}
	L = 0
aC:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if t == 0 {
		N = L
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		N = L
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		N = L
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, _consts[80]))
	if bL == 0 {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, _consts[81]))
	dO = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, t, 1, dN)
	a = m.M
aD:
	dP = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+24)))
	m.T0[dQ].(func(*base.Module, int32))(m, t)
	a = m.M
	N = L
i:
	bM = base.B2i32(N == 0)
	goto ah
at:
	dx = Fn2030(m, bj, 16820089, bi)
	a = m.M
	bl = dx
	goto au
j:
	dB = m.G0
	r = dB - 16
	m.G0 = r
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ap == 19634640 {
		goto k
	}
	if ap == 19635216 {
		goto k
	}
	dC = Fn2866(m, ap, 19634640)
	a = m.M
	if dC != 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dE = Fn2866(m, dD, 19635216)
	a = m.M
	if dE != 0 {
		goto k
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	j = -1
g:
	m.G0 = r + 16
	if -1 < j {
		L = j
		goto aC
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, _consts[80]))
	if bI == 0 {
		goto aE
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[81]))
	dK = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, K, 1, dJ)
	a = m.M
aE:
	dL = *(*int32)(unsafe.Add(a, uint32(K+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+24)))
	m.T0[dM].(func(*base.Module, int32))(m, K)
	a = m.M
	goto b
s:
	aj = ai
	goto C
av:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if bp < 1 {
		ai = bo
		goto s
	}
	ah = af + 16
	bq = bp
aF:
	dy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dy == bm {
		goto aG
	}
	br = bq + -1
	if br == 0 {
		ai = bo
		goto s
	}
	ah = ah + 4
	bq = br
	goto aF
aH:
	ai = 0
	goto s
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(ag+128)))
	if bn != 0 {
		ag = bn
		goto aw
	}
	goto aH
aG:
	aj = 1
	goto C
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = dA
	goto j
t:
	ao = an
	goto D
ay:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bx < 1 {
		an = bw
		goto t
	}
	am = ak + 16
	by = bx
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if dz == bu {
		goto aJ
	}
	bz = by + -1
	if bz == 0 {
		an = bw
		goto t
	}
	am = am + 4
	by = bz
	goto aI
aK:
	an = 0
	goto t
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bv != 0 {
		al = bv
		goto az
	}
	goto aK
aJ:
	ao = 1
	goto D
k:
	dF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dF != 19646544 {
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bA != -1 {
		bF = bA
		goto E
	}
aL:
	bB = Fn2347(m, c)
	a = m.M
	if bB != -1 {
		bF = bB
		goto E
	}
	s = Fn4477(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if dG == bC {
		goto aM
	}
	Fn4456(m, s)
	a = m.M
	j = -1
	goto g
E:
	dI = Fn2663(m, q, c, bF, r+12)
	a = m.M
	j = dI
	goto g
aM:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	dH = Fn4454(m, bC, 17017394, r)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		j = -1
		goto g
	}
	aq = -1
	bE = bD + aq
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		j = aq
		goto g
	}
	Fn2323(m, s)
	a = m.M
	j = aq
	goto g
u:
	aw = av
	goto y
aj:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if bQ < 1 {
		av = bP
		goto u
	}
	au = as + 16
	bR = bQ
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if dS == bN {
		goto aO
	}
	bS = bR + -1
	if bS == 0 {
		av = bP
		goto u
	}
	au = au + 4
	bR = bS
	goto aN
aP:
	av = 0
	goto u
al:
	bO = *(*int32)(unsafe.Add(a, uint32(at+128)))
	if bO != 0 {
		at = bO
		goto ak
	}
	goto aP
aO:
	aw = 1
	goto y
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bU == 0 {
		goto h
	}
	bV = 0
	bW = Fn1954(m, bU, 19700280, W+12)
	a = m.M
	if bW < bV {
		O = bV
		goto r
	}
	if bW == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+87))))
	if dX&16 != 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, dZ, 16877114)
	a = m.M
	O = dY
	goto r
aQ:
	if u != 19619644 {
		O = u
		goto r
	}
	goto h
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	d8 = m.G0
	P = d8 - 16
	m.G0 = P
	if b9 != 0 {
		goto aR
	}
	w = 0
l:
	m.G0 = P + 16
	if w < 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto aS
	}
	if T == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	cd = b + 80
	ea = m.G0
	x = ea - 48
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cd
	ce = x + 12
	Fn3245(m, ce)
	a = m.M
	eb = Fn3325(m, ce, 17004688, cd)
	a = m.M
	if -1 < eb {
		goto aU
	}
	Fn3249(m, x+12)
	a = m.M
	cf = 0
aV:
	m.G0 = x + 48
	d = cf
	goto c
ao:
	d7 = Fn3264(m, v+12)
	a = m.M
	b8 = d7
	goto ap
aR:
	ca = Fn2340(m, b9, 19705108, P+12)
	a = m.M
	if ca < 1 {
		w = ca
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ax = Fn2345(m, d9)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		w = ax
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc
	if cc != 0 {
		w = ax
		goto l
	}
	Fn2323(m, ay)
	a = m.M
	w = ax
	goto l
aS:
	if Q == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	cn = b + 32
	ej = m.G0
	A = ej - 48
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cn
	co = A + 12
	Fn3245(m, co)
	a = m.M
	ek = Fn3325(m, co, 17017432, cn)
	a = m.M
	if -1 < ek {
		goto aX
	}
	Fn3249(m, A+12)
	a = m.M
	cp = 0
aY:
	m.G0 = A + 48
	d = cp
	goto c
aT:
	if Q == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	cg = b + 64
	ed = m.G0
	y = ed - 48
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cg
	ch = y + 12
	Fn3245(m, ch)
	a = m.M
	ee = Fn3325(m, ch, 17017467, cg)
	a = m.M
	if -1 < ee {
		goto a0
	}
	Fn3249(m, y+12)
	a = m.M
	ci = 0
a1:
	m.G0 = y + 48
	d = ci
	goto c
aU:
	ec = Fn3264(m, x+12)
	a = m.M
	cf = ec
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	cj = 48
	ck = b + cj
	eg = m.G0
	z = eg - cj
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ck
	cl = z + 12
	Fn3245(m, cl)
	a = m.M
	eh = Fn3325(m, cl, 17004307, ck)
	a = m.M
	if -1 < eh {
		goto a2
	}
	Fn3249(m, z+12)
	a = m.M
	cm = 0
a3:
	m.G0 = z + 48
	d = cm
	goto c
a0:
	ef = Fn3264(m, y+12)
	a = m.M
	ci = ef
	goto a1
a2:
	ei = Fn3264(m, z+12)
	a = m.M
	cm = ei
	goto a3
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	cq = b + 16
	em = m.G0
	B = em - 48
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cq
	cr = B + 12
	Fn3245(m, cr)
	a = m.M
	en = Fn3325(m, cr, 17009921, cq)
	a = m.M
	if -1 < en {
		goto a4
	}
	Fn3249(m, B+12)
	a = m.M
	cs = 0
a5:
	m.G0 = B + 48
	d = cs
	goto c
aX:
	el = Fn3264(m, A+12)
	a = m.M
	cp = el
	goto aY
a4:
	eo = Fn3264(m, B+12)
	a = m.M
	cs = eo
	goto a5
}
func Fn4129(m *base.Module, l0 int32) int32 {
	a := m.M
	var cB, cC, b, U, A, V, W, aB, aC, aD, X, aE, cD, aF, Y, Z int32
	var cE, cF, cG, aG, aH, aI, aa, aJ, ab, B, cH, k, g, cI, cJ, cK int32
	var cL, cM, cN, aK, p, aL, aM, ac, C, ad, aN, aO, ae, af, aP, aQ int32
	var aR, ag, aS, aT, q, c, cO, cP, aU, aV, D, aW, aX, aY, e, l int32
	var ah, ai, E, aj, aZ, a0, ak, a1, a2, a3, a4, a5, a6, a7, a8, al int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, am, bj, bk, bl, bm, bn int32
	var bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, F int32
	var bC, G, bD, H, I, bE, J, bF, ao, bG, bH, bI, K, bJ, ap, bK int32
	var r, bL, s, bM, bN, bO, L, cQ, bP, aq, bQ, t, bR, u, bS, bT int32
	var bU, bV, bW, bX, bY, N, bZ, O, b0, P, Q, b1, R, b2, ar, b3 int32
	var x, b4, S, b5, d, b6, cR, cS, cT, j, cU, b7, b8, cV, cW, h int32
	var as, b9, ca, cb, cc, cd, cX, ce, cf, cg, at, y, n, z, au, ch int32
	var cY, ci, cZ, cj, c0, ck, c1, cl, c2, cm, c3, i, c4, cn, v, av int32
	var aw, co, ax, ay, cp, cq, c5, cr, c6, cs, ct, cu, cv, cw, az, c7 int32
	var f, T, c8, c9, da, w, aA, cx, cy, cz, cA, o int32
	_, _, _ = cG, cJ, cN
	cB = 0
	cC = m.G0
	b = cC - 48
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	if U == A {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if V != 0 {
		goto t
	}
	W = U
u:
	if W != A {
		goto v
	}
	Z = 1
p:
	if Z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = Fn4454(m, cF, 16872883, b+16)
	a = m.M
	o = cE
b:
	m.G0 = b + 48
	return o
o:
	aG = b + 44
	aH = 40
	aI = b + aH
	aa = b + 36
	aJ = 32
	ab = b + aJ
	B = b + 28
	cH = m.G0
	k = cH - aJ
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if g != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16799253
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = Fn4454(m, cI, 16793923, k)
	a = m.M
	q = -1
c:
	m.G0 = k + 32
	if q < 0 {
		o = cB
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 214748364 < cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = cP
y:
	if e <= c {
		d = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ai = ah & 32
	if ah&64 != 0 {
		goto z
	}
	E = 28
A:
	aj = l + E
	switch int32(uint32(ah)>>2)&7 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if ai == 0 {
		goto D
	}
	bJ = 0
	ap = l + (E + c<<2)
	bK = e - c
E:
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(r) < 10 {
		s = 4
		goto d
	}
	if 100 <= uint32(r) {
		goto F
	}
	s = 5
d:
	bM = s + bJ
	bN = bK + -1
	if bN != 0 {
		bJ = bM
		ap = ap + 4
		bK = bN
		goto E
	}
	d = bM
a:
	if d != 0 {
		goto G
	}
	h = 19697544
g:
	if h != 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b9 {
		o = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ca
	cb = 0
	if ca != 0 {
		o = cb
		goto b
	}
	cz = as
	cA = cb
I:
	Fn2323(m, cz)
	a = m.M
	o = cA
	goto b
i:
	Z = Y
	goto p
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if aD < 1 {
		Y = aC
		goto i
	}
	X = V + 16
	aE = aD
J:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD == A {
		goto K
	}
	aF = aE + -1
	if aF == 0 {
		Y = aC
		goto i
	}
	X = X + 4
	aE = aF
	goto J
L:
	Y = base.B2i32(A == 19638760)
	goto i
v:
	aB = *(*int32)(unsafe.Add(a, uint32(W+128)))
	if aB != 0 {
		W = aB
		goto u
	}
	goto L
K:
	Z = 1
	goto p
w:
	cK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	if cL&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16878777
		cM = *(*int32)(unsafe.Add(a, _consts[1]))
		cN = Fn4454(m, cM, 16834694, k+16)
		a = m.M
		q = -1
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
M:
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = p
N:
	if aa|B == 0 {
		ad = -1
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aM = 0
	if aM < aL {
		goto O
	}
	ac = aM
P:
	if ac < p {
		goto Q
	}
	C = p - base.B2i32(p != 0)
R:
	if aa == 0 {
		ad = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	ad = C
q:
	if ab|B == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aO = 1
	if aO < aN {
		goto S
	}
	ae = aO
T:
	if ae < p {
		goto U
	}
	af = p
V:
	if ab == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = af
W:
	if B == 0 {
		goto r
	}
	aP = af - ad
	aQ = 0
	if aQ < aP {
		goto X
	}
	aR = aQ
Y:
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
r:
	if aG == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	q = 0
	goto c
O:
	ac = aL
	goto P
Q:
	C = ac
	goto R
S:
	ae = aN
	goto T
U:
	af = ae
	goto V
X:
	aR = aP
	goto Y
Z:
	ag = 0
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		q = ag
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		q = ag
		goto c
	}
	Fn2323(m, g)
	a = m.M
	q = ag
	goto c
x:
	aU = c + 214748364
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aU < aV {
		goto aa
	}
	D = aV
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	aW = D - c
	aX = 0
	if aX < aW {
		goto ac
	}
	aY = aX
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	e = D
	goto y
aa:
	D = aU
	goto ab
ac:
	aY = aW
	goto ad
z:
	E = 20
	goto A
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if e == c+1 {
		x = 0
		b4 = c
		goto af
	}
	bV = e - c
	bW = 1
	bX = 0
	bY = c
	N = bU + c<<(uint(bW)%32)
	bZ = bV & -2
ag:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(O) < 10 {
		P = 4
		goto j
	}
	if 100 <= uint32(O) {
		goto ah
	}
	P = 5
j:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(N+2))))
	if 10 <= uint32(Q) {
		goto ai
	}
	R = 4
k:
	b2 = bY + 2
	ar = R + (P + bX)
	b3 = bZ + -2
	if b3 != 0 {
		bX = ar
		bY = b2
		N = N + 4
		bZ = b3
		goto ag
	}
	if bV&bW == 0 {
		d = ar
		goto a
	}
	x = ar
	b4 = b2
af:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bU+b4<<1))))
	if 10 <= uint32(S) {
		goto aj
	}
	d = 4 + x
	goto a
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bP = 0
	aq = cQ + c<<2
	bQ = e - c
ak:
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(t) < 10 {
		u = 4
		goto e
	}
	if 100 <= uint32(t) {
		goto al
	}
	u = 5
e:
	bS = u + bP
	bT = bQ + -1
	if bT != 0 {
		bP = bS
		aq = aq + 4
		bQ = bT
		goto ak
	}
	d = bS
	goto a
h:
	d = L + bH
	goto a
am:
	if 100 <= uint32(K) {
		goto an
	}
	L = 5
	goto h
C:
	if ai == 0 {
		goto ae
	}
	if e == c+1 {
		bH = 0
		bI = c
		goto ao
	}
	by = e - c
	bz = 1
	bA = 0
	bB = c
	F = l + (E + c<<(uint(bz)%32))
	bC = by & -2
ap:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(G) < 10 {
		H = 4
		goto l
	}
	if 100 <= uint32(G) {
		goto aq
	}
	H = 5
l:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if 10 <= uint32(I) {
		goto ar
	}
	J = 4
m:
	bF = bB + 2
	ao = J + (H + bA)
	bG = bC + -2
	if bG != 0 {
		bA = ao
		bB = bF
		F = F + 4
		bC = bG
		goto ap
	}
	if by&bz == 0 {
		d = ao
		goto a
	}
	bH = ao
	bI = bF
ao:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aj+bI<<1))))
	if 10 <= uint32(K) {
		goto am
	}
	L = 4
	goto h
B:
	if ai == 0 {
		goto as
	}
	if e == c+1 {
		bb = 0
		bc = c
		goto at
	}
	aZ = e - c
	a0 = 0
	ak = c
	a1 = aZ & -2
au:
	a2 = aj + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	if uint32(a3) < 100 {
		goto av
	}
	a4 = 6
aw:
	if uint32(a3) < 10 {
		goto ax
	}
	a5 = a4
ay:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32(a6) < 100 {
		goto az
	}
	a7 = 6
aA:
	if uint32(a6) < 10 {
		goto aB
	}
	a8 = a7
aC:
	al = a5 + (a8 + a0)
	a9 = ak + 2
	ba = a1 + -2
	if ba != 0 {
		a0 = al
		ak = a9
		a1 = ba
		goto au
	}
	if aZ&1 == 0 {
		d = al
		goto a
	}
	bb = al
	bc = a9
at:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bc))))
	if uint32(bd) < 100 {
		goto aD
	}
	be = 6
aE:
	if uint32(bd) < 10 {
		goto aF
	}
	bf = be
aG:
	d = bf + bb
	goto a
as:
	bg = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if e == c+1 {
		bt = 0
		bu = c
		goto aH
	}
	bh = e - c
	bi = 0
	am = c
	bj = bh & -2
aI:
	bk = bg + am
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if uint32(bl) < 100 {
		goto aJ
	}
	bm = 6
aK:
	if uint32(bl) < 10 {
		goto aL
	}
	bn = bm
aM:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if uint32(bo) < 100 {
		goto aN
	}
	bp = 6
aO:
	if uint32(bo) < 10 {
		goto aP
	}
	bq = bp
aQ:
	an = bn + (bq + bi)
	br = am + 2
	bs = bj + -2
	if bs != 0 {
		bi = an
		am = br
		bj = bs
		goto aI
	}
	if bh&1 == 0 {
		d = an
		goto a
	}
	bt = an
	bu = br
aH:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bu))))
	if uint32(bv) < 100 {
		goto aR
	}
	bw = 6
aS:
	if uint32(bv) < 10 {
		goto aT
	}
	bx = bw
aU:
	d = bx + bt
	goto a
av:
	a4 = 5
	goto aw
ax:
	a5 = 4
	goto ay
az:
	a7 = 5
	goto aA
aB:
	a8 = 4
	goto aC
aD:
	be = 5
	goto aE
aF:
	bf = 4
	goto aG
aJ:
	bm = 5
	goto aK
aL:
	bn = 4
	goto aM
aN:
	bp = 5
	goto aO
aP:
	bq = 4
	goto aQ
aR:
	bw = 5
	goto aS
aT:
	bx = 4
	goto aU
aq:
	if !(1000 <= uint32(G)) {
		H = 6
		goto l
	}
	if uint32(G) < 10000 {
		goto aV
	}
	bD = 8
aW:
	H = bD
	goto l
aV:
	bD = 7
	goto aW
ar:
	if !(100 <= uint32(I)) {
		J = 5
		goto m
	}
	if !(1000 <= uint32(I)) {
		J = 6
		goto m
	}
	if uint32(I) < 10000 {
		goto aX
	}
	bE = 8
aY:
	J = bE
	goto m
aX:
	bE = 7
	goto aY
F:
	if !(1000 <= uint32(r)) {
		s = 6
		goto d
	}
	if !(10000 <= uint32(r)) {
		s = 7
		goto d
	}
	if !(100000 <= uint32(r)) {
		s = 8
		goto d
	}
	if uint32(r) < 1000000 {
		goto aZ
	}
	bL = 10
a0:
	s = bL
	goto d
aZ:
	bL = 9
	goto a0
an:
	if !(1000 <= uint32(K)) {
		L = 6
		goto h
	}
	if uint32(K) < 10000 {
		goto a1
	}
	bO = 8
a2:
	L = bO
	goto h
a1:
	bO = 7
	goto a2
al:
	if !(1000 <= uint32(t)) {
		u = 6
		goto e
	}
	if !(10000 <= uint32(t)) {
		u = 7
		goto e
	}
	if !(100000 <= uint32(t)) {
		u = 8
		goto e
	}
	if uint32(t) < 1000000 {
		goto a3
	}
	bR = 10
a4:
	u = bR
	goto e
a3:
	bR = 9
	goto a4
ah:
	if !(1000 <= uint32(O)) {
		P = 6
		goto j
	}
	if uint32(O) < 10000 {
		goto a5
	}
	b0 = 8
a6:
	P = b0
	goto j
a5:
	b0 = 7
	goto a6
ai:
	if !(100 <= uint32(Q)) {
		R = 5
		goto k
	}
	if !(1000 <= uint32(Q)) {
		R = 6
		goto k
	}
	if uint32(Q) < 10000 {
		goto a7
	}
	b1 = 8
a8:
	R = b1
	goto k
a7:
	b1 = 7
	goto a8
aj:
	if !(100 <= uint32(S)) {
		d = 5 + x
		goto a
	}
	if !(1000 <= uint32(S)) {
		d = 6 + x
		goto a
	}
	if uint32(S) < 10000 {
		goto a9
	}
	b5 = 8
ba:
	d = b5 + x
	goto a
a9:
	b5 = 7
	goto ba
H:
	cc = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if cc&32 == 0 {
		goto bb
	}
	if cc&64 != 0 {
		goto bc
	}
	cd = 28
bd:
	ce = h + cd
be:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg <= cf {
		cv = cg
		goto bf
	}
	at = ce
	y = cf
bg:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	au = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	if au == 0 {
		goto bj
	}
	if z&64 != 0 {
		goto bk
	}
	cl = 28
bl:
	cm = n + cl
bm:
	c3 = *(*int32)(unsafe.Add(a, uint32(cm+y<<2)))
	i = c3
s:
	c4 = 8998
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(c4)
	if 10 <= uint32(i) {
		goto bn
	}
	v = 1
f:
	av = at + 2
	aw = av + v
	co = aw + -1
	if uint32(co) < uint32(av) {
		goto bo
	}
	ax = i
	ay = co
bp:
	cp = 10
	cq = base.I32_div_u_s(ax, cp)
	c5 = ax - cq*cp | 48
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c5)
	cr = ay + -1
	if uint32(av) <= uint32(cr) {
		ax = cq
		ay = cr
		goto bp
	}
bo:
	c6 = 59
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(c6)
	cs = 1
	ct = y + cs
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ct < cu {
		at = aw + cs
		y = ct
		goto bg
	}
	cv = cu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	cw = 17010674
	az = 0
	c7 = m.G0
	f = c7 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cw
	T = Fn5126(m, cw, az)
	a = m.M
	if T < az {
		w = az
		goto n
	}
	if T != 0 {
		goto bq
	}
	w = 19619644
n:
	m.G0 = f + 16
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		o = w
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		o = w
		goto b
	}
	cz = aA
	cA = w
	goto I
G:
	b6 = 1
	if !(-1 < d) {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, cS, 16782917)
		a = m.M
		h = cR
		goto g
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(b6))%32)))) {
		cT = Fn4493(m)
		a = m.M
		h = cT
		goto g
	}
	j = Fn2589(m, 20+b6*(d+1))
	a = m.M
	if j == 0 {
		cU = Fn4493(m)
		a = m.M
		h = cU
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19646544
	b7 = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1073741823 < b7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = b7 + 1
br:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	b8 = j + 16
	cV = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = cV&-256 | 4 | 64 | 32
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(j+20+d))) = uint8(cW)
	h = j
	goto g
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ce = cX
	goto be
bc:
	cd = 20
	goto bd
bi:
	if au == 0 {
		goto bs
	}
	if z&64 != 0 {
		goto bt
	}
	cj = 28
bu:
	ck = n + cj
bv:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ck+y<<1))))
	i = c1
	goto s
bh:
	if au == 0 {
		goto bw
	}
	if z&64 != 0 {
		goto bx
	}
	ch = 28
by:
	ci = n + ch
bz:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ci+y))))
	i = cZ
	goto s
bw:
	cY = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ci = cY
	goto bz
bx:
	ch = 20
	goto by
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ck = c0
	goto bv
bt:
	cj = 20
	goto bu
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	cm = c2
	goto bm
bk:
	cl = 20
	goto bl
bn:
	if !(100 <= uint32(i)) {
		v = 2
		goto f
	}
	if !(1000 <= uint32(i)) {
		v = 3
		goto f
	}
	if !(10000 <= uint32(i)) {
		v = 4
		goto f
	}
	if !(100000 <= uint32(i)) {
		v = 5
		goto f
	}
	if uint32(i) < 1000000 {
		goto bA
	}
	cn = 7
bB:
	v = cn
	goto f
bA:
	cn = 6
	goto bB
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c8
	if T == 1 {
		c9 = Fn5127(m, f+8, f+4)
		a = m.M
		w = c9
		goto n
	}
	da = Fn5128(m, f+8, f+4, 0, T)
	a = m.M
	w = da
	goto n
}
func Fn4399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, d7, b, t, d8, bl, aK, aL, d9, af, ea, bm, eb, K, bn, bo int32
	var L, ag, bp, bq, br, aM, bs, ec, ed, bt, bu, ee, N, ef, eg, eh int32
	var ei, ej, o, ah, bv, bw, bx, by, bz, l, ek, y, el, ai, bA, bB int32
	var bC, bD, em, bE, z, aN, c, bF, en, aj, eo, ak, ep, bG, al, eq int32
	var aO, A, bH, bI, bJ, bK, aP, bL, bM, bN, aQ, bO, bP, er, O, bQ int32
	var es, et, aR, eu, ev, ew, P, bR, bS, ex, bT, ey, am, bU, bV, bW int32
	var bX, ez, bY, B, aS, d, bZ, eA, an, eB, ao, eC, b0, ap, eD, aT int32
	var C, b1, b2, b3, b4, aU, b5, b6, b7, aV, b8, b9, eE, Q, ca, eF int32
	var eG, aW, eH, eI, eJ, R, cb, cc, eK, cd, S, aX, e, ce, eL, aq int32
	var eM, ar, eN, cf, as, eO, aY, D, cg, ch, ci, cj, aZ, ck, cl, cm int32
	var a0, cn, co, eP, T, cp, eQ, eR, a1, eS, eT, eU, U, cq, cr, eV int32
	var cs, V, a2, f, ct, eW, at, eX, au, eY, cu, av, eZ, a3, E, cv int32
	var cw, cx, cy, a4, cz, cA, cB, a5, cC, cD, e0, W, cE, e1, e2, a6 int32
	var e3, e4, e5, X, cF, cG, e6, cH, a7, u, Y, cI, cJ, a8, Z, a9 int32
	var cK, cL, F, cM, cN, cO, cP, cQ, i, p, cR, cS, cT, e7, aa, e8 int32
	var aw, ax, e9, fa, cU, v, cV, ba, cW, cX, cY, ay, fb, fc, bb, cZ int32
	var c0, c1, c2, c3, c4, bc, c5, fd, c6, fe, j, ff, az, aA, fg, fh int32
	var c7, q, c8, c9, da, db, dc, bd, dd, fi, de, fj, g, fk, fl, fm int32
	var G, df, dg, dh, di, dj, dk, H, fn, ab, aB, dl, fo, fp, fq, w int32
	var fr, fs, ft, fu, fv, fw, fx, aC, dm, dn, k, r, fy, fz, fA, do int32
	var fB, fC, dp, dq, I, dr, ds, aD, be, h, dt, fD, aE, fE, aF, fF int32
	var du, aG, fG, bf, J, dv, dw, dx, dy, bg, dz, dA, dB, bh, dC, dD int32
	var fH, ac, dE, fI, fJ, dF, dG, dH, dI, dJ, dK, dL, fK, dM, aH, dN int32
	var dO, bi, fL, fM, fN, fO, n, ad, dP, dQ, dR, fP, fQ, x, dS, dT int32
	var fR, dU, dV, dW, fS, dX, aI, dY, dZ, s, d0, d1, d2, d3, d4, ae int32
	var d5, bj, d6, bk int64
	_, _, _, _, _, _, _, _, _, _, _ = ev, ew, eI, eJ, eT, eU, e4, e5, fw, fM, fN
	aJ = 0
	d7 = m.G0
	b = d7 - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	if l1 == aJ {
		o = aJ
		goto a
	}
	if t == 0 {
		o = aJ
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(d8+84)))
	if bl&67108864 == 0 {
		goto R
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	d9 = Fn4006(m, aL, 2)
	a = m.M
	if d9 == aK {
		goto S
	}
	af = aL + 88
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bm
	eb = *(*int32)(unsafe.Add(a, _consts[72]))
	K = Fn3310(m, 16900528)
	a = m.M
	if K == bm {
		goto u
	}
	Fn4458(m, aL, eb, K)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto u
	}
	Fn2323(m, K)
	a = m.M
u:
	L = 0
	Fn4471(m, 16900479, L)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ea
	if ag == L {
		o = L
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		o = L
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq
	if bq != 0 {
		o = L
		goto a
	}
	Fn2323(m, ag)
	a = m.M
	ah = 0
v:
	if ah == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bv == 0 {
		goto U
	}
	Fn2578(m, bv)
	a = m.M
U:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bw == 0 {
		goto V
	}
	Fn2578(m, bw)
	a = m.M
V:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bx == 0 {
		goto W
	}
	Fn2578(m, bx)
	a = m.M
W:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(l0))) = d5
	by = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if by == 0 {
		goto X
	}
	Fn2578(m, by)
	a = m.M
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bz == 0 {
		goto Y
	}
	Fn2578(m, bz)
	a = m.M
Y:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	ae = 0
r:
	m.G0 = b + 16
	return ae
T:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(l+84)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek << 30 >> 31 & l
	y = 16787306
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if el&2 == 0 {
		goto Z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+432)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		bE = ai
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
	z = ai
aa:
	if z == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	aN = 0
	c = Fn3380(m, z, b+12)
	a = m.M
	if c == aN {
		P = aN
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&3 == 0 {
		A = c
		goto c
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if en != 0 {
		goto ab
	}
	bQ = c - c
ac:
	if bF == bQ {
		goto ad
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, et, 16842831)
	a = m.M
	P = es
w:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = P
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		bT = P
		goto ae
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto af
	}
	Fn2323(m, z)
	a = m.M
af:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bT = ex
ae:
	if bT == 0 {
		s = y
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if ey&2 == 0 {
		goto ag
	}
	am = *(*int32)(unsafe.Add(a, uint32(l+440)))
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bU {
		bY = am
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bU + 1
	B = am
ah:
	if B == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	aS = 0
	d = Fn3380(m, B, b+12)
	a = m.M
	if d == aS {
		R = aS
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 == 0 {
		C = d
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eA != 0 {
		goto ai
	}
	ca = d - d
aj:
	if bZ == ca {
		goto ak
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eG, 16842831)
	a = m.M
	R = eF
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		cd = R
		goto al
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto am
	}
	Fn2323(m, B)
	a = m.M
am:
	eK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cd = eK
al:
	if cd == 0 {
		s = y
		goto b
	}
	S = Fn2859(m, l)
	a = m.M
	if S == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	aX = 0
	e = Fn3380(m, S, b+12)
	a = m.M
	if e == aX {
		U = aX
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&3 == 0 {
		D = e
		goto e
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eL != 0 {
		goto an
	}
	cp = e - e
ao:
	if ce == cp {
		goto ap
	}
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eR, 16842831)
	a = m.M
	U = eQ
y:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = U
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		cs = U
		goto aq
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto ar
	}
	Fn2323(m, S)
	a = m.M
ar:
	eV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cs = eV
aq:
	if cs == 0 {
		s = y
		goto b
	}
	V = Fn2333(m, l1)
	a = m.M
	if V != 0 {
		goto as
	}
	s = 16854325
b:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d0 == 0 {
		goto at
	}
	Fn2578(m, d0)
	a = m.M
at:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d1 == 0 {
		goto au
	}
	Fn2578(m, d1)
	a = m.M
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d2 == 0 {
		goto av
	}
	Fn2578(m, d2)
	a = m.M
av:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d3 == 0 {
		goto aw
	}
	Fn2578(m, d3)
	a = m.M
aw:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d4 == 0 {
		goto ax
	}
	Fn2578(m, d4)
	a = m.M
ax:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	ae = s
	goto r
a:
	ah = o
	goto v
R:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if ee&64 != 0 {
		goto ay
	}
	N = l1
az:
	ef = *(*int32)(unsafe.Add(a, uint32(N+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+84)))
	if -1 < eg {
		goto s
	}
	if -1 < bl {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if eh&1073741824 == 0 {
		goto s
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if ei&64 == 0 {
		goto s
	}
	ej = Fn2866(m, N, t)
	a = m.M
	ah = ej
	goto v
S:
	br = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if br < 1 {
		o = aK
		goto a
	}
	aM = t + 16
	bs = br
aA:
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	ed = Fn4470(m, l1, ec)
	a = m.M
	if ed != 0 {
		goto aB
	}
	bt = bs + -1
	if bt == 0 {
		o = aK
		goto a
	}
	aM = aM + 4
	bs = bt
	goto aA
aB:
	ah = 1
	goto v
s:
	o = base.B2i32(N == t)
	goto a
ay:
	N = bu
	goto az
E:
	z = bE
	goto aa
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bC = Fn9547(m, bB, 46)
	a = m.M
	if bC != 0 {
		goto aC
	}
	bD = bB
aD:
	em = Fn3310(m, bD)
	a = m.M
	bE = em
	goto E
aC:
	bD = bC + 1
	goto aD
ad:
	aR = Fn2575(m, bF+1)
	a = m.M
	if aR != 0 {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, _consts[5]))
	ev = Fn1228(m, eu)
	a = m.M
	P = aN
	goto w
f:
	bQ = O - c
	goto ac
c:
	bH = A + -5
	bI = A + -4
aF:
	bJ = 4
	bK = bH + bJ
	aP = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aP
		goto aF
	}
	bN = bK
	aQ = aP
aG:
	bO = 1
	bP = bN + bO
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if er != 0 {
		bN = bP
		aQ = aQ + bO
		goto aG
	}
	O = bP
	goto f
ab:
	aj = c + 1
	if aj&3 == 0 {
		A = aj
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eo == 0 {
		O = aj
		goto f
	}
	ak = c + 2
	if ak&3 == 0 {
		A = ak
		goto c
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ep == 0 {
		O = ak
		goto f
	}
	bG = 3
	al = c + bG
	if al&bG == 0 {
		A = al
		goto c
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eq == 0 {
		O = al
		goto f
	}
	aO = c + 4
	if aO&3 != 0 {
		O = aO
		goto f
	}
	A = aO
	goto c
aE:
	ew = Fn9535(m, aR, c)
	a = m.M
	P = aR
	goto w
F:
	B = bY
	goto ah
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bW = Fn9547(m, bV, 46)
	a = m.M
	if bW != 0 {
		goto aH
	}
	bX = bV
aI:
	ez = Fn3310(m, bX)
	a = m.M
	bY = ez
	goto F
aH:
	bX = bW + 1
	goto aI
ak:
	aW = Fn2575(m, bZ+1)
	a = m.M
	if aW != 0 {
		goto aJ
	}
	eH = *(*int32)(unsafe.Add(a, _consts[5]))
	eI = Fn1228(m, eH)
	a = m.M
	R = aS
	goto x
g:
	ca = Q - d
	goto aj
d:
	b1 = C + -5
	b2 = C + -4
aK:
	b3 = 4
	b4 = b1 + b3
	aU = b2 + b3
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = -2139062144
	if (16843008-b5|b5)&b6 == b6 {
		b1 = b4
		b2 = aU
		goto aK
	}
	b7 = b4
	aV = aU
aL:
	b8 = 1
	b9 = b7 + b8
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eE != 0 {
		b7 = b9
		aV = aV + b8
		goto aL
	}
	Q = b9
	goto g
ai:
	an = d + 1
	if an&3 == 0 {
		C = an
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eB == 0 {
		Q = an
		goto g
	}
	ao = d + 2
	if ao&3 == 0 {
		C = ao
		goto d
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eC == 0 {
		Q = ao
		goto g
	}
	b0 = 3
	ap = d + b0
	if ap&b0 == 0 {
		C = ap
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eD == 0 {
		Q = ap
		goto g
	}
	aT = d + 4
	if aT&3 != 0 {
		Q = aT
		goto g
	}
	C = aT
	goto d
aJ:
	eJ = Fn9535(m, aW, d)
	a = m.M
	R = aW
	goto x
ap:
	a1 = Fn2575(m, ce+1)
	a = m.M
	if a1 != 0 {
		goto aM
	}
	eS = *(*int32)(unsafe.Add(a, _consts[5]))
	eT = Fn1228(m, eS)
	a = m.M
	U = aX
	goto y
h:
	cp = T - e
	goto ao
e:
	cg = D + -5
	ch = D + -4
aN:
	ci = 4
	cj = cg + ci
	aZ = ch + ci
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cl = -2139062144
	if (16843008-ck|ck)&cl == cl {
		cg = cj
		ch = aZ
		goto aN
	}
	cm = cj
	a0 = aZ
aO:
	cn = 1
	co = cm + cn
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eP != 0 {
		cm = co
		a0 = a0 + cn
		goto aO
	}
	T = co
	goto h
an:
	aq = e + 1
	if aq&3 == 0 {
		D = aq
		goto e
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if eM == 0 {
		T = aq
		goto h
	}
	ar = e + 2
	if ar&3 == 0 {
		D = ar
		goto e
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eN == 0 {
		T = ar
		goto h
	}
	cf = 3
	as = e + cf
	if as&cf == 0 {
		D = as
		goto e
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eO == 0 {
		T = as
		goto h
	}
	aY = e + 4
	if aY&3 != 0 {
		T = aY
		goto h
	}
	D = aY
	goto e
aM:
	eU = Fn9535(m, a1, e)
	a = m.M
	U = a1
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	a2 = 0
	f = Fn3380(m, V, b+12)
	a = m.M
	if f == a2 {
		X = a2
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f&3 == 0 {
		E = f
		goto i
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eW != 0 {
		goto aP
	}
	cE = f - f
aQ:
	if ct == cE {
		goto aR
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, e2, 16842831)
	a = m.M
	X = e1
z:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = X
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		cH = X
		goto aS
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto aT
	}
	Fn2323(m, V)
	a = m.M
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cH = e6
aS:
	if cH != 0 {
		goto aU
	}
	s = 16907063
	goto b
aR:
	a6 = Fn2575(m, ct+1)
	a = m.M
	if a6 != 0 {
		goto aV
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	e4 = Fn1228(m, e3)
	a = m.M
	X = a2
	goto z
j:
	cE = W - f
	goto aQ
i:
	cv = E + -5
	cw = E + -4
aW:
	cx = 4
	cy = cv + cx
	a4 = cw + cx
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	cA = -2139062144
	if (16843008-cz|cz)&cA == cA {
		cv = cy
		cw = a4
		goto aW
	}
	cB = cy
	a5 = a4
aX:
	cC = 1
	cD = cB + cC
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if e0 != 0 {
		cB = cD
		a5 = a5 + cC
		goto aX
	}
	W = cD
	goto j
aP:
	at = f + 1
	if at&3 == 0 {
		E = at
		goto i
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eX == 0 {
		W = at
		goto j
	}
	au = f + 2
	if au&3 == 0 {
		E = au
		goto i
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eY == 0 {
		W = au
		goto j
	}
	cu = 3
	av = f + cu
	if av&cu == 0 {
		E = av
		goto i
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eZ == 0 {
		W = av
		goto j
	}
	a3 = f + 4
	if a3&3 != 0 {
		W = a3
		goto j
	}
	E = a3
	goto i
aV:
	e5 = Fn9535(m, a6, f)
	a = m.M
	X = a6
	goto z
aU:
	a7 = 0
	u = Fn3310(m, 16873147)
	a = m.M
	if u == a7 {
		i = a7
		goto k
	}
	Y = Fn3310(m, 16854630)
	a = m.M
	if Y != 0 {
		goto aY
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		i = a7
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	a8 = 0
	if cJ == a8 {
		cQ = a8
		goto G
	}
	i = a8
k:
	if i == 0 {
		goto l
	}
	p = Fn2348(m, i, 16853631)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto H
	}
	Fn2323(m, i)
	a = m.M
H:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	cT = 1
	e7 = m.G0
	aa = e7 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b
	e8 = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	if ax == e8 {
		goto aZ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86]))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[87]))) = fa + -1
	Fn2386(m, ax)
	a = m.M
	v = ax
a0:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	cV = cT
	ba = v + 16
	cW = 0
a1:
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cX + 4
	cY = 1
	ay = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cW&cY != 0 {
		bb = cY
		goto a2
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+85))))
	bb = int32(uint32(fc&64) >> 6)
a2:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cZ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	c0 = cV + -1
	if c0 != 0 {
		cV = c0
		ba = ba + 4
		cW = bb
		goto a1
	}
	if bb == 0 {
		j = v
		goto I
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+3836)))
	c3 = c2 + 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bc = v + -8
	*(*int32)(unsafe.Add(a, uint32(c4))) = bc
	c5 = v + -4
	fd = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 | fd&3
	c6 = c1 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = c2
	*(*int32)(unsafe.Add(a, uint32(c3))) = bc
	j = v
I:
	m.G0 = aa + 16
	if j == 0 {
		goto m
	}
	ff = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[88])))
	if aA == ff {
		goto a4
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[88]))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89]))) = fh + -1
	Fn2386(m, aA)
	a = m.M
	q = aA
a5:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	da = *(*int32)(unsafe.Add(a, uint32(c9+3836)))
	db = da + 4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bd = q + -8
	*(*int32)(unsafe.Add(a, uint32(dc))) = bd
	dd = q + -4
	fi = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc | fi&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = c8
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = c8
	de = c9 + 3824
	fj = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = fj + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = da
	*(*int32)(unsafe.Add(a, uint32(db))) = bd
	g = q
a6:
	if g == 0 {
		goto t
	}
	fk = Fn2031(m, g, 16893335, 19571624)
	a = m.M
	if fk < 0 {
		goto t
	}
	fl = Fn2031(m, g, 16819598, 19571624)
	a = m.M
	if fl < 0 {
		goto t
	}
	fm = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn900(m, fm, p, j, g)
	a = m.M
	if G == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto J
	}
	Fn2323(m, j)
	a = m.M
J:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto K
	}
	Fn2323(m, g)
	a = m.M
K:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto L
	}
	Fn2323(m, p)
	a = m.M
L:
	H = 0
	fn = m.G0
	ab = fn - 16
	m.G0 = ab
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	if G == H {
		goto a7
	}
	w = Fn2348(m, G, 16800486)
	a = m.M
	if w != 0 {
		goto a8
	}
	k = 0
n:
	m.G0 = ab + 16
	if k == 0 {
		x = H
		goto o
	}
	r = Fn594(m, k, 16903895)
	a = m.M
	if r != 0 {
		goto a9
	}
	I = 0
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dr {
		goto M
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ds
	if ds != 0 {
		goto M
	}
	Fn2323(m, k)
	a = m.M
M:
	if I == 0 {
		x = H
		goto o
	}
	aD = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	be = 0
	h = Fn3380(m, I, b+12)
	a = m.M
	if h == be {
		n = be
		ad = aD
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&3 == 0 {
		J = h
		goto p
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fD != 0 {
		goto bb
	}
	dE = h - h
bc:
	if dt == dE {
		goto bd
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, fJ, 16842831)
	a = m.M
	n = fI
	ad = aD
A:
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		goto N
	}
	Fn2323(m, I)
	a = m.M
N:
	if n == 0 {
		x = n
		goto o
	}
	if ad == 0 {
		x = n
		goto o
	}
	dR = n + ad + -1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if fP != 10 {
		x = n
		goto o
	}
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(fQ)
	x = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = x
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		dU = x
		goto be
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto bf
	}
	Fn2323(m, G)
	a = m.M
bf:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dU = fR
be:
	dV = 0
	if dU != 0 {
		ae = dV
		goto r
	}
	dW = 0
	fS = *(*int32)(unsafe.Add(a, _consts[5]))
	dX = fS + 88
	aI = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW
	if aI == dW {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto B
	}
	Fn2323(m, aI)
	a = m.M
B:
	ae = dV
	goto r
bd:
	bi = Fn2575(m, dt+1)
	a = m.M
	if bi != 0 {
		goto bg
	}
	fL = *(*int32)(unsafe.Add(a, _consts[5]))
	fM = Fn1228(m, fL)
	a = m.M
	n = be
	ad = aD
	goto A
l:
	dL = 0
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	dM = fK + 88
	aH = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL
	if aH == dL {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dO
	if dO != 0 {
		goto C
	}
	Fn2323(m, aH)
	a = m.M
C:
	ae = 0
	goto r
G:
	Fn2323(m, u)
	a = m.M
	i = cQ
	goto k
aY:
	Z = Fn4799(m, u)
	a = m.M
	if Z != 0 {
		goto bh
	}
	F = 0
D:
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto O
	}
	Fn2323(m, Y)
	a = m.M
O:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		i = F
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		i = F
		goto k
	}
	cQ = F
	goto G
bh:
	a9 = Fn2349(m, Z, Y)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		F = a9
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		F = a9
		goto D
	}
	Fn2323(m, Z)
	a = m.M
	F = a9
	goto D
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dK
	if dK != 0 {
		goto l
	}
	Fn2323(m, p)
	a = m.M
	goto l
bi:
	j = 0
	goto I
aZ:
	cU = Fn4590(m, 19637168, cT)
	a = m.M
	if cU != 0 {
		v = cU
		goto a0
	}
	goto bi
t:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto P
	}
	Fn2323(m, j)
	a = m.M
P:
	if g == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto m
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
	goto m
a4:
	c7 = Fn4588(m, 19611248)
	a = m.M
	if c7 != 0 {
		q = c7
		goto a5
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto a6
a7:
	dl = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if dl == 0 {
		goto bj
	}
	fo = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	if fo != 0 {
		k = 0
		goto n
	}
bj:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, aB, fq, 16896653)
	a = m.M
	k = fp
	goto n
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	fr = Fn2373(m, w)
	a = m.M
	if fr != 0 {
		goto bk
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+12)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	fw = Fn4459(m, aB, fv, 16904163, ab)
	a = m.M
	aC = fu
bl:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		k = aC
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		k = aC
		goto n
	}
	Fn2323(m, w)
	a = m.M
	k = aC
	goto n
bk:
	fx = Fn910(m, aB, w, H, H)
	a = m.M
	aC = fx
	goto bl
a9:
	fy = *(*int32)(unsafe.Add(a, uint32(r+4)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+87))))
	if fz&2 == 0 {
		goto bm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r+12)))
	do = fA
bn:
	fB = *(*int32)(unsafe.Add(a, uint32(r+8)))
	fC = Fn3437(m, 19697544, do, fB)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto Q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto Q
	}
	Fn2323(m, r)
	a = m.M
Q:
	I = fC
	goto ba
bm:
	do = r + 16
	goto bn
q:
	dE = ac - h
	goto bc
p:
	dv = J + -5
	dw = J + -4
bo:
	dx = 4
	dy = dv + dx
	bg = dw + dx
	dz = *(*int32)(unsafe.Add(a, uint32(bg)))
	dA = -2139062144
	if (16843008-dz|dz)&dA == dA {
		dv = dy
		dw = bg
		goto bo
	}
	dB = dy
	bh = bg
bp:
	dC = 1
	dD = dB + dC
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if fH != 0 {
		dB = dD
		bh = bh + dC
		goto bp
	}
	ac = dD
	goto q
bb:
	aE = h + 1
	if aE&3 == 0 {
		J = aE
		goto p
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if fE == 0 {
		ac = aE
		goto q
	}
	aF = h + 2
	if aF&3 == 0 {
		J = aF
		goto p
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if fF == 0 {
		ac = aF
		goto q
	}
	du = 3
	aG = h + du
	if aG&du == 0 {
		J = aG
		goto p
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if fG == 0 {
		ac = aG
		goto q
	}
	bf = h + 4
	if bf&3 != 0 {
		ac = bf
		goto q
	}
	J = bf
	goto p
bg:
	fN = Fn9535(m, bi, h)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = bi
	ad = fO
	goto A
}
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, bO, b, h, an, ao, D, w, Z, ap, y, aq, aa, ar, o, as int32
	var bP, bQ, at, bR, au, av, aw, z, ax, E, k, ay, bS, bT, bU, p int32
	var az, F, aA, G, aB, aC, aD, aE, aF, e, bV, bW, bX, aG, H, aH int32
	var aI, aJ, bY, A, aK, bZ, b0, ab, x, b1, aL, I, aM, aN, d, J int32
	var i, f, ac, b2, l, b3, aO, b4, b5, b6, b7, b8, ad, K, b9, aP int32
	var ca, cb, cc, cd, ce, ae, aQ, B, aR, c, L, aS, N, aT, O, aU int32
	var P, aV, Q, aW, aX, cf, aY, aZ, a0, af, cg, a1, R, ch, ci, cj int32
	var ck, cl, cm, cn, co, a2, cp, ag, ah, ai, a3, a4, a5, a6, a7, cq int32
	var a8, aj, cr, ak, al, a9, ba, bb, bc, bd, S, be, bf, bg, bh, cs int32
	var j, g, bi, ct, cu, bj, cv, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, C, bu, bv, T, bw, U, bx, am, by, q, n, r, s, t, cw int32
	var cx, u, v, bz, bA, V, bB, bC, W, bD, bE, bF, bG, X, bH, bI int32
	var bJ, Y, bK, bL, bM, cy, cz int32
	_, _, _, _ = b8, ce, cl, cw
	bN = 0
	bO = m.G0
	b = bO - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	if h == bN {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = h + 88
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D != 0 {
		goto D
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	q = w
	n = w
	r = l2
	s = w
	t = w
d:
	cw = Fn4513(m, h, t, q, s, n, r)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = n
	v = cx
h:
	if v == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto i
	}
	Fn2323(m, v)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto j
	}
	Fn2323(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto k
	}
	Fn2323(m, W)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto l
	}
	Fn2323(m, u)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto m
	}
	Fn2323(m, X)
	a = m.M
m:
	bJ = h + 88
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if Y == bK {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto n
	}
	Fn2323(m, Y)
	a = m.M
n:
	m.G0 = b + 32
	return
C:
	cy = *(*int32)(unsafe.Add(a, _consts[90]))
	cz = Fn9480(m, cy)
	a = m.M
	Fn5228(m, cz, 1, 16783376, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	y = *(*int32)(unsafe.Add(a, uint32(D+20)))
	if y == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y != 0 {
		goto f
	}
	aa = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if ar == aa {
		E = aa
		goto o
	}
	o = ar
F:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < as {
		goto G
	}
	if as == 1 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	at = bQ & -2
	bR = *(*int32)(unsafe.Add(a, uint32(at+120)))
	if uint32(at+bR<<1+128) <= uint32(bP) {
		goto u
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if au != 0 {
		o = au
		goto F
	}
	E = aa
o:
	k = E
H:
	if k == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	bT = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	bU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bU == 19605132 {
		goto I
	}
	Fn4503(m, 16938136, 86)
	a = m.M
	F = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if F != 0 {
		goto g
	}
	aA = h + 88
	G = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if G == aB {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto g
	}
	Fn2323(m, G)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	Fn4475(m, h, b+24, b+20, b+16)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto b
	}
	if e == 19619644 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bV != 19851308 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = Fn1183(m, bW, e)
	a = m.M
	if -1 < bX {
		goto b
	}
	aG = h + 88
	H = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if H == aH {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto b
	}
	Fn2323(m, H)
	a = m.M
b:
	if l0 != 0 {
		goto J
	}
	d = 0
e:
	J = 16804195
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = 19947584
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	b3 = Fn2836(m, ac)
	a = m.M
	aO = Fn1956(m, b3, 19716948)
	a = m.M
	if aO != 0 {
		goto K
	}
	b4 = Fn4469(m)
	a = m.M
	if b4 != 0 {
		c = 0
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b5
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = Fn4454(m, b7, 16834592, l)
	a = m.M
	c = b6
c:
	m.G0 = l + 32
	if c == 0 {
		j = l2
		g = J
		goto a
	}
	if f != 0 {
		goto L
	}
	L = 19619644
M:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = L
	if i != 0 {
		goto O
	}
	N = 19619644
P:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	if e != 0 {
		goto R
	}
	O = 19619644
S:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = O
	if d != 0 {
		goto U
	}
	P = 19619644
V:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = P
	if l2 != 0 {
		goto X
	}
	Q = 19619644
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = Q
	aX = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if aX == 0 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if cf == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		j = l2
		g = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		j = l2
		g = J
		goto a
	}
	Fn2323(m, c)
	a = m.M
	j = l2
	g = J
a:
	bi = Fn9540(m, g)
	a = m.M
	if -1 < bi {
		goto aa
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cu, 16876201)
	a = m.M
	bk = ct
ab:
	if d == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto r
	}
	Fn2323(m, i)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	bt = h + 88
	C = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C != 0 {
		goto ac
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	am = bv
	by = bu
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	q = C
	n = bk
	r = j
	s = am
	t = by
	goto d
u:
	av = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if av != 0 {
		z = av
		goto ae
	}
	aw = Fn4552(m, o)
	a = m.M
	if aw == 0 {
		goto af
	}
	z = aw
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		E = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
	k = z
	goto H
af:
	Fn4479(m)
	a = m.M
	E = 0
	goto o
I:
	p = Fn4588(m, 19851308)
	a = m.M
	if p == 0 {
		F = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+16))) = bT - bS&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(p+12))) = k
	Fn4583(m, p)
	a = m.M
	F = p
	goto v
J:
	bY = m.G0
	A = bY - 48
	m.G0 = A
	aK = A + 12
	Fn3245(m, aK)
	a = m.M
	bZ = Fn3325(m, aK, l0, l1)
	a = m.M
	if -1 < bZ {
		goto ah
	}
	Fn3249(m, A+12)
	a = m.M
	ab = 0
ai:
	m.G0 = A + 48
	if ab != 0 {
		d = ab
		goto e
	}
	x = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = b1 + 88
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	if I == x {
		d = x
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		d = x
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		d = x
		goto e
	}
	Fn2323(m, I)
	a = m.M
	d = x
	goto e
ah:
	b0 = Fn3264(m, A+12)
	a = m.M
	ab = b0
	goto ai
K:
	ad = 0
	K = Fn1792(m, aO)
	a = m.M
	if K < ad {
		c = ad
		goto c
	}
	b9 = Fn2836(m, ac)
	a = m.M
	aP = Fn1956(m, b9, 19716980)
	a = m.M
	if aP != 0 {
		goto aj
	}
	ca = Fn4469(m)
	a = m.M
	if ca != 0 {
		c = ad
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = Fn4454(m, cd, 16834592, l+16)
	a = m.M
	c = cc
	goto c
aj:
	ae = 0
	aQ = Fn1792(m, aP)
	a = m.M
	if aQ < ae {
		c = ae
		goto c
	}
	B = Fn4590(m, ac, K)
	a = m.M
	if B == 0 {
		c = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	if K == 0 {
		goto x
	}
	aR = K << 2
	if aR == 0 {
		goto x
	}
	base.MemoryFill(m, B+16, int32(0), aR)
x:
	c = B
	goto c
L:
	L = f
	goto M
O:
	N = i
	goto P
R:
	O = e
	goto S
U:
	P = d
	goto V
X:
	Q = l2
	goto Y
w:
	a0 = 19723624
	af = b + 28
	cg = m.G0
	a1 = 16
	R = cg - a1
	m.G0 = R
	ch = *(*int32)(unsafe.Add(a, _consts[92]))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if ci&a1 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = Fn4454(m, ck, 17030080, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	ag = -1
y:
	m.G0 = R + 16
	if -1 < ag {
		goto al
	}
	ah = 0
	ai = 16871270
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		j = ah
		g = ai
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		j = ah
		g = ai
		goto a
	}
	Fn2323(m, c)
	a = m.M
	j = ah
	g = ai
	goto a
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a5 != 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto an
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ak:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(co+3840)))
	if a2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = cm
		goto y
	}
	cp = Fn1954(m, a2, a0, af)
	a = m.M
	ag = cp
	goto y
ao:
	S = Fn903(m, bb, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto z
	}
	Fn2323(m, c)
	a = m.M
z:
	if S == 0 {
		goto ap
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if bg <= 1073741823 {
		goto aq
	}
	u = d
	v = f
	goto h
A:
	Fn2323(m, c)
	a = m.M
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	cq = m.G0
	a8 = 16
	aj = cq - a8
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	cr = Fn5582(m, h, 16871291, 16963338, b)
	a = m.M
	m.G0 = aj + a8
	if -1 < cr {
		goto ar
	}
	ak = 0
	al = 16871367
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		j = ak
		g = al
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		j = ak
		g = al
		goto a
	}
	Fn2323(m, c)
	a = m.M
	j = ak
	g = al
	goto a
an:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 == 0 {
		goto A
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb != 19619644 {
		goto ao
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bc <= 1073741823) {
		q = i
		n = d
		r = l2
		s = e
		t = f
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		goto A
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = cs
	g = 16871270
	goto a
aq:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	if bh != 0 {
		u = d
		v = f
		goto h
	}
	Fn2323(m, S)
	a = m.M
	u = d
	v = f
	goto h
aa:
	bj = 0
	cv = Fn3308(m, g, bi, 1, bj, bj)
	a = m.M
	bk = cv
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bw + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if U == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bx + 1
B:
	am = U
	by = T
	goto ad
}
func Fn5127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gR, v, gS, h, gT, aq, cg, ch, ar, q, B, bd, gU, C, D, be int32
	var ci, cj, E, ck, r, bf, bg, cl, cm, cn, co, cp, bh, cq, cr, cs int32
	var ct, cu, cv, gV, cw, cx, bi, cy, cz, cA, bj, F, cB, cC, cD, as int32
	var s, G, bk, gW, H, I, bl, cE, cF, g, cG, at, au, gX, gY, cH int32
	var i, cI, cJ, cK, gZ, cL, cM, cN, cO, cP, bm, cQ, g0, cR, g1, j int32
	var bn, bo, cS, av, aw, J, cT, bp, g2, cU, cV, cW, g3, ax, cX, cY int32
	var cZ, c0, c1, bq, c2, c3, c4, c5, c6, c7, g4, br, c8, c9, da, db int32
	var g5, dc, dd, de, bs, df, dg, dh, di, dj, g6, g7, bt, dk, dl, dm int32
	var dn, do, K, dp, dq, dr, ay, t, L, bu, g8, N, O, bv, ds, dt int32
	var d, g9, ha, P, du, bw, hb, dv, dw, dx, hc, az, dy, dz, dA, dB int32
	var dC, bx, dD, dE, dF, dG, dH, dI, hd, by, dJ, dK, he, aA, aB, hf int32
	var hg, dL, u, dM, dN, dO, dP, dQ, bz, dR, hh, dS, hi, e, aC, l int32
	var aD, Q, dT, bA, hj, dU, dV, dW, hk, aE, dX, dY, dZ, d0, d1, bB int32
	var d2, d3, d4, d5, d6, d7, hl, bC, d8, d9, bD, ea, eb, k, bE, hm int32
	var hn, ho, ec, ed, hp, bF, aF, R, ee, bG, hq, ef, eg, eh, hr, aG int32
	var ei, ej, ek, el, em, bH, en, eo, ep, eq, er, es, hs, bI, et, eu int32
	var ev, ew, ex, ey, bJ, ez, eA, eB, eC, eD, eE, eF, eG, bK, eH, eI int32
	var eJ, eK, eL, ht, hu, bL, eM, eN, eO, eP, eQ, eR, hv, hw, eS, hx int32
	var hy, eT, ab, hz, aH, aI, hA, hB, ac, hC, eU, aJ, eV, S, hD, eW int32
	var bM, bN, eX, ad, eY, hE, hF, eZ, ae, hG, aK, aL, hH, hI, af, hJ int32
	var e0, aM, e1, T, hK, e2, bO, bP, e3, ag, hL, e4, hM, aN, aO, hN int32
	var hO, ah, hP, e5, aP, bQ, e6, e7, bR, aQ, bS, ai, hQ, e8, hR, aR int32
	var aS, hS, hT, aj, hU, e9, aT, fa, fb, bT, bU, ak, fc, aU, fd, hV int32
	var fe, ff, fg, fh, hW, fi, hX, aV, bV, hY, hZ, aW, h0, fj, al, fk int32
	var fl, fm, fn, h1, aX, bW, h2, h3, aY, h4, fo, U, fp, fq, h5, aZ int32
	var fr, h6, w, fs, h7, ft, a0, fu, bX, fv, n, h8, h9, fw, o, am int32
	var fx, ia, fy, ib, x, fz, ic, fA, fB, f, fC, id, fD, fE, fF, fG int32
	var fH, c, fI, ie, fJ, fK, fL, fM, ig, a1, y, ih, ii, ij, ik, il int32
	var fN, bY, im, fO, in, fP, io, ip, iq, ir, V, fQ, bZ, is, fR, fS int32
	var fT, it, a2, fU, fV, fW, fX, fY, b0, fZ, f0, f1, f2, f3, f4, iu int32
	var b1, f5, f6, W, f7, b2, iv, f8, f9, ga, iw, a3, gb, gc, gd, ge int32
	var gf, b3, gg, gh, gi, gj, gk, gl, ix, b4, gm, gn, iy, a4, iz, a5 int32
	var iA, gp, a6, iB, b5, X, gq, gr, gs, gt, b6, gu, gv, gw, b7, gx int32
	var gy, iC, an, b8, iD, iE, p, iF, iG, iH, iI, iJ, z, gz, iK, gA int32
	var ao, b9, Y, iL, a7, iM, a8, iN, gB, a9, iO, ca, Z, gC, gD, gE int32
	var gF, cb, gG, gH, gI, cc, gJ, gK, iP, ap, cd, iQ, iR, ba, iS, iT int32
	var gL, iU, iV, iW, bb, bc, iX, gM, iY, b int32
	var A, gN, gO, ce, gP, aa, cf, gQ, iZ, i0, i1, i2 int64
	var i3 float64
	_, _, _, _, _, _ = hC, hD, hJ, hK, hP, hU
	gR = m.G0
	v = gR - 32
	m.G0 = v
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = gS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	switch gT + -9 {
	case 0, 23, 35, 49:
		goto aG
	default:
	case 31:
		goto aH
	case 57, 89, 95, 96:
		goto aI
	case 58:
		goto aJ
	case 59:
		goto aK
	case 63:
		goto aL
	case 64:
		goto aM
	case 66:
		goto aN
	case 67:
		goto aO
	case 69, 70, 74:
		goto aP
	case 76, 106, 113:
		goto aQ
	case 82:
		goto aR
	case 90:
		goto aS
	case 91, 93:
		goto aT
	case 98:
		goto aU
	case 99, 101:
		goto aV
	case 103:
		goto aW
	case 108:
		goto aX
	case 112:
		goto aY
	case 114:
		goto aZ
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ir, 16888500)
	a = m.M
	b = iq
a:
	m.G0 = v + 32
	return b
E:
	iY = Fn3305(m, aU, gM)
	a = m.M
	b = iY
	goto a
F:
	bc = 0
a0:
	iX = *(*int32)(unsafe.Add(a, uint32(aU+bc)))
	if iX != 0 {
		bc = bc + 4
		goto a0
	}
	gM = (bc + 0) >> 2
	goto E
G:
	if -1 < ba {
		goto a1
	}
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, iT, 16884045)
	a = m.M
	bb = iS
m:
	b = bb
	goto a
H:
	if f&3 == 0 {
		Z = f
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iL != 0 {
		goto a2
	}
	cd = f - f
a3:
	if -1 < cd {
		ba = cd
		goto G
	}
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, iR, 16877950)
	a = m.M
	b = iQ
	goto a
I:
	if -1 < p {
		goto a4
	}
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, iG, 16883995)
	a = m.M
	Y = iF
d:
	b = Y
	goto a
J:
	if c&3 == 0 {
		X = c
		goto e
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iy != 0 {
		goto a5
	}
	b8 = c - c
a6:
	if -1 < b8 {
		p = b8
		goto I
	}
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, iE, 16816660)
	a = m.M
	b = iD
	goto a
a7:
	W = Fn2792(m, d)
	a = m.M
	if d < 1 {
		goto K
	}
	if W == 0 {
		goto a8
	}
	f7 = d
	b2 = W + 16
a9:
	iv = Fn4477(m)
	a = m.M
	f8 = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, iv)
	a = m.M
	if f8 == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = f8
ba:
	f9 = f7 + -1
	if f9 != 0 {
		f7 = f9
		b2 = b2 + 4
		goto a9
	}
K:
	if W == 0 {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto n
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gf
	if gf != 0 {
		goto n
	}
	Fn2323(m, W)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	gh = 125
	if gg == gh {
		gn = b3
		goto L
	}
	gi = b3
	gj = gg
bb:
	gk = gj & 255
	gl = gk + -32
	if 26 < uint32(gl) {
		goto bc
	}
	if int32(1)<<(uint(gl)%32)&67112961 != 0 {
		goto M
	}
bc:
	if gk == 9 {
		goto M
	}
	ix = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ix, 16800391)
	a = m.M
bd:
	b = K
	goto a
be:
	V = Fn2792(m, g)
	a = m.M
	if g < 1 {
		goto N
	}
	if V == 0 {
		goto bf
	}
	fQ = g
	bZ = V + 16
bg:
	is = Fn4477(m)
	a = m.M
	fR = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, is)
	a = m.M
	if fR == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fR
bh:
	fS = fQ + -1
	if fS != 0 {
		fQ = fS
		bZ = bZ + 4
		goto bg
	}
N:
	if V == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fY
	if fY != 0 {
		goto o
	}
	Fn2323(m, V)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	f0 = 93
	if fZ == f0 {
		f6 = b0
		goto O
	}
	f1 = b0
	f2 = fZ
bi:
	f3 = f2 & 255
	f4 = f3 + -32
	if 26 < uint32(f4) {
		goto bj
	}
	if int32(1)<<(uint(f4)%32)&67112961 != 0 {
		goto P
	}
bj:
	if f3 == 9 {
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, iu, 16800391)
	a = m.M
bk:
	b = F
	goto a
aP:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1 + 4
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ig != 38 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1 + 8
	ih = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii + 1
	ij = m.T0[y].(func(*base.Module, int32) int32)(m, ih)
	a = m.M
	b = ij
	goto a
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fH + 4
	c = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if ie != 35 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fJ + 4
	if c == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if -1 < fK {
		p = fK
		goto I
	}
	goto J
aQ:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fB + 4
	f = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if id != 35 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fC + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fD + 4
	if f == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if -1 < fE {
		ba = fE
		goto G
	}
	goto H
aW:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fz + 4
	ic = *(*int32)(unsafe.Add(a, uint32(fz)))
	if ic != 0 {
		goto bo
	}
	fA = 19571624
bp:
	b = fA
	goto a
aJ:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fv + 4
	n = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(n) < 1114112 {
		goto bq
	}
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, h9, 17019090)
	a = m.M
	x = h8
b:
	b = x
	goto a
aS:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fq + 4
	h5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*uint8)(unsafe.Add(a, uint32(v)+31)) = uint8(h5)
	aZ = v + 31
	fr = 1
	if aZ == 0 {
		goto br
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bX = h6*24 + 19690980
S:
	b = bX
	goto a
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fl + 4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	iZ = *(*int64)(unsafe.Add(a, uint32(fm)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = i0
	fn = v + 8
	h1 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
	if bW == h1 {
		goto bs
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93]))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[94]))) = h3 + -1
	U = bW
T:
	Fn2386(m, U)
	a = m.M
	i1 = *(*int64)(unsafe.Add(a, uint32(fn)+8))
	*(*int64)(unsafe.Add(a, uint32(U+16))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(fn)))
	*(*int64)(unsafe.Add(a, uint32(U+8))) = i2
	fp = U
bt:
	b = fp
	goto a
aT:
	hW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fi = (hW + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = fi + 8
	i3 = *(*float64)(unsafe.Add(a, uint32(fi)))
	hX = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	bV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	if bV == hX {
		goto bu
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95]))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96]))) = hZ + -1
	al = bV
U:
	Fn2386(m, al)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al+8))) = i3
	fk = al
bv:
	b = fk
	goto a
aX:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 4
	aU = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if hV != 35 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd + 1
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fe + 4
	if aU == 0 {
		goto V
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if -1 < ff {
		gM = ff
		goto E
	}
	goto F
aN:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = (hQ + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = e8 + 8
	aa = *(*int64)(unsafe.Add(a, uint32(e8)))
	if 1024 < uint64(aa) {
		goto bx
	}
	ak = base.I32_wrap_i64(aa)<<4 + 19674560
h:
	b = ak
	goto a
aO:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = (hL + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = e4 + 8
	A = *(*int64)(unsafe.Add(a, uint32(e4)))
	if 1029 < uint64(A+5) {
		goto by
	}
	ai = base.I32_wrap_i64(A)<<4 + 19674560
i:
	b = ai
	goto a
aU:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eZ + 4
	ae = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1024 < uint32(ae) {
		goto bz
	}
	ag = ae<<4 + 19674560
j:
	b = ag
	goto a
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eY + 4
	hE = *(*int32)(unsafe.Add(a, uint32(eY)))
	hF = Fn1784(m, hE)
	a = m.M
	b = hF
	goto a
aM:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eT + 4
	ab = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1024 < uint32(ab) {
		goto bA
	}
	ad = ab<<4 + 19674560
k:
	b = ad
	goto a
aL:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eS + 4
	hx = *(*int32)(unsafe.Add(a, uint32(eS)))
	hy = Fn1784(m, hx)
	a = m.M
	b = hy
	goto a
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eR + 4
	hv = *(*int32)(unsafe.Add(a, uint32(eR)))
	hw = Fn1784(m, hv)
	a = m.M
	b = hw
	goto a
aZ:
	K = 0
	dp = 125
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dq == dp {
		dt = K
		goto bB
	}
	dr = 0
	ay = h + 1
	t = dr
	L = dr
	bu = dq
W:
	switch bu & 255 {
	case 0:
		goto bC
	default:
	case 9, 32, 35, 38, 44, 58:
		N = t
		O = L
		goto p
	case 40, 91, 123:
		goto bD
	case 41, 93, 125:
		goto bE
	}
	N = t
	O = L + base.B2i32(t == 0)
p:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ds = ay + 1
	if 0 < N {
		ay = ds
		t = N
		L = O
		bu = bv
		goto W
	}
	if bv&255 != dp {
		ay = ds
		t = N
		L = O
		bu = bv
		goto W
	}
	dt = O
bB:
	d = dt
bF:
	if d < 0 {
		b = K
		goto a
	}
	if d&1 == 0 {
		goto bG
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ha, 16800266)
	a = m.M
	P = Fn2792(m, d)
	a = m.M
	if d < 1 {
		goto X
	}
	if P == 0 {
		goto bH
	}
	du = d
	bw = P + 16
bI:
	hb = Fn4477(m)
	a = m.M
	dv = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hb)
	a = m.M
	if dv == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dv
bJ:
	dw = du + -1
	if dw != 0 {
		du = dw
		bw = bw + 4
		goto bI
	}
X:
	if P == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dC
	if dC != 0 {
		goto q
	}
	Fn2323(m, P)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dE = 125
	if dD == dE {
		dK = bx
		goto Y
	}
	dF = bx
	dG = dD
bK:
	dH = dG & 255
	dI = dH + -32
	if 26 < uint32(dI) {
		goto bL
	}
	if int32(1)<<(uint(dI)%32)&67112961 != 0 {
		goto Z
	}
bL:
	if dH == 9 {
		goto Z
	}
	hd = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, hd, 16800391)
	a = m.M
bM:
	b = g9
	goto a
aR:
	F = 0
	cB = 93
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cC == cB {
		cF = F
		goto bN
	}
	cD = 0
	as = h + 1
	s = cD
	G = cD
	bk = cC
aa:
	switch bk & 255 {
	case 0:
		goto bO
	default:
	case 9, 32, 35, 38, 44, 58:
		H = s
		I = G
		goto r
	case 40, 91, 123:
		goto bP
	case 41, 93, 125:
		goto bQ
	}
	H = s
	I = G + base.B2i32(s == 0)
r:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cE = as + 1
	if 0 < H {
		as = cE
		s = H
		G = I
		bk = bl
		goto aa
	}
	if bl&255 != cB {
		as = cE
		s = H
		G = I
		bk = bl
		goto aa
	}
	cF = I
bN:
	g = cF
bR:
	if g < 0 {
		b = F
		goto a
	}
	if -1 < g {
		goto bS
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	j = 0
ab:
	if j == 0 {
		goto be
	}
	if g == 0 {
		goto ac
	}
	bn = 0
	bo = 1 - g
bT:
	cS = Fn5127(m, l0, l1)
	a = m.M
	if cS != 0 {
		goto bU
	}
	av = 0
	aw = av - bo
	J = Fn2792(m, aw)
	a = m.M
	if aw < 1 {
		goto ad
	}
	if J == 0 {
		goto bV
	}
	cT = aw
	bp = J + 16
bW:
	g2 = Fn4477(m)
	a = m.M
	cU = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, g2)
	a = m.M
	if cU == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU
bX:
	cV = cT + -1
	if cV != 0 {
		cT = cV
		bp = bp + 4
		goto bW
	}
ad:
	if J == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto s
	}
	Fn2323(m, J)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c3 = 93
	if c2 == c3 {
		c9 = bq
		goto ae
	}
	c4 = bq
	c5 = c2
bY:
	c6 = c5 & 255
	c7 = c6 + -32
	if 26 < uint32(c7) {
		goto bZ
	}
	if int32(1)<<(uint(c7)%32)&67112961 != 0 {
		goto af
	}
bZ:
	if c6 == 9 {
		goto af
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, g4, 16800391)
	a = m.M
b0:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		b = av
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		b = av
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = av
	goto a
aH:
	aq = 41
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cg == aq {
		cj = 0
		goto b1
	}
	ch = 0
	ar = h + 1
	q = ch
	B = ch
	bd = cg
ag:
	switch bd & 255 {
	case 0:
		goto b2
	default:
	case 9, 32, 35, 38, 44, 58:
		C = q
		D = B
		goto t
	case 40, 91, 123:
		goto b3
	case 41, 93, 125:
		goto b4
	}
	C = q
	D = B + base.B2i32(q == 0)
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ci = ar + 1
	if 0 < C {
		ar = ci
		q = C
		B = D
		bd = be
		goto ag
	}
	if be&255 != aq {
		ar = ci
		q = C
		B = D
		bd = be
		goto ag
	}
	cj = D
b1:
	E = cj
b5:
	ck = 0
	if E < ck {
		cA = ck
		goto ah
	}
	r = Fn2792(m, E)
	a = m.M
	if r == 0 {
		goto b6
	}
	if E == 0 {
		goto ai
	}
	bf = r + 16
	bg = 1 - E
b7:
	cl = Fn5127(m, l0, l1)
	a = m.M
	if cl != 0 {
		goto b8
	}
	Fn5133(m, l0, l1, aq, 0-bg)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn == 0 {
		goto aj
	}
l:
	bj = 0
ak:
	b = bj
	goto a
aG:
	h = h + 1
	goto aF
b4:
	C = q + -1
	D = B
	goto t
b3:
	C = q + 1
	D = B + base.B2i32(q == 0)
	goto t
b2:
	gU = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gU, 16800365)
	a = m.M
	E = -1
	goto b5
aj:
	Fn2323(m, r)
	a = m.M
	goto l
b6:
	Fn5133(m, l0, l1, aq, E)
	a = m.M
	bj = 0
	goto ak
ah:
	bj = cA
	goto ak
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cr = 41
	if cq == cr {
		cz = bh
		goto al
	}
	cs = bh
	ct = cq
b9:
	cu = ct & 255
	cv = cu + -32
	if 26 < uint32(cv) {
		goto ca
	}
	if int32(1)<<(uint(cv)%32)&67112961 != 0 {
		goto am
	}
ca:
	if cu == 9 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gV, 16800391)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto l
	}
	goto aj
b8:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cl
	co = 1
	cp = bg + co
	if cp != co {
		bf = bf + 4
		bg = cp
		goto b7
	}
	goto ai
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
	cA = r
	goto ah
cb:
	cz = bi
	goto al
am:
	bi = cs + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cy != cr {
		cs = bi
		ct = cy
		goto b9
	}
	goto cb
bQ:
	H = s + -1
	I = G
	goto r
bP:
	H = s + 1
	I = G + base.B2i32(s == 0)
	goto r
bO:
	gW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gW, 16800365)
	a = m.M
	g = -1
	goto bR
bS:
	cG = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97])))
	if au == cG {
		goto cc
	}
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97]))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[98]))) = gY + -1
	Fn2386(m, au)
	a = m.M
	i = au
cd:
	if g != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
cf:
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+3836)))
	cO = cN + 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bm = i + -8
	*(*int32)(unsafe.Add(a, uint32(cP))) = bm
	cQ = i + -4
	g0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP | g0&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = g
	*(*int32)(unsafe.Add(a, uint32(i+8))) = g
	cR = cM + 3824
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cN
	*(*int32)(unsafe.Add(a, uint32(cO))) = bm
	j = i
	goto ab
an:
	j = cL
	goto ab
cc:
	cH = Fn4588(m, 19608672)
	a = m.M
	if cH == 0 {
		cL = cG
		goto an
	}
	i = cH
	goto cd
ce:
	cI = Fn2580(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cI
	if cI != 0 {
		goto cf
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto ao
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto ao
	}
	Fn2323(m, i)
	a = m.M
ao:
	gZ = Fn4493(m)
	a = m.M
	cL = gZ
	goto an
ac:
	de = 93
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if df == de {
		dl = bs
		goto ap
	}
	dg = bs
	dh = df
cg:
	di = dh & 255
	dj = di + -32
	if 26 < uint32(dj) {
		goto ch
	}
	if int32(1)<<(uint(dj)%32)&67112961 != 0 {
		goto aq
	}
ch:
	if di == 9 {
		goto aq
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, g7, 16800391)
	a = m.M
	dm = g6
ci:
	if dm == 0 {
		goto cj
	}
	b = j
	goto a
bU:
	g5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(g5+bn))) = cS
	dc = 1
	dd = bo + dc
	if dd != dc {
		bn = bn + 4
		bo = dd
		goto bT
	}
	goto ac
bV:
	cW = aw
ck:
	g3 = Fn4477(m)
	a = m.M
	ax = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, g3)
	a = m.M
	if ax == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		goto u
	}
	Fn2323(m, ax)
	a = m.M
u:
	cZ = cW + -1
	if cZ != 0 {
		cW = cZ
		goto ck
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
	goto b0
cl:
	c9 = br
	goto ae
af:
	br = c4 + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if c8 != c3 {
		c4 = br
		c5 = c8
		goto bY
	}
	goto cl
cj:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		b = F
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		b = F
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = F
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dl + 1
	dm = 1
	goto ci
cm:
	dl = bt
	goto ap
aq:
	bt = dg + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dk != de {
		dg = bt
		dh = dk
		goto cg
	}
	goto cm
bE:
	N = t + -1
	O = L
	goto p
bD:
	N = t + 1
	O = L + base.B2i32(t == 0)
	goto p
bC:
	g8 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, g8, 16800365)
	a = m.M
	d = -1
	goto bF
bG:
	he = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[88])))
	if aB == he {
		goto cn
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[88]))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89]))) = hg + -1
	Fn2386(m, aB)
	a = m.M
	u = aB
co:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[7]))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+3836)))
	dP = dO + 4
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bz = u + -8
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bz
	dR = u + -4
	hh = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ | hh&3
	*(*int32)(unsafe.Add(a, uint32(u+28))) = dM
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(u+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+8))) = dM
	dS = dN + 3824
	hi = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = hi + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dO
	*(*int32)(unsafe.Add(a, uint32(dP))) = bz
	e = u
cp:
	if e == 0 {
		goto a7
	}
	if d == 0 {
		goto ar
	}
	aC = 0
cq:
	l = Fn5127(m, l0, l1)
	a = m.M
	if l != 0 {
		goto cr
	}
	aD = aC ^ -1 + d
	Q = Fn2792(m, aD)
	a = m.M
	if aD < 1 {
		goto as
	}
	if Q == 0 {
		goto cs
	}
	dT = aD
	bA = Q + 16
ct:
	hj = Fn4477(m)
	a = m.M
	dU = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hj)
	a = m.M
	if dU == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU
cu:
	dV = dT + -1
	if dV != 0 {
		dT = dV
		bA = bA + 4
		goto ct
	}
as:
	if Q == 0 {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d1
	if d1 != 0 {
		goto v
	}
	Fn2323(m, Q)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	d3 = 125
	if d2 == d3 {
		d9 = bB
		goto at
	}
	d4 = bB
	d5 = d2
cv:
	d6 = d5 & 255
	d7 = d6 + -32
	if 26 < uint32(d7) {
		goto cw
	}
	if int32(1)<<(uint(d7)%32)&67112961 != 0 {
		goto au
	}
cw:
	if d6 == 9 {
		goto au
	}
	hl = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, hl, 16800391)
	a = m.M
cx:
	bD = 0
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		b = bD
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		b = bD
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = bD
	goto a
bH:
	dx = d
cy:
	hc = Fn4477(m)
	a = m.M
	az = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hc)
	a = m.M
	if az == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto w
	}
	Fn2323(m, az)
	a = m.M
w:
	dA = dx + -1
	if dA != 0 {
		dx = dA
		goto cy
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dK + 1
	goto bM
cz:
	dK = by
	goto Y
Z:
	by = dF + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dJ != dE {
		dF = by
		dG = dJ
		goto bK
	}
	goto cz
cn:
	dL = Fn4588(m, 19611248)
	a = m.M
	if dL != 0 {
		u = dL
		goto co
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto cp
ar:
	eG = 125
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eH == eG {
		eN = bK
		goto av
	}
	eI = bK
	eJ = eH
cA:
	eK = eJ & 255
	eL = eK + -32
	if 26 < uint32(eL) {
		goto cB
	}
	if int32(1)<<(uint(eL)%32)&67112961 != 0 {
		goto aw
	}
cB:
	if eK == 9 {
		goto aw
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, hu, 16800391)
	a = m.M
	eO = ht
cC:
	if eO == 0 {
		goto cD
	}
	b = e
	goto a
cr:
	k = Fn5127(m, l0, l1)
	a = m.M
	if k == 0 {
		goto cE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if hm&32 != 0 {
		goto cF
	}
	if bE == 19614240 {
		goto cG
	}
	hn = Fn2866(m, bE, 19614240)
	a = m.M
	if hn == 0 {
		goto cH
	}
cG:
	ho = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ho, 16789825)
	a = m.M
	bF = -1
ax:
	if -1 < bF {
		goto cI
	}
cE:
	aF = d - aC + -2
	R = Fn2792(m, aF)
	a = m.M
	if aF < 1 {
		goto ay
	}
	if R == 0 {
		goto cJ
	}
	ee = aF
	bG = R + 16
cK:
	hq = Fn4477(m)
	a = m.M
	ef = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hq)
	a = m.M
	if ef == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ef
cL:
	eg = ee + -1
	if eg != 0 {
		ee = eg
		bG = bG + 4
		goto cK
	}
ay:
	if R == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto x
	}
	Fn2323(m, R)
	a = m.M
x:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	eo = 125
	if en == eo {
		eu = bH
		goto az
	}
	ep = bH
	eq = en
cM:
	er = eq & 255
	es = er + -32
	if 26 < uint32(es) {
		goto cN
	}
	if int32(1)<<(uint(es)%32)&67112961 != 0 {
		goto aA
	}
cN:
	if er == 9 {
		goto aA
	}
	hs = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, hs, 16800391)
	a = m.M
cO:
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		goto aB
	}
	Fn2323(m, l)
	a = m.M
aB:
	if k == 0 {
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	if ey != 0 {
		goto y
	}
	Fn2323(m, k)
	a = m.M
y:
	bJ = 0
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		b = bJ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		b = bJ
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = bJ
	goto a
cs:
	dW = aD
cP:
	hk = Fn4477(m)
	a = m.M
	aE = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hk)
	a = m.M
	if aE == 0 {
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto z
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto z
	}
	Fn2323(m, aE)
	a = m.M
z:
	dZ = dW + -1
	if dZ != 0 {
		dW = dZ
		goto cP
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9 + 1
	goto cx
cQ:
	d9 = bC
	goto at
au:
	bC = d4 + 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if d8 != d3 {
		d4 = bC
		d5 = d8
		goto cv
	}
	goto cQ
cI:
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aC
	}
	Fn2323(m, l)
	a = m.M
aC:
	eD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eD {
		goto aD
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eE
	if eE != 0 {
		goto aD
	}
	Fn2323(m, k)
	a = m.M
aD:
	eF = aC + 2
	if eF < d {
		aC = eF
		goto cq
	}
	goto ar
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ec + 1
cR:
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ed + 1
cS:
	hp = Fn1946(m, e, l, k)
	a = m.M
	bF = hp
	goto ax
cH:
	Fn4503(m, 16937485, 2799)
	a = m.M
	bF = -1
	goto ax
cJ:
	eh = aF
cT:
	hr = Fn4477(m)
	a = m.M
	aG = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, hr)
	a = m.M
	if aG == 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto A
	}
	Fn2323(m, aG)
	a = m.M
A:
	ek = eh + -1
	if ek != 0 {
		eh = ek
		goto cT
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
	goto cO
cU:
	eu = bI
	goto az
aA:
	bI = ep + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if et != eo {
		ep = bI
		eq = et
		goto cM
	}
	goto cU
cD:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		b = K
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		b = K
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = K
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN + 1
	eO = 1
	goto cC
cV:
	eN = bL
	goto av
aw:
	bL = eI + 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eM != eG {
		eI = bL
		eJ = eM
		goto cA
	}
	goto cV
bA:
	if 1073741823 < uint32(ab) {
		goto cW
	}
	hz = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	if aI == hz {
		goto cX
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21]))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22]))) = hB + -1
	Fn2386(m, aI)
	a = m.M
	aJ = aI
cY:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = ab
	eV = 8
	*(*int32)(unsafe.Add(a, uint32(aJ+eV))) = eV
	ad = aJ
	goto k
cW:
	S = Fn2589(m, 20)
	a = m.M
	if S != 0 {
		goto cZ
	}
	hD = Fn4493(m)
	a = m.M
	ad = 0
	goto k
cX:
	ac = Fn2589(m, 16)
	a = m.M
	if ac == 0 {
		hC = Fn4493(m)
		a = m.M
		ad = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 19610276
	eU = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < eU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = eU + 1
c0:
	Fn2386(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = 1
	aJ = ac
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 19610276
	eW = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < eW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = eW + 1
c1:
	Fn2386(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 16
	bM = ab
	bN = S + 12
c2:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM & 1073741823
	eX = int32(uint32(bM) >> 30)
	if eX != 0 {
		bM = eX
		bN = bN + 4
		goto c2
	}
	ad = S
	goto k
bz:
	if 1073741823 < uint32(ae) {
		goto c3
	}
	hG = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	if aL == hG {
		goto c4
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22]))) = hI + -1
	Fn2386(m, aL)
	a = m.M
	aM = aL
c5:
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = ae
	e1 = 8
	*(*int32)(unsafe.Add(a, uint32(aM+e1))) = e1
	ag = aM
	goto j
c3:
	T = Fn2589(m, 20)
	a = m.M
	if T != 0 {
		goto c6
	}
	hK = Fn4493(m)
	a = m.M
	ag = 0
	goto j
c4:
	af = Fn2589(m, 16)
	a = m.M
	if af == 0 {
		hJ = Fn4493(m)
		a = m.M
		ag = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 19610276
	e0 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < e0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e0 + 1
c7:
	Fn2386(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 1
	aM = af
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 19610276
	e2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < e2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e2 + 1
c8:
	Fn2386(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 16
	bO = ae
	bP = T + 12
c9:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO & 1073741823
	e3 = int32(uint32(bO) >> 30)
	if e3 != 0 {
		bO = e3
		bP = bP + 4
		goto c9
	}
	ag = T
	goto j
by:
	if 2147483646 < uint64(A+1073741823) {
		goto da
	}
	hM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
	if aO == hM {
		goto db
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[21]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22]))) = hO + -1
	Fn2386(m, aO)
	a = m.M
	aP = aO
dc:
	bQ = base.I32_wrap_i64(A)
	e6 = bQ >> 31
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = bQ ^ e6 - e6
	e7 = 8
	*(*int32)(unsafe.Add(a, uint32(aP+e7))) = int32(uint32(bQ)>>30)&2 | e7
	ai = aP
	goto i
da:
	gN = A >> 63
	gO = A ^ gN - gN
	if uint64(gO) < 1152921504606846976 {
		goto dd
	}
	bR = 3
de:
	aQ = Fn1781(m, bR)
	a = m.M
	if aQ != 0 {
		goto df
	}
	ai = 0
	goto i
db:
	ah = Fn2589(m, 16)
	a = m.M
	if ah == 0 {
		hP = Fn4493(m)
		a = m.M
		ai = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 19610276
	e5 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < e5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e5 + 1
dg:
	Fn2386(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = 1
	aP = ah
	goto dc
df:
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = bR<<3 | base.I32_wrap_i64(int64(uint64(A)>>62))&2
	bS = aQ + 12
	ce = gO
dh:
	*(*int32)(unsafe.Add(a, uint32(bS))) = base.I32_wrap_i64(ce) & 1073741823
	gP = int64(uint64(ce) >> 30)
	if gP != 0 {
		bS = bS + 4
		ce = gP
		goto dh
	}
	ai = aQ
	goto i
dd:
	bR = 2
	goto de
bx:
	if 1073741823 < uint64(aa) {
		goto di
	}
	hR = 0
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	if aS == hR {
		goto dj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21]))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22]))) = hT + -1
	Fn2386(m, aS)
	a = m.M
	aT = aS
dk:
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = base.I32_wrap_i64(aa)
	fa = 8
	*(*int32)(unsafe.Add(a, uint32(aT+fa))) = fa
	ak = aT
	goto h
di:
	if uint64(aa) < 1152921504606846976 {
		goto dl
	}
	fb = 3
dm:
	bT = Fn1781(m, fb)
	a = m.M
	if bT != 0 {
		goto dn
	}
	ak = 0
	goto h
dj:
	aj = Fn2589(m, 16)
	a = m.M
	if aj == 0 {
		hU = Fn4493(m)
		a = m.M
		ak = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 19610276
	e9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < e9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e9 + 1
do:
	Fn2386(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = 1
	aT = aj
	goto dk
dn:
	cf = aa
	bU = bT + 12
dp:
	*(*int32)(unsafe.Add(a, uint32(bU))) = base.I32_wrap_i64(cf) & 1073741823
	gQ = int64(uint64(cf) >> 30)
	if gQ != 0 {
		cf = gQ
		bU = bU + 4
		goto dp
	}
	ak = bT
	goto h
dl:
	fb = 2
	goto dm
V:
	fg = 19619644
	fh = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < fh {
		b = fg
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = fh + 1
	b = fg
	goto a
bw:
	if aU != 0 {
		goto F
	}
	goto V
bu:
	aW = Fn2589(m, 16)
	a = m.M
	if aW == 0 {
		h0 = Fn4493(m)
		a = m.M
		fk = h0
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = 19603868
	fj = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < fj {
		al = aW
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = fj + 1
	al = aW
	goto U
bs:
	aY = Fn2589(m, 24)
	a = m.M
	if aY == 0 {
		h4 = Fn4493(m)
		a = m.M
		fp = h4
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = 19579228
	fo = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < fo {
		U = aY
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = fo + 1
	U = aY
	goto T
br:
	w = Fn2589(m, 18)
	a = m.M
	if w == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19575216
	fs = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < fs {
		goto dr
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = fs + 1
dr:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = fr
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(w+17))) = uint8(h7)
	a0 = w
ds:
	if aZ == 0 {
		fu = a0
		goto aE
	}
	base.MemoryCopy(m, a0+16, aZ, fr)
	bX = a0
	goto S
aE:
	bX = fu
	goto S
dq:
	ft = Fn4493(m)
	a = m.M
	if ft != 0 {
		a0 = ft
		goto ds
	}
	fu = 0
	goto aE
bq:
	if 255 < uint32(n) {
		goto dt
	}
	if uint32(n) < 128 {
		goto du
	}
	fw = n<<5 + 19723380
dv:
	x = fw
	goto b
dt:
	o = Fn3297(m, 1, n)
	a = m.M
	if o != 0 {
		goto dw
	}
	x = 0
	goto b
du:
	fw = n*24 + 19724404
	goto dv
dw:
	am = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if am&28 != 8 {
		goto dx
	}
	if am&32 == 0 {
		goto dy
	}
	if am&64 != 0 {
		goto dz
	}
	fx = 28
dA:
	*(*uint16)(unsafe.Add(a, uint32(o+fx))) = uint16(n)
	x = o
	goto b
dx:
	if am&32 == 0 {
		goto dB
	}
	if am&64 != 0 {
		goto dC
	}
	fy = 28
dD:
	*(*int32)(unsafe.Add(a, uint32(o+fy))) = n
	x = o
	goto b
dy:
	ia = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint16)(unsafe.Add(a, uint32(ia))) = uint16(n)
	x = o
	goto b
dz:
	fx = 20
	goto dA
dB:
	ib = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = n
	x = o
	goto b
dC:
	fy = 20
	goto dD
bo:
	fA = 19571608
	goto bp
R:
	fF = 19619644
	fG = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < fG {
		b = fF
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = fG + 1
	b = fF
	goto a
bn:
	if f != 0 {
		goto H
	}
	goto R
Q:
	fL = 19619644
	fM = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < fM {
		b = fL
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = fM + 1
	b = fL
	goto a
bm:
	if c != 0 {
		goto J
	}
	goto Q
bl:
	if y == 0 {
		goto dE
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik+-1))))
	if il == 78 {
		b = y
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fN + 1
	b = y
	goto a
dE:
	bY = 0
	im = *(*int32)(unsafe.Add(a, _consts[5]))
	fO = *(*int32)(unsafe.Add(a, uint32(im+88)))
	if fO == bY {
		fP = bY
		goto dF
	}
	in = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	fP = in
dF:
	if fP != 0 {
		b = bY
		goto a
	}
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ip, 16888464)
	a = m.M
	b = io
	goto a
bf:
	fT = g
dG:
	it = Fn4477(m)
	a = m.M
	a2 = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, it)
	a = m.M
	if a2 == 0 {
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fU {
		goto B
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fV
	if fV != 0 {
		goto B
	}
	Fn2323(m, a2)
	a = m.M
B:
	fW = fT + -1
	if fW != 0 {
		fT = fW
		goto dG
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f6 + 1
	goto bk
dH:
	f6 = b1
	goto O
P:
	b1 = f1 + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if f5 != f0 {
		f1 = b1
		f2 = f5
		goto bi
	}
	goto dH
a8:
	ga = d
dI:
	iw = Fn4477(m)
	a = m.M
	a3 = Fn5127(m, l0, l1)
	a = m.M
	Fn4456(m, iw)
	a = m.M
	if a3 == 0 {
		goto C
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gb {
		goto C
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gc
	if gc != 0 {
		goto C
	}
	Fn2323(m, a3)
	a = m.M
C:
	gd = ga + -1
	if gd != 0 {
		ga = gd
		goto dI
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn + 1
	goto bd
dJ:
	gn = b4
	goto L
M:
	b4 = gi + 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if gm != gh {
		gi = b4
		gj = gm
		goto bb
	}
	goto dJ
f:
	b8 = an - c
	goto a6
e:
	gq = X + -5
	gr = X + -4
dK:
	gs = 4
	gt = gq + gs
	b6 = gr + gs
	gu = *(*int32)(unsafe.Add(a, uint32(b6)))
	gv = -2139062144
	if (16843008-gu|gu)&gv == gv {
		gq = gt
		gr = b6
		goto dK
	}
	gw = gt
	b7 = b6
dL:
	gx = 1
	gy = gw + gx
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if iC != 0 {
		gw = gy
		b7 = b7 + gx
		goto dL
	}
	an = gy
	goto f
a5:
	a4 = c + 1
	if a4&3 == 0 {
		X = a4
		goto e
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if iz == 0 {
		an = a4
		goto f
	}
	a5 = c + 2
	if a5&3 == 0 {
		X = a5
		goto e
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if iA == 0 {
		an = a5
		goto f
	}
	gp = 3
	a6 = c + gp
	if a6&gp == 0 {
		X = a6
		goto e
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if iB == 0 {
		an = a6
		goto f
	}
	b5 = c + 4
	if b5&3 != 0 {
		an = b5
		goto f
	}
	X = b5
	goto e
a4:
	if c == 0 {
		goto dM
	}
	if p == 1 {
		iH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		Y = iH*24 + 19690980
		goto d
	}
dM:
	if p == 0 {
		Y = 19690960
		goto d
	}
	if !(uint32(p) < 2147483631) {
		iI = 0
		iJ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, iJ, 16905618)
		a = m.M
		Y = iI
		goto d
	}
	z = Fn2589(m, p+17)
	a = m.M
	if z == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19575216
	gz = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < gz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = gz + 1
dO:
	Fn2386(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(z+8))) = p
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(z+p+16))) = uint8(iK)
	ao = z
dP:
	if c == 0 {
		b9 = ao
		goto D
	}
	if p == 0 {
		b9 = ao
		goto D
	}
	base.MemoryCopy(m, ao+16, c, p)
	Y = ao
	goto d
D:
	Y = b9
	goto d
dN:
	gA = Fn4493(m)
	a = m.M
	if gA != 0 {
		ao = gA
		goto dP
	}
	b9 = 0
	goto D
g:
	cd = ap - f
	goto a3
c:
	gC = Z + -5
	gD = Z + -4
dQ:
	gE = 4
	gF = gC + gE
	cb = gD + gE
	gG = *(*int32)(unsafe.Add(a, uint32(cb)))
	gH = -2139062144
	if (16843008-gG|gG)&gH == gH {
		gC = gF
		gD = cb
		goto dQ
	}
	gI = gF
	cc = cb
dR:
	gJ = 1
	gK = gI + gJ
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if iP != 0 {
		gI = gK
		cc = cc + gJ
		goto dR
	}
	ap = gK
	goto g
a2:
	a7 = f + 1
	if a7&3 == 0 {
		Z = a7
		goto c
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if iM == 0 {
		ap = a7
		goto g
	}
	a8 = f + 2
	if a8&3 == 0 {
		Z = a8
		goto c
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if iN == 0 {
		ap = a8
		goto g
	}
	gB = 3
	a9 = f + gB
	if a9&gB == 0 {
		Z = a9
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if iO == 0 {
		ap = a9
		goto g
	}
	ca = f + 4
	if ca&3 != 0 {
		ap = ca
		goto g
	}
	Z = ca
	goto c
a1:
	if f != 0 {
		gL = 0
		iU = Fn3308(m, f, ba, 1, gL, gL)
		a = m.M
		bb = iU
		goto m
	}
	if ba == 0 {
		bb = 19697544
		goto m
	}
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, iW, 16884097)
	a = m.M
	bb = iV
	goto m
}
func Fn5276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, ak, cb, cc, al, W, cd, am, an, i, ao, ap, ce, X, Y, aq int32
	var cf, ar, b, Z, j, cg, as, at, g, e, ch, au, aa, av, ci, aw int32
	var cj, d, k, ck, ax, ay, h, f, cl, az, cm, aA, cn, l, aB, aC int32
	var aD, ab, aE, n, aF, aG, aH, ac, aI, o, aJ, aK, aL, ad, aM, p int32
	var aN, aO, aP, ae, aQ, q, aR, aS, aT, af, aU, r, aV, aW, aX, ag int32
	var aY, s, aZ, a0, a1, ah, a2, t, a3, a4, a5, ai, a6, u, a7, a8 int32
	var a9, v, ba, bb, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, F int32
	var bu, bv, G, bw, bx, H, by, bz, I, bA, bB, co, bC, J, bD, bE int32
	var bF, K, bG, bH, bI, cp, bJ, L, bK, cq, N, cr, O, bL, bM, bN int32
	var cs, ct, bO, bP, bQ, cu, cv, bR, cw, bS, bT, bU, cx, P, bV, bW int32
	var Q, bX, bY, R, bZ, b0, S, b1, b2, cy, cz, aj, cA, b3, cB, T int32
	var b4, b5, U, b6, b7, cC, b8, cD, b9 int32
	var ca, c int64
	_, _, _, _, _, _, _ = cf, cg, ch, ci, ck, cl, co
	V = 0
	ak = l0 + 3720
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	cc = m.G0
	al = 16
	W = cc - al
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	cd = Fn5582(m, l1, 16848226, V, V)
	a = m.M
	m.G0 = W + al
	if -1 < cd {
		goto a
	}
	am = 0
	an = l1 + 88
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if i == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	X = ce + 920
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y != 0 {
		goto K
	}
	aq = 1
L:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aq)
	if Y == 0 {
		goto M
	}
	cf = Fn5057(m, X, -1, 0)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if ar == 0 {
		goto N
	}
	b = cb + 920
	Z = ar
O:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cg = base.B2i32(j == 1)
	if j == 1 {
		goto P
	}
	as = j
Q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	if j == 1 {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at&1 == 0 {
		goto H
	}
	g = at
R:
	if g&2 == 0 {
		goto S
	}
	Fn5157(m, b, 1905, b)
	a = m.M
G:
	Fn5277(m, Z)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto T
	}
	av = 1
U:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	if aa == 0 {
		goto V
	}
	ci = Fn5057(m, b, -1, 0)
	a = m.M
V:
	aw = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aw != 0 {
		Z = aw
		goto O
	}
N:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = cj + 920
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = base.B2i32(k == 1)
	if k == 1 {
		goto W
	}
	ax = k
X:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	if k == 1 {
		goto I
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay&1 == 0 {
		goto J
	}
	h = ay
Y:
	if h&2 == 0 {
		goto Z
	}
	Fn5157(m, d, 1905, d)
	a = m.M
I:
	cm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cm != l0 {
		goto aa
	}
	aA = l1 + 16
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn & -65
aa:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = aD
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = ca
	ab = 114064
ab:
	aE = l0 + ab
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	aH = ab + 4
	if aH != 114140 {
		ab = aH
		goto ab
	}
	ac = 114140
ac:
	aI = l0 + ac
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	aL = ac + 4
	if aL != 114216 {
		ac = aL
		goto ac
	}
	ad = 114216
ad:
	aM = l0 + ad
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	aP = ad + 4
	if aP != 114292 {
		ad = aP
		goto ad
	}
	ae = 114292
ae:
	aQ = l0 + ae
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	aT = ae + 4
	if aT != 114368 {
		ae = aT
		goto ae
	}
	af = 114368
af:
	aU = l0 + af
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	aX = af + 4
	if aX != 114444 {
		af = aX
		goto af
	}
	ag = 114444
ag:
	aY = l0 + ag
	s = *(*int32)(unsafe.Add(a, uint32(aY)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	a1 = ag + 4
	if a1 != 114520 {
		ag = a1
		goto ag
	}
	ah = 114520
ah:
	a2 = l0 + ah
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	a5 = ah + 4
	if a5 != 114596 {
		ah = a5
		goto ah
	}
	ai = 114596
ai:
	a6 = l0 + ai
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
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
	a9 = ai + 4
	if a9 != 114672 {
		ai = a9
		goto ai
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if x == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto m
	}
	Fn2323(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto n
	}
	Fn2323(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto o
	}
	Fn2323(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	if A == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto p
	}
	Fn2323(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	if B == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto q
	}
	Fn2323(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if C == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto r
	}
	Fn2323(m, C)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = 0
	Fn4878(m, l0+4136)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113]))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto s
	}
	Fn2323(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if E == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto t
	}
	Fn2323(m, E)
	a = m.M
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if F == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto u
	}
	Fn2323(m, F)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if G == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto v
	}
	Fn2323(m, G)
	a = m.M
v:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	if H == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = 0
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto w
	}
	Fn2323(m, H)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if I == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto x
	}
	Fn2323(m, I)
	a = m.M
x:
	Fn3725(m, l0)
	a = m.M
	Fn7387(m, l0)
	a = m.M
	co = Fn4575(m, l1, 2, 1)
	a = m.M
	bC = l0 + 3816
	J = *(*int32)(unsafe.Add(a, uint32(bC)))
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto y
	}
	Fn2323(m, J)
	a = m.M
y:
	bF = l0 + 3820
	K = *(*int32)(unsafe.Add(a, uint32(bF)))
	if K == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto z
	}
	Fn2323(m, K)
	a = m.M
z:
	bI = l0 + 3804
	cp = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn2578(m, cp)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+3740)))
	L = 4
	bK = bJ + L
	cq = *(*int32)(unsafe.Add(a, uint32(bK)))
	N = 3
	cr = *(*int32)(unsafe.Add(a, uint32(l0+3744)))
	O = -4
	bL = cr & O
	*(*int32)(unsafe.Add(a, uint32(bK))) = cq&N | bL
	*(*int32)(unsafe.Add(a, uint32(bL))) = bJ
	bM = *(*int32)(unsafe.Add(a, uint32(l0+3756)))
	bN = bM + L
	cs = *(*int32)(unsafe.Add(a, uint32(bN)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+3760)))
	bO = ct & O
	*(*int32)(unsafe.Add(a, uint32(bN))) = cs&N | bO
	*(*int32)(unsafe.Add(a, uint32(bO))) = bM
	bP = *(*int32)(unsafe.Add(a, uint32(l0+3772)))
	bQ = bP + L
	cu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+3776)))
	bR = cv & O
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cu&N | bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l0+3792)))
	bS = cw & O
	bT = *(*int32)(unsafe.Add(a, uint32(l0+3788)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = bT + L
	cx = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = cx&N | bS
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto A
	}
	Fn2323(m, P)
	a = m.M
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if Q == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto B
	}
	Fn2323(m, Q)
	a = m.M
B:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if R == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto C
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto C
	}
	Fn2323(m, R)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if S == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		goto D
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		goto D
	}
	Fn2323(m, S)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	if cy == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = 0
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aq = Y
	goto L
P:
	as = 0
	goto Q
H:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	goto H
S:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ch = base.B2i32(e == g&255)
	if e == g&255 {
		goto al
	}
	au = e
am:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	if e == g&255 {
		goto G
	}
	if e&1 != 0 {
		g = e
		goto R
	}
	goto ak
al:
	au = 0
	goto am
T:
	av = aa
	goto U
W:
	ax = 0
	goto X
J:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	goto J
Z:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cl = base.B2i32(f == h&255)
	if f == h&255 {
		goto ao
	}
	az = f
ap:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(az)
	if f == h&255 {
		goto I
	}
	if f&1 != 0 {
		h = f
		goto Y
	}
	goto an
ao:
	az = 0
	goto ap
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if cz == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))) = 0
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aj = l0 + 3840
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn1976(m, cA)
	a = m.M
	b3 = l0 + 3844
	cB = *(*int32)(unsafe.Add(a, uint32(b3)))
	Fn1976(m, cB)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(aj)))
	if T == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto E
	}
	Fn2323(m, T)
	a = m.M
E:
	U = *(*int32)(unsafe.Add(a, uint32(b3)))
	if U == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3844))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto F
	}
	Fn2323(m, U)
	a = m.M
F:
	cC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cC != l0 {
		goto ar
	}
	b8 = l1 + 16
	cD = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = cD | 64
ar:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = c
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = uint8(b9)
	base.MemoryFill(m, l0+5692, b9, int32(98))
	return
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, c, e, ak, y, bT, bU, bV, al, O, am, an, bW, ao, bX, bY int32
	var ap, z, bZ, aq, b0, t, b1, b2, b3, u, b4, ar, as, p, b5, at int32
	var au, b6, av, b7, aw, ax, b8, ay, P, az, aA, b9, q, aB, ca, aC int32
	var aD, aE, A, Q, cb, cc, R, aF, aG, aH, cd, B, ce, C, D, aI int32
	var g, l, aJ, cf, aK, aL, cg, aM, aN, aO, aP, ch, aQ, j, aR, aS int32
	var ci, S, E, aT, aU, cj, ck, aV, aW, F, aX, aY, n, T, aZ, a0 int32
	var cl, cm, a1, a2, v, a3, a4, cn, a5, a6, G, a7, a8, r, co, cp int32
	var H, cq, cr, cs, a9, U, ct, h, ba, bb, cu, cv, f, k, s, I int32
	var J, bc, bd, be, V, W, cw, cx, X, cy, bf, Y, i, w, cz, bg int32
	var Z, bh, cA, cB, bi, cC, cD, bj, bk, bl, bm, bn, K, aa, ab, bo int32
	var bp, bq, ac, br, cE, bs, ad, ae, bt, cF, cG, bu, cH, o, bv, af int32
	var bw, cI, cJ, bx, by, cK, cL, bz, ag, cM, bA, bB, bC, bD, bE, bF int32
	var cN, bG, ah, cO, bH, cP, cQ, cR, ai, cS, bI, bJ, cT, cU, bK, L int32
	var cV, cW, cX, bL, aj, bM, bN, bO, cY, d, b, bP, bQ, N, x, cZ int32
	var c0, bR, c1, c2 int32
	_ = b8
	bS = m.G0
	c = bS - 16
	m.G0 = c
	e = l0 & -2
	ak = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	if bT&2 == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, _consts[7]))
	bV = *(*int32)(unsafe.Add(a, uint32(y+180)))
	al = bV + -1
	O = bU + al*28
	am = O + 91548
	if 10 < uint32(al) {
		goto E
	}
	an = O + 97240
F:
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	if bW == y {
		goto G
	}
	ao = an
H:
	bX = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	ap = bX
I:
	if ap == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	bZ = 72
	aq = *(*int32)(unsafe.Add(a, uint32(z+bZ)))
	b0 = *(*int32)(unsafe.Add(a, _consts[132]))
	if aq != b0 {
		goto J
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+6))))
	if b2 != 1 {
		goto a
	}
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b4 != 19646544 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if ar != -1 {
		aA = ar
		goto p
	}
K:
	as = Fn2347(m, l2)
	a = m.M
	if as != -1 {
		aA = as
		goto p
	}
	p = Fn4477(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if b5 == at {
		goto L
	}
	Fn4456(m, p)
	a = m.M
	q = -1
h:
	m.G0 = u + 16
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if ca == 19608144 {
		goto a
	}
M:
	if 65535 < uint32(q) {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = *(*int32)(unsafe.Add(a, uint32(t+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE != 0 {
		Q = aE
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[133])))
	if A == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[133]))) = A + 1
O:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = A
	Q = A
N:
	if Q == 0 {
		goto a
	}
	cb = 190
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cb)
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = Q
	cc = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cc)
d:
	m.G0 = c + 16
	return
a:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c0)
	bR = l1 + 2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1&7<<1)+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(c2)
	goto d
D:
	bY = *(*int32)(unsafe.Add(a, uint32(y+132)))
	ap = bY
	goto I
E:
	an = am
	goto F
G:
	ao = am
	goto H
J:
	R = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if -1 < R {
		goto P
	}
	if aq != 978 {
		goto a
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = 12
	aH = c + aG
	cd = m.G0
	B = cd - 16
	m.G0 = B
	ce = Fn2868(m, z, l2, B+aG)
	a = m.M
	if aH == aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce
Q:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 1 {
		g = 0
		goto j
	}
	if C&1 != 0 {
		goto R
	}
	g = C
j:
	m.G0 = B + 16
	if g == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if aJ&256 != 0 {
		goto S
	}
	j = 9
e:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	if uint32(j+-5) < 4 {
		goto q
	}
	if j != 1 {
		goto a
	}
q:
	ci = Fn5471(m, e, l2, c+8, c+4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU == 0 {
		x = E
		goto f
	}
	goto a
p:
	b9 = Fn1934(m, t, l2, aA, c+12)
	a = m.M
	q = b9
	goto h
L:
	au = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if au != 19614240 {
		goto U
	}
	aw = 17017318
	ax = at
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = l2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	b8 = Fn4454(m, ax, aw, u)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		q = -1
		goto h
	}
	P = -1
	az = ay + P
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		q = P
		goto h
	}
	Fn2323(m, p)
	a = m.M
	q = P
	goto h
U:
	b6 = Fn2866(m, au, 19614240)
	a = m.M
	if b6 != 0 {
		goto W
	}
	av = 17017359
X:
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = av
	ax = b7
	goto V
W:
	av = 17017318
	goto X
f:
	Fn2323(m, x)
	a = m.M
	goto a
P:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if R&16 == r {
		h = r
		goto g
	}
	if R&4 == 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(z+444)))
	cp = Fn1931(m, co, l2, c+12)
	a = m.M
	h = base.B2i32(-1 < cp)
g:
	ba = 4
	bb = e + ba
	cu = *(*int32)(unsafe.Add(a, uint32(bb)))
	cv = Fn5471(m, cu, l2, c+8, c+ba)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto Z
	}
	d = -1
c:
	if f == 0 {
		N = d
		goto k
	}
	b = d
b:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		N = b
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		N = b
		goto k
	}
	Fn2323(m, f)
	a = m.M
	N = b
k:
	if N == 0 {
		goto d
	}
	goto a
R:
	D = C & -2
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		g = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	g = D
	goto j
S:
	cf = *(*int32)(unsafe.Add(a, uint32(l+140)))
	if cf == 0 {
		goto aa
	}
	if l != 19580204 {
		goto ab
	}
	aK = 3
	aL = 4
	cg = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(cg+aL)))
	if aM == 6 {
		goto ac
	}
	aN = aL
ad:
	if aM == 16 {
		goto ae
	}
	aO = aN
af:
	j = aO
	goto e
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(l+136)))
	if ch != 0 {
		goto ag
	}
	j = 8
	goto e
ab:
	if l == 19582204 {
		goto ah
	}
	aP = 0
ai:
	j = aP
	goto e
ac:
	aN = aK
	goto ad
ae:
	aO = aK
	goto af
ah:
	aP = 2
	goto ai
ag:
	if aJ&131072 != 0 {
		j = 1
		goto e
	}
	if l == 19579924 {
		j = 6
		goto e
	}
	if l == 19606084 {
		goto aj
	}
	aQ = 5
ak:
	j = aQ
	goto e
aj:
	aQ = 7
	goto ak
T:
	cj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+84)))
	aV = ck & 256
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aV|aW != 0 {
		goto al
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY == 0 {
		x = F
		goto f
	}
	goto a
al:
	switch ci + -1 {
	case 0, 7:
		goto s
	default:
	case 8:
		goto am
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 == 0 {
		x = G
		goto f
	}
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = v
	if aV == 0 {
		goto an
	}
	a3 = 183
	a4 = S
ao:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(a3)
	cn = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = a4
	if v == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto d
	}
	Fn2323(m, v)
	a = m.M
	goto d
am:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if T == e {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto a
	}
	x = n
	goto f
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(T+136)))
	if cl != 0 {
		goto aq
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T+140)))
	if cm == 0 {
		goto s
	}
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 == 0 {
		x = n
		goto f
	}
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = S
	a3 = 184
	a4 = aW
	goto ao
Y:
	H = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if H == 0 {
		h = r
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cq != 19611248 {
		h = r
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if cr != 0 {
		h = r
		goto g
	}
	cs = m.G0
	a9 = 16
	U = cs - a9
	m.G0 = U
	ct = Fn1949(m, H, l2, U+12)
	a = m.M
	m.G0 = U + a9
	h = base.B2i32(-1 < ct)
	goto g
Z:
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch cv {
	default:
		d = -1
		goto c
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 5, 6, 7:
		goto au
	case 8:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 13:
		goto ay
	}
l:
	d = 0
	goto c
i:
	bH = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if bH&16 != 0 {
		goto az
	}
	d = -1
	goto c
aw:
	if h != 0 {
		goto i
	}
	cO = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cO)
	goto l
av:
	if h != 0 {
		goto i
	}
	if J&1 != 0 {
		goto aA
	}
	bA = 0
	bB = 4
	bC = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	bD = Fn2878(m, bC)
	a = m.M
	if bD&bB == bA {
		goto aB
	}
	if I != 0 {
		goto aC
	}
	ah = 0
t:
	if ah != 0 {
		d = bA
		goto c
	}
aA:
	d = -1
	goto c
au:
	if h != 0 {
		goto i
	}
	d = -1
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ag)
	cM = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cM)
	b = 0
	goto b
ay:
	o = -1
	bv = 24
	af = *(*int32)(unsafe.Add(a, uint32(f+bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(af+bv)))
	if bw&12 != 0 {
		b = o
		goto b
	}
	if bw&1 == 0 {
		b = o
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af+36)))
	if cI != 0 {
		b = o
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if cJ != 2 {
		b = o
		goto b
	}
	if J&1 != 0 {
		b = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if uint32(bx) < 2 {
		b = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[135])))
	if cK != 0 {
		goto aD
	}
	bz = 1
aE:
	if bz == 0 {
		b = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	ag = 185
	goto m
ax:
	cG = 194
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cG)
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(l1+bu))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bu)
	cH = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cH)
	goto l
at:
	bl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bm = 8
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm)))
	K = *(*int32)(unsafe.Add(a, uint32(f+bm)))
	if s == K {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if aa != 0 {
		goto aF
	}
	ab = s
aG:
	if ab != K {
		goto aH
	}
	ae = 1
v:
	if ae != 0 {
		goto u
	}
	b = -1
	goto b
as:
	i = -1
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		b = i
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cz != 19605664 {
		b = i
		goto b
	}
	bg = 24
	Z = *(*int32)(unsafe.Add(a, uint32(w+bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(Z+bg)))
	if bh&12 != 0 {
		b = i
		goto b
	}
	if bh&1 == 0 {
		b = i
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	if cA != 0 {
		b = i
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if cB != 1 {
		b = i
		goto b
	}
	if J&1 != 0 {
		b = i
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	if cC != 0 {
		goto aI
	}
	bj = 1
aJ:
	if bj == 0 {
		b = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w+72)))
	if uint32(bk) < 2 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = bk
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	ag = 193
	goto m
ar:
	if h != 0 {
		goto i
	}
	if J&1 == 0 {
		d = -1
		goto c
	}
	bc = 4
	bd = *(*int32)(unsafe.Add(a, uint32(e+bc)))
	be = Fn2878(m, bd)
	a = m.M
	if be&bc == 0 {
		goto aK
	}
	if I != 0 {
		goto aL
	}
	Y = 0
w:
	d = Y + -1
	goto c
x:
	Y = bf
	goto w
n:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	cy = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cy)
	bf = 1
	goto x
aK:
	if be&16 != 0 {
		W = -12
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(bd+144)))
	if uint32(V) <= 32755 {
		goto aM
	}
	Y = 0
	goto w
aL:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	X = -67
	goto n
y:
	cw = *(*int32)(unsafe.Add(a, uint32(e+W)))
	if cw != 0 {
		bf = 0
		goto x
	}
	cx = W + 12
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(cx)
	X = 187
	goto n
aM:
	if V != 0 {
		W = V
		goto y
	}
	X = -68
	goto n
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[136])))
	bj = base.B2i32(cD != 0)
	goto aJ
u:
	bt = -1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+12))))
	if cF&18 != 0 {
		b = bt
		goto b
	}
	if 65535 < uint32(bn) {
		b = bt
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bn)
	ag = 194
	goto m
o:
	ae = ad
	goto v
aF:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if bq < 1 {
		ad = bp
		goto o
	}
	ac = aa + 16
	br = bq
aN:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cE == K {
		goto aO
	}
	bs = br + -1
	if bs == 0 {
		ad = bp
		goto o
	}
	ac = ac + 4
	br = bs
	goto aN
aP:
	ad = base.B2i32(K == 19638760)
	goto o
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if bo != 0 {
		ab = bo
		goto aG
	}
	goto aP
aO:
	ae = 1
	goto v
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[136])))
	bz = base.B2i32(cL != 0)
	goto aE
z:
	ah = bG
	goto t
A:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	cN = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cN)
	bG = 1
	goto z
aB:
	if bD&16 != 0 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC+144)))
	if uint32(bE) <= 32755 {
		goto aQ
	}
	ah = 0
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	bF = -64
	goto A
B:
	bG = 0
	goto z
aQ:
	if bE != 0 {
		goto B
	}
	bF = -65
	goto A
az:
	if bH&4 == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+cP+3))))
	if cQ == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if cR != 0 {
		d = -1
		goto c
	}
	ai = -1
	cS = *(*int32)(unsafe.Add(a, uint32(s+444)))
	bI = Fn1933(m, cS, l2)
	a = m.M
	if bI == ai {
		d = ai
		goto c
	}
	bJ = 4
	cT = *(*int32)(unsafe.Add(a, uint32(e+bJ)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+16)))
	bK = bI<<2 + cU + bJ
	if 65536 <= uint32(bK) {
		d = ai
		goto c
	}
	bN = bK
	bO = 186
aR:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bN)
	cY = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cY)
	goto l
C:
	L = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if L == 0 {
		d = -1
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cV != 19611248 {
		d = -1
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if cW != 0 {
		d = -1
		goto c
	}
	cX = m.G0
	bL = 16
	aj = cX - bL
	m.G0 = aj
	bM = Fn1949(m, L, l2, aj+12)
	a = m.M
	m.G0 = aj + bL
	if 65535 < uint32(bM) {
		d = -1
		goto c
	}
	bN = bM
	bO = 195
	goto aR
}
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dE, hj, f, dF, hk, hl, hm, hn, bG, bH, bI, dG, dH, dI, bJ, dJ int32
	var ho, dK, bK, bL, bM, W, bN, bO, bP, X, dL, Y, Z, bQ, aa, bR int32
	var bS, bT, ab, dM, ac, ad, bU, ae, bV, bW, bX, af, dN, ag, ah, bY int32
	var ai, bZ, b0, b1, aj, dO, ak, al, b2, am, b3, b4, b5, an, dP, ao int32
	var ap, b6, aq, b7, b8, b9, ar, dQ, as, at, ca, au, cb, cc, cd, av int32
	var dR, aw, ax, ce, ay, cf, cg, ch, az, dS, aA, aB, ci, aC, cj, ck int32
	var cl, aD, dT, aE, aF, cm, aG, cn, co, cp, aH, dU, aI, aJ, cq, aK int32
	var cr, cs, ct, aL, dV, aM, aN, cu, aO, cv, cw, cx, aP, dW, aQ, aR int32
	var cy, aS, cz, cA, cB, aT, dX, aU, aV, cC, aW, cD, cE, cF, aX, dY int32
	var aY, aZ, cG, a0, cH, cI, cJ, a1, dZ, a2, a3, cK, a4, cL, cM, cN int32
	var a5, d0, a6, a7, cO, a8, cP, cQ, cR, a9, d1, ba, bb, hp, hq, hr int32
	var hs, d2, ht, hu, hv, hw, hx, hy, d3, d4, d5, d6, g, d7, d8, hz int32
	var hA, d9, hB, z, ea, hC, bc, bd, hD, hE, eb, ec, ed, cS, ee, ef int32
	var u, hF, hG, hH, hI, eg, eh, ei, ej, cT, ek, hJ, el, hK, be, D int32
	var cU, em, en, d, eo, bf, v, hL, hM, E, ep, bg, bh, hN, hO, eq int32
	var h, er, es, et, hP, eu, ev, ew, ex, ey, cV, ez, hQ, eA, hR, o int32
	var hS, eB, cW, cX, eC, cY, eD, hT, cZ, c0, eE, bi, eF, hU, bj, c1 int32
	var hV, hW, bk, hX, eG, P, c2, c3, eH, eI, hY, eJ, F, eK, bl, bm int32
	var hZ, h0, eL, i, eM, eN, eO, h1, eP, eQ, eR, eS, eT, c4, eU, h2 int32
	var eV, h3, p, eW, bn, eX, c5, eY, h4, bo, c6, h5, h6, bp, h7, eZ int32
	var Q, c7, c8, e0, e1, h8, e2, G, e3, bq, br, h9, ia, e4, j, e5 int32
	var e6, e7, ib, e8, e9, fa, fb, fc, c9, fd, ic, fe, id, q, ff, fg int32
	var bs, da, ie, bt, db, ig, ih, bu, ii, fh, R, dc, dd, fi, fj, ij int32
	var fk, H, fl, bv, bw, ik, il, fm, k, fn, fo, fp, im, fq, fr, fs int32
	var ft, fu, de, fv, in, fw, io, r, ip, fx, S, df, fy, dg, fz, dh int32
	var fA, iq, bx, di, ir, is, by, it, fB, I, dj, dk, fC, fD, iu, fE int32
	var J, fF, bz, bA, iv, iw, fG, l, fH, fI, fJ, ix, fK, fL, fM, fN int32
	var fO, dl, fP, iy, fQ, iz, s, bB, iA, fR, T, dm, fS, iB, bC, dn int32
	var iC, iD, bD, iE, fT, K, do, dp, fU, fV, iF, fW, fX, fY, fZ, f0 int32
	var iG, f1, bE, bF, iH, iI, f2, n, f3, f4, f5, iJ, f6, f7, f8, f9 int32
	var ga, dq, gb, iK, gc, iL, t, gd, dr, U, ds, ge, gf, dt, du, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, dv, gq, gr, dw, gs, dx, gt, dy int32
	var gu, dz, gv, dA, gw, gx, iM, gy, e, c, dB, gz, gA, V, dC, gB int32
	var gC, A, gD, gE, B, C, iN, gF, iO, iP, iQ, iR, iS, b int32
	var gG, gH, gI, gJ, gK, dD, gL, gM, gN, iT, gO, gP, gQ, gR, gS, gT float64
	var gU, iU, gV, iV, gW float64
	var gX, w, gY, gZ, g0, g1, g2, g3, g4, x, g5, g6, g7, g8, g9, ha int64
	var hb, y, hc, hd, he, hf, hg, hh, hi int64
	var iW, L, iX, N, iY, O float32
	_, _, _, _, _ = hn, hx, ip, iA, iS
	dE = 0
	hj = m.G0
	f = hj - 48
	m.G0 = f
	dF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	hk = *(*int32)(unsafe.Add(a, uint32(dF+84)))
	if hk < dE {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hl
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	hn = Fn4454(m, hm, 16824549, f)
	a = m.M
	b = dE
a:
	m.G0 = f + 48
	return b
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if bH != 0 {
		goto ac
	}
	bI = l1
ad:
	if bI != bG {
		goto ae
	}
	bL = 1
z:
	if bL == 0 {
		goto af
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if W == 0 {
		Y = bM
		Z = W
		goto h
	}
	if W != bM&255 {
		Y = bM
		Z = W
		goto h
	}
	bN = 17497985
	bO = l2 + 1
ag:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if X == 0 {
		Y = bP
		Z = X
		goto h
	}
	dL = 1
	if X == bP&255 {
		bN = bN + dL
		bO = bO + dL
		goto ag
	}
	Y = bP
	Z = X
h:
	if Z-Y&255 == 0 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aa == 0 {
		ac = bQ
		ad = aa
		goto i
	}
	if aa != bQ&255 {
		ac = bQ
		ad = aa
		goto i
	}
	bR = 17498013
	bS = l2 + 1
ah:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ab == 0 {
		ac = bT
		ad = ab
		goto i
	}
	dM = 1
	if ab == bT&255 {
		bR = bR + dM
		bS = bS + dM
		goto ah
	}
	ac = bT
	ad = ab
i:
	if ad-ac&255 == 0 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ae == 0 {
		ag = bU
		ah = ae
		goto j
	}
	if ae != bU&255 {
		ag = bU
		ah = ae
		goto j
	}
	bV = 17498041
	bW = l2 + 1
ai:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if af == 0 {
		ag = bX
		ah = af
		goto j
	}
	dN = 1
	if af == bX&255 {
		bV = bV + dN
		bW = bW + dN
		goto ai
	}
	ag = bX
	ah = af
j:
	if ah-ag&255 == 0 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ai == 0 {
		ak = bY
		al = ai
		goto k
	}
	if ai != bY&255 {
		ak = bY
		al = ai
		goto k
	}
	bZ = 17498069
	b0 = l2 + 1
aj:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if aj == 0 {
		ak = b1
		al = aj
		goto k
	}
	dO = 1
	if aj == b1&255 {
		bZ = bZ + dO
		b0 = b0 + dO
		goto aj
	}
	ak = b1
	al = aj
k:
	if al-ak&255 == 0 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	am = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if am == 0 {
		ao = b2
		ap = am
		goto l
	}
	if am != b2&255 {
		ao = b2
		ap = am
		goto l
	}
	b3 = 17498097
	b4 = l2 + 1
ak:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if an == 0 {
		ao = b5
		ap = an
		goto l
	}
	dP = 1
	if an == b5&255 {
		b3 = b3 + dP
		b4 = b4 + dP
		goto ak
	}
	ao = b5
	ap = an
l:
	if ap-ao&255 == 0 {
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if aq == 0 {
		as = b6
		at = aq
		goto m
	}
	if aq != b6&255 {
		as = b6
		at = aq
		goto m
	}
	b7 = 17498125
	b8 = l2 + 1
al:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ar == 0 {
		as = b9
		at = ar
		goto m
	}
	dQ = 1
	if ar == b9&255 {
		b7 = b7 + dQ
		b8 = b8 + dQ
		goto al
	}
	as = b9
	at = ar
m:
	if at-as&255 == 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if au == 0 {
		aw = ca
		ax = au
		goto n
	}
	if au != ca&255 {
		aw = ca
		ax = au
		goto n
	}
	cb = 17498153
	cc = l2 + 1
am:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if av == 0 {
		aw = cd
		ax = av
		goto n
	}
	dR = 1
	if av == cd&255 {
		cb = cb + dR
		cc = cc + dR
		goto am
	}
	aw = cd
	ax = av
n:
	if ax-aw&255 == 0 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if ay == 0 {
		aA = ce
		aB = ay
		goto o
	}
	if ay != ce&255 {
		aA = ce
		aB = ay
		goto o
	}
	cf = 17498181
	cg = l2 + 1
an:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if az == 0 {
		aA = ch
		aB = az
		goto o
	}
	dS = 1
	if az == ch&255 {
		cf = cf + dS
		cg = cg + dS
		goto an
	}
	aA = ch
	aB = az
o:
	if aB-aA&255 == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if aC == 0 {
		aE = ci
		aF = aC
		goto p
	}
	if aC != ci&255 {
		aE = ci
		aF = aC
		goto p
	}
	cj = 17498209
	ck = l2 + 1
ao:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aD == 0 {
		aE = cl
		aF = aD
		goto p
	}
	dT = 1
	if aD == cl&255 {
		cj = cj + dT
		ck = ck + dT
		goto ao
	}
	aE = cl
	aF = aD
p:
	if aF-aE&255 == 0 {
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if aG == 0 {
		aI = cm
		aJ = aG
		goto q
	}
	if aG != cm&255 {
		aI = cm
		aJ = aG
		goto q
	}
	cn = 17498237
	co = l2 + 1
ap:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if aH == 0 {
		aI = cp
		aJ = aH
		goto q
	}
	dU = 1
	if aH == cp&255 {
		cn = cn + dU
		co = co + dU
		goto ap
	}
	aI = cp
	aJ = aH
q:
	if aJ-aI&255 == 0 {
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if aK == 0 {
		aM = cq
		aN = aK
		goto r
	}
	if aK != cq&255 {
		aM = cq
		aN = aK
		goto r
	}
	cr = 17498265
	cs = l2 + 1
aq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if aL == 0 {
		aM = ct
		aN = aL
		goto r
	}
	dV = 1
	if aL == ct&255 {
		cr = cr + dV
		cs = cs + dV
		goto aq
	}
	aM = ct
	aN = aL
r:
	if aN-aM&255 == 0 {
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if aO == 0 {
		aQ = cu
		aR = aO
		goto s
	}
	if aO != cu&255 {
		aQ = cu
		aR = aO
		goto s
	}
	cv = 17498293
	cw = l2 + 1
ar:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if aP == 0 {
		aQ = cx
		aR = aP
		goto s
	}
	dW = 1
	if aP == cx&255 {
		cv = cv + dW
		cw = cw + dW
		goto ar
	}
	aQ = cx
	aR = aP
s:
	if aR-aQ&255 == 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if aS == 0 {
		aU = cy
		aV = aS
		goto t
	}
	if aS != cy&255 {
		aU = cy
		aV = aS
		goto t
	}
	cz = 17498321
	cA = l2 + 1
as:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if aT == 0 {
		aU = cB
		aV = aT
		goto t
	}
	dX = 1
	if aT == cB&255 {
		cz = cz + dX
		cA = cA + dX
		goto as
	}
	aU = cB
	aV = aT
t:
	if aV-aU&255 == 0 {
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if aW == 0 {
		aY = cC
		aZ = aW
		goto u
	}
	if aW != cC&255 {
		aY = cC
		aZ = aW
		goto u
	}
	cD = 17498349
	cE = l2 + 1
at:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if aX == 0 {
		aY = cF
		aZ = aX
		goto u
	}
	dY = 1
	if aX == cF&255 {
		cD = cD + dY
		cE = cE + dY
		goto at
	}
	aY = cF
	aZ = aX
u:
	if aZ-aY&255 == 0 {
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if a0 == 0 {
		a2 = cG
		a3 = a0
		goto v
	}
	if a0 != cG&255 {
		a2 = cG
		a3 = a0
		goto v
	}
	cH = 17498377
	cI = l2 + 1
au:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if a1 == 0 {
		a2 = cJ
		a3 = a1
		goto v
	}
	dZ = 1
	if a1 == cJ&255 {
		cH = cH + dZ
		cI = cI + dZ
		goto au
	}
	a2 = cJ
	a3 = a1
v:
	if a3-a2&255 == 0 {
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if a4 == 0 {
		a6 = cK
		a7 = a4
		goto w
	}
	if a4 != cK&255 {
		a6 = cK
		a7 = a4
		goto w
	}
	cL = 17498405
	cM = l2 + 1
av:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if a5 == 0 {
		a6 = cN
		a7 = a5
		goto w
	}
	d0 = 1
	if a5 == cN&255 {
		cL = cL + d0
		cM = cM + d0
		goto av
	}
	a6 = cN
	a7 = a5
w:
	if a7-a6&255 == 0 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if a8 == 0 {
		ba = cO
		bb = a8
		goto x
	}
	if a8 != cO&255 {
		ba = cO
		bb = a8
		goto x
	}
	cP = 17498433
	cQ = l2 + 1
aw:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if a9 == 0 {
		ba = cR
		bb = a9
		goto x
	}
	d1 = 1
	if a9 == cR&255 {
		cP = cP + d1
		cQ = cQ + d1
		goto aw
	}
	ba = cR
	bb = a9
x:
	if bb-ba&255 == 0 {
		goto b
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, hq, 16911456)
	a = m.M
	b = hp
	goto a
af:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = 12
	iO = *(*int32)(unsafe.Add(a, uint32(iN+gF)))
	iP = *(*int32)(unsafe.Add(a, uint32(l1+gF)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = iP
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iO
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[1]))
	iS = Fn4454(m, iR, 16826820, f+16)
	a = m.M
	b = iQ
	goto a
y:
	bL = bK
	goto z
ac:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if dI < 1 {
		bK = dH
		goto y
	}
	bJ = bH + 16
	dJ = dI
ax:
	ho = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ho == bG {
		goto ay
	}
	dK = dJ + -1
	if dK == 0 {
		bK = dH
		goto y
	}
	bJ = bJ + 4
	dJ = dK
	goto ax
az:
	bK = base.B2i32(bG == 19638760)
	goto y
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(bI+128)))
	if dG != 0 {
		bI = dG
		goto ad
	}
	goto az
ay:
	bL = 1
	goto z
b:
	if !(uint32(l3) < 28) {
		hr = 0
		hs = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, hs, 16997023)
		a = m.M
		b = hr
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(d2+87))))
	if ht&8 == 0 {
		hu = *(*int32)(unsafe.Add(a, uint32(d2+12)))
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = hu
		hv = 0
		hw = *(*int32)(unsafe.Add(a, _consts[1]))
		hx = Fn4454(m, hw, 16824858, f+32)
		a = m.M
		b = hv
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch hy + -66 {
	case 0:
		goto aA
	default:
	case 6:
		goto aB
	case 7, 10:
		goto aC
	case 15:
		goto aD
	case 24:
		goto aE
	case 32:
		d6 = 1
		goto A
	case 34:
		goto aF
	case 35:
		goto aG
	case 36:
		goto aH
	case 38:
		goto aI
	case 39, 42:
		goto aJ
	case 47:
		goto aK
	case 51, 53:
		goto aL
	}
	g = -1
d:
	if l3 != g {
		goto aM
	}
	d7 = 0
	d8 = Fn9540(m, l2)
	a = m.M
	if -1 < d8 {
		goto aN
	}
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, hA, 16876201)
	a = m.M
	z = hz
aO:
	if z == 0 {
		b = d7
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ea {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ea + 1
aP:
	hC = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154])))
	if bd == hC {
		goto aQ
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154]))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[155]))) = hE + -1
	Fn2386(m, bd)
	a = m.M
	u = bd
aR:
	*(*int32)(unsafe.Add(a, uint32(u+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(u+16))) = z
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	hF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+85))))
	if hG&64 != 0 {
		goto aS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+85))))
	if hI&64 == 0 {
		be = u
		goto f
	}
aS:
	eg = *(*int32)(unsafe.Add(a, _consts[7]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+3836)))
	ei = eh + 4
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	cT = u + -8
	*(*int32)(unsafe.Add(a, uint32(ej))) = cT
	ek = u + -4
	hJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ej | hJ&3
	el = eg + 3824
	hK = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = hK + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = eh
	*(*int32)(unsafe.Add(a, uint32(ei))) = cT
	D = u
aT:
	if D == 0 {
		b = d7
		goto a
	}
	cU = Fn6006(m, l1, D, 0)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		b = cU
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		b = cU
		goto a
	}
	Fn2323(m, D)
	a = m.M
	b = cU
	goto a
aM:
	d = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	eo = l3 * 12
	bf = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[156])))
	v = base.I32_div_u_s(d, bf)
	if d-v*bf == 0 {
		goto aU
	}
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, hM, 16883724)
	a = m.M
	b = hL
	goto a
A:
	g = d6
	goto d
aK:
	d6 = 12
	goto A
aJ:
	g = 8
	goto d
aI:
	g = 4
	goto d
aD:
	g = 10
	goto d
aC:
	g = 6
	goto d
aB:
	g = 2
	goto d
aE:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	if d3 == 100 {
		goto aV
	}
	d4 = -1
aW:
	if d3 == 102 {
		goto aX
	}
	d5 = d4
aY:
	g = d5
	goto d
aF:
	g = 16
	goto d
aH:
	g = 14
	goto d
aG:
	g = 26
	goto d
aL:
	g = 20
	goto d
aA:
	g = 0
	goto d
aV:
	d4 = 24
	goto aW
aX:
	d5 = 22
	goto aY
aN:
	d9 = 0
	hB = Fn3308(m, l2, d8, 1, d9, d9)
	a = m.M
	z = hB
	goto aO
f:
	D = be
	goto aT
aQ:
	eb = Fn4590(m, 19637168, 2)
	a = m.M
	if eb != 0 {
		u = eb
		goto aR
	}
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto B
	}
	Fn2323(m, z)
	a = m.M
B:
	cS = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ee {
		be = cS
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ef
	if ef != 0 {
		be = cS
		goto f
	}
	Fn2323(m, l4)
	a = m.M
	be = cS
	goto f
aU:
	switch l3 {
	default:
	case 14, 15:
		goto aZ
	case 16, 17:
		goto a0
	case 18, 19:
		goto a1
	case 20, 21:
		goto a2
	case 22, 23:
		goto a3
	case 24, 25:
		goto a4
	case 26, 27:
		goto a5
	}
	iG = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[157])))
	if -1 < v {
		goto a6
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	t = 0
C:
	if t != 0 {
		goto a7
	}
	b = 0
	goto a
e:
	Fn2323(m, C)
	a = m.M
	b = B
	goto a
c:
	dB = 0
	gz = Fn3310(m, e)
	a = m.M
	if gz == dB {
		A = dB
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gA + 1
a8:
	V = Fn2800(m, gz, c)
	a = m.M
	if V == 0 {
		A = dB
		goto g
	}
	dC = Fn6006(m, l1, V, 0)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gB {
		A = dC
		goto g
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gC
	if gC != 0 {
		A = dC
		goto g
	}
	Fn2323(m, V)
	a = m.M
	A = dC
g:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		b = A
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gE
	if gE != 0 {
		b = A
		goto a
	}
	B = A
	C = c
	goto e
a2:
	if l3 == 20 {
		goto a9
	}
	fZ = 1
ba:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = fZ
	f0 = Fn3341(m, l4+16, d, 16795051, f+44, 0)
	a = m.M
	if f0 != 0 {
		e = l2
		c = f0
		goto c
	}
	b = 0
	goto a
a1:
	if l3 == 18 {
		goto bb
	}
	fX = 1
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = fX
	fY = Fn3340(m, l4+16, d, 16795051, f+44, 0)
	a = m.M
	if fY != 0 {
		e = l2
		c = fY
		goto c
	}
	b = 0
	goto a
a4:
	J = base.I32_div_s(d, int32(16))
	if -1 < J {
		goto bd
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	s = 0
D:
	if s != 0 {
		goto be
	}
	b = 0
	goto a
a3:
	H = base.I32_div_s(d, int32(8))
	if -1 < H {
		goto bf
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	r = 0
E:
	if r != 0 {
		goto bg
	}
	b = 0
	goto a
a0:
	G = base.I32_div_s(d, int32(8))
	if -1 < G {
		goto bh
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	q = 0
F:
	if q != 0 {
		goto bi
	}
	b = 0
	goto a
aZ:
	F = base.I32_div_s(d, int32(4))
	if -1 < F {
		goto bj
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	p = 0
G:
	if p != 0 {
		goto bk
	}
	b = 0
	goto a
a5:
	E = base.I32_div_s(d, int32(2))
	if -1 < E {
		goto bl
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	o = 0
H:
	if o == 0 {
		b = 0
		goto a
	}
	if d < 2 {
		e = l2
		c = o
		goto c
	}
	hS = base.B2i32(l3 == 26)
	eB = E
	cW = l4 + 16
	cX = 0
bm:
	eC = cW + base.B2i32(hS != 0)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if l3 == 26 {
		goto bn
	}
	eD = 1
bo:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(eC+eD))))
	cZ = cY<<8&768 | hT
	c0 = base.I32_extend8_s(cY)
	eE = 31
	bi = int32(uint32(cY)>>2) & eE
	if bi != eE {
		goto bp
	}
	if cZ != 0 {
		goto bq
	}
	if -1 < c0 {
		goto br
	}
	gG = math.Float64frombits(uint64(0xfff0000000000000))
bs:
	dD = gG
I:
	hU = 0
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95])))
	if c1 == hU {
		goto bt
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95]))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96]))) = hW + -1
	P = c1
J:
	Fn2386(m, P)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(P+8))) = dD
	c2 = P
bu:
	if c2 != 0 {
		goto bv
	}
	c3 = 0
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eH {
		b = c3
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	if eI == 0 {
		B = c3
		C = o
		goto e
	}
	b = c3
	goto a
bl:
	ep = 0
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
	if bh == ep {
		goto bw
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[98]))) = hO + -1
	Fn2386(m, bh)
	a = m.M
	h = bh
bx:
	if E != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
bz:
	ev = *(*int32)(unsafe.Add(a, _consts[7]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+3836)))
	ex = ew + 4
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cV = h + -8
	*(*int32)(unsafe.Add(a, uint32(ey))) = cV
	ez = h + -4
	hQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey | hQ&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = E
	*(*int32)(unsafe.Add(a, uint32(h+8))) = E
	eA = ev + 3824
	hR = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hR + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ew
	*(*int32)(unsafe.Add(a, uint32(ex))) = cV
	o = h
	goto H
K:
	o = eu
	goto H
bw:
	eq = Fn4588(m, 19608672)
	a = m.M
	if eq == 0 {
		eu = ep
		goto K
	}
	h = eq
	goto bx
by:
	er = Fn2580(m, E, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = er
	if er != 0 {
		goto bz
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto L
	}
	Fn2323(m, h)
	a = m.M
L:
	hP = Fn4493(m)
	a = m.M
	eu = hP
	goto K
bv:
	hY = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(hY+cX))) = c2
	eJ = eB + -1
	if eJ != 0 {
		eB = eJ
		cW = cW + 2
		cX = cX + 4
		goto bm
	}
	e = l2
	c = o
	goto c
bn:
	eD = -1
	goto bo
bp:
	gH = base.F64_mul(base.F64_convert_i32_u(cZ), float64(0.0009765625))
	if bi != 0 {
		goto bA
	}
	gI = gH
bB:
	if bi != 0 {
		goto bC
	}
	eF = -14
bD:
	gJ = Fn9437(m, gI, eF)
	a = m.M
	if c0 < 0 {
		goto bE
	}
	gK = gJ
bF:
	dD = gK
	goto I
bq:
	if -1 < c0 {
		goto bG
	}
	gX = -4503599627370496
bH:
	dD = base.F64_reinterpret_i64(base.I64_extend_i32_u(cZ)<<42 | gX)
	goto I
br:
	gG = math.Float64frombits(uint64(0x7ff0000000000000))
	goto bs
bG:
	gX = 9218868437227405312
	goto bH
bA:
	gI = base.F64_add(gH, float64(1))
	goto bB
bC:
	eF = bi + -15
	goto bD
bE:
	gK = base.F64_neg(gJ)
	goto bF
bt:
	bk = Fn2589(m, 16)
	a = m.M
	if bk == 0 {
		hX = Fn4493(m)
		a = m.M
		c2 = hX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk+4))) = 19603868
	eG = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < eG {
		P = bk
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = eG + 1
	P = bk
	goto J
bk:
	if d < 4 {
		e = l2
		c = p
		goto c
	}
	eW = F
	bn = 0
bI:
	eX = l4 + 16 + bn
	if l3 == 14 {
		goto bJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = 8
	L = base.F32_reinterpret_i32(int32(uint32((c5^base.I32_rotr(c5, int32(16)))&-16711936)>>(uint(eY)%32)) ^ base.I32_rotr(c5, eY))
bK:
	if base.F32_ne(L, L) != 0 {
		goto bL
	}
	gN = base.F64_promote_f32(L)
bM:
	h4 = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[95])))
	if c6 == h4 {
		goto bN
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[95]))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[96]))) = h6 + -1
	Q = c6
M:
	Fn2386(m, Q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(Q+8))) = gN
	c7 = Q
bO:
	if c7 != 0 {
		goto bP
	}
	c8 = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		b = c8
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 == 0 {
		B = c8
		C = p
		goto e
	}
	b = c8
	goto a
bj:
	eK = 0
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[97])))
	if bm == eK {
		goto bQ
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[97]))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[98]))) = h0 + -1
	Fn2386(m, bm)
	a = m.M
	i = bm
bR:
	if F != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
bT:
	eQ = *(*int32)(unsafe.Add(a, _consts[7]))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+3836)))
	eS = eR + 4
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	c4 = i + -8
	*(*int32)(unsafe.Add(a, uint32(eT))) = c4
	eU = i + -4
	h2 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT | h2&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = F
	*(*int32)(unsafe.Add(a, uint32(i+8))) = F
	eV = eQ + 3824
	h3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = eR
	*(*int32)(unsafe.Add(a, uint32(eS))) = c4
	p = i
	goto G
N:
	p = eP
	goto G
bQ:
	eL = Fn4588(m, 19608672)
	a = m.M
	if eL == 0 {
		eP = eK
		goto N
	}
	i = eL
	goto bR
bS:
	eM = Fn2580(m, F, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = eM
	if eM != 0 {
		goto bT
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto O
	}
	Fn2323(m, i)
	a = m.M
O:
	h1 = Fn4493(m)
	a = m.M
	eP = h1
	goto N
bP:
	h8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(h8+bn))) = c7
	e2 = eW + -1
	if e2 != 0 {
		eW = e2
		bn = bn + 4
		goto bI
	}
	e = l2
	c = p
	goto c
bJ:
	iW = *(*float32)(unsafe.Add(a, uint32(eX)))
	L = iW
	goto bK
bL:
	gL = base.F64_promote_f32(L)
	if base.I32_reinterpret_f32(L)&4194304 != 0 {
		goto bU
	}
	gM = base.F64_reinterpret_i64(base.I64_reinterpret_f64(gL) & -2251799813685249)
bV:
	gN = gM
	goto bM
bU:
	gM = gL
	goto bV
bN:
	bp = Fn2589(m, 16)
	a = m.M
	if bp == 0 {
		h7 = Fn4493(m)
		a = m.M
		c7 = h7
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = 19603868
	eZ = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < eZ {
		Q = bp
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = eZ + 1
	Q = bp
	goto M
bi:
	if d < 8 {
		e = l2
		c = q
		goto c
	}
	ff = 16
	fg = G
	bs = l4 + ff
	da = 0
bW:
	if l3 == ff {
		goto bX
	}
	w = *(*int64)(unsafe.Add(a, uint32(bs)))
	gY = 56
	gZ = 65280
	g0 = 40
	g1 = 16711680
	g2 = 24
	g3 = 4278190080
	g4 = 8
	gO = base.F64_reinterpret_i64(w<<(uint(gY)%64) | w&gZ<<(uint(g0)%64) | (w&g1<<(uint(g2)%64) | w&g3<<(uint(g4)%64)) | (int64(uint64(w)>>(uint(g4)%64))&g3 | int64(uint64(w)>>(uint(g2)%64))&g1 | (int64(uint64(w)>>(uint(g0)%64))&gZ | int64(uint64(w)>>(uint(gY)%64)))))
bY:
	ie = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	db = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	if db == ie {
		goto bZ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95]))) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[96]))) = ih + -1
	R = db
P:
	Fn2386(m, R)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(R+8))) = gO
	dc = R
b0:
	if dc != 0 {
		goto b1
	}
	dd = 0
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		b = dd
		goto a
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj == 0 {
		B = dd
		C = q
		goto e
	}
	b = dd
	goto a
bh:
	e3 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[97])))
	if br == e3 {
		goto b2
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[97]))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98]))) = ia + -1
	Fn2386(m, br)
	a = m.M
	j = br
b3:
	if G != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
b5:
	e9 = *(*int32)(unsafe.Add(a, _consts[7]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+3836)))
	fb = fa + 4
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	c9 = j + -8
	*(*int32)(unsafe.Add(a, uint32(fc))) = c9
	fd = j + -4
	ic = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc | ic&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = G
	*(*int32)(unsafe.Add(a, uint32(j+8))) = G
	fe = e9 + 3824
	id = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = id + 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fa
	*(*int32)(unsafe.Add(a, uint32(fb))) = c9
	q = j
	goto F
Q:
	q = e8
	goto F
b2:
	e4 = Fn4588(m, 19608672)
	a = m.M
	if e4 == 0 {
		e8 = e3
		goto Q
	}
	j = e4
	goto b3
b4:
	e5 = Fn2580(m, G, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = e5
	if e5 != 0 {
		goto b5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto R
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto R
	}
	Fn2323(m, j)
	a = m.M
R:
	ib = Fn4493(m)
	a = m.M
	e8 = ib
	goto Q
b1:
	ij = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(ij+da))) = dc
	fk = fg + -1
	if fk != 0 {
		fg = fk
		bs = bs + 8
		da = da + 4
		goto bW
	}
	e = l2
	c = q
	goto c
bX:
	iT = *(*float64)(unsafe.Add(a, uint32(bs)))
	gO = iT
	goto bY
bZ:
	bu = Fn2589(m, 16)
	a = m.M
	if bu == 0 {
		ii = Fn4493(m)
		a = m.M
		dc = ii
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = 19603868
	fh = *(*int32)(unsafe.Add(a, _consts[99]))
	if 1073741823 < fh {
		R = bu
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = fh + 1
	R = bu
	goto P
bg:
	if d < 8 {
		e = l2
		c = r
		goto c
	}
	ip = base.B2i32(l3 == 22)
	fx = H
	S = l4 + 20
	df = 0
b6:
	fy = S + -4
	if l3 == 22 {
		goto b7
	}
	dg = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = 8
	N = base.F32_reinterpret_i32(int32(uint32((dg^base.I32_rotr(dg, int32(16)))&-16711936)>>(uint(fz)%32)) ^ base.I32_rotr(dg, fz))
b8:
	if base.F32_ne(N, N) != 0 {
		goto b9
	}
	gR = base.F64_promote_f32(N)
ca:
	if l3 == 22 {
		goto cb
	}
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	fA = 8
	O = base.F32_reinterpret_i32(int32(uint32((dh^base.I32_rotr(dh, int32(16)))&-16711936)>>(uint(fA)%32)) ^ base.I32_rotr(dh, fA))
cc:
	if base.F32_ne(O, O) != 0 {
		goto cd
	}
	gU = base.F64_promote_f32(O)
ce:
	iq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	if di == iq {
		goto cf
	}
	ir = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93]))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[94]))) = is + -1
	I = di
S:
	Fn2386(m, I)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(I+16))) = gU
	*(*float64)(unsafe.Add(a, uint32(I+8))) = gR
	dj = I
cg:
	if dj != 0 {
		goto ch
	}
	dk = 0
	fC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fC {
		b = dk
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fD
	if fD == 0 {
		B = dk
		C = r
		goto e
	}
	b = dk
	goto a
bf:
	fl = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	if bw == fl {
		goto ci
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97]))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98]))) = il + -1
	Fn2386(m, bw)
	a = m.M
	k = bw
cj:
	if H != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
cl:
	fr = *(*int32)(unsafe.Add(a, _consts[7]))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+3836)))
	ft = fs + 4
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	de = k + -8
	*(*int32)(unsafe.Add(a, uint32(fu))) = de
	fv = k + -4
	in = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu | in&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = H
	*(*int32)(unsafe.Add(a, uint32(k+8))) = H
	fw = fr + 3824
	io = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = io + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = fs
	*(*int32)(unsafe.Add(a, uint32(ft))) = de
	r = k
	goto E
T:
	r = fq
	goto E
ci:
	fm = Fn4588(m, 19608672)
	a = m.M
	if fm == 0 {
		fq = fl
		goto T
	}
	k = fm
	goto cj
ck:
	fn = Fn2580(m, H, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fn
	if fn != 0 {
		goto cl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fp
	if fp != 0 {
		goto U
	}
	Fn2323(m, k)
	a = m.M
U:
	im = Fn4493(m)
	a = m.M
	fq = im
	goto T
ch:
	iu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(iu+df))) = dj
	fE = fx + -1
	if fE != 0 {
		fx = fE
		S = S + 8
		df = df + 4
		goto b6
	}
	e = l2
	c = r
	goto c
b7:
	iX = *(*float32)(unsafe.Add(a, uint32(fy)))
	N = iX
	goto b8
b9:
	gP = base.F64_promote_f32(N)
	if base.I32_reinterpret_f32(N)&4194304 != 0 {
		goto cm
	}
	gQ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(gP) & -2251799813685249)
cn:
	gR = gQ
	goto ca
cm:
	gQ = gP
	goto cn
cb:
	iY = *(*float32)(unsafe.Add(a, uint32(S)))
	O = iY
	goto cc
cd:
	gS = base.F64_promote_f32(O)
	if base.I32_reinterpret_f32(O)&4194304 != 0 {
		goto co
	}
	gT = base.F64_reinterpret_i64(base.I64_reinterpret_f64(gS) & -2251799813685249)
cp:
	gU = gT
	goto ce
co:
	gT = gS
	goto cp
cf:
	by = Fn2589(m, 24)
	a = m.M
	if by == 0 {
		it = Fn4493(m)
		a = m.M
		dj = it
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(by+4))) = 19579228
	fB = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < fB {
		I = by
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = fB + 1
	I = by
	goto S
be:
	if d < 16 {
		e = l2
		c = s
		goto c
	}
	bB = 24
	iA = base.B2i32(l3 == bB)
	fR = J
	T = l4 + bB
	dm = 0
cq:
	fS = T + -8
	if l3 == bB {
		goto cr
	}
	x = *(*int64)(unsafe.Add(a, uint32(fS)))
	g5 = 56
	g6 = 65280
	g7 = 40
	g8 = 16711680
	g9 = 24
	ha = 4278190080
	hb = 8
	gV = base.F64_reinterpret_i64(x<<(uint(g5)%64) | x&g6<<(uint(g7)%64) | (x&g8<<(uint(g9)%64) | x&ha<<(uint(hb)%64)) | (int64(uint64(x)>>(uint(hb)%64))&ha | int64(uint64(x)>>(uint(g9)%64))&g8 | (int64(uint64(x)>>(uint(g7)%64))&g6 | int64(uint64(x)>>(uint(g5)%64)))))
cs:
	if l3 == bB {
		goto ct
	}
	y = *(*int64)(unsafe.Add(a, uint32(T)))
	hc = 56
	hd = 65280
	he = 40
	hf = 16711680
	hg = 24
	hh = 4278190080
	hi = 8
	gW = base.F64_reinterpret_i64(y<<(uint(hc)%64) | y&hd<<(uint(he)%64) | (y&hf<<(uint(hg)%64) | y&hh<<(uint(hi)%64)) | (int64(uint64(y)>>(uint(hi)%64))&hh | int64(uint64(y)>>(uint(hg)%64))&hf | (int64(uint64(y)>>(uint(he)%64))&hd | int64(uint64(y)>>(uint(hc)%64)))))
cu:
	iB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	dn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	if dn == iB {
		goto cv
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93]))) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94]))) = iD + -1
	K = dn
V:
	Fn2386(m, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(K+16))) = gW
	*(*float64)(unsafe.Add(a, uint32(K+8))) = gV
	do = K
cw:
	if do != 0 {
		goto cx
	}
	dp = 0
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fU {
		b = dp
		goto a
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV == 0 {
		B = dp
		C = s
		goto e
	}
	b = dp
	goto a
bd:
	fF = 0
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	if bA == fF {
		goto cy
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97]))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[98]))) = iw + -1
	Fn2386(m, bA)
	a = m.M
	l = bA
cz:
	if J != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
cB:
	fL = *(*int32)(unsafe.Add(a, _consts[7]))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+3836)))
	fN = fM + 4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	dl = l + -8
	*(*int32)(unsafe.Add(a, uint32(fO))) = dl
	fP = l + -4
	iy = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO | iy&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = J
	*(*int32)(unsafe.Add(a, uint32(l+8))) = J
	fQ = fL + 3824
	iz = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = iz + 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = fM
	*(*int32)(unsafe.Add(a, uint32(fN))) = dl
	s = l
	goto D
W:
	s = fK
	goto D
cy:
	fG = Fn4588(m, 19608672)
	a = m.M
	if fG == 0 {
		fK = fF
		goto W
	}
	l = fG
	goto cz
cA:
	fH = Fn2580(m, J, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = fH
	if fH != 0 {
		goto cB
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ != 0 {
		goto X
	}
	Fn2323(m, l)
	a = m.M
X:
	ix = Fn4493(m)
	a = m.M
	fK = ix
	goto W
cx:
	iF = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(iF+dm))) = do
	fW = fR + -1
	if fW != 0 {
		fR = fW
		T = T + 16
		dm = dm + 4
		goto cq
	}
	e = l2
	c = s
	goto c
cr:
	iU = *(*float64)(unsafe.Add(a, uint32(fS)))
	gV = iU
	goto cs
ct:
	iV = *(*float64)(unsafe.Add(a, uint32(T)))
	gW = iV
	goto cu
cv:
	bD = Fn2589(m, 24)
	a = m.M
	if bD == 0 {
		iE = Fn4493(m)
		a = m.M
		do = iE
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = 19579228
	fT = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < fT {
		K = bD
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = fT + 1
	K = bD
	goto V
bb:
	fX = -1
	goto bc
a9:
	fZ = -1
	goto ba
a7:
	if l3 == 1 {
		goto cC
	}
	gd = 17498012
cD:
	if uint32(l3) < 2 {
		goto cE
	}
	dr = l2
cF:
	U = int32(1) << (uint(l3) % 32)
	ds = U & 13106
	if ds != 0 {
		goto cG
	}
	ge = dr
cH:
	gf = U & 201326652
	if gf != 0 {
		goto cI
	}
	dt = dr
cJ:
	du = U & 268422349
	if du != 0 {
		goto cK
	}
	gg = dt
cL:
	if gf != 0 {
		goto cM
	}
	gh = dt
cN:
	gi = 0
	gj = base.B2i32(U&836544 == gi)
	gk = gj | base.B2i32(ds == gi)
	if gk != 0 {
		goto cO
	}
	gl = 17498152
cP:
	gm = gj | base.B2i32(du == 0)
	if gm != 0 {
		goto cQ
	}
	gn = 17498180
cR:
	if gk != 0 {
		goto cS
	}
	gp = 17498208
cT:
	if gm != 0 {
		goto cU
	}
	dv = 17498236
cV:
	if ds != 0 {
		goto cW
	}
	gq = dv
cX:
	gr = U & 15940608
	if gr != 0 {
		goto cY
	}
	dw = dv
cZ:
	if du != 0 {
		goto c0
	}
	gs = dw
c1:
	if gr != 0 {
		goto c2
	}
	dx = dw
c3:
	if v < 1 {
		e = dx
		c = t
		goto c
	}
	gt = 0
	dy = gt
	gu = gt
	dz = l4 + 16
c4:
	gv = Fn1802(m, dz, bf, int32(base.Ui32(int32(89478487))>>(uint(l3)%32))&1, iG)
	a = m.M
	if gv != 0 {
		goto c5
	}
	dA = 0
	gw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gw {
		b = dA
		goto a
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gx
	if gx == 0 {
		B = dA
		C = t
		goto e
	}
	b = dA
	goto a
a6:
	f1 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	if bF == f1 {
		goto c6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97]))) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[98]))) = iI + -1
	Fn2386(m, bF)
	a = m.M
	n = bF
c7:
	if v != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
c9:
	f7 = *(*int32)(unsafe.Add(a, _consts[7]))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+3836)))
	f9 = f8 + 4
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	dq = n + -8
	*(*int32)(unsafe.Add(a, uint32(ga))) = dq
	gb = n + -4
	iK = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga | iK&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = v
	*(*int32)(unsafe.Add(a, uint32(n+8))) = v
	gc = f7 + 3824
	iL = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = iL + 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = f8
	*(*int32)(unsafe.Add(a, uint32(f9))) = dq
	t = n
	goto C
Y:
	t = f6
	goto C
c6:
	f2 = Fn4588(m, 19608672)
	a = m.M
	if f2 == 0 {
		f6 = f1
		goto Y
	}
	n = f2
	goto c7
c8:
	f3 = Fn2580(m, v, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = f3
	if f3 != 0 {
		goto c9
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f4 {
		goto Z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f5
	if f5 != 0 {
		goto Z
	}
	Fn2323(m, n)
	a = m.M
Z:
	iJ = Fn4493(m)
	a = m.M
	f6 = iJ
	goto Y
cC:
	gd = 17497984
	goto cD
cE:
	dr = gd
	goto cF
cG:
	ge = 17498096
	goto cH
cI:
	dt = ge
	goto cJ
cK:
	gg = 17498124
	goto cL
cM:
	gh = gg
	goto cN
cO:
	gl = gh
	goto cP
cQ:
	gn = gl
	goto cR
cS:
	gp = gn
	goto cT
cU:
	dv = gp
	goto cV
cW:
	gq = 17498264
	goto cX
cY:
	dw = gq
	goto cZ
c0:
	gs = 17498292
	goto c1
c2:
	dx = gs
	goto c3
aa:
	e = dx
	c = t
	goto c
c5:
	iM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(iM+dy))) = gv
	gy = gu + 1
	if gy < v {
		dy = dy + 4
		gu = gy
		dz = dz + bf
		goto c4
	}
	goto aa
	goto aa
}
func Fn6182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, a2, bY, b, a3, k, a4, a5, i, d, p, aw, ax, u, bZ, b0 int32
	var b1, v, a6, b2, w, x, O, a7, a8, a9, ba, P, ay, bb, az, X int32
	var aA, bc, aB, Y, bd, be, aC, b3, y, z, Q, bf, bg, bh, bi, l int32
	var Z, b4, aD, b5, b6, bj, R, aa, b7, bk, bl, bm, bn, bo, A, bp int32
	var bq, b8, br, bs, bt, b9, bu, ca, ab, q, B, bv, cb, ac, aE, cc int32
	var cd, bw, ce, n, cf, aF, aG, c, e, cg, bx, ad, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ae, r, ct, C, D, S, by, bz int32
	var bA, bB, cu, cv, cw, s, t, j, af, cx, E, F, T, bC, bD, bE int32
	var bF, cy, cz, cA, ag, aH, aI, cB, cC, cD, ah, aJ, aK, cE, cF, cG int32
	var ai, aL, aM, cH, cI, cJ, aj, aN, ak, cK, cL, cM, cN, bG, o, aO int32
	var cO, cP, cQ, aP, aQ, cR, cS, cT, aR, al, cU, cV, cW, am, aS, aT int32
	var cX, cY, cZ, an, aU, aV, c0, c1, c2, ao, aW, aX, c3, c4, c5, ap int32
	var aY, aq, c6, c7, c8, c9, bH, bI, da, G, H, U, bJ, bK, bL, bM int32
	var h, f, db, dc, dd, bN, de, df, I, aZ, dg, dh, a0, a1, di, ar int32
	var dj, dk, dl, dm, J, K, V, bO, bP, bQ, bR, dn, L, N, W, bS int32
	var bT, bU, bV, g, as, bW, bX, at, do, dp int32
	var au int64
	_, _, _ = ck, cn, cr
	av = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if av&32 == 0 {
		goto U
	}
	if av&64 != 0 {
		goto V
	}
	a2 = 28
W:
	b = l0 + a2
X:
	a3 = 0
	if l1 < a3 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k < l1 {
		goto A
	}
	a4 = -1
	a5 = l1 + a4
	i = int32(uint32(av)>>2)&7 + a4
	d = l1
	p = 0
Y:
	if k <= d {
		goto B
	}
	if l2 == 0 {
		goto Z
	}
	aw = d << 2
	ax = b + d<<1
	u = d
aa:
	switch i {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+aw)))
	v = b1
C:
	if v == 34 {
		l = u
		goto g
	}
	if v == 92 {
		B = u
		goto e
	}
	if uint32(v) < 32 {
		goto ad
	}
	a6 = u + 1
	if k != a6 {
		aw = aw + 4
		ax = ax + 2
		u = a6
		goto aa
	}
	aC = v
D:
	if aC == 92 {
		B = k
		goto e
	}
B:
	b3 = m.G0
	y = b3 - 16
	m.G0 = y
	z = Fn4823(m, 19697660, 19698456)
	a = m.M
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(y))) = 16800713
	Q = Fn909(m, z, 16866103, y)
	a = m.M
	if Q == 0 {
		goto j
	}
	Fn4462(m, z, Q)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto j
	}
	Fn2323(m, Q)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto i
	}
	Fn2323(m, z)
	a = m.M
i:
	m.G0 = y + 16
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	if g == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bX
	if bX != 0 {
		goto k
	}
	Fn2323(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	do = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	if do != 0 {
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69]))) = g
af:
	return 0
U:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = bY
	goto X
V:
	a2 = 20
	goto W
F:
	dn = m.G0
	L = dn - 16
	m.G0 = L
	N = Fn4823(m, 19697660, 19698456)
	a = m.M
	if N == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(L))) = 16895041
	W = Fn909(m, N, 16866103, L)
	a = m.M
	if W == 0 {
		goto m
	}
	Fn4462(m, N, W)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	if bT != 0 {
		goto m
	}
	Fn2323(m, W)
	a = m.M
m:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto l
	}
	Fn2323(m, N)
	a = m.M
l:
	m.G0 = L + 16
	g = c
	goto b
c:
	dm = m.G0
	J = dm - 16
	m.G0 = J
	K = Fn4823(m, 19697660, 19698456)
	a = m.M
	if K == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(J))) = 16895138
	V = Fn909(m, K, 16866103, J)
	a = m.M
	if V == 0 {
		goto o
	}
	Fn4462(m, K, V)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bP
	if bP != 0 {
		goto o
	}
	Fn2323(m, V)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto n
	}
	Fn2323(m, K)
	a = m.M
n:
	m.G0 = J + 16
	g = c
	goto b
A:
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, dl, 16821576)
	a = m.M
	g = a3
	goto b
ag:
	di = Fn3264(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	if dj != 0 {
		goto ah
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[69]))) = c
ai:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	return di
p:
	if e == d {
		goto aj
	}
	cg = m.G0
	bx = 16
	ad = cg - bx
	m.G0 = ad
	ch = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if ci&bx != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = Fn4454(m, cj, 16951253, ad)
	a = m.M
	ae = -1
q:
	m.G0 = ad + 16
	if ae < 0 {
		g = c
		goto b
	}
aj:
	r = e + 1
	if aG != 0 {
		goto ag
	}
	if r != k {
		goto al
	}
	ct = m.G0
	C = ct - 16
	m.G0 = C
	D = Fn4823(m, 19697660, 19698456)
	a = m.M
	if D == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(C))) = 16800713
	S = Fn909(m, D, 16866103, C)
	a = m.M
	if S == 0 {
		goto s
	}
	Fn4462(m, D, S)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto s
	}
	Fn2323(m, S)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto r
	}
	Fn2323(m, D)
	a = m.M
r:
	m.G0 = C + 16
	g = c
	goto b
e:
	bv = 0
	if p != 0 {
		aG = bv
		c = p
		e = B
		goto p
	}
	cb = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
	if aE == cb {
		goto am
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70]))) = cd + -1
	n = aE
an:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(n))) = au
	*(*int32)(unsafe.Add(a, uint32(n+28))) = 127
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(n+32))) = uint8(cf)
	aF = n
ao:
	if aF != 0 {
		aG = bv
		c = aF
		e = B
		goto p
	}
	g = 0
	goto b
g:
	if p == 0 {
		goto ap
	}
	aG = 1
	c = p
	e = l
	goto p
Z:
	switch i {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	aB = b + d<<2
	Y = d
as:
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bd == 34 {
		l = Y
		goto g
	}
	if bd == 92 {
		B = Y
		goto e
	}
	be = Y + 1
	if k != be {
		aB = aB + 4
		Y = be
		goto as
	}
	goto B
ad:
	b2 = m.G0
	w = b2 - 16
	m.G0 = w
	x = Fn4823(m, 19697660, 19698456)
	a = m.M
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(w))) = 16800684
	O = Fn909(m, x, 16866103, w)
	a = m.M
	if O == 0 {
		goto u
	}
	Fn4462(m, x, O)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	if a8 != 0 {
		goto u
	}
	Fn2323(m, O)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto t
	}
	Fn2323(m, x)
	a = m.M
t:
	m.G0 = w + 16
	g = p
	goto b
ac:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	v = b0
	goto C
ab:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	v = bZ
	goto C
ar:
	az = b + d<<1
	X = d
at:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if aA == 34 {
		l = X
		goto g
	}
	if aA == 92 {
		B = X
		goto e
	}
	bc = X + 1
	if k != bc {
		az = az + 2
		X = bc
		goto at
	}
	aC = aA
	goto D
aq:
	P = d
au:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	if ay == 34 {
		l = P
		goto g
	}
	if ay == 92 {
		B = P
		goto e
	}
	bb = P + 1
	if k != bb {
		P = bb
		goto au
	}
	aC = ay
	goto D
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto G
	}
	if l < Z {
		goto G
	}
	b4 = Fn3457(m, l0)
	a = m.M
	q = b4
f:
	if q == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 1
	return q
G:
	if d < 0 {
		goto av
	}
	if l < Z {
		goto aw
	}
	aD = Z
ax:
	if -1 < aD {
		goto ay
	}
av:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4467(m, b6, 16906276)
	a = m.M
	q = b5
	goto f
ay:
	bj = 19697544
	if l < d {
		ab = bj
		goto h
	}
	if Z <= d {
		ab = bj
		goto h
	}
	R = aD - d
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa&64 == 0 {
		goto az
	}
	if aa&32 == 0 {
		goto aA
	}
	bk = l0 + 20
aB:
	bl = bk + d
	if R != 1 {
		goto aC
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	bn = bm & 255
	if bm < 0 {
		goto aD
	}
	bo = bn*24 + 19724404
aE:
	q = bo
	goto f
aw:
	aD = l
	goto ax
h:
	q = ab
	goto f
az:
	bs = l0 + 28
	bt = int32(uint32(aa)>>2) & 7
	if aa&32 != 0 {
		bu = bs
		goto aF
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = b9
aF:
	ca = Fn3316(m, bt, bu+bt*d, R)
	a = m.M
	ab = ca
	goto h
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bk = b7
	goto aB
aC:
	A = Fn3297(m, R, 127)
	a = m.M
	if A != 0 {
		goto aG
	}
	q = 0
	goto f
aD:
	bo = bn<<5 + 19723380
	goto aE
aG:
	bp = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bp&32 == 0 {
		goto aH
	}
	if bp&64 != 0 {
		goto aI
	}
	bq = 28
aJ:
	br = A + bq
aK:
	if R == 0 {
		ab = A
		goto h
	}
	base.MemoryCopy(m, br, bl, R)
	q = A
	goto f
aH:
	b8 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	br = b8
	goto aK
aI:
	bq = 20
	goto aJ
am:
	bw = Fn2579(m, 36)
	a = m.M
	if bw != 0 {
		n = bw
		goto an
	}
	ce = Fn4493(m)
	a = m.M
	aF = ce
	goto ao
ak:
	if d < 0 {
		goto aL
	}
	if d <= e {
		goto aM
	}
aL:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	cn = Fn4454(m, cm, 16788629, cl)
	a = m.M
	ae = -1
	goto q
aM:
	co = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(e <= co) {
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[2]))
		cr = Fn4454(m, cq, 16789592, cp)
		a = m.M
		ae = -1
		goto q
	}
	cs = Fn3258(m, c, l0, d, e)
	a = m.M
	ae = cs
	goto q
al:
	switch i {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	s = cw
H:
	if s == 117 {
		goto aP
	}
	t = e + 2
	switch s + -47 {
	case 0, 45:
		h = t
		f = s
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52, 53, 54, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 68:
		goto F
	case 51:
		goto aQ
	case 55:
		goto aR
	case 63:
		goto aS
	case 67:
		goto aT
	case 69:
		goto aU
	default:
	}
	if s != 34 {
		goto F
	}
	h = t
	f = s
a:
	if uint32(f) < 1114112 {
		goto aV
	}
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, db, 17019123)
	a = m.M
	a1 = -1
I:
	if 0 <= a1 {
		d = h
		p = c
		goto Y
	}
	g = c
	goto b
aO:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
	s = cv
	goto H
aN:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	s = cu
	goto H
aP:
	j = e + 6
	if k < j {
		goto aW
	}
	af = e + 2
	if af < j {
		goto aX
	}
	h = j
	f = 0
	goto a
aU:
	h = t
	f = 9
	goto a
aT:
	h = t
	f = 13
	goto a
aS:
	h = t
	f = 10
	goto a
aR:
	h = t
	f = 12
	goto a
aQ:
	h = t
	f = 8
	goto a
v:
	aH = ag + -48
	if 55 <= uint32(aH) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aH))%64)))&1 == 0 {
		goto c
	}
	aI = e + 3
	switch i {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+aI<<2)))
	ah = cD
J:
	aJ = ah + -48
	if 54 < uint32(aJ) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aJ))%64)))&1 == 0 {
		goto c
	}
	aK = e + 4
	switch i {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+aK<<2)))
	ai = cG
K:
	aL = ai + -48
	if 54 < uint32(aL) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aL))%64)))&1 == 0 {
		goto c
	}
	aM = e + 5
	switch i {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+aM<<2)))
	aj = cJ
L:
	aN = aj + -48
	if 54 < uint32(aN) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aN))%64)))&1 == 0 {
		goto c
	}
	ak = 2
	cK = *(*int32)(unsafe.Add(a, uint32(aN<<(uint(ak)%32))+uint32(_consts[159])))
	cL = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(ak)%32))+uint32(_consts[159])))
	cM = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(ak)%32))+uint32(_consts[159])))
	cN = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(ak)%32))+uint32(_consts[159])))
	bG = 4
	o = aj + cK | (ai+cL|((ag+cM)<<8|(ah+cN)<<(uint(bG)%32)))<<(uint(bG)%32)
	if o&-1024 == 55296 {
		goto a4
	}
	h = j
	f = o
	goto a
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(b+af<<2)))
	ag = cA
	goto v
a6:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b+af<<1))))
	ag = cz
	goto v
a7:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+af))))
	ag = cy
	goto v
aW:
	cx = m.G0
	E = cx - 16
	m.G0 = E
	F = Fn4823(m, 19697660, 19698456)
	a = m.M
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(E))) = 16895138
	T = Fn909(m, F, 16866103, E)
	a = m.M
	if T == 0 {
		goto x
	}
	Fn4462(m, F, T)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto x
	}
	Fn2323(m, T)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto w
	}
	Fn2323(m, F)
	a = m.M
w:
	m.G0 = E + 16
	g = c
	goto b
aX:
	switch i {
	case 0:
		goto a7
	case 1:
		goto a6
	default:
		goto a5
	}
aY:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b+aI))))
	ah = cC
	goto J
aZ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b+aI<<1))))
	ah = cB
	goto J
a0:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+aK))))
	ai = cF
	goto K
a1:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b+aK<<1))))
	ai = cE
	goto K
a2:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b+aM))))
	aj = cI
	goto L
a3:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(b+aM<<1))))
	aj = cH
	goto L
a4:
	aO = e + 12
	if !(aO < k) {
		h = j
		f = o
		goto a
	}
	switch i {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	aP = cQ
M:
	if aP == 92 {
		goto ba
	}
	h = j
	f = o
	goto a
a9:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<1))))
	aP = cP
	goto M
a8:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aP = cO
	goto M
ba:
	aQ = e + 7
	switch i {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+aQ<<2)))
	aR = cT
N:
	if aR == 117 {
		goto bd
	}
	h = j
	f = o
	goto a
bc:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(b+aQ<<1))))
	aR = cS
	goto N
bb:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b+aQ))))
	aR = cR
	goto N
bd:
	al = e + 8
	if !(al < aO) {
		h = j
		f = o
		goto a
	}
	switch i {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+al<<2)))
	am = cW
O:
	aS = am + -48
	if 54 < uint32(aS) {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aS))%64)))&1 == 0 {
		goto d
	}
	aT = e + 9
	switch i {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+aT<<2)))
	an = cZ
P:
	aU = an + -48
	if 54 < uint32(aU) {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aU))%64)))&1 == 0 {
		goto d
	}
	aV = e + 10
	switch i {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b+aV<<2)))
	ao = c2
Q:
	aW = ao + -48
	if 54 < uint32(aW) {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aW))%64)))&1 == 0 {
		goto d
	}
	aX = e + 11
	switch i {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+aX<<2)))
	ap = c5
R:
	aY = ap + -48
	if 54 < uint32(aY) {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(35465847073801215))>>(uint(base.I64_extend_i32_u(aY))%64)))&1 == 0 {
		goto d
	}
	aq = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(aq)%32))+uint32(_consts[159])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(aq)%32))+uint32(_consts[159])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(aq)%32))+uint32(_consts[159])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(aq)%32))+uint32(_consts[159])))
	bH = 4
	bI = ap + c6 | (ao+c7|((am+c8)<<8|(an+c9)<<(uint(bH)%32)))<<(uint(bH)%32)
	if bI&-1024 == 56320 {
		goto bm
	}
	h = j
	f = o
	goto a
bf:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b+al<<1))))
	am = cV
	goto O
be:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b+al))))
	am = cU
	goto O
d:
	da = m.G0
	G = da - 16
	m.G0 = G
	H = Fn4823(m, 19697660, 19698456)
	a = m.M
	if H == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = e + 7
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(G))) = 16895138
	U = Fn909(m, H, 16866103, G)
	a = m.M
	if U == 0 {
		goto z
	}
	Fn4462(m, H, U)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto z
	}
	Fn2323(m, U)
	a = m.M
z:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto y
	}
	Fn2323(m, H)
	a = m.M
y:
	m.G0 = G + 16
	g = c
	goto b
bg:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+aT))))
	an = cY
	goto P
bh:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(b+aT<<1))))
	an = cX
	goto P
bi:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aV))))
	ao = c1
	goto Q
bj:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+aV<<1))))
	ao = c0
	goto Q
bk:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aX))))
	ap = c4
	goto R
bl:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+aX<<1))))
	ap = c3
	goto R
bm:
	h = aO
	f = o<<10&1047552 | bI&1023 + 65536
	goto a
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(dc) < uint32(f) {
		goto bn
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < dd-bN {
		I = bN
		goto S
	}
bn:
	de = Fn3247(m, c, 1, f)
	a = m.M
	if 0 <= de {
		goto bo
	}
	a1 = -1
	goto I
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch dg + -1 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aZ+I<<2))) = f
	a0 = I
T:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a0 + 1
	a1 = 0
	goto I
bo:
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	I = df
	goto S
bq:
	*(*uint16)(unsafe.Add(a, uint32(aZ+I<<1))) = uint16(f)
	a0 = I
	goto T
bp:
	*(*uint8)(unsafe.Add(a, uint32(aZ+I))) = uint8(f)
	dh = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a0 = dh
	goto T
ah:
	Fn2582(m, c)
	a = m.M
	goto ai
E:
	goto af
ae:
	Fn2582(m, g)
	a = m.M
	goto E
}
func Fn7433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, b, aj, bN, ak, al, B, am, an, C, ao, D, ap, aq, ar, bO int32
	var bP, bQ, as, bR, at, U, bS, V, au, av, aw, e, bT, o, ax, bU int32
	var bV, ay, W, bW, u, p, bX, f, E, bY, X, az, bZ, b0, b1, aA int32
	var aB, Y, aC, b2, b3, k, g, aD, aE, aF, b4, aG, b5, b6, b7, aH int32
	var aI, aJ, b8, aK, aL, aM, b9, aN, aO, F, G, aP, aQ, c, v, w int32
	var ca, H, cb, I, cc, cd, aR, Z, aS, aT, aU, ce, cf, cg, ch, q int32
	var ci, cj, ck, cl, aV, cm, cn, co, cp, cq, cr, J, aW, K, cs, aX int32
	var aY, aZ, ct, cu, aa, cv, a0, a1, a2, a3, a4, a5, a6, a7, a8, cw int32
	var cx, L, cy, cz, cA, cB, x, cC, a9, ba, bb, cD, cE, cF, cG, y int32
	var cH, d, z, h, cI, cJ, N, cK, O, cL, P, cM, ab, r, bc, bd int32
	var be, bf, ac, bg, bh, bi, ad, bj, bk, cN, A, bl, bm, ae, bn, bo int32
	var bp, cO, cP, cQ, cR, cS, s, cT, cU, cV, cW, bq, cX, cY, cZ, c0 int32
	var c1, c2, l, Q, br, bs, c3, R, c4, c5, bt, af, bu, bv, bw, c6 int32
	var c7, bx, by, bz, bA, S, c8, ag, ah, bB, j, i, t, bC, bD, bE int32
	var bF, c9, ai, da, db, bG, dc, bH, dd, bI, de, bJ, T, bK, bL, n int32
	_, _, _, _, _, _, _, _, _ = bZ, b0, b2, b3, b9, cg, cw, cQ, c7
	bM = m.G0
	b = bM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l0 != 0 {
		goto D
	}
	aj = l1 + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	Fn2582(m, bN)
	a = m.M
	al = l1 + 52
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	if B == ak {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	if an != 0 {
		goto i
	}
	Fn2323(m, B)
	a = m.M
i:
	C = 1
	ao = l1 + 56
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	if D == 0 {
		n = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		n = C
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if aq != 0 {
		n = C
		goto b
	}
	Fn2323(m, D)
	a = m.M
	n = C
b:
	m.G0 = b + 96
	return n
D:
	*(*int64)(unsafe.Add(a, uint32(l1+52))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar + 1
E:
	if l0 != 19619644 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = -1
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 0
	S = 19619644
j:
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = S
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l1+48))) = c8
F:
	n = 131072
	goto b
c:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto r
	}
	Fn2323(m, j)
	a = m.M
r:
	if i == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	Fn2582(m, t)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if c9 != 0 {
		goto G
	}
	n = 0
	goto b
l:
	bB = 0
	j = c
	i = bB
	t = bB
	goto c
m:
	j = c
	i = ag
	t = ah
	goto c
s:
	j = c
	i = d
	t = 0
	goto c
q:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bP != 0 {
		goto H
	}
	U = 0
I:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bS+84)))
	au = 1
	av = int32(uint32(V)>>28) & au
	aw = int32(uint32(V)>>27) & au
	if U == 0 {
		goto J
	}
	c = l0
	v = av
	w = aw
g:
	if v == 0 {
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ca == 0 {
		goto L
	}
	H = Fn3334(m, c, b+92)
	a = m.M
	if H == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cb != 0 {
		goto t
	}
	I = 0
M:
	cc = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if cc != 0 {
		I = I + 4
		goto M
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if (I+0)>>2 == cd {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z != 0 {
		goto N
	}
	aS = 17038680
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if Z != 0 {
		goto P
	}
	aT = 17038680
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	if aR != 0 {
		goto R
	}
	aU = 16875198
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	cg = Fn4454(m, cf, 16834225, b+64)
	a = m.M
	ag = ce
	ah = H
	goto m
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bQ+48)))
	if as != 0 {
		goto T
	}
	at = 0
U:
	U = base.B2i32(at != 0)
	goto I
T:
	bR = *(*int32)(unsafe.Add(a, uint32(as+132)))
	at = base.B2i32(bR != 0)
	goto U
n:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	h = d + 16
	cI = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cI != 0 {
		goto u
	}
	if h&3 == 0 {
		r = h
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cJ != 0 {
		goto V
	}
	bl = h - h
W:
	if bl == z {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != 0 {
		goto X
	}
	bn = 17038680
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	if ae != 0 {
		goto Z
	}
	bo = 17038680
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	if bm != 0 {
		goto ab
	}
	bp = 16875198
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = Fn4454(m, cP, 16834225, b+48)
	a = m.M
	ag = d
	ah = cO
	goto m
ad:
	cx = m.G0
	L = cx - 16
	m.G0 = L
	cy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cy != 19571784 {
		goto ae
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[160]))
	cB = Fn3702(m, cA, 16836346, 1)
	a = m.M
	if cB != 0 {
		y = cz
		goto h
	}
ae:
	x = Fn509(m, c)
	a = m.M
	if x != 0 {
		goto af
	}
	y = 0
h:
	m.G0 = L + 16
	if y == 0 {
		goto l
	}
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+40))) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 0
	S = c
	goto j
o:
	cs = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+aY)))
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(K+aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	a1 = Fn9547(m, a0, 46)
	a = m.M
	if a1 != 0 {
		goto ag
	}
	a2 = a0
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = a2
	if aZ != 0 {
		goto ai
	}
	a3 = 16875198
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if aa != 0 {
		goto ak
	}
	a4 = 17038680
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if aa != 0 {
		goto am
	}
	a5 = 17038680
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if aX != 0 {
		goto ao
	}
	a6 = 16845589
ap:
	if aX != 0 {
		goto aq
	}
	a7 = 16905285
ar:
	if cs != 0 {
		goto as
	}
	a8 = a7
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cw = Fn4454(m, cu, 16825309, b)
	a = m.M
	j = K
	i = 0
	t = ct
	goto c
J:
	if V&402653184 != 0 {
		c = l0
		v = av
		w = aw
		goto g
	}
	e = Fn2867(m, l0, 19700480)
	a = m.M
	if e == 0 {
		K = l0
		goto o
	}
	if e == 19619644 {
		K = l0
		goto o
	}
	bT = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ax+85))))
	if bU&8 == bT {
		goto au
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+bV)))
	if ay != 0 {
		goto av
	}
au:
	W = 0
	bW = Fn889(m, o, e, W, W, W)
	a = m.M
	g = bW
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto v
	}
	Fn2323(m, e)
	a = m.M
v:
	if g != 0 {
		goto ax
	}
	aF = 0
	j = l0
	i = aF
	t = aF
	goto c
av:
	u = 0
	p = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, u, u, u)
	a = m.M
	bX = m.G0
	f = bX - 64
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p != 0 {
		goto ay
	}
	if E == 0 {
		goto az
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if bY != 0 {
		k = 0
		goto d
	}
az:
	X = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == X {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	bZ = Fn4459(m, o, az, 16854222, f+16)
	a = m.M
	k = X
d:
	m.G0 = f + 64
	g = k
	goto aw
ay:
	if E == 0 {
		k = p
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b1 == 0 {
		k = p
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	Fn2323(m, p)
	a = m.M
w:
	Y = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == Y {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = e
	b2 = Fn4489(m, o, aC, 16794399, f+48)
	a = m.M
	k = Y
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	b0 = Fn4459(m, o, az, 16854176, f)
	a = m.M
	k = X
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	b3 = Fn4489(m, o, aC, 16794356, f+32)
	a = m.M
	k = Y
	goto d
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(b4+84)))
	if aG&268435456 == 0 {
		goto aC
	}
	F = 1
	G = 0
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aP {
		c = g
		v = F
		w = G
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	if aQ != 0 {
		c = g
		v = F
		w = G
		goto g
	}
	Fn2323(m, l0)
	a = m.M
	c = g
	v = F
	w = G
	goto g
aC:
	if aG&134217728 != 0 {
		F = 0
		G = 1
		goto aD
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aI = Fn9547(m, aH, 46)
	a = m.M
	if aI != 0 {
		goto aE
	}
	aJ = aH
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aL = Fn9547(m, aK, 46)
	a = m.M
	if aL != 0 {
		goto aG
	}
	aM = aK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	b9 = Fn4454(m, b6, 16824794, b+80)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto x
	}
	Fn2323(m, g)
	a = m.M
x:
	j = l0
	i = 0
	t = b5
	goto c
aE:
	aJ = aI + 1
	goto aF
aG:
	aM = aL + 1
	goto aH
K:
	if w == 0 {
		goto aI
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		d = c
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	d = c
	goto n
L:
	ch = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	if ci == ch {
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	cl = Fn3356(m, c, cj, ck)
	a = m.M
	J = cl
y:
	if J == 0 {
		goto l
	}
	d = J
	goto n
t:
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = H
	S = c
	goto j
N:
	aS = Z
	goto O
P:
	aT = 17032206
	goto Q
R:
	aU = aR
	goto S
aJ:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	if aV != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
		cn = Fn3357(m, c, aV, cm)
		a = m.M
		J = cn
		goto y
	}
	co = Fn5310(m, q)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(co+76)))
	cq = Fn3358(m, cp)
	a = m.M
	cr = Fn3354(m, c, cq, 0)
	a = m.M
	J = cr
	goto y
aI:
	if U != 0 {
		goto ad
	}
	K = c
	goto o
ag:
	a2 = a1 + 1
	goto ah
ai:
	a3 = aZ
	goto aj
ak:
	a4 = 17032206
	goto al
am:
	a5 = aa
	goto an
ao:
	a6 = 16895637
	goto ap
aq:
	a7 = 16895848
	goto ar
as:
	a8 = a6
	goto at
af:
	cC = Fn1789(m, x, L+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto z
	}
	Fn2323(m, x)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if !(bb < 1) {
		cD = 0
		cE = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, cE, 16866506)
		a = m.M
		y = cD
		goto h
	}
	if !(-1 < bb) {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, cG, 16866737)
		a = m.M
		y = cF
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = cC
	y = 1
	goto h
u:
	cR = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cR == 0 {
		goto aK
	}
	cS = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	if cT == cS {
		goto aL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	cW = Fn3308(m, h, z, cU, cV, 0)
	a = m.M
	l = cW
A:
	if l == 0 {
		goto s
	}
	Q = Fn3334(m, l, b+92)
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
	if Q == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c3 != 0 {
		goto C
	}
	R = 0
aM:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q+R)))
	if c4 != 0 {
		R = R + 4
		goto aM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if (R+0)>>2 == c5 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != 0 {
		goto aN
	}
	bu = 17038680
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	if af != 0 {
		goto aP
	}
	bv = 17038680
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	if bt != 0 {
		goto aR
	}
	bw = 16875198
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = Fn4454(m, c6, 16834225, b+32)
	a = m.M
	ag = d
	ah = Q
	goto m
f:
	bl = A - h
	goto W
e:
	bc = r + -5
	bd = r + -4
aT:
	be = 4
	bf = bc + be
	ac = bd + be
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = -2139062144
	if (16843008-bg|bg)&bh == bh {
		bc = bf
		bd = ac
		goto aT
	}
	bi = bf
	ad = ac
aU:
	bj = 1
	bk = bi + bj
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN != 0 {
		bi = bk
		ad = ad + bj
		goto aU
	}
	A = bk
	goto f
V:
	N = d + 17
	if N&3 == 0 {
		r = N
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cK == 0 {
		A = N
		goto f
	}
	O = d + 18
	if O&3 == 0 {
		r = O
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cL == 0 {
		A = O
		goto f
	}
	P = d + 19
	if P&3 == 0 {
		r = P
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cM == 0 {
		A = P
		goto f
	}
	ab = d + 20
	if ab&3 != 0 {
		A = ab
		goto f
	}
	r = ab
	goto e
X:
	bn = ae
	goto Y
Z:
	bo = 17032206
	goto aa
ab:
	bp = bm
	goto ac
a:
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = -1
	S = c
	goto j
aK:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = h
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = 0
	if d != c {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	if bq != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
		cY = Fn3339(m, h, z, bq, cX)
		a = m.M
		l = cY
		goto A
	}
	cZ = Fn5310(m, s)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+76)))
	c1 = Fn3358(m, c0)
	a = m.M
	c2 = Fn3371(m, h, z, c1, 0)
	a = m.M
	l = c2
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = Q
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
aN:
	bu = af
	goto aO
aP:
	bv = 17032206
	goto aQ
aR:
	bw = bt
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = d
	goto a
G:
	ai = 0
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = *(*int32)(unsafe.Add(a, uint32(db+88)))
	if bG == ai {
		bH = ai
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	bH = dc
aW:
	dd = Fn4470(m, bH, da)
	a = m.M
	if dd == 0 {
		n = ai
		goto b
	}
	bI = 0
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = de + 88
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if T == bI {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto p
	}
	Fn2323(m, T)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 0
	*(*int64)(unsafe.Add(a, uint32(l1+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = -1
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 0
	goto F
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ct, b, cu, aI, aa, t, ab, F, aJ, u, f, ac, aK, aL, aM, v int32
	var cv, cw, cx, j, cy, cz, cA, aN, cB, c, cC, G, cD, H, cE, aO int32
	var I, cF, ad, q, aP, aQ, aR, aS, ae, aT, aU, aV, af, aW, aX, cG int32
	var w, aY, cH, cI, aZ, a0, ag, a1, ah, a2, cJ, x, y, k, a3, a4 int32
	var a5, a6, cK, ai, a7, a8, cL, a9, cM, ba, cN, cO, cP, bb, z, aj int32
	var cQ, bc, bd, J, be, bf, K, bg, bh, bi, bj, cR, L, cS, cT, cU int32
	var A, bk, cV, bl, cW, bm, cX, bn, cY, bo, N, bp, bq, ak, al, br int32
	var bs, g, cZ, c0, c1, r, c2, c3, c4, c5, bt, c6, c7, c8, c9, da int32
	var db, O, bu, bv, l, dc, dd, bw, de, bx, by, am, B, df, bz, bA int32
	var an, e, ao, bB, n, o, P, bC, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, Q, dq, dr, R, S, ap, bD, bE, bF, bG, bH, aq, bI, ds int32
	var bJ, ar, dt, du, bK, dv, dw, bL, dx, dy, dz, dA, bM, as, dB, at int32
	var bN, bO, dC, dD, bP, au, dE, dF, C, av, bQ, dG, dH, dI, dJ, dK int32
	var dL, aw, dM, dN, dO, bR, dP, bS, ax, dQ, h, dR, dS, bT, bU, dT int32
	var dU, T, dV, dW, dX, ay, bV, bW, dY, az, D, U, dZ, s, d0, bX int32
	var d1, V, aA, bY, d2, d3, d4, W, bZ, d5, b0, d6, b1, d7, d8, d9 int32
	var aB, ea, b2, eb, ec, aC, ed, ee, ef, eg, b3, eh, ei, ej, ek, el int32
	var em, en, b4, eo, b5, ep, eq, aD, er, es, b6, b7, b8, et, eu, ev int32
	var ew, ex, E, b9, ca, cb, ey, ez, eA, cc, X, cd, aE, ce, cf, eB int32
	var cg, eC, ch, eD, eE, ci, eF, aF, cj, p, eG, aG, ck, Y, cl, cm int32
	var cn, co, eH, cp, eI, i, Z, cq, cr, d int32
	var aH, cs int64
	_, _, _, _, _, _, _, _, _, _ = cB, cO, dn, dO, d4, d9, ec, ei, en, eE
	ct = m.G0
	b = ct - 112
	m.G0 = b
	if l2 != 0 {
		goto K
	}
	aI = 0
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	t = -1
	ab = l1 + 16
	if ab == 0 {
		goto s
	}
	if l2 != 0 {
		goto s
	}
	if uint32(aa+-1) < 4 {
		u = ab
		goto M
	}
s:
	F = 0
	aJ = Fn4625(m, ab, aa, l2, F, 19906220, 1, 4, F, F, b+80)
	a = m.M
	if aJ == F {
		d = t
		goto a
	}
	u = aJ
M:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = 19619644
	aK = 1
	aL = aI + aa
	aM = aL + -1
	if aM != 0 {
		goto N
	}
	x = ac
	y = aK
	k = 16848548
k:
	a3 = l0 + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	if a4 < a5 {
		goto l
	}
	a6 = -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	cK = int32(*(*int8)(unsafe.Add(a, uint32(l0+12))))
	if a6 < cK {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, ai)
	a = m.M
	Fn9293(m)
	a = m.M
	a7 = Fn9197(m, a4)
	a = m.M
	if a7 != 0 {
		goto O
	}
	a8 = 0
P:
	cL = *(*int32)(unsafe.Add(a, _consts[53]))
	if ai != 0 {
		goto Q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cu = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aI = cu
	goto L
a:
	m.G0 = b + 112
	return d
N:
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v != 0 {
		goto R
	}
	a0 = aM
	ag = 16848548
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if a1 != 0 {
		goto T
	}
	a2 = 1
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	x = cJ
	y = a2
	k = ag
	goto k
R:
	cv = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&16 != 0 {
		goto V
	}
	cx = m.G0
	j = cx - 16
	m.G0 = j
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 19619644 {
		goto W
	}
	aN = 16896318
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17028648
	*(*int32)(unsafe.Add(a, uint32(j))) = 16963385
	cB = Fn4454(m, cy, 16823403, j)
	a = m.M
	m.G0 = j + 16
	d = t
	goto a
V:
	c = Fn3380(m, v, b+108)
	a = m.M
	if c == 0 {
		d = t
		goto a
	}
	if c&3 == 0 {
		q = c
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cC != 0 {
		goto Y
	}
	aY = c - c
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == cH {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cI, 16842662)
	a = m.M
	d = t
	goto a
W:
	cz = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	aN = cA
	goto X
aa:
	aZ = aL + -2
	if aZ == 0 {
		x = ac
		y = aK
		k = c
		goto k
	}
	a0 = aZ
	ag = c
	goto S
f:
	aY = w - c
	goto Z
e:
	aP = q + -5
	aQ = q + -4
ab:
	aR = 4
	aS = aP + aR
	ae = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = ae
		goto ab
	}
	aV = aS
	af = ae
ac:
	aW = 1
	aX = aV + aW
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cG != 0 {
		aV = aX
		af = af + aW
		goto ac
	}
	w = aX
	goto f
Y:
	G = c + 1
	if G&3 == 0 {
		q = G
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cD == 0 {
		w = G
		goto f
	}
	H = c + 2
	if H&3 == 0 {
		q = H
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cE == 0 {
		w = H
		goto f
	}
	aO = 3
	I = c + aO
	if I&aO == 0 {
		q = I
		goto e
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cF == 0 {
		w = I
		goto f
	}
	ad = c + 4
	if ad&3 != 0 {
		w = ad
		goto f
	}
	q = ad
	goto e
T:
	ah = Fn2345(m, a1)
	a = m.M
	if ah < 0 {
		d = t
		goto a
	}
	if a0 == 1 {
		x = ac
		y = ah
		k = ag
		goto k
	}
	a2 = ah
	goto U
l:
	cP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cP != 19571784 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, _consts[160]))
	z = Fn3310(m, 16836346)
	a = m.M
	if z != 0 {
		goto ad
	}
	bi = -1
ae:
	if bi == 0 {
		goto t
	}
	d = -1
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[53])) = a7
	a8 = -1
	goto P
af:
	a9 = l0 + 16
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn2582(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	if -1 < a8 {
		goto l
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cL
	cN = *(*int32)(unsafe.Add(a, _consts[165]))
	cO = Fn4495(m, cN, ba, ba)
	a = m.M
	d = -1
	goto a
Q:
	Fn5299(m, ai)
	a = m.M
	goto af
t:
	bj = 0
	cR = m.G0
	L = cR - 16
	m.G0 = L
	cS = Fn1789(m, f, L+12)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cT == bj {
		A = cS
		goto ag
	}
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cU, 16788227)
	a = m.M
	A = -1
ag:
	m.G0 = L + 16
	if -1 < A {
		bz = bj
		goto u
	}
	bk = 0
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = *(*int32)(unsafe.Add(a, uint32(cV+88)))
	if bl == bk {
		bm = bk
		goto ah
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = cW
ah:
	if bm != 0 {
		goto ai
	}
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cX, 16836240)
	a = m.M
	d = -1
	goto a
ad:
	aj = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[160]))
	if bb != 0 {
		goto aj
	}
	bc = cQ
ak:
	bd = 0
	J = Fn3700(m, z, bc, 1, bd, bd)
	a = m.M
	if J != 0 {
		goto al
	}
	K = -1
m:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto v
	}
	Fn2323(m, z)
	a = m.M
v:
	bi = K
	goto ae
al:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		K = aj
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		K = aj
		goto m
	}
	Fn2323(m, J)
	a = m.M
	K = aj
	goto m
aj:
	bc = bb
	goto ak
u:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bA == 0 {
		goto c
	}
	an = 0
	e = l0 + 12
	ao = k + 1
	bB = bA
	n = an
	o = an
	P = an
am:
	bC = bB & 255
	switch bC + -97 {
	case 0:
		goto an
	case 1:
		R = n
		S = o
		ap = P
		goto n
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21:
		goto ao
	case 17:
		goto ap
	case 22:
		goto aq
	case 23:
		goto ar
	default:
	}
	if bC == 43 {
		goto as
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	dm = *(*int32)(unsafe.Add(a, _consts[2]))
	dn = Fn4454(m, dm, 16830601, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
w:
	cp = l0 + 16
	eI = *(*int32)(unsafe.Add(a, uint32(cp)))
	Fn2582(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	i = -1
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		d = i
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		d = i
		goto a
	}
	Fn2323(m, Z)
	a = m.M
	d = i
	goto a
ai:
	bn = 0
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = cY + 88
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	if N == bn {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto o
	}
	Fn2323(m, N)
	a = m.M
o:
	ak = b + 108
	if f != 0 {
		goto at
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bs
	if bs != 0 {
		goto x
	}
	Fn2323(m, al)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	B = 1
h:
	if B == 0 {
		d = -1
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = df + 16
	goto u
at:
	g = Fn7427(m, f)
	a = m.M
	if g == 0 {
		B = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&8 == 0 {
		goto au
	}
	l = g
av:
	dc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	dd = Fn9540(m, l+16)
	a = m.M
	if dc == dd {
		goto aw
	}
	bw = 0
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, de, 16888779)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		am = bw
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		am = bw
		goto p
	}
	Fn2323(m, l)
	a = m.M
	B = 0
	goto h
au:
	c1 = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	if c2 == c1 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	c5 = Fn3356(m, g, c3, c4)
	a = m.M
	O = c5
y:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto z
	}
	Fn2323(m, g)
	a = m.M
z:
	if O != 0 {
		l = O
		goto av
	}
	B = 0
	goto h
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	if bt != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
		c7 = Fn3357(m, g, bt, c6)
		a = m.M
		O = c7
		goto y
	}
	c8 = Fn5310(m, r)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+76)))
	da = Fn3358(m, c9)
	a = m.M
	db = Fn3354(m, g, da, 0)
	a = m.M
	O = db
	goto y
p:
	B = am
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	am = 131072
	goto p
c:
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, eH, 16801845)
	a = m.M
	goto b
ay:
	if S == 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if bE&2 != 0 {
		goto az
	}
	bF = 268435456
aA:
	bG = 6
	if bE&bG == bG {
		goto aB
	}
	bH = bF
aC:
	aq = bH | R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	bI = b + 64
	ds = m.G0
	bJ = 16
	ar = ds - bJ
	m.G0 = ar
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bI
	du = Fn5582(m, dt, 16865454, 16873410, bI)
	a = m.M
	m.G0 = ar + bJ
	if du < 0 {
		goto b
	}
	if A < 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	bK = l0 + 12
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dw = dv&127 | y<<7
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(dw)
aE:
	aB = l0 + 16
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2582(m, ea)
	a = m.M
	b2 = Fn2579(m, 144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2
	if b2 != 0 {
		goto aF
	}
	eb = *(*int32)(unsafe.Add(a, _consts[5]))
	ec = Fn1228(m, eb)
	a = m.M
i:
	if 0 <= A {
		goto b
	}
aG:
	cb = l0 + 8
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ey < 0 {
		goto w
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = eA + 88
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cd < 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, aE)
	a = m.M
	Fn9293(m)
	a = m.M
	ce = Fn9197(m, cd)
	a = m.M
	if ce != 0 {
		goto aI
	}
	cf = 0
aJ:
	eB = *(*int32)(unsafe.Add(a, _consts[53]))
	if aE != 0 {
		goto aK
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bD != 0 {
		ao = ao + 1
		bB = bD
		n = R
		o = S
		P = ap
		goto am
	}
	goto ay
as:
	if P != 0 {
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dr = dq | 6
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dr)
	R = n
	S = o
	ap = 1
	goto n
j:
	R = Q
	S = 1
	ap = P
	goto n
aL:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dp = do | 5
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dp)
	Q = n | 20480
	goto j
an:
	if o != 0 {
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dl = dk | 12
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dl)
	Q = n | 4097
	goto j
aq:
	if o != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dj = di | 68
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dj)
	Q = n | 36864
	goto j
ap:
	if o != 0 {
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dh = dg | 2
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dh)
	Q = n
	goto j
ar:
	if o == 0 {
		goto aL
	}
	goto c
az:
	bF = 67108864
	goto aA
aB:
	bH = 335544320
	goto aC
aD:
	bL = l0 + 12
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dy = dx | 128
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dy)
	if y == 0 {
		dz = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, dz, 16898574)
		a = m.M
		goto b
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = dA
	if x != 19619644 {
		goto aM
	}
	bM = l0 + 8
aN:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 438
	dB = m.G0
	at = dB - 16
	m.G0 = at
	bN = Fn9258(m, bz, at+12, 19949976, 19949980, 1)
	a = m.M
	bO = -1
	if bN != bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	bP = bO
aP:
	m.G0 = at + 16
	*(*int32)(unsafe.Add(a, uint32(bM))) = bP
	if as != 0 {
		goto aQ
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bZ = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d5+88)))
	if b0 == bZ {
		b1 = bZ
		goto aS
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = d6
aS:
	if b1 != 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7
	d8 = *(*int32)(unsafe.Add(a, _consts[2]))
	d9 = Fn4454(m, d8, 16934980, b+32)
	a = m.M
	goto b
A:
	dZ = m.G0
	s = dZ - 32
	m.G0 = s
	if D == 0 {
		goto aT
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d0 != -1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	bX = Fn9165(m, U, 1, s+16)
	a = m.M
	if bX == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bX & 1
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d1 != 0 {
		W = 0
		goto q
	}
aT:
	V = 0
	aA = Fn9165(m, U, 1, V)
	a = m.M
	if aA < V {
		goto B
	}
	bY = aA | 1
	if bY == aA {
		W = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	d2 = Fn9165(m, U, 2, s)
	a = m.M
	if -1 < d2 {
		W = V
		goto q
	}
B:
	d3 = *(*int32)(unsafe.Add(a, _consts[165]))
	d4 = Fn4497(m, d3)
	a = m.M
	W = -1
q:
	m.G0 = s + 32
	if 0 <= W {
		goto aE
	}
	goto aG
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	bR = b + 48
	dP = m.G0
	bS = 16
	ax = dP - bS
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bR
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	h = Fn910(m, dQ, x, 16873797, bR)
	a = m.M
	m.G0 = ax + bS
	if h == 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+87))))
	if dS&1 != 0 {
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto C
	}
	Fn2323(m, h)
	a = m.M
C:
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dT, 16843534)
	a = m.M
	goto b
D:
	if au <= -1 {
		goto aW
	}
	D = 19851616
	U = au
	goto A
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[166]))
	dD = Fn9234(m, bN, dC, aq)
	a = m.M
	bP = dD
	goto aP
aX:
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	if -1 < au {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, _consts[53]))
	if dE != 27 {
		goto D
	}
	dF = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	av = C + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ&16 == dF {
		goto aY
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dG & -17
	Fn4587(m, C)
	a = m.M
aY:
	if bQ&8 == 0 {
		goto E
	}
	dH = Fn4669(m, C)
	a = m.M
	if 0 <= dH {
		goto E
	}
	aw = -1
F:
	if aw == 0 {
		goto aN
	}
	goto b
aQ:
	Fn5299(m, as)
	a = m.M
	goto aX
E:
	dI = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dJ = Fn5362(m)
	a = m.M
	if dJ == 0 {
		goto G
	}
	dK = Fn5336(m)
	a = m.M
	if dI != dK {
		goto G
	}
	dL = Fn7546(m, C)
	a = m.M
	if !(0 <= dL) {
		aw = -1
		goto F
	}
G:
	aw = 0
	goto F
aW:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[165]))
	dO = Fn4495(m, dN, f, dM)
	a = m.M
	goto b
aV:
	dU = m.G0
	T = dU - 16
	m.G0 = T
	dV = Fn1789(m, h, T+12)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dW == 0 {
		ay = dV
		goto aZ
	}
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, dX, 16788227)
	a = m.M
	ay = -1
aZ:
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ay
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		az = ay
		goto a0
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto a1
	}
	Fn2323(m, h)
	a = m.M
a1:
	dY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = dY
a0:
	if az <= -1 {
		goto aR
	}
	D = 0
	U = az
	goto A
aF:
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, aC)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	ef = Fn9173(m, ed, ee)
	a = m.M
	if aC != 0 {
		goto a2
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if -1 < ef {
		goto a4
	}
	eg = *(*int32)(unsafe.Add(a, _consts[53]))
	if eg != 8 {
		goto a5
	}
	b3 = 0
	eh = *(*int32)(unsafe.Add(a, _consts[165]))
	ei = Fn4495(m, eh, b3, b3)
	a = m.M
	goto i
a2:
	Fn5299(m, aC)
	a = m.M
	goto a3
H:
	b5 = 0
	ep = Fn2355(m, l0, 19717060, f)
	a = m.M
	if ep < b5 {
		goto i
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eq&8 == 0 {
		i = b5
		goto g
	}
	aD = 0
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	es = Fn4657(m)
	a = m.M
	aH = Fn9183(m, er, 0, 2)
	a = m.M
	Fn4658(m, es)
	a = m.M
	b6 = l0 + 12
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7&32 == 0 {
		goto a6
	}
	if -1 < aH {
		goto a7
	}
	b8 = 0
a8:
	et = b7&207 | b8
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(et)
a6:
	if -1 < aH {
		cs = aH
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, _consts[53]))
	if eu == 70 {
		cs = 0
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, _consts[165]))
	ew = Fn4497(m, ev)
	a = m.M
	E = ew
a9:
	if E == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		i = aD
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		i = aD
		goto g
	}
	Fn2323(m, E)
	a = m.M
	i = aD
	goto g
a5:
	b4 = l0 + 16
	eo = *(*int32)(unsafe.Add(a, uint32(b4)))
	Fn2582(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	goto H
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+24)))
	if ek&61440 != 16384 {
		goto H
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = 31
	em = *(*int32)(unsafe.Add(a, _consts[165]))
	en = Fn4495(m, em, f, el)
	a = m.M
	goto i
ba:
	E = ex
	goto a9
a7:
	b8 = 16
	goto a8
I:
	ex = Fn1811(m, cs)
	a = m.M
	goto ba
r:
	if X == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = aF + 88
	p = *(*int32)(unsafe.Add(a, uint32(cj)))
	if p != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = X
J:
	goto w
aH:
	ci = l0 + 16
	eF = *(*int32)(unsafe.Add(a, uint32(ci)))
	Fn2582(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	goto r
aI:
	*(*int32)(unsafe.Add(a, _consts[53])) = ce
	cf = -1
	goto aJ
bc:
	cg = l0 + 16
	eC = *(*int32)(unsafe.Add(a, uint32(cg)))
	Fn2582(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	if -1 < cf {
		goto r
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eB
	eD = *(*int32)(unsafe.Add(a, _consts[165]))
	eE = Fn4495(m, eD, ch, ch)
	a = m.M
	goto r
aK:
	Fn5299(m, aE)
	a = m.M
	goto bc
d:
	goto J
bb:
	eG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if eG == 0 {
		goto bd
	}
	aG = aF + 88
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	Fn1187(m, p, X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = p
	if Y == ck {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto d
	}
	Fn2323(m, Y)
	a = m.M
	goto J
bd:
	*(*int32)(unsafe.Add(a, uint32(aF+88))) = X
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
	goto d
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e3, b, e4, e5, bD, bE, bF, aN, bG, bH, bI, ak, e6, bJ, al, e7 int32
	var e8, e9, bK, fa, bL, bM, bN, fb, aO, fc, fd, fe, ff, fg, bO, fh int32
	var bP, bQ, fi, g, j, fj, bR, fk, X, bS, bT, Y, fl, Z, bU, bV int32
	var aa, fm, ab, bW, bX, bY, ac, fn, bZ, v, k, l, fo, am, aP, fp int32
	var b0, b1, b2, aQ, aR, an, E, F, ao, b3, fq, b4, b5, aS, aT, b6 int32
	var b7, b8, aU, b9, aV, ca, cb, fr, cc, cd, ce, cf, cg, ch, fs, ci int32
	var ap, cj, ck, aW, ft, cl, cm, cn, fu, co, s, cp, G, cq, aq, cr int32
	var cs, H, ad, ct, fv, fw, fx, cu, fy, fz, fA, fB, fC, I, cv, cw int32
	var cx, cy, J, cz, fD, fE, aX, fF, fG, cA, cB, e, fH, aY, cC, cD int32
	var cE, d, K, L, N, cF, fI, w, cG, cH, fJ, cI, cJ, ar, cK, cL int32
	var fK, fL, aZ, fM, as, a0, a1, cM, cN, fN, at, cO, fO, a2, cP, cQ int32
	var cR, cS, au, av, fP, fQ, cT, y, cU, cV, cW, cX, a3, cY, fR, cZ int32
	var fS, c, c0, c1, c2, fT, aw, c3, c4, c5, c6, c7, fU, a4, c8, c9 int32
	var a5, da, db, dc, dd, a6, de, ax, df, f, a7, dg, dh, fV, di, dj int32
	var fW, dk, fX, dl, fY, fZ, f0, f1, a8, dm, a9, f2, z, f3, f4, f5 int32
	var dn, ay, t, f6, f7, f8, f9, ga, A, do, gb, dp, ae, ba, O, az int32
	var gc, bb, gd, ge, dq, af, aA, gf, dr, ds, dt, du, dv, P, dw, dx int32
	var gg, dy, dz, dA, gh, dB, gi, aB, Q, bc, q, gj, gk, dC, gl, dD int32
	var bd, gm, gn, be, dE, dF, R, gp, gq, bf, dG, dH, dI, n, gr, gs int32
	var dJ, gt, dK, bg, gu, gv, bh, dL, dM, gw, dN, gx, ag, h, bi, B int32
	var gy, gz, gA, gB, dO, aC, u, gC, gD, gE, gF, gG, C, dP, gH, dQ int32
	var ah, bj, S, aD, gI, bk, gJ, gK, dR, ai, aE, gL, dS, dT, dU, dV int32
	var dW, T, dX, dY, gM, dZ, d0, d1, gN, d2, gO, aF, U, bl, r, gP int32
	var gQ, d3, gR, d4, bm, gS, gT, bn, d5, d6, d7, gU, aG, d8, d9, ea int32
	var eb, ec, gV, bo, ed, ee, bp, ef, eg, eh, ei, bq, ej, ek, el, gW int32
	var gX, gY, gZ, em, D, aH, g0, br, g1, g2, aj, aI, g3, en, eo, ep int32
	var eq, er, V, es, et, g4, eu, ev, ew, g5, ex, g6, bs, W, bt, bu int32
	var ey, ez, g7, eA, eB, eC, g8, aJ, eD, eE, eF, eG, eH, g9, bv, eI int32
	var eJ, bw, eK, eL, eM, eN, bx, eO, by, eP, eQ, eR, o, ha, eS, eT int32
	var hb, hc, aK, hd, he, hf, hg, hh, hi, bz, x, hj, hk, hl, eU, hm int32
	var hn, eV, eW, eX, bA, eY, eZ, e0, e1, bB, e2, bC, ho, p, aL, hp int32
	var hq, hr, aM, i int32
	_, _, _, _, _ = fg, fG, fJ, fZ, hh
	e3 = m.G0
	b = e3 - 208
	m.G0 = b
	if l2 != 0 {
		goto ao
	}
	bD = 0
ap:
	if bD == 0 {
		goto aq
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF <= 1073741823 {
		goto ar
	}
	d = l2
	K = bE
	L = 0
e:
	N = 0
	cF = 2147483647
	fI = m.G0
	w = fI - 16
	m.G0 = w
	base.MemoryFill(m, b+76, N, int32(132))
	cG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cG&1879048192 != 0 {
		goto as
	}
	cH = Fn2579(m, cG<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+176))) = cH
	if cH != 0 {
		goto at
	}
as:
	fJ = Fn4493(m)
	a = m.M
p:
	cN = b + 176
	fN = *(*int32)(unsafe.Add(a, uint32(cN)))
	Fn2582(m, fN)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = at
	cO = b + 96
	fO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fO == at {
		a2 = at
		goto E
	}
	Fn519(m, cO)
	a = m.M
	a2 = at
E:
	m.G0 = w + 16
	if a2 != 0 {
		goto au
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		i = N
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ == 0 {
		eR = N
		goto F
	}
	i = N
a:
	m.G0 = b + 208
	return i
aq:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	bG = b + 72
	bH = b + 68
	bI = b + 64
	ak = b + 20
	e6 = m.G0
	bJ = 16
	al = e6 - bJ
	m.G0 = al
	e7 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+87))))
	if e8&bJ == aN {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = e9
	bK = l2 + 16
	fa = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = int32(uint32(fa)>>2) & 7
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bM&32 == bL {
		goto aw
	}
	if bM&64 != 0 {
		goto ax
	}
	bN = 28
ay:
	g = l2 + bN
m:
	m.G0 = al + 16
	if g == 0 {
		goto az
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fj != 1 {
		goto aA
	}
	bR = 0
	if g&3 == bR {
		goto G
	}
	if j == 0 {
		goto G
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fk != 92 {
		goto aB
	}
	E = g
	F = j
f:
	ao = E
	b3 = F
aC:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fq != 92 {
		goto aD
	}
	b5 = ao
aE:
	aW = base.B2i32(b5 == 0)
H:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ft == 0 {
		goto aF
	}
	Fn519(m, b+20)
	a = m.M
aF:
	if aW == 0 {
		goto aG
	}
	cl = 0
	cm = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cn {
		d = l2
		K = cm
		L = cl
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn + 1
	d = l2
	K = cm
	L = cl
	goto e
ao:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+64)))
	bD = base.B2i32(e5 != 0)
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF + 1
	d = l2
	K = bE
	L = 0
	goto e
az:
	ch = 0
	fs = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = fs + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	if ap == ch {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto q
	}
	Fn2323(m, ap)
	a = m.M
q:
	aW = aN
	goto H
av:
	aO = 0
	fc = Fn524(m, l2, ak, aO)
	a = m.M
	if fc == aO {
		goto aH
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	fg = Fn4454(m, ff, 17024725, al)
	a = m.M
	g = aO
	goto m
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	g = fb
	goto m
ax:
	bN = 20
	goto ay
aH:
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bO
	*(*int32)(unsafe.Add(a, uint32(bH))) = bO
	fh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = fh
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bP != 0 {
		g = bP
		goto m
	}
	bQ = 0
	fi = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, fi, 16965260)
	a = m.M
	Fn519(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = bQ
	g = bQ
	goto m
aA:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aT < j {
		aU = aT
		goto I
	}
	if j <= -1 {
		goto aI
	}
	aU = j
I:
	b9 = aU - aS
	if 1 <= b9 {
		goto aJ
	}
	cg = -1
aK:
	aW = base.B2i32(cg == -1)
	goto H
r:
	b5 = 0
	goto aE
d:
	if v == 0 {
		goto r
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fo == 92 {
		aR = k
		an = l
		goto J
	}
	if uint32(l) < 4 {
		aR = k
		an = l
		goto J
	}
	am = k
	aP = l
aL:
	fp = *(*int32)(unsafe.Add(a, uint32(am)))
	b0 = fp ^ 1549556828
	b1 = -2139062144
	if (16843008-b0|b0)&b1 != b1 {
		E = am
		F = aP
		goto f
	}
	b2 = am + 4
	aQ = aP + -4
	if 3 < uint32(aQ) {
		am = b2
		aP = aQ
		goto aL
	}
	aR = b2
	an = aQ
J:
	if an == 0 {
		goto r
	}
	E = aR
	F = an
	goto f
G:
	v = base.B2i32(j != bR)
	k = g
	l = j
	goto d
aB:
	X = j + -1
	bS = 0
	bT = base.B2i32(X != bS)
	Y = g + 1
	if Y&3 == bS {
		v = bT
		k = Y
		l = X
		goto d
	}
	if X == 0 {
		v = bT
		k = Y
		l = X
		goto d
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fl == 92 {
		E = Y
		F = X
		goto f
	}
	Z = j + -2
	bU = 0
	bV = base.B2i32(Z != bU)
	aa = g + 2
	if aa&3 == bU {
		v = bV
		k = aa
		l = Z
		goto d
	}
	if Z == 0 {
		v = bV
		k = aa
		l = Z
		goto d
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if fm == 92 {
		E = aa
		F = Z
		goto f
	}
	ab = j + -3
	bW = 0
	bX = base.B2i32(ab != bW)
	bY = 3
	ac = g + bY
	if ac&bY == bW {
		v = bX
		k = ac
		l = ab
		goto d
	}
	if ab == 0 {
		v = bX
		k = ac
		l = ab
		goto d
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fn == 92 {
		E = ac
		F = ab
		goto f
	}
	bZ = j + -4
	v = base.B2i32(bZ != 0)
	k = g + 4
	l = bZ
	goto d
aD:
	b4 = b3 + -1
	if b4 != 0 {
		ao = ao + 1
		b3 = b4
		goto aC
	}
	goto r
aI:
	b6 = aT + j
	b7 = 0
	if b7 < b6 {
		goto aM
	}
	b8 = b7
aN:
	aU = b8
	goto I
aM:
	b8 = b6
	goto aN
aJ:
	aV = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ca = int32(uint32(aV)>>2) & 7
	if aV&32 == 0 {
		goto aO
	}
	if aV&64 != 0 {
		goto aP
	}
	cb = 28
aQ:
	cc = l2 + cb
aR:
	cd = -1
	ce = Fn3378(m, cc+ca*aS, ca, b9, 92, 1)
	a = m.M
	if ce == cd {
		goto aS
	}
	cf = ce + aS
aT:
	cg = cf
	goto aK
aO:
	fr = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	cc = fr
	goto aR
aP:
	cb = 20
	goto aQ
aS:
	cf = cd
	goto aT
aG:
	fu = m.G0
	co = 16
	s = fu - co
	m.G0 = s
	cp = *(*int32)(unsafe.Add(a, uint32(l0+co)))
	if cp != 0 {
		H = cp
		goto g
	}
	G = Fn4821(m, 16893288, 16890891)
	a = m.M
	if G != 0 {
		goto aU
	}
	e = 0
c:
	m.G0 = s + 16
	if e == 0 {
		i = 0
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if fH == 0 {
		goto aV
	}
	d = e
	K = 0
	L = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l1
	ad = 0
	ct = Fn899(m, H, s+8, 2, ad)
	a = m.M
	if ct != 0 {
		J = ct
		goto aW
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = Fn4474(m, fw)
	a = m.M
	if fx == fv {
		e = ad
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cu == 19646544 {
		goto K
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cu+84)))
	if fy&268435456 == 0 {
		goto K
	}
	Fn4479(m)
	a = m.M
	fz = Fn3320(m, l2)
	a = m.M
	I = fz
aX:
	if I == 0 {
		e = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	cv = 0
	cw = Fn899(m, H, s+8, 2, cv)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto L
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	if cy != 0 {
		goto L
	}
	Fn2323(m, I)
	a = m.M
L:
	if cw == 0 {
		e = cv
		goto c
	}
	J = cw
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(J+4)))
	fD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cz != fD {
		goto aY
	}
	e = J
	goto c
aU:
	cq = l0 + 16
	aq = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = G
	if aq == 0 {
		H = G
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		H = G
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		H = G
		goto g
	}
	Fn2323(m, aq)
	a = m.M
	H = G
	goto g
K:
	fA = Fn517(m, l2)
	a = m.M
	if fA == 0 {
		e = ad
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if fB == 19575216 {
		e = ad
		goto c
	}
	Fn4479(m)
	a = m.M
	fC = Fn804(m, l2)
	a = m.M
	I = fC
	goto aX
aY:
	fE = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	aX = 0
	fF = *(*int32)(unsafe.Add(a, _consts[66]))
	fG = Fn4454(m, fF, 16826765, s)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		e = aX
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		e = aX
		goto c
	}
	Fn2323(m, J)
	a = m.M
	e = aX
	goto c
aV:
	aY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cC + 1
aZ:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto M
	}
	Fn2323(m, e)
	a = m.M
M:
	d = aY
	K = 1
	L = 0
	goto e
s:
	ha = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ha != 0 {
		goto a0
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto N
	}
	Fn2323(m, c)
	a = m.M
N:
	bB = o
a1:
	if l5 == 0 {
		i = bB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	e2 = 16866112
	bC = 0
	ho = m.G0
	p = ho - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e2
	aL = Fn5126(m, e2, bC)
	a = m.M
	if aL < bC {
		aM = bC
		goto t
	}
	if aL != 0 {
		goto a2
	}
	aM = 19619644
t:
	m.G0 = p + 16
	i = aM
	goto a
F:
	Fn2323(m, d)
	a = m.M
	i = eR
	goto a
au:
	cR = 0
	cS = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	if av == cS {
		goto a3
	}
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97]))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98]))) = fQ + -1
	Fn2386(m, av)
	a = m.M
	y = av
a4:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+3836)))
	cW = cV + 4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a3 = y + -8
	*(*int32)(unsafe.Add(a, uint32(cX))) = a3
	cY = y + -4
	fR = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX | fR&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(y+8))) = cR
	cZ = cU + 3824
	fS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fS + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	c = y
a5:
	if c != 0 {
		goto a6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto O
	}
	Fn2323(m, d)
	a = m.M
O:
	c2 = b + 96
	fT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fT == 0 {
		goto a7
	}
	Fn519(m, c2)
	a = m.M
a7:
	aw = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aw == 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c3 {
		goto u
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c4
	if c4 != 0 {
		goto u
	}
	Fn2323(m, aw)
	a = m.M
u:
	c5 = b + 180
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == 0 {
		goto a8
	}
	Fn2582(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
a8:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	c7 = b + 176
	fU = *(*int32)(unsafe.Add(a, uint32(c7)))
	Fn2582(m, fU)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4
	c8 = b + 196
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a4
	if c9 == a4 {
		goto a9
	}
	a5 = c9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	Fn2582(m, a5)
	a = m.M
	if da != 0 {
		a5 = da
		goto ba
	}
a9:
	db = b + 200
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dd
	if dc == dd {
		goto bb
	}
	a6 = dc
bc:
	de = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	Fn2582(m, a6)
	a = m.M
	if de != 0 {
		a6 = de
		goto bc
	}
bb:
	i = 0
	goto a
at:
	cI = b + 96
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b+168))) = -1
	ar = Fn8271(m, l3, w+12, w+8, w+4, cI)
	a = m.M
	if ar == cJ {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cL == 0 {
		goto bd
	}
	if cK == 0 {
		fK = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, fK, 16798079)
		a = m.M
		goto p
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = cL
	*(*int64)(unsafe.Add(a, uint32(b+156))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b+152))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ar
	fM = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = int32(uint32(fM)>>7) & 1
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cF < as {
		goto bf
	}
	a0 = as
bg:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ar + aZ*a0
	if N < as {
		goto bh
	}
	a1 = as
bi:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ar + aZ*a1
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+140))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+92))) = l3
	a2 = l3
	goto E
bd:
	if cK < 1 {
		goto be
	}
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fL, 16798130)
	a = m.M
	goto p
bf:
	a0 = cF
	goto bg
bh:
	a1 = N
	goto bi
a6:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if l4 < ax {
		h = ax
		bi = ax
		goto v
	}
	df = 0
	f = df
	a7 = df
P:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dh == dg {
		goto bk
	}
	Fn2582(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	di = Fn8296(m, b+76, l1+44)
	a = m.M
	dj = 0
	fW = *(*int32)(unsafe.Add(a, _consts[5]))
	dk = *(*int32)(unsafe.Add(a, uint32(fW+88)))
	if dk == dj {
		dl = dj
		goto bl
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	dl = fX
bl:
	if dl != 0 {
		goto b
	}
	if 0 < di {
		goto bm
	}
	switch di + 10 {
	case 0:
		goto b
	case 1:
		goto bn
	default:
	case 7:
		goto bo
	case 10:
		h = f
		bi = a7
		goto v
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4467(m, f0, 16896914)
	a = m.M
b:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		goto Q
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	if eB != 0 {
		goto Q
	}
	Fn2323(m, c)
	a = m.M
Q:
	eC = b + 96
	g8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if g8 == 0 {
		goto bp
	}
	Fn519(m, eC)
	a = m.M
bp:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aJ == 0 {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto w
	}
	Fn2323(m, aJ)
	a = m.M
w:
	eF = b + 180
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if eG == 0 {
		goto bq
	}
	Fn2582(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
bq:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	eH = b + 176
	g9 = *(*int32)(unsafe.Add(a, uint32(eH)))
	Fn2582(m, g9)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(eH))) = bv
	eI = b + 196
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bv
	if eJ == bv {
		goto br
	}
	bw = eJ
bs:
	eK = *(*int32)(unsafe.Add(a, uint32(bw+20)))
	Fn2582(m, bw)
	a = m.M
	if eK != 0 {
		bw = eK
		goto bs
	}
br:
	eL = b + 200
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN
	if eM == eN {
		goto bt
	}
	bx = eM
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	Fn2582(m, bx)
	a = m.M
	if eO != 0 {
		bx = eO
		goto bu
	}
bt:
	by = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		i = by
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		i = by
		goto a
	}
	eR = by
	goto F
bv:
	c = cS
	goto a5
a3:
	cT = Fn4588(m, 19608672)
	a = m.M
	if cT == 0 {
		goto bv
	}
	y = cT
	goto a4
bo:
	g7 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4467(m, g7, 16931502)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B <= h {
		goto bw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gy == 0 {
		goto bx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h != 0 {
		goto x
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gA != 19575216 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if B != gB {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dO {
		r = l3
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dO + 1
	r = l3
R:
	if r == 0 {
		goto S
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+84)))
	if gQ&33554432 == 0 {
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d3 + 1
by:
	gR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d4 = c + 8
	bm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gR <= bm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
	gS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gS+bm<<2))) = r
	bn = 0
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d6
	if d6 != 0 {
		goto U
	}
	Fn2323(m, r)
	a = m.M
U:
	if bn < 0 {
		goto b
	}
bw:
	d7 = b + 96
	gU = *(*int32)(unsafe.Add(a, uint32(d7)))
	if gU == 0 {
		goto bA
	}
	Fn519(m, d7)
	a = m.M
bA:
	aG = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aG == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto y
	}
	Fn2323(m, aG)
	a = m.M
y:
	ea = b + 180
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb == 0 {
		goto bB
	}
	Fn2582(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
bB:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	ec = b + 176
	gV = *(*int32)(unsafe.Add(a, uint32(ec)))
	Fn2582(m, gV)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo
	ed = b + 196
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bo
	if ee == bo {
		goto bC
	}
	bp = ee
bD:
	ef = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	Fn2582(m, bp)
	a = m.M
	if ef != 0 {
		bp = ef
		goto bD
	}
bC:
	eg = b + 200
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei
	if eh == ei {
		goto bE
	}
	bq = eh
bF:
	ej = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	Fn2582(m, bq)
	a = m.M
	if ej != 0 {
		bq = ej
		goto bF
	}
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto V
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto V
	}
	Fn2323(m, d)
	a = m.M
V:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gW == 0 {
		goto bG
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gY = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gY != 19575216 {
		goto W
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if gZ != 0 {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < em {
		o = l3
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = em + 1
	o = l3
	goto s
bH:
	h = a9
	bi = ag
	goto v
bm:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a9 = base.I32_div_s(f1-a8, dm)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = base.I32_div_s(f2-a8, dm)
	if z <= f {
		goto bI
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f3 == 0 {
		goto bJ
	}
	if f != 0 {
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if f4 != 19575216 {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if z != f5 {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dn {
		q = l3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dn + 1
	q = l3
X:
	if q == 0 {
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+84)))
	if gk&33554432 == 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dC + 1
bK:
	gl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dD = c + 8
	bd = *(*int32)(unsafe.Add(a, uint32(dD)))
	if gl <= bd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = bd + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gm+bd<<2))) = q
	be = 0
Z:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aa
	}
	Fn2323(m, q)
	a = m.M
aa:
	if be < 0 {
		goto b
	}
bI:
	if K != 0 {
		goto bM
	}
	R = Fn8292(m, l0, l1, b+76, 1)
	a = m.M
	if R == 0 {
		goto b
	}
	if L == 0 {
		goto bN
	}
	gp = Fn8318(m, d, R)
	a = m.M
	bf = gp
bO:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ab
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ab
	}
	Fn2323(m, R)
	a = m.M
ab:
	if bf != 0 {
		n = bf
		goto A
	}
	goto b
bn:
	fY = *(*int32)(unsafe.Add(a, _consts[5]))
	fZ = Fn1228(m, fY)
	a = m.M
	goto b
ac:
	if bc == 0 {
		goto b
	}
	q = bc
	goto X
bJ:
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if f != 0 {
		goto ad
	}
	if z < az {
		goto ad
	}
	gc = Fn3457(m, l3)
	a = m.M
	Q = gc
h:
	bc = Q
	goto ac
z:
	ay = a8 + f
	t = z - f
	if -1 < t {
		goto bP
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, f7, 16883995)
	a = m.M
	O = f6
i:
	bc = O
	goto ac
bP:
	if ay == 0 {
		goto bQ
	}
	if t == 1 {
		f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
		O = f8*24 + 19690980
		goto i
	}
bQ:
	if t == 0 {
		O = 19690960
		goto i
	}
	if !(uint32(t) < 2147483631) {
		f9 = 0
		ga = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, ga, 16905618)
		a = m.M
		O = f9
		goto i
	}
	A = Fn2589(m, t+17)
	a = m.M
	if A == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 19575216
	do = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = do + 1
bS:
	Fn2386(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = t
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(A+t+16))) = uint8(gb)
	ae = A
bT:
	if ay == 0 {
		ba = ae
		goto B
	}
	if t == 0 {
		ba = ae
		goto B
	}
	base.MemoryCopy(m, ae+16, ay, t)
	O = ae
	goto i
B:
	O = ba
	goto i
bR:
	dp = Fn4493(m)
	a = m.M
	if dp != 0 {
		ae = dp
		goto bT
	}
	ba = 0
	goto B
ad:
	if f < 0 {
		goto bU
	}
	if z < az {
		goto bV
	}
	bb = az
bW:
	if -1 < bb {
		goto bX
	}
bU:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4467(m, ge, 16906276)
	a = m.M
	Q = gd
	goto h
bX:
	dq = 19697544
	if z < f {
		aB = dq
		goto n
	}
	if az <= f {
		aB = dq
		goto n
	}
	af = bb - f
	aA = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aA&64 == 0 {
		goto bY
	}
	if aA&32 == 0 {
		goto bZ
	}
	dr = l3 + 20
b0:
	ds = dr + f
	if af != 1 {
		goto b1
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	du = dt & 255
	if dt < 0 {
		goto b2
	}
	dv = du*24 + 19724404
b3:
	Q = dv
	goto h
bV:
	bb = z
	goto bW
n:
	Q = aB
	goto h
bY:
	dz = l3 + 28
	dA = int32(uint32(aA)>>2) & 7
	if aA&32 != 0 {
		dB = dz
		goto b4
	}
	gh = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = gh
b4:
	gi = Fn3316(m, dA, dB+dA*f, af)
	a = m.M
	aB = gi
	goto n
bZ:
	gf = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	dr = gf
	goto b0
b1:
	P = Fn3297(m, af, 127)
	a = m.M
	if P != 0 {
		goto b5
	}
	Q = 0
	goto h
b2:
	dv = du<<5 + 19723380
	goto b3
b5:
	dw = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if dw&32 == 0 {
		goto b6
	}
	if dw&64 != 0 {
		goto b7
	}
	dx = 28
b8:
	dy = P + dx
b9:
	if af == 0 {
		aB = P
		goto n
	}
	base.MemoryCopy(m, dy, ds, af)
	Q = P
	goto h
b6:
	gg = *(*int32)(unsafe.Add(a, uint32(P+28)))
	dy = gg
	goto b9
b7:
	dx = 20
	goto b8
Y:
	Fn4503(m, 16937432, 569)
	a = m.M
	be = -1
	goto Z
bL:
	gn = Fn1700(m, c, q)
	a = m.M
	be = gn
	goto Z
A:
	if n == 19619644 {
		goto ca
	}
	if n == 0 {
		goto ae
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+84)))
	if gs&33554432 == 0 {
		goto ae
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ + 1
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dK = c + 8
	bg = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gt <= bg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = bg + 1
	gu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gu+bg<<2))) = n
	bh = 0
af:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto ag
	}
	Fn2323(m, n)
	a = m.M
ag:
	if bh < 0 {
		goto b
	}
ca:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dN
	gx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = gx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = base.B2i32(dN == gw)
	if l4 == 0 {
		f = a9
		a7 = ag
		goto P
	}
	if ag < l4 {
		f = a9
		a7 = ag
		goto P
	}
	goto bH
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		n = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
	n = d
	goto A
bN:
	gq = Fn903(m, d, R)
	a = m.M
	bf = gq
	goto bO
ae:
	Fn4503(m, 16937432, 569)
	a = m.M
	bh = -1
	goto af
cc:
	gv = Fn1700(m, c, n)
	a = m.M
	bh = gv
	goto af
ah:
	if bl == 0 {
		goto b
	}
	r = bl
	goto R
bx:
	aD = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if h != 0 {
		goto ai
	}
	if B < aD {
		goto ai
	}
	gI = Fn3457(m, l3)
	a = m.M
	U = gI
j:
	bl = U
	goto ah
x:
	aC = gz + h
	u = B - h
	if -1 < u {
		goto cd
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gD, 16883995)
	a = m.M
	S = gC
k:
	bl = S
	goto ah
cd:
	if aC == 0 {
		goto ce
	}
	if u == 1 {
		gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		S = gE*24 + 19690980
		goto k
	}
ce:
	if u == 0 {
		S = 19690960
		goto k
	}
	if !(uint32(u) < 2147483631) {
		gF = 0
		gG = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, gG, 16905618)
		a = m.M
		S = gF
		goto k
	}
	C = Fn2589(m, u+17)
	a = m.M
	if C == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19575216
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < dP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = dP + 1
cg:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(C+8))) = u
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(C+u+16))) = uint8(gH)
	ah = C
ch:
	if aC == 0 {
		bj = ah
		goto C
	}
	if u == 0 {
		bj = ah
		goto C
	}
	base.MemoryCopy(m, ah+16, aC, u)
	S = ah
	goto k
C:
	S = bj
	goto k
cf:
	dQ = Fn4493(m)
	a = m.M
	if dQ != 0 {
		ah = dQ
		goto ch
	}
	bj = 0
	goto C
ai:
	if h < 0 {
		goto ci
	}
	if B < aD {
		goto cj
	}
	bk = aD
ck:
	if -1 < bk {
		goto cl
	}
ci:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4467(m, gK, 16906276)
	a = m.M
	U = gJ
	goto j
cl:
	dR = 19697544
	if B < h {
		aF = dR
		goto o
	}
	if aD <= h {
		aF = dR
		goto o
	}
	ai = bk - h
	aE = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aE&64 == 0 {
		goto cm
	}
	if aE&32 == 0 {
		goto cn
	}
	dS = l3 + 20
co:
	dT = dS + h
	if ai != 1 {
		goto cp
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	dV = dU & 255
	if dU < 0 {
		goto cq
	}
	dW = dV*24 + 19724404
cr:
	U = dW
	goto j
cj:
	bk = B
	goto ck
o:
	U = aF
	goto j
cm:
	d0 = l3 + 28
	d1 = int32(uint32(aE)>>2) & 7
	if aE&32 != 0 {
		d2 = d0
		goto cs
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = gN
cs:
	gO = Fn3316(m, d1, d2+d1*h, ai)
	a = m.M
	aF = gO
	goto o
cn:
	gL = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	dS = gL
	goto co
cp:
	T = Fn3297(m, ai, 127)
	a = m.M
	if T != 0 {
		goto ct
	}
	U = 0
	goto j
cq:
	dW = dV<<5 + 19723380
	goto cr
ct:
	dX = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if dX&32 == 0 {
		goto cu
	}
	if dX&64 != 0 {
		goto cv
	}
	dY = 28
cw:
	dZ = T + dY
cx:
	if ai == 0 {
		aF = T
		goto o
	}
	base.MemoryCopy(m, dZ, dT, ai)
	U = T
	goto j
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(T+28)))
	dZ = gM
	goto cx
cv:
	dY = 20
	goto cw
S:
	Fn4503(m, 16937432, 569)
	a = m.M
	bn = -1
	goto T
bz:
	gT = Fn1700(m, c, r)
	a = m.M
	bn = gT
	goto T
aj:
	if bt != 0 {
		o = bt
		goto s
	}
	bu = 0
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		i = bu
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		i = bu
		goto a
	}
	Fn2323(m, c)
	a = m.M
	i = bu
	goto a
bG:
	D = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if D < aH {
		goto cy
	}
	g0 = Fn3457(m, l3)
	a = m.M
	W = g0
l:
	bt = W
	goto aj
W:
	if gX != 0 {
	}
	bt = 19690960
	goto aj
cy:
	if D < aH {
		goto cz
	}
	br = aH
cA:
	if !(-1 < br) {
		g1 = 0
		g2 = *(*int32)(unsafe.Add(a, _consts[158]))
		Fn4467(m, g2, 16906276)
		a = m.M
		W = g1
		goto l
	}
	if aH <= D {
		bs = 19697544
		goto D
	}
	aj = br - D
	aI = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aI&64 == 0 {
		goto cB
	}
	if aI&32 == 0 {
		goto cC
	}
	en = l3 + 20
cD:
	eo = en + D
	if aj != 1 {
		goto cE
	}
	ep = int32(*(*int8)(unsafe.Add(a, uint32(eo))))
	eq = ep & 255
	if ep < 0 {
		goto cF
	}
	er = eq*24 + 19724404
cG:
	W = er
	goto l
cz:
	br = D
	goto cA
D:
	W = bs
	goto l
cB:
	ev = l3 + 28
	ew = int32(uint32(aI)>>2) & 7
	if aI&32 != 0 {
		ex = ev
		goto cH
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = g5
cH:
	g6 = Fn3316(m, ew, ex+ew*D, aj)
	a = m.M
	bs = g6
	goto D
cC:
	g3 = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	en = g3
	goto cD
cE:
	V = Fn3297(m, aj, 127)
	a = m.M
	if V != 0 {
		goto cI
	}
	W = 0
	goto l
cF:
	er = eq<<5 + 19723380
	goto cG
cI:
	es = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if es&32 == 0 {
		goto cJ
	}
	if es&64 != 0 {
		goto cK
	}
	et = 28
cL:
	eu = V + et
cM:
	if aj == 0 {
		bs = V
		goto D
	}
	base.MemoryCopy(m, eu, eo, aj)
	W = V
	goto l
cJ:
	g4 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	eu = g4
	goto cM
cK:
	et = 20
	goto cL
a0:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hb == 0 {
		goto cN
	}
	hc = m.G0
	aK = hc - 16
	m.G0 = aK
	if o != 0 {
		goto cO
	}
	Fn4503(m, 16937540, 1998)
	a = m.M
	bz = 0
ak:
	m.G0 = aK + 16
	bA = bz
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto al
	}
	Fn2323(m, o)
	a = m.M
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto am
	}
	Fn2323(m, c)
	a = m.M
am:
	if bA != 0 {
		bB = bA
		goto a1
	}
	i = 0
	goto a
cN:
	x = Fn594(m, c, 16903895)
	a = m.M
	if x != 0 {
		goto cQ
	}
	eX = 0
cR:
	bA = eX
	goto cP
cO:
	hd = *(*int32)(unsafe.Add(a, uint32(o+4)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+87))))
	if he&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(aK))) = o
		hf = 0
		hg = *(*int32)(unsafe.Add(a, _consts[1]))
		hh = Fn4454(m, hg, 16954401, aK)
		a = m.M
		bz = hf
		goto ak
	}
	hi = Fn802(m, o, c)
	a = m.M
	bz = hi
	goto ak
cQ:
	hj = *(*int32)(unsafe.Add(a, uint32(x+4)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+87))))
	if hk&2 == 0 {
		goto cS
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x+12)))
	eU = hl
cT:
	hm = *(*int32)(unsafe.Add(a, uint32(x+8)))
	hn = Fn3437(m, o, eU, hm)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto an
	}
	Fn2323(m, x)
	a = m.M
an:
	eX = hn
	goto cR
cS:
	eU = x + 16
	goto cT
a2:
	hp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hp
	if aL == 1 {
		hq = Fn5127(m, p+8, p+4)
		a = m.M
		aM = hq
		goto t
	}
	hr = Fn5128(m, p+8, p+4, 0, aL)
	a = m.M
	aM = hr
	goto t
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cf, k, cg, b, o, ad, ae, af, ch, ci, cj, ag, ck, cl, ah int32
	var c, ai, cm, w, s, N, aj, cn, t, ak, al, am, co, cp, cq, an int32
	var ao, B, ap, aq, cr, cs, ct, cu, F, q, G, ar, as, O, at, au int32
	var av, aw, r, ax, ay, x, d, az, cv, cw, P, cx, aA, aB, aC, aD int32
	var aE, cy, l, aF, aG, aH, cz, cA, aI, cB, cC, cD, cE, cF, aJ, aK int32
	var aL, aM, Q, aN, cG, aO, cH, cI, R, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, cJ, p, aY, cK, cL, aZ, cM, S, cN, cO, a0, n, C, H int32
	var a1, a2, g, cP, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cQ, bd int32
	var cR, be, bf, T, bg, bh, bi, cS, cT, bj, cU, cV, cW, cX, cY, bk int32
	var bl, bm, bn, U, bo, cZ, bp, c0, c1, V, bq, br, bs, bt, bu, bv int32
	var bw, c2, c3, c4, bx, h, e, f, by, bz, bA, bB, bC, bD, bE, bF int32
	var y, W, c5, i, c6, bG, bH, bI, I, bJ, c7, J, bK, bL, c8, c9 int32
	var da, db, dc, bM, X, bN, bO, dd, bP, de, df, D, Y, Z, bQ, u int32
	var dg, E, aa, dh, di, dj, dk, ab, dl, bR, bS, z, dm, bT, bU, dn int32
	var bV, do, bW, bX, dp, bY, bZ, b0, b1, dq, v, A, dr, b2, b3, ds int32
	var K, b4, dt, du, ac, b5, b6, b7, dv, b8, dw, b9, ca, cb, dx, dy int32
	var cc, cd, ce, j int32
	var dz int64
	_ = dp
	L = 0
	cf = m.G0
	k = cf - 16
	m.G0 = k
	cg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2682(m, L)
	a = m.M
	if b == L {
		j = L
		goto b
	}
	o = Fn2349(m, l1, 19700032)
	a = m.M
	if o == 0 {
		goto r
	}
	if o != 0 {
		goto S
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if af == ad {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if ch != 0 {
		ah = ad
		goto s
	}
T:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, ae, cj, 16896653)
	a = m.M
	c = ci
t:
	if c == 0 {
		goto r
	}
	ai = c + 8
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cm < 1 {
		goto u
	}
	w = 0
	s = 1
	N = w
	aj = w
U:
	cn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = *(*int32)(unsafe.Add(a, uint32(cn+N)))
	if t != 0 {
		goto V
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if am == ak {
		goto W
	}
	co = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if co != 0 {
		x = ak
		goto d
	}
W:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, al, cq, 16896653)
	a = m.M
	d = cp
i:
	if d == 0 {
		h = s
		e = c
		f = w
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&2 != 0 {
		goto X
	}
	if az != 2 {
		goto v
	}
	aD = d + 20
	aE = d + 16
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Z:
	aG = Fn2357(m, cy)
	a = m.M
	if aG < 0 {
		goto aa
	}
	if aG == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aH == 19634640 {
		goto ab
	}
	cz = Fn2866(m, aH, 19634640)
	a = m.M
	if cz == 0 {
		goto ac
	}
ab:
	cA = Fn2691(m, b, l)
	a = m.M
	R = cA
x:
	if -1 < R {
		goto w
	}
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto y
	}
	Fn2323(m, d)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		h = s
		e = c
		f = w
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		h = s
		e = c
		f = w
		goto a
	}
	Fn2323(m, l)
	a = m.M
	h = s
	e = c
	f = w
a:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		goto z
	}
	Fn2323(m, b)
	a = m.M
z:
	if o == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto j
	}
	Fn2323(m, o)
	a = m.M
j:
	if e == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	if h == 0 {
		goto ad
	}
	j = 0
b:
	m.G0 = k + 16
	return j
r:
	bx = 0
	h = 1
	e = bx
	f = bx
	goto a
s:
	c = ah
	goto t
S:
	ag = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ag == 19611248 {
		goto ae
	}
	if ag != 19614240 {
		goto af
	}
ae:
	ck = Fn1995(m, o)
	a = m.M
	c = ck
	goto t
af:
	cl = Fn610(m, o, 19714744)
	a = m.M
	ah = cl
	goto s
u:
	p = Fn2349(m, l1, 19699260)
	a = m.M
	if p != 0 {
		goto ag
	}
	h = 1
	e = c
	f = 0
	goto a
d:
	d = x
	goto i
V:
	an = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if an == 19608672 {
		goto ah
	}
	if an != 19637168 {
		goto ai
	}
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		x = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	d = t
	goto i
ai:
	B = Fn591(m, t)
	a = m.M
	if B != 0 {
		goto aj
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = Fn4473(m, aq, cr)
	a = m.M
	if cs == ap {
		x = ap
		goto d
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, aq, cu, 16903703)
	a = m.M
	d = ct
	goto i
aj:
	F = 0
	q = Fn1692(m, F)
	a = m.M
	if q == F {
		r = F
		goto f
	}
	G = Fn1709(m, q, B)
	a = m.M
	if G != 0 {
		goto ak
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		r = F
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	O = 0
	if as == O {
		av = O
		aw = q
		goto A
	}
	r = O
f:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ax {
		x = r
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	if ay != 0 {
		x = r
		goto d
	}
	Fn2323(m, B)
	a = m.M
	x = r
	goto d
A:
	Fn2323(m, aw)
	a = m.M
	r = av
	goto f
ak:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(at <= 1073741823) {
		r = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	if au != 0 {
		r = q
		goto f
	}
	av = q
	aw = G
	goto A
al:
	aC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aD = aC + 4
	aE = aC
	goto Y
v:
	P = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cx, 16982802)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		h = s
		e = c
		f = P
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		h = s
		e = c
		f = P
		goto a
	}
	Fn2323(m, d)
	a = m.M
	h = s
	e = c
	f = P
	goto a
X:
	if az == 2 {
		goto al
	}
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto B
	}
	Fn2323(m, l)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	aX = aj + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aX < cJ {
		N = N + 4
		aj = aX
		goto U
	}
	goto u
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aI == 19635216 {
		goto am
	}
	cB = Fn2866(m, aI, 19635216)
	a = m.M
	if cB == 0 {
		goto D
	}
am:
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if cC != 1 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cD != 19635216 {
		goto m
	}
	cE = Fn4594(m, b)
	a = m.M
	if cE != 0 {
		goto m
	}
	cF = Fn4594(m, l)
	a = m.M
	if cF == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = b + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q
	aN = b + -4
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | cG&3
	aO = aJ + 3824
	cH = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
m:
	cI = Fn2691(m, b, l)
	a = m.M
	R = cI
	goto x
D:
	Fn4503(m, 16937459, 3121)
	a = m.M
	R = -1
	goto x
ag:
	aY = 4
	cK = *(*int32)(unsafe.Add(a, uint32(p+aY)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if cL&aY == 0 {
		goto an
	}
	aZ = p + 8
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cM < 1 {
		goto E
	}
	S = 0
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(p+16+S<<2)))
	cO = Fn2340(m, cN, 19698788, k+12)
	a = m.M
	if cO < 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a0 == 0 {
		goto F
	}
	n = Fn591(m, a0)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	H = *(*int32)(unsafe.Add(a, uint32(C)))
	if n != 0 {
		goto ap
	}
	if 1073741823 < H {
		goto n
	}
	a1 = H + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto n
	}
	Fn2323(m, C)
	a = m.M
n:
	h = 1
	e = c
	f = p
	goto a
g:
	h = 1
	e = c
	f = p
	goto a
an:
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, c4, 16900122)
	a = m.M
	h = 1
	e = c
	f = p
	goto a
E:
	c3 = Fn2355(m, l1, 19698788, b)
	a = m.M
	h = int32(uint32(c3) >> 31)
	e = c
	f = p
	goto a
F:
	bw = S + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bw < c2 {
		S = bw
		goto ao
	}
	goto E
ap:
	if 1073741823 < H {
		goto c
	}
	a2 = H + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto c
	}
	Fn2323(m, C)
	a = m.M
c:
	g = Fn592(m, n)
	a = m.M
	if g == 0 {
		goto aq
	}
	cP = Fn2340(m, l1, g, k+8)
	a = m.M
	if -1 < cP {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto G
	}
	Fn2323(m, g)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 == 0 {
		goto H
	}
	goto g
I:
	Fn2323(m, g)
	a = m.M
	goto c
J:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto c
	}
	goto I
H:
	Fn2323(m, n)
	a = m.M
	h = 1
	e = c
	f = p
	goto a
as:
	bf = Fn2357(m, a7)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bh
	if bh != 0 {
		goto K
	}
	Fn2323(m, T)
	a = m.M
K:
	if bf < 0 {
		goto at
	}
	if bf == 0 {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bi == 19634640 {
		goto au
	}
	cS = Fn2866(m, bi, 19634640)
	a = m.M
	if cS == 0 {
		goto av
	}
au:
	cT = Fn2691(m, b, g)
	a = m.M
	V = cT
L:
	if -1 < V {
		goto J
	}
at:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto M
	}
	Fn2323(m, g)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto g
	}
	goto H
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto N
	}
	Fn2323(m, n)
	a = m.M
N:
	bc = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = *(*int32)(unsafe.Add(a, uint32(cQ+88)))
	if bd == bc {
		be = bc
		goto aw
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = cR
aw:
	if be != 0 {
		goto g
	}
	goto F
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a7 != 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto c
	}
	goto I
av:
	bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bj == 19635216 {
		goto ax
	}
	cU = Fn2866(m, bj, 19635216)
	a = m.M
	if cU == 0 {
		goto O
	}
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if cV != 1 {
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cW != 19635216 {
		goto o
	}
	cX = Fn4594(m, b)
	a = m.M
	if cX != 0 {
		goto o
	}
	cY = Fn4594(m, g)
	a = m.M
	if cY == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+3836)))
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = b + -8
	*(*int32)(unsafe.Add(a, uint32(bn))) = U
	bo = b + -4
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn | cZ&3
	bp = bk + 3824
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm))) = U
o:
	c1 = Fn2691(m, b, g)
	a = m.M
	V = c1
	goto L
O:
	Fn4503(m, 16937459, 3121)
	a = m.M
	V = -1
	goto L
ad:
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(cg)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W+152)))
	i = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, W, y)
	a = m.M
	if i == y {
		j = y
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(W+448)))
	bG = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	if bG != 0 {
		goto ay
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		j = y
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		j = y
		goto b
	}
	Fn2323(m, i)
	a = m.M
	j = y
	goto b
ay:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i+16))) = I
	bJ = 8
	*(*int64)(unsafe.Add(a, uint32(i+bJ))) = 0
	dz = *(*int64)(unsafe.Add(a, uint32(bG+bJ)))
	*(*int64)(unsafe.Add(a, uint32(i+24))) = dz
	c7 = Fn2355(m, l1, 19704332, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < c7 {
		goto az
	}
	if 1073741823 < J {
		j = I
		goto b
	}
	bK = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		j = I
		goto b
	}
	Fn2323(m, i)
	a = m.M
	j = I
	goto b
az:
	if 1073741823 < J {
		goto P
	}
	bL = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto P
	}
	Fn2323(m, i)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+84)))
	if -1 < c9 {
		goto h
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if da&2 == 0 {
		goto aA
	}
	db = *(*int32)(unsafe.Add(a, _consts[7]))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	bM = dc + -1
	X = db + bM*28
	bN = X + 91548
	if 10 < uint32(bM) {
		goto aB
	}
	bO = X + 97240
aC:
	dd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[131])))
	if dd == l1 {
		goto aD
	}
	bP = bO
aE:
	de = *(*int32)(unsafe.Add(a, uint32(bP+16)))
	D = de
aF:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Y
	Z = 19698724
	bQ = 4
	u = k + bQ
	dg = m.G0
	E = dg - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, uint32(D+bQ)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if dh&32 != 0 {
		goto aG
	}
	if u == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
aH:
	if aa == 19614240 {
		goto aI
	}
	di = Fn2866(m, aa, 19614240)
	a = m.M
	if di == 0 {
		goto aJ
	}
aI:
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dj, 16855102)
	a = m.M
	v = -1
e:
	m.G0 = E + 16
	if v < 0 {
		j = Y
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dr == 19610276 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto h
	}
	Fn2323(m, A)
	a = m.M
h:
	j = 19619644
	goto b
aA:
	df = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	D = df
	goto aF
aB:
	bO = bN
	goto aC
aD:
	bP = bN
	goto aE
aG:
	dk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dk != 0 {
		goto aL
	}
	ab = 0
	if u == ab {
		v = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = ab
	goto e
aJ:
	Fn4503(m, 16937485, 3288)
	a = m.M
	v = -1
	goto e
aL:
	dl = *(*int32)(unsafe.Add(a, _consts[167]))
	if dl != 19646544 {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, _consts[168]))
	if bR != -1 {
		b1 = bR
		goto Q
	}
aM:
	bS = Fn2347(m, Z)
	a = m.M
	if bS != -1 {
		b1 = bS
		goto Q
	}
	z = Fn4477(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if dm == bT {
		goto aN
	}
	Fn4456(m, z)
	a = m.M
p:
	b0 = -1
	if u == 0 {
		v = b0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = b0
	goto e
Q:
	dq = Fn1978(m, D, Z, b1, u)
	a = m.M
	v = dq
	goto e
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bU != 19614240 {
		goto aO
	}
	bW = 17017318
	bX = bT
aP:
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	dp = Fn4454(m, bX, bW, E)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto p
	}
	Fn2323(m, z)
	a = m.M
	goto p
aO:
	dn = Fn2866(m, bU, 19614240)
	a = m.M
	if dn != 0 {
		goto aQ
	}
	bV = 17017359
aR:
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV
	bX = do
	goto aP
aQ:
	bV = 17017318
	goto aR
aK:
	ds = m.G0
	K = ds - 16
	m.G0 = K
	b4 = Fn1789(m, A, K+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dt == 0 {
		goto aS
	}
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, du, 16876685)
	a = m.M
aS:
	m.G0 = K + 16
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto R
	}
	Fn2323(m, ac)
	a = m.M
R:
	if b4 != -1 {
		goto aT
	}
	b7 = 0
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if b8 == b7 {
		b9 = b7
		goto aU
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	b9 = dw
aU:
	if b9 == 0 {
		goto q
	}
	j = Y
	goto b
aV:
	cc = l1 + 84
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd&-1 | cb
	if ce == cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
aW:
	goto h
q:
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dy, 16968026)
	a = m.M
	j = dx
	goto b
aT:
	ca = 96
	cb = b4 & ca
	if cb != ca {
		goto aV
	}
	goto q
	goto q
}
func Fn8718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b9, ca, cb, Q, ai, R, aj, cc, cd, ce, ak, al, E, cf, S int32
	var am, cg, an, ch, ao, ci, cj, F, ap, aq, ar, T, ck, as, cl, j int32
	var b, at, au, av, cm, cn, aw, co, cp, ax, ay, cq, cr, cs, ct, az int32
	var aA, aB, f, cu, cv, cw, cx, cy, cz, aC, cA, cB, cC, aD, cD, aE int32
	var U, cE, aF, cF, k, c, aG, aH, aI, cG, cH, aJ, cI, cJ, aK, aL int32
	var cK, cL, cM, cN, aM, aN, aO, g, cO, cP, cQ, cR, cS, cT, aP, cU int32
	var cV, cW, aQ, G, V, cX, cY, H, aR, cZ, c0, c1, c2, c3, c4, aS int32
	var aT, I, aU, c5, c6, aV, W, c7, aW, X, c8, aX, aY, aZ, J, a0 int32
	var a1, o, a2, c9, da, db, dc, K, p, a3, u, v, L, a4, dd, de int32
	var df, dg, dh, di, B, q, a5, a6, dj, r, dk, a7, a8, dl, dm, a9 int32
	var ba, dn, do, bb, bc, dp, dq, bd, be, dr, ds, bf, bg, dt, du, bh int32
	var bi, dv, dw, bj, bk, dx, dy, s, bl, C, dz, dA, t, x, y, bm int32
	var bn, N, z, dB, dC, dD, bo, A, dE, D, Y, bp, O, dF, dG, bq int32
	var dH, br, Z, bs, dI, dJ, bt, dK, bu, dL, bv, dM, dN, aa, bw, dO int32
	var bx, dP, ab, dQ, ac, dR, by, dS, dT, dU, w, ad, dV, dW, bz, dX int32
	var dY, dZ, d0, d1, d2, bA, bB, d3, ae, bC, bD, bE, af, d4, bF, d5 int32
	var l, d, bG, bH, bI, d6, d7, bJ, d8, d9, bK, bL, ea, eb, ec, ed int32
	var bM, bN, bO, h, ee, ef, eg, eh, ei, ej, bP, ek, el, em, en, eo int32
	var ep, bQ, bR, P, eq, bS, bT, er, bU, es, bV, et, eu, ev, ew, bW int32
	var ag, ex, bX, ey, ez, n, e, bY, bZ, b0, eA, eB, b1, eC, eD, b2 int32
	var b3, eE, eF, eG, eH, b4, b5, b6, i, eI, eJ, eK, eL, eM, eN, b7 int32
	var eO, eP, eQ, eR, eS, b8, eT, eU int32
	ah = l0 + 148
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(b9) < 262 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aQ = ca
	G = cb
n:
	V = 2
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aR = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+H+V))))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aS = int32(int64(c0<<(uint(c1)%32))^int64(c3)) & c4
	aT = cZ + aS<<(uint(aR)%32)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(cX+cY&H<<(uint(aR)%32)))) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aS
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(H)
	if I == 0 {
		D = G
		Y = V
		goto f
	}
	aU = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(c5) <= uint32(G) {
		A = aU
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c6+-262) < uint32(H-I) {
		A = aU
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(W) < uint32(c7) {
		goto o
	}
	aW = int32(uint32(aV) >> 2)
p:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = X - c8 + 262
	if uint32(X) < uint32(aX) {
		goto q
	}
	aY = aX
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aZ) < uint32(J) {
		goto s
	}
	a0 = J
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = a1 + X
	a2 = o + W
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a2+-1))))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = I
	p = W
	a3 = aW
	u = c9
	v = da
u:
	L = a1 + K
	a4 = L + p
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if dd != u&255 {
		t = p
		x = u
		y = v
		goto b
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a4+-1))))
	if de != v&255 {
		t = p
		x = u
		y = v
		goto b
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if df != dg {
		t = p
		x = u
		y = v
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dh != di {
		t = p
		x = u
		y = v
		goto b
	}
	B = 0
v:
	q = o + B
	a5 = 3
	a6 = q + a5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	r = L + B
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r+a5))))
	if dj != dk {
		s = a6
		goto a
	}
	a7 = 4
	a8 = q + a7
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r+a7))))
	if dl != dm {
		s = a8
		goto a
	}
	a9 = 5
	ba = q + a9
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r+a9))))
	if dn != do {
		s = ba
		goto a
	}
	bb = 6
	bc = q + bb
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(r+bb))))
	if dp != dq {
		s = bc
		goto a
	}
	bd = 7
	be = q + bd
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(r+bd))))
	if dr != ds {
		s = be
		goto a
	}
	bf = 8
	bg = q + bf
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(r+bf))))
	if dt != du {
		s = bg
		goto a
	}
	bh = 9
	bi = q + bh
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(r+bh))))
	if dv != dw {
		s = bi
		goto a
	}
	bj = B + 8
	bk = 10
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(q+bk))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	if dx != dy {
		goto w
	}
	if uint32(B+2) < 250 {
		B = bj
		goto v
	}
w:
	s = o + bj + 2
a:
	bl = s - (o + 258)
	C = bl + 258
	if C <= p {
		t = p
		x = u
		y = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = K
	if C < a0 {
		goto x
	}
	N = C
g:
	if uint32(N) < uint32(J) {
		goto y
	}
	z = J
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = z
	if 5 < uint32(z) {
		A = z
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dB == 1 {
		goto A
	}
	if z != 3 {
		A = z
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(dC-dD) < 4097 {
		A = 3
		goto c
	}
A:
	bo = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bo
	A = bo
c:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	D = dE
	Y = A
f:
	if uint32(D) < 3 {
		goto h
	}
	if uint32(D) < uint32(Y) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bp + O
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = -1
	Z = bq + (dH ^ br)
	*(*uint8)(unsafe.Add(a, uint32(bp+dG))) = uint8(Z)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bs + O
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	dJ = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs+dI))) = uint8(dJ)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bt + O
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	bu = D + -3
	*(*uint8)(unsafe.Add(a, uint32(bt+dK))) = uint8(bu)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255)+uint32(_consts[170]))))
	bv = l0 + 1176 + dL<<2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	dN = dM + O
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(dN)
	aa = (Z + br) & 65535
	if uint32(aa) < 256 {
		goto B
	}
	bw = int32(uint32(aa)>>7) + 19540128
C:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = l0 + 2440 + dO<<2
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	ab = 1
	dQ = dP + ab
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(dQ)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ac + -2
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dR - ac + ab
	by = -3
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	w = dS + ab
	ad = ac + by
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	if uint32(bq+dF+by) < uint32(w) {
		goto E
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+w+2))))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bA = int32(int64(dY<<(uint(dZ)%32))^int64(d1)) & d2
	bB = dX + bA<<(uint(bz)%32)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	*(*uint16)(unsafe.Add(a, uint32(dV+dW&w<<(uint(bz)%32)))) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bA
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(w)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ad
	ae = w + 1
	bC = -1
	bD = ad + bC
	if bD != bC {
		w = ae
		ad = bD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if dU != dT {
		goto d
	}
	bE = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if af < bE {
		bF = bE
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = d4 + af
F:
	Fn8732(m, l0, bF, ae-af, 0)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d5
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	if bG != 16 {
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(bH+d6))) = uint8(d7)
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bJ + bI
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+d8))) = uint8(d9)
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = uint16(bK)
	bM = bK
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(bN) < uint32(bO) {
		goto J
	}
	h = bO
K:
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto L
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ee, ef, h)
L:
	eg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eg + h
	eh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eh + h
	ei = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ei + h
	ej = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ej - h
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bP - h
	if bP != h {
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ek
i:
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+16))
	if em != 0 {
		goto d
	}
	return 0
m:
	Fn8710(m, l0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto M
	}
	if !(262 <= uint32(Q)) {
		return 0
	}
M:
	if Q == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 2 < uint32(Q) {
		aQ = ai
		G = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = R
	aj = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	D = R
	Y = aj
	goto f
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cc == 0 {
		goto O
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(cd+ce+-1))))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = al + E
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cf))) = uint8(S)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = am + E
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(am+cg))) = uint8(S)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = an + E
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(an+ch))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = S
	ao = ah + ak<<2
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	cj = ci + E
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cj)
O:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ap = 2
	if uint32(F) < uint32(ap) {
		goto P
	}
	aq = ap
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = aq
	if l1 != 4 {
		goto R
	}
	ar = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if T < ar {
		as = ar
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = ck + T
S:
	Fn8732(m, l0, as, F-T, 1)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cl
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if at != 16 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(au+cm))) = uint8(cn)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + av
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+co))) = uint8(cp)
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = uint16(ax)
	az = ax
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = az
V:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aA) < uint32(aB) {
		goto W
	}
	f = aB
X:
	if f == 0 {
		goto j
	}
	if f == 0 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, cu, cv, f)
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cw + f
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx + f
	cy = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cy + f
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cz - f
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC - f
	if aC != f {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA
j:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if cC != 0 {
		goto Z
	}
	aD = 2
aa:
	return aD
P:
	aq = F
	goto Q
R:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if cD == 0 {
		goto k
	}
	aE = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U < aE {
		aF = aE
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aF = cE + U
ab:
	Fn8732(m, l0, aF, F-U, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cF
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if aG != 16 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH + aI
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(aH+cG))) = uint8(cH)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ + aI
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+cI))) = uint8(cJ)
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = uint16(aK)
	aM = aK
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = aM
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aN) < uint32(aO) {
		goto af
	}
	g = aO
ag:
	if g == 0 {
		goto l
	}
	if g == 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, cO, cP, g)
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cQ + g
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR + g
	cS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cS + g
	cT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cT - g
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP - g
	if aP != g {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
l:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if cW != 0 {
		goto k
	}
	return 0
T:
	if at < 8 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cq))) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	az = ct + -8
	goto U
W:
	f = aA
	goto X
Z:
	aD = 3
	goto aa
k:
	return 1
ac:
	if aG < 8 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cK))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	aM = cN + -8
	goto ad
af:
	g = aN
	goto ag
o:
	aW = aV
	goto p
q:
	aY = 0
	goto r
s:
	a0 = aZ
	goto t
ai:
	N = t
	goto g
b:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(dc+K&db<<1))))
	if uint32(bm) <= uint32(aY) {
		N = t
		goto g
	}
	bn = a3 + -1
	if bn != 0 {
		K = bm
		p = t
		a3 = bn
		u = x
		v = y
		goto u
	}
	goto ai
x:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(o+C))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o+bl+257))))
	t = C
	x = dz
	y = dA
	goto b
y:
	z = N
	goto z
h:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if en == 0 {
		goto aj
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo+ep+-1))))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bR + P
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+eq))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bT + P
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(bT+er))) = uint8(bS)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = bU + P
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bQ)
	bV = ah + bQ<<2
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	eu = et + P
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if ev != ew {
		goto e
	}
	bW = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ag < bW {
		bX = bW
		goto ak
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = ex + ag
ak:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8732(m, l0, bX, ey-ag, 0)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ez
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	if bY != 16 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bZ + b0
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+eA))) = uint8(eB)
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b1 + b0
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(b1+eC))) = uint8(eD)
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = uint16(b2)
	b4 = b2
am:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = b4
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(b5) < uint32(b6) {
		goto ao
	}
	i = b6
ap:
	if i == 0 {
		goto e
	}
	if i == 0 {
		goto aq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, eI, eJ, i)
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eK + i
	eL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eL + i
	eM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = eM + i
	eN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eN - i
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b7 - i
	if b7 != i {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eO
e:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eP + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eQ + -1
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eS != 0 {
		goto d
	}
	return 0
B:
	bw = 19539872 + aa
	goto C
G:
	if bG < 8 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bL + 1
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(bL+ea))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	bM = ed + -8
	goto H
J:
	h = bN
	goto K
aj:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b8
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eT + b8
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eU + -1
	goto d
al:
	if bY < 8 {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b3 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(b3+eE))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = uint16(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	b4 = eH + -8
	goto am
ao:
	i = b5
	goto ap
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b5, b, as, at, p, x, b6, l, au, b7, b8, b9, av, ca, cb, aw int32
	var cc, ax, cd, ce, cf, ay, cg, ch, N, az, aA, O, ci, aB, aC, cj int32
	var ck, aD, aE, aF, cl, g, h, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, aG, P, Q, aH, aI, aJ, R, d, i, f, S int32
	var T, U, cA, aK, y, aL, aM, s, V, j, aN, e, z, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, W, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, cB, A, B, br, X, bs, bt, cC, bu, C, bv int32
	var bw, cD, cE, Y, Z, bx, aa, by, bz, cF, bA, bB, bC, bD, bE, q int32
	var D, E, F, G, bF, bG, cG, ab, bH, bI, bJ, bK, t, H, bL, ac int32
	var ad, n, u, I, bM, J, bN, cH, cI, ae, af, ag, ah, ai, v, bO int32
	var bP, r, bQ, cJ, bR, bS, o, K, bT, cK, cL, k, aj, w, bU, bV int32
	var ak, bW, al, cM, bX, bY, bZ, am, b0, an, b1, ao, b2, ap, aq, b3 int32
	var cN, ar, cO, cP, cQ, b4, c int32
	var L int64
	b5 = m.G0
	b = b5 - 64
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if l2 == 0 {
		goto i
	}
	as = l2 & 3
	if uint32(l2) < 4 {
		az = 0
		goto j
	}
	at = 0
	p = l1
k:
	x = b + 32
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	l = 1
	au = x + b6<<(uint(l)%32)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	b8 = b7 + l
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	av = x + b9<<(uint(l)%32)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	cb = ca + l
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(cb)
	aw = 4
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(p+aw))))
	ax = x + cc<<(uint(l)%32)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	ce = cd + l
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	ay = x + cf<<(uint(l)%32)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	ch = cg + l
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(ch)
	N = at + aw
	if l2&-4 != N {
		at = N
		p = p + 8
		goto k
	}
	if as == 0 {
		goto l
	}
	az = N
j:
	aA = as
	O = l1 + az<<1
m:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aB = 1
	aC = b + 32 + ci<<(uint(aB)%32)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	ck = cj + aB
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(ck)
	aD = aA + -1
	if aD != 0 {
		aA = aD
		O = O + 2
		goto m
	}
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aF == 0 {
		g = aE
		goto e
	}
	d = 15
	i = aF
	f = aE
b:
	if uint32(f) < uint32(d) {
		goto n
	}
	S = d
o:
	T = 1
	U = b + 32 | 2
p:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if cA != 0 {
		y = T
		goto q
	}
	aK = T + 1
	if d != aK {
		T = aK
		U = U + 2
		goto p
	}
	y = d
q:
	if uint32(y) < uint32(S) {
		goto r
	}
	aL = y
s:
	aM = y
	s = d
	V = i
	j = aL
	aN = 1
t:
	e = -1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if 2 < uint32(z) {
		c = e
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aP = (4-z<<1)&65534 - aO
	if aP < 0 {
		c = e
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aR = aP<<1 - aQ
	if aR < 0 {
		c = e
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aT = aR<<1 - aS
	if aT < 0 {
		c = e
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aV = aT<<1 - aU
	if aV < 0 {
		c = e
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	aX = aV<<1 - aW
	if aX < 0 {
		c = e
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	aZ = aX<<1 - aY
	if aZ < 0 {
		c = e
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a1 = aZ<<1 - a0
	if a1 < 0 {
		c = e
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a3 = a1<<1 - a2
	if a3 < 0 {
		c = e
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a5 = a3<<1 - a4
	if a5 < 0 {
		c = e
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	a7 = a5<<1 - a6
	if a7 < 0 {
		c = e
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	a9 = a7<<1 - a8
	if a9 < 0 {
		c = e
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	bb = a9<<1 - ba
	if bb < 0 {
		c = e
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bd = bb<<1 - bc
	if bd < 0 {
		c = e
		goto a
	}
	be = bd << 1
	if uint32(be) < uint32(V) {
		c = e
		goto a
	}
	if be == V {
		goto u
	}
	if base.B2i32(l0 == 0)|aN != 0 {
		c = e
		goto a
	}
u:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(z)
	bf = aO + z
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bf)
	bg = aQ + bf
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bg)
	bh = aS + bg
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bh)
	bi = aU + bh
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bi)
	bj = aW + bi
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bj)
	bk = aY + bj
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bk)
	bl = a0 + bk
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bl)
	bm = a2 + bl
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bm)
	bn = a4 + bm
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bn)
	bo = a6 + bn
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bo)
	bp = a8 + bo
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bp)
	bq = ba + bp
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bq)
	cB = bc + bq
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cB)
	if l2 == W {
		goto c
	}
	if l2 == 1 {
		Z = W
		goto v
	}
	A = 0
	B = l1
w:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if br == 0 {
		goto x
	}
	X = 1
	bs = b + br<<(uint(X)%32)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	cC = bt + X
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(l5+bt<<(uint(X)%32)))) = uint16(A)
x:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if bu == 0 {
		goto y
	}
	C = 1
	bv = b + bu<<(uint(C)%32)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	cD = bw + C
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(cD)
	cE = A + C
	*(*uint16)(unsafe.Add(a, uint32(l5+bw<<(uint(C)%32)))) = uint16(cE)
y:
	Y = A + 2
	if l2&-2 != Y {
		A = Y
		B = B + 4
		goto w
	}
	if l2&1 == 0 {
		goto c
	}
	Z = Y
v:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1+Z<<1))))
	if bx == 0 {
		goto c
	}
	aa = 1
	by = b + bx<<(uint(aa)%32)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	cF = bz + aa
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(cF)
	*(*uint16)(unsafe.Add(a, uint32(l5+bz<<(uint(aa)%32)))) = uint16(Z)
c:
	bA = 0
	switch l0 {
	case 0:
		q = 20
		D = l5
		E = l5
		F = bA
		G = bA
		goto d
	case 1:
		goto z
	default:
	}
	bB = base.B2i32(l0 == 2)
	bC = 0
	bD = 19539808
	bE = 19539744
	if l0 == 2 {
		goto A
	}
	q = bC
	D = bE
	E = bD
	F = 0
	G = bB
d:
	bF = int32(1) << (uint(j) % 32)
	bG = -1
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = 0
	bH = aM
	bI = ab
	bJ = j
	bK = ab
	t = ab
	H = cG
	bL = bG
	ac = bF
B:
	ad = int32(1) << (uint(bJ) % 32)
	n = bH
	u = bI
	I = bK
f:
	bM = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l5+I<<(uint(bM)%32)))))
	if uint32(q) <= uint32(J+bM) {
		goto C
	}
	ae = J
	af = 0
g:
	ag = 2
	ah = n - t
	ai = int32(-1) << (uint(ah) % 32)
	v = H + (int32(uint32(u)>>(uint(t)%32))<<(uint(ag)%32) + int32(int64(ad)+int64(ai))<<(uint(ag)%32))
	bO = ad
D:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(v+2))) = uint16(ae)
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(ah)
	bP = int32(int64(bO) + int64(ai))
	if bP != 0 {
		v = v + ai<<(uint(ag)%32)
		bO = bP
		goto D
	}
	r = int32(1) << (uint(n+-1) % 32)
E:
	if r&u != 0 {
		r = int32(uint32(r) >> 1)
		goto E
	}
	bQ = b + 32 + n<<1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	bR = -1
	bS = cJ + bR
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(bS)
	if r != 0 {
		goto F
	}
	o = 0
G:
	K = I + 1
	if bS&65535 != 0 {
		k = n
		goto H
	}
	if n == s {
		goto I
	}
	bT = 1
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l5+K<<(uint(bT)%32)))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cK<<(uint(bT)%32)))))
	k = cL
H:
	if uint32(k) <= uint32(j) {
		n = k
		u = o
		I = K
		goto f
	}
	aj = o & int32(int64(bF)+int64(bG))
	if aj == bL {
		n = k
		u = o
		I = K
		goto f
	}
	if t != 0 {
		goto J
	}
	w = j
K:
	bU = k - w
	bV = int32(1) << (uint(bU) % 32)
	if uint32(s) <= uint32(k) {
		b0 = bV
		an = bU
		goto L
	}
	ak = k
	bW = bV
	al = b + 32 + k<<1
M:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bX = bW - cM
	if bX < 1 {
		goto N
	}
	bY = 1
	bZ = ak + bY
	if uint32(bZ) < uint32(s) {
		ak = bZ
		bW = bX << (uint(bY) % 32)
		al = al + 2
		goto M
	}
	am = s - w
O:
	b0 = int32(1) << (uint(am) % 32)
	an = am
L:
	b1 = 1
	ao = b0 + ac
	if F&base.B2i32(852 < uint32(ao)) != 0 {
		c = b1
		goto a
	}
	if G&base.B2i32(592 < uint32(ao)) != 0 {
		c = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = 2
	aq = b2 + aj<<(uint(ap)%32)
	*(*uint8)(unsafe.Add(a, uint32(aq)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(an)
	b3 = H + ad<<(uint(ap)%32)
	cN = int32(uint32(b3-b2) >> (uint(ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(cN)
	bH = k
	bI = o
	bJ = an
	bK = K
	t = w
	H = b3
	bL = aj
	ac = ao
	goto B
a:
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b4
	c = 0
	goto a
e:
	h = 0
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cm == h {
		goto P
	}
	d = 14
	i = h
	f = g
	goto b
i:
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = cl
	goto e
P:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cn != 0 {
		d = 13
		i = h
		f = g
		goto b
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if co != 0 {
		d = 12
		i = h
		f = g
		goto b
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if cp != 0 {
		d = 11
		i = h
		f = g
		goto b
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cq != 0 {
		d = 10
		i = h
		f = g
		goto b
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cr != 0 {
		d = 9
		i = h
		f = g
		goto b
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cs != 0 {
		d = 8
		i = h
		f = g
		goto b
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if ct != 0 {
		d = 7
		i = h
		f = g
		goto b
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cu != 0 {
		d = 6
		i = h
		f = g
		goto b
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cv != 0 {
		d = 5
		i = h
		f = g
		goto b
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cw != 0 {
		d = 4
		i = h
		f = g
		goto b
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cx != 0 {
		d = 3
		i = h
		f = g
		goto b
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cy != 0 {
		d = 2
		i = h
		f = g
		goto b
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if cz != 0 {
		aG = 0
		P = 1
		aM = P
		s = P
		V = aG
		j = P
		aN = aG
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q + aH
	aI = 320
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aI)
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(aJ)
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = R + aH
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(aI)
	b4 = 1
	goto h
n:
	S = f
	goto o
r:
	aL = S
	goto s
z:
	if 9 < uint32(j) {
		c = 1
		goto a
	}
	q = 257
	D = 19539616
	E = 19539680
	F = 1
	G = 0
	goto d
A:
	if 9 < uint32(j) {
		c = 1
		goto a
	}
	q = bC
	D = bE
	E = bD
	F = 0
	G = bB
	goto d
I:
	if o == 0 {
		goto Q
	}
	ar = H + o<<2
	cO = 0
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(cO)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(ah)
	cP = 64
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cP)
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cQ + ac<<2
	b4 = j
	goto h
C:
	if !(uint32(q) <= uint32(J)) {
		ae = 0
		af = 96
		goto g
	}
	bN = (J - q) << 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(D+bN))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E+bN))))
	ae = cH
	af = cI
	goto g
F:
	o = (r+bR)&u + r
	goto G
J:
	w = t
	goto K
N:
	am = ak - w
	goto O
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a4, b, X, Y, d, Z, aa, a5, ab, v, ac, ad, ae, af, a6 int32
	var a7, e, f, ag, a8, a9, ba, g, ah, ai, bb, w, bc, bd, x, be int32
	var bf, y, bg, aj, bh, ak, bi, bj, al, am, bk, bl, z, l, n, bm int32
	var bn, A, B, bo, bp, bq, br, bs, bt, an, bu, ao, ap, bv, bw, bx int32
	var C, aq, ar, as, at, by, D, au, E, bz, bA, F, G, bB, bC, bD int32
	var bE, bF, bG, av, bH, aw, ax, bI, bJ, bK, H, ay, az, aA, I, o int32
	var bL, bM, bN, bO, bP, aB, aC, J, bQ, aD, p, bR, bS, bT, bU, bV int32
	var bW, aE, bX, aF, bY, bZ, b0, b1, q, b2, b3, b4, aG, K, h, b5 int32
	var r, aH, aI, aJ, b6, b7, s, L, b8, b9, aK, aL, aM, N, aN, aO int32
	var aP, O, i, P, aQ, aR, ca, aS, Q, aT, aU, j, R, aV, S, aW int32
	var T, c int32
	var aX, aY, aZ, U, a0, cb, V, t, W, u int64
	var a1, cc, a2, a3 float32
	_, _, _ = a5, ba, be
	k = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	X = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = X
	d = l0
m:
	Z = Y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if aa != 0 {
		Y = Z
		d = aa
		goto m
	}
	a5 = base.B2i32(l0 == d)
	if l0 == d {
		goto n
	}
	ab = 568
o:
	aX = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	v = l3 - l2
	aY = base.I64_extend_i32_s(v)
	if uint64(aY^-1) < uint64(aX) {
		goto p
	}
	ac = d + 560
	ad = d + 568
	if l0 == d {
		goto q
	}
	ae = ad
r:
	*(*int64)(unsafe.Add(a, uint32(ae))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	U = *(*int64)(unsafe.Add(a, uint32(ac)))
	a0 = aZ + U
	if U == 0 {
		goto s
	}
	a1 = base.F32_div(base.F32_convert_i64_u(a0), base.F32_convert_i64_u(U))
t:
	cb = *(*int64)(unsafe.Add(a, uint32(d+584)))
	if uint64(a0) < uint64(cb) {
		af = 0
		goto u
	}
	cc = *(*float32)(unsafe.Add(a, uint32(d+580)))
	af = base.F32_le(a1, cc) ^ 1
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+576)))
	if uint32(a6) < 2 {
		goto v
	}
	a7 = m.G0
	e = a7 - 48
	m.G0 = e
	f = d
w:
	ag = *(*int32)(unsafe.Add(a, uint32(f+516)))
	if ag != 0 {
		f = ag
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+576)))
	if a8 == 0 {
		goto x
	}
	V = *(*int64)(unsafe.Add(a, uint32(f+568)))
	t = *(*int64)(unsafe.Add(a, uint32(f+560)))
	if t == 0 {
		goto y
	}
	a2 = base.F32_div(base.F32_convert_i64_u(V+t), base.F32_convert_i64_u(t))
z:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(a2)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	a9 = *(*int32)(unsafe.Add(a, _consts[90]))
	ba = Fn9489(m, a9, 16832426, e)
	a = m.M
x:
	m.G0 = e + 48
	Fn8973(m, d, Z, l2, l3, v, 5136, 0)
	a = m.M
v:
	if af == 0 {
		goto A
	}
p:
	g = l0
B:
	ah = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if ah != 0 {
		g = ah
		goto B
	}
	ai = 43
	bb = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if bb == 0 {
		c = ai
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(g+568)))
	u = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if u == 0 {
		goto C
	}
	a3 = base.F32_div(base.F32_convert_i64_u(W+u), base.F32_convert_i64_u(u))
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(a3)
	w = 16
	*(*int64)(unsafe.Add(a, uint32(b+w))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bc = *(*int32)(unsafe.Add(a, _consts[90]))
	bd = m.G0
	x = bd - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	be = Fn9572(m, bc, 16832426, b)
	a = m.M
	m.G0 = x + w
	c = ai
a:
	m.G0 = b + 80
	return c
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	y = l0 + 308
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if bg != 0 {
		goto E
	}
	aj = 4473
F:
	bh = m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, bf, l2, l3, y, b+60, b+56, b+68, b+64, b+52)
	a = m.M
	if bh != 0 {
		goto G
	}
	if l1 != 0 {
		goto H
	}
	ak = 30
I:
	c = ak
	goto a
n:
	ab = 560
	goto o
q:
	ae = ac
	goto r
s:
	a1 = base.F32_div(base.F32_convert_i64_u(aZ+22), float32(22))
	goto t
y:
	a2 = base.F32_div(base.F32_convert_i64_u(V+22), float32(22))
	goto z
C:
	a3 = base.F32_div(base.F32_convert_i64_u(W+22), float32(22))
	goto D
G:
	if l1 != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi != 1 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+130))) = uint8(al)
	am = l0 + 532
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	if bl == 0 {
		goto J
	}
	z = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l == z {
		D = z
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	bm = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, n, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	A = l0 + 480
	B = l0 + 492
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo != 0 {
		goto g
	}
	bp = Fn8878(m, A)
	a = m.M
	if bp == 0 {
		goto K
	}
g:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+488)))
	br = *(*int32)(unsafe.Add(a, uint32(n+56)))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, b+76, l+bn, B, bq)
	a = m.M
	if uint32(bs) < 2 {
		goto L
	}
	bt = Fn8878(m, A)
	a = m.M
	if bt != 0 {
		goto g
	}
K:
	c = 1
	goto a
E:
	aj = 4472
	goto F
H:
	ak = 31
	goto I
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+248)))
	if b5 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto M
	}
	aH = 64
	aI = *(*int32)(unsafe.Add(a, uint32(r+aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+aH)))
	if aI != b6 {
		goto N
	}
	if aI != 2 {
		goto h
	}
	if r == aJ {
		goto h
	}
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	c = 19
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if aB != 0 {
		goto O
	}
	aC = 0
	K = aC
	h = aC
	goto c
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		I = z
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	bz = *(*int32)(unsafe.Add(a, uint32(E+64)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	F = l0 + 480
	G = l0 + 492
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if bB != 0 {
		goto j
	}
	bC = Fn8878(m, F)
	a = m.M
	if bC == 0 {
		goto P
	}
j:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+488)))
	bE = *(*int32)(unsafe.Add(a, uint32(E+56)))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, b+76, bA-bz, G, bD)
	a = m.M
	if uint32(bF) < 2 {
		goto Q
	}
	bG = Fn8878(m, F)
	a = m.M
	if bG != 0 {
		goto j
	}
P:
	c = 1
	goto a
L:
	an = 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0+496)))
	if bu == 0 {
		c = an
		goto a
	}
	ao = l0 + 492
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+488)))
	if ap != bv {
		C = ap
		goto R
	}
	bw = Fn8878(m, A)
	a = m.M
	if bw == 0 {
		c = an
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	C = bx
R:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = C + aq
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ar)
	as = l0 + 496
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == ar {
		c = aq
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+492)))
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	D = at
	goto f
i:
	o = l0 + 636
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	m.T0[bO].(func(*base.Module, int32, int32, int32, int32))(m, bM, I, D, bN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bP + -1
	K = base.B2i32(I != 0)
	h = D
	goto c
Q:
	av = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0+496)))
	if bH == 0 {
		c = av
		goto a
	}
	aw = l0 + 492
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+488)))
	if ax != bI {
		H = ax
		goto S
	}
	bJ = Fn8878(m, F)
	a = m.M
	if bJ == 0 {
		c = av
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bK
S:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = H + ay
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0+496)))
	if aA == az {
		c = ay
		goto a
	}
	I = aA
	goto i
O:
	J = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+68))))
	if bQ != 0 {
		goto T
	}
	aD = l0 + 64
	p = l0 + 636
U:
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bT = *(*int32)(unsafe.Add(a, uint32(J+56)))
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, J, b+76, l3, b+72, bS)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0+312))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW + aE
	bX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[bZ].(func(*base.Module, int32, int32, int32))(m, bX, aF, bY-aF)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b1 + -1
	if uint32(aE) < uint32(bU) {
		goto U
	}
V:
	aG = 0
	K = aG
	h = aG
	goto c
T:
	q = l0 + 636
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[aB].(func(*base.Module, int32, int32, int32))(m, b3, l2, v)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b4 + -1
	goto V
d:
	aS = 0
	if base.B2i32(h == aS)&(K^1) == aS {
		goto W
	}
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = r
	goto d
M:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto d
	}
	if h != 0 {
		aL = h
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	b8 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	b9 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, L, s)
	a = m.M
	aK = Fn8974(m, l0+480, L, s, s+b9)
	a = m.M
	if aK != 0 {
		aL = aK
		goto k
	}
	c = 1
	goto a
k:
	aM = Fn8887(m, l0, aL)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	aN = l0 + 484
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = N
l:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+496))) = aR
	*(*int32)(unsafe.Add(a, uint32(l0+480))) = aR
	*(*int64)(unsafe.Add(a, uint32(l0+488))) = 0
	if aM != 18 {
		c = aM
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	c = 18
	goto a
X:
	if N == 0 {
		goto l
	}
	O = aO
	P = N
	aP = O
	i = P
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	*(*int32)(unsafe.Add(a, uint32(l0+484))) = i
	if aQ != 0 {
		O = i
		P = aQ
		aP = O
		i = P
		goto Y
	}
	goto l
W:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	aT = l0 + 484
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q
e:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0+496))) = T
	*(*int32)(unsafe.Add(a, uint32(l0+480))) = T
	*(*int64)(unsafe.Add(a, uint32(l0+488))) = 0
	c = T
	goto a
Z:
	if Q == 0 {
		goto e
	}
	R = Q
	S = aU
	j = R
	aV = S
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	*(*int32)(unsafe.Add(a, uint32(l0+484))) = j
	if aW != 0 {
		R = aW
		S = j
		j = R
		aV = S
		goto aa
	}
	goto e
	goto e
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, aP, b, L, bY, an, bZ, b0, aQ, aR, aS, aT, aU, p, ao, aV int32
	var b1, b2, aW, b3, N, aX, b4, b5, b6, aY, b7, G, aZ, O, B, a0 int32
	var a1, a2, a3, a4, q, ap, a5, b8, b9, a6, ca, P, a7, cb, cc, cd int32
	var a8, ce, H, a9, Q, C, ba, R, bb, cf, cg, ch, bc, aq, bd, S int32
	var ar, T, ci, cj, ck, cl, be, bf, bg, v, as, cm, cn, U, bh, bi int32
	var co, cp, bj, bk, bl, I, V, cq, bm, at, bn, w, bo, cr, cs, ct int32
	var bp, bq, br, u, au, av, cu, cv, cw, cx, bs, cy, bt, bu, g, W int32
	var D, aw, cz, cA, cB, cC, bv, cD, bw, x, y, l, bx, ax, by, cE int32
	var cF, cG, cH, bz, J, bA, cI, cJ, cK, bB, ay, bC, bD, t, az, n int32
	var aA, cL, cM, cN, cO, bE, cP, bF, bG, h, X, aB, cQ, cR, cS, cT int32
	var bH, cU, bI, i, j, z, bJ, bK, cV, bL, bM, cW, cX, cY, Y, bN int32
	var bO, bP, Z, c, o, aa, ab, cZ, c0, c1, bQ, A, aC, ac, aD, c2 int32
	var bR, aE, bS, c3, c4, e, ad, aF, ae, aG, c5, c6, c7, bT, bU, bV int32
	var d, af, aH, ag, aI, c8, c9, da, k, r, s, db, bW, dc, aJ, aK int32
	var E, F, aL, aM, ah, ai, aj, ak, al, bX, am, aN, f, K int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	aO = l2 - l1
	if aO&1 == 0 {
		b = l2
		goto ak
	}
	aP = aO & -2
	if aP == 0 {
		goto al
	}
	b = l1 + aP
ak:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch L + -216 {
	case 0, 1, 2, 3:
		goto K
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto v
	case 39:
		goto am
	default:
	}
	if L == 0 {
		goto an
	}
v:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bK = int32(1) << (uint(bJ) % 32)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[172]))))
	bL = 5
	bM = int32(uint32(bJ)>>(uint(bL)%32)) << 2
	cW = *(*int32)(unsafe.Add(a, uint32(cV<<(uint(bL)%32)|bM)+uint32(_consts[173])))
	if bK&cW == 0 {
		goto ao
	}
	Y = 18
L:
	bN = 2
	bO = l1 + bN
	bP = b - bO
	if bN <= bP {
		goto ap
	}
	am = Y
w:
	aN = 0 - am
M:
	return aN
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	return 15
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
N:
	Y = 19
	goto L
K:
	if 4 <= b-l1 {
		goto f
	}
	return -2
an:
	an = -2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bZ+72))))
	switch b0 + an {
	case 0:
		goto aq
	default:
		goto f
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto K
	case 7:
		goto au
	case 8, 19:
		goto O
	case 9:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 17:
		goto ay
	case 18:
		goto az
	case 20, 22:
		Y = 18
		goto L
	case 21, 23, 24, 25:
		goto N
	case 27:
		goto v
	case 28:
		goto aA
	case 29:
		goto aB
	case 30:
		goto aC
	case 33:
		goto aD
	case 34:
		goto aE
	}
am:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 253 < uint32(bY) {
		goto f
	}
	goto v
al:
	return -1
at:
	if 3 <= b-l1 {
		goto f
	}
	aN = an
	goto M
as:
	if b-l1 < 2 {
		aN = an
		goto M
	}
	goto f
ay:
	bD = 2
	t = l1 + bD
	az = b - t
	if bD <= az {
		goto aF
	}
	z = -1
g:
	return z
av:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 17
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 21
aC:
	bz = 2
	J = l1 + bz
	if bz <= b-J {
		goto aG
	}
	return -24
aB:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 23
ar:
	bx = 2
	ax = l1 + bx
	by = b - ax
	if bx <= by {
		goto aH
	}
	return -26
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 25
aD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 38
aA:
	br = 2
	u = l1 + br
	au = b - u
	if br <= au {
		goto aI
	}
	l = -1
c:
	return l
O:
	bm = 2
	at = l1 + bm
	bn = b - at
	if bn < bm {
		K = at
		goto i
	}
	w = at
	bo = bn
aJ:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if cr != 0 {
		K = w
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cs))))
	switch ct + -9 {
	case 0:
		goto aK
	case 1, 12:
		goto P
	default:
		K = w
		goto i
	}
au:
	if l1+2 != b {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return -15
aq:
	ba = 2
	R = l1 + ba
	if ba <= b-R {
		goto aL
	}
	return -1
ax:
	a0 = 2
	a1 = l1 + a0
	a2 = -1
	a3 = b - a1
	if a3 < a0 {
		Q = a2
		goto x
	}
	a4 = l0 + 72
	q = a1
	ap = a3
aM:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	switch a5 + -216 {
	case 0, 1, 2, 3:
		goto Q
	case 4, 5, 6, 7:
		goto l
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto y
	case 39:
		goto aN
	default:
	}
	if a5 != 0 {
		goto y
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+b9))))
	switch a6 {
	case 0, 1, 8:
		goto l
	default:
	case 6:
		goto aO
	case 7:
		goto Q
	case 12, 13:
		goto aP
	}
y:
	H = q + 2
z:
	a9 = b - H
	if 1 < a9 {
		q = H
		ap = a9
		goto aM
	}
	Q = a2
x:
	C = Q
j:
	return C
aw:
	aQ = 2
	aR = l1 + aQ
	aS = -1
	aT = b - aR
	if aT < aQ {
		O = aS
		goto A
	}
	aU = l0 + 72
	p = aR
	ao = aT
aQ:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	switch aV + -216 {
	case 0, 1, 2, 3:
		goto R
	case 4, 5, 6, 7:
		goto m
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto B
	case 39:
		goto aR
	default:
	}
	if aV != 0 {
		goto B
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+b2))))
	switch aW {
	case 0, 1, 8:
		goto m
	default:
	case 6:
		goto aS
	case 7:
		goto R
	case 12, 13:
		goto aT
	}
B:
	G = p + 2
C:
	aZ = b - G
	if 1 < aZ {
		p = G
		ao = aZ
		goto aQ
	}
	O = aS
A:
	B = O
k:
	return B
aT:
	N = p + 2
	if 12 == aW {
		goto aU
	}
	G = N
	goto C
aV:
	G = p + 4
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	B = 0
	goto k
R:
	if 4 <= uint32(ao) {
		goto aW
	}
	B = -2
	goto k
aR:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 253 < uint32(b1) {
		goto m
	}
	goto B
aS:
	if ao == 2 {
		B = -2
		goto k
	}
	G = p + 3
	goto C
aW:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if b3&252 == 220 {
		goto aV
	}
	goto m
aU:
	if !(2 <= b-N) {
		B = -27
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	aX = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if b4 != 0 {
		O = aX
		goto A
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+b5))))
	aY = (b6 + -9) & 255
	if 22 <= uint32(aY) {
		O = aX
		goto A
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[174]))))
	B = b7
	goto k
aP:
	P = q + 2
	if 13 == a6 {
		goto aX
	}
	H = P
	goto z
aY:
	H = q + 4
	goto z
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	C = 0
	goto j
Q:
	if 4 <= uint32(ap) {
		goto aZ
	}
	C = -2
	goto j
aN:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 253 < uint32(b8) {
		goto l
	}
	goto y
aO:
	if ap == 2 {
		C = -2
		goto j
	}
	H = q + 3
	goto z
aZ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	if ca&252 == 220 {
		goto aY
	}
	goto l
aX:
	if !(2 <= b-P) {
		C = -27
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	a7 = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	if cb != 0 {
		Q = a7
		goto x
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a4+cc))))
	a8 = (cd + -9) & 255
	if 22 <= uint32(a8) {
		Q = a7
		goto x
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[174]))))
	C = ce
	goto j
aL:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if bb != 0 {
		goto a0
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cf+72))))
	bd = cg
a1:
	S = bd & 255
	if 29 < uint32(S) {
		goto S
	}
	if int32(1)<<(uint(S)%32)&557842656 != 0 {
		goto a2
	}
	if S == 15 {
		goto a3
	}
	if S != 16 {
		goto S
	}
	ar = l1 + 4
	T = -1
	if b-ar < 2 {
		I = T
		goto n
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if ci != 0 {
		goto a4
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cj+72))))
	switch ck + -20 {
	case 0:
		goto a5
	default:
	case 2, 4:
		goto a6
	case 7:
		goto a7
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
a8:
	I = 0
n:
	V = I
D:
	return V
a0:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	switch bb + 40 {
	case 0, 1, 2, 3:
		bc = 7
		goto a9
	case 4, 5, 6, 7:
		goto ba
	default:
	case 39:
		goto bb
	}
bc:
	bc = 29
a9:
	aq = bc
T:
	bd = aq
	goto a1
bb:
	if uint32(ch) <= 4294967293 {
		goto bc
	}
	aq = 0
	goto T
ba:
	aq = 8
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	return 0
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 29
a3:
	cq = Fn9110(m, l0, l1+4, b, l3)
	a = m.M
	return cq
a6:
	be = l1 + 6
	bf = b - be
	if bf < 2 {
		I = T
		goto n
	}
	bg = l0 + 72
	v = be
	as = bf
bd:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if cm != 0 {
		goto o
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bg+cn))))
	if 30 < uint32(U) {
		goto o
	}
	if int32(1)<<(uint(U)%32)&20971520 != 0 {
		goto be
	}
	if int32(1)<<(uint(U)%32)&2098688 != 0 {
		goto U
	}
	if U != 30 {
		goto o
	}
	if uint32(as) < 4 {
		I = T
		goto n
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if bi != 0 {
		goto bf
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh))))
	bj = co
bg:
	bk = bj & 255
	if 30 < uint32(bk) {
		goto U
	}
	if int32(1)<<(uint(bk)%32)&1075840512 != 0 {
		goto o
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	V = 16
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	V = 33
	goto D
a7:
	cl = Fn9130(m, l0, l1+6, b, l3)
	a = m.M
	V = cl
	goto D
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	goto a8
be:
	bl = as + -2
	if 1 < bl {
		v = v + 2
		as = bl
		goto bd
	}
	I = T
	goto n
bf:
	cp = Fn9108(m, bi, base.I32_extend8_s(bh))
	a = m.M
	bj = cp
	goto bg
P:
	bp = w + 2
	bq = bo + -2
	if 1 < bq {
		w = bp
		bo = bq
		goto aJ
	}
	K = bp
	goto i
aK:
	if w+2 == b {
		K = w
		goto i
	}
	goto P
aI:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch av + -216 {
	case 0, 1, 2, 3:
		goto V
	case 4, 5, 6, 7:
		goto E
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto F
	case 39:
		goto bh
	default:
	}
	if av == 0 {
		goto bi
	}
F:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[172]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cy = *(*int32)(unsafe.Add(a, uint32(cx<<5|int32(uint32(bs)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(cy)>>(uint(bs)%32))&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	l = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	l = y
	goto c
bj:
	g = bt
	W = bu
bk:
	D = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	switch aw + -216 {
	case 0, 1, 2, 3:
		goto X
	case 4, 5, 6, 7:
		x = g
		y = D
		goto e
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto p
	case 39:
		goto bl
	default:
	}
	if aw != 0 {
		goto p
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cA))))
	switch cB + -6 {
	case 0:
		goto bm
	case 1:
		goto X
	default:
		x = g
		y = D
		goto e
	case 12:
		goto bn
	case 16, 18, 19, 20, 21:
		goto Y
	case 23:
		goto p
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	l = 0
	goto c
V:
	if uint32(au) < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	l = 0
	goto c
bp:
	if au != 2 {
		goto bq
	}
	l = -2
	goto c
W:
	bt = l1 + 4
	bu = b - bt
	if 2 <= bu {
		goto bj
	}
	l = -1
	goto c
bi:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cv+72))))
	switch cw + -6 {
	case 0:
		goto bp
	case 1:
		goto V
	default:
		goto E
	case 3, 4, 15, 24:
		x = u
		y = 22
		goto e
	case 16, 18:
		goto W
	case 23:
		goto F
	}
bh:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(cu) <= 253 {
		goto F
	}
	goto E
bq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	l = 0
	goto c
bo:
	l = -2
	goto c
bn:
	x = g + 2
	y = 28
	goto e
X:
	if 4 <= uint32(W) {
		x = g
		y = D
		goto e
	}
	l = -2
	goto c
bm:
	if W != 2 {
		x = g
		y = D
		goto e
	}
	l = -2
	goto c
br:
	l = -1
	goto c
Y:
	bw = W + -2
	if 1 < bw {
		g = g + 2
		W = bw
		goto bk
	}
	goto br
p:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[175]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cD = *(*int32)(unsafe.Add(a, uint32(cC<<5|int32(uint32(bv)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(cD)>>(uint(bv)%32))&1 == 0 {
		x = g
		y = D
		goto e
	}
	goto Y
bl:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(cz) <= 253 {
		goto p
	}
	x = g
	y = D
	goto e
aH:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if cE != 0 {
		goto q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cF != 93 {
		goto q
	}
	if 4 <= uint32(by) {
		goto bs
	}
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	return 26
bs:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if cG != 0 {
		goto q
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if cH != 62 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	return 34
aG:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if bA != 0 {
		goto bt
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cI+72))))
	bC = cJ
bu:
	switch bC&255 + -9 {
	case 0, 1, 2, 12, 23, 26, 27:
		goto bv
	default:
	case 6:
		goto bw
	case 24:
		goto bx
	case 25:
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	return 0
bt:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	switch bA + 40 {
	case 0, 1, 2, 3:
		bB = 7
		goto bz
	case 4, 5, 6, 7:
		goto bA
	default:
	case 39:
		goto bB
	}
bC:
	bB = 29
bz:
	ay = bB
Z:
	bC = ay
	goto bu
bB:
	if uint32(cK) <= 4294967293 {
		goto bC
	}
	ay = 0
	goto Z
bA:
	ay = 8
	goto Z
bv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	return 24
by:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 37
bw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 35
bx:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 36
aF:
	n = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch aA + -216 {
	case 0, 1, 2, 3:
		goto aa
	case 4, 5, 6, 7:
		i = t
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto r
	case 39:
		goto bD
	default:
	}
	if aA != 0 {
		goto r
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cM+72))))
	switch cN + -6 {
	case 0:
		goto bE
	case 1:
		goto aa
	default:
		i = t
		j = n
	case 16, 18:
		goto ab
	case 23:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	z = j
	goto g
bF:
	h = bF
	X = bG
bG:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch aB + -216 {
	case 0, 1, 2, 3:
		goto ac
	case 4, 5, 6, 7:
		i = h
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto s
	case 39:
		goto bH
	default:
	}
	if aB != 0 {
		goto s
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cR))))
	switch cS + -6 {
	case 0:
		goto bI
	case 1:
		goto ac
	default:
		i = h
		j = n
		goto b
	case 3, 4, 5, 15, 24, 26, 30:
		goto bJ
	case 16, 18, 19, 20, 21:
		goto ad
	case 23:
		goto s
	}
aa:
	if 4 <= uint32(az) {
		i = t
		j = n
		goto b
	}
	z = -2
	goto g
bE:
	if az != 2 {
		i = t
		j = n
		goto b
	}
	z = -2
	goto g
ab:
	bF = l1 + 4
	bG = b - bF
	if 2 <= bG {
		goto bF
	}
	z = -20
	goto g
r:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[172]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<5|int32(uint32(bE)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(cP)>>(uint(bE)%32))&1 == 0 {
		i = t
		j = n
		goto b
	}
	goto ab
bD:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(cL) <= 253 {
		goto r
	}
	i = t
	j = n
	goto b
bJ:
	i = h
	j = 20
	goto b
ac:
	if 4 <= uint32(X) {
		i = h
		j = n
		goto b
	}
	z = -2
	goto g
bI:
	if X != 2 {
		i = h
		j = n
		goto b
	}
	z = -2
	goto g
bK:
	z = -20
	goto g
ad:
	bI = X + -2
	if 1 < bI {
		h = h + 2
		X = bI
		goto bG
	}
	goto bK
s:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[175]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cU = *(*int32)(unsafe.Add(a, uint32(cT<<5|int32(uint32(bH)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(cU)>>(uint(bH)%32))&1 == 0 {
		i = h
		j = n
		goto b
	}
	goto ad
bH:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(cQ) <= 253 {
		goto s
	}
	i = h
	j = n
	goto b
ao:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[175]))))
	cY = *(*int32)(unsafe.Add(a, uint32(cX<<5|bM)+uint32(_consts[173])))
	if cY&bK == 0 {
		goto f
	}
	goto N
ap:
	Z = l0 + 72
	c = bO
	o = Y
	aa = bP
bL:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch ab + -216 {
	case 0, 1, 2, 3:
		E = c
		F = aa
		goto h
	case 4, 5, 6, 7:
		f = c
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = c
		r = ab
		s = o
		goto d
	case 39:
		goto bM
	default:
	}
	if ab != 0 {
		bQ = ab
		goto ae
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cZ))))
	switch c0 + -5 {
	default:
		f = c
		goto a
	case 1:
		aJ = c
		aK = aa
		goto G
	case 2:
		E = c
		F = aa
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = c
		aM = o
		goto H
	case 10:
		goto bN
	case 17, 19, 20, 21, 22:
		ai = c
		aj = o
		goto t
	case 18:
		goto bO
	case 24:
		k = c
		r = 0
		s = o
		goto d
	case 28:
		goto bP
	case 29:
		goto bQ
	}
bR:
	am = al
	goto w
I:
	bX = b - ak
	if 1 < bX {
		c = ak
		o = al
		aa = bX
		goto bL
	}
	goto bR
t:
	ak = ai + 2
	al = aj
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah
	return 0
bS:
	ah = d
	goto u
bT:
	ak = d + 2
	al = 19
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	return aM
h:
	if 4 <= uint32(F) {
		f = E
		goto a
	}
	return -2
G:
	if aK != 2 {
		f = aJ
		goto a
	}
	return -2
d:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[175]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dc = *(*int32)(unsafe.Add(a, uint32(db<<5|int32(uint32(bW)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(dc)>>(uint(bW)%32))&1 != 0 {
		ai = k
		aj = s
		goto t
	}
	f = k
	goto a
J:
	af = b - d
	if 1 < af {
		goto bU
	}
	am = 19
	goto w
bV:
	d = c + 6
	goto J
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bV + 2
	return 30
bW:
	bV = e
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bU + 2
	return 31
bX:
	bU = e
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bT + 2
	return 32
bY:
	aF = 41
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	switch ae + -216 {
	case 0, 1, 2, 3:
		E = e
		F = ad
		goto h
	case 4, 5, 6, 7:
		f = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = e
		r = ae
		s = aF
		goto d
	case 39:
		goto bZ
	default:
	}
	if ae != 0 {
		k = e
		r = ae
		s = aF
		goto d
	}
	aG = 41
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+c5))))
	switch c6 + -5 {
	default:
		f = e
		goto a
	case 1:
		aJ = e
		aK = ad
		goto G
	case 2:
		E = e
		F = ad
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = e
		aM = aG
		goto H
	case 10:
		goto bW
	case 17, 19, 20, 21, 22:
		ai = e
		aj = aG
		goto t
	case 18:
		goto bV
	case 24:
		k = e
		r = 0
		s = aG
		goto d
	case 28:
		goto bX
	case 29:
		goto b0
	}
bN:
	if o == 19 {
		ah = c
		goto u
	}
	bV = c
	goto af
bP:
	if o == 19 {
		ah = c
		goto u
	}
	bU = c
	goto ag
bQ:
	if o == 19 {
		ah = c
		goto u
	}
	bT = c
	goto ah
bO:
	A = c + 2
	if o == 18 {
		goto b1
	}
	if o != 41 {
		ak = A
		al = o
		goto I
	}
	d = A
	goto J
ae:
	k = c
	r = bQ
	s = o
	goto d
bM:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if !(uint32(c1) <= 253) {
		f = c
		goto a
	}
	bQ = 255
	goto ae
b1:
	aC = b - A
	if !(2 <= aC) {
		return -1
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if aD != 0 {
		goto b2
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ac))))
	bS = c2
b3:
	switch bS&255 + -5 {
	case 0:
		f = A
		goto a
	case 1:
		goto b4
	case 2:
		goto b5
	default:
		d = A
		goto J
	case 17, 19, 20, 21, 22:
		goto ai
	case 24:
		goto b6
	}
b2:
	switch base.I32_extend8_s(aD) + 40 {
	case 0, 1, 2, 3:
		bR = 7
		goto b7
	case 4, 5, 6, 7:
		goto b8
	default:
	case 39:
		goto b9
	}
ca:
	bR = 29
b7:
	aE = bR
aj:
	bS = aE
	goto b3
b9:
	if uint32(base.I32_extend8_s(ac)) <= 4294967293 {
		goto ca
	}
	aE = 0
	goto aj
b8:
	aE = 8
	goto aj
b5:
	if 4 <= uint32(aC) {
		f = A
		goto a
	}
	return -2
b4:
	if aC != 2 {
		f = A
		goto a
	}
	return -2
ai:
	e = c + 4
	ad = b - e
	if 1 < ad {
		goto bY
	}
	am = 41
	goto w
b6:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[175]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<5|int32(uint32(ac)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(c4)>>(uint(ac)%32))&1 == 0 {
		f = A
		goto a
	}
	goto ai
b0:
	bT = e
	goto ah
bZ:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 253 < uint32(c7) {
		f = e
		goto a
	}
	k = e
	r = 255
	s = aF
	goto d
bU:
	aH = 19
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch ag + -216 {
	case 0, 1, 2, 3:
		E = d
		F = af
		goto h
	case 4, 5, 6, 7:
		f = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = d
		r = ag
		s = aH
		goto d
	case 39:
		goto cb
	default:
	}
	if ag != 0 {
		k = d
		r = ag
		s = aH
		goto d
	}
	aI = 19
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+c8))))
	switch c9 + -5 {
	default:
		f = d
		goto a
	case 1:
		aJ = d
		aK = af
		goto G
	case 2:
		E = d
		F = af
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = d
		aM = aI
		goto H
	case 10, 28, 29:
		goto bS
	case 17, 19, 20, 21, 22:
		ai = d
		aj = aI
		goto t
	case 18:
		goto bT
	case 24:
		k = d
		r = 0
		s = aI
		goto d
	}
cb:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 253 < uint32(da) {
		f = d
		goto a
	}
	k = d
	r = 255
	s = aH
	goto d
}
func Fn9135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, aP, b, K, b4, am, b5, b6, aQ, aR, aS, aT, aU, p, an, aV int32
	var b7, b8, aW, b9, L, aX, ca, cb, cc, aY, cd, G, aZ, N, B, a0 int32
	var a1, a2, a3, a4, q, ao, a5, ce, cf, a6, cg, O, a7, ch, ci, cj int32
	var a8, ck, H, a9, P, C, ba, ap, bb, cl, cm, cn, bc, aq, bd, Q int32
	var ar, R, co, cp, cq, cr, be, bf, bg, t, as, cs, ct, S, bh, bi int32
	var cu, cv, bj, bk, bl, I, T, cw, bm, at, bn, u, bo, cx, cy, cz int32
	var bp, bq, br, A, au, av, cA, cB, cC, cD, bs, cE, bt, bu, g, U int32
	var D, aw, cF, cG, cH, cI, bv, bw, cJ, bx, v, w, l, by, ax, bz int32
	var cK, cL, cM, cN, bA, V, bB, cO, cP, cQ, bC, ay, bD, bE, x, az int32
	var n, aA, cR, cS, cT, cU, bF, cV, bG, bH, h, W, aB, cW, cX, cY int32
	var cZ, bI, bJ, c0, bK, i, j, y, bL, bM, bN, c1, bO, bP, c2, c3 int32
	var c4, X, bQ, bR, bS, Y, c, o, Z, aa, c5, c6, c7, bT, z, aC int32
	var ab, aD, c8, bU, aE, bV, c9, da, e, ac, aF, ad, aG, db, dc, dd int32
	var bW, bX, bY, d, ae, aH, af, aI, de, df, dg, k, r, s, dh, bZ int32
	var b0, di, aJ, aK, E, F, aL, aM, ag, ah, ai, aj, ak, b1, al, aN int32
	var f, J, b2, b3 int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	aO = l2 - l1
	if aO&1 == 0 {
		b = l2
		goto ak
	}
	aP = aO & -2
	if aP == 0 {
		goto al
	}
	b = l1 + aP
ak:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch K + -216 {
	case 0, 1, 2, 3:
		goto K
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto v
	case 39:
		goto am
	default:
	}
	if K == 0 {
		goto an
	}
v:
	bL = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bL))))
	bN = bL << (uint(bM) % 32)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[172]))))
	bO = 5
	bP = int32(uint32(bM)>>(uint(bO)%32)) << 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1<<(uint(bO)%32)|bP)+uint32(_consts[173])))
	if bN&c2 == 0 {
		goto ao
	}
	X = 18
L:
	bQ = 2
	bR = l1 + bQ
	bS = b - bR
	if bQ <= bS {
		goto ap
	}
	al = X
w:
	aN = 0 - al
M:
	return aN
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	return 15
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
N:
	X = 19
	goto L
K:
	if 4 <= b-l1 {
		goto f
	}
	return -2
an:
	am = -2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b5+72))))
	switch b6 + am {
	case 0:
		goto aq
	default:
		goto f
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto K
	case 7:
		goto au
	case 8, 19:
		goto O
	case 9:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 17:
		goto ay
	case 18:
		goto az
	case 20, 22:
		X = 18
		goto L
	case 21, 23, 24, 25:
		goto N
	case 27:
		goto v
	case 28:
		goto aA
	case 29:
		goto aB
	case 30:
		goto aC
	case 33:
		goto aD
	case 34:
		goto aE
	}
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(b4) {
		goto f
	}
	goto v
al:
	return -1
at:
	if 3 <= b-l1 {
		goto f
	}
	aN = am
	goto M
as:
	if b-l1 < 2 {
		aN = am
		goto M
	}
	goto f
ay:
	bE = 2
	x = l1 + bE
	az = b - x
	if bE <= az {
		goto aF
	}
	y = -1
g:
	return y
av:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 17
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 21
aC:
	bA = 2
	V = l1 + bA
	if bA <= b-V {
		goto aG
	}
	return -24
aB:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 23
ar:
	by = 2
	ax = l1 + by
	bz = b - ax
	if by <= bz {
		goto aH
	}
	return -26
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 25
aD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 38
aA:
	br = 2
	A = l1 + br
	au = b - A
	if br <= au {
		goto aI
	}
	l = -1
c:
	return l
O:
	bm = 2
	at = l1 + bm
	bn = b - at
	if bn < bm {
		J = at
		goto i
	}
	u = at
	bo = bn
aJ:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cx != 0 {
		J = u
		goto i
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cy))))
	switch cz + -9 {
	case 0:
		goto aK
	case 1, 12:
		goto P
	default:
		J = u
		goto i
	}
au:
	if l1+2 != b {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return -15
aq:
	ba = 2
	ap = l1 + ba
	if ba <= b-ap {
		goto aL
	}
	return -1
ax:
	a0 = 2
	a1 = l1 + a0
	a2 = -1
	a3 = b - a1
	if a3 < a0 {
		P = a2
		goto x
	}
	a4 = l0 + 72
	q = a1
	ao = a3
aM:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a5 + -216 {
	case 0, 1, 2, 3:
		goto Q
	case 4, 5, 6, 7:
		goto l
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto y
	case 39:
		goto aN
	default:
	}
	if a5 != 0 {
		goto y
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+cf))))
	switch a6 {
	case 0, 1, 8:
		goto l
	default:
	case 6:
		goto aO
	case 7:
		goto Q
	case 12, 13:
		goto aP
	}
y:
	H = q + 2
z:
	a9 = b - H
	if 1 < a9 {
		q = H
		ao = a9
		goto aM
	}
	P = a2
x:
	C = P
j:
	return C
aw:
	aQ = 2
	aR = l1 + aQ
	aS = -1
	aT = b - aR
	if aT < aQ {
		N = aS
		goto A
	}
	aU = l0 + 72
	p = aR
	an = aT
aQ:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aV + -216 {
	case 0, 1, 2, 3:
		goto R
	case 4, 5, 6, 7:
		goto m
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto B
	case 39:
		goto aR
	default:
	}
	if aV != 0 {
		goto B
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+b8))))
	switch aW {
	case 0, 1, 8:
		goto m
	default:
	case 6:
		goto aS
	case 7:
		goto R
	case 12, 13:
		goto aT
	}
B:
	G = p + 2
C:
	aZ = b - G
	if 1 < aZ {
		p = G
		an = aZ
		goto aQ
	}
	N = aS
A:
	B = N
k:
	return B
aT:
	L = p + 2
	if 12 == aW {
		goto aU
	}
	G = L
	goto C
aV:
	G = p + 4
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	B = 0
	goto k
R:
	if 4 <= uint32(an) {
		goto aW
	}
	B = -2
	goto k
aR:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if 253 < uint32(b7) {
		goto m
	}
	goto B
aS:
	if an == 2 {
		B = -2
		goto k
	}
	G = p + 3
	goto C
aW:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if b9&252 == 220 {
		goto aV
	}
	goto m
aU:
	if !(2 <= b-L) {
		B = -27
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	aX = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ca != 0 {
		N = aX
		goto A
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cb))))
	aY = (cc + -9) & 255
	if 22 <= uint32(aY) {
		N = aX
		goto A
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[174]))))
	B = cd
	goto k
aP:
	O = q + 2
	if 13 == a6 {
		goto aX
	}
	H = O
	goto z
aY:
	H = q + 4
	goto z
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	C = 0
	goto j
Q:
	if 4 <= uint32(ao) {
		goto aZ
	}
	C = -2
	goto j
aN:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if 253 < uint32(ce) {
		goto l
	}
	goto y
aO:
	if ao == 2 {
		C = -2
		goto j
	}
	H = q + 3
	goto z
aZ:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if cg&252 == 220 {
		goto aY
	}
	goto l
aX:
	if !(2 <= b-O) {
		C = -27
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	a7 = 0
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ch != 0 {
		P = a7
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ci))))
	a8 = (cj + -9) & 255
	if 22 <= uint32(a8) {
		P = a7
		goto x
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[174]))))
	C = ck
	goto j
aL:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bb != 0 {
		goto a0
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cl+72))))
	bd = cm
a1:
	Q = bd & 255
	if 29 < uint32(Q) {
		goto S
	}
	if int32(1)<<(uint(Q)%32)&557842656 != 0 {
		goto a2
	}
	if Q == 15 {
		goto a3
	}
	if Q != 16 {
		goto S
	}
	ar = l1 + 4
	R = -1
	if b-ar < 2 {
		I = R
		goto n
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if co != 0 {
		goto a4
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cp+72))))
	switch cq + -20 {
	case 0:
		goto a5
	default:
	case 2, 4:
		goto a6
	case 7:
		goto a7
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
a8:
	I = 0
n:
	T = I
D:
	return T
a0:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch bb + 40 {
	case 0, 1, 2, 3:
		bc = 7
		goto a9
	case 4, 5, 6, 7:
		goto ba
	default:
	case 39:
		goto bb
	}
bc:
	bc = 29
a9:
	aq = bc
T:
	bd = aq
	goto a1
bb:
	if uint32(cn) <= 4294967293 {
		goto bc
	}
	aq = 0
	goto T
ba:
	aq = 8
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
	return 0
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 29
a3:
	cw = Fn9138(m, l0, l1+4, b, l3)
	a = m.M
	return cw
a6:
	be = l1 + 6
	bf = b - be
	if bf < 2 {
		I = R
		goto n
	}
	bg = l0 + 72
	t = be
	as = bf
bd:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cs != 0 {
		goto o
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bg+ct))))
	if 30 < uint32(S) {
		goto o
	}
	if int32(1)<<(uint(S)%32)&20971520 != 0 {
		goto be
	}
	if int32(1)<<(uint(S)%32)&2098688 != 0 {
		goto U
	}
	if S != 30 {
		goto o
	}
	if uint32(as) < 4 {
		I = R
		goto n
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if bi != 0 {
		goto bf
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh))))
	bj = cu
bg:
	bk = bj & 255
	if 30 < uint32(bk) {
		goto U
	}
	if int32(1)<<(uint(bk)%32)&1075840512 != 0 {
		goto o
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	T = 16
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	T = 33
	goto D
a7:
	cr = Fn9158(m, l0, l1+6, b, l3)
	a = m.M
	T = cr
	goto D
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	goto a8
be:
	bl = as + -2
	if 1 < bl {
		t = t + 2
		as = bl
		goto bd
	}
	I = R
	goto n
bf:
	cv = Fn9108(m, bi, base.I32_extend8_s(bh))
	a = m.M
	bj = cv
	goto bg
P:
	bp = u + 2
	bq = bo + -2
	if 1 < bq {
		u = bp
		bo = bq
		goto aJ
	}
	J = bp
	goto i
aK:
	if u+2 == b {
		J = u
		goto i
	}
	goto P
aI:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch av + -216 {
	case 0, 1, 2, 3:
		goto V
	case 4, 5, 6, 7:
		goto E
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto F
	case 39:
		goto bh
	default:
	}
	if av == 0 {
		goto bi
	}
F:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[172]))))
	b2 = 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b2))))
	cE = *(*int32)(unsafe.Add(a, uint32(cD<<5|int32(uint32(bs)>>(uint(b2)%32))&28)+uint32(_consts[173])))
	if int32(uint32(cE)>>(uint(bs)%32))&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	l = w
	goto c
bj:
	g = bt
	U = bu
bk:
	D = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aw + -216 {
	case 0, 1, 2, 3:
		goto X
	case 4, 5, 6, 7:
		v = g
		w = D
		goto e
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto p
	case 39:
		goto bl
	default:
	}
	if aw != 0 {
		goto p
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cG))))
	switch cH + -6 {
	case 0:
		goto bm
	case 1:
		goto X
	default:
		v = g
		w = D
		goto e
	case 12:
		goto bn
	case 16, 18, 19, 20, 21:
		goto Y
	case 23:
		goto p
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
V:
	if uint32(au) < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
bp:
	if au != 2 {
		goto bq
	}
	l = -2
	goto c
W:
	bt = l1 + 4
	bu = b - bt
	if 2 <= bu {
		goto bj
	}
	l = -1
	goto c
bi:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cB+72))))
	switch cC + -6 {
	case 0:
		goto bp
	case 1:
		goto V
	default:
		goto E
	case 3, 4, 15, 24:
		v = A
		w = 22
		goto e
	case 16, 18:
		goto W
	case 23:
		goto F
	}
bh:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(cA) <= 253 {
		goto F
	}
	goto E
bq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
bo:
	l = -2
	goto c
bn:
	v = g + 2
	w = 28
	goto e
X:
	if 4 <= uint32(U) {
		v = g
		w = D
		goto e
	}
	l = -2
	goto c
bm:
	if U != 2 {
		v = g
		w = D
		goto e
	}
	l = -2
	goto c
br:
	l = -1
	goto c
Y:
	bx = U + -2
	if 1 < bx {
		g = g + 2
		U = bx
		goto bk
	}
	goto br
p:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[175]))))
	bv = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+bv))))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<5|int32(uint32(bw)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(cJ)>>(uint(bw)%32))&bv == 0 {
		v = g
		w = D
		goto e
	}
	goto Y
bl:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(cF) <= 253 {
		goto p
	}
	v = g
	w = D
	goto e
aH:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cK != 0 {
		goto q
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if cL != 93 {
		goto q
	}
	if 4 <= uint32(bz) {
		goto bs
	}
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	return 26
bs:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if cM != 0 {
		goto q
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if cN != 62 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	return 34
aG:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if bB != 0 {
		goto bt
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cO+72))))
	bD = cP
bu:
	switch bD&255 + -9 {
	case 0, 1, 2, 12, 23, 26, 27:
		goto bv
	default:
	case 6:
		goto bw
	case 24:
		goto bx
	case 25:
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	return 0
bt:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch bB + 40 {
	case 0, 1, 2, 3:
		bC = 7
		goto bz
	case 4, 5, 6, 7:
		goto bA
	default:
	case 39:
		goto bB
	}
bC:
	bC = 29
bz:
	ay = bC
Z:
	bD = ay
	goto bu
bB:
	if uint32(cQ) <= 4294967293 {
		goto bC
	}
	ay = 0
	goto Z
bA:
	ay = 8
	goto Z
bv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	return 24
by:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 37
bw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 35
bx:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 36
aF:
	n = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch aA + -216 {
	case 0, 1, 2, 3:
		goto aa
	case 4, 5, 6, 7:
		i = x
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto r
	case 39:
		goto bD
	default:
	}
	if aA != 0 {
		goto r
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cS+72))))
	switch cT + -6 {
	case 0:
		goto bE
	case 1:
		goto aa
	default:
		i = x
		j = n
	case 16, 18:
		goto ab
	case 23:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	y = j
	goto g
bF:
	h = bG
	W = bH
bG:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aB + -216 {
	case 0, 1, 2, 3:
		goto ac
	case 4, 5, 6, 7:
		i = h
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto s
	case 39:
		goto bH
	default:
	}
	if aB != 0 {
		goto s
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cX))))
	switch cY + -6 {
	case 0:
		goto bI
	case 1:
		goto ac
	default:
		i = h
		j = n
		goto b
	case 3, 4, 5, 15, 24, 26, 30:
		goto bJ
	case 16, 18, 19, 20, 21:
		goto ad
	case 23:
		goto s
	}
aa:
	if 4 <= uint32(az) {
		i = x
		j = n
		goto b
	}
	y = -2
	goto g
bE:
	if az != 2 {
		i = x
		j = n
		goto b
	}
	y = -2
	goto g
ab:
	bG = l1 + 4
	bH = b - bG
	if 2 <= bH {
		goto bF
	}
	y = -20
	goto g
r:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[172]))))
	b3 = 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b3))))
	cV = *(*int32)(unsafe.Add(a, uint32(cU<<5|int32(uint32(bF)>>(uint(b3)%32))&28)+uint32(_consts[173])))
	if int32(uint32(cV)>>(uint(bF)%32))&1 == 0 {
		i = x
		j = n
		goto b
	}
	goto ab
bD:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(cR) <= 253 {
		goto r
	}
	i = x
	j = n
	goto b
bJ:
	i = h
	j = 20
	goto b
ac:
	if 4 <= uint32(W) {
		i = h
		j = n
		goto b
	}
	y = -2
	goto g
bI:
	if W != 2 {
		i = h
		j = n
		goto b
	}
	y = -2
	goto g
bK:
	y = -20
	goto g
ad:
	bK = W + -2
	if 1 < bK {
		h = h + 2
		W = bK
		goto bG
	}
	goto bK
s:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[175]))))
	bI = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+bI))))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<5|int32(uint32(bJ)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(c0)>>(uint(bJ)%32))&bI == 0 {
		i = h
		j = n
		goto b
	}
	goto ad
bH:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32(cW) <= 253 {
		goto s
	}
	i = h
	j = n
	goto b
ao:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[175]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<5|bP)+uint32(_consts[173])))
	if c4&bN == 0 {
		goto f
	}
	goto N
ap:
	Y = l0 + 72
	c = bR
	o = X
	Z = bS
bL:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aa + -216 {
	case 0, 1, 2, 3:
		E = c
		F = Z
		goto h
	case 4, 5, 6, 7:
		f = c
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = c
		r = aa
		s = o
		goto d
	case 39:
		goto bM
	default:
	}
	if aa != 0 {
		bT = aa
		goto ae
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c5))))
	switch c6 + -5 {
	default:
		f = c
		goto a
	case 1:
		aJ = c
		aK = Z
		goto G
	case 2:
		E = c
		F = Z
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = c
		aM = o
		goto H
	case 10:
		goto bN
	case 17, 19, 20, 21, 22:
		ah = c
		ai = o
		goto t
	case 18:
		goto bO
	case 24:
		k = c
		r = 0
		s = o
		goto d
	case 28:
		goto bP
	case 29:
		goto bQ
	}
bR:
	al = ak
	goto w
I:
	b1 = b - aj
	if 1 < b1 {
		c = aj
		o = ak
		Z = b1
		goto bL
	}
	goto bR
t:
	aj = ah + 2
	ak = ai
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	return 0
bS:
	ag = d
	goto u
bT:
	aj = d + 2
	ak = 19
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	return aM
h:
	if 4 <= uint32(F) {
		f = E
		goto a
	}
	return -2
G:
	if aK != 2 {
		f = aJ
		goto a
	}
	return -2
d:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[175]))))
	bZ = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bZ))))
	di = *(*int32)(unsafe.Add(a, uint32(dh<<5|int32(uint32(b0)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(di)>>(uint(b0)%32))&bZ != 0 {
		ah = k
		ai = s
		goto t
	}
	f = k
	goto a
J:
	ae = b - d
	if 1 < ae {
		goto bU
	}
	al = 19
	goto w
bV:
	d = c + 6
	goto J
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bY + 2
	return 30
bW:
	bY = e
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bX + 2
	return 31
bX:
	bX = e
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bW + 2
	return 32
bY:
	aF = 41
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ad + -216 {
	case 0, 1, 2, 3:
		E = e
		F = ac
		goto h
	case 4, 5, 6, 7:
		f = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = e
		r = ad
		s = aF
		goto d
	case 39:
		goto bZ
	default:
	}
	if ad != 0 {
		k = e
		r = ad
		s = aF
		goto d
	}
	aG = 41
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Y+db))))
	switch dc + -5 {
	default:
		f = e
		goto a
	case 1:
		aJ = e
		aK = ac
		goto G
	case 2:
		E = e
		F = ac
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = e
		aM = aG
		goto H
	case 10:
		goto bW
	case 17, 19, 20, 21, 22:
		ah = e
		ai = aG
		goto t
	case 18:
		goto bV
	case 24:
		k = e
		r = 0
		s = aG
		goto d
	case 28:
		goto bX
	case 29:
		goto b0
	}
bN:
	if o == 19 {
		ag = c
		goto u
	}
	bY = c
	goto af
bP:
	if o == 19 {
		ag = c
		goto u
	}
	bX = c
	goto ag
bQ:
	if o == 19 {
		ag = c
		goto u
	}
	bW = c
	goto ah
bO:
	z = c + 2
	if o == 18 {
		goto b1
	}
	if o != 41 {
		aj = z
		ak = o
		goto I
	}
	d = z
	goto J
ae:
	k = c
	r = bT
	s = o
	goto d
bM:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if !(uint32(c7) <= 253) {
		f = c
		goto a
	}
	bT = 255
	goto ae
b1:
	aC = b - z
	if !(2 <= aC) {
		return -1
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aD != 0 {
		goto b2
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ab))))
	bV = c8
b3:
	switch bV&255 + -5 {
	case 0:
		f = z
		goto a
	case 1:
		goto b4
	case 2:
		goto b5
	default:
		d = z
		goto J
	case 17, 19, 20, 21, 22:
		goto ai
	case 24:
		goto b6
	}
b2:
	switch base.I32_extend8_s(aD) + 40 {
	case 0, 1, 2, 3:
		bU = 7
		goto b7
	case 4, 5, 6, 7:
		goto b8
	default:
	case 39:
		goto b9
	}
ca:
	bU = 29
b7:
	aE = bU
aj:
	bV = aE
	goto b3
b9:
	if uint32(base.I32_extend8_s(ab)) <= 4294967293 {
		goto ca
	}
	aE = 0
	goto aj
b8:
	aE = 8
	goto aj
b5:
	if 4 <= uint32(aC) {
		f = z
		goto a
	}
	return -2
b4:
	if aC != 2 {
		f = z
		goto a
	}
	return -2
ai:
	e = c + 4
	ac = b - e
	if 1 < ac {
		goto bY
	}
	al = 41
	goto w
b6:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[175]))))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[173])))
	if int32(uint32(da)>>(uint(ab)%32))&1 == 0 {
		f = z
		goto a
	}
	goto ai
b0:
	bW = e
	goto ah
bZ:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if 253 < uint32(dd) {
		f = e
		goto a
	}
	k = e
	r = 255
	s = aF
	goto d
bU:
	aH = 19
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch af + -216 {
	case 0, 1, 2, 3:
		E = d
		F = ae
		goto h
	case 4, 5, 6, 7:
		f = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = d
		r = af
		s = aH
		goto d
	case 39:
		goto cb
	default:
	}
	if af != 0 {
		k = d
		r = af
		s = aH
		goto d
	}
	aI = 19
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Y+de))))
	switch df + -5 {
	default:
		f = d
		goto a
	case 1:
		aJ = d
		aK = ae
		goto G
	case 2:
		E = d
		F = ae
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = d
		aM = aI
		goto H
	case 10, 28, 29:
		goto bS
	case 17, 19, 20, 21, 22:
		ah = d
		ai = aI
		goto t
	case 18:
		goto bT
	case 24:
		k = d
		r = 0
		s = aI
		goto d
	}
cb:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 253 < uint32(dg) {
		f = d
		goto a
	}
	k = d
	r = 255
	s = aH
	goto d
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b0, c, aD, aE, aF, aG, aH, aI, y, aJ, aK, z, b1, b2, S, b3 int32
	var T, U, b4, b5, aL, aM, b6, b7, b8, V, W, aN, b9, ca, h, aO int32
	var A, aP, aQ, B, cb, cc, X, cd, Y, Z, ce, cf, aR, aS, cg, ch int32
	var ci, aa, ab, aT, cj, ck, i, aU, aV, aW, aX, ac, cl, cm, cn, aY int32
	var co, C, D, ad, aZ, E, a0, a1, cp, cq, cr, a2, a3, cs, ct, a4 int32
	var cu, cv, cw, ae, cx, cy, F, a5, a6, G, cz, cA, af, cB, ag, ah int32
	var cC, cD, a7, a8, cE, cF, cG, ai, aj, a9, cH, cI, j, ba, bb, cJ int32
	var bc, ak, cK, cL, bd, be, bf, bg, cM, bh, cN, bi, al, cO, cP, cQ int32
	var e, o, k, am, an, bj, cR, ao, cS, bk, cT, bl, ap, cU, cV, bm int32
	var aq, cW, p, cX, bn, u, bo, q, bp, bq, H, br, I, ar, bs, cY int32
	var bt, bu, as, J, cZ, c0, c1, l, at, b, c2, K, c3, L, c4, bv int32
	var N, c5, au, s, bw, bx, by, bz, av, bA, bB, bC, aw, bD, bE, c6 int32
	var v, bF, t, c7, bG, w, bH, r, bI, bJ, O, bK, P, ax, bL, c8 int32
	var bM, bN, ay, Q, c9, da, db, n, az, x, bO, bP, d int32
	var dc, dd, de, aA, aB, bQ, bR, R, df, bS, bT, dg, bU, bV, dh, di int64
	var dj, dk, dl, dm, dn, aC, do, bW, bX, bY, bZ, dp, f, g int64
	b0 = m.G0
	c = b0 - 80
	m.G0 = c
	switch l2 + -37 {
	case 0:
		goto F
	default:
		d = 0
	case 28:
		goto G
	case 29:
		goto H
	case 30:
		goto I
	case 31:
		x = 16781478
		goto j
	case 33:
		goto J
	case 34, 66:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 40:
		goto N
	case 45:
		goto O
	case 46:
		goto P
	case 47:
		goto Q
	case 48:
		goto R
	case 49:
		goto S
	case 50:
		goto T
	case 51:
		goto U
	case 52:
		goto V
	case 53:
		goto W
	case 60:
		goto X
	case 61, 67:
		goto Y
	case 62:
		t = 131112
		goto n
	case 63:
		aH = 48
		goto u
	case 64:
		goto Z
	case 69:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 75:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 82:
		goto ai
	case 83:
		goto aj
	case 84:
		goto ak
	case 85:
		goto al
	}
a:
	m.G0 = c + 80
	return d
j:
	bO = Fn9384(m, l0, 100, x, l3, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	if bO != 0 {
		goto am
	}
	bP = 0
an:
	d = bP
	goto a
n:
	if t != 14 {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c7 != 0 {
		goto ap
	}
	bG = 16967237
aq:
	az = bG
v:
	x = az
	goto j
ae:
	t = 131115
	goto n
i:
	if b&3 == 0 {
		s = b
		goto k
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c2 != 0 {
		goto ar
	}
	bF = b - b
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bF
	d = b
	goto a
l:
	if p != 14 {
		goto at
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cX != 0 {
		goto au
	}
	bn = 16967237
av:
	at = bn
w:
	b = at
	goto i
aw:
	p = aD | 131072
	goto l
c:
	if l5 != 0 {
		goto ax
	}
	am = o
ay:
	if am == 95 {
		goto az
	}
	if am != 45 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	an = 16
	bj = c + an
	cR = m.G0
	ao = cR - an
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bj
	cS = Fn9516(m, l0, 100, 16922194, bj)
	a = m.M
	m.G0 = ao + an
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS
	d = l0
	goto a
b:
	o = e
	k = 2
	g = f
	goto c
aB:
	dp = base.I64_rem_s(R, int64(100))
	e = aV
	f = dp
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17031056
	goto a
W:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = 17038680
	goto a
al:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = 17038680
	goto a
V:
	bY = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bZ = bY + 1900
	if 8100 <= bY {
		goto aE
	}
	o = 48
	k = 4
	g = bZ
	goto c
ak:
	do = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bW = base.I64_rem_s(do+1900, int64(100))
	bX = bW >> 63
	e = 48
	f = bW ^ bX - bX
	goto b
U:
	t = 131114
	goto n
aj:
	t = 131113
	goto n
o:
	o = 48
	k = 1
	g = aC
	goto c
ai:
	dn = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	aC = dn
	goto o
S:
	F = 53
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	G = 7
	cz = base.I32_rem_u_s(a6+6, G)
	cA = base.I32_div_u_s(a5-cz+G, G)
	af = a6 - a5
	cB = base.I32_rem_u_s(af+369, G)
	ag = cA + base.B2i32(uint32(cB) < 3)
	if ag == F {
		goto aF
	}
	if ag != 0 {
		j = ag
		goto d
	}
	ah = 52
	cC = base.I32_rem_u_s(af+6, int32(7))
	switch cC + -4 {
	case 0:
		goto p
	case 1:
		goto aG
	default:
		j = ah
	}
d:
	ba = j
aH:
	e = 48
	f = base.I64_extend_i32_u(ba)
	goto b
T:
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ae = 7
	cx = base.I32_rem_u_s(cw+6, ae)
	cy = base.I32_div_u_s(cv-cx+ae, ae)
	e = 48
	f = base.I64_extend_i32_u(cy)
	goto b
R:
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	a4 = 7
	cu = base.I32_div_u_s(cs-ct+a4, a4)
	e = 48
	f = base.I64_extend_i32_u(cu)
	goto b
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if a2 != 0 {
		goto aI
	}
	a3 = 7
aJ:
	aC = base.I64_extend_i32_s(a3)
	goto o
Q:
	x = 16956822
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17038675
	goto a
P:
	dm = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	e = 48
	f = dm
	goto b
af:
	co = m.G0
	C = co - 16
	m.G0 = C
	bU = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(D) < 12 {
		bV = bU
		a1 = D
		goto aK
	}
	ad = 12
	aZ = base.I32_div_s(D, ad)
	E = D - aZ*ad
	if E < 0 {
		goto aL
	}
	a0 = E
aM:
	bV = base.I64_extend_i32_s(aZ+E>>31) + bU
	a1 = a0
aK:
	dh = Fn9378(m, bV, C+12)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cq = Fn9379(m, a1, cp)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	di = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	dj = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	dk = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = C + 16
	dl = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	aC = dk + (dh + base.I64_extend_i32_s(cq) + base.I64_extend_i32_s(cr+-1)*86400 + di*3600 + dj*60) - dl
	goto o
O:
	x = 16964977
	goto j
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < cn {
		goto aN
	}
	aY = 131110
aO:
	p = aY
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17038673
	goto a
N:
	dg = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	e = 48
	f = dg
	goto b
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = 48
	f = base.I64_extend_i32_s(cm + 1)
	goto b
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	o = 48
	k = 3
	g = base.I64_extend_i32_s(cl + 1)
	goto c
M:
	aW = 48
	aX = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 0 {
		goto aP
	}
	o = aW
	k = aX
	g = 12
	goto c
L:
	df = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	e = 48
	f = df
	goto b
K:
	aA = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	aB = aA + 1900
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if 2 < aI {
		goto aQ
	}
	y = 53
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	z = 7
	b1 = base.I32_rem_u_s(aK+6, z)
	b2 = base.I32_div_u_s(aJ-b1+z, z)
	S = aK - aJ
	b3 = base.I32_rem_u_s(S+369, z)
	T = b2 + base.B2i32(uint32(b3) < 3)
	if T == y {
		goto aR
	}
	if T != 0 {
		h = T
		goto e
	}
	U = 52
	b4 = base.I32_rem_u_s(S+6, int32(7))
	switch b4 + -4 {
	case 0:
		goto q
	case 1:
		goto aS
	default:
		h = U
	}
e:
	aO = h
aT:
	if aO == 1 {
		goto aU
	}
	bQ = aA + 1899
aV:
	R = bQ
x:
	aV = 48
	if l2 == 103 {
		goto aB
	}
	o = aV
	k = 4
	g = R
	goto c
J:
	x = 16933361
	goto j
u:
	de = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	e = aH
	f = de
	goto b
Z:
	aH = 95
	goto u
I:
	dc = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	dd = base.I64_div_s(dc+1900, int64(100))
	e = 48
	f = dd
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aG) <= 11 {
		goto aW
	}
	b = 17003085
	goto i
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aF) <= 11 {
		goto aX
	}
	b = 17003085
	goto i
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(aE) <= 6 {
		goto aY
	}
	b = 17003085
	goto i
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(aD) <= 6 {
		goto aw
	}
	b = 17003085
	goto i
aY:
	p = aE + 131079
	goto l
aX:
	p = aF + 131086
	goto l
aW:
	p = aG + 131098
	goto l
aQ:
	if uint32(aI) < 361 {
		R = aB
		goto x
	}
	A = 53
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	B = 7
	cb = base.I32_rem_u_s(aQ+6, B)
	cc = base.I32_div_u_s(aP-cb+B, B)
	X = aQ - aP
	cd = base.I32_rem_u_s(X+369, B)
	Y = cc + base.B2i32(uint32(cd) < 3)
	if Y == A {
		goto aZ
	}
	if Y != 0 {
		i = Y
		goto f
	}
	Z = 52
	ce = base.I32_rem_u_s(X+6, int32(7))
	switch ce + -4 {
	case 0:
		goto r
	case 1:
		goto a0
	default:
		i = Z
	}
f:
	aU = i
a1:
	if aU == 1 {
		goto a2
	}
	bR = aB
a3:
	R = bR
	goto x
aR:
	b8 = base.I32_rem_u_s(S+371, int32(7))
	switch b8 + -3 {
	case 0:
		goto a4
	case 1:
		h = y
		goto e
	default:
	}
y:
	h = 1
	goto e
q:
	aO = 53
	goto aT
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aL = base.I32_rem_s(b5, int32(400))
	if aL&3 != 1 {
		h = U
		goto e
	}
	aM = (aL + 1899) & 65535
	b6 = base.I32_rem_u_s(aM, int32(400))
	b7 = base.I32_rem_u_s(aM, int32(100))
	if b7 != 0 {
		goto q
	}
	if b6 != 0 {
		h = U
		goto e
	}
	goto q
a4:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < V {
		goto a5
	}
	W = V
a6:
	if W&3 != 0 {
		goto y
	}
	aN = W + 1900
	b9 = base.I32_rem_s(aN, int32(400))
	ca = base.I32_rem_s(aN, int32(100))
	if ca != 0 {
		h = y
		goto e
	}
	if b9 == 0 {
		h = y
		goto e
	}
	goto y
a5:
	W = V + -2000
	goto a6
aU:
	bQ = aB
	goto aV
aZ:
	ci = base.I32_rem_u_s(X+371, int32(7))
	switch ci + -3 {
	case 0:
		goto a7
	case 1:
		i = A
		goto f
	default:
	}
z:
	i = 1
	goto f
r:
	aU = 53
	goto a1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aR = base.I32_rem_s(cf, int32(400))
	if aR&3 != 1 {
		i = Z
		goto f
	}
	aS = (aR + 1899) & 65535
	cg = base.I32_rem_u_s(aS, int32(400))
	ch = base.I32_rem_u_s(aS, int32(100))
	if ch != 0 {
		goto r
	}
	if cg != 0 {
		i = Z
		goto f
	}
	goto r
a7:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aa {
		goto a8
	}
	ab = aa
a9:
	if ab&3 != 0 {
		goto z
	}
	aT = ab + 1900
	cj = base.I32_rem_s(aT, int32(400))
	ck = base.I32_rem_s(aT, int32(100))
	if ck != 0 {
		i = A
		goto f
	}
	if cj == 0 {
		i = A
		goto f
	}
	goto z
a8:
	ab = aa + -2000
	goto a9
a2:
	bR = aA + 1901
	goto a3
aP:
	bS = base.I64_extend_i32_s(ac)
	if 12 < ac {
		goto ba
	}
	bT = bS
bb:
	o = aW
	k = aX
	g = bT
	goto c
ba:
	bT = bS + -12
	goto bb
aN:
	aY = 131111
	goto aO
aL:
	a0 = E + ad
	goto aM
aI:
	a3 = a2
	goto aJ
aF:
	cG = base.I32_rem_u_s(af+371, int32(7))
	switch cG + -3 {
	case 0:
		goto bc
	case 1:
		j = F
		goto d
	default:
	}
A:
	j = 1
	goto d
p:
	ba = 53
	goto aH
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	a7 = base.I32_rem_s(cD, int32(400))
	if a7&3 != 1 {
		j = ah
		goto d
	}
	a8 = (a7 + 1899) & 65535
	cE = base.I32_rem_u_s(a8, int32(400))
	cF = base.I32_rem_u_s(a8, int32(100))
	if cF != 0 {
		goto p
	}
	if cE != 0 {
		j = ah
		goto d
	}
	goto p
bc:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < ai {
		goto bd
	}
	aj = ai
be:
	if aj&3 != 0 {
		goto A
	}
	a9 = aj + 1900
	cH = base.I32_rem_s(a9, int32(400))
	cI = base.I32_rem_s(a9, int32(100))
	if cI != 0 {
		j = F
		goto d
	}
	if cH == 0 {
		j = F
		goto d
	}
	goto A
bd:
	aj = ai + -2000
	goto be
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bZ
	bb = c + 48
	cJ = m.G0
	bc = 16
	ak = cJ - bc
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bb
	cK = Fn9516(m, l0, 100, 16922016, bb)
	a = m.M
	m.G0 = ak + bc
	*(*int32)(unsafe.Add(a, uint32(l1))) = cK
	d = l0
	goto a
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	be = 3600
	bf = base.I32_div_s(bd, be)
	bg = 100
	cM = base.I32_div_s(base.I32_extend16_s(bd-bf*be), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bf*bg + base.I32_extend16_s(cM)
	bh = c + 64
	cN = m.G0
	bi = 16
	al = cN - bi
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bh
	cO = Fn9516(m, l0, bg, 16932974, bh)
	a = m.M
	m.G0 = al + bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = cO
	d = l0
	goto a
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	b = cQ
	goto i
aA:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cV = m.G0
	bm = 16
	aq = cV - bm
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c
	cW = Fn9516(m, l0, 100, 16922003, c)
	a = m.M
	m.G0 = aq + bm
	*(*int32)(unsafe.Add(a, uint32(l1))) = cW
	d = l0
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	bk = c + 32
	cT = m.G0
	bl = 16
	ap = cT - bl
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bk
	cU = Fn9516(m, l0, 100, 16922010, bk)
	a = m.M
	m.G0 = ap + bl
	*(*int32)(unsafe.Add(a, uint32(l1))) = cU
	d = l0
	goto a
ax:
	am = l5
	goto ay
at:
	u = p >> 16
	bo = 65535
	q = p & bo
	if q != bo {
		goto B
	}
	if 5 < u {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4+u<<2)))
	if bp != 0 {
		goto bf
	}
	bq = 16974475
bg:
	at = bq
	goto w
au:
	bn = 16980467
	goto av
B:
	H = 17038680
	switch u + -1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
		l = H
	case 3:
		goto bj
	case 4:
		goto bk
	}
g:
	at = l
	goto w
bf:
	bq = bp + 8
	goto bg
C:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cZ == 0 {
		l = J
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l4+u<<2)))
	c1 = Fn9396(m, J, c0)
	a = m.M
	l = c1
	goto g
s:
	if q == 0 {
		as = I
		goto bl
	}
	ar = I
	bs = q
bm:
	cY = Fn9540(m, ar)
	a = m.M
	bt = ar + cY + 1
	bu = bs + -1
	if bu != 0 {
		ar = bt
		bs = bu
		goto bm
	}
	as = bt
bl:
	if u == 1 {
		l = as
		goto g
	}
	J = as
	goto C
bk:
	if 3 < uint32(q) {
		l = H
		goto g
	}
	I = 19553984
	goto s
bj:
	br = 17038680
	if q == 0 {
		J = br
		goto C
	}
	l = br
	goto g
bi:
	if 49 < uint32(q) {
		l = H
		goto g
	}
	I = 19553664
	goto s
bh:
	if 1 < uint32(q) {
		l = H
		goto g
	}
	I = 19553654
	goto s
m:
	bF = v - b
	goto as
k:
	bw = s + -5
	bx = s + -4
bn:
	by = 4
	bz = bw + by
	av = bx + by
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	bB = -2139062144
	if (16843008-bA|bA)&bB == bB {
		bw = bz
		bx = av
		goto bn
	}
	bC = bz
	aw = av
bo:
	bD = 1
	bE = bC + bD
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c6 != 0 {
		bC = bE
		aw = aw + bD
		goto bo
	}
	v = bE
	goto m
ar:
	K = b + 1
	if K&3 == 0 {
		s = K
		goto k
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c3 == 0 {
		v = K
		goto m
	}
	L = b + 2
	if L&3 == 0 {
		s = L
		goto k
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c4 == 0 {
		v = L
		goto m
	}
	bv = 3
	N = b + bv
	if N&bv == 0 {
		s = N
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c5 == 0 {
		v = N
		goto m
	}
	au = b + 4
	if au&3 != 0 {
		v = au
		goto m
	}
	s = au
	goto k
ao:
	w = t >> 16
	bH = 65535
	r = t & bH
	if r != bH {
		goto D
	}
	if 5 < w {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l4+w<<2)))
	if bI != 0 {
		goto bp
	}
	bJ = 16974475
bq:
	az = bJ
	goto v
ap:
	bG = 16980467
	goto aq
D:
	O = 17038680
	switch w + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
		n = O
	case 3:
		goto bt
	case 4:
		goto bu
	}
h:
	az = n
	goto v
bp:
	bJ = bI + 8
	goto bq
E:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c9 == 0 {
		n = Q
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4+w<<2)))
	db = Fn9396(m, Q, da)
	a = m.M
	n = db
	goto h
t:
	if r == 0 {
		ay = P
		goto bv
	}
	ax = P
	bL = r
bw:
	c8 = Fn9540(m, ax)
	a = m.M
	bM = ax + c8 + 1
	bN = bL + -1
	if bN != 0 {
		ax = bM
		bL = bN
		goto bw
	}
	ay = bM
bv:
	if w == 1 {
		n = ay
		goto h
	}
	Q = ay
	goto E
bu:
	if 3 < uint32(r) {
		n = O
		goto h
	}
	P = 19553984
	goto t
bt:
	bK = 17038680
	if r == 0 {
		Q = bK
		goto E
	}
	n = bK
	goto h
bs:
	if 49 < uint32(r) {
		n = O
		goto h
	}
	P = 19553664
	goto t
br:
	if 1 < uint32(r) {
		n = O
		goto h
	}
	P = 19553654
	goto t
am:
	bP = l0
	goto an
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, b, J, i, c, v, K, L, o, al, w, x, y, N, g, am int32
	var O, an, e, ao, ap, aq, ar, z, h, P, A, Q, j, as, R, S int32
	var k, at, T, au, av, aw, U, B, C, D, E, F, V, W, l, d int32
	var G, X, ax, p, ay, az, Y, Z, f, s, aa, ab, ac, H, n, t int32
	var q, ad, r, ae, u, I, af, ag, ah, ai, aA, aj int32
	var aB int64
	ak = m.G0
	b = ak - 128
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	aj = 0
g:
	m.G0 = b + 128
	return aj
f:
	J = l1 + -1
	i = l2
	c = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == 37 {
		goto i
	}
	if v == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(v)
	ae = i
	u = c + 1
k:
	if uint32(u) < uint32(l1) {
		i = ae + 1
		c = u
		goto h
	}
	I = u
	af = l1 + -1
l:
	if I == l1 {
		goto m
	}
	ag = I
n:
	ah = 0
	ai = ag
o:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+ai))) = uint8(aA)
	aj = ah
	goto g
j:
	ah = c
	ai = c
	goto o
i:
	K = 0
	L = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch o + -45 {
	case 0, 3:
		goto p
	case 1, 2:
		w = o
		x = K
		y = L
		goto c
	default:
	}
	if o != 95 {
		w = o
		x = K
		y = L
		goto c
	}
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	w = al
	x = o
	y = 2
c:
	N = w & 255
	g = i + y + base.B2i32(N == 43)
	am = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32(am+-48) {
		goto q
	}
	O = b + 12
	an = m.G0
	e = an - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn9520(m, e, 0)
	a = m.M
	aB = Fn9522(m, e, 10, 1, 4294967295)
	a = m.M
	if O == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(O))) = g + (ao - ap) + aq
r:
	m.G0 = e + 128
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = base.I32_wrap_i64(aB)
	h = ar
s:
	P = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = A + -67
	if 22 < uint32(Q) {
		j = P
		goto a
	}
	if int32(1)<<(uint(Q)%32)&4194329 == 0 {
		j = P
		goto a
	}
	if z != 0 {
		j = z
		goto a
	}
	j = base.B2i32(h != g)
a:
	switch A + -69 {
	case 0, 10:
		goto t
	default:
		R = h
		S = A
	}
u:
	k = Fn9382(m, b+16, b+124, base.I32_extend8_s(S), l3, l4, x)
	a = m.M
	if k == 0 {
		I = c
		af = J
		goto l
	}
	if j != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = c
	t = k
	q = at
b:
	ad = l1 - n
	if uint32(q) < uint32(ad) {
		goto w
	}
	r = ad
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if r == 0 {
		goto y
	}
	base.MemoryCopy(m, l0+n, t, r)
y:
	ae = R
	u = r + n
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	z = 0
	h = g
	goto s
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	R = h + 1
	S = as
	goto u
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch T + -43 {
	case 0, 2:
		goto z
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	U = T
	B = k
	C = au
A:
	if U&255 != 48 {
		l = B
		d = C
		goto d
	}
	D = B
	E = C
B:
	F = D + 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(V+-48) <= 9 {
		goto C
	}
	l = D
	d = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	G = 0
D:
	X = G + 1
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l+G))))
	if uint32(ax+-48) < 10 {
		G = X
		goto D
	}
	if uint32(d) < uint32(j) {
		goto E
	}
	p = d
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if -1900 <= ay {
		goto G
	}
	Z = 45
H:
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(Z)
	f = c + 1
	s = p + -1
e:
	if uint32(s) <= uint32(d) {
		n = f
		t = l
		q = d
		goto b
	}
	if uint32(l1) <= uint32(f) {
		n = f
		t = l
		q = d
		goto b
	}
	aa = s + (d ^ -1)
	ab = J - f
	if uint32(aa) < uint32(ab) {
		goto I
	}
	ac = ab
J:
	H = ac + 1
	if H == 0 {
		goto K
	}
	base.MemoryFill(m, l0+f, int32(48), H)
K:
	n = H + f
	t = l
	q = d
	goto b
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	U = aw
	B = k + 1
	C = av + -1
	goto A
L:
	l = F
	d = W
	goto d
C:
	W = E + -1
	if V == 48 {
		D = F
		E = W
		goto B
	}
	goto L
E:
	p = j
	goto F
G:
	if N != 43 {
		f = c
		s = p
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if az == 67 {
		goto M
	}
	Y = 5
N:
	if uint32(d^-1+p+X) < uint32(Y) {
		f = c
		s = p
		goto e
	}
	Z = 43
	goto H
M:
	Y = 3
	goto N
I:
	ac = aa
	goto J
w:
	r = q
	goto x
m:
	ag = af
	goto n
}
func Fn9505(m *base.Module) {
	return
}
