//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54"
	"math"
	"unsafe"
)

func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = Fn4244(m, ac, s, l2, F, 20153256, F, 3, F, F, d+8)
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
	Fn4116(m, dn, 16946906)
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
	if N != 20198636 {
		goto S
	}
	aR = 16920033
T:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(o))) = 16784489
	de = Fn4103(m, db, 16847981, o)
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
	if w != 20198636 {
		goto V
	}
	aE = 16920033
W:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(n))) = 16784489
	c0 = Fn4103(m, cX, 16847981, n)
	a = m.M
	m.G0 = n + 16
	b = -1
	goto a
U:
	e = Fn3114(m, w, d+20)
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
	Fn4116(m, c7, 16867040)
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
	f = Fn3114(m, N, d+4)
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
	Fn4116(m, dl, 16867040)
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
	Fn2144(m, al)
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
	Fn4116(m, dt, 16904849)
	a = m.M
	b = -1
	goto a
aj:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto am
	}
	bb = 16791938
an:
	Fn4116(m, dr, bb)
	a = m.M
	b = -1
	goto a
am:
	bb = 16791971
	goto an
ak:
	if k|z == 0 {
		goto ao
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto ap
	}
	br = 16791938
aq:
	Fn4116(m, dJ, br)
	a = m.M
	b = -1
	goto a
al:
	bd = -1
	g = Fn3093(m, c, k, z)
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
	if dv != 20154224 {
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
	dy = Fn516(m, g, h+20, R)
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
	dE = Fn4103(m, dD, 16856033, h)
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
	Fn2144(m, g)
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
	Fn2144(m, p)
	a = m.M
	b = an
	goto a
ar:
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if !(am <= 2147483630-bk) {
		Fn515(m, h+20)
		a = m.M
		dF = Fn4137(m)
		a = m.M
		p = dF
		goto h
	}
	dG = Fn644(m, l0, bk+am)
	a = m.M
	if !(-1 < dG) {
		Fn515(m, h+20)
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
	Fn515(m, h+20)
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
	v = Fn507(m, c)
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
	dZ = Fn4118(m, bF, dW)
	a = m.M
	if dZ != 0 {
		goto ay
	}
	b = -1
	goto a
ap:
	br = 16791971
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
	d6 = Fn516(m, c, d+20, 284)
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
	Fn2144(m, T)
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
	Fn4116(m, d0, 16790865)
	a = m.M
	b = -1
	goto a
av:
	if -1 < i {
		goto aD
	}
	goto z
au:
	bu = Fn1656(m, v)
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
	dP = Fn4118(m, bw, dO)
	a = m.M
	if dP == dN {
		goto f
	}
	Fn4109(m, ao)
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
	Fn2144(m, v)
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
	dT = Fn4108(m, ao, bt, 16871016, S)
	a = m.M
	goto f
aG:
	bx = -2147483648
	goto aH
aE:
	d1 = Fn644(m, l0, i)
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
	if bP == 20187664 {
		goto aI
	}
	if bP != 20216096 {
		goto l
	}
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eb = Fn644(m, l0, ar)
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
	d7 = Fn644(m, l0, bM)
	a = m.M
	if 0 <= d7 {
		goto aK
	}
	aq = -1
B:
	Fn515(m, d+20)
	a = m.M
	b = aq
	goto a
aK:
	bN = -1
	bO = 20
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+bO)))
	d9 = Fn2004(m, d8, d+bO, bM, 67)
	a = m.M
	if !(d9 <= bN) {
		aq = 0
		goto B
	}
	ea = Fn644(m, l0, 0)
	a = m.M
	aq = bN
	goto B
l:
	j = Fn571(m, c)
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
	ev = Fn4118(m, ce, es)
	a = m.M
	if ev == 0 {
		b = cb
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	ez = Fn4103(m, ey, 16784426, d)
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
	if eg == 20189268 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eh == 0 {
		goto l
	}
	bT = 0
	ei = Fn644(m, l0, bT)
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
	Fn4147(m, 16960771, 604)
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
	er = Fn644(m, l0, 0)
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
	Fn4116(m, eq, 17038282)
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
	bW = Fn507(m, B)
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
	Fn2144(m, q)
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
	Fn4147(m, 16960771, 604)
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
	Fn4116(m, eI, 17038282)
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
	Fn2144(m, l)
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
	eV = Fn4118(m, cI, eS)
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
	Fn2144(m, ab)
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
	Fn2144(m, j)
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
	ck = Fn507(m, l)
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
	Fn2144(m, r)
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
	eN = Fn644(m, l0, aa)
	a = m.M
	if eN < 0 {
		goto p
	}
	goto H
	goto H
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	dU = Fn4103(m, dT, 16948304, c)
	a = m.M
b:
	b = -1
a:
	m.G0 = c + 96
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	dS = Fn4103(m, dR, 17046514, c+16)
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
	dF = Fn4118(m, bp, dC)
	a = m.M
	if dF == 0 {
		goto O
	}
	R = 20162216
	S = 17046556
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
	Fn2144(m, B)
	a = m.M
f:
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	dQ = Fn4103(m, dP, S, c+32)
	a = m.M
	goto b
P:
	bm = 0
	dB = Fn1353(m, D, l1, 1)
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
	bi = Fn1653(m, l2, z+12)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dr == 0 {
		A = bi
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ds, 16900847)
	a = m.M
	A = bi
n:
	if A != -1 {
		goto Q
	}
	du = Fn4117(m)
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
	Fn4116(m, dA, 16798968)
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
	di = Fn4103(m, dh, 17046556, c+48)
	a = m.M
	goto b
B:
	bf = -1
	bg = Fn2163(m, l2)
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
	Fn4116(m, de, 16798968)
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
	D = Fn1341(m, l2)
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
	Fn4116(m, cZ, 16798968)
	a = m.M
	goto b
D:
	e = Fn507(m, l2)
	a = m.M
	if e == 0 {
		goto ae
	}
	if e != 0 {
		goto af
	}
	Fn4147(m, 16960771, 816)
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
	Fn2144(m, e)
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
	Fn4116(m, cT, 16798968)
	a = m.M
	goto b
K:
	g = Fn507(m, l2)
	a = m.M
	if g == 0 {
		goto ak
	}
	if g != 0 {
		goto al
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, g)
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
	Fn4116(m, cG, 16798968)
	a = m.M
	goto b
F:
	f = Fn507(m, l2)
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
	Fn4147(m, 16960771, 1635)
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
	Fn2144(m, f)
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
	Fn4116(m, ct, 16798968)
	a = m.M
	goto b
L:
	h = Fn507(m, l2)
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
	Fn4147(m, 16960771, 1591)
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
	Fn2144(m, h)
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
	Fn4116(m, ch, 16798968)
	a = m.M
	goto b
C:
	d = Fn507(m, l2)
	a = m.M
	if d == 0 {
		goto aD
	}
	if d != 0 {
		goto aE
	}
	Fn4147(m, 16960771, 763)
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
	Fn2144(m, d)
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
	Fn4116(m, b5, 16798968)
	a = m.M
	goto b
H:
	p = Fn507(m, l2)
	a = m.M
	if p == 0 {
		goto aK
	}
	bJ = m.G0
	u = bJ - 16
	m.G0 = u
	U = Fn1653(m, p, u+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bK == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bL, 16900847)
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
	Fn2144(m, p)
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
	Fn4116(m, bR, 16798968)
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
		Fn4116(m, bV, 16951298)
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
		Fn4116(m, bX, 16791257)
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
	Fn4116(m, bZ, 16900796)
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
	al = Fn507(m, h)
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
	Fn2144(m, j)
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
	cb = Fn1664(m, j, r+an, an, J, J, J)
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
		Fn4116(m, cl, 16951298)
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
	cn = Fn1664(m, f, v+ay, ay, az, aA, az)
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
		Fn4116(m, cw, 16951298)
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
	Fn4116(m, cA, 16803312)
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
		Fn4116(m, cJ, 16951298)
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
		Fn4116(m, cL, 16803357)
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
	Fn4116(m, cM, 16803430)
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
	if a9 == 20158236 {
		goto a8
	}
	c2 = Fn2627(m, a9, 20158236)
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
	Fn4116(m, c9, 16798968)
	a = m.M
	goto b
a9:
	o = Fn974(m, l2)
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
	Fn2144(m, o)
	a = m.M
A:
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = dZ
	*(*float64)(unsafe.Add(a, uint32(i))) = d0
	goto k
be:
	c3 = Fn4117(m)
	a = m.M
	if c3 != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(i))) = -4616189618054758400
		goto k
	}
	d1 = Fn1341(m, l2)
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
		dl = Fn4103(m, dk, 17046514, c+64)
		a = m.M
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dm)
	b = 0
	goto a
m:
	dt = Fn1657(m, l2)
	a = m.M
	A = dt
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	b = 0
	goto a
O:
	bq = 17046514
	br = 20162240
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
	dJ = Fn4118(m, bu, dG)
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
	dN = Fn4118(m, bx, dK)
	a = m.M
	if dN == 0 {
		goto b
	}
	R = br
	S = bq
	goto l
}
func Fn2216(m *base.Module, l0 int32) {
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
	H = Fn2294(m, b+48, b+128, 65)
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))))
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[9]))))
	if bF == 0 {
		goto b
	}
T:
	aO = d
	l = 0
U:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))))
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
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))))
	if bH == 0 {
		goto b
	}
V:
	aR = d
	n = 0
W:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))))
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
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))))
	if bJ == 0 {
		goto b
	}
X:
	aU = d
	o = 0
Y:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))))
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
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	if bL == 0 {
		goto b
	}
Z:
	aX = d
	p = 0
aa:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))))
	if bN == 0 {
		goto d
	}
ab:
	a0 = d
	q = 0
ac:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[19]))))
	if bP == 0 {
		goto d
	}
ad:
	a3 = d
	r = 0
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[21]))))
	if bR == 0 {
		goto d
	}
af:
	s = 0
	a6 = d
ag:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))))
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
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	if bu != 0 {
		goto ai
	}
	Fn2216(m, 20205384)
	a = m.M
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[25]))
	if bv != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	if bw != 0 {
		goto aj
	}
	Fn2216(m, 20205344)
	a = m.M
aj:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	if by == bx {
		goto k
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	if bA < bz {
		goto j
	}
	bB = 0
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aB + 1
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	if bC < aB {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aA
	Fn2217(m, 17052964, 17057740, aA)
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
	ay = Fn2294(m, b+48, b+128, 65)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = a9
	ba = b + 44
	bU = m.G0
	c = bU - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn12665(m, c, 0)
	a = m.M
	cu = Fn12667(m, c, 10, 1, 2147483648)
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
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26]))) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))) = C
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b9 != 0 {
		goto av
	}
	Fn2216(m, 20205384)
	a = m.M
av:
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	if ca != 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, _consts[26]))
	if cb != 0 {
		goto aw
	}
	Fn2216(m, 20205344)
	a = m.M
aw:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	if cd == cc {
		goto q
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	if cf < ce {
		goto p
	}
	cg = 0
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bj + 1
	ch = *(*int32)(unsafe.Add(a, _consts[28]))
	if ch < bj {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b
	Fn2217(m, 17052964, 17057289, b)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if C < b5 {
		ab = 30
		goto n
	}
	goto e
at:
	b4 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	if ck != 0 {
		goto aI
	}
	Fn2216(m, 20205384)
	a = m.M
aI:
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	if cl != 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, _consts[26]))
	if cm != 0 {
		goto aJ
	}
	Fn2216(m, 20205344)
	a = m.M
aJ:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[27]))
	if co == cn {
		goto u
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[28]))
	if cq < cp {
		goto t
	}
	cr = 0
	bm = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bm + 1
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	if cs < bm {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bl
	Fn2217(m, 17052964, 17057289, bl)
	a = m.M
u:
	m.G0 = ae + 16
	goto a
	goto a
}
func Fn2254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n int32
	_ = l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if e != 0 {
		goto c
	}
	Fn2216(m, 20205384)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[26]))
	if g != 0 {
		goto d
	}
	Fn2216(m, 20205344)
	a = m.M
d:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if i == h {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	if k < j {
		goto a
	}
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = c + 1
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	if n < c {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	Fn2217(m, 17052964, l0, l1)
	a = m.M
b:
	m.G0 = b + 16
	return
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	aD = 20198636
	if l5 == aD {
		x = aD
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l6 == 0 {
		goto h
	}
	if l6 == 20198636 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+84)))
	if cA&536870912 != 0 {
		goto h
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cC, 16919146)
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
	G = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aK = Fn2152(m, l2)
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
	Fn2144(m, P)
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
	Fn2144(m, i)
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
	Fn2144(m, j)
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
	Fn2144(m, g)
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
	Fn2144(m, k)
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
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	if I == cH {
		goto ad
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36]))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))) = cJ + -1
	Fn2197(m, I)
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
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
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
	l = Fn1648(m, l4)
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
	aL = Fn862(m, l1, l2)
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
	U = base.B2i32(G == 20217688)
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
	ac = base.B2i32(l6 != 0) & base.B2i32(l6 != 20198636)
	if ac != 1 {
		goto an
	}
	a3 = 0
	cO = Fn3421(m, n, l6, e, a3)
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
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	K = c + 60
	cP = m.G0
	z = cP - 16
	m.G0 = z
	cQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cQ == 20233416 {
		goto ao
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cR, 16949973)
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
	aP = Fn4222(m, 20216096, aO)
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
	cm = 20198636
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < cn {
		g = l
		h = cm
		i = e
		j = d
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = cn + 1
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
	v = 20198636
at:
	if v == 20198636 {
		goto w
	}
	o = Fn2167(m, v, 20282688)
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
	Fn2144(m, v)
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
	a8 = Fn4293(m, cT, p, z+a6)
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
	bG = 16862873
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bH&64 == ak {
		al = ak
		goto B
	}
	df = Fn12685(m, bG)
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
	dh = Fn12675(m, bJ, bG, bI)
	a = m.M
	al = base.B2i32(dh == 0)
B:
	if al == 0 {
		goto aA
	}
	di = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4107(m, di, r, f)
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
	D = Fn4353(m, 20301804)
	a = m.M
	if D == 0 {
		goto D
	}
	c8 = Fn2158(m, D, 20287812, c+60)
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
	Fn2144(m, D)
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
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	if bz == 0 {
		goto b
	}
	O = bz
o:
	bF = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 20198636
	b = O
	goto n
w:
	cY = *(*int32)(unsafe.Add(a, uint32(n+3848)))
	if cY == 0 {
		goto F
	}
	C = Fn4353(m, 20301804)
	a = m.M
	if C == 0 {
		goto F
	}
	cZ = Fn2158(m, C, 20289976, c+60)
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
	Fn2144(m, C)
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
	Fn4116(m, cW, 16788444)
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
	Fn2144(m, o)
	a = m.M
	g = l
	h = af
	i = e
	j = d
	k = f
	goto a
aG:
	if o == 20198636 {
		goto w
	}
	cX = Fn3422(m, r, d, l4, l5, l3, 16810132, o, c+52, c+60)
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
	Fn2144(m, o)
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
	Fn2144(m, o)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bk == 0 {
		goto C
	}
	b = bk
	goto n
aI:
	c6 = Fn3422(m, r, d, l4, l5, l3, 16810151, ai, c+52, c+56)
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
	Fn4116(m, c5, 16788498)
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
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	if bs == 0 {
		goto J
	}
	ai = bs
	goto K
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))) = ag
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
	Fn2144(m, ah)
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
	de = Fn4103(m, dd, 17044167, c+16)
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
	Fn2144(m, q)
	a = m.M
	g = l
	h = 0
	i = e
	j = d
	k = f
	goto a
aJ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = q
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
	Fn2144(m, aj)
	a = m.M
	O = q
	goto o
aA:
	bK = 16916140
	am = 0
	bL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bL&64 == am {
		an = am
		goto L
	}
	dj = Fn12685(m, bK)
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
	dl = Fn12675(m, bN, bK, bM)
	a = m.M
	an = base.B2i32(dl == 0)
L:
	if an != 0 {
		goto f
	}
	bO = 16803834
	ao = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bP&64 == ao {
		ap = ao
		goto M
	}
	dm = Fn12685(m, bO)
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
	do = Fn12675(m, bR, bO, bQ)
	a = m.M
	ap = base.B2i32(do == 0)
M:
	if ap != 0 {
		goto d
	}
	bS = 16893410
	aq = 0
	bT = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bT&64 == aq {
		ar = aq
		goto N
	}
	dp = Fn12685(m, bS)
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
	dr = Fn12675(m, bV, bS, bU)
	a = m.M
	ar = base.B2i32(dr == 0)
N:
	if ar != 0 {
		goto d
	}
	if ac == 0 {
		goto aQ
	}
	ds = 20150616
	as = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if dt&32 != 0 {
		goto aR
	}
	if as == 20193232 {
		goto aS
	}
	du = Fn2627(m, as, 20193232)
	a = m.M
	if du == 0 {
		goto aT
	}
aS:
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dv, 16792923)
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
	bY = 16935014
	au = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bZ&64 == au {
		av = au
		goto P
	}
	dx = Fn12685(m, bY)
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
	dz = Fn12675(m, b1, bY, b0)
	a = m.M
	av = base.B2i32(dz == 0)
P:
	if av == 0 {
		goto aW
	}
	if l6 == 0 {
		goto aX
	}
	if l6 != 20198636 {
		aA = l6
		goto q
	}
aX:
	dA = m.G0
	w = dA - 16
	m.G0 = w
	dB = Fn4345(m, n)
	a = m.M
	if dB == 0 {
		goto Q
	}
	E = Fn4353(m, 20301804)
	a = m.M
	if E == 0 {
		goto Q
	}
	dC = Fn2158(m, E, 20295708, w+12)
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
	Fn2144(m, E)
	a = m.M
R:
	t = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if t != 0 {
		goto aY
	}
Q:
	dD = Fn4117(m)
	a = m.M
	if dD != 0 {
		u = 0
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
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
	if l8 == 20198636 {
		goto aZ
	}
	cl = l8
a0:
	dV = Fn3425(m, dU, r, d, f, l3, l4, l, l7, cl, l5)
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
	bX = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = bX + 1
a2:
	dw = Fn1792(m, l6, e, ds)
	a = m.M
	at = dw
	goto O
aT:
	Fn4147(m, 16960634, 2799)
	a = m.M
	at = -1
	goto O
a3:
	cg = 16795237
	aB = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ch&64 == aB {
		aC = aB
		goto S
	}
	dN = Fn12685(m, cg)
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
	dP = Fn12675(m, cj, cg, ci)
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
	dS = *(*int32)(unsafe.Add(a, _consts[44]))
	dT = Fn4103(m, dS, 16983904, c)
	a = m.M
	g = l
	h = dR
	i = e
	j = d
	k = f
	goto a
q:
	cd = 0
	F = Fn2573(m, d, r)
	a = m.M
	dM = Fn3421(m, n, aA, F, 1)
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
	Fn2144(m, F)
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
	b9 = 16923588
	ay = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ca&64 == ay {
		az = ay
		goto T
	}
	dJ = Fn12685(m, b9)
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
	dL = Fn12675(m, cc, b9, cb)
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
	dI = Fn4103(m, dH, 17043195, w)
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
	Fn2144(m, t)
	a = m.M
	u = aw
	goto e
a8:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = t
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b8
	if b8 != 0 {
		goto U
	}
	Fn2144(m, ax)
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
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	do = Fn4245(m, 16787696, l2, aw, 1)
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
	ax = 20299824
	dq = m.G0
	v = dq - 32
	m.G0 = v
	dr = *(*int32)(unsafe.Add(a, _consts[45]))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+87))))
	if ds&16 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = Fn4103(m, du, 17050044, v)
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
	if c != 20198636 {
		goto aj
	}
	aZ = 0
	dE = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, dE, 16888552)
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
	Fn2144(m, c)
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
	Fn2144(m, g)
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
		dz = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4116(m, dz, 16922840)
		a = m.M
		c = dw
		goto C
	}
	dA = Fn1799(m, aY, ax, v+28)
	a = m.M
	if dA != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ax
	dB = *(*int32)(unsafe.Add(a, _consts[44]))
	dC = Fn4103(m, dB, 16970224, v+16)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	c = dD
	goto C
p:
	Fn2144(m, aX)
	a = m.M
	q = aW
	goto b
aj:
	ay = 20299852
	dF = m.G0
	w = dF - 32
	m.G0 = w
	dG = *(*int32)(unsafe.Add(a, _consts[46]))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+87))))
	if dH&16 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = Fn4103(m, dJ, 17050044, w)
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
	if b != 20198636 {
		goto an
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, dU, 16787786)
	a = m.M
	g = 20198636
	h = dT
	goto a
am:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dN+3840)))
	if a0 == 0 {
		dO = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4116(m, dO, 16922840)
		a = m.M
		b = dL
		goto E
	}
	dP = Fn1799(m, a0, ay, w+28)
	a = m.M
	if dP != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ay
	dQ = *(*int32)(unsafe.Add(a, _consts[44]))
	dR = Fn4103(m, dQ, 16970224, w+16)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(w)+28))
	b = dS
	goto E
an:
	az = 20299796
	dV = m.G0
	x = dV - 32
	m.G0 = x
	dW = *(*int32)(unsafe.Add(a, _consts[47]))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+87))))
	if dX&16 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = Fn4103(m, dZ, 17050044, x)
	a = m.M
	d = dY
F:
	m.G0 = x + 32
	if d == 0 {
		g = b
		h = 0
		goto a
	}
	if d != 20198636 {
		goto aq
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, d9, 16859865)
	a = m.M
	g = b
	h = 20198636
	goto a
ap:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d3+3840)))
	if a2 == 0 {
		d4 = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4116(m, d4, 16922840)
		a = m.M
		d = d1
		goto F
	}
	d5 = Fn1799(m, a2, az, x+28)
	a = m.M
	if d5 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d6 = *(*int32)(unsafe.Add(a, _consts[44]))
	d7 = Fn4103(m, d6, 16970224, x+16)
	a = m.M
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d = d8
	goto F
aq:
	if z != 0 {
		goto as
	}
	a3 = 20198636
at:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a3
	aA = 16
	a4 = k + aA
	ea = m.G0
	aB = ea - aA
	m.G0 = aB
	eb = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a4
	ec = Fn5018(m, eb, 16787587, 16985065, a4)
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
	V = Fn873(m, 20290124, U+12, -2147483647, T)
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
	Fn2144(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c
	bb = 0
	I = Fn873(m, 20289856, k+28, -2147483647, bb)
	a = m.M
	if I == bb {
		goto f
	}
	ef = m.G0
	Y = ef - 16
	m.G0 = Y
	aC = Fn1653(m, I, Y+12)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if eg == 0 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eh, 16900847)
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
	Fn2144(m, I)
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
	E = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = 8
	bi = -1
az:
	if aC != bi {
		goto c
	}
	en = m.G0
	J = en - 32
	m.G0 = J
	bj = Fn12346(m, aC, J+8)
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
	K = Fn873(m, 20289856, k+28, -2147483647, bm)
	a = m.M
	if K == bm {
		goto f
	}
	er = m.G0
	aa = er - 16
	m.G0 = aa
	aE = Fn1653(m, K, aa+12)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if es == 0 {
		goto aB
	}
	et = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, et, 16900847)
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
	Fn2144(m, K)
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
	F = *(*int32)(unsafe.Add(a, _consts[49]))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = 8
	bt = -1
aF:
	if aE != bt {
		goto c
	}
	ez = m.G0
	L = ez - 32
	m.G0 = L
	bu = Fn12346(m, aE, L+8)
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
	i = Fn2167(m, c, 20288696)
	a = m.M
	if i == ac {
		goto K
	}
	e = Fn2167(m, c, 20288968)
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
	Fn2144(m, i)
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
	Fn2144(m, p)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	Fn2144(m, ap)
	a = m.M
c:
	if z == 0 {
		goto aI
	}
	if b != 0 {
		goto aJ
	}
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fl, 16925952)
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
	at = Fn873(m, 20290124, as+12, -2147483647, ar)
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
	Fn2144(m, av)
	a = m.M
m:
	aV = Fn1319(m, c, -1)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	Fn2144(m, V)
	a = m.M
	W = T
	goto q
ay:
	em = Fn12614(m, E)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if em == 0 {
		Z = bh
		goto H
	}
	Fn12615(m, E)
	a = m.M
	Z = bh
	goto H
r:
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aD
	bl = eq
	goto aA
aE:
	ey = Fn12614(m, F)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if ey == 0 {
		ab = bs
		goto J
	}
	Fn12615(m, F)
	a = m.M
	ab = bs
	goto J
s:
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aF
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
	bx = Fn3114(m, i, aG)
	a = m.M
	if bx == 0 {
		cw = aG
		goto O
	}
	aH = 0
	by = Fn3114(m, e, aH)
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
	af = Fn873(m, 20290124, ae+12, -2147483647, ad)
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
	Fn2144(m, ah)
	a = m.M
n:
	if z != 0 {
		goto aM
	}
	bY = 17063712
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
	Fn4219(m, P)
	a = m.M
aP:
	if bZ&8 == 0 {
		goto P
	}
	eX = Fn4282(m, P)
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
	Fn2144(m, i)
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
	Fn2144(m, t)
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
	Fn2144(m, e)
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
	Fn2144(m, u)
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
	Fn2144(m, s)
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
	Fn2144(m, af)
	a = m.M
	ag = ad
	goto x
aM:
	bF = 0
	j = Fn2167(m, b, 20288696)
	a = m.M
	if j == 0 {
		n = e
		o = bF
		p = 0
		goto e
	}
	l = Fn2167(m, b, 20288968)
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
	bG = Fn3114(m, j, ai)
	a = m.M
	if bG == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	bH = Fn3114(m, l, 0)
	a = m.M
	if bH == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	N = Fn2152(m, z)
	a = m.M
	if N == 0 {
		s = ai
		t = j
		u = l
		goto g
	}
	r = Fn3093(m, N, bG, bH)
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
	Fn2144(m, j)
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
	Fn2144(m, l)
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
	Fn2144(m, N)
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
	Fn4116(m, eU, 16810747)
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
	fi = *(*int32)(unsafe.Add(a, _consts[50]))
	fj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4107(m, fj, fi, cv)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[51]))
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4107(m, fa, e9, cd)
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
	Fn2144(m, i)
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
	Fn2144(m, e)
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
	Fn2144(m, B)
	a = m.M
B:
	Fn2365(m, f)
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
	fh = Fn5018(m, fg, 16794988, 16985065, k)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	eZ = Fn4829(m)
	a = m.M
	if eZ == 0 {
		goto ac
	}
	e0 = Fn4809(m)
	a = m.M
	if eY != e0 {
		goto ac
	}
	e1 = Fn6924(m, P)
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
	Fn4116(m, fc, 16900321)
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
	fe = Fn3079(m, f, ch, bx, by)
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
	y = Fn2167(m, b, 20302124)
	a = m.M
	if y == 0 {
		D = aS
		goto d
	}
	S = Fn2152(m, z)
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
	Fn2144(m, y)
	a = m.M
	aU = -1
	goto L
d:
	aU = D
	goto L
a7:
	aq = Fn862(m, y, S)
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
	Fn2144(m, S)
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
	Fn2144(m, y)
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
	Fn2144(m, aq)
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
	Fn2144(m, at)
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
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	hn = Fn4103(m, hm, 16849127, f)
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
	W = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	bN = 17522177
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	bR = 17522205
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	bV = 17522233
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
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	bZ = 17522261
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
	am = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	b3 = 17522289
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	b7 = 17522317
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	cb = 17522345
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	cf = 17522373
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
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	cj = 17522401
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
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	cn = 17522429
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
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	cr = 17522457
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
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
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
	cv = 17522485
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
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	cz = 17522513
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
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	cD = 17522541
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	cH = 17522569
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
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	cL = 17522597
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	cP = 17522625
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
	Fn4116(m, hq, 16934618)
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
	iS = Fn4103(m, iR, 16851330, f+16)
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
	bK = base.B2i32(bG == 20217688)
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
		Fn4116(m, hs, 17015707)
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
		hx = Fn4103(m, hw, 16849436, f+32)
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
	d8 = Fn12685(m, l2)
	a = m.M
	if -1 < d8 {
		goto aN
	}
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, hA, 16900328)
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
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[69])))
	if bd == hC {
		goto aQ
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[69]))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[70]))) = hE + -1
	Fn2197(m, bd)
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
	eg = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cU = Fn5388(m, l1, D, 0)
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
	Fn2144(m, D)
	a = m.M
	b = cU
	goto a
aM:
	d = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	eo = l3 * 12
	bf = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[71])))
	v = base.I32_div_u_s(d, bf)
	if d-v*bf == 0 {
		goto aU
	}
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, hM, 16907488)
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
	hB = Fn3050(m, l2, d8, 1, d9, d9)
	a = m.M
	z = hB
	goto aO
f:
	D = be
	goto aT
aQ:
	eb = Fn4222(m, 20216096, 2)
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
	Fn2144(m, z)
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
	Fn2144(m, l4)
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
	iG = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[72])))
	if -1 < v {
		goto a6
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	t = 0
C:
	if t != 0 {
		goto a7
	}
	b = 0
	goto a
e:
	Fn2144(m, C)
	a = m.M
	b = B
	goto a
c:
	dB = 0
	gz = Fn3052(m, e)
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
	V = Fn2574(m, gz, c)
	a = m.M
	if V == 0 {
		A = dB
		goto g
	}
	dC = Fn5388(m, l1, V, 0)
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
	Fn2144(m, V)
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
	f0 = Fn3081(m, l4+16, d, 16798100, f+44, 0)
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
	fY = Fn3080(m, l4+16, d, 16798100, f+44, 0)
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
	Fn4147(m, 16960581, 265)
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
	Fn4147(m, 16960581, 265)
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
	Fn4147(m, 16960581, 265)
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
	Fn4147(m, 16960581, 265)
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
	Fn4147(m, 16960581, 265)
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
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	if c1 == hU {
		goto bt
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73]))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[74]))) = hW + -1
	P = c1
J:
	Fn2197(m, P)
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
	bg = *(*int32)(unsafe.Add(a, _consts[35]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[75])))
	if bh == ep {
		goto bw
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[75]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76]))) = hO + -1
	Fn2197(m, bh)
	a = m.M
	h = bh
bx:
	if E != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
bz:
	ev = *(*int32)(unsafe.Add(a, _consts[35]))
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
	eq = Fn4220(m, 20187664)
	a = m.M
	if eq == 0 {
		eu = ep
		goto K
	}
	h = eq
	goto bx
by:
	er = Fn2363(m, E, 4)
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
	Fn2144(m, h)
	a = m.M
L:
	hP = Fn4137(m)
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
	gJ = Fn12583(m, gI, eF)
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
	bk = Fn2372(m, 16)
	a = m.M
	if bk == 0 {
		hX = Fn4137(m)
		a = m.M
		c2 = hX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk+4))) = 20182860
	eG = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < eG {
		P = bk
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = eG + 1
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
	bo = *(*int32)(unsafe.Add(a, _consts[35]))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[73])))
	if c6 == h4 {
		goto bN
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[73]))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[74]))) = h6 + -1
	Q = c6
M:
	Fn2197(m, Q)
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
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[75])))
	if bm == eK {
		goto bQ
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[75]))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[76]))) = h0 + -1
	Fn2197(m, bm)
	a = m.M
	i = bm
bR:
	if F != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
bT:
	eQ = *(*int32)(unsafe.Add(a, _consts[35]))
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
	eL = Fn4220(m, 20187664)
	a = m.M
	if eL == 0 {
		eP = eK
		goto N
	}
	i = eL
	goto bR
bS:
	eM = Fn2363(m, F, 4)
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
	Fn2144(m, i)
	a = m.M
O:
	h1 = Fn4137(m)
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
	bp = Fn2372(m, 16)
	a = m.M
	if bp == 0 {
		h7 = Fn4137(m)
		a = m.M
		c7 = h7
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = 20182860
	eZ = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < eZ {
		Q = bp
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = eZ + 1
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
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	db = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	if db == ie {
		goto bZ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73]))) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74]))) = ih + -1
	R = db
P:
	Fn2197(m, R)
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
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75])))
	if br == e3 {
		goto b2
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75]))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76]))) = ia + -1
	Fn2197(m, br)
	a = m.M
	j = br
b3:
	if G != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
b5:
	e9 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	e4 = Fn4220(m, 20187664)
	a = m.M
	if e4 == 0 {
		e8 = e3
		goto Q
	}
	j = e4
	goto b3
b4:
	e5 = Fn2363(m, G, 4)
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
	Fn2144(m, j)
	a = m.M
R:
	ib = Fn4137(m)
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
	bu = Fn2372(m, 16)
	a = m.M
	if bu == 0 {
		ii = Fn4137(m)
		a = m.M
		dc = ii
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = 20182860
	fh = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < fh {
		R = bu
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = fh + 1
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
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	if di == iq {
		goto cf
	}
	ir = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78]))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79]))) = is + -1
	I = di
S:
	Fn2197(m, I)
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
	bv = *(*int32)(unsafe.Add(a, _consts[35]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[75])))
	if bw == fl {
		goto ci
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[75]))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76]))) = il + -1
	Fn2197(m, bw)
	a = m.M
	k = bw
cj:
	if H != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
cl:
	fr = *(*int32)(unsafe.Add(a, _consts[35]))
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
	fm = Fn4220(m, 20187664)
	a = m.M
	if fm == 0 {
		fq = fl
		goto T
	}
	k = fm
	goto cj
ck:
	fn = Fn2363(m, H, 4)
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
	Fn2144(m, k)
	a = m.M
U:
	im = Fn4137(m)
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
	by = Fn2372(m, 24)
	a = m.M
	if by == 0 {
		it = Fn4137(m)
		a = m.M
		dj = it
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(by+4))) = 20158236
	fB = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < fB {
		I = by
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = fB + 1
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
	bC = *(*int32)(unsafe.Add(a, _consts[35]))
	dn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78])))
	if dn == iB {
		goto cv
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78]))) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79]))) = iD + -1
	K = dn
V:
	Fn2197(m, K)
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
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75])))
	if bA == fF {
		goto cy
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75]))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[76]))) = iw + -1
	Fn2197(m, bA)
	a = m.M
	l = bA
cz:
	if J != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
cB:
	fL = *(*int32)(unsafe.Add(a, _consts[35]))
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
	fG = Fn4220(m, 20187664)
	a = m.M
	if fG == 0 {
		fK = fF
		goto W
	}
	l = fG
	goto cz
cA:
	fH = Fn2363(m, J, 4)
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
	Fn2144(m, l)
	a = m.M
X:
	ix = Fn4137(m)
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
	bD = Fn2372(m, 24)
	a = m.M
	if bD == 0 {
		iE = Fn4137(m)
		a = m.M
		do = iE
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = 20158236
	fT = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < fT {
		K = bD
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = fT + 1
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
	gd = 17522204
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
	gl = 17522344
cP:
	gm = gj | base.B2i32(du == 0)
	if gm != 0 {
		goto cQ
	}
	gn = 17522372
cR:
	if gk != 0 {
		goto cS
	}
	gp = 17522400
cT:
	if gm != 0 {
		goto cU
	}
	dv = 17522428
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
	gv = Fn1661(m, dz, bf, int32(base.Ui32(int32(89478487))>>(uint(l3)%32))&1, iG)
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
	bE = *(*int32)(unsafe.Add(a, _consts[35]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[75])))
	if bF == f1 {
		goto c6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[75]))) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76]))) = iI + -1
	Fn2197(m, bF)
	a = m.M
	n = bF
c7:
	if v != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
c9:
	f7 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	f2 = Fn4220(m, 20187664)
	a = m.M
	if f2 == 0 {
		f6 = f1
		goto Y
	}
	n = f2
	goto c7
c8:
	f3 = Fn2363(m, v, 4)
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
	Fn2144(m, n)
	a = m.M
Z:
	iJ = Fn4137(m)
	a = m.M
	f6 = iJ
	goto Y
cC:
	gd = 17522176
	goto cD
cE:
	dr = gd
	goto cF
cG:
	ge = 17522288
	goto cH
cI:
	dt = ge
	goto cJ
cK:
	gg = 17522316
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
	gq = 17522456
	goto cX
cY:
	dw = gq
	goto cZ
c0:
	gs = 17522484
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
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn4417(m, 20275532, 20276328)
	a = m.M
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(y))) = 16803280
	Q = Fn867(m, z, 16890622, y)
	a = m.M
	if Q == 0 {
		goto j
	}
	Fn4111(m, z, Q)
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
	Fn2144(m, Q)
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
	Fn2144(m, z)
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
	Fn2144(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	do = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	if do != 0 {
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82]))) = g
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
	N = Fn4417(m, 20275532, 20276328)
	a = m.M
	if N == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(L))) = 16918771
	W = Fn867(m, N, 16890622, L)
	a = m.M
	if W == 0 {
		goto m
	}
	Fn4111(m, N, W)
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
	Fn2144(m, W)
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
	Fn2144(m, N)
	a = m.M
l:
	m.G0 = L + 16
	g = c
	goto b
c:
	dm = m.G0
	J = dm - 16
	m.G0 = J
	K = Fn4417(m, 20275532, 20276328)
	a = m.M
	if K == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(J))) = 16918868
	V = Fn867(m, K, 16890622, J)
	a = m.M
	if V == 0 {
		goto o
	}
	Fn4111(m, K, V)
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
	Fn2144(m, V)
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
	Fn2144(m, K)
	a = m.M
n:
	m.G0 = J + 16
	g = c
	goto b
A:
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dl, 16845929)
	a = m.M
	g = a3
	goto b
ag:
	di = Fn3011(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	if dj != 0 {
		goto ah
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82]))) = c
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
	ck = Fn4103(m, cj, 16973985, ad)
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
	D = Fn4417(m, 20275532, 20276328)
	a = m.M
	if D == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(C))) = 16803280
	S = Fn867(m, D, 16890622, C)
	a = m.M
	if S == 0 {
		goto s
	}
	Fn4111(m, D, S)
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
	Fn2144(m, S)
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
	Fn2144(m, D)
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
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	if aE == cb {
		goto am
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81]))) = cd + -1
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
	x = Fn4417(m, 20275532, 20276328)
	a = m.M
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(w))) = 16803251
	O = Fn867(m, x, 16890622, w)
	a = m.M
	if O == 0 {
		goto u
	}
	Fn4111(m, x, O)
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
	Fn2144(m, O)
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
	Fn2144(m, x)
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
	b4 = Fn3182(m, l0)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4116(m, b6, 16929449)
	a = m.M
	q = b5
	goto f
ay:
	bj = 20275416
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
	bo = bn*24 + 20302276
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
	ca = Fn3056(m, bt, bu+bt*d, R)
	a = m.M
	ab = ca
	goto h
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bk = b7
	goto aB
aC:
	A = Fn3042(m, R, 127)
	a = m.M
	if A != 0 {
		goto aG
	}
	q = 0
	goto f
aD:
	bo = bn<<5 + 20301252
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
	bw = Fn2362(m, 36)
	a = m.M
	if bw != 0 {
		n = bw
		goto an
	}
	ce = Fn4137(m)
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
	cn = Fn4103(m, cm, 16791655, cl)
	a = m.M
	ae = -1
	goto q
aM:
	co = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(e <= co) {
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[2]))
		cr = Fn4103(m, cq, 16792670, cp)
		a = m.M
		ae = -1
		goto q
	}
	cs = Fn3007(m, c, l0, d, e)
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
	Fn4116(m, db, 17038760)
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
	cK = *(*int32)(unsafe.Add(a, uint32(aN<<(uint(ak)%32))+uint32(_consts[84])))
	cL = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(ak)%32))+uint32(_consts[84])))
	cM = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(ak)%32))+uint32(_consts[84])))
	cN = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(ak)%32))+uint32(_consts[84])))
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
	F = Fn4417(m, 20275532, 20276328)
	a = m.M
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(E))) = 16918868
	T = Fn867(m, F, 16890622, E)
	a = m.M
	if T == 0 {
		goto x
	}
	Fn4111(m, F, T)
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
	Fn2144(m, T)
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
	Fn2144(m, F)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(aq)%32))+uint32(_consts[84])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(aq)%32))+uint32(_consts[84])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(aq)%32))+uint32(_consts[84])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(aq)%32))+uint32(_consts[84])))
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
	H = Fn4417(m, 20275532, 20276328)
	a = m.M
	if H == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = e + 7
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(G))) = 16918868
	U = Fn867(m, H, 16890622, G)
	a = m.M
	if U == 0 {
		goto z
	}
	Fn4111(m, H, U)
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
	Fn2144(m, U)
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
	Fn2144(m, H)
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
	de = Fn2996(m, c, 1, f)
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
	Fn2365(m, c)
	a = m.M
	goto ai
E:
	goto af
ae:
	Fn2365(m, g)
	a = m.M
	goto E
}
func Fn6812(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2365(m, bN)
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
	Fn2144(m, B)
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
	Fn2144(m, D)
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
	if l0 != 20198636 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = -1
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 0
	S = 20198636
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
	Fn2144(m, j)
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
	Fn2144(m, i)
	a = m.M
k:
	Fn2365(m, t)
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
	H = Fn3074(m, c, b+92)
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
	aS = 17063712
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if Z != 0 {
		goto P
	}
	aT = 17063712
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	if aR != 0 {
		goto R
	}
	aU = 16899350
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	cg = Fn4103(m, cf, 16858631, b+64)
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
	bn = 17063712
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	if ae != 0 {
		goto Z
	}
	bo = 17063712
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	if bm != 0 {
		goto ab
	}
	bp = 16899350
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = Fn4103(m, cP, 16858631, b+48)
	a = m.M
	ag = d
	ah = cO
	goto m
ad:
	cx = m.G0
	L = cx - 16
	m.G0 = L
	cy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cy != 20150792 {
		goto ae
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[85]))
	cB = Fn3418(m, cA, 16860708, 1)
	a = m.M
	if cB != 0 {
		y = cz
		goto h
	}
ae:
	x = Fn507(m, c)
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
	a1 = Fn12692(m, a0, 46)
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
	a3 = 16899350
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if aa != 0 {
		goto ak
	}
	a4 = 17063712
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if aa != 0 {
		goto am
	}
	a5 = 17063712
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if aX != 0 {
		goto ao
	}
	a6 = 16869997
ap:
	if aX != 0 {
		goto aq
	}
	a7 = 16928633
ar:
	if cs != 0 {
		goto as
	}
	a8 = a7
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cw = Fn4103(m, cu, 16849887, b)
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
	e = Fn2628(m, l0, 20278352)
	a = m.M
	if e == 0 {
		K = l0
		goto o
	}
	if e == 20198636 {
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
	bW = Fn850(m, o, e, W, W, W)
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
	Fn2144(m, e)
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
	az = *(*int32)(unsafe.Add(a, _consts[86]))
	if e == X {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	bZ = Fn4108(m, o, az, 16878702, f+16)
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
	Fn2144(m, p)
	a = m.M
w:
	Y = 0
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	if e == Y {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = e
	b2 = Fn4133(m, o, aC, 16797469, f+48)
	a = m.M
	k = Y
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	b0 = Fn4108(m, o, az, 16878656, f)
	a = m.M
	k = X
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	b3 = Fn4133(m, o, aC, 16797426, f+32)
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
	Fn2144(m, l0)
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
	aI = Fn12692(m, aH, 46)
	a = m.M
	if aI != 0 {
		goto aE
	}
	aJ = aH
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aL = Fn12692(m, aK, 46)
	a = m.M
	if aL != 0 {
		goto aG
	}
	aM = aK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	b9 = Fn4103(m, b6, 16849372, b+80)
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
	Fn2144(m, g)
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
	q = *(*int32)(unsafe.Add(a, _consts[35]))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	if ci == ch {
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	cl = Fn3092(m, c, cj, ck)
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
	aT = 17053073
	goto Q
R:
	aU = aR
	goto S
aJ:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	if aV != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
		cn = Fn3093(m, c, aV, cm)
		a = m.M
		J = cn
		goto y
	}
	co = Fn4789(m, q)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(co+76)))
	cq = Fn3094(m, cp)
	a = m.M
	cr = Fn3090(m, c, cq, 0)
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
	a4 = 17053073
	goto al
am:
	a5 = aa
	goto an
ao:
	a6 = 16919352
	goto ap
aq:
	a7 = 16919563
	goto ar
as:
	a8 = a6
	goto at
af:
	cC = Fn1653(m, x, L+12)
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
	Fn2144(m, x)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if !(bb < 1) {
		cD = 0
		cE = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, cE, 16890969)
		a = m.M
		y = cD
		goto h
	}
	if !(-1 < bb) {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, cG, 16891150)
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
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if cT == cS {
		goto aL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	cW = Fn3050(m, h, z, cU, cV, 0)
	a = m.M
	l = cW
A:
	if l == 0 {
		goto s
	}
	Q = Fn3074(m, l, b+92)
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
	Fn2144(m, l)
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
	bu = 17063712
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	if af != 0 {
		goto aP
	}
	bv = 17063712
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	if bt != 0 {
		goto aR
	}
	bw = 16899350
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = Fn4103(m, c6, 16858631, b+32)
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
	bo = 17053073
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
	Fn2144(m, d)
	a = m.M
	goto a
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	if bq != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
		cY = Fn3079(m, h, z, bq, cX)
		a = m.M
		l = cY
		goto A
	}
	cZ = Fn4789(m, s)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+76)))
	c1 = Fn3094(m, c0)
	a = m.M
	c2 = Fn3105(m, h, z, c1, 0)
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
	Fn2144(m, d)
	a = m.M
	goto a
aN:
	bu = af
	goto aO
aP:
	bv = 17053073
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
	dd = Fn4118(m, bH, da)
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
	Fn2144(m, T)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 0
	*(*int64)(unsafe.Add(a, uint32(l1+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = -1
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 0
	goto F
}
func Fn7840(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2461(m, L)
	a = m.M
	if b == L {
		j = L
		goto b
	}
	o = Fn2167(m, l1, 20277904)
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
	cj = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4115(m, ae, cj, 16920368)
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
	cq = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4115(m, al, cq, 16920368)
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
	aG = Fn2172(m, cy)
	a = m.M
	if aG < 0 {
		goto aa
	}
	if aG == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aH == 20213584 {
		goto ab
	}
	cz = Fn2627(m, aH, 20213584)
	a = m.M
	if cz == 0 {
		goto ac
	}
ab:
	cA = Fn2470(m, b, l)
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
	Fn2144(m, d)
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
	Fn2144(m, l)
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
	Fn2144(m, b)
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
	Fn2144(m, o)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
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
	if ag == 20190240 {
		goto ae
	}
	if ag != 20193232 {
		goto af
	}
ae:
	ck = Fn1837(m, o)
	a = m.M
	c = ck
	goto t
af:
	cl = Fn583(m, o, 20292616)
	a = m.M
	ah = cl
	goto s
u:
	p = Fn2167(m, l1, 20277132)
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
	if an == 20187664 {
		goto ah
	}
	if an != 20216096 {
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
	B = Fn571(m, t)
	a = m.M
	if B != 0 {
		goto aj
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = Fn4121(m, aq, cr)
	a = m.M
	if cs == ap {
		x = ap
		goto d
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aq, cu, 16927254)
	a = m.M
	d = ct
	goto i
aj:
	F = 0
	q = Fn1558(m, F)
	a = m.M
	if q == F {
		r = F
		goto f
	}
	G = Fn1575(m, q, B)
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
	Fn2144(m, B)
	a = m.M
	x = r
	goto d
A:
	Fn2144(m, aw)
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
	Fn4116(m, cx, 17001853)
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
	Fn2144(m, d)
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
	Fn2144(m, l)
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
	Fn2144(m, d)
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
	if aI == 20214160 {
		goto am
	}
	cB = Fn2627(m, aI, 20214160)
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
	if cD != 20214160 {
		goto m
	}
	cE = Fn4225(m, b)
	a = m.M
	if cE != 0 {
		goto m
	}
	cF = Fn4225(m, l)
	a = m.M
	if cF == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cI = Fn2470(m, b, l)
	a = m.M
	R = cI
	goto x
D:
	Fn4147(m, 16960608, 3121)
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
	cO = Fn2158(m, cN, 20276660, k+12)
	a = m.M
	if cO < 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a0 == 0 {
		goto F
	}
	n = Fn571(m, a0)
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
	Fn2144(m, C)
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
	Fn4116(m, c4, 16923749)
	a = m.M
	h = 1
	e = c
	f = p
	goto a
E:
	c3 = Fn2171(m, l1, 20276660, b)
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
	Fn2144(m, C)
	a = m.M
c:
	g = Fn572(m, n)
	a = m.M
	if g == 0 {
		goto aq
	}
	cP = Fn2158(m, l1, g, k+8)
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
	Fn2144(m, g)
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
	Fn2144(m, g)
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
	Fn2144(m, n)
	a = m.M
	h = 1
	e = c
	f = p
	goto a
as:
	bf = Fn2172(m, a7)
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
	Fn2144(m, T)
	a = m.M
K:
	if bf < 0 {
		goto at
	}
	if bf == 0 {
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bi == 20213584 {
		goto au
	}
	cS = Fn2627(m, bi, 20213584)
	a = m.M
	if cS == 0 {
		goto av
	}
au:
	cT = Fn2470(m, b, g)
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
	Fn2144(m, g)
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
	Fn2144(m, n)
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
	if bj == 20214160 {
		goto ax
	}
	cU = Fn2627(m, bj, 20214160)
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
	if cW != 20214160 {
		goto o
	}
	cX = Fn4225(m, b)
	a = m.M
	if cX != 0 {
		goto o
	}
	cY = Fn4225(m, g)
	a = m.M
	if cY == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, _consts[35]))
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
	c1 = Fn2470(m, b, g)
	a = m.M
	V = c1
	goto L
O:
	Fn4147(m, 16960608, 3121)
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
	Fn2144(m, i)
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
	c7 = Fn2171(m, l1, 20282204, i)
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
	Fn2144(m, i)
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
	Fn2144(m, i)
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
	db = *(*int32)(unsafe.Add(a, _consts[35]))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	bM = dc + -1
	X = db + bM*28
	bN = X + 91548
	if 10 < uint32(bM) {
		goto aB
	}
	bO = X + 97240
aC:
	dd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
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
	Z = 20276596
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
	if aa == 20193232 {
		goto aI
	}
	di = Fn2627(m, aa, 20193232)
	a = m.M
	if di == 0 {
		goto aJ
	}
aI:
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dj, 16879578)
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
	if dr == 20189268 {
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
	Fn2144(m, A)
	a = m.M
h:
	j = 20198636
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
	Fn4147(m, 16960634, 3288)
	a = m.M
	v = -1
	goto e
aL:
	dl = *(*int32)(unsafe.Add(a, _consts[92]))
	if dl != 20225472 {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, _consts[93]))
	if bR != -1 {
		b1 = bR
		goto Q
	}
aM:
	bS = Fn2165(m, Z)
	a = m.M
	if bS != -1 {
		b1 = bS
		goto Q
	}
	z = Fn4125(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if dm == bT {
		goto aN
	}
	Fn4105(m, z)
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
	dq = Fn1821(m, D, Z, b1, u)
	a = m.M
	v = dq
	goto e
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bU != 20193232 {
		goto aO
	}
	bW = 17036955
	bX = bT
aP:
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	dp = Fn4103(m, bX, bW, E)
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
	Fn2144(m, z)
	a = m.M
	goto p
aO:
	dn = Fn2627(m, bU, 20193232)
	a = m.M
	if dn != 0 {
		goto aQ
	}
	bV = 17036996
aR:
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV
	bX = do
	goto aP
aQ:
	bV = 17036955
	goto aR
aK:
	ds = m.G0
	K = ds - 16
	m.G0 = K
	b4 = Fn1653(m, A, K+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dt == 0 {
		goto aS
	}
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, du, 16900847)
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
	Fn2144(m, ac)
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
	Fn4116(m, dy, 16988475)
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
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, a1, a2, H, W, X, a3, Y, a4, I, Z, aa, a5, a6, J, ab int32
	var ac, a7, a8, q, n, r, K, ad, y, z, ae, o, af, ag, ah, ai int32
	var aj, a9, A, s, e, ba, t, bb, u, bc, v, w, bd, ak, be, B int32
	var bf, bg, bh, bi, al, bj, C, bk, bl, bm, bn, am, bo, D, bp, bq int32
	var br, bs, an, bt, E, bu, bv, bw, bx, ao, ap, aq, p, ar, as, at int32
	var au, by, av, b, c, d, bz, aw, bA, ax, bB, ay, bC, bD, az, bE int32
	var aA, bF, aB, bG, aC, bH, bI, aD, bJ, aE, bK, aF, bL, aG, bM, bN int32
	var aH, bO, aI, bP, aJ, bQ, aK, bR, bS, aL, bT, aM, bU, aN, bV, aO int32
	var bW, L, N, F, O, f, aP, bX, i, g, bY, h, aQ, bZ, b0, aR int32
	var b1, b2, aS, b3, b4, aT, b5, b6, aU, b7, b8, aV, b9, ca, aW, aX int32
	var cb, cc, aY, aZ, P, G, j, k, cd, ce, Q, cf, a0, cg, R, ch int32
	var ci, S, cj, ck, T, cl, cm, U, cn, co, V, cp, cq, l int32
	if l1 == 0 {
		return 0
	}
	x = l0 ^ -1
	if uint32(l2) < 23 {
		L = x
		N = l1
		F = l2
		goto f
	}
	if l1&3 == 0 {
		q = x
		n = l1
		r = l2
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a2 = *(*int32)(unsafe.Add(a, uint32((a1^x)&255<<2)+uint32(_consts[94])))
	H = a2 ^ int32(uint32(x)>>8)
	W = l1 + 1
	X = l2 + -1
	if X == 0 {
		goto c
	}
	if W&3 == 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Y = 2
	a4 = *(*int32)(unsafe.Add(a, uint32((a3^H)&255<<(uint(Y)%32))+uint32(_consts[94])))
	I = a4 ^ int32(uint32(H)>>8)
	Z = l1 + Y
	aa = l2 + -2
	if aa == 0 {
		goto d
	}
	if Z&3 == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^I)&255<<2)+uint32(_consts[94])))
	J = a6 ^ int32(uint32(I)>>8)
	ab = l1 + 3
	ac = l2 + -3
	if ac == 0 {
		goto e
	}
	if ab&3 == 0 {
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^J)&255<<2)+uint32(_consts[94])))
	q = a8 ^ int32(uint32(J)>>8)
	n = l1 + 4
	r = l2 + -4
b:
	K = base.I32_div_u_s(r, int32(20))
	ad = K + -1
	if ad != 0 {
		goto g
	}
	y = 0
	aq = q
	p = n
	ar = y
	as = y
	at = y
	au = y
h:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	av = by ^ aq
	b = 8
	c = 255
	d = 2
	bz = *(*int32)(unsafe.Add(a, uint32(av&c<<(uint(d)%32))+uint32(_consts[94])))
	aw = int32(uint32(av)>>(uint(b)%32)) ^ bz
	bA = *(*int32)(unsafe.Add(a, uint32(aw&c<<(uint(d)%32))+uint32(_consts[94])))
	ax = int32(uint32(aw)>>(uint(b)%32)) ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(ax&c<<(uint(d)%32))+uint32(_consts[94])))
	ay = int32(uint32(ax)>>(uint(b)%32)) ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(ay&c<<(uint(d)%32))+uint32(_consts[94])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = bC ^ as ^ bD ^ int32(uint32(ay)>>(uint(b)%32))
	bE = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[94])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[94])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[94])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[94])))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = bH ^ ar ^ bI ^ int32(uint32(aC)>>(uint(b)%32))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[94])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[94])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[94])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[94])))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = bM ^ at ^ bN ^ int32(uint32(aG)>>(uint(b)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[94])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[94])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[94])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[94])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = bR ^ au ^ bS ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[94])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[94])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[94])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[94])))
	L = int32(uint32(aO)>>(uint(b)%32)) ^ bW
	N = p + 20
	F = K*-20 + r
f:
	if uint32(F) < 8 {
		G = L
		j = N
		k = F
		goto i
	}
	O = L
	f = N
	aP = F
j:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	i = 255
	g = 2
	bY = *(*int32)(unsafe.Add(a, uint32((bX^O)&i<<(uint(g)%32))+uint32(_consts[94])))
	h = 8
	aQ = bY ^ int32(uint32(O)>>(uint(h)%32))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b0 = *(*int32)(unsafe.Add(a, uint32((bZ^aQ)&i<<(uint(g)%32))+uint32(_consts[94])))
	aR = int32(uint32(aQ)>>(uint(h)%32)) ^ b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^aR)&i<<(uint(g)%32))+uint32(_consts[94])))
	aS = int32(uint32(aR)>>(uint(h)%32)) ^ b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aS)&i<<(uint(g)%32))+uint32(_consts[94])))
	aT = int32(uint32(aS)>>(uint(h)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aT)&i<<(uint(g)%32))+uint32(_consts[94])))
	aU = int32(uint32(aT)>>(uint(h)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aU)&i<<(uint(g)%32))+uint32(_consts[94])))
	aV = int32(uint32(aU)>>(uint(h)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aV)&i<<(uint(g)%32))+uint32(_consts[94])))
	aW = int32(uint32(aV)>>(uint(h)%32)) ^ ca
	aX = 7
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+aX))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aW)&i<<(uint(g)%32))+uint32(_consts[94])))
	aY = int32(uint32(aW)>>(uint(h)%32)) ^ cc
	aZ = f + h
	P = aP + -8
	if uint32(aX) < uint32(P) {
		O = aY
		f = aZ
		aP = P
		goto j
	}
	G = aY
	j = aZ
	k = P
i:
	if k == 0 {
		l = G
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^G)&255<<2)+uint32(_consts[94])))
	Q = ce ^ int32(uint32(G)>>8)
	if k == 1 {
		l = Q
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	a0 = 2
	cg = *(*int32)(unsafe.Add(a, uint32((cf^Q)&255<<(uint(a0)%32))+uint32(_consts[94])))
	R = cg ^ int32(uint32(Q)>>8)
	if k == a0 {
		l = R
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ci = *(*int32)(unsafe.Add(a, uint32((ch^R)&255<<2)+uint32(_consts[94])))
	S = ci ^ int32(uint32(R)>>8)
	if k == 3 {
		l = S
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ck = *(*int32)(unsafe.Add(a, uint32((cj^S)&255<<2)+uint32(_consts[94])))
	T = ck ^ int32(uint32(S)>>8)
	if k == 4 {
		l = T
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^T)&255<<2)+uint32(_consts[94])))
	U = cm ^ int32(uint32(T)>>8)
	if k == 5 {
		l = U
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^U)&255<<2)+uint32(_consts[94])))
	V = co ^ int32(uint32(U)>>8)
	if k == 6 {
		l = V
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^V)&255<<2)+uint32(_consts[94])))
	l = cq ^ int32(uint32(V)>>8)
a:
	return l ^ -1
c:
	q = H
	n = W
	r = X
	goto b
d:
	q = I
	n = Z
	r = aa
	goto b
e:
	q = J
	n = ab
	r = ac
	goto b
g:
	z = 0
	ae = q
	o = n
	af = ad
	ag = z
	ah = z
	ai = z
	aj = z
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	A = a9 ^ ae
	s = 22
	e = 1020
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(s)%32))&e)+uint32(_consts[95])))
	t = 14
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[96])))
	u = 6
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[97])))
	v = 255
	w = 2
	bd = *(*int32)(unsafe.Add(a, uint32(A&v<<(uint(w)%32))+uint32(_consts[98])))
	ak = ba ^ (bb ^ (bc ^ bd))
	be = *(*int32)(unsafe.Add(a, uint32(o+16)))
	B = be ^ aj
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(s)%32))&e)+uint32(_consts[95])))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[96])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[97])))
	bi = *(*int32)(unsafe.Add(a, uint32(B&v<<(uint(w)%32))+uint32(_consts[98])))
	al = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = bj ^ ai
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(s)%32))&e)+uint32(_consts[95])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[96])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[97])))
	bn = *(*int32)(unsafe.Add(a, uint32(C&v<<(uint(w)%32))+uint32(_consts[98])))
	am = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(o+8)))
	D = bo ^ ag
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(s)%32))&e)+uint32(_consts[95])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[96])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[97])))
	bs = *(*int32)(unsafe.Add(a, uint32(D&v<<(uint(w)%32))+uint32(_consts[98])))
	an = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(o+4)))
	E = bt ^ ah
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(s)%32))&e)+uint32(_consts[95])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(t)%32))&e)+uint32(_consts[96])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[97])))
	bx = *(*int32)(unsafe.Add(a, uint32(E&v<<(uint(w)%32))+uint32(_consts[98])))
	ao = bu ^ (bv ^ (bw ^ bx))
	ap = af + -1
	if ap != 0 {
		ae = ak
		o = o + 20
		af = ap
		ag = an
		ah = ao
		ai = am
		aj = al
		goto k
	}
	aq = ak
	p = n + K*20 + -20
	ar = an
	as = ao
	at = am
	au = al
	goto h
}
func Fn8091(m *base.Module, l0 int32, l1 int32) int32 {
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
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bp + O
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = -1
	Z = bq + (dH ^ br)
	*(*uint8)(unsafe.Add(a, uint32(bp+dG))) = uint8(Z)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bs + O
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	dJ = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs+dI))) = uint8(dJ)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bt + O
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	bu = D + -3
	*(*uint8)(unsafe.Add(a, uint32(bt+dK))) = uint8(bu)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bu&255)+uint32(_consts[100]))))
	bv = l0 + 1176 + dL<<2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	dN = dM + O
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(dN)
	aa = (Z + br) & 65535
	if uint32(aa) < 256 {
		goto B
	}
	bw = int32(uint32(aa)>>7) + 19564320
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
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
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
	Fn8105(m, l0, bF, ae-af, 0)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d5
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if bG != 16 {
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(bH+d6))) = uint8(d7)
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bJ + bI
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+d8))) = uint8(d9)
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = uint16(bK)
	bM = bK
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = bM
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
	Fn8083(m, l0)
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
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = al + E
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cf))) = uint8(S)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = am + E
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(am+cg))) = uint8(S)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = an + E
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = aq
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
	Fn8105(m, l0, as, F-T, 1)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cl
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if at != 16 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(au+cm))) = uint8(cn)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + av
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+co))) = uint8(cp)
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uint16(ax)
	az = ax
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = az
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
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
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
	Fn8105(m, l0, aF, F-U, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cF
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if aG != 16 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH + aI
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(aH+cG))) = uint8(cH)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ + aI
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+cI))) = uint8(cJ)
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = uint16(aK)
	aM = aK
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = aM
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
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+cq))) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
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
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cK))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bR + P
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+eq))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bT + P
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(bT+er))) = uint8(bS)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bU + P
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bQ)
	bV = ah + bQ<<2
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	eu = et + P
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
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
	Fn8105(m, l0, bX, ey-ag, 0)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ez
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	if bY != 16 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bZ + b0
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+eA))) = uint8(eB)
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b1 + b0
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(b1+eC))) = uint8(eD)
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = uint16(b2)
	b4 = b2
am:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = b4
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
	bw = 19564064 + aa
	goto C
G:
	if bG < 8 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bL + 1
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(bL+ea))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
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
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(b3+eE))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = uint16(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	b4 = eH + -8
	goto am
ao:
	i = b5
	goto ap
}
func Fn8099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bD = 19564000
	bE = 19563936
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
	D = 19563808
	E = 19563872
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
func Fn8329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(a2)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	a9 = *(*int32)(unsafe.Add(a, _consts[105]))
	ba = Fn12634(m, a9, 16856936, e)
	a = m.M
x:
	m.G0 = e + 48
	Fn8346(m, d, Z, l2, l3, v, 5136, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(a3)
	w = 16
	*(*int64)(unsafe.Add(a, uint32(b+w))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bc = *(*int32)(unsafe.Add(a, _consts[105]))
	bd = m.G0
	x = bd - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	be = Fn12717(m, bc, 16856936, b)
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
	aj = 4471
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
	bp = Fn8251(m, A)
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
	bt = Fn8251(m, A)
	a = m.M
	if bt != 0 {
		goto g
	}
K:
	c = 1
	goto a
E:
	aj = 4470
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
	bC = Fn8251(m, F)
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
	bG = Fn8251(m, F)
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
	bw = Fn8251(m, A)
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
	bJ = Fn8251(m, F)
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
	aK = Fn8347(m, l0+480, L, s, s+b9)
	a = m.M
	if aK != 0 {
		aL = aK
		goto k
	}
	c = 1
	goto a
k:
	aM = Fn8260(m, l0, aL)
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
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[106]))))
	bL = 5
	bM = int32(uint32(bJ)>>(uint(bL)%32)) << 2
	cW = *(*int32)(unsafe.Add(a, uint32(cV<<(uint(bL)%32)|bM)+uint32(_consts[107])))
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
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[108]))))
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
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[108]))))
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
	cq = Fn8483(m, l0, l1+4, b, l3)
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
	cl = Fn8503(m, l0, l1+6, b, l3)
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
	cp = Fn8481(m, bi, base.I32_extend8_s(bh))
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
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[106]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cy = *(*int32)(unsafe.Add(a, uint32(cx<<5|int32(uint32(bs)>>3)&28)+uint32(_consts[107])))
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
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[109]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cD = *(*int32)(unsafe.Add(a, uint32(cC<<5|int32(uint32(bv)>>3)&28)+uint32(_consts[107])))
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
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[106]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<5|int32(uint32(bE)>>3)&28)+uint32(_consts[107])))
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
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[109]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cU = *(*int32)(unsafe.Add(a, uint32(cT<<5|int32(uint32(bH)>>3)&28)+uint32(_consts[107])))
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
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[109]))))
	cY = *(*int32)(unsafe.Add(a, uint32(cX<<5|bM)+uint32(_consts[107])))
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
	db = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[109]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dc = *(*int32)(unsafe.Add(a, uint32(db<<5|int32(uint32(bW)>>3)&28)+uint32(_consts[107])))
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
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[109]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<5|int32(uint32(ac)>>3)&28)+uint32(_consts[107])))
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
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cF, c, U, C, cG, V, D, h, cH, cI, a6, W, cJ, cK, cL, cM int32
	var o, a7, a8, cN, cO, cP, cQ, X, a9, cR, ba, d, cS, bb, Y, p int32
	var Z, cT, bc, cU, aa, i, aE, bd, be, E, bf, q, cV, F, cW, e int32
	var cX, r, cY, bg, G, s, t, ab, bh, bi, bj, bk, ac, bl, ad, bm int32
	var aF, aG, aH, j, k, aI, cZ, ae, H, c0, c1, af, bn, u, aJ, bo int32
	var ag, ah, bp, bq, c2, aK, br, aL, ai, bs, bt, bu, bv, aM, c3, aj int32
	var bw, ak, bx, c4, I, by, bz, bA, aN, c5, c6, bB, c7, c8, c9, J int32
	var bC, bD, bE, aO, da, db, dc, aP, bF, bG, dd, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, al, v, am, de, bP, df, an, K, aQ, bQ, bR, bS, bT int32
	var w, dg, L, dh, f, di, x, dj, bU, N, y, z, ao, bV, bW, bX int32
	var bY, ap, bZ, aq, b0, aR, aS, aT, l, n, aU, dk, ar, O, dl, dm int32
	var b1, as, A, aV, at, au, aW, b2, aX, av, b3, aY, b4, aw, b5, ax int32
	var b6, dn, P, b7, b8, b9, aZ, do, dp, ca, dq, dr, ds, Q, cb, cc int32
	var cd, a0, dt, du, dv, ce, a1, cf, dw, cg, ch, ci, cj, ck, B, ay int32
	var cl, az, a2, cm, aA, g, cn, dx, b, co, aB, dy, dz, dA, dB, aC int32
	var dC, cp, cq, cr, cs, ct, cu, aD, cv, dD, R, cw, cx, cy, a3, dE int32
	var dF, cz, dG, dH, dI, S, cA, cB, cC, a4, dJ, dK, dL, cD, cE, a5 int32
	var dM, dN, dO, T int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8 int64
	_, _, _, _ = cT, cX, de, di
	cF = m.G0
	c = cF - 112
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U == 20187664 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	if 1073741823 < C {
		V = U
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = C + 1
	if C == 1073741823 {
		V = U
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = C
	if C != 0 {
		V = U
		goto f
	}
	Fn2144(m, 20187664)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = cG
f:
	if V == 20216096 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1073741824 <= D {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = D + 1
	if D == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, 20216096)
	a = m.M
g:
	h = Fn571(m, l2)
	a = m.M
	if h != 0 {
		goto H
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = cI + 88
	W = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cH
	if W == 0 {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cK = *(*int32)(unsafe.Add(a, _consts[112]))
	if cK == 2 {
		goto J
	}
	cL = 0
	cM = m.G0
	o = cM - 16
	m.G0 = o
	a7 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = cL
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c + 111
	cN = *(*int32)(unsafe.Add(a, _consts[112]))
	if cN != 2 {
		goto K
	}
	Fn4273(m, a8)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = a7
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if cP == cO {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = o + 16
J:
	cQ = *(*int32)(unsafe.Add(a, _consts[115]))
	if cJ == cQ {
		goto L
	}
	X = c + 72
	a9 = 0
	cR = m.G0
	ba = 48
	d = cR - ba
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a9)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cS)
	Fn11411(m, d+36, d+47)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = dS
	m.G0 = d + ba
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	az = c + 72
	dT = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
e:
	m.G0 = c + 112
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
d:
	Fn2144(m, T)
	a = m.M
	goto a
N:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn11121(m, dO, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11121(m, dN, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a2 = l1 + 4
	cm = l1 + 36
	aA = c + 32
m:
	g = c + 24
	cn = 0
	dx = m.G0
	b = dx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	co = Fn597(m, h, b+8)
	a = m.M
	if co < cn {
		goto P
	}
	if co != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
n:
	m.G0 = b + 96
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cp == 2 {
		goto R
	}
	if cp&1 == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	d5 = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	goto e
I:
	B = c + 72
	ay = Fn12722(m, 8)
	a = m.M
	if ay != 0 {
		goto T
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bO + 1
U:
	al = l1 + 36
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	am = 8
	de = base.B2i32(uint32(am) < uint32(v))
	if uint32(am) < uint32(v) {
		goto V
	}
	bP = am
W:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(am) < uint32(v) {
		goto X
	}
	an = v
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(K) <= uint32(bP-an) {
		ar = v
		goto o
	}
	aQ = an + K
	if uint32(aQ) < uint32(an) {
		goto p
	}
	bQ = 0
	bR = aQ - base.B2i32(aQ != bQ)
	if bR < bQ {
		goto p
	}
	bS = 16
	bT = c + bS
	w = int32(1) << (uint(32-base.I32_clz(bR)) % 32)
	dg = m.G0
	L = dg - bS
	m.G0 = L
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	di = base.B2i32(8 < uint32(f))
	if 8 < uint32(f) {
		goto Z
	}
	x = f
aa:
	if uint32(w) < uint32(x) {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = l1 + 4
	if 8 < uint32(f) {
		goto ac
	}
	N = bU
ad:
	if 8 < uint32(f) {
		goto ae
	}
	y = 8
af:
	if uint32(w) < 9 {
		goto ag
	}
	if f == w {
		aR = -1
		goto h
	}
	z = w << 2
	ao = 0
	if uint32(w) <= 1073741823 {
		goto ah
	}
	l = ao
	n = z
b:
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(bT))) = l
	m.G0 = L + 16
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == -1 {
		goto ai
	}
	if aU != 0 {
		goto N
	}
p:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb + 1
aj:
	Y = l1 + 36
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = 8
	cT = base.B2i32(uint32(Z) < uint32(p))
	if uint32(Z) < uint32(p) {
		goto ak
	}
	bc = Z
al:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Z) < uint32(p) {
		goto am
	}
	aa = p
an:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) <= uint32(bc-aa) {
		ae = p
		goto q
	}
	aE = aa + i
	if uint32(aE) < uint32(aa) {
		goto r
	}
	bd = 0
	be = aE - base.B2i32(aE != bd)
	if be < bd {
		goto r
	}
	E = 8
	bf = c + E
	q = int32(1) << (uint(32-base.I32_clz(be)) % 32)
	cV = m.G0
	F = cV - 16
	m.G0 = F
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cX = base.B2i32(uint32(E) < uint32(e))
	if uint32(E) < uint32(e) {
		goto ao
	}
	r = e
ap:
	if uint32(q) < uint32(r) {
		goto aq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = l1 + 4
	if uint32(E) < uint32(e) {
		goto ar
	}
	G = bg
as:
	if uint32(E) < uint32(e) {
		goto at
	}
	s = 8
au:
	if uint32(q) < 9 {
		goto av
	}
	if e == q {
		aF = -1
		goto i
	}
	t = q << 2
	ab = 0
	if uint32(q) <= 1073741823 {
		goto aw
	}
	j = ab
	k = t
c:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bf))) = j
	m.G0 = F + 16
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI == -1 {
		goto ax
	}
	if aI != 0 {
		goto O
	}
r:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11406(m, o+4)
	a = m.M
	goto l
q:
	H = l1 + 4
	if 9 <= uint32(ae) {
		goto ay
	}
	af = 8
	bn = H
	u = ae
	aJ = Y
az:
	if uint32(af) <= uint32(u) {
		ai = 0
		bs = u
		goto aA
	}
	bo = 0
	ag = bo
	ah = bo
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) < uint32(bp) {
		goto aC
	}
	bq = bp
aD:
	if uint32(bq) <= uint32(ag) {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c2+ah)))
	br = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(bn+u<<2+ah))) = aK
	aL = ag + 1
	if u-af+aL != 0 {
		ag = aL
		ah = ah + 4
		goto aB
	}
	ai = aL
	bs = af
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) < uint32(bt) {
		goto aG
	}
	bu = bt
aH:
	if uint32(bu) <= uint32(ai) {
		goto s
	}
	bv = ai
	aM = ai << 2
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c3+aM)))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aJ:
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(ak) < 9 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if bx != ak {
		bB = bx
		goto t
	}
	c4 = m.G0
	I = c4 - 16
	m.G0 = I
	by = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(by) < 9 {
		bA = by
		goto aL
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bz < 0 {
		goto aM
	}
	bA = bz
aL:
	Fn8671(m, I+8, l1, int32(1)<<(uint(32-base.I32_clz(bA))%32))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aN == -1 {
		goto aN
	}
	if aN != 0 {
		goto aO
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bc = p
	goto al
am:
	aa = cU
	goto an
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	ae = cZ
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	j = -1
	k = aH
	goto c
aq:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	r = cW
	goto ap
ar:
	G = cY
	goto as
at:
	s = e
	goto au
i:
	j = aF
	k = s
	goto c
aP:
	Fn12725(m, G)
	a = m.M
	aF = bh
	goto i
aw:
	if uint32(t) <= 2147483644 {
		goto aQ
	}
	j = ab
	k = t
	goto c
av:
	bh = -1
	if uint32(e) < 9 {
		aF = bh
		goto i
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	bj = r << 2
	if bj == bi {
		goto aR
	}
	base.MemoryCopy(m, bg, G, bj)
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	bk = s << 2
	if 1073741823 < uint32(e) {
		goto aS
	}
	if uint32(bk) < 2147483645 {
		goto aP
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	Fn8600(m, 20105300, 43, F+8, 19575720, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if uint32(e) < 9 {
		goto aT
	}
	ac = s << 2
	if 1073741823 < uint32(e) {
		j = ab
		k = ac
		goto c
	}
	if 2147483645 <= uint32(ac) {
		j = ab
		k = ac
		goto c
	}
	bl = Fn12728(m, G, t)
	a = m.M
	if bl == 0 {
		goto u
	}
	aG = bl
	aH = ac
	goto j
aU:
	bm = r << 2
	if bm == 0 {
		aG = ad
		aH = s
		goto j
	}
	base.MemoryCopy(m, ad, G, bm)
	aG = ad
	aH = s
	goto j
u:
	j = 4
	k = t
	goto c
aT:
	ad = Fn12722(m, t)
	a = m.M
	if ad != 0 {
		goto aU
	}
	goto u
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = ae
	bn = c1
	u = c0
	aJ = H
	goto az
aE:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u + ag
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bN
	if bN != 0 {
		goto a
	}
	T = l2
	goto d
aC:
	bq = i
	goto aD
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL
	if bL == 0 {
		T = l2
		goto d
	}
	goto a
aG:
	bu = i
	goto aH
v:
	bH = bv + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) < uint32(bI) {
		goto aV
	}
	bJ = bI
aW:
	if uint32(bH) < uint32(bJ) {
		bv = bH
		aM = aM + 4
		goto aI
	}
	goto s
aK:
	if ak != 8 {
		aP = Y
		bF = H
		bG = ak
		goto w
	}
	c9 = m.G0
	J = c9 - 16
	m.G0 = J
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bC) < 9 {
		bE = bC
		goto aX
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bD < 0 {
		goto aY
	}
	bE = bD
aX:
	Fn8671(m, J+8, l1, int32(1)<<(uint(32-base.I32_clz(bE))%32))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aO == -1 {
		goto aZ
	}
	if aO != 0 {
		goto a0
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c7+bB<<2))) = aj
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c8 + 1
	goto v
a1:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = c6
	goto t
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8571(m, aN, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.G0 = I + 16
	goto a1
w:
	*(*int32)(unsafe.Add(a, uint32(bF+bG<<2))) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dd + 1
	goto v
a2:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = H
	bF = dc
	bG = db
	goto w
a0:
	da = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8571(m, aO, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.G0 = J + 16
	goto a2
aV:
	bJ = i
	goto aW
o:
	O = l1 + 4
	if 9 <= uint32(ar) {
		goto a3
	}
	b1 = O
	as = 8
	A = ar
	aV = al
a4:
	if uint32(as) <= uint32(A) {
		av = 0
		b3 = A
		goto a5
	}
	at = 16
	au = 0
a6:
	if K == au {
		goto a7
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2+at)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b1+A<<2+at+-16))) = aW
	aX = au + 1
	if A-as+aX != 0 {
		at = at + 4
		au = aX
		goto a6
	}
	av = aX
	b3 = as
a5:
	*(*int32)(unsafe.Add(a, uint32(aV))) = b3
	if uint32(K) <= uint32(av) {
		goto x
	}
	aY = av<<2 + l2 + 16
	b4 = K - av
a9:
	aw = *(*int32)(unsafe.Add(a, uint32(aY)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b5 + 1
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ax) < 9 {
		goto bb
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b6 != ax {
		ca = b6
		goto y
	}
	dn = m.G0
	P = dn - 16
	m.G0 = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(b7) < 9 {
		b9 = b7
		goto bc
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b8 < 0 {
		goto bd
	}
	b9 = b8
bc:
	Fn8671(m, P+8, l1, int32(1)<<(uint(32-base.I32_clz(b9))%32))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aZ == -1 {
		goto be
	}
	if aZ != 0 {
		goto bf
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bP = v
	goto W
X:
	an = df
	goto Y
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	ar = dk
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	l = -1
	n = aT
	goto b
ab:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	x = dh
	goto aa
ac:
	N = dj
	goto ad
ae:
	y = f
	goto af
h:
	l = aR
	n = y
	goto b
bg:
	Fn12725(m, N)
	a = m.M
	aR = bV
	goto h
ah:
	if uint32(z) <= 2147483644 {
		goto bh
	}
	l = ao
	n = z
	goto b
ag:
	bV = -1
	if uint32(f) < 9 {
		aR = bV
		goto h
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	bX = x << 2
	if bX == bW {
		goto bi
	}
	base.MemoryCopy(m, bU, N, bX)
bi:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = x
	bY = y << 2
	if 1073741823 < uint32(f) {
		goto bj
	}
	if uint32(bY) < 2147483645 {
		goto bg
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	Fn8600(m, 20105300, 43, L+8, 19575720, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if uint32(f) < 9 {
		goto bk
	}
	ap = y << 2
	if 1073741823 < uint32(f) {
		l = ao
		n = ap
		goto b
	}
	if 2147483645 <= uint32(ap) {
		l = ao
		n = ap
		goto b
	}
	bZ = Fn12728(m, N, z)
	a = m.M
	if bZ == 0 {
		goto z
	}
	aS = bZ
	aT = ap
	goto k
bl:
	b0 = x << 2
	if b0 == 0 {
		aS = aq
		aT = y
		goto k
	}
	base.MemoryCopy(m, aq, N, b0)
	aS = aq
	aT = y
	goto k
z:
	l = 4
	n = z
	goto b
bk:
	aq = Fn12722(m, z)
	a = m.M
	if aq != 0 {
		goto bl
	}
	goto z
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = dm
	as = ar
	A = dl
	aV = O
	goto a4
a7:
	*(*int32)(unsafe.Add(a, uint32(aV))) = A + au
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cj {
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ck
	if ck == 0 {
		T = l2
		goto d
	}
	goto a
x:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci
	if ci == 0 {
		T = l2
		goto d
	}
	goto a
A:
	cg = b4 + -1
	if cg != 0 {
		aY = aY + 4
		b4 = cg
		goto a9
	}
	goto x
bb:
	if ax != 8 {
		ce = ax
		a1 = al
		cf = O
		goto B
	}
	ds = m.G0
	Q = ds - 16
	m.G0 = Q
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(cb) < 9 {
		cd = cb
		goto bm
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cc < 0 {
		goto bn
	}
	cd = cc
bm:
	Fn8671(m, Q+8, l1, int32(1)<<(uint(32-base.I32_clz(cd))%32))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if a0 == -1 {
		goto bo
	}
	if a0 != 0 {
		goto bp
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dq+ca<<2))) = aw
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dr + 1
	goto A
bq:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = dp
	goto y
bf:
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8571(m, aZ, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.G0 = P + 16
	goto bq
B:
	*(*int32)(unsafe.Add(a, uint32(cf+ce<<2))) = aw
	dw = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dw + 1
	goto A
br:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = du
	a1 = O
	cf = dv
	goto B
bp:
	dt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8571(m, a0, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.G0 = Q + 16
	goto br
T:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19765396
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cl)
	goto M
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	aC = b + 56
	dX = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = d4
	dC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = dC
	goto n
bs:
	Fn8566(m, b+56)
	a = m.M
	goto C
bt:
	Fn8565(m, b+56, aB)
	a = m.M
	goto C
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto n
P:
	aB = Fn4125(m)
	a = m.M
	if aB == 0 {
		goto bs
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dz = *(*int32)(unsafe.Add(a, _consts[112]))
	if dz == 2 {
		goto bu
	}
	Fn8564(m, b+95)
	a = m.M
bu:
	dA = *(*int32)(unsafe.Add(a, _consts[115]))
	if dy != dA {
		goto bt
	}
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if uint32(aD) < 9 {
		goto bv
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cv != aD {
		cz = cv
		goto D
	}
	dD = m.G0
	R = dD - 16
	m.G0 = R
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(cw) < 9 {
		cy = cw
		goto bw
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cx < 0 {
		goto bx
	}
	cy = cx
bw:
	Fn8671(m, R+8, l1, int32(1)<<(uint(32-base.I32_clz(cy))%32))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a3 == -1 {
		goto by
	}
	if a3 != 0 {
		goto bz
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct == 0 {
		T = h
		goto d
	}
	goto a
bv:
	if aD != 8 {
		cD = aD
		cE = a2
		a5 = cm
		goto E
	}
	dI = m.G0
	S = dI - 16
	m.G0 = S
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(cA) < 9 {
		cC = cA
		goto bA
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cB < 0 {
		goto bB
	}
	cC = cB
bA:
	Fn8671(m, S+8, l1, int32(1)<<(uint(32-base.I32_clz(cC))%32))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if a4 == -1 {
		goto bC
	}
	if a4 != 0 {
		goto bD
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dG+cz<<2))) = cu
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + 1
	goto m
bE:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = dF
	goto D
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8571(m, a3, dE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.G0 = R + 16
	goto bE
E:
	*(*int32)(unsafe.Add(a, uint32(cE+cD<<2))) = cu
	dM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dM + 1
	goto m
bF:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = dK
	cE = dL
	a5 = a2
	goto E
bD:
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8571(m, a4, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.G0 = S + 16
	goto bF
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b3, b, D, b4, A, b5, v, ax, W, X, ay, az, aA, Y, aB, b6 int32
	var aC, Z, aa, B, aD, b7, E, F, b8, b9, aE, l, aF, aG, aH, aI int32
	var aJ, ab, aK, ca, aL, cb, r, aM, ac, aN, aO, ad, cc, cd, i, aP int32
	var j, aQ, ce, aR, aS, ae, aT, aU, C, G, cf, w, cg, H, ch, ci int32
	var cj, I, aV, aW, aX, aY, aZ, a0, af, a1, a2, a3, a4, a5, a6, ck int32
	var a7, cl, cm, cn, n, co, ag, J, a8, a9, ah, ba, o, cp, f, p int32
	var K, cq, cr, cs, L, bb, bc, s, N, bd, k, be, ct, c, bf, O int32
	var cu, cv, cw, cx, P, cy, cz, bg, cA, g, bh, bi, Q, ai, h, bj int32
	var bk, bl, bm, aj, bn, cB, bo, cC, d, cD, cE, bp, R, cF, cG, cH int32
	var cI, x, bq, br, cJ, cK, cL, cM, S, bs, cN, bt, e, cO, ak, bu int32
	var al, bv, cP, cQ, bw, cR, cS, cT, cU, cV, bx, by, bz, bA, am, bB int32
	var cW, bC, cX, cY, an, cZ, ao, T, c0, c1, c2, y, U, bD, bE, bF int32
	var bG, bH, ap, aq, bI, bJ, bK, t, c3, c4, c5, c6, u, ar, bL, c7 int32
	var bM, as, bN, c8, c9, da, db, dc, at, bO, bP, bQ, dd, q, de, bR int32
	var bS, bT, bU, df, dg, z, V, bV, au, bW, av, aw, bX, bY, bZ, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, b0, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, b1, dL int64
	var dM, dN, dO, b2, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1 int64
	b3 = m.G0
	b = b3 - 144
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if b4&32 != 0 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < A {
		v = D
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = A + 1
	if A == 1073741823 {
		v = D
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = A
	if A != 0 {
		v = D
		goto c
	}
	Fn2144(m, 20190240)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = b5
c:
	if v == 20213584 {
		goto h
	}
	ax = 20213584
	W = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if W != 0 {
		goto G
	}
	X = v
H:
	if X != ax {
		goto I
	}
	aa = 1
i:
	if aa != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741824 <= B {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = B + 1
	if B == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, 20213584)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= aD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD + 1
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
a:
	m.G0 = b + 144
	return
j:
	if s == 0 {
		goto K
	}
	bW = s
	av = au
L:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY
	if bY != 0 {
		goto k
	}
	Fn2144(m, aw)
	a = m.M
k:
	bZ = bW + -1
	if bZ != 0 {
		bW = bZ
		av = av + 4
		goto L
	}
K:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if dh == 0 {
		goto a
	}
	Fn12726(m, au)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dY = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	au = Q
	goto j
M:
	z = b + 104
	V = Fn12722(m, 8)
	a = m.M
	if V != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if dg == 0 {
		goto a
	}
	Fn12726(m, Q)
	a = m.M
	goto a
O:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = df
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto l
Q:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 4, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dd = m.G0
	q = dd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19590479
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(ag) {
		goto o
	}
	J = ag << 2
	if 2147483645 <= uint32(J) {
		goto o
	}
	if J != 0 {
		goto U
	}
	a9 = 0
	ah = 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ba {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba + 1
W:
	o = b + 104
	cp = m.G0
	f = cp - 80
	m.G0 = f
	p = Fn571(m, l1)
	a = m.M
	if p != 0 {
		goto X
	}
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = *(*int32)(unsafe.Add(a, _consts[112]))
	if cr == 2 {
		goto Z
	}
	Fn8564(m, f+79)
	a = m.M
Z:
	cs = *(*int32)(unsafe.Add(a, _consts[115]))
	if cq == cs {
		goto aa
	}
	Fn8565(m, f+40, K)
	a = m.M
ab:
	L = f + 40
	dv = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dy
	Fn8600(m, 19764688, 29, f, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b7 = 0
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	if F == b7 {
		goto ac
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119]))) = b9 + -1
	Fn2197(m, F)
	a = m.M
	l = F
ad:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ab = l + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ab
	aK = l + -4
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | ca&3
	*(*int32)(unsafe.Add(a, uint32(l+28))) = aF
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(l+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aF
	aL = aG + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = ab
	r = l
ae:
	if r == 0 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM + 1
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aN = l1
	aO = ac
ag:
	if aO == -1 {
		goto S
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cc = Fn1785(m, aN, b+4, b+16, b+56, ad)
	a = m.M
	if cc == 0 {
		goto ah
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd + -1
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ai:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
aj:
	Fn9620(m, b+56, i, l2, l3)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ce == 0 {
		goto ak
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a2
	if a2 != 0 {
		goto q
	}
	Fn2144(m, af)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
f:
	aa = Z
	goto i
G:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aA < 1 {
		Z = az
		goto f
	}
	Y = W + 16
	aB = aA
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b6 == ax {
		goto am
	}
	aC = aB + -1
	if aC == 0 {
		Z = az
		goto f
	}
	Y = Y + 4
	aB = aC
	goto al
an:
	Z = 0
	goto f
I:
	ay = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if ay != 0 {
		X = ay
		goto H
	}
	goto an
am:
	aa = 1
	goto i
ac:
	aE = Fn4220(m, 20190240)
	a = m.M
	if aE != 0 {
		l = aE
		goto ad
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto ae
ao:
	cn = m.G0
	n = cn - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19590536
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if ck != cl {
		goto ao
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = a7
	aO = cm
	goto ag
ak:
	C = b + 16
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cf = m.G0
	w = cf - 48
	m.G0 = w
	cg = Fn1807(m, r, G, j)
	a = m.M
	if -1 < cg {
		b0 = 0
		goto aq
	}
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ar
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ci = *(*int32)(unsafe.Add(a, _consts[112]))
	if ci == 2 {
		goto as
	}
	Fn8564(m, w+47)
	a = m.M
as:
	cj = *(*int32)(unsafe.Add(a, _consts[115]))
	if ch == cj {
		goto at
	}
	Fn8565(m, w+8, H)
	a = m.M
au:
	I = w + 8
	dm = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dp
	b0 = 1
aq:
	*(*int64)(unsafe.Add(a, uint32(C))) = b0
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, j)
	a = m.M
s:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto t
	}
	Fn2144(m, G)
	a = m.M
t:
	m.G0 = w + 48
	dq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dq != 1 {
		goto ap
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU
	if aU != 0 {
		goto u
	}
	Fn2144(m, ae)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
at:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8566(m, w+8)
	a = m.M
	goto au
U:
	a8 = Fn12723(m, J)
	a = m.M
	if a8 == 0 {
		goto R
	}
	a9 = ag
	ah = a8
	goto V
av:
	s = 0
	N = 0
	bd = ah
aw:
	k = b + 56
	be = 0
	ct = m.G0
	c = ct - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	bf = Fn597(m, p, c+8)
	a = m.M
	if bf < be {
		goto ax
	}
	if bf != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
v:
	m.G0 = c + 96
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch cz {
	case 0:
		goto az
	default:
	case 2:
		goto aA
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	bg = 16
	cA = m.G0
	g = cA - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + bg
	b1 = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b1)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b1)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+bg, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	if bc != 0 {
		goto w
	}
	Fn2144(m, l1)
	a = m.M
w:
	m.G0 = f + 80
	goto av
Y:
	Fn8566(m, f+40)
	a = m.M
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	P = c + 56
	dz = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = dG
	cy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = cy
	goto v
aB:
	Fn8566(m, c+56)
	a = m.M
	goto x
aC:
	Fn8565(m, c+56, O)
	a = m.M
	goto x
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto v
ax:
	O = Fn4125(m)
	a = m.M
	if O == 0 {
		goto aB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[112]))
	if cv == 2 {
		goto aD
	}
	Fn8564(m, c+95)
	a = m.M
aD:
	cw = *(*int32)(unsafe.Add(a, _consts[115]))
	if cu != cw {
		goto aC
	}
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9620(m, b+56, t, l2, l3)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c3 != 0 {
		goto O
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != c5 {
		at = bd
		goto y
	}
	c6 = m.G0
	u = c6 - 16
	m.G0 = u
	ar = 4
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bM = bL << 1
	if uint32(ar) < uint32(bM) {
		goto aE
	}
	as = ar
aF:
	bN = 4
	Fn8635(m, u+ar, bL, c7, as, bN, bN)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if c8 != 1 {
		goto aG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	da = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, c9, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto z
	}
	Fn2144(m, p)
	a = m.M
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 0
	h = Fn2624(m, 20213584, ai)
	a = m.M
	if h == ai {
		d = ai
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h+20))) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+3836)))
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = h + -8
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj
	bn = h + -4
	cB = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm | cB&3
	bo = bj + 3824
	cC = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cC + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl))) = aj
	d = h
aH:
	if d != 0 {
		goto aI
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = cE + 88
	R = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cD
	if R == 0 {
		goto M
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cG = *(*int32)(unsafe.Add(a, _consts[112]))
	if cG == 2 {
		goto aJ
	}
	cH = 0
	cI = m.G0
	x = cI - 16
	m.G0 = x
	bq = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = cH
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b + 143
	cJ = *(*int32)(unsafe.Add(a, _consts[112]))
	if cJ != 2 {
		goto aK
	}
	Fn4273(m, br)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bq
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if cL == cK {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = x + 16
aJ:
	cM = *(*int32)(unsafe.Add(a, _consts[115]))
	if cF == cM {
		goto Q
	}
	S = b + 104
	bs = 0
	cN = m.G0
	bt = 48
	e = cN - bt
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bs)
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cO)
	Fn11411(m, e+36, e+47)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = dO
	m.G0 = e + bt
	goto b
aI:
	if s == 0 {
		goto P
	}
	ak = Q
	bu = N
aL:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bv == 20213584 {
		goto aM
	}
	cP = Fn2627(m, bv, 20213584)
	a = m.M
	if cP == 0 {
		goto aN
	}
aM:
	cQ = Fn2470(m, d, al)
	a = m.M
	an = cQ
B:
	if -1 < an {
		goto aO
	}
	cZ = m.G0
	ao = cZ - 16
	m.G0 = ao
	T = Fn4125(m)
	a = m.M
	if T == 0 {
		b2 = 0
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c1 = *(*int32)(unsafe.Add(a, _consts[112]))
	if c1 == 2 {
		goto aQ
	}
	Fn8564(m, ao+15)
	a = m.M
aQ:
	c2 = *(*int32)(unsafe.Add(a, _consts[115]))
	if c0 == c2 {
		goto aR
	}
	Fn8565(m, b+64, T)
	a = m.M
	b2 = 1
aP:
	*(*int64)(unsafe.Add(a, uint32(b+56))) = b2
	m.G0 = ao + 16
	dP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if dP != 1 {
		goto aS
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(o))) = dT
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
aK:
	Fn11406(m, x+4)
	a = m.M
	goto A
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	bH = s
	ap = Q
aV:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	if bJ != 0 {
		goto C
	}
	Fn2144(m, aq)
	a = m.M
C:
	bK = bH + -1
	if bK != 0 {
		bH = bK
		ap = ap + 4
		goto aV
	}
	goto l
aO:
	bG = bu + -4
	if bG != 0 {
		ak = ak + 4
		bu = bG
		goto aL
	}
	goto aU
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bw == 20214160 {
		goto aW
	}
	cR = Fn2627(m, bw, 20214160)
	a = m.M
	if cR == 0 {
		goto D
	}
aW:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if cS != 1 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cT != 20214160 {
		goto g
	}
	cU = Fn4225(m, d)
	a = m.M
	if cU != 0 {
		goto g
	}
	cV = Fn4225(m, al)
	a = m.M
	if cV == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+3836)))
	bz = by + 4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	am = d + -8
	*(*int32)(unsafe.Add(a, uint32(bA))) = am
	bB = d + -4
	cW = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA | cW&3
	bC = bx + 3824
	cX = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = by
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
g:
	cY = Fn2470(m, d, al)
	a = m.M
	an = cY
	goto B
D:
	Fn4147(m, 16960608, 3121)
	a = m.M
	an = -1
	goto B
aR:
	Fn8570(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	y = b + 104
	U = Fn12722(m, 8)
	a = m.M
	if U != 0 {
		goto aX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	goto aT
aX:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(U))) = 19765396
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bD)
	goto aY
y:
	*(*int32)(unsafe.Add(a, uint32(at+N))) = c4
	bO = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		goto E
	}
	Fn2144(m, t)
	a = m.M
E:
	s = bO
	N = N + 4
	bd = at
	goto aw
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = dc
	goto y
aE:
	as = bM
	goto aF
aG:
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	m.G0 = u + 16
	goto aZ
N:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(V))) = 19765396
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bV)
	goto b
}
func Fn9406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, b, g, cl, cm, cn, co, cp, cq, cr, aT, cs, aU, ct, W, X int32
	var cu, cv, aV, j, aW, aX, aY, aZ, a0, ay, a1, cw, a2, cx, d, az int32
	var l, cy, Y, aA, cz, cA, C, aB, cB, s, D, a3, cC, E, cD, cE int32
	var Z, cF, cG, cH, aa, a4, a5, a6, a7, a8, n, cI, cJ, f, cK, cL int32
	var ab, ac, cM, cN, a9, ba, aC, F, bb, bc, bd, be, bf, aD, bg, cO int32
	var bh, cP, k, ad, aE, ae, G, cQ, bi, aF, cR, cS, bj, cT, cU, cV int32
	var H, af, bk, cW, ag, ah, cX, cY, I, cZ, bl, ai, aG, bm, bn, aH int32
	var aj, aI, t, c0, J, bo, ak, bp, c1, h, bq, br, c2, c3, c4, u int32
	var bs, bt, c5, c6, c7, aJ, bu, c8, i, aK, c9, da, db, bv, bw, dc int32
	var K, dd, de, bx, al, df, dg, dh, di, v, by, bz, dj, dk, dl, dm int32
	var am, bA, dn, bB, e, do, w, an, bC, bD, bE, bF, bG, dp, dq, L int32
	var bH, aL, dr, x, N, bI, ds, O, dt, du, ao, dv, dw, dx, ap, bJ int32
	var bK, bL, bM, dy, P, aM, o, aN, dz, dA, dB, bN, bO, dC, aq, dD int32
	var aO, ar, dE, dF, dG, y, as, bP, bQ, bR, dH, Q, R, dI, z, S int32
	var dJ, at, dK, dL, dM, au, bS, bT, bU, bV, dN, c, bW, p, dO, av int32
	var aP, dP, dQ, dR, dS, T, bX, aQ, dT, A, U, bY, dU, V, dV, dW int32
	var aw, dX, dY, dZ, ax, bZ, b0, b1, b2, b3, b4, d0, B, aR, b5, d1 int32
	var d2, d3, b6, b7, b8, b9, q int32
	var d4, d5, d6, d7, d8, ca, d9, ea, eb, ec, ed, r, cb, cc, aS, cd int64
	var ce, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, cf, ev, ew, ex, ey, cg, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, ch, eQ, eR, eS, eT, eU, eV int64
	var ci, eW, eX, eY, eZ, cj, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	_ = cZ
	ck = m.G0
	b = ck - 256
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if cl != 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+17)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ct = 0
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[118])))
	if X == ct {
		goto I
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[118]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119]))) = cv + -1
	Fn2197(m, X)
	a = m.M
	j = X
J:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+3836)))
	aZ = aY + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ay = j + -8
	*(*int32)(unsafe.Add(a, uint32(a0))) = ay
	a1 = j + -4
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 | cw&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = aW
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aW
	a2 = aX + 3824
	cx = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ay
	d = j
K:
	if d == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az != -2147483588 {
		goto M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto N
	}
	aA = 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
O:
	C = b + 208
	aB = b + 32
	cB = m.G0
	s = cB - 48
	m.G0 = s
	D = Fn3049(m, 19763840, 4)
	a = m.M
	if D == 0 {
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	E = Fn3049(m, a3, cC)
	a = m.M
	if E == 0 {
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cD == 0 {
		goto R
	}
	Fn12725(m, a3)
	a = m.M
R:
	cE = Fn1807(m, d, D, E)
	a = m.M
	if -1 < cE {
		ca = 0
		goto S
	}
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto T
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cG = *(*int32)(unsafe.Add(a, _consts[112]))
	if cG == 2 {
		goto U
	}
	Fn8564(m, s+47)
	a = m.M
U:
	cH = *(*int32)(unsafe.Add(a, _consts[115]))
	if cF == cH {
		goto V
	}
	Fn8565(m, s+8, Z)
	a = m.M
W:
	aa = s + 8
	d5 = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = d8
	ca = 1
S:
	*(*int64)(unsafe.Add(a, uint32(C))) = ca
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto k
	}
	Fn2144(m, E)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
l:
	m.G0 = s + 48
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if d9 != 1 {
		goto X
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	e5 = *(*int64)(unsafe.Add(a, uint32(g)))
	if e5 == 0 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if d0 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aR == 0 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b5 == 0 {
		goto Z
	}
	m.T0[b5].(func(*base.Module, int32))(m, aR)
	a = m.M
Z:
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d1 != 0 {
		Fn12726(m, aR)
		a = m.M
	}
b:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	e6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e9
	b8 = 20198636
	b9 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < b9 {
		q = b8
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = b9 + 1
	q = b8
c:
	m.G0 = b + 256
	return q
d:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if c9&32 != 0 {
		goto aa
	}
	if aK == 20193232 {
		goto ab
	}
	da = Fn2627(m, aK, 20193232)
	a = m.M
	if da == 0 {
		goto ac
	}
ab:
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, db, 16792923)
	a = m.M
	K = -1
n:
	if -1 < K {
		goto o
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = de + 88
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dd
	if al == 0 {
		goto ad
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dg = *(*int32)(unsafe.Add(a, _consts[112]))
	if dg == 2 {
		goto ae
	}
	dh = 0
	di = m.G0
	v = di - 16
	m.G0 = v
	by = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = dh
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 255
	dj = *(*int32)(unsafe.Add(a, _consts[112]))
	if dj != 2 {
		goto af
	}
	Fn4273(m, bz)
	a = m.M
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = by
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if dl == dk {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = v + 16
ae:
	dm = *(*int32)(unsafe.Add(a, _consts[115]))
	if df == dm {
		goto ag
	}
	am = b + 216
	bA = 0
	dn = m.G0
	bB = 48
	e = dn - bB
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bA)
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(do)
	Fn11411(m, e+36, e+47)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(am))) = eh
	m.G0 = e + bB
	ei = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
o:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto q
	}
	Fn2144(m, i)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
	if K < 0 {
		goto s
	}
ah:
	Fn9376(m, b+88, l1, cp)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dp == 0 {
		goto ai
	}
	P = b + 88
aj:
	ev = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
	goto a
ak:
	c2 = *(*int32)(unsafe.Add(a, _consts[120]))
	if c2 == 2 {
		goto al
	}
	c3 = 0
	c4 = m.G0
	u = c4 - 16
	m.G0 = u
	bs = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = c3
	bt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 255
	c5 = *(*int32)(unsafe.Add(a, _consts[120]))
	if c5 != 2 {
		goto am
	}
	Fn4273(m, bt)
	a = m.M
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bs
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if c7 == c6 {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = u + 16
al:
	aJ = *(*int32)(unsafe.Add(a, _consts[121]))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		i = aJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
	c8 = *(*int32)(unsafe.Add(a, _consts[121]))
	i = c8
	goto d
H:
	bq = 20198636
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741824 <= br {
		q = bq
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = br + 1
	q = bq
	goto c
L:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aV = Fn4220(m, 20190240)
	a = m.M
	if aV != 0 {
		j = aV
		goto J
	}
	Fn1777(m, 20193444)
	a = m.M
	d = 0
	goto K
an:
	Fn8571(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	c1 = m.G0
	h = c1 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 255
	ce = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ce)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ce)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 132
	cz = Fn9377(m, az, b+48)
	a = m.M
	if cz != 0 {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d4
	goto O
N:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = Fn12723(m, l)
	a = m.M
	if Y == 0 {
		goto an
	}
	if l == 0 {
		aA = Y
		goto j
	}
	base.MemoryCopy(m, Y, cy, l)
	aA = Y
	goto j
V:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8566(m, s+8)
	a = m.M
	goto W
X:
	a8 = 0
	n = Fn3050(m, 19580696, 3, 1, a8, a8)
	a = m.M
	if n == 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cI == -1 {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if f != 0 {
		goto aq
	}
	k = 20309452
g:
	if k == 0 {
		goto ar
	}
	if f == 0 {
		i = k
		goto d
	}
	ad = f << 4
	aE = k + 16
	ae = 0
as:
	if ad == 0 {
		goto at
	}
	G = cJ + ad
	cQ = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	switch cQ {
	default:
	case 1:
		goto au
	case 2:
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G+-8)))
	aF = *(*int32)(unsafe.Add(a, uint32(G+-4)))
	if -1 < aF {
		goto aw
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4116(m, cS, 16907809)
	a = m.M
	H = cR
h:
	if H != 0 {
		ak = H
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		k = 0
		goto g
	}
	if 20 < uint32(f) {
		goto ax
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = cL + f<<3
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
	if ac == cK {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122]))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104]))) = cN + -1
	Fn2197(m, ac)
	a = m.M
	aC = ac
ay:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = -1
	F = aC
az:
	bb = f << 2
	if bb == 0 {
		goto aA
	}
	base.MemoryFill(m, F+16, int32(0), bb)
aA:
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+3836)))
	be = bd + 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aD = F + -8
	*(*int32)(unsafe.Add(a, uint32(bf))) = aD
	bg = F + -4
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf | cO&3
	bh = bc + 3824
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cP + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd
	*(*int32)(unsafe.Add(a, uint32(be))) = aD
	k = F
	goto g
v:
	k = 0
	goto g
aB:
	ba = Fn4137(m)
	a = m.M
	if ba != 0 {
		F = ba
		goto az
	}
	goto v
u:
	a9 = Fn4222(m, 20216096, f)
	a = m.M
	if a9 != 0 {
		aC = a9
		goto ay
	}
	goto v
ax:
	if 536870907 < uint32(f) {
		goto aB
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(aE))) = ak
	bp = ae + 1
	if f != bp {
		ad = ad + -16
		aE = aE + 4
		ae = bp
		goto as
	}
	i = k
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	if f == ae {
		i = k
		goto d
	}
	c0 = m.G0
	J = c0 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b + 48
	bo = 20102848
	Fn9160(m, 0, J+8, bo, J+12, bo, 19579554, 223, 19615428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	r = *(*int64)(unsafe.Add(a, uint32(G+-8)))
	if 1029 < uint64(r+5) {
		goto aC
	}
	t = base.I32_wrap_i64(r)<<4 + 20252432
f:
	if t != 0 {
		ak = t
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	af = *(*int32)(unsafe.Add(a, uint32(G+-12)))
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= bk {
		ak = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bk + 1
	ak = af
	goto e
aw:
	if bi != 0 {
		bj = 0
		cT = Fn3050(m, bi, aF, 1, bj, bj)
		a = m.M
		H = cT
		goto h
	}
	if aF == 0 {
		H = 20275416
		goto h
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4116(m, cV, 16907861)
	a = m.M
	H = cU
	goto h
aC:
	if 2147483646 < uint64(r+1073741823) {
		goto aD
	}
	cW = 0
	ag = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	if ah == cW {
		goto aE
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104]))) = cY + -1
	Fn2197(m, ah)
	a = m.M
	ai = ah
aF:
	aG = base.I32_wrap_i64(r)
	bm = aG >> 31
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = aG ^ bm - bm
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(ai+bn))) = int32(uint32(aG)>>30)&2 | bn
	t = ai
	goto f
aD:
	cb = r >> 63
	cc = r ^ cb - cb
	if uint64(cc) < 1152921504606846976 {
		goto aG
	}
	aH = 3
aH:
	aj = Fn1646(m, aH)
	a = m.M
	if aj != 0 {
		goto aI
	}
	t = 0
	goto f
aE:
	I = Fn2372(m, 16)
	a = m.M
	if I == 0 {
		cZ = Fn4137(m)
		a = m.M
		t = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20189268
	bl = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = bl + 1
aJ:
	Fn2197(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 1
	ai = I
	goto aF
aI:
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = aH<<3 | base.I32_wrap_i64(int64(uint64(r)>>62))&2
	aI = aj + 12
	aS = cc
aK:
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.I32_wrap_i64(aS) & 1073741823
	cd = int64(uint64(aS) >> 30)
	if cd != 0 {
		aI = aI + 4
		aS = cd
		goto aK
	}
	t = aj
	goto f
aG:
	aH = 2
	goto aH
am:
	Fn9421(m, u+4)
	a = m.M
	goto t
ag:
	Fn8570(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bv + 1
aL:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aM:
	dc = Fn1792(m, d, n, i)
	a = m.M
	K = dc
	goto n
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	K = -1
	goto n
ad:
	w = b + 144
	an = Fn12722(m, 8)
	a = m.M
	if an != 0 {
		goto aN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn11406(m, v+4)
	a = m.M
	goto p
aN:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(an))) = 19765396
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bC)
	goto o
s:
	em = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	goto a
r:
	if -1 < K {
		goto ah
	}
	goto s
aO:
	if cn&1 == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = Fn3049(m, 19580702, 5)
	a = m.M
	if o == 0 {
		goto aP
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if dz&32 != 0 {
		goto aQ
	}
	if aN == 20193232 {
		goto aR
	}
	dA = Fn2627(m, aN, 20193232)
	a = m.M
	if dA == 0 {
		goto aS
	}
aR:
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dB, 16792923)
	a = m.M
	aq = -1
x:
	if -1 < aq {
		goto y
	}
	dD = m.G0
	aO = dD - 16
	m.G0 = aO
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		cg = 0
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dF = *(*int32)(unsafe.Add(a, _consts[112]))
	if dF == 2 {
		goto aU
	}
	Fn8564(m, aO+15)
	a = m.M
aU:
	dG = *(*int32)(unsafe.Add(a, _consts[115]))
	if dE == dG {
		goto aV
	}
	Fn8565(m, b+216, ar)
	a = m.M
	cg = 1
aT:
	*(*int64)(unsafe.Add(a, uint32(b+208))) = cg
	m.G0 = aO + 16
	ez = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if ez != 1 {
		goto aW
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto z
	}
	Fn2144(m, o)
	a = m.M
z:
	if -1 < aq {
		goto w
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	goto a
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	eq = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eq
	L = b + 208
	bH = 48
	aL = b + bH
	dr = m.G0
	x = dr - bH
	m.G0 = x
	N = Fn3049(m, 19580699, 3)
	a = m.M
	if N == 0 {
		goto aX
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	O = Fn3049(m, bI, ds)
	a = m.M
	if O == 0 {
		goto aY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dt == 0 {
		goto aZ
	}
	Fn12725(m, bI)
	a = m.M
aZ:
	du = Fn1807(m, d, N, O)
	a = m.M
	if -1 < du {
		cf = 0
		goto a0
	}
	ao = Fn4125(m)
	a = m.M
	if ao == 0 {
		goto a1
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dw = *(*int32)(unsafe.Add(a, _consts[112]))
	if dw == 2 {
		goto a2
	}
	Fn8564(m, x+47)
	a = m.M
a2:
	dx = *(*int32)(unsafe.Add(a, _consts[115]))
	if dv == dx {
		goto a3
	}
	Fn8565(m, x+8, ao)
	a = m.M
a4:
	ap = x + 8
	er = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = eu
	cf = 1
a0:
	*(*int64)(unsafe.Add(a, uint32(L))) = cf
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto A
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto A
	}
	Fn2144(m, O)
	a = m.M
A:
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto B
	}
	Fn2144(m, N)
	a = m.M
B:
	m.G0 = x + 48
	dy = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dy == 0 {
		goto aO
	}
	P = b + 208
	goto aj
a3:
	Fn8570(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8566(m, x+8)
	a = m.M
	goto a4
w:
	if cr&1 == 0 {
		goto i
	}
	Fn9409(m, b+208, l1)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dH != 1 {
		goto a5
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = eL
	goto a
aP:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
a6:
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bO {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bO + 1
a7:
	dC = Fn1792(m, d, o, aM)
	a = m.M
	aq = dC
	goto x
aS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aq = -1
	goto x
aV:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	y = b + 176
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto a8
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	goto y
a8:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19765396
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bP)
	goto a9
i:
	if aU == 0 {
		q = d
		goto c
	}
	if az == -2147483588 {
		q = d
		goto c
	}
	dN = m.G0
	c = dN - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bW != -2147483588 {
		goto ba
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto bb
	}
	aP = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
bc:
	ci = 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(ci)%64) | base.I64_extend_i32_u(c+16)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4606))<<(uint(ci)%64) | base.I64_extend_i32_u(c+8)
	Fn8591(m, b+48, 16777217, c+40)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dR == 0 {
		goto bd
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12725(m, dS)
	a = m.M
bd:
	m.G0 = c + 64
	T = b + 208
	bX = 48
	aQ = b + bX
	dT = m.G0
	A = dT - bX
	m.G0 = A
	U = Fn3049(m, 19580710, 3)
	a = m.M
	if U == 0 {
		goto be
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	V = Fn3049(m, bY, dU)
	a = m.M
	if V == 0 {
		goto bf
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dV == 0 {
		goto bg
	}
	Fn12725(m, bY)
	a = m.M
bg:
	dW = Fn1807(m, d, U, V)
	a = m.M
	if -1 < dW {
		cj = 0
		goto bh
	}
	aw = Fn4125(m)
	a = m.M
	if aw == 0 {
		goto bi
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dY = *(*int32)(unsafe.Add(a, _consts[112]))
	if dY == 2 {
		goto bj
	}
	Fn8564(m, A+47)
	a = m.M
bj:
	dZ = *(*int32)(unsafe.Add(a, _consts[115]))
	if dX == dZ {
		goto bk
	}
	Fn8565(m, A+8, aw)
	a = m.M
bl:
	ax = A + 8
	eW = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = eZ
	cj = 1
bh:
	*(*int64)(unsafe.Add(a, uint32(T))) = cj
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto D
	}
	Fn2144(m, V)
	a = m.M
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto E
	}
	Fn2144(m, U)
	a = m.M
E:
	m.G0 = A + 48
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if e0 != 1 {
		q = d
		goto c
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = e4
	goto a
a5:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if Q == 0 {
		goto i
	}
	R = b + 208
	dI = m.G0
	z = dI - 48
	m.G0 = z
	S = Fn3049(m, 19580707, 3)
	a = m.M
	if S == 0 {
		goto bm
	}
	dJ = Fn1807(m, d, S, Q)
	a = m.M
	if -1 < dJ {
		ch = 0
		goto bn
	}
	at = Fn4125(m)
	a = m.M
	if at == 0 {
		goto bo
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dL = *(*int32)(unsafe.Add(a, _consts[112]))
	if dL == 2 {
		goto bp
	}
	Fn8564(m, z+47)
	a = m.M
bp:
	dM = *(*int32)(unsafe.Add(a, _consts[115]))
	if dK == dM {
		goto bq
	}
	Fn8565(m, z+8, at)
	a = m.M
br:
	au = z + 8
	eM = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = eP
	ch = 1
bn:
	*(*int64)(unsafe.Add(a, uint32(R))) = ch
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto F
	}
	Fn2144(m, Q)
	a = m.M
F:
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto G
	}
	Fn2144(m, S)
	a = m.M
G:
	m.G0 = z + 48
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if eQ != 1 {
		goto i
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	goto a
bq:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8566(m, z+8)
	a = m.M
	goto br
bs:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 28
	dP = Fn9377(m, bW, c+40)
	a = m.M
	if dP != 0 {
		goto bs
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dQ
	eV = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eV
	goto bc
bb:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = Fn12722(m, p)
	a = m.M
	if av == 0 {
		goto bt
	}
	if p == 0 {
		aP = av
		goto C
	}
	base.MemoryCopy(m, av, dO, p)
	aP = av
	goto C
bk:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8566(m, A+8)
	a = m.M
	goto bl
Y:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[113]))
	if !(d2 < d3) {
		Fn8601(m, B)
		a = m.M
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto b
	}
	Fn2144(m, B)
	a = m.M
	goto b
}
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, bg, b, S, bh, T, bi, bj, k, U, V, bk, bl, bm, bn, W int32
	var X, bo, h, G, Y, H, Z, bp, e, I, aa, ab, bq, br, ac, bs int32
	var J, u, ad, ae, bt, bu, bv, af, bw, bx, l, ag, ah, by, bz, bA int32
	var bB, K, f, ai, bC, c, bD, aj, v, bE, w, bF, bG, bH, x, bI int32
	var ak, al, am, bJ, bK, an, ao, bL, y, d, n, bM, ap, r, bN, s int32
	var aq, i, z, L, ar, N, O, as, at, au, av, bO, A, aw, ax, ay int32
	var bP, az, bQ, P, aA, bR, aB, aC, bS, B, aD, bT, bU, aE, aF, bV int32
	var Q, R, C, bW, aG, t, aH, aI, aJ, p, bX, bY, aK, bZ, aL, aM int32
	var aN, aO, aP, D, aQ, j, b0, q, E, b1, aR, aS, aT, g, aU, b2 int32
	var b3, aV, aW, aX, aY, b4, b5, aZ, a0, a1, a2, a3, a4, a5, b6, b7 int32
	var b8, a6, b9, ca, o, a7, a8, cb, cc, cd, ce, a9, cf, F, ba, bb int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, bc, cG, bd, be, cH, cI int64
	var cJ, cK, cL, cM, cN, cO int64
	_, _ = bt, b6
	bf = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	cg = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cg
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if S == 2 {
		W = 20510948
		goto r
	}
	bh = 20510944
	T = b + 56
	bi = 0
	bj = m.G0
	k = bj - 32
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = bi
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = U
	bk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bk
	ch = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ch
	bl = *(*int32)(unsafe.Add(a, _consts[125]))
	if bl != 2 {
		goto s
	}
	Fn4273(m, V)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = U
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if bn == bm {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = k + 32
	W = 20510948
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+16, X, W)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bo != 1 {
		goto t
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
s:
	Fn8670(m, bh, k+8)
	a = m.M
	goto h
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G == 0 {
		goto i
	}
	Y = S
	H = 0
	Z = bf
u:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = *(*int32)(unsafe.Add(a, uint32(bp+H<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		ab = I
		goto v
	}
	aa = I + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	ab = aa
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+87)))
	if br&32 != 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < ac {
		J = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = ac + 1
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bs
x:
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
y:
	u = Fn12723(m, 8)
	a = m.M
	if u == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
b:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	b6 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cJ
	b7 = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if b7 == 2 {
		a9 = 20510964
		goto A
	}
	b8 = 20510960
	a6 = b + 56
	b9 = 0
	ca = m.G0
	o = ca - 32
	m.G0 = o
	a7 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = b9
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a7
	cb = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cb
	cK = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cK
	cc = *(*int32)(unsafe.Add(a, _consts[127]))
	if cc != 2 {
		goto B
	}
	Fn4273(m, a8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = a7
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if ce == cd {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = o + 32
	a9 = 20510964
A:
	Fn9425(m, b+16, X, a9)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cf == 0 {
		goto C
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	Fn8594(m, 19623988, 41, 19595284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto D
F:
	g = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + -1
	if aU != 1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 == 0 {
		goto G
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12725(m, b3)
	a = m.M
G:
	if d == -1 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV + -1
	if aV != 1 {
		goto d
	}
	Fn12725(m, d)
	a = m.M
d:
	if j == -1 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW + -1
	if aW == 1 {
		Fn12726(m, j)
		a = m.M
	}
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aX + -1
	if aX != 1 {
		goto m
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if uint32(aY) < 2 {
		goto e
	}
	switch aY + -2 {
	default:
	case 1:
		goto I
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = H + 1
	j = *(*int32)(unsafe.Add(a, uint32(D)))
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q = b0
L:
	if q == -1 {
		goto K
	}
	if q < 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b1 = base.B2i32(E == q)
	if E == q {
		goto M
	}
	aR = E
N:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aR
	if b1 == 0 {
		q = E
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if -1 < aT {
		goto F
	}
	goto J
O:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bt = 0
	cm = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cm
	bu = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if bu == 2 {
		K = 20510980
		goto S
	}
	bv = 20510976
	af = b + 56
	bw = 0
	bx = m.G0
	l = bx - 32
	m.G0 = l
	ag = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = bw
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ag
	by = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = by
	cn = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cn
	bz = *(*int32)(unsafe.Add(a, _consts[129]))
	if bz != 2 {
		goto T
	}
	Fn4273(m, ah)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = ag
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if bB == bA {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = l + 32
	K = 20510980
S:
	f = b + 16
	ai = 0
	bC = m.G0
	c = bC - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = Fn1799(m, e, bD, c+8)
	a = m.M
	if aj < ai {
		goto U
	}
	if aj == 0 {
		goto V
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8810(m, c+8, v)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == 0 {
		goto W
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cr
	ak = 1
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
c:
	m.G0 = c + 96
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bJ != 1 {
		goto Y
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	goto b
T:
	Fn8670(m, bv, l+8)
	a = m.M
	goto o
Z:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	cw = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cw
	ak = 0
	goto X
V:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+24, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
U:
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, _consts[112]))
	if bG == 2 {
		goto ab
	}
	Fn8564(m, c+95)
	a = m.M
ab:
	bH = *(*int32)(unsafe.Add(a, _consts[115]))
	if bF == bH {
		goto Z
	}
	Fn8565(m, c+56, w)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	x = c + 56
	cs = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cv
	goto c
aa:
	Fn8566(m, c+56)
	a = m.M
	goto ac
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9226(m, b+16, b+12, l2, l3)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bL != 1 {
		goto ad
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ao == 0 {
		goto b
	}
	Fn12726(m, an)
	a = m.M
	goto b
ad:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn12723(m, 20)
	a = m.M
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn9499(m, b+16, l3, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = Fn12723(m, 16)
	a = m.M
	if r == 0 {
		goto Q
	}
	bN = 3
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	s = Fn12723(m, 28)
	a = m.M
	if s == 0 {
		goto P
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = z & ap
	cF = *(*int64)(unsafe.Add(a, uint32(i+L)))
	bc = cF & -9187201950435737472
	if bc != 0 {
		be = bc
		as = L
		goto af
	}
	ar = L
	N = 8
ag:
	O = (ar + N) & z
	cG = *(*int64)(unsafe.Add(a, uint32(i+O)))
	bd = cG & -9187201950435737472
	if bd == 0 {
		ar = O
		N = N + 8
		goto ag
	}
	be = bd
	as = O
af:
	at = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(be)))>>3) + as) & z
	au = int32(*(*int8)(unsafe.Add(a, uint32(i+at))))
	if au < 0 {
		A = at
		aw = au
		goto ah
	}
	cH = *(*int64)(unsafe.Add(a, uint32(i)))
	av = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cH&-9187201950435737472))) >> 3)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i+av))))
	A = av
	aw = bO
ah:
	ax = int32(uint32(ap) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(ax)
	ay = -8
	*(*uint8)(unsafe.Add(a, uint32(i+(A+ay)&z+8))) = uint8(ax)
	bP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bP - aw&az
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bQ + az
	P = i + (0-A)*12
	*(*int32)(unsafe.Add(a, uint32(P+-4))) = s
	aA = P + ay
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	*(*int32)(unsafe.Add(a, uint32(P+-12))) = bM
	D = aA
	goto n
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = bR + -8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+12)))
	if bS != 3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	R = y
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4731))<<32 | base.I64_extend_i32_u(b+68)
	Fn8591(m, b+16, 16963369, b+56)
	a = m.M
	C = Fn12723(m, 12)
	a = m.M
	if C == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bW
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = cI
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + -1
	if aG != 1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+72)))
	Fn8868(m, t+8)
	a = m.M
	if t == -1 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aH + -1
	if aH != 1 {
		goto f
	}
	Fn12725(m, t)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + -1
	if aJ != 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bX == 0 {
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn12725(m, bY)
	a = m.M
ak:
	if p == -1 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aK + -1
	if aK != 1 {
		goto g
	}
	Fn12725(m, p)
	a = m.M
g:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y & -256
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto b
ai:
	B = aC + 8
	aD = b + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	switch bT + -2 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	bU = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bU)
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF
	if aE == aF {
		goto an
	}
	bV = 3
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
am:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q == 0 {
		D = aB
		goto n
	}
	R = Q
	goto aj
al:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8624(m, 19581832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aR = q + 1
	goto N
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(G) < uint32(a2) {
		goto ao
	}
	a3 = a2
ap:
	if uint32(aQ) < uint32(a3) {
		Y = j
		H = aQ
		Z = g
		goto u
	}
	goto i
e:
	if g == -1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aZ + -1
	if aZ != 1 {
		goto q
	}
	Fn12725(m, g)
	a = m.M
q:
	goto m
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b4 == 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn12725(m, b5)
	a = m.M
	goto e
ao:
	a3 = G
	goto ap
B:
	Fn8670(m, b8, o+8)
	a = m.M
	goto l
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9226(m, l0, b+72, l2, l3)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto a
}
func Fn9971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, t, Y, u, Z, aa, ab, v, w, x, f, p, q, k, l int32
	var ac, y, ad, ae, af, ag, z, A, B, C, ah, ai, r, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, n, aE, aF, aG, aH, aI, aJ, aK, aL, D, aM, aN, aO, g int32
	var aP, aQ, aR, E, F, d, aS, aT, G, H, I, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, J, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, K, L, bv, bw, i, bx, s, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, o, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, N, bX, bY, bZ, h, b0, b1, b2, O, P, e, b3, j, b4 int32
	var Q, R, S, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, T, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, c, U, V, cC, cD, cE, cF, W int32
	var cG, cH, cI, cJ, cK, cL, cM int64
	X = m.G0
	b = X - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 20106744, u)
	a = m.M
	if t == 0 {
		V = v
		goto h
	}
	w = v
	x = t * 72
	f = Y
	p = 0
i:
	q = 1
	if w&q != 0 {
		c = q
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ac&128 != 0 {
		goto j
	}
	if p&1 != 0 {
		goto k
	}
	K = k
	L = l
l:
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, L, 19613484, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	i = 1
	if bw != 0 {
		h = i
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bx&128 != 0 {
		goto m
	}
	s = 1
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, by, 19630303, 3)
	a = m.M
	if bB != 0 {
		h = s
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, bC, 20110390, 4)
	a = m.M
	if bF != 0 {
		h = s
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, bG, 19776222, 2)
	a = m.M
	if bJ != 0 {
		h = s
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+60)))
	bL = *(*int32)(unsafe.Add(a, uint32(f+64)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = Fn9162(m, bK, bL, bM, bN)
	a = m.M
	h = bO
d:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(h)
	b1 = Fn8678(m, b+48, 19610582, 22, f, 4859)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if b2 != 0 {
		c = i
		goto a
	}
	O = f + 68
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if b3&128 != 0 {
		goto n
	}
	j = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P & j
	if Q != 0 {
		goto o
	}
	R = 19630303
p:
	if Q != 0 {
		goto q
	}
	S = 3
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b4, R, S)
	a = m.M
	if b7 != 0 {
		c = j
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b8, 19610604, 9)
	a = m.M
	if cb != 0 {
		c = j
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, cc, 19776222, 2)
	a = m.M
	if cf != 0 {
		c = j
		goto a
	}
	cg = Fn9808(m, O, e)
	a = m.M
	if cg == 0 {
		goto e
	}
	c = j
a:
	U = x + -72
	if U != 0 {
		w = c
		x = U
		f = f + 72
		p = q
		goto i
	}
	V = c
h:
	if V != 0 {
		W = u
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, 20106745, 1)
	a = m.M
	W = cF
s:
	m.G0 = b + 80
	return W
c:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(g)
	aQ = Fn8678(m, b+40, 19610582, 22, f, 4859)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if aR != 0 {
		goto b
	}
	E = f + 68
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	d = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aS&128 != 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	G = F & 1
	if G != 0 {
		goto u
	}
	H = 19630303
v:
	if G != 0 {
		goto w
	}
	I = 3
x:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, H, I)
	a = m.M
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, 19610604, 9)
	a = m.M
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, 19776222, 2)
	a = m.M
	if a4 != 0 {
		goto b
	}
	a5 = Fn9808(m, E, d)
	a = m.M
	if a5 == 0 {
		goto f
	}
b:
	c = 1
	goto a
y:
	n = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, 19630306, 3)
	a = m.M
	if aH != 0 {
		g = n
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 48
	aJ = Fn9216(m, b+64, 20110390, 4)
	a = m.M
	if aJ != 0 {
		g = n
		goto c
	}
	aK = Fn9216(m, b+64, 19776222, 2)
	a = m.M
	if aK != 0 {
		g = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+60)))
	D = 64
	aM = *(*int32)(unsafe.Add(a, uint32(f+D)))
	aN = Fn9162(m, aL, aM, b+D, 19630584)
	a = m.M
	if aN != 0 {
		g = n
		goto c
	}
	aO = Fn9216(m, b+64, 19630309, 2)
	a = m.M
	g = aO
	goto c
k:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l, 19774836, 2)
	a = m.M
	if aB != 0 {
		c = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aC
	L = aD
	goto l
j:
	if p&1 != 0 {
		z = k
		A = l
		goto z
	}
	y = 1
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, y)
	a = m.M
	if ae != 0 {
		c = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = af
	A = ag
z:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	C = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ah = Fn9216(m, C, 19613484, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24
	if ah != 0 {
		g = B
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	if ai&128 != 0 {
		goto y
	}
	r = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 19630303, 3)
	a = m.M
	if am != 0 {
		g = r
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 20110390, 4)
	a = m.M
	if aq != 0 {
		g = r
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 19776222, 2)
	a = m.M
	if au != 0 {
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+60)))
	aw = *(*int32)(unsafe.Add(a, uint32(f+64)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = Fn9162(m, av, aw, ax, ay)
	a = m.M
	g = az
	goto c
g:
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, br, 19630309, 2)
	a = m.M
	c = bu
	goto a
f:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bi&128 == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, 19774971, 1)
	a = m.M
	if bm != 0 {
		goto b
	}
	goto g
t:
	if F&1 != 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, a6, 19630306, 3)
	a = m.M
	if a9 != 0 {
		goto b
	}
B:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	cI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	J = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bb = Fn9216(m, J, 19610604, 9)
	a = m.M
	if bb != 0 {
		goto b
	}
	bc = Fn9216(m, b+48, 19776222, 2)
	a = m.M
	if bc != 0 {
		goto b
	}
	bd = Fn9808(m, E, b+64)
	a = m.M
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, 19630309, 2)
	a = m.M
	if bh != 0 {
		goto b
	}
	goto f
u:
	H = 19774836
	goto v
w:
	I = 2
	goto x
A:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, bn, 19630533, 2)
	a = m.M
	if bq == 0 {
		goto g
	}
	goto b
m:
	o = 1
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, bP, 19630306, 3)
	a = m.M
	if bS != 0 {
		h = o
		goto d
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bT)
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 24
	bU = Fn9216(m, b+64, 20110390, 4)
	a = m.M
	if bU != 0 {
		h = o
		goto d
	}
	bV = Fn9216(m, b+64, 19776222, 2)
	a = m.M
	if bV != 0 {
		h = o
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+60)))
	N = 64
	bX = *(*int32)(unsafe.Add(a, uint32(f+N)))
	bY = Fn9162(m, bW, bX, b+N, 19630584)
	a = m.M
	if bY != 0 {
		h = o
		goto d
	}
	bZ = Fn9216(m, b+64, 19630309, 2)
	a = m.M
	h = bZ
	goto d
e:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ct&128 != 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, cu, 19630533, 2)
	a = m.M
	c = cx
	goto a
n:
	if P&1 != 0 {
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, 19630306, 3)
	a = m.M
	if ck != 0 {
		c = i
		goto a
	}
D:
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	cL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	T = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	cm = Fn9216(m, T, 19610604, 9)
	a = m.M
	if cm != 0 {
		c = i
		goto a
	}
	cn = Fn9216(m, b+24, 19776222, 2)
	a = m.M
	if cn != 0 {
		c = i
		goto a
	}
	co = Fn9808(m, O, b+64)
	a = m.M
	if co != 0 {
		c = i
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, cp, 19630309, 2)
	a = m.M
	if cs != 0 {
		c = i
		goto a
	}
	goto e
o:
	R = 19774836
	goto p
q:
	S = 2
	goto r
C:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, cy, 19774971, 1)
	a = m.M
	c = cB
	goto a
}
func Fn10126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dI, b, bg, bw, d, R, cf, cg, bU, ch, S, dJ, bh, dK, dL, ci int32
	var cj, ck, W, cl, bx, cm, T, dM, dN, dO, bV, cn, co, cp, cq, X int32
	var i, dP, dQ, bi, cr, bW, bX, cs, ct, cu, cv, bY, bZ, cw, cx, cy int32
	var e, z, cz, cA, by, cB, cC, cD, cE, b0, cF, b1, b2, cG, cH, dR int32
	var bz, cI, b3, cJ, cK, cL, dS, cM, cN, b4, cO, c, cP, b5, b6, cQ int32
	var b7, cR, cS, cT, cU, cV, j, b8, dT, cW, A, cX, f, B, cY, cZ int32
	var bA, c0, c1, c2, b9, bj, c3, ca, cb, c4, c5, dU, bk, c6, dV, c7 int32
	var C, c8, dW, dX, dY, dZ, d0, d1, d2, c9, da, db, bl, d3, D, d4 int32
	var d5, d6, dc, d7, d8, d9, ea, dd, cc, eb, de, df, bB, cd, dg, dh int64
	var ec, ed, ee, ef, bC, bD, bm, bn, Y, Z, aa, ab, ac, ad, ae, bo int64
	var bp, E, eg, eh, ei, k, af, ag, ah, ai, aj, ak, al, ej, ek, l int64
	var F, el, di, em, n, am, an, ao, ap, aq, ar, as, dj, en, o, G int64
	var dk, dl, eo, p, at, au, av, aw, ax, ay, az, ep, q, H, dm, U int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, I, r, aA, aB, aC, aD, aE, aF int64
	var aG, g, J, eq, dn, er, do, dp, es, et, dq, dr, ds, dt, du, dv int64
	var dw, eu, ev, ew, ex, dx, ce, dy, dz, ey, ez, eA, eB, bL, bM, br int64
	var bs, aH, aI, aJ, aK, aL, aM, aN, bt, bu, K, eC, eD, eE, s, aO int64
	var aP, aQ, aR, aS, aT, aU, eF, eG, t, L, eH, dA, eI, u, aV, aW int64
	var aX, aY, aZ, a0, a1, dB, eJ, v, N, dC, dD, eK, w, a2, a3, a4 int64
	var a5, a6, a7, a8, eL, x, O, dE, V, bv, bN, bO, bP, bQ, bR, bS int64
	var bT, P, y, a9, ba, bb, bc, bd, be, bf, h, Q, eM, dF, eN, dG int64
	var dH, eO, eP int64
	_ = dK
	dI = m.G0
	b = dI - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = bg + 1
	if bw == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	cf = int32(uint32(R) >> 3)
	cg = cf * 7
	if uint32(d) < 8 {
		goto j
	}
	bU = cg
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ch = bU + 1
	if uint32(ch) < uint32(bw) {
		goto m
	}
	S = ch
n:
	dJ = m.G0
	bh = dJ - 16
	m.G0 = bh
	if S != 0 {
		goto o
	}
	dK = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
p:
	m.G0 = bh + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bl = X
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = dQ
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dP - bg
	b4 = -1
	if d == 0 {
		bl = b4
		goto a
	}
	cO = (d*12 + 19) & -8
	if d+cO == -9 {
		bl = b4
		goto a
	}
	Fn12726(m, cN-cO)
	a = m.M
	bl = b4
a:
	m.G0 = b + 32
	return bl
i:
	d3 = m.G0
	D = d3 - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	d4 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(d4)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	db = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db - bg
	bl = -1
	goto a
j:
	bU = d
	goto k
m:
	S = bw
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dL = base.I32_div_u_s(S<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dL+-1)) % 32)
w:
	dc = base.I64_extend_i32_u(int32(12)) * base.I64_extend_i32_u(W)
	if base.I32_wrap_i64(int64(uint64(dc)>>32)) != 0 {
		goto b
	}
	cl = base.I32_wrap_i64(dc)
	if 4294967288 < uint32(cl) {
		goto b
	}
	bx = W + 8
	cm = (cl + 7) & -8
	T = bx + cm
	if uint32(T) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	cn = 8
y:
	co = cn + cm
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, co, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cp = W + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	if uint32(W) < 9 {
		goto A
	}
	cq = int32(uint32(W)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = 4
	cj = 8
	if uint32(S) < uint32(ci) {
		goto C
	}
	ck = S&cj + cj
D:
	W = ck
	goto w
C:
	ck = ci
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dM = Fn12730(m, bh+12, 8, T)
	a = m.M
	if dM != 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dN
G:
	if bV != 0 {
		cn = bV
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dO = Fn12722(m, T)
	a = m.M
	bV = dO
	goto G
A:
	cq = cp
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = *(*int64)(unsafe.Add(a, uint32(bi)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = bg
	bW = 0
	bX = bi
	cc = (d7 ^ -1) & -9187201950435737472
H:
	if cc != 0 {
		bZ = bW
		cw = bX
		bB = cc
		goto I
	}
	cs = bW
	ct = bX
J:
	cu = 8
	cv = cs + cu
	bY = ct + cu
	eb = *(*int64)(unsafe.Add(a, uint32(bY)))
	de = -9187201950435737472
	df = eb & de
	if df == de {
		cs = cv
		ct = bY
		goto J
	}
	bZ = cv
	cw = bY
	bB = df ^ -9187201950435737472
I:
	cx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cy = bi + (0-cx)*12
	e = *(*int32)(unsafe.Add(a, uint32(cy+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(cy+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(b))) = d9
	cd = (dd + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	dg = 0
	if e != 1 {
		bC = dg
		bD = dg
		goto c
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = dh
	bD = dh
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = bm ^ bC
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = bo ^ bD
	E = (bn<<(uint(Y)%64) | bn&Z<<(uint(aa)%64) | (bn&ab<<(uint(ac)%64) | bn&ad<<(uint(ae)%64)) | (int64(uint64(bm)>>(uint(ae)%64))&ad | int64(uint64(bm)>>(uint(ac)%64))&ab | (int64(uint64(bm)>>(uint(aa)%64))&Z | int64(uint64(bm)>>(uint(Y)%64))))) * (bp ^ -1)
	eg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(E<<(uint(Y)%64)|E&Z<<(uint(aa)%64)|(E&ab<<(uint(ac)%64)|E&ad<<(uint(ae)%64))|(int64(uint64(E)>>(uint(ae)%64))&ad|int64(uint64(E)>>(uint(ac)%64))&ab|(int64(uint64(E)>>(uint(aa)%64))&Z|int64(uint64(E)>>(uint(Y)%64))))^(eg+cd)^(bp<<(uint(Y)%64)|bp&Z<<(uint(aa)%64)|(bp&ab<<(uint(ac)%64)|bp&ad<<(uint(ae)%64))|(int64(uint64(bo)>>(uint(ae)%64))&ad|int64(uint64(bo)>>(uint(ac)%64))&ab|(int64(uint64(bo)>>(uint(aa)%64))&Z|int64(uint64(bo)>>(uint(Y)%64)))))*bn, int64(23))
e:
	bq = U ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	I = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(U)>>(uint(bK)%64))&bJ | int64(uint64(U)>>(uint(bI)%64))&bH | (int64(uint64(U)>>(uint(bG)%64))&bF | int64(uint64(U)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bE)%64) | I&bF<<(uint(bG)%64) | (I&bH<<(uint(bI)%64) | I&bJ<<(uint(bK)%64)) | (int64(uint64(I)>>(uint(bK)%64))&bJ | int64(uint64(I)>>(uint(bI)%64))&bH | (int64(uint64(I)>>(uint(bG)%64))&bF | int64(uint64(I)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (g<<(uint(aA)%64) | g&aB<<(uint(aC)%64) | (g&aD<<(uint(aE)%64) | g&aF<<(uint(aG)%64)) | (int64(uint64(g)>>(uint(aG)%64))&aF | int64(uint64(g)>>(uint(aE)%64))&aD | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))))) * (r ^ -1)
	cE = base.I32_wrap_i64(base.I64_rotl((r<<(uint(aA)%64)|r&aB<<(uint(aC)%64)|(r&aD<<(uint(aE)%64)|r&aF<<(uint(aG)%64))|(int64(uint64(r)>>(uint(aG)%64))&aF|int64(uint64(r)>>(uint(aE)%64))&aD|(int64(uint64(r)>>(uint(aC)%64))&aB|int64(uint64(r)>>(uint(aA)%64)))))*g^(J<<(uint(aA)%64)|J&aB<<(uint(aC)%64)|(J&aD<<(uint(aE)%64)|J&aF<<(uint(aG)%64))|(int64(uint64(J)>>(uint(aG)%64))&aF|int64(uint64(J)>>(uint(aE)%64))&aD|(int64(uint64(J)>>(uint(aC)%64))&aB|int64(uint64(J)>>(uint(aA)%64))))), g))
	b0 = X & cE
	eq = *(*int64)(unsafe.Add(a, uint32(i+b0)))
	dn = eq & -9187201950435737472
	if dn != 0 {
		dp = dn
		cG = b0
		goto M
	}
	cF = b0
	b1 = 8
N:
	b2 = (cF + b1) & X
	er = *(*int64)(unsafe.Add(a, uint32(i+b2)))
	do = er & -9187201950435737472
	if do == 0 {
		cF = b2
		b1 = b1 + 8
		goto N
	}
	dp = do
	cG = b2
M:
	cH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dp)))>>3) + cG) & X
	dR = int32(*(*int8)(unsafe.Add(a, uint32(i+cH))))
	if dR < 0 {
		bz = cH
		goto O
	}
	es = *(*int64)(unsafe.Add(a, uint32(i)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(es&-9187201950435737472))) >> 3)
O:
	cI = int32(uint32(cE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bz))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(i+(bz+-8)&X+8))) = uint8(cI)
	b3 = -1
	cJ = 12
	cK = i + (bz^b3)*cJ
	cL = bi + (cx^b3)*cJ
	dS = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = dS
	et = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = et
	cM = cr + b3
	if cM != 0 {
		cr = cM
		bW = bZ
		bX = cw
		cc = (bB + -1) & bB
		goto H
	}
	cN = bi
	goto r
K:
	if 16 < uint32(e) {
		goto P
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	ei = *(*int64)(unsafe.Add(a, uint32(z)))
	k = eh ^ ei
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	ej = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = ej ^ ek
	F = (k<<(uint(af)%64) | k&ag<<(uint(ah)%64) | (k&ai<<(uint(aj)%64) | k&ak<<(uint(al)%64)) | (int64(uint64(k)>>(uint(al)%64))&ak | int64(uint64(k)>>(uint(aj)%64))&ai | (int64(uint64(k)>>(uint(ah)%64))&ag | int64(uint64(k)>>(uint(af)%64))))) * (l ^ -1)
	el = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(F<<(uint(af)%64)|F&ag<<(uint(ah)%64)|(F&ai<<(uint(aj)%64)|F&ak<<(uint(al)%64))|(int64(uint64(F)>>(uint(al)%64))&ak|int64(uint64(F)>>(uint(aj)%64))&ai|(int64(uint64(F)>>(uint(ah)%64))&ag|int64(uint64(F)>>(uint(af)%64))))^(el+cd)^(l<<(uint(af)%64)|l&ag<<(uint(ah)%64)|(l&ai<<(uint(aj)%64)|l&ak<<(uint(al)%64))|(int64(uint64(l)>>(uint(al)%64))&ak|int64(uint64(l)>>(uint(aj)%64))&ai|(int64(uint64(l)>>(uint(ah)%64))&ag|int64(uint64(l)>>(uint(af)%64)))))*k, int64(23))
	goto e
L:
	cz = z + e
	if !(3 < uint32(e)) {
		ec = int64(*(*uint8)(unsafe.Add(a, uint32(cz+-1))))
		ed = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bC = ed
		bD = ec
		goto c
	}
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(cz+-4))))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bC = ef
	bD = ee
	goto c
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	cA = z + e + -16
	em = *(*int64)(unsafe.Add(a, uint32(cA)))
	n = di ^ em
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	en = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	o = dj ^ en
	G = (n<<(uint(am)%64) | n&an<<(uint(ao)%64) | (n&ap<<(uint(aq)%64) | n&ar<<(uint(as)%64)) | (int64(uint64(n)>>(uint(as)%64))&ar | int64(uint64(n)>>(uint(aq)%64))&ap | (int64(uint64(n)>>(uint(ao)%64))&an | int64(uint64(n)>>(uint(am)%64))))) * (o ^ -1)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = z
	cB = e
	dl = base.I64_rotl(G<<(uint(am)%64)|G&an<<(uint(ao)%64)|(G&ap<<(uint(aq)%64)|G&ar<<(uint(as)%64))|(int64(uint64(G)>>(uint(as)%64))&ar|int64(uint64(G)>>(uint(aq)%64))&ap|(int64(uint64(G)>>(uint(ao)%64))&an|int64(uint64(G)>>(uint(am)%64))))^(dk+cd)^(o<<(uint(am)%64)|o&an<<(uint(ao)%64)|(o&ap<<(uint(aq)%64)|o&ar<<(uint(as)%64))|(int64(uint64(o)>>(uint(as)%64))&ar|int64(uint64(o)>>(uint(aq)%64))&ap|(int64(uint64(o)>>(uint(ao)%64))&an|int64(uint64(o)>>(uint(am)%64)))))*n, int64(23))
Q:
	eo = *(*int64)(unsafe.Add(a, uint32(by)))
	p = di ^ eo
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	ep = *(*int64)(unsafe.Add(a, uint32(by)+8))
	q = dj ^ ep
	H = (p<<(uint(at)%64) | p&au<<(uint(av)%64) | (p&aw<<(uint(ax)%64) | p&ay<<(uint(az)%64)) | (int64(uint64(p)>>(uint(az)%64))&ay | int64(uint64(p)>>(uint(ax)%64))&aw | (int64(uint64(p)>>(uint(av)%64))&au | int64(uint64(p)>>(uint(at)%64))))) * (q ^ -1)
	dm = base.I64_rotl(H<<(uint(at)%64)|H&au<<(uint(av)%64)|(H&aw<<(uint(ax)%64)|H&ay<<(uint(az)%64))|(int64(uint64(H)>>(uint(az)%64))&ay|int64(uint64(H)>>(uint(ax)%64))&aw|(int64(uint64(H)>>(uint(av)%64))&au|int64(uint64(H)>>(uint(at)%64))))^(dl+dk)^(q<<(uint(at)%64)|q&au<<(uint(av)%64)|(q&aw<<(uint(ax)%64)|q&ay<<(uint(az)%64))|(int64(uint64(q)>>(uint(az)%64))&ay|int64(uint64(q)>>(uint(ax)%64))&aw|(int64(uint64(q)>>(uint(av)%64))&au|int64(uint64(q)>>(uint(at)%64)))))*p, int64(23))
	cC = 16
	cD = cB + -16
	if uint32(cC) < uint32(cD) {
		by = by + cC
		cB = cD
		dl = dm
		goto Q
	}
	U = dm
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 0
	b5 = cf + base.B2i32(R&7 != cP)
	if b5 == 1 {
		cU = cP
		goto R
	}
	b6 = 0
	cQ = b5 & 1073741822
S:
	b7 = c + b6
	dq = *(*int64)(unsafe.Add(a, uint32(b7)))
	dr = -1
	ds = 7
	dt = 72340172838076673
	du = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b7))) = int64(uint64(dq^dr)>>(uint(ds)%64))&dt + (dq | du)
	cR = b7 + 8
	dv = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = int64(uint64(dv^dr)>>(uint(ds)%64))&dt + (dv | du)
	cS = b6 + 16
	cT = cQ + -2
	if cT != 0 {
		b6 = cS
		cQ = cT
		goto S
	}
	if b5&1 == 0 {
		goto T
	}
	cU = cS
R:
	cV = c + cU
	dw = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = int64(uint64(dw^-1)>>7)&72340172838076673 + (dw | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	eu = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = eu
f:
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
V:
	b8 = c + j
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dT != 128 {
		goto g
	}
	cW = 12
	A = c + (j^-1)*cW
	cX = c + (0-j)*cW
W:
	f = *(*int32)(unsafe.Add(a, uint32(cX+-4)))
	B = *(*int32)(unsafe.Add(a, uint32(cX+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	ce = (dx + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto X
	}
	if 1 < uint32(f) {
		goto Y
	}
	dy = 0
	if f != 1 {
		bL = dy
		bM = dy
		goto d
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bL = dz
	bM = dz
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = br ^ bL
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = bt ^ bM
	K = (bs<<(uint(aH)%64) | bs&aI<<(uint(aJ)%64) | (bs&aK<<(uint(aL)%64) | bs&aM<<(uint(aN)%64)) | (int64(uint64(br)>>(uint(aN)%64))&aM | int64(uint64(br)>>(uint(aL)%64))&aK | (int64(uint64(br)>>(uint(aJ)%64))&aI | int64(uint64(br)>>(uint(aH)%64))))) * (bu ^ -1)
	eC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(K<<(uint(aH)%64)|K&aI<<(uint(aJ)%64)|(K&aK<<(uint(aL)%64)|K&aM<<(uint(aN)%64))|(int64(uint64(K)>>(uint(aN)%64))&aM|int64(uint64(K)>>(uint(aL)%64))&aK|(int64(uint64(K)>>(uint(aJ)%64))&aI|int64(uint64(K)>>(uint(aH)%64))))^(eC+ce)^(bu<<(uint(aH)%64)|bu&aI<<(uint(aJ)%64)|(bu&aK<<(uint(aL)%64)|bu&aM<<(uint(aN)%64))|(int64(uint64(bt)>>(uint(aN)%64))&aM|int64(uint64(bt)>>(uint(aL)%64))&aK|(int64(uint64(bt)>>(uint(aJ)%64))&aI|int64(uint64(bt)>>(uint(aH)%64)))))*bs, int64(23))
h:
	bv = V ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	P = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(V)>>(uint(bT)%64))&bS | int64(uint64(V)>>(uint(bR)%64))&bQ | (int64(uint64(V)>>(uint(bP)%64))&bO | int64(uint64(V)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bN)%64) | P&bO<<(uint(bP)%64) | (P&bQ<<(uint(bR)%64) | P&bS<<(uint(bT)%64)) | (int64(uint64(P)>>(uint(bT)%64))&bS | int64(uint64(P)>>(uint(bR)%64))&bQ | (int64(uint64(P)>>(uint(bP)%64))&bO | int64(uint64(P)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (h<<(uint(a9)%64) | h&ba<<(uint(bb)%64) | (h&bc<<(uint(bd)%64) | h&be<<(uint(bf)%64)) | (int64(uint64(h)>>(uint(bf)%64))&be | int64(uint64(h)>>(uint(bd)%64))&bc | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))))) * (y ^ -1)
	b9 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a9)%64)|y&ba<<(uint(bb)%64)|(y&bc<<(uint(bd)%64)|y&be<<(uint(bf)%64))|(int64(uint64(y)>>(uint(bf)%64))&be|int64(uint64(y)>>(uint(bd)%64))&bc|(int64(uint64(y)>>(uint(bb)%64))&ba|int64(uint64(y)>>(uint(a9)%64)))))*h^(Q<<(uint(a9)%64)|Q&ba<<(uint(bb)%64)|(Q&bc<<(uint(bd)%64)|Q&be<<(uint(bf)%64))|(int64(uint64(Q)>>(uint(bf)%64))&be|int64(uint64(Q)>>(uint(bd)%64))&bc|(int64(uint64(Q)>>(uint(bb)%64))&ba|int64(uint64(Q)>>(uint(a9)%64))))), h))
	bj = d & b9
	eM = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	dF = eM & -9187201950435737472
	if dF != 0 {
		c4 = bj
		dH = dF
		goto Z
	}
	c3 = bj
	ca = 8
aa:
	cb = (c3 + ca) & d
	eN = *(*int64)(unsafe.Add(a, uint32(c+cb)))
	dG = eN & -9187201950435737472
	if dG == 0 {
		c3 = cb
		ca = ca + 8
		goto aa
	}
	c4 = cb
	dH = dG
Z:
	c5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dH)))>>3) + c4) & d
	dU = int32(*(*int8)(unsafe.Add(a, uint32(c+c5))))
	if dU < 0 {
		bk = c5
		goto ab
	}
	eO = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eO&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(j-bj))&d) < 8 {
		goto ac
	}
	c6 = c + bk
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+(bk+-8)&d+8))) = uint8(c7)
	C = c + (bk^-1)*12
	if dV != 255 {
		goto ad
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c8)
	dW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dW
	eP = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(C))) = eP
g:
	if j != d {
		j = j + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	da = cg
af:
	db = da
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, R)
	goto f
ac:
	c9 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c9)
	goto g
X:
	if 16 < uint32(f) {
		goto ag
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)))
	eE = *(*int64)(unsafe.Add(a, uint32(B)))
	s = eD ^ eE
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	eF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(B+f+-8)))
	t = eF ^ eG
	L = (s<<(uint(aO)%64) | s&aP<<(uint(aQ)%64) | (s&aR<<(uint(aS)%64) | s&aT<<(uint(aU)%64)) | (int64(uint64(s)>>(uint(aU)%64))&aT | int64(uint64(s)>>(uint(aS)%64))&aR | (int64(uint64(s)>>(uint(aQ)%64))&aP | int64(uint64(s)>>(uint(aO)%64))))) * (t ^ -1)
	eH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(L<<(uint(aO)%64)|L&aP<<(uint(aQ)%64)|(L&aR<<(uint(aS)%64)|L&aT<<(uint(aU)%64))|(int64(uint64(L)>>(uint(aU)%64))&aT|int64(uint64(L)>>(uint(aS)%64))&aR|(int64(uint64(L)>>(uint(aQ)%64))&aP|int64(uint64(L)>>(uint(aO)%64))))^(eH+ce)^(t<<(uint(aO)%64)|t&aP<<(uint(aQ)%64)|(t&aR<<(uint(aS)%64)|t&aT<<(uint(aU)%64))|(int64(uint64(t)>>(uint(aU)%64))&aT|int64(uint64(t)>>(uint(aS)%64))&aR|(int64(uint64(t)>>(uint(aQ)%64))&aP|int64(uint64(t)>>(uint(aO)%64)))))*s, int64(23))
	goto h
Y:
	cY = B + f
	if !(3 < uint32(f)) {
		ey = int64(*(*uint8)(unsafe.Add(a, uint32(cY+-1))))
		ez = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bL = ez
		bM = ey
		goto d
	}
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(cY+-4))))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bL = eB
	bM = eA
	goto d
ag:
	dA = *(*int64)(unsafe.Add(a, uint32(b)))
	cZ = B + f + -16
	eI = *(*int64)(unsafe.Add(a, uint32(cZ)))
	u = dA ^ eI
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	v = dB ^ eJ
	N = (u<<(uint(aV)%64) | u&aW<<(uint(aX)%64) | (u&aY<<(uint(aZ)%64) | u&a0<<(uint(a1)%64)) | (int64(uint64(u)>>(uint(a1)%64))&a0 | int64(uint64(u)>>(uint(aZ)%64))&aY | (int64(uint64(u)>>(uint(aX)%64))&aW | int64(uint64(u)>>(uint(aV)%64))))) * (v ^ -1)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = B
	c0 = f
	dD = base.I64_rotl(N<<(uint(aV)%64)|N&aW<<(uint(aX)%64)|(N&aY<<(uint(aZ)%64)|N&a0<<(uint(a1)%64))|(int64(uint64(N)>>(uint(a1)%64))&a0|int64(uint64(N)>>(uint(aZ)%64))&aY|(int64(uint64(N)>>(uint(aX)%64))&aW|int64(uint64(N)>>(uint(aV)%64))))^(dC+ce)^(v<<(uint(aV)%64)|v&aW<<(uint(aX)%64)|(v&aY<<(uint(aZ)%64)|v&a0<<(uint(a1)%64))|(int64(uint64(v)>>(uint(a1)%64))&a0|int64(uint64(v)>>(uint(aZ)%64))&aY|(int64(uint64(v)>>(uint(aX)%64))&aW|int64(uint64(v)>>(uint(aV)%64)))))*u, int64(23))
ah:
	eK = *(*int64)(unsafe.Add(a, uint32(bA)))
	w = dA ^ eK
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eL = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	x = dB ^ eL
	O = (w<<(uint(a2)%64) | w&a3<<(uint(a4)%64) | (w&a5<<(uint(a6)%64) | w&a7<<(uint(a8)%64)) | (int64(uint64(w)>>(uint(a8)%64))&a7 | int64(uint64(w)>>(uint(a6)%64))&a5 | (int64(uint64(w)>>(uint(a4)%64))&a3 | int64(uint64(w)>>(uint(a2)%64))))) * (x ^ -1)
	dE = base.I64_rotl(O<<(uint(a2)%64)|O&a3<<(uint(a4)%64)|(O&a5<<(uint(a6)%64)|O&a7<<(uint(a8)%64))|(int64(uint64(O)>>(uint(a8)%64))&a7|int64(uint64(O)>>(uint(a6)%64))&a5|(int64(uint64(O)>>(uint(a4)%64))&a3|int64(uint64(O)>>(uint(a2)%64))))^(dD+dC)^(x<<(uint(a2)%64)|x&a3<<(uint(a4)%64)|(x&a5<<(uint(a6)%64)|x&a7<<(uint(a8)%64))|(int64(uint64(x)>>(uint(a8)%64))&a7|int64(uint64(x)>>(uint(a6)%64))&a5|(int64(uint64(x)>>(uint(a4)%64))&a3|int64(uint64(x)>>(uint(a2)%64)))))*w, int64(23))
	c1 = 16
	c2 = c0 + -16
	if uint32(c1) < uint32(c2) {
		bA = bA + c1
		c0 = c2
		dD = dE
		goto ah
	}
	V = dE
	goto h
ad:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d1
	goto W
ae:
	da = d
	goto af
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b7, b, aG, aH, aI, b8, b9, j, e, aJ, ah, z, ai, q, h, aj int32
	var ak, A, B, r, aK, aL, aM, al, C, O, am, ca, aN, aO, aP, an int32
	var aQ, o, D, aR, cb, ao, aS, P, cc, aT, aU, aV, s, t, E, k int32
	var ap, cd, aq, Q, aW, aX, ar, aY, aZ, ce, a0, a1, a2, a3, a4, R int32
	var S, a5, as, a6, a7, a8, a9, ba, bb, u, F, G, v, p, w, bc int32
	var c, T, cf, at, H, au, cg, bd, be, bf, av, bg, bh, bi, ch, ci int32
	var cj, ck, cl, cm, cn, I, U, V, bj, co, cp, bk, cq, bl, bm, d int32
	var l, aw, cr, cs, ax, ct, cu, cv, cw, cx, ay, i, n, cy, bn, az int32
	var cz, bo, bp, bq, br, bs, bt, bu, bv, cA, cB, aA, bw, aB, f, cC int32
	var cD, bx, aC, by, J, W, x, X, bz, bA, K, bB, bC, aD, Y, bD int32
	var bE, bF, bG, bH, cE, cF, y int32
	var L, aE, aF, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, Z, aa, ab float64
	var bR, ac, bS, bT, bU, bV, bW, ad, ae, af, bX, ag, bY, bZ, b0, N float64
	var b1, b2, b3, b4, b5, b6 int64
	_ = cz
	b7 = m.G0
	b = b7 - 32
	m.G0 = b
	if l2 == 0 {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aG + -43 {
	case 0:
		goto A
	default:
	case 2:
		aH = 0
		goto l
	}
	j = l1
	e = l2
	aJ = 1
	ah = aG
B:
	if ah&255 != 80 {
		goto C
	}
	z = e + -1
	if z == 0 {
		goto m
	}
	ai = j + 1
	q = 0
	h = q
	aj = q
	ak = q
	A = q
	B = q
	r = q
	L = float64(0)
D:
	aK = ai + h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL != 84 {
		goto E
	}
	aM = 1
	if aj&aM == 0 {
		u = h
		F = aM
		G = ak
		v = A
		p = B
		w = r
		N = L
		goto c
	}
	c = 29
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	y = 2
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.G0 = b + 32
	return
F:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = l1 + 1
	e = aI
	aJ = aH
	ah = b9
	goto B
k:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b8)
	y = 2
	goto d
l:
	aI = l2 + -1
	if aI != 0 {
		goto F
	}
	goto k
A:
	aH = 1
	goto l
g:
	if 1000000 <= uint32(x) {
		goto G
	}
	K = J
	bB = x
H:
	bC = X<<8 | W&255
	if uint32(K) <= 86399 {
		bD = bC
		bE = K
		bF = W
		bG = X
		goto I
	}
	aD = base.I32_div_u_s(K, int32(86400))
	Y = aD + bC
	if uint32(Y) < uint32(aD) {
		goto n
	}
	bD = Y
	bE = K - aD*86400
	bF = Y
	bG = int32(uint32(Y) >> 8)
I:
	if uint32(bD) <= 999999999 {
		goto J
	}
	bH = 36
K:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bH)
	y = 2
	goto d
C:
	T = 0
L:
	if e == T {
		goto M
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j+T))))
	if cf&223 != 68 {
		T = T + 1
		goto L
	}
N:
	at = (ah + -48) & 255
	if uint32(at) <= 9 {
		goto O
	}
	f = 28
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	y = 2
	goto d
m:
	c = 0
	goto a
P:
	if u == 0 {
		goto m
	}
	J = v
	W = p
	x = w
	X = int32(uint32(p) >> 8)
	goto g
c:
	bc = u + 1
	if uint32(bc) < uint32(z) {
		h = bc
		aj = F
		ak = G
		A = v
		B = p
		r = w
		L = N
		goto D
	}
	goto P
E:
	al = (aL + -48) & 255
	if !(uint32(al) <= 9) {
		c = 28
		goto a
	}
	C = z - h
	if uint32(C) < 2 {
		o = 1
		D = al
		goto o
	}
	O = 2
	am = al
Q:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j+h+O))))
	aN = (ca + -48) & 255
	if 9 < uint32(aN) {
		goto R
	}
	aO = 34
	b1 = base.I64_extend_i32_u(am) * 10
	if base.I32_wrap_i64(int64(uint64(b1)>>32)) != 0 {
		c = aO
		goto a
	}
	aP = base.I32_wrap_i64(b1)
	an = aP + aN
	if uint32(an) < uint32(aP) {
		c = aO
		goto a
	}
	aQ = O + 1
	if e-h != aQ {
		O = aQ
		am = an
		goto Q
	}
	s = 0
	t = an
	E = C
	g = L
f:
	if ak&1 == 0 {
		goto S
	}
	c = 30
	goto a
o:
	aR = 0
	if uint32(o) < uint32(C) {
		goto T
	}
	s = aR
	t = D
	E = o
	g = L
	goto f
R:
	o = O + -1
	D = am
	goto o
T:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK+o))))
	if cb&253 != 44 {
		s = aR
		t = D
		E = o
		g = L
		goto f
	}
	ao = 1
	aS = o + ao
	if !(uint32(aS) < uint32(C)) {
		s = ao
		t = D
		E = aS
		g = float64(0)
		goto f
	}
	P = o + 2
	aE = float64(0)
	aF = float64(1)
U:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j+h+P))))
	aT = (cc + -48) & 255
	if uint32(aT) < 10 {
		goto V
	}
	aV = P + -1
	bL = aE
	bM = aF
W:
	s = ao
	t = D
	E = aV
	g = base.F64_div(bL, bM)
	goto f
X:
	aV = C
	bL = bJ
	bM = bK
	goto W
V:
	bI = float64(10)
	bJ = base.F64_add(base.F64_mul(aE, bI), base.F64_convert_i32_u(aT))
	bK = base.F64_mul(aF, bI)
	aU = P + 1
	if e-h != aU {
		P = aU
		aE = bJ
		aF = bK
		goto U
	}
	goto X
S:
	k = E + h
	if aj&1 != 0 {
		goto Y
	}
	ap = 32
	if uint32(z) <= uint32(k) {
		c = ap
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+k))))
	aq = (cd + -68) & 255
	if 21 < uint32(aq) {
		c = ap
		goto a
	}
	if int32(base.Ui32(int32(2621953))>>(uint(aq)%32))&1 == 0 {
		c = ap
		goto a
	}
	Q = 34
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[132]))))
	b2 = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(aW)
	if base.I32_wrap_i64(int64(uint64(b2)>>32)) != 0 {
		c = Q
		goto a
	}
	aX = base.I32_wrap_i64(b2)
	ar = aX + B
	if uint32(ar) < uint32(aX) {
		c = Q
		goto a
	}
	aY = 0
	if s != 0 {
		goto Z
	}
	u = k
	F = aY
	G = 0
	v = A
	p = ar
	w = r
	N = g
	goto c
h:
	S = 34
	b4 = base.I64_extend_i32_u(R) * base.I64_extend_i32_u(t)
	if base.I32_wrap_i64(int64(uint64(b4)>>32)) != 0 {
		c = S
		goto a
	}
	a5 = base.I32_wrap_i64(b4)
	as = a5 + A
	if uint32(as) < uint32(a5) {
		c = S
		goto a
	}
	if s != 0 {
		goto aa
	}
	u = k
	F = 1
	G = 0
	v = as
	p = B
	w = r
	N = g
	goto c
ab:
	R = 1
	goto h
ac:
	R = 60
	goto h
Z:
	bN = base.F64_mul(g, base.F64_convert_i32_u(aW))
	bO = base.F64_trunc(bN)
	a0 = base.I32_trunc_sat_f64_u(bO)
	a1 = a0 + ar
	if uint32(a1) < uint32(a0) {
		c = Q
		goto a
	}
	bP = base.F64_mul(base.F64_sub(bN, bO), float64(86400))
	bQ = base.F64_trunc(bP)
	a2 = base.I32_trunc_sat_f64_u(bQ)
	a3 = a2 + A
	if uint32(a3) < uint32(a2) {
		c = Q
		goto a
	}
	Z = base.F64_mul(base.F64_sub(bP, bQ), float64(1e+06))
	b3 = base.I64_reinterpret_f64(Z)
	a4 = base.I32_wrap_i64(int64(uint64(b3)>>52)) & 2047
	if 1074 < uint32(a4) {
		bT = Z
		goto p
	}
	if 1021 < uint32(a4) {
		goto ad
	}
	bU = base.F64_mul(Z, float64(0))
ae:
	u = k
	F = aY
	G = 1
	v = a3
	p = a1
	w = base.I32_trunc_sat_f64_u(bU) + r
	N = g
	goto c
Y:
	aZ = 31
	if uint32(z) <= uint32(k) {
		c = aZ
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ai+k))))
	switch ce + -72 {
	case 0:
		R = 3600
		goto h
	default:
		c = aZ
		goto a
	case 5:
		goto ac
	case 11:
		goto ab
	}
p:
	bU = bT
	goto ae
ad:
	aa = base.F64_abs(Z)
	ab = base.F64_sub(base.F64_add(base.F64_add(aa, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), aa)
	if base.F64_gt(ab, float64(0.5)) == 0 {
		goto af
	}
	ac = base.F64_add(base.F64_add(aa, ab), float64(-1))
q:
	if b3 < 0 {
		goto ag
	}
	bS = ac
ah:
	bT = bS
	goto p
af:
	bR = base.F64_add(aa, ab)
	if base.F64_le(ab, float64(-0.5)) == 0 {
		ac = bR
		goto q
	}
	ac = base.F64_add(bR, float64(1))
	goto q
ag:
	bS = base.F64_neg(ac)
	goto ah
aa:
	bV = base.F64_mul(g, base.F64_convert_i32_u(R))
	bW = base.F64_trunc(bV)
	a6 = base.I32_trunc_sat_f64_u(bW)
	a7 = a6 + as
	if uint32(a7) < uint32(a6) {
		c = S
		goto a
	}
	ad = base.F64_mul(base.F64_sub(bV, bW), float64(1e+06))
	b5 = base.I64_reinterpret_f64(ad)
	a8 = base.I32_wrap_i64(int64(uint64(b5)>>52)) & 2047
	if 1074 < uint32(a8) {
		bZ = ad
		goto r
	}
	if 1021 < uint32(a8) {
		goto ai
	}
	b0 = base.F64_mul(ad, float64(0))
aj:
	a9 = base.I32_trunc_sat_f64_u(b0)
	ba = a9 + r
	if uint32(ba) < uint32(a9) {
		c = S
		goto a
	}
	bb = 1
	u = k
	F = bb
	G = bb
	v = a7
	p = B
	w = ba
	N = g
	goto c
r:
	b0 = bZ
	goto aj
ai:
	ae = base.F64_abs(ad)
	af = base.F64_sub(base.F64_add(base.F64_add(ae, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), ae)
	if base.F64_gt(af, float64(0.5)) == 0 {
		goto ak
	}
	ag = base.F64_add(base.F64_add(ae, af), float64(-1))
s:
	if b5 < 0 {
		goto al
	}
	bY = ag
am:
	bZ = bY
	goto r
ak:
	bX = base.F64_add(ae, af)
	if base.F64_le(af, float64(-0.5)) == 0 {
		ag = bX
		goto s
	}
	ag = base.F64_add(bX, float64(1))
	goto s
al:
	bY = base.F64_neg(ag)
	goto am
t:
	J = bx
	W = aC
	x = by
	X = int32(uint32(aC) >> 8)
	goto g
an:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = cD
	aC = aB
	by = cC
	goto t
i:
	V = j + I
	bj = e - I
	if uint32(bj) <= 1 {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if co != 32 {
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if cp|32 != 100 {
		goto j
	}
	bl = -2
	bm = 2
ao:
	d = V + bm
	l = bj + bl
	if 2 < uint32(l) {
		goto ap
	}
	switch l {
	case 0:
		aA = l
		goto u
	default:
	case 2:
		goto aq
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ay = cx
v:
	if (ay|32)&255 != 97 {
		i = d
		n = l
		goto e
	}
	f = 33
	goto b
ar:
	Fn10151(m, b+16, j, e, l3)
	a = m.M
	bh = 2
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ch != bh {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	y = bh
	goto d
M:
	if 5 <= uint32(e) {
		goto ar
	}
	goto N
O:
	if e == 1 {
		I = 1
		U = at
		goto i
	}
	H = 1
	au = at
at:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j+H))))
	bd = (cg + -48) & 255
	if 9 < uint32(bd) {
		goto au
	}
	be = 34
	b6 = base.I64_extend_i32_u(au) * 10
	if base.I32_wrap_i64(int64(uint64(b6)>>32)) != 0 {
		f = be
		goto b
	}
	bf = base.I32_wrap_i64(b6)
	av = bf + bd
	if uint32(av) < uint32(bf) {
		f = be
		goto b
	}
	bg = H + 1
	if e != bg {
		H = bg
		au = av
		goto at
	}
	I = e
	U = av
	goto i
au:
	if uint32(H) <= uint32(e) {
		I = H
		U = au
		goto i
	}
	f = 33
	goto b
as:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(b)+17)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = cn
	W = bi
	x = cm
	X = ck | cl<<16
	goto g
j:
	bk = 33
	if e == I {
		f = bk
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cq|32 != 100 {
		f = bk
		goto b
	}
	bl = -1
	bm = 1
	goto ao
av:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bw != 0 {
		goto aw
	}
	aB = U
ax:
	if bw == 0 {
		goto an
	}
	f = aB
	goto b
u:
	bx = aA
	aC = U
	by = aA
	goto t
e:
	if 1 < uint32(n) {
		goto ay
	}
	if n == 0 {
		goto w
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bq = cy
az:
	switch bq&255 + -32 {
	case 0, 12:
		br = 1
		bs = -1
		goto x
	default:
		bu = i
		bv = n
	}
aA:
	Fn10151(m, b+16, bu, bv, l3)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cA != 2 {
		goto av
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	f = cB
	goto b
y:
	i = d + 2
	n = l + -2
	goto e
aB:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cw == 89 {
		goto y
	}
	f = 33
	goto b
aC:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cu == 89 {
		goto aD
	}
	f = 33
	goto b
z:
	i = d + 2
	n = l + -2
	goto e
aq:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 65 {
		goto aB
	}
	if ax != 97 {
		ay = ax
		goto v
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ct == 121 {
		goto z
	}
	f = 33
	goto b
ap:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aw == 65 {
		goto aC
	}
	if aw != 97 {
		ay = aw
		goto v
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cr != 121 {
		f = 33
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cs != 115 {
		goto z
	}
	i = d + 3
	n = l + -3
	goto e
aD:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cv != 83 {
		goto y
	}
	i = d + 3
	n = l + -3
	goto e
w:
	aA = 0
	goto u
x:
	bt = n + bs
	if bt == 0 {
		goto w
	}
	bu = i + br
	bv = bt
	goto aA
ay:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bn != 44 {
		bq = bn
		goto az
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cz = base.B2i32(az == 32)
	if az == 32 {
		goto aE
	}
	bo = -1
aF:
	if az == 32 {
		goto aG
	}
	bp = 1
aH:
	br = bp
	bs = bo
	goto x
aE:
	bo = -2
	goto aF
aG:
	bp = 2
	goto aH
aw:
	aB = 35
	goto ax
J:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(cE)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG<<8 | bF&255
	y = aJ
	goto d
n:
	bH = 34
	goto K
G:
	bz = base.I32_div_u_s(x, int32(1000000))
	bA = J + bz
	if uint32(bA) < uint32(J) {
		goto n
	}
	K = bA
	bB = x - bz*1000000
	goto H
}
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dI, b, bg, bw, d, R, ch, ci, bW, cj, S, dJ, bh, dK, dL, ck int32
	var cl, cm, W, cn, bx, co, T, dM, dN, dO, bX, cp, cq, cr, cs, X int32
	var k, dP, dQ, bi, bY, bZ, ct, cu, cv, cw, cx, b0, b1, cy, cz, cA int32
	var g, B, cB, cC, by, cD, cE, cF, cG, b2, cH, b3, b4, cI, cJ, dR int32
	var bz, cK, b5, cL, bA, bB, cM, cN, b6, cO, c, cP, b7, b8, cQ, b9 int32
	var cR, cS, cT, cU, cV, l, ca, dS, cW, cX, e, h, C, cY, cZ, bC int32
	var c0, c1, c2, cb, bj, c3, cc, cd, c4, c5, dT, bk, c6, dU, c7, f int32
	var c8, dV, dW, dX, dY, dZ, d0, c9, da, db, bl, d1, D, d2 int32
	var d3, d4, dc, d5, d6, d7, d8, dd, ce, d9, de, df, bD, cf, dg, dh int64
	var ea, eb, ec, ed, bE, bF, bm, bn, Y, Z, aa, ab, ac, ad, ae, bo int64
	var bp, E, ee, ef, eg, n, af, ag, ah, ai, aj, ak, al, eh, ei, o int64
	var F, ej, di, ek, p, am, an, ao, ap, aq, ar, as, dj, el, q, G int64
	var dk, dl, em, r, at, au, av, aw, ax, ay, az, en, s, H, dm, U int64
	var bq, bG, bH, bI, bJ, bK, bL, bM, I, t, aA, aB, aC, aD, aE, aF int64
	var aG, i, J, eo, dn, ep, do, dp, eq, er, es, et, eu, dq, dr, ds int64
	var dt, du, dv, dw, ev, ew, ex, ey, dx, cg, dy, dz, ez, eA, eB, eC int64
	var bN, bO, br, bs, aH, aI, aJ, aK, aL, aM, aN, bt, bu, K, eD, eE int64
	var eF, u, aO, aP, aQ, aR, aS, aT, aU, eG, eH, v, L, eI, dA, eJ int64
	var w, aV, aW, aX, aY, aZ, a0, a1, dB, eK, x, N, dC, dD, eL, y int64
	var a2, a3, a4, a5, a6, a7, a8, eM, z, O, dE, V, bv, bP, bQ, bR int64
	var bS, bT, bU, bV, P, A, a9, ba, bb, bc, bd, be, bf, j, Q, eN int64
	var dF, eO, dG, dH, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	_ = dK
	dI = m.G0
	b = dI - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = bg + 1
	if bw == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	ch = int32(uint32(R) >> 3)
	ci = ch * 7
	if uint32(d) < 8 {
		goto j
	}
	bW = ci
k:
	if uint32(bw) <= uint32(int32(uint32(bW)>>1)) {
		goto l
	}
	cj = bW + 1
	if uint32(cj) < uint32(bw) {
		goto m
	}
	S = cj
n:
	dJ = m.G0
	bh = dJ - 16
	m.G0 = bh
	if S != 0 {
		goto o
	}
	dK = 0
	d3 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
p:
	m.G0 = bh + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		bl = X
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = dQ
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dP - bg
	b6 = -1
	if d == 0 {
		bl = b6
		goto a
	}
	cO = (d<<5 + 39) & -32
	if d+cO == -9 {
		bl = b6
		goto a
	}
	Fn12726(m, cN-cO)
	a = m.M
	bl = b6
a:
	m.G0 = b + 32
	return bl
i:
	d1 = m.G0
	D = d1 - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	d2 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(d2)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	db = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db - bg
	bl = -1
	goto a
j:
	bW = d
	goto k
m:
	S = bw
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dL = base.I32_div_u_s(S<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dL+-1)) % 32)
w:
	dc = base.I64_extend_i32_u(int32(32)) * base.I64_extend_i32_u(W)
	if base.I32_wrap_i64(int64(uint64(dc)>>32)) != 0 {
		goto b
	}
	cn = base.I32_wrap_i64(dc)
	if 4294967288 < uint32(cn) {
		goto b
	}
	bx = W + 8
	co = (cn + 7) & -8
	T = bx + co
	if uint32(T) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	cp = 8
y:
	cq = cp + co
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, cq, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cr = W + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if uint32(W) < 9 {
		goto A
	}
	cs = int32(uint32(W)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ck = 4
	cl = 8
	if uint32(S) < uint32(ck) {
		goto C
	}
	cm = S&cl + cl
D:
	W = cm
	goto w
C:
	cm = ck
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dM = Fn12730(m, bh+12, 8, T)
	a = m.M
	if dM != 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bX = dN
G:
	if bX != 0 {
		cp = bX
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dO = Fn12722(m, T)
	a = m.M
	bX = dO
	goto G
A:
	cs = cr
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int64)(unsafe.Add(a, uint32(bi)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bY = 0
	bZ = bi
	ce = (d5 ^ -1) & -9187201950435737472
	ct = bg
H:
	if ce != 0 {
		b1 = bY
		cy = bZ
		bD = ce
		goto I
	}
	cu = bY
	cv = bZ
J:
	cw = 8
	cx = cu + cw
	b0 = cv + cw
	d9 = *(*int64)(unsafe.Add(a, uint32(b0)))
	de = -9187201950435737472
	df = d9 & de
	if df == de {
		cu = cx
		cv = b0
		goto J
	}
	b1 = cx
	cy = b0
	bD = df ^ -9187201950435737472
I:
	cz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bD)))>>3) + b1
	cA = bi - cz<<5
	g = *(*int32)(unsafe.Add(a, uint32(cA+-24)))
	B = *(*int32)(unsafe.Add(a, uint32(cA+-28)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(b))) = d7
	cf = (dd + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto K
	}
	if 1 < uint32(g) {
		goto L
	}
	dg = 0
	if g != 1 {
		bE = dg
		bF = dg
		goto c
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = dh
	bF = dh
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = bm ^ bE
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = bo ^ bF
	E = (bn<<(uint(Y)%64) | bn&Z<<(uint(aa)%64) | (bn&ab<<(uint(ac)%64) | bn&ad<<(uint(ae)%64)) | (int64(uint64(bm)>>(uint(ae)%64))&ad | int64(uint64(bm)>>(uint(ac)%64))&ab | (int64(uint64(bm)>>(uint(aa)%64))&Z | int64(uint64(bm)>>(uint(Y)%64))))) * (bp ^ -1)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(E<<(uint(Y)%64)|E&Z<<(uint(aa)%64)|(E&ab<<(uint(ac)%64)|E&ad<<(uint(ae)%64))|(int64(uint64(E)>>(uint(ae)%64))&ad|int64(uint64(E)>>(uint(ac)%64))&ab|(int64(uint64(E)>>(uint(aa)%64))&Z|int64(uint64(E)>>(uint(Y)%64))))^(ee+cf)^(bp<<(uint(Y)%64)|bp&Z<<(uint(aa)%64)|(bp&ab<<(uint(ac)%64)|bp&ad<<(uint(ae)%64))|(int64(uint64(bo)>>(uint(ae)%64))&ad|int64(uint64(bo)>>(uint(ac)%64))&ab|(int64(uint64(bo)>>(uint(aa)%64))&Z|int64(uint64(bo)>>(uint(Y)%64)))))*bn, int64(23))
e:
	bq = U ^ 255
	bG = 56
	bH = 65280
	bI = 40
	bJ = 16711680
	bK = 24
	bL = 4278190080
	bM = 8
	I = (bq<<(uint(bG)%64) | bq&bH<<(uint(bI)%64) | (bq&bJ<<(uint(bK)%64) | bq&bL<<(uint(bM)%64)) | (int64(uint64(U)>>(uint(bM)%64))&bL | int64(uint64(U)>>(uint(bK)%64))&bJ | (int64(uint64(U)>>(uint(bI)%64))&bH | int64(uint64(U)>>(uint(bG)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bG)%64) | I&bH<<(uint(bI)%64) | (I&bJ<<(uint(bK)%64) | I&bL<<(uint(bM)%64)) | (int64(uint64(I)>>(uint(bM)%64))&bL | int64(uint64(I)>>(uint(bK)%64))&bJ | (int64(uint64(I)>>(uint(bI)%64))&bH | int64(uint64(I)>>(uint(bG)%64)))) ^ bq*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (i<<(uint(aA)%64) | i&aB<<(uint(aC)%64) | (i&aD<<(uint(aE)%64) | i&aF<<(uint(aG)%64)) | (int64(uint64(i)>>(uint(aG)%64))&aF | int64(uint64(i)>>(uint(aE)%64))&aD | (int64(uint64(i)>>(uint(aC)%64))&aB | int64(uint64(i)>>(uint(aA)%64))))) * (t ^ -1)
	cG = base.I32_wrap_i64(base.I64_rotl((t<<(uint(aA)%64)|t&aB<<(uint(aC)%64)|(t&aD<<(uint(aE)%64)|t&aF<<(uint(aG)%64))|(int64(uint64(t)>>(uint(aG)%64))&aF|int64(uint64(t)>>(uint(aE)%64))&aD|(int64(uint64(t)>>(uint(aC)%64))&aB|int64(uint64(t)>>(uint(aA)%64)))))*i^(J<<(uint(aA)%64)|J&aB<<(uint(aC)%64)|(J&aD<<(uint(aE)%64)|J&aF<<(uint(aG)%64))|(int64(uint64(J)>>(uint(aG)%64))&aF|int64(uint64(J)>>(uint(aE)%64))&aD|(int64(uint64(J)>>(uint(aC)%64))&aB|int64(uint64(J)>>(uint(aA)%64))))), i))
	b2 = X & cG
	eo = *(*int64)(unsafe.Add(a, uint32(k+b2)))
	dn = eo & -9187201950435737472
	if dn != 0 {
		dp = dn
		cI = b2
		goto M
	}
	cH = b2
	b3 = 8
N:
	b4 = (cH + b3) & X
	ep = *(*int64)(unsafe.Add(a, uint32(k+b4)))
	do = ep & -9187201950435737472
	if do == 0 {
		cH = b4
		b3 = b3 + 8
		goto N
	}
	dp = do
	cI = b4
M:
	cJ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dp)))>>3) + cI) & X
	dR = int32(*(*int8)(unsafe.Add(a, uint32(k+cJ))))
	if dR < 0 {
		bz = cJ
		goto O
	}
	eq = *(*int64)(unsafe.Add(a, uint32(k)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eq&-9187201950435737472))) >> 3)
O:
	cK = int32(uint32(cG) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bz))) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(k+(bz+-8)&X+8))) = uint8(cK)
	b5 = -1
	cL = 5
	bA = k + (bz^b5)<<(uint(cL)%32)
	bB = bi + (cz^b5)<<(uint(cL)%32)
	er = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = eu
	cM = ct + b5
	if cM != 0 {
		bY = b1
		bZ = cy
		ce = (bD + -1) & bD
		ct = cM
		goto H
	}
	cN = bi
	goto r
K:
	if 16 < uint32(g) {
		goto P
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)))
	eg = *(*int64)(unsafe.Add(a, uint32(B)))
	n = ef ^ eg
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	eh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = eh ^ ei
	F = (n<<(uint(af)%64) | n&ag<<(uint(ah)%64) | (n&ai<<(uint(aj)%64) | n&ak<<(uint(al)%64)) | (int64(uint64(n)>>(uint(al)%64))&ak | int64(uint64(n)>>(uint(aj)%64))&ai | (int64(uint64(n)>>(uint(ah)%64))&ag | int64(uint64(n)>>(uint(af)%64))))) * (o ^ -1)
	ej = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(F<<(uint(af)%64)|F&ag<<(uint(ah)%64)|(F&ai<<(uint(aj)%64)|F&ak<<(uint(al)%64))|(int64(uint64(F)>>(uint(al)%64))&ak|int64(uint64(F)>>(uint(aj)%64))&ai|(int64(uint64(F)>>(uint(ah)%64))&ag|int64(uint64(F)>>(uint(af)%64))))^(ej+cf)^(o<<(uint(af)%64)|o&ag<<(uint(ah)%64)|(o&ai<<(uint(aj)%64)|o&ak<<(uint(al)%64))|(int64(uint64(o)>>(uint(al)%64))&ak|int64(uint64(o)>>(uint(aj)%64))&ai|(int64(uint64(o)>>(uint(ah)%64))&ag|int64(uint64(o)>>(uint(af)%64)))))*n, int64(23))
	goto e
L:
	cB = B + g
	if !(3 < uint32(g)) {
		ea = int64(*(*uint8)(unsafe.Add(a, uint32(cB+-1))))
		eb = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bE = eb
		bF = ea
		goto c
	}
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(cB+-4))))
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bE = ed
	bF = ec
	goto c
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	cC = B + g + -16
	ek = *(*int64)(unsafe.Add(a, uint32(cC)))
	p = di ^ ek
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	el = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	q = dj ^ el
	G = (p<<(uint(am)%64) | p&an<<(uint(ao)%64) | (p&ap<<(uint(aq)%64) | p&ar<<(uint(as)%64)) | (int64(uint64(p)>>(uint(as)%64))&ar | int64(uint64(p)>>(uint(aq)%64))&ap | (int64(uint64(p)>>(uint(ao)%64))&an | int64(uint64(p)>>(uint(am)%64))))) * (q ^ -1)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = B
	cD = g
	dl = base.I64_rotl(G<<(uint(am)%64)|G&an<<(uint(ao)%64)|(G&ap<<(uint(aq)%64)|G&ar<<(uint(as)%64))|(int64(uint64(G)>>(uint(as)%64))&ar|int64(uint64(G)>>(uint(aq)%64))&ap|(int64(uint64(G)>>(uint(ao)%64))&an|int64(uint64(G)>>(uint(am)%64))))^(dk+cf)^(q<<(uint(am)%64)|q&an<<(uint(ao)%64)|(q&ap<<(uint(aq)%64)|q&ar<<(uint(as)%64))|(int64(uint64(q)>>(uint(as)%64))&ar|int64(uint64(q)>>(uint(aq)%64))&ap|(int64(uint64(q)>>(uint(ao)%64))&an|int64(uint64(q)>>(uint(am)%64)))))*p, int64(23))
Q:
	em = *(*int64)(unsafe.Add(a, uint32(by)))
	r = di ^ em
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	en = *(*int64)(unsafe.Add(a, uint32(by)+8))
	s = dj ^ en
	H = (r<<(uint(at)%64) | r&au<<(uint(av)%64) | (r&aw<<(uint(ax)%64) | r&ay<<(uint(az)%64)) | (int64(uint64(r)>>(uint(az)%64))&ay | int64(uint64(r)>>(uint(ax)%64))&aw | (int64(uint64(r)>>(uint(av)%64))&au | int64(uint64(r)>>(uint(at)%64))))) * (s ^ -1)
	dm = base.I64_rotl(H<<(uint(at)%64)|H&au<<(uint(av)%64)|(H&aw<<(uint(ax)%64)|H&ay<<(uint(az)%64))|(int64(uint64(H)>>(uint(az)%64))&ay|int64(uint64(H)>>(uint(ax)%64))&aw|(int64(uint64(H)>>(uint(av)%64))&au|int64(uint64(H)>>(uint(at)%64))))^(dl+dk)^(s<<(uint(at)%64)|s&au<<(uint(av)%64)|(s&aw<<(uint(ax)%64)|s&ay<<(uint(az)%64))|(int64(uint64(s)>>(uint(az)%64))&ay|int64(uint64(s)>>(uint(ax)%64))&aw|(int64(uint64(s)>>(uint(av)%64))&au|int64(uint64(s)>>(uint(at)%64)))))*r, int64(23))
	cE = 16
	cF = cD + -16
	if uint32(cE) < uint32(cF) {
		by = by + cE
		cD = cF
		dl = dm
		goto Q
	}
	U = dm
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 0
	b7 = ch + base.B2i32(R&7 != cP)
	if b7 == 1 {
		cU = cP
		goto R
	}
	b8 = 0
	cQ = b7 & 1073741822
S:
	b9 = c + b8
	dq = *(*int64)(unsafe.Add(a, uint32(b9)))
	dr = -1
	ds = 7
	dt = 72340172838076673
	du = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b9))) = int64(uint64(dq^dr)>>(uint(ds)%64))&dt + (dq | du)
	cR = b9 + 8
	dv = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = int64(uint64(dv^dr)>>(uint(ds)%64))&dt + (dv | du)
	cS = b8 + 16
	cT = cQ + -2
	if cT != 0 {
		b8 = cS
		cQ = cT
		goto S
	}
	if b7&1 == 0 {
		goto T
	}
	cU = cS
R:
	cV = c + cU
	dw = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = int64(uint64(dw^-1)>>7)&72340172838076673 + (dw | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	ev = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = ev
f:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
V:
	ca = c + l
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dS != 128 {
		goto g
	}
	cW = 5
	cX = c - l<<(uint(cW)%32)
	e = c + (l^-1)<<(uint(cW)%32)
W:
	h = *(*int32)(unsafe.Add(a, uint32(cX+-24)))
	C = *(*int32)(unsafe.Add(a, uint32(cX+-28)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(b))) = ex
	cg = (dx + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto X
	}
	if 1 < uint32(h) {
		goto Y
	}
	dy = 0
	if h != 1 {
		bN = dy
		bO = dy
		goto d
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bN = dz
	bO = dz
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = br ^ bN
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = bt ^ bO
	K = (bs<<(uint(aH)%64) | bs&aI<<(uint(aJ)%64) | (bs&aK<<(uint(aL)%64) | bs&aM<<(uint(aN)%64)) | (int64(uint64(br)>>(uint(aN)%64))&aM | int64(uint64(br)>>(uint(aL)%64))&aK | (int64(uint64(br)>>(uint(aJ)%64))&aI | int64(uint64(br)>>(uint(aH)%64))))) * (bu ^ -1)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(K<<(uint(aH)%64)|K&aI<<(uint(aJ)%64)|(K&aK<<(uint(aL)%64)|K&aM<<(uint(aN)%64))|(int64(uint64(K)>>(uint(aN)%64))&aM|int64(uint64(K)>>(uint(aL)%64))&aK|(int64(uint64(K)>>(uint(aJ)%64))&aI|int64(uint64(K)>>(uint(aH)%64))))^(eD+cg)^(bu<<(uint(aH)%64)|bu&aI<<(uint(aJ)%64)|(bu&aK<<(uint(aL)%64)|bu&aM<<(uint(aN)%64))|(int64(uint64(bt)>>(uint(aN)%64))&aM|int64(uint64(bt)>>(uint(aL)%64))&aK|(int64(uint64(bt)>>(uint(aJ)%64))&aI|int64(uint64(bt)>>(uint(aH)%64)))))*bs, int64(23))
h:
	bv = V ^ 255
	bP = 56
	bQ = 65280
	bR = 40
	bS = 16711680
	bT = 24
	bU = 4278190080
	bV = 8
	P = (bv<<(uint(bP)%64) | bv&bQ<<(uint(bR)%64) | (bv&bS<<(uint(bT)%64) | bv&bU<<(uint(bV)%64)) | (int64(uint64(V)>>(uint(bV)%64))&bU | int64(uint64(V)>>(uint(bT)%64))&bS | (int64(uint64(V)>>(uint(bR)%64))&bQ | int64(uint64(V)>>(uint(bP)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bP)%64) | P&bQ<<(uint(bR)%64) | (P&bS<<(uint(bT)%64) | P&bU<<(uint(bV)%64)) | (int64(uint64(P)>>(uint(bV)%64))&bU | int64(uint64(P)>>(uint(bT)%64))&bS | (int64(uint64(P)>>(uint(bR)%64))&bQ | int64(uint64(P)>>(uint(bP)%64)))) ^ bv*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (j<<(uint(a9)%64) | j&ba<<(uint(bb)%64) | (j&bc<<(uint(bd)%64) | j&be<<(uint(bf)%64)) | (int64(uint64(j)>>(uint(bf)%64))&be | int64(uint64(j)>>(uint(bd)%64))&bc | (int64(uint64(j)>>(uint(bb)%64))&ba | int64(uint64(j)>>(uint(a9)%64))))) * (A ^ -1)
	cb = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a9)%64)|A&ba<<(uint(bb)%64)|(A&bc<<(uint(bd)%64)|A&be<<(uint(bf)%64))|(int64(uint64(A)>>(uint(bf)%64))&be|int64(uint64(A)>>(uint(bd)%64))&bc|(int64(uint64(A)>>(uint(bb)%64))&ba|int64(uint64(A)>>(uint(a9)%64)))))*j^(Q<<(uint(a9)%64)|Q&ba<<(uint(bb)%64)|(Q&bc<<(uint(bd)%64)|Q&be<<(uint(bf)%64))|(int64(uint64(Q)>>(uint(bf)%64))&be|int64(uint64(Q)>>(uint(bd)%64))&bc|(int64(uint64(Q)>>(uint(bb)%64))&ba|int64(uint64(Q)>>(uint(a9)%64))))), j))
	bj = d & cb
	eN = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	dF = eN & -9187201950435737472
	if dF != 0 {
		c4 = bj
		dH = dF
		goto Z
	}
	c3 = bj
	cc = 8
aa:
	cd = (c3 + cc) & d
	eO = *(*int64)(unsafe.Add(a, uint32(c+cd)))
	dG = eO & -9187201950435737472
	if dG == 0 {
		c3 = cd
		cc = cc + 8
		goto aa
	}
	c4 = cd
	dH = dG
Z:
	c5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dH)))>>3) + c4) & d
	dT = int32(*(*int8)(unsafe.Add(a, uint32(c+c5))))
	if dT < 0 {
		bk = c5
		goto ab
	}
	eP = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eP&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(l-bj))&d) < 8 {
		goto ac
	}
	c6 = c + bk
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = int32(uint32(cb) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+(bk+-8)&d+8))) = uint8(c7)
	f = c + (bk^-1)<<5
	if dU != 255 {
		goto ad
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(l+-8)+8))) = uint8(c8)
	eQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = eT
g:
	if l != d {
		l = l + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	da = ci
af:
	db = da
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, R)
	goto f
ac:
	c9 = int32(uint32(cb) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(l+-8)+8))) = uint8(c9)
	goto g
X:
	if 16 < uint32(h) {
		goto ag
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	eF = *(*int64)(unsafe.Add(a, uint32(C)))
	u = eE ^ eF
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	eG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = eG ^ eH
	L = (u<<(uint(aO)%64) | u&aP<<(uint(aQ)%64) | (u&aR<<(uint(aS)%64) | u&aT<<(uint(aU)%64)) | (int64(uint64(u)>>(uint(aU)%64))&aT | int64(uint64(u)>>(uint(aS)%64))&aR | (int64(uint64(u)>>(uint(aQ)%64))&aP | int64(uint64(u)>>(uint(aO)%64))))) * (v ^ -1)
	eI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(L<<(uint(aO)%64)|L&aP<<(uint(aQ)%64)|(L&aR<<(uint(aS)%64)|L&aT<<(uint(aU)%64))|(int64(uint64(L)>>(uint(aU)%64))&aT|int64(uint64(L)>>(uint(aS)%64))&aR|(int64(uint64(L)>>(uint(aQ)%64))&aP|int64(uint64(L)>>(uint(aO)%64))))^(eI+cg)^(v<<(uint(aO)%64)|v&aP<<(uint(aQ)%64)|(v&aR<<(uint(aS)%64)|v&aT<<(uint(aU)%64))|(int64(uint64(v)>>(uint(aU)%64))&aT|int64(uint64(v)>>(uint(aS)%64))&aR|(int64(uint64(v)>>(uint(aQ)%64))&aP|int64(uint64(v)>>(uint(aO)%64)))))*u, int64(23))
	goto h
Y:
	cY = C + h
	if !(3 < uint32(h)) {
		ez = int64(*(*uint8)(unsafe.Add(a, uint32(cY+-1))))
		eA = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bN = eA
		bO = ez
		goto d
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(cY+-4))))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bN = eC
	bO = eB
	goto d
ag:
	dA = *(*int64)(unsafe.Add(a, uint32(b)))
	cZ = C + h + -16
	eJ = *(*int64)(unsafe.Add(a, uint32(cZ)))
	w = dA ^ eJ
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	x = dB ^ eK
	N = (w<<(uint(aV)%64) | w&aW<<(uint(aX)%64) | (w&aY<<(uint(aZ)%64) | w&a0<<(uint(a1)%64)) | (int64(uint64(w)>>(uint(a1)%64))&a0 | int64(uint64(w)>>(uint(aZ)%64))&aY | (int64(uint64(w)>>(uint(aX)%64))&aW | int64(uint64(w)>>(uint(aV)%64))))) * (x ^ -1)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bC = C
	c0 = h
	dD = base.I64_rotl(N<<(uint(aV)%64)|N&aW<<(uint(aX)%64)|(N&aY<<(uint(aZ)%64)|N&a0<<(uint(a1)%64))|(int64(uint64(N)>>(uint(a1)%64))&a0|int64(uint64(N)>>(uint(aZ)%64))&aY|(int64(uint64(N)>>(uint(aX)%64))&aW|int64(uint64(N)>>(uint(aV)%64))))^(dC+cg)^(x<<(uint(aV)%64)|x&aW<<(uint(aX)%64)|(x&aY<<(uint(aZ)%64)|x&a0<<(uint(a1)%64))|(int64(uint64(x)>>(uint(a1)%64))&a0|int64(uint64(x)>>(uint(aZ)%64))&aY|(int64(uint64(x)>>(uint(aX)%64))&aW|int64(uint64(x)>>(uint(aV)%64)))))*w, int64(23))
ah:
	eL = *(*int64)(unsafe.Add(a, uint32(bC)))
	y = dA ^ eL
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eM = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	z = dB ^ eM
	O = (y<<(uint(a2)%64) | y&a3<<(uint(a4)%64) | (y&a5<<(uint(a6)%64) | y&a7<<(uint(a8)%64)) | (int64(uint64(y)>>(uint(a8)%64))&a7 | int64(uint64(y)>>(uint(a6)%64))&a5 | (int64(uint64(y)>>(uint(a4)%64))&a3 | int64(uint64(y)>>(uint(a2)%64))))) * (z ^ -1)
	dE = base.I64_rotl(O<<(uint(a2)%64)|O&a3<<(uint(a4)%64)|(O&a5<<(uint(a6)%64)|O&a7<<(uint(a8)%64))|(int64(uint64(O)>>(uint(a8)%64))&a7|int64(uint64(O)>>(uint(a6)%64))&a5|(int64(uint64(O)>>(uint(a4)%64))&a3|int64(uint64(O)>>(uint(a2)%64))))^(dD+dC)^(z<<(uint(a2)%64)|z&a3<<(uint(a4)%64)|(z&a5<<(uint(a6)%64)|z&a7<<(uint(a8)%64))|(int64(uint64(z)>>(uint(a8)%64))&a7|int64(uint64(z)>>(uint(a6)%64))&a5|(int64(uint64(z)>>(uint(a4)%64))&a3|int64(uint64(z)>>(uint(a2)%64)))))*y, int64(23))
	c1 = 16
	c2 = c0 + -16
	if uint32(c1) < uint32(c2) {
		bC = bC + c1
		c0 = c2
		dD = dE
		goto ah
	}
	V = dE
	goto h
ad:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(e)))
	eW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eW
	*(*int64)(unsafe.Add(a, uint32(f))) = eV
	eX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eY
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dY
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dZ
	goto W
ae:
	da = d
	goto af
}
func Fn10224(m *base.Module, l0 int32) {
	a := m.M
	var g, v, h, w, i, j, x, k, y, z, l, A, B, b, c, T int32
	var C, D, U, V, d, n, E, o, F, p, q, G, r, H, I, s int32
	var J, K, L, W, N, O, X int32
	var Y, t, Z, P, Q, e, aa, u, ab, R, S, f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if v == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			Y = *(*int64)(unsafe.Add(a, uint32(h)))
			w = v
			i = h
			j = h + 8
			t = (Y ^ -1) & -9187201950435737472
			for {
				if t != 0 {
					l = i
					A = j
					e = t
				} else {
					x = i
					k = j
					for {
						y = k + 8
						z = x + -1088
						Z = *(*int64)(unsafe.Add(a, uint32(k)))
						P = -9187201950435737472
						Q = Z & P
						if Q == P {
							x = z
							k = y
							continue
						}
						break
						break
					}
					l = z
					A = y
					e = Q ^ -9187201950435737472
				}
				B = 0
				b = l + (B-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				T = *(*int32)(unsafe.Add(a, _consts[113]))
				if B < T {
					C = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < C {
					} else {
						D = C + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = D
						if D != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
				U = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(U) < 2 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12726(m, V)
					a = m.M
				}
				Fn10226(m, b+-120)
				a = m.M
				d = b + -72
				n = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if n == 0 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if E == 0 {
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(d)))
						aa = *(*int64)(unsafe.Add(a, uint32(o)))
						F = E
						p = o
						q = o + 8
						u = (aa ^ -1) & -9187201950435737472
						for {
							if u != 0 {
								s = p
								J = q
								f = u
							} else {
								G = p
								r = q
								for {
									H = r + 8
									I = G + -1024
									ab = *(*int64)(unsafe.Add(a, uint32(r)))
									R = -9187201950435737472
									S = ab & R
									if S == R {
										G = I
										r = H
										continue
									}
									break
									break
								}
								s = I
								J = H
								f = S ^ -9187201950435737472
							}
							Fn10231(m, s-base.I32_wrap_i64(base.I64_ctz(f))<<4&1920+-120)
							a = m.M
							K = F + -1
							if K != 0 {
								F = K
								p = s
								q = J
								u = (f + -1) & f
								continue
							}
							break
							break
						}
					}
					L = n << 7
					if L+n == -137 {
					} else {
						W = *(*int32)(unsafe.Add(a, uint32(d)))
						Fn12725(m, W-L+-128)
						a = m.M
					}
				}
				N = w + -1
				if N != 0 {
					w = N
					i = l
					j = A
					t = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		O = g * 136
		if O+g == -145 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, X-O+-136)
			a = m.M
		}
	}
	return
}
func Fn10225(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, b, v, w, r int32
	var s, x int32
	var y, j, z, t, u, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			y = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (y ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -1024
						z = *(*int64)(unsafe.Add(a, uint32(h)))
						t = -9187201950435737472
						u = z & t
						if u == t {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = u ^ -9187201950435737472
				}
				b = i - base.I32_wrap_i64(base.I64_ctz(c))<<4&1920
				v = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(v) < 2 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12726(m, w)
					a = m.M
				}
				Fn10224(m, b+-120)
				a = m.M
				Fn10225(m, b+-72)
				a = m.M
				r = l + -1
				if r != 0 {
					l = r
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		s = d << 7
		if s+d == -137 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, x-s+-128)
			a = m.M
		}
	}
	return
}
func Fn10226(m *base.Module, l0 int32) {
	a := m.M
	var l, H, n, I, o, p, J, q, K, L, r, N, O, b, d, as int32
	var P, Q, e, at, au, s, R, t, S, u, v, T, w, U, V, x int32
	var W, X, c, f, av, Y, Z, aw, ax, aa, ab, ay, g, y, ac, z int32
	var ad, A, B, ae, C, af, ag, D, ah, h, az, aA, ai, aj, aB, ak int32
	var al, aC int32
	var aD, E, aE, am, an, i, aF, F, aG, ao, ap, j, aH, G, aI, aq int64
	var ar, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if H == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)))
			aD = *(*int64)(unsafe.Add(a, uint32(n)))
			I = H
			o = n
			p = n + 8
			E = (aD ^ -1) & -9187201950435737472
			for {
				if E != 0 {
					r = o
					N = p
					i = E
				} else {
					J = o
					q = p
					for {
						K = q + 8
						L = J + -1088
						aE = *(*int64)(unsafe.Add(a, uint32(q)))
						am = -9187201950435737472
						an = aE & am
						if an == am {
							J = L
							q = K
							continue
						}
						break
						break
					}
					r = L
					N = K
					i = an ^ -9187201950435737472
				}
				O = 0
				b = r + (O-int32(uint32(base.I32_wrap_i64(base.I64_ctz(i)))>>3))*136
				d = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				as = *(*int32)(unsafe.Add(a, _consts[113]))
				if O < as {
					P = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < P {
					} else {
						Q = P + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = Q
						if Q != 0 {
						} else {
							Fn2144(m, d)
							a = m.M
						}
					}
				} else {
					Fn8601(m, d)
					a = m.M
				}
				e = b + -120
				at = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(at) < 2 {
				} else {
					au = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12726(m, au)
					a = m.M
				}
				s = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if s == 0 {
				} else {
					R = *(*int32)(unsafe.Add(a, uint32(e)+12))
					if R == 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(e)))
						aF = *(*int64)(unsafe.Add(a, uint32(t)))
						S = R
						u = t
						v = t + 8
						F = (aF ^ -1) & -9187201950435737472
						for {
							if F != 0 {
								x = u
								W = v
								j = F
							} else {
								T = u
								w = v
								for {
									U = w + 8
									V = T + -1088
									aG = *(*int64)(unsafe.Add(a, uint32(w)))
									ao = -9187201950435737472
									ap = aG & ao
									if ap == ao {
										T = V
										w = U
										continue
									}
									break
									break
								}
								x = V
								W = U
								j = ap ^ -9187201950435737472
							}
							X = 0
							c = x + (X-int32(uint32(base.I32_wrap_i64(base.I64_ctz(j)))>>3))*136
							f = *(*int32)(unsafe.Add(a, uint32(c+-136)))
							av = *(*int32)(unsafe.Add(a, _consts[113]))
							if X < av {
								Y = *(*int32)(unsafe.Add(a, uint32(f)))
								if 1073741823 < Y {
								} else {
									Z = Y + -1
									*(*int32)(unsafe.Add(a, uint32(f))) = Z
									if Z != 0 {
									} else {
										Fn2144(m, f)
										a = m.M
									}
								}
							} else {
								Fn8601(m, f)
								a = m.M
							}
							aw = *(*int32)(unsafe.Add(a, uint32(c+-8)))
							if uint32(aw) < 2 {
							} else {
								ax = *(*int32)(unsafe.Add(a, uint32(c+-16)))
								Fn12725(m, ax)
								a = m.M
							}
							Fn10226(m, c+-120)
							a = m.M
							Fn10227(m, c+-72)
							a = m.M
							aa = S + -1
							if aa != 0 {
								S = aa
								u = x
								v = W
								F = (j + -1) & j
								continue
							}
							break
							break
						}
					}
					ab = s * 136
					if ab+s == -145 {
					} else {
						ay = *(*int32)(unsafe.Add(a, uint32(e)))
						Fn12725(m, ay-ab+-136)
						a = m.M
					}
				}
				g = b + -72
				y = *(*int32)(unsafe.Add(a, uint32(g)+4))
				if y == 0 {
				} else {
					ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
					if ac == 0 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(g)))
						aH = *(*int64)(unsafe.Add(a, uint32(z)))
						ad = ac
						A = z
						B = z + 8
						G = (aH ^ -1) & -9187201950435737472
						for {
							if G != 0 {
								D = A
								ah = B
								k = G
							} else {
								ae = A
								C = B
								for {
									af = C + 8
									ag = ae + -1024
									aI = *(*int64)(unsafe.Add(a, uint32(C)))
									aq = -9187201950435737472
									ar = aI & aq
									if ar == aq {
										ae = ag
										C = af
										continue
									}
									break
									break
								}
								D = ag
								ah = af
								k = ar ^ -9187201950435737472
							}
							h = D - base.I32_wrap_i64(base.I64_ctz(k))<<4&1920
							az = *(*int32)(unsafe.Add(a, uint32(h+-8)))
							if uint32(az) < 2 {
							} else {
								aA = *(*int32)(unsafe.Add(a, uint32(h+-16)))
								Fn12725(m, aA)
								a = m.M
							}
							Fn10232(m, h+-120)
							a = m.M
							Fn10233(m, h+-72)
							a = m.M
							ai = ad + -1
							if ai != 0 {
								ad = ai
								A = D
								B = ah
								G = (k + -1) & k
								continue
							}
							break
							break
						}
					}
					aj = y << 7
					if aj+y == -137 {
					} else {
						aB = *(*int32)(unsafe.Add(a, uint32(g)))
						Fn12725(m, aB-aj+-128)
						a = m.M
					}
				}
				ak = I + -1
				if ak != 0 {
					I = ak
					o = r
					p = N
					E = (i + -1) & i
					continue
				}
				break
				break
			}
		}
		al = l * 136
		if al+l == -145 {
		} else {
			aC = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, aC-al+-136)
			a = m.M
		}
	}
	return
}
func Fn10227(m *base.Module, l0 int32) {
	a := m.M
	var h, D, i, E, j, k, F, l, G, H, n, I, b, c, ai, aj int32
	var o, J, p, K, q, r, L, s, N, O, t, P, Q, R, ak, d int32
	var u, S, v, T, w, x, U, y, V, W, z, X, Y, Z, al, aa int32
	var ab, am int32
	var an, A, ao, ac, ad, e, ap, B, aq, ae, af, f, ar, C, as, ag int64
	var ah, g int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if D == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			an = *(*int64)(unsafe.Add(a, uint32(i)))
			E = D
			j = i
			k = i + 8
			A = (an ^ -1) & -9187201950435737472
			for {
				if A != 0 {
					n = j
					I = k
					e = A
				} else {
					F = j
					l = k
					for {
						G = l + 8
						H = F + -1024
						ao = *(*int64)(unsafe.Add(a, uint32(l)))
						ac = -9187201950435737472
						ad = ao & ac
						if ad == ac {
							F = H
							l = G
							continue
						}
						break
						break
					}
					n = H
					I = G
					e = ad ^ -9187201950435737472
				}
				b = n - base.I32_wrap_i64(base.I64_ctz(e))<<4&1920
				c = b + -120
				ai = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(ai) < 2 {
				} else {
					aj = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12726(m, aj)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if J == 0 {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(c)))
						ap = *(*int64)(unsafe.Add(a, uint32(p)))
						K = J
						q = p
						r = p + 8
						B = (ap ^ -1) & -9187201950435737472
						for {
							if B != 0 {
								t = q
								P = r
								f = B
							} else {
								L = q
								s = r
								for {
									N = s + 8
									O = L + -1088
									aq = *(*int64)(unsafe.Add(a, uint32(s)))
									ae = -9187201950435737472
									af = aq & ae
									if af == ae {
										L = O
										s = N
										continue
									}
									break
									break
								}
								t = O
								P = N
								f = af ^ -9187201950435737472
							}
							Fn10228(m, t+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*136+-136)
							a = m.M
							Q = K + -1
							if Q != 0 {
								K = Q
								q = t
								r = P
								B = (f + -1) & f
								continue
							}
							break
							break
						}
					}
					R = o * 136
					if R+o == -145 {
					} else {
						ak = *(*int32)(unsafe.Add(a, uint32(c)))
						Fn12725(m, ak-R+-136)
						a = m.M
					}
				}
				d = b + -72
				u = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if u == 0 {
				} else {
					S = *(*int32)(unsafe.Add(a, uint32(d)+12))
					if S == 0 {
					} else {
						v = *(*int32)(unsafe.Add(a, uint32(d)))
						ar = *(*int64)(unsafe.Add(a, uint32(v)))
						T = S
						w = v
						x = v + 8
						C = (ar ^ -1) & -9187201950435737472
						for {
							if C != 0 {
								z = w
								X = x
								g = C
							} else {
								U = w
								y = x
								for {
									V = y + 8
									W = U + -1024
									as = *(*int64)(unsafe.Add(a, uint32(y)))
									ag = -9187201950435737472
									ah = as & ag
									if ah == ag {
										U = W
										y = V
										continue
									}
									break
									break
								}
								z = W
								X = V
								g = ah ^ -9187201950435737472
							}
							Fn10237(m, z-base.I32_wrap_i64(base.I64_ctz(g))<<4&1920+-128)
							a = m.M
							Y = T + -1
							if Y != 0 {
								T = Y
								w = z
								x = X
								C = (g + -1) & g
								continue
							}
							break
							break
						}
					}
					Z = u << 7
					if Z+u == -137 {
					} else {
						al = *(*int32)(unsafe.Add(a, uint32(d)))
						Fn12725(m, al-Z+-128)
						a = m.M
					}
				}
				aa = E + -1
				if aa != 0 {
					E = aa
					j = n
					k = I
					A = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		ab = h << 7
		if ab+h == -137 {
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, am-ab+-128)
			a = m.M
		}
	}
	return
}
func Fn10228(m *base.Module, l0 int32) {
	a := m.M
	var z, b, A, n, o, B, C, c, f, p, g, q, h, i, r, j int32
	var s, t, k, u, d, D, E, v, w, F int32
	var G, l, H, x, y, e int64
	z = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if z < A {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	} else {
		Fn8601(m, b)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(B) < 2 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		Fn12726(m, C)
		a = m.M
	}
	Fn10226(m, l0+16)
	a = m.M
	c = l0 + 64
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if p == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			G = *(*int64)(unsafe.Add(a, uint32(g)))
			q = p
			h = g
			i = g + 8
			l = (G ^ -1) & -9187201950435737472
			for {
				if l != 0 {
					k = h
					u = i
					e = l
				} else {
					r = h
					j = i
					for {
						s = j + 8
						t = r + -1024
						H = *(*int64)(unsafe.Add(a, uint32(j)))
						x = -9187201950435737472
						y = H & x
						if y == x {
							r = t
							j = s
							continue
						}
						break
						break
					}
					k = t
					u = s
					e = y ^ -9187201950435737472
				}
				d = k - base.I32_wrap_i64(base.I64_ctz(e))<<4&1920
				D = *(*int32)(unsafe.Add(a, uint32(d+-8)))
				if uint32(D) < 2 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(d+-16)))
					Fn12725(m, E)
					a = m.M
				}
				Fn10232(m, d+-120)
				a = m.M
				Fn10233(m, d+-72)
				a = m.M
				v = q + -1
				if v != 0 {
					q = v
					h = k
					i = u
					l = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		w = f << 7
		if w+f == -137 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(c)))
			Fn12725(m, F-w+-128)
			a = m.M
		}
	}
	return
}
func Fn10229(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, g, h, o, i, p, q, j, r, s, b, c, z int32
	var t, u, A, B, v, w, C int32
	var D, k, E, x, y, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			D = *(*int64)(unsafe.Add(a, uint32(f)))
			n = l
			g = f
			h = f + 8
			k = (D ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					j = g
					r = h
					d = k
				} else {
					o = g
					i = h
					for {
						p = i + 8
						q = o + -1088
						E = *(*int64)(unsafe.Add(a, uint32(i)))
						x = -9187201950435737472
						y = E & x
						if y == x {
							o = q
							i = p
							continue
						}
						break
						break
					}
					j = q
					r = p
					d = y ^ -9187201950435737472
				}
				s = 0
				b = j + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				z = *(*int32)(unsafe.Add(a, _consts[113]))
				if s < z {
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
				A = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(A) < 2 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12725(m, B)
					a = m.M
				}
				Fn10226(m, b+-120)
				a = m.M
				Fn10227(m, b+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					g = j
					h = r
					k = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		w = e * 136
		if w+e == -145 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, C-w+-136)
			a = m.M
		}
	}
	return
}
func Fn10230(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, g, h, o, i, p, q, j, r, s, b, c, z int32
	var t, u, A, B, v, w, C int32
	var D, k, E, x, y, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			D = *(*int64)(unsafe.Add(a, uint32(f)))
			n = l
			g = f
			h = f + 8
			k = (D ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					j = g
					r = h
					d = k
				} else {
					o = g
					i = h
					for {
						p = i + 8
						q = o + -1088
						E = *(*int64)(unsafe.Add(a, uint32(i)))
						x = -9187201950435737472
						y = E & x
						if y == x {
							o = q
							i = p
							continue
						}
						break
						break
					}
					j = q
					r = p
					d = y ^ -9187201950435737472
				}
				s = 0
				b = j + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				z = *(*int32)(unsafe.Add(a, _consts[113]))
				if s < z {
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
				A = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(A) < 2 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12725(m, B)
					a = m.M
				}
				Fn10226(m, b+-120)
				a = m.M
				Fn10227(m, b+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					g = j
					h = r
					k = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		w = e * 136
		if w+e == -145 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, C-w+-136)
			a = m.M
		}
	}
	return
}
func Fn10231(m *base.Module, l0 int32) {
	a := m.M
	var O, P, e, t, f, u, g, h, v, i, w, x, j, y, z, A int32
	var Q, b, k, B, l, C, n, o, D, p, E, F, q, G, H, I int32
	var R int32
	var S, r, T, J, K, c, U, s, V, L, N, d int64
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(O) < 2 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		Fn12726(m, P)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if t == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			S = *(*int64)(unsafe.Add(a, uint32(f)))
			u = t
			g = f
			h = f + 8
			r = (S ^ -1) & -9187201950435737472
			for {
				if r != 0 {
					j = g
					y = h
					c = r
				} else {
					v = g
					i = h
					for {
						w = i + 8
						x = v + -1088
						T = *(*int64)(unsafe.Add(a, uint32(i)))
						J = -9187201950435737472
						K = T & J
						if K == J {
							v = x
							i = w
							continue
						}
						break
						break
					}
					j = x
					y = w
					c = K ^ -9187201950435737472
				}
				Fn10228(m, j+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*136+-136)
				a = m.M
				z = u + -1
				if z != 0 {
					u = z
					g = j
					h = y
					r = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		A = e * 136
		if A+e == -145 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, Q-A+-136)
			a = m.M
		}
	}
	b = l0 + 48
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if B == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			U = *(*int64)(unsafe.Add(a, uint32(l)))
			C = B
			n = l
			o = l + 8
			s = (U ^ -1) & -9187201950435737472
			for {
				if s != 0 {
					q = n
					G = o
					d = s
				} else {
					D = n
					p = o
					for {
						E = p + 8
						F = D + -1024
						V = *(*int64)(unsafe.Add(a, uint32(p)))
						L = -9187201950435737472
						N = V & L
						if N == L {
							D = F
							p = E
							continue
						}
						break
						break
					}
					q = F
					G = E
					d = N ^ -9187201950435737472
				}
				Fn10237(m, q-base.I32_wrap_i64(base.I64_ctz(d))<<4&1920+-128)
				a = m.M
				H = C + -1
				if H != 0 {
					C = H
					n = q
					o = G
					s = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		I = k << 7
		if I+k == -137 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(b)))
			Fn12725(m, R-I+-128)
			a = m.M
		}
	}
	return
}
func Fn10232(m *base.Module, l0 int32) {
	a := m.M
	var d, n, e, o, f, g, p, h, q, r, i, s, t, j, k, b int32
	var A, u, v, B, C, w, x, D int32
	var E, l, F, y, z, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if n == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = *(*int64)(unsafe.Add(a, uint32(e)))
			o = n
			f = e
			g = e + 8
			l = (E ^ -1) & -9187201950435737472
			for {
				if l != 0 {
					i = f
					s = g
					c = l
				} else {
					p = f
					h = g
					for {
						q = h + 8
						r = p + -1088
						F = *(*int64)(unsafe.Add(a, uint32(h)))
						y = -9187201950435737472
						z = F & y
						if z == y {
							p = r
							h = q
							continue
						}
						break
						break
					}
					i = r
					s = q
					c = z ^ -9187201950435737472
				}
				t = 0
				j = i + (t-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*136
				k = j + -136
				b = *(*int32)(unsafe.Add(a, uint32(k)))
				A = *(*int32)(unsafe.Add(a, _consts[113]))
				if t < A {
					u = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < u {
					} else {
						v = u + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = v
						if v != 0 {
						} else {
							Fn2144(m, b)
							a = m.M
						}
					}
				} else {
					Fn8601(m, b)
					a = m.M
				}
				B = *(*int32)(unsafe.Add(a, uint32(k)+128))
				if uint32(B) < 2 {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(k)+120))
					Fn12725(m, C)
					a = m.M
				}
				Fn10229(m, j+-120)
				a = m.M
				Fn10227(m, j+-72)
				a = m.M
				w = o + -1
				if w != 0 {
					o = w
					f = i
					g = s
					l = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		x = d * 136
		if x+d == -145 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, D-x+-136)
			a = m.M
		}
	}
	return
}
func Fn10233(m *base.Module, l0 int32) {
	a := m.M
	var c, k, d, l, e, f, n, g, o, p, h, q, i, r, w, x int32
	var s, t, y int32
	var z, j, A, u, v, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			z = *(*int64)(unsafe.Add(a, uint32(d)))
			l = k
			e = d
			f = d + 8
			j = (z ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					h = e
					q = f
					b = j
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -1024
						A = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = A & u
						if v == u {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					b = v ^ -9187201950435737472
				}
				i = h - base.I32_wrap_i64(base.I64_ctz(b))<<4&1920
				r = i + -128
				w = *(*int32)(unsafe.Add(a, uint32(r)+120))
				if uint32(w) < 2 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(r)+112))
					Fn12725(m, x)
					a = m.M
				}
				Fn10232(m, i+-120)
				a = m.M
				Fn10225(m, i+-72)
				a = m.M
				s = l + -1
				if s != 0 {
					l = s
					e = h
					f = q
					j = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		t = c << 7
		if t+c == -137 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, y-t+-128)
			a = m.M
		}
	}
	return
}
func Fn10234(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, g, h, o, i, p, q, j, r, s, b, c, z int32
	var t, u, A, B, v, w, C int32
	var D, k, E, x, y, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			D = *(*int64)(unsafe.Add(a, uint32(f)))
			n = l
			g = f
			h = f + 8
			k = (D ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					j = g
					r = h
					d = k
				} else {
					o = g
					i = h
					for {
						p = i + 8
						q = o + -1088
						E = *(*int64)(unsafe.Add(a, uint32(i)))
						x = -9187201950435737472
						y = E & x
						if y == x {
							o = q
							i = p
							continue
						}
						break
						break
					}
					j = q
					r = p
					d = y ^ -9187201950435737472
				}
				s = 0
				b = j + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				z = *(*int32)(unsafe.Add(a, _consts[113]))
				if s < z {
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
				A = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(A) < 2 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12725(m, B)
					a = m.M
				}
				Fn10230(m, b+-120)
				a = m.M
				Fn10235(m, b+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					g = j
					h = r
					k = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		w = e * 136
		if w+e == -145 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, C-w+-136)
			a = m.M
		}
	}
	return
}
func Fn10235(m *base.Module, l0 int32) {
	a := m.M
	var c, k, d, l, e, f, n, g, o, p, h, q, r, i, w, x int32
	var s, t, y int32
	var z, j, A, u, v, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			z = *(*int64)(unsafe.Add(a, uint32(d)))
			l = k
			e = d
			f = d + 8
			j = (z ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					h = e
					q = f
					b = j
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -1024
						A = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = A & u
						if v == u {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					b = v ^ -9187201950435737472
				}
				r = h - base.I32_wrap_i64(base.I64_ctz(b))<<4&1920
				i = r + -120
				w = *(*int32)(unsafe.Add(a, uint32(i)+112))
				if uint32(w) < 2 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(i)+104))
					Fn12725(m, x)
					a = m.M
				}
				Fn10232(m, i)
				a = m.M
				Fn10233(m, r+-72)
				a = m.M
				s = l + -1
				if s != 0 {
					l = s
					e = h
					f = q
					j = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		t = c << 7
		if t+c == -137 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, y-t+-128)
			a = m.M
		}
	}
	return
}
func Fn10236(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, b, v, w, r int32
	var s, x int32
	var y, j, z, t, u, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			y = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (y ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -1024
						z = *(*int64)(unsafe.Add(a, uint32(h)))
						t = -9187201950435737472
						u = z & t
						if u == t {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = u ^ -9187201950435737472
				}
				b = i - base.I32_wrap_i64(base.I64_ctz(c))<<4&1920
				v = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(v) < 2 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					Fn12725(m, w)
					a = m.M
				}
				Fn10234(m, b+-120)
				a = m.M
				Fn10236(m, b+-72)
				a = m.M
				r = l + -1
				if r != 0 {
					l = r
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		s = d << 7
		if s+d == -137 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, x-s+-128)
			a = m.M
		}
	}
	return
}
func Fn10237(m *base.Module, l0 int32) {
	a := m.M
	var Q, R, b, g, v, h, w, i, j, x, k, y, z, l, A, B int32
	var C, S, c, n, D, o, E, p, q, F, r, G, H, s, I, d int32
	var T, U, J, K, V int32
	var W, t, X, L, N, e, Y, u, Z, O, P, f int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(Q) < 2 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Fn12726(m, R)
		a = m.M
	}
	b = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if v == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			W = *(*int64)(unsafe.Add(a, uint32(h)))
			w = v
			i = h
			j = h + 8
			t = (W ^ -1) & -9187201950435737472
			for {
				if t != 0 {
					l = i
					A = j
					e = t
				} else {
					x = i
					k = j
					for {
						y = k + 8
						z = x + -1088
						X = *(*int64)(unsafe.Add(a, uint32(k)))
						L = -9187201950435737472
						N = X & L
						if N == L {
							x = z
							k = y
							continue
						}
						break
						break
					}
					l = z
					A = y
					e = N ^ -9187201950435737472
				}
				Fn10228(m, l+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3))*136+-136)
				a = m.M
				B = w + -1
				if B != 0 {
					w = B
					i = l
					j = A
					t = (e + -1) & e
					continue
				}
				break
				break
			}
		}
		C = g * 136
		if C+g == -145 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(b)))
			Fn12725(m, S-C+-136)
			a = m.M
		}
	}
	c = l0 + 56
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if D == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			Y = *(*int64)(unsafe.Add(a, uint32(o)))
			E = D
			p = o
			q = o + 8
			u = (Y ^ -1) & -9187201950435737472
			for {
				if u != 0 {
					s = p
					I = q
					f = u
				} else {
					F = p
					r = q
					for {
						G = r + 8
						H = F + -1024
						Z = *(*int64)(unsafe.Add(a, uint32(r)))
						O = -9187201950435737472
						P = Z & O
						if P == O {
							F = H
							r = G
							continue
						}
						break
						break
					}
					s = H
					I = G
					f = P ^ -9187201950435737472
				}
				d = s - base.I32_wrap_i64(base.I64_ctz(f))<<4&1920
				T = *(*int32)(unsafe.Add(a, uint32(d+-8)))
				if uint32(T) < 2 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(d+-16)))
					Fn12725(m, U)
					a = m.M
				}
				Fn10234(m, d+-120)
				a = m.M
				Fn10236(m, d+-72)
				a = m.M
				J = E + -1
				if J != 0 {
					E = J
					p = s
					q = I
					u = (f + -1) & f
					continue
				}
				break
				break
			}
		}
		K = n << 7
		if K+n == -137 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(c)))
			Fn12725(m, V-K+-128)
			a = m.M
		}
	}
	return
}
func Fn10530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, ar, U, bj, bk, bl, t, V, bm, as, bn, W, E, at int32
	var au, X, av, bo, p, aw, bp, ax, Y, ay, az, aA, bq, br, bs, F int32
	var G, bt, bu, aB, H, bv, bw, bx, by, y, aC, aD, bz, bA, bB, bC int32
	var I, aE, bD, aF, d, bE, z, J, aG, K, bF, aH, aI, aJ, q, A int32
	var aK, bG, bH, bI, bJ, aL, bK, B, aM, bL, aN, aO, aP, aQ, bM, C int32
	var Z, bN, u, bO, L, aa, ab, aR, aS, bP, bQ, N, bR, O, P, ac int32
	var aT, v, aU, bS, ad, ae, af, ag, aV, ah, aW, aX, aY, aZ, bT, bU int32
	var bV, a0, a1, w, bW, Q, ai, aj, c, a2, a3, bX, bY, R, bZ, S int32
	var T, ak, a4, x, a5, b0, al, am, an, ao, a6, ap, a7, a8 int32
	var b1, a9, n, e, f, g, h, i, j, k, r, l, o, s, ba, aq int64
	var bb, D, b2, bc, bd, be, bf, bg, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs int64
	var ct, cu float64
	bh = m.G0
	b = bh - 192
	m.G0 = b
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ar == 2 {
		goto s
	}
	U = ar
t:
	if U&1 == 0 {
		goto u
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if bj&255 == 0 {
		goto v
	}
u:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((bk+-1)&255) {
		goto w
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bl)
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	V = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if V == 0 {
		goto d
	}
	Fn10581(m, b+112, l2, U&1)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != -1 {
		goto x
	}
	Fn10596(m, b+32, b+120)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as != -1 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if bn == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	n = b1 ^ a9
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	r = (n<<(uint(e)%64) | n&f<<(uint(g)%64) | (n&h<<(uint(i)%64) | n&j<<(uint(k)%64)) | (int64(uint64(n)>>(uint(k)%64))&j | int64(uint64(n)>>(uint(i)%64))&h | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))))) * -6364136223846793006
	l = r<<(uint(e)%64) | r&f<<(uint(g)%64) | (r&h<<(uint(i)%64) | r&j<<(uint(k)%64)) | (int64(uint64(r)>>(uint(k)%64))&j | int64(uint64(r)>>(uint(i)%64))&h | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64)))) ^ n*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(t)+32))
	s = (l<<(uint(e)%64) | l&f<<(uint(g)%64) | (l&h<<(uint(i)%64) | l&j<<(uint(k)%64)) | (int64(uint64(l)>>(uint(k)%64))&j | int64(uint64(l)>>(uint(i)%64))&h | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))))) * (o ^ -1)
	ba = base.I64_rotl(s<<(uint(e)%64)|s&f<<(uint(g)%64)|(s&h<<(uint(i)%64)|s&j<<(uint(k)%64))|(int64(uint64(s)>>(uint(k)%64))&j|int64(uint64(s)>>(uint(i)%64))&h|(int64(uint64(s)>>(uint(g)%64))&f|int64(uint64(s)>>(uint(e)%64))))^l*(o<<(uint(e)%64)|o&f<<(uint(g)%64)|(o&h<<(uint(i)%64)|o&j<<(uint(k)%64))|(int64(uint64(o)>>(uint(k)%64))&j|int64(uint64(o)>>(uint(i)%64))&h|(int64(uint64(o)>>(uint(g)%64))&f|int64(uint64(o)>>(uint(e)%64))))), l)
	E = W & base.I32_wrap_i64(ba)
	at = 0
z:
	aq = *(*int64)(unsafe.Add(a, uint32(V+E)))
	bb = aq ^ int64(uint64(ba)>>25)&127*72340172838076673
	D = (bb ^ -1) & (bb + -72340172838076673) & -9187201950435737472
A:
	if D == 0 {
		goto B
	}
	au = V - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(D)))>>3)+E)&W<<4
	b2 = *(*int64)(unsafe.Add(a, uint32(au+-16)))
	if a9 != b2 {
		D = (D + -1) & D
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(au+-8)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if uint32(X) < uint32(av) {
		goto C
	}
	bo = m.G0
	p = bo - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	bc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bc | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bc | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19575940)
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
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 0 {
		goto F
	}
	ai = 1
e:
	aj = Fn12723(m, 72)
	a = m.M
	if aj == 0 {
		goto D
	}
	c = b + 32
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 < 0 {
		goto G
	}
	a3 = 3
H:
	switch a3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	a8 = b + 112
	Fn10560(m, a8, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483564
	base.MemoryCopy(m, aj, a8, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
s:
	U = bi
	goto t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ
	if aJ != 0 {
		goto g
	}
	Fn2144(m, F)
	a = m.M
g:
	if G != 0 {
		goto P
	}
	q = b + 40
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if bG == 3 {
		goto R
	}
	bH = Fn8991(m, q)
	a = m.M
	aL = bH
S:
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
T:
	bL = Fn4118(m, B, A)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto h
	}
	Fn2144(m, B)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	if bL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cj = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cq
	bM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bM
	goto a
V:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ch
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto a
d:
	Fn10563(m, b+112, l2)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 1 {
		goto W
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bg
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bf
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = be
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bd
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b6
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = br
	goto a
x:
	Fn9637(m, b+112)
	a = m.M
	goto d
C:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+116))
	ax = bp + X<<2
	Y = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= ay {
		aA = Y
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	if az == 0 {
		goto d
	}
	aA = az
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	goto a
B:
	if aq&(aq<<1)&-9187201950435737472 != 0 {
		goto d
	}
	aw = at + 8
	E = (E + aw) & W
	at = aw
	goto z
W:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = Fn862(m, bs, F)
	a = m.M
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
		aH = 0
		goto f
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = bu + 88
	H = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt
	if H == 0 {
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = *(*int32)(unsafe.Add(a, _consts[112]))
	if bw == 2 {
		goto Z
	}
	bx = 0
	by = m.G0
	y = by - 16
	m.G0 = y
	aC = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = bx
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 191
	bz = *(*int32)(unsafe.Add(a, _consts[112]))
	if bz != 2 {
		goto aa
	}
	Fn4273(m, aD)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = aC
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if bB == bA {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = y + 16
Z:
	bC = *(*int32)(unsafe.Add(a, _consts[115]))
	if bv == bC {
		goto V
	}
	I = b + 80
	aE = 0
	bD = m.G0
	aF = 48
	d = bD - aF
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aE)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bE)
	Fn11411(m, d+36, d+47)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = ca
	m.G0 = d + aF
ab:
	K = b + 80
	cb = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	aH = 1
	goto f
Y:
	z = b + 80
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn11406(m, y+4)
	a = m.M
	goto j
ac:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	goto ab
U:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto ad
	}
	aa = 1
k:
	ab = Fn12723(m, 72)
	a = m.M
	if ab == 0 {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR < 0 {
		goto af
	}
	aS = 3
ag:
	switch aS {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
c:
	aX = b + 112
	Fn10560(m, aX, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483613
	base.MemoryCopy(m, ab, aX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if bN == aY {
		goto a
	}
	if Z == 0 {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ == 0 {
		goto ap
	}
	m.T0[aZ].(func(*base.Module, int32))(m, Z)
	a = m.M
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bT == 0 {
		goto a
	}
	Fn12726(m, Z)
	a = m.M
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
l:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bI != 1 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bJ != 0 {
		goto l
	}
	aL = b + 64
	goto S
ae:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8571(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn12723(m, u)
	a = m.M
	if L == 0 {
		goto aq
	}
	if u == 0 {
		aa = L
		goto k
	}
	base.MemoryCopy(m, L, bO, u)
	aa = L
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	goto c
m:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8633(m, 4, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
	if aW < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	goto c
am:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
	if 0 <= aV {
		goto ar
	}
	goto m
al:
	aT = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bS != aT {
		goto au
	}
	ae = aU
	af = aT
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	ct = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ct
	goto c
aj:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 0 {
		goto av
	}
	ac = 4
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bP)
	goto c
af:
	aS = aR ^ -2147483648
	goto ag
av:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = N << 2
	P = Fn12722(m, O)
	a = m.M
	if P == 0 {
		goto at
	}
	if O == 0 {
		ac = P
		goto o
	}
	base.MemoryCopy(m, P, bR, O)
	ac = P
	goto o
au:
	if v == 0 {
		ae = 1
		af = 0
		goto n
	}
	ad = Fn12722(m, v)
	a = m.M
	if ad == 0 {
		goto as
	}
	if v == 0 {
		goto aw
	}
	base.MemoryCopy(m, ad, aU, v)
aw:
	ae = ad
	af = v
	goto n
ao:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[113]))
	if !(bU < bV) {
		Fn8601(m, C)
		a = m.M
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
F:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = Fn12723(m, w)
	a = m.M
	if Q == 0 {
		goto E
	}
	if w == 0 {
		ai = Q
		goto e
	}
	base.MemoryCopy(m, Q, bW, w)
	ai = Q
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	goto b
p:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8633(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8633(m, 4, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
	if a7 < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	goto b
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6 + 1
	if 0 <= a6 {
		goto ax
	}
	goto p
M:
	a4 = -1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b0 != a4 {
		goto aA
	}
	am = a5
	an = a4
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	cu = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cu
	goto b
K:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto aB
	}
	ak = 4
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cs
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bX)
	goto b
G:
	a3 = a2 ^ -2147483648
	goto H
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = R << 2
	T = Fn12722(m, S)
	a = m.M
	if T == 0 {
		goto az
	}
	if S == 0 {
		ak = T
		goto r
	}
	base.MemoryCopy(m, T, bZ, S)
	ak = T
	goto r
aA:
	if x == 0 {
		am = 1
		an = 0
		goto q
	}
	al = Fn12722(m, x)
	a = m.M
	if al == 0 {
		goto ay
	}
	if x == 0 {
		goto aC
	}
	base.MemoryCopy(m, al, a5, x)
aC:
	am = al
	an = x
	goto q
}
func Fn10553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bP, b, bQ, K, aB, bR, aC, L, bS, aD, aE, N, bT, bU, bV, bW int32
	var O, aF, aG, bX, bY, t, bZ, u, v, P, aH, j, aI, b0, Q, R int32
	var S, T, aJ, U, aK, aL, c, aM, aN, b1, b2, w, b3, x, y, V int32
	var aO, k, aP, b4, W, X, Y, Z, aQ, aa, aR, aS, b5, aT, ab, ac int32
	var aU, aV, b6, b7, z, b8, A, B, ad, aW, l, aX, b9, ae, af, ag int32
	var ah, aY, ai, aZ, a0, ca, a1, a2, a3, a4, a5, a6, a7, a8, cb, a9 int32
	var cc, cd, ce, cf, C, r, aj, cg, ch, ci, cj, ba, ck, cl, cm, bb int32
	var cn, co, cp, cq, n, cr, D, ak, al, d, bc, bd, cs, ct, E, cu int32
	var F, G, am, be, o, bf, cv, an, ao, ap, aq, bg, ar, bh, bi, bj int32
	var as, e, bk, bl, cw, cx, H, cy, I, J, at, bm, p, bn, cz, au int32
	var av, aw, ax, bo, ay, bp, bq, cA, az, br, bs, cB, cC, bt, cD, h int32
	var cE, cF, cG, q, i, cH, g, aA, cI, bu, bv, bw, bx, cJ, cK, cL int32
	var by, cM, cN, f, s, bz, cO, cP, cQ, bA, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var bB, bC, bD, bE, bF, bG, bH, c9, da, db, dc, dd, de, df, bI, bJ int64
	var bK, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, bL, bM, bN, bO, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH float64
	_ = ca
	bP = m.G0
	b = bP - 352
	m.G0 = b
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bQ == -2147483643 {
		goto D
	}
	K = Fn12723(m, 72)
	a = m.M
	if K != 0 {
		goto E
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 352
	return
F:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bO
	dz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bN
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bM
	dB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bL
	dC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dC
	cS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cS
	goto a
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cR = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cR
	goto a
J:
	q = b + 264
	i = b + 96
	cH = m.G0
	g = cH - 48
	m.G0 = g
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+80))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if cJ == 3 {
		by = 20514352
		goto K
	}
	Fn8547(m, g+8)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cK != 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = cL
K:
	cM = *(*int32)(unsafe.Add(a, uint32(by)))
	Fn8599(m, g+8, 20217688, cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cN != 1 {
		goto M
	}
	dn = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	if bx == 0 {
		goto N
	}
	Fn12725(m, bw)
	a = m.M
N:
	if uint32(aA) < 2 {
		goto g
	}
	switch aA + -2 {
	default:
	case 1:
		goto O
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = Fn12723(m, 72)
	a = m.M
	if as == 0 {
		goto G
	}
	e = b + 264
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bk < 0 {
		goto Q
	}
	bl = 3
R:
	switch bl {
	default:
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
	case 6:
		goto X
	case 7:
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
b:
	bq = b + 96
	Fn10560(m, bq, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	di = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	base.MemoryCopy(m, as, bq, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	if cA != 2 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bs
	if bs != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
aa:
	n = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if n != 0 {
		goto ab
	}
	ak = 1
j:
	al = Fn12723(m, 72)
	a = m.M
	if al == 0 {
		goto H
	}
	d = b + 264
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc < 0 {
		goto ac
	}
	bd = 3
ad:
	switch bd {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	bi = b + 96
	Fn10560(m, bi, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483548
	base.MemoryCopy(m, al, bi, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if a9 == bj {
		goto a
	}
	Fn12726(m, C)
	a = m.M
	goto a
k:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cj == -1 {
		goto al
	}
	ba = l1 + 84
am:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if cm == -1 {
		goto an
	}
	bb = l1 + 96
ao:
	Fn10465(m, b+192, b, ci, ba, ck, cl, bb)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cn != -1 {
		goto P
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((co+-1)&255) {
		goto ap
	}
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cp)
ap:
	base.MemoryCopy(m, b+96, b, int32(92))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cq != 2 {
		goto J
	}
	bA = b + 100
	goto i
h:
	ch = Fn8985(m, l1+8, C, r)
	a = m.M
	if ch == 0 {
		goto aa
	}
	goto k
aq:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bH = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bH
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bG
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	cb = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	da = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	cd = Fn10464(m, b+96, aC, L, cc)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	bI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bI
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(cd)
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cf == -1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(r) < uint32(aj) {
		goto at
	}
	if r != aj {
		goto l
	}
	goto h
m:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto a
n:
	a4 = a1
	a5 = 1
	a6 = a2
	a7 = a3
	goto m
E:
	c = b + 336
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM < 0 {
		goto au
	}
	aN = 3
av:
	switch aN {
	default:
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	aS = b + 96
	Fn10560(m, aS, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	b5 = 0
	cY = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	aT = 72
	base.MemoryCopy(m, K, aS, aT)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn9637(m, b)
	a = m.M
	ac = Fn12723(m, aT)
	a = m.M
	if ac == 0 {
		goto aq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU < 0 {
		goto aD
	}
	aV = 3
aE:
	switch aV {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
e:
	a0 = b + 96
	Fn10560(m, a0, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	ca = 0
	c4 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	base.MemoryCopy(m, ac, a0, int32(72))
	a1 = ac
	a2 = ab
	a3 = b5
	goto n
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bS != 1 {
		goto aM
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aD) < uint32(L) {
		goto aN
	}
aM:
	if aB == 2 {
		goto aO
	}
	aE = aB
aP:
	Fn10609(m, b+264, aC, L, l2, aE&1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if N != 2 {
		goto as
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	a4 = bU
	a5 = bV
	a6 = bT
	a7 = bW
	goto m
aN:
	O = Fn12723(m, 72)
	a = m.M
	if O == 0 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF < 0 {
		goto aQ
	}
	aG = 3
aR:
	switch aG {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
f:
	aL = b + 96
	Fn10560(m, aL, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2147483747
	base.MemoryCopy(m, O, aL, int32(72))
	a1 = O
	a2 = 1
	a3 = 0
	goto n
aO:
	aE = bR
	goto aP
aZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	goto f
o:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8633(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	if aK < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	goto f
aX:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
	if 0 <= aJ {
		goto aZ
	}
	goto o
aW:
	aH = -1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b0 != aH {
		goto a2
	}
	R = aI
	S = aH
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	dD = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = dD
	goto f
aU:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		goto a3
	}
	P = 4
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto f
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bX)
	goto f
aQ:
	aG = aF ^ -2147483648
	goto aR
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = t << 2
	v = Fn12722(m, u)
	a = m.M
	if v == 0 {
		goto a1
	}
	if u == 0 {
		P = v
		goto q
	}
	base.MemoryCopy(m, v, bZ, u)
	P = v
	goto q
a2:
	if j == 0 {
		R = 1
		S = 0
		goto p
	}
	Q = Fn12722(m, j)
	a = m.M
	if Q == 0 {
		goto a0
	}
	if j == 0 {
		goto a4
	}
	base.MemoryCopy(m, Q, aI, j)
a4:
	R = Q
	S = j
	goto p
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	goto d
r:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8633(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
	if aR < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	goto d
aB:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ + 1
	if 0 <= aQ {
		goto a5
	}
	goto r
aA:
	aO = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b4 != aO {
		goto a8
	}
	X = aP
	Y = aO
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	dE = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = dE
	goto d
ay:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto a9
	}
	V = 4
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cX
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b1)
	goto d
au:
	aN = aM ^ -2147483648
	goto av
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = w << 2
	y = Fn12722(m, x)
	a = m.M
	if y == 0 {
		goto a7
	}
	if x == 0 {
		V = y
		goto t
	}
	base.MemoryCopy(m, y, b3, x)
	V = y
	goto t
a8:
	if k == 0 {
		X = 1
		Y = 0
		goto s
	}
	W = Fn12722(m, k)
	a = m.M
	if W == 0 {
		goto a6
	}
	if k == 0 {
		goto ba
	}
	base.MemoryCopy(m, W, aP, k)
ba:
	X = W
	Y = k
	goto s
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	goto e
u:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn8633(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
	if aZ < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	goto e
aK:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
	if 0 <= aY {
		goto bb
	}
	goto u
aJ:
	aW = -1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b9 != aW {
		goto be
	}
	af = aX
	ag = aW
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	dF = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = dF
	goto e
aH:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		goto bf
	}
	ad = 4
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(b6)
	goto e
aD:
	aV = aU ^ -2147483648
	goto aE
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = z << 2
	B = Fn12722(m, A)
	a = m.M
	if B == 0 {
		goto bd
	}
	if A == 0 {
		ad = B
		goto w
	}
	base.MemoryCopy(m, B, b8, A)
	ad = B
	goto w
be:
	if l == 0 {
		af = 1
		ag = 0
		goto v
	}
	ae = Fn12722(m, l)
	a = m.M
	if ae == 0 {
		goto bc
	}
	if l == 0 {
		goto bg
	}
	base.MemoryCopy(m, ae, aX, l)
bg:
	af = ae
	ag = l
	goto v
l:
	Fn11158(m, C, aj, 0, r, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(C+r))))
	if -65 < cg {
		goto h
	}
	goto l
al:
	ba = 0
	goto am
an:
	bb = 0
	goto ao
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	D = Fn12723(m, n)
	a = m.M
	if D == 0 {
		goto I
	}
	if n == 0 {
		ak = D
		goto j
	}
	base.MemoryCopy(m, D, cr, n)
	ak = D
	goto j
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	goto c
x:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn8633(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
	if bh < 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	goto c
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg + 1
	if 0 <= bg {
		goto bh
	}
	goto x
ai:
	be = -1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cv != be {
		goto bk
	}
	ao = bf
	ap = be
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	dG = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = dG
	goto c
ag:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E != 0 {
		goto bl
	}
	am = 4
z:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dg
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cs)
	goto c
ac:
	bd = bc ^ -2147483648
	goto ad
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = E << 2
	G = Fn12722(m, F)
	a = m.M
	if G == 0 {
		goto bj
	}
	if F == 0 {
		am = G
		goto z
	}
	base.MemoryCopy(m, G, cu, F)
	am = G
	goto z
bk:
	if o == 0 {
		ao = 1
		ap = 0
		goto y
	}
	an = Fn12722(m, o)
	a = m.M
	if an == 0 {
		goto bi
	}
	if o == 0 {
		goto bm
	}
	base.MemoryCopy(m, an, bf, o)
bm:
	ao = an
	ap = o
	goto y
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ax
	goto b
A:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8633(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	if bp < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	goto b
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
	if 0 <= bo {
		goto bn
	}
	goto A
W:
	bm = -1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cz != bm {
		goto bq
	}
	av = bn
	aw = bm
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	dH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dH
	goto b
U:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 0 {
		goto br
	}
	at = 4
C:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dh
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cw)
	goto b
Q:
	bl = bk ^ -2147483648
	goto R
br:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = H << 2
	J = Fn12722(m, I)
	a = m.M
	if J == 0 {
		goto bp
	}
	if I == 0 {
		at = J
		goto C
	}
	base.MemoryCopy(m, J, cy, I)
	at = J
	goto C
bq:
	if p == 0 {
		av = 1
		aw = 0
		goto B
	}
	au = Fn12722(m, p)
	a = m.M
	if au == 0 {
		goto bo
	}
	if p == 0 {
		goto bs
	}
	base.MemoryCopy(m, au, bn, p)
bs:
	av = au
	aw = p
	goto B
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cB != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, cC)
		a = m.M
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if uint32(bt) < 2 {
		goto a
	}
	switch bt + -2 {
	default:
	case 1:
		goto bt
	}
	cD = m.G0
	h = cD - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20103324
	cE = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cF == 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12726(m, cG)
	a = m.M
	goto a
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cQ == 1 {
		goto F
	}
	bA = b + 264 | 4
	goto i
L:
	Fn8602(m, g+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = g + 48
	goto bu
M:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bx
	dr = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ds
	s = b + 120
	dt = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dy
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = cI
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bv
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	bz = b + 181
	cO = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f)+93)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(bz)+3))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = cP
	goto g
O:
	if bv == 0 {
		goto g
	}
	Fn12725(m, bu)
	a = m.M
	goto g
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, cO, b, N, bn, au, d, bo, bp, cP, cQ, O, cR, P, Q, av int32
	var bq, u, br, cS, aw, ax, ay, az, bs, aA, bt, bu, cT, bv, aB, cU int32
	var cV, bw, cW, cX, cY, k, cZ, c0, c1, A, bx, by, c2, c3, c4, c5 int32
	var i, c6, c7, bz, R, c8, c9, da, db, B, bA, bB, dc, dd, de, df int32
	var S, bC, dg, bD, h, dh, C, T, bE, j, bF, di, l, dj, n, dk int32
	var bG, dl, dm, dn, bH, bI, do, dp, aC, dq, aD, bJ, F, bK, bL, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, bM, dA, o, bN, aE, dB, bO, aF int32
	var aG, dC, U, dD, bP, dE, G, bQ, bR, H, V, bS, bT, bU, aH, bV int32
	var dF, dG, bW, bX, dH, I, dI, dJ, dK, dL, dM, q, W, bY, bZ, b0 int32
	var b1, dN, dO, p, e, b2, b3, dP, dQ, X, dR, Y, Z, aI, b4, v int32
	var b5, dS, aJ, aK, aL, aM, b6, aN, b7, b8, aa, w, dT, D, aO, b9 int32
	var dU, J, dV, ca, cb, r, s, t, aP, cc, aQ, aR, cd, ce, cf, aS int32
	var cg, dW, ch, aT, aU, ci, cj, x, ck, dX, c, dY, dZ, ab, d0, cl int32
	var cm, cn, co, cp, cq, K, ac, ad, d1, d2, aV, aW, aX, cr, cs, aY int32
	var f, ct, cu, d3, d4, ae, d5, af, ag, aZ, cv, y, cw, d6, a0, a1 int32
	var a2, a3, cx, a4, cy, cz, d7, a5, g, cA, cB, d8, d9, ah, ea, ai int32
	var aj, a6, cC, z, cD, eb, a7, a8, a9, ba, cE, bb, cF, cG, ec, ak int32
	var cH, cI, L, bc, ed, cJ, ee, al, bd, ef, eg, am, eh, cK, E, be int32
	var cL, bf, bg, cM, an, ao, ap, aq, ar, ei, ej int32
	var bh, ek, el, bi, bj, em, en, eo, bk, as, at float64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, bl, cN, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	bm = 0
	bh = float64(0)
	cO = m.G0
	b = cO - 240
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N < bm {
		goto S
	}
	bn = 3
T:
	switch bn + -2 {
	case 0:
		goto U
	default:
	case 2:
		goto V
	case 3:
		goto W
	}
	au = Fn12723(m, 72)
	a = m.M
	if au == 0 {
		goto X
	}
	d = b + 16
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo < 0 {
		goto Y
	}
	bp = 3
Z:
	switch bp {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
b:
	bu = b + 144
	Fn10560(m, bu, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	cT = 0
	eq = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eq
	er = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = et
	eu = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	base.MemoryCopy(m, au, bu, int32(72))
	bf = cT
	bg = au
q:
	cM = 1
	an = bf
	ao = bg
	ap = cM
	aq = cM
	ar = bm
	as = bh
	at = bh
i:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = ej
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
ah:
	m.G0 = b + 240
	return
j:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch ed {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	}
r:
	if L != 0 {
		cL = bc
		goto ak
	}
	ee = 0
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	if bd == ee {
		goto al
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78]))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79]))) = eg + -1
	E = bd
s:
	Fn2197(m, E)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E+16))) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(E+8))) = bk
	be = E
am:
	if be == 0 {
		goto an
	}
	cL = be
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cL
	goto ah
k:
	L = 1
	bc = ak
	bk = bh
	goto j
ao:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8544(m, 19763332)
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
g:
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
	goto k
V:
	if l1&1 != 0 {
		goto at
	}
	en = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	L = 0
	bc = N
	bk = en
	goto j
U:
	if l1&1 != 0 {
		goto au
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = 0
	bc = N
	bk = base.F64_convert_i64_s(eV)
	goto j
W:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if -1 < aB {
		goto av
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4116(m, cV, 16907809)
	a = m.M
	k = cU
l:
	if k == 0 {
		goto as
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[149]))
	if cZ == 2 {
		goto aw
	}
	c0 = 0
	c1 = m.G0
	A = c1 - 16
	m.G0 = A
	bx = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = c0
	by = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b + 239
	c2 = *(*int32)(unsafe.Add(a, _consts[149]))
	if c2 != 2 {
		goto ax
	}
	Fn4273(m, by)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bx
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if c4 == c3 {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = A + 16
aw:
	c5 = *(*int32)(unsafe.Add(a, _consts[150]))
	i = Fn862(m, c5, k)
	a = m.M
	if i != 0 {
		goto ay
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = c7 + 88
	R = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c6
	if R == 0 {
		goto az
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c9 = *(*int32)(unsafe.Add(a, _consts[112]))
	if c9 == 2 {
		goto aA
	}
	da = 0
	db = m.G0
	B = db - 16
	m.G0 = B
	bA = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = da
	bB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b + 239
	dc = *(*int32)(unsafe.Add(a, _consts[112]))
	if dc != 2 {
		goto aB
	}
	Fn4273(m, bB)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bA
	de = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if de == dd {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = B + 16
aA:
	df = *(*int32)(unsafe.Add(a, _consts[115]))
	if c8 == df {
		goto ar
	}
	S = b + 152
	bC = 0
	dg = m.G0
	bD = 48
	h = dg - bD
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bC)
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(dh)
	Fn11411(m, h+36, h+47)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = ey
	m.G0 = h + bD
	ez = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
aD:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if di == 3 {
		goto aE
	}
	l = b + 56
	dj = m.G0
	n = dj - 16
	m.G0 = n
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bG)
	if dk != bG {
		goto w
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = dl
	dn = Fn4272(m)
	a = m.M
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bH)
	if bH == bI {
		goto aF
	}
	Fn4273(m, dn)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dm
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if dp == do {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	bl = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if bl == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = bl
	aC = *(*int32)(unsafe.Add(a, _consts[151]))
	if 2 < uint32(aC) {
		goto aH
	}
	dq = Fn11390(m, aC)
	a = m.M
	F = dq
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bK + -1
	cN = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if bK != 1 {
		goto aJ
	}
	Fn11391(m, F)
	a = m.M
aJ:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cN
	if bl == cN {
		goto aK
	}
aG:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bL)
	dr = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = bL
	ds = Fn4272(m)
	a = m.M
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if dt == 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	Fn11404(m, b+84, n+8)
	a = m.M
aL:
	Fn4273(m, ds)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dr
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if dv == du {
		goto aM
	}
	Fn8563(m)
	a = m.M
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if dw != 1 {
		goto x
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if dx != 0 {
		goto x
	}
	m.G0 = n + 16
	bM = b + 80
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(bM)))
	o = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aO:
	aE = 0
	if o == aE {
		q = aE
		goto a
	}
	if j == 0 {
		q = aE
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(dB+84)))
	if bO&67108864 == 0 {
		goto aP
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	dC = Fn3721(m, aG, 2)
	a = m.M
	if dC == aF {
		goto aQ
	}
	U = aG + 88
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	dE = *(*int32)(unsafe.Add(a, _consts[152]))
	G = Fn3052(m, 16924155)
	a = m.M
	if G == bP {
		goto m
	}
	Fn4107(m, aG, dE, G)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto m
	}
	Fn2144(m, G)
	a = m.M
m:
	H = 0
	Fn4119(m, 16924106, H)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if V == H {
		q = H
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		q = H
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		q = H
		goto a
	}
	Fn2144(m, V)
	a = m.M
	W = 0
n:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto y
	}
	Fn2144(m, o)
	a = m.M
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto z
	}
	Fn2144(m, j)
	a = m.M
z:
	if W != 0 {
		goto aR
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 1
	s = dO
	t = dN
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eS
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad == -1 {
		ak = ac
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = d2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+40))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		an = ad
		ao = aX
		ap = ac
		aq = aW
		ar = aV
		as = bi
		at = bj
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		an = ad
		ao = aX
		ap = ac
		aq = aW
		ar = aV
		as = bi
		at = bj
		goto i
	}
	Fn2144(m, k)
	a = m.M
	an = ad
	ao = aX
	ap = ac
	aq = aW
	ar = aV
	as = bi
	at = bj
	goto i
S:
	bn = N ^ -2147483648
	goto T
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	goto b
A:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8633(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8633(m, 4, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
	if bt < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	goto b
af:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
	if 0 <= bs {
		goto aS
	}
	goto A
ae:
	bq = -1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cS != bq {
		goto aV
	}
	ax = br
	ay = bq
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	ek = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ek
	goto b
ac:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 0 {
		goto aW
	}
	av = 4
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ep
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cP)
	goto b
Y:
	bp = bo ^ -2147483648
	goto Z
aW:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = O << 2
	Q = Fn12722(m, P)
	a = m.M
	if Q == 0 {
		goto aU
	}
	if P == 0 {
		av = Q
		goto C
	}
	base.MemoryCopy(m, Q, cR, P)
	av = Q
	goto C
aV:
	if u == 0 {
		ax = 1
		ay = 0
		goto B
	}
	aw = Fn12722(m, u)
	a = m.M
	if aw == 0 {
		goto aT
	}
	if u == 0 {
		goto aX
	}
	base.MemoryCopy(m, aw, br, u)
aX:
	ax = aw
	ay = u
	goto B
av:
	if bv != 0 {
		bw = 0
		cW = Fn3050(m, bv, aB, 1, bw, bw)
		a = m.M
		k = cW
		goto l
	}
	if aB == 0 {
		k = 20275416
		goto l
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4116(m, cY, 16907861)
	a = m.M
	k = cX
	goto l
ax:
	Fn10478(m, A+4)
	a = m.M
	goto u
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aP == 20158236 {
		goto D
	}
	cc = 20158236
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if aQ != 0 {
		goto aY
	}
	aR = aP
aZ:
	if aR != cc {
		goto a0
	}
	aU = 1
E:
	if aU != 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < ci {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = ci + 1
a1:
	cj = 16
	x = b + cj
	ck = 20158236
	dX = m.G0
	c = dX - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	dY = Fn9156(m, c+cj, c+44)
	a = m.M
	if dY != 0 {
		goto a2
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dZ
	eT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	ab = Fn12722(m, 12)
	a = m.M
	if ab == 0 {
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = d0
	eU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ab))) = eU
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = ab
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	cn = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < cn {
		goto F
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = co
	if co != 0 {
		goto F
	}
	Fn2144(m, ck)
	a = m.M
F:
	m.G0 = c + 64
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq == 0 {
		goto G
	}
	goto o
az:
	C = b + 112
	T = Fn12722(m, 8)
	a = m.M
	if T != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn11406(m, B+4)
	a = m.M
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(T))) = 19765396
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bE)
	goto aC
aE:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dy != 1 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dz != 0 {
		goto t
	}
	bM = b + 80
	goto aN
x:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto H
aH:
	aD = aC + -8
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	if bJ <= -1 {
		goto H
	}
	F = aD
	goto aI
a:
	W = q
	goto n
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if dH&64 != 0 {
		goto a5
	}
	I = o
a6:
	dI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+84)))
	if -1 < dJ {
		goto h
	}
	if -1 < bO {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if dK&1073741824 == 0 {
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if dL&64 == 0 {
		goto h
	}
	dM = Fn2627(m, I, j)
	a = m.M
	W = dM
	goto n
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bU < 1 {
		q = aF
		goto a
	}
	aH = j + 16
	bV = bU
a7:
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	dG = Fn4118(m, o, dF)
	a = m.M
	if dG != 0 {
		goto a8
	}
	bW = bV + -1
	if bW == 0 {
		q = aF
		goto a
	}
	aH = aH + 4
	bV = bW
	goto a7
a8:
	W = 1
	goto n
h:
	q = base.B2i32(I == j)
	goto a
a5:
	I = bX
	goto a6
aR:
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto aq
	}
	e = b + 216
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 < 0 {
		goto a9
	}
	b3 = 3
ba:
	switch b3 {
	default:
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	case 5:
		goto bf
	case 6:
		goto bg
	case 7:
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	b8 = b + 144
	Fn10560(m, b8, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	aa = 0
	eL = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eL
	eM = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eN
	eO = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	eP = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	base.MemoryCopy(m, p, b8, int32(72))
	w = 1
	dT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dT == aa {
		r = aa
		s = p
		t = w
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto bi
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b9 == 0 {
		goto bj
	}
	m.T0[b9].(func(*base.Module, int32))(m, aO)
	a = m.M
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dU == 0 {
		r = aa
		s = p
		t = w
		goto c
	}
	Fn12726(m, aO)
	a = m.M
	r = aa
	s = p
	t = w
	goto c
bk:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM
	goto d
I:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8633(m, 4, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b7 + 1
	if b7 < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	goto d
bg:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
	if 0 <= b6 {
		goto bk
	}
	goto I
bf:
	b4 = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dS != b4 {
		goto bn
	}
	aK = b5
	aL = b4
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	el = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = el
	goto d
bd:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X != 0 {
		goto bo
	}
	aI = 4
K:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	goto d
bc:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eK
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dP)
	goto d
a9:
	b3 = b2 ^ -2147483648
	goto ba
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = X << 2
	Z = Fn12722(m, Y)
	a = m.M
	if Z == 0 {
		goto bm
	}
	if Y == 0 {
		aI = Z
		goto K
	}
	base.MemoryCopy(m, Z, dR, Y)
	aI = Z
	goto K
bn:
	if v == 0 {
		aK = 1
		aL = 0
		goto J
	}
	aJ = Fn12722(m, v)
	a = m.M
	if aJ == 0 {
		goto bl
	}
	if v == 0 {
		goto bp
	}
	base.MemoryCopy(m, aJ, b5, v)
bp:
	aK = aJ
	aL = v
	goto J
bi:
	J = 0
	dV = *(*int32)(unsafe.Add(a, _consts[113]))
	if !(J < dV) {
		Fn8601(m, D)
		a = m.M
		r = J
		s = p
		t = w
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		r = J
		s = p
		t = w
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		r = J
		s = p
		t = w
		goto c
	}
	Fn2144(m, D)
	a = m.M
	r = J
	s = p
	t = w
	goto c
G:
	Fn2144(m, i)
	a = m.M
	goto o
D:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		ak = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	if K == 1073741823 {
		ak = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		ak = i
		goto g
	}
	goto G
p:
	aU = aT
	goto E
aY:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if cf < 1 {
		aT = ce
		goto p
	}
	aS = aQ + 16
	cg = cf
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dW == cc {
		goto br
	}
	ch = cg + -1
	if ch == 0 {
		aT = ce
		goto p
	}
	aS = aS + 4
	cg = ch
	goto bq
bs:
	aT = 0
	goto p
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(aR+128)))
	if cd != 0 {
		aR = cd
		goto aZ
	}
	goto bs
br:
	aU = 1
	goto E
a3:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aY = Fn12723(m, 72)
	a = m.M
	if aY == 0 {
		goto ap
	}
	f = b + 16
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct < 0 {
		goto bt
	}
	cu = 3
bu:
	switch cu {
	default:
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
e:
	cz = b + 144
	Fn10560(m, cz, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	d7 = 0
	eX = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eX
	eY = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	eZ = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eZ
	e0 = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	base.MemoryCopy(m, aY, cz, int32(72))
	bf = d7
	bg = aY
	goto q
bC:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	goto e
L:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8633(m, 4, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cy + 1
	if cy < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4
	goto e
bA:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cx + 1
	if 0 <= cx {
		goto bC
	}
	goto L
bz:
	cv = -1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d6 != cv {
		goto bF
	}
	a1 = cw
	a2 = cv
M:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto e
by:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	em = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = em
	goto e
bx:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae != 0 {
		goto bG
	}
	aZ = 4
N:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	goto e
bw:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eW
	goto e
bv:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(d3)
	goto e
bt:
	cu = ct ^ -2147483648
	goto bu
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae << 2
	ag = Fn12722(m, af)
	a = m.M
	if ag == 0 {
		goto bE
	}
	if af == 0 {
		aZ = ag
		goto N
	}
	base.MemoryCopy(m, ag, d5, af)
	aZ = ag
	goto N
bF:
	if y == 0 {
		a1 = 1
		a2 = 0
		goto M
	}
	a0 = Fn12722(m, y)
	a = m.M
	if a0 == 0 {
		goto bD
	}
	if y == 0 {
		goto bH
	}
	base.MemoryCopy(m, a0, cw, y)
bH:
	a1 = a0
	a2 = y
	goto M
at:
	a5 = Fn12723(m, 72)
	a = m.M
	if a5 == 0 {
		goto ao
	}
	g = b + 16
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cA < 0 {
		goto bI
	}
	cB = 3
bJ:
	switch cB {
	default:
	case 1:
		goto bK
	case 2:
		goto bL
	case 3:
		goto bM
	case 4:
		goto bN
	case 5:
		goto bO
	case 6:
		goto bP
	case 7:
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
f:
	cG = b + 144
	Fn10560(m, cG, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	ec = 0
	e3 = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e7
	base.MemoryCopy(m, a5, cG, int32(72))
	bf = ec
	bg = a5
	goto q
bR:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ba
	goto f
O:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8633(m, 4, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cF + 1
	if cF < 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb
	goto f
bP:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cE + 1
	if 0 <= cE {
		goto bR
	}
	goto O
bO:
	cC = -1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eb != cC {
		goto bU
	}
	a8 = cD
	a9 = cC
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	eo = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = eo
	goto f
bM:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != 0 {
		goto bV
	}
	a6 = 4
Q:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	goto f
bL:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e2
	goto f
bK:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(d8)
	goto f
bI:
	cB = cA ^ -2147483648
	goto bJ
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = ah << 2
	aj = Fn12722(m, ai)
	a = m.M
	if aj == 0 {
		goto bT
	}
	if ai == 0 {
		a6 = aj
		goto Q
	}
	base.MemoryCopy(m, aj, ea, ai)
	a6 = aj
	goto Q
bU:
	if z == 0 {
		a8 = 1
		a9 = 0
		goto P
	}
	a7 = Fn12722(m, z)
	a = m.M
	if a7 == 0 {
		goto bS
	}
	if z == 0 {
		goto bW
	}
	base.MemoryCopy(m, a7, cD, z)
bW:
	a8 = a7
	a9 = z
	goto P
R:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cJ)
	goto r
ai:
	if L != 0 {
		goto r
	}
	cJ = 0
	goto R
aj:
	cJ = L
	goto R
an:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	am = Fn2372(m, 24)
	a = m.M
	if am == 0 {
		eh = Fn4137(m)
		a = m.M
		be = eh
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = 20158236
	cK = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < cK {
		E = am
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = cK + 1
	E = am
	goto s
}
func Fn10751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, z, aD, aE, aF, aG, aH, j, A, B, aI int32
	var aJ, aK, w, C, aL, k, e, o, aM, aN, x, D, aO, f, E, F int32
	var aP, g, aQ, G, aR, aS, d, H, I, aT, J, aU, K, aV, L, aW int32
	var N, aX, aY, O, aZ, P, a0, a1, Q, q, a2, a3, a4, a5, l, R int32
	var S, a6, a7, a8, a9, r, T, ba, U, c, bb, n, s, V, t, bc int32
	var bd, be, bf, W, X, Y, bg, bh, u, bi, bj, Z, aa, h, bk, bl int32
	var y, ab, bm, bn, bo, ac, i, bp, bq, ad, ae, p, br, bs, af, ag int32
	var ah, ai, bt, bu, v, bv, bw, aj, ak int32
	var al, am, an, ao, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, ap, aq, ar, as, at, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, au, av, aw, ax, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm int64
	_, _ = aM, aN
	ay = m.G0
	b = ay - 240
	m.G0 = b
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if az != 2 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if aA != 1 {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if aB&1 != 0 {
		goto n
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if aC != 0 {
		goto o
	}
	z = 0
p:
	Fn9153(m, b+128, l1+12, z)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD == 0 {
		goto q
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ao
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = an
	by = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = am
	bz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = al
	bA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bA
	aE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y == -1 {
		goto a
	}
	switch Y {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
a:
	m.G0 = b + 240
	return
i:
	switch ai {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bk != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	p = 1
c:
	if E == 0 {
		goto d
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[113]))
	if br < bs {
		goto w
	}
	Fn8601(m, f)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&base.B2i32(ah != -1) == 0 {
		goto a
	}
	ai = ah
	goto i
x:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f == 0 {
		goto z
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if E != 0 {
		goto A
	}
	h = f
	goto j
n:
	aF = *(*int32)(unsafe.Add(a, _consts[160]))
	if aF == 2 {
		goto B
	}
	aG = 0
	aH = m.G0
	j = aH - 16
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aG
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 239
	aI = *(*int32)(unsafe.Add(a, _consts[160]))
	if aI != 2 {
		goto C
	}
	Fn4273(m, B)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = A
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if aK == aJ {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = j + 16
B:
	w = *(*int32)(unsafe.Add(a, _consts[161]))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		k = w
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	aL = *(*int32)(unsafe.Add(a, _consts[161]))
	k = aL
D:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o < 1073741824 {
		goto E
	}
	aM = 0
	bB = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	x = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	bL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bQ
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = x
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO == x {
		goto F
	}
	Fn10754(m, b+128, b+8, l2)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto a
o:
	z = l3 + 28
	goto p
C:
	Fn8595(m, j+4)
	a = m.M
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
	aN = 0
	bG = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if o != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
	goto e
F:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 19580516
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19580512
	aP = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 239
	if aP != 2 {
		goto G
	}
	O = 20539188
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Fn862(m, aZ, f)
	a = m.M
	if P != 0 {
		h = P
		goto j
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = a1 + 88
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0
	if q == 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a3 == 2 {
		goto J
	}
	a4 = 0
	a5 = m.G0
	l = a5 - 16
	m.G0 = l
	R = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = a4
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 239
	a6 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a6 != 2 {
		goto K
	}
	Fn4273(m, S)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = R
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if a8 == a7 {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = l + 16
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[115]))
	if a2 == a9 {
		goto x
	}
	r = b + 200
	T = 0
	ba = m.G0
	U = 48
	c = ba - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bb)
	Fn11411(m, c+36, c+47)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = b5
	m.G0 = c + U
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 200
	b6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cd
	bc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
M:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[113]))
	if be < bf {
		goto N
	}
	Fn8601(m, f)
	a = m.M
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F == -1 {
		goto a
	}
	ai = F
	goto i
O:
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ax
	ce = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = av
	cg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = au
	ch = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	goto M
G:
	g = b + 128
	aQ = 20539184
	G = b + 96
	aR = 0
	aS = m.G0
	d = aS - 64
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aR
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	bW = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
	aT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	J = 20539188
	aU = *(*int32)(unsafe.Add(a, _consts[158]))
	if aU != 2 {
		goto P
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	Fn4273(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[113])) = H
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if aV == K {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = d + 64
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX != 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = aY
	goto H
P:
	Fn8982(m, d+24, aQ, d)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if bX == 1 {
		bY = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
		b0 = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = b1
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto f
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	aW = *(*int32)(unsafe.Add(a, _consts[159]))
	if aW != 0 {
		goto Q
	}
	N = L
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto f
Q:
	N = J
	goto R
I:
	n = b + 200
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto S
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11406(m, l+4)
	a = m.M
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	goto L
N:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[113]))
	if bi < bj {
		goto T
	}
	Fn8601(m, u)
	a = m.M
	goto a
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bg == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12726(m, bh)
	a = m.M
	goto a
T:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
v:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10267(m, b+56, bl+8, b+52, l3)
	a = m.M
	y = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch ab + y {
	case 0:
		goto U
	default:
	case 4:
		ac = ab
		goto m
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bn == 1 {
		ac = 2
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo == -1 {
		goto V
	}
	Fn10754(m, l0, b+56, l2)
	a = m.M
	i = 0
g:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[113]))
	if bp < bq {
		goto W
	}
	Fn8601(m, h)
	a = m.M
	p = i
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	Fn9637(m, b+56)
	a = m.M
	i = y
	goto g
U:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	i = y
	goto g
V:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	i = 1
	goto g
W:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		p = i
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		p = i
		goto c
	}
	Fn2144(m, h)
	a = m.M
	p = i
	goto c
w:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
u:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[113]))
	if bv < bw {
		goto X
	}
	Fn8601(m, v)
	a = m.M
	goto a
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bt == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12726(m, bu)
	a = m.M
	goto a
X:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
}
func Fn11580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, bM, b, ab, I, q, ac, x, r, ad, y, z, e, aY, J, K int32
	var s, aZ, A, bN, h, ae, bO, bP, bQ, i, a0, bR, af, ag, ah, ai int32
	var aj, bS, ak, a1, bT, a2, al, g, c, a3, L, N, a4, a5, O, f int32
	var a6, bU, P, a7, am, bV, Q, an, t, ao, a8, B, bW, j, ap, bX int32
	var bY, bZ, k, a9, b0, aq, ar, as, at, au, C, b1, l, av, b2, b3 int32
	var b4, R, S, T, U, b5, aw, b6, ba, bb, bc, bd, be, ax, bf, b7 int32
	var bg, b8, ay, az, b9, aA, u, d, D, ca, cb, cc, cd, aB, bh, bi int32
	var ce, bj, cf, bk, bl, bm, bn, bo, aC, aD, bp, aE, bq, br, bs, aF int32
	var aG, aH, V, aI, W, aJ, aK, cg, ch, n, aL, bt, ci, bu, aM, cj int32
	var ck, cl, cm, cn, v, co, cp, bv, bw, bx, by, o, E, F, cq, bz int32
	var aN, bA, X, G, aO, aP, Y, H, cr, cs, aQ, ct, bB, bC, aR, bD int32
	var aS, aT, Z, cu, cv, p, aU, bE, cw, bF, aV, cx, cy, cz, cA, cB int32
	var aW, aa, bG, bH, bI, bJ, bK, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, bL, aX, cU int64
	var cV, cW, cX, cY int64
	w = 0
	bM = m.G0
	b = bM - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = b + 12
	q = l2
	ac = 4
	x = w
	r = w
	ad = w
	y = w
	z = w
h:
	e = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	switch aY {
	default:
		s = r
		aZ = ad
	case 7:
		J = 88
		goto a
	case 8:
		goto v
	case 9:
		goto w
	case 10, 11:
		goto x
	}
y:
	switch aY + -7 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
		o = s
		E = y
		F = z
	}
b:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cq) < 7 {
		bz = o
		goto E
	}
	if o == 0 {
		goto F
	}
	bz = o + -1
E:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN == 0 {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = aN
	G = bz
	aO = aN * 20
H:
	aP = bA + aO
	Y = *(*int32)(unsafe.Add(a, uint32(aP+-4)))
	H = aP + -20
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = *(*int32)(unsafe.Add(a, uint32(aP+-16)))
	switch cs {
	default:
	case 2:
		goto I
	case 3:
		goto J
	}
i:
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(ct) < 7 {
		bB = G
		goto K
	}
	if G == 0 {
		goto L
	}
	bB = G + -1
K:
	bC = X + -1
	if bC != 0 {
		X = bC
		G = bB
		aO = aO + -20
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
j:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if cD != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, cE)
		a = m.M
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cF != 0 {
		cG = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, cG)
		a = m.M
	}
	m.G0 = b + 160
	return
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+108))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cV
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23
	cW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cY
	goto j
F:
	Fn8672(m, 19631636, 43, 20089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != cu {
		aW = ac
		goto l
	}
	cv = m.G0
	p = cv - 16
	m.G0 = p
	aU = 4
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = bE << 1
	if uint32(aU) < uint32(bF) {
		goto M
	}
	aV = aU
N:
	Fn12063(m, p+aU, bE, cw, aV, 4, 20)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cx != 1 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cy, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aS = aR
	aT = bD
	Z = aR
	aX = bL
	goto c
C:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bx == 0 {
		o = s
		E = y
		F = z
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = by
	bD = 3
	bL = base.I64_extend_i32_u(bx+-1)<<32 | base.I64_extend_i32_u(by+8)
	goto m
D:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 0 {
		o = s
		E = y
		F = z
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = bw
	bD = 2
	bL = base.I64_extend_i32_u(bv+-1)<<32 | base.I64_extend_i32_u(bw+8)
	goto m
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aS = e
	aT = 0
	Z = cp
	aX = 0
	goto c
B:
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aS = e
	aT = 1
	Z = co
	aX = 0
	goto c
P:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = base.B2i32(a1 == -1)
	if a1 == -1 {
		goto Q
	}
	a2 = 0
R:
	al = bT
	g = s
	c = e + a2
	a3 = aZ
	L = y
	N = z
n:
	a4 = al & 1
	if a4 == 0 {
		goto S
	}
	if g == -1 {
		goto T
	}
	a5 = g + 1
	O = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	if uint32(a5) <= uint32(O) {
		goto U
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto V
	}
	a6 = 0
	R = a6
	S = O
	T = 1
	U = a6
d:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	bH = R
	bI = S
	bJ = T
	bK = U
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23
	cH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	bS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ag
	ak = e + J
	cJ = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cL
	goto j
W:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto X
	}
	a0 = 0
	ag = a0
	ah = 1
	ai = a0
	aj = K
	goto e
Y:
	A = b + 124
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 4294967296
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = bQ
	ah = bP
	ai = bO
	aj = -1
	goto e
a:
	if r == -1 {
		goto Y
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	if uint32(K) <= uint32(r) {
		goto W
	}
	s = r + 1
	aZ = K
	goto y
x:
	J = 12
	goto a
w:
	J = 48
	goto a
v:
	J = 40
	goto a
Z:
	ae = Fn12722(m, h)
	a = m.M
	if ae == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	if h == 0 {
		goto ac
	}
	base.MemoryCopy(m, ae, bN, h)
ac:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	goto aa
ab:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = Fn12723(m, i)
	a = m.M
	if af == 0 {
		goto P
	}
	if i == 0 {
		goto ad
	}
	base.MemoryCopy(m, af, bR, i)
ad:
	ag = i
	ah = af
	ai = i
	aj = K
	goto e
Q:
	a2 = 4
	goto R
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK != cg {
		goto o
	}
	ch = m.G0
	n = ch - 16
	m.G0 = n
	aL = 4
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bu = bt << 1
	if uint32(aL) < uint32(bu) {
		goto ae
	}
	aM = aL
af:
	Fn12063(m, n+aL, bt, ci, aM, 4, 24)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cj != 1 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = 0
	aG = t
	aH = aE
	V = bq
	aI = br
	W = bs
	aJ = aE
	goto f
ah:
	Fn8672(m, 19631636, 43, 20089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint32(ao) < 1114118 {
		ay = t
		goto ak
	}
	if t == 0 {
		goto ah
	}
	ay = t + -1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az == 0 {
		o = ay
		E = L
		F = N
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = az
	u = ay
	d = b9 + az*24 + -24
al:
	D = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch cc {
	default:
	case 1, 3:
		goto am
	case 2:
		goto an
	}
	if D != 0 {
		goto ao
	}
am:
	if cb != 1 {
		goto ap
	}
	if u != 0 {
		goto r
	}
	Fn8672(m, 19631636, 43, 20089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	b7 = base.B2i32(bf == -1)
	if bf == -1 {
		goto aq
	}
	bg = 0
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = b7
	aG = a5
	aH = c
	V = ax
	aI = 2
	W = b8
	aJ = ax + bg
	goto f
as:
	bd = 1
	be = aw + 4
	aF = bd
	aG = t
	aH = be
	V = a3
	aI = bd
	W = L
	aJ = be
	goto f
at:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = bc
	bq = bc + 88
	br = 0
	bs = bb + -1
	goto p
au:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b6 == -1 {
		goto as
	}
	ba = 0
	aE = aw
	bq = 4
	br = ba
	bs = ba
	goto p
T:
	C = b + 68
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967296
aw:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = b2
	S = -1
	T = b3
	U = b4
	goto d
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(a7) {
		goto ax
	}
	am = 2
ay:
	if uint32(am) < 6 {
		t = g
		goto az
	}
	switch am + -6 {
	default:
	case 1:
		goto aA
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bV + 88
aB:
	if g == -1 {
		goto aC
	}
	an = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	if uint32(an) <= uint32(g) {
		goto aD
	}
	t = g + 1
az:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(ao) {
		goto aE
	}
	a8 = 2
aF:
	switch a8 + -6 {
	case 0:
		goto au
	case 1:
		goto at
	default:
		goto q
	}
V:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn12723(m, f)
	a = m.M
	if P == 0 {
		goto aj
	}
	if f == 0 {
		R = f
		S = O
		T = P
		U = f
		goto d
	}
	base.MemoryCopy(m, P, bU, f)
	R = f
	S = O
	T = P
	U = f
	goto d
g:
	cM = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	bH = ar
	bI = as
	bJ = at
	bK = au
	goto k
aD:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto aG
	}
	a9 = 0
	ar = a9
	as = an
	at = 1
	au = a9
	goto g
aC:
	B = b + 124
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967296
aI:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ar = bX
	as = -1
	at = bY
	au = bZ
	goto g
ax:
	am = a7 + -1114112
	goto ay
aA:
	Q = c + 16
	goto aB
aE:
	a8 = ao + -1114112
	goto aF
aH:
	ap = Fn12722(m, j)
	a = m.M
	if ap == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	if j == 0 {
		goto aK
	}
	base.MemoryCopy(m, ap, bW, j)
aK:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	goto aI
aJ:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = Fn12723(m, k)
	a = m.M
	if aq == 0 {
		goto ai
	}
	if k == 0 {
		goto aL
	}
	base.MemoryCopy(m, aq, b0, k)
aL:
	ar = k
	as = an
	at = aq
	au = k
	goto g
av:
	av = Fn12722(m, l)
	a = m.M
	if av == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	if l == 0 {
		goto aN
	}
	base.MemoryCopy(m, av, b1, l)
aN:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	goto aw
aM:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bg = 4
	goto ar
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	o = aD
	E = L
	F = N
	goto b
s:
	bp = aA + -1
	if bp != 0 {
		aA = bp
		u = aD
		d = d + -24
		goto al
	}
	goto aO
r:
	aD = u + -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	al = bk
	g = u
	c = bm
	N = aC
	goto n
an:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	ce = base.B2i32(bi == -1)
	if bi == -1 {
		goto aP
	}
	bj = 0
aQ:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = ce
	bl = cf
	bm = D + bj
	bn = D
	bo = 3
	aC = N
	goto t
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = 0
	bk = bh
	bl = aB
	bm = aB
	bn = aB + 88
	bo = bh
	aC = D + -1
	goto t
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(cd) < 1114118 {
		aD = u
		goto s
	}
	if u != 0 {
		goto r
	}
	Fn8672(m, 19631636, 43, 20089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bj = 4
	goto aQ
o:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = cn + aK*24
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 1
	al = aF
	g = aG
	c = aJ
	a3 = V
	L = W
	goto n
ae:
	aM = bu
	goto af
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cm
	m.G0 = n + 16
	goto o
L:
	Fn8672(m, 19631636, 43, 20089764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = Y + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aQ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	q = aQ
	ac = bA
	x = X
	r = G
	ad = Y
	y = E
	z = F
	goto h
I:
	if Y == 0 {
		goto i
	}
	goto u
J:
	if Y != 0 {
		goto u
	}
	goto i
l:
	aa = aW + x*20
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aa))) = q
	bG = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	q = Z
	ac = aW
	x = bG
	r = s
	ad = Z
	goto h
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = cB
	goto l
M:
	aV = bF
	goto N
O:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	m.G0 = p + 16
	goto aR
}
func Fn11599(m *base.Module, l0 int32) {
	a := m.M
	var bK, b, bL, aB, bM, aC, bN, aD, bO, aE, bP, bQ, bR, j, d, E int32
	var S, bS, T, y, F, g, U, G, aF, aG, p, e, q, f, r, V int32
	var W, H, bT, k, X, aH, Y, aI, bU, aJ, Z, aa, bV, bW, bX, bY int32
	var bZ, I, aK, aL, ab, s, l, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var ac, h, aV, ad, b0, t, ae, aW, af, aX, aY, aZ, z, a0, b1, a1 int32
	var ag, a2, ah, a3, a4, a5, n, ai, a6, J, b2, o, aj, a7, ak, a8 int32
	var b3, a9, al, am, b4, b5, b6, b7, b8, b9, ba, an, K, ao, u, v int32
	var bb, bc, bd, ca, L, ap, i, be, aq, cb, w, ar, bf, as, bg, bh int32
	var bi, A, bj, cc, bk, at, bl, au, bm, bn, bo, bp, av, bq, br, N int32
	var bs, aw, bt, bu, O, bv, B, P, c, cd, bw, bx, by, C, ce, bz int32
	var cf, cg, ch, ci, cj, Q, ck, bA, cl, R, cm, bB, bC, bD, D, cn int32
	var bE, co, x, cp, cq, cr int32
	var ax, bF, cs, ct, cu, bG, bH, ay, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, az, bI, cE, cF, cG, cH, cI, cJ, aA, bJ, cK, cL, cM, cN, cO int64
	var cP int64
	bK = m.G0
	b = bK - 160
	m.G0 = b
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bL {
	default:
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
a:
	m.G0 = b + 160
	return
b:
	j = Fn12723(m, 28)
	a = m.M
	if j == 0 {
		goto u
	}
	d = Fn12723(m, 52)
	a = m.M
	if d == 0 {
		goto v
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ax
	E = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(d))) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ax
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(E)
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cu
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	T = b + 60
	y = j
	F = E
w:
	g = F + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	U = g * 28
	G = y + U
	bG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(G)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(G)+24))
	ay = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	switch base.I32_wrap_i64(ay) {
	default:
		B = g
		P = y
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	}
e:
	c = b + 56
	Fn11599(m, c)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cd {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	}
d:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12726(m, cp)
	a = m.M
	if B == 0 {
		goto H
	}
	y = P
	F = B
	goto w
t:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bR == 0 {
		goto a
	}
	goto b
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bQ != 0 {
		goto b
	}
	goto a
r:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = int32(1) << (uint(bO) % 32)
	if aE&15 != 0 {
		goto a
	}
	if aE&48 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bP == 0 {
		goto a
	}
	goto b
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = int32(1) << (uint(bM) % 32)
	if aC&15 != 0 {
		goto a
	}
	if aC&48 != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bN == 0 {
		goto a
	}
	goto b
H:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cq == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, cr)
	a = m.M
	goto a
u:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	B = F
	P = bv
	goto e
I:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aA
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bs
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(f))) = bJ
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aA
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = aA
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aw
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = f
	cK = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = bu + U
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bt
	cN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(O))) = cP
	bv = bu
	goto i
J:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = az
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bp
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = az
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = az
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = av
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(av)
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = e
	cE = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = br + U
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = bq
	cH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(N))) = cJ
	bv = br
	goto i
A:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = ai + n*28
	if uint32(n) <= uint32(aG-g) {
		goto K
	}
	J = b + 12
	b2 = m.G0
	o = b2 - 16
	m.G0 = o
	aj = n + g
	if uint32(n) <= uint32(aj) {
		goto L
	}
	a7 = 0
	Fn8633(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = V + r*28
	if uint32(r) <= uint32(aG-g) {
		I = g
		goto j
	}
	H = b + 12
	bT = m.G0
	k = bT - 16
	m.G0 = k
	X = r + g
	if uint32(r) <= uint32(X) {
		goto M
	}
	aH = 0
	Fn8633(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = Fn12723(m, 52)
	a = m.M
	if f != 0 {
		goto I
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = Fn12723(m, 52)
	a = m.M
	if e != 0 {
		goto J
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	if r == aL {
		ac = I
		goto N
	}
	ab = I
	s = aK + I*28
	l = V
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM == -1 {
		goto P
	}
	aN = 20
	cv = *(*int64)(unsafe.Add(a, uint32(l+aN)))
	aO = 12
	cw = *(*int64)(unsafe.Add(a, uint32(l+aO)))
	aP = 4
	cx = *(*int64)(unsafe.Add(a, uint32(l+aP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	*(*int64)(unsafe.Add(a, uint32(s+aP))) = cx
	*(*int64)(unsafe.Add(a, uint32(s+aO))) = cw
	*(*int64)(unsafe.Add(a, uint32(s+aN))) = cv
	aQ = 28
	aR = ab + 1
	aS = l + aQ
	if aS != W {
		ab = aR
		s = s + aQ
		l = aS
		goto O
	}
	aT = aR
	aU = W
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	ac = aT
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	h = b + 88
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869188
	b0 = base.I32_div_u_s(aV-ad, int32(28))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV != ad {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aW == af {
		goto k
	}
	aX = ae * 28
	if aX == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = 28
	base.MemoryCopy(m, aY+af*aZ, aY+aW*aZ, aX)
k:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af + ae
S:
	B = ac
	P = aK
	goto e
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = bZ
	goto j
M:
	Y = 4
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aJ = aI << 1
	if uint32(X) < uint32(aJ) {
		goto U
	}
	Z = X
V:
	if uint32(Z) < uint32(Y) {
		goto W
	}
	aa = Z
X:
	Fn12063(m, k+Y, aI, bU, aa, 4, 28)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bV != 1 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bW, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Z = aJ
	goto V
W:
	aa = Y
	goto X
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bY
	m.G0 = k + 16
	goto T
P:
	aT = ab
	aU = l + 28
	goto Q
f:
	goto S
R:
	z = ad
	a0 = b0
Z:
	Fn11599(m, z)
	a = m.M
	Fn12085(m, z)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	Fn12725(m, b1)
	a = m.M
	a1 = a0 + -1
	if a1 != 0 {
		z = z + 28
		a0 = a1
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ag == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a2 == ah {
		goto l
	}
	a3 = ag * 28
	if a3 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a5 = 28
	base.MemoryCopy(m, a4+ah*a5, a4+a2*a5, a3)
l:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah + ag
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	i = b + 116
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = 17179869188
	cb = base.I32_div_u_s(be-aq, int32(28))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if be != aq {
		goto aa
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bf == as {
		goto m
	}
	bg = ar * 28
	if bg == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = 28
	base.MemoryCopy(m, bh+as*bi, bh+bf*bi, bg)
m:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = as + ar
ab:
	B = L
	P = ap
	goto e
n:
	ao = an
	u = K + an*28
	v = ai
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v + 28
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == -1 {
		L = ao
		ap = K
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(v)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	cB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(u+12))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(u+4))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(u+20))) = cD
	bc = ao + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bd != ca {
		ao = bc
		u = u + 28
		v = bd
		goto ac
	}
	L = bc
	ap = K
	goto g
K:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	if n == ba {
		L = g
		ap = y
		goto g
	}
	an = g
	K = y
	goto n
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	an = b8
	K = b9
	goto n
L:
	ak = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a9 = a8 << 1
	if uint32(aj) < uint32(a9) {
		goto ae
	}
	al = aj
af:
	if uint32(al) < uint32(ak) {
		goto ag
	}
	am = al
ah:
	Fn12063(m, o+ak, a8, b3, am, 4, 28)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b4 != 1 {
		goto ai
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, b5, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	al = a9
	goto af
ag:
	am = ak
	goto ah
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b7
	m.G0 = o + 16
	goto ad
h:
	goto ab
aa:
	A = aq
	bj = cb
aj:
	Fn11599(m, A)
	a = m.M
	Fn12085(m, A)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(A+24)))
	Fn12725(m, cc)
	a = m.M
	bk = bj + -1
	if bk != 0 {
		A = A + 28
		bj = bk
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if at == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bl == au {
		goto o
	}
	bm = at * 28
	if bm == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bo = 28
	base.MemoryCopy(m, bn+au*bo, bn+bl*bo, bm)
o:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = au + at
	goto h
c:
	Fn12725(m, x)
	a = m.M
	goto d
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC == 0 {
		goto ak
	}
	bD = bC
	D = bB
al:
	Fn11599(m, D)
	a = m.M
	Fn12085(m, D)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(D+24)))
	Fn12725(m, cn)
	a = m.M
	bE = bD + -1
	if bE != 0 {
		bD = bE
		D = D + 28
		goto al
	}
ak:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if co == 0 {
		goto d
	}
	x = bB
	goto c
E:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cl == 0 {
		goto p
	}
	Fn12725(m, bA)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11599(m, R)
	a = m.M
	Fn12085(m, R)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)+24))
	Fn12725(m, cm)
	a = m.M
	x = R
	goto c
D:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11599(m, Q)
	a = m.M
	Fn12085(m, Q)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	Fn12725(m, ck)
	a = m.M
	x = Q
	goto c
C:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ci == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = cj
	goto c
B:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cg == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = ch
	goto c
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bx == 0 {
		goto am
	}
	by = bx
	C = bw
an:
	Fn11599(m, C)
	a = m.M
	Fn12085(m, C)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C+24)))
	Fn12725(m, ce)
	a = m.M
	bz = by + -1
	if bz != 0 {
		by = bz
		C = C + 28
		goto an
	}
am:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == 0 {
		goto d
	}
	x = bw
	goto c
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dn, b, p, bl, u, bm, bn, am, O, P, bo, do, dp, aN, aO, e int32
	var k, Q, bp, aP, l, an, ao, ap, bq, dq, dr, aQ, ds, aR, br, bs int32
	var dt, aq, aS, bt, du, aT, dv, aU, dw, aV, R, ar, dx, bu, S, dy int32
	var bv, bw, dz, dA, dB, bx, aW, x, aX, T, aY, by, dC, dD, aZ, dE int32
	var dF, as, dG, y, a0, bz, dH, bA, a1, dI, dJ, dK, dL, dM, a2, dN int32
	var at, bB, h, dO, bC, bD, bE, U, dP, bF, dQ, dR, dS, dT, dU, au int32
	var dV, bG, dW, av, dX, bH, bI, bJ, V, dY, bK, dZ, E, d0, i, d1 int32
	var bL, bM, bN, W, d2, bO, d3, d4, d5, d6, d7, aw, d8, bP, d9, ax int32
	var ea, bQ, bR, bS, X, eb, bT, ec, F, ed, z, Y, bU, bV, Z, ee int32
	var v, ef, w, bW, bX, n, a3, ay, bY, bZ, a4, t, eg, b0, A, aa int32
	var b1, az, eh, b2, c, a5, b3, ei, ej, aA, ek, b4, b5, b6, ab, el int32
	var b7, em, en, eo, ep, eq, aB, er, b8, es, aC, et, b9, ca, cb, ac int32
	var eu, cc, ev, G, ew, f, cd, ex, ce, cf, cg, ad, ey, ch, ez, eA int32
	var eB, eC, eD, aD, eE, ci, eF, aE, eG, cj, ck, cl, ae, eH, cm, eI int32
	var H, eJ, cn, eK, co, cp, cq, af, eL, cr, eM, eN, eO, eP, eQ, aF int32
	var eR, cs, eS, aG, eT, ct, cu, cv, ag, eU, cw, eV, I, cx, eW, eX int32
	var cy, a6, a7, eY, g, cz, eZ, cA, cB, cC, ah, e0, cD, e1, e2, e3 int32
	var e4, e5, aH, e6, cE, e7, aI, e8, cF, cG, cH, ai, e9, cI, fa, J int32
	var fb, cJ, fc, fd, o, q, cK, fe, ff, cL, cM, fg, cN, fh, a8, fi int32
	var fj, r, cO, a9, fk, fl, fm, fn, fo, fp, ba, cP, B, cQ, cR, fq int32
	var cS, aj, cT, cU, bb, bc, K, cV, cW, L, cX, cY, fr, cZ, c0, fs int32
	var c1, c2, c3, ft, c4, fu, c5, fv, fw, C, bd, fx, aJ, fy, D, be int32
	var c6, bf, c7, fz, c8, bg, bh, fA, fB, fC, fD, fE, fF, aK, c9, da int32
	var bi, j, fG, db, dc, dd, ak, fH, de, fI, fJ, fK, fL, fM, aL, fN int32
	var df, fO, aM, fP, dg, dh, di, al, fQ, dj, fR, N, fS int32
	var s, d, fT, fU, fV, fW, fX, fY, dk, dl, bj, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, bk, dm, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk int64
	dn = m.G0
	b = dn - 112
	m.G0 = b
	p = l1
P:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if bl == 5 {
		goto Q
	}
	switch bl + -1 {
	case 0:
		goto R
	default:
	case 3:
		goto S
	case 5:
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 112
	return
U:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	o = Fn12723(m, 28)
	a = m.M
	if o == 0 {
		goto V
	}
	Fn11894(m, o, by)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	q = b + 40
	cK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if fe != 1 {
		a8 = Z
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if ff != 0 {
		a8 = Z
		goto x
	}
	cL = 0
	cM = base.B2i32(Z != cL)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg ^ cN | base.B2i32(fh != cL)
	a8 = cM
x:
	switch a8 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
q:
	fn = Fn11880(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fn
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	fo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fo
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = f9
y:
	if 76695844 <= uint32(z) {
		goto Y
	}
	ba = z + 1
	cP = ba * 28
	B = Fn12723(m, cP)
	a = m.M
	if B != 0 {
		goto Z
	}
	Fn8571(m, 4, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if x == 0 {
		goto aa
	}
	g = T
	cz = x
ab:
	Fn11599(m, g)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	switch eZ {
	default:
	case 1:
		goto ac
	case 2:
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
j:
	fb = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn12726(m, fb)
	a = m.M
	cJ = cz + -1
	if cJ != 0 {
		g = g + 28
		cz = cJ
		goto ab
	}
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fc == 0 {
		goto b
	}
	Fn12726(m, T)
	a = m.M
	goto b
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	p = eY
	goto P
T:
	t = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if t != 0 {
		goto ai
	}
	a6 = l4
	a7 = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Fn11642(m, l0, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6
	goto b
aj:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = bj
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = bj
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+50)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(n)+49)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4 - am
	goto b
ak:
	bW = Fn12723(m, 52)
	a = m.M
	if bW == 0 {
		goto aj
	}
	bX = 0
	n = bW
	a3 = bX
	ay = bX
	bY = 1
	bZ = aO
	goto A
al:
	ef = m.G0
	w = ef - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	dl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dl | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dl | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19773928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ee = m.G0
	v = ee - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	dk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dk | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dk | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19773944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
an:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 17179869184
	aW = l4
	x = bx
	aX = dz
	T = 4
	aY = dB
ap:
	if aY != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
R:
	u = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if u == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = -1
	if uint32(l4) < uint32(u) {
		goto ar
	}
	am = u
as:
	O = u + bn
	P = l4 + bn
	bo = am
at:
	if uint32(u) <= uint32(O) {
		goto al
	}
	if uint32(l3) <= uint32(P) {
		goto am
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bm+O))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2+P))))
	if do != dp {
		goto B
	}
	aN = -1
	aO = bo + aN
	if aO != 0 {
		O = O + aN
		P = P + aN
		bo = aO
		goto at
	}
	e = u - am
	if uint32(u) <= uint32(l4) {
		goto ak
	}
	k = Fn12723(m, e)
	a = m.M
	if k == 0 {
		goto an
	}
	if e == 0 {
		goto au
	}
	base.MemoryCopy(m, k, bm, e)
au:
	Q = b + 40
	if e == 0 {
		goto C
	}
	bp = e + -7
	if uint32(e) < uint32(bp) {
		goto av
	}
	aP = bp
aw:
	l = 0
ax:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	ao = base.I32_extend8_s(an)
	if ao < 0 {
		goto ay
	}
	if ((k+3)&-4-k-l)&3 != 0 {
		goto az
	}
	if uint32(aP) <= uint32(l) {
		R = l
		goto D
	}
	ap = l
aA:
	bq = k + ap
	dq = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if (dq|dr)&-2139062144 != 0 {
		R = ap
		goto D
	}
	aQ = ap + 8
	if uint32(aQ) < uint32(aP) {
		ap = aQ
		goto aA
	}
	R = aQ
D:
	if uint32(e) <= uint32(R) {
		S = R
		goto r
	}
	ar = R
aB:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(k+ar))))
	if dx < 0 {
		S = ar
		goto r
	}
	bu = ar + 1
	if e != bu {
		ar = bu
		goto aB
	}
C:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = Fn12723(m, 52)
	a = m.M
	if bv == 0 {
		goto ao
	}
	bw = 1
	n = bv
	a3 = e
	ay = bw
	bY = dy ^ bw
	bZ = k
	goto A
ar:
	am = l4
	goto as
av:
	aP = 0
	goto aw
r:
	if uint32(S) < uint32(e) {
		l = S
		goto ax
	}
	goto C
az:
	S = l + 1
	goto r
ay:
	s = 1103806595072
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[167]))))
	switch ds + -2 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
		d = s
	}
a:
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = d | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto aC
u:
	S = aV + 1
	goto r
s:
	aU = l + 2
	if uint32(e) <= uint32(aU) {
		d = 0
		goto a
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(k+aU))))
	if dw <= -65 {
		aV = aU
		goto u
	}
	d = 2203318222848
	goto a
aG:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(k+bs))))
	switch an + -240 {
	case 0:
		goto aH
	default:
	case 4:
		goto aI
	}
	if 2 < uint32((ao+15)&255) {
		d = s
		goto a
	}
	if aS < -64 {
		goto v
	}
	d = s
	goto a
aJ:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(k+br))))
	switch an + -224 {
	case 0:
		goto aK
	default:
	case 13:
		goto aL
	}
	if uint32((ao+31)&255) < 12 {
		goto aM
	}
	if ao&-2 != -18 {
		d = s
		goto a
	}
	if aq < -64 {
		goto s
	}
	d = s
	goto a
aN:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(k+aR))))
	if -65 < dt {
		d = s
		goto a
	}
	aV = aR
	goto u
aF:
	bs = l + 1
	if uint32(bs) < uint32(e) {
		goto aG
	}
	d = 0
	goto a
aE:
	br = l + 1
	if uint32(br) < uint32(e) {
		goto aJ
	}
	d = 0
	goto a
aD:
	aR = l + 1
	if uint32(aR) < uint32(e) {
		goto aN
	}
	d = 0
	goto a
aL:
	if -97 < aq {
		d = s
		goto a
	}
	goto s
aK:
	if aq&-32 == -96 {
		goto s
	}
	d = s
	goto a
aM:
	if aq < -64 {
		goto s
	}
	d = s
	goto a
v:
	bt = l + 2
	if uint32(bt) < uint32(e) {
		goto aO
	}
	d = 0
	goto a
aI:
	if -113 < aS {
		d = s
		goto a
	}
	goto v
aH:
	if uint32((aS+112)&255) < 48 {
		goto v
	}
	d = s
	goto a
aO:
	du = int32(*(*int8)(unsafe.Add(a, uint32(k+bt))))
	if !(du <= -65) {
		d = 2203318222848
		goto a
	}
	aT = l + 3
	if uint32(e) <= uint32(aT) {
		d = 0
		goto a
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(k+aT))))
	if dv < -64 {
		aV = aT
		goto u
	}
	d = 3302829850624
	goto a
aq:
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn11679(m, b+40, by, l2, l3, aW)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dC == -1 {
		goto aP
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dD
	fT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == aW {
		goto aQ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dE == 0 {
		goto aR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != dF {
		a2 = T
		goto E
	}
	as = b + 28
	dG = m.G0
	y = dG - 16
	m.G0 = y
	a0 = 4
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bA = bz << 1
	if uint32(a0) < uint32(bA) {
		goto aS
	}
	a1 = a0
aT:
	Fn12063(m, y+a0, bz, dH, a1, 4, 28)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dI != 1 {
		goto aU
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, dJ, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bU = 0
	bV = aX - base.B2i32(aX != bU)
	Z = aY + -1
	if aZ == bU {
		goto U
	}
	aW = aZ
	x = z
	aX = bV
	T = Y
	aY = Z
	goto ap
aR:
	i = b + 72
	Fn11599(m, i)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	switch d1 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	case 6:
		goto aZ
	case 7:
		goto a0
	}
k:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn12726(m, ed)
	a = m.M
	z = x
	Y = T
	goto F
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	h = b + 72
	Fn11599(m, h)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	switch dO {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	case 4:
		goto a3
	case 5:
		goto a4
	case 6:
		goto a5
	case 7:
		goto a6
	}
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn12726(m, d0)
	a = m.M
	goto t
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
E:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	at = a2 + x*28
	fY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(at))) = fY
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = dN
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = fX
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = fW
	bB = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	z = bB
	Y = a2
	goto F
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = dM
	goto E
aS:
	a1 = bA
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dL
	m.G0 = y + 16
	goto a7
c:
	Fn12725(m, E)
	a = m.M
	goto l
a5:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bI == 0 {
		goto a8
	}
	bJ = bI
	V = bH
a9:
	Fn11599(m, V)
	a = m.M
	Fn11600(m, V)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(V+24)))
	Fn12725(m, dY)
	a = m.M
	bK = bJ + -1
	if bK != 0 {
		bJ = bK
		V = V + 28
		goto a9
	}
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dZ == 0 {
		goto l
	}
	E = bH
	goto c
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bG == 0 {
		goto G
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dW == 0 {
		goto G
	}
	Fn12725(m, bG)
	a = m.M
G:
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn11599(m, av)
	a = m.M
	Fn11600(m, av)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(av)+24))
	Fn12725(m, dX)
	a = m.M
	E = av
	goto c
a3:
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn11599(m, au)
	a = m.M
	Fn11600(m, au)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(au)+24))
	Fn12725(m, dV)
	a = m.M
	E = au
	goto c
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dT == 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = dU
	goto c
a1:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dR == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = dS
	goto c
a6:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bD == 0 {
		goto ba
	}
	bE = bD
	U = bC
bb:
	Fn11599(m, U)
	a = m.M
	Fn11600(m, U)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(U+24)))
	Fn12725(m, dP)
	a = m.M
	bF = bE + -1
	if bF != 0 {
		bE = bF
		U = U + 28
		goto bb
	}
ba:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dQ == 0 {
		goto l
	}
	E = bC
	goto c
d:
	Fn12725(m, F)
	a = m.M
	goto k
aZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bR == 0 {
		goto bc
	}
	bS = bR
	X = bQ
bd:
	Fn11599(m, X)
	a = m.M
	Fn11600(m, X)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Fn12725(m, eb)
	a = m.M
	bT = bS + -1
	if bT != 0 {
		bS = bT
		X = X + 28
		goto bd
	}
bc:
	ec = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ec == 0 {
		goto k
	}
	F = bQ
	goto d
aY:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bP == 0 {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if d9 == 0 {
		goto H
	}
	Fn12725(m, bP)
	a = m.M
H:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn11599(m, ax)
	a = m.M
	Fn11600(m, ax)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	Fn12725(m, ea)
	a = m.M
	F = ax
	goto d
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn11599(m, aw)
	a = m.M
	Fn11600(m, aw)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	Fn12725(m, d8)
	a = m.M
	F = aw
	goto d
aW:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d6 == 0 {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = d7
	goto d
aV:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d4 == 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = d5
	goto d
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bM == 0 {
		goto be
	}
	bN = bM
	W = bL
bf:
	Fn11599(m, W)
	a = m.M
	Fn11600(m, W)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(W+24)))
	Fn12725(m, d2)
	a = m.M
	bO = bN + -1
	if bO != 0 {
		bN = bO
		W = W + 28
		goto bf
	}
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d3 == 0 {
		goto k
	}
	F = bL
	goto d
ai:
	eg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = t * 28
	A = Fn12723(m, b0)
	a = m.M
	if A == 0 {
		goto bg
	}
	aa = 0
	b1 = t
bh:
	if t*28 == aa {
		goto bi
	}
	Fn11894(m, b+40, eg+aa)
	a = m.M
	az = A + aa
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eh
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(az))) = f1
	b2 = b1 + -1
	if b2 != 0 {
		aa = aa + 28
		b1 = b2
		goto bh
	}
bi:
	c = t*28 + A + -28
	a5 = l4
	b3 = t
bj:
	Fn11679(m, b+40, c, l2, l3, a5)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ei == -1 {
		goto bk
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ej
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = f4
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA != a5 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn11599(m, b)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ek {
	default:
	case 1:
		goto bm
	case 2:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	}
m:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12726(m, ew)
	a = m.M
bs:
	f = A
	cd = t
bt:
	Fn11599(m, f)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	switch ex {
	default:
	case 1:
		goto bu
	case 2:
		goto bv
	case 4:
		goto bw
	case 5:
		goto bx
	case 6:
		goto by
	case 7:
		goto bz
	}
n:
	eJ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	Fn12726(m, eJ)
	a = m.M
	cn = cd + -1
	if cn != 0 {
		f = f + 28
		cd = cn
		goto bt
	}
	Fn12726(m, A)
	a = m.M
	goto b
bg:
	Fn8571(m, 4, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	a6 = aA
	a7 = A
	goto z
bl:
	Fn11599(m, c)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	switch eK {
	default:
	case 1:
		goto bB
	case 2:
		goto bC
	case 4:
		goto bD
	case 5:
		goto bE
	case 6:
		goto bF
	case 7:
		goto bG
	}
o:
	cx = c + 24
	eW = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn12726(m, eW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cx))) = eX
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f7
	if aA != 0 {
		goto bH
	}
	a6 = 0
	a7 = A
	goto z
bk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto bs
e:
	Fn12725(m, G)
	a = m.M
	goto m
bq:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ca == 0 {
		goto bI
	}
	cb = ca
	ac = b9
bJ:
	Fn11599(m, ac)
	a = m.M
	Fn11600(m, ac)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	Fn12725(m, eu)
	a = m.M
	cc = cb + -1
	if cc != 0 {
		cb = cc
		ac = ac + 28
		goto bJ
	}
bI:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ev == 0 {
		goto m
	}
	G = b9
	goto e
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b8 == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if es == 0 {
		goto I
	}
	Fn12725(m, b8)
	a = m.M
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11599(m, aC)
	a = m.M
	Fn11600(m, aC)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	Fn12725(m, et)
	a = m.M
	G = aC
	goto e
bo:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11599(m, aB)
	a = m.M
	Fn11600(m, aB)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	Fn12725(m, er)
	a = m.M
	G = aB
	goto e
bn:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ep == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = eq
	goto e
bm:
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if en == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = eo
	goto e
br:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b5 == 0 {
		goto bK
	}
	b6 = b5
	ab = b4
bL:
	Fn11599(m, ab)
	a = m.M
	Fn11600(m, ab)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	Fn12725(m, el)
	a = m.M
	b7 = b6 + -1
	if b7 != 0 {
		b6 = b7
		ab = ab + 28
		goto bL
	}
bK:
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if em == 0 {
		goto m
	}
	G = b4
	goto e
f:
	Fn12725(m, H)
	a = m.M
	goto n
by:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ck == 0 {
		goto bM
	}
	cl = ck
	ae = cj
bN:
	Fn11599(m, ae)
	a = m.M
	Fn11600(m, ae)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	Fn12725(m, eH)
	a = m.M
	cm = cl + -1
	if cm != 0 {
		cl = cm
		ae = ae + 28
		goto bN
	}
bM:
	eI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eI == 0 {
		goto n
	}
	H = cj
	goto f
bx:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ci == 0 {
		goto J
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if eF == 0 {
		goto J
	}
	Fn12725(m, ci)
	a = m.M
J:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn11599(m, aE)
	a = m.M
	Fn11600(m, aE)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	Fn12725(m, eG)
	a = m.M
	H = aE
	goto f
bw:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn11599(m, aD)
	a = m.M
	Fn11600(m, aD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	Fn12725(m, eE)
	a = m.M
	H = aD
	goto f
bv:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = eD
	goto f
bu:
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eA == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = eB
	goto f
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cf == 0 {
		goto bO
	}
	cg = cf
	ad = ce
bP:
	Fn11599(m, ad)
	a = m.M
	Fn11600(m, ad)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	Fn12725(m, ey)
	a = m.M
	ch = cg + -1
	if ch != 0 {
		cg = ch
		ad = ad + 28
		goto bP
	}
bO:
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ez == 0 {
		goto n
	}
	H = ce
	goto f
g:
	Fn12725(m, I)
	a = m.M
	goto o
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu == 0 {
		goto bQ
	}
	cv = cu
	ag = ct
bR:
	Fn11599(m, ag)
	a = m.M
	Fn11600(m, ag)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	Fn12725(m, eU)
	a = m.M
	cw = cv + -1
	if cw != 0 {
		cv = cw
		ag = ag + 28
		goto bR
	}
bQ:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eV == 0 {
		goto o
	}
	I = ct
	goto g
bE:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs == 0 {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eS == 0 {
		goto K
	}
	Fn12725(m, cs)
	a = m.M
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11599(m, aG)
	a = m.M
	Fn11600(m, aG)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	Fn12725(m, eT)
	a = m.M
	I = aG
	goto g
bD:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11599(m, aF)
	a = m.M
	Fn11600(m, aF)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	Fn12725(m, eR)
	a = m.M
	I = aF
	goto g
bC:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eP == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = eQ
	goto g
bB:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eN == 0 {
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = eO
	goto g
bG:
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cp == 0 {
		goto bS
	}
	cq = cp
	af = co
bT:
	Fn11599(m, af)
	a = m.M
	Fn11600(m, af)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(af+24)))
	Fn12725(m, eL)
	a = m.M
	cr = cq + -1
	if cr != 0 {
		cq = cr
		af = af + 28
		goto bT
	}
bS:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eM == 0 {
		goto o
	}
	I = co
	goto g
bH:
	cy = b3 + -1
	if cy != 0 {
		c = c + -28
		a5 = aA
		b3 = cy
		goto bj
	}
	goto bA
h:
	Fn12725(m, J)
	a = m.M
	goto j
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cG == 0 {
		goto bU
	}
	cH = cG
	ai = cF
bV:
	Fn11599(m, ai)
	a = m.M
	Fn11600(m, ai)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	Fn12725(m, e9)
	a = m.M
	cI = cH + -1
	if cI != 0 {
		cH = cI
		ai = ai + 28
		goto bV
	}
bU:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fa == 0 {
		goto j
	}
	J = cF
	goto h
af:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cE == 0 {
		goto L
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if e7 == 0 {
		goto L
	}
	Fn12725(m, cE)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn11599(m, aI)
	a = m.M
	Fn11600(m, aI)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	Fn12725(m, e8)
	a = m.M
	J = aI
	goto h
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn11599(m, aH)
	a = m.M
	Fn11600(m, aH)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	Fn12725(m, e6)
	a = m.M
	J = aH
	goto h
ad:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e4 == 0 {
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = e5
	goto h
ac:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e2 == 0 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = e3
	goto h
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cB == 0 {
		goto bW
	}
	cC = cB
	ah = cA
bX:
	Fn11599(m, ah)
	a = m.M
	Fn11600(m, ah)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	Fn12725(m, e0)
	a = m.M
	cD = cC + -1
	if cD != 0 {
		cC = cD
		ah = ah + 28
		goto bX
	}
bW:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e1 == 0 {
		goto j
	}
	J = cA
	goto h
M:
	cT = int32(uint32(z) >> 1)
	if cT == 0 {
		C = z
		bd = Y
		goto bY
	}
	cU = cT
	bb = 0
	bc = z*28 + -28
bZ:
	K = Y + bb
	cV = 8
	cW = K + cV
	gg = *(*int64)(unsafe.Add(a, uint32(cW)))
	L = Y + bc
	cX = L + cV
	gh = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = gh
	*(*int64)(unsafe.Add(a, uint32(cX))) = gg
	cY = 20
	fr = *(*int32)(unsafe.Add(a, uint32(L+cY)))
	cZ = 16
	c0 = L + cZ
	fs = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = K + cZ
	gi = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(K)))
	gk = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(K))) = gk
	*(*int64)(unsafe.Add(a, uint32(L))) = gj
	*(*int32)(unsafe.Add(a, uint32(c1))) = fs
	*(*int32)(unsafe.Add(a, uint32(K+cY))) = fr
	c2 = 24
	c3 = L + c2
	ft = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = K + c2
	fu = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = fu
	*(*int32)(unsafe.Add(a, uint32(c4))) = ft
	c5 = cU + -1
	if c5 != 0 {
		cU = c5
		bb = bb + 28
		bc = bc + -28
		goto bZ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = fv
	bd = fw
bY:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(C) <= uint32(ba-aj) {
		goto b0
	}
	aJ = b + 100
	fy = m.G0
	D = fy - 16
	m.G0 = D
	be = C + aj
	if uint32(C) <= uint32(be) {
		goto b1
	}
	c6 = 0
	Fn8633(m, c6, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = fq
	gd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(B))) = gf
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	aj = cS
	goto M
Y:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	fp = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fp
	ga = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gc
	Fn12725(m, o)
	a = m.M
	goto y
b4:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	if fl != 1 {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fm == 1 {
		goto b3
	}
	goto q
W:
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	if fi != 1 {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fj != 0 {
		goto q
	}
	r = Fn12722(m, 52)
	a = m.M
	if r == 0 {
		goto b4
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = bk
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cO
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(r))) = dm
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = bk
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = bk
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = a9
	*(*uint8)(unsafe.Add(a, uint32(r)+50)) = uint8(a9)
	*(*uint16)(unsafe.Add(a, uint32(r)+48)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	Fn11599(m, o)
	a = m.M
	Fn11600(m, o)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(o)+24))
	Fn12725(m, fk)
	a = m.M
	Fn12725(m, o)
	a = m.M
	goto y
Z:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	cR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cR != 0 {
		goto b2
	}
	aj = cQ
	goto M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi + C
	if fx != 0 {
		Fn12726(m, bd)
		a = m.M
	}
	Fn11642(m, l0, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if cR != 0 {
		goto b
	}
	j = b + 40
	Fn11599(m, j)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	switch fG {
	default:
	case 1:
		goto b5
	case 2:
		goto b6
	case 4:
		goto b7
	case 5:
		goto b8
	case 6:
		goto b9
	case 7:
		goto ca
	}
p:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12726(m, fS)
	a = m.M
	goto b
N:
	da = C * 28
	if da == 0 {
		bi = aK
		goto w
	}
	base.MemoryCopy(m, c9+aK*28, bd, da)
	bi = aK
	goto w
b0:
	if C == 0 {
		bi = aj
		goto w
	}
	aK = aj
	c9 = B
	goto N
cb:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aK = fF
	c9 = fE
	goto N
b1:
	bf = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c8 = c7 << 1
	if uint32(be) < uint32(c8) {
		goto cc
	}
	bg = be
cd:
	if uint32(bg) < uint32(bf) {
		goto ce
	}
	bh = bg
cf:
	Fn11529(m, D+bf, c7, fz, bh, 4, 28)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fA != 1 {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, fB, fC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	bg = c8
	goto cd
ce:
	bh = bf
	goto cf
cg:
	fD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fD
	m.G0 = D + 16
	goto cb
i:
	Fn12725(m, N)
	a = m.M
	goto p
b9:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dh == 0 {
		goto ch
	}
	di = dh
	al = dg
ci:
	Fn11599(m, al)
	a = m.M
	Fn11600(m, al)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(al+24)))
	Fn12725(m, fQ)
	a = m.M
	dj = di + -1
	if dj != 0 {
		di = dj
		al = al + 28
		goto ci
	}
ch:
	fR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fR == 0 {
		goto p
	}
	N = dg
	goto i
b8:
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if df == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fO == 0 {
		goto O
	}
	Fn12725(m, df)
	a = m.M
O:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn11599(m, aM)
	a = m.M
	Fn11600(m, aM)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	Fn12725(m, fP)
	a = m.M
	N = aM
	goto i
b7:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11599(m, aL)
	a = m.M
	Fn11600(m, aL)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	Fn12725(m, fN)
	a = m.M
	N = aL
	goto i
b6:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fL == 0 {
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = fM
	goto i
b5:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fJ == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = fK
	goto i
ca:
	db = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dc == 0 {
		goto cj
	}
	dd = dc
	ak = db
ck:
	Fn11599(m, ak)
	a = m.M
	Fn11600(m, ak)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	Fn12725(m, fH)
	a = m.M
	de = dd + -1
	if de != 0 {
		dd = de
		ak = ak + 28
		goto ck
	}
cj:
	fI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fI == 0 {
		goto p
	}
	N = db
	goto i
}
func Fn12085(m *base.Module, l0 int32) {
	a := m.M
	var av, B, C, D, b, aw, E, F, G, k, ax, H, ay, az, aA, aB int32
	var aC, t, aD, I, aE, u, aF, J, K, L, l, aG, N, aH, f, aI int32
	var O, aJ, aK, aL, aM, aN, d, aO, P, Q, R, n, aP, S, aQ, aR int32
	var aS, aT, aU, v, aV, T, aW, w, aX, U, V, W, o, aY, X, aZ int32
	var g, a0, Y, a1, e, a2, Z, aa, ab, p, a3, ac, a4, a5, a6, a7 int32
	var a8, x, a9, ad, ba, y, bb, ae, af, ag, q, bc, ah, bd, h, be int32
	var ai, aj, ak, c, bf, al, am, an, r, bg, ao, bh, bi, bj, bk, bl int32
	var z, bm, ap, bn, A, bo, aq, ar, as, s, bp, at, bq, i, br, au int32
	var bs, j int32
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
f:
	return
a:
	Fn12726(m, j)
	a = m.M
	goto f
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto u
	}
	ak = aj
	c = ai
v:
	Fn11599(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bf {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn12726(m, br)
	a = m.M
	au = ak + -1
	if au != 0 {
		ak = au
		c = c + 28
		goto v
	}
u:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bs == 0 {
		goto f
	}
	j = ai
	goto a
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 != 0 {
		Fn12726(m, Y)
		a = m.M
	}
C:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11599(m, e)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a2 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
h:
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn12726(m, be)
	a = m.M
	j = e
	goto a
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11599(m, d)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn12726(m, a0)
	a = m.M
	j = d
	goto a
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = aN
	goto a
o:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = aL
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto P
	}
	D = C
	b = B
Q:
	Fn11599(m, b)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aw {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn12726(m, aI)
	a = m.M
	O = D + -1
	if O != 0 {
		D = O
		b = b + 28
		goto Q
	}
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aJ == 0 {
		goto f
	}
	j = B
	goto a
b:
	Fn12725(m, f)
	a = m.M
	goto j
V:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto X
	}
	L = K
	l = J
Y:
	Fn11599(m, l)
	a = m.M
	Fn12085(m, l)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l+24)))
	Fn12725(m, aG)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		l = l + 28
		goto Y
	}
X:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH == 0 {
		goto j
	}
	f = J
	goto b
U:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aE == 0 {
		goto k
	}
	Fn12725(m, I)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11599(m, u)
	a = m.M
	Fn12085(m, u)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	Fn12725(m, aF)
	a = m.M
	f = u
	goto b
T:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11599(m, t)
	a = m.M
	Fn12085(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn12725(m, aD)
	a = m.M
	f = t
	goto b
S:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aC
	goto b
R:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aA
	goto b
W:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto Z
	}
	G = F
	k = E
aa:
	Fn11599(m, k)
	a = m.M
	Fn12085(m, k)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn12725(m, ax)
	a = m.M
	H = G + -1
	if H != 0 {
		G = H
		k = k + 28
		goto aa
	}
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto j
	}
	f = E
	goto b
c:
	Fn12725(m, g)
	a = m.M
	goto i
N:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 0 {
		goto ab
	}
	W = V
	o = U
ac:
	Fn11599(m, o)
	a = m.M
	Fn12085(m, o)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(o+24)))
	Fn12725(m, aY)
	a = m.M
	X = W + -1
	if X != 0 {
		W = X
		o = o + 28
		goto ac
	}
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ == 0 {
		goto i
	}
	g = U
	goto c
M:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aW == 0 {
		goto l
	}
	Fn12725(m, T)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11599(m, w)
	a = m.M
	Fn12085(m, w)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(w)+24))
	Fn12725(m, aX)
	a = m.M
	g = w
	goto c
L:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11599(m, v)
	a = m.M
	Fn12085(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)+24))
	Fn12725(m, aV)
	a = m.M
	g = v
	goto c
K:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = aU
	goto c
J:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aS
	goto c
O:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q == 0 {
		goto ad
	}
	R = Q
	n = P
ae:
	Fn11599(m, n)
	a = m.M
	Fn12085(m, n)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(n+24)))
	Fn12725(m, aP)
	a = m.M
	S = R + -1
	if S != 0 {
		R = S
		n = n + 28
		goto ae
	}
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ == 0 {
		goto i
	}
	g = P
	goto c
d:
	Fn12725(m, h)
	a = m.M
	goto h
H:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af == 0 {
		goto af
	}
	ag = af
	q = ae
ag:
	Fn11599(m, q)
	a = m.M
	Fn12085(m, q)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q+24)))
	Fn12725(m, bc)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		ag = ah
		q = q + 28
		goto ag
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd == 0 {
		goto h
	}
	h = ae
	goto d
G:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ba == 0 {
		goto m
	}
	Fn12725(m, ad)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11599(m, y)
	a = m.M
	Fn12085(m, y)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Fn12725(m, bb)
	a = m.M
	h = y
	goto d
F:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11599(m, x)
	a = m.M
	Fn12085(m, x)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	Fn12725(m, a9)
	a = m.M
	h = x
	goto d
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a8
	goto d
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = a6
	goto d
I:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == 0 {
		goto ah
	}
	ab = aa
	p = Z
ai:
	Fn11599(m, p)
	a = m.M
	Fn12085(m, p)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	Fn12725(m, a3)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		ab = ac
		p = p + 28
		goto ai
	}
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a4 == 0 {
		goto h
	}
	h = Z
	goto d
e:
	Fn12725(m, i)
	a = m.M
	goto g
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		goto aj
	}
	as = ar
	s = aq
ak:
	Fn11599(m, s)
	a = m.M
	Fn12085(m, s)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(s+24)))
	Fn12725(m, bp)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		s = s + 28
		goto ak
	}
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq == 0 {
		goto g
	}
	i = aq
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bn == 0 {
		goto n
	}
	Fn12725(m, ap)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11599(m, A)
	a = m.M
	Fn12085(m, A)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Fn12725(m, bo)
	a = m.M
	i = A
	goto e
y:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11599(m, z)
	a = m.M
	Fn12085(m, z)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Fn12725(m, bm)
	a = m.M
	i = z
	goto e
x:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = bl
	goto e
w:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bj
	goto e
B:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		goto al
	}
	an = am
	r = al
am:
	Fn11599(m, r)
	a = m.M
	Fn12085(m, r)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r+24)))
	Fn12725(m, bg)
	a = m.M
	ao = an + -1
	if ao != 0 {
		an = ao
		r = r + 28
		goto am
	}
al:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bh == 0 {
		goto g
	}
	i = al
	goto e
}
func Fn12092(m *base.Module, l0 int32) {
	a := m.M
	var o, i, I, c, j, p, k, q, r, s, b, t, J, u, v, w int32
	var e, K, x, L, N, O, P, Q, g, R, y, S, h, T, z, A int32
	var B, f, U, C, V, d, W, D, l, E, n, F, G, H int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869188
	I = base.I32_div_u_s(o-i, int32(28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != i {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == k {
		goto d
	}
	q = j * 28
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = 28
	base.MemoryCopy(m, r+k*s, r+p*s, q)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + j
	return
c:
	return
g:
	b = i
	t = I
h:
	Fn11599(m, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	switch J {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn12726(m, W)
	a = m.M
	D = t + -1
	if D != 0 {
		b = b + 28
		t = D
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == n {
		goto e
	}
	F = l * 28
	if F == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 28
	base.MemoryCopy(m, G+n*H, G+E*H, F)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + l
	goto c
a:
	Fn12725(m, d)
	a = m.M
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 0 {
		goto o
	}
	B = A
	f = z
p:
	Fn11599(m, f)
	a = m.M
	Fn12085(m, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f+24)))
	Fn12725(m, U)
	a = m.M
	C = B + -1
	if C != 0 {
		B = C
		f = f + 28
		goto p
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == 0 {
		goto b
	}
	d = z
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		goto f
	}
	Fn12725(m, y)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11599(m, h)
	a = m.M
	Fn12085(m, h)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn12725(m, T)
	a = m.M
	d = h
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11599(m, g)
	a = m.M
	Fn12085(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn12725(m, R)
	a = m.M
	d = g
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Q
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = O
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto q
	}
	w = v
	e = u
r:
	Fn11599(m, e)
	a = m.M
	Fn12085(m, e)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Fn12725(m, K)
	a = m.M
	x = w + -1
	if x != 0 {
		w = x
		e = e + 28
		goto r
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L == 0 {
		goto b
	}
	d = u
	goto a
}
