//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69"
	"math"
	"unsafe"
)

func Fn237(m *base.Module, l0 int32) int32 {
	a := m.M
	var b9, i, ar, as, s, E, at, au, ca, av, aw, ax, ay, cb, az, aA int32
	var cc, cd, ce, aB, cf, cg, aC, t, ch, aD, ci, cj, aE, K, aF, ck int32
	var h, k, aG, aH, cl, cm, aI, u, cn, aJ, co, l, aK, cp, aL, cq int32
	var aM, cr, aN, cs, ct, aO, cu, L, F, c, N, aP, v, G, aQ, aR int32
	var cv, aS, aT, aU, aV, cw, n, cx, j, cy, cz, cA, cB, aW, H, I int32
	var O, aX, cC, cD, cE, P, cF, aY, cG, aZ, a0, a1, cH, cI, cJ, Q int32
	var cK, o, cL, cM, a2, a3, cN, cO, a4, cP, cQ, cR, cS, a5, w, R int32
	var S, cT, T, a6, U, a7, a8, x, a9, ba, cU, cV, cW, cX, cY, cZ int32
	var c0, d, p, c1, bb, c2, bc, c3, bd, c4, V, be, W, X, c5, Y int32
	var bf, Z, bg, bh, y, c6, bi, c7, c8, J, c9, da, db, dc, e, z int32
	var dd, bj, de, bk, df, bl, dg, aa, bm, dh, di, dj, ab, dk, bn, dl int32
	var bo, bp, ac, dm, bq, br, dn, do, dp, ad, dq, bs, dr, bt, bu, ae int32
	var af, ds, ag, bv, ah, bw, bx, A, dt, du, by, dv, dw, bz, bA, dx int32
	var dy, dz, f, B, dA, bB, dB, bC, dC, bD, dD, ai, bE, dE, dF, dG int32
	var aj, dH, bF, dI, bG, bH, ak, bI, dJ, dK, dL, al, dM, bJ, dN, bK int32
	var bL, am, an, dO, ao, bM, ap, bN, bO, C, bP, dP, dQ, dR, dS, dT int32
	var dU, dV, g, bQ, q, dW, bR, dX, bS, dY, bT, dZ, bU, b, bV, bW int32
	var d0, bX, bY, d1, d2, bZ, D, d3, b0, d4, r, b1, d5, b2, d6, b3 int32
	var d7, b4, d8, d9, b5, ea, aq, b6, eb, ec, ed, b7, b8 int32
	b9 = m.G0
	i = b9 - 16
	m.G0 = i
	ar = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as == 4000 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	az = 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if aA != cc {
		aB = aA
		goto E
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = ce
E:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aB<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if aC == 0 {
		goto k
	}
	t = aC
G:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if ch != 1144 {
		goto H
	}
	aD = 8
	ci = *(*int32)(unsafe.Add(a, uint32(t+aD)))
	*(*int32)(unsafe.Add(a, uint32(l0+aD))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(i+az))) = cj
	K = 1
l:
	if K == 0 {
		goto I
	}
	aF = l0 + 88
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck + -1
m:
	ec = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = ec
J:
	m.G0 = i + 16
	return b8
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cb, 16915269)
	a = m.M
	goto j
D:
	E = m.G0
	at = *(*int32)(unsafe.Add(a, uint32(s+788)))
	au = 8192
	if uint32(at+au) < uint32(E) {
		ay = 0
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if ca != 0 {
		aw = 1
		ax = at
		goto L
	}
	Fn3722(m, s)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aw = base.B2i32(uint32(E) <= uint32(av+au))
	ax = av
L:
	ay = aw & base.B2i32(uint32(ax+-16384) <= uint32(E))
K:
	m.G0 = E
	if ay == 0 {
		goto j
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = b7 + -1
	b8 = 0
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ed = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	b7 = ed + -1
	goto n
I:
	h = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = 1144
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	if aI == 0 {
		goto M
	}
	u = aI
N:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if cn == aG {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aJ != 0 {
		u = aJ
		goto N
	}
M:
	co = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, co, 16)
	a = m.M
	if l != 0 {
		goto P
	}
	L = -1
o:
	if L != 0 {
		goto p
	}
	F = l0 + 88
	c = l0 + 60
	N = k
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aP + 1
	if aP == 4000 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto R
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = -1
	goto l
k:
	K = 0
	goto l
H:
	aE = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aE != 0 {
		t = aE
		goto G
	}
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bV + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto m
p:
	b6 = l0 + 88
	eb = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = eb + -1
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = aH
	aO = 8
	cu = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	*(*int32)(unsafe.Add(a, uint32(u+aO))) = cu
	L = 0
	goto o
P:
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(l+aK))) = aH
	cp = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	aL = cp + k<<2
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = 28
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aM)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cr
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aN = 8
	cs = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	*(*int32)(unsafe.Add(a, uint32(l+aN))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(ct+aM))) = l
	L = 0
	goto o
s:
	n = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx != 0 {
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != cy {
		goto S
	}
	cz = Fn64(m, l0)
	a = m.M
	if cz < 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != 0 {
		b = n
		goto a
	}
S:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(cB+j<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	I = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	O = Fn237(m, l0)
	a = m.M
	if O == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aX != cC {
		P = aX
		goto T
	}
	cD = Fn64(m, l0)
	a = m.M
	if cD < 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cE
T:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(cF+P<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cG != 23 {
		aZ = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aZ = aY
V:
	a0 = aZ
W:
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a1 != cH {
		Q = a1
		goto X
	}
	cI = Fn64(m, l0)
	a = m.M
	if cI < 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = cJ
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(cK+Q<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if cL != 1 {
		a5 = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	cM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a2 = Fn759(m, cM)
	a = m.M
	if a2 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
e:
	if w == 0 {
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S+-1 < R {
		x = R
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = S<<2 + cT + -4
	a6 = S
aa:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a7+-4) < 3 {
		goto ab
	}
	if a7 != 0 {
		x = U
		goto u
	}
ab:
	a8 = a6 + -1
	if 0 < a8 {
		T = T + -4
		a6 = a8
		goto aa
	}
	x = U
u:
	if x == 0 {
		b = R
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ba = 20
	cU = *(*int32)(unsafe.Add(a, uint32(x+ba)))
	cV = *(*int32)(unsafe.Add(a, uint32(x+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	if O != 0 {
		goto ac
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cY, 16913400)
	a = m.M
	p = cX
f:
	if p == 0 {
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c1 == 0 {
		b = p
		goto a
	}
ad:
	bb = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(c2+88)))
	if bc == bb {
		bd = bb
		goto ae
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = c3
ae:
	if bd == 0 {
		b = p
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cw, 16915269)
	a = m.M
	goto s
R:
	G = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(G) {
		aV = 0
		goto af
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if cv != 0 {
		aT = 1
		aU = aQ
		goto ag
	}
	Fn3722(m, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aT = base.B2i32(uint32(G) <= uint32(aS+aR))
	aU = aS
ag:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(G))
af:
	m.G0 = G
	if aV == 0 {
		goto s
	}
	goto q
a:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d0 != 0 {
		b7 = bW
		goto n
	}
	if b == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX <= N {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	bY = 1144
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+k<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	if bZ == 0 {
		goto ah
	}
	D = bZ
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d3 == bY {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b0 != 0 {
		D = b0
		goto ai
	}
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn4698(m, d4, 16)
	a = m.M
	if r != 0 {
		goto ak
	}
	aq = -1
v:
	if aq == 0 {
		N = bX
		goto Q
	}
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4 != 0 {
		b = n
		goto a
	}
	V = Fn237(m, l0)
	a = m.M
	if V == 0 {
		goto w
	}
	be = Fn226(m, l0)
	a = m.M
	if be == 0 {
		goto w
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < W {
		y = W
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = X<<2 + c5 + -4
	bf = X
al:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bg+-4) < 3 {
		goto am
	}
	if bg != 0 {
		y = Z
		goto x
	}
am:
	bh = bf + -1
	if 0 < bh {
		Y = Y + -4
		bf = bh
		goto al
	}
	y = Z
x:
	if y == 0 {
		b = W
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	bi = 20
	c7 = *(*int32)(unsafe.Add(a, uint32(y+bi)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	J = Fn3603(m, 1, c8)
	a = m.M
	if J == 0 {
		goto an
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = be
an:
	if J != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
ao:
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V != 0 {
		goto ap
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dc, 16893340)
	a = m.M
	z = db
y:
	if z == 0 {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if dd == 0 {
		b = z
		goto a
	}
aq:
	bj = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if bk == bj {
		bl = bj
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	bl = df
ar:
	if bl != 0 {
		goto b
	}
	b = z
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a0 = 0
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto e
t:
	w = a5
	goto e
Z:
	a3 = Fn75(m, l0, a2)
	a = m.M
	if a3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a4 = 20
	cP = *(*int32)(unsafe.Add(a, uint32(o+a4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+a4)))
	cS = Fn3510(m, a3, 1, cN, cO, cP, cQ, cR)
	a = m.M
	a5 = cS
	goto t
ac:
	if a9 == 0 {
		cZ = 0
		c0 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, c0, 16913361)
		a = m.M
		p = cZ
		goto f
	}
	d = Fn4698(m, cW, 36)
	a = m.M
	if d == 0 {
		p = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	*(*int32)(unsafe.Add(a, uint32(d+32))) = cV
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cU
	*(*int32)(unsafe.Add(a, uint32(d+24))) = H
	*(*int32)(unsafe.Add(a, uint32(d+20))) = I
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(d+4))) = O
	p = d
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg != 0 {
		b = n
		goto a
	}
	aa = Fn237(m, l0)
	a = m.M
	if aa == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bm != dh {
		ab = bm
		goto as
	}
	di = Fn64(m, l0)
	a = m.M
	if di < 0 {
		goto at
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = dj
as:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(dk+ab<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dl != 7 {
		bo = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	bo = bn
au:
	bp = bo
av:
	if bp == 0 {
		goto g
	}
	ac = Fn238(m, l0)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm != 0 {
		goto z
	}
	bq = 8
	br = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if br != dn {
		ad = br
		goto aw
	}
	do = Fn64(m, l0)
	a = m.M
	if do < 0 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = dp
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(dq+ad<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != bq {
		bt = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad + 1
	bt = bs
ay:
	bu = bt
az:
	if bu == 0 {
		goto g
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af+-1 < ae {
		A = ae
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = af<<2 + ds + -4
	bv = af
aA:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(bw+-4) < 3 {
		goto aB
	}
	if bw != 0 {
		A = ah
		goto A
	}
aB:
	bx = bv + -1
	if 0 < bx {
		ag = ag + -4
		bv = bx
		goto aA
	}
	A = ah
A:
	if A == 0 {
		b = ae
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A+24)))
	du = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if ac != 0 {
		goto aC
	}
	by = 0
	bz = by
	bA = by
aD:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aa != 0 {
		goto aE
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dz, 16893340)
	a = m.M
	B = dy
B:
	if B == 0 {
		goto aF
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA == 0 {
		b = B
		goto a
	}
aF:
	bB = 0
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(dB+88)))
	if bC == bB {
		bD = bB
		goto aG
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = dC
aG:
	if bD != 0 {
		goto b
	}
	b = B
	goto a
ap:
	e = Fn4698(m, da, 36)
	a = m.M
	if e == 0 {
		z = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(e+32))) = c6
	*(*int32)(unsafe.Add(a, uint32(e+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = H
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = J
	*(*int32)(unsafe.Add(a, uint32(e+4))) = V
	z = e
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD != 0 {
		b = n
		goto a
	}
	ai = Fn237(m, l0)
	a = m.M
	if ai == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bE != dE {
		aj = bE
		goto aH
	}
	dF = Fn64(m, l0)
	a = m.M
	if dF < 0 {
		goto aI
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = dG
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(dH+aj<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dI != 9 {
		bG = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	bG = bF
aJ:
	bH = bG
aK:
	if bH == 0 {
		goto c
	}
	ak = Fn239(m, l0)
	a = m.M
	if ak == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bI != dJ {
		al = bI
		goto aL
	}
	dK = Fn64(m, l0)
	a = m.M
	if dK < 0 {
		goto aM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = dL
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM+al<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dN != 10 {
		bK = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	bK = bJ
aN:
	bL = bK
aO:
	if bL == 0 {
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an+-1 < am {
		C = am
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = an<<2 + dO + -4
	bM = an
aP:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bN+-4) < 3 {
		goto aQ
	}
	if bN != 0 {
		C = ap
		goto C
	}
aQ:
	bO = bM + -1
	if 0 < bO {
		ao = ao + -4
		bM = bO
		goto aP
	}
	C = ap
C:
	if C == 0 {
		b = am
		goto a
	}
	bP = 20
	dP = *(*int32)(unsafe.Add(a, uint32(C+bP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0+bP)))
	if ai != 0 {
		goto aR
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dT, 16789993)
	a = m.M
	q = dS
h:
	if q == 0 {
		goto aS
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if dW == 0 {
		b = q
		goto a
	}
aS:
	bR = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*int32)(unsafe.Add(a, uint32(dX+88)))
	if bS == bR {
		bT = bR
		goto aT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bT = dY
aT:
	if bT != 0 {
		goto b
	}
	b = q
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = 0
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = 0
	goto az
aC:
	dv = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dw = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bz = dw
	bA = dv
	goto aD
aE:
	f = Fn4698(m, dx, 36)
	a = m.M
	if f == 0 {
		B = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dt
	*(*int32)(unsafe.Add(a, uint32(f+28))) = du
	*(*int32)(unsafe.Add(a, uint32(f+24))) = H
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bA
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bz
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aa
	B = f
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ != 0 {
		b = n
		goto a
	}
	bU = Fn240(m, l0)
	a = m.M
	if bU != 0 {
		b = bU
		goto a
	}
	goto z
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = 0
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = 0
	goto aO
aR:
	if ak == 0 {
		dU = 0
		dV = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dV, 16790033)
		a = m.M
		q = dU
		goto h
	}
	g = Fn4698(m, dR, 36)
	a = m.M
	if g == 0 {
		q = 0
		goto h
	}
	bQ = 24
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dQ
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dP
	*(*int32)(unsafe.Add(a, uint32(g+bQ))) = H
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ai
	q = g
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = b
	b5 = 8
	ea = *(*int32)(unsafe.Add(a, uint32(l0+b5)))
	*(*int32)(unsafe.Add(a, uint32(D+b5))) = ea
	aq = 0
	goto v
ak:
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(r+b1))) = b
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+b1)))
	b2 = d5 + k<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = 28
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+b3)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = d7
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	b4 = 8
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+b4)))
	*(*int32)(unsafe.Add(a, uint32(r+b4))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(d9+b3))) = r
	aq = 0
	goto v
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, U, bk, v, V, i, ap, aq, ar, as, bl, bm, w, bn, bo, bp int32
	var j, at, bq, au, br, av, x, n, y, z, W, X, A, Y, Z, aw int32
	var aa, B, ab, ac, ad, C, ax, ae, ay, az, af, e, o, aA, aB, bs int32
	var aC, D, E, aD, ag, aE, aF, ah, aG, aH, ai, p, q, aI, aJ, F int32
	var G, aK, aL, aM, aN, aO, aP, aQ, H, r, f, s, I, J, K, d int32
	var bt, bu, b, L, bv, bw, bx, by, g, aR, bz, aS, aT, aU, h, aV int32
	var aW, aX, t, aY, bA, k, aj, aZ, N, O, u, a0, a1, a2, a3, bB int32
	var a4, ak, al, am, a5, bC, bD, a6, an, P, a7, a8, ao, a9, ba, bb int32
	var bc, l, Q, bd, R, be, S, bf, T, bg, bh, bi, c int32
	bj = m.G0
	U = bj - 16
	m.G0 = U
	if l3 == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = bk
e:
	i = 0
	ap = Fn4244(m, l1, l2, i, l3, 20152732, i, 1, i, i, U+12)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = ap
	ar = V
m:
	as = 0
	if l2 == as-ar {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bm = m.G0
	w = bm - 16
	m.G0 = w
	bn = Fn1653(m, bl, w+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bo == 0 {
		j = bn
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bp, 16791302)
	a = m.M
	j = -1
o:
	m.G0 = w + 16
	if j != -1 {
		goto p
	}
	at = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if au == at {
		av = at
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = br
q:
	if av == 0 {
		goto r
	}
	c = 0
a:
	m.G0 = U + 16
	return c
l:
	v = 0
	if l1 == v {
		V = v
		goto e
	}
	if uint32(l2) < 2 {
		aq = l1
		ar = v
		goto m
	}
	V = v
	goto e
s:
	a6 = aZ & 3
	if a6 != 0 {
		goto t
	}
	bb = k
	bc = t
u:
	if uint32(k-aj) <= 4294967292 {
		goto v
	}
	c = b
	goto a
b:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bD, 16900343)
	a = m.M
	c = bC
	goto a
c:
	if r^2147483647 < s {
		goto b
	}
	d = r + s
	if -1 < d {
		goto w
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bu, 16907705)
	a = m.M
	c = bt
	goto a
f:
	aQ = 0
	H = aL
	r = aQ
	f = aM
	s = aQ
	I = aN
	J = aO
	K = aP
	goto c
g:
	aH = 0
	ai = ah
	p = aH
	q = aH
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aI != 9 {
		goto y
	}
	F = p
	G = q
h:
	aK = ai + 1
	if aK != ag {
		ai = aK
		p = F
		q = G
		goto x
	}
	H = ag
	r = F
	f = aE
	s = G
	I = aF
	J = ah
	K = aG
	goto c
i:
	az = 0
	af = ae
	e = az
	o = az
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aA == 9 {
		goto A
	}
	if e == 2147483647 {
		goto b
	}
	aB = e + 1
	switch aA + -10 {
	case 0, 3:
		goto B
	default:
		D = aB
		E = o
	}
j:
	aD = af + 1
	if aD != ad {
		af = aD
		e = D
		o = E
		goto z
	}
	H = ad
	r = D
	f = C
	s = E
	I = ax
	J = ae
	K = ay
	goto c
C:
	if j < 1 {
		ag = z
		aE = j
		aF = x
		ah = n
		aG = y
		goto g
	}
	ad = z
	C = j
	ax = x
	ae = n
	ay = y
	goto i
r:
	aw = -1
	aa = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = B + ab
	if uint32(ac) <= uint32(B) {
		aL = ac
		aM = aw
		aN = aa
		aO = B
		aP = ab
		goto f
	}
	ag = ac
	aE = aw
	aF = aa
	ah = B
	aG = ab
	goto g
n:
	W = 8
	X = l0 + 20
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = A + Y
	if uint32(A) < uint32(Z) {
		ad = Z
		C = W
		ax = X
		ae = A
		ay = Y
		goto i
	}
	H = Z
	r = 0
	f = W
	s = as
	I = X
	J = A
	K = Y
	goto c
p:
	x = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = n + y
	if uint32(n) < uint32(z) {
		goto C
	}
	aL = z
	aM = j
	aN = x
	aO = n
	aP = y
	goto f
A:
	bs = base.I32_rem_s(e, C)
	aC = C - bs
	if aC^2147483647 < e {
		goto b
	}
	D = aC + e
	E = o
	goto j
B:
	if 2147483646-e < o {
		goto b
	}
	D = 0
	E = aB + o
	goto j
y:
	if p == 2147483647 {
		goto b
	}
	aJ = p + 1
	switch aI + -10 {
	case 0, 3:
	default:
		F = aJ
		G = q
		goto h
	}
	if 2147483646-p < q {
		goto b
	}
	F = 0
	G = aJ + q
	goto h
w:
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	if -1 < d {
		goto D
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bw, 16907759)
	a = m.M
	h = bv
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		c = L
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		c = L
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = L
	goto a
D:
	if d == 0 {
		h = 20268832
		goto d
	}
	if !(uint32(d) < 2147483631) {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, by, 16928966)
		a = m.M
		h = bx
		goto d
	}
	g = Fn2372(m, d+17)
	a = m.M
	if g == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < aR {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = aR + 1
G:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(bz)
	aT = g
H:
	aU = aT
I:
	h = aU
	goto d
F:
	aS = Fn4137(m)
	a = m.M
	if aS != 0 {
		aT = aS
		goto H
	}
	aU = 0
	goto I
E:
	aX = 16
	t = h + aX
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = t
	aY = 8
	bA = *(*int32)(unsafe.Add(a, uint32(h+aY)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bA
	*(*int32)(unsafe.Add(a, uint32(b+aY))) = d
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(uint32(k) < uint32(H)) {
		c = b
		goto a
	}
	aj = J + K
	aZ = aj - k
	if f < 1 {
		goto s
	}
	N = k
	O = 0
	u = t
	a0 = aZ
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a1 == 9 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a1)
	a2 = 1
	a3 = u + a2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch bB + -10 {
	case 0, 3:
		goto L
	default:
		al = O + a2
		am = a3
	}
k:
	a5 = a0 + -1
	if a5 != 0 {
		N = N + 1
		O = al
		u = am
		a0 = a5
		goto J
	}
	c = b
	goto a
K:
	a4 = base.I32_rem_s(O, f)
	ak = f - a4
	if ak == 0 {
		goto M
	}
	base.MemoryFill(m, u, int32(32), ak)
M:
	al = ak + O
	am = u + f - a4
	goto k
L:
	al = 0
	am = a3
	goto k
t:
	an = k
	P = t
	a7 = a6
N:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a8 == 9 {
		ao = P
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a8)
	ao = P + 1
O:
	a9 = an + 1
	ba = a7 + -1
	if ba != 0 {
		an = a9
		P = ao
		a7 = ba
		goto N
	}
	bb = a9
	bc = ao
	goto u
v:
	l = bb
	Q = bc
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bd == 9 {
		R = Q
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bd)
	R = Q + 1
Q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if be == 9 {
		S = R
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(be)
	S = R + 1
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if bf == 9 {
		T = S
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bf)
	T = S + 1
S:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if bg == 9 {
		bh = T
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bg)
	bh = T + 1
T:
	bi = l + 4
	if bi != aj {
		l = bi
		Q = bh
		goto P
	}
	c = b
	goto a
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, az, l, aA, aB, aC, n, K, aD, aE, ag, aF, g, ah, o, aG int32
	var aH, ai, f, p, aI, aJ, q, i, h, b, r, aj, aK, c, L, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, N, ak, al, O, s, am, P int32
	var an, t, aV, j, k, Q, aW, ao, aX, ap, aq, aY, R, u, S, T int32
	var U, v, ar, w, x, aZ, a0, V, y, W, X, Y, z, as, A, B int32
	var a1, Z, C, aa, ab, ac, D, at, E, F, a2, a3, G, au, av, aw int32
	var H, a4, a5, a6, a7, ad, a8, a9, ax, d, e, ba, ay, I, bb, bc int32
	var ae, bd, J int32
	_, _, _ = aF, a0, a3
	af = 0
	az = m.G0
	l = az - 32
	m.G0 = l
	if -1 < l1 {
		goto p
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aB, 17003519)
	a = m.M
	f = aA
i:
	if f == 0 {
		J = af
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if p == 0 {
		q = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aI == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+20)))
	q = aJ
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	i = l0 + l1
	if uint32(i) <= uint32(l0) {
		ay = q
		I = p
		goto r
	}
	h = l0
	b = q
s:
	r = h + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 92 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
u:
	d = r
	e = b + 1
a:
	if uint32(d) < uint32(i) {
		h = d
		b = e
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+256)))
	ay = e
	I = ba
r:
	if I == 0 {
		ae = f
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if bb == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I+20)))
	ae = bc
k:
	bd = Fn744(m, f, ay-ae)
	a = m.M
	J = bd
c:
	m.G0 = l + 32
	return J
p:
	aC = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if K == aC {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = aE + -1
	g = K
x:
	*(*int32)(unsafe.Add(a, uint32(g+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+264))) = af
	*(*int64)(unsafe.Add(a, uint32(g+256))) = 0
	if l1 == 0 {
		ai = g
		goto y
	}
	if uint32(l1) < 257 {
		goto l
	}
	ah = Fn740(m, 0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+256))) = ah
	if ah != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if aG != 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))) = g
m:
	ai = 0
y:
	f = ai
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(g+260))) = l1
	f = g
	goto i
w:
	ag = Fn2362(m, 272)
	a = m.M
	if ag != 0 {
		g = ag
		goto x
	}
	aF = Fn4137(m)
	a = m.M
	goto m
z:
	Fn2365(m, g)
	a = m.M
	goto m
q:
	q = p + 16
	goto j
t:
	if r != i {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aK, 16902221)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if G == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	if av != 0 {
		goto d
	}
	Fn2144(m, G)
	a = m.M
d:
	aw = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	if a4 != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))) = f
	J = aw
	goto c
o:
	if uint32(i) <= uint32(c) {
		d = c
		e = ad
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[9]))))
	if a9&16 != 0 {
		goto C
	}
	ax = c
D:
	d = ax
	e = ad
	goto a
B:
	Fn2365(m, f)
	a = m.M
	J = aw
	goto c
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 != -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
F:
	a7 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	goto u
A:
	c = h + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch L + -10 {
	case 0:
		d = c
		e = b
		goto a
	default:
		goto E
	case 24:
		goto G
	case 29:
		goto H
	case 38, 39, 40, 41, 42, 43, 44, 45:
		goto I
	case 82:
		goto J
	case 87:
		goto K
	case 88:
		goto L
	case 92:
		goto M
	case 100:
		goto N
	case 104:
		goto O
	case 106:
		goto P
	case 108:
		goto Q
	case 110:
	}
	Q = h + 3
	if uint32(i) <= uint32(Q) {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[10]))))
	if 15 < uint32(ao) {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[10]))))
	if 15 < uint32(ap&255) {
		goto e
	}
	aq = 4
	aY = ap | ao<<(uint(aq)%32)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	d = h + aq
	e = b + 1
	goto a
I:
	N = L + -48
	if uint32(i) <= uint32(c) {
		j = c
		k = N
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak&248 != 48 {
		j = c
		k = N
		goto b
	}
	al = 3
	O = N<<(uint(al)%32) + ak + -48
	s = h + al
	if uint32(i) <= uint32(s) {
		j = s
		k = O
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am&248 != 48 {
		j = s
		k = O
		goto b
	}
	P = h + 4
	an = O<<3 + am
	t = an + -48
	if uint32(an) < 304 {
		j = P
		k = t
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aV != -1 {
		j = P
		k = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	j = P
	k = t
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	d = j
	e = b + 1
	goto a
K:
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	d = c
	e = b + 1
	goto a
Q:
	aT = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	d = c
	e = b + 1
	goto a
O:
	aS = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aS)
	d = c
	e = b + 1
	goto a
N:
	aR = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	d = c
	e = b + 1
	goto a
P:
	aQ = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aQ)
	d = c
	e = b + 1
	goto a
M:
	aP = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aP)
	d = c
	e = b + 1
	goto a
L:
	aO = 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	d = c
	e = b + 1
	goto a
G:
	aN = 34
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	d = c
	e = b + 1
	goto a
H:
	aM = 39
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	d = c
	e = b + 1
	goto a
J:
	aL = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	d = c
	e = b + 1
	goto a
e:
	if l2 == 0 {
		goto R
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if u == 0 {
		w = R
		x = u
		goto f
	}
	if u != R&255 {
		w = R
		x = u
		goto f
	}
	S = l2 + 1
	T = 16798101
S:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if v == 0 {
		w = U
		x = v
		goto f
	}
	ar = 1
	if v == U&255 {
		S = S + ar
		T = T + ar
		goto S
	}
	w = U
	x = v
f:
	if x-w&255 != 0 {
		goto T
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l))) = h - l0
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = Fn4103(m, aZ, 16938565, l)
	a = m.M
	goto n
T:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		A = V
		B = y
		goto g
	}
	if y != V&255 {
		A = V
		B = y
		goto g
	}
	W = l2 + 1
	X = 16936859
U:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if z == 0 {
		A = Y
		B = z
		goto g
	}
	as = 1
	if z == Y&255 {
		W = W + as
		X = X + as
		goto U
	}
	A = Y
	B = z
g:
	if B-A&255 == 0 {
		a1 = 63
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
		ad = b + 1
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if C == 0 {
		E = Z
		F = C
		goto h
	}
	if C != Z&255 {
		E = Z
		F = C
		goto h
	}
	aa = l2 + 1
	ab = 16916141
V:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D == 0 {
		E = ac
		F = D
		goto h
	}
	at = 1
	if D == ac&255 {
		aa = aa + at
		ab = ab + at
		goto V
	}
	E = ac
	F = D
h:
	if F-E&255 == 0 {
		ad = b
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l2
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = Fn4103(m, a2, 16848404, l+16)
	a = m.M
	goto n
C:
	ax = Q
	goto D
v:
	ae = I + 16
	goto k
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aF, b, aG, k, L, aH, aI, c, N, aJ, aK, p, q, aL, aM int32
	var O, P, t, l, Q, R, S, T, U, u, V, aN, W, aO, n, X int32
	var v, d, aP, Y, Z, w, x, aa, ab, ac, e, aQ, aR, ad, aS, aT int32
	var y, f, aU, aV, aW, ae, r, s, af, aX, z, ag, aY, A, ah, ai int32
	var B, aj, aZ, ak, C, al, am, D, an, ao, o, a0, ap, aq, ar, as int32
	var E, at, au, av, g, a1, a2, F, aw, a3, a4, G, ax, H, ay, a5 int32
	var a6, az, I, aA, a7, a8, J, aB, aC, a9, K, h, aD, aE, i int32
	j = 0
	aF = m.G0
	b = aF - 16
	m.G0 = b
	aG = Fn2158(m, l0, 20280408, b+12)
	a = m.M
	if aG < j {
		i = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	L = 4
	aH = *(*int32)(unsafe.Add(a, uint32(k+L)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&L == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c != 0 {
		goto m
	}
	n = 20309452
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n == 0 {
		goto n
	}
	if c < 1 {
		goto d
	}
	if N < 1 {
		goto o
	}
	X = 0
	v = X
	d = X
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(aP+v<<2+16)))
	Z = N
	w = l1 + 16
	x = l2
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == Y {
		goto r
	}
	ab = 4
	ac = Z + -1
	if ac != 0 {
		Z = ac
		w = w + ab
		x = x + ab
		goto q
	}
	o = Y
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
s:
	*(*int32)(unsafe.Add(a, uint32(a0+d<<2+16))) = o
	aq = d + 1
t:
	ar = v + 1
	if ar != c {
		v = ar
		d = aq
		goto p
	}
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = Fn504(m, l0, a7)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto g
	}
	Fn2144(m, J)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = a8
	h = a9
h:
	if h == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	i = K
a:
	m.G0 = b + 16
	return i
o:
	if c == 1 {
		ay = 0
		goto u
	}
	av = 0
	g = 20
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a2+g+-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= aw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
w:
	*(*int32)(unsafe.Add(a, uint32(a1+g+-4))) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a4+g)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
x:
	*(*int32)(unsafe.Add(a, uint32(a3+g))) = G
	H = av + 2
	if c&2147483646 != H {
		av = H
		g = g + 8
		goto v
	}
	if c&1 == 0 {
		goto d
	}
	ay = H
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = ay << 2
	I = *(*int32)(unsafe.Add(a, uint32(a6+az+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
y:
	*(*int32)(unsafe.Add(a, uint32(a5+az+16))) = I
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		i = j
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		i = j
		goto a
	}
	Fn2144(m, E)
	a = m.M
	i = j
	goto a
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		K = l0
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
	K = l0
	h = k
	goto h
m:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		n = 0
		goto c
	}
	if 20 < uint32(c) {
		goto z
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	p = aK + c<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == aJ {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aM + -1
	Fn2197(m, q)
	a = m.M
	t = q
A:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	l = t
B:
	Q = c << 2
	if Q == 0 {
		goto C
	}
	base.MemoryFill(m, l+16, int32(0), Q)
C:
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	u = l + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	V = l + -4
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aN&3
	W = R + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	n = l
	goto c
j:
	n = 0
	goto c
D:
	P = Fn4137(m)
	a = m.M
	if P != 0 {
		l = P
		goto B
	}
	goto j
i:
	O = Fn4222(m, 20216096, c)
	a = m.M
	if O != 0 {
		t = O
		goto A
	}
	goto j
z:
	if 536870907 < uint32(c) {
		goto D
	}
	goto i
r:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+108)))
	if aR == 0 {
		o = e
		goto f
	}
	ad = 4
	aS = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&ad == 0 {
		o = e
		goto f
	}
	y = 8
	f = *(*int32)(unsafe.Add(a, uint32(e+y)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+y)))
	aW = Fn2591(m, b+y, f+aV+-1)
	a = m.M
	if aW != 0 {
		goto E
	}
	if f < 1 {
		goto k
	}
	if f == 1 {
		aj = 0
		goto F
	}
	ae = 20
	r = e + ae
	s = d<<2 + ae
	af = 0
G:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(aX+s+-4))) = z
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aY+s))) = A
	ai = 8
	B = af + 2
	if f&2147483646 != B {
		r = r + ai
		s = s + ai
		af = B
		goto G
	}
	if f&1 == 0 {
		goto k
	}
	aj = B
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aj << 2
	C = *(*int32)(unsafe.Add(a, uint32(e+16+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(aZ+d<<2+ak+16))) = C
k:
	am = f + d
	if 0 <= am {
		aq = am
		goto t
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
l:
	i = 0
	goto a
}
func Fn3113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, g, d, h, F, W, o, G, H, p, X, q, I, J, r, Y int32
	var s, K, L, N, t, Z, O, i, e, f, aa, v, z, ab, P, Q int32
	var R, A, B, w, j, k, x, S, ac, T, C, a, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, y, l, D, E, aS, U, V, c int32
	n = l0 + l1<<1
	if l1 < 41 {
		l = l0
		goto d
	}
	g = l2 & 255
	if g == 0 {
		l = l0
		goto d
	}
	d = l0
i:
	h = n - d
	F = 0
	if d&3 == F {
		goto g
	}
	if h == 0 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if W != g&255 {
		goto j
	}
	j = d
	k = h
c:
	x = j
	S = k
k:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ac != g&255 {
		goto l
	}
	C = x
m:
	if C != 0 {
		goto n
	}
	return -1
a:
	return (c - l0) >> 1
o:
	c = a + 80
	goto a
p:
	c = a + 78
	goto a
q:
	c = a + 76
	goto a
r:
	c = a + 74
	goto a
s:
	c = a + 72
	goto a
t:
	c = a + 70
	goto a
u:
	c = a + 68
	goto a
v:
	c = a + 66
	goto a
w:
	c = a + 64
	goto a
x:
	c = a + 62
	goto a
y:
	c = a + 60
	goto a
z:
	c = a + 58
	goto a
A:
	c = a + 56
	goto a
B:
	c = a + 54
	goto a
C:
	c = a + 52
	goto a
D:
	c = a + 50
	goto a
E:
	c = a + 48
	goto a
F:
	c = a + 46
	goto a
G:
	c = a + 44
	goto a
H:
	c = a + 42
	goto a
I:
	c = a + 40
	goto a
J:
	c = a + 38
	goto a
K:
	c = a + 36
	goto a
L:
	c = a + 34
	goto a
M:
	c = a + 32
	goto a
N:
	c = a + 30
	goto a
O:
	c = a + 28
	goto a
P:
	c = a + 26
	goto a
Q:
	c = a + 24
	goto a
R:
	c = a + 22
	goto a
S:
	c = a + 20
	goto a
T:
	c = a + 18
	goto a
U:
	c = a + 16
	goto a
V:
	c = a + 14
	goto a
W:
	c = a + 12
	goto a
X:
	c = a + 10
	goto a
Y:
	c = a + 8
	goto a
Z:
	c = a + 6
	goto a
aa:
	c = a + 4
	goto a
d:
	if uint32(n) <= uint32(l) {
		goto e
	}
	D = l - l0
	E = l
ab:
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if aS != l2 {
		goto ac
	}
	return D >> 1
ad:
	l = y
	goto d
n:
	a = C & -2
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	if ad != l2 {
		goto ae
	}
	return (a - l0) >> 1
f:
	C = 0
	goto m
b:
	if i == 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aa == g&255 {
		B = e
		w = f
		goto h
	}
	if uint32(f) < 4 {
		B = e
		w = f
		goto h
	}
	v = e
	z = f
af:
	ab = *(*int32)(unsafe.Add(b, uint32(v)))
	P = ab ^ g&255*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		j = v
		k = z
		goto c
	}
	R = v + 4
	A = z + -4
	if 3 < uint32(A) {
		v = R
		z = A
		goto af
	}
	B = R
	w = A
h:
	if w == 0 {
		goto f
	}
	j = B
	k = w
	goto c
g:
	i = base.B2i32(h != F)
	e = d
	f = h
	goto b
j:
	o = h + -1
	G = 0
	H = base.B2i32(o != G)
	p = d + 1
	if p&3 == G {
		i = H
		e = p
		f = o
		goto b
	}
	if o == 0 {
		i = H
		e = p
		f = o
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X == g&255 {
		j = p
		k = o
		goto c
	}
	q = h + -2
	I = 0
	J = base.B2i32(q != I)
	r = d + 2
	if r&3 == I {
		i = J
		e = r
		f = q
		goto b
	}
	if q == 0 {
		i = J
		e = r
		f = q
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Y == g&255 {
		j = r
		k = q
		goto c
	}
	s = h + -3
	K = 0
	L = base.B2i32(s != K)
	N = 3
	t = d + N
	if t&N == K {
		i = L
		e = t
		f = s
		goto b
	}
	if s == 0 {
		i = L
		e = t
		f = s
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if Z == g&255 {
		j = t
		k = s
		goto c
	}
	O = h + -4
	i = base.B2i32(O != 0)
	e = d + 4
	f = O
	goto b
l:
	T = S + -1
	if T != 0 {
		x = x + 1
		S = T
		goto k
	}
	goto f
ae:
	u = a + 2
	if u-d <= 80 {
		goto ag
	}
	y = u
ah:
	if 80 < n-y {
		d = y
		goto i
	}
	goto ad
ag:
	if !(82 <= n-u) {
		l = u
		goto d
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(a+2))))
	if ae == l2 {
		c = u
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(b, uint32(a+4))))
	if af == l2 {
		goto aa
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(a+6))))
	if ag == l2 {
		goto Z
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(a+8))))
	if ah == l2 {
		goto Y
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(a+10))))
	if ai == l2 {
		goto X
	}
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(a+12))))
	if aj == l2 {
		goto W
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(a+14))))
	if ak == l2 {
		goto V
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(a+16))))
	if al == l2 {
		goto U
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(a+18))))
	if am == l2 {
		goto T
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a+20))))
	if an == l2 {
		goto S
	}
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a+22))))
	if ao == l2 {
		goto R
	}
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a+24))))
	if ap == l2 {
		goto Q
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a+26))))
	if aq == l2 {
		goto P
	}
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a+28))))
	if ar == l2 {
		goto O
	}
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a+30))))
	if as == l2 {
		goto N
	}
	at = int32(*(*uint16)(unsafe.Add(b, uint32(a+32))))
	if at == l2 {
		goto M
	}
	au = int32(*(*uint16)(unsafe.Add(b, uint32(a+34))))
	if au == l2 {
		goto L
	}
	av = int32(*(*uint16)(unsafe.Add(b, uint32(a+36))))
	if av == l2 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(a+38))))
	if aw == l2 {
		goto J
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(a+40))))
	if ax == l2 {
		goto I
	}
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(a+42))))
	if ay == l2 {
		goto H
	}
	az = int32(*(*uint16)(unsafe.Add(b, uint32(a+44))))
	if az == l2 {
		goto G
	}
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(a+46))))
	if aA == l2 {
		goto F
	}
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(a+48))))
	if aB == l2 {
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(a+50))))
	if aC == l2 {
		goto D
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(a+52))))
	if aD == l2 {
		goto C
	}
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(a+54))))
	if aE == l2 {
		goto B
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(a+56))))
	if aF == l2 {
		goto A
	}
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(a+58))))
	if aG == l2 {
		goto z
	}
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(a+60))))
	if aH == l2 {
		goto y
	}
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(a+62))))
	if aI == l2 {
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(a+64))))
	if aJ == l2 {
		goto w
	}
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(a+66))))
	if aK == l2 {
		goto v
	}
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(a+68))))
	if aL == l2 {
		goto u
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(a+70))))
	if aM == l2 {
		goto t
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(a+72))))
	if aN == l2 {
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(a+74))))
	if aO == l2 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(a+76))))
	if aP == l2 {
		goto q
	}
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(a+78))))
	if aQ == l2 {
		goto p
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(a+80))))
	if aR == l2 {
		goto o
	}
	y = a + 82
	goto ah
e:
	return -1
ac:
	U = 2
	V = E + U
	if uint32(V) < uint32(n) {
		D = D + U
		E = V
		goto ab
	}
	goto e
	goto e
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, cr, cs, ct, cu, B, w, aG, cv, cw, cx, aH, aI, cy, C, aJ int32
	var cz, aK, W, cA, D, E, cB, cC, aL, h, aM, aN, aO, aP, aQ, X int32
	var aR, cD, aS, cE, f, cF, cG, cH, Y, aT, e, Z, cI, F, G, cJ int32
	var cK, x, cL, aU, H, aV, aW, u, cM, aX, aY, aa, ab, aZ, c, a0 int32
	var a1, cN, ac, ad, cO, cP, cQ, a2, a3, cR, ae, I, a4, a5, a6, a7 int32
	var a8, cS, cT, a9, v, ba, bb, bc, cU, n, bd, cV, be, bf, af, bg int32
	var cW, ag, bh, ah, bi, cX, J, ai, bj, bk, bl, bm, o, cY, bn, cZ int32
	var aj, bo, y, bp, c0, p, bq, c1, br, bs, ak, bt, c2, al, bu, am int32
	var bv, c3, K, an, bw, bx, by, bz, q, c4, bA, c5, bB, bC, z, bD int32
	var c6, r, bE, c7, bF, bG, ao, bH, c8, ap, bI, aq, bJ, c9, L, ar int32
	var bK, bL, bM, bN, s, da, db, bO, bP, dc, dd, bQ, de, N, O, df int32
	var dg, bR, i, bS, bT, bU, bV, bW, as, bX, dh, bY, di, at, dj, P int32
	var Q, dk, dl, bZ, j, b0, b1, b2, b3, b4, au, b5, dm, b6, dn, av int32
	var do, R, S, dp, dq, b7, k, b8, b9, ca, cb, cc, aw, cd, dr, ce int32
	var ds, ax, ay, g, cf, cg, ch, ci, az, cj, dt, ck, du, aA, l, aB int32
	var aC, dv, dw, t, d, A, dx, dy, cl, dz, cm, aD, dA, dB, aE, T int32
	var cn, co, dC, dD, aF, U, cp, cq int32
	var dE, dF, dG, dH, dI, dJ, V int64
	_, _, _ = cs, cL, cM
	b = Fn2363(m, 1, 768)
	a = m.M
	if b == 0 {
		cr = *(*int32)(unsafe.Add(a, _consts[0]))
		cs = Fn1132(m, cr)
		a = m.M
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l2
	if l6 == 0 {
		goto z
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b+760))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b+752))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b+744))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b+736))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b+728))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b+720))) = dJ
A:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cu = m.G0
	B = cu - 16
	m.G0 = B
	w = Fn1667(m, l3)
	a = m.M
	if w != 0 {
		goto B
	}
	C = 0
C:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aJ {
		aK = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = cz
D:
	*(*int32)(unsafe.Add(a, uint32(b+720))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	cA = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	if E == cA {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17]))) = cC + -1
	Fn2197(m, E)
	a = m.M
	h = E
F:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+3836)))
	aP = aO + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	X = h + -8
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	aR = h + -4
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ | cD&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aM
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aM
	aS = aN + 3824
	cE = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cE + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	f = h
G:
	if f == 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&2 != 0 {
		goto H
	}
	Fn4147(m, 16960581, 333)
	a = m.M
	Y = -1
I:
	if Y < 1 {
		goto g
	}
	aT = 0
	e = aT
	Z = aT
J:
	if 1029 < uint32(e+5) {
		goto K
	}
	c = e<<4 + 20252432
f:
	if c != 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 == 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b+736))) = 0
a:
	Fn3919(m, b)
	a = m.M
	return -1
z:
	*(*int32)(unsafe.Add(a, uint32(b+760))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+752))) = 0
	goto A
B:
	aG = 12
	cv = *(*int32)(unsafe.Add(a, uint32(ct+aG)))
	cw = Fn1799(m, cv, w, B+aG)
	a = m.M
	if cw != 0 {
		goto M
	}
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, cx, 16782304)
	a = m.M
M:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cy
	goto C
E:
	aL = Fn4220(m, 20190240)
	a = m.M
	if aL != 0 {
		h = aL
		goto F
	}
	Fn1777(m, 20193444)
	a = m.M
	f = 0
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(b+736))) = f
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	a9 = 0
	v = Fn3918(m, cT, 5, 2048, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+740))) = v
	if v == a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+60))))
	if bb&8 == 0 {
		aj = bb
		bo = ba
		y = v
		goto N
	}
	bc = 20277432
	cU = m.G0
	n = cU - 16
	m.G0 = n
	bd = -1
	cV = Fn1799(m, v, bc, n+12)
	a = m.M
	if cV < 0 {
		o = bd
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if be != 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	af = Fn1670(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	if af == 0 {
		o = bd
		goto b
	}
	bg = -1
	cW = Fn1807(m, v, bc, af)
	a = m.M
	if bg < cW {
		J = bf
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		o = bg
		goto b
	}
	ah = -1
	bi = bh + ah
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	if bi == 0 {
		bl = ag
		bm = ah
		goto k
	}
	o = ah
b:
	m.G0 = n + 16
	if o < 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+740)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bn+60))))
	aj = cZ
	bo = bn
	y = cY
N:
	if aj&16 == 0 {
		bB = aj
		bC = bo
		z = y
		goto P
	}
	bp = 20277540
	c0 = m.G0
	p = c0 - 16
	m.G0 = p
	bq = -1
	c1 = Fn1799(m, y, bp, p+12)
	a = m.M
	if c1 < 0 {
		q = bq
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if br != 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ak = Fn1670(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	if ak == 0 {
		q = bq
		goto c
	}
	bt = -1
	c2 = Fn1807(m, y, bp, ak)
	a = m.M
	if bt < c2 {
		K = bs
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		q = bt
		goto c
	}
	am = -1
	bv = bu + am
	*(*int32)(unsafe.Add(a, uint32(al))) = bv
	if bv == 0 {
		by = al
		bz = am
		goto m
	}
	q = am
c:
	m.G0 = p + 16
	if q < 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+740)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bA+60))))
	bB = c5
	bC = bA
	z = c4
P:
	if bB&1024 == 0 {
		bO = bC
		bP = z
		goto R
	}
	bD = 20277648
	c6 = m.G0
	r = c6 - 16
	m.G0 = r
	bE = -1
	c7 = Fn1799(m, z, bD, r+12)
	a = m.M
	if c7 < 0 {
		s = bE
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bF != 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ao = Fn1670(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	if ao == 0 {
		s = bE
		goto d
	}
	bH = -1
	c8 = Fn1807(m, z, bD, ao)
	a = m.M
	if bH < c8 {
		L = bG
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		s = bH
		goto d
	}
	aq = -1
	bJ = bI + aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ
	if bJ == 0 {
		bM = ap
		bN = aq
		goto o
	}
	s = aq
d:
	m.G0 = r + 16
	if s < 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b+740)))
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = db
	bP = da
R:
	dc = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	bQ = Fn3918(m, dc, 4, 64, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+744))) = bQ
	if bQ == 0 {
		goto a
	}
	de = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	if O == de {
		goto T
	}
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))) = dg + -1
	Fn2197(m, O)
	a = m.M
	i = O
U:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+3836)))
	bV = bU + 4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	as = i + -8
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	bX = i + -4
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW | dh&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bS
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bS
	bY = bT + 3824
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = di + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV))) = as
	at = i
V:
	*(*int32)(unsafe.Add(a, uint32(b+748))) = at
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+764))) = l4
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	dj = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	if Q == dj {
		goto W
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17]))) = dl + -1
	Fn2197(m, Q)
	a = m.M
	j = Q
X:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+3836)))
	b3 = b2 + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = j + -8
	*(*int32)(unsafe.Add(a, uint32(b4))) = au
	b5 = j + -4
	dm = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 | dm&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = b0
	b6 = b1 + 3824
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3))) = au
	av = j
Y:
	*(*int32)(unsafe.Add(a, uint32(b+728))) = av
	if av == 0 {
		goto a
	}
	do = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	if S == do {
		goto Z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16]))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17]))) = dq + -1
	Fn2197(m, S)
	a = m.M
	k = S
aa:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+3836)))
	cb = ca + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aw = k + -8
	*(*int32)(unsafe.Add(a, uint32(cc))) = aw
	cd = k + -4
	dr = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc | dr&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = b8
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b8
	ce = b9 + 3824
	ds = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ds + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb))) = aw
	ax = k
ab:
	*(*int32)(unsafe.Add(a, uint32(b+732))) = ax
	if ax == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	if l2 != 1 {
		goto ac
	}
	ay = 0
	g = Fn2624(m, 20213584, ay)
	a = m.M
	if g == ay {
		aA = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+3836)))
	ch = cg + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	az = g + -8
	*(*int32)(unsafe.Add(a, uint32(ci))) = az
	cj = g + -4
	dt = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci | dt&3
	ck = cf + 3824
	du = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch))) = az
	aA = g
ad:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aA
	if aA == 0 {
		goto a
	}
ae:
	l = Fn4220(m, 20237760)
	a = m.M
	if l == 0 {
		goto af
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l+32))) = V
	*(*int64)(unsafe.Add(a, uint32(l+24))) = V
	*(*int64)(unsafe.Add(a, uint32(l+16))) = V
	*(*int64)(unsafe.Add(a, uint32(l+8))) = V
	Fn4215(m, l)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	if l == 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aC == aB {
		aF = l5
		goto p
	}
	if aC != 0 {
		goto ag
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dw, 16865333)
	a = m.M
	d = dv
q:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+84)))
	if dy&33554432 == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(A+16)))
	cm = A + 8
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if dz <= aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = aD + 1
	dA = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(dA+aD<<2))) = d
	aE = 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < aE {
		goto aj
	}
	if 1073741823 < T {
		goto a
	}
	cn = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
H:
	cH = *(*int32)(unsafe.Add(a, uint32(W+8)))
	Y = cH
	goto I
ak:
	if 1073741823 < I {
		goto t
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	a8 = e + 1
	if Y != a8 {
		e = a8
		Z = Z + 4
		goto J
	}
	goto g
h:
	Fn2144(m, f)
	a = m.M
	goto e
L:
	cN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(cN+Z)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if cO&32 != 0 {
		goto al
	}
	if ad == 20193232 {
		goto am
	}
	cP = Fn2627(m, ad, 20193232)
	a = m.M
	if cP == 0 {
		goto an
	}
am:
	cQ = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, cQ, 16792923)
	a = m.M
	ae = -1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ae {
		goto ak
	}
	if 1073741823 < I {
		goto v
	}
	a4 = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto e
	}
	goto h
K:
	if 2147483646 < uint32(e+1073741823) {
		goto ao
	}
	cI = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if G == cI {
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))) = cK + -1
	Fn2197(m, G)
	a = m.M
	H = G
aq:
	aV = e >> 31
	*(*int32)(unsafe.Add(a, uint32(H+12))) = e ^ aV - aV
	aW = 8
	*(*int32)(unsafe.Add(a, uint32(H+aW))) = int32(uint32(e)>>30)&2 | aW
	c = H
	goto f
ao:
	u = Fn2372(m, 20)
	a = m.M
	if u != 0 {
		goto ar
	}
	cM = Fn4137(m)
	a = m.M
	c = 0
	goto f
ap:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		cL = Fn4137(m)
		a = m.M
		c = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aU + 1
as:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	H = x
	goto aq
ar:
	aX = e >> 31
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aY + 1
at:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = int32(uint32(e)>>30)&2 | 16
	aa = u + 12
	ab = e ^ aX - aX
au:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab & 1073741823
	aZ = int32(uint32(ab) >> 30)
	if aZ != 0 {
		aa = aa + 4
		ab = aZ
		goto au
	}
	c = u
	goto f
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aw:
	cR = Fn1792(m, f, ac, c)
	a = m.M
	ae = cR
	goto u
an:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ae = -1
	goto u
k:
	Fn2144(m, bl)
	a = m.M
	o = bm
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj <= 1073741823 {
		goto ax
	}
	o = J
	goto b
O:
	cX = Fn1654(m, be)
	a = m.M
	J = cX
	goto j
ax:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk
	if bk != 0 {
		o = J
		goto b
	}
	bl = ai
	bm = J
	goto k
m:
	Fn2144(m, by)
	a = m.M
	q = bz
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if bw <= 1073741823 {
		goto ay
	}
	q = K
	goto c
Q:
	c3 = Fn1654(m, br)
	a = m.M
	K = c3
	goto l
ay:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	if bx != 0 {
		q = K
		goto c
	}
	by = an
	bz = K
	goto m
o:
	Fn2144(m, bM)
	a = m.M
	s = bN
	goto d
n:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bK <= 1073741823 {
		goto az
	}
	s = L
	goto d
S:
	c9 = Fn1654(m, bF)
	a = m.M
	L = c9
	goto n
az:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL
	if bL != 0 {
		s = L
		goto d
	}
	bM = ar
	bN = L
	goto o
T:
	bR = Fn4220(m, 20190240)
	a = m.M
	if bR != 0 {
		i = bR
		goto U
	}
	Fn1777(m, 20193444)
	a = m.M
	at = 0
	goto V
W:
	bZ = Fn4220(m, 20190240)
	a = m.M
	if bZ != 0 {
		j = bZ
		goto X
	}
	Fn1777(m, 20193444)
	a = m.M
	av = 0
	goto Y
Z:
	b7 = Fn4220(m, 20190240)
	a = m.M
	if b7 != 0 {
		k = b7
		goto aa
	}
	Fn1777(m, 20193444)
	a = m.M
	ax = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto ae
w:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = b
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cq
	return 0
x:
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cp + 1
aA:
	cq = U
	goto w
p:
	if aF == 0 {
		cq = aB
		goto w
	}
	U = aF
	goto x
ag:
	t = Fn4220(m, 20155396)
	a = m.M
	if t == 0 {
		d = 0
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(t+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 16795467
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aC
	d = t
	goto q
r:
	Fn4147(m, 16960581, 569)
	a = m.M
	aE = -1
	goto s
ai:
	dB = Fn1566(m, A, d)
	a = m.M
	aE = dB
	goto s
aj:
	if 1073741823 < T {
		goto y
	}
	co = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto y
	}
	Fn2144(m, d)
	a = m.M
y:
	if l5 != 0 {
		U = l5
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	aF = dD
	goto p
}
func Fn4079(m *base.Module, l0 int32) {
	a := m.M
	var r, O, P, i, b, s, Q, t, R, S, u, j, c, v, T, w int32
	var U, V, x, k, d, y, W, z, X, Y, A, l, e, B, Z, C int32
	var aa, ab, D, n, f, E, ac, F, ad, ae, G, o, g, H, af, I int32
	var ag, ah, J, p, h, K, ai, L, aj, ak, N, q int32
	r = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	b = Fn2358(m, 28)
	a = m.M
	if b == 0 {
		goto i
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1762
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if Q&2 == s {
		goto b
	}
	t = Fn3353(m, 20228184, i, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if t != 0 {
		goto b
	}
	Fn2361(m, b)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	S = Fn12625(m, R)
	a = m.M
	Fn4723(m, S, 1, 16962066, 16903346, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	u = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	c = Fn2358(m, 28)
	a = m.M
	if c == 0 {
		goto k
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1763
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20189268
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if T&2 == v {
		goto c
	}
	w = Fn3353(m, 20228184, 20189268, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if w != 0 {
		goto c
	}
	Fn2361(m, c)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	V = Fn12625(m, U)
	a = m.M
	Fn4723(m, V, 1, 16962066, 16903076, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	d = Fn2358(m, 28)
	a = m.M
	if d == 0 {
		goto m
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1764
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 20154224
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if W&2 == y {
		goto d
	}
	z = Fn3353(m, 20228184, 20154224, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if z != 0 {
		goto d
	}
	Fn2361(m, d)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = Fn12625(m, X)
	a = m.M
	Fn4723(m, Y, 1, 16962066, 16903184, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	e = Fn2358(m, 28)
	a = m.M
	if e == 0 {
		goto o
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1765
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 20225472
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if Z&2 == B {
		goto e
	}
	C = Fn3353(m, 20228184, 20225472, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	if C != 0 {
		goto e
	}
	Fn2361(m, e)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = Fn12625(m, aa)
	a = m.M
	Fn4723(m, ab, 1, 16962066, 16903239, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	f = Fn2358(m, 28)
	a = m.M
	if f == 0 {
		goto q
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1766
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 20150792
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ac&2 == E {
		goto f
	}
	F = Fn3353(m, 20228184, 20150792, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	if F != 0 {
		goto f
	}
	Fn2361(m, f)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = Fn12625(m, ad)
	a = m.M
	Fn4723(m, ae, 1, 16962066, 16903292, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	g = Fn2358(m, 28)
	a = m.M
	if g == 0 {
		goto s
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1767
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 20182860
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if af&2 == H {
		goto g
	}
	I = Fn3353(m, 20228184, 20182860, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	if I != 0 {
		goto g
	}
	Fn2361(m, g)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = Fn12625(m, ag)
	a = m.M
	Fn4723(m, ah, 1, 16962066, 16903129, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	h = Fn2358(m, 28)
	a = m.M
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1768
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 20216096
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ai&2 == K {
		goto h
	}
	L = Fn3353(m, 20228184, 20216096, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	if L != 0 {
		goto h
	}
	Fn2361(m, h)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = Fn12625(m, aj)
	a = m.M
	Fn4723(m, ak, 1, 16962066, 16903400, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	if q == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	goto a
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var be, d, bf, bg, bh, S, bi, T, bj, G, U, q, V, W, k, X int32
	var Y, Z, aa, bk, bl, ab, ac, ad, ae, r, af, ag, ah, l, s, H int32
	var ai, aj, bm, t, ak, al, am, an, bn, h, ao, bo, bp, I, ap, aq int32
	var u, ar, as, at, bq, i, au, br, bs, av, aw, ax, c, bt, J, b int32
	var ay, K, az, L, n, aA, aB, N, O, P, v, Q, f, R, aC, aD int32
	var aE, aF, w, aG, aH, aI, x, aJ, aK, e, aL, aM, aN, y, o, aO int32
	var aP, z, aQ, aR, aS, aT, aU, aV, bu, A, aW, bv, B, aX, aY, aZ int32
	var p, a0, bw, j, a1, bx, by, C, a2, a3, g, a4, a5, bz, D, a6 int32
	var bA, bB, bC, bD, E, a7, a8, a9, ba, bb, F, bc, bd int32
	_ = bD
	be = m.G0
	d = be - 48
	m.G0 = d
	if l1 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+84)))
	if -1 < bg {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if bh&64 != 0 {
		goto r
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	S = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	T = d + 32
	bj = m.G0
	G = bj - 16
	m.G0 = G
	U = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = T
	if q == S {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	k = Fn3064(m, 16809126, T)
	a = m.M
	if k == 0 {
		goto g
	}
	Fn4107(m, l0, bi, k)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	m.G0 = G + 16
a:
	m.G0 = d + 48
	return
r:
	if l2 == 0 {
		goto s
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if bk&64 == Z {
		ac = Z
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn589(m, bl, aa, l1)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = ab
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
B:
	if ac == 0 {
		goto s
	}
	c = l2
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	J = bt
C:
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	if b != 0 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ay != 0 {
		J = ay
		goto C
	}
b:
	aT = 0
	aU = c + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if bu&64 == aT {
		B = aV
		aX = aT
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if A == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
t:
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	B = bv
	aX = A
E:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
F:
	Fn4101(m, l0, B, c, aX)
	a = m.M
	goto a
d:
	if l2 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, l2)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	bz = m.G0
	D = bz - 16
	m.G0 = D
	a6 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if bA&64 != 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[19]))
	bD = Fn4103(m, bC, 17046154, D)
	a = m.M
e:
	m.G0 = D + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	bb = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	if F == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	a0 = d + 16
	bw = m.G0
	j = bw - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a0
	a1 = j + 12
	Fn2994(m, a1)
	a = m.M
	bx = Fn3065(m, a1, 16978701, a0)
	a = m.M
	if -1 < bx {
		goto H
	}
	Fn2998(m, j+12)
	a = m.M
	C = 0
I:
	m.G0 = j + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		g = C
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		g = C
		goto d
	}
	Fn2144(m, p)
	a = m.M
	g = C
	goto d
s:
	ae = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if r == af {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, r)
	a = m.M
j:
	l = Fn4102(m, l1, l2)
	a = m.M
	if l != 0 {
		goto J
	}
	s = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	aj = Fn2153(m, l2)
	a = m.M
	if aj == ai {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aZ = bm
	p = aj
	goto u
J:
	if l2 == 0 {
		c = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aw {
		c = l
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	if ax != 0 {
		c = l
		goto c
	}
	Fn2144(m, l2)
	a = m.M
	c = l
	goto c
K:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if t == ak {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	an = 0
	bn = m.G0
	h = bn - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	ao = h + 12
	Fn2994(m, ao)
	a = m.M
	bo = Fn3065(m, ao, 16998158, an)
	a = m.M
	if -1 < bo {
		goto L
	}
	Fn2998(m, h+12)
	a = m.M
	I = 0
M:
	m.G0 = h + 48
	ap = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if I != 0 {
		aZ = ap
		p = I
		goto u
	}
	aq = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if u == ar {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto l
	}
	Fn2144(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	bq = m.G0
	i = bq - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	au = i + 12
	Fn2994(m, au)
	a = m.M
	br = Fn3065(m, au, 16857013, d)
	a = m.M
	if -1 < br {
		goto N
	}
	Fn2998(m, i+12)
	a = m.M
	av = 0
O:
	m.G0 = i + 48
	g = av
	goto d
L:
	bp = Fn3011(m, h+12)
	a = m.M
	I = bp
	goto M
N:
	bs = Fn3011(m, i+12)
	a = m.M
	av = bs
	goto O
D:
	if b == 20198636 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		L = K
		goto P
	}
	az = K + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	L = az
P:
	if b == c {
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
v:
	if n == 0 {
		goto m
	}
	N = b
	P = 1
	Q = b
	R = n
	aB = N
	O = P
	v = Q
	f = R
R:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto w
	}
	Fn2144(m, f)
	a = m.M
w:
	if f != c {
		goto S
	}
	aE = 0
	aF = aB + 24
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	if w == aE {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto n
	}
	Fn2144(m, w)
	a = m.M
n:
	aI = c + 24
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b
	if x == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto o
	}
	Fn2144(m, x)
	a = m.M
o:
	goto b
Q:
	if 1073741823 < L {
		goto b
	}
	aS = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
m:
	aP = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b
	if z == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto p
	}
	Fn2144(m, z)
	a = m.M
p:
	goto b
S:
	if f == v {
		goto m
	}
	if O&1 != 0 {
		y = v
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if e == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		y = e
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		y = e
		goto q
	}
	Fn2144(m, e)
	a = m.M
	y = e
q:
	o = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if o == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
y:
	if o != 0 {
		N = f
		P = O ^ 1
		Q = y
		R = o
		aB = N
		O = P
		v = Q
		f = R
		goto R
	}
	goto m
H:
	by = Fn3011(m, j+12)
	a = m.M
	C = by
	goto I
G:
	E = Fn1146(m, H, g)
	a = m.M
	if E == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
	goto e
}
func Fn4167(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, C, T, aC, aD, U, V, W, i, aE, aF, t, aG, aH, aI, aJ int32
	var X, Y, aK, aL, Z, aa, D, u, ab, v, ac, ad, aM, aN, ae, af int32
	var b, E, c, F, d, h, ag, ah, e, o, G, ai, aO, H, I, aj int32
	var aP, aQ, aR, aS, ak, al, w, am, aT, aU, an, aV, ao, ap, aW, aq int32
	var aX, aY, J, x, aZ, ar, K, L, as, a0, at, au, av, j, k, l int32
	var N, a1, y, q, z, a2, aw, a3, a4, f, g, O, P, ax, A, a5 int32
	var ay, Q, az, a6, a7, p, n, aA, R, a8, a9, aB, ba, bb, r, s int32
	var B int32
	_, _, _, _ = aF, aH, aJ, a7
	if l0 != 0 {
		goto k
	}
	W = 0
l:
	i = Fn2362(m, W)
	a = m.M
	if i != 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = Fn1132(m, aE)
	a = m.M
	return -1
k:
	S = 0
	C = l0
n:
	T = C + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aD = aC & 253
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aD)
	U = S + 4
	V = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if V != 0 {
		S = U
		C = V
		goto n
	}
	W = U
	goto l
m:
	t = Fn2362(m, 96)
	a = m.M
	if t == 0 {
		aG = *(*int32)(unsafe.Add(a, _consts[0]))
		aH = Fn1132(m, aG)
		a = m.M
		Fn2365(m, i)
		a = m.M
		aI = *(*int32)(unsafe.Add(a, _consts[0]))
		aJ = Fn1132(m, aI)
		a = m.M
		return -1
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	*(*int32)(unsafe.Add(a, uint32(t+92))) = X
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	Y = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aL = aK | 2
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aL)
	Z = i + 4
	if uint32(Z) <= uint32(i) {
		goto o
	}
	aa = Z
p:
	D = aa + -4
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = u + 8
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = u + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 1 {
		p = v
		n = D
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v+92)))
	aN = *(*int32)(unsafe.Add(a, uint32(v+aM<<2)))
	ae = 0
	af = u + 12
	b = v
	E = ae
	c = D
	F = ad
	d = aN
	h = -1
	ag = ae
q:
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ah + E
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(o+-266) < 4294967293 {
		goto r
	}
	G = e + 24
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai+48))))
	if aO&2 != 0 {
		ak = o
		al = c
		w = ai
		goto s
	}
	H = Fn2362(m, 96)
	a = m.M
	if H == 0 {
		goto f
	}
	base.MemoryCopy(m, H, b, int32(96))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	aj = I + 48
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aQ = aP | 2
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(I+8))) = H
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = aS
	al = c + 4
	w = aR
s:
	switch ak + -263 {
	case 0, 2:
		goto t
	default:
	}
u:
	an = b + 92
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aV + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+ao<<2))) = w
	j = al
	k = w
	l = h
a:
	f = b
	g = j
	O = k
	P = l
g:
	ax = ag + 1
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ax < A {
		b = f
		E = E + 32
		c = g
		F = A
		d = O
		h = P
		ag = ax
		goto q
	}
	if A < 1 {
		p = f
		n = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ay = a5 + A<<5 + -32
	if ay == 0 {
		p = f
		n = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Q + -74
	if 30 < uint32(az) {
		goto h
	}
	if int32(1)<<(uint(az)%32)&1610612743 == 0 {
		goto h
	}
	r = f
	s = g
e:
	if r == 0 {
		B = s
		goto i
	}
	Fn2365(m, r)
	a = m.M
	B = s
i:
	if uint32(i) < uint32(B) {
		aa = B
		goto p
	}
o:
	Fn2365(m, i)
	a = m.M
	return 0
b:
	aA = u + 16
	R = *(*int32)(unsafe.Add(a, uint32(aA)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+48))))
	if a8&2 != 0 {
		r = p
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(R+8))) = p
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = a9 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bb = ba | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bb)
	B = n + 4
	goto i
h:
	switch Q + -257 {
	case 0, 3:
		r = f
		s = g
		goto e
	case 1, 2:
		p = f
		n = g
		goto b
	default:
	}
	if Q == 33 {
		r = f
		s = g
		goto e
	}
	p = f
	n = g
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn1132(m, a6)
	a = m.M
	Fn2365(m, i)
	a = m.M
	Fn2365(m, b)
	a = m.M
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(q+8))) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = a2 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a4 = a3 | 2
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(a4)
	f = y
	g = c + 4
	O = d
	P = h
	goto g
d:
	N = Fn2362(m, 96)
	a = m.M
	if N == 0 {
		goto f
	}
	base.MemoryCopy(m, N, b, int32(96))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	y = b
	q = a1
	z = N
	goto c
j:
	switch L + -257 {
	case 0, 3:
		y = K
		q = x
		z = b
		goto c
	case 1, 2:
		goto d
	default:
	}
	if L != 33 {
		goto d
	}
	y = K
	q = x
	z = b
	goto c
r:
	if o != 262 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	ap = b + 92
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	aX = *(*int32)(unsafe.Add(a, uint32(b+aq<<2)))
	j = c
	k = aX
	l = h
	goto a
t:
	am = w + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aU = aT | 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aU)
	goto u
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[29]))))
	if aY&8 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	J = e + 24
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+48))))
	if aZ&2 != 0 {
		j = c
		k = d
		l = h
		goto a
	}
	if F < 1 {
		goto d
	}
	ar = ah + F<<5 + -32
	if ar == 0 {
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = L + -74
	if 30 < uint32(as) {
		goto j
	}
	if int32(1)<<(uint(as)%32)&1610612743 == 0 {
		goto j
	}
	y = K
	q = x
	z = b
	goto c
w:
	switch o + -119 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto y
	case 9:
		goto z
	default:
	}
	if o == 32 {
		goto A
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	j = c
	k = d
	l = h
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	j = c
	k = d
	l = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	at = e + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	switch au {
	case 0, 4:
		f = b
		g = c
		O = d
		P = h
		goto g
	default:
	}
	av = -1
	if h != 1 {
		j = c
		k = d
		l = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = au | 8
	j = c
	k = d
	l = av
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	j = c
	k = d
	l = a0
	goto a
}
func Fn4561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, c, i, bo, E, bp, W, bq, F, X, G, Y, br, j, bs, H int32
	var Z, aa, k, x, ab, ac, ad, I, l, ae, af, ag, ah, bt, ai, d int32
	var aj, bu, n, ak, al, y, bv, o, bw, p, bx, by, q, am, an, ao int32
	var ap, aq, bz, bA, bB, ar, bC, bD, as, z, J, at, au, bE, K, av int32
	var L, aw, b, A, N, bF, bG, h, O, ax, ay, az, aA, bH, bI, aB int32
	var bJ, P, aC, B, aD, aE, r, aF, aG, bK, bL, aH, aI, aJ, aK, aL int32
	var bM, Q, aM, C, aN, aO, s, aP, aQ, aR, aS, R, aT, aU, t, S int32
	var aV, bN, bO, bP, aW, bQ, bR, bS, aX, bT, aY, bU, u, aZ, a0, f int32
	var bV, T, bW, bX, bY, a1, a2, bZ, U, b0, v, a3, a4, a5, a6, w int32
	var b1, a7, a8, a9, ba, b2, b3, b4, bb, bc, bd, D, be, bf, e, V int32
	var bg, bh, g, bi, bj, bk, bl, bm int32
	bn = m.G0
	c = bn - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	E = bo & -2
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(E+24))))
	if bp&1 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if W < 1 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E+76)))
	F = bq + 16
	X = W
	G = i + 40
F:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y&16 == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	j = br & -2
	if j == 0 {
		goto e
	}
	if Y&64 == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bs != 20155656 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if H == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z < 1073741824 {
		k = Z
		x = H
		goto r
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if af != 0 {
		ah = af
		goto s
	}
	ag = Fn4187(m, i)
	a = m.M
	if ag != 0 {
		ah = ag
		goto s
	}
	d = 0
f:
	if d != 0 {
		goto G
	}
	aj = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	n = Fn3052(m, 17050844)
	a = m.M
	if n == aj {
		goto g
	}
	Fn4107(m, l0, bu, n)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	bm = aj
H:
	m.G0 = c + 48
	return bm
G:
	y = -1
	bv = Fn2158(m, l1, 20276824, c+44)
	a = m.M
	if bv < 0 {
		g = y
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if o != 0 {
		av = o
		goto t
	}
	bw = Fn2158(m, l1, 20277904, c+40)
	a = m.M
	if bw < 0 {
		g = y
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p != 0 {
		goto I
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	q = Fn3052(m, 16965901)
	a = m.M
	if q == bx {
		goto h
	}
	Fn4107(m, l0, by, q)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	g = y
b:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	bk = 0
	if g < bk {
		goto J
	}
	bl = 20198636
K:
	bm = bl
	goto H
v:
	d = ai
	goto f
p:
	ac = i + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		l = ad
		goto w
	}
	I = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = I
	if I != 0 {
		l = I
		goto w
	}
	d = 0
	goto f
e:
	ab = X + -1
	if ab != 0 {
		F = F + 1
		X = ab
		G = G + 4
		goto F
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	if 1073741822 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, x)
	a = m.M
	goto c
q:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto c
	}
	k = aa
	x = j
	goto r
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		ai = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	d = l
	goto f
s:
	bt = Fn1395(m, ah)
	a = m.M
	ai = bt
	goto v
t:
	L = 0
	aw = Fn506(m, av, L)
	a = m.M
	if aw == L {
		a8 = L
		goto x
	}
	b = aw
	A = 0
	N = 1
L:
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if bG&16 != 0 {
		goto M
	}
	h = Fn2167(m, l1, 20280032)
	a = m.M
	if h != 0 {
		goto N
	}
	O = -1
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		e = O
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		e = O
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = O
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		g = e
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	if bh != 0 {
		g = e
		goto b
	}
	Fn2144(m, V)
	a = m.M
	g = e
	goto b
I:
	if p != 0 {
		goto O
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if aq == ao {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bz != 0 {
		as = ao
		goto y
	}
P:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, ap, bB, 16920368)
	a = m.M
	z = bA
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		K = z
		goto Q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	if au != 0 {
		goto R
	}
	Fn2144(m, J)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = bE
Q:
	if K == 0 {
		g = y
		goto b
	}
	av = K
	goto t
y:
	z = as
	goto z
O:
	ar = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ar == 20190240 {
		goto S
	}
	if ar != 20193232 {
		goto T
	}
S:
	bC = Fn1835(m, p)
	a = m.M
	z = bC
	goto z
T:
	bD = Fn583(m, p, 20292876)
	a = m.M
	as = bD
	goto y
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ba != 0 {
		goto U
	}
	b2 = Fn4118(m, 0, a9)
	a = m.M
	bb = b2
V:
	if bb != 0 {
		goto W
	}
	e = -1
	goto a
X:
	a8 = w
	goto x
M:
	if o != 0 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16)))
	S = t & 32
	switch int32(uint32(t)>>2)&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if S == 0 {
		goto aa
	}
	if t&64 != 0 {
		goto ab
	}
	aX = 28
ac:
	aY = b + aX
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	u = bU
d:
	if u != 95 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		w = A
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		w = A
		goto i
	}
	Fn2144(m, b)
	a = m.M
	w = A
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = Fn506(m, b1, N)
	a = m.M
	if a7 != 0 {
		b = a7
		A = w
		N = N + 1
		goto L
	}
	goto X
N:
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if bH&16 != 0 {
		goto ae
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	aB = 0
	bJ = m.G0
	P = bJ - 16
	m.G0 = P
	aC = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	if B == aB {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
j:
	r = Fn3064(m, 16855509, c)
	a = m.M
	if r == 0 {
		goto k
	}
	Fn4107(m, l0, az, r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	m.G0 = P + 16
af:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	Fn2144(m, h)
	a = m.M
B:
	R = -1
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		e = R
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		e = R
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = R
	goto a
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bL
	if o != 0 {
		goto ag
	}
	aH = 16964425
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	if o != 0 {
		goto ai
	}
	aI = 16784002
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	aJ = 16
	aK = c + aJ
	aL = 0
	bM = m.G0
	Q = bM - aJ
	m.G0 = Q
	aM = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aK
	if C == aL {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto l
	}
	Fn2144(m, C)
	a = m.M
l:
	s = Fn3064(m, 16855414, aK)
	a = m.M
	if s == 0 {
		goto m
	}
	Fn4107(m, l0, az, s)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	m.G0 = Q + 16
	goto af
ag:
	aH = 16965945
	goto ah
ai:
	aI = 16891970
	goto aj
A:
	f = Fn2167(m, l1, b)
	a = m.M
	if f != 0 {
		goto ak
	}
	v = -1
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if a4 != 0 {
		goto D
	}
	Fn2144(m, b)
	a = m.M
D:
	if f == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	if v < 0 {
		e = v
		goto a
	}
	w = v
	goto i
Z:
	if S == 0 {
		goto al
	}
	if t&64 != 0 {
		goto am
	}
	aW = 28
an:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+aW))))
	u = bQ
	goto d
Y:
	if S == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	aV = 28
aq:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+aV))))
	u = bN
	goto d
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	u = bP
	goto d
ap:
	aV = 20
	goto aq
al:
	bR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	u = bS
	goto d
am:
	aW = 20
	goto an
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aY = bT
	goto ad
ab:
	aX = 20
	goto ac
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bV != 20190240 {
		goto ar
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if bW&32 != 0 {
		goto as
	}
	if T == 20193232 {
		goto at
	}
	bX = Fn2627(m, T, 20193232)
	a = m.M
	if bX == 0 {
		goto au
	}
at:
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, bY, 16792923)
	a = m.M
	U = -1
E:
	v = U
	goto C
ar:
	b0 = Fn510(m, d, b, f)
	a = m.M
	v = b0
	goto C
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a1 + 1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
aw:
	bZ = Fn1792(m, d, b, f)
	a = m.M
	U = bZ
	goto E
au:
	Fn4147(m, 16960634, 2799)
	a = m.M
	U = -1
	goto E
W:
	bc = 0
	bd = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	if D == bc {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto o
	}
	Fn2144(m, D)
	a = m.M
o:
	e = a8
	goto a
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	b4 = Fn4118(m, b3, a9)
	a = m.M
	bb = b4
	goto V
J:
	bl = bk
	goto K
}
func Fn4760(m *base.Module, l0 int32) {
	a := m.M
	var r, ap, aq, s, ar, as, at, au, av, t, aw, ax, u, b, v, w int32
	var x, c, y, z, A, d, B, C, D, e, E, F, G, f, H, I int32
	var J, g, K, L, N, h, O, P, q, i, Q, R, ay, az, aA, S int32
	var aB, T, aC, U, aD, V, aE, W, j, X, Y, Z, k, aa, ab, ac int32
	var l, ad, ae, af, n, ag, ah, ai, o, aj, ak, al, p, am, an, ao int32
	var aF int32
	_, _, _ = au, ax, aA
	r = l0 + 16
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap | 32
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	if s == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		if ar == as {
		} else {
			at = *(*int32)(unsafe.Add(a, _consts[22]))
			au = Fn12646(m, 17055344, 55, 1, at)
			a = m.M
		}
		av = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		if av == 0 {
		} else {
			t = 1
			aw = *(*int32)(unsafe.Add(a, _consts[22]))
			ax = Fn12646(m, 17053834, 58, t, aw)
			a = m.M
			Fn4836(m, l0, t)
			a = m.M
		}
	}
	u = l0 + 200
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	x = l0 + 204
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	A = l0 + 804
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = C
			if C != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	D = l0 + 808
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	G = l0 + 96
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	J = l0 + 104
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			if L != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	N = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	q = l0 + 176
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	if s == 0 {
	} else {
		ay = *(*int32)(unsafe.Add(a, uint32(l0+92)))
		if ay == q {
		} else {
			az = *(*int32)(unsafe.Add(a, _consts[22]))
			aA = Fn12646(m, 17054673, 59, 1, az)
			a = m.M
		}
	}
	S = l0 + 72
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		aC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33]))) = aC + -1
	}
	U = l0 + 76
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if aD == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		aE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34]))) = aE + -1
	}
	W = l0 + 80
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Y
			if Y != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	Z = l0 + 84
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ab
			if ab != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	ac = l0 + 128
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ae
			if ae != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	af = l0 + 132
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ah
			if ah != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ai = l0 + 136
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ak
			if ak != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	al = l0 + 836
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(al))) = 0
		am = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = an
			if an != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	Fn2370(m, l0)
	a = m.M
	ao = l0 + 16
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF | 64
	return
}
func Fn4978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aF, b, H, aG, d, f, I, aH, k, J, aI, aJ, aK, aL, aM int32
	var v, aN, aO, K, aP, aQ, l, aR, L, w, N, aS, aT, O, aU, g int32
	var P, Q, R, S, T, x, U, aV, V, aW, W, aX, y, aY, aZ, a0 int32
	var X, a1, a2, n, a3, Y, z, a4, a5, Z, a6, o, a7, aa, A, a8 int32
	var a9, ab, ba, p, bb, bc, bd, be, ac, h, bf, j, bg, bh, bi, bj int32
	var bk, bl, ad, bm, bn, bo, ae, bp, bq, af, br, bs, q, bt, ag, B int32
	var bu, bv, ah, bw, C, ai, bx, r, aj, ak, al, by, s, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, am, an, ao, t, bI, ap, D, aq, bJ, bK int32
	var ar, bL, as, bM, i, at, au, av, aw, ax, E, ay, bN, az, bO, aA int32
	var bP, F, bQ, bR, bS, aB, bT, bU, u, bV, aC, G, aD, bW, bX, aE int32
	var bY, bZ, b0, c int32
	var b1, b2, b3, b4, b5, b6, b7, b8 int64
	_, _ = aL, aP
	e = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	H = 16886299
	aG = m.G0
	d = aG - 112
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(I) <= uint32(d) {
		v = e
		goto f
	}
	if uint32(d) < uint32(I+-16384) {
		v = e
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(d) < uint32(aH) {
		goto k
	}
	k = f + 44
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aJ = base.I32_div_s(aI-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	aL = Fn4108(m, f, aK, 16857192, d+16)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + -1
l:
	v = base.B2i32(J == 0)
f:
	m.G0 = d + 112
	if v != 0 {
		c = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aQ + -1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
b:
	c = 1
a:
	m.G0 = b + 64
	return c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	aO = base.I32_div_s(aN-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	K = d + 32
	aP = Fn12657(m, K, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b0 = Fn4966(m, l0, bZ)
	a = m.M
	if b0 == 0 {
		c = e
		goto a
	}
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if bV < 1 {
		goto b
	}
	aC = 0
	G = u + 8
	aD = aC
t:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = Fn4978(m, l0, bW)
	a = m.M
	if bX == 0 {
		c = aC
		goto a
	}
	aE = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY <= aE {
		goto b
	}
	G = G + 4
	aD = aE
	goto t
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if as == 0 {
		goto u
	}
	bM = Fn4978(m, l0, as)
	a = m.M
	if bM == 0 {
		c = e
		goto a
	}
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	ax = 16966298
	E = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ay&64 == E {
		F = E
		goto g
	}
	bN = Fn12685(m, ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bN != az {
		F = E
		goto g
	}
	if ay&32 == 0 {
		goto v
	}
	aA = i + 20
w:
	bP = Fn12675(m, aA, ax, az)
	a = m.M
	F = base.B2i32(bP == 0)
g:
	if F == 0 {
		goto x
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, bR, 16966257)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = 1
	Fn4157(m, bS, at, av+aB, au, aw+aB)
	a = m.M
	c = bQ
	goto a
p:
	br = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bs = Fn4966(m, l0, br)
	a = m.M
	if bs == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt < 1 {
		goto c
	}
	ag = 0
	B = q + 8
y:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = Fn4978(m, l0, bu)
	a = m.M
	if bv == 0 {
		goto z
	}
	ah = ag + 1
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if bw <= ah {
		goto c
	}
	ag = ah
	B = B + 4
	goto y
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 < 1 {
		goto d
	}
	Y = 0
	z = n + 8
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = Fn4966(m, l0, a4)
	a = m.M
	if a5 == 0 {
		goto B
	}
	Z = Y + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 <= Z {
		goto d
	}
	Y = Z
	z = z + 4
	goto A
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	T = 16966298
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if U&64 == x {
		y = x
		goto h
	}
	aV = Fn12685(m, T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV != V {
		y = x
		goto h
	}
	if U&32 == 0 {
		goto C
	}
	W = g + 20
D:
	aX = Fn12675(m, W, T, V)
	a = m.M
	y = base.B2i32(aX == 0)
h:
	if y == 0 {
		goto E
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, aZ, 16966257)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 1
	Fn4157(m, a0, P, R+X, Q, S+X)
	a = m.M
	c = aY
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR < 1 {
		goto b
	}
	L = 0
	w = l + 8
	N = L
F:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = Fn4978(m, l0, aS)
	a = m.M
	if aT == 0 {
		c = L
		goto a
	}
	O = N + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if aU <= O {
		goto b
	}
	w = w + 4
	N = O
	goto F
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	a2 = Fn4969(m, l0, g, 2, a1, b)
	a = m.M
	if a2 != 0 {
		goto b
	}
	c = e
	goto a
C:
	aW = *(*int32)(unsafe.Add(a, uint32(g+28)))
	W = aW
	goto D
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a7 < 1 {
		goto e
	}
	aa = 0
	A = o + 8
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	a9 = Fn4978(m, l0, a8)
	a = m.M
	if a9 == 0 {
		goto H
	}
	ab = aa + 1
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if ba <= ab {
		goto e
	}
	aa = ab
	A = A + 4
	goto G
B:
	c = 0
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if p == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	be = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	ac = 16
	h = b + ac
	bf = m.G0
	j = bf - ac
	m.G0 = j
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(0) {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b6
	bq = Fn4969(m, l0, p, 2, bp, j)
	a = m.M
	af = bq
K:
	m.G0 = j + 16
	if af != 0 {
		goto b
	}
	c = e
	goto a
H:
	c = 0
	goto a
j:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, bn, ad)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = 1
	Fn4160(m, bo, bj, bh+ae, bi, bg+ae)
	a = m.M
	af = bm
	goto K
J:
	bl = Fn3172(m, p, 16966298)
	a = m.M
	if bl == 0 {
		goto i
	}
	ad = 16966284
	goto j
I:
	bk = Fn3172(m, p, 16966298)
	a = m.M
	if bk == 0 {
		goto i
	}
	ad = 16966257
	goto j
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ai = l1 + 16
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if C != 0 {
		goto L
	}
	ao = 1
M:
	if ao == 0 {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI < 1 {
		goto b
	}
	ap = 0
	D = t + 8
	aq = ap
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = Fn4978(m, l0, bJ)
	a = m.M
	if bK == 0 {
		c = ap
		goto a
	}
	ar = aq + 1
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL <= ar {
		goto b
	}
	D = D + 4
	aq = ar
	goto N
z:
	c = 0
	goto a
L:
	r = 8
	aj = -1
O:
	ak = 1
	al = aj + ak
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if by <= al {
		an = ak
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(bx+r)))
	bz = *(*int32)(unsafe.Add(a, uint32(s+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(s+20)))
	bD = *(*int32)(unsafe.Add(a, uint32(C+r)))
	bE = Fn3172(m, bD, 16966298)
	a = m.M
	if bE == 0 {
		r = r + 4
		aj = al
		goto O
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4116(m, bG, 16966257)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	Fn4160(m, bH, bC, bA+am, bB, bz+am)
	a = m.M
	an = bF
P:
	ao = an
	goto M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	bU = Fn4969(m, l0, i, 2, bT, b+32)
	a = m.M
	if bU != 0 {
		goto b
	}
	c = e
	goto a
v:
	bO = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aA = bO
	goto w
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bd, c, p, be, bf, bg, ad, y, bh, P, bi, d, F, bj, bk int32
	var bl, e, ae, bm, bn, af, bo, z, bp, G, H, bq, br, ag, j, ah int32
	var Q, ai, aj, ak, I, bs, bt, R, al, am, an, ao, ap, aq, S, ar int32
	var bu, as, bv, q, at, au, J, h, bw, av, K, aw, bx, by, bz, bA int32
	var ax, bB, bC, ay, bD, k, bE, r, az, bF, aA, b, bG, aB, T, U int32
	var aC, aD, A, aE, bH, aF, bI, bJ, aG, bK, V, s, bL, f, L, bM int32
	var W, aH, bN, bO, bP, aI, aJ, X, aK, bQ, bR, l, aL, aM, bS, bT int32
	var aN, bU, bV, aO, bW, Y, t, bX, g, N, bY, Z, aP, bZ, b0, b1 int32
	var aQ, aR, aa, aS, b2, b3, n, ab, B, aT, aU, aV, aW, aX, u, aY int32
	var b4, aZ, b5, C, a0, a1, ac, a2, a3, v, w, a4, a5, x, o, a6 int32
	var a7, a8, O, a9, ba, D, bb, bc, i int32
	_, _, _, _, _, _, _, _ = bN, bO, bQ, bR, bZ, b0, b2, b3
	E = 0
	bd = m.G0
	c = bd - 16
	m.G0 = c
	if l0 == E {
		i = E
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		i = E
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+3720)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	if bf != 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if bg == 0 {
		i = E
		goto a
	}
v:
	ad = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	if l2 == 0 {
		goto l
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bh == 0 {
		goto l
	}
	P = 0
	bi = m.G0
	d = bi - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	F = Fn4648(m, l2, P)
	a = m.M
	if F < P {
		e = P
		goto e
	}
	if F != 0 {
		goto w
	}
	e = 20198636
e:
	m.G0 = d + 16
	if e == 0 {
		goto f
	}
	ae = 4
	bm = *(*int32)(unsafe.Add(a, uint32(e+ae)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&ae == 0 {
		goto x
	}
	h = e
m:
	bw = *(*int32)(unsafe.Add(a, uint32(p+3720)))
	av = bw + 5868
y:
	K = *(*int32)(unsafe.Add(a, uint32(av)))
	if K == 0 {
		goto z
	}
	aw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(K+8)))
	by = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, bx)
	a = m.M
	if aw <= bz {
		av = K
		goto y
	}
	x = aw
	o = -1
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if x == 0 {
		D = o
		goto o
	}
	a8 = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	if O == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
g:
	i = o
a:
	m.G0 = c + 16
	return i
o:
	if y == 0 {
		i = D
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		i = D
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		i = D
		goto a
	}
	Fn2144(m, y)
	a = m.M
	i = D
	goto a
f:
	D = -1
	goto o
h:
	if J == 0 {
		goto f
	}
	h = J
	goto m
l:
	J = 20309452
	goto h
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	if F == 1 {
		bk = Fn4649(m, d+8, d+4)
		a = m.M
		e = bk
		goto e
	}
	bl = Fn4650(m, d+8, d+4, 0, F)
	a = m.M
	e = bl
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	af = 1
	bo = m.G0
	z = bo - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	bp = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	if H == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))) = br + -1
	Fn2197(m, H)
	a = m.M
	j = H
B:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	ah = af
	Q = j + 16
	ai = 0
C:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj + 4
	ak = 1
	I = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&ak != 0 {
		R = ak
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	R = int32(uint32(bt&64) >> 6)
D:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
E:
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	am = ah + -1
	if am != 0 {
		ah = am
		Q = Q + 4
		ai = R
		goto C
	}
	if R == 0 {
		q = j
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	S = j + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = S
	ar = j + -4
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bu&3
	as = an + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = S
	q = j
p:
	m.G0 = z + 16
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		J = q
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		J = q
		goto h
	}
	Fn2144(m, e)
	a = m.M
	if q == 0 {
		goto f
	}
	h = q
	goto m
F:
	q = 0
	goto p
A:
	ag = Fn4222(m, 20216096, af)
	a = m.M
	if ag != 0 {
		j = ag
		goto B
	}
	goto F
z:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if bA == 0 {
		x = 1
		o = 0
		goto d
	}
	ax = Fn12685(m, l1)
	a = m.M
	if -1 < ax {
		goto G
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bC, 16900328)
	a = m.M
	k = bB
H:
	if k == 0 {
		x = 0
		o = -1
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	r = Fn571(m, bE)
	a = m.M
	if r != 0 {
		goto I
	}
	v = 0
	w = -1
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		x = v
		o = w
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		x = v
		o = w
		goto d
	}
	Fn2144(m, k)
	a = m.M
	x = v
	o = w
	goto d
G:
	ay = 0
	bD = Fn3050(m, l1, ax, 1, ay, ay)
	a = m.M
	k = bD
	goto H
I:
	az = l0 + 48
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
	aA = Fn572(m, r)
	a = m.M
	if aA == 0 {
		goto J
	}
	b = aA
K:
	bG = Fn2158(m, b, 20277364, c+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		A = bG
		goto j
	}
	T = Fn2163(m, aB)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		A = T
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	if aD != 0 {
		A = T
		goto j
	}
	Fn2144(m, U)
	a = m.M
	A = T
j:
	if A < 0 {
		u = b
		goto q
	}
	if A == 0 {
		goto L
	}
	aE = l0 + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aF+85))))
	if bI&8 == 0 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+bJ)))
	if aG != 0 {
		goto N
	}
M:
	bK = Fn850(m, l0, b, c+4, 2, 0)
	a = m.M
	aL = bK
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	aM = l0 + 48
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bS + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = bT
P:
	if B == 0 {
		u = b
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, B)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	aX = Fn572(m, r)
	a = m.M
	if aX != 0 {
		b = aX
		goto K
	}
J:
	u = 0
q:
	aY = l0 + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b4 + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aZ != 0 {
		goto Q
	}
	C = 1
R:
	if u == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto k
	}
	Fn2144(m, u)
	a = m.M
k:
	ac = C + -1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		v = C
		w = ac
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		v = C
		w = ac
		goto i
	}
	Fn2144(m, r)
	a = m.M
	v = C
	w = ac
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if bU&8 == 0 {
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+bV)))
	if aO != 0 {
		goto T
	}
S:
	bW = Fn850(m, l0, b, c+4, 2, 0)
	a = m.M
	ab = bW
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	B = ab
	goto P
N:
	V = 0
	s = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c+4, 2, V)
	a = m.M
	bL = m.G0
	f = bL - 64
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if s != 0 {
		goto V
	}
	if L == 0 {
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bM != 0 {
		l = 0
		goto b
	}
W:
	W = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	bN = Fn4108(m, l0, aH, 16878702, f+16)
	a = m.M
	l = W
b:
	m.G0 = f + 64
	aL = l
	goto O
V:
	if L == 0 {
		l = s
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bP == 0 {
		l = s
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto t
	}
	Fn2144(m, s)
	a = m.M
t:
	X = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b
	bQ = Fn4133(m, l0, aK, 16797469, f+48)
	a = m.M
	l = X
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	bO = Fn4108(m, l0, aH, 16878656, f)
	a = m.M
	l = W
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	bR = Fn4133(m, l0, aK, 16797426, f+32)
	a = m.M
	l = X
	goto b
T:
	Y = 0
	t = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c+4, 2, Y)
	a = m.M
	bX = m.G0
	g = bX - 64
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if t != 0 {
		goto Z
	}
	if N == 0 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bY != 0 {
		n = 0
		goto c
	}
aa:
	Z = 0
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	bZ = Fn4108(m, l0, aP, 16878702, g+16)
	a = m.M
	n = Z
c:
	m.G0 = g + 64
	ab = n
	goto U
Z:
	if N == 0 {
		n = t
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if b1 == 0 {
		n = t
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto u
	}
	Fn2144(m, t)
	a = m.M
u:
	aa = 0
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b
	b2 = Fn4133(m, l0, aS, 16797469, g+48)
	a = m.M
	n = aa
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	b0 = Fn4108(m, l0, aP, 16878656, g)
	a = m.M
	n = Z
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Y
	b3 = Fn4133(m, l0, aS, 16797426, g+32)
	a = m.M
	n = aa
	goto c
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	C = base.B2i32(b5 == 0)
	goto R
}
func Fn5259(m *base.Module, l0 int32) int32 {
	a := m.M
	var bz, d, F, af, ag, bA, ah, ai, bB, bC, bD, E, e, G, aj, ak int32
	var bE, al, am, f, H, an, ao, bF, ap, aq, g, I, ar, as, bG, at int32
	var au, h, J, av, aw, bH, ax, ay, i, K, az, aA, bI, aB, aC, j int32
	var L, aD, bJ, aE, aF, k, N, aG, bK, aH, aI, l, O, aJ, bL, aK int32
	var aL, n, P, aM, bM, aN, aO, o, Q, aP, bN, aQ, aR, p, R, aS int32
	var bO, aT, aU, q, S, aV, bP, aW, aX, r, T, aY, bQ, aZ, a0, s int32
	var U, a1, bR, a2, a3, t, V, a4, bS, a5, a6, u, W, a7, bT, a8 int32
	var a9, v, X, ba, bU, bb, bc, w, Y, bd, bV, be, bf, x, Z, bg int32
	var bW, bh, bi, y, aa, bj, bX, bk, bl, z, ab, bm, bY, bn, bo, A int32
	var ac, bp, bZ, bq, br, B, ad, bs, b0, bt, bu, C, ae, bv, b1, bw int32
	var bx, b2, b3, c, b4, b5, b, b6, b7, by, D int32
	_, _ = b3, b5
	bz = m.G0
	d = bz - 112
	m.G0 = d
	F = Fn12458(m, l0)
	a = m.M
	af = Fn12685(m, F)
	a = m.M
	if uint32(af) < 100 {
		goto d
	}
	ag = 99
	base.MemoryCopy(m, d, F, ag)
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(d+ag))) = uint8(bA)
	ai = 68
e:
	if ai == 68 {
		goto f
	}
	bB = Fn12685(m, d)
	a = m.M
	bC = Fn3039(m, 16918738)
	a = m.M
	bD = Fn3105(m, d, bB, bC, 1)
	a = m.M
	D = bD
c:
	m.G0 = d + 112
	return D
f:
	E = 0
	e = Fn2364(m, E, 200)
	a = m.M
	if e == E {
		c = E
		goto a
	}
	G = Fn12458(m, l0)
	a = m.M
	aj = Fn12685(m, G)
	a = m.M
	if uint32(aj) < 200 {
		goto g
	}
	ak = 199
	base.MemoryCopy(m, e, G, ak)
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(bE)
	am = 68
h:
	if am != 68 {
		b = e
		goto b
	}
	f = Fn2364(m, e, 400)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	H = Fn12458(m, l0)
	a = m.M
	an = Fn12685(m, H)
	a = m.M
	if uint32(an) < 400 {
		goto i
	}
	ao = 399
	base.MemoryCopy(m, f, H, ao)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ao))) = uint8(bF)
	aq = 68
j:
	if aq == 68 {
		goto k
	}
	b = f
b:
	b6 = Fn12685(m, b)
	a = m.M
	b7 = Fn3039(m, 16918738)
	a = m.M
	by = Fn3105(m, b, b6, b7, 1)
	a = m.M
	if b == d {
		D = by
		goto c
	}
	Fn2365(m, b)
	a = m.M
	D = by
	goto c
l:
	ai = 0
	goto e
d:
	ah = af + 1
	if ah == 0 {
		goto m
	}
	base.MemoryCopy(m, d, F, ah)
m:
	goto l
a:
	Fn2365(m, c)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = Fn1132(m, b4)
	a = m.M
	D = E
	goto c
n:
	am = 0
	goto h
g:
	al = aj + 1
	if al == 0 {
		goto o
	}
	base.MemoryCopy(m, e, G, al)
o:
	goto n
k:
	g = Fn2364(m, f, 800)
	a = m.M
	if g == 0 {
		c = f
		goto a
	}
	I = Fn12458(m, l0)
	a = m.M
	ar = Fn12685(m, I)
	a = m.M
	if uint32(ar) < 800 {
		goto p
	}
	as = 799
	base.MemoryCopy(m, g, I, as)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+as))) = uint8(bG)
	au = 68
q:
	if au != 68 {
		b = g
		goto b
	}
	h = Fn2364(m, g, 1600)
	a = m.M
	if h == 0 {
		c = g
		goto a
	}
	J = Fn12458(m, l0)
	a = m.M
	av = Fn12685(m, J)
	a = m.M
	if uint32(av) < 1600 {
		goto r
	}
	aw = 1599
	base.MemoryCopy(m, h, J, aw)
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aw))) = uint8(bH)
	ay = 68
s:
	if ay == 68 {
		goto t
	}
	b = h
	goto b
u:
	aq = 0
	goto j
i:
	ap = an + 1
	if ap == 0 {
		goto v
	}
	base.MemoryCopy(m, f, H, ap)
v:
	goto u
w:
	au = 0
	goto q
p:
	at = ar + 1
	if at == 0 {
		goto x
	}
	base.MemoryCopy(m, g, I, at)
x:
	goto w
t:
	i = Fn2364(m, h, 3200)
	a = m.M
	if i == 0 {
		c = h
		goto a
	}
	K = Fn12458(m, l0)
	a = m.M
	az = Fn12685(m, K)
	a = m.M
	if uint32(az) < 3200 {
		goto y
	}
	aA = 3199
	base.MemoryCopy(m, i, K, aA)
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aA))) = uint8(bI)
	aC = 68
z:
	if aC != 68 {
		b = i
		goto b
	}
	j = Fn2364(m, i, 6400)
	a = m.M
	if j == 0 {
		c = i
		goto a
	}
	L = Fn12458(m, l0)
	a = m.M
	aD = Fn12685(m, L)
	a = m.M
	if uint32(aD) < 6400 {
		goto A
	}
	base.MemoryCopy(m, j, L, int32(6399))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = uint8(bJ)
	aF = 68
B:
	if aF == 68 {
		goto C
	}
	b = j
	goto b
D:
	ay = 0
	goto s
r:
	ax = av + 1
	if ax == 0 {
		goto E
	}
	base.MemoryCopy(m, h, J, ax)
E:
	goto D
F:
	aC = 0
	goto z
y:
	aB = az + 1
	if aB == 0 {
		goto G
	}
	base.MemoryCopy(m, i, K, aB)
G:
	goto F
C:
	k = Fn2364(m, j, 12800)
	a = m.M
	if k == 0 {
		c = j
		goto a
	}
	N = Fn12458(m, l0)
	a = m.M
	aG = Fn12685(m, N)
	a = m.M
	if uint32(aG) < 12800 {
		goto H
	}
	base.MemoryCopy(m, k, N, int32(12799))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = uint8(bK)
	aI = 68
I:
	if aI != 68 {
		b = k
		goto b
	}
	l = Fn2364(m, k, 25600)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
	O = Fn12458(m, l0)
	a = m.M
	aJ = Fn12685(m, O)
	a = m.M
	if uint32(aJ) < 25600 {
		goto J
	}
	base.MemoryCopy(m, l, O, int32(25599))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = uint8(bL)
	aL = 68
K:
	if aL == 68 {
		goto L
	}
	b = l
	goto b
M:
	aF = 0
	goto B
A:
	aE = aD + 1
	if aE == 0 {
		goto N
	}
	base.MemoryCopy(m, j, L, aE)
N:
	goto M
O:
	aI = 0
	goto I
H:
	aH = aG + 1
	if aH == 0 {
		goto P
	}
	base.MemoryCopy(m, k, N, aH)
P:
	goto O
L:
	n = Fn2364(m, l, 51200)
	a = m.M
	if n == 0 {
		c = l
		goto a
	}
	P = Fn12458(m, l0)
	a = m.M
	aM = Fn12685(m, P)
	a = m.M
	if uint32(aM) < 51200 {
		goto Q
	}
	base.MemoryCopy(m, n, P, int32(51199))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint8(bM)
	aO = 68
R:
	if aO != 68 {
		b = n
		goto b
	}
	o = Fn2364(m, n, 102400)
	a = m.M
	if o == 0 {
		c = n
		goto a
	}
	Q = Fn12458(m, l0)
	a = m.M
	aP = Fn12685(m, Q)
	a = m.M
	if uint32(aP) < 102400 {
		goto S
	}
	base.MemoryCopy(m, o, Q, int32(102399))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))) = uint8(bN)
	aR = 68
T:
	if aR == 68 {
		goto U
	}
	b = o
	goto b
V:
	aL = 0
	goto K
J:
	aK = aJ + 1
	if aK == 0 {
		goto W
	}
	base.MemoryCopy(m, l, O, aK)
W:
	goto V
X:
	aO = 0
	goto R
Q:
	aN = aM + 1
	if aN == 0 {
		goto Y
	}
	base.MemoryCopy(m, n, P, aN)
Y:
	goto X
U:
	p = Fn2364(m, o, 204800)
	a = m.M
	if p == 0 {
		c = o
		goto a
	}
	R = Fn12458(m, l0)
	a = m.M
	aS = Fn12685(m, R)
	a = m.M
	if uint32(aS) < 204800 {
		goto Z
	}
	base.MemoryCopy(m, p, R, int32(204799))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[46]))) = uint8(bO)
	aU = 68
aa:
	if aU != 68 {
		b = p
		goto b
	}
	q = Fn2364(m, p, 409600)
	a = m.M
	if q == 0 {
		c = p
		goto a
	}
	S = Fn12458(m, l0)
	a = m.M
	aV = Fn12685(m, S)
	a = m.M
	if uint32(aV) < 409600 {
		goto ab
	}
	base.MemoryCopy(m, q, S, int32(409599))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = uint8(bP)
	aX = 68
ac:
	if aX == 68 {
		goto ad
	}
	b = q
	goto b
ae:
	aR = 0
	goto T
S:
	aQ = aP + 1
	if aQ == 0 {
		goto af
	}
	base.MemoryCopy(m, o, Q, aQ)
af:
	goto ae
ag:
	aU = 0
	goto aa
Z:
	aT = aS + 1
	if aT == 0 {
		goto ah
	}
	base.MemoryCopy(m, p, R, aT)
ah:
	goto ag
ad:
	r = Fn2364(m, q, 819200)
	a = m.M
	if r == 0 {
		c = q
		goto a
	}
	T = Fn12458(m, l0)
	a = m.M
	aY = Fn12685(m, T)
	a = m.M
	if uint32(aY) < 819200 {
		goto ai
	}
	base.MemoryCopy(m, r, T, int32(819199))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))) = uint8(bQ)
	a0 = 68
aj:
	if a0 != 68 {
		b = r
		goto b
	}
	s = Fn2364(m, r, 1638400)
	a = m.M
	if s == 0 {
		c = r
		goto a
	}
	U = Fn12458(m, l0)
	a = m.M
	a1 = Fn12685(m, U)
	a = m.M
	if uint32(a1) < 1638400 {
		goto ak
	}
	base.MemoryCopy(m, s, U, int32(1638399))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))) = uint8(bR)
	a3 = 68
al:
	if a3 == 68 {
		goto am
	}
	b = s
	goto b
an:
	aX = 0
	goto ac
ab:
	aW = aV + 1
	if aW == 0 {
		goto ao
	}
	base.MemoryCopy(m, q, S, aW)
ao:
	goto an
ap:
	a0 = 0
	goto aj
ai:
	aZ = aY + 1
	if aZ == 0 {
		goto aq
	}
	base.MemoryCopy(m, r, T, aZ)
aq:
	goto ap
am:
	t = Fn2364(m, s, 3276800)
	a = m.M
	if t == 0 {
		c = s
		goto a
	}
	V = Fn12458(m, l0)
	a = m.M
	a4 = Fn12685(m, V)
	a = m.M
	if uint32(a4) < 3276800 {
		goto ar
	}
	base.MemoryCopy(m, t, V, int32(3276799))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[50]))) = uint8(bS)
	a6 = 68
as:
	if a6 != 68 {
		b = t
		goto b
	}
	u = Fn2364(m, t, 6553600)
	a = m.M
	if u == 0 {
		c = t
		goto a
	}
	W = Fn12458(m, l0)
	a = m.M
	a7 = Fn12685(m, W)
	a = m.M
	if uint32(a7) < 6553600 {
		goto at
	}
	base.MemoryCopy(m, u, W, int32(6553599))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))) = uint8(bT)
	a9 = 68
au:
	if a9 == 68 {
		goto av
	}
	b = u
	goto b
aw:
	a3 = 0
	goto al
ak:
	a2 = a1 + 1
	if a2 == 0 {
		goto ax
	}
	base.MemoryCopy(m, s, U, a2)
ax:
	goto aw
ay:
	a6 = 0
	goto as
ar:
	a5 = a4 + 1
	if a5 == 0 {
		goto az
	}
	base.MemoryCopy(m, t, V, a5)
az:
	goto ay
av:
	v = Fn2364(m, u, 13107200)
	a = m.M
	if v == 0 {
		c = u
		goto a
	}
	X = Fn12458(m, l0)
	a = m.M
	ba = Fn12685(m, X)
	a = m.M
	if uint32(ba) < 13107200 {
		goto aA
	}
	base.MemoryCopy(m, v, X, int32(13107199))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[52]))) = uint8(bU)
	bc = 68
aB:
	if bc != 68 {
		b = v
		goto b
	}
	w = Fn2364(m, v, 26214400)
	a = m.M
	if w == 0 {
		c = v
		goto a
	}
	Y = Fn12458(m, l0)
	a = m.M
	bd = Fn12685(m, Y)
	a = m.M
	if uint32(bd) < 26214400 {
		goto aC
	}
	base.MemoryCopy(m, w, Y, int32(26214399))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[53]))) = uint8(bV)
	bf = 68
aD:
	if bf == 68 {
		goto aE
	}
	b = w
	goto b
aF:
	a9 = 0
	goto au
at:
	a8 = a7 + 1
	if a8 == 0 {
		goto aG
	}
	base.MemoryCopy(m, u, W, a8)
aG:
	goto aF
aH:
	bc = 0
	goto aB
aA:
	bb = ba + 1
	if bb == 0 {
		goto aI
	}
	base.MemoryCopy(m, v, X, bb)
aI:
	goto aH
aE:
	x = Fn2364(m, w, 52428800)
	a = m.M
	if x == 0 {
		c = w
		goto a
	}
	Z = Fn12458(m, l0)
	a = m.M
	bg = Fn12685(m, Z)
	a = m.M
	if uint32(bg) < 52428800 {
		goto aJ
	}
	base.MemoryCopy(m, x, Z, int32(52428799))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[54]))) = uint8(bW)
	bi = 68
aK:
	if bi != 68 {
		b = x
		goto b
	}
	y = Fn2364(m, x, 104857600)
	a = m.M
	if y == 0 {
		c = x
		goto a
	}
	aa = Fn12458(m, l0)
	a = m.M
	bj = Fn12685(m, aa)
	a = m.M
	if uint32(bj) < 104857600 {
		goto aL
	}
	base.MemoryCopy(m, y, aa, int32(104857599))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[55]))) = uint8(bX)
	bl = 68
aM:
	if bl == 68 {
		goto aN
	}
	b = y
	goto b
aO:
	bf = 0
	goto aD
aC:
	be = bd + 1
	if be == 0 {
		goto aP
	}
	base.MemoryCopy(m, w, Y, be)
aP:
	goto aO
aQ:
	bi = 0
	goto aK
aJ:
	bh = bg + 1
	if bh == 0 {
		goto aR
	}
	base.MemoryCopy(m, x, Z, bh)
aR:
	goto aQ
aN:
	z = Fn2364(m, y, 209715200)
	a = m.M
	if z == 0 {
		c = y
		goto a
	}
	ab = Fn12458(m, l0)
	a = m.M
	bm = Fn12685(m, ab)
	a = m.M
	if uint32(bm) < 209715200 {
		goto aS
	}
	base.MemoryCopy(m, z, ab, int32(209715199))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = uint8(bY)
	bo = 68
aT:
	if bo != 68 {
		b = z
		goto b
	}
	A = Fn2364(m, z, 419430400)
	a = m.M
	if A == 0 {
		c = z
		goto a
	}
	ac = Fn12458(m, l0)
	a = m.M
	bp = Fn12685(m, ac)
	a = m.M
	if uint32(bp) < 419430400 {
		goto aU
	}
	base.MemoryCopy(m, A, ac, int32(419430399))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[57]))) = uint8(bZ)
	br = 68
aV:
	if br == 68 {
		goto aW
	}
	b = A
	goto b
aX:
	bl = 0
	goto aM
aL:
	bk = bj + 1
	if bk == 0 {
		goto aY
	}
	base.MemoryCopy(m, y, aa, bk)
aY:
	goto aX
aZ:
	bo = 0
	goto aT
aS:
	bn = bm + 1
	if bn == 0 {
		goto a0
	}
	base.MemoryCopy(m, z, ab, bn)
a0:
	goto aZ
aW:
	B = Fn2364(m, A, 838860800)
	a = m.M
	if B == 0 {
		c = A
		goto a
	}
	ad = Fn12458(m, l0)
	a = m.M
	bs = Fn12685(m, ad)
	a = m.M
	if uint32(bs) < 838860800 {
		goto a1
	}
	base.MemoryCopy(m, B, ad, int32(838860799))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[58]))) = uint8(b0)
	bu = 68
a2:
	if bu != 68 {
		b = B
		goto b
	}
	C = Fn2364(m, B, 1677721600)
	a = m.M
	if C == 0 {
		c = B
		goto a
	}
	ae = Fn12458(m, l0)
	a = m.M
	bv = Fn12685(m, ae)
	a = m.M
	if uint32(bv) < 1677721600 {
		goto a3
	}
	base.MemoryCopy(m, C, ae, int32(1677721599))
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[59]))) = uint8(b1)
	bx = 68
a4:
	if bx == 68 {
		goto a5
	}
	b = C
	goto b
a6:
	br = 0
	goto aV
aU:
	bq = bp + 1
	if bq == 0 {
		goto a7
	}
	base.MemoryCopy(m, A, ac, bq)
a7:
	goto a6
a8:
	bu = 0
	goto a2
a1:
	bt = bs + 1
	if bt == 0 {
		goto a9
	}
	base.MemoryCopy(m, B, ad, bt)
a9:
	goto a8
a5:
	Fn2365(m, C)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = Fn1132(m, b2)
	a = m.M
	D = 0
	goto c
ba:
	bx = 0
	goto a4
a3:
	bw = bv + 1
	if bw == 0 {
		goto bb
	}
	base.MemoryCopy(m, C, ae, bw)
bb:
	goto ba
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, bj, ab, z, ac, l, i, t, ad, ae, T, j, af, bk, bl int32
	var bm, n, bn, bo, bp, ag, bq, ah, ai, U, o, br, bs, bt, p, bu int32
	var bv, bw, aj, bx, ak, al, am, an, by, ao, bz, ap, e, f, A, bA int32
	var c, I, bB, g, bC, aq, B, bD, bE, ar, as, bF, at, au, bG, bH int32
	var bI, k, av, bJ, bK, aw, ax, bL, bM, V, ay, J, az, aA, C, aB int32
	var aC, W, bN, D, bO, X, bP, K, E, aD, aE, aF, Y, aG, bQ, bR int32
	var u, aH, aI, L, bS, aJ, aK, bT, F, bU, v, bV, q, bW, bX, aL int32
	var aM, bY, aN, aO, bZ, w, N, aP, aQ, aR, aS, b0, G, b1, x, b2 int32
	var r, b3, b4, aT, aU, b5, aV, aW, b6, y, O, aX, aY, aZ, a0, Z int32
	var b7, s, a1, a2, a3, a4, a5, a6, aa, b8, h, P, b9, ca, cb, Q int32
	var H, a7, a8, a9, ba, R, bb, bc, bd, be, bf, S, bg, bh, d int32
	_, _, _, _, _, _ = bq, bx, bF, bG, bH, bI
	bi = m.G0
	b = bi - 160
	m.G0 = b
	if l3 != 0 {
		goto w
	}
	ab = 0
x:
	if l3 != 0 {
		goto r
	}
	if l1 == 0 {
		goto r
	}
	if uint32(l2+-2) < 3 {
		l = l1
		goto y
	}
r:
	z = 0
	ac = Fn4244(m, l1, l2, z, l3, 20433180, 2, 4, z, z, b+32)
	a = m.M
	if ac == z {
		d = z
		goto a
	}
	l = ac
y:
	i = *(*int32)(unsafe.Add(a, uint32(l+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = ab + l2
	ae = ad + -2
	if ae != 0 {
		goto z
	}
	T = 0
	e = T
	f = T
	A = T
f:
	bA = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 16888714
	bB = m.G0
	g = bB - 64
	m.G0 = g
	if t != 0 {
		goto A
	}
	bC = Fn4784(m)
	a = m.M
	B = bC
B:
	bD = Fn4770(m, B)
	a = m.M
	if bD == 0 {
		goto C
	}
	if A == 0 {
		k = B
		goto b
	}
	bE = Fn4771(m, B)
	a = m.M
	if bE == 5 {
		k = B
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[60]))
	if t != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	bF = Fn4103(m, as, 16865946, g)
	a = m.M
	k = ar
b:
	m.G0 = g + 64
	if k == 0 {
		d = bA
		goto a
	}
	av = 0
	base.MemoryFill(m, b+72, av, int32(88))
	if i != 0 {
		goto E
	}
	aw = 0
F:
	if aw != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ax = 0
	bL = *(*int32)(unsafe.Add(a, _consts[19]))
	bM = m.G0
	V = bM - 16
	m.G0 = V
	ay = c + 88
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b
	if J == ax {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	if aA != 0 {
		goto i
	}
	Fn2144(m, J)
	a = m.M
i:
	C = Fn3064(m, 16981106, b)
	a = m.M
	if C == 0 {
		goto j
	}
	Fn4107(m, c, bL, C)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	if aC != 0 {
		goto j
	}
	Fn2144(m, C)
	a = m.M
j:
	m.G0 = V + 16
	d = av
a:
	m.G0 = b + 160
	return d
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ab = bj
	goto x
z:
	j = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if j == 0 {
		U = ae
		goto s
	}
	af = 4
	bk = *(*int32)(unsafe.Add(a, uint32(j+af)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&af != 0 {
		goto H
	}
	bm = m.G0
	n = bm - 16
	m.G0 = n
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	if j != 20198636 {
		goto I
	}
	ag = 16920033
J:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17042824
	*(*int32)(unsafe.Add(a, uint32(n))) = 16893303
	bq = Fn4103(m, bn, 16847981, n)
	a = m.M
	m.G0 = n + 16
	d = 0
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if o == 0 {
		al = U
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&32 != 0 {
		goto K
	}
	bt = m.G0
	p = bt - 16
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, _consts[19]))
	if o != 20198636 {
		goto L
	}
	aj = 16920033
M:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 17042806
	*(*int32)(unsafe.Add(a, uint32(p))) = 16893303
	bx = Fn4103(m, bu, 16847981, p)
	a = m.M
	m.G0 = p + 16
	d = 0
	goto a
H:
	ah = ad + -3
	if ah != 0 {
		U = ah
		goto s
	}
	ai = 0
	e = ai
	f = j
	A = ai
	goto f
I:
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	ag = bp
	goto J
t:
	am = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if am == 0 {
		goto N
	}
	an = 0
	by = Fn2163(m, am)
	a = m.M
	if by < an {
		d = an
		goto a
	}
	if al == 1 {
		e = o
		f = j
		A = 0
		goto f
	}
N:
	ao = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l+20)))
	ap = Fn2163(m, bz)
	a = m.M
	if ap < ao {
		d = ao
		goto a
	}
	e = o
	f = j
	A = ap
	goto f
K:
	ak = U + -1
	if ak != 0 {
		al = ak
		goto t
	}
	e = o
	f = j
	A = 0
	goto f
L:
	bv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aj = bw
	goto M
A:
	aq = Fn4786(m, t)
	a = m.M
	if aq != 0 {
		B = aq
		goto B
	}
	k = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	bI = Fn4103(m, as, 16981939, g+16)
	a = m.M
	k = ar
	goto b
C:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
		bG = Fn4103(m, au, 17023206, g+32)
		a = m.M
		k = at
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	bH = Fn4103(m, au, 17023248, g+48)
	a = m.M
	k = at
	goto b
G:
	W = b + 88
	bN = m.G0
	D = bN - 16
	m.G0 = D
	bO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bO == 20184656 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	Fn4028(m, c, 0, D, 16981010, D)
	a = m.M
	u = -1
c:
	m.G0 = D + 16
	if -1 < u {
		goto k
	}
	aH = 0
	aI = c + 88
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	bS = Fn4037(m, c, i, W)
	a = m.M
	if bS < 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aK
	if aK != 0 {
		goto k
	}
	Fn2144(m, L)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if f == 0 {
		goto g
	}
	if f == 20198636 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bT < 1 {
		goto g
	}
	F = b + 112
	switch int32(1) {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, c, bZ, 16878099)
	a = m.M
S:
	w = -1
d:
	N = w
l:
	if -1 < N {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto U
	}
	Fn4030(m, 0, aP)
	a = m.M
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		goto V
	}
	Fn4030(m, 0, aQ)
	a = m.M
V:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		goto W
	}
	d = 0
	goto a
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+64)))
	aw = base.B2i32(bK != 0)
	goto F
P:
	bf = c + 88
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	if S == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	if bh != 0 {
		goto m
	}
	Fn2144(m, S)
	a = m.M
m:
	d = aH
	goto a
O:
	X = -1
	bP = Fn1457(m, c, i)
	a = m.M
	if X < bP {
		goto X
	}
	K = Fn4110(m, c)
	a = m.M
	E = Fn3052(m, 16928403)
	a = m.M
	if E == 0 {
		goto n
	}
	Fn4024(m, c, K, 0, E)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto n
	}
	Fn2144(m, E)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aF {
		u = X
		goto c
	}
	Y = -1
	aG = aF + Y
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	if aG != 0 {
		u = Y
		goto c
	}
	Fn2144(m, K)
	a = m.M
	u = Y
	goto c
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bR = Fn4025(m, c, bQ, W)
	a = m.M
	if bR < 0 {
		u = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 1757
	u = 0
	goto c
g:
	if e == 0 {
		goto h
	}
	if e == 20198636 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 < 1 {
		goto h
	}
	G = b + 136
	switch int32(1) {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, c, b6, 16878099)
	a = m.M
aa:
	y = -1
e:
	O = y
o:
	if -1 < O {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == 0 {
		goto ac
	}
	Fn4030(m, 0, aX)
	a = m.M
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY == 0 {
		goto ad
	}
	Fn4030(m, 0, aY)
	a = m.M
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		goto ae
	}
	d = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
R:
	v = 0
	bV = Fn4034(m, c, f, 1, F)
	a = m.M
	if bV == v {
		w = v
		goto d
	}
	q = Fn4110(m, c)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bW != 20184656 {
		goto u
	}
	bX = Fn4027(m, c, f, F)
	a = m.M
	if bX != 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		w = v
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		w = v
		goto d
	}
	Fn2144(m, q)
	a = m.M
	N = 0
	goto l
Q:
	bU = Fn4034(m, c, f, 0, F)
	a = m.M
	N = bU
	goto l
u:
	bY = Fn4037(m, c, f, F)
	a = m.M
	if bY != 0 {
		goto ag
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		w = v
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		w = v
		goto d
	}
	Fn2144(m, q)
	a = m.M
	N = 0
	goto l
af:
	Fn4109(m, c)
	a = m.M
	goto u
ag:
	Fn4100(m, c, q)
	a = m.M
	goto S
W:
	aS = 0
	Fn4030(m, aS, aR)
	a = m.M
	d = aS
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = 0
	b7 = Fn5336(m, c, k, Z, b+72, Z, b+64)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < b7 {
		goto ah
	}
	if s == 0 {
		H = Z
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 != 0 {
		goto aj
	}
	a2 = 20198636
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	if s != 0 {
		goto al
	}
	a3 = 20198636
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = 16984738
	a5 = 16
	a6 = b + a5
	aa = 0
	b8 = m.G0
	h = b8 - a5
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	P = Fn4648(m, a4, aa)
	a = m.M
	if P < aa {
		Q = aa
		goto p
	}
	if P != 0 {
		goto an
	}
	Q = 20198636
p:
	m.G0 = h + 16
	H = Q
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 == 0 {
		goto ao
	}
	Fn4030(m, 0, a7)
	a = m.M
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto ap
	}
	Fn4030(m, 0, a8)
	a = m.M
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a9 == 0 {
		goto aq
	}
	Fn4030(m, 0, a9)
	a = m.M
aq:
	ba = 0
	base.MemoryFill(m, b+72, ba, int32(88))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == ba {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	if bc != 0 {
		goto q
	}
	Fn2144(m, R)
	a = m.M
q:
	if s == 0 {
		d = H
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		d = H
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		d = H
		goto a
	}
	Fn2144(m, s)
	a = m.M
	d = H
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto h
Z:
	x = 0
	b2 = Fn4034(m, c, e, 1, G)
	a = m.M
	if b2 == x {
		y = x
		goto e
	}
	r = Fn4110(m, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b3 != 20184656 {
		goto v
	}
	b4 = Fn4027(m, c, e, G)
	a = m.M
	if b4 != 0 {
		goto ar
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		y = x
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		y = x
		goto e
	}
	Fn2144(m, r)
	a = m.M
	O = 0
	goto o
Y:
	b1 = Fn4034(m, c, e, 0, G)
	a = m.M
	O = b1
	goto o
v:
	b5 = Fn4037(m, c, e, G)
	a = m.M
	if b5 != 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		y = x
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		y = x
		goto e
	}
	Fn2144(m, r)
	a = m.M
	O = 0
	goto o
ar:
	Fn4109(m, c)
	a = m.M
	goto v
as:
	Fn4100(m, c, r)
	a = m.M
	goto aa
ae:
	a0 = 0
	Fn4030(m, a0, aZ)
	a = m.M
	d = a0
	goto a
aj:
	a2 = a1
	goto ak
al:
	a3 = s
	goto am
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b9
	if P == 1 {
		ca = Fn4649(m, h+8, h+4)
		a = m.M
		Q = ca
		goto p
	}
	cb = Fn4650(m, h+8, h+4, 0, P)
	a = m.M
	Q = cb
	goto p
}
func Fn5626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, bn, bo, X, Y, bp, bq, Z, aa, br, C, O, d, bs, D int32
	var bt, bu, bv, ab, ac, bw, ad, ae, af, bx, ag, ah, ai, by, aj, bz int32
	var E, bA, bB, bC, ak, al, bD, am, an, ao, bE, ap, aq, ar, bF, as int32
	var bG, at, au, av, bH, aw, ax, t, bI, F, G, bJ, bK, u, bL, ay int32
	var H, az, k, bM, aA, P, Q, aB, v, aC, bN, aD, bO, aE, aF, w int32
	var bP, I, J, bQ, bR, x, bS, aG, K, aH, l, bT, aI, R, S, aJ int32
	var g, e, n, bU, o, aK, bV, aL, aM, aN, bW, aO, bX, bY, bZ, b0 int32
	var b1, f, aP, aQ, y, aR, aS, aT, aU, T, aV, aW, aX, aY, c, z int32
	var b2, A, aZ, a0, a1, a2, b3, p, a3, b4, a4, a5, b5, a6, b6, b7 int32
	var b8, b9, ca, L, a7, a8, q, a9, ba, r, bb, bc, bd, be, bf, h int32
	var bg, bh, B, bi, cb, bj, i, cc, cd, bk, s, U, ce, bl, bm, N int64
	var V, W int64
	_, _, _, _, _, _ = bL, bM, bS, bT, b1, ca
	j = 0
	b = Fn507(m, l1)
	a = m.M
	if b == j {
		h = j
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bn&3 + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Z = int32(uint32(bq) >> 3)
	if Z != 0 {
		goto w
	}
	bg = 0
x:
	bh = bg + -1
	B = base.I64_div_s(bh, int64(2))
	if bh < 64 {
		goto y
	}
	C = -1
z:
	O = C + 1
	if 0 < int64(uint64(B)>>(uint(base.I64_extend_i32_u(C+7))%64)) {
		C = O
		goto z
	}
	bi = B << 1
	d = Fn1701(m, b, bi+-62)
	a = m.M
	if d == 0 {
		goto a
	}
	bs = m.G0
	D = bs - 16
	m.G0 = D
	if d != 0 {
		goto A
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	i = -1
f:
	m.G0 = D + 16
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if i == -1 {
		goto B
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(i)>>56)))+uint32(_consts[61]))))
	by = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(i)>>41)), ai)
	aj = ai<<7 + by
	cc = base.I64_div_u_s(int64(uint64(i)>>17), base.I64_extend_i32_u(aj))
	aF = aj<<15 + base.I32_wrap_i64(cc)
C:
	bm = int64(uint64(B) >> (uint(base.I64_extend_i32_u(C+2)) % 64))
	w = int32(uint32(aF) >> (uint(31-base.I32_wrap_i64(bm)) % 32))
	if 1024 < uint32(w) {
		goto D
	}
	g = w<<4 + 20252432
c:
	if g == 0 {
		goto a
	}
	if O < 0 {
		c = g
		goto j
	}
	e = g
	N = base.I64_extend_i32_u(O)
	V = bm
E:
	W = int64(uint64(B) >> (uint(N) % 64))
	n = Fn1701(m, b, bi|1-(V+W))
	a = m.M
	if n == 0 {
		r = e
		goto d
	}
	bU = m.G0
	o = bU - 16
	m.G0 = o
	aK = Fn524(m, n, e, 116)
	a = m.M
	if aK != 20199428 {
		f = aK
		goto F
	}
	bV = 0
	aL = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, _consts[62])) = aM
	if aM != 0 {
		goto k
	}
	Fn2144(m, 20199428)
	a = m.M
k:
	aN = 4
	bW = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	aO = 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW+aO)))
	bY = *(*int32)(unsafe.Add(a, uint32(n+aN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bX
	b0 = *(*int32)(unsafe.Add(a, _consts[19]))
	b1 = Fn4103(m, b0, 17045799, o)
	a = m.M
	f = bV
F:
	m.G0 = o + 16
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	if f == 0 {
		r = e
		goto d
	}
	y = Fn1703(m, e, W+(V^-1))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	if y != 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		h = j
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		h = j
		goto b
	}
	bf = j
H:
	Fn2144(m, b)
	a = m.M
	h = bf
b:
	return h
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	bp = Fn1648(m, 0)
	a = m.M
	return bp
v:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bo, 16908334)
	a = m.M
	goto a
w:
	aa = Z + -1
	br = *(*int32)(unsafe.Add(a, uint32(b+aa<<2+12)))
	bg = base.I64_extend_i32_u(aa)*30 + base.I64_extend_i32_u(32-base.I32_clz(br))
	goto x
B:
	aC = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if aD == aC {
		aE = aC
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bO
I:
	if aE != 0 {
		goto a
	}
	aF = -1
	goto C
y:
	bz = m.G0
	E = bz - 16
	m.G0 = E
	if b != 0 {
		goto J
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	s = -1
g:
	m.G0 = E + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	if s != -1 {
		goto K
	}
	ar = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bF+88)))
	if as == ar {
		at = ar
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bG
L:
	if at != 0 {
		h = j
		goto b
	}
K:
	au = 31 - base.I32_wrap_i64(B)
	U = s << (uint(base.I64_extend_i32_u(au<<1)) % 64)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>56)))+uint32(_consts[61]))))
	bH = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(U)>>41)), av)
	aw = av<<7 + bH
	ce = base.I64_div_u_s(int64(uint64(U)>>17), base.I64_extend_i32_u(aw))
	ax = int32(uint32(aw<<15+base.I32_wrap_i64(ce)) >> (uint(au) % 32))
	bl = base.I64_extend_i32_u(ax)
	t = ax - base.B2i32(uint64(s) < uint64(bl*bl))
	if 1024 < uint32(t) {
		goto M
	}
	v = t<<4 + 20252432
e:
	return v
A:
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if bu&1 == 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, bv, 16951298)
		a = m.M
		i = -1
		goto f
	}
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	if !(uint32(ab) < uint32(ac&-5)) {
		bw = *(*int32)(unsafe.Add(a, uint32(d+12)))
		i = base.I64_extend_i32_u(bw * (1 - ac&3))
		goto f
	}
	ad = 8
	ae = 1
	af = 0
	bx = Fn1664(m, d, D+ad, ad, ae, af, ae)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bx < af {
		goto N
	}
	bj = cb
O:
	i = bj
	goto f
N:
	bj = -1
	goto O
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if bB&1 == 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, bC, 16951298)
		a = m.M
		s = -1
		goto g
	}
	ak = 8
	al = *(*int32)(unsafe.Add(a, uint32(b+ak)))
	if !(uint32(ak) < uint32(al&-5)) {
		bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
		s = base.I64_extend_i32_u(bD * (1 - al&3))
		goto g
	}
	am = 8
	an = 1
	ao = 0
	bE = Fn1664(m, b, E+am, am, an, ao, an)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bE < ao {
		goto P
	}
	bk = cd
Q:
	s = bk
	goto g
P:
	bk = -1
	goto Q
M:
	if 1073741823 < uint32(t) {
		goto R
	}
	bI = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if G == bI {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))) = bK + -1
	Fn2197(m, G)
	a = m.M
	H = G
T:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = t
	az = 8
	*(*int32)(unsafe.Add(a, uint32(H+az))) = az
	v = H
	goto e
R:
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto U
	}
	bM = Fn4137(m)
	a = m.M
	v = 0
	goto e
S:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bL = Fn4137(m)
		a = m.M
		v = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ay + 1
V:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	H = u
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aA + 1
W:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 16
	P = t
	Q = k + 12
X:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P & 1073741823
	aB = int32(uint32(P) >> 30)
	if aB != 0 {
		P = aB
		Q = Q + 4
		goto X
	}
	v = k
	goto e
D:
	if 1073741823 < uint32(w) {
		goto Y
	}
	bP = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if J == bP {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = bR + -1
	Fn2197(m, J)
	a = m.M
	K = J
aa:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = w
	aH = 8
	*(*int32)(unsafe.Add(a, uint32(K+aH))) = aH
	g = K
	goto c
Y:
	l = Fn2372(m, 20)
	a = m.M
	if l != 0 {
		goto ab
	}
	bT = Fn4137(m)
	a = m.M
	g = 0
	goto c
Z:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		bS = Fn4137(m)
		a = m.M
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aG + 1
ac:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	K = x
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aI + 1
ad:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 16
	R = w
	S = l + 12
ae:
	*(*int32)(unsafe.Add(a, uint32(S))) = R & 1073741823
	aJ = int32(uint32(R) >> 30)
	if aJ != 0 {
		R = aJ
		S = S + 4
		goto ae
	}
	g = l
	goto c
d:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
j:
	z = Fn532(m, c, c)
	a = m.M
	if z == 0 {
		r = c
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[63]))
	A = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b, z, 0)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2144(m, z)
	a = m.M
p:
	if A == 0 {
		r = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto q
	}
	Fn2144(m, A)
	a = m.M
q:
	if A == 20150616 {
		goto af
	}
	q = c
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		h = q
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba == 0 {
		bf = q
		goto H
	}
	h = q
	goto b
ag:
	c = T
	goto j
G:
	T = Fn531(m, y, f)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto r
	}
	Fn2144(m, y)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto s
	}
	Fn2144(m, f)
	a = m.M
s:
	if T == 0 {
		goto a
	}
	if base.B2i32(N < 1) == 0 {
		e = T
		N = N + -1
		V = W
		goto E
	}
	goto ag
af:
	b3 = m.G0
	p = b3 - 16
	m.G0 = p
	a3 = Fn524(m, c, 20252448, 4)
	a = m.M
	if a3 != 20199428 {
		L = a3
		goto ah
	}
	b4 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, _consts[62])) = a5
	if a5 != 0 {
		goto t
	}
	Fn2144(m, 20199428)
	a = m.M
t:
	b5 = *(*int32)(unsafe.Add(a, _consts[64]))
	a6 = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+a6)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	ca = Fn4103(m, b9, 17045799, p)
	a = m.M
	L = b4
ah:
	m.G0 = p + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		q = L
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		q = L
		goto h
	}
	Fn2144(m, c)
	a = m.M
	q = L
	goto h
}
func Fn5633(m *base.Module, l0 int32) {
	a := m.M
	var b, v, w, x, c, y, z, A, d, B, C, D, e, E, F, G int32
	var f, H, I, J, g, K, L, N, h, O, P, Q, i, R, S, T int32
	var j, U, V, W, k, X, Y, Z, l, aa, ab, ac, n, ad, ae, af int32
	var o, ag, ah, ai, p, aj, ak, al, q, am, an, ao, r, ap, aq, ar int32
	var s, as, at, au, t, av, aw, ax, u, ay, az int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	x = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	A = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = C
			if C != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	D = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	G = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	J = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			if L != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	N = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	Q = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	T = l0 + 32
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = V
			if V != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	W = l0 + 36
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Y
			if Y != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	Z = l0 + 40
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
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
	ac = l0 + 44
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ae
			if ae != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	af = l0 + 48
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ah
			if ah != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ai = l0 + 52
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ak
			if ak != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	al = l0 + 56
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(al))) = 0
		am = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = an
			if an != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	ao = l0 + 60
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ao))) = 0
		ap = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aq
			if aq != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	ar = l0 + 64
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ar))) = 0
		as = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = at
			if at != 0 {
			} else {
				Fn2144(m, s)
				a = m.M
			}
		}
	}
	au = l0 + 68
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(au))) = 0
		av = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aw
			if aw != 0 {
			} else {
				Fn2144(m, t)
				a = m.M
			}
		}
	}
	ax = l0 + 72
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ax))) = 0
		ay = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < ay {
		} else {
			az = ay + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = az
			if az != 0 {
			} else {
				Fn2144(m, u)
				a = m.M
			}
		}
	}
	return
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, y, e, k, l, am, an, z, A, n, ao, B, j, b, ap int32
	var aq, C, o, D, d, E, F, p, G, ar, as, H, I, f, J, K int32
	var q, L, N, r, at, O, P, Q, au, R, av, aw, ax, ay, S, T int32
	var U, V, W, X, Y, Z, h, aa, ab, i, az, ac, s, t, aA, u int32
	var ad, aB, aC, v, w, aD, aE, ae, aF, af, ag, ah, ai, aj, x, ak int32
	var c int32
	_, _, _ = ay, aC, aF
	al = m.G0
	g = al - 32
	m.G0 = g
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	k = *(*int32)(unsafe.Add(a, uint32(e+20)))
	l = *(*int32)(unsafe.Add(a, uint32(e+y)))
	if l2 != 0 {
		goto j
	}
	j = l
	b = 0
k:
	if k < j {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aq != 0 {
		goto m
	}
	C = 16785995
n:
	Fn4116(m, ap, C)
	a = m.M
o:
	E = -1
	if b == 0 {
		c = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = E
		goto a
	}
	p = -1
	G = F + p
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = p
a:
	m.G0 = g + 32
	return c
j:
	if k < l {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if an != 0 {
		goto q
	}
	z = 16785995
r:
	Fn4116(m, am, z)
	a = m.M
	c = -1
	goto a
p:
	A = -1
	n = l + A
	*(*int32)(unsafe.Add(a, uint32(e+8))) = n
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = *(*int32)(unsafe.Add(a, uint32(ao+n<<2)))
	if B == 0 {
		c = A
		goto a
	}
	j = n
	b = B
	goto k
q:
	z = 16944404
	goto r
s:
	if k < o {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if as != 0 {
		goto u
	}
	H = 16785995
v:
	Fn4116(m, ar, H)
	a = m.M
w:
	if b == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	q = -1
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		c = q
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		c = q
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = q
	goto a
l:
	o = j + -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = *(*int32)(unsafe.Add(a, uint32(D+o<<2)))
	if d != 0 {
		goto s
	}
	goto o
m:
	C = 16944404
	goto n
x:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if at <= -1 {
		goto y
	}
	v = 16850330
	w = r
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	if l2 != 0 {
		goto z
	}
	ae = 16987500
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	aF = Fn4103(m, aD, v, g)
	a = m.M
B:
	if b == 0 {
		goto c
	}
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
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
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj <= 1073741823 {
		goto D
	}
	c = -1
	goto a
t:
	I = j + -2
	*(*int32)(unsafe.Add(a, uint32(e+8))) = I
	f = *(*int32)(unsafe.Add(a, uint32(D+I<<2)))
	if f != 0 {
		goto x
	}
	goto w
u:
	H = 16944404
	goto v
y:
	O = *(*int32)(unsafe.Add(a, uint32(f+156)))
	if O == 0 {
		v = 16963750
		w = r
		goto f
	}
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(d+P)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if au&P == 0 {
		v = 16850834
		w = Q
		goto f
	}
	if l2 == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if av&32 == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		ax = *(*int32)(unsafe.Add(a, uint32(R+12)))
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = ax
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16969079
		ay = Fn4103(m, aw, 16848614, g+16)
		a = m.M
		goto C
	}
E:
	S = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, f, d, b)
	a = m.M
	if S == 0 {
		goto B
	}
	if b == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	Z = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ab = h + Z
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	az = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if i != az {
		u = i
		ad = aa
		goto F
	}
	ac = int32(uint32(i)>>3) + 6
	if uint32(i^2147483647) < uint32(ac) {
		goto e
	}
	s = ac + i
	if 536870911 < uint32(s) {
		goto e
	}
	t = Fn2364(m, aa, s<<2)
	a = m.M
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = s
	*(*int32)(unsafe.Add(a, uint32(h+12))) = t
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	u = aA
	ad = t
F:
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ad+u<<2))) = S
	c = 0
	goto a
e:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1132(m, aB)
	a = m.M
	c = -1
	goto a
z:
	ae = 16969079
	goto A
D:
	x = -1
	ak = aj + x
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		c = x
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = x
	goto a
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, c, a2, V, D, i, W, X, Y, a3, E, a4, e, q, a5, Z int32
	var aa, ab, a6, F, ac, a7, ad, j, a8, ae, af, ag, a9, ba, bb, ah int32
	var bc, ai, r, aj, ak, al, bd, G, k, H, be, am, an, s, ao, ap int32
	var f, aq, ar, t, I, u, as, at, J, l, K, bf, au, av, v, aw int32
	var ax, w, ay, az, aA, L, x, aB, aC, N, O, bg, d, bh, aD, bi int32
	var bj, P, aE, aF, aG, aH, Q, bk, bl, aI, g, aJ, y, aK, aL, aM int32
	var bm, R, n, S, bn, aN, aO, z, aP, aQ, h, aR, aS, A, B, aT int32
	var T, aU, aV, aW, aX, U, aY, C, aZ, a0, o, p, b int32
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if a2 == 2469 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = l1 + 16
	if D == 0 {
		goto l
	}
	if l2 != 0 {
		goto l
	}
	if V == 1 {
		Y = D
		goto s
	}
l:
	i = 0
	W = 1
	X = Fn4244(m, D, V, l2, i, 20444280, W, W, i, i, c+28)
	a = m.M
	if X == i {
		b = i
		goto a
	}
	Y = X
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	if e == E {
		b = E
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+28))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -1
	a5 = Fn5793(m, e, a3)
	a = m.M
	if a5 <= -1 {
		goto t
	}
	b = e
a:
	m.G0 = c + 32
	return b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ab != 1 {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a6 != 0 {
		goto b
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
d:
	O = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	if d == O {
		b = O
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD != 0 {
		goto x
	}
	b = d
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		b = q
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		b = q
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = q
	goto a
c:
	Fn2144(m, o)
	a = m.M
	b = p
	goto a
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if ba == 2468 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = 0
	if l2 == ah {
		ai = ah
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ai = bc
y:
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	aj = ai + bb
	if aj < 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = 16
	al = c + ak
	bd = m.G0
	G = bd - ak
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	k = Fn3064(m, 17029730, al)
	a = m.M
	if k != 0 {
		goto A
	}
	t = -1
f:
	m.G0 = G + 16
	if t == 0 {
		goto d
	}
	I = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == I {
		b = I
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		b = I
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	J = 0
	if at == J {
		o = u
		p = J
		goto c
	}
	b = J
	goto a
u:
	if l2 == 0 {
		goto b
	}
	if ab != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a7 != 1 {
		goto b
	}
	ad = c + 28
	j = Fn3052(m, 16803053)
	a = m.M
	if j != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ag = -1
C:
	if ag < 0 {
		b = 0
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 != 0 {
		goto d
	}
	goto b
B:
	a8 = Fn1799(m, l2, j, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	ag = a8
	goto C
z:
	l = Fn3052(m, 17038512)
	a = m.M
	if l != 0 {
		goto D
	}
	aA = -1
E:
	if aA == 0 {
		goto d
	}
	L = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x == L {
		b = L
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		b = L
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	N = 0
	if aC == N {
		o = x
		p = N
		goto c
	}
	b = N
	goto a
A:
	H = 0
	be = *(*int32)(unsafe.Add(a, _consts[66]))
	if r != 0 {
		goto F
	}
	am = be
G:
	an = 0
	s = Fn3416(m, k, am, 1, an, an)
	a = m.M
	if s != 0 {
		goto H
	}
	f = -1
g:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		t = f
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		t = f
		goto f
	}
	Fn2144(m, k)
	a = m.M
	t = f
	goto f
H:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		f = H
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		f = H
		goto g
	}
	Fn2144(m, s)
	a = m.M
	f = H
	goto g
F:
	am = r
	goto G
D:
	K = 0
	bf = *(*int32)(unsafe.Add(a, _consts[66]))
	if r != 0 {
		goto I
	}
	au = bf
J:
	av = 0
	v = Fn3416(m, l, au, 1, av, av)
	a = m.M
	if v != 0 {
		goto K
	}
	w = -1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto n
	}
	Fn2144(m, l)
	a = m.M
n:
	aA = w
	goto E
K:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		w = K
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		w = K
		goto h
	}
	Fn2144(m, v)
	a = m.M
	w = K
	goto h
I:
	au = r
	goto J
x:
	bi = Fn5793(m, d, aD)
	a = m.M
	if -1 < bi {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if bj != 2468 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		goto o
	}
	Fn2144(m, P)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG <= 1073741823 {
		goto M
	}
	b = 0
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto N
	}
	b = d
	goto a
L:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bl + 88
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk
	aJ = d + 20
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aM = *(*int32)(unsafe.Add(a, _consts[65]))
	bm = m.G0
	R = bm - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	n = Fn3064(m, 16978918, c)
	a = m.M
	if n != 0 {
		goto O
	}
	A = -1
j:
	m.G0 = R + 16
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == 0 {
		goto P
	}
	if 1073741823 < B {
		goto p
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aV
	if aV != 0 {
		goto q
	}
	Fn2144(m, T)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= 1073741823 {
		goto Q
	}
	b = 0
	goto a
M:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = 0
	if aH == Q {
		o = d
		p = Q
		goto c
	}
	b = Q
	goto a
O:
	S = 0
	bn = *(*int32)(unsafe.Add(a, _consts[66]))
	if aM != 0 {
		goto R
	}
	aN = bn
S:
	aO = 0
	z = Fn3416(m, n, aN, 1, aO, aO)
	a = m.M
	if z != 0 {
		goto T
	}
	h = -1
k:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		A = h
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		A = h
		goto j
	}
	Fn2144(m, n)
	a = m.M
	A = h
	goto j
T:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		h = S
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		h = S
		goto k
	}
	Fn2144(m, z)
	a = m.M
	h = S
	goto k
R:
	aN = aM
	goto S
P:
	if 1073741823 < B {
		goto e
	}
	aY = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
Q:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	U = 0
	if aX == U {
		o = d
		p = U
		goto c
	}
	b = U
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(aZ <= 1073741823) {
		b = d
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		b = d
		goto a
	}
	o = C
	p = d
	goto c
}
func Fn5911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, s, S, A, aU, t, B, C, T, U, V, D, W, aV, X, E int32
	var F, aW, aX, aY, aZ, Y, a0, a1, Z, a2, h, u, a3, G, H, aa int32
	var I, a4, J, i, a5, ab, ac, a6, ad, a7, a8, ae, a9, af, ba, ag int32
	var bb, ah, k, v, bc, ai, bd, aj, be, bf, ak, bg, al, bh, am, an int32
	var bi, ao, bj, ap, bk, l, n, bl, d, aq, bm, bn, bo, bp, e, ar int32
	var as, at, K, bq, w, x, br, bs, au, f, av, aw, ax, ay, az, L int32
	var aA, bt, aB, bu, g, aC, aD, N, aE, aF, bv, bw, j, aG, bx, O int32
	var by, bz, bA, P, aH, aI, bB, o, Q, aJ, aK, y, bC, bD, z, aL int32
	var aM, aN, aO, aP, aQ, b int32
	var c, bE, bF, R, bG, bH, bI, p, bJ, q, r, aR, aS, bK, bL int64
	_, _ = a4, bb
	aT = m.G0
	s = aT - 16
	m.G0 = s
	S = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aU = *(*int32)(unsafe.Add(a, _consts[67]))
	t = *(*int32)(unsafe.Add(a, uint32(aU+S)))
	if A == t {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto n
	}
	C = A
o:
	if C != t {
		goto p
	}
	F = 1
f:
	if F != 0 {
		goto e
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, aX, 16920873)
	a = m.M
	b = aW
a:
	m.G0 = s + 16
	return b
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if aY != 0 {
		goto q
	}
	Y = 20198636
r:
	if Y == l0 {
		goto s
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a1, 16905920)
	a = m.M
	b = a0
	goto a
c:
	F = E
	goto f
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if V < 1 {
		E = U
		goto c
	}
	D = B + 16
	W = V
t:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if aV == t {
		goto u
	}
	X = W + -1
	if X == 0 {
		E = U
		goto c
	}
	D = D + 4
	W = X
	goto t
v:
	E = base.B2i32(t == 20217688)
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if T != 0 {
		C = T
		goto o
	}
	goto v
u:
	F = 1
	goto f
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Y = aZ
	goto r
s:
	Z = 0
	a2 = Fn5912(m, l1, s+8)
	a = m.M
	if a2 != 0 {
		b = Z
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(s)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bE = *(*int64)(unsafe.Add(a, uint32(u)))
	if bE <= c {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	l = a3
	n = 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	d = Fn531(m, l1, bl)
	a = m.M
	if d == 0 {
		b = Z
		goto a
	}
	if n != 0 {
		goto x
	}
	b = d
	goto a
h:
	bL = *(*int64)(unsafe.Add(a, uint32(u+i<<3+-8)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 12
	bj = *(*int32)(unsafe.Add(a, uint32(bi+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(am)))
	bk = *(*int32)(unsafe.Add(a, uint32(ap+ao)))
	l = ap
	n = base.B2i32(c-bL < base.I64_extend_i32_s(bj-bk))
	goto b
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	am = bh
	an = l0 + 44
	goto h
g:
	ac = l0 + 48
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+92))))
	if a6 != 0 {
		k = ac
		v = 0
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	ae = a7<<8 | a8
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = m.T0[a9].(func(*base.Module, int32, int32) int64)(m, ad, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	bH = m.T0[ba].(func(*base.Module, int32, int32) int64)(m, af, ae)
	a = m.M
	bI = int64(*(*int32)(unsafe.Add(a, uint32(l0+60))))
	p = bG - bI
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(l0+76))))
	q = bH - bJ
	if q <= p {
		goto A
	}
	ag = base.B2i32(p <= c) & base.B2i32(c < q)
B:
	r = int64(*(*int32)(unsafe.Add(a, uint32(l0+80))))
	bb = base.B2i32(0 < r)
	if 0 < r {
		goto C
	}
	aR = p
D:
	if 0 < r {
		goto E
	}
	aS = p - r
F:
	if ag != 0 {
		goto G
	}
	ah = 0
H:
	k = ac + ah
	v = base.B2i32(aR <= c) & base.B2i32(c < aS)
z:
	switch h {
	case 0:
		l = k
		n = v
		goto b
	case 1:
		goto I
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ai = bc + h<<2 + -8
J:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 12
	be = *(*int32)(unsafe.Add(a, uint32(bd+aj)))
	bf = *(*int32)(unsafe.Add(a, uint32(k+aj)))
	ak = be - bf
	if ak < 1 {
		l = k
		n = v
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bK = *(*int64)(unsafe.Add(a, uint32(bg+h<<3+-8)))
	if c < bK+base.I64_extend_i32_u(ak) {
		goto K
	}
	al = v
L:
	l = k
	n = al
	goto b
w:
	bF = *(*int64)(unsafe.Add(a, uint32(u+h<<3+-8)))
	if bF < c {
		goto g
	}
	G = h
	H = 0
M:
	aa = 1
	I = int32(uint32(G+H) >> (uint(aa) % 32))
	R = *(*int64)(unsafe.Add(a, uint32(u+I<<3)))
	a4 = base.B2i32(c < R)
	if c < R {
		goto N
	}
	J = I + aa
O:
	if c < R {
		goto P
	}
	i = G
Q:
	if uint32(J) < uint32(i) {
		G = i
		H = J
		goto M
	}
	if uint32(i) < 2 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ab = a5 + i<<2
	am = ab + -4
	an = ab + -8
	goto h
N:
	J = H
	goto O
P:
	i = I
	goto Q
A:
	ag = base.B2i32(p <= c) | base.B2i32(c < q)
	goto B
C:
	aR = q
	goto D
E:
	aS = q + r
	goto F
G:
	ah = 16
	goto H
I:
	ai = l0 + 44
	goto J
K:
	al = 1
	goto L
x:
	aq = 4
	bm = *(*int32)(unsafe.Add(a, uint32(d+aq)))
	bn = *(*int32)(unsafe.Add(a, _consts[67]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aq)))
	if bm == bo {
		bp = 1
		*(*uint8)(unsafe.Add(a, uint32(d+23))) = uint8(bp)
		b = d
		goto a
	}
	e = Fn2166(m, d, 16936858)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	at = 0
	if e == at {
		b = at
		goto a
	}
	K = 20309452
	bq = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	if x == bq {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = bs + -1
	Fn2197(m, x)
	a = m.M
	f = x
S:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	L = f + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = L
	aA = f + -4
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bt&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = av
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = av
	aB = aw + 3824
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	g = f
T:
	if g != 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	N = 0
	aE = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aE {
		b = N
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = aF
	if aF != 0 {
		b = N
		goto a
	}
	Fn2144(m, K)
	a = m.M
	b = N
	goto a
V:
	Fn2144(m, e)
	a = m.M
	b = z
	goto a
U:
	bv = 20252448
	bw = m.G0
	j = bw - 16
	m.G0 = j
	aG = Fn3052(m, 16945246)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	if aG != 0 {
		goto W
	}
	y = -1
d:
	m.G0 = j + 16
	if y != 0 {
		z = 0
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = Fn860(m, bC, e, K, g)
	a = m.M
	z = bD
X:
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = aM
	if aM != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		b = z
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		b = z
		goto a
	}
	goto V
R:
	au = Fn4220(m, 20190240)
	a = m.M
	if au != 0 {
		f = au
		goto S
	}
	Fn1777(m, 20193444)
	a = m.M
	g = 0
	goto T
W:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn3054(m, bx, j+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if by&32 != 0 {
		goto Y
	}
	if O == 20193232 {
		goto Z
	}
	bz = Fn2627(m, O, 20193232)
	a = m.M
	if bz == 0 {
		goto aa
	}
Z:
	bA = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, bA, 16792923)
	a = m.M
	o = -1
m:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		y = o
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	if aK != 0 {
		y = o
		goto d
	}
	Fn2144(m, Q)
	a = m.M
	y = o
	goto d
Y:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
ab:
	aI = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = aI + 1
ac:
	bB = Fn1792(m, g, P, bv)
	a = m.M
	o = bB
	goto m
aa:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto m
}
func Fn5955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, h, l, ab, b, i, c, H, ac, aV, w, aW, aX, aY, ad, aZ int32
	var a0, ae, a1, af, a2, ag, ah, a3, ai, a4, aj, ak, al, I, x, am int32
	var an, J, ao, j, a5, a6, y, ap, K, aq, ar, a7, a8, L, z, N int32
	var f, k, as, O, at, au, av, a9, aw, ba, ax, P, bb, ay, bc, az int32
	var bd, be, bf, A, Q, bg, bh, B, bi, aA, o, aB, aC, R, S, T int32
	var aD, U, bj, C, V, bk, bl, D, bm, aE, p, aF, d, e, aG, aH int32
	var W int32
	var aI, q, E, bn, bo, bp, n, aJ, g, r, F, aK, X, aL, aM, G float64
	var aN, s, t, aO, aP, Y, aQ, u, v, bq, br, aR, aS, Z, aa float64
	var aT int64
	aU = m.G0
	h = aU - 256
	m.G0 = h
	l = Fn571(m, l1)
	a = m.M
	if l != 0 {
		goto p
	}
	W = 0
g:
	m.G0 = h + 256
	return W
p:
	ab = Fn572(m, l)
	a = m.M
	if ab == 0 {
		goto q
	}
	aI = float64(0)
	b = ab
	i = 32
	c = h
	H = 0
	q = aI
	E = aI
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 20182860 {
		goto s
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b+8)))
	g = bn
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if H < 1 {
		j = 0
		G = g
		goto t
	}
	I = c
	x = 0
	am = H
	r = g
u:
	F = *(*float64)(unsafe.Add(a, uint32(I)))
	an = base.F64_lt(base.F64_abs(r), base.F64_abs(F))
	if an != 0 {
		goto v
	}
	aK = F
w:
	X = base.F64_add(r, F)
	if an != 0 {
		goto x
	}
	aL = r
y:
	aM = base.F64_sub(aK, base.F64_sub(X, aL))
	if base.F64_eq(aM, float64(0)) != 0 {
		J = x
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(c+x<<3))) = aM
	J = x + 1
z:
	ao = am + -1
	if ao != 0 {
		I = I + 8
		x = J
		am = ao
		r = X
		goto u
	}
	j = J
	G = X
t:
	if base.F64_ne(G, float64(0)) != 0 {
		goto A
	}
	N = i
	f = c
	k = j
	s = q
	t = E
i:
	as = Fn572(m, l)
	a = m.M
	if as == 0 {
		goto B
	}
	b = as
	i = N
	c = f
	H = k
	q = s
	E = t
	goto r
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	if e == h {
		W = d
		goto g
	}
	Fn2365(m, e)
	a = m.M
	W = d
	goto g
f:
	bj = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	if V == bj {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71]))) = bl + -1
	p = V
k:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = aa
	aF = p
D:
	d = aF
	e = U
	goto a
B:
	P = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if ay == P {
		az = P
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bc
E:
	if az == 0 {
		goto F
	}
	d = P
	e = f
	goto a
q:
	av = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if aw == av {
		ax = av
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = ba
G:
	if ax == 0 {
		goto H
	}
	d = 0
	e = h
	goto a
l:
	O = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		d = O
		e = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		d = O
		e = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = O
	e = c
	goto a
s:
	if ac != 20189268 {
		goto I
	}
	aV = m.G0
	w = aV - 16
	m.G0 = w
	if b != 0 {
		goto J
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	n = float64(-1)
b:
	m.G0 = w + 16
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto e
	}
	ae = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if af == ae {
		ag = ae
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a2
K:
	if ag != 0 {
		goto l
	}
L:
	g = float64(-1)
	goto e
I:
	aJ = Fn1341(m, b)
	a = m.M
	if base.F64_ne(aJ, float64(-1)) != 0 {
		g = aJ
		goto e
	}
	ah = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if ai == ah {
		aj = ah
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a4
M:
	if aj != 0 {
		goto l
	}
	goto L
J:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&1 == 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4116(m, aY, 16951298)
		a = m.M
		n = float64(-1)
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(ad)) {
		aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
		n = base.F64_convert_i32_s(aZ * (1 - ad&3))
		goto b
	}
	bo = Fn1695(m, b, w+8)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if !(aT < 1025) {
		a0 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, a0, 16802109)
		a = m.M
		n = float64(-1)
		goto b
	}
	bp = Fn12583(m, bo, base.I32_wrap_i64(aT))
	a = m.M
	n = bp
	goto b
v:
	aK = r
	goto w
x:
	aL = F
	goto y
A:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto N
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto O
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a6, 16890722)
	a = m.M
	d = a5
	e = c
	goto a
N:
	if i <= j {
		goto P
	}
	L = i
	z = c
m:
	*(*float64)(unsafe.Add(a, uint32(z+j<<3))) = G
	N = L
	f = z
	k = j + 1
	s = q
	t = E
	goto i
O:
	if base.F64_eq(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	aN = q
R:
	N = i
	f = c
	k = 0
	s = aN
	t = base.F64_add(E, g)
	goto i
Q:
	aN = base.F64_add(q, g)
	goto R
P:
	y = i << 1
	if 268435454 < uint32(y) {
		goto c
	}
	if y <= j {
		goto c
	}
	ap = i << 4
	if c != h {
		goto S
	}
	K = Fn2362(m, ap)
	a = m.M
	if K == 0 {
		goto c
	}
	aq = j << 3
	if aq == 0 {
		goto T
	}
	base.MemoryCopy(m, K, h, aq)
T:
	L = y
	z = K
	goto m
c:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a8, 16837392)
	a = m.M
	d = a7
	e = c
	goto a
S:
	ar = Fn2364(m, c, ap)
	a = m.M
	if ar != 0 {
		L = y
		z = ar
		goto m
	}
	goto c
H:
	U = h
	aa = float64(0)
	goto f
F:
	aO = float64(0)
	if base.F64_eq(t, aO) != 0 {
		goto U
	}
	if base.F64_eq(s, s) != 0 {
		goto V
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, be, 16890752)
	a = m.M
	d = bd
	e = f
	goto a
U:
	if k < 1 {
		Z = aO
		goto n
	}
	aC = k<<3 + f
	aP = *(*float64)(unsafe.Add(a, uint32(aC+-8)))
	if k == 1 {
		Z = aP
		goto n
	}
	R = 2 - k
	S = aC + -16
	Y = aP
W:
	T = S + -8
	aD = R + 1
	aQ = *(*float64)(unsafe.Add(a, uint32(S)))
	u = base.F64_add(Y, aQ)
	v = base.F64_sub(aQ, base.F64_sub(u, Y))
	if R == 0 {
		goto X
	}
	if base.F64_eq(v, float64(0)) != 0 {
		R = aD
		S = T
		Y = u
		goto W
	}
X:
	if aD == 1 {
		goto d
	}
	if base.F64_lt(v, float64(0)) == 0 {
		goto Y
	}
	bq = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(bq, float64(0)) != 0 {
		goto Z
	}
Y:
	if base.F64_gt(v, float64(0)) == 0 {
		goto d
	}
	br = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_gt(br, float64(0)) == 0 {
		goto d
	}
Z:
	aR = base.F64_add(v, v)
	aS = base.F64_add(u, aR)
	if base.F64_ne(aR, base.F64_sub(aS, u)) != 0 {
		goto d
	}
	Z = aS
n:
	U = f
	aa = Z
	goto f
V:
	bf = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	if Q == bf {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71]))) = bh + -1
	o = Q
o:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = t
	aB = o
ab:
	d = aB
	e = f
	goto a
aa:
	B = Fn2372(m, 16)
	a = m.M
	if B == 0 {
		bi = Fn4137(m)
		a = m.M
		aB = bi
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20182860
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < aA {
		o = B
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = aA + 1
	o = B
	goto o
d:
	U = f
	aa = u
	goto f
C:
	D = Fn2372(m, 16)
	a = m.M
	if D == 0 {
		bm = Fn4137(m)
		a = m.M
		aF = bm
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20182860
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < aE {
		p = D
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = aE + 1
	p = D
	goto k
}
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, l, bS, T, p, av, A, B, C, q, aw, bT, bU, d, bV, D int32
	var bW, E, bX, ax, F, bY, U, r, ay, az, aA, aB, V, aC, aD, aE int32
	var W, aF, aG, bZ, w, aH, b0, b1, b2, n, b3, b4, b5, aI, b6, X int32
	var aJ, G, aK, s, aL, b7, b8, e, b9, H, ca, I, cb, aM, J, cc int32
	var Y, t, aN, aO, aP, aQ, Z, aR, aS, aT, aa, aU, aV, cd, x, aW int32
	var ce, cf, cg, o, ch, ci, cj, aX, ck, ab, aY, cl, c, y, cm, K int32
	var cn, L, co, aZ, N, cp, ac, u, a0, a1, a2, a3, ad, a4, a5, a6 int32
	var ae, a7, a8, cq, z, a9, cr, cs, ba, af, ag, ct, O, P, cu, cv int32
	var bb, j, bc, bd, be, bf, bg, ah, bh, cw, bi, cx, ai, cy, cz, cA int32
	var cB, aj, ak, al, g, bj, cC, cD, cE, bk, k, bl, am, bm, bn, cF int32
	var cG, bo, bp, b, bq, cH, an, br, cI, bs, Q, ao, cJ, bt, bu, cK int32
	var h, v, bv, cL, cM, ap, bw, cN, cO, bx, cP, cQ, cR, cS, R, cT int32
	var by, cU, aq, bz, ar, bA, bB, bC, bD, cV, as, bE, bF, cW, cX, cY int32
	var cZ, at, au, c0, S, c1, bG, bH, bI, bJ, bK, c2, bL, c3, i, bM int32
	var bN, f int32
	var bO, bP, bQ int64
	_, _, _, _ = b6, ck, cD, cS
	bR = m.G0
	l = bR - 16
	m.G0 = l
	if l3 == 0 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	T = bS + l2
l:
	p = 0
	av = Fn4244(m, l1, l2, p, l3, 20453836, p, 3, p, p, l+4)
	a = m.M
	if av == p {
		f = p
		goto a
	}
	A = av
	B = T
y:
	C = 0
	if B == C {
		af = C
		ag = C
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	if q != 0 {
		goto z
	}
	G = 0
	aK = B
A:
	s = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if s == 0 {
		aY = 0
		goto m
	}
	aL = 0
	if s == 20198636 {
		ab = aL
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&16 == 0 {
		goto B
	}
	e = Fn3114(m, s, l)
	a = m.M
	if e == 0 {
		goto C
	}
	if e&3 == 0 {
		t = e
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b9 != 0 {
		goto D
	}
	aW = e - e
E:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW == ce {
		ab = e
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cf, 16867040)
	a = m.M
C:
	f = 0
a:
	m.G0 = l + 16
	return f
x:
	if l1 == 0 {
		T = l2
		goto l
	}
	if 4 <= uint32(l2) {
		T = l2
		goto l
	}
	A = l1
	B = l2
	goto y
k:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bj == 20198044 {
		goto o
	}
	cC = Fn2627(m, bj, 20198044)
	a = m.M
	if cC != 0 {
		goto o
	}
	cD = Fn4136(m)
	a = m.M
	bk = 0
F:
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 0
	am = *(*int32)(unsafe.Add(a, uint32(k+84)))
	bm = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if am&4 == bl {
		bp = bm
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+444)))
	cF = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	cG = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = cF + cG
	bp = bm + bo<<2 + (bo+3)&-4 + 4
G:
	b = Fn4221(m, bp, (int32(uint32(am)>>14)&1+base.B2i32(am&24 != bl))<<3)
	a = m.M
	if b == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
H:
	Fn2197(m, b)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if cH&4 == 0 {
		goto p
	}
	Fn1893(m, b, k)
	a = m.M
p:
	if b != 0 {
		goto I
	}
	i = 0
c:
	if al != 0 {
		f = i
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		f = i
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		f = i
		goto a
	}
	Fn2144(m, g)
	a = m.M
	f = i
	goto a
J:
	cy = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if cz&32 != 0 {
		aj = G
		ak = c
		al = ba
		g = y
		goto k
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, cB, 16782914)
	a = m.M
	f = cA
	goto a
j:
	ct = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	if P == ct {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17]))) = cv + -1
	Fn2197(m, P)
	a = m.M
	j = P
L:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+3836)))
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = j + -8
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah
	bh = j + -4
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg | cw&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bc
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bc
	bi = bd + 3824
	cx = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	ai = j
M:
	if ai == 0 {
		f = C
		goto a
	}
	aj = af
	ak = ag
	al = 0
	g = ai
	goto k
z:
	aw = 0
	if q == 20198636 {
		X = aw
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&16 == 0 {
		goto N
	}
	d = Fn3114(m, q, l)
	a = m.M
	if d == 0 {
		goto O
	}
	if d&3 == 0 {
		r = d
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bV != 0 {
		goto P
	}
	aH = d - d
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH == b0 {
		X = d
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b1, 16867040)
	a = m.M
O:
	f = 0
	goto a
q:
	aJ = B + -1
	if aJ == 0 {
		af = X
		ag = aw
		goto j
	}
	G = X
	aK = aJ
	goto A
N:
	b2 = m.G0
	n = b2 - 16
	m.G0 = n
	b3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if q != 20198636 {
		goto R
	}
	aI = 16920033
S:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(n))) = 16914901
	b6 = Fn4103(m, b3, 16847981, n)
	a = m.M
	m.G0 = n + 16
	f = 0
	goto a
e:
	aH = w - d
	goto Q
d:
	ay = r + -5
	az = r + -4
T:
	aA = 4
	aB = ay + aA
	V = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = V
		goto T
	}
	aE = aB
	W = V
U:
	aF = 1
	aG = aE + aF
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bZ != 0 {
		aE = aG
		W = W + aF
		goto U
	}
	w = aG
	goto e
P:
	D = d + 1
	if D&3 == 0 {
		r = D
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bW == 0 {
		w = D
		goto e
	}
	E = d + 2
	if E&3 == 0 {
		r = E
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bX == 0 {
		w = E
		goto e
	}
	ax = 3
	F = d + ax
	if F&ax == 0 {
		r = F
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bY == 0 {
		w = F
		goto e
	}
	U = d + 4
	if U&3 != 0 {
		w = U
		goto e
	}
	r = U
	goto d
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	aI = b5
	goto S
r:
	if c == 0 {
		goto s
	}
	if c&3 == 0 {
		u = c
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cm != 0 {
		goto V
	}
	a9 = c - c
W:
	if uint32(a9) < 2 {
		goto s
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cs, 16919836)
	a = m.M
	f = cr
	goto a
m:
	cl = *(*int32)(unsafe.Add(a, uint32(A+8)))
	c = aY
	y = cl
	goto r
n:
	if uint32(aK) < 2 {
		c = ab
		y = aL
		goto r
	}
	aY = ab
	goto m
B:
	cg = m.G0
	o = cg - 16
	m.G0 = o
	ch = *(*int32)(unsafe.Add(a, _consts[19]))
	if s != 20198636 {
		goto X
	}
	aX = 16920033
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 17047514
	*(*int32)(unsafe.Add(a, uint32(o))) = 16914901
	ck = Fn4103(m, ch, 16847981, o)
	a = m.M
	m.G0 = o + 16
	f = 0
	goto a
g:
	aW = x - e
	goto E
b:
	aN = t + -5
	aO = t + -4
Z:
	aP = 4
	aQ = aN + aP
	Z = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = Z
		goto Z
	}
	aT = aQ
	aa = Z
aa:
	aU = 1
	aV = aT + aU
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cd != 0 {
		aT = aV
		aa = aa + aU
		goto aa
	}
	x = aV
	goto g
D:
	H = e + 1
	if H&3 == 0 {
		t = H
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ca == 0 {
		x = H
		goto g
	}
	I = e + 2
	if I&3 == 0 {
		t = I
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cb == 0 {
		x = I
		goto g
	}
	aM = 3
	J = e + aM
	if J&aM == 0 {
		t = J
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cc == 0 {
		x = J
		goto g
	}
	Y = e + 4
	if Y&3 != 0 {
		x = Y
		goto g
	}
	t = Y
	goto b
X:
	ci = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	aX = cj
	goto Y
s:
	ba = 1
	if y != 20198636 {
		goto ab
	}
	aj = G
	ak = c
	al = ba
	g = 0
	goto k
h:
	a9 = z - c
	goto W
f:
	a0 = u + -5
	a1 = u + -4
ac:
	a2 = 4
	a3 = a0 + a2
	ad = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = ad
		goto ac
	}
	a6 = a3
	ae = ad
ad:
	a7 = 1
	a8 = a6 + a7
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cq != 0 {
		a6 = a8
		ae = ae + a7
		goto ad
	}
	z = a8
	goto h
V:
	K = c + 1
	if K&3 == 0 {
		u = K
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cn == 0 {
		z = K
		goto h
	}
	L = c + 2
	if L&3 == 0 {
		u = L
		goto f
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if co == 0 {
		z = L
		goto h
	}
	aZ = 3
	N = c + aZ
	if N&aZ == 0 {
		u = N
		goto f
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cp == 0 {
		z = N
		goto h
	}
	ac = c + 4
	if ac&3 != 0 {
		z = ac
		goto h
	}
	u = ac
	goto f
ab:
	if y != 0 {
		goto J
	}
	af = G
	ag = c
	goto j
K:
	bb = Fn4220(m, 20190240)
	a = m.M
	if bb != 0 {
		j = bb
		goto L
	}
	Fn1777(m, 20193444)
	a = m.M
	ai = 0
	goto M
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = an
	*(*int32)(unsafe.Add(a, uint32(b+40))) = an
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 35184372088832
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = bO
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bO
	if g == an {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
t:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	bs = 0
	Q = Fn8240(m, aj, 20453880, ak, bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	ao = b + 8
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	if Q != 0 {
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, cJ, 16952878)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if bt <= 1073741823 {
		goto af
	}
	i = 0
	goto c
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bk = cE
	goto F
ae:
	cK = m.G0
	h = cK - 32
	m.G0 = h
	if Q == 0 {
		goto i
	}
	v = Q
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if bv != 0 {
		v = bv
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v+520)))
	if (cL+-1)&-3 == 0 {
		goto i
	}
	bP = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(v+536))) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[75]))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(v+552))) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(v+544))) = bQ
	ap = Fn12453(m, 16988212)
	a = m.M
	if ap == 0 {
		goto i
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bw
	cN = Fn12668(m, ap, h+28, 10)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[76]))
	if cO != 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bx == ap {
		goto u
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cP == 0 {
		goto ah
	}
u:
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = cQ
i:
	m.G0 = h + 32
	R = *(*int32)(unsafe.Add(a, uint32(ao)))
	if R == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	by = R + 4
	cU = *(*int32)(unsafe.Add(a, uint32(by)))
	if cT != cU {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = b
v:
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = 0
	if aq == bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aq+264))) = bz
	*(*int32)(unsafe.Add(a, uint32(aq+144))) = 2862
ai:
	ar = 20453904
	bA = -1
	bB = -4
aj:
	bC = bA + 1
	bD = bB + 4
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cV != 0 {
		ar = ar + 32
		bA = bC
		bB = bD
		goto aj
	}
	if uint32(bC) < 536870912 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF != 0 {
		goto w
	}
	Fn2144(m, b)
	a = m.M
w:
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = Fn1132(m, cW)
	a = m.M
	i = cX
	goto c
af:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu != 0 {
		i = 0
		goto c
	}
	Fn2144(m, b)
	a = m.M
	i = 0
	goto c
ah:
	if cN == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h+16))) = bQ
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(h))) = 17038312
	cR = *(*int32)(unsafe.Add(a, _consts[22]))
	cS = Fn12634(m, cR, 17058339, h)
	a = m.M
	goto i
am:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[77]))
	if cZ == cY {
		goto an
	}
	at = as
	au = 20453936
ao:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c0 != 0 {
		at = at + 4
		au = au + 32
		goto ao
	}
an:
	S = b + -8
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c1 == 0 {
		goto ap
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	as = Fn2362(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = as
	if as != 0 {
		goto am
	}
	goto al
aq:
	i = b
	goto c
ap:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = S
	bK = b + -4
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | c2&3
	bL = bG + 3824
	c3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = S
	goto aq
}
func Fn6256(m *base.Module, l0 int32) int32 {
	a := m.M
	var aT, i, S, aU, aV, aW, j, T, U, aX, aY, C, V, aZ, a0, a1 int32
	var W, N, O, X, a2, Y, n, P, Z, D, r, h, aa, ab, ac, ad int32
	var E, o, a3, a4, a5, a6, ae, af, ag, ah, ai, aj, F, a7, G, ak int32
	var a8, a9, al, ba, bb, am, bc, bd, be, bf, s, an, ao, bg, H, ap int32
	var bh, bi, aq, bj, bk, ar, bl, bm, bn, bo, t, as, bp, I, at, bq int32
	var br, au, bs, bt, av, bu, bv, bw, bx, u, v, by, aw, ax, ay, bz int32
	var az, Q, bA, f, J, bB, bC, bD, k, bE, aA, aB, w, bF, aC, aD int32
	var bG, g, d, bH, bI, bJ, bK, bL, bM, bN, aE, bO, bP, bQ, bR, e int32
	var bS, K, q, aF, bT, L, x, bU, aG, aH, bV, R, aI, aJ, bW, y int32
	var aK, z, bX, aL, aM, A, bY, aN, aO, B, bZ, aP, aQ, b, b0, b1 int32
	var b2, b3, p, l, b4, aR, aS, c int32
	var b5, b6 int64
	_, _, _, _, _ = aV, be, bn, bw, b1
	aT = m.G0
	i = aT - 32
	m.G0 = i
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 20198044 {
		goto p
	}
	aU = Fn2627(m, S, 20198044)
	a = m.M
	if aU != 0 {
		goto p
	}
	aV = Fn4136(m)
	a = m.M
	j = 0
z:
	T = 16956163
	U = Fn12685(m, T)
	a = m.M
	if -1 < U {
		goto A
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aY, 16900328)
	a = m.M
	N = aX
B:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = N
	if N != 0 {
		goto C
	}
	c = -1
a:
	m.G0 = i + 32
	return c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = aW
	goto z
A:
	C = 0
	V = Fn3050(m, T, U, 1, C, C)
	a = m.M
	if V == C {
		W = C
		goto D
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn3053(m, a0, V, aZ)
	a = m.M
	W = a1
D:
	N = W
	goto B
C:
	O = 0
	X = Fn2642(m, O, 20455964, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		c = -1
		goto a
	}
	a2 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[77]))
	if Y == a2 {
		goto q
	}
	n = 20453904
	P = Y
E:
	*(*int32)(unsafe.Add(a, uint32(n+28))) = n
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 2866
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 2867
	Z = n + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = P
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 0
	h = Fn2625(m, 20159484, r)
	a = m.M
	if h == r {
		E = r
		goto c
	}
	Fn2201(m, h)
	a = m.M
	if D == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = D
	ab = Fn3211(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ab
	if ab != 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		E = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		E = r
		goto c
	}
	Fn2144(m, h)
	a = m.M
	o = 0
G:
	if o != 0 {
		goto H
	}
	c = -1
	goto a
q:
	aj = 0
	F = Fn4149(m, 16863119, aj, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	if F != 0 {
		goto I
	}
	c = -1
	goto a
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+132)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	a6 = Fn1839(m, a4, a5, o, 0, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto s
	}
	Fn2144(m, o)
	a = m.M
s:
	ag = -1
	if a6 <= ag {
		c = ag
		goto a
	}
	ah = n + 32
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 0 {
		n = ah
		P = ai
		goto E
	}
	goto q
c:
	o = E
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 0
	E = h
	goto c
I:
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ak == 20198044 {
		goto t
	}
	a8 = Fn2627(m, ak, 20198044)
	a = m.M
	if a8 != 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, a9, 16923486)
	a = m.M
	s = -1
d:
	m.G0 = G + 16
	if !(0 <= s) {
		c = -1
		goto a
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(j+an)))
	bg = m.G0
	H = bg - 16
	m.G0 = H
	ap = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	if ap == 20198044 {
		goto u
	}
	bh = Fn2627(m, ap, 20198044)
	a = m.M
	if bh != 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, bi, 16923486)
	a = m.M
	t = -1
e:
	m.G0 = H + 16
	if 0 <= t {
		goto J
	}
	c = -1
	goto a
t:
	if F != 0 {
		goto K
	}
	al = -1
	ba = Fn4117(m)
	a = m.M
	if ba != 0 {
		s = al
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bb, 16986391)
	a = m.M
	s = al
	goto d
K:
	am = Fn2105(m, l0)
	a = m.M
	if am == 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[4]))
		bd = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(G))) = bd
		be = Fn4103(m, bc, 16964383, G)
		a = m.M
		s = -1
		goto d
	}
	bf = Fn1870(m, am, 16862873, F)
	a = m.M
	s = bf
	goto d
J:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = m.G0
	I = bp - 16
	m.G0 = I
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if at == 20198044 {
		goto v
	}
	bq = Fn2627(m, at, 20198044)
	a = m.M
	if bq != 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, br, 16923486)
	a = m.M
	u = -1
f:
	m.G0 = I + 16
	if 0 <= u {
		goto L
	}
	c = -1
	goto a
u:
	if ao != 0 {
		goto M
	}
	aq = -1
	bj = Fn4117(m)
	a = m.M
	if bj != 0 {
		t = aq
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bk, 16986391)
	a = m.M
	t = aq
	goto e
M:
	ar = Fn2105(m, l0)
	a = m.M
	if ar == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[4]))
		bm = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(H))) = bm
		bn = Fn4103(m, bl, 16964383, H)
		a = m.M
		t = -1
		goto e
	}
	bo = Fn1870(m, ar, 16863137, ao)
	a = m.M
	t = bo
	goto e
L:
	v = Fn3052(m, 17002887)
	a = m.M
	by = Fn4654(m, l0, 16985408, v)
	a = m.M
	if v == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	if 0 <= by {
		goto N
	}
	c = -1
	goto a
v:
	if as != 0 {
		goto O
	}
	au = -1
	bs = Fn4117(m)
	a = m.M
	if bs != 0 {
		u = au
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bt, 16986391)
	a = m.M
	u = au
	goto f
O:
	av = Fn2105(m, l0)
	a = m.M
	if av == 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[4]))
		bv = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(I))) = bv
		bw = Fn4103(m, bu, 16964383, I)
		a = m.M
		u = -1
		goto f
	}
	bx = Fn1870(m, av, 16918129, as)
	a = m.M
	u = bx
	goto f
N:
	ay = i + 20
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 38654705666
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b5
	az = 17030193
	Q = 0
	bA = m.G0
	f = bA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	J = Fn4648(m, az, Q)
	a = m.M
	if J < Q {
		k = Q
		goto i
	}
	if J != 0 {
		goto P
	}
	k = 20198636
i:
	m.G0 = f + 16
	bE = Fn4654(m, l0, 16876365, k)
	a = m.M
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if !(0 <= bE) {
		c = -1
		goto a
	}
	w = Fn3052(m, 16999574)
	a = m.M
	bF = Fn4654(m, l0, 16904664, w)
	a = m.M
	if w == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto k
	}
	Fn2144(m, w)
	a = m.M
k:
	if 0 <= bF {
		goto Q
	}
	c = -1
	goto a
P:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bB
	if J == 1 {
		bC = Fn4649(m, f+8, f+4)
		a = m.M
		k = bC
		goto i
	}
	bD = Fn4650(m, f+8, f+4, 0, J)
	a = m.M
	k = bD
	goto i
Q:
	bG = Fn6259(m, l0)
	a = m.M
	if !(0 <= bG) {
		c = -1
		goto a
	}
	g = -1
	d = Fn6263(m, l0, 16893973)
	a = m.M
	if d == 0 {
		e = g
		goto b
	}
	bH = Fn4658(m, d, 16966913, 17009703)
	a = m.M
	if bH < 0 {
		e = g
		goto b
	}
	bI = Fn4657(m, d, 16968460, 1)
	a = m.M
	if bI < 0 {
		e = g
		goto b
	}
	bJ = Fn4657(m, d, 16968663, 2)
	a = m.M
	if bJ < 0 {
		e = g
		goto b
	}
	bK = Fn4657(m, d, 16992156, 3)
	a = m.M
	if bK < 0 {
		e = g
		goto b
	}
	bL = Fn4657(m, d, 16990830, 4)
	a = m.M
	if bL < 0 {
		e = g
		goto b
	}
	bM = Fn4657(m, d, 16991582, 5)
	a = m.M
	if bM < 0 {
		e = g
		goto b
	}
	bN = Fn4657(m, d, 16983976, 6)
	a = m.M
	if bN < 0 {
		e = g
		goto b
	}
	aE = 0
	bO = Fn4657(m, d, 16990578, aE)
	a = m.M
	if bO < aE {
		e = g
		goto b
	}
	bP = Fn4657(m, d, 16971516, 1)
	a = m.M
	if bP < 0 {
		e = g
		goto b
	}
	bQ = Fn4657(m, d, 16984495, 2)
	a = m.M
	if bQ < 0 {
		e = g
		goto b
	}
	bR = Fn4657(m, d, 16977315, 3)
	a = m.M
	e = bR >> 31
b:
	if !(0 <= e) {
		c = -1
		goto a
	}
	bS = m.G0
	K = bS - 16
	m.G0 = K
	q = Fn1558(m, 0)
	a = m.M
	if q != 0 {
		goto R
	}
	y = -1
g:
	m.G0 = K + 16
	if !(0 <= y) {
		c = -1
		goto a
	}
	aK = 0
	z = Fn1648(m, aK)
	a = m.M
	bX = Fn4654(m, l0, 16979396, z)
	a = m.M
	if z == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
l:
	if 0 <= bX {
		goto S
	}
	c = -1
	goto a
R:
	aF = Fn8318(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bT == 0 {
		goto T
	}
	L = aF + 8
U:
	b6 = *(*int64)(unsafe.Add(a, uint32(L+-4)))
	*(*int64)(unsafe.Add(a, uint32(K))) = b6
	x = Fn4647(m, 16897745, K)
	a = m.M
	if x == 0 {
		goto w
	}
	bU = Fn1567(m, q, x)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto x
	}
	Fn2144(m, x)
	a = m.M
x:
	if bU < 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bV != 0 {
		L = L + 12
		goto U
	}
T:
	bW = Fn4655(m, l0, 16842927, q)
	a = m.M
	y = bW
	goto g
w:
	R = -1
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		y = R
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		y = R
		goto g
	}
	Fn2144(m, q)
	a = m.M
	y = R
	goto g
S:
	A = Fn1648(m, 1)
	a = m.M
	bY = Fn4654(m, l0, 16990642, A)
	a = m.M
	if A == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, A)
	a = m.M
m:
	if !(0 <= bY) {
		c = -1
		goto a
	}
	B = Fn1648(m, 2)
	a = m.M
	bZ = Fn4654(m, l0, 16977280, B)
	a = m.M
	if B == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
n:
	if !(0 <= bZ) {
		c = -1
		goto a
	}
	b = Fn2362(m, 120)
	a = m.M
	if b == 0 {
		b0 = *(*int32)(unsafe.Add(a, _consts[0]))
		b1 = Fn1132(m, b0)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17002212
	*(*int32)(unsafe.Add(a, uint32(b+116))) = 2868
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 2869
	*(*int32)(unsafe.Add(a, uint32(b+88))) = 2862
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 2870
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2871
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 2872
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 2873
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 2874
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 2875
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 2876
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 2877
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 2878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2879
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2880
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2881
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 2882
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 2883
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 2884
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 2885
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 2886
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 9
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934712
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 2887
	*(*int32)(unsafe.Add(a, uint32(b+108))) = 2888
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 2889
	*(*int32)(unsafe.Add(a, uint32(b+100))) = 2890
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 2891
	if b != 0 {
		goto V
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b3, 16865333)
	a = m.M
	l = b2
y:
	if l == 0 {
		Fn2365(m, b)
		a = m.M
		c = -1
		goto a
	}
	b4 = Fn4654(m, l0, 16987642, l)
	a = m.M
	if l == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto o
	}
	Fn2144(m, l)
	a = m.M
o:
	c = b4 >> 31
	goto a
V:
	p = Fn4220(m, 20155396)
	a = m.M
	if p == 0 {
		l = 0
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+20))) = 2892
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 16987634
	*(*int32)(unsafe.Add(a, uint32(p+8))) = b
	l = p
	goto y
}
func Fn7067(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, h, B, av, aw, C, ax, ay, az, D, aA, aB, aC, aD, aE, aF int32
	var aG, aH, E, aI, F, G, f, aJ, aK, v, H, aL, e, I, c, J int32
	var aM, K, aN, aO, L, aP, aQ, N, O, aR, aS, P, aT, aU, Q, R int32
	var b, S, T, U, p, V, W, aV, X, w, aW, Y, i, aX, aY, j int32
	var aZ, a0, a1, Z, q, a2, a3, a4, a5, a6, a7, r, aa, ab, ac, ad int32
	var k, x, ae, af, ag, ah, ai, y, l, a8, a9, ba, aj, bb, g, n int32
	var o, ak, al, z, am, an, s, ao, ap, aq, ar, as, A, at, t, u int32
	var d int32
	_, _, _ = aQ, aU, a9
	au = m.G0
	h = au - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != -1 {
		d = B
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if av == 0 {
		goto k
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	C = 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	D = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aG != 0 {
		goto l
	}
	E = 20198636
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = Fn6954(m, aw<<(uint(C)%32)|ax, aF, aE, aD, aC, aB, ay<<(uint(C)%32)|az<<(uint(D)%32)|aA, E, 0, aI)
	a = m.M
	if F != 0 {
		f = F
		goto d
	}
	d = -1
a:
	m.G0 = h + 16
	return d
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if aJ != 0 {
		goto n
	}
	v = 20198636
o:
	H = 16796775
	aL = m.G0
	e = aL - 48
	m.G0 = e
	I = 20198636
	if v == I {
		b = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	c = Fn869(m, v, H, 16985065, e+32)
	a = m.M
	if c != 20198636 {
		goto p
	}
	b = c
b:
	m.G0 = e + 48
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	if b != 0 {
		goto q
	}
	d = -1
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		f = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
	f = l0
	goto d
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	E = aH
	goto m
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f+24)))
	v = aK
	goto o
p:
	if c == 0 {
		b = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if J == 20474960 {
		goto r
	}
	aM = Fn2627(m, J, 20474960)
	a = m.M
	if aM == 0 {
		goto s
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K != -1 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aN == 0 {
		goto u
	}
	b = c
	goto b
g:
	Fn2144(m, c)
	a = m.M
	b = 0
	goto b
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	P = 0
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = Fn4103(m, aT, 17044639, e+16)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		b = P
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = P
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = Fn4103(m, aP, 16980265, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		b = L
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		goto g
	}
	b = L
	goto b
t:
	if uint32(K+-1) <= 4294967293 {
		goto h
	}
	b = c
	goto b
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aO < 1 {
		goto h
	}
	b = c
	goto b
q:
	U = l0 + 13
	if b != 20198636 {
		goto v
	}
	p = Fn4703(m, U, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = W
	if W != 0 {
		d = p
		goto a
	}
	t = p
	u = 20198636
e:
	Fn2144(m, u)
	a = m.M
	d = t
	goto a
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	w = aV<<8 | X
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	i = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[79])))
	if uint32(Y) < 3 {
		j = i
		goto c
	}
	if X&3 != 0 {
		j = i
		goto c
	}
	aX = base.I32_rem_u_s(w, int32(100))
	if aX == 0 {
		goto w
	}
	j = i + 1
c:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	Z = aZ*60 + a0*3600 + a1
	q = w + -1
	a2 = base.I32_div_s(q, int32(4))
	a3 = base.I32_div_s(q, int32(-100))
	a4 = base.I32_div_s(q, int32(400))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	r = a5<<8 | a6<<16 | a7
	if uint32(r) < 1000000 {
		k = Z
		x = r
		goto x
	}
	aa = 1000000
	ab = base.I32_div_u_s(r, aa)
	ac = ab*-1000000 + r
	ad = ac >> 31
	k = ab + Z + ad
	x = ad&aa + ac
x:
	ae = a2 + aW + q*365 + a3 + a4 + j
	if uint32(k) < 86400 {
		y = k
		l = ae
		goto y
	}
	af = 86400
	ag = base.I32_div_u_s(k, af)
	ah = ag*-86400 + k
	ai = ah >> 31
	y = ai&af + ah
	l = ag + ae + ai
y:
	if uint32(l+999999999) < 1999999999 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 999999999
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = Fn4103(m, a8, 16958502, h)
	a = m.M
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as <= 1073741823 {
		goto B
	}
	d = -1
	goto a
w:
	aY = base.I32_rem_u_s(w, int32(400))
	if aY != 0 {
		j = i
		goto c
	}
	j = i + 1
	goto c
z:
	if l|x|y != 0 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, _consts[80]))
	if ba == 20474960 {
		n = 20475268
		goto D
	}
C:
	aj = 0
	bb = *(*int32)(unsafe.Add(a, _consts[81]))
	g = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 20474960, aj)
	a = m.M
	if g == aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = x
	*(*int32)(unsafe.Add(a, uint32(g+16))) = y
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l
	*(*int32)(unsafe.Add(a, uint32(g+8))) = -1
	n = g
D:
	o = Fn6964(m, n, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	if o != 0 {
		goto E
	}
	z = -1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		d = z
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an == 0 {
		t = z
		u = b
		goto e
	}
	d = z
	goto a
E:
	s = Fn2165(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = s
		goto a
	}
	t = s
	u = b
	goto e
B:
	A = -1
	at = as + A
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		d = A
		goto a
	}
	t = A
	u = b
	goto e
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, d, X, H, a7, I, a8, t, Y, Z, a9, ba, bb, aa, bc, bd int32
	var be, bf, bg, u, bh, n, ab, bi, v, e, ac, w, ad, ae, af, ag int32
	var ah, bj, c, ai, bk, aj, g, J, bl, K, bm, bn, o, ak, bo, al int32
	var am, L, an, bp, bq, br, bs, ao, ap, aq, p, ar, x, bt, as, bu int32
	var N, O, at, y, z, bv, au, i, av, aw, A, ax, ay, bw, bx, q int32
	var B, az, by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, C, aA, aB int32
	var b, P, bI, Q, bJ, bK, r, aC, bL, aD, aE, R, aF, bM, bN, bO int32
	var bP, aG, aH, aI, aJ, aK, aL, aM, aN, bQ, aO, aP, aQ, bR, aR, aS int32
	var bS, bT, bU, D, h, bV, bW, bX, bY, bZ, l, aT, b0, aU, s, S int32
	var j, E, aV, aW, aX, aY, T, F, aZ, a0, a1, a2, U, G, a3, a4 int32
	var a5, V, W, f int32
	_, _, _, _ = bg, bs, bG, bP
	a6 = m.G0
	d = a6 - 48
	m.G0 = d
	X = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	if uint32(l2) < 2 {
		goto y
	}
	H = 0
	a7 = Fn4245(m, 16920495, l2, H, 1)
	a = m.M
	if a7 == H {
		f = H
		goto a
	}
y:
	if l2 < 1 {
		n = X
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = m.G0
	t = a8 - 16
	m.G0 = t
	if I == 20198636 {
		u = 1
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if Z == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z+132)))
	if a9 == 0 {
		goto q
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn505(m, I, bb)
	a = m.M
	if aa != -1 {
		goto z
	}
	bc = Fn4117(m)
	a = m.M
	if bc != 0 {
		u = ba
		goto h
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aa
	u = 1
h:
	m.G0 = t + 16
	if u != 0 {
		goto A
	}
	f = 0
a:
	m.G0 = d + 48
	return f
p:
	ab = 0
	bi = Fn2158(m, l0, 20296508, d+44)
	a = m.M
	if bi < ab {
		f = ab
		goto a
	}
	v = 0
	e = Fn2147(m, 20152128)
	a = m.M
	if e != 0 {
		goto B
	}
	c = 0
g:
	if c == 0 {
		goto C
	}
	ai = c + 20
i:
	if n < 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n <= bk {
		goto c
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aj != 0 {
		goto E
	}
	A = 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	ax = 16
	ay = d + ax
	bw = 0
	bx = m.G0
	q = bx - ax
	m.G0 = q
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == bw {
		goto F
	}
	k = Fn2167(m, l0, 20297392)
	a = m.M
	if k != 0 {
		goto G
	}
	b = 0
d:
	m.G0 = q + 16
	if b != 0 {
		goto H
	}
	P = 0
	bI = m.G0
	Q = bI - 16
	m.G0 = Q
	bJ = *(*int32)(unsafe.Add(a, _consts[82]))
	bK = Fn4122(m, bJ)
	a = m.M
	if bK == P {
		R = P
		goto r
	}
	r = Fn4125(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aC == 0 {
		goto s
	}
	bL = Fn1653(m, aC, Q+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if bL != 27 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	Fn2144(m, r)
	a = m.M
t:
	R = 1
r:
	m.G0 = Q + 16
	if R != 0 {
		goto i
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if F == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto k
	}
	Fn2144(m, F)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		f = 0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	U = 0
	if a2 == U {
		V = U
		W = c
		goto l
	}
	f = U
	goto a
A:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = bh
	goto p
q:
	bd = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[19]))
	bg = Fn4103(m, bf, 17044222, t)
	a = m.M
	u = be
	goto h
l:
	Fn2144(m, W)
	a = m.M
	f = V
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if G == 0 {
		f = v
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		f = v
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	a5 = 0
	if a4 != 0 {
		f = a5
		goto a
	}
	V = a5
	W = G
	goto l
B:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ac
	w = Fn740(m, ac, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	if w != 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad <= 1073741823 {
		goto J
	}
	c = 0
	goto g
I:
	af = 16
	ag = w + af
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ag
	*(*int32)(unsafe.Add(a, uint32(e+af))) = ag
	ah = 8
	bj = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = v
	c = e
	goto g
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		c = 0
		goto g
	}
	Fn2144(m, e)
	a = m.M
	c = 0
	goto g
m:
	Fn2144(m, T)
	a = m.M
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if -1 < h {
		goto K
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bW, 16907759)
	a = m.M
	j = bV
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if E == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto n
	}
	Fn2144(m, E)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		f = j
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		f = j
		goto a
	}
	V = j
	W = c
	goto l
E:
	g = Fn862(m, aj, 20252448)
	a = m.M
	if g != 0 {
		goto L
	}
	J = 0
	bl = m.G0
	K = bl - 16
	m.G0 = K
	bm = *(*int32)(unsafe.Add(a, _consts[82]))
	bn = Fn4122(m, bm)
	a = m.M
	if bn == J {
		L = J
		goto u
	}
	o = Fn4125(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if ak == 0 {
		goto v
	}
	bo = Fn1653(m, ak, K+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if bo != 27 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto w
	}
	Fn2144(m, o)
	a = m.M
w:
	L = 1
u:
	m.G0 = K + 16
	if L != 0 {
		goto i
	}
	goto b
L:
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if bp&8 != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[82]))
	bs = Fn4103(m, br, 17043459, d+32)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto b
	}
	T = g
	goto m
v:
	Fn4105(m, o)
	a = m.M
	L = J
	goto u
M:
	aq = 1
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if p < aq {
		i = aq
		goto f
	}
	ar = g + 16
	if -1 < n {
		goto N
	}
	x = 0
O:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+x))))
	if bt != 10 {
		goto P
	}
	i = x + 1
f:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		A = i
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		A = i
		goto j
	}
	Fn2144(m, g)
	a = m.M
	A = i
	goto j
N:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = n - bu
	if p < N {
		goto Q
	}
	O = N
R:
	at = 0
	if at < O {
		goto S
	}
	y = at
T:
	if N < 1 {
		i = y
		goto f
	}
	z = 0
U:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+z))))
	if bv == 10 {
		goto V
	}
	au = z + 1
	if y == au {
		i = y
		goto f
	}
	z = au
	goto U
W:
	i = p
	goto f
P:
	as = x + 1
	if p != as {
		x = as
		goto O
	}
	goto W
Q:
	O = p
	goto R
S:
	y = O
	goto T
V:
	i = z + 1
	goto f
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if bM&8 != 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[82]))
	bP = Fn4103(m, bO, 17043588, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto b
	}
	T = b
	goto m
F:
	az = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if az == 0 {
		goto Y
	}
	by = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if by != 0 {
		b = 0
		goto d
	}
Y:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, B, bA, 16920368)
	a = m.M
	b = bz
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	bB = Fn2184(m, k)
	a = m.M
	if bB != 0 {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
	bG = Fn4108(m, B, bF, 16927714, q)
	a = m.M
	C = bE
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		b = C
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		b = C
		goto d
	}
	Fn2144(m, k)
	a = m.M
	b = C
	goto d
Z:
	bH = Fn868(m, B, k, 16890720, ay)
	a = m.M
	C = bH
	goto aa
s:
	Fn4105(m, r)
	a = m.M
	R = P
	goto r
X:
	aI = b + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
ab:
	aM = c + 8
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bQ = Fn644(m, c, aN+aJ)
	a = m.M
	if -1 < bQ {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto b
	}
	T = b
	goto m
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aQ == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	base.MemoryCopy(m, bR+aN, b+16, aQ)
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto x
	}
	Fn2144(m, b)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bT+-1))))
	if bU != 10 {
		goto i
	}
	goto c
K:
	if D == 0 {
		goto ae
	}
	if h == 1 {
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		j = bX*24 + 20268852
		goto e
	}
ae:
	if h == 0 {
		j = 20268832
		goto e
	}
	if !(uint32(h) < 2147483631) {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, bZ, 16928966)
		a = m.M
		j = bY
		goto e
	}
	l = Fn2372(m, h+17)
	a = m.M
	if l == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20154224
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = aT + 1
ag:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = h
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h+16))) = uint8(b0)
	s = l
ah:
	if D == 0 {
		S = s
		goto o
	}
	if h == 0 {
		S = s
		goto o
	}
	base.MemoryCopy(m, s+16, D, h)
	j = s
	goto e
o:
	j = S
	goto e
af:
	aU = Fn4137(m)
	a = m.M
	if aU != 0 {
		s = aU
		goto ah
	}
	S = 0
	goto o
}
func Fn8083(m *base.Module, l0 int32) {
	a := m.M
	var e, a1, D, a2, u, v, a3, E, F, a4, a5, n, a6, a7, i, a8 int32
	var G, b, H, I, J, o, K, L, N, O, P, Q, f, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, a9, ai int32
	var aj, ak, al, p, am, an, ao, ap, aq, ar, g, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, q, c, r int32
	var d, aK, ba, w, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aL, j int32
	var x, aM, bl, aN, aO, aP, aQ, bm, aR, aS, k, y, aT, bn, bo, z int32
	var bp, bq, A, aU, br, B, bs, bt, C, h, bu, bv, l, aV, aW, s int32
	var bw, aX, aY, aZ, t, bx, by, a0 int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	D = a1
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = a2 - (D + u)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(u) < uint32(e+-262+a3) {
		aJ = u
		q = v
		goto f
	}
	E = e - v
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, F, F+e, E)
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a4 - e
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = a5 - e
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = n
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a6 - e
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if uint32(a7) <= uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = n
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = a8 + i<<1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = i & 3
	if H == 0 {
		P = G
		Q = i
		goto i
	}
	I = G
	J = H
j:
	o = I + -2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	L = K - b
	if uint32(K) < uint32(L) {
		goto k
	}
	N = L
l:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(N)
	O = J + -1
	if O != 0 {
		I = o
		J = O
		goto j
	}
	P = o
	Q = i & -4
i:
	if uint32(i+-1) < 3 {
		goto m
	}
	f = P + -8
	R = Q
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	T = S - b
	if uint32(S) < uint32(T) {
		goto o
	}
	U = T
p:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(U)
	V = f + 6
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	X = W - b
	if uint32(W) < uint32(X) {
		goto q
	}
	Y = X
r:
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(Y)
	Z = f + 4
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	ab = aa - b
	if uint32(aa) < uint32(ab) {
		goto s
	}
	ac = ab
t:
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ac)
	ad = f + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = ae - b
	if uint32(ae) < uint32(af) {
		goto u
	}
	ag = af
v:
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(ag)
	ah = R + -4
	if ah != 0 {
		f = f + -8
		R = ah
		goto n
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = a9 + b<<1
	aj = b & 3
	if aj != 0 {
		goto w
	}
	aq = ai
	ar = b
x:
	if uint32(b+-1) < 3 {
		goto y
	}
	g = aq + -8
	as = ar
z:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	au = at - b
	if uint32(at) < uint32(au) {
		goto A
	}
	av = au
B:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	aw = g + 6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ay = ax - b
	if uint32(ax) < uint32(ay) {
		goto C
	}
	az = ay
D:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(az)
	aA = g + 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aC = aB - b
	if uint32(aB) < uint32(aC) {
		goto E
	}
	aD = aC
F:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(aD)
	aE = g + 2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aG = aF - b
	if uint32(aF) < uint32(aG) {
		goto G
	}
	aH = aG
H:
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aH)
	aI = as + -4
	if aI != 0 {
		g = g + -8
		as = aI
		goto z
	}
y:
	aJ = n
	q = v + e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto a
	}
	if uint32(r) < uint32(q) {
		goto I
	}
	d = q
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if q == 0 {
		aL = aK
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = ba + aJ + aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r - d
	if d == 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, w, bb, d)
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	switch bd + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + d
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj + d
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aL = bk
K:
	j = aL + d
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if uint32(x+j) < 3 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aN = bl - x
	aO = aM + aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aS = int32(int64(aP<<(uint(aQ)%32))^int64(bm)) & aR
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aS
	k = aN
	y = x
	aT = aS
O:
	if y == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2+k))))
	A = int32(int64(aT<<(uint(aQ)%32))^int64(bq)) & aR
	aU = bp + A<<(uint(z)%32)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(bn+bo&k<<(uint(z)%32)))) = uint16(br)
	B = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(k)
	if 2 < uint32(j+B) {
		k = k + z
		y = B
		aT = A
		goto O
	}
c:
	if 261 < uint32(j) {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		D = j
		goto e
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	if uint32(C) <= uint32(h) {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = bu + bv
	if uint32(l) <= uint32(h) {
		goto P
	}
	aV = C - l
	aW = 258
	if uint32(aV) < uint32(aW) {
		goto Q
	}
	s = aW
R:
	if s == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bw+l, int32(0), s)
S:
	a0 = s + l
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = a0
d:
	return
k:
	N = 0
	goto l
o:
	U = 0
	goto p
q:
	Y = 0
	goto r
s:
	ac = 0
	goto t
u:
	ag = 0
	goto v
w:
	ak = ai
	al = aj
U:
	p = ak + -2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	an = am - b
	if uint32(am) < uint32(an) {
		goto V
	}
	ao = an
W:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ao)
	ap = al + -1
	if ap != 0 {
		ak = p
		al = ap
		goto U
	}
	aq = p
	ar = b & -4
	goto x
V:
	ao = 0
	goto W
A:
	av = 0
	goto B
C:
	az = 0
	goto D
E:
	aD = 0
	goto F
G:
	aH = 0
	goto H
I:
	d = r
	goto J
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bh = Fn8075(m, bg, w, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bh
	goto b
M:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bf = Fn8072(m, be, w, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	goto b
P:
	aX = l + 258
	if uint32(aX) <= uint32(h) {
		goto d
	}
	aY = aX - h
	aZ = C - h
	if uint32(aY) < uint32(aZ) {
		goto X
	}
	t = aZ
Y:
	if t == 0 {
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bx+h, int32(0), t)
Z:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	a0 = by + t
	goto T
Q:
	s = aV
	goto R
X:
	t = aY
	goto Y
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, ac, o, A, ad, ae, B, C, D, E, i, af, ag, ah, ai int32
	var aj, ak, F, al, G, am, an, ao, ap, j, aq, ar, as, at, p, au int32
	var av, e, f, aw, ax, H, ay, az, aA, aB, q, aC, I, J, aD, aE int32
	var aF, r, d, K, L, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, O, P, aR, aS, aT, s, t, u, g, Q, k, l, v, R, S int32
	var aU, T, w, U, V, aV, n, aW, aX, aY, aZ, x, W, X, h, y int32
	var Y, z, Z, aa, c int32
	ab = m.G0
	b = ab - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ac != 0 {
		goto e
	}
	o = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if A == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ae {
		goto g
	}
	C = l0 + 312
	D = l0 + 308
h:
	E = l0 + 64
	i = l0 + 636
i:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3, b+8, ag)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + F
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, al, G, am-G)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + -1
	if uint32(F) < uint32(ai) {
		goto i
	}
	c = o
a:
	m.G0 = b + 16
	return c
e:
	at = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	p = l2 + at<<1
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = l0 + 456
	f = l0 + 468
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw != 0 {
		goto j
	}
	ax = Fn8251(m, e)
	a = m.M
	if ax == 0 {
		goto k
	}
j:
	H = p + av
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	az = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, H, f, ay)
	a = m.M
	if uint32(aA) < 2 {
		goto m
	}
	aB = Fn8251(m, e)
	a = m.M
	if aB != 0 {
		goto l
	}
k:
	c = 0
	goto a
f:
	j = l0 + 636
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, ar, l2, l3-l2)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as + -1
	c = o
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	C = B + 4
	D = B
	goto h
m:
	q = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if aC == q {
		c = q
		goto a
	}
	I = l0 + 468
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if J != aD {
		r = J
		goto n
	}
	aE = Fn8251(m, e)
	a = m.M
	if aE == 0 {
		c = q
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	r = aF
n:
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(d)
	K = l0 + 472
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == d {
		c = d
		goto a
	}
	N = l0 + 468
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l1, H)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if aK != 0 {
		goto c
	}
	aL = Fn8251(m, e)
	a = m.M
	if aL == 0 {
		c = d
		goto a
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3-aJ<<1, f, aM)
	a = m.M
	if uint32(aO) < 2 {
		goto o
	}
	aP = Fn8251(m, e)
	a = m.M
	if aP != 0 {
		goto c
	}
	c = d
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if aQ == 0 {
		c = d
		goto a
	}
	O = l0 + 468
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if P != aR {
		s = P
		goto p
	}
	aS = Fn8251(m, e)
	a = m.M
	if aS == 0 {
		c = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aT
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = s + 1
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if u == t {
		c = t
		goto a
	}
	g = u
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch Q {
	case 0:
		goto d
	default:
	case 13:
		goto r
	}
	g = g + 1
	goto q
d:
	n = l0 + 636
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, aX, L, u)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + -1
	x = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	W = l0 + 460
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = x
b:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = aa
	*(*int64)(unsafe.Add(a, uint32(l0+464))) = 0
	c = 1
	goto a
r:
	k = g
	l = g
	v = Q
t:
	if v&255 != 13 {
		goto u
	}
	R = 10
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = k + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU == R {
		goto v
	}
	T = S
w:
	w = T
x:
	U = l + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V != 0 {
		k = w
		l = U
		v = V
		goto t
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aV)
	goto d
u:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
	w = k + 1
	goto x
v:
	T = k + 2
	goto w
s:
	if x == 0 {
		goto b
	}
	y = x
	z = X
	h = y
	Y = z
y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = h
	if Z != 0 {
		y = Z
		z = h
		h = y
		Y = z
		goto y
	}
	goto b
	goto b
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, b, X, x, y, Y, Z, aa, z, A, B, ab, d, ac, C, ad int32
	var ae, af, D, E, c, ag, F, ah, ai, aj, n, G, ak, g, al, H int32
	var am, an, ao, o, I, ap, h, aq, e, J, ar, K, L, as, N, p int32
	var at, au, av, O, i, j, q, r, aw, k, P, ax, Q, s, ay, az int32
	var aA, t, f, u, aB, v, aC, R, aD, aE, aF, w, S, aG, aH, T int32
	var aI, U, aJ, aK, aL, V, l int32
	_, _, _, _, _, _, _, _ = Y, ad, ah, am, at, ay, aD, aJ
	W = m.G0
	b = W - 16
	m.G0 = b
	if l1 != l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	l = 1
c:
	m.G0 = b + 16
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	x = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = b + 12
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, l2, b+4, y)
	a = m.M
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa == x {
		goto i
	}
	z = Z
j:
	A = z + -9
	if 23 < uint32(A) {
		e = l1
		goto a
	}
	if int32(1)<<(uint(A)%32)&8388627 == 0 {
		e = l1
		goto a
	}
	B = l1
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	d = B + ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	C = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af == C {
		goto l
	}
	D = ae
m:
	E = D + -9
	if 23 < uint32(E) {
		goto n
	}
	if int32(1)<<(uint(E)%32)&8388627 != 0 {
		B = d
		goto k
	}
n:
	if d != l2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
p:
	J = l0 + 64
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	K = h + ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = l0 + 56
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	N = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	p = b + 12
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, l2, b+4, p)
	a = m.M
	au = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == N {
		goto q
	}
	O = au
r:
	i = O
	j = K
s:
	q = i + -9
	if 30 < uint32(q) {
		goto t
	}
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto u
	}
	if int32(1)<<(uint(q)%32)&1107296256 != 0 {
		goto v
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = j
	l = 0
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
	l = 0
	goto c
i:
	z = -1
	goto j
l:
	D = -1
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	c = d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	F = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == F {
		goto x
	}
	n = ai
y:
	switch n + 1 {
	case 0:
		e = c
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto z
	case 10, 11, 14, 33:
		goto A
	default:
	}
	if n == 61 {
		goto B
	}
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	c = c + ap
	goto w
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h != aq {
		goto p
	}
	e = h
	goto a
f:
	if o != 61 {
		e = g
		goto a
	}
	h = g
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	h = c
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	G = c
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	g = G + ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	al = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	H = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	an = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao == H {
		goto D
	}
	o = an
E:
	I = o + -9
	if 23 < uint32(I) {
		goto f
	}
	if int32(1)<<(uint(I)%32)&8388627 != 0 {
		G = g
		goto C
	}
	goto f
x:
	n = -1
	goto y
D:
	o = -1
	goto E
q:
	O = -1
	goto r
u:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	T = j + aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	U = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, p)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aL == U {
		goto F
	}
	V = aK
G:
	i = V
	j = T
	goto s
v:
	r = l0 + 64
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	k = j + aw
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	P = l0 + 56
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	s = b + 12
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, b+4, s)
	a = m.M
	az = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA == Q {
		goto H
	}
	t = az
I:
	if t == i {
		S = k
		goto g
	}
	f = t
	u = k
J:
	if 4294967285 < uint32(f+-58) {
		goto b
	}
	if 4294967269 < uint32(f&-33+-91) {
		goto b
	}
	if uint32(f+-45) < 2 {
		goto b
	}
	if f == 95 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	l = 0
	goto c
g:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S + aG
	goto d
H:
	t = -1
	goto I
K:
	S = v
	goto g
b:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	v = u + aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, s)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF == R {
		goto L
	}
	w = aE
M:
	if w != i {
		f = w
		u = v
		goto J
	}
	goto K
L:
	w = -1
	goto M
F:
	V = -1
	goto G
}
func Fn8446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, f, t, e, k, q, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, l, u, v, c, n, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, i, w, x, y, z, A, B, j, C int32
	var D, E, o, d, ay, az, aA, aB, aC, aD, aE, aF, F, r, aG, g int32
	var G, H, I, J, K, L, N, O, P, h, Q, R, s, aH, aI, S int32
	var p, T, U, b int32
	V = m.G0
	f = V - 16
	m.G0 = f
	t = 1
	e = -1
	k = l2 - l1
	if k < t {
		b = e
		goto a
	}
	q = l0 + 72
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q+W))))
	switch X + -5 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 17, 19:
		l = t
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
j:
	b = 0
a:
	m.G0 = f + 16
	return b
e:
	u = l1 + l
	v = l2 - u
	if v < 1 {
		b = e
		goto a
	}
	c = u
	n = v
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+ak))))
	switch al + -5 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	case 4, 5, 16:
		goto r
	case 10:
		goto s
	case 17, 19, 20, 21, 22:
		p = 1
		goto f
	case 24:
		goto b
	}
	S = c
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	goto j
m:
	if 4 <= uint32(k) {
		goto u
	}
	b = -2
	goto a
l:
	if 3 <= uint32(k) {
		goto v
	}
	b = -2
	goto a
k:
	if k == 1 {
		b = -2
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab == 0 {
		goto c
	}
	l = 2
	goto e
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if af == 0 {
		goto c
	}
	l = 3
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aj == 0 {
		goto c
	}
	l = 4
	goto e
f:
	T = c + p
	U = l2 - T
	if 0 < U {
		c = T
		n = U
		goto n
	}
	b = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto j
w:
	R = 1
	s = c + R
	if l2-s < R {
		b = e
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH != 62 {
		S = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = aI
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	goto j
s:
	H = f + 12
	*(*int32)(unsafe.Add(a, uint32(H))) = 11
	I = 1
	if c-l1 != 3 {
		h = I
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 120 {
		goto x
	}
	K = 0
y:
	L = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	if N == 109 {
		O = K
		goto z
	}
	if N != 77 {
		h = L
		goto d
	}
	O = 1
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if P == 108 {
		goto A
	}
	if P != 76 {
		h = 1
		goto d
	}
	Q = 0
B:
	if Q != 0 {
		goto w
	}
	goto b
r:
	i = 11
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if c-l1 != 3 {
		j = i
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 120 {
		goto C
	}
	x = 0
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if y == 109 {
		z = x
		goto E
	}
	if y != 77 {
		j = i
		goto h
	}
	z = 1
E:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if A == 76 {
		goto b
	}
	if A != 108 {
		j = i
		goto h
	}
	if z != 0 {
		goto b
	}
	B = 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	j = B
h:
	C = 1
	D = c + C
	E = l2 - D
	if E < C {
		b = e
		goto a
	}
	o = E
	d = D
F:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q+ay))))
	switch az {
	case 0, 1, 8:
		goto g
	default:
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 15:
		goto J
	}
	g = d + 1
i:
	G = l2 - g
	if 0 < G {
		o = G
		d = g
		goto F
	}
	b = e
	goto a
q:
	if 4 <= uint32(n) {
		goto K
	}
	b = -2
	goto a
p:
	if 3 <= uint32(n) {
		goto L
	}
	b = -2
	goto a
o:
	if n == 1 {
		b = -2
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ap == 0 {
		goto b
	}
	p = 2
	goto f
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if at == 0 {
		goto b
	}
	p = 3
	goto f
K:
	au = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ax == 0 {
		goto b
	}
	p = 4
	goto f
C:
	if w != 88 {
		j = i
		goto h
	}
	x = 1
	goto D
J:
	F = 1
	r = d + F
	if l2-r < F {
		b = e
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aG != 62 {
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 2
	b = j
	goto a
I:
	if 4 <= uint32(o) {
		goto M
	}
	b = -2
	goto a
H:
	if 3 <= uint32(o) {
		goto N
	}
	b = -2
	goto a
G:
	if o == 1 {
		b = -2
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aB != 0 {
		goto g
	}
	g = d + 2
	goto i
N:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aD != 0 {
		goto g
	}
	g = d + 3
	goto i
M:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aF != 0 {
		goto g
	}
	g = d + 4
	goto i
d:
	Q = h
	goto B
x:
	if J != 88 {
		h = I
		goto d
	}
	K = 1
	goto y
A:
	if O != 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 12
	h = 1
	goto d
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, j, h, k, o, Z, aa, ab, ac, v, w, ad, x, y, z, A int32
	var i, q, c, r, ae, af, ag, ah, B, C, ai, D, f, E, F, aj int32
	var G, H, ak, I, J, g, K, d, s, L, al, am, an, ao, N, p int32
	var ap, aq, l, O, P, Q, R, ar, n, S, T, as, U, V, at, W int32
	var e, X, t, au, av, aw, u, b int32
	Y = m.G0
	j = Y - 16
	m.G0 = j
	h = -1
	k = l2 - l1
	if k < 2 {
		b = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		goto r
	}
	switch o + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto e
	default:
	case 39:
		goto s
	}
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[84]))))
	v = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<5|int32(uint32(w)>>3)&28)+uint32(_consts[85])))
	if int32(uint32(ad)>>(uint(w)%32))&v == 0 {
		goto e
	}
t:
	x = 2
	y = l1 + x
	z = l2 - y
	if z < x {
		b = h
		goto a
	}
	A = l0 + 72
	i = 0
	q = z
u:
	c = l1 + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch r + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		goto h
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto v
	default:
	}
	if r == 0 {
		goto w
	}
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))))
	B = 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<5|int32(uint32(C)>>(uint(B)%32))&28)+uint32(_consts[85])))
	if int32(uint32(ai)>>(uint(C)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
c:
	b = 0
a:
	m.G0 = j + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto c
x:
	if k != 2 {
		goto e
	}
	b = -2
	goto a
l:
	if 4 <= uint32(k) {
		goto e
	}
	b = -2
	goto a
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(ab) {
		goto e
	}
	goto m
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Z+72))))
	switch aa + -5 {
	default:
		goto e
	case 1:
		goto x
	case 2:
		goto l
	case 17, 19:
		goto t
	case 24:
		goto m
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	goto c
y:
	P = c + 2
	Q = j + 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 11
	R = 1
	if P-l1 != 6 {
		e = R
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ar != 0 {
		e = R
		goto b
	}
	n = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if S != 120 {
		goto z
	}
	T = 0
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if as != 0 {
		e = n
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if U == 109 {
		V = T
		goto B
	}
	if U != 77 {
		e = n
		goto b
	}
	V = 1
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if at != 0 {
		e = n
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if W == 108 {
		goto C
	}
	if W != 76 {
		e = 1
		goto b
	}
	X = 0
D:
	if X != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	goto c
h:
	u = c + 2
	goto j
F:
	f = 11
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	if o != 0 {
		g = f
		goto d
	}
	if i != 4 {
		g = f
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if E != 120 {
		goto G
	}
	F = 0
H:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aj != 0 {
		g = f
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if G == 109 {
		H = F
		goto I
	}
	if G != 77 {
		g = f
		goto d
	}
	H = 1
I:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if ak != 0 {
		g = f
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if I == 76 {
		goto p
	}
	if I != 108 {
		g = f
		goto d
	}
	if H != 0 {
		goto p
	}
	J = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	g = J
d:
	K = k - i + -4
	if K < 2 {
		b = h
		goto a
	}
	d = c + 4
	s = K
J:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch L + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto K
	default:
	}
	if L != 0 {
		goto k
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
	switch an {
	case 0, 1, 8:
		goto f
	default:
	case 6:
		goto L
	case 7:
		goto q
	case 15:
		goto M
	}
k:
	l = d + 2
g:
	O = l2 - l
	if 1 < O {
		d = l
		s = O
		goto J
	}
	b = h
	goto a
n:
	if 4 <= uint32(q) {
		goto N
	}
	b = -2
	goto a
O:
	if k+-4 != i {
		goto P
	}
	b = -2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
o:
	D = q + -2
	if 1 < D {
		i = i + 2
		q = D
		goto u
	}
	b = h
	goto a
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+af))))
	switch ag + -5 {
	case 0:
		goto Q
	case 1:
		goto O
	case 2:
		goto n
	default:
		goto h
	case 4, 5, 16:
		goto F
	case 10:
		goto y
	case 17, 19, 20, 21, 22:
		goto o
	case 24:
		goto i
	}
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if uint32(ae) <= 253 {
		goto i
	}
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
G:
	if E != 88 {
		g = f
		goto d
	}
	F = 1
	goto H
M:
	N = 2
	p = d + N
	if l2-p < N {
		b = h
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ap != 0 {
		l = p
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if aq != 62 {
		l = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 4
	b = g
	goto a
R:
	l = d + 4
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto c
q:
	if 4 <= uint32(s) {
		goto S
	}
	b = -2
	goto a
K:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 253 < uint32(al) {
		goto f
	}
	goto k
L:
	if s == 2 {
		b = -2
		goto a
	}
	l = d + 3
	goto g
S:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao&252 == 220 {
		goto R
	}
	goto f
E:
	if k-i+-4 < 2 {
		b = h
		goto a
	}
	t = c + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 0 {
		u = t
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if av != 62 {
		u = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 6
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = aw
	goto a
b:
	X = e
	goto D
z:
	if S != 88 {
		e = n
		goto b
	}
	T = 1
	goto A
C:
	if V != 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 12
	e = 1
	goto b
}
func Fn8562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, c, ah, ai, aj, s, t, u, ak, al, am, an, ao int32
	var ap, p, v, w, h, aq, ar, x, as, at, au, d, y, z, A, B int32
	var C, i, D, j, E, F, G, H, I, k, q, r, av, aw, J, ax int32
	var ay, az, e, aA, K, L, N, O, P, l, n, Q, R, S, T, aB int32
	var aC, aD, f, U, V, aE, aF, aG, aH, W, o, X, Y int32
	var aI, Z, aJ, aK, aL, aM, aN, aa, aO, aP, aQ, aR, aS, ab, aT, aU int64
	var aV, aW, aX, ac, aY, aZ, a0, a1, a2, ad, a3, a4, a5, a6, a7, g int64
	_, _ = am, ap
	ae = m.G0
	b = ae - 64
	m.G0 = b
	af = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if af == 3 {
		goto n
	}
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	switch ah {
	default:
	case 2:
		goto o
	case 3:
		goto p
	}
	ai = 0
	aj = 2
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(aj)
	s = 6
	t = 1
	Fn8593(m, c+20, 19581812, s, 19581818, s, 19581824, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn8593(m, c+8, u, ak, 19581825, 5, 19581830, t)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if al == ai {
		goto q
	}
	Fn12725(m, u)
	a = m.M
q:
	am = 0
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = aI
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[88])) = an
	ao = 3
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(ao)
p:
	m.G0 = c + 32
n:
	ap = 0
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	w = 0
	h = Fn3050(m, 19581776, 11, 1, w, w)
	a = m.M
	if h == 0 {
		goto r
	}
	if -1 < p {
		goto s
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ar, 16907809)
	a = m.M
	d = aq
b:
	if d == 0 {
		goto t
	}
	Fn8543(m, b, l1, h, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	Z = 1
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	if aJ != Z {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	g = Z
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 64
	return
o:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8544(m, 19763332)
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
y:
	Fn8544(m, 19763332)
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
A:
	Fn8544(m, 19763332)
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
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if v != 0 {
		x = 0
		as = Fn3050(m, v, p, 1, x, x)
		a = m.M
		d = as
		goto b
	}
	if p == 0 {
		d = 20275416
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, au, 16907861)
	a = m.M
	d = at
	goto b
u:
	C = 0
	i = Fn3050(m, 19598112, 13, 1, C, C)
	a = m.M
	if i == 0 {
		goto B
	}
	D = 0
	j = Fn3050(m, 19598125, 7, 1, D, D)
	a = m.M
	if j == 0 {
		goto A
	}
	Fn8543(m, b, l1, i, j)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	aa = 1
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	if aO == aa {
		aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
		g = aa
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4605))<<32 | base.I64_extend_i32_u(int32(17063712))
	Fn8591(m, b+48, 16777280, b+40)
	a = m.M
	I = 0
	k = Fn3050(m, 19598132, 10, 1, I, I)
	a = m.M
	if k == 0 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if -1 < r {
		goto C
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aw, 16907809)
	a = m.M
	e = av
c:
	if e == 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA != 0 {
		Fn12726(m, q)
		a = m.M
	}
	Fn8543(m, b, l1, k, e)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	ab = 1
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	if aT != ab {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	g = ab
	goto a
C:
	if q != 0 {
		J = 0
		ax = Fn3050(m, q, r, 1, J, J)
		a = m.M
		e = ax
		goto c
	}
	if r == 0 {
		e = 20275416
		goto c
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, az, 16907861)
	a = m.M
	e = ay
	goto c
D:
	P = 0
	l = Fn3050(m, 19598142, 16, 1, P, P)
	a = m.M
	if l == 0 {
		goto x
	}
	n = Fn1648(m, 49)
	a = m.M
	if n == 0 {
		goto w
	}
	Fn8543(m, b, l1, l, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	ac = 1
	aY = *(*int64)(unsafe.Add(a, uint32(b)))
	if aY == ac {
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
		g = ac
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[90]))
	if aB == 2 {
		goto E
	}
	aC = 0
	aD = m.G0
	f = aD - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aC
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 63
	aE = *(*int32)(unsafe.Add(a, _consts[90]))
	if aE != 2 {
		goto F
	}
	Fn4273(m, V)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = U
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aG == aF {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = f + 16
E:
	aH = *(*int32)(unsafe.Add(a, _consts[93]))
	W = 0
	o = Fn3050(m, 19595380, 17, 1, W, W)
	a = m.M
	if o == 0 {
		goto v
	}
	Fn8543(m, b, l1, o, aH)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto m
	}
	Fn2144(m, o)
	a = m.M
m:
	ad = 1
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	if a3 != ad {
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	g = ad
	goto a
F:
	Fn8595(m, f+4)
	a = m.M
	goto l
G:
	g = 0
	goto a
}
func Fn8967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, b, af, w, x, G, r, ag, ah, k, d, l, a0, s, a1, c int32
	var a2, n, a3, ai, t, o, p, y, aj, ak, al, am, z, an, A, ao int32
	var H, I, J, i, j, K, L, a4, a5, ap, N, O, B, aq, P, Q int32
	var R, C, S, a6, ar, a7, a8, T, a9, ba, U, as, V, at, au, av int32
	var aw, ax, bb, ay, bc, W, bd, be, D, az, E, aA, F, aB, aC, X int32
	var bf, u, aD, aE, aF, Y, bg, bh, Z, bi, aG, aH, aa, bj, v, aI int32
	var aJ, aK, ab, bk, bl, bm, aL, aM, ac, aN, bn, bo, aO, bp, bq, e int32
	var br, ad, aP, aQ, ae, aR, aS, aT, bs, q, bt, aU, aV, aW, bu, bv int32
	var f, bw, bx, g, by, bz, h, bA int32
	var aX, aY int64
	_, _ = a2, bt
	aZ = m.G0
	b = aZ - 192
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < af {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	G = b + 148
	r = b + 20
	if uint32(w) < 17 {
		aq = r
		P = 16
		Q = G
		R = x
		goto e
	}
	ag = w + -1
	if ag < 0 {
		goto m
	}
	ah = b + 8
	k = 16
	d = b + k
	l = int32(1) << (uint(32-base.I32_clz(ag)) % 32)
	a0 = m.G0
	s = a0 - k
	m.G0 = s
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+132))
	a2 = base.B2i32(uint32(k) < uint32(c))
	if uint32(k) < uint32(c) {
		goto n
	}
	n = c
o:
	if uint32(l) < uint32(n) {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = b + 20
	if uint32(k) < uint32(c) {
		goto q
	}
	t = ai
r:
	if uint32(k) < uint32(c) {
		goto s
	}
	o = 16
t:
	if uint32(l) < 17 {
		goto u
	}
	if c == l {
		H = -1
		goto c
	}
	p = l << 3
	y = 0
	if uint32(l) <= 536870911 {
		goto v
	}
	i = y
	j = p
a:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	m.G0 = s + 16
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == -1 {
		goto w
	}
	if K != 0 {
		goto x
	}
m:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = m.G0
	h = bz - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19590536
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bx = m.G0
	g = bx - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19590479
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bv = m.G0
	f = bv - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19590536
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11121(m, bu, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, l0+8, b+24, int32(124))
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bs
	bt = base.B2i32(16 < uint32(q))
	if 16 < uint32(q) {
		goto A
	}
	aU = q
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aU
	if 16 < uint32(q) {
		goto C
	}
	aV = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aV
	if 16 < uint32(q) {
		goto E
	}
	aW = aT
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	m.G0 = b + 192
	return
G:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	ae = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS
	if aS != 0 {
		goto b
	}
	Fn2144(m, ae)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	ax = base.I32_wrap_i64(aY)
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if base.I32_wrap_i64(aX) != bb {
		goto f
	}
	ay = ax
H:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bc == -1 {
		goto I
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = W
	bd = Fn1785(m, ay, b+168|4, b+184, b+188, W)
	a = m.M
	if bd == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = be + -1
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
K:
	E = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
L:
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(F) < 17 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aB != F {
		Z = aB
		goto h
	}
	aC = 16
	X = b + aC
	bf = m.G0
	u = bf - aC
	m.G0 = u
	aD = *(*int32)(unsafe.Add(a, uint32(X)+132))
	if uint32(aD) < 17 {
		aF = aD
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aE < 0 {
		goto O
	}
	aF = aE
N:
	Fn9553(m, u+8, X, int32(1)<<(uint(32-base.I32_clz(aF))%32))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if Y == -1 {
		goto P
	}
	if Y != 0 {
		goto Q
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = aq + R<<3
	S = R
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if a6 != a7 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a8 == -1 {
		goto y
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	a9 = Fn1785(m, ar, b+156, b+188, b+168, T)
	a = m.M
	if a9 == 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba + -1
	U = *(*int32)(unsafe.Add(a, uint32(b)+188))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(b)+168))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = V
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	au = S + 1
	if P != au {
		C = C + 8
		S = au
		goto R
	}
	av = Q
	aw = P
	goto g
w:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 17 <= uint32(L) {
		goto U
	}
	ap = r
	N = 16
	O = G
	B = L
V:
	if uint32(N) <= uint32(B) {
		av = O
		aw = B
		goto g
	}
	aq = ap
	P = N
	Q = O
	R = B
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	i = -1
	j = J
	goto a
p:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = a1
	goto o
q:
	t = a3
	goto r
s:
	o = c
	goto t
c:
	i = H
	j = o
	goto a
W:
	Fn12725(m, t)
	a = m.M
	H = aj
	goto c
v:
	if uint32(p) <= 2147483644 {
		goto X
	}
	i = y
	j = p
	goto a
u:
	aj = -1
	if uint32(c) < 17 {
		H = aj
		goto c
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = n << 3
	if al == ak {
		goto Y
	}
	base.MemoryCopy(m, ai, t, al)
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = n
	am = o << 3
	if 536870911 < uint32(c) {
		goto Z
	}
	if uint32(am) < 2147483645 {
		goto W
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	Fn8600(m, 20105300, 43, s+8, 19575720, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if uint32(c) < 17 {
		goto aa
	}
	z = o << 3
	if 536870911 < uint32(c) {
		i = y
		j = z
		goto a
	}
	if 2147483645 <= uint32(z) {
		i = y
		j = z
		goto a
	}
	an = Fn12728(m, t, p)
	a = m.M
	if an == 0 {
		goto i
	}
	I = an
	J = z
	goto d
ab:
	ao = n << 3
	if ao == 0 {
		I = A
		J = o
		goto d
	}
	base.MemoryCopy(m, A, t, ao)
	I = A
	J = o
	goto d
i:
	i = 4
	j = p
	goto a
aa:
	A = Fn12722(m, p)
	a = m.M
	if A != 0 {
		goto ab
	}
	goto i
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = a5
	N = L
	O = r
	B = a4
	goto V
J:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, ad)
	a = m.M
	goto b
I:
	bq = m.G0
	e = bq - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19590479
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bp = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if bo != bp {
		goto f
	}
	ay = aO
	goto H
M:
	if F != 16 {
		aL = F
		aM = r
		ac = G
		goto k
	}
	aH = 16
	aa = b + aH
	bj = m.G0
	v = bj - aH
	m.G0 = v
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	if uint32(aI) < 17 {
		aK = aI
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aJ < 0 {
		goto ad
	}
	aK = aJ
ac:
	Fn9553(m, v+8, aa, int32(1)<<(uint(32-base.I32_clz(aK))%32))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ab == -1 {
		goto ae
	}
	if ab != 0 {
		goto af
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = bi + Z<<3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 1
	goto j
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = bh
	goto h
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8571(m, Y, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = u + 16
	goto ag
k:
	aN = aM + aL<<3
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn + 1
	goto j
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = bl
	aM = bm
	ac = r
	goto k
af:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8571(m, ab, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = v + 16
	goto ah
A:
	aU = aT
	goto B
C:
	aV = q
	goto D
E:
	aW = 0
	goto F
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, P, p, q, s, z, Q, t, R, S, T, U, u, v int64
	var ay, b, V, e, c, W, f, r, az, X, A, aA, Y, aB, w, i int32
	var d, aC, x, Z, aD, l, B, aa, ab, aE, ac, ad, C, D, aF, aG int32
	var aH, aI, aJ, y, aK, E, aL, aM, aN, F, ae, aO, n, G, af, ag int32
	var aP, ah, ai, H, I, aQ, aR, aS, aT, aU, J, aV, aj, aW, ak, al int32
	var K, aX, am, an, aY, j, aZ, ao, a0, ap, aq, a1, g, a2, ar, as int32
	var a3, k, a4, at, a5, au, av, aw, a6, h, L, ax, N, o, a7 int32
	O = 0
	ay = m.G0
	b = ay - 48
	m.G0 = b
	P = 32
	V = b + 20
	e = l2
	c = l3
	p = O
	q = O
j:
	W = -1
	f = e
k:
	if f == e+c {
		goto l
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if r <= -1 {
		goto m
	}
	w = f + 1
	i = r & 255
c:
	d = W + 1
	if uint32(i) < 128 {
		W = d
		f = w
		goto k
	}
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if uint32(i) < 65535 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aj = 65535
	if i == aj {
		ak = aj
		al = b + 16 | 2
		goto q
	}
	aW = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(aW)
	ak = int32(uint32(i)>>10) + 16320 | -10240
	al = V
q:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ak)
	K = b + 16
	s = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4670))<<(uint(P)%64) | base.I64_extend_i32_u(V)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s<<8 | 255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	aX = Fn8682(m, b+32, 19580144, 19580620, b+24)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aX == 0 {
		goto s
	}
	an = 255
	if am&an != an {
		goto t
	}
	aY = m.G0
	j = aY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 20102920
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 20103008
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11158(m, e, c, o, c, 19580664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(d) < uint32(c) {
		goto v
	}
	if d == c {
		goto f
	}
w:
	Fn11158(m, e, c, 0, d, 19580604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) <= uint32(aC-x) {
		goto x
	}
	Z = 1
	aD = m.G0
	l = aD - 16
	m.G0 = l
	B = c + x
	if uint32(c) <= uint32(B) {
		goto y
	}
	aa = 0
	Fn8633(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	X = az & 63
	A = r & 31
	if !(4294967263 < uint32(r)) {
		w = f + 2
		i = A<<6 | X
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Y = X<<6 | aA&63
	if !(4294967280 <= uint32(r)) {
		w = f + 3
		i = Y | A<<12
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	w = f + 4
	i = Y<<6 | aB&63 | A<<18&1835008
	goto c
d:
	aL = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E + c
	m.G0 = b + 48
	return
g:
	if c == 0 {
		E = y
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aK+y, e, c)
	E = y
	goto d
x:
	if c == 0 {
		E = x
		goto d
	}
	y = x
	goto g
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = aJ
	goto g
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = 8
	ad = ab << 1
	if uint32(B) < uint32(ad) {
		goto A
	}
	C = B
B:
	if uint32(C) < uint32(ac) {
		goto C
	}
	D = C
D:
	Fn8635(m, l+4, ab, aE, D, Z, Z)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aF != 1 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, aG, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	C = ad
	goto B
C:
	D = ac
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	m.G0 = l + 16
	goto z
f:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(aN-F) {
		J = F
		goto h
	}
	ae = 1
	aO = m.G0
	n = aO - 16
	m.G0 = n
	G = d + F
	if uint32(d) <= uint32(G) {
		goto F
	}
	af = 0
	Fn8633(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if aM < -64 {
		goto w
	}
	goto f
h:
	if d == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aV+J, e, d)
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + d
	goto o
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = aU
	goto h
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = 8
	ai = ag << 1
	if uint32(G) < uint32(ai) {
		goto I
	}
	H = G
J:
	if uint32(H) < uint32(ah) {
		goto K
	}
	I = H
L:
	Fn8635(m, n+4, ag, aP, I, ae, ae)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aQ != 1 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	H = ai
	goto J
K:
	I = ah
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aT
	m.G0 = n + 16
	goto H
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 128 <= uint32(L) {
		goto N
	}
	N = 1
i:
	o = N + d
	if o == 0 {
		goto b
	}
	if uint32(o) < uint32(c) {
		goto O
	}
	if c == o {
		goto b
	}
P:
	goto u
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4669))<<(uint(P)%64) | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q<<8 | 255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	a2 = Fn8682(m, b+32, 19580144, 19580620, b+24)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a2 == 0 {
		goto Q
	}
	as = 255
	if ar&as != as {
		goto R
	}
	a3 = m.G0
	k = a3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 20102920
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 20103008
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	aq = 32
	a1 = m.G0
	g = a1 - aq
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19580632
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + aq
	R = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(R)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(R)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19580648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = K + 2
	if ap != al {
		K = ap
		s = t
		goto r
	}
	u = t
	v = q
	goto a
t:
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Q = 255
	if z&Q != Q {
		goto S
	}
	t = int64(uint64(z) >> 8)
	goto e
s:
	if am&255 != 3 {
		t = s
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m.T0[a0].(func(*base.Module, int32))(m, ao)
	a = m.M
	t = s
	goto e
R:
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	T = int64(uint64(S) >> 8)
	au = base.I32_wrap_i64(S)
	av = 255
	if au&av == av {
		u = p
		v = T
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T<<8 | base.I64_extend_i32_u(au)&255
	aw = 32
	a6 = m.G0
	h = a6 - aw
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19580632
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + aw
	U = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(U)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(U)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19580680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if ar&255 != 3 {
		u = p
		v = q
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.T0[a5].(func(*base.Module, int32))(m, at)
	a = m.M
	u = p
	v = q
	goto a
N:
	if !(2048 <= uint32(L)) {
		N = 2
		goto i
	}
	if uint32(L) < 65536 {
		goto T
	}
	ax = 4
U:
	N = ax
	goto i
T:
	ax = 3
	goto U
b:
	e = e + o
	c = c - o
	p = u
	q = v
	goto j
O:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e+o))))
	if a7 < -64 {
		goto P
	}
	goto b
	goto b
}
func Fn9263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, d, j, f, u, v, w, x, y, z, A, B, k, l, n int32
	var g, C, D, E, F, G, H, e, o, I, J, K, L, N, p, q int32
	var h, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, r, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var i, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, c int32
	var aM, aN int64
	t = m.G0
	b = t - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19614759, 15)
	a = m.M
	if u == 0 {
		goto g
	}
	c = 1
a:
	m.G0 = b + 48
	return c
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto h
	}
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630303, 3)
	a = m.M
	if w == 0 {
		goto i
	}
	c = 1
	goto a
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if af&128 != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19774836, 2)
	a = m.M
	if aj == 0 {
		goto k
	}
	c = 1
	goto a
l:
	r = 1
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19774971, r)
	a = m.M
	if ae != 0 {
		c = r
		goto a
	}
	goto b
h:
	H = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630306, 3)
	a = m.M
	if H == 0 {
		goto m
	}
	c = 1
	goto a
i:
	x = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19600492, 7)
	a = m.M
	if x != 0 {
		c = 1
		goto a
	}
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776222, 2)
	a = m.M
	if y != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19616605, 12)
	a = m.M
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	B = Fn8678(m, b+20, 19600492, 7, b+4, 4697)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if n != l {
		goto c
	}
	if k&1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if C&128 != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630533, 2)
	a = m.M
	if G == 0 {
		goto b
	}
	c = 1
	goto a
c:
	if (n|k)&1 == 0 {
		goto b
	}
	c = l
	goto a
m:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	o = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	I = Fn9216(m, o, 19600492, 7)
	a = m.M
	if I != 0 {
		c = e
		goto a
	}
	J = Fn9216(m, b+4, 19776222, 2)
	a = m.M
	if J != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	K = Fn9216(m, b+4, 19616605, 12)
	a = m.M
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	N = Fn8678(m, b+40, 19600492, 7, b+36, 4697)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if q != 1 {
		goto d
	}
	if p&1 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if O&128 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630533, 2)
	a = m.M
	if S != 0 {
		c = e
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630309, 2)
	a = m.M
	if aa == 0 {
		goto b
	}
	c = 1
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19774971, 1)
	a = m.M
	if W != 0 {
		c = e
		goto a
	}
	goto e
d:
	if q != 0 {
		c = e
		goto a
	}
	if p&1 == 0 {
		goto e
	}
	c = e
	goto a
f:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aD&128 != 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, 19630533, 2)
	a = m.M
	c = aH
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = Fn9162(m, ay, az, aA, aB)
	a = m.M
	if aC != 0 {
		c = 1
		goto a
	}
	goto f
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aN
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(i)
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + s
	as = Fn9216(m, b+20, 20110390, s)
	a = m.M
	if as != 0 {
		c = i
		goto a
	}
	at = Fn9216(m, b+20, 19776222, 2)
	a = m.M
	if at != 0 {
		c = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = Fn9162(m, au, av, b+20, 19630584)
	a = m.M
	if aw != 0 {
		c = i
		goto a
	}
	ax = Fn9216(m, b+20, 19630309, 2)
	a = m.M
	if ax == 0 {
		goto f
	}
	c = 1
	goto a
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 20110390, 4)
	a = m.M
	if an != 0 {
		c = 1
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19776222, 2)
	a = m.M
	if ar == 0 {
		goto p
	}
	c = 1
	goto a
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, 19774971, 1)
	a = m.M
	c = aL
	goto a
}
func Fn9507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, bP, b, d, c, aZ, aK, a0, bQ, o, a1, ai, a2, a3, at, a4 int32
	var a5, a6, bR, bS, aj, p, a7, ak, a8, a9, aL, aM, bT, bU, aN, aO int32
	var aP, ba, bb, bc, bd, be, aQ, au, bf, bg, bV, bh, av, bi, bj, bW int32
	var bk, bX, aw, bY, bZ, bl, bm, aR, b0, ax, b1, w, aS, bn, b2, bo int32
	var aT, b3, b4, b5, b6, b7, al, b8, bp, bq, br, b9, e, ca, ay, cb int32
	var bs, bt, am, cc, cd, bu, bv, aU, bw, an, ce, cf, bx, by, cg, az int32
	var ch, ci, bz, bA int32
	var bB, cj, bC, ck, cl, aV, bD, bE, cm, cn, co, cp, aA, aB, ao, ap int64
	var y, z, A, B, C, D, E, aq, ar, q, cq, cr, cs, g, F, G int64
	var H, I, J, K, L, ct, cu, h, r, cv, bF, cw, i, N, O, P int64
	var Q, R, S, T, bG, cx, j, s, bH, bI, cy, k, U, V, W, X int64
	var Y, Z, aa, cz, l, t, bJ, x, as, aC, aD, aE, aF, aG, aH, aI int64
	var u, n, ab, ac, ad, ae, af, ag, ah, f, v, bK, bL, aW, bM, bN int64
	var aJ, bO, aX, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	_ = bS
	aY = 0
	bP = m.G0
	b = bP - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = Fn8949(m, l0, d, c)
	a = m.M
	if aZ == aY {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(aK) < uint32(a0) {
		goto l
	}
	bQ = m.G0
	o = bQ - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aK
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bB | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bB | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19592812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = b9 + aK*36
	ca = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = *(*int32)(unsafe.Add(a, _consts[91]))
	if ca < cb {
		goto m
	}
	Fn8601(m, ay)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[91]))
	if cc < cd {
		goto n
	}
	Fn8601(m, am)
	a = m.M
c:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aU == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + -1
	if bw != 1 {
		goto g
	}
	Fn8865(m, e+12)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if an == 0 {
		goto d
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[91]))
	if ce < cf {
		goto o
	}
	Fn8601(m, an)
	a = m.M
p:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cg
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cI
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[91]))
	if ch < ci {
		goto q
	}
	Fn8601(m, az)
	a = m.M
	goto a
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	aV = (bC + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto r
	}
	if 1 < uint32(c) {
		goto s
	}
	bD = 0
	if c != 1 {
		aA = bD
		aB = bD
		goto f
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	aA = bE
	aB = bE
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	ap = ao ^ aA
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ar = aq ^ aB
	q = (ap<<(uint(y)%64) | ap&z<<(uint(A)%64) | (ap&B<<(uint(C)%64) | ap&D<<(uint(E)%64)) | (int64(uint64(ao)>>(uint(E)%64))&D | int64(uint64(ao)>>(uint(C)%64))&B | (int64(uint64(ao)>>(uint(A)%64))&z | int64(uint64(ao)>>(uint(y)%64))))) * (ar ^ -1)
	cq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	x = base.I64_rotl(q<<(uint(y)%64)|q&z<<(uint(A)%64)|(q&B<<(uint(C)%64)|q&D<<(uint(E)%64))|(int64(uint64(q)>>(uint(E)%64))&D|int64(uint64(q)>>(uint(C)%64))&B|(int64(uint64(q)>>(uint(A)%64))&z|int64(uint64(q)>>(uint(y)%64))))^(cq+aV)^(ar<<(uint(y)%64)|ar&z<<(uint(A)%64)|(ar&B<<(uint(C)%64)|ar&D<<(uint(E)%64))|(int64(uint64(aq)>>(uint(E)%64))&D|int64(uint64(aq)>>(uint(C)%64))&B|(int64(uint64(aq)>>(uint(A)%64))&z|int64(uint64(aq)>>(uint(y)%64)))))*ap, int64(23))
h:
	as = x ^ 255
	aC = 56
	aD = 65280
	aE = 40
	aF = 16711680
	aG = 24
	aH = 4278190080
	aI = 8
	u = (as<<(uint(aC)%64) | as&aD<<(uint(aE)%64) | (as&aF<<(uint(aG)%64) | as&aH<<(uint(aI)%64)) | (int64(uint64(x)>>(uint(aI)%64))&aH | int64(uint64(x)>>(uint(aG)%64))&aF | (int64(uint64(x)>>(uint(aE)%64))&aD | int64(uint64(x)>>(uint(aC)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u<<(uint(aC)%64) | u&aD<<(uint(aE)%64) | (u&aF<<(uint(aG)%64) | u&aH<<(uint(aI)%64)) | (int64(uint64(u)>>(uint(aI)%64))&aH | int64(uint64(u)>>(uint(aG)%64))&aF | (int64(uint64(u)>>(uint(aE)%64))&aD | int64(uint64(u)>>(uint(aC)%64)))) ^ as*3278503208170049880
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = (f<<(uint(ab)%64) | f&ac<<(uint(ad)%64) | (f&ae<<(uint(af)%64) | f&ag<<(uint(ah)%64)) | (int64(uint64(f)>>(uint(ah)%64))&ag | int64(uint64(f)>>(uint(af)%64))&ae | (int64(uint64(f)>>(uint(ad)%64))&ac | int64(uint64(f)>>(uint(ab)%64))))) * (n ^ -1)
	bK = base.I64_rotl((n<<(uint(ab)%64)|n&ac<<(uint(ad)%64)|(n&ae<<(uint(af)%64)|n&ag<<(uint(ah)%64))|(int64(uint64(n)>>(uint(ah)%64))&ag|int64(uint64(n)>>(uint(af)%64))&ae|(int64(uint64(n)>>(uint(ad)%64))&ac|int64(uint64(n)>>(uint(ab)%64)))))*f^(v<<(uint(ab)%64)|v&ac<<(uint(ad)%64)|(v&ae<<(uint(af)%64)|v&ag<<(uint(ah)%64))|(int64(uint64(v)>>(uint(ah)%64))&ag|int64(uint64(v)>>(uint(af)%64))&ae|(int64(uint64(v)>>(uint(ad)%64))&ac|int64(uint64(v)>>(uint(ab)%64))))), f)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR != 0 {
		goto t
	}
	bS = Fn9515(m, l0, l0+16)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = int64(uint64(bK) >> 25)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = 0
	ak = aj & base.I32_wrap_i64(bK)
	a8 = a7
	a9 = a7
	aL = aY
u:
	aW = *(*int64)(unsafe.Add(a, uint32(p+ak)))
	bM = aW ^ bL&127*72340172838076673
	bN = (bM ^ -1) & (bM + -72340172838076673) & -9187201950435737472
	if bN == 0 {
		goto v
	}
	aJ = bN
w:
	aM = p - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aJ)))>>3)+ak)&aj<<4
	bT = *(*int32)(unsafe.Add(a, uint32(aM+-8)))
	if c != bT {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aM+-12)))
	aN = 0
	if c == aN {
		aQ = aN
		goto i
	}
	aO = d
	aP = bU
	ba = c
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bb != bc {
		goto z
	}
	bd = 1
	be = ba + -1
	if be != 0 {
		aO = aO + bd
		aP = aP + bd
		ba = be
		goto y
	}
	aQ = aN
i:
	if aQ == 0 {
		goto A
	}
x:
	bO = (aJ + -1) & aJ
	if bO != 0 {
		aJ = bO
		goto w
	}
v:
	aX = aW & -9187201950435737472
	if a8 == 1 {
		au = aL
		goto B
	}
	if aX == 0 {
		goto C
	}
	au = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aX)))>>3) + ak) & aj
B:
	if aX&(aW<<1) != 0 {
		goto D
	}
	bp = 1
	bq = au
E:
	br = a9 + 8
	ak = (br + ak) & aj
	a8 = bp
	a9 = br
	aL = bq
	goto u
r:
	if 16 < uint32(c) {
		goto F
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)))
	cs = *(*int64)(unsafe.Add(a, uint32(d)))
	g = cr ^ cs
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	ct = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	h = ct ^ cu
	r = (g<<(uint(F)%64) | g&G<<(uint(H)%64) | (g&I<<(uint(J)%64) | g&K<<(uint(L)%64)) | (int64(uint64(g)>>(uint(L)%64))&K | int64(uint64(g)>>(uint(J)%64))&I | (int64(uint64(g)>>(uint(H)%64))&G | int64(uint64(g)>>(uint(F)%64))))) * (h ^ -1)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	x = base.I64_rotl(r<<(uint(F)%64)|r&G<<(uint(H)%64)|(r&I<<(uint(J)%64)|r&K<<(uint(L)%64))|(int64(uint64(r)>>(uint(L)%64))&K|int64(uint64(r)>>(uint(J)%64))&I|(int64(uint64(r)>>(uint(H)%64))&G|int64(uint64(r)>>(uint(F)%64))))^(cv+aV)^(h<<(uint(F)%64)|h&G<<(uint(H)%64)|(h&I<<(uint(J)%64)|h&K<<(uint(L)%64))|(int64(uint64(h)>>(uint(L)%64))&K|int64(uint64(h)>>(uint(J)%64))&I|(int64(uint64(h)>>(uint(H)%64))&G|int64(uint64(h)>>(uint(F)%64)))))*g, int64(23))
	goto h
s:
	a2 = d + c
	if !(3 < uint32(c)) {
		cm = int64(*(*uint8)(unsafe.Add(a, uint32(a2+-1))))
		cn = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		aA = cn
		aB = cm
		goto f
	}
	co = int64(*(*uint32)(unsafe.Add(a, uint32(a2+-4))))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aA = cp
	aB = co
	goto f
F:
	bF = *(*int64)(unsafe.Add(a, uint32(b)))
	a3 = d + c + -16
	cw = *(*int64)(unsafe.Add(a, uint32(a3)))
	i = bF ^ cw
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	j = bG ^ cx
	s = (i<<(uint(N)%64) | i&O<<(uint(P)%64) | (i&Q<<(uint(R)%64) | i&S<<(uint(T)%64)) | (int64(uint64(i)>>(uint(T)%64))&S | int64(uint64(i)>>(uint(R)%64))&Q | (int64(uint64(i)>>(uint(P)%64))&O | int64(uint64(i)>>(uint(N)%64))))) * (j ^ -1)
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	at = d
	a4 = c
	bI = base.I64_rotl(s<<(uint(N)%64)|s&O<<(uint(P)%64)|(s&Q<<(uint(R)%64)|s&S<<(uint(T)%64))|(int64(uint64(s)>>(uint(T)%64))&S|int64(uint64(s)>>(uint(R)%64))&Q|(int64(uint64(s)>>(uint(P)%64))&O|int64(uint64(s)>>(uint(N)%64))))^(bH+aV)^(j<<(uint(N)%64)|j&O<<(uint(P)%64)|(j&Q<<(uint(R)%64)|j&S<<(uint(T)%64))|(int64(uint64(j)>>(uint(T)%64))&S|int64(uint64(j)>>(uint(R)%64))&Q|(int64(uint64(j)>>(uint(P)%64))&O|int64(uint64(j)>>(uint(N)%64)))))*i, int64(23))
G:
	cy = *(*int64)(unsafe.Add(a, uint32(at)))
	k = bF ^ cy
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	cz = *(*int64)(unsafe.Add(a, uint32(at)+8))
	l = bG ^ cz
	t = (k<<(uint(U)%64) | k&V<<(uint(W)%64) | (k&X<<(uint(Y)%64) | k&Z<<(uint(aa)%64)) | (int64(uint64(k)>>(uint(aa)%64))&Z | int64(uint64(k)>>(uint(Y)%64))&X | (int64(uint64(k)>>(uint(W)%64))&V | int64(uint64(k)>>(uint(U)%64))))) * (l ^ -1)
	bJ = base.I64_rotl(t<<(uint(U)%64)|t&V<<(uint(W)%64)|(t&X<<(uint(Y)%64)|t&Z<<(uint(aa)%64))|(int64(uint64(t)>>(uint(aa)%64))&Z|int64(uint64(t)>>(uint(Y)%64))&X|(int64(uint64(t)>>(uint(W)%64))&V|int64(uint64(t)>>(uint(U)%64))))^(bI+bH)^(l<<(uint(U)%64)|l&V<<(uint(W)%64)|(l&X<<(uint(Y)%64)|l&Z<<(uint(aa)%64))|(int64(uint64(l)>>(uint(aa)%64))&Z|int64(uint64(l)>>(uint(Y)%64))&X|(int64(uint64(l)>>(uint(W)%64))&V|int64(uint64(l)>>(uint(U)%64)))))*k, int64(23))
	a5 = 16
	a6 = a4 + -16
	if uint32(a5) < uint32(a6) {
		at = at + a5
		a4 = a6
		bI = bJ
		goto G
	}
	x = bJ
	goto h
C:
	bp = 0
	bq = aL
	goto E
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aR != b0 {
		goto j
	}
	ax = l0 + 48
	b1 = m.G0
	w = b1 - 16
	m.G0 = w
	aS = 4
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bo = bn << 1
	if uint32(aS) < uint32(bo) {
		goto H
	}
	aT = aS
I:
	Fn8635(m, w+aS, bn, b2, aT, 4, 36)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b3 != 1 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, b4, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(aM+-4))) = a1
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[91]))
	if bY < bZ {
		goto K
	}
	Fn8601(m, ai)
	a = m.M
	goto b
z:
	aQ = bb - bc
	goto i
D:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(p+au))))
	if bf < 0 {
		bh = bf
		av = au
		goto L
	}
	cA = *(*int64)(unsafe.Add(a, uint32(p)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cA&-9187201950435737472))) >> 3)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(p+bg))))
	bh = bV
	av = bg
L:
	bi = base.I32_wrap_i64(bL) & 127
	*(*uint8)(unsafe.Add(a, uint32(p+av))) = uint8(bi)
	bj = -8
	*(*uint8)(unsafe.Add(a, uint32(p+(av+bj)&aj+8))) = uint8(bi)
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW - bh&bk
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bX + bk
	aw = p - av<<4
	*(*int32)(unsafe.Add(a, uint32(aw+-16))) = ai
	*(*int32)(unsafe.Add(a, uint32(aw+-12))) = d
	*(*int32)(unsafe.Add(a, uint32(aw+bj))) = c
	*(*int32)(unsafe.Add(a, uint32(aw+-4))) = a1
	goto b
K:
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm
	if bm != 0 {
		goto b
	}
	Fn2144(m, ai)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aR + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = b7 + aR*36
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(al))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = cE
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = b8
	goto a
H:
	aT = bo
	goto I
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aT
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b6
	m.G0 = w + 16
	goto j
m:
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bs {
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt
	if bt != 0 {
		goto e
	}
	Fn2144(m, ay)
	a = m.M
	goto e
n:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bv
	if bv != 0 {
		goto c
	}
	Fn2144(m, am)
	a = m.M
	goto c
d:
	goto p
o:
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = by
	if by != 0 {
		goto d
	}
	Fn2144(m, an)
	a = m.M
	goto d
q:
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bA
	if bA != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, z, az, aA, aB, aC, o, A, I, aD, J, K, L, N, O int32
	var P, aE, B, C, Q, R, S, aF, aG, aH, aI, g, aJ, f, T, aK int32
	var h, U, aL, V, aM, W, X, aN, Y, p, aO, aP, aQ, q, D, aR int32
	var aS, E, Z, aa, r, ab, aT, aU, aV, aW, e, aX, aY, ac, ad, aZ int32
	var s, a0, a1, ae, af, t, ag, l, F, a2, a3, ah, u, a4, a5, a6 int32
	var a7, i, ai, aj, a8, a9, ba, bb, v, ak, bc, al, c, bd, be, G int32
	var bf, d, j, w, am, an, ao, ap, aq, bg, bh, ar, as, bi, bj, bk int32
	var H, x, n, bl, bm, at, y, au, av, bn, k, bo, bp, aw, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, ax int64
	_, _, _ = aD, aM, bq
	ay = m.G0
	b = ay - 176
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[91]))
	if z <= -1 {
		goto m
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = z + 1
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aA == az {
		goto n
	}
	aB = 0
	aC = m.G0
	o = aC - 16
	m.G0 = o
	A = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if A == 1 {
		goto o
	}
	I = A
p:
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(I)
	if A != 1 {
		goto c
	}
	aD = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(J)
	if J == K {
		goto q
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	if N == L {
		goto r
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[97]))
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, _consts[98])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(O)
	B = L
s:
	C = *(*int32)(unsafe.Add(a, uint32(P+B)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	if R != 0 {
		goto f
	}
	Fn2144(m, C)
	a = m.M
f:
	S = B + 4
	if N<<2 != S {
		B = S
		goto s
	}
	if aE == 0 {
		goto c
	}
	Fn12725(m, P)
	a = m.M
c:
	m.G0 = o + 16
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn8626(m, b+96, 19595604, l1, l2, l3, b+12, 1)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if bs != 1 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = aI
	x = aH
	n = aG
g:
	if H != 1 {
		goto u
	}
	if x != 0 {
		goto v
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bm + 88
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = n
	if y == bl {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
b:
	aw = 0
w:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = br + -1
	m.G0 = b + 176
	return aw
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = bk
	x = bj
	n = bi
	goto g
d:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[91]))
	if bg < bh {
		goto x
	}
	Fn8601(m, 20198636)
	a = m.M
e:
	if F != 0 {
		aw = F
		goto w
	}
	goto a
y:
	Fn8570(m, u)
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
A:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	j = b + 64
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bf = m.G0
	d = bf - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 136
	ax = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ax)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ax)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = m.G0
	G = be - 16
	m.G0 = G
	if z != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, G+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = aB
	goto p
r:
	aF = 0
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(aF)
	goto c
q:
	Fn10203(m, o+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto F
	}
	aJ = Fn8714(m, g)
	a = m.M
	if aJ != 0 {
		goto G
	}
	f = b + 96
	T = 0
	aK = m.G0
	h = aK - 48
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	if U == T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	D = T
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.G0 = h + 48
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 1 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	E = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
J:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ab)
	Fn8641(m, b+24, 19929831, 2, b+96)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = aV
	x = aU
	n = aT
	goto g
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = ac + 1
K:
	ad = 0
	Fn9722(m, b+96, ad, aY, ad)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ != 1 {
		goto L
	}
	s = b + 64
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(s))) = bA
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[91]))
	if a0 < a1 {
		goto M
	}
	Fn8601(m, 20198636)
	a = m.M
	goto a
F:
	aW = m.G0
	e = aW - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759420
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aL = *(*int32)(unsafe.Add(a, _consts[99]))
	if aL != 0 {
		goto k
	}
	V = Fn882(m, 16987679, 1)
	a = m.M
	if V == 0 {
		goto k
	}
	aM = 0
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	if W != 0 {
		goto N
	}
	X = V
O:
	*(*int32)(unsafe.Add(a, _consts[99])) = X
k:
	aN = 0
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	if Y == aN {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	D = 0
	goto j
N:
	X = W
	goto O
P:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, _consts[100]))
	if aP == 2 {
		goto R
	}
	Fn8564(m, h+47)
	a = m.M
R:
	aQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if aO == aQ {
		goto S
	}
	Fn8565(m, h+8, p)
	a = m.M
T:
	q = h + 8
	bt = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bw
	D = 1
	goto j
S:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8566(m, h+8)
	a = m.M
	goto T
L:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = 0
	l = Fn3050(m, 19595100, 7, 1, ag, ag)
	a = m.M
	if l == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	F = Fn873(m, l, b+96, -2147483646, 0)
	a = m.M
	if F != 0 {
		goto d
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = a3 + 88
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2
	if u == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a5 == 2 {
		goto U
	}
	a6 = 0
	a7 = m.G0
	i = a7 - 16
	m.G0 = i
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = a6
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 175
	a8 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a8 != 2 {
		goto V
	}
	Fn4273(m, aj)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = ai
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if ba == a9 {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 16
U:
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	if a4 == bb {
		goto y
	}
	v = b + 64
	ak = 0
	bc = m.G0
	al = 48
	c = bc - al
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ak)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bd)
	Fn11411(m, c+36, c+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	m.G0 = c + al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	goto d
M:
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	goto a
V:
	Fn11406(m, i+4)
	a = m.M
	goto l
E:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(am)
	goto W
x:
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = as
	if as != 0 {
		goto e
	}
	Fn2144(m, 20198636)
	a = m.M
	goto e
v:
	bo = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, x, bo, bp)
	a = m.M
	goto b
u:
	bn = m.G0
	k = bn - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(k))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(k)
	Fn8594(m, 16780778, k+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, bH, b, bI, x, aF, aS, aG, c, d, aT, aU, ap, aV, aW, aX int32
	var aH, aq, aY, aZ, a0, ar, y, bJ, bK, aI, aJ, aK, a1, a2, a3, a4 int32
	var a5, aL, a6, bL, bM, a7, bN, bO, a8, bP, f, as, at, aM, a9, aN int32
	var ba, bb, bc, bd, bQ, au, be, bf, bR, bg, z, bh, bS, g, v, bi int32
	var bj, aO, bk, bT, bl, bU, bm, bV, bW, bX, bY, aP, bn, bo, bp, bZ int32
	var b0 int32
	var b1, bq, b2, b3, aQ, br, bs, b4, b5, b6, b7, av, aw, ak, al, A int64
	var B, C, D, E, F, G, am, an, p, b8, b9, ca, h, H, I, J int64
	var K, L, N, O, cb, cc, i, q, cd, bt, ce, j, P, Q, R, S int64
	var T, U, V, bu, cf, k, r, bv, bw, cg, l, W, X, Y, Z, aa int64
	var ab, ac, ch, n, s, bx, w, ao, ax, ay, az, aA, aB, aC, aD, t int64
	var o, ad, ae, af, ag, ah, ai, aj, e, u, by, bz, aR, bA, bB, aE int64
	var bC, ci, bD, cj, bE, bF, ck, cl, cm int64
	_ = bO
	bG = 0
	bH = m.G0
	b = bH - 32
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, _consts[91]))
	if bI <= bG {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		aG = aF
		goto f
	}
	aS = aF + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	aG = aS
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	aQ = (bq + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto g
	}
	if 1 < uint32(c) {
		goto h
	}
	br = 0
	if c != 1 {
		av = br
		aw = br
		goto b
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = bs
	aw = bs
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	al = ak ^ av
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	an = am ^ aw
	p = (al<<(uint(A)%64) | al&B<<(uint(C)%64) | (al&D<<(uint(E)%64) | al&F<<(uint(G)%64)) | (int64(uint64(ak)>>(uint(G)%64))&F | int64(uint64(ak)>>(uint(E)%64))&D | (int64(uint64(ak)>>(uint(C)%64))&B | int64(uint64(ak)>>(uint(A)%64))))) * (an ^ -1)
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(p<<(uint(A)%64)|p&B<<(uint(C)%64)|(p&D<<(uint(E)%64)|p&F<<(uint(G)%64))|(int64(uint64(p)>>(uint(G)%64))&F|int64(uint64(p)>>(uint(E)%64))&D|(int64(uint64(p)>>(uint(C)%64))&B|int64(uint64(p)>>(uint(A)%64))))^(b8+aQ)^(an<<(uint(A)%64)|an&B<<(uint(C)%64)|(an&D<<(uint(E)%64)|an&F<<(uint(G)%64))|(int64(uint64(am)>>(uint(G)%64))&F|int64(uint64(am)>>(uint(E)%64))&D|(int64(uint64(am)>>(uint(C)%64))&B|int64(uint64(am)>>(uint(A)%64)))))*al, int64(23))
c:
	ao = w ^ 255
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	t = (ao<<(uint(ax)%64) | ao&ay<<(uint(az)%64) | (ao&aA<<(uint(aB)%64) | ao&aC<<(uint(aD)%64)) | (int64(uint64(w)>>(uint(aD)%64))&aC | int64(uint64(w)>>(uint(aB)%64))&aA | (int64(uint64(w)>>(uint(az)%64))&ay | int64(uint64(w)>>(uint(ax)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t<<(uint(ax)%64) | t&ay<<(uint(az)%64) | (t&aA<<(uint(aB)%64) | t&aC<<(uint(aD)%64)) | (int64(uint64(t)>>(uint(aD)%64))&aC | int64(uint64(t)>>(uint(aB)%64))&aA | (int64(uint64(t)>>(uint(az)%64))&ay | int64(uint64(t)>>(uint(ax)%64)))) ^ ao*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = (e<<(uint(ad)%64) | e&ae<<(uint(af)%64) | (e&ag<<(uint(ah)%64) | e&ai<<(uint(aj)%64)) | (int64(uint64(e)>>(uint(aj)%64))&ai | int64(uint64(e)>>(uint(ah)%64))&ag | (int64(uint64(e)>>(uint(af)%64))&ae | int64(uint64(e)>>(uint(ad)%64))))) * (o ^ -1)
	by = base.I64_rotl((o<<(uint(ad)%64)|o&ae<<(uint(af)%64)|(o&ag<<(uint(ah)%64)|o&ai<<(uint(aj)%64))|(int64(uint64(o)>>(uint(aj)%64))&ai|int64(uint64(o)>>(uint(ah)%64))&ag|(int64(uint64(o)>>(uint(af)%64))&ae|int64(uint64(o)>>(uint(ad)%64)))))*e^(u<<(uint(ad)%64)|u&ae<<(uint(af)%64)|(u&ag<<(uint(ah)%64)|u&ai<<(uint(aj)%64))|(int64(uint64(u)>>(uint(aj)%64))&ai|int64(uint64(u)>>(uint(ah)%64))&ag|(int64(uint64(u)>>(uint(af)%64))&ae|int64(uint64(u)>>(uint(ad)%64))))), e)
	bz = int64(uint64(by) >> 25)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = base.I32_wrap_i64(by)
	aZ = aq & aY
	a0 = 0
	ar = aZ
i:
	aR = *(*int64)(unsafe.Add(a, uint32(aH+ar)))
	bA = aR ^ bz&127*72340172838076673
	bB = (bA ^ -1) & (bA + -72340172838076673) & -9187201950435737472
	if bB == 0 {
		goto j
	}
	aE = bB
k:
	y = aH - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aE)))>>3)+ar)&aq<<5
	bJ = *(*int32)(unsafe.Add(a, uint32(y+-24)))
	if bJ != c {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y+-28)))
	aI = 0
	if c == aI {
		aL = aI
		goto d
	}
	aJ = bK
	aK = d
	a1 = c
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if a2 != a3 {
		goto n
	}
	a4 = 1
	a5 = a1 + -1
	if a5 != 0 {
		aJ = aJ + a4
		aK = aK + a4
		a1 = a5
		goto m
	}
	aL = aI
d:
	if aL == 0 {
		goto o
	}
l:
	bC = (aE + -1) & aE
	if bC != 0 {
		aE = bC
		goto k
	}
j:
	if aR&(aR<<1)&-9187201950435737472 != 0 {
		goto p
	}
	a6 = a0 + 8
	a0 = a6
	ar = (ar + a6) & aq
	goto i
e:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 16 < uint32(c) {
		goto q
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)))
	ca = *(*int64)(unsafe.Add(a, uint32(d)))
	h = b9 ^ ca
	H = 56
	I = 65280
	J = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	i = cb ^ cc
	q = (h<<(uint(H)%64) | h&I<<(uint(J)%64) | (h&K<<(uint(L)%64) | h&N<<(uint(O)%64)) | (int64(uint64(h)>>(uint(O)%64))&N | int64(uint64(h)>>(uint(L)%64))&K | (int64(uint64(h)>>(uint(J)%64))&I | int64(uint64(h)>>(uint(H)%64))))) * (i ^ -1)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(q<<(uint(H)%64)|q&I<<(uint(J)%64)|(q&K<<(uint(L)%64)|q&N<<(uint(O)%64))|(int64(uint64(q)>>(uint(O)%64))&N|int64(uint64(q)>>(uint(L)%64))&K|(int64(uint64(q)>>(uint(J)%64))&I|int64(uint64(q)>>(uint(H)%64))))^(cd+aQ)^(i<<(uint(H)%64)|i&I<<(uint(J)%64)|(i&K<<(uint(L)%64)|i&N<<(uint(O)%64))|(int64(uint64(i)>>(uint(O)%64))&N|int64(uint64(i)>>(uint(L)%64))&K|(int64(uint64(i)>>(uint(J)%64))&I|int64(uint64(i)>>(uint(H)%64)))))*h, int64(23))
	goto c
h:
	aT = d + c
	if !(3 < uint32(c)) {
		b4 = int64(*(*uint8)(unsafe.Add(a, uint32(aT+-1))))
		b5 = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		av = b5
		aw = b4
		goto b
	}
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(aT+-4))))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	av = b7
	aw = b6
	goto b
q:
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = d + c + -16
	ce = *(*int64)(unsafe.Add(a, uint32(aU)))
	j = bt ^ ce
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	k = bu ^ cf
	r = (j<<(uint(P)%64) | j&Q<<(uint(R)%64) | (j&S<<(uint(T)%64) | j&U<<(uint(V)%64)) | (int64(uint64(j)>>(uint(V)%64))&U | int64(uint64(j)>>(uint(T)%64))&S | (int64(uint64(j)>>(uint(R)%64))&Q | int64(uint64(j)>>(uint(P)%64))))) * (k ^ -1)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ap = d
	aV = c
	bw = base.I64_rotl(r<<(uint(P)%64)|r&Q<<(uint(R)%64)|(r&S<<(uint(T)%64)|r&U<<(uint(V)%64))|(int64(uint64(r)>>(uint(V)%64))&U|int64(uint64(r)>>(uint(T)%64))&S|(int64(uint64(r)>>(uint(R)%64))&Q|int64(uint64(r)>>(uint(P)%64))))^(bv+aQ)^(k<<(uint(P)%64)|k&Q<<(uint(R)%64)|(k&S<<(uint(T)%64)|k&U<<(uint(V)%64))|(int64(uint64(k)>>(uint(V)%64))&U|int64(uint64(k)>>(uint(T)%64))&S|(int64(uint64(k)>>(uint(R)%64))&Q|int64(uint64(k)>>(uint(P)%64)))))*j, int64(23))
r:
	cg = *(*int64)(unsafe.Add(a, uint32(ap)))
	l = bt ^ cg
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	ch = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	n = bu ^ ch
	s = (l<<(uint(W)%64) | l&X<<(uint(Y)%64) | (l&Z<<(uint(aa)%64) | l&ab<<(uint(ac)%64)) | (int64(uint64(l)>>(uint(ac)%64))&ab | int64(uint64(l)>>(uint(aa)%64))&Z | (int64(uint64(l)>>(uint(Y)%64))&X | int64(uint64(l)>>(uint(W)%64))))) * (n ^ -1)
	bx = base.I64_rotl(s<<(uint(W)%64)|s&X<<(uint(Y)%64)|(s&Z<<(uint(aa)%64)|s&ab<<(uint(ac)%64))|(int64(uint64(s)>>(uint(ac)%64))&ab|int64(uint64(s)>>(uint(aa)%64))&Z|(int64(uint64(s)>>(uint(Y)%64))&X|int64(uint64(s)>>(uint(W)%64))))^(bw+bv)^(n<<(uint(W)%64)|n&X<<(uint(Y)%64)|(n&Z<<(uint(aa)%64)|n&ab<<(uint(ac)%64))|(int64(uint64(n)>>(uint(ac)%64))&ab|int64(uint64(n)>>(uint(aa)%64))&Z|(int64(uint64(n)>>(uint(Y)%64))&X|int64(uint64(n)>>(uint(W)%64)))))*l, int64(23))
	aW = 16
	aX = aV + -16
	if uint32(aW) < uint32(aX) {
		ap = ap + aW
		aV = aX
		bw = bx
		goto r
	}
	w = bx
	goto c
a:
	v = g + -16
	bi = g + -20
	bj = g + -4
	aO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(aO) < 2 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if bk != aO {
		bl = bk
		goto t
	}
	Fn10219(m, bi)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = bT
t:
	bU = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bm = bU + bl*12
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bV
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = cl
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bW + 1
u:
	m.G0 = b + 32
	return
p:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bN != 0 {
		f = aH
		as = aq
		at = aZ
		goto v
	}
	bO = Fn10218(m, l0, l0+16)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bP
	as = a8
	at = a8 & aY
v:
	ci = *(*int64)(unsafe.Add(a, uint32(f+at)))
	bD = ci & -9187201950435737472
	if bD != 0 {
		bF = bD
		ba = at
		goto w
	}
	aM = 8
	a9 = at
x:
	aN = (a9 + aM) & as
	cj = *(*int64)(unsafe.Add(a, uint32(f+aN)))
	bE = cj & -9187201950435737472
	if bE == 0 {
		aM = aM + 8
		a9 = aN
		goto x
	}
	bF = bE
	ba = aN
w:
	bb = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3) + ba) & as
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+bb))))
	if bc < 0 {
		au = bb
		be = bc
		goto y
	}
	ck = *(*int64)(unsafe.Add(a, uint32(f)))
	bd = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ck&-9187201950435737472))) >> 3)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+bd))))
	au = bd
	be = bQ
y:
	bf = base.I32_wrap_i64(bz) & 127
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(bf)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR - be&bg
	*(*uint8)(unsafe.Add(a, uint32(f+(au+-8)&as+8))) = uint8(bf)
	z = f - au<<5
	*(*int32)(unsafe.Add(a, uint32(z+-24))) = c
	*(*int32)(unsafe.Add(a, uint32(z+-28))) = d
	*(*int32)(unsafe.Add(a, uint32(z+-32))) = x
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(z+-4))) = bh
	*(*int32)(unsafe.Add(a, uint32(z+-20))) = bh
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS + bg
	g = z
	goto a
o:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[91]))
	if bL < bM {
		goto z
	}
	Fn8601(m, x)
	a = m.M
	g = y
	goto a
n:
	aL = a2 - a3
	goto d
z:
	if 1073741823 < aG {
		g = y
		goto a
	}
	a7 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		g = y
		goto a
	}
	Fn2144(m, x)
	a = m.M
	g = y
	goto a
s:
	if aO == 1 {
		goto A
	}
	aP = bj
	bn = v
	bo = 0
B:
	bp = bn + bo*12
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bZ
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = cm
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
	goto u
A:
	Fn10219(m, bi)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	aP = v
	bn = bX
	bo = bY
	goto B
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, d, w, af, ag, o, f, ah, g, ai, aj, x, p, ak int32
	var al, am, an, h, y, z, ao, ap, aq, ar, q, A, as, B, c, at int32
	var i, r, C, D, E, s, au, F, G, H, I, av, aw, l, t, J int32
	var K, j, ax, L, ay, k, n, N, u, az, aA, aB, v, O, P, Q int32
	var aC, aD, R, e, S, aE, aF, aG, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, Z, aa, ab, ac, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9 int64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10267(m, b+96, ae+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == -1 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 144
	return
j:
	Fn10422(m, b+96, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn860(m, ah, ag, o, f)
	a = m.M
	if g != 0 {
		goto f
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aj + 88
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if p == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	if al == 2 {
		goto m
	}
	am = 0
	an = m.G0
	h = an - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = am
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
	if ao != 2 {
		goto n
	}
	Fn4273(m, z)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = y
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aq == ap {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
m:
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak == ar {
		goto o
	}
	q = b + 64
	A = 0
	as = m.G0
	B = 48
	c = as - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(at)
	Fn11411(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	m.G0 = c + B
f:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 64
	aP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
q:
	Fn2144(m, d)
	a = m.M
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S == 0 {
		goto r
	}
	Fn10267(m, l0, S+8, b+12, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == -1 {
		goto s
	}
	Fn10424(m, b+96, l0, 19581688, 6)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
s:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	if aF < aG {
		goto t
	}
	Fn8601(m, e)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto a
	}
	goto q
u:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10423(m, b+96)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&32 != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l + 1
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	if l != 0 {
		goto e
	}
	Fn2144(m, 20190240)
	a = m.M
e:
	t = Fn12723(m, 8)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(t))) = 19580784
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto b
l:
	i = b + 64
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, h+4)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = g
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		e = g
		goto c
	}
	Fn2144(m, f)
	a = m.M
	e = g
	goto c
v:
	j = b + 96
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = 0
	ay = m.G0
	k = ay - 48
	m.G0 = k
	n = Fn2567(m, L)
	a = m.M
	if n == L {
		goto x
	}
	N = Fn861(m, ax, n, d)
	a = m.M
	if N == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	O = 0
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	m.G0 = k + 48
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 1 {
		goto A
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ab
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
	goto b
B:
	Fn8570(m, u)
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
y:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[100]))
	if aA == 2 {
		goto D
	}
	Fn8564(m, k+47)
	a = m.M
D:
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	if az == aB {
		goto B
	}
	Fn8565(m, k+8, u)
	a = m.M
E:
	v = k + 8
	aX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	O = 1
	goto z
C:
	Fn8566(m, k+8)
	a = m.M
	goto E
A:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	e = R
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn10443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aM, b, E, Y, F, n, Z, aN, o, p, q, r, aO, aa, s int32
	var aP, c, G, ab, aQ, ac, H, aR, aS, aT, aU, I, aV, aW, j, t int32
	var ad, J, aX, ae, aY, u, aZ, d, K, af, a0, ag, L, a1, a2, a3 int32
	var a4, a5, ah, ai, a6, aj, k, a7, ak, a8, v, a9, e, N, al, ba int32
	var am, O, bb, bc, bd, be, bf, an, bg, ao, l, P, bh, ap, bi, w int32
	var bj, f, Q, aq, bk, ar, R, bl, bm, bn, bo, bp, as, bq, at, i int32
	var x, br, bs, bt, y, bu, g, S, au, bv, av, T, bw, bx, by, bz int32
	var z, aw, U, bA, ax, bB, A, bC, h, V, ay, bD, az, W, bE, bF int32
	var bG, bH, bI, aA, bJ, aB, aC, bK, X, B, aD, C, bL, bM, aE, bN int32
	var aF, aG int32
	var aH, bO, aI, bP, aJ, bQ, aK, bR, bS, aL, bT int64
	_ = br
	D = 0
	aM = m.G0
	b = aM - 128
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = 3600
	F = base.I32_div_s(E, Y)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	n = E - F*Y
	Z = 60
	aN = base.I32_div_s(base.I32_extend16_s(n), Z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_extend16_s(aN)
	o = base.I32_rem_s(E, Z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	if q == D {
		j = D
		t = F
		ad = 4
		goto a
	}
	r = 1
	aO = base.B2i32(q != r)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	if q != r {
		goto m
	}
	aa = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(4606))<<(uint(aH)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4664))<<(uint(aH)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+44, 16777220, b+112)
	a = m.M
	s = b + 32
	aP = m.G0
	c = aP - 16
	m.G0 = c
	G = 4
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = ab << 1
	if uint32(G) < uint32(ac) {
		goto o
	}
	H = G
p:
	Fn12063(m, c+G, ab, aQ, H, 4, 12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR != 1 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if t == 0 {
		k = j
		goto b
	}
	J = 1
	aX = base.B2i32(t != J)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if t != J {
		goto r
	}
	ae = J
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(4606))<<(uint(aI)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4664))<<(uint(aI)%64) | base.I64_extend_i32_u(b+12)
	Fn8591(m, b+56, 16777233, b+112)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != aY {
		ah = ad
		goto c
	}
	u = b + 32
	aZ = m.G0
	d = aZ - 16
	m.G0 = d
	K = 4
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = af << 1
	if uint32(K) < uint32(ag) {
		goto t
	}
	L = K
u:
	Fn12063(m, d+K, af, a0, L, 4, 12)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 != 1 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = 19780195
	goto n
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(I))) = bO
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = r
	t = aW
	ad = I
	goto a
o:
	H = ac
	goto p
q:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aU
	m.G0 = c + 16
	goto w
b:
	if uint32((n+59)&65535) < 119 {
		l = k
		goto d
	}
	a7 = base.B2i32(uint32((n+-120)&65535) < 65476)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	if uint32((n+-120)&65535) < 65476 {
		goto x
	}
	ak = 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	aJ = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(4606))<<(uint(aJ)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4664))<<(uint(aJ)%64) | base.I64_extend_i32_u(b+16)
	Fn8591(m, b+68, 16777242, b+112)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != a8 {
		goto e
	}
	v = b + 32
	a9 = m.G0
	e = a9 - 16
	m.G0 = e
	N = 4
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	am = al << 1
	if uint32(N) < uint32(am) {
		goto z
	}
	O = N
A:
	Fn12063(m, e+N, al, ba, O, 4, 12)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bb != 1 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = 19780195
	goto s
c:
	ai = ah + j*12
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = a6
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bP
	aj = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	k = aj
	goto b
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = a5
	goto c
t:
	L = ag
	goto u
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a4
	m.G0 = d + 16
	goto C
d:
	if o == 0 {
		i = l
		goto f
	}
	P = 1
	bh = base.B2i32(o != P)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if o != P {
		goto D
	}
	ap = P
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(4606))<<(uint(aK)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4664))<<(uint(aK)%64) | base.I64_extend_i32_u(b+20)
	Fn8591(m, b+80, 16777269, b+112)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != bi {
		goto g
	}
	w = b + 32
	bj = m.G0
	f = bj - 16
	m.G0 = f
	Q = 4
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ar = aq << 1
	if uint32(Q) < uint32(ar) {
		goto F
	}
	R = Q
G:
	Fn12063(m, f+Q, aq, bk, R, 4, 12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl != 1 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ak = 19780195
	goto y
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = bf + k*12
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(an))) = bQ
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bg
	ao = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	l = ao
	goto d
z:
	O = am
	goto A
B:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = be
	m.G0 = e + 16
	goto e
f:
	if p != 0 {
		goto I
	}
	if i != 0 {
		aC = i
		goto h
	}
	x = Fn12723(m, 9)
	a = m.M
	if x == 0 {
		goto J
	}
	br = 0
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bs)
	bS = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(x))) = bS
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt != 0 {
		goto i
	}
	y = b + 32
	bu = m.G0
	g = bu - 16
	m.G0 = g
	S = 4
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	av = au << 1
	if uint32(S) < uint32(av) {
		goto K
	}
	T = S
L:
	Fn12063(m, g+S, au, bv, T, 4, 12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != 1 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ap = 19780195
	goto E
g:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = bp + l*12
	bR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(as))) = bR
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bq
	at = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	i = at
	goto f
F:
	R = ar
	goto G
H:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bo
	m.G0 = f + 16
	goto g
J:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8796(m, l0, B, X, 19765556, 5)
	a = m.M
	aD = X
	C = B
N:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if bL != 0 {
		bM = *(*int32)(unsafe.Add(a, uint32(C+4)))
		Fn12726(m, bM)
		a = m.M
	}
	aE = aD + -1
	if aE != 0 {
		aD = aE
		C = C + 12
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bN != 0 {
		Fn12726(m, B)
		a = m.M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, l1)
	a = m.M
k:
	m.G0 = b + 128
	return
h:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = aC
	B = bK
	goto j
I:
	U = 1
	bA = base.B2i32(p != U)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if p != U {
		goto O
	}
	ax = U
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	aL = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(4606))<<(uint(aL)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4664))<<(uint(aL)%64) | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+92, 16777253, b+112)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i != bB {
		goto l
	}
	A = b + 32
	bC = m.G0
	h = bC - 16
	m.G0 = h
	V = 4
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	az = ay << 1
	if uint32(V) < uint32(az) {
		goto Q
	}
	W = V
R:
	Fn12063(m, h+V, ay, bD, W, 4, 12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bE != 1 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bF, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = 9
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	X = 1
	B = z
	goto j
K:
	T = av
	goto L
M:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bz
	m.G0 = g + 16
	goto i
O:
	ax = 19780195
	goto P
l:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = bI + i*12
	bT = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(aA))) = bT
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bJ
	aB = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = aB
	goto h
Q:
	W = az
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bH
	m.G0 = h + 16
	goto l
}
func Fn10471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bu, s, av, aw, bv, c, t, ax, ay, bw, az, aA, u, v, bx, by int32
	var bz, bA, bB, w, bC, aB, bD, bE, bF, x, aC, aD, bG, d, y, aE int32
	var aF, bH, aG, aH, z, A, bI, bJ, bK, bL, bM, B, bN, p, bO, bP int32
	var bQ, C, aI, aJ, bR, e, D, aK, aL, bS, aM, aN, E, F, bT, bU int32
	var bV, bW, bX, G, bY, H, bZ, b0, b1, I, aO, aP, b2, f, J, aQ int32
	var aR, b3, aS, aT, K, L, b4, b5, b6, b7, b8, N, b9, O, ca, cb int32
	var cc, P, aU, aV, cd, g, Q, aW, aX, ce, aY, aZ, R, S, cf, cg int32
	var ch, ci, cj, T, ck, U, cl, cm, cn, V, a0, a1, co, h, W, a2 int32
	var a3, cp, a4, a5, X, Y, cq, cr, cs, ct, cu, Z, cv, aa, cw, cx int32
	var ab, a6, a7, cy, i, ac, a8, a9, cz, ba, bb, ad, ae, cA, cB, cC int32
	var cD, cE, af, cF, r, cG, cH, cI, ag, bc, bd, cJ, j, ah, be, bf int32
	var cK, bg, bh, ai, aj, cL, cM, cN, cO, cP, ak, cQ, o, cR, cS, cT int32
	var al, bi, bj, cU, k, am, bk, bl, cV, bm, bn, an, ao, cW, cX, cY int32
	var cZ, c0, ap, c1, l, c2, c3, c4, aq, bo, bp, c5, n, ar, bq, br int32
	var c6, bs, bt, as, at, c7, c8, c9, da, db, au, dc, q, dd, b int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK int64
	_, _, _, _, _, _, _, _, _, _ = bD, bO, bZ, ca, cl, cw, cG, cR, c2, dd
	switch l0 & 255 {
	default:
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
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 9 < uint32(bu-s) {
		w = s
		goto b
	}
	av = 10
	aw = 1
	bv = m.G0
	c = bv - 16
	m.G0 = c
	t = av + s
	if uint32(av) <= uint32(t) {
		goto u
	}
	ax = 0
	Fn8633(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 0
t:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 36 < uint32(c4-aq) {
		au = aq
		goto c
	}
	bo = 37
	bp = 1
	c5 = m.G0
	n = c5 - 16
	m.G0 = n
	ar = bo + aq
	if uint32(bo) <= uint32(ar) {
		goto v
	}
	bq = 0
	Fn8633(m, bq, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 50 < uint32(cT-al) {
		ap = al
		goto d
	}
	bi = 51
	bj = 1
	cU = m.G0
	k = cU - 16
	m.G0 = k
	am = bi + al
	if uint32(bi) <= uint32(am) {
		goto w
	}
	bk = 0
	Fn8633(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 40 < uint32(cI-ag) {
		ak = ag
		goto e
	}
	bc = 41
	bd = 1
	cJ = m.G0
	j = cJ - 16
	m.G0 = j
	ah = bc + ag
	if uint32(bc) <= uint32(ah) {
		goto x
	}
	be = 0
	Fn8633(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 26 < uint32(cx-ab) {
		af = ab
		goto f
	}
	a6 = 27
	a7 = 1
	cy = m.G0
	i = cy - 16
	m.G0 = i
	ac = a6 + ab
	if uint32(a6) <= uint32(ac) {
		goto y
	}
	a8 = 0
	Fn8633(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 23 < uint32(cn-V) {
		Z = V
		goto g
	}
	a0 = 24
	a1 = 1
	co = m.G0
	h = co - 16
	m.G0 = h
	W = a0 + V
	if uint32(a0) <= uint32(W) {
		goto z
	}
	a2 = 0
	Fn8633(m, a2, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 19 < uint32(cc-P) {
		T = P
		goto h
	}
	aU = 20
	aV = 1
	cd = m.G0
	g = cd - 16
	m.G0 = g
	Q = aU + P
	if uint32(aU) <= uint32(Q) {
		goto A
	}
	aW = 0
	Fn8633(m, aW, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 19 < uint32(b1-I) {
		N = I
		goto i
	}
	aO = 20
	aP = 1
	b2 = m.G0
	f = b2 - 16
	m.G0 = f
	J = aO + I
	if uint32(aO) <= uint32(J) {
		goto B
	}
	aQ = 0
	Fn8633(m, aQ, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 18 < uint32(bQ-C) {
		G = C
		goto j
	}
	aI = 19
	aJ = 1
	bR = m.G0
	e = bR - 16
	m.G0 = e
	D = aI + C
	if uint32(aI) <= uint32(D) {
		goto C
	}
	aK = 0
	Fn8633(m, aK, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 32 < uint32(bF-x) {
		B = x
		goto k
	}
	aC = 33
	aD = 1
	bG = m.G0
	d = bG - 16
	m.G0 = d
	y = aC + x
	if uint32(aC) <= uint32(y) {
		goto D
	}
	aE = 0
	Fn8633(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = bC + w
	bD = 0
	de = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aB))) = de
	bE = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+8)) = uint16(bE)
	b = w + 10
	goto a
E:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = bB
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = 8
	aA = ay << 1
	if uint32(t) < uint32(aA) {
		goto F
	}
	u = t
G:
	if uint32(u) < uint32(az) {
		goto H
	}
	v = u
I:
	Fn8635(m, c+4, ay, bw, v, aw, aw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bx != 1 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, by, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = aA
	goto G
H:
	v = az
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bA
	m.G0 = c + 16
	goto E
k:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = bN + B
	bO = 0
	df = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(p))) = df
	dg = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = di
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(bP)
	b = B + 33
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = bM
	goto k
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = 8
	aH = aF << 1
	if uint32(y) < uint32(aH) {
		goto L
	}
	z = y
M:
	if uint32(z) < uint32(aG) {
		goto N
	}
	A = z
O:
	Fn8635(m, d+4, aF, bH, A, aD, aD)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bI != 1 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, bJ, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = aH
	goto M
N:
	A = aG
	goto O
P:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bL
	m.G0 = d + 16
	goto K
j:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = bY + G
	bZ = 0
	dj = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(H))) = dj
	dk = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = dk
	b0 = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(H)+15)) = b0
	b = G + 19
	goto a
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bX
	goto j
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = 8
	aN = aL << 1
	if uint32(D) < uint32(aN) {
		goto R
	}
	E = D
S:
	if uint32(E) < uint32(aM) {
		goto T
	}
	F = E
U:
	Fn8635(m, e+4, aL, bS, F, aJ, aJ)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bT != 1 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	E = aN
	goto S
T:
	F = aM
	goto U
V:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bW
	m.G0 = e + 16
	goto Q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = b9 + N
	ca = 0
	dl = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(O))) = dl
	dm = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dm
	cb = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cb
	b = N + 20
	goto a
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = b8
	goto i
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = 8
	aT = aR << 1
	if uint32(J) < uint32(aT) {
		goto X
	}
	K = J
Y:
	if uint32(K) < uint32(aS) {
		goto Z
	}
	L = K
aa:
	Fn8635(m, f+4, aR, b3, L, aP, aP)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b4 != 1 {
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, b5, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	K = aT
	goto Y
Z:
	L = aS
	goto aa
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	m.G0 = f + 16
	goto W
h:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = ck + T
	cl = 0
	dn = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(U))) = dn
	do = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = do
	cm = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cm
	b = T + 20
	goto a
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = cj
	goto h
A:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = 8
	aZ = aX << 1
	if uint32(Q) < uint32(aZ) {
		goto ad
	}
	R = Q
ae:
	if uint32(R) < uint32(aY) {
		goto af
	}
	S = R
ag:
	Fn8635(m, g+4, aX, ce, S, aV, aV)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cf != 1 {
		goto ah
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, cg, ch)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	R = aZ
	goto ae
af:
	S = aY
	goto ag
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ci
	m.G0 = g + 16
	goto ac
g:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = cv + Z
	cw = 0
	dp = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dr
	b = Z + 24
	goto a
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = cu
	goto g
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = 8
	a5 = a3 << 1
	if uint32(W) < uint32(a5) {
		goto aj
	}
	X = W
ak:
	if uint32(X) < uint32(a4) {
		goto al
	}
	Y = X
am:
	Fn8635(m, h+4, a3, cp, Y, a1, a1)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cq != 1 {
		goto an
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, cr, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	X = a5
	goto ak
al:
	Y = a4
	goto am
an:
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ct
	m.G0 = h + 16
	goto ai
f:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = cF + af
	cG = 0
	ds = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(r))) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = du
	cH = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(r)+23)) = cH
	b = af + 27
	goto a
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = cE
	goto f
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = 8
	bb = a9 << 1
	if uint32(ac) < uint32(bb) {
		goto ap
	}
	ad = ac
aq:
	if uint32(ad) < uint32(ba) {
		goto ar
	}
	ae = ad
as:
	Fn8635(m, i+4, a9, cz, ae, a7, a7)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cA != 1 {
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ad = bb
	goto aq
ar:
	ae = ba
	goto as
at:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cD
	m.G0 = i + 16
	goto ao
e:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = cQ + ak
	cR = 0
	dv = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(o))) = dv
	dw = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dz
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(o)+40)) = uint8(cS)
	b = ak + 41
	goto a
au:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = cP
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = 8
	bh = bf << 1
	if uint32(ah) < uint32(bh) {
		goto av
	}
	ai = ah
aw:
	if uint32(ai) < uint32(bg) {
		goto ax
	}
	aj = ai
ay:
	Fn8635(m, j+4, bf, cK, aj, bd, bd)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cL != 1 {
		goto az
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, cM, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ai = bh
	goto aw
ax:
	aj = bg
	goto ay
az:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cO
	m.G0 = j + 16
	goto au
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = c1 + ap
	c2 = 0
	dA = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(l))) = dA
	dB = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dF
	c3 = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l)+47)) = c3
	b = ap + 51
	goto a
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = c0
	goto d
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = 8
	bn = bl << 1
	if uint32(am) < uint32(bn) {
		goto aB
	}
	an = am
aC:
	if uint32(an) < uint32(bm) {
		goto aD
	}
	ao = an
aE:
	Fn8635(m, k+4, bl, cV, ao, bj, bj)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cW != 1 {
		goto aF
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, cX, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	an = bn
	goto aC
aD:
	ao = bm
	goto aE
aF:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cZ
	m.G0 = k + 16
	goto aA
c:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = dc + au
	dd = 0
	dG = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(q))) = dG
	dH = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(q)+29)) = dK
	b = au + 37
	goto a
aG:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = db
	goto c
v:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = 8
	bt = br << 1
	if uint32(ar) < uint32(bt) {
		goto aH
	}
	as = ar
aI:
	if uint32(as) < uint32(bs) {
		goto aJ
	}
	at = as
aK:
	Fn8635(m, n+4, br, c6, at, bp, bp)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c7 != 1 {
		goto aL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, c8, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	as = bt
	goto aI
aJ:
	at = bs
	goto aK
aL:
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = da
	m.G0 = n + 16
	goto aG
}
func Fn10526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, d, w, af, ag, o, f, ah, g, ai, aj, x, p, ak int32
	var al, am, an, h, y, z, ao, ap, aq, ar, q, A, as, B, c, at int32
	var i, r, C, D, E, s, au, F, G, H, I, av, aw, l, t, J int32
	var K, j, ax, L, ay, k, n, N, u, az, aA, aB, v, O, P, Q int32
	var aC, aD, R, e, S, aE, aF, aG, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, Z, aa, ab, ac, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9 int64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10249(m, b+96, ae+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == -1 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 144
	return
j:
	Fn10422(m, b+96, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn860(m, ah, ag, o, f)
	a = m.M
	if g != 0 {
		goto f
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aj + 88
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if p == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	if al == 2 {
		goto m
	}
	am = 0
	an = m.G0
	h = an - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = am
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
	if ao != 2 {
		goto n
	}
	Fn4273(m, z)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = y
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aq == ap {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
m:
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak == ar {
		goto o
	}
	q = b + 64
	A = 0
	as = m.G0
	B = 48
	c = as - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(at)
	Fn11411(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	m.G0 = c + B
f:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 64
	aP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
q:
	Fn2144(m, d)
	a = m.M
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S == 0 {
		goto r
	}
	Fn10267(m, l0, S+8, b+12, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == -1 {
		goto s
	}
	Fn10424(m, b+96, l0, 19581688, 6)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
s:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	if aF < aG {
		goto t
	}
	Fn8601(m, e)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto a
	}
	goto q
u:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10423(m, b+96)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&32 != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l + 1
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	if l != 0 {
		goto e
	}
	Fn2144(m, 20190240)
	a = m.M
e:
	t = Fn12723(m, 8)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(t))) = 19580784
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto b
l:
	i = b + 64
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, h+4)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = g
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		e = g
		goto c
	}
	Fn2144(m, f)
	a = m.M
	e = g
	goto c
v:
	j = b + 96
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = 0
	ay = m.G0
	k = ay - 48
	m.G0 = k
	n = Fn2567(m, L)
	a = m.M
	if n == L {
		goto x
	}
	N = Fn861(m, ax, n, d)
	a = m.M
	if N == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	O = 0
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	m.G0 = k + 48
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 1 {
		goto A
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ab
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
	goto b
B:
	Fn8570(m, u)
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
y:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[100]))
	if aA == 2 {
		goto D
	}
	Fn8564(m, k+47)
	a = m.M
D:
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	if az == aB {
		goto B
	}
	Fn8565(m, k+8, u)
	a = m.M
E:
	v = k + 8
	aX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	O = 1
	goto z
C:
	Fn8566(m, k+8)
	a = m.M
	goto E
A:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	e = R
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn10685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, ae, d, w, af, ag, o, f, ah, g, ai, aj, x, p, ak int32
	var al, am, an, h, y, z, ao, ap, aq, ar, q, A, as, B, c, at int32
	var i, r, C, D, E, s, au, F, G, H, I, av, aw, l, t, J int32
	var K, j, ax, L, ay, k, n, N, u, az, aA, aB, v, O, P, Q int32
	var aC, aD, R, e, S, aE, aF, aG, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, Z, aa, ab, ac, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9 int64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10592(m, b+96, ae+8, l2, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == -1 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 144
	return
j:
	Fn10422(m, b+96, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn860(m, ah, ag, o, f)
	a = m.M
	if g != 0 {
		goto f
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aj + 88
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if p == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	if al == 2 {
		goto m
	}
	am = 0
	an = m.G0
	h = an - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = am
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
	if ao != 2 {
		goto n
	}
	Fn4273(m, z)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = y
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aq == ap {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
m:
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak == ar {
		goto o
	}
	q = b + 64
	A = 0
	as = m.G0
	B = 48
	c = as - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(at)
	Fn11411(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	m.G0 = c + B
f:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 64
	aP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
q:
	Fn2144(m, d)
	a = m.M
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S == 0 {
		goto r
	}
	Fn10267(m, l0, S+8, b+12, l4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == -1 {
		goto s
	}
	Fn10424(m, b+96, l0, 19581688, 6)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
s:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	if aF < aG {
		goto t
	}
	Fn8601(m, e)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto a
	}
	goto q
u:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10423(m, b+96)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&32 != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l + 1
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	if l != 0 {
		goto e
	}
	Fn2144(m, 20190240)
	a = m.M
e:
	t = Fn12723(m, 8)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(t))) = 19580784
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto b
l:
	i = b + 64
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, h+4)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = g
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		e = g
		goto c
	}
	Fn2144(m, f)
	a = m.M
	e = g
	goto c
v:
	j = b + 96
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = 0
	ay = m.G0
	k = ay - 48
	m.G0 = k
	n = Fn2567(m, L)
	a = m.M
	if n == L {
		goto x
	}
	N = Fn861(m, ax, n, d)
	a = m.M
	if N == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	O = 0
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	m.G0 = k + 48
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 1 {
		goto A
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ab
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
	goto b
B:
	Fn8570(m, u)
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
y:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[100]))
	if aA == 2 {
		goto D
	}
	Fn8564(m, k+47)
	a = m.M
D:
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	if az == aB {
		goto B
	}
	Fn8565(m, k+8, u)
	a = m.M
E:
	v = k + 8
	aX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	O = 1
	goto z
C:
	Fn8566(m, k+8)
	a = m.M
	goto E
A:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	e = R
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn10757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b7, b, bg, bh, az, bi, bj, bk, aR, aS, bl, b8, b9, ao, aT, o int32
	var bm, ap, bn, bo, aU, z, bp, ca, cb, aV, aW, aX, bq, br, bs, bt int32
	var bu, aY, aA, bv, bw, cc, bx, aB, cd, by, bz, ce, bA, bB, c, cf int32
	var aZ, bC, aq, cg, ar, C, bD, ch, p, a0, e, ci, a1, bE, cj, ck int32
	var cl, cm, aC, a2, bF, a3, a4, a5, cn, co, aD, cp, A, a6, bG, cq int32
	var bH, a7, cr, cs, ct, cu, bI, cv, aE, cw, cx, cy, cz, q, cA, r int32
	var as, aF, bJ, D, bK, cB, s, f, cC, a8, bL, cD, cE, cF, cG, aG int32
	var a9, bM, ba, bb, bc, cH, cI, cJ, at, cK, bN, bO, cL, bP, bQ, bR int32
	var cM, bS, cN, cO, bd, bT, bU, cP, cQ, cR, cS, aH, aI, au, av, E int64
	var F, G, H, I, J, K, aw, ax, t, cT, cU, cV, g, L, N, O int64
	var P, Q, R, S, cW, cX, h, u, cY, bV, cZ, i, T, U, V, W int64
	var X, Y, Z, bW, c0, j, v, bX, bY, c1, k, aa, ab, ac, ad, ae int64
	var af, ag, c2, l, w, bZ, B, ay, aJ, aK, aL, aM, aN, aO, aP, x int64
	var n, ah, ai, aj, ak, al, am, an, d, y, be, b0, b1, aQ, b2, bf int64
	var c3, b3, b4, b5, b6 int64
	_ = b9
	b7 = m.G0
	b = b7 - 32
	m.G0 = b
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	bd = (bS + base.I64_extend_i32_u(l3)) * 6364136223846793005
	if 8 < uint32(l3) {
		goto o
	}
	if 1 < uint32(l3) {
		goto p
	}
	bT = 0
	if l3 != 1 {
		aH = bT
		aI = bT
		goto d
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aH = bU
	aI = bU
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	av = au ^ aH
	E = 56
	F = 65280
	G = 40
	H = 16711680
	I = 24
	J = 4278190080
	K = 8
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ax = aw ^ aI
	t = (av<<(uint(E)%64) | av&F<<(uint(G)%64) | (av&H<<(uint(I)%64) | av&J<<(uint(K)%64)) | (int64(uint64(au)>>(uint(K)%64))&J | int64(uint64(au)>>(uint(I)%64))&H | (int64(uint64(au)>>(uint(G)%64))&F | int64(uint64(au)>>(uint(E)%64))))) * (ax ^ -1)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	B = base.I64_rotl(t<<(uint(E)%64)|t&F<<(uint(G)%64)|(t&H<<(uint(I)%64)|t&J<<(uint(K)%64))|(int64(uint64(t)>>(uint(K)%64))&J|int64(uint64(t)>>(uint(I)%64))&H|(int64(uint64(t)>>(uint(G)%64))&F|int64(uint64(t)>>(uint(E)%64))))^(cT+bd)^(ax<<(uint(E)%64)|ax&F<<(uint(G)%64)|(ax&H<<(uint(I)%64)|ax&J<<(uint(K)%64))|(int64(uint64(aw)>>(uint(K)%64))&J|int64(uint64(aw)>>(uint(I)%64))&H|(int64(uint64(aw)>>(uint(G)%64))&F|int64(uint64(aw)>>(uint(E)%64)))))*av, int64(23))
h:
	ay = B ^ 255
	aJ = 56
	aK = 65280
	aL = 40
	aM = 16711680
	aN = 24
	aO = 4278190080
	aP = 8
	x = (ay<<(uint(aJ)%64) | ay&aK<<(uint(aL)%64) | (ay&aM<<(uint(aN)%64) | ay&aO<<(uint(aP)%64)) | (int64(uint64(B)>>(uint(aP)%64))&aO | int64(uint64(B)>>(uint(aN)%64))&aM | (int64(uint64(B)>>(uint(aL)%64))&aK | int64(uint64(B)>>(uint(aJ)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x<<(uint(aJ)%64) | x&aK<<(uint(aL)%64) | (x&aM<<(uint(aN)%64) | x&aO<<(uint(aP)%64)) | (int64(uint64(x)>>(uint(aP)%64))&aO | int64(uint64(x)>>(uint(aN)%64))&aM | (int64(uint64(x)>>(uint(aL)%64))&aK | int64(uint64(x)>>(uint(aJ)%64)))) ^ ay*3278503208170049880
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = (d<<(uint(ah)%64) | d&ai<<(uint(aj)%64) | (d&ak<<(uint(al)%64) | d&am<<(uint(an)%64)) | (int64(uint64(d)>>(uint(an)%64))&am | int64(uint64(d)>>(uint(al)%64))&ak | (int64(uint64(d)>>(uint(aj)%64))&ai | int64(uint64(d)>>(uint(ah)%64))))) * (n ^ -1)
	aR = base.I32_wrap_i64(base.I64_rotl((n<<(uint(ah)%64)|n&ai<<(uint(aj)%64)|(n&ak<<(uint(al)%64)|n&am<<(uint(an)%64))|(int64(uint64(n)>>(uint(an)%64))&am|int64(uint64(n)>>(uint(al)%64))&ak|(int64(uint64(n)>>(uint(aj)%64))&ai|int64(uint64(n)>>(uint(ah)%64)))))*d^(y<<(uint(ah)%64)|y&ai<<(uint(aj)%64)|(y&ak<<(uint(al)%64)|y&am<<(uint(an)%64))|(int64(uint64(y)>>(uint(an)%64))&am|int64(uint64(y)>>(uint(al)%64))&ak|(int64(uint64(y)>>(uint(aj)%64))&ai|int64(uint64(y)>>(uint(ah)%64))))), d))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b8 != 0 {
		goto q
	}
	b9 = Fn10762(m, l1+44, bl, aS)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aT = int32(uint32(aR) >> 25)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bm = 0
	ap = ao & aR
	bn = bm
	bo = bm
	aU = 0
r:
	be = *(*int64)(unsafe.Add(a, uint32(o+ap)))
	b0 = be ^ base.I64_extend_i32_u(aT)*72340172838076673
	b1 = (b0 ^ -1) & (b0 + -72340172838076673) & -9187201950435737472
	if b1 == 0 {
		goto s
	}
	aQ = b1
t:
	z = *(*int32)(unsafe.Add(a, uint32(o-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aQ)))>>3)+ap)&ao<<2+-4)))
	if uint32(aS) <= uint32(z) {
		goto u
	}
	bp = bl + z*20
	ca = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if l3 != ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	aV = 0
	if l3 == aV {
		aY = aV
		goto i
	}
	aW = l2
	aX = cb
	bq = l3
w:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if br != bs {
		goto x
	}
	bt = 1
	bu = bq + -1
	if bu != 0 {
		aW = aW + bt
		aX = aX + bt
		bq = bu
		goto w
	}
	aY = aV
i:
	if aY == 0 {
		goto y
	}
v:
	b2 = (aQ + -1) & aQ
	if base.B2i32(b2 == 0) == 0 {
		aQ = b2
		goto t
	}
s:
	bf = be & -9187201950435737472
	if bn == 1 {
		aA = aU
		goto z
	}
	if bf == 0 {
		goto A
	}
	aA = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bf)))>>3) + ap) & ao
z:
	if bf&(be<<1) != 0 {
		goto B
	}
	bP = 1
	bQ = aA
C:
	bR = bo + 8
	ap = (bR + ap) & ao
	bn = bP
	bo = bR
	aU = bQ
	goto r
o:
	if 16 < uint32(l3) {
		goto D
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	g = cU ^ cV
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	cW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2+l3+-8)))
	h = cW ^ cX
	u = (g<<(uint(L)%64) | g&N<<(uint(O)%64) | (g&P<<(uint(Q)%64) | g&R<<(uint(S)%64)) | (int64(uint64(g)>>(uint(S)%64))&R | int64(uint64(g)>>(uint(Q)%64))&P | (int64(uint64(g)>>(uint(O)%64))&N | int64(uint64(g)>>(uint(L)%64))))) * (h ^ -1)
	cY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	B = base.I64_rotl(u<<(uint(L)%64)|u&N<<(uint(O)%64)|(u&P<<(uint(Q)%64)|u&R<<(uint(S)%64))|(int64(uint64(u)>>(uint(S)%64))&R|int64(uint64(u)>>(uint(Q)%64))&P|(int64(uint64(u)>>(uint(O)%64))&N|int64(uint64(u)>>(uint(L)%64))))^(cY+bd)^(h<<(uint(L)%64)|h&N<<(uint(O)%64)|(h&P<<(uint(Q)%64)|h&R<<(uint(S)%64))|(int64(uint64(h)>>(uint(S)%64))&R|int64(uint64(h)>>(uint(Q)%64))&P|(int64(uint64(h)>>(uint(O)%64))&N|int64(uint64(h)>>(uint(L)%64)))))*g, int64(23))
	goto h
p:
	bg = l2 + l3
	if !(3 < uint32(l3)) {
		cP = int64(*(*uint8)(unsafe.Add(a, uint32(bg+-1))))
		cQ = int64(*(*uint16)(unsafe.Add(a, uint32(l2))))
		aH = cQ
		aI = cP
		goto d
	}
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(bg+-4))))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aH = cS
	aI = cR
	goto d
D:
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = l2 + l3 + -16
	cZ = *(*int64)(unsafe.Add(a, uint32(bh)))
	i = bV ^ cZ
	T = 56
	U = 65280
	V = 40
	W = 16711680
	X = 24
	Y = 4278190080
	Z = 8
	bW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	j = bW ^ c0
	v = (i<<(uint(T)%64) | i&U<<(uint(V)%64) | (i&W<<(uint(X)%64) | i&Y<<(uint(Z)%64)) | (int64(uint64(i)>>(uint(Z)%64))&Y | int64(uint64(i)>>(uint(X)%64))&W | (int64(uint64(i)>>(uint(V)%64))&U | int64(uint64(i)>>(uint(T)%64))))) * (j ^ -1)
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	az = l2
	bi = l3
	bY = base.I64_rotl(v<<(uint(T)%64)|v&U<<(uint(V)%64)|(v&W<<(uint(X)%64)|v&Y<<(uint(Z)%64))|(int64(uint64(v)>>(uint(Z)%64))&Y|int64(uint64(v)>>(uint(X)%64))&W|(int64(uint64(v)>>(uint(V)%64))&U|int64(uint64(v)>>(uint(T)%64))))^(bX+bd)^(j<<(uint(T)%64)|j&U<<(uint(V)%64)|(j&W<<(uint(X)%64)|j&Y<<(uint(Z)%64))|(int64(uint64(j)>>(uint(Z)%64))&Y|int64(uint64(j)>>(uint(X)%64))&W|(int64(uint64(j)>>(uint(V)%64))&U|int64(uint64(j)>>(uint(T)%64)))))*i, int64(23))
E:
	c1 = *(*int64)(unsafe.Add(a, uint32(az)))
	k = bV ^ c1
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	c2 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	l = bW ^ c2
	w = (k<<(uint(aa)%64) | k&ab<<(uint(ac)%64) | (k&ad<<(uint(ae)%64) | k&af<<(uint(ag)%64)) | (int64(uint64(k)>>(uint(ag)%64))&af | int64(uint64(k)>>(uint(ae)%64))&ad | (int64(uint64(k)>>(uint(ac)%64))&ab | int64(uint64(k)>>(uint(aa)%64))))) * (l ^ -1)
	bZ = base.I64_rotl(w<<(uint(aa)%64)|w&ab<<(uint(ac)%64)|(w&ad<<(uint(ae)%64)|w&af<<(uint(ag)%64))|(int64(uint64(w)>>(uint(ag)%64))&af|int64(uint64(w)>>(uint(ae)%64))&ad|(int64(uint64(w)>>(uint(ac)%64))&ab|int64(uint64(w)>>(uint(aa)%64))))^(bY+bX)^(l<<(uint(aa)%64)|l&ab<<(uint(ac)%64)|(l&ad<<(uint(ae)%64)|l&af<<(uint(ag)%64))|(int64(uint64(l)>>(uint(ag)%64))&af|int64(uint64(l)>>(uint(ae)%64))&ad|(int64(uint64(l)>>(uint(ac)%64))&ab|int64(uint64(l)>>(uint(aa)%64)))))*k, int64(23))
	bj = 16
	bk = bi + -16
	if uint32(bj) < uint32(bk) {
		az = az + bj
		bi = bk
		bY = bZ
		goto E
	}
	B = bZ
	goto h
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO == 0 {
		goto G
	}
	Fn8571(m, bO, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bN)
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	at = cJ + c*20
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(at))) = l2
	bN = bB
	goto j
e:
	aF = 1
	bJ = c + aF
	D = 4
	bK = 20
	cB = m.G0
	s = cB - 16
	m.G0 = s
	b6 = base.I64_extend_i32_u(bK) * base.I64_extend_i32_u(bJ)
	if base.I32_wrap_i64(int64(uint64(b6)>>32)) == 0 {
		goto H
	}
	ba = 0
	bb = aF
	bc = D
k:
	*(*int32)(unsafe.Add(a, uint32(b+bc))) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	m.G0 = s + 16
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if cH == 1 {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cI
	goto a
I:
	cA = m.G0
	r = cA - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	b5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b5 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b5 | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19592796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bP = 0
	bQ = aU
	goto C
u:
	cz = m.G0
	q = cz - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	b4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = b4 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = b4 | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19581440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bI) <= uint32(z) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aE = cv + z*20
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	bN = cw
	goto j
x:
	aY = br - bs
	goto i
B:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(o+aA))))
	if bv < 0 {
		bx = bv
		aB = aA
		goto J
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(o)))
	bw = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c3&-9187201950435737472))) >> 3)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o+bw))))
	bx = cc
	aB = bw
J:
	*(*uint8)(unsafe.Add(a, uint32(o+aB))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(o+(aB+-8)&ao+8))) = uint8(aT)
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	by = 1
	bz = cd - bx&by
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bz
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bA = ce + by
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = bA
	bB = 2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(o-aB<<(uint(bB)%32)+-4))) = c
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c != cf {
		goto a
	}
	aZ = bA + bz
	bC = 107374182
	if uint32(aZ) < uint32(bC) {
		goto K
	}
	aq = bC
L:
	if !(1 < uint32(aq-c)) {
		cg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		as = cg
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aZ) < uint32(c) {
		as = ar
		goto e
	}
	C = 4
	bD = 20
	ch = m.G0
	p = ch - 16
	m.G0 = p
	a0 = 1
	b3 = base.I64_extend_i32_u(bD) * base.I64_extend_i32_u(aq)
	if base.I32_wrap_i64(int64(uint64(b3)>>32)) == 0 {
		goto M
	}
	a3 = 0
	a4 = a0
	a5 = C
l:
	*(*int32)(unsafe.Add(a, uint32(b+a5))) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	m.G0 = p + 16
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	if cn == 1 {
		as = ar
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = co
	if aq != c {
		goto a
	}
	aD = l1 + 32
	cp = m.G0
	A = cp - 16
	m.G0 = A
	a6 = 4
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bH = bG << 1
	if uint32(a6) < uint32(bH) {
		goto N
	}
	a7 = a6
O:
	Fn8635(m, A+a6, bG, cq, a7, 4, 20)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cr != 1 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aq = aZ
	goto L
M:
	e = base.I32_wrap_i64(b3)
	if !(uint32(e) <= 2147483644) {
		a3 = 0
		a4 = a0
		a5 = C
		goto l
	}
	if c == 0 {
		goto Q
	}
	if uint32(C) <= uint32(e) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	ci = Fn12730(m, p+12, 4, e)
	a = m.M
	if ci != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a1 == 0 {
		goto b
	}
	bE = bD * c
	if bE == 0 {
		goto S
	}
	base.MemoryCopy(m, a1, ar, bE)
S:
	Fn12725(m, ar)
	a = m.M
	a2 = a1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	bF = 0
T:
	a3 = e
	a4 = bF
	a5 = 8
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	bF = a0
	goto T
f:
	if aC != 0 {
		a2 = aC
		goto m
	}
	goto b
Q:
	if e != 0 {
		goto U
	}
	a2 = C
	goto m
R:
	cj = Fn12728(m, ar, e)
	a = m.M
	aC = cj
	goto f
U:
	if uint32(C) <= uint32(e) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	ck = Fn12730(m, p+8, 4, e)
	a = m.M
	if ck != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = cl
	goto f
V:
	cm = Fn12722(m, e)
	a = m.M
	aC = cm
	goto f
N:
	a7 = bH
	goto O
P:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cu
	m.G0 = A + 16
	goto a
H:
	f = base.I32_wrap_i64(b6)
	if !(uint32(f) <= 2147483644) {
		ba = 0
		bb = aF
		bc = D
		goto k
	}
	if c == 0 {
		goto W
	}
	if uint32(D) <= uint32(f) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	cC = Fn12730(m, s+12, 4, f)
	a = m.M
	if cC != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a8 == 0 {
		goto c
	}
	bL = bK * c
	if bL == 0 {
		goto Y
	}
	base.MemoryCopy(m, a8, as, bL)
Y:
	Fn12725(m, as)
	a = m.M
	a9 = a8
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	bM = 0
Z:
	ba = f
	bb = bM
	bc = 8
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	bM = aF
	goto Z
g:
	if aG != 0 {
		a9 = aG
		goto n
	}
	goto c
W:
	if f != 0 {
		goto aa
	}
	a9 = D
	goto n
X:
	cD = Fn12728(m, as, f)
	a = m.M
	aG = cD
	goto g
aa:
	if uint32(D) <= uint32(f) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	cE = Fn12730(m, s+8, 4, f)
	a = m.M
	if cE != 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aG = cF
	goto g
ab:
	cG = Fn12722(m, f)
	a = m.M
	aG = cG
	goto g
G:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, p, aJ, f, S, aK, i, aL, w, aM, k, T, U, aN, aO int32
	var V, y, j, W, x, X, l, aP, d, q, Y, Z, I, aQ, aa, r int32
	var aR, aS, aT, z, ab, ac, A, aU, aV, J, s, K, ad, ae, af, ag int32
	var L, aW, aX, aY, N, e, B, ah, aZ, ai, aj, ak, a0, al, am, a1 int32
	var n, a2, C, O, g, an, ao, ap, P, Q, a3, t, aq, ar, as, at int32
	var a4, a5, au, D, a6, a7, a8, a9, u, av, aw, ba, bb, bc, bd, E int32
	var ax, be, ay, c, bf, v, F, az, aA, aB, aC, aD, bg, o, bh, G int32
	var R, h, aE, aF, bi, bj, aG, aH, H, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	aI = m.G0
	b = aI - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ != 2 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
s:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = Fn862(m, aK, f)
	a = m.M
	if i == 0 {
		goto t
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if i == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 20198636 {
		goto v
	}
	Fn10900(m, l0, l1, b+4, l2, l3)
	a = m.M
w:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[91]))
	if bi < bj {
		goto x
	}
	Fn8601(m, i)
	a = m.M
a:
	m.G0 = b + 128
	return
e:
	Fn2144(m, k)
	a = m.M
	goto a
f:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto a
	}
	goto e
t:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = a5 + 88
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	if D == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a7 == 2 {
		goto z
	}
	a8 = 0
	a9 = m.G0
	u = a9 - 16
	m.G0 = u
	av = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = a8
	aw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 127
	ba = *(*int32)(unsafe.Add(a, _consts[100]))
	if ba != 2 {
		goto A
	}
	Fn4273(m, aw)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = av
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if bc == bb {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = u + 16
z:
	bd = *(*int32)(unsafe.Add(a, _consts[101]))
	if a6 == bd {
		goto B
	}
	E = b + 88
	ax = 0
	be = m.G0
	ay = 48
	c = be - ay
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ax)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bf)
	Fn11411(m, c+36, c+47)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = bF
	m.G0 = c + ay
	goto c
r:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	Fn10896(m, b+40, aL, w, aM&1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != -1 {
		bl = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(l0))) = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(U) < 2 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	V = aO
	y = aN
D:
	if y == 0 {
		goto h
	}
	j = b + 52
	W = y * 24
	x = V
	X = y
E:
	l = b + 40
	aP = m.G0
	d = aP - 64
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
F:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	I = Fn1799(m, k, q, d+12)
	a = m.M
	if I < Z {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 0 {
		goto H
	}
	aa = 0
I:
	z = aa
i:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto j
	}
	Fn2144(m, q)
	a = m.M
j:
	if -1 < I {
		goto J
	}
	A = d + 24
	bp = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bs
	L = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	m.G0 = d + 64
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW != 1 {
		goto K
	}
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	aX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = X
	aj = aY
	ak = 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bB
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	goto f
C:
	V = p + 4
	y = U
	goto D
M:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn10900(m, l0, l1, b+40, l2, l3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		t = P
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		t = Q
		goto l
	}
	Fn2144(m, e)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	t = a3
l:
	if B != 0 {
		goto O
	}
	if 1073741823 < t {
		goto b
	}
	aq = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq == 0 {
		goto m
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto a
	}
	goto e
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 == -2 {
		goto P
	}
	Fn10460(m, l0, l1, w)
	a = m.M
Q:
	goto f
G:
	r = Fn4125(m)
	a = m.M
	if r == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, _consts[100]))
	if aS == 2 {
		goto S
	}
	Fn8564(m, d+63)
	a = m.M
S:
	aT = *(*int32)(unsafe.Add(a, _consts[101]))
	if aR == aT {
		goto T
	}
	Fn8565(m, d+24, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	z = r
	goto i
H:
	aa = aQ
	goto I
T:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn8566(m, d+24)
	a = m.M
	z = r
	goto i
J:
	if z == 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	J = aV
	s = z
	K = aU << 4
V:
	if K == 0 {
		goto W
	}
	ad = Fn8993(m, J, s)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	if ad != 0 {
		J = J + 16
		s = ad
		K = K + -16
		goto V
	}
U:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	L = ag
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	L = 0
	goto k
o:
	am = W + -24
	if am != 0 {
		W = am
		x = x + 24
		X = al
		goto E
	}
	goto h
X:
	if B != 2 {
		goto M
	}
	al = B
	goto o
K:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if N == 0 {
		al = N
		goto o
	}
	Fn10251(m, b+40, N)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ah == -1 {
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	bw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	ai = B
	aj = e
	ak = ah
	goto L
P:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if n != 0 {
		goto Y
	}
	O = 1
p:
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto Z
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = an + 1
aa:
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto Q
Z:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	C = Fn12722(m, n)
	a = m.M
	if C == 0 {
		goto ab
	}
	if n == 0 {
		O = C
		goto p
	}
	base.MemoryCopy(m, C, a2, n)
	O = C
	goto p
m:
	Fn2144(m, e)
	a = m.M
	goto b
O:
	if 1073741823 < t {
		goto b
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto b
	}
	goto m
B:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	v = b + 88
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, u+4)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(az)
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H = b + 88
	bG = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bN
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk
	goto a
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg == -2 {
		goto ad
	}
	Fn10460(m, l0, l1, f)
	a = m.M
ae:
	goto w
ad:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if o != 0 {
		goto af
	}
	R = 1
q:
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
ah:
	aF = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto ae
ag:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	G = Fn12722(m, o)
	a = m.M
	if G == 0 {
		goto ai
	}
	if o == 0 {
		R = G
		goto q
	}
	base.MemoryCopy(m, G, bh, o)
	R = G
	goto q
x:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
}
func Fn10864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, d, w, af, ag, o, f, ah, g, ai, aj, x, p, ak int32
	var al, am, an, h, y, z, ao, ap, aq, ar, q, A, as, B, c, at int32
	var i, r, C, D, E, s, au, F, G, H, I, av, aw, l, t, J int32
	var K, j, ax, L, ay, k, n, N, u, az, aA, aB, v, O, P, Q int32
	var aC, aD, R, e, S, aE, aF, aG, T, U, V, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, Z, aa, ab, ac, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9 int64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10252(m, b+96, ae+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == -1 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 144
	return
j:
	Fn10422(m, b+96, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn860(m, ah, ag, o, f)
	a = m.M
	if g != 0 {
		goto f
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aj + 88
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if p == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	if al == 2 {
		goto m
	}
	am = 0
	an = m.G0
	h = an - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = am
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
	if ao != 2 {
		goto n
	}
	Fn4273(m, z)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = y
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aq == ap {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
m:
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak == ar {
		goto o
	}
	q = b + 64
	A = 0
	as = m.G0
	B = 48
	c = as - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(at)
	Fn11411(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	m.G0 = c + B
f:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 64
	aP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
q:
	Fn2144(m, d)
	a = m.M
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S == 0 {
		goto r
	}
	Fn10267(m, l0, S+8, b+12, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == -1 {
		goto s
	}
	Fn10424(m, b+96, l0, 19581688, 6)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
s:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	if aF < aG {
		goto t
	}
	Fn8601(m, e)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto a
	}
	goto q
u:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10423(m, b+96)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&32 != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l + 1
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	if l != 0 {
		goto e
	}
	Fn2144(m, 20190240)
	a = m.M
e:
	t = Fn12723(m, 8)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 79
	*(*int32)(unsafe.Add(a, uint32(t))) = 19580784
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto b
l:
	i = b + 64
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, h+4)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = g
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		e = g
		goto c
	}
	Fn2144(m, f)
	a = m.M
	e = g
	goto c
v:
	j = b + 96
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = 0
	ay = m.G0
	k = ay - 48
	m.G0 = k
	n = Fn2567(m, L)
	a = m.M
	if n == L {
		goto x
	}
	N = Fn861(m, ax, n, d)
	a = m.M
	if N == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	O = 0
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	m.G0 = k + 48
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 1 {
		goto A
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ab
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
	goto b
B:
	Fn8570(m, u)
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
y:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[100]))
	if aA == 2 {
		goto D
	}
	Fn8564(m, k+47)
	a = m.M
D:
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	if az == aB {
		goto B
	}
	Fn8565(m, k+8, u)
	a = m.M
E:
	v = k + 8
	aX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	O = 1
	goto z
C:
	Fn8566(m, k+8)
	a = m.M
	goto E
A:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	e = R
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn10988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, o, as, at, au, av, g, p, I, aw, J, K, L, N, O int32
	var P, ax, q, r, Q, R, S, ay, T, az, aA, U, V, s, t, W int32
	var aB, X, u, h, v, Y, Z, aC, aD, aE, i, aF, c, w, aa, aG int32
	var ab, x, ac, aH, aI, aJ, aK, aL, y, z, ad, f, aM, aN, aO, j int32
	var aP, d, A, ae, aQ, af, B, ag, aR, aS, aT, aU, aV, aW, k, aX int32
	var aY, C, ah, aZ, a0, a1, a2, a3, a4, D, ai, E, aj, F, ak, al int32
	var am, a5, a6, a7, a8, G, l, an, a9, ba, ao, n, ap, aq, bb, bc int32
	var bd, e, H, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	_, _ = aw, be
	ar = m.G0
	b = ar - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if o <= -1 {
		goto j
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = o + 1
	at = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if at == as {
		goto k
	}
	au = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if p == 1 {
		goto l
	}
	I = p
m:
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(I)
	if p != 1 {
		goto a
	}
	aw = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(J)
	if J == K {
		goto n
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	if N == L {
		goto o
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[97]))
	ax = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, _consts[98])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(O)
	q = L
p:
	r = *(*int32)(unsafe.Add(a, uint32(P+q)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	S = q + 4
	if N<<2 != S {
		q = S
		goto p
	}
	if ax == 0 {
		goto a
	}
	Fn12725(m, P)
	a = m.M
a:
	m.G0 = g + 16
k:
	T = l0 + 8
	az = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if az == -1 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = aA + 1
	V = U << 2
	s = Fn12723(m, V)
	a = m.M
	if s == 0 {
		goto r
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	W = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if W == t {
		f = t
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = 0
	u = aB
	h = X
	v = X
	Y = s
	Z = W * 72
s:
	Fn10989(m, b+56, u)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto t
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	D = h
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto v
	}
	E = ai
	aj = D
w:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	if al != 0 {
		goto f
	}
	Fn2144(m, F)
	a = m.M
f:
	am = aj + -1
	if am != 0 {
		E = E + 4
		aj = am
		goto w
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 != 0 {
		Fn12726(m, ai)
		a = m.M
	}
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = a7
	l = a6
	an = a8
y:
	if an != 1 {
		goto z
	}
	if G != 0 {
		goto A
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = ba + 88
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	if n == a9 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	H = 0
g:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = bf + -1
	m.G0 = b + 96
	return H
c:
	Fn9632(m, b+56, b|4, 19581292)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 1 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = a2
	l = a1
	an = a3
	goto y
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto c
D:
	ah = 4
	Fn11121(m, ah, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 4, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G0
	C = aY - 16
	m.G0 = C
	if o != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, C+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	I = au
	goto m
o:
	ay = 0
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(ay)
	goto a
n:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aW == 0 {
		goto F
	}
	k = Fn12723(m, 4)
	a = m.M
	if k == 0 {
		goto D
	}
	Fn10989(m, b+56, T)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX != 1 {
		goto C
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn12726(m, k)
	a = m.M
	goto x
e:
	Fn10989(m, b+56, T)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto G
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	D = f
	goto u
H:
	f = z
	goto e
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != aE {
		y = Y
		goto h
	}
	i = b + 44
	aF = m.G0
	c = aF - 16
	m.G0 = c
	w = 4
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = aa << 1
	if uint32(w) < uint32(ab) {
		goto I
	}
	x = w
J:
	ac = 4
	Fn8635(m, c+w, aa, aG, x, ac, ac)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 1 {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(y+v))) = aD
	z = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ad = Z + -72
	if ad != 0 {
		u = u + 72
		h = z
		v = v + 4
		Y = y
		Z = ad
		goto s
	}
	goto H
L:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = aL
	goto h
I:
	x = ab
	goto J
K:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aK
	m.G0 = c + 16
	goto L
G:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != aO {
		goto i
	}
	j = b + 44
	aP = m.G0
	d = aP - 16
	m.G0 = d
	A = 4
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = ae << 1
	if uint32(A) < uint32(af) {
		goto M
	}
	B = A
N:
	ag = 4
	Fn8635(m, d+A, ae, aQ, B, ag, ag)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aR != 1 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aV+f<<2))) = aN
	bo = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto c
M:
	B = af
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU
	m.G0 = d + 16
	goto i
F:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto c
E:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = a4
	goto g
z:
	bd = m.G0
	e = bd - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, G, bb, bc)
	a = m.M
	H = 0
	goto g
}
func Fn11193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c4, b, c5, n, G, S, aV, c6, bz, T, af, A, w, e, i, ag int32
	var ah, c7, bA, c8, bB, ai, bC, aW, aX, bD, c9, aY, bE, da, aZ, bF int32
	var db, H, o, p, a0, dc, dd, bG, de, df, a1, U, aj, B, x, f int32
	var j, ak, al, dg, bH, dh, bI, am, bJ, a2, a3, bK, di, a4, bL, dj int32
	var a5, bM, dk, I, q, r, E, dl, O, bN, bO, an, a6, a7, a8, bP int32
	var bQ, bR, a9, ao, dm, ap, dn, do, dp, bS, ba, bT, bU, bV, bW, bb int32
	var dq, bX, bY, bZ, b0, bc, dr, b1, ds, b2, dt, aq, V, bd, W, b3 int32
	var X, be, b4, b5, P, b6, b7, ar, as, at, au, b8, b9, ca, cb, cc int32
	var bf, cd, ce, bg, cf, cg, ch, ci, cj, av, ck, cl, cm, cn, co, bh int32
	var aw, du, ax, dv, dw, dx, bi, bj, cp, cq, cr, cs, bk, dy, ct, cu int32
	var ay, Y, az, cv, cw, aA, aB, aC, Z, aD, C, y, g, k, aE, aF int32
	var dz, cx, dA, cy, aG, cz, bl, bm, cA, dB, bn, cB, dC, bo, cC, dD int32
	var J, s, t, bp, cD, cE, Q, K, bq, br, cF, aH, cG, cH, cI, cJ int32
	var F, cK, aI, aJ, dE, c, cL, L, aK, aL, dF, d, aa, ab, R, ac int32
	var cM, cN, aM, aN, cO, bs, aO, bt, cP, cQ, dG, dH, ad, aP, D, z int32
	var h, l, aQ, aR, dI, cR, dJ, cS, aS, cT, bu, bv, cU, dK, bw, cV int32
	var dL, bx, cW, dM, N, u, v, cX, dN, dO, cY, dP, dQ, by, cZ, dR int32
	var dS, ae int32
	var aT, c0, c1, aU, c2, c3 int64
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = c5 + -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S&134217728 == 0 {
		goto D
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if aV != 0 {
		goto E
	}
D:
	if S&268435456 != 0 {
		Y = 0
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
v:
	T = b + 16
	af = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if A == 0 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	e = 0
G:
	i = e + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	ah = base.I32_extend8_s(ag)
	if ah <= -1 {
		goto H
	}
	H = i
k:
	if uint32(H) < uint32(A) {
		e = H
		goto G
	}
	o = H
	p = H
a:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = A - p
	*(*int32)(unsafe.Add(a, uint32(af))) = w + p
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p - o
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = w + o
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == 0 {
		goto w
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	de = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bz, a0, dd)
	a = m.M
	if de != 0 {
		goto w
	}
	if dc == 0 {
		goto v
	}
	df = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bz, 19641948, 3)
	a = m.M
	if df == 0 {
		goto v
	}
w:
	ae = base.B2i32(a0 != 0)
f:
	m.G0 = b + 32
	return ae
e:
	cM = 0
	cN = R - ac
	if uint32(R) < uint32(cN) {
		goto J
	}
	aM = cN
K:
	switch int32(uint32(S)>>29) & 3 {
	default:
		aN = 0
	case 1:
		goto L
	case 2:
		goto M
	}
x:
	cO = S & 2097151
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = cM
N:
	cP = 65535
	if uint32(aN&cP) <= uint32(bt&cP) {
		goto O
	}
	cQ = 1
	dG = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	dH = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, aO, cO)
	a = m.M
	if dH == 0 {
		bt = bt + cQ
		goto N
	}
	ae = cQ
	goto f
u:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if az != 0 {
		goto P
	}
	cv = 0
	aa = cv
	ab = 1
	R = Y
	ac = cv
	goto e
E:
	if S&268435456 != 0 {
		Y = aV
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	a1 = 0
Q:
	U = b + 16
	aj = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if B == 0 {
		goto R
	}
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = 0
S:
	j = f + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	al = base.I32_extend8_s(ak)
	if al <= -1 {
		goto T
	}
	I = j
l:
	if uint32(I) < uint32(B) {
		f = I
		goto S
	}
	q = I
	r = I
b:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = B - r
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + r
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = r - q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = x + q
U:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		aa = n
		ab = G
		R = aV
		ac = a1
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(O) < 16 {
		goto V
	}
	bN = 0
	bO = 3
	an = (E + bO) & -4
	a6 = E - an
	a7 = O + a6
	a8 = a7 & bO
	if E == an {
		b0 = bN
		goto W
	}
	bP = 0
	if 4294967292 < uint32(a6) {
		bT = bP
		bU = bP
		goto X
	}
	bQ = 0
	bR = bQ
	a9 = bQ
Y:
	ao = E + a9
	dm = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	ap = -65
	dn = int32(*(*int8)(unsafe.Add(a, uint32(ao+1))))
	do = int32(*(*int8)(unsafe.Add(a, uint32(ao+2))))
	dp = int32(*(*int8)(unsafe.Add(a, uint32(ao+3))))
	bS = bR + base.B2i32(ap < dm) + base.B2i32(ap < dn) + base.B2i32(ap < do) + base.B2i32(ap < dp)
	ba = a9 + 4
	if ba != 0 {
		bR = bS
		a9 = ba
		goto Y
	}
	bT = bS
	bU = ba
X:
	bV = bT
	bW = a6
	bb = E + bU
Z:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	bX = bV + base.B2i32(-65 < dq)
	bY = 1
	bZ = bW + bY
	if bZ != 0 {
		bV = bX
		bW = bZ
		bb = bb + bY
		goto Z
	}
	b0 = bX
W:
	if a8 == 0 {
		aq = bN
		goto m
	}
	bc = an + a7&2147483644
	dr = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	b1 = base.B2i32(-65 < dr)
	if a8 == 1 {
		aq = b1
		goto m
	}
	ds = int32(*(*int8)(unsafe.Add(a, uint32(bc)+1)))
	b2 = b1 + base.B2i32(-65 < ds)
	if a8 == 2 {
		aq = b2
		goto m
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	aq = b2 + base.B2i32(-65 < dt)
m:
	V = an
	bd = aq + b0
	W = int32(uint32(a7) >> 2)
aa:
	if W == 0 {
		ck = bd
		goto ab
	}
	b3 = 192
	if uint32(W) < uint32(b3) {
		goto ac
	}
	X = b3
ad:
	be = X & 3
	b4 = X << 2
	b5 = b4 & 1008
	if b5 != 0 {
		goto ae
	}
	bf = 0
af:
	cd = 16711935
	ce = int32(uint32((int32(uint32(bf)>>8)&cd+bf&cd)*65537)>>16) + bd
	if be == 0 {
		V = V + b4
		bd = ce
		W = W - X
		goto aa
	}
	bg = V + X&252<<2
	cf = *(*int32)(unsafe.Add(a, uint32(bg)))
	cg = (int32(uint32(cf^-1)>>7) | int32(uint32(cf)>>6)) & 16843009
	if be == 1 {
		av = cg
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ci = (int32(uint32(ch^-1)>>7)|int32(uint32(ch)>>6))&16843009 + cg
	if be == 2 {
		av = ci
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	av = (int32(uint32(cj^-1)>>7)|int32(uint32(cj)>>6))&16843009 + ci
y:
	ck = int32(uint32((int32(uint32(av)>>8)&459007+av&16711935)*65537)>>16) + ce
ab:
	ay = ck
n:
	a1 = a1 + base.B2i32(dl != 0) + ay
	goto Q
F:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto I
H:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[146]))))
	switch c7 + -2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		o = e
		p = i
		goto a
	}
g:
	aZ = e + 2
	if uint32(aZ) < uint32(A) {
		goto aj
	}
	bF = 17063712
ak:
	db = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	if -64 <= db {
		o = e
		p = aZ
		goto a
	}
	H = e + 3
	goto k
o:
	aX = e + 2
	if uint32(aX) < uint32(A) {
		goto al
	}
	bD = 17063712
am:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if -65 < c9 {
		o = e
		p = aX
		goto a
	}
	aY = e + 3
	if uint32(aY) < uint32(A) {
		goto an
	}
	bE = 17063712
ao:
	da = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if -65 < da {
		o = e
		p = aY
		goto a
	}
	H = e + 4
	goto k
ap:
	if -113 < aW {
		o = e
		p = i
		goto a
	}
	goto o
aq:
	if 48 <= uint32((aW+112)&255) {
		o = e
		p = i
		goto a
	}
	goto o
ar:
	if 2 < uint32((ah+15)&255) {
		o = e
		p = i
		goto a
	}
	if -64 <= aW {
		o = e
		p = i
		goto a
	}
	goto o
as:
	if uint32((ah+31)&255) < 12 {
		goto at
	}
	if ah&-2 != -18 {
		o = e
		p = i
		goto a
	}
	if -64 <= ai {
		o = e
		p = i
		goto a
	}
	goto g
au:
	if -97 < ai {
		o = e
		p = i
		goto a
	}
	goto g
av:
	if ai&-32 != -96 {
		o = e
		p = i
		goto a
	}
	goto g
ai:
	if uint32(i) < uint32(A) {
		goto aw
	}
	bC = 17063712
ax:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	switch ag + -240 {
	case 0:
		goto aq
	default:
		goto ar
	case 4:
		goto ap
	}
ah:
	if uint32(i) < uint32(A) {
		goto ay
	}
	bB = 17063712
az:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	switch ag + -224 {
	case 0:
		goto av
	default:
		goto as
	case 13:
		goto au
	}
ag:
	if uint32(i) < uint32(A) {
		goto aA
	}
	bA = 17063712
aB:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	if -64 <= c8 {
		o = e
		p = i
		goto a
	}
	H = e + 2
	goto k
aA:
	bA = w + i
	goto aB
ay:
	bB = w + i
	goto az
aw:
	bC = w + i
	goto ax
at:
	if -64 <= ai {
		o = e
		p = i
		goto a
	}
	goto g
al:
	bD = w + aX
	goto am
an:
	bE = w + aY
	goto ao
aj:
	bF = w + aZ
	goto ak
R:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto U
T:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[146]))))
	switch dg + -2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		q = f
		r = j
		goto b
	}
h:
	a5 = f + 2
	if uint32(a5) < uint32(B) {
		goto aF
	}
	bM = 17063712
aG:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if -64 <= dk {
		q = f
		r = a5
		goto b
	}
	I = f + 3
	goto l
p:
	a3 = f + 2
	if uint32(a3) < uint32(B) {
		goto aH
	}
	bK = 17063712
aI:
	di = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if -65 < di {
		q = f
		r = a3
		goto b
	}
	a4 = f + 3
	if uint32(a4) < uint32(B) {
		goto aJ
	}
	bL = 17063712
aK:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	if -65 < dj {
		q = f
		r = a4
		goto b
	}
	I = f + 4
	goto l
aL:
	if -113 < a2 {
		q = f
		r = j
		goto b
	}
	goto p
aM:
	if 48 <= uint32((a2+112)&255) {
		q = f
		r = j
		goto b
	}
	goto p
aN:
	if 2 < uint32((al+15)&255) {
		q = f
		r = j
		goto b
	}
	if -64 <= a2 {
		q = f
		r = j
		goto b
	}
	goto p
aO:
	if uint32((al+31)&255) < 12 {
		goto aP
	}
	if al&-2 != -18 {
		q = f
		r = j
		goto b
	}
	if -64 <= am {
		q = f
		r = j
		goto b
	}
	goto h
aQ:
	if -97 < am {
		q = f
		r = j
		goto b
	}
	goto h
aR:
	if am&-32 != -96 {
		q = f
		r = j
		goto b
	}
	goto h
aE:
	if uint32(j) < uint32(B) {
		goto aS
	}
	bJ = 17063712
aT:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	switch ak + -240 {
	case 0:
		goto aM
	default:
		goto aN
	case 4:
		goto aL
	}
aD:
	if uint32(j) < uint32(B) {
		goto aU
	}
	bI = 17063712
aV:
	am = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	switch ak + -224 {
	case 0:
		goto aR
	default:
		goto aO
	case 13:
		goto aQ
	}
aC:
	if uint32(j) < uint32(B) {
		goto aW
	}
	bH = 17063712
aX:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	if -64 <= dh {
		q = f
		r = j
		goto b
	}
	I = f + 2
	goto l
aW:
	bH = x + j
	goto aX
aU:
	bI = x + j
	goto aV
aS:
	bJ = x + j
	goto aT
aP:
	if -64 <= am {
		q = f
		r = j
		goto b
	}
	goto h
aH:
	bK = x + a3
	goto aI
aJ:
	bL = x + a4
	goto aK
aF:
	bM = x + a5
	goto aG
V:
	if O != 0 {
		goto aY
	}
	ay = 0
	goto n
ac:
	X = W
	goto ad
ae:
	P = V
	b6 = 0
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ar = -1
	as = 7
	at = 6
	au = 16843009
	b8 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	cb = (int32(uint32(b7^ar)>>(uint(as)%32))|int32(uint32(b7)>>(uint(at)%32)))&au + ((int32(uint32(b8^ar)>>(uint(as)%32))|int32(uint32(b8)>>(uint(at)%32)))&au + ((int32(uint32(b9^ar)>>(uint(as)%32))|int32(uint32(b9)>>(uint(at)%32)))&au + ((int32(uint32(ca^ar)>>(uint(as)%32))|int32(uint32(ca)>>(uint(at)%32)))&au + b6)))
	cc = P + 16
	if cc != V+b5 {
		P = cc
		b6 = cb
		goto aZ
	}
	bf = cb
	goto af
aY:
	cl = O & 3
	cm = 0
	if uint32(O) < 4 {
		cp = cm
		cq = cm
		goto a0
	}
	cn = 0
	co = cn
	bh = cn
a1:
	aw = E + bh
	du = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	ax = -65
	dv = int32(*(*int8)(unsafe.Add(a, uint32(aw+1))))
	dw = int32(*(*int8)(unsafe.Add(a, uint32(aw+2))))
	dx = int32(*(*int8)(unsafe.Add(a, uint32(aw+3))))
	bi = co + base.B2i32(ax < du) + base.B2i32(ax < dv) + base.B2i32(ax < dw) + base.B2i32(ax < dx)
	bj = bh + 4
	if O&12 != bj {
		co = bi
		bh = bj
		goto a1
	}
	if cl == 0 {
		ay = bi
		goto n
	}
	cp = bi
	cq = bj
a0:
	cr = cp
	cs = cl
	bk = E + cq
a2:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ct = cr + base.B2i32(-65 < dy)
	cu = cs + -1
	if cu != 0 {
		cr = ct
		cs = cu
		bk = bk + 1
		goto a2
	}
	ay = ct
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	cw = 0
	aA = cw
	aB = cw
	aC = az
z:
	Z = b + 16
	aD = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if C == 0 {
		goto a3
	}
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	g = 0
a4:
	k = g + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	aF = base.I32_extend8_s(aE)
	if aF <= -1 {
		goto a5
	}
	J = k
q:
	if uint32(J) < uint32(C) {
		g = J
		goto a4
	}
	s = J
	t = J
c:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = C - t
	*(*int32)(unsafe.Add(a, uint32(aD))) = y + t
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t - s
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = y + s
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp == 0 {
		aa = n
		ab = G
		R = Y
		ac = aA
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = aC
	K = bp
	bq = 0
a7:
	if K == bp+cD {
		goto a8
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if br <= -1 {
		goto a9
	}
	aH = K + 1
A:
	cG = aH - K + bq
	cH = Q + -1
	if cH != 0 {
		Q = cH
		K = aH
		bq = cG
		goto a7
	}
	cL = cG
ba:
	L = cL + aB
	if uint32(n) < uint32(L) {
		goto bb
	}
	aa = L
	ab = G
	R = Y
	ac = az
	goto e
bc:
	if uint32(n) < uint32(F) {
		goto bd
	}
	aa = F
	ab = G
	R = Y
	ac = az
	goto e
a3:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto a6
a5:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[146]))))
	switch dz + -2 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
		s = g
		t = k
		goto c
	}
i:
	bo = g + 2
	if uint32(bo) < uint32(C) {
		goto bh
	}
	cC = 17063712
bi:
	dD = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	if -64 <= dD {
		s = g
		t = bo
		goto c
	}
	J = g + 3
	goto q
r:
	bm = g + 2
	if uint32(bm) < uint32(C) {
		goto bj
	}
	cA = 17063712
bk:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	if -65 < dB {
		s = g
		t = bm
		goto c
	}
	bn = g + 3
	if uint32(bn) < uint32(C) {
		goto bl
	}
	cB = 17063712
bm:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	if -65 < dC {
		s = g
		t = bn
		goto c
	}
	J = g + 4
	goto q
bn:
	if -113 < bl {
		s = g
		t = k
		goto c
	}
	goto r
bo:
	if 48 <= uint32((bl+112)&255) {
		s = g
		t = k
		goto c
	}
	goto r
bp:
	if 2 < uint32((aF+15)&255) {
		s = g
		t = k
		goto c
	}
	if -64 <= bl {
		s = g
		t = k
		goto c
	}
	goto r
bq:
	if uint32((aF+31)&255) < 12 {
		goto br
	}
	if aF&-2 != -18 {
		s = g
		t = k
		goto c
	}
	if -64 <= aG {
		s = g
		t = k
		goto c
	}
	goto i
bs:
	if -97 < aG {
		s = g
		t = k
		goto c
	}
	goto i
bt:
	if aG&-32 != -96 {
		s = g
		t = k
		goto c
	}
	goto i
bg:
	if uint32(k) < uint32(C) {
		goto bu
	}
	cz = 17063712
bv:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	switch aE + -240 {
	case 0:
		goto bo
	default:
		goto bp
	case 4:
		goto bn
	}
bf:
	if uint32(k) < uint32(C) {
		goto bw
	}
	cy = 17063712
bx:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	switch aE + -224 {
	case 0:
		goto bt
	default:
		goto bq
	case 13:
		goto bs
	}
be:
	if uint32(k) < uint32(C) {
		goto by
	}
	cx = 17063712
bz:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	if -64 <= dA {
		s = g
		t = k
		goto c
	}
	J = g + 2
	goto q
by:
	cx = y + k
	goto bz
bw:
	cy = y + k
	goto bx
bu:
	cz = y + k
	goto bv
br:
	if -64 <= aG {
		s = g
		t = k
		goto c
	}
	goto i
bj:
	cA = y + bm
	goto bk
bl:
	cB = y + bn
	goto bm
bh:
	cC = y + bo
	goto bi
a8:
	if Q == 0 {
		cL = bq
		goto ba
	}
	cI = cD + aB
	cJ = aC - Q + aA
	if cE == 0 {
		aA = cJ
		aB = cI
		aC = Q
		goto z
	}
	F = cI + cE
	cK = Q + -1
	if cK != 0 {
		aA = cJ + 1
		aB = F
		aC = cK
		goto z
	}
	goto bc
a9:
	if !(4294967264 <= uint32(br)) {
		aH = K + 2
		goto A
	}
	if 4294967279 < uint32(br) {
		goto bA
	}
	cF = 3
bB:
	aH = K + cF
	goto A
bA:
	cF = 4
	goto bB
bd:
	aI = 0
	aJ = 19641968
	dE = m.G0
	c = dE - 32
	m.G0 = c
	if uint32(n) < uint32(aI) {
		goto bC
	}
	if uint32(n) < uint32(F) {
		goto bD
	}
	aT = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aI) <= uint32(F) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	c1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c1 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c1 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	c0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aK = 0
	aL = 19641984
	dF = m.G0
	d = dF - 32
	m.G0 = d
	if uint32(n) < uint32(aK) {
		goto bF
	}
	if uint32(n) < uint32(L) {
		goto bG
	}
	aU = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aK) <= uint32(L) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	c3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c3 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c3 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	c2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c2 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aM = cM
	goto K
M:
	aN = int32(uint32(aM&65534) >> 1)
	goto x
L:
	aN = aM
	goto x
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
B:
	ad = b + 16
	aP = b + 8
	D = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if D == 0 {
		goto bI
	}
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = 0
bJ:
	l = h + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	aR = base.I32_extend8_s(aQ)
	if aR <= -1 {
		goto bK
	}
	N = l
s:
	if uint32(N) < uint32(D) {
		h = N
		goto bJ
	}
	u = N
	v = N
d:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = D - v
	*(*int32)(unsafe.Add(a, uint32(aP))) = z + v
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = v - u
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = z + u
bL:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cX == 0 {
		goto bM
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	dP = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, aO, cX, dO)
	a = m.M
	if dP != 0 {
		goto bN
	}
	if dN == 0 {
		goto B
	}
	dQ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, aO, 19641948, 3)
	a = m.M
	if dQ == 0 {
		goto B
	}
bN:
	ae = 1
	goto f
bM:
	by = 0
bO:
	if uint32(by&65535) < uint32((aM-aN)&65535) {
		goto bP
	}
	ae = 0
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto bL
bK:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146]))))
	switch dI + -2 {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	default:
		u = h
		v = l
		goto d
	}
j:
	bx = h + 2
	if uint32(bx) < uint32(D) {
		goto bT
	}
	cW = 17063712
bU:
	dM = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if -64 <= dM {
		u = h
		v = bx
		goto d
	}
	N = h + 3
	goto s
t:
	bv = h + 2
	if uint32(bv) < uint32(D) {
		goto bV
	}
	cU = 17063712
bW:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	if -65 < dK {
		u = h
		v = bv
		goto d
	}
	bw = h + 3
	if uint32(bw) < uint32(D) {
		goto bX
	}
	cV = 17063712
bY:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	if -65 < dL {
		u = h
		v = bw
		goto d
	}
	N = h + 4
	goto s
bZ:
	if -113 < bu {
		u = h
		v = l
		goto d
	}
	goto t
b0:
	if 48 <= uint32((bu+112)&255) {
		u = h
		v = l
		goto d
	}
	goto t
b1:
	if 2 < uint32((aR+15)&255) {
		u = h
		v = l
		goto d
	}
	if -64 <= bu {
		u = h
		v = l
		goto d
	}
	goto t
b2:
	if uint32((aR+31)&255) < 12 {
		goto b3
	}
	if aR&-2 != -18 {
		u = h
		v = l
		goto d
	}
	if -64 <= aS {
		u = h
		v = l
		goto d
	}
	goto j
b4:
	if -97 < aS {
		u = h
		v = l
		goto d
	}
	goto j
b5:
	if aS&-32 != -96 {
		u = h
		v = l
		goto d
	}
	goto j
bS:
	if uint32(l) < uint32(D) {
		goto b6
	}
	cT = 17063712
b7:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	switch aQ + -240 {
	case 0:
		goto b0
	default:
		goto b1
	case 4:
		goto bZ
	}
bR:
	if uint32(l) < uint32(D) {
		goto b8
	}
	cS = 17063712
b9:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	switch aQ + -224 {
	case 0:
		goto b5
	default:
		goto b2
	case 13:
		goto b4
	}
bQ:
	if uint32(l) < uint32(D) {
		goto ca
	}
	cR = 17063712
cb:
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	if -64 <= dJ {
		u = h
		v = l
		goto d
	}
	N = h + 2
	goto s
ca:
	cR = z + l
	goto cb
b8:
	cS = z + l
	goto b9
b6:
	cT = z + l
	goto b7
b3:
	if -64 <= aS {
		u = h
		v = l
		goto d
	}
	goto j
bV:
	cU = z + bv
	goto bW
bX:
	cV = z + bw
	goto bY
bT:
	cW = z + bx
	goto bU
C:
	ae = cZ
	goto f
bP:
	cZ = 1
	dR = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, aO, cO)
	a = m.M
	if dS == 0 {
		by = by + cZ
		goto bO
	}
	goto C
	goto C
}
func Fn11239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ba, c, x, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, n, y, bb, ah, bc, z, ai, aj, o, bd, s, be int32
	var j, bf, p, bg, ak, t, q, r, A, al, am, an, ao, B, ap, C int32
	var aq, F, G, H, k, l, I, bh, D, u, bi, bj, b, d, f, J int32
	var ar, i, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, bk, g, e, h, K, aZ, E, a0, bl, v, a1, a2, a3 int32
	var L, bm, bn, N, bo, bp, w, a4, a5, a6, O, bq, br, bs, a7, P int32
	var a8, bt, a9 int32
	_, _ = bb, bf
	ba = m.G0
	c = ba - 96
	m.G0 = c
	x = l0 + 72
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = 17
	bb = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		goto l
	}
	ah = y
m:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(n) {
		goto n
	}
	z = n
o:
	if 16 < uint32(ah-z) {
		D = n
		goto f
	}
	if 4294967278 < uint32(z) {
		goto g
	}
	ai = z + 16
	if ai < 0 {
		goto g
	}
	aj = c + 8
	o = int32(1) << (uint(32-base.I32_clz(ai)) % 32)
	bd = m.G0
	s = bd - 16
	m.G0 = s
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bf = base.B2i32(17 < uint32(j))
	if 17 < uint32(j) {
		goto p
	}
	p = j
q:
	if uint32(o) < uint32(p) {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = l0 + 4
	if 17 < uint32(j) {
		goto s
	}
	t = ak
t:
	if 17 < uint32(j) {
		goto u
	}
	q = 17
v:
	if uint32(o) < 18 {
		goto w
	}
	if j == o {
		F = -1
		goto c
	}
	r = o << 2
	A = 0
	if uint32(o) <= 1073741823 {
		goto x
	}
	k = A
	l = r
b:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	m.G0 = s + 16
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == -1 {
		goto y
	}
	if I != 0 {
		goto z
	}
g:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 96
	return
a:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if h != 0 {
		goto d
	}
	K = e<<2 + 8
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+20+K)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(E) < 18 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 != E {
		N = a0
		goto h
	}
	bl = m.G0
	v = bl - 16
	m.G0 = v
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a1) < 18 {
		a3 = a1
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a2 < 0 {
		goto D
	}
	a3 = a2
C:
	Fn11242(m, v+8, l0, int32(1)<<(uint(32-base.I32_clz(a3))%32))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if L == -1 {
		goto E
	}
	if L != 0 {
		goto F
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11121(m, bk, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 4
	if 18 <= uint32(D) {
		goto G
	}
	b = 17
	d = D
	f = u
	J = x
H:
	if uint32(d) < uint32(b) {
		goto I
	}
	g = d
	e = 0
	h = 0
	goto a
l:
	ah = n
	goto m
n:
	z = bc
	goto o
y:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	D = bh
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = -1
	l = H
	goto b
r:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = be
	goto q
s:
	t = bg
	goto t
u:
	q = j
	goto v
c:
	k = F
	l = q
	goto b
J:
	Fn12725(m, t)
	a = m.M
	F = al
	goto c
x:
	if uint32(r) <= 2147483644 {
		goto K
	}
	k = A
	l = r
	goto b
w:
	al = -1
	if uint32(j) < 18 {
		F = al
		goto c
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = p << 2
	if an == am {
		goto L
	}
	base.MemoryCopy(m, ak, t, an)
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p
	ao = q << 2
	if 1073741823 < uint32(j) {
		goto M
	}
	if uint32(ao) < 2147483645 {
		goto J
	}
M:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	Fn8600(m, 20105300, 43, s+8, 19697296, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if uint32(j) < 18 {
		goto N
	}
	B = q << 2
	if 1073741823 < uint32(j) {
		k = A
		l = B
		goto b
	}
	if 2147483645 <= uint32(B) {
		k = A
		l = B
		goto b
	}
	ap = Fn12728(m, t, r)
	a = m.M
	if ap == 0 {
		goto i
	}
	G = ap
	H = B
	goto e
O:
	aq = p << 2
	if aq == 0 {
		G = C
		H = q
		goto e
	}
	base.MemoryCopy(m, C, t, aq)
	G = C
	H = q
	goto e
i:
	k = 4
	l = r
	goto b
N:
	C = Fn12722(m, r)
	a = m.M
	if C != 0 {
		goto O
	}
	goto i
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = D
	d = bi
	f = bj
	J = u
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(f+d<<2))) = ag
	ar = 1
	i = 0
	as = d + ar
	if as == b {
		g = b
		e = ar
		h = i
		goto a
	}
	at = 2
	*(*int32)(unsafe.Add(a, uint32(f+as<<(uint(at)%32)))) = af
	au = d + at
	if au == b {
		g = b
		e = 2
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+au<<2))) = ae
	av = 3
	aw = d + av
	if aw == b {
		g = b
		e = av
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aw<<2))) = ad
	ax = 4
	ay = d + ax
	if ay == b {
		g = b
		e = ax
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ay<<2))) = ac
	az = 5
	aA = d + az
	if aA == b {
		g = b
		e = az
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aA<<2))) = ab
	aB = 6
	aC = d + aB
	if aC == b {
		g = b
		e = aB
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aC<<2))) = aa
	aD = 7
	aE = d + aD
	if aE == b {
		g = b
		e = aD
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aE<<2))) = Z
	aF = 8
	aG = d + aF
	if aG == b {
		g = b
		e = aF
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aG<<2))) = Y
	aH = 9
	aI = d + aH
	if aI == b {
		g = b
		e = aH
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aI<<2))) = X
	aJ = 10
	aK = d + aJ
	if aK == b {
		g = b
		e = aJ
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aK<<2))) = W
	aL = 11
	aM = d + aL
	if aM == b {
		g = b
		e = aL
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aM<<2))) = V
	aN = 12
	aO = d + aN
	if aO == b {
		g = b
		e = aN
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aO<<2))) = U
	aP = 13
	aQ = d + aP
	if aQ == b {
		g = b
		e = aP
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aQ<<2))) = T
	aR = 14
	aS = d + aR
	if aS == b {
		g = b
		e = aR
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aS<<2))) = S
	aT = 15
	aU = d + aT
	if aU == b {
		g = b
		e = aT
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aU<<2))) = R
	aV = 16
	aW = d + aV
	if aW == b {
		g = b
		e = aV
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aW<<2))) = Q
	aX = 17
	aY = d + aX
	if aY == b {
		g = b
		e = aX
		h = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	goto d
j:
	a9 = K + 4
	if a9 != 76 {
		K = a9
		goto A
	}
	goto d
B:
	if E != 17 {
		a7 = u
		P = x
		a8 = E
		goto k
	}
	bp = m.G0
	w = bp - 16
	m.G0 = w
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a4) < 18 {
		a6 = a4
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a5 < 0 {
		goto Q
	}
	a6 = a5
P:
	Fn11242(m, w+8, l0, int32(1)<<(uint(32-base.I32_clz(a6))%32))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O == -1 {
		goto R
	}
	if O != 0 {
		goto S
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bo+N<<2))) = aZ
	goto j
T:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = bn
	goto h
F:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8571(m, L, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = v + 16
	goto T
k:
	*(*int32)(unsafe.Add(a, uint32(a7+a8<<2))) = aZ
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bt + 1
	goto j
U:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = bs
	P = u
	a8 = br
	goto k
S:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8571(m, O, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = w + 16
	goto U
}
func Fn11545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a5, b, a6, aj, a7, a8, ak, E, a9, al, F, t, ba, bb, bc, bd int32
	var be, q, P, am, bf, an, Q, ao, bg, bh, bi, bj, ap, bk, aq, w int32
	var bl, x, ar, G, R, S, H, as, d, c, e, y, at, I, bm, bn int32
	var f, z, au, bo, g, bp, h, av, aw, bq, i, br, bs, j, bt, bu int32
	var bv, ax, T, U, ay, J, V, bw, az, bx, r, W, aA, X, aB, by int32
	var aC, Y, Z, bz, bA, bB, bC, bD, A, B, aD, aE, aa, aF, aG, ab int32
	var aH, aI, ac, bE, aJ, aK, K, C, u, aL, bF, aM, bG, bH, ad, bI int32
	var aN, bJ, bK, bL, bM, s, ae, aO, bN, aP, af, aQ, bO, bP, bQ, bR int32
	var bS, ag, bT, L, D, N, v, ah, ai, aR, bU, k, O, aS, aT, bV int32
	var l, bW, bX, n, bY, o, bZ, p int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(aj) <= uint32(l1) {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+l1*20)))
	if uint32(a8+-3) < 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(ak) <= uint32(l1) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	al = a9 + l1<<2
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	t = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(t) <= uint32(F) {
		goto m
	}
	if uint32(E) <= uint32(F) {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+F<<2)))
	if bb == l1 {
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if uint32(E) <= uint32(t) {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(bc+t<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = t + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = t
d:
	m.G0 = b + 48
	return
i:
	Fn8594(m, 19774328, 69, 19774364)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bZ = m.G0
	p = bZ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l1
	a4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a4 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a4 | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bY = m.G0
	o = bY - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	a3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a3 | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = a3 | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bX = m.G0
	n = bX - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	a2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a2 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a2 | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	a0 = 32
	aS = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4957))<<(uint(a0)%64) | base.I64_extend_i32_u(b+aS)
	a1 = base.I64_extend_i32_u(int32(4637)) << (uint(a0) % 64)
	aT = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1 | base.I64_extend_i32_u(b+aT)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1 | base.I64_extend_i32_u(b+16)
	bV = m.G0
	l = bV - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 16778853
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + aS
	Fn11145(m, l+aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bd != 0 {
		goto e
	}
	be = m.G0
	q = be - 16
	m.G0 = q
	P = 4
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = am << 1
	if uint32(P) < uint32(an) {
		goto p
	}
	Q = P
q:
	ao = 4
	Fn11529(m, q+P, am, bf, Q, ao, ao)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bg != 1 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l1
	bk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ar = 1
	G = bk
	R = ap
s:
	S = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S
	H = *(*int32)(unsafe.Add(a, uint32(R+S<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if uint32(x) <= uint32(H) {
		aR = H
		goto f
	}
	if uint32(w) < uint32(G) {
		goto t
	}
	as = w
u:
	d = H
	c = S
	e = G
	y = R
v:
	at = bl + d<<2
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(e) <= uint32(I) {
		goto w
	}
	if uint32(w) <= uint32(I) {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aq+I<<2)))
	if bm == d {
		O = e
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq+e<<2))) = d
	if uint32(d) < uint32(x) {
		goto z
	}
	bn = m.G0
	f = bn - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	aU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aU | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto e
p:
	Q = an
	goto q
r:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bj
	m.G0 = q + 16
	goto A
a:
	if c != 0 {
		ar = c
		G = O
		R = y
		goto s
	}
	goto d
f:
	bU = m.G0
	k = bU - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	aZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aZ | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aZ | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = G
	goto u
B:
	aR = v
	goto f
C:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	j = bs + d*20
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bt {
	default:
		O = z
		goto a
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aX = 32
	av = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4957))<<(uint(aX)%64) | base.I64_extend_i32_u(b+av)
	aY = base.I64_extend_i32_u(int32(4637)) << (uint(aX) % 64)
	aw = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY | base.I64_extend_i32_u(b+aw)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY | base.I64_extend_i32_u(b+16)
	bq = m.G0
	i = bq - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 16778853
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + av
	Fn11145(m, i+aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bp = m.G0
	h = bp - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	aW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aW | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aW | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	z = e + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = z
	au = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(d) < uint32(au) {
		goto C
	}
	bo = m.G0
	g = bo - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	aV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aV | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aV | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if uint32(v) < uint32(x) {
		d = v
		c = ah
		e = z
		y = ai
		goto v
	}
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D
	v = L
	ah = D
	ai = N
	goto c
G:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bT
	ah = c
	ai = y
	goto c
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != bL {
		ag = y
		goto g
	}
	bM = m.G0
	s = bM - 16
	m.G0 = s
	ae = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = aO << 1
	if uint32(ae) < uint32(aP) {
		goto H
	}
	af = ae
I:
	aQ = 4
	Fn11529(m, s+ae, aO, bN, af, aQ, aQ)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bO != 1 {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ax == 0 {
		O = z
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = 2
	J = ax << (uint(ay) % 32)
	V = int32(uint32(J+-4) >> (uint(ay) % 32))
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(V) <= uint32(bw-c) {
		A = c
		goto h
	}
	az = 4
	bx = m.G0
	r = bx - 16
	m.G0 = r
	W = V + c
	if uint32(V) <= uint32(W) {
		goto K
	}
	aA = 0
	Fn8633(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bu&l2 == 0 {
		O = z
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bv
	ah = c
	ai = y
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if J == 4 {
		L = U
		D = A
		N = B
		goto b
	}
	aD = T + J
	aE = J + -8
	aa = (int32(uint32(aE)>>2) + 1) & 3
	if aa == 0 {
		aK = aD
		K = A
		goto L
	}
	aF = 2
	aG = aD
	ab = B + A<<(uint(aF)%32)
	aH = aa << (uint(aF) % 32)
M:
	aI = -4
	ac = aG + aI
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bE
	aJ = aH + aI
	if aJ != 0 {
		aG = ac
		ab = ab + 4
		aH = aJ
		goto M
	}
	aK = ac
	K = A + aa
L:
	if uint32(aE) < 12 {
		L = U
		D = K
		N = B
		goto b
	}
	C = aK
	u = B + K<<2
	aL = K
N:
	bF = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	aM = 4
	bG = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	*(*int32)(unsafe.Add(a, uint32(u+aM))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(C+-12)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = bH
	ad = C + -16
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bI
	aN = aL + aM
	if ad != T+4 {
		C = ad
		u = u + 16
		aL = aN
		goto N
	}
	L = U
	D = aN
	N = B
	goto b
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = bD
	goto h
K:
	X = 4
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aC = aB << 1
	if uint32(W) < uint32(aC) {
		goto P
	}
	Y = W
Q:
	if uint32(Y) < uint32(X) {
		goto R
	}
	Z = Y
S:
	Fn11529(m, r+X, aB, by, Z, az, az)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bz != 1 {
		goto T
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Y = aC
	goto Q
R:
	Z = X
	goto S
T:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bC
	m.G0 = r + 16
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(ag+c<<2))) = bJ
	L = bK
	D = c + 1
	N = ag
	goto b
U:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = bS
	goto g
H:
	af = aP
	goto I
J:
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bR
	m.G0 = s + 16
	goto U
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, p, x, V, aX, f, aY, F, y, aZ, as, W, a0, at int32
	var a1, G, a2, q, z, X, a3, g, a4, H, A, a5, au, Y, a6, av int32
	var a7, I, a8, r, B, Z, a9, h, ba, J, C, bb, aw, aa, bc, ax int32
	var bd, K, ab, be, i, ac, ay, n, bf, L, ad, bg, bh, N, ae, O int32
	var d, P, az, aA, s, aB, t, aC, af, bi, aD, aE, aF, ag, aG, ah int32
	var j, ai, bj, aH, bk, Q, bl, u, D, aj, bm, k, bn, R, E, bo int32
	var aI, ak, bp, aJ, bq, S, v, aK, w, aL, al, br, aM, aN, aO, am int32
	var aP, an, l, ao, bs, bt, ap, aQ, o, bu, T, e, bv, bw, bx, by int32
	var bz, U, bA, c, bB, bC, aq, ar, aR, aS int32
	var bD, aT, bE, bF, bG, aU, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8 int64
	aV = m.G0
	b = aV - 160
	m.G0 = b
	aW = m.G0
	p = aW - 16
	m.G0 = p
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	if f == 0 {
		goto d
	}
	if uint32(f) < uint32(x) {
		goto u
	}
	if f == x {
		goto d
	}
v:
	Fn8634(m, V, x, f, x, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	be = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	i = ab + 80
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac != 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	aT = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 0 {
		goto x
	}
	ad = 1
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg != 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn12726(m, bh)
		a = m.M
	}
r:
	m.G0 = b + 160
	return
y:
	if G == 63 {
		goto e
	}
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(a3)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	if g == 0 {
		goto f
	}
	if uint32(g) < uint32(z) {
		goto z
	}
	if g == z {
		goto f
	}
A:
	Fn8634(m, X, z, g, z, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == x {
		goto B
	}
	F = V + f
	y = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if y <= -1 {
		goto C
	}
	G = y & 255
g:
	m.G0 = p + 16
	goto y
u:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(V+f))))
	if aY < -64 {
		goto v
	}
	goto d
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	G = at<<6 | a1&63 | W<<18&1835008
	goto g
B:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(p+4)
	Fn8594(m, 16778016, p+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	as = aZ & 63
	W = y & 31
	if !(4294967263 < uint32(y)) {
		G = W<<6 | as
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	at = as<<6 | a0&63
	if 4294967280 <= uint32(y) {
		goto D
	}
	G = at | W<<12
	goto g
E:
	if I == 42 {
		goto e
	}
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(B) {
		goto F
	}
	if h == B {
		goto h
	}
G:
	Fn8634(m, Z, B, h, B, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g == z {
		goto H
	}
	H = X + g
	A = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if A <= -1 {
		goto I
	}
	I = A & 255
i:
	m.G0 = q + 16
	goto E
z:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(X+g))))
	if a4 < -64 {
		goto A
	}
	goto f
J:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	I = av<<6 | a7&63 | Y<<18&1835008
	goto i
H:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(q+4)
	Fn8594(m, 16778016, q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	au = a5 & 63
	Y = A & 31
	if !(4294967263 < uint32(A)) {
		I = Y<<6 | au
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	av = au<<6 | a6&63
	if 4294967280 <= uint32(A) {
		goto J
	}
	I = av | Y<<12
	goto i
K:
	if K == 43 {
		goto e
	}
	Fn8594(m, 19781508, 161, 19781588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == B {
		goto L
	}
	J = Z + h
	C = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if C <= -1 {
		goto M
	}
	K = C & 255
j:
	m.G0 = r + 16
	goto K
F:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(Z+h))))
	if ba < -64 {
		goto G
	}
	goto h
N:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	K = ax<<6 | bd&63 | aa<<18&1835008
	goto j
L:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(r+4)
	Fn8594(m, 16778016, r+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	aw = bb & 63
	aa = C & 31
	if !(4294967263 < uint32(C)) {
		K = aa<<6 | aw
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	ax = aw<<6 | bc&63
	if 4294967280 <= uint32(C) {
		goto N
	}
	K = ax | aa<<12
	goto j
k:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	Fn11578(m, b+24)
	a = m.M
	if N == 0 {
		goto O
	}
	ar = ae
	aR = N
P:
	Fn11578(m, ar)
	a = m.M
	aS = aR + -1
	if aS != 0 {
		ar = ar + 8
		aR = aS
		goto P
	}
O:
	Fn12726(m, ae)
	a = m.M
	goto r
Q:
	Fn11121(m, 68, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = N
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = ae + N<<3
	d = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	if uint32(P) < 2 {
		goto U
	}
	az = 1
	aA = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+80))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == t {
		Q = aA
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+88))
	af = *(*int32)(unsafe.Add(a, uint32(s)+84))
	bi = Fn11568(m, l1)
	a = m.M
	if bi != 10 {
		goto V
	}
	if af == -1 {
		goto W
	}
	aD = 1
	aE = aD
	aF = af + aD
X:
	ag = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(ag) {
		goto Y
	}
	ah = 1
s:
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = aF
	j = ah + aB
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = j
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto l
	}
	if uint32(j) < uint32(t) {
		goto Z
	}
	if j == t {
		goto l
	}
aa:
	Fn8634(m, ai, t, j, t, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn12723(m, n)
	a = m.M
	if L == 0 {
		goto T
	}
	if n == 0 {
		ad = L
		goto q
	}
	base.MemoryCopy(m, L, bf, n)
	ad = L
	goto q
a:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bI
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bJ
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	bM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bN
	U = Fn12723(m, 8)
	a = m.M
	if U == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	bO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	c = Fn12723(m, 68)
	a = m.M
	if c == 0 {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bB
	bV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O))) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b4
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b5
	goto r
ab:
	e = d + 12
	goto a
ac:
	e = d + 12
	goto a
ad:
	e = d + 48
	goto a
ae:
	e = d + 40
	goto a
af:
	e = d + 88
	goto a
ag:
	e = d + 28
	goto a
ah:
	e = d + 4
	goto a
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	aU = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto ai
	}
	aq = 1
	goto k
m:
	switch P + -2 {
	default:
		goto ah
	case 1, 2, 4:
		e = d
		goto a
	case 3:
		goto ag
	case 5:
		goto af
	case 6:
		goto ae
	case 7:
		goto ad
	case 8:
		goto ac
	case 9:
		goto ab
	}
aj:
	if Q == 0 {
		ap = az
		goto m
	}
	bl = m.G0
	u = bl - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	if k == 0 {
		goto n
	}
	if uint32(k) < uint32(D) {
		goto ak
	}
	if k == D {
		goto n
	}
al:
	Fn8634(m, aj, D, k, D, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aj
W:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aC != -1 {
		aE = aC + 1
		aF = af
		goto X
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if !(2048 <= uint32(ag)) {
		ah = 2
		goto s
	}
	if uint32(ag) < 65536 {
		goto am
	}
	aG = 4
an:
	ah = aG
	goto s
am:
	aG = 3
	goto an
l:
	if j == t {
		Q = aA
		goto b
	}
	aH = 1
	bk = int32(*(*int8)(unsafe.Add(a, uint32(ai+j))))
	if -1 < bk {
		Q = aH
		goto b
	}
	Q = aH
	goto b
Z:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ai+j))))
	if bj < -64 {
		goto aa
	}
	goto l
ao:
	if S != 63 {
		ap = az
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK == w {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+88))
	al = *(*int32)(unsafe.Add(a, uint32(v)+84))
	br = Fn11568(m, l1)
	a = m.M
	if br != 10 {
		goto ap
	}
	if al == -1 {
		goto aq
	}
	aM = 1
	aN = aM
	aO = al + aM
ar:
	am = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(am) {
		goto as
	}
	an = 1
t:
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aO
	l = an + aK
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto o
	}
	if uint32(l) < uint32(w) {
		goto at
	}
	if l == w {
		goto o
	}
au:
	Fn8634(m, ao, w, l, w, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if k == D {
		goto av
	}
	R = aj + k
	E = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if E <= -1 {
		goto aw
	}
	S = E & 255
p:
	m.G0 = u + 16
	goto ao
ak:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(aj+k))))
	if bn < -64 {
		goto al
	}
	goto n
ax:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	S = aJ<<6 | bq&63 | ak<<18&1835008
	goto p
av:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(u+4)
	Fn8594(m, 16778016, u+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	aI = bo & 63
	ak = E & 31
	if !(4294967263 < uint32(E)) {
		S = ak<<6 | aI
		goto p
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	aJ = aI<<6 | bp&63
	if 4294967280 <= uint32(E) {
		goto ax
	}
	S = aJ | ak<<12
	goto p
ay:
	ap = 0
	goto m
c:
	goto ay
aq:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if aL != -1 {
		aN = aL + 1
		aO = al
		goto ar
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if !(2048 <= uint32(am)) {
		an = 2
		goto t
	}
	if uint32(am) < 65536 {
		goto az
	}
	aP = 4
aA:
	an = aP
	goto t
az:
	aP = 3
	goto aA
o:
	if l == w {
		goto c
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ao+l))))
	if -1 < bt {
		goto c
	}
	goto c
at:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(ao+l))))
	if bs < -64 {
		goto au
	}
	goto o
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = Fn12723(m, o)
	a = m.M
	if T == 0 {
		goto S
	}
	if o == 0 {
		aq = T
		goto k
	}
	base.MemoryCopy(m, T, bu, o)
	aq = T
	goto k
}
func Fn11677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bb, b, ai, aj, ak, al, am, an, f, F, ao, g, G, ap, aq, e int32
	var ar, as, r, at, au, av, h, H, aw, ax, ay, i, I, az, j, s int32
	var aA, J, k, aB, bc, bd, t, aC, aD, aE, l, K, aF, aG, n, L int32
	var aH, be, bf, bg, aI, u, aJ, aK, aL, aM, aN, o, N, aO, aP, p int32
	var O, aQ, aR, aS, v, bh, bi, bj, q, c, bk, bl, w, bm, d, P int32
	var aT, bn, aU, Q, bo, bp, bq, br, bs, R, bt int32
	var x, aV, aW, S, T, bu, bv, bw, bx, y, aX, aY, U, V, by, bz int64
	var bA, bB, z, aZ, a0, W, X, bC, bD, bE, bF, A, a1, a2, Y, Z int64
	var bG, bH, bI, bJ, bK, B, a3, a4, aa, ab, bL, bM, bN, bO, C, a5 int64
	var a6, ac, ad, bP, bQ, bR, bS, D, a7, a8, ae, af, bT, bU, bV, bW int64
	var E, a9, ba, ag, ah, bX, bY, bZ, b0, b1, b2 int64
	bb = m.G0
	b = bb - 128
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ai {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4, 5, 7, 8:
		goto b
	case 6:
		goto r
	}
	aj = l0 + 256
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al == 0 {
		goto s
	}
	am = b + 16
	x = 1
	aV = 0
	an = al + -1
	f = an & 127
	if f&64 == 0 {
		goto t
	}
	S = 0
	T = x << (uint(base.I64_extend_i32_u(f+-64)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(am))) = S
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = T
	F = aj + int32(uint32(an&128)>>3)
	bu = *(*int64)(unsafe.Add(a, uint32(F)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = bu | bv
	ao = F + 8
	bw = *(*int64)(unsafe.Add(a, uint32(ao)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bw | bx
s:
	y = 1
	aX = 0
	g = ak & 127
	if g&64 == 0 {
		goto u
	}
	U = 0
	V = y << (uint(base.I64_extend_i32_u(g+-64)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	G = aj + int32(uint32(ak&128)>>3)
	by = *(*int64)(unsafe.Add(a, uint32(G)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = by | bz
	ap = G + 8
	bA = *(*int64)(unsafe.Add(a, uint32(ap)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bA | bB
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	q = 0
	c = bj
a:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bk + q
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if c != bl {
		goto g
	}
	w = l0 + 312
	bm = m.G0
	d = bm - 16
	m.G0 = d
	P = 4
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aU = aT << 1
	if uint32(P) < uint32(aU) {
		goto v
	}
	Q = P
w:
	Fn11529(m, d+P, aT, bn, Q, 4, 20)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bo != 1 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch ai {
	default:
		q = 0
		c = v
		goto a
	case 1:
		goto y
	case 2:
		goto z
	case 4:
		goto A
	}
B:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = l0 + 256
	u = bg + 5
	aJ = aq << 3
C:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if aL == 0 {
		goto D
	}
	aM = b + 48
	D = 1
	a7 = 0
	aN = aL + -1
	o = aN & 127
	if o&64 == 0 {
		goto E
	}
	ae = 0
	af = D << (uint(base.I64_extend_i32_u(o+-64)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(aM))) = ae
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = af
	N = aI + int32(uint32(aN&128)>>3)
	bT = *(*int64)(unsafe.Add(a, uint32(N)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(N))) = bT | bU
	aO = N + 8
	bV = *(*int64)(unsafe.Add(a, uint32(aO)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aO))) = bV | bW
D:
	aP = b + 32
	E = 1
	a9 = 0
	p = aK & 127
	if p&64 == 0 {
		goto F
	}
	ag = 0
	ah = E << (uint(base.I64_extend_i32_u(p+-64)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aP))) = ag
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ah
	O = aI + int32(uint32(aK&128)>>3)
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(O))) = bX | bY
	aQ = 8
	aR = O + aQ
	bZ = *(*int64)(unsafe.Add(a, uint32(aR)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bZ | b0
	aS = aJ + -8
	if aS != 0 {
		u = u + aQ
		aJ = aS
		goto C
	}
	goto b
r:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(bf)
	goto f
q:
	e = l0 + 256
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = base.I32_ctz(ar)
	if uint32(as+-6) < 12 {
		goto G
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	at = int32(1) << (uint(as) % 32)
	if at&3 != 0 {
		goto c
	}
	if at&12 == 0 {
		goto H
	}
	if r&255 == 0 {
		goto I
	}
	au = b + 80
	z = 1
	aZ = 0
	av = r + -1
	h = av & 127
	if h&64 == 0 {
		goto J
	}
	W = 0
	X = z << (uint(base.I64_extend_i32_u(h+-64)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(au))) = W
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = X
	H = e + int32(uint32(av&128)>>3)
	bC = *(*int64)(unsafe.Add(a, uint32(H)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(H))) = bC | bD
	aw = H + 8
	bE = *(*int64)(unsafe.Add(a, uint32(aw)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(aw))) = bE | bF
I:
	ax = 64
	ay = b + ax
	A = 1
	a1 = 0
	i = r & 127
	if i&ax == 0 {
		goto K
	}
	Y = 0
	Z = A << (uint(base.I64_extend_i32_u(i+-64)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(ay))) = Y
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = Z
	I = e + int32(uint32(r&128)>>3)
	bG = *(*int64)(unsafe.Add(a, uint32(I)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(I))) = bG | bH
	az = I + 8
	bI = *(*int64)(unsafe.Add(a, uint32(az)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(az))) = bI | bJ
c:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = be | ar
	goto b
p:
	Fn8594(m, 19779544, 81, 19769136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq != 0 {
		goto B
	}
	goto f
t:
	if f == 0 {
		S = x
		T = aV
		goto d
	}
	aW = base.I64_extend_i32_u(f)
	S = x << (uint(aW) % 64)
	T = int64(uint64(x)>>(uint(base.I64_extend_i32_u(64-f))%64)) | aV<<(uint(aW)%64)
	goto d
u:
	if g == 0 {
		U = y
		V = aX
		goto e
	}
	aY = base.I64_extend_i32_u(g)
	U = y << (uint(aY) % 64)
	V = int64(uint64(y)>>(uint(base.I64_extend_i32_u(64-g))%64)) | aX<<(uint(aY)%64)
	goto e
G:
	j = 0
L:
	s = j & 65535
	aA = 255
	if uint32(aA) < uint32(s) {
		goto M
	}
	J = aA
N:
	k = s
O:
	if J != k {
		goto P
	}
	if uint32(j&65535) < 256 {
		t = 255
		aC = J + 1
		goto l
	}
	Fn8594(m, 19769748, 55, 19769776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bK | 13824
	goto c
J:
	if h == 0 {
		W = z
		X = aZ
		goto j
	}
	a0 = base.I64_extend_i32_u(h)
	W = z << (uint(a0) % 64)
	X = int64(uint64(z)>>(uint(base.I64_extend_i32_u(64-h))%64)) | aZ<<(uint(a0)%64)
	goto j
K:
	if i == 0 {
		Y = A
		Z = a1
		goto k
	}
	a2 = base.I64_extend_i32_u(i)
	Y = A << (uint(a2) % 64)
	Z = int64(uint64(A)>>(uint(base.I64_extend_i32_u(64-i))%64)) | a1<<(uint(a2)%64)
	goto k
M:
	J = s
	goto N
l:
	if j&65535 == 0 {
		goto Q
	}
	aD = b + 112
	B = 1
	a3 = 0
	aE = j + -1
	l = aE & 127
	if l&64 == 0 {
		goto R
	}
	aa = 0
	ab = B << (uint(base.I64_extend_i32_u(l+-64)) % 64)
m:
	*(*int64)(unsafe.Add(a, uint32(aD))) = aa
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = ab
	K = e + int32(uint32(aE&128)>>3)
	bL = *(*int64)(unsafe.Add(a, uint32(K)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(K))) = bL | bM
	aF = K + 8
	bN = *(*int64)(unsafe.Add(a, uint32(aF)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bN | bO
Q:
	aG = b + 96
	C = 1
	a5 = 0
	n = t & 127
	if n&64 == 0 {
		goto S
	}
	ac = 0
	ad = C << (uint(base.I64_extend_i32_u(n+-64)) % 64)
n:
	*(*int64)(unsafe.Add(a, uint32(aG))) = ac
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ad
	L = e + int32(uint32(t&128)>>3)
	bP = *(*int64)(unsafe.Add(a, uint32(L)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(L))) = bP | bQ
	aH = L + 8
	bR = *(*int64)(unsafe.Add(a, uint32(aH)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(aH))) = bR | bS
	if uint32(t&65535) < 255 {
		j = aC
		goto L
	}
	goto c
T:
	t = k
	aC = aB
	goto l
P:
	aB = k + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))))
	if bc == bd {
		k = aB
		goto O
	}
	goto T
R:
	if l == 0 {
		aa = B
		ab = a3
		goto m
	}
	a4 = base.I64_extend_i32_u(l)
	aa = B << (uint(a4) % 64)
	ab = int64(uint64(B)>>(uint(base.I64_extend_i32_u(64-l))%64)) | a3<<(uint(a4)%64)
	goto m
S:
	if n == 0 {
		ac = C
		ad = a5
		goto n
	}
	a6 = base.I64_extend_i32_u(n)
	ac = C << (uint(a6) % 64)
	ad = int64(uint64(C)>>(uint(base.I64_extend_i32_u(64-n))%64)) | a5<<(uint(a6)%64)
	goto n
E:
	if o == 0 {
		ae = D
		af = a7
		goto h
	}
	a8 = base.I64_extend_i32_u(o)
	ae = D << (uint(a8) % 64)
	af = int64(uint64(D)>>(uint(base.I64_extend_i32_u(64-o))%64)) | a7<<(uint(a8)%64)
	goto h
F:
	if p == 0 {
		ag = E
		ah = a9
		goto i
	}
	ba = base.I64_extend_i32_u(p)
	ag = E << (uint(ba) % 64)
	ah = int64(uint64(E)>>(uint(base.I64_extend_i32_u(64-p))%64)) | a9<<(uint(ba)%64)
	goto i
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = bi << 2
	c = v
	goto a
z:
	q = 1024
	c = v
	goto a
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = bh << 3
	c = v
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = c + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	R = bs + c*20
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(R))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = b2
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bt
	m.G0 = b + 128
	return c
v:
	Q = aU
	goto w
x:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = br
	m.G0 = d + 16
	goto g
}
func Fn12103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, c, bn, bo, ao, z, bp, i, e, f, bq, k, br, g, r, bs int32
	var bt, s, o, bu, ap, A, bv, aq, bw, t, bx, by, bz, bA, bB, ar int32
	var bC, bD, b, as, h, B, C, at, bE, u, bF, d, bG, j, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, au, av, bQ, bR, l, aw, D, ax, bS int32
	var E, ay, bT, F, az, aA, bU, G, aB, bV, H, aC, bW, I, aD, bX int32
	var aE, aF, aG, J, K, bY, L, bZ, aH, aI, b0, aJ, N, aK, v, b1 int32
	var aL, O, P, aM, Q, aN, b2, R, aO, b3, S, aP, b4, T, aQ, b5 int32
	var aR, aS, aT, U, V, b6, W, b7, aU, aV, b8, aW, X, aX, w, b9 int32
	var aY, Y, Z, aZ, aa, a0, ca, ab, a1, cb, ac, a2, cc, ad, a3, cd int32
	var a4, a5, a6, ae, af, ce, ag, cf, a7, a8, cg, a9, ah, ba, x, ch int32
	var bb, ai, aj, p, n, ci, bc, bd, cj, q, ck, cl, cm, cn, be, bf int32
	var bg, co, cp, bh, cq, cr, cs, ct, ak, al, cu, am int32
	var an, bi, y, bj, bk, bl, cv int64
	bm = m.G0
	c = bm - 48
	m.G0 = c
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bp = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, 20089982, ao)
	a = m.M
	if bp != 0 {
		am = ao
		goto i
	}
	an = 32
	bi = base.I64_extend_i32_u(c + 32)
	i = bo
	e = bn
f:
	f = c + 8
	bq = m.G0
	k = bq - 16
	m.G0 = k
	if e != 0 {
		goto w
	}
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(br)
c:
	m.G0 = k + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar == 2 {
		goto x
	}
	if ar&1 == 0 {
		goto y
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4749))<<(uint(an)%64) | bi
	bD = Fn8682(m, l1, l2, 19780176, c+16)
	a = m.M
	if bD != 0 {
		goto g
	}
	if e == 0 {
		goto z
	}
	i = i + 1
	e = e + -1
	goto f
i:
	m.G0 = c + 48
	return am
g:
	am = 1
	goto i
w:
	g = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -1 < g {
		goto A
	}
	if uint32(g) < 4294967232 {
		goto l
	}
	if 4294967264 <= uint32(g) {
		goto B
	}
	r = 2
m:
	if uint32(e) < uint32(r) {
		goto C
	}
	Fn8838(m, k+4, i, r)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bs != 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bt == 0 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if o <= -1 {
		goto F
	}
	t = o & 255
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bx)
	goto c
l:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bB)
	goto c
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bA)
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g & 255
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bz)
	goto c
B:
	if !(4294967280 <= uint32(g)) {
		r = 3
		goto m
	}
	if 4294967288 <= uint32(g) {
		goto l
	}
	r = 4
	goto m
D:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(by)
	goto c
E:
	Fn8624(m, 19830808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ap = bu & 63
	A = o & 31
	if !(4294967263 < uint32(o)) {
		t = A<<6 | ap
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	aq = ap<<6 | bv&63
	if !(4294967280 <= uint32(o)) {
		t = aq | A<<12
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	t = aq<<6 | bw&63 | A<<18&1835008
	goto j
n:
	switch b {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 13:
		goto K
	case 34:
		goto L
	case 39:
		goto M
	default:
	}
	if b == 92 {
		goto N
	}
H:
	if uint32(b+-32) < 95 {
		goto o
	}
	if b&2097150 != 65438 {
		goto O
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	ak = 129
	al = 128
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(5019))<<(uint(an)%64) | base.I64_extend_i32_u(c+16)
	cu = Fn8682(m, l1, l2, 16780778, c+32)
	a = m.M
	if cu == 0 {
		i = B
		e = C
		goto f
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4669))<<(uint(an)%64) | bi
	bI = Fn8682(m, l1, l2, 19780176, c+16)
	a = m.M
	if bI == 0 {
		i = B
		e = C
		goto f
	}
	goto g
q:
	if b == 127 {
		goto h
	}
	if uint32(b+-1) < 8 {
		goto h
	}
	if 12 <= uint32(b+-14) {
		goto n
	}
	goto h
x:
	bH = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, 20089982, 1)
	a = m.M
	am = bH
	goto i
z:
	bG = m.G0
	j = bG - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	bl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bl | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778741, j+16, 20090004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 <= uint32(b) {
		goto P
	}
	h = 1
r:
	if uint32(e) < uint32(h) {
		goto Q
	}
	B = i + h
	C = e - h
	if 13 < uint32(b) {
		goto q
	}
	at = int32(1) << (uint(b) % 32)
	if at&9728 != 0 {
		goto n
	}
	if at&6144 != 0 {
		goto h
	}
	if b != 0 {
		goto q
	}
	bE = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, 20089983, 2)
	a = m.M
	if bE == 0 {
		i = B
		e = C
		goto f
	}
	goto g
P:
	if !(2048 <= uint32(b)) {
		h = 2
		goto r
	}
	if uint32(b) < 65536 {
		goto R
	}
	as = 4
S:
	h = as
	goto r
R:
	as = 3
	goto S
Q:
	u = 20089988
	bF = m.G0
	d = bF - 32
	m.G0 = d
	if uint32(e) < uint32(h) {
		goto T
	}
	if uint32(e) < uint32(e) {
		goto U
	}
	y = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(e) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	bk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bk | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bj | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 2
	al = 0
	goto p
O:
	if uint32(b) < 32 {
		goto a
	}
	if uint32(b+-127) < 33 {
		goto a
	}
	if uint32(b+-57344) < 6400 {
		goto a
	}
	if uint32(b+-983040) < 65534 {
		goto a
	}
	if b == 32 {
		goto a
	}
	if uint32(b+-1048576) < 65534 {
		goto a
	}
	if uint32(b) < 133 {
		goto k
	}
	au = 0
	av = int32(uint32(b) >> 8)
	switch av + -22 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		l = au
		goto d
	case 10:
		goto X
	case 26:
		goto Y
	default:
	}
	if av != 0 {
		l = au
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b&255)+uint32(_consts[149]))))
	l = bQ
d:
	if l&1 != 0 {
		goto a
	}
	if uint32(b) < 768 {
		goto Z
	}
	aw = 0
	if uint32(b) < 69291 {
		goto aa
	}
	D = 16
ab:
	ax = D | 8
	bS = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[150])))
	if uint32(b) < uint32(bS&2097151) {
		goto ac
	}
	E = ax
ad:
	ay = E | 4
	bT = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[150])))
	if uint32(b) < uint32(bT&2097151) {
		goto ae
	}
	F = ay
af:
	az = 2
	aA = F | az
	bU = *(*int32)(unsafe.Add(a, uint32(aA<<(uint(az)%32))+uint32(_consts[150])))
	if uint32(b) < uint32(bU&2097151) {
		goto ag
	}
	G = aA
ah:
	aB = G + 1
	bV = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[150])))
	if uint32(b) < uint32(bV&2097151) {
		goto ai
	}
	H = aB
aj:
	aC = H + 1
	bW = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[150])))
	if uint32(b) < uint32(bW&2097151) {
		goto ak
	}
	I = aC
al:
	aD = 2
	bX = *(*int32)(unsafe.Add(a, uint32(I<<(uint(aD)%32))+uint32(_consts[150])))
	aE = 11
	aF = bX << (uint(aE) % 32)
	aG = b << (uint(aE) % 32)
	J = base.B2i32(aF == aG) + base.B2i32(uint32(aF) < uint32(aG)) + I
	K = J << (uint(aD) % 32)
	bY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[150])))
	L = int32(uint32(bY) >> 21)
	if 31 < uint32(J) {
		aI = 779
		goto am
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	aH = int32(uint32(bZ) >> 21)
	if J == 0 {
		aJ = aw
		N = aH
		goto an
	}
	aI = aH
am:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	aJ = b0 & 2097151
	N = aI
an:
	if N+(L^-1) == 0 {
		P = L
		goto s
	}
	aK = 0
	v = L
ao:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))))
	aL = aK + b1
	if uint32(b-aJ) < uint32(aL) {
		P = v
		goto s
	}
	O = v + 1
	if N+-1 != O {
		aK = aL
		v = O
		goto ao
	}
	P = O
s:
	if P&1 == 0 {
		goto t
	}
a:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bd)
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bd)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>20))+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(cj)
	q = 15
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&q)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>8)&q)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>12)&q)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>16)&q)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cn)
	be = c + 32
	bf = int32(uint32(base.I32_clz(b|1)) >> 2)
	bg = be + bf
	co = 123
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(co)
	cp = 117
	*(*uint8)(unsafe.Add(a, uint32(bg+-1))) = uint8(cp)
	bh = bf + -2
	cq = 92
	*(*uint8)(unsafe.Add(a, uint32(be+bh))) = uint8(cq)
	cr = 125
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b&q)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(cs)
	cv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cv
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ct)
	ak = 10
	al = bh
	goto p
M:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bP = 10076
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bP)
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bO = 8796
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bO)
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bN = 12380
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bN)
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bM = 29276
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bM)
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bL = 29788
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bL)
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bK = 28252
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bK)
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	bJ = 23644
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bJ)
	goto b
k:
	p = 1
	if uint32(b) < 888 {
		n = p
		goto e
	}
	if uint32(b) < 262142 {
		goto ap
	}
	if b == 917505 {
		n = p
		goto e
	}
	if uint32(b+-917536) < 96 {
		n = p
		goto e
	}
	if uint32(b+-917760) < 240 {
		n = p
		goto e
	}
	if uint32(b+-983040) < 65534 {
		n = p
		goto e
	}
	n = base.B2i32(uint32(b+-1048576) < 65534)
e:
	bc = n
aq:
	if bc != 0 {
		goto o
	}
	goto a
X:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b&255)+uint32(_consts[149]))))
	l = int32(uint32(bR&2) >> 1)
	goto d
Y:
	l = base.B2i32(b == 12288)
	goto d
W:
	l = base.B2i32(b == 5760)
	goto d
t:
	aM = 0
	if uint32(b) < 65024 {
		goto ar
	}
	Q = 6
as:
	aN = Q + 3
	b2 = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[155])))
	if uint32(b) < uint32(b2&2097151) {
		goto at
	}
	R = aN
au:
	aO = R + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[155])))
	if uint32(b) < uint32(b3&2097151) {
		goto av
	}
	S = aO
aw:
	aP = S + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[155])))
	if uint32(b) < uint32(b4&2097151) {
		goto ax
	}
	T = aP
ay:
	aQ = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(T<<(uint(aQ)%32))+uint32(_consts[155])))
	aR = 11
	aS = b5 << (uint(aR) % 32)
	aT = b << (uint(aR) % 32)
	U = base.B2i32(aS == aT) + base.B2i32(uint32(aS) < uint32(aT)) + T
	V = U << (uint(aQ) % 32)
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	W = int32(uint32(b6) >> 21)
	if 10 < uint32(U) {
		aV = 35
		goto az
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156])))
	aU = int32(uint32(b7) >> 21)
	if U == 0 {
		aW = aM
		X = aU
		goto aA
	}
	aV = aU
az:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	aW = b8 & 2097151
	X = aV
aA:
	if X+(W^-1) == 0 {
		Z = W
		goto u
	}
	aX = 0
	w = W
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[158]))))
	aY = aX + b9
	if uint32(b-aW) < uint32(aY) {
		Z = w
		goto u
	}
	Y = w + 1
	if X+-1 != Y {
		aX = aY
		w = Y
		goto aB
	}
	Z = Y
u:
	if Z&1 != 0 {
		goto a
	}
	aZ = 0
	if uint32(b) < 69821 {
		goto aC
	}
	aa = 5
aD:
	a0 = aa + 3
	ca = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[159])))
	if uint32(b) < uint32(ca&2097151) {
		goto aE
	}
	ab = a0
aF:
	a1 = ab + 1
	cb = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[159])))
	if uint32(b) < uint32(cb&2097151) {
		goto aG
	}
	ac = a1
aH:
	a2 = ac + 1
	cc = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[159])))
	if uint32(b) < uint32(cc&2097151) {
		goto aI
	}
	ad = a2
aJ:
	a3 = 2
	cd = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(a3)%32))+uint32(_consts[159])))
	a4 = 11
	a5 = cd << (uint(a4) % 32)
	a6 = b << (uint(a4) % 32)
	ae = base.B2i32(a5 == a6) + base.B2i32(uint32(a5) < uint32(a6)) + ad
	af = ae << (uint(a3) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[159])))
	ag = int32(uint32(ce) >> 21)
	if 9 < uint32(ae) {
		a8 = 43
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[160])))
	a7 = int32(uint32(cf) >> 21)
	if ae == 0 {
		a9 = aZ
		ah = a7
		goto aL
	}
	a8 = a7
aK:
	cg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	a9 = cg & 2097151
	ah = a8
aL:
	if ah+(ag^-1) == 0 {
		aj = ag
		goto v
	}
	ba = 0
	x = ag
aM:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[162]))))
	bb = ba + ch
	if uint32(b-a9) < uint32(bb) {
		aj = x
		goto v
	}
	ai = x + 1
	if ah+-1 != ai {
		ba = bb
		x = ai
		goto aM
	}
	aj = ai
v:
	if aj&1 != 0 {
		goto a
	}
	goto k
Z:
	if uint32(b) < 173 {
		goto k
	}
	goto t
aa:
	D = aw
	goto ab
ac:
	E = D
	goto ad
ae:
	F = E
	goto af
ag:
	G = F
	goto ah
ai:
	H = G
	goto aj
ak:
	I = H
	goto al
ar:
	Q = aM
	goto as
at:
	R = Q
	goto au
av:
	S = R
	goto aw
ax:
	T = S
	goto ay
aC:
	aa = aZ
	goto aD
aE:
	ab = aa
	goto aF
aG:
	ac = ab
	goto aH
aI:
	ad = ac
	goto aJ
ap:
	ci = Fn11166(m, b)
	a = m.M
	bc = ci ^ 1
	goto aq
}
func Fn12550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bW, em, b, en, eo, ep, eq, er, es, et, eu, bX, H, bY, I, bZ int32
	var b0, J, b1, v, a1, b2, a2, b3, b4, b5, a3, a4, b6, a5, b7, an int32
	var b8, o, K, ao, ev, ew, b9, c, a6, ca, L, cb, N, cc, cd, O int32
	var ce, w, a7, cf, a8, cg, ch, ci, a9, ba, cj, bb, ck, ap, cl, p int32
	var P, aq, ex, ey, cm, d, bc, cn, Q, co, R, cp, cq, S, cr, x int32
	var bd, cs, be, ct, cu, cv, bf, bg, cw, bh, cx, ar, cy, q, T, as int32
	var ez, eA, cz, e, bi, cA, U, cB, V, cC, cD, W, cE, y, bj, cF int32
	var bk, cG, cH, cI, bl, bm, cJ, bn, cK, at, cL, r, X, au, eB, eC int32
	var cM, f, bo, cN, Y, cO, Z, cP, cQ, aa, cR, z, bp, cS, bq, cT int32
	var cU, cV, br, bs, cW, bt, cX, av, cY, s, ab, aw, eD, eE, cZ, h int32
	var bu, c0, ac, c1, ad, c2, c3, ae, c4, A, bv, c5, bw, c6, c7, c8 int32
	var bx, by, c9, bz, da, ax, db, t, bA, ay, eF, bB, eG, u, az, aA int32
	var aB, aC, aD, i, eH, aE, eI, aF, eJ, dc, aG, eK, bC, B, dd, de int32
	var df, dg, bD, dh, di, dj, bE, dk, dl, eL, af, ag, eM, dm, j, eN int32
	var aH, eO, aI, eP, dn, aJ, eQ, bF, C, do, dp, dq, dr, bG, ds, dt int32
	var du, bH, dv, dw, eR, ah, aK, dx, eS, dy, k, eT, aL, eU, aM, eV int32
	var dz, aN, eW, bI, D, dA, dB, dC, dD, bJ, dE, dF, dG, bK, dH, dI int32
	var eX, ai, aO, dJ, eY, dK, l, eZ, aP, e0, aQ, e1, dL, aR, e2, bL int32
	var E, dM, dN, dO, dP, bM, dQ, dR, dS, bN, dT, dU, e3, aj, aS, dV int32
	var e4, dW, n, e5, aT, e6, aU, e7, dX, aV, e8, bO, F, dY, dZ, d0 int32
	var d1, bP, d2, d3, d4, bQ, d5, d6, e9, ak, aW, d7, fa, d8, g, fb int32
	var aX, fc, aY, fd, d9, aZ, fe, bR, G, ea, eb, ec, ed, bS, ee, ef int32
	var eg, bT, eh, ei, ff, al, a0, fg, ej, ek, bU, fh, bV, el, am int32
	var fi, fj, fk int64
	_, _, _ = en, eu, eG
	bW = 0
	em = m.G0
	b = em - 32
	m.G0 = b
	if 6 < uint32(l0) {
		am = bW
		goto z
	}
	if l0 != 6 {
		goto M
	}
	if l1 != 0 {
		goto N
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[163]))
	ep = *(*int32)(unsafe.Add(a, _consts[164]))
	eq = *(*int32)(unsafe.Add(a, _consts[165]))
	er = *(*int32)(unsafe.Add(a, _consts[166]))
	es = *(*int32)(unsafe.Add(a, _consts[167]))
	et = *(*int32)(unsafe.Add(a, _consts[168]))
	u = et
	az = eo
	aA = es
	aB = ep
	aC = eq
	aD = er
O:
	if u != 0 {
		goto P
	}
	i = 16993615
Q:
	if i&3 == 0 {
		B = i
		goto h
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eH != 0 {
		goto R
	}
	ag = i - i
S:
	if ag == 0 {
		goto T
	}
	base.MemoryCopy(m, int32(20541472), i, ag)
T:
	eM = 59
	*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[169]))) = uint8(eM)
	dm = ag + 20541473
	if aA != 0 {
		goto U
	}
	j = 16993615
V:
	if j&3 == 0 {
		C = j
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eN != 0 {
		goto W
	}
	aK = j - j
X:
	if aK == 0 {
		goto Y
	}
	base.MemoryCopy(m, dm, j, aK)
Y:
	dx = dm + aK
	eS = 59
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(eS)
	dy = dx + 1
	if aD != 0 {
		goto Z
	}
	k = 16993615
aa:
	if k&3 == 0 {
		D = k
		goto j
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eT != 0 {
		goto ab
	}
	aO = k - k
ac:
	if aO == 0 {
		goto ad
	}
	base.MemoryCopy(m, dy, k, aO)
ad:
	dJ = dy + aO
	eY = 59
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(eY)
	dK = dJ + 1
	if aC != 0 {
		goto ae
	}
	l = 16993615
af:
	if l&3 == 0 {
		E = l
		goto k
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eZ != 0 {
		goto ag
	}
	aS = l - l
ah:
	if aS == 0 {
		goto ai
	}
	base.MemoryCopy(m, dK, l, aS)
ai:
	dV = dK + aS
	e4 = 59
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(e4)
	dW = dV + 1
	if aB != 0 {
		goto aj
	}
	n = 16993615
ak:
	if n&3 == 0 {
		F = n
		goto l
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e5 != 0 {
		goto al
	}
	aW = n - n
am:
	if aW == 0 {
		goto an
	}
	base.MemoryCopy(m, dW, n, aW)
an:
	d7 = dW + aW
	fa = 59
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(fa)
	d8 = d7 + 1
	if az != 0 {
		goto ao
	}
	g = 16993615
ap:
	if g&3 == 0 {
		G = g
		goto m
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fb != 0 {
		goto aq
	}
	a0 = g - g
ar:
	if a0 == 0 {
		goto as
	}
	base.MemoryCopy(m, d8, g, a0)
as:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+a0))) = uint8(fg)
	if aA == u {
		goto at
	}
	ej = 1
au:
	if ej+base.B2i32(aD == u)+base.B2i32(aC == u)+base.B2i32(aB == u)+base.B2i32(az == u) == 6 {
		goto av
	}
	ek = 20541472
aw:
	am = ek
z:
	m.G0 = b + 32
	return am
g:
	am = 0
	goto z
M:
	if l1 == 0 {
		goto ax
	}
	bU = Fn12549(m, l0, l1)
	a = m.M
	if bU == -1 {
		am = bW
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[168]))) = bU
	bV = bU
ay:
	if bV != 0 {
		goto az
	}
	el = 16993615
aA:
	am = el
	goto z
N:
	eu = 0
	fi = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	if l1&3 == 0 {
		v = l1
		goto n
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bX != 0 {
		goto aB
	}
	K = l1
A:
	ao = K - l1
	if 23 < ao {
		c = l1
		goto aC
	}
	if ao == 0 {
		goto aD
	}
	base.MemoryCopy(m, b, l1, ao)
aD:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ao))) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ew != 0 {
		goto aE
	}
	b9 = l1
aF:
	c = b9
aC:
	a6 = Fn12549(m, 0, b)
	a = m.M
	if a6 == -1 {
		goto g
	}
	if c&3 == 0 {
		w = c
		goto o
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ca != 0 {
		goto aG
	}
	P = c
B:
	aq = P - c
	if 23 < aq {
		d = c
		goto aH
	}
	if aq == 0 {
		goto aI
	}
	base.MemoryCopy(m, b, c, aq)
aI:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aq))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ey != 0 {
		goto aJ
	}
	cm = c
aK:
	d = cm
aH:
	bc = Fn12549(m, 1, b)
	a = m.M
	if bc == -1 {
		goto g
	}
	if d&3 == 0 {
		x = d
		goto p
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cn != 0 {
		goto aL
	}
	T = d
C:
	as = T - d
	if 23 < as {
		e = d
		goto aM
	}
	if as == 0 {
		goto aN
	}
	base.MemoryCopy(m, b, d, as)
aN:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(b+as))) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eA != 0 {
		goto aO
	}
	cz = d
aP:
	e = cz
aM:
	bi = Fn12549(m, 2, b)
	a = m.M
	if bi == -1 {
		goto g
	}
	if e&3 == 0 {
		y = e
		goto q
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cA != 0 {
		goto aQ
	}
	X = e
D:
	au = X - e
	if 23 < au {
		f = e
		goto aR
	}
	if au == 0 {
		goto aS
	}
	base.MemoryCopy(m, b, e, au)
aS:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+au))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eC != 0 {
		goto aT
	}
	cM = e
aU:
	f = cM
aR:
	bo = Fn12549(m, 3, b)
	a = m.M
	if bo == -1 {
		goto g
	}
	if f&3 == 0 {
		z = f
		goto r
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cN != 0 {
		goto aV
	}
	ab = f
E:
	aw = ab - f
	if 23 < aw {
		h = f
		goto aW
	}
	if aw == 0 {
		goto aX
	}
	base.MemoryCopy(m, b, f, aw)
aX:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aw))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eE != 0 {
		goto aY
	}
	cZ = f
aZ:
	h = cZ
aW:
	bu = Fn12549(m, 4, b)
	a = m.M
	if bu == -1 {
		goto g
	}
	if h&3 == 0 {
		A = h
		goto s
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c0 != 0 {
		goto a0
	}
	bA = h
F:
	ay = bA - h
	if 23 < ay {
		goto a1
	}
	if ay == 0 {
		goto a2
	}
	base.MemoryCopy(m, b, h, ay)
a2:
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ay))) = uint8(eF)
a1:
	bB = Fn12549(m, 5, b)
	a = m.M
	if bB == -1 {
		goto g
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = bB
	*(*int32)(unsafe.Add(a, _consts[164])) = bu
	*(*int32)(unsafe.Add(a, _consts[165])) = bo
	*(*int32)(unsafe.Add(a, _consts[166])) = bi
	*(*int32)(unsafe.Add(a, _consts[167])) = bc
	*(*int32)(unsafe.Add(a, _consts[168])) = a6
	u = a6
	az = bB
	aA = bc
	aB = bu
	aC = bo
	aD = bi
	goto O
a:
	K = o
	goto A
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = -2139062144
	if (16843008-a1|a1)&b2 != b2 {
		a5 = v
		goto G
	}
	a2 = v
	b3 = a1
a3:
	b4 = b3 ^ 993737531
	b5 = -2139062144
	if (16843008-b4|b4)&b5 != b5 {
		a5 = a2
		goto G
	}
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b6 = -2139062144
	if (16843008-a4|a4)&b6 == b6 {
		a2 = a3
		b3 = a4
		goto a3
	}
	a5 = a3
G:
	b7 = a5 + -1
a4:
	an = b7 + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b8 == 0 {
		o = an
		goto a
	}
	if b8 != 59 {
		b7 = an
		goto a4
	}
	o = an
	goto a
a5:
	H = l1 + 1
	if H&3 != 0 {
		goto a6
	}
	v = H
	goto n
aB:
	if bX != 59 {
		goto a5
	}
	K = l1
	goto A
a6:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bY == 0 {
		o = H
		goto a
	}
	if bY == 59 {
		o = H
		goto a
	}
	I = l1 + 2
	if I&3 == 0 {
		v = I
		goto n
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bZ == 0 {
		o = I
		goto a
	}
	if bZ == 59 {
		o = I
		goto a
	}
	b0 = 3
	J = l1 + b0
	if J&b0 == 0 {
		v = J
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b1 == 0 {
		o = J
		goto a
	}
	if b1 == 59 {
		o = J
		goto a
	}
	v = l1 + 4
	goto n
aE:
	b9 = K + 1
	goto aF
b:
	P = p
	goto B
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = -2139062144
	if (16843008-a7|a7)&cf != cf {
		bb = w
		goto H
	}
	a8 = w
	cg = a7
a7:
	ch = cg ^ 993737531
	ci = -2139062144
	if (16843008-ch|ch)&ci != ci {
		bb = a8
		goto H
	}
	a9 = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = -2139062144
	if (16843008-ba|ba)&cj == cj {
		a8 = a9
		cg = ba
		goto a7
	}
	bb = a9
H:
	ck = bb + -1
a8:
	ap = ck + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cl == 0 {
		p = ap
		goto b
	}
	if cl != 59 {
		ck = ap
		goto a8
	}
	p = ap
	goto b
a9:
	L = c + 1
	if L&3 != 0 {
		goto ba
	}
	w = L
	goto o
aG:
	if ca != 59 {
		goto a9
	}
	P = c
	goto B
ba:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cb == 0 {
		p = L
		goto b
	}
	if cb == 59 {
		p = L
		goto b
	}
	N = c + 2
	if N&3 == 0 {
		w = N
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cc == 0 {
		p = N
		goto b
	}
	if cc == 59 {
		p = N
		goto b
	}
	cd = 3
	O = c + cd
	if O&cd == 0 {
		w = O
		goto o
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ce == 0 {
		p = O
		goto b
	}
	if ce == 59 {
		p = O
		goto b
	}
	w = c + 4
	goto o
aJ:
	cm = P + 1
	goto aK
c:
	T = q
	goto C
p:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = -2139062144
	if (16843008-bd|bd)&cs != cs {
		bh = x
		goto I
	}
	be = x
	ct = bd
bb:
	cu = ct ^ 993737531
	cv = -2139062144
	if (16843008-cu|cu)&cv != cv {
		bh = be
		goto I
	}
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	cw = -2139062144
	if (16843008-bg|bg)&cw == cw {
		be = bf
		ct = bg
		goto bb
	}
	bh = bf
I:
	cx = bh + -1
bc:
	ar = cx + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cy == 0 {
		q = ar
		goto c
	}
	if cy != 59 {
		cx = ar
		goto bc
	}
	q = ar
	goto c
bd:
	Q = d + 1
	if Q&3 != 0 {
		goto be
	}
	x = Q
	goto p
aL:
	if cn != 59 {
		goto bd
	}
	T = d
	goto C
be:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if co == 0 {
		q = Q
		goto c
	}
	if co == 59 {
		q = Q
		goto c
	}
	R = d + 2
	if R&3 == 0 {
		x = R
		goto p
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cp == 0 {
		q = R
		goto c
	}
	if cp == 59 {
		q = R
		goto c
	}
	cq = 3
	S = d + cq
	if S&cq == 0 {
		x = S
		goto p
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cr == 0 {
		q = S
		goto c
	}
	if cr == 59 {
		q = S
		goto c
	}
	x = d + 4
	goto p
aO:
	cz = T + 1
	goto aP
d:
	X = r
	goto D
q:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	cF = -2139062144
	if (16843008-bj|bj)&cF != cF {
		bn = y
		goto J
	}
	bk = y
	cG = bj
bf:
	cH = cG ^ 993737531
	cI = -2139062144
	if (16843008-cH|cH)&cI != cI {
		bn = bk
		goto J
	}
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	cJ = -2139062144
	if (16843008-bm|bm)&cJ == cJ {
		bk = bl
		cG = bm
		goto bf
	}
	bn = bl
J:
	cK = bn + -1
bg:
	at = cK + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cL == 0 {
		r = at
		goto d
	}
	if cL != 59 {
		cK = at
		goto bg
	}
	r = at
	goto d
bh:
	U = e + 1
	if U&3 != 0 {
		goto bi
	}
	y = U
	goto q
aQ:
	if cA != 59 {
		goto bh
	}
	X = e
	goto D
bi:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cB == 0 {
		r = U
		goto d
	}
	if cB == 59 {
		r = U
		goto d
	}
	V = e + 2
	if V&3 == 0 {
		y = V
		goto q
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cC == 0 {
		r = V
		goto d
	}
	if cC == 59 {
		r = V
		goto d
	}
	cD = 3
	W = e + cD
	if W&cD == 0 {
		y = W
		goto q
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cE == 0 {
		r = W
		goto d
	}
	if cE == 59 {
		r = W
		goto d
	}
	y = e + 4
	goto q
aT:
	cM = X + 1
	goto aU
e:
	ab = s
	goto E
r:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	cS = -2139062144
	if (16843008-bp|bp)&cS != cS {
		bt = z
		goto K
	}
	bq = z
	cT = bp
bj:
	cU = cT ^ 993737531
	cV = -2139062144
	if (16843008-cU|cU)&cV != cV {
		bt = bq
		goto K
	}
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	cW = -2139062144
	if (16843008-bs|bs)&cW == cW {
		bq = br
		cT = bs
		goto bj
	}
	bt = br
K:
	cX = bt + -1
bk:
	av = cX + 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cY == 0 {
		s = av
		goto e
	}
	if cY != 59 {
		cX = av
		goto bk
	}
	s = av
	goto e
bl:
	Y = f + 1
	if Y&3 != 0 {
		goto bm
	}
	z = Y
	goto r
aV:
	if cN != 59 {
		goto bl
	}
	ab = f
	goto E
bm:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cO == 0 {
		s = Y
		goto e
	}
	if cO == 59 {
		s = Y
		goto e
	}
	Z = f + 2
	if Z&3 == 0 {
		z = Z
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cP == 0 {
		s = Z
		goto e
	}
	if cP == 59 {
		s = Z
		goto e
	}
	cQ = 3
	aa = f + cQ
	if aa&cQ == 0 {
		z = aa
		goto r
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cR == 0 {
		s = aa
		goto e
	}
	if cR == 59 {
		s = aa
		goto e
	}
	z = f + 4
	goto r
aY:
	cZ = ab + 1
	goto aZ
f:
	bA = t
	goto F
s:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = -2139062144
	if (16843008-bv|bv)&c5 != c5 {
		bz = A
		goto L
	}
	bw = A
	c6 = bv
bn:
	c7 = c6 ^ 993737531
	c8 = -2139062144
	if (16843008-c7|c7)&c8 != c8 {
		bz = bw
		goto L
	}
	bx = bw + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	c9 = -2139062144
	if (16843008-by|by)&c9 == c9 {
		bw = bx
		c6 = by
		goto bn
	}
	bz = bx
L:
	da = bz + -1
bo:
	ax = da + 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if db == 0 {
		t = ax
		goto f
	}
	if db != 59 {
		da = ax
		goto bo
	}
	t = ax
	goto f
bp:
	ac = h + 1
	if ac&3 != 0 {
		goto bq
	}
	A = ac
	goto s
a0:
	if c0 != 59 {
		goto bp
	}
	bA = h
	goto F
bq:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c1 == 0 {
		t = ac
		goto f
	}
	if c1 == 59 {
		t = ac
		goto f
	}
	ad = h + 2
	if ad&3 == 0 {
		A = ad
		goto s
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c2 == 0 {
		t = ad
		goto f
	}
	if c2 == 59 {
		t = ad
		goto f
	}
	c3 = 3
	ae = h + c3
	if ae&c3 == 0 {
		A = ae
		goto s
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c4 == 0 {
		t = ae
		goto f
	}
	if c4 == 59 {
		t = ae
		goto f
	}
	A = h + 4
	goto s
P:
	i = u + 8
	goto Q
t:
	ag = af - i
	goto S
h:
	dd = B + -5
	de = B + -4
br:
	df = 4
	dg = dd + df
	bD = de + df
	dh = *(*int32)(unsafe.Add(a, uint32(bD)))
	di = -2139062144
	if (16843008-dh|dh)&di == di {
		dd = dg
		de = bD
		goto br
	}
	dj = dg
	bE = bD
bs:
	dk = 1
	dl = dj + dk
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eL != 0 {
		dj = dl
		bE = bE + dk
		goto bs
	}
	af = dl
	goto t
R:
	aE = i + 1
	if aE&3 == 0 {
		B = aE
		goto h
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eI == 0 {
		af = aE
		goto t
	}
	aF = i + 2
	if aF&3 == 0 {
		B = aF
		goto h
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eJ == 0 {
		af = aF
		goto t
	}
	dc = 3
	aG = i + dc
	if aG&dc == 0 {
		B = aG
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eK == 0 {
		af = aG
		goto t
	}
	bC = i + 4
	if bC&3 != 0 {
		af = bC
		goto t
	}
	B = bC
	goto h
U:
	j = aA + 8
	goto V
u:
	aK = ah - j
	goto X
i:
	do = C + -5
	dp = C + -4
bt:
	dq = 4
	dr = do + dq
	bG = dp + dq
	ds = *(*int32)(unsafe.Add(a, uint32(bG)))
	dt = -2139062144
	if (16843008-ds|ds)&dt == dt {
		do = dr
		dp = bG
		goto bt
	}
	du = dr
	bH = bG
bu:
	dv = 1
	dw = du + dv
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if eR != 0 {
		du = dw
		bH = bH + dv
		goto bu
	}
	ah = dw
	goto u
W:
	aH = j + 1
	if aH&3 == 0 {
		C = aH
		goto i
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eO == 0 {
		ah = aH
		goto u
	}
	aI = j + 2
	if aI&3 == 0 {
		C = aI
		goto i
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eP == 0 {
		ah = aI
		goto u
	}
	dn = 3
	aJ = j + dn
	if aJ&dn == 0 {
		C = aJ
		goto i
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eQ == 0 {
		ah = aJ
		goto u
	}
	bF = j + 4
	if bF&3 != 0 {
		ah = bF
		goto u
	}
	C = bF
	goto i
Z:
	k = aD + 8
	goto aa
v:
	aO = ai - k
	goto ac
j:
	dA = D + -5
	dB = D + -4
bv:
	dC = 4
	dD = dA + dC
	bJ = dB + dC
	dE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dF = -2139062144
	if (16843008-dE|dE)&dF == dF {
		dA = dD
		dB = bJ
		goto bv
	}
	dG = dD
	bK = bJ
bw:
	dH = 1
	dI = dG + dH
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eX != 0 {
		dG = dI
		bK = bK + dH
		goto bw
	}
	ai = dI
	goto v
ab:
	aL = k + 1
	if aL&3 == 0 {
		D = aL
		goto j
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eU == 0 {
		ai = aL
		goto v
	}
	aM = k + 2
	if aM&3 == 0 {
		D = aM
		goto j
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eV == 0 {
		ai = aM
		goto v
	}
	dz = 3
	aN = k + dz
	if aN&dz == 0 {
		D = aN
		goto j
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eW == 0 {
		ai = aN
		goto v
	}
	bI = k + 4
	if bI&3 != 0 {
		ai = bI
		goto v
	}
	D = bI
	goto j
ae:
	l = aC + 8
	goto af
w:
	aS = aj - l
	goto ah
k:
	dM = E + -5
	dN = E + -4
bx:
	dO = 4
	dP = dM + dO
	bM = dN + dO
	dQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	dR = -2139062144
	if (16843008-dQ|dQ)&dR == dR {
		dM = dP
		dN = bM
		goto bx
	}
	dS = dP
	bN = bM
by:
	dT = 1
	dU = dS + dT
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if e3 != 0 {
		dS = dU
		bN = bN + dT
		goto by
	}
	aj = dU
	goto w
ag:
	aP = l + 1
	if aP&3 == 0 {
		E = aP
		goto k
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if e0 == 0 {
		aj = aP
		goto w
	}
	aQ = l + 2
	if aQ&3 == 0 {
		E = aQ
		goto k
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if e1 == 0 {
		aj = aQ
		goto w
	}
	dL = 3
	aR = l + dL
	if aR&dL == 0 {
		E = aR
		goto k
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if e2 == 0 {
		aj = aR
		goto w
	}
	bL = l + 4
	if bL&3 != 0 {
		aj = bL
		goto w
	}
	E = bL
	goto k
aj:
	n = aB + 8
	goto ak
x:
	aW = ak - n
	goto am
l:
	dY = F + -5
	dZ = F + -4
bz:
	d0 = 4
	d1 = dY + d0
	bP = dZ + d0
	d2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	d3 = -2139062144
	if (16843008-d2|d2)&d3 == d3 {
		dY = d1
		dZ = bP
		goto bz
	}
	d4 = d1
	bQ = bP
bA:
	d5 = 1
	d6 = d4 + d5
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if e9 != 0 {
		d4 = d6
		bQ = bQ + d5
		goto bA
	}
	ak = d6
	goto x
al:
	aT = n + 1
	if aT&3 == 0 {
		F = aT
		goto l
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e6 == 0 {
		ak = aT
		goto x
	}
	aU = n + 2
	if aU&3 == 0 {
		F = aU
		goto l
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e7 == 0 {
		ak = aU
		goto x
	}
	dX = 3
	aV = n + dX
	if aV&dX == 0 {
		F = aV
		goto l
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e8 == 0 {
		ak = aV
		goto x
	}
	bO = n + 4
	if bO&3 != 0 {
		ak = bO
		goto x
	}
	F = bO
	goto l
ao:
	g = az + 8
	goto ap
y:
	a0 = al - g
	goto ar
m:
	ea = G + -5
	eb = G + -4
bB:
	ec = 4
	ed = ea + ec
	bS = eb + ec
	ee = *(*int32)(unsafe.Add(a, uint32(bS)))
	ef = -2139062144
	if (16843008-ee|ee)&ef == ef {
		ea = ed
		eb = bS
		goto bB
	}
	eg = ed
	bT = bS
bC:
	eh = 1
	ei = eg + eh
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ff != 0 {
		eg = ei
		bT = bT + eh
		goto bC
	}
	al = ei
	goto y
aq:
	aX = g + 1
	if aX&3 == 0 {
		G = aX
		goto m
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fc == 0 {
		al = aX
		goto y
	}
	aY = g + 2
	if aY&3 == 0 {
		G = aY
		goto m
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fd == 0 {
		al = aY
		goto y
	}
	d9 = 3
	aZ = g + d9
	if aZ&d9 == 0 {
		G = aZ
		goto m
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fe == 0 {
		al = aZ
		goto y
	}
	bR = g + 4
	if bR&3 != 0 {
		al = bR
		goto y
	}
	G = bR
	goto m
at:
	ej = 2
	goto au
av:
	ek = g
	goto aw
ax:
	fh = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[168])))
	bV = fh
	goto ay
az:
	el = bV + 8
	goto aA
}
