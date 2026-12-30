//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67"
	"unsafe"
)

func Fn231(m *base.Module, l0 int32) int32 {
	a := m.M
	var cs, l, aD, aE, u, J, aF, aG, ct, aH, aI, aJ, aK, cu, aL, aM int32
	var cv, cw, cx, aN, cy, cz, aO, v, cA, aP, cB, cC, aQ, O, aR, cD int32
	var d, n, aS, aT, cE, cF, aU, w, cG, aV, cH, o, aW, cI, aX, cJ int32
	var aY, cK, aZ, cL, cM, a0, cN, P, K, c, Q, a1, x, L, a2, a3 int32
	var cO, a4, a5, a6, a7, cP, k, cQ, j, cR, cS, cT, cU, a8, y, z int32
	var R, a9, cV, cW, cX, S, cY, ba, cZ, bb, bc, T, U, V, c0, W int32
	var bd, X, be, bf, A, bg, c1, c2, c3, c4, c5, c6, c7, e, p, c8 int32
	var bh, c9, bi, da, bj, db, Y, bk, dc, dd, de, Z, df, bl, dg, bm int32
	var bn, aa, ab, ac, dh, ad, bo, ae, bp, bq, B, br, di, dj, dk, dl int32
	var dm, dn, do, f, q, dp, bs, dq, bt, dr, bu, ds, af, bv, dt, du int32
	var dv, ag, dw, bw, dx, bx, by, ah, ai, aj, dy, ak, bz, al, bA, bB int32
	var C, bC, dz, dA, dB, dC, dD, dE, dF, g, r, dG, bD, dH, bE, dI int32
	var bF, dJ, am, bG, dK, dL, dM, an, dN, bH, dO, bI, bJ, ao, ap, aq int32
	var dP, ar, bK, as, bL, bM, D, bN, dQ, dR, dS, dT, dU, dV, dW, h int32
	var s, dX, bO, dY, bP, dZ, bQ, d0, at, bR, d1, d2, d3, au, d4, bS int32
	var d5, bT, bU, av, aw, ax, d6, ay, bV, az, bW, bX, E, bY, bZ, d7 int32
	var d8, d9, ea, eb, ec, ed, i, F, ee, G, ef, eg, eh, ei, H, ej int32
	var b0, ek, b1, el, b2, em, en, b3, b4, eo, ep, eq, er, b5, b6, es int32
	var et, eu, ev, b7, b8, ew, ex, ey, ez, eA, b9, eB, ca, eC, aA, aB int32
	var cb, eD, eE, eF, eG, eH, eI, cc, eJ, N, eK, cd, b, ce, cf, eL int32
	var cg, ch, eM, eN, ci, I, eO, cj, eP, t, ck, eQ, cl, eR, cm, eS int32
	var cn, eT, eU, co, eV, aC, cp, eW, eX, eY, cq, cr int32
	cs = m.G0
	l = cs - 16
	m.G0 = l
	aD = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if aE == 4000 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	if aM != cv {
		aN = aM
		goto J
	}
	cw = Fn64(m, l0)
	a = m.M
	if cw < 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = cx
J:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+aN<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	if aO == 0 {
		goto r
	}
	v = aO
L:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if cA != 1140 {
		goto M
	}
	aP = 8
	cB = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	*(*int32)(unsafe.Add(a, uint32(l0+aP))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(l+aL))) = cC
	O = 1
s:
	if O == 0 {
		goto N
	}
	aR = l0 + 88
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cD + -1
t:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cr = eX
O:
	m.G0 = l + 16
	return cr
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cu, 16915269)
	a = m.M
	goto q
I:
	J = m.G0
	aF = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aG = 8192
	if uint32(aF+aG) < uint32(J) {
		aK = 0
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if ct != 0 {
		aI = 1
		aJ = aF
		goto Q
	}
	Fn3722(m, u)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aI = base.B2i32(uint32(J) <= uint32(aH+aG))
	aJ = aH
Q:
	aK = aI & base.B2i32(uint32(aJ+-16384) <= uint32(J))
P:
	m.G0 = J
	if aK == 0 {
		goto q
	}
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cq + -1
	cr = 0
	goto O
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eY = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	cq = eY + -1
	goto u
N:
	d = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = 1140
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+n<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	if aU == 0 {
		goto R
	}
	w = aU
S:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if cG == aS {
		goto T
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if aV != 0 {
		w = aV
		goto S
	}
R:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn4698(m, cH, 16)
	a = m.M
	if o != 0 {
		goto U
	}
	P = -1
v:
	if P != 0 {
		goto w
	}
	K = l0 + 88
	c = l0 + 60
	Q = n
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1 + 1
	if a1 == 4000 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto W
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = -1
	goto s
r:
	O = 0
	goto s
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aQ != 0 {
		v = aQ
		goto L
	}
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ce + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	goto t
w:
	cp = l0 + 88
	eW = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = eW + -1
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aT
	a0 = 8
	cN = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	*(*int32)(unsafe.Add(a, uint32(w+a0))) = cN
	P = 0
	goto v
U:
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(o+aW))) = aT
	cI = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	aX = cI + n<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 28
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+aY)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cK
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	aZ = 8
	cL = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	*(*int32)(unsafe.Add(a, uint32(o+aZ))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(cM+aY))) = o
	P = 0
	goto v
z:
	k = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ != 0 {
		b = k
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != cR {
		goto X
	}
	cS = Fn64(m, l0)
	a = m.M
	if cS < 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT != 0 {
		b = k
		goto a
	}
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU+j<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	z = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	R = Fn231(m, l0)
	a = m.M
	if R == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a9 != cV {
		S = a9
		goto Y
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cX
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(cY+S<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cZ != 16 {
		bb = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	bb = ba
aa:
	bc = bb
ab:
	if bc == 0 {
		goto c
	}
	T = Fn233(m, l0)
	a = m.M
	if T == 0 {
		goto c
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V+-1 < U {
		A = U
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = V<<2 + c0 + -4
	bd = V
ac:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(be+-4) < 3 {
		goto ad
	}
	if be != 0 {
		A = X
		goto A
	}
ad:
	bf = bd + -1
	if 0 < bf {
		W = W + -4
		bd = bf
		goto ac
	}
	A = X
A:
	if A == 0 {
		b = U
		goto a
	}
	bg = 20
	c1 = *(*int32)(unsafe.Add(a, uint32(A+bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+bg)))
	if R != 0 {
		goto ae
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, c5, 16875078)
	a = m.M
	p = c4
d:
	if p == 0 {
		goto af
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8 == 0 {
		b = p
		goto a
	}
af:
	bh = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(c9+88)))
	if bi == bh {
		bj = bh
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = da
ag:
	if bj == 0 {
		b = p
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cP, 16915269)
	a = m.M
	goto z
W:
	L = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	a3 = 8192
	if uint32(a2+a3) < uint32(L) {
		a7 = 0
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if cO != 0 {
		a5 = 1
		a6 = a2
		goto ai
	}
	Fn3722(m, x)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x+788)))
	a5 = base.B2i32(uint32(L) <= uint32(a4+a3))
	a6 = a4
ai:
	a7 = a5 & base.B2i32(uint32(a6+-16384) <= uint32(L))
ah:
	m.G0 = L
	if a7 == 0 {
		goto z
	}
	goto x
a:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL != 0 {
		cq = cf
		goto u
	}
	if b == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg <= Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ch = 1140
	eM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+n<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(eN+28)))
	if ci == 0 {
		goto aj
	}
	I = ci
ak:
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if eO == ch {
		goto al
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if cj != 0 {
		I = cj
		goto ak
	}
aj:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn4698(m, eP, 16)
	a = m.M
	if t != 0 {
		goto am
	}
	aC = -1
B:
	if aC == 0 {
		Q = cg
		goto V
	}
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db != 0 {
		b = k
		goto a
	}
	Y = Fn231(m, l0)
	a = m.M
	if Y == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bk != dc {
		Z = bk
		goto an
	}
	dd = Fn64(m, l0)
	a = m.M
	if dd < 0 {
		goto ao
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = de
an:
	df = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(df+Z<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dg != 17 {
		bm = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	bm = bl
ap:
	bn = bm
aq:
	if bn == 0 {
		goto e
	}
	aa = Fn233(m, l0)
	a = m.M
	if aa == 0 {
		goto e
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac+-1 < ab {
		B = ab
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = ac<<2 + dh + -4
	bo = ac
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bp+-4) < 3 {
		goto as
	}
	if bp != 0 {
		B = ae
		goto C
	}
as:
	bq = bo + -1
	if 0 < bq {
		ad = ad + -4
		bo = bq
		goto ar
	}
	B = ae
C:
	if B == 0 {
		b = ab
		goto a
	}
	br = 20
	di = *(*int32)(unsafe.Add(a, uint32(B+br)))
	dj = *(*int32)(unsafe.Add(a, uint32(B+24)))
	dk = *(*int32)(unsafe.Add(a, uint32(l0+br)))
	if Y != 0 {
		goto at
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dm, 16875078)
	a = m.M
	q = dl
f:
	if q == 0 {
		goto au
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp == 0 {
		b = q
		goto a
	}
au:
	bs = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(dq+88)))
	if bt == bs {
		bu = bs
		goto av
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = dr
av:
	if bu != 0 {
		goto b
	}
	b = q
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = 0
	goto ab
ae:
	if T == 0 {
		c6 = 0
		c7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, c7, 16875042)
		a = m.M
		p = c6
		goto d
	}
	e = Fn4698(m, c3, 36)
	a = m.M
	if e == 0 {
		p = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+32))) = c2
	*(*int32)(unsafe.Add(a, uint32(e+28))) = c1
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = z
	*(*int32)(unsafe.Add(a, uint32(e+12))) = T
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+4))) = R
	p = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds != 0 {
		b = k
		goto a
	}
	af = Fn231(m, l0)
	a = m.M
	if af == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != dt {
		ag = bv
		goto aw
	}
	du = Fn64(m, l0)
	a = m.M
	if du < 0 {
		goto ax
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dv
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(dw+ag<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dx != 47 {
		bx = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bx = bw
ay:
	by = bx
az:
	if by == 0 {
		goto g
	}
	ah = Fn233(m, l0)
	a = m.M
	if ah == 0 {
		goto g
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj+-1 < ai {
		C = ai
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = aj<<2 + dy + -4
	bz = aj
aA:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bA+-4) < 3 {
		goto aB
	}
	if bA != 0 {
		C = al
		goto D
	}
aB:
	bB = bz + -1
	if 0 < bB {
		ak = ak + -4
		bz = bB
		goto aA
	}
	C = al
D:
	if C == 0 {
		b = ai
		goto a
	}
	bC = 20
	dz = *(*int32)(unsafe.Add(a, uint32(C+bC)))
	dA = *(*int32)(unsafe.Add(a, uint32(C+24)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+bC)))
	if af != 0 {
		goto aC
	}
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dD, 16875078)
	a = m.M
	r = dC
h:
	if r == 0 {
		goto aD
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG == 0 {
		b = r
		goto a
	}
aD:
	bD = 0
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if bE == bD {
		bF = bD
		goto aE
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dI
aE:
	if bF != 0 {
		goto b
	}
	b = r
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = 0
	goto aq
at:
	if aa == 0 {
		dn = 0
		do = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, do, 16875042)
		a = m.M
		q = dn
		goto f
	}
	f = Fn4698(m, dk, 36)
	a = m.M
	if f == 0 {
		q = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dj
	*(*int32)(unsafe.Add(a, uint32(f+28))) = di
	*(*int32)(unsafe.Add(a, uint32(f+24))) = y
	*(*int32)(unsafe.Add(a, uint32(f+20))) = z
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 5
	*(*int32)(unsafe.Add(a, uint32(f+4))) = Y
	q = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dJ != 0 {
		b = k
		goto a
	}
	am = Fn231(m, l0)
	a = m.M
	if am == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bG != dK {
		an = bG
		goto aF
	}
	dL = Fn64(m, l0)
	a = m.M
	if dL < 0 {
		goto aG
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = dM
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(dN+an<<2)))
	dO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dO != 24 {
		bI = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an + 1
	bI = bH
aH:
	bJ = bI
aI:
	if bJ == 0 {
		goto i
	}
	ao = Fn233(m, l0)
	a = m.M
	if ao == 0 {
		goto i
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq+-1 < ap {
		D = ap
		goto E
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq<<2 + dP + -4
	bK = aq
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bL+-4) < 3 {
		goto aK
	}
	if bL != 0 {
		D = as
		goto E
	}
aK:
	bM = bK + -1
	if 0 < bM {
		ar = ar + -4
		bK = bM
		goto aJ
	}
	D = as
E:
	if D == 0 {
		b = ap
		goto a
	}
	bN = 20
	dQ = *(*int32)(unsafe.Add(a, uint32(D+bN)))
	dR = *(*int32)(unsafe.Add(a, uint32(D+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+bN)))
	if am != 0 {
		goto aL
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dU, 16875078)
	a = m.M
	s = dT
j:
	if s == 0 {
		goto aM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if dX == 0 {
		b = s
		goto a
	}
aM:
	bO = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(dY+88)))
	if bP == bO {
		bQ = bO
		goto aN
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = dZ
aN:
	if bQ != 0 {
		goto b
	}
	b = s
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = 0
	goto az
aC:
	if ah == 0 {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dF, 16875042)
		a = m.M
		r = dE
		goto h
	}
	g = Fn4698(m, dB, 36)
	a = m.M
	if g == 0 {
		r = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dA
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dz
	*(*int32)(unsafe.Add(a, uint32(g+24))) = y
	*(*int32)(unsafe.Add(a, uint32(g+20))) = z
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ah
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 13
	*(*int32)(unsafe.Add(a, uint32(g+4))) = af
	r = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d0 != 0 {
		b = k
		goto a
	}
	at = Fn231(m, l0)
	a = m.M
	if at == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != d1 {
		au = bR
		goto aO
	}
	d2 = Fn64(m, l0)
	a = m.M
	if d2 < 0 {
		goto aP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = d3
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(d4+au<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if d5 != 49 {
		bT = 0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au + 1
	bT = bS
aQ:
	bU = bT
aR:
	if bU == 0 {
		goto k
	}
	av = Fn233(m, l0)
	a = m.M
	if av == 0 {
		goto k
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ax+-1 < aw {
		E = aw
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = ax<<2 + d6 + -4
	bV = ax
aS:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(bW+-4) < 3 {
		goto aT
	}
	if bW != 0 {
		E = az
		goto F
	}
aT:
	bX = bV + -1
	if 0 < bX {
		ay = ay + -4
		bV = bX
		goto aS
	}
	E = az
F:
	if E == 0 {
		b = aw
		goto a
	}
	bY = 5
	bZ = 20
	d7 = *(*int32)(unsafe.Add(a, uint32(E+bZ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+bZ)))
	if at != 0 {
		goto aU
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, eb, 16875078)
	a = m.M
	F = ea
l:
	ee = m.G0
	G = ee - 16
	m.G0 = G
	if F != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = 0
G:
	m.G0 = G + 16
	if H == 0 {
		goto aW
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej == 0 {
		b = H
		goto a
	}
aW:
	b0 = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if b1 == b0 {
		b2 = b0
		goto aX
	}
	el = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = el
aX:
	if b2 != 0 {
		goto b
	}
	b = H
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = 0
	goto aI
aL:
	if ao == 0 {
		dV = 0
		dW = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dW, 16875042)
		a = m.M
		s = dV
		goto j
	}
	h = Fn4698(m, dS, 36)
	a = m.M
	if h == 0 {
		s = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int32)(unsafe.Add(a, uint32(h+32))) = dR
	*(*int32)(unsafe.Add(a, uint32(h+28))) = dQ
	*(*int32)(unsafe.Add(a, uint32(h+24))) = y
	*(*int32)(unsafe.Add(a, uint32(h+20))) = z
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(h+4))) = am
	s = h
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	em = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if em == 0 {
		goto aY
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en != 0 {
		b = k
		goto a
	}
	b3 = l0 + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 + 1
	if b4 == 4000 {
		goto aZ
	}
	eo = Fn4805(m)
	a = m.M
	ep = Fn3721(m, eo, 1)
	a = m.M
	if ep == 0 {
		goto a0
	}
aZ:
	Fn95(m, l0)
	a = m.M
a0:
	eq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eq == 0 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	N = er
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
aY:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if eK != 0 {
		b = k
		goto a
	}
	cd = Fn233(m, l0)
	a = m.M
	if cd != 0 {
		b = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	b = 0
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bU = 0
	goto aR
aU:
	if av == 0 {
		ec = 0
		ed = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ed, 16875042)
		a = m.M
		F = ec
		goto l
	}
	i = Fn4698(m, d9, 36)
	a = m.M
	if i == 0 {
		F = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	*(*int32)(unsafe.Add(a, uint32(i+32))) = d8
	*(*int32)(unsafe.Add(a, uint32(i+28))) = d7
	*(*int32)(unsafe.Add(a, uint32(i+24))) = y
	*(*int32)(unsafe.Add(a, uint32(i+20))) = z
	*(*int32)(unsafe.Add(a, uint32(i+12))) = av
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(i+4))) = at
	F = i
	goto l
aV:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if bY <= ef {
		H = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = 16838310
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bY
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	ei = Fn88(m, l0, eh, eg, 16867267, G)
	a = m.M
	H = ei
	goto G
a1:
	b5 = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	es = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b6 == 4000 {
		goto a2
	}
	et = Fn4805(m)
	a = m.M
	eu = Fn3721(m, et, 1)
	a = m.M
	if eu == 0 {
		goto a3
	}
a2:
	Fn95(m, l0)
	a = m.M
a3:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ev != 0 {
		goto n
	}
	b7 = l0 + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ew = Fn70(m, l0, 14)
	a = m.M
	if ew != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex != 0 {
		goto n
	}
	ey = Fn70(m, l0, 15)
	a = m.M
	if ey != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b8
	ez = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ez != 0 {
		goto n
	}
	eA = Fn70(m, l0, 31)
	a = m.M
	if eA != 0 {
		goto o
	}
n:
	b9 = l0 + 88
	eB = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = eB + -1
H:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = es
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	N = eJ
	goto m
o:
	ca = l0 + 88
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + -1
	aA = Fn70(m, l0, 721)
	a = m.M
	if aA == 0 {
		goto H
	}
	aB = Fn233(m, l0)
	a = m.M
	if aB == 0 {
		goto H
	}
	cb = 0
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	eE = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	eF = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	Fn198(m, l0, eD, eE, eF, eG, eH, 16946720, cb)
	a = m.M
	eI = Fn4117(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if eI == cb {
		N = cc
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = cc
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = b
	co = 8
	eV = *(*int32)(unsafe.Add(a, uint32(l0+co)))
	*(*int32)(unsafe.Add(a, uint32(I+co))) = eV
	aC = 0
	goto B
am:
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(t+ck))) = b
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	cl = eQ + n<<2
	eR = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 28
	eS = *(*int32)(unsafe.Add(a, uint32(eR+cm)))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = eS
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	cn = 8
	eT = *(*int32)(unsafe.Add(a, uint32(l0+cn)))
	*(*int32)(unsafe.Add(a, uint32(t+cn))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(eU+cm))) = t
	aC = 0
	goto B
}
func Fn264(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, j, ao, ap, s, E, aq, ar, cd, as, at, au, av, ce, aw, ax int32
	var cf, cg, ch, ay, ci, cj, az, t, ck, aA, cl, cm, aB, K, aC, cn int32
	var i, l, aD, aE, co, cp, aF, u, cq, aG, cr, n, aH, cs, aI, ct int32
	var aJ, cu, aK, cv, cw, aL, cx, L, F, c, N, aM, v, G, aN, aO int32
	var cy, aP, aQ, aR, aS, cz, d, cA, k, cB, cC, cD, cE, aT, H, I int32
	var O, aU, cF, cG, cH, P, cI, aV, cJ, aW, aX, aY, cK, cL, cM, Q int32
	var cN, o, cO, cP, aZ, a0, cQ, cR, a1, cS, cT, cU, cV, a2, w, cW int32
	var a3, R, cX, S, a4, T, a5, a6, x, a7, a8, cY, cZ, c0, c1, c2 int32
	var c3, c4, e, p, c5, a9, c6, ba, c7, bb, c8, U, bc, c9, da, db int32
	var V, dc, bd, dd, be, bf, W, bg, de, df, dg, X, dh, bh, di, bi int32
	var bj, dj, bk, Y, dk, Z, bl, aa, bm, bn, y, bo, dl, dm, dn, do int32
	var dp, dq, dr, f, bp, q, ds, bq, dt, br, du, bs, dv, ab, bt, dw int32
	var bu, ac, dx, ad, bv, ae, bw, bx, z, dy, by, dz, dA, J, dB, dC int32
	var dD, dE, g, A, dF, bz, dG, bA, dH, bB, dI, af, bC, dJ, dK, dL int32
	var ag, dM, bD, dN, bE, bF, ah, dO, bG, bH, dP, dQ, dR, ai, dS, bI int32
	var dT, bJ, bK, dU, bL, aj, dV, ak, bM, al, bN, bO, B, dW, dX, bP int32
	var dY, dZ, bQ, bR, d0, d1, d2, h, C, d3, bS, d4, bT, d5, bU, d6 int32
	var am, d7, d8, bV, d9, bW, ea, bX, eb, b, bY, bZ, ec, b0, b1, ed int32
	var ee, b2, D, ef, b3, eg, r, b4, eh, b5, ei, b6, ej, b7, ek, el int32
	var b8, em, an, b9, en, ca, eo, cb int32
	cc = m.G0
	j = cc - 16
	m.G0 = j
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto k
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
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if ax != cf {
		ay = ax
		goto E
	}
	cg = Fn64(m, l0)
	a = m.M
	if cg < 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = ch
E:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+ay<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if az == 0 {
		goto m
	}
	t = az
G:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck != 1201 {
		goto H
	}
	aA = 8
	cl = *(*int32)(unsafe.Add(a, uint32(t+aA)))
	*(*int32)(unsafe.Add(a, uint32(l0+aA))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(j+aw))) = cm
	K = 1
n:
	if K == 0 {
		goto I
	}
	aC = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cn + -1
o:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = eo
J:
	m.G0 = j + 16
	return cb
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ce, 16915269)
	a = m.M
	goto l
D:
	E = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(s+788)))
	ar = 8192
	if uint32(aq+ar) < uint32(E) {
		av = 0
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if cd != 0 {
		at = 1
		au = aq
		goto L
	}
	Fn3722(m, s)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(s+788)))
	at = base.B2i32(uint32(E) <= uint32(as+ar))
	au = as
L:
	av = at & base.B2i32(uint32(au+-16384) <= uint32(E))
K:
	m.G0 = E
	if av == 0 {
		goto l
	}
	goto k
I:
	i = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = 1201
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	if aF == 0 {
		goto M
	}
	u = aF
N:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if cq == aD {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aG != 0 {
		u = aG
		goto N
	}
M:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn4698(m, cr, 16)
	a = m.M
	if n != 0 {
		goto P
	}
	L = -1
p:
	if L != 0 {
		goto q
	}
	F = l0 + 88
	c = l0 + 60
	N = l
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aM + 1
	if aM == 4000 {
		goto r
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
	goto n
m:
	K = 0
	goto n
H:
	aB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aB != 0 {
		t = aB
		goto G
	}
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bY + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ca + -1
	cb = 0
	goto J
q:
	b9 = l0 + 88
	en = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = en + -1
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = aE
	aL = 8
	cx = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(u+aL))) = cx
	L = 0
	goto p
P:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(n+aH))) = aE
	cs = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = cs + l<<2
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	cu = *(*int32)(unsafe.Add(a, uint32(ct+aJ)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cu
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aK = 8
	cv = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(n+aK))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(cw+aJ))) = n
	L = 0
	goto p
u:
	d = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != cB {
		goto S
	}
	cC = Fn64(m, l0)
	a = m.M
	if cC < 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if cD != 0 {
		b = d
		goto a
	}
S:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(cE+k<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	I = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	O = Fn264(m, l0)
	a = m.M
	if O == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aU != cF {
		P = aU
		goto T
	}
	cG = Fn64(m, l0)
	a = m.M
	if cG < 0 {
		goto U
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cH
T:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(cI+P<<2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cJ != 23 {
		aW = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aW = aV
V:
	aX = aW
W:
	if aX == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aY != cK {
		Q = aY
		goto X
	}
	cL = Fn64(m, l0)
	a = m.M
	if cL < 0 {
		goto Y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = cM
X:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(cN+Q<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if cO != 1 {
		a2 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	cP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aZ = Fn759(m, cP)
	a = m.M
	if aZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
f:
	if w == 0 {
		goto d
	}
	cW = Fn66(m, 1, 22, l0)
	a = m.M
	if cW == 0 {
		goto d
	}
	a3 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < a3 {
		x = a3
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cX + -4
	a4 = R
aa:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a5+-4) < 3 {
		goto ab
	}
	if a5 != 0 {
		x = T
		goto w
	}
ab:
	a6 = a4 + -1
	if 0 < a6 {
		S = S + -4
		a4 = a6
		goto aa
	}
	x = T
w:
	if x == 0 {
		b = d
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a8 = 20
	cY = *(*int32)(unsafe.Add(a, uint32(x+a8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(x+24)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	if O != 0 {
		goto ac
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, c2, 16913400)
	a = m.M
	p = c1
g:
	if p == 0 {
		goto ad
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5 == 0 {
		b = p
		goto a
	}
ad:
	a9 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(c6+88)))
	if ba == a9 {
		bb = a9
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = c7
ae:
	if bb == 0 {
		b = p
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ca = eb + -1
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cz, 16915269)
	a = m.M
	goto u
R:
	G = m.G0
	aN = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aO = 8192
	if uint32(aN+aO) < uint32(G) {
		aS = 0
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if cy != 0 {
		aQ = 1
		aR = aN
		goto ag
	}
	Fn3722(m, v)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aQ = base.B2i32(uint32(G) <= uint32(aP+aO))
	aR = aP
ag:
	aS = aQ & base.B2i32(uint32(aR+-16384) <= uint32(G))
af:
	m.G0 = G
	if aS == 0 {
		goto u
	}
	goto r
a:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec != 0 {
		ca = bZ
		goto t
	}
	if b == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b0 <= N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	b1 = 1201
	ed = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+l<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	if b2 == 0 {
		goto ah
	}
	D = b2
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if ef == b1 {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != 0 {
		D = b3
		goto ai
	}
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn4698(m, eg, 16)
	a = m.M
	if r != 0 {
		goto ak
	}
	an = -1
x:
	if an == 0 {
		N = b0
		goto Q
	}
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8 != 0 {
		b = d
		goto a
	}
	U = Fn264(m, l0)
	a = m.M
	if U == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != c9 {
		V = bc
		goto al
	}
	da = Fn64(m, l0)
	a = m.M
	if da < 0 {
		goto am
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = db
al:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(dc+V<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dd != 9 {
		be = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	be = bd
an:
	bf = be
ao:
	if bf == 0 {
		goto c
	}
	W = Fn239(m, l0)
	a = m.M
	if W == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bg != de {
		X = bg
		goto ap
	}
	df = Fn64(m, l0)
	a = m.M
	if df < 0 {
		goto aq
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = dg
ap:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(dh+X<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bh)))
	if di != 10 {
		bi = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	bi = bh
ar:
	bj = bi
as:
	if bj == 0 {
		goto c
	}
	dj = Fn66(m, 1, 22, l0)
	a = m.M
	if dj == 0 {
		goto c
	}
	bk = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y+-1 < bk {
		y = bk
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = Y<<2 + dk + -4
	bl = Y
at:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bm+-4) < 3 {
		goto au
	}
	if bm != 0 {
		y = aa
		goto y
	}
au:
	bn = bl + -1
	if 0 < bn {
		Z = Z + -4
		bl = bn
		goto at
	}
	y = aa
y:
	if y == 0 {
		b = d
		goto a
	}
	bo = 20
	dl = *(*int32)(unsafe.Add(a, uint32(y+bo)))
	dm = *(*int32)(unsafe.Add(a, uint32(y+24)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0+bo)))
	if U != 0 {
		goto av
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dp, 16789993)
	a = m.M
	q = do
h:
	if q == 0 {
		goto aw
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds == 0 {
		b = q
		goto a
	}
aw:
	bq = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(dt+88)))
	if br == bq {
		bs = bq
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(br+4)))
	bs = du
ax:
	if bs == 0 {
		b = q
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = 0
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto f
v:
	w = a2
	goto f
Z:
	a0 = Fn75(m, l0, aZ)
	a = m.M
	if a0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a1 = 20
	cS = *(*int32)(unsafe.Add(a, uint32(o+a1)))
	cT = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	cV = Fn3510(m, a0, 1, cQ, cR, cS, cT, cU)
	a = m.M
	a2 = cV
	goto v
ac:
	if a7 == 0 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, c4, 16913361)
		a = m.M
		p = c3
		goto g
	}
	e = Fn4698(m, c0, 36)
	a = m.M
	if e == 0 {
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cZ
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cY
	*(*int32)(unsafe.Add(a, uint32(e+24))) = H
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(e+4))) = O
	p = e
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if dv != 0 {
		b = d
		goto a
	}
	ab = Fn264(m, l0)
	a = m.M
	if ab == 0 {
		goto i
	}
	bt = Fn226(m, l0)
	a = m.M
	if bt == 0 {
		goto i
	}
	dw = Fn66(m, 1, 22, l0)
	a = m.M
	if dw == 0 {
		goto i
	}
	bu = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac+-1 < bu {
		z = bu
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = ac<<2 + dx + -4
	bv = ac
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(bw+-4) < 3 {
		goto az
	}
	if bw != 0 {
		z = ae
		goto z
	}
az:
	bx = bv + -1
	if 0 < bx {
		ad = ad + -4
		bv = bx
		goto ay
	}
	z = ae
z:
	if z == 0 {
		b = d
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z+24)))
	by = 20
	dz = *(*int32)(unsafe.Add(a, uint32(z+by)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	J = Fn3603(m, 1, dA)
	a = m.M
	if J == 0 {
		goto aA
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bt
aA:
	if J != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ab != 0 {
		goto aC
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dE, 16893340)
	a = m.M
	A = dD
A:
	if A == 0 {
		goto aD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if dF == 0 {
		b = A
		goto a
	}
aD:
	bz = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*int32)(unsafe.Add(a, uint32(dG+88)))
	if bA == bz {
		bB = bz
		goto aE
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	bB = dH
aE:
	if bB == 0 {
		b = A
		goto a
	}
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = 0
	goto as
av:
	if W == 0 {
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dr, 16790033)
		a = m.M
		q = dq
		goto h
	}
	f = Fn4698(m, dn, 36)
	a = m.M
	if f == 0 {
		q = 0
		goto h
	}
	bp = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dm
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dl
	*(*int32)(unsafe.Add(a, uint32(f+bp))) = H
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = W
	*(*int32)(unsafe.Add(a, uint32(f+4))) = U
	q = f
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if dI != 0 {
		b = d
		goto a
	}
	af = Fn264(m, l0)
	a = m.M
	if af == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bC != dJ {
		ag = bC
		goto aF
	}
	dK = Fn64(m, l0)
	a = m.M
	if dK < 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dL
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(dM+ag<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dN != 7 {
		bE = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bE = bD
aH:
	bF = bE
aI:
	if bF == 0 {
		goto e
	}
	ah = Fn238(m, l0)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO != 0 {
		goto j
	}
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(l0+bG)))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bH != dP {
		ai = bH
		goto aJ
	}
	dQ = Fn64(m, l0)
	a = m.M
	if dQ < 0 {
		goto aK
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = dR
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(dS+ai<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dT != bG {
		bJ = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai + 1
	bJ = bI
aL:
	bK = bJ
aM:
	if bK == 0 {
		goto e
	}
	dU = Fn66(m, 1, 22, l0)
	a = m.M
	if dU == 0 {
		goto e
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj+-1 < bL {
		B = bL
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = aj<<2 + dV + -4
	bM = aj
aN:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bN+-4) < 3 {
		goto aO
	}
	if bN != 0 {
		B = al
		goto B
	}
aO:
	bO = bM + -1
	if 0 < bO {
		ak = ak + -4
		bM = bO
		goto aN
	}
	B = al
B:
	if B == 0 {
		b = d
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B+24)))
	dX = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if ah != 0 {
		goto aP
	}
	bP = 0
	bQ = bP
	bR = bP
aQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if af != 0 {
		goto aR
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, d2, 16893340)
	a = m.M
	C = d1
C:
	if C == 0 {
		goto aS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d3 == 0 {
		b = C
		goto a
	}
aS:
	bS = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bT == bS {
		bU = bS
		goto aT
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	bU = d5
aT:
	if bU == 0 {
		b = C
		goto a
	}
	goto b
aC:
	g = Fn4698(m, dC, 36)
	a = m.M
	if g == 0 {
		A = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dy
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dz
	*(*int32)(unsafe.Add(a, uint32(g+24))) = H
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = J
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ab
	A = g
	goto A
aU:
	bV = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if bW == bV {
		bX = bV
		goto aV
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	bX = ea
aV:
	if bX == 0 {
		b = am
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d6 != 0 {
		b = d
		goto a
	}
	am = Fn240(m, l0)
	a = m.M
	if am == 0 {
		goto j
	}
	d7 = Fn66(m, 1, 22, l0)
	a = m.M
	if d7 == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aU
	}
	b = am
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bF = 0
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = 0
	goto aM
aP:
	dY = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bQ = dZ
	bR = dY
	goto aQ
aR:
	h = Fn4698(m, d0, 36)
	a = m.M
	if h == 0 {
		C = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 17
	*(*int32)(unsafe.Add(a, uint32(h+32))) = dW
	*(*int32)(unsafe.Add(a, uint32(h+28))) = dX
	*(*int32)(unsafe.Add(a, uint32(h+24))) = H
	*(*int32)(unsafe.Add(a, uint32(h+20))) = I
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bR
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bQ
	*(*int32)(unsafe.Add(a, uint32(h+4))) = af
	C = h
	goto C
aj:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = b
	b8 = 8
	em = *(*int32)(unsafe.Add(a, uint32(l0+b8)))
	*(*int32)(unsafe.Add(a, uint32(D+b8))) = em
	an = 0
	goto x
ak:
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(r+b4))) = b
	eh = *(*int32)(unsafe.Add(a, uint32(l0+b4)))
	b5 = eh + l<<2
	ei = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = 28
	ej = *(*int32)(unsafe.Add(a, uint32(ei+b6)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ej
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	b7 = 8
	ek = *(*int32)(unsafe.Add(a, uint32(l0+b7)))
	*(*int32)(unsafe.Add(a, uint32(r+b7))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(el+b6))) = r
	an = 0
	goto x
}
func Fn686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, k, a5, E, a6, F, G, a7, H, d, r, a8, a9, I, ba, J int32
	var bb, bc, bd, be, bf, bg, f, s, K, L, bh, b, N, bi, bj, bk int32
	var bl, g, O, bm, P, Q, R, h, S, T, t, U, V, W, X, u int32
	var Y, bn, Z, i, v, e, aa, l, ab, bo, bp, ac, ad, j, o, bq int32
	var ae, af, ag, ah, ai, br, w, x, aj, bs, p, ak, al, q, am, an int32
	var n, ao, bt, ap, bu, aq, bv, ar, bw, bx, as, by, at, bz, bA, bB int32
	var bC, bD, bE, au, av, aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF int32
	var bF, bG, aG, z, aH, aI, bH, aJ, aK, A, aL, aM, bI, aN, B, aO int32
	var aP, aQ, aR, aS, aT, bJ, aU, bK, aV, C, aW, aX, bL, D, aY, aZ int32
	var a0, bM, a1, a2, a3, c int32
	_, _ = bg, bE
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(a5+80)))
	if E != 0 {
		goto u
	}
	F = 0
v:
	if F == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = Fn662(m, l0, G, G, l1)
	a = m.M
	if a7 == -1 {
		goto x
	}
	H = 20198636
y:
	c = H
a:
	m.G0 = k + 16
	return c
w:
	d = Fn571(m, l1)
	a = m.M
	if d != 0 {
		goto z
	}
	r = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if I == r {
		J = r
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ba
A:
	bb = Fn4118(m, J, a8)
	a = m.M
	if bb == 0 {
		c = r
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = Fn4103(m, bf, 16856101, k)
	a = m.M
	c = be
	goto a
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	F = base.B2i32(a6 != 0)
	goto v
x:
	H = 0
	goto y
z:
	f = Fn503(m, l1, 32)
	a = m.M
	if f != -1 {
		goto B
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		c = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		c = s
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = s
	goto a
B:
	if -1 < f {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bh, 16907705)
	a = m.M
b:
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		c = t
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		c = t
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = t
	goto a
D:
	W = b + 20
	X = 16
	u = h + X
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(b+X))) = u
	Y = 8
	bn = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bn
	*(*int32)(unsafe.Add(a, uint32(b+Y))) = f
	Z = Fn572(m, d)
	a = m.M
	if Z == 0 {
		aQ = N
		goto g
	}
	i = 0
	v = f
	e = Z
	aa = u
	l = 2147483630
E:
	ab = k + 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	if e != 0 {
		goto F
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	n = -1
h:
	if n != -1 {
		goto G
	}
	ao = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if ap == ao {
		aq = ao
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bu
H:
	if aq == 0 {
		goto i
	}
I:
	ar = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if as == ar {
		at = ar
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = by
J:
	bz = Fn4118(m, at, bw)
	a = m.M
	if bz == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if bB&16 == 0 {
		goto j
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = Fn4103(m, bD, 17047456, bC)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	y = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		c = y
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		c = y
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = y
	goto a
C:
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = N
	if -1 < f {
		goto K
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bj, 16907759)
	a = m.M
	h = bi
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
K:
	if f == 0 {
		h = 20268832
		goto c
	}
	if !(uint32(f) < 2147483631) {
		bk = 0
		bl = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bl, 16928966)
		a = m.M
		h = bk
		goto c
	}
	g = Fn2372(m, f+17)
	a = m.M
	if g == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = O + 1
M:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = f
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+16))) = uint8(bm)
	Q = g
N:
	R = Q
O:
	h = R
	goto c
L:
	P = Fn4137(m)
	a = m.M
	if P != 0 {
		Q = P
		goto N
	}
	R = 0
	goto O
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	aT = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bJ+88)))
	if aU == aT {
		aV = aT
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bK
P:
	if aV == 0 {
		goto Q
	}
	C = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		c = C
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = C
	goto a
R:
	aQ = aO
	goto g
S:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if i < v {
		aN = v
		B = aa
		goto o
	}
	if l != 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1132(m, bF)
	a = m.M
	c = bG
	goto a
i:
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bv, 17038282)
	a = m.M
	goto I
G:
	if uint32(n) < 256 {
		goto S
	}
	goto i
F:
	bo = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	ac = bp & 16777216
	if ac != 0 {
		j = e
		goto r
	}
	ad = Fn507(m, e)
	a = m.M
	if ad != 0 {
		j = ad
		goto r
	}
	n = -1
	goto h
r:
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(o) {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	q = bq * (1 - o&3)
d:
	if ac != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	n = q
	goto h
U:
	ae = 3
	af = int32(uint32(o) >> (uint(ae) % 32))
	ag = o & ae
	ah = 1 - ag
	ai = af<<2 + j
	br = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	w = br
	x = ai + 4
	aj = af + -1
V:
	if 4 <= uint32(w) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	p = bs | w<<30
	ak = aj + -1
	if 0 < ak {
		w = p
		x = x + -4
		aj = ak
		goto V
	}
	if p < 0 {
		goto W
	}
	q = p * ah
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah
	q = -1
	goto d
W:
	if uint32(ag) < 2 {
		goto f
	}
	al = -2147483648
	if p == al {
		q = al
		goto d
	}
	goto f
o:
	*(*uint8)(unsafe.Add(a, uint32(B+i))) = uint8(n)
	aO = i + 1
	aP = Fn572(m, d)
	a = m.M
	if aP != 0 {
		i = aO
		v = aN
		e = aP
		aa = B
		l = l + -1
		goto E
	}
	goto R
T:
	aG = 1
	if i != 0 {
		goto X
	}
	z = aG
Y:
	if z < l {
		goto Z
	}
	aH = l
aa:
	aI = aH + i
	bH = Fn644(m, b, aI)
	a = m.M
	if -1 < bH {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	A = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		c = A
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		c = A
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = A
	goto a
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = aI
	B = bI
	goto o
X:
	z = i >> (uint(aG) % 32)
	goto Y
Z:
	aH = z
	goto aa
Q:
	bL = Fn644(m, b, aQ)
	a = m.M
	if -1 < bL {
		goto ac
	}
	D = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		c = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		c = D
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = D
	goto a
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bM = Fn662(m, l0, a0, a0, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	if bM == -1 {
		goto ad
	}
	a3 = 20198636
ae:
	c = a3
	goto a
ad:
	a3 = 0
	goto ae
}
func Fn944(m *base.Module, l0 int32) {
	a := m.M
	var az, c, y, z, A, B, C, aA, D, E, t, u, aB, aC, aD, F int32
	var v, G, aE, w, H, I, aF, aG, J, K, aH, d, L, aI, aJ, e int32
	var N, O, P, aK, aL, x, Q, f, R, S, g, T, U, h, V, W int32
	var i, X, Y, j, Z, aa, k, ab, ac, l, ad, ae, n, af, ag, o int32
	var ah, ai, aj, p, ak, al, am, aM, q, an, ao, aN, r, ap, aq, ar int32
	var aO, s, as, at, aP, aQ, b, au, av, aw, ax, ay int32
	var aR int64
	az = m.G0
	c = az - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(y+8)))
		aR = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = aR + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < A {
			C = A
		} else {
			B = 1
			*(*int32)(unsafe.Add(a, uint32(l0))) = B
			C = B
		}
		aA = 0
		D = *(*int32)(unsafe.Add(a, _consts[9]))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
		if E == aA {
			w = C
		} else {
			t = E
			u = D + 5724
			for {
				if t&1 == 0 {
				} else {
					aB = *(*int32)(unsafe.Add(a, uint32(u)))
					aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 1, l0)
					a = m.M
					if -1 < aC {
					} else {
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
						*(*int32)(unsafe.Add(a, uint32(c))) = 16968630
						aD = m.G0
						F = 16
						v = aD - F
						m.G0 = v
						*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
						Fn4120(m, 16981837, c, 0)
						a = m.M
						m.G0 = v + F
					}
				}
				G = int32(uint32(t)>>1) & 127
				if G != 0 {
					t = G
					u = u + 4
					continue
				}
				break
				break
			}
			aE = *(*int32)(unsafe.Add(a, uint32(l0)))
			w = aE
		}
		if 1073741823 < w {
		} else {
			H = w + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = H
			if H != 0 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(l0+68)))
				aF = 0
				aG = *(*int32)(unsafe.Add(a, _consts[9]))
				J = aG + I&4095<<3
				K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
				if K == aF {
				} else {
					aH = *(*int32)(unsafe.Add(a, uint32(K+68)))
					if aH != I {
					} else {
						*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[12]))) = 0
					}
				}
				d = *(*int32)(unsafe.Add(a, uint32(l0+124)))
				if d == 0 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(d)))
					if L < 1 {
					} else {
						aI = 0
						aJ = *(*int32)(unsafe.Add(a, _consts[9]))
						e = 4504
						N = aI
						O = L
						for {
							P = *(*int32)(unsafe.Add(a, uint32(aJ+e)))
							if P == 0 {
								x = O
							} else {
								aK = *(*int32)(unsafe.Add(a, uint32(d+e)+uint32(_consts[13])))
								m.T0[P].(func(*base.Module, int32))(m, aK)
								a = m.M
								aL = *(*int32)(unsafe.Add(a, uint32(d)))
								x = aL
							}
							Q = N + 1
							if Q < x {
								e = e + 4
								N = Q
								O = x
								continue
							}
							break
							break
						}
					}
					Fn2365(m, d)
					a = m.M
				}
				f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				if f == 0 {
				} else {
					R = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < R {
					} else {
						S = R + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = S
						if S != 0 {
						} else {
							Fn2144(m, f)
							a = m.M
						}
					}
				}
				g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if g == 0 {
				} else {
					T = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < T {
					} else {
						U = T + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = U
						if U != 0 {
						} else {
							Fn2144(m, g)
							a = m.M
						}
					}
				}
				h = *(*int32)(unsafe.Add(a, uint32(l0+72)))
				if h == 0 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < V {
					} else {
						W = V + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = W
						if W != 0 {
						} else {
							Fn2144(m, h)
							a = m.M
						}
					}
				}
				i = *(*int32)(unsafe.Add(a, uint32(l0+76)))
				if i == 0 {
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(i)))
					if 1073741823 < X {
					} else {
						Y = X + -1
						*(*int32)(unsafe.Add(a, uint32(i))) = Y
						if Y != 0 {
						} else {
							Fn2144(m, i)
							a = m.M
						}
					}
				}
				j = *(*int32)(unsafe.Add(a, uint32(l0+80)))
				if j == 0 {
				} else {
					Z = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < Z {
					} else {
						aa = Z + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = aa
						if aa != 0 {
						} else {
							Fn2144(m, j)
							a = m.M
						}
					}
				}
				k = *(*int32)(unsafe.Add(a, uint32(l0+84)))
				if k == 0 {
				} else {
					ab = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < ab {
					} else {
						ac = ab + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = ac
						if ac != 0 {
						} else {
							Fn2144(m, k)
							a = m.M
						}
					}
				}
				l = *(*int32)(unsafe.Add(a, uint32(l0+88)))
				if l == 0 {
				} else {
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
				n = *(*int32)(unsafe.Add(a, uint32(l0+92)))
				if n == 0 {
				} else {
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
				o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
				if o == 0 {
				} else {
					ah = *(*int32)(unsafe.Add(a, uint32(o)))
					if 1073741823 < ah {
					} else {
						ai = ah + -1
						*(*int32)(unsafe.Add(a, uint32(o))) = ai
						if ai != 0 {
						} else {
							Fn2144(m, o)
							a = m.M
						}
					}
				}
				aj = *(*int32)(unsafe.Add(a, uint32(l0+104)))
				if aj == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(aj)))
					if p == 0 {
					} else {
						ak = *(*int32)(unsafe.Add(a, uint32(p)))
						if 1073741823 < ak {
						} else {
							al = ak + -1
							*(*int32)(unsafe.Add(a, uint32(p))) = al
							if al != 0 {
							} else {
								Fn2144(m, p)
								a = m.M
							}
						}
					}
					am = l0 + 104
					aM = *(*int32)(unsafe.Add(a, uint32(am)))
					q = *(*int32)(unsafe.Add(a, uint32(aM+8)))
					if q == 0 {
					} else {
						an = *(*int32)(unsafe.Add(a, uint32(q)))
						if 1073741823 < an {
						} else {
							ao = an + -1
							*(*int32)(unsafe.Add(a, uint32(q))) = ao
							if ao != 0 {
							} else {
								Fn2144(m, q)
								a = m.M
							}
						}
					}
					aN = *(*int32)(unsafe.Add(a, uint32(am)))
					r = *(*int32)(unsafe.Add(a, uint32(aN+12)))
					if r == 0 {
					} else {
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
					ar = l0 + 104
					aO = *(*int32)(unsafe.Add(a, uint32(ar)))
					s = *(*int32)(unsafe.Add(a, uint32(aO+4)))
					if s == 0 {
					} else {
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
					aP = *(*int32)(unsafe.Add(a, uint32(ar)))
					Fn2365(m, aP)
					a = m.M
				}
				aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
				if aQ == 0 {
				} else {
					Fn3367(m, l0)
					a = m.M
				}
				b = *(*int32)(unsafe.Add(a, uint32(l0+112)))
				if b == 0 {
				} else {
					au = *(*int32)(unsafe.Add(a, uint32(b+32)))
					if au == 0 {
					} else {
						Fn2365(m, au)
						a = m.M
					}
					av = *(*int32)(unsafe.Add(a, uint32(b+68)))
					if av == 0 {
					} else {
						Fn2365(m, av)
						a = m.M
					}
					aw = *(*int32)(unsafe.Add(a, uint32(b+72)))
					if aw == 0 {
					} else {
						Fn2365(m, aw)
						a = m.M
					}
					ax = *(*int32)(unsafe.Add(a, uint32(b+76)))
					if ax == 0 {
					} else {
						Fn2365(m, ax)
						a = m.M
					}
					ay = *(*int32)(unsafe.Add(a, uint32(b+80)))
					if ay == 0 {
					} else {
						Fn2365(m, ay)
						a = m.M
					}
					Fn2365(m, b)
					a = m.M
				}
				Fn2375(m, l0)
				a = m.M
			}
		}
		m.G0 = c + 16
		return
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn948(m *base.Module, l0 int32) int32 {
	a := m.M
	var c5, b, e, aS, aT, aU, c6, aV, c7, z, c8, F, G, c9, da, aW int32
	var l, aX, ag, aY, aZ, a0, H, db, dc, ah, a1, a2, a3, a4, a5, a6 int32
	var ai, a7, dd, a8, de, aj, df, a9, ba, dg, j, bb, dh, w, bc, bd int32
	var di, be, x, bf, bg, bh, dj, A, dk, I, J, dl, dm, bi, n, bj int32
	var ak, bk, bl, bm, K, dn, do, al, bn, bo, bp, bq, br, bs, am, bt int32
	var dp, bu, dq, an, bv, dr, B, ds, L, N, dt, du, bw, o, bx, ao int32
	var by, bz, bA, O, dv, dw, ap, bB, bC, bD, bE, bF, bG, aq, bH, dx int32
	var bI, dy, ar, bJ, dz, C, dA, P, Q, dB, dC, bK, p, bL, as, bM int32
	var bN, bO, R, dD, dE, at, bP, bQ, bR, bS, bT, bU, au, bV, dF, bW int32
	var dG, av, bX, bY, dH, S, g, dI, dJ, T, U, dK, dL, bZ, b0, aw int32
	var D, b1, b2, b3, b4, b5, ax, b6, dM, b7, dN, d, V, b8, dO, b9 int32
	var ca, cb, cc, cd, ce, ay, cf, cg, W, q, dP, dQ, X, Y, dR, dS int32
	var ch, ci, az, E, cj, ck, cl, cm, cn, aA, co, dT, cp, dU, f, aB int32
	var aC, dV, dW, dX, Z, cq, dY, aa, aD, aE, aF, cr, cs, dZ, aG, aH int32
	var d0, ct, cu, cv, aI, cw, aJ, aK, d1, d2, d3, ab, cx, d4, ac, aL int32
	var aM, aN, cy, cz, d5, aO, r, cA, cB, cC, cD, aP, cE, cF, cG, cH int32
	var ad, d6, s, d7, k, d8, t, ae, af, cI, cJ, cK, u, cL, cM, aQ int32
	var cN, cO, v, cP, cQ, aR, cR, cS, cT, y, h, i, cU, cV, cW, cX int32
	var cY, cZ, c int32
	var c0, d9, ea, eb, c1, c2, c3 float64
	var ec, ed, c4 int64
	c5 = m.G0
	b = c5 - 96
	m.G0 = b
	if l0 == 20198636 {
		goto c
	}
	if l0 == 20214836 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20157512 {
		goto c
	}
	if e == 20189268 {
		goto c
	}
	if e != 20225472 {
		goto D
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS <= 1073741823 {
		goto E
	}
	c = l0
a:
	m.G0 = b + 96
	return c
D:
	if e == 20150792 {
		goto F
	}
	if e != 20154224 {
		goto G
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aU {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU + 1
I:
	c6 = Fn2574(m, e, l0)
	a = m.M
	c = c6
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS + 1
	c = l0
	goto a
G:
	if e != 20182860 {
		goto J
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	if base.F64_ne(c0, float64(0)) != 0 {
		goto l
	}
	if -1 < base.I64_reinterpret_f64(c0) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 20182860
	aV = 3
	c7 = m.G0
	z = c7 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	c8 = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if G == c8 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15]))) = da + -1
	Fn2197(m, G)
	a = m.M
	l = G
L:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	aX = aV
	ag = l + 16
	aY = 0
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aZ + 4
	a0 = 1
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY&a0 != 0 {
		ah = a0
		goto N
	}
	db = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+85))))
	ah = int32(uint32(dc&64) >> 6)
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(ag))) = H
	a2 = aX + -1
	if a2 != 0 {
		aX = a2
		ag = ag + 4
		aY = ah
		goto M
	}
	if ah == 0 {
		aj = l
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ai = l + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = ai
	a7 = l + -4
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | dd&3
	a8 = a3 + 3824
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = de + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	aj = l
m:
	m.G0 = z + 16
	c = aj
	goto a
J:
	if e != 20158236 {
		goto P
	}
	j = b + 80
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bb == 20158236 {
		goto Q
	}
	dh = Fn2627(m, bb, 20158236)
	a = m.M
	if dh == 0 {
		goto R
	}
Q:
	ec = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ed
f:
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+88))
	c2 = float64(0)
	c4 = 0
	be = base.F64_eq(c1, c2) & base.B2i32(base.I64_reinterpret_f64(c1) < c4)
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+80))
	bf = base.F64_eq(c3, c2) & base.B2i32(base.I64_reinterpret_f64(c3) < c4)
	if bf != 1 {
		goto n
	}
	if be == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20150616
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bg = 3
	bh = 16
	dj = m.G0
	A = dj - bh
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b + bh
	dk = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if J == dk {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = dm + -1
	Fn2197(m, J)
	a = m.M
	n = J
T:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	bj = bg
	ak = n + 16
	bk = 0
U:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bl + 4
	bm = 1
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bk&bm != 0 {
		al = bm
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(K+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+85))))
	al = int32(uint32(do&64) >> 6)
V:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
W:
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	bo = bj + -1
	if bo != 0 {
		bj = bo
		ak = ak + 4
		bk = al
		goto U
	}
	if al == 0 {
		an = n
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = n + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = am
	bt = n + -4
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | dp&3
	bu = bp + 3824
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = am
	an = n
o:
	m.G0 = A + 16
	c = an
	goto a
l:
	df = 20182860
	a9 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = a9 + 1
X:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ba {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba + 1
Y:
	dg = Fn2574(m, df, l0)
	a = m.M
	c = dg
	goto a
Z:
	aj = 0
	goto m
K:
	aW = Fn4222(m, 20216096, aV)
	a = m.M
	if aW != 0 {
		l = aW
		goto L
	}
	goto Z
P:
	if e != 20216096 {
		goto aa
	}
	S = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		goto ab
	}
	d = 20309452
g:
	if d == 0 {
		c = S
		goto a
	}
	if g < 1 {
		goto p
	}
	V = 16
	b8 = g
ac:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	b9 = Fn948(m, dO)
	a = m.M
	if b9 != 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		c = S
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		c = S
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = S
	goto a
R:
	w = Fn974(m, l0)
	a = m.M
	if w == 0 {
		goto ae
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(w+16)))
	ea = *(*float64)(unsafe.Add(a, uint32(w+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto q
	}
	Fn2144(m, w)
	a = m.M
q:
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = d9
	*(*float64)(unsafe.Add(a, uint32(j))) = ea
	goto f
ae:
	di = Fn4117(m)
	a = m.M
	if di != 0 {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(j))) = -4616189618054758400
		goto f
	}
	eb = Fn1341(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(j))) = eb
	goto f
n:
	if be == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 20150632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bv = 3
	dr = m.G0
	B = dr - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b + 32
	ds = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	if N == ds {
		goto ag
	}
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = du + -1
	Fn2197(m, N)
	a = m.M
	o = N
ah:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	bx = bv
	ao = o + 16
	by = 0
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bz + 4
	bA = 1
	O = *(*int32)(unsafe.Add(a, uint32(bz)))
	if by&bA != 0 {
		ap = bA
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+85))))
	ap = int32(uint32(dw&64) >> 6)
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(ao))) = O
	bC = bx + -1
	if bC != 0 {
		bx = bC
		ao = ao + 4
		by = ap
		goto ai
	}
	if ap == 0 {
		ar = o
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3836)))
	bF = bE + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aq = o + -8
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = o + -4
	dx = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG | dx&3
	bI = bD + 3824
	dy = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dy + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	ar = o
r:
	m.G0 = B + 16
	c = ar
	goto a
al:
	an = 0
	goto o
S:
	bi = Fn4222(m, 20216096, bg)
	a = m.M
	if bi != 0 {
		n = bi
		goto T
	}
	goto al
af:
	if bf == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bJ = 3
	dz = m.G0
	C = dz - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b + 48
	dA = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	if Q == dA {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))) = dC + -1
	Fn2197(m, Q)
	a = m.M
	p = Q
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	bL = bJ
	as = p + 16
	bM = 0
ap:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bN + 4
	bO = 1
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bM&bO != 0 {
		at = bO
		goto aq
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+85))))
	at = int32(uint32(dE&64) >> 6)
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	bQ = bL + -1
	if bQ != 0 {
		bL = bQ
		as = as + 4
		bM = at
		goto ap
	}
	if at == 0 {
		av = p
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+3836)))
	bT = bS + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = p + -8
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	bV = p + -4
	dF = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU | dF&3
	bW = bR + 3824
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	av = p
s:
	m.G0 = C + 16
	c = av
	goto a
as:
	ar = 0
	goto r
ag:
	bw = Fn4222(m, 20216096, bv)
	a = m.M
	if bw != 0 {
		o = bw
		goto ah
	}
	goto as
am:
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 1
at:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY + 1
au:
	dH = Fn2574(m, x, l0)
	a = m.M
	c = dH
	goto a
av:
	av = 0
	goto s
an:
	bK = Fn4222(m, 20216096, bJ)
	a = m.M
	if bK != 0 {
		p = bK
		goto ao
	}
	goto av
aa:
	if e != 20214160 {
		goto aw
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != 0 {
		goto ax
	}
	f = 20309452
h:
	if f == 0 {
		c = W
		goto a
	}
	aB = b + 80
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aC == 20213584 {
		goto d
	}
	if aC == 20214160 {
		goto d
	}
	dV = Fn2627(m, aC, 20213584)
	a = m.M
	if dV != 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dX = Fn2627(m, dW, 20214160)
	a = m.M
	if dX != 0 {
		goto d
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	aG = -1
t:
	if aG == 0 {
		goto u
	}
	aH = f + 16
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ct = Fn948(m, d0)
	a = m.M
	if ct != 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		c = W
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	aI = 0
	if cv == aI {
		cG = aI
		cH = f
		goto v
	}
	c = aI
	goto a
ab:
	if !(-1 < g) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto g
	}
	if 20 < uint32(g) {
		goto aA
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[9]))
	T = dJ + g<<3
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if U == dI {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = dL + -1
	Fn2197(m, U)
	a = m.M
	aw = U
aB:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	D = aw
aC:
	b1 = g << 2
	if b1 == 0 {
		goto aD
	}
	base.MemoryFill(m, D+16, int32(0), b1)
aD:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+3836)))
	b4 = b3 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = D + -8
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax
	b6 = D + -4
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 | dM&3
	b7 = b2 + 3824
	dN = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dN + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax
	d = D
	goto g
x:
	d = 0
	goto g
aE:
	b0 = Fn4137(m)
	a = m.M
	if b0 != 0 {
		D = b0
		goto aC
	}
	goto x
w:
	bZ = Fn4222(m, 20216096, g)
	a = m.M
	if bZ != 0 {
		aw = bZ
		goto aB
	}
	goto x
aA:
	if 536870907 < uint32(g) {
		goto aE
	}
	goto w
p:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ce {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce + 1
aG:
	ay = Fn2574(m, d, l0)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		c = ay
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		c = ay
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = ay
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d+V))) = b9
	cc = b8 + -1
	if cc != 0 {
		V = V + 4
		b8 = cc
		goto ac
	}
	goto p
aw:
	if e != 20214992 {
		goto aH
	}
	ad = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn948(m, d6)
	a = m.M
	if s == ad {
		goto y
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = Fn948(m, d7)
	a = m.M
	if k == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = Fn948(m, d8)
	a = m.M
	if t != 0 {
		goto aI
	}
	y = ad
	h = k
	i = 0
b:
	if s == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	c = y
	goto a
ax:
	if !(-1 < q) {
		Fn4147(m, 16960884, 40)
		a = m.M
		f = 0
		goto h
	}
	if 20 < uint32(q) {
		goto aJ
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[9]))
	X = dQ + q<<3
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	if Y == dP {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = dS + -1
	Fn2197(m, Y)
	a = m.M
	az = Y
aK:
	*(*int32)(unsafe.Add(a, uint32(az+12))) = -1
	E = az
aL:
	cj = q << 2
	if cj == 0 {
		goto aM
	}
	base.MemoryFill(m, E+16, int32(0), cj)
aM:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+3836)))
	cm = cl + 4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aA = E + -8
	*(*int32)(unsafe.Add(a, uint32(cn))) = aA
	co = E + -4
	dT = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cn | dT&3
	cp = ck + 3824
	dU = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = dU + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm))) = aA
	f = E
	goto h
A:
	f = 0
	goto h
aN:
	ci = Fn4137(m)
	a = m.M
	if ci != 0 {
		E = ci
		goto aL
	}
	goto A
z:
	ch = Fn4222(m, 20216096, q)
	a = m.M
	if ch != 0 {
		az = ch
		goto aK
	}
	goto A
aJ:
	if 536870907 < uint32(q) {
		goto aN
	}
	goto z
v:
	Fn2144(m, cH)
	a = m.M
	c = cG
	goto a
u:
	r = Fn2461(m, f)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto B
	}
	Fn2144(m, f)
	a = m.M
B:
	if r == 0 {
		c = W
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cC + 1
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cD + 1
aP:
	aP = Fn2574(m, r, l0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		c = aP
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		c = aP
		goto a
	}
	cG = aP
	cH = r
	goto v
d:
	Z = *(*int32)(unsafe.Add(a, uint32(aB)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cq < Z {
		cr = Z
		goto aQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = dY + Z<<3
	aD = Z
aR:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto aS
	}
	if aE != 20214372 {
		goto aT
	}
aS:
	aF = aD + 1
	if aF <= cq {
		aa = aa + 8
		aD = aF
		goto aR
	}
	cr = aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	aG = 0
	goto t
aT:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + cs
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aE
	dZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = dZ
	aG = cs
	goto t
az:
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct
	cw = 4
	aJ = b + 80
	aK = *(*int32)(unsafe.Add(a, uint32(l0+cw)))
	if aK == 20213584 {
		goto e
	}
	if aK == 20214160 {
		goto e
	}
	d1 = Fn2627(m, aK, 20213584)
	a = m.M
	if d1 != 0 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = Fn2627(m, d2, 20214160)
	a = m.M
	if d3 != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	aO = -1
C:
	if aO != 0 {
		aH = aH + cw
		goto ay
	}
	goto u
e:
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cx < ab {
		cy = ab
		goto aU
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = d4 + ab<<3
	aL = ab
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aM == 0 {
		goto aW
	}
	if aM != 20214372 {
		goto aX
	}
aW:
	aN = aL + 1
	if aN <= cx {
		ac = ac + 8
		aL = aN
		goto aV
	}
	cy = aN
aU:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
	aO = 0
	goto C
aX:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + cz
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aM
	d5 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = d5
	aO = cz
	goto C
y:
	cT = 0
	y = ad
	h = cT
	i = cT
	goto b
aH:
	v = Fn1649(m, l0)
	a = m.M
	if v != 0 {
		goto aY
	}
	c = 0
	goto a
aI:
	if k != 0 {
		goto aZ
	}
	ae = 20198636
a0:
	if s != 0 {
		goto a1
	}
	af = 20198636
a2:
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cI + 1
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ + 1
a4:
	if t != 0 {
		goto a5
	}
	cK = 20198636
a6:
	u = Fn2524(m, af, ae, cK)
	a = m.M
	if u == 0 {
		y = ad
		h = k
		i = t
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cL + 1
a7:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cM {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cM + 1
a8:
	aQ = Fn2574(m, u, l0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		y = aQ
		h = k
		i = t
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		y = aQ
		h = k
		i = t
		goto b
	}
	Fn2144(m, u)
	a = m.M
	y = aQ
	h = k
	i = t
	goto b
aZ:
	ae = k
	goto a0
a1:
	af = s
	goto a2
a5:
	cK = t
	goto a6
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cP + 1
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
ba:
	aR = Fn2574(m, v, l0)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		c = aR
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		c = aR
		goto a
	}
	Fn2144(m, v)
	a = m.M
	c = aR
	goto a
}
func Fn1207(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, bM, b, c, ah, bN, bO, O, ai, bP, i, d, aj, ak, al, am int32
	var p, j, bQ, an, bR, ao, bS, ap, bT, x, aq, ar, P, as, at, au int32
	var Q, R, bU, S, av, aw, ax, ay, az, h, y, bV, aA, bW, aB, bX int32
	var aC, bY, z, aD, aE, aF, aG, aH, T, aI, bZ, U, aJ, aK, aL, aM int32
	var aN, q, k, b0, aO, b1, aP, b2, aQ, b3, A, aR, aS, V, aT, aU int32
	var W, X, b4, Y, aV, e, aW, B, b5, Z, b6, b7, aX, w, C, b8 int32
	var aY, aZ, a0, a1, a2, r, a3, a4, b9, a5, a6, a7, ca, a8, cb, D int32
	var l, f, g, cc, aa, a9, ba, cd, bb, E, bc, ce, cf, bd, be, n int32
	var F, cg, bf, bg, bh, bi, bj, ch, ab, ac, bk, ci, G, bl, bm, H int32
	var bn, bo, ad, cj, s, bp, ck, cl, bq, br, cm, t, bs, cn, co, bt int32
	var I, bu, bv, bw, cp, cq, bx, by, o, J, cr, bz, bA, bB, bC, bD int32
	var cs, ae, af, bE, ct, K, bF, bG, L, bH, bI, ag, bJ, cu, u, bK int32
	var cv, cw, bL, v int32
	N = 0
	bM = m.G0
	b = bM - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if c == N {
		f = N
		goto e
	}
	ah = 0
	bN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if bO&16 == ah {
		f = ah
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if O&32 == 0 {
		goto r
	}
	if O&64 != 0 {
		goto s
	}
	ai = 28
t:
	i = c + ai
u:
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < 1 {
		goto v
	}
	switch int32(uint32(O)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aK = d & 3
	aL = 0
	if uint32(d) < 4 {
		aS = aL
		V = aL
		goto y
	}
	aM = 0
	aN = aM
	q = i
	k = 2
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b0 == 47 {
		goto A
	}
	aO = aN
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b1 == 47 {
		goto C
	}
	aP = aO
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b2 == 47 {
		goto E
	}
	aQ = aP
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b3 == 47 {
		goto G
	}
	A = aQ
H:
	aR = k + 4
	if aM-d&2147483644+aR != 2 {
		aN = A
		q = q + 16
		k = aR
		goto z
	}
	if aK == 0 {
		e = A
		goto a
	}
	aS = A
	V = k + 2
y:
	aT = aS
	aU = aK
	W = i + V<<2
	X = V + 1
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b4 == 47 {
		goto J
	}
	Y = aT
K:
	aV = aU + -1
	if aV != 0 {
		aT = Y
		aU = aV
		W = W + 4
		X = X + 1
		goto I
	}
	e = Y
a:
	if e != 0 {
		goto L
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
M:
	f = c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if g == 0 {
		aa = N
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aa = base.B2i32(cc == 20189268)
N:
	if f != 0 {
		goto l
	}
	if aa != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if a9 != 0 {
		goto O
	}
	ba = 20198636
P:
	cd = Fn2152(m, ba)
	a = m.M
	v = cd
b:
	m.G0 = b + 48
	return v
r:
	bP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = bP
	goto u
s:
	ai = 20
	goto t
L:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e != 0 {
		goto m
	}
	if d < B {
		goto m
	}
	b5 = Fn3182(m, c)
	a = m.M
	l = b5
c:
	if l != 0 {
		f = l
		goto e
	}
	v = 0
	goto b
w:
	aw = d & 3
	ax = 0
	if uint32(d) < 4 {
		aE = ax
		aF = ax
		goto Q
	}
	ay = 0
	az = ay
	h = 2
R:
	y = i + h
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y+-2))))
	if bV == 47 {
		goto S
	}
	aA = az
T:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if bW == 47 {
		goto U
	}
	aB = aA
V:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bX == 47 {
		goto W
	}
	aC = aB
X:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if bY == 47 {
		goto Y
	}
	z = aC
Z:
	aD = h + 4
	if ay-d&2147483644+aD != 2 {
		az = z
		h = aD
		goto R
	}
	if aw == 0 {
		e = z
		goto a
	}
	aE = z
	aF = h + 2
Q:
	aG = aE
	aH = aw
	T = aF
aa:
	aI = T + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	if bZ == 47 {
		goto ab
	}
	U = aG
ac:
	aJ = aH + -1
	if aJ != 0 {
		aG = U
		aH = aJ
		T = aI
		goto aa
	}
	e = U
	goto a
x:
	aj = d & 3
	ak = 0
	if uint32(d) < 4 {
		ar = ak
		P = ak
		goto ad
	}
	al = 0
	am = al
	p = i
	j = 2
ae:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bQ == 47 {
		goto af
	}
	an = am
ag:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if bR == 47 {
		goto ah
	}
	ao = an
ai:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bS == 47 {
		goto aj
	}
	ap = ao
ak:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if bT == 47 {
		goto al
	}
	x = ap
am:
	aq = j + 4
	if al-d&2147483644+aq != 2 {
		am = x
		p = p + 8
		j = aq
		goto ae
	}
	if aj == 0 {
		e = x
		goto a
	}
	ar = x
	P = j + 2
ad:
	as = 1
	at = ar
	au = aj
	Q = i + P<<(uint(as)%32)
	R = P + as
an:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if bU == 47 {
		goto ao
	}
	S = at
ap:
	av = au + -1
	if av != 0 {
		at = S
		au = av
		Q = Q + 2
		R = R + 1
		goto an
	}
	e = S
	goto a
af:
	an = j + -1
	goto ag
ah:
	ao = j
	goto ai
aj:
	ap = j + 1
	goto ak
al:
	x = j + 2
	goto am
ao:
	S = R
	goto ap
S:
	aA = h + -1
	goto T
U:
	aB = h
	goto V
W:
	aC = h + 1
	goto X
Y:
	z = h + 2
	goto Z
ab:
	U = aI
	goto ac
A:
	aO = k + -1
	goto B
C:
	aP = k
	goto D
E:
	aQ = k + 1
	goto F
G:
	A = k + 2
	goto H
J:
	Y = X
	goto K
m:
	if e < 0 {
		goto aq
	}
	if d < B {
		goto ar
	}
	Z = B
as:
	if -1 < Z {
		goto at
	}
aq:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, b7, 16929449)
	a = m.M
	l = b6
	goto c
at:
	aX = 20275416
	if d < e {
		D = aX
		goto d
	}
	if B <= e {
		D = aX
		goto d
	}
	w = Z - e
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C&64 == 0 {
		goto au
	}
	if C&32 == 0 {
		goto av
	}
	aY = c + 20
aw:
	aZ = aY + e
	if w != 1 {
		goto ax
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	a1 = a0 & 255
	if a0 < 0 {
		goto ay
	}
	a2 = a1*24 + 20302276
az:
	l = a2
	goto c
ar:
	Z = d
	goto as
d:
	l = D
	goto c
au:
	a6 = c + 28
	a7 = int32(uint32(C)>>2) & 7
	if C&32 != 0 {
		a8 = a6
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = ca
aA:
	cb = Fn3056(m, a7, a8+a7*e, w)
	a = m.M
	D = cb
	goto d
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aY = b8
	goto aw
ax:
	r = Fn3042(m, w, 127)
	a = m.M
	if r != 0 {
		goto aB
	}
	l = 0
	goto c
ay:
	a2 = a1<<5 + 20301252
	goto az
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if a3&32 == 0 {
		goto aC
	}
	if a3&64 != 0 {
		goto aD
	}
	a4 = 28
aE:
	a5 = r + a4
aF:
	if w == 0 {
		D = r
		goto d
	}
	base.MemoryCopy(m, a5, aZ, w)
	l = r
	goto c
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	a5 = b9
	goto aF
aD:
	a4 = 20
	goto aE
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bb != 0 {
		goto aG
	}
	E = 20198636
aH:
	if base.B2i32(f != 0)&aa != 1 {
		goto aI
	}
	bc = b + 44
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	if g != 0 {
		goto aJ
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	ad = -1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	cj = m.G0
	s = cj - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	bp = s + 12
	Fn2994(m, bp)
	a = m.M
	ck = Fn3065(m, bp, 17035032, b)
	a = m.M
	if -1 < ck {
		goto aK
	}
	Fn2998(m, s+12)
	a = m.M
	bq = 0
aL:
	m.G0 = s + 48
	I = bq
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		v = I
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		v = I
		goto b
	}
	Fn2144(m, f)
	a = m.M
	v = I
	goto b
O:
	ba = a9
	goto P
aG:
	E = bb
	goto aH
aN:
	bw = b + 44
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	if g != 0 {
		goto aO
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	ag = -1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bJ = b + 32
	cu = m.G0
	u = cu - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bJ
	bK = u + 12
	Fn2994(m, bK)
	a = m.M
	cv = Fn3065(m, bK, 17035018, bJ)
	a = m.M
	if -1 < cv {
		goto aP
	}
	Fn2998(m, u+12)
	a = m.M
	bL = 0
aQ:
	m.G0 = u + 48
	v = bL
	goto b
aI:
	if f == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = b + 16
	cm = m.G0
	t = cm - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = br
	bs = t + 12
	Fn2994(m, bs)
	a = m.M
	cn = Fn3065(m, bs, 17036810, br)
	a = m.M
	if -1 < cn {
		goto aR
	}
	Fn2998(m, t+12)
	a = m.M
	bt = 0
aS:
	m.G0 = t + 48
	I = bt
	goto aM
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	bd = cf & 16777216
	if bd != 0 {
		n = g
		goto p
	}
	be = Fn507(m, g)
	a = m.M
	if be != 0 {
		n = be
		goto p
	}
	ad = -1
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(F) {
		goto aT
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n+12)))
	H = cg * (1 - F&3)
f:
	if bd != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	ad = H
	goto n
aT:
	bf = 3
	bg = int32(uint32(F) >> (uint(bf) % 32))
	bh = F & bf
	bi = 1 - bh
	bj = bg<<2 + n
	ch = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	ab = ch
	ac = bj + 4
	bk = bg + -1
aU:
	if 4 <= uint32(ab) {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = ci | ab<<30
	bl = bk + -1
	if 0 < bl {
		ab = G
		ac = ac + -4
		bk = bl
		goto aU
	}
	if G < 0 {
		goto aV
	}
	H = G * bi
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bi
	H = -1
	goto f
aV:
	if uint32(bh) < 2 {
		goto h
	}
	bm = -2147483648
	if G == bm {
		H = bm
		goto f
	}
	goto h
aK:
	cl = Fn3011(m, s+12)
	a = m.M
	bq = cl
	goto aL
aR:
	co = Fn3011(m, t+12)
	a = m.M
	bt = co
	goto aS
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+84)))
	bx = cq & 16777216
	if bx != 0 {
		o = g
		goto q
	}
	by = Fn507(m, g)
	a = m.M
	if by != 0 {
		o = by
		goto q
	}
	ag = -1
	goto o
q:
	J = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 15 < uint32(J) {
		goto aW
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o+12)))
	L = cr * (1 - J&3)
i:
	if bx != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	ag = L
	goto o
aW:
	bz = 3
	bA = int32(uint32(J) >> (uint(bz) % 32))
	bB = J & bz
	bC = 1 - bB
	bD = bA<<2 + o
	cs = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	ae = cs
	af = bD + 4
	bE = bA + -1
aX:
	if 4 <= uint32(ae) {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	K = ct | ae<<30
	bF = bE + -1
	if 0 < bF {
		ae = K
		af = af + -4
		bE = bF
		goto aX
	}
	if K < 0 {
		goto aY
	}
	L = K * bC
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bC
	L = -1
	goto i
aY:
	if uint32(bB) < 2 {
		goto k
	}
	bG = -2147483648
	if K == bG {
		L = bG
		goto i
	}
	goto k
aP:
	cw = Fn3011(m, u+12)
	a = m.M
	bL = cw
	goto aQ
}
func Fn2380(m *base.Module, l0 int32) {
	a := m.M
	var aU, c, b, Y, aV, Z, i, aW, aX, aa, aY, ab, j, aZ, ac, ad int32
	var ae, k, af, ag, l, ah, a0, n, a1, ai, a2, aj, o, a3, ak, a4 int32
	var a5, a6, a7, al, a8, am, p, a9, an, ao, ba, ap, q, bb, bc, r int32
	var bd, s, be, bf, aq, ar, bg, as, t, bh, bi, u, bj, v, bk, bl int32
	var at, au, bm, av, w, bn, bo, x, bp, y, bq, br, bs, d, aw, bt int32
	var ax, z, bu, bv, bw, bx, by, bz, ay, bA, az, A, bB, aA, aB, bC int32
	var aC, B, bD, bE, C, bF, D, bG, bH, aD, aE, aF, bI, aG, E, bJ int32
	var bK, F, bL, G, bM, bN, aH, aI, aJ, bO, aK, H, bP, bQ, I, bR int32
	var J, bS, bT, aL, aM, aN, bU, aO, K, bV, bW, L, bX, N, bY, bZ int32
	var b0, e, f, b1, O, aP, b2, P, b3, g, Q, b4, b5, R, S, b6 int32
	var b7, aQ, T, b8, aR, U, b9, V, ca, cb, W, cc, X, cd, ce, cf int32
	var cg, ch, ci, aS, h, aT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, aZ, a1, a3, a7, a9, bb, bc, bf, bh, bi, bl, bn, bo, br, bs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bz, bB, bD, bE, bH, bJ, bK, bN, bP, bQ, bT, bV, bW, bZ, b0
	_, _, _, _, _, _, _ = b3, b4, b5, b8, cb, ce, cf
	aU = m.G0
	c = aU - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l0
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = c + 240
	aV = m.G0
	Z = 16
	i = aV - Z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	aW = Fn12717(m, b, 16999305, Y)
	a = m.M
	m.G0 = i + Z
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l0+-4))))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aX
	aa = c + 224
	aY = m.G0
	ab = 16
	j = aY - ab
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	aZ = Fn12717(m, b, 17059251, aa)
	a = m.M
	m.G0 = j + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-7))))
	ad = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-8))))
	k = 16
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-6))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-5))))
	l = (ac<<(uint(ad)%32)|ae<<(uint(k)%32)|af)<<(uint(ad)%32) | ag
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	ah = c + 208
	a0 = m.G0
	n = a0 - k
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	a1 = Fn12717(m, b, 17055625, ah)
	a = m.M
	m.G0 = n + k
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 12884901891
	ai = c + 192
	a2 = m.G0
	aj = 16
	o = a2 - aj
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	a3 = Fn12717(m, b, 17052342, ai)
	a = m.M
	m.G0 = o + aj
	ak = l0 + -1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a4 != 253 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-2))))
	if a5 != 253 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-3))))
	if a6 != 253 {
		goto b
	}
	a7 = Fn12646(m, 17057474, 28, 1, b)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 4
	d = l0 + l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d
	aw = c + 112
	bt = m.G0
	ax = 16
	z = bt - ax
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	bu = Fn12717(m, b, 17052305, aw)
	a = m.M
	m.G0 = z + ax
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bv != 253 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bw != 253 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bx != 253 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if by != 253 {
		goto a
	}
	bz = Fn12646(m, 17057474, 28, 1, b)
	a = m.M
p:
	if l == 0 {
		goto d
	}
	b0 = Fn12646(m, 16999341, 14, 1, b)
	a = m.M
	if uint32(d) <= uint32(l0) {
		goto c
	}
	e = 0
q:
	f = l0 + e
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	O = 16
	aP = c + O
	b2 = m.G0
	P = b2 - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aP
	b3 = Fn12717(m, b, 16785668, aP)
	a = m.M
	m.G0 = P + O
	g = 1
	Q = e + g
	b4 = base.B2i32(uint32(d) <= uint32(f+g))
	if uint32(d) <= uint32(f+g) {
		goto r
	}
	if uint32(e) < 7 {
		e = Q
		goto q
	}
r:
	if uint32(d) <= uint32(f+g) {
		goto c
	}
	if 9 <= ae<<24|ac<<16|af<<8|ag-Q {
		goto s
	}
	R = l0 + Q
t:
	if uint32(d) <= uint32(R) {
		goto c
	}
	S = R
u:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	b7 = m.G0
	aQ = 16
	T = b7 - aQ
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	b8 = Fn12717(m, b, 16785668, c)
	a = m.M
	m.G0 = T + aQ
	aR = S + 1
	if uint32(aR) < uint32(d) {
		S = aR
		goto u
	}
c:
	U = 10
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == b9 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == ca {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(U)
d:
	W = 10
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == cc {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X == cd {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
v:
	cf = Fn12620(m, b)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < cg {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = ch
g:
	if -1 < h {
		aT = h
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 8
	aT = -1
x:
	Fn5174(m, aT, l0)
	a = m.M
	m.G0 = c + 256
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 253
	al = c + 176
	a8 = m.G0
	am = 16
	p = a8 - am
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	a9 = Fn12717(m, b, 17056583, al)
	a = m.M
	m.G0 = p + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-3))))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 3
	ao = c + 160
	ba = m.G0
	ap = 16
	q = ba - ap
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	bb = Fn12717(m, b, 16785617, ao)
	a = m.M
	m.G0 = q + ap
	if an == 253 {
		goto y
	}
	bc = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
y:
	r = 10
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == bd {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == be {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 2
	ar = c + 144
	bg = m.G0
	as = 16
	t = bg - as
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	bh = Fn12717(m, b, 16785617, ar)
	a = m.M
	m.G0 = t + as
	if aq == 253 {
		goto A
	}
	bi = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
A:
	u = 10
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == bj {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == bk {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	au = c + 128
	bm = m.G0
	av = 16
	w = bm - av
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	bn = Fn12717(m, b, 16785617, au)
	a = m.M
	m.G0 = w + av
	if at == 253 {
		goto C
	}
	bo = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
C:
	x = 10
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == bp {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == bq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
D:
	bs = Fn12646(m, 17056796, 146, 1, b)
	a = m.M
	goto o
h:
	bf = Fn12636(m, b, r)
	a = m.M
	goto z
i:
	bl = Fn12636(m, b, u)
	a = m.M
	goto B
j:
	br = Fn12636(m, b, x)
	a = m.M
	goto D
a:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 253
	ay = c + 96
	bA = m.G0
	az = 16
	A = bA - az
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	bB = Fn12717(m, b, 17056583, ay)
	a = m.M
	m.G0 = A + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	aB = c + 80
	bC = m.G0
	aC = 16
	B = bC - aC
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
	bD = Fn12717(m, b, 16785641, aB)
	a = m.M
	m.G0 = B + aC
	if aA == 253 {
		goto E
	}
	bE = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
E:
	C = 10
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == bF {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D == bG {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(C)
F:
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+aD))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD
	aF = c + 64
	bI = m.G0
	aG = 16
	E = bI - aG
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aF
	bJ = Fn12717(m, b, 16785641, aF)
	a = m.M
	m.G0 = E + aG
	if aE == 253 {
		goto G
	}
	bK = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
G:
	F = 10
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == bL {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == bM {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
H:
	aH = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aH))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	aJ = c + 48
	bO = m.G0
	aK = 16
	H = bO - aK
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aJ
	bP = Fn12717(m, b, 16785641, aJ)
	a = m.M
	m.G0 = H + aK
	if aI == 253 {
		goto I
	}
	bQ = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
I:
	I = 10
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == bR {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == bS {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
J:
	aL = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aL))))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	aN = c + 32
	bU = m.G0
	aO = 16
	K = bU - aO
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	bV = Fn12717(m, b, 16785641, aN)
	a = m.M
	m.G0 = K + aO
	if aM == 253 {
		goto K
	}
	bW = Fn12646(m, 16988008, 9, 1, b)
	a = m.M
K:
	L = 10
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == bX {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == bY {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(L)
L:
	goto p
k:
	bH = Fn12636(m, b, C)
	a = m.M
	goto F
l:
	bN = Fn12636(m, b, F)
	a = m.M
	goto H
m:
	bT = Fn12636(m, b, I)
	a = m.M
	goto J
n:
	bZ = Fn12636(m, b, L)
	a = m.M
	goto L
s:
	b5 = Fn12646(m, 17019356, 4, 1, b)
	a = m.M
	R = d + -8
	goto t
e:
	cb = Fn12636(m, b, U)
	a = m.M
	goto d
f:
	ce = Fn12636(m, b, W)
	a = m.M
	goto v
w:
	ci = Fn12614(m, b)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ci == 0 {
		h = aS
		goto g
	}
	Fn12615(m, b)
	a = m.M
	h = aS
	goto g
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 20214372 {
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
	Fn2144(m, p)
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
	Fn2365(m, t)
	a = m.M
y:
	e = 0
a:
	m.G0 = b + 64
	return e
t:
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 20213584 {
		goto e
	}
	if r == 20214160 {
		goto e
	}
	Y = 20213584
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
	af = 20214160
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
	am = Fn2484(m, l0, l1)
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
	i = Fn571(m, l1)
	a = m.M
	if i == 0 {
		e = aI
		goto a
	}
	aJ = Fn572(m, i)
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
	if bj != 20225472 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aK != -1 {
		aP = aK
		goto m
	}
J:
	aL = Fn2165(m, d)
	a = m.M
	if aL != -1 {
		aP = aL
		goto m
	}
	o = Fn4125(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	if bk == aM {
		goto K
	}
	Fn4105(m, o)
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
	Fn2144(m, i)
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
	Fn2144(m, d)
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
	if g != 20214372 {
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
	Fn2144(m, h)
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
	Fn2144(m, h)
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
	Fn2144(m, g)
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
	au = Fn2442(m, l0, g, bg, b)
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
	*(*int32)(unsafe.Add(a, uint32(I))) = 20214372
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
	Fn2144(m, J)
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
	Fn2144(m, g)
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
	Fn2144(m, i)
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
	Fn2144(m, d)
	a = m.M
s:
	a2 = Fn572(m, i)
	a = m.M
	if a2 != 0 {
		d = a2
		goto I
	}
	goto l
m:
	aQ = 0
	aR = Fn2442(m, l0, d, aP, l+12)
	a = m.M
	if aQ <= aR {
		goto Z
	}
	j = -1
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	bl = Fn4103(m, aM, 17037031, l)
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
	Fn2144(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(N))) = 20214372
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
	Fn2144(m, O)
	a = m.M
	j = P
	goto b
H:
	if 50000 < R {
		goto aa
	}
	a8 = 2
ab:
	br = Fn2437(m, l0, R<<(uint(a8)%32))
	a = m.M
	e = br
	goto a
aa:
	a8 = 1
	goto ab
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, y, b, p, q, az, A, P, i, aA, Q, aB, R, aC, S, aD int32
	var T, U, V, W, X, Y, Z, B, g, r, l, f, aa, aE, aF, ab int32
	var s, h, C, ac, aG, aH, aI, ad, ae, t, D, af, aJ, j, u, v int32
	var aK, ag, E, F, aL, w, ah, aM, G, ai, aj, H, aN, k, aO, ak int32
	var aP, aQ, I, J, al, K, am, aR, an, L, ao, aS, aT, aU, ap, aV int32
	var aW, aX, aq, ar, z, N, aY, aZ, c, d, e, a0, as, x, n, o int32
	var at, a1, au, av, O, aw, a2, ax int32
	_, _, _, _ = aA, aB, aC, aD
	ay = m.G0
	y = ay - 16
	m.G0 = y
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(b) <= 423 {
		goto n
	}
	p = -424
	q = 80
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	A = az
	P = p + b
o:
	if A == 0 {
		goto i
	}
	i = A + P
	if i == 0 {
		goto i
	}
	aA = base.B2i32(423 < uint32(b))
	if 423 < uint32(b) {
		goto p
	}
	Q = -384
q:
	aB = base.B2i32(383 < uint32(b))
	if 383 < uint32(b) {
		goto r
	}
	R = -372
s:
	aC = base.B2i32(371 < uint32(b))
	if 371 < uint32(b) {
		goto t
	}
	S = -228
u:
	aD = base.B2i32(227 < uint32(b))
	if 227 < uint32(b) {
		goto v
	}
	T = -212
w:
	if 423 < uint32(b) {
		goto x
	}
	U = 52
y:
	if 383 < uint32(b) {
		goto z
	}
	V = 56
A:
	if 371 < uint32(b) {
		goto B
	}
	W = 48
C:
	if 227 < uint32(b) {
		goto D
	}
	X = 40
E:
	Y = l0 + 156
	Z = l0 + 84
	B = 0
	g = l1
	r = B
	l = B
	f = B
F:
	aa = g + 24
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	aF = Fn2632(m, l0, aE, y+12)
	a = m.M
	if 0 < aF {
		goto G
	}
	if i == l0+112 {
		goto H
	}
	ab = f
I:
	x = r
	n = l
	o = ab
e:
	at = g + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if a1 == b {
		g = at
		r = x
		l = n
		f = o
		goto F
	}
	if x != 0 {
		goto J
	}
	au = o
K:
	if o != 0 {
		goto L
	}
	av = n
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if l2 == 0 {
		goto j
	}
	ax = at
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
j:
	m.G0 = y + 16
	return
n:
	if !(uint32(b) <= 383) {
		p = -384
		q = 52
		goto b
	}
	if !(uint32(b) <= 371) {
		p = -372
		q = 56
		goto b
	}
	if !(uint32(b) <= 227) {
		p = -228
		q = 48
		goto b
	}
	if uint32(b) < 212 {
		A = l0
		P = b
		goto o
	}
	p = -212
	q = 40
	goto b
i:
	O = l1
O:
	aw = O + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(O+32)))
	if a2 == b {
		O = aw
		goto O
	}
	if l2 == 0 {
		goto j
	}
	ax = aw
	goto N
p:
	Q = -424
	goto q
r:
	R = Q
	goto s
t:
	S = R
	goto u
v:
	T = S
	goto w
x:
	U = 80
	goto y
z:
	V = U
	goto A
B:
	W = V
	goto C
D:
	X = W
	goto E
G:
	s = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = s & -2
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 20159776 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG != aH {
		goto c
	}
	aI = base.I32_div_s(g-20218128, int32(28))
	ad = aI * 11
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[22]))))
	if uint32(ae) < 2 {
		goto Q
	}
	t = 0
	D = ad + 20535729
	af = ae
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j = *(*int32)(unsafe.Add(a, uint32(aJ*28)+uint32(_consts[23])))
	if uint32(j) <= 423 {
		goto S
	}
	u = -424
	v = 80
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	ag = u + j
	E = aK
T:
	if E != 0 {
		goto U
	}
	w = t
f:
	ah = af + -1
	if ah != 0 {
		t = w
		D = D + 1
		af = ah
		goto R
	}
	H = w
V:
	if H == 0 {
		goto k
	}
	if H != i {
		k = l
		goto W
	}
k:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	k = aN
W:
	if f == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if f == aO {
		goto l
	}
	c = 1
	d = k
	e = f
a:
	if s&1 != 0 {
		x = c
		n = d
		o = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	as = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		x = c
		n = d
		o = e
		goto e
	}
	Fn2144(m, s)
	a = m.M
	x = c
	n = d
	o = e
	goto e
H:
	ab = 50
	goto I
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+24)))
	c = r
	d = k
	e = aZ
	goto a
c:
	if i != l0+60 {
		goto m
	}
	if h != 20198636 {
		goto m
	}
	c = r
	d = l
	e = 737
	goto a
P:
	if C != 20197256 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if aT != 1171 {
		goto c
	}
	if i != Y {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	c = r
	d = l
	e = aU
	goto a
Q:
	if uint32(b) < 212 {
		G = l0
		ai = b
		goto X
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	G = aM
	ai = T + b
X:
	if G != 0 {
		goto Y
	}
	aj = 0
Z:
	H = aj
	goto V
S:
	if !(uint32(j) <= 383) {
		u = -384
		v = 52
		goto d
	}
	if !(uint32(j) <= 371) {
		u = -372
		v = 56
		goto d
	}
	if !(uint32(j) <= 227) {
		u = -228
		v = 48
		goto d
	}
	if !(212 <= uint32(j)) {
		ag = j
		E = l0
		goto T
	}
	u = -212
	v = 40
	goto d
U:
	F = E + ag
	if F == 0 {
		w = t
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if aL == 0 {
		w = t
		goto f
	}
	if t != 0 {
		goto k
	}
	w = F
	goto f
Y:
	aj = G + ai
	goto Z
l:
	ak = 12
	aP = *(*int32)(unsafe.Add(a, uint32(ac+ak)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g+ak)))
	if aP != aQ {
		c = 1
		d = k
		e = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if J == 0 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if 1 <= al {
		goto ab
	}
	c = 1
	d = k
	e = f
	goto a
aa:
	L = l0
ac:
	if L == I {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if ao != 0 {
		L = ao
		goto ac
	}
	if I == 20217688 {
		goto g
	}
	c = 1
	d = k
	e = f
	goto a
ab:
	K = J + 16
	am = al
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if aR == I {
		goto g
	}
	an = am + -1
	if an != 0 {
		K = K + 4
		am = an
		goto ad
	}
	c = 1
	d = k
	e = f
	goto a
m:
	if l != 0 {
		goto h
	}
	if C != 20158720 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if ap != aW {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ar = aX
	z = ap
ae:
	N = 1
	if l3 != 0 {
		c = N
		d = z
		e = f
		goto a
	}
	if ar != 1172 {
		c = N
		d = z
		e = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY & -2049
	c = N
	d = z
	e = f
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ar = aq
	z = aq
	goto ae
J:
	au = n
	goto K
L:
	av = au
	goto M
}
func Fn3093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, b, a6, a7, a8, a9, ba, r, ae, af, I, bb, J, bc, bd, be int32
	var bf, bg, bh, bi, C, ag, ah, bj, bk, bl, bm, bn, D, ai, aj, K int32
	var bo, ak, al, am, h, L, an, N, bp, bq, s, br, O, ao, ap, aq int32
	var bs, bt, bu, bv, bw, j, ar, as, bx, by, at, bz, au, bA, bB, av int32
	var bC, aw, bD, bE, bF, bG, bH, bI, bJ, bK, bL, t, ax, ay, az, bM int32
	var u, e, bN, bO, bP, bQ, bR, k, aA, bS, aB, v, P, o, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, w, aC, aD, Q, aE, b1, x, f, b2, b3 int32
	var b4, b5, b6, l, aF, b7, aG, y, R, p, b8, z, S, aH, aI, aJ int32
	var b9, d, E, ca, aK, T, U, aL, aM, aN, V, aO, cb, aP, W, X int32
	var Y, aQ, cc, Z, A, aa, cd, aR, aS, F, aT, aU, q, aV, aW, G int32
	var aX, aY, H, g, ce, cf, cg, ch, ci, n, aZ, cj, a0, B, ab, i int32
	var a1, a2, ck, cl, ac, cm, cn, a3, a4, ad, c int32
	var co, cp, cq, cr, cs, ct, cu int64
	_ = cn
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&16 != 0 {
		goto y
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn3052(m, 16885718)
	a = m.M
	if r == a8 {
		goto h
	}
	Fn4107(m, ba, a9, r)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	c = 0
a:
	m.G0 = b + 48
	return c
y:
	I = 0
	if l1|l2 == I {
		goto b
	}
	bb = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = Fn4789(m, J)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if bd == bb {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	if be == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J+3724)))
	if bf != 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	bg = Fn12679(m, l1, 16999566)
	a = m.M
	if bg == 0 {
		goto d
	}
	bh = Fn12679(m, l1, 16999446)
	a = m.M
	if bh == 0 {
		goto d
	}
	bi = Fn12679(m, l1, 16897990)
	a = m.M
	if bi == 0 {
		goto d
	}
	C = Fn3792(m, l1)
	a = m.M
	if C != 0 {
		goto z
	}
	K = -1
t:
	if K < 0 {
		c = I
		goto a
	}
	if l1 != 0 {
		goto A
	}
	bo = Fn3092(m, l0, 0, l2)
	a = m.M
	c = bo
	goto a
b:
	K = 0
	goto t
d:
	if l2 == 0 {
		goto b
	}
	bj = Fn12679(m, l2, 16798100)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn12679(m, l2, 16916140)
	a = m.M
	if bk == 0 {
		goto b
	}
	bl = Fn12679(m, l2, 16936858)
	a = m.M
	if bl == 0 {
		goto b
	}
	bm = Fn12679(m, l2, 16918738)
	a = m.M
	if bm == 0 {
		goto b
	}
	bn = Fn12679(m, l2, 16809078)
	a = m.M
	if bn == 0 {
		goto b
	}
	D = Fn3805(m, l2)
	a = m.M
	if D != 0 {
		goto B
	}
	K = -1
	goto t
z:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, C)
	a = m.M
	goto d
B:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	if aj != 0 {
		goto b
	}
	Fn2144(m, D)
	a = m.M
	goto b
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ak != 0 {
		goto C
	}
	aq = b + 37
D:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if bt != 117 {
		goto i
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if bu&255 != 116 {
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if bv&255 != 102 {
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if j == 95 {
		goto E
	}
	ar = j
F:
	switch ar&255 + -49 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 7:
		goto I
	}
c:
	z = Fn3800(m, l1, 17039827)
	a = m.M
	if z != 0 {
		goto J
	}
	d = 0
K:
	if d == 0 {
		c = I
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if ca&8 == 0 {
		goto L
	}
	c = d
	goto a
C:
	al = b + 47
	am = ak
	h = b + 37
	L = l1 + 1
	an = 0
M:
	N = am & 255
	if N == 46 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[25])))
	if bp&7 != 0 {
		goto u
	}
	O = h
	ao = 1
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ap != 0 {
		am = ap
		h = O
		L = L + 1
		an = ao
		goto M
	}
	aq = O
	goto D
u:
	if an == 0 {
		s = h
		goto v
	}
	if h == b+37 {
		s = h
		goto v
	}
	if h == al {
		goto c
	}
	bq = 95
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bq)
	s = h + 1
v:
	if s == al {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(br)
	O = s + 1
	ao = 0
	goto N
i:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+37))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b+41))))
	if bF^1768125281|(bG^105) == 0 {
		goto O
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if co^7595711593743086453|cp != 0 {
		goto P
	}
O:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 != 0 {
		goto Q
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn3052(m, 16885718)
	a = m.M
	if t == bJ {
		goto j
	}
	Fn4107(m, bL, bK, t)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	c = 0
	goto a
H:
	if j&255 == 95 {
		goto R
	}
	av = 4
S:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+av))))
	if bC != 50 {
		goto c
	}
	if j&255 == 95 {
		goto T
	}
	aw = 5
U:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+aw))))
	if bD != 0 {
		goto c
	}
	bE = Fn3098(m, l0, l2, 0)
	a = m.M
	c = bE
	goto a
G:
	if j&255 == 95 {
		goto V
	}
	at = 4
W:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+at))))
	if bz != 54 {
		goto c
	}
	if j&255 == 95 {
		goto X
	}
	au = 5
Y:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+au))))
	if bA != 0 {
		goto c
	}
	bB = Fn3097(m, l0, l2, 0)
	a = m.M
	c = bB
	goto a
I:
	if j&255 == 95 {
		goto Z
	}
	as = 4
aa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+37+as))))
	if bx != 0 {
		goto c
	}
	by = Fn3092(m, l0, 0, l2)
	a = m.M
	c = by
	goto a
E:
	ar = bw
	goto F
Z:
	as = 5
	goto aa
V:
	at = 5
	goto W
X:
	au = 6
	goto Y
R:
	av = 5
	goto S
T:
	aw = 6
	goto U
P:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+37))
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if bU^1769234796|(bV^3239529) == 0 {
		goto k
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+37))
	if cq == 13897201679098220 {
		goto k
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cs = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if cr^4122262848698020713|(cs^13896973169473631) == 0 {
		goto k
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+37))
	cu = int64(*(*uint16)(unsafe.Add(a, uint32(b+45))))
	if ct^6861574022856930153|(cu^49) != 0 {
		goto c
	}
k:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+87))))
	if bX&16 != 0 {
		goto ab
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn3052(m, 16885718)
	a = m.M
	if w == bY {
		goto l
	}
	Fn4107(m, b0, bZ, w)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	c = 0
	goto a
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if az&64 == 0 {
		goto ac
	}
	if az&32 == 0 {
		goto ad
	}
	u = l0 + 20
ae:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < e {
		goto af
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bO, 16907759)
	a = m.M
	o = bN
e:
	c = o
	goto a
ac:
	bT = Fn3099(m, l0, l2, 128)
	a = m.M
	c = bT
	goto a
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	u = bM
	goto ae
af:
	if u == 0 {
		goto ag
	}
	if e == 1 {
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		o = bP*24 + 20268852
		goto e
	}
ag:
	if e == 0 {
		o = 20268832
		goto e
	}
	if !(uint32(e) < 2147483631) {
		bQ = 0
		bR = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bR, 16928966)
		a = m.M
		o = bQ
		goto e
	}
	k = Fn2372(m, e+17)
	a = m.M
	if k == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aA + 1
ai:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = e
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e+16))) = uint8(bS)
	v = k
aj:
	if u == 0 {
		P = v
		goto m
	}
	if e == 0 {
		P = v
		goto m
	}
	base.MemoryCopy(m, v+16, u, e)
	o = v
	goto e
m:
	o = P
	goto e
ah:
	aB = Fn4137(m)
	a = m.M
	if aB != 0 {
		v = aB
		goto aj
	}
	P = 0
	goto m
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Q&28 != 4 {
		goto ak
	}
	if Q&32 == 0 {
		goto al
	}
	if Q&64 != 0 {
		goto am
	}
	aE = 28
an:
	x = l0 + aE
ao:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < f {
		goto ap
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b3, 16907759)
	a = m.M
	p = b2
f:
	c = p
	goto a
ak:
	b8 = Fn3099(m, l0, l2, 256)
	a = m.M
	c = b8
	goto a
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = b1
	goto ao
am:
	aE = 20
	goto an
ap:
	if x == 0 {
		goto aq
	}
	if f == 1 {
		b4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		p = b4*24 + 20268852
		goto f
	}
aq:
	if f == 0 {
		p = 20268832
		goto f
	}
	if !(uint32(f) < 2147483631) {
		b5 = 0
		b6 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, b6, 16928966)
		a = m.M
		p = b5
		goto f
	}
	l = Fn2372(m, f+17)
	a = m.M
	if l == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20154224
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aF + 1
as:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f+16))) = uint8(b7)
	y = l
at:
	if x == 0 {
		R = y
		goto n
	}
	if f == 0 {
		R = y
		goto n
	}
	base.MemoryCopy(m, y+16, x, f)
	p = y
	goto f
n:
	p = R
	goto f
ar:
	aG = Fn4137(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto at
	}
	R = 0
	goto n
J:
	S = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
au:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto w
	}
	Fn2144(m, z)
	a = m.M
w:
	b9 = Fn3797(m, l0, S, l1, l2)
	a = m.M
	d = b9
	goto K
L:
	if E == 20152128 {
		goto av
	}
	aK = 20152128
	T = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if T != 0 {
		goto aw
	}
	U = E
ax:
	if U != aK {
		goto ay
	}
	X = 1
x:
	if X == 0 {
		goto az
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Y = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	cc = m.G0
	Z = cc - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	A = Fn3064(m, 16843071, b)
	a = m.M
	if A != 0 {
		goto aA
	}
	G = -1
o:
	m.G0 = Z + 16
	if G == 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		c = Y
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		ad = Y
		goto p
	}
	c = Y
	goto a
p:
	Fn2144(m, d)
	a = m.M
	c = ad
	goto a
az:
	ck = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	ac = 0
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = Fn4103(m, cm, 16843168, b+16)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		c = ac
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		c = ac
		goto a
	}
	ad = ac
	goto p
q:
	X = W
	goto x
aw:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aN < 1 {
		W = aM
		goto q
	}
	V = T + 16
	aO = aN
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if cb == aK {
		goto aD
	}
	aP = aO + -1
	if aP == 0 {
		W = aM
		goto q
	}
	V = V + 4
	aO = aP
	goto aC
aE:
	W = 0
	goto q
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aL != 0 {
		U = aL
		goto ax
	}
	goto aE
aD:
	X = 1
	goto x
aB:
	H = *(*int32)(unsafe.Add(a, uint32(d+20)))
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if -1 < g {
		goto aF
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cf, 16907759)
	a = m.M
	i = ce
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		c = i
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		ad = i
		goto p
	}
	c = i
	goto a
aA:
	aa = 0
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	if aQ != 0 {
		goto aG
	}
	aR = cd
aH:
	aS = 0
	F = Fn3416(m, A, aR, 1, aS, aS)
	a = m.M
	if F != 0 {
		goto aI
	}
	q = -1
r:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		G = q
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		G = q
		goto o
	}
	Fn2144(m, A)
	a = m.M
	G = q
	goto o
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		q = aa
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		q = aa
		goto r
	}
	Fn2144(m, F)
	a = m.M
	q = aa
	goto r
aG:
	aR = aQ
	goto aH
aF:
	if H == 0 {
		goto aJ
	}
	if g == 1 {
		cg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
		i = cg*24 + 20268852
		goto g
	}
aJ:
	if g == 0 {
		i = 20268832
		goto g
	}
	if !(uint32(g) < 2147483631) {
		ch = 0
		ci = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ci, 16928966)
		a = m.M
		i = ch
		goto g
	}
	n = Fn2372(m, g+17)
	a = m.M
	if n == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20154224
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aZ + 1
aL:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = g
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+g+16))) = uint8(cj)
	B = n
aM:
	if H == 0 {
		ab = B
		goto s
	}
	if g == 0 {
		ab = B
		goto s
	}
	base.MemoryCopy(m, B+16, H, g)
	i = B
	goto g
s:
	i = ab
	goto g
aK:
	a0 = Fn4137(m)
	a = m.M
	if a0 != 0 {
		B = a0
		goto aM
	}
	ab = 0
	goto s
}
func Fn3535(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, f, p, b6, b7, av, aw, b8, c, C, ax, b9, H, ay, ca, cb int32
	var cc, cd, ce, aa, cf, cg, az, ch, ci, cj, ab, d, ac, s, aA, I int32
	var J, ck, cl, aB, g, aC, aD, aE, cm, aF, aG, aH, aI, aJ, ad, aK int32
	var cn, aL, co, l, aM, K, cp, cq, aN, aO, aP, cr, aQ, aR, aS, L int32
	var N, cs, ct, aT, t, aU, aV, aW, aX, ae, aY, cu, aZ, cv, af, u int32
	var cw, cx, a0, a1, cy, D, cz, cA, a2, a3, cB, ag, h, ah, v, a4 int32
	var O, P, cC, cD, a5, i, a6, a7, a8, cE, a9, ba, bb, bc, bd, ai int32
	var be, cF, bf, cG, n, Q, bg, cH, cI, bh, bi, bj, cJ, bk, bl, bm int32
	var R, S, cK, cL, bn, w, bo, bp, bq, br, aj, bs, cM, bt, cN, ak int32
	var x, cO, cP, bu, bv, cQ, al, y, cR, E, cS, cT, bw, bx, cU, am int32
	var e, an, z, by, T, U, cV, cW, bz, j, bA, bB, bC, cX, bD, bE int32
	var bF, bG, bH, ao, bI, cY, bJ, cZ, o, bK, V, c0, c1, bL, bM, bN int32
	var c2, bO, bP, bQ, W, X, c3, c4, bR, A, bS, bT, bU, bV, ap, bW int32
	var c5, bX, c6, aq, B, c7, c8, bY, bZ, c9, F, da, db, b0, b1, Y int32
	var Z, k, q, r, b2, b3, ar, as, b, G, b4, b5, at int32
	_, _ = cd, ch
	au = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	p = f + 41388
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	if b6 == 4 {
		goto y
	}
	b7 = Fn4604(m, p, 1588, p)
	a = m.M
	if b7 < 0 {
		at = au
		goto h
	}
y:
	if l0 != 0 {
		goto z
	}
	return 20198636
h:
	return at
z:
	av = 16879720
	aw = 0
	b8 = m.G0
	c = b8 - 112
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(C+788)))
	if uint32(ax) <= uint32(c) {
		aa = aw
		goto m
	}
	if uint32(c) < uint32(ax+-16384) {
		aa = aw
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if uint32(c) < uint32(b9) {
		goto A
	}
	H = C + 44
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if ay != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	cb = base.I32_div_s(ca-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	cd = Fn4108(m, C, cc, 16857192, c+16)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ce + -1
B:
	aa = base.B2i32(ay == 0)
m:
	m.G0 = c + 112
	if aa != 0 {
		at = au
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ci + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		k = 0
	}
b:
	return k
A:
	cf = *(*int32)(unsafe.Add(a, uint32(C+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	cg = base.I32_div_s(cf-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	az = c + 32
	ch = Fn12657(m, az, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 0
	goto h
e:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto d
	}
	Fn2144(m, G)
	a = m.M
	goto d
a:
	G = b
	goto e
i:
	Fn2144(m, as)
	a = m.M
	b = ar
	goto a
f:
	goto d
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		G = q
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		G = q
		goto e
	}
	Fn2144(m, r)
	a = m.M
	G = q
	goto e
g:
	Fn2144(m, Z)
	a = m.M
	k = Y
	goto b
F:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	am = 0
	e = Fn2626(m, cU, am, am)
	a = m.M
	if e == am {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an == 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	if -1 < z {
		goto H
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	o = 0
n:
	if o == 0 {
		b = e
		goto a
	}
	if z < 1 {
		B = o
		goto j
	}
	bK = z
	V = 0
I:
	c0 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+V)))
	bL = Fn3540(m, p, c1)
	a = m.M
	if bL != 0 {
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		b = e
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		b = e
		goto a
	}
	ar = e
	as = o
	goto i
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	al = 0
	y = Fn2626(m, cQ, al, al)
	a = m.M
	if y == al {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = Fn3540(m, p, cR)
	a = m.M
	if E == 0 {
		b = y
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	cT = Fn2171(m, y, cS, E)
	a = m.M
	if cT == -1 {
		q = y
		r = E
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		k = y
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx == 0 {
		Y = y
		Z = E
		goto g
	}
	k = y
	goto b
D:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	ag = 0
	h = Fn2626(m, cB, ag, ag)
	a = m.M
	if h == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < v {
		goto L
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	n = 0
o:
	if n == 0 {
		b = h
		goto a
	}
	if v < 1 {
		x = n
		goto k
	}
	Q = 0
	bg = v
M:
	cH = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+Q)))
	bh = Fn3537(m, p, cI)
	a = m.M
	if bh != 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		b = h
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj == 0 {
		ar = h
		as = n
		goto i
	}
	b = h
	goto a
C:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	ab = 0
	d = Fn2626(m, cj, ab, ab)
	a = m.M
	if d == ab {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 0 {
		goto O
	}
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < s {
		goto P
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	l = 0
p:
	if l == 0 {
		b = d
		goto a
	}
	if s < 1 {
		u = l
		goto l
	}
	aM = s
	K = 0
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+K)))
	aN = Fn3537(m, p, cq)
	a = m.M
	if aN != 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		b = d
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		b = d
		goto a
	}
	ar = d
	as = l
	goto i
l:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	cx = Fn2171(m, d, cw, u)
	a = m.M
	if cx == -1 {
		q = d
		r = u
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto q
	}
	Fn2144(m, u)
	a = m.M
q:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = Fn3539(m, p, cy, 1589)
	a = m.M
	if D == 0 {
		b = d
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	cA = Fn2171(m, d, cz, D)
	a = m.M
	if cA == -1 {
		q = d
		r = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		k = d
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 == 0 {
		Y = d
		Z = D
		goto g
	}
	k = d
	goto b
O:
	aR = 0
	aS = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	if N == aS {
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36]))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37]))) = ct + -1
	Fn2197(m, N)
	a = m.M
	t = N
T:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ae = t + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = ae
	aY = t + -4
	cu = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | cu&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aR
	aZ = aU + 3824
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = ae
	af = t
U:
	if af == 0 {
		b = d
		goto a
	}
	u = af
	goto l
P:
	aA = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	if J == aA {
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37]))) = cl + -1
	Fn2197(m, J)
	a = m.M
	g = J
W:
	if s != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
Y:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ad = g + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ad
	aK = g + -4
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | cn&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = s
	*(*int32)(unsafe.Add(a, uint32(g+8))) = s
	aL = aG + 3824
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad
	l = g
	goto p
r:
	l = aF
	goto p
V:
	aB = Fn4220(m, 20187664)
	a = m.M
	if aB == 0 {
		aF = aA
		goto r
	}
	g = aB
	goto W
X:
	aC = Fn2363(m, s, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aC
	if aC != 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	cm = Fn4137(m)
	a = m.M
	aF = cm
	goto r
R:
	cr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(cr+K))) = aN
	aQ = aM + -1
	if aQ != 0 {
		aM = aQ
		K = K + 4
		goto Q
	}
	u = l
	goto l
Z:
	af = aS
	goto U
S:
	aT = Fn4220(m, 20187664)
	a = m.M
	if aT == 0 {
		goto Z
	}
	t = aT
	goto T
k:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	cP = Fn2171(m, h, cO, x)
	a = m.M
	if cP == -1 {
		q = h
		r = x
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		k = h
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv == 0 {
		Y = h
		Z = x
		goto g
	}
	k = h
	goto b
K:
	bl = 0
	bm = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[36])))
	if S == bm {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[36]))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37]))) = cL + -1
	Fn2197(m, S)
	a = m.M
	w = S
ab:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = w + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = aj
	bs = w + -4
	cM = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | cM&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = bl
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bl
	bt = bo + 3824
	cN = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	ak = w
ac:
	if ak == 0 {
		b = h
		goto a
	}
	x = ak
	goto k
L:
	a4 = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	if P == a4 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37]))) = cD + -1
	Fn2197(m, P)
	a = m.M
	i = P
ae:
	if v != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
ag:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ai = i + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = ai
	be = i + -4
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | cF&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = v
	*(*int32)(unsafe.Add(a, uint32(i+8))) = v
	bf = ba + 3824
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cG + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = ai
	n = i
	goto o
t:
	n = a9
	goto o
ad:
	a5 = Fn4220(m, 20187664)
	a = m.M
	if a5 == 0 {
		a9 = a4
		goto t
	}
	i = a5
	goto ae
af:
	a6 = Fn2363(m, v, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a6
	if a6 != 0 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	cE = Fn4137(m)
	a = m.M
	a9 = cE
	goto t
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(cJ+Q))) = bh
	bk = bg + -1
	if bk != 0 {
		Q = Q + 4
		bg = bk
		goto M
	}
	x = n
	goto k
ah:
	ak = bm
	goto ac
aa:
	bn = Fn4220(m, 20187664)
	a = m.M
	if bn == 0 {
		goto ah
	}
	w = bn
	goto ab
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	c8 = Fn2171(m, e, c7, B)
	a = m.M
	if c8 == -1 {
		q = e
		r = B
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto v
	}
	Fn2144(m, B)
	a = m.M
v:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn3540(m, p, c9)
	a = m.M
	if F == 0 {
		b = e
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	db = Fn2171(m, e, da, F)
	a = m.M
	if db == -1 {
		q = e
		r = F
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		k = e
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		k = e
		goto b
	}
	Y = e
	Z = F
	goto g
G:
	bP = 0
	bQ = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	if X == bQ {
		goto ai
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36]))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37]))) = c4 + -1
	Fn2197(m, X)
	a = m.M
	A = X
aj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 0
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+3836)))
	bU = bT + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ap = A + -8
	*(*int32)(unsafe.Add(a, uint32(bV))) = ap
	bW = A + -4
	c5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV | c5&3
	*(*int32)(unsafe.Add(a, uint32(A+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(A+8))) = bP
	bX = bS + 3824
	c6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU))) = ap
	aq = A
ak:
	if aq == 0 {
		b = e
		goto a
	}
	B = aq
	goto j
H:
	by = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	if U == by {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37]))) = cW + -1
	Fn2197(m, U)
	a = m.M
	j = U
am:
	if z != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
ao:
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+3836)))
	bG = bF + 4
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = j + -8
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao
	bI = j + -4
	cY = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH | cY&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = z
	bJ = bE + 3824
	cZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG))) = ao
	o = j
	goto n
w:
	o = bD
	goto n
al:
	bz = Fn4220(m, 20187664)
	a = m.M
	if bz == 0 {
		bD = by
		goto w
	}
	j = bz
	goto am
an:
	bA = Fn2363(m, z, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
	if bA != 0 {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto x
	}
	Fn2144(m, j)
	a = m.M
x:
	cX = Fn4137(m)
	a = m.M
	bD = cX
	goto w
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(c2+V))) = bL
	bO = bK + -1
	if bO != 0 {
		bK = bO
		V = V + 4
		goto I
	}
	B = o
	goto j
ap:
	aq = bQ
	goto ak
ai:
	bR = Fn4220(m, 20187664)
	a = m.M
	if bR == 0 {
		goto ap
	}
	A = bR
	goto aj
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, at, c, o, J, au, x, K, av, aw, ax, ay, az, E, aA int32
	var aB, L, aC, aD, y, aE, f, N, i, O, aF, aG, P, Q, aH, p int32
	var aI, aJ, R, S, aK, q, aL, aM, T, U, z, aN, g, V, j, W int32
	var aO, aP, X, Y, aQ, r, aR, aS, Z, aa, A, aT, h, ab, k, ac int32
	var aU, aV, ad, ae, aW, s, aX, aY, af, ag, F, G, b, aZ, t, a0 int32
	var a1, ah, ai, a2, u, a3, a4, aj, ak, a5, v, a6, a7, al, am, a8 int32
	var w, a9, ba, an, ao, l, B, d, e, ap, aq, n, C, ar, as, D int32
	_, _ = ay, aC
	if l1 == 0 {
		return 20198636
	}
	H = 16879720
	I = 0
	at = m.G0
	c = at - 112
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(o+788)))
	if uint32(J) <= uint32(c) {
		E = I
		goto h
	}
	if uint32(c) < uint32(J+-16384) {
		E = I
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if uint32(c) < uint32(au) {
		goto q
	}
	x = o + 44
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	av = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	aw = base.I32_div_s(av-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	ay = Fn4108(m, o, ax, 16857192, c+16)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az + -1
r:
	E = base.B2i32(K == 0)
h:
	m.G0 = c + 112
	if E != 0 {
		return 0
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aD + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		b = 0
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	t = Fn1648(m, aZ)
	a = m.M
	if t == 0 {
		l = b
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	a1 = Fn2171(m, b, a0, t)
	a = m.M
	if a1 < 0 {
		d = b
		e = t
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = Fn1648(m, a2)
	a = m.M
	if u == 0 {
		l = b
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	a4 = Fn2171(m, b, a3, u)
	a = m.M
	if a4 < 0 {
		d = b
		e = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	v = Fn1648(m, a5)
	a = m.M
	if v == 0 {
		l = b
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	a7 = Fn2171(m, b, a6, v)
	a = m.M
	if a7 < 0 {
		d = b
		e = v
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto k
	}
	Fn2144(m, v)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	w = Fn1648(m, a8)
	a = m.M
	if w == 0 {
		l = b
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ba = Fn2171(m, b, a9, w)
	a = m.M
	if ba < 0 {
		d = b
		e = w
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	D = b
f:
	return D
q:
	aA = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	aB = base.I32_div_s(aA-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	L = c + 32
	aC = Fn12657(m, L, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = 0
	if n == C {
		D = C
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		D = C
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		D = C
		goto f
	}
	Fn2144(m, n)
	a = m.M
	return 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		n = d
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		n = d
		goto d
	}
	Fn2144(m, e)
	a = m.M
	n = d
	goto d
e:
	n = B
	goto d
b:
	B = l
	goto e
g:
	Fn2144(m, G)
	a = m.M
	b = F
	goto c
u:
	A = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	h = Fn2626(m, aT, A, A)
	a = m.M
	if h == A {
		B = A
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ab != 0 {
		goto v
	}
	k = 20198636
w:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aV = Fn2171(m, h, aU, k)
	a = m.M
	if aV == -1 {
		d = h
		e = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	s = Fn3540(m, l0, aW)
	a = m.M
	if s == 0 {
		l = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aY = Fn2171(m, h, aX, s)
	a = m.M
	if aY == -1 {
		d = h
		e = s
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		b = h
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		b = h
		goto c
	}
	F = h
	G = s
	goto g
t:
	z = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+428)))
	g = Fn2626(m, aN, z, z)
	a = m.M
	if g == z {
		B = z
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V != 0 {
		goto y
	}
	j = 20198636
z:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aP = Fn2171(m, g, aO, j)
	a = m.M
	if aP == -1 {
		d = g
		e = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, j)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = Fn3540(m, l0, aQ)
	a = m.M
	if r == 0 {
		l = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aS = Fn2171(m, g, aR, r)
	a = m.M
	if aS == -1 {
		d = g
		e = r
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		b = g
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa == 0 {
		F = g
		G = r
		goto g
	}
	b = g
	goto c
s:
	y = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	f = Fn2626(m, aE, y, y)
	a = m.M
	if f == y {
		B = y
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 0 {
		goto B
	}
	i = 20198636
C:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	aG = Fn2171(m, f, aF, i)
	a = m.M
	if aG == -1 {
		d = f
		e = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto o
	}
	Fn2144(m, i)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	p = Fn3540(m, l0, aH)
	a = m.M
	if p == 0 {
		l = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+644)))
	aJ = Fn2171(m, f, aI, p)
	a = m.M
	if aJ == -1 {
		d = f
		e = p
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	q = Fn3540(m, l0, aK)
	a = m.M
	if q == 0 {
		l = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+692)))
	aM = Fn2171(m, f, aL, q)
	a = m.M
	if aM == -1 {
		d = f
		e = q
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		b = f
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U == 0 {
		F = f
		G = q
		goto g
	}
	b = f
	goto c
B:
	i = N
	goto C
y:
	j = V
	goto z
v:
	k = ab
	goto w
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var am, i, d, an, j, k, h, l, n, b, o, p, q, r, ao, ap int32
	var s, t, u, aq, ar, v, w, x, y, as, at, z, A, B, C, au int32
	var av, D, E, e, F, G, aw, ax, H, ay, az, I, J, aA, aB, K int32
	var L, N, aC, aD, O, P, aE, aF, c, f, Q, R, aG, aH, S, aI int32
	var aJ, T, U, aK, aL, V, W, X, aM, aN, Y, Z, aO, aP, g, aa int32
	var ab, aQ, aR, ac, aS, aT, ad, ae, aU, aV, af, ag, ah, aW, aX, ai int32
	var aj, aY, aZ, ak, al, a0, a1 int32
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = 8
	d = l0 + i
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(an+i)))
	if am+20 < j {
		goto c
	}
	k = Fn779(m, d, j<<1)
	a = m.M
	if -1 < k {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	if !(0 <= k) {
		return -1
	}
c:
	b = l2 - l1
	o = 0
	if o < l5 {
		goto d
	}
	p = 2147483647
e:
	if l1 < 16777216 {
		goto f
	}
	q = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = int32(uint32(l1)>>24) | 192
	*(*uint8)(unsafe.Add(a, uint32(r+ao+16))) = uint8(ap)
	s = o
g:
	t = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = s | int32(uint32(l1)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(u+aq+16))) = uint8(ar)
	v = 0
h:
	w = 12
	x = l0 + w
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = v | int32(uint32(l1)>>(uint(w)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(y+as+16))) = uint8(at)
	A = 0
i:
	B = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = A | int32(uint32(l1)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(C+au+16))) = uint8(av)
	D = 0
j:
	E = 1
	e = l0 + 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + E
	G = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = D | l1&63
	*(*uint8)(unsafe.Add(a, uint32(F+aw+16))) = uint8(ax)
	if b < 16777216 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = int32(uint32(b)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(H+ay+16))) = uint8(az)
l:
	I = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = int32(uint32(b)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(J+aA+16))) = uint8(aB)
m:
	K = 12
	L = l0 + K
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = int32(uint32(b)>>(uint(K)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(N+aC+16))) = uint8(aD)
n:
	O = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = int32(uint32(b)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(P+aE+16))) = uint8(aF)
o:
	c = (p+l4)<<(uint(E)%32) | l5
	f = l0 + 12
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	R = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = b & 63
	*(*uint8)(unsafe.Add(a, uint32(Q+aG+16))) = uint8(aH)
	if l3 < 16777216 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = int32(uint32(l3)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(S+aI+16))) = uint8(aJ)
q:
	T = l0 + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = int32(uint32(l3)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(U+aK+16))) = uint8(aL)
r:
	V = 12
	W = l0 + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = int32(uint32(l3)>>(uint(V)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(X+aM+16))) = uint8(aN)
s:
	Y = l0 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = int32(uint32(l3)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(Z+aO+16))) = uint8(aP)
t:
	g = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	ab = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aR = l3 & 63
	*(*uint8)(unsafe.Add(a, uint32(aa+aQ+16))) = uint8(aR)
	if c < 16777216 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	aT = int32(uint32(c)>>24) | 64
	*(*uint8)(unsafe.Add(a, uint32(ac+aS+16))) = uint8(aT)
b:
	ad = l0 + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = int32(uint32(c)>>18)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(ae+aU+16))) = uint8(aV)
v:
	af = 12
	ag = l0 + af
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = int32(uint32(c)>>(uint(af)%32))&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(ah+aW+16))) = uint8(aX)
w:
	ai = l0 + 12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = int32(uint32(c)>>6)&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(aj+aY+16))) = uint8(aZ)
x:
	ak = l0 + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = c & 63
	*(*uint8)(unsafe.Add(a, uint32(al+a0+16))) = uint8(a1)
	return 0
d:
	p = 2147483646
	goto e
y:
	z = 128
	if l1 < 64 {
		D = z
		goto j
	}
	A = z
	goto i
z:
	if l1 < 4096 {
		goto y
	}
	v = 128
	goto h
f:
	if l1 < 262144 {
		goto z
	}
	s = 128
	goto g
A:
	if b < 64 {
		goto o
	}
	goto n
B:
	if b < 4096 {
		goto A
	}
	goto m
k:
	if b < 262144 {
		goto B
	}
	goto l
C:
	if l3 < 64 {
		goto t
	}
	goto s
D:
	if l3 < 4096 {
		goto C
	}
	goto r
p:
	if l3 < 262144 {
		goto D
	}
	goto q
E:
	if c < 64 {
		goto x
	}
	goto w
F:
	if c < 4096 {
		goto E
	}
	goto v
u:
	if c < 262144 {
		goto F
	}
	goto b
	goto b
}
func Fn4241(m *base.Module, l0 int32) int32 {
	a := m.M
	var ba, b, Q, ai, aj, ak, n, t, bb, R, S, al, bc, bd, am, an int32
	var c, l, o, ao, ap, be, T, aq, ar, as, bf, U, at, u, v, au int32
	var j, w, x, V, W, bg, bh, bi, X, av, aw, ax, bj, ay, bk, Y int32
	var p, q, az, bl, bm, aA, aB, bn, bo, bp, aC, aD, aE, bq, Z, y int32
	var z, aa, aF, br, ab, bs, bt, A, B, C, D, ac, aG, aH, ad, aI int32
	var bu, bv, aJ, h, bw, E, bx, by, bz, bA, i, bB, aK, bC, F, bD int32
	var ae, d, f, bE, bF, G, H, bG, bH, aL, aM, af, r, aN, aO, aP int32
	var aQ, aR, ag, aS, bI, aT, bJ, g, aU, I, aV, aW, bK, bL, aX, bM int32
	var ah, aY, aZ, bN, a0, bO, bP, bQ, a1, J, bR, k, bS, a2, bT, K int32
	var bU, bV, L, bW, a3, a4, a5, a6, a7, bX, N, s, bY, a8, O, bZ int32
	var P, a9, e int32
	_, _, _, _, _, _ = bm, bp, bt, bX, bY, bZ
	ba = m.G0
	b = ba - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ai != 0 {
		goto q
	}
	aj = 0
	c = aj
	l = aj
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ao = 58
	ap = Fn12678(m, o, ao)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if be == ao {
		goto s
	}
	T = 0
t:
	if T == 0 {
		goto u
	}
	u = T + 1
	v = 0
v:
	if c < 1 {
		Z = o
		y = c
		z = c
		goto f
	}
	au = 2147483647
	j = 0
	w = au
	x = au
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W == 36 {
		goto x
	}
	if W != 124 {
		Y = W
		p = w
		q = x
		goto c
	}
	if x == 2147483647 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bg, 17033090)
	a = m.M
	e = -1
a:
	m.G0 = b + 48
	return e
q:
	ak = ai
	n = 1
	t = Q + 4
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bb == 0 {
		goto A
	}
	R = n
	S = t
B:
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if al == 0 {
		c = R
		l = n + -1
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bc != 0 {
		R = R + 1
		S = S + 4
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bd, 16921981)
	a = m.M
	e = -1
	goto a
C:
	an = n + 0
	c = an
	l = an
	goto e
A:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 0 {
		ak = am
		n = n + 1
		t = t + 4
		goto z
	}
	goto C
b:
	ac = 0
	aG = l0 + 36
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		a5 = ac
		a6 = aH
		goto g
	}
	ad = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	if aI != 0 {
		goto D
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if aa == 0 {
		A = u
		B = v
		C = y
		D = z
		goto b
	}
	if aa == 124 {
		A = u
		B = v
		C = y
		D = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = Fn4103(m, bs, 17040360, b)
	a = m.M
	e = -1
	goto a
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = 0
	A = br
	B = ab
	C = ab
	D = ab
	goto b
u:
	aq = 0
	ar = 59
	as = Fn12678(m, o, ar)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == ar {
		goto E
	}
	U = aq
F:
	if U != 0 {
		goto G
	}
	at = 0
H:
	u = aq
	v = at
	goto v
s:
	T = ap
	goto t
E:
	U = as
	goto F
G:
	at = U + 1
	goto H
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aF = aa + -36
	if 23 < uint32(aF) {
		goto h
	}
	if int32(1)<<(uint(aF)%32)&12582913 == 0 {
		goto h
	}
	A = u
	B = v
	C = y
	D = z
	goto b
I:
	if q < c {
		goto J
	}
	aD = c
K:
	if p < c {
		goto L
	}
	aE = c
M:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = bq
	y = aD
	z = aE
	goto f
c:
	az = Y & 255
	if uint32(az+-58) < 2 {
		goto N
	}
	if az != 0 {
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = Fn4103(m, bl, 17035459, b+32)
	a = m.M
	e = -1
	goto a
i:
	if l <= j {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bj, 17051455)
	a = m.M
	e = -1
	goto a
Q:
	X = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if av != 36 {
		Y = av
		p = 2147483647
		q = j
		goto c
	}
	aw = X
	ax = j
	goto i
x:
	if w == 2147483647 {
		aw = V
		ax = x
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bi, 17033132)
	a = m.M
	e = -1
	goto a
y:
	if w == 2147483647 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bh, 17022701)
	a = m.M
	e = -1
	goto a
P:
	ay = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	Y = bk
	p = j
	q = ax
	goto c
O:
	aA = 0
	aB = Fn4236(m, b+44, aA)
	a = m.M
	if aB != aA {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
		bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
		bo = *(*int32)(unsafe.Add(a, _consts[5]))
		bp = Fn4103(m, bo, 17047409, b+16)
		a = m.M
		e = -1
		goto a
	}
	aC = j + 1
	if c != aC {
		j = aC
		w = p
		x = q
		goto w
	}
	goto I
J:
	aD = q
	goto K
L:
	aE = p
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(aG))) = a6
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = B
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a5
	a7 = l0 + 40
	bX = 5576
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(a7))) = N
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	bY = base.B2i32(s == N)
	if s == N {
		goto R
	}
	a8 = s
S:
	*(*int32)(unsafe.Add(a, _consts[40])) = a8
	if s == N {
		e = ac
		goto a
	}
	O = s
T:
	*(*int32)(unsafe.Add(a, uint32(a7))) = O
	bZ = 5576
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P == O {
		goto U
	}
	a9 = P
V:
	*(*int32)(unsafe.Add(a, _consts[40])) = a9
	if P != O {
		O = P
		goto T
	}
	e = ac
	goto a
j:
	f = c - l
	if f != 0 {
		goto W
	}
	g = 20309452
d:
	if g == 0 {
		J = ad
		goto k
	}
	if f < 1 {
		goto l
	}
	aU = f
	I = 0
X:
	aV = *(*int32)(unsafe.Add(a, uint32(Q+l<<2+I)))
	aW = Fn12685(m, aV)
	a = m.M
	if -1 < aW {
		goto Y
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bL, 16900328)
	a = m.M
	ah = bK
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	if ah != 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	J = 0
k:
	if d == 0 {
		goto ab
	}
	Fn4760(m, d)
	a = m.M
	bR = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == bR {
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if bS == 0 {
		goto ad
	}
	Fn4009(m, k)
	a = m.M
ad:
	a2 = k + 16
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT & -17
	K = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = K
	*(*int32)(unsafe.Add(a, _consts[9])) = K
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	bU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4269(m, bU, k, K)
	a = m.M
ac:
	if ae == 0 {
		goto ae
	}
	Fn4781(m, ae)
	a = m.M
ae:
	bV = m.G0
	L = bV - 16
	m.G0 = L
	if d == 0 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == bW {
		goto ag
	}
	a3 = 0
	Fn4763(m, d, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != a4+114856 {
		goto ah
	}
	base.MemoryCopy(m, d, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(a4+3700))) = d
ai:
	m.G0 = L + 16
ab:
	if J != 0 {
		a5 = 1
		a6 = J
		goto g
	}
	e = -1
	goto a
D:
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	if aI == bu {
		ae = ad
		d = ad
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, _consts[41]))
	aJ = 0
	h = Fn4780(m, bv, aJ)
	a = m.M
	if h == aJ {
		goto n
	}
	bw = Fn5115(m)
	a = m.M
	E = h + 16
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bx | 2
	*(*int32)(unsafe.Add(a, uint32(h+108))) = bw
	by = *(*int32)(unsafe.Add(a, _consts[42]))
	if by != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = h
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bz | 8
n:
	if h == 0 {
		e = -1
		goto a
	}
	bA = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == bA {
		goto aj
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i+120)))
	if bB == 0 {
		goto ak
	}
	Fn4009(m, i)
	a = m.M
ak:
	aK = i + 16
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bC & -17
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i+32))) = F
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	bD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Fn4269(m, bD, i, F)
	a = m.M
aj:
	if h == 0 {
		goto al
	}
	Fn4781(m, h)
	a = m.M
al:
	ae = i
	d = h
	goto j
W:
	if !(-1 < f) {
		Fn4147(m, 16960884, 40)
		a = m.M
		g = 0
		goto d
	}
	if 20 < uint32(f) {
		goto am
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bF + f<<3
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	if H == bE {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18]))) = bH + -1
	Fn2197(m, H)
	a = m.M
	af = H
an:
	*(*int32)(unsafe.Add(a, uint32(af+12))) = -1
	r = af
ao:
	aN = f << 2
	if aN == 0 {
		goto ap
	}
	base.MemoryFill(m, r+16, int32(0), aN)
ap:
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+3836)))
	aQ = aP + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ag = r + -8
	*(*int32)(unsafe.Add(a, uint32(aR))) = ag
	aS = r + -4
	bI = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | bI&3
	aT = aO + 3824
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ag
	g = r
	goto d
p:
	g = 0
	goto d
aq:
	aM = Fn4137(m)
	a = m.M
	if aM != 0 {
		r = aM
		goto ao
	}
	goto p
o:
	aL = Fn4222(m, 20216096, f)
	a = m.M
	if aL != 0 {
		af = aL
		goto an
	}
	goto p
am:
	if 536870907 < uint32(f) {
		goto aq
	}
	goto o
l:
	J = g
	goto k
Y:
	aX = 0
	bM = Fn3050(m, aV, aW, 1, aX, aX)
	a = m.M
	ah = bM
	goto Z
aa:
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = b + 44
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	bP = Fn3053(m, bN, bO, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g+I+16))) = bQ
	a1 = aU + -1
	if a1 != 0 {
		aU = a1
		I = I + 4
		goto X
	}
	goto l
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	Fn4738(m, 16913949, 16791537, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn4734(m, 16913949, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2361(m, d)
	a = m.M
	goto ai
R:
	a8 = l0
	goto S
U:
	a9 = l0
	goto V
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, j, o, b, ao, ap, aq, d, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, ar, p, as, at, au, e, c, av int32
	var aw, ax, ay, az, aA, aB, aC, Z, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aa, aL, ab, aM, aN, q, r, ac, aO, ad, ae, s, af, k, aP, aQ int32
	var aR, ag, aS, aT, ah, ai, l, aU, f, n, aV, aj, ak, h, g, aW int32
	var al, i int32
	_, _, _, _, _ = aq, au, aO, aV, aW
	am = 0
	an = m.G0
	j = an - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 5 < l0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+l0<<2)+uint32(_consts[43])))
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = Fn4103(m, ap, 16915105, j)
	a = m.M
	i = -1
a:
	m.G0 = j + 16
	return i
c:
	d = int32(1) << (uint(l0) % 32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))))
	if d&t != 0 {
		goto g
	}
	u = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))))
	if d&w != 0 {
		goto i
	}
	x = 0
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))))
	if d&y != 0 {
		goto k
	}
	z = 0
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	if d&A != 0 {
		goto m
	}
	B = 0
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))))
	if d&C != 0 {
		goto o
	}
	D = 0
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))))
	if d&E != 0 {
		goto q
	}
	F = 0
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))))
	if d&G != 0 {
		goto s
	}
	H = 0
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))))
	if d&I != 0 {
		goto u
	}
	J = 0
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))))
	if d&K != 0 {
		goto w
	}
	L = 0
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	if d&N != 0 {
		goto y
	}
	O = 0
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))))
	if d&P != 0 {
		goto A
	}
	Q = 0
B:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	if d&R != 0 {
		goto C
	}
	S = 0
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))))
	if d&T != 0 {
		goto E
	}
	U = 0
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	if d&V != 0 {
		goto G
	}
	W = 0
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))))
	if d&X != 0 {
		goto I
	}
	Y = 0
J:
	if u|int32(uint32(v)>>(uint(l0)%32))&1|x|z|B|D|F|H|J|L|O|Q|S|U|W|Y == l1 {
		i = am
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ar + 256
	if p != 0 {
		goto K
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = Fn4103(m, at, 16844176, as)
	a = m.M
	i = -1
	goto a
g:
	u = 2
	goto h
i:
	x = 4
	goto j
k:
	z = 8
	goto l
m:
	B = 16
	goto n
o:
	D = 32
	goto p
q:
	F = 64
	goto r
s:
	H = 128
	goto t
u:
	J = 256
	goto v
w:
	L = 512
	goto x
y:
	O = 1024
	goto z
A:
	Q = 2048
	goto B
C:
	S = 4096
	goto D
E:
	U = 8192
	goto F
G:
	W = 16384
	goto H
I:
	Y = 32768
	goto J
K:
	e = int32(int64(d) ^ int64(int32(-1)))
	c = 1
	av = int32(int64(v&e) | int64(l1&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uint8(av)
	aw = int32(int64(X&e) | int64(int32(uint32(l1)>>15)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uint8(aw)
	ax = int32(int64(V&e) | int64(int32(uint32(l1)>>14)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = uint8(ax)
	ay = int32(int64(T&e) | int64(int32(uint32(l1)>>13)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(ay)
	az = int32(int64(R&e) | int64(int32(uint32(l1)>>12)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(az)
	aA = int32(int64(P&e) | int64(int32(uint32(l1)>>11)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uint8(aA)
	aB = int32(int64(N&e) | int64(int32(uint32(l1)>>10)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(aB)
	aC = int32(int64(K&e) | int64(int32(uint32(l1)>>9)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = uint8(aC)
	Z = 8
	aD = int32(int64(I&e) | int64(int32(uint32(l1)>>(uint(Z)%32))&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = uint8(aD)
	aE = int32(int64(G&e) | int64(int32(uint32(l1)>>7)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = uint8(aE)
	aF = int32(int64(E&e) | int64(int32(uint32(l1)>>6)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uint8(aF)
	aG = int32(int64(C&e) | int64(int32(uint32(l1)>>5)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = uint8(aG)
	aH = int32(int64(A&e) | int64(int32(uint32(l1)>>4)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uint8(aH)
	aI = int32(int64(y&e) | int64(int32(uint32(l1)>>3)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uint8(aI)
	aJ = int32(int64(w&e) | int64(int32(uint32(l1)>>2)&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uint8(aJ)
	aK = int32(int64(t&e) | int64(int32(uint32(l1)>>(uint(c)%32))&c<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint8(aK)
	aa = *(*int32)(unsafe.Add(a, uint32(o+Z)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL&255 | p
	ab = o + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM&255 | p
	aN = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	q = aN + 920
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		goto L
	}
	ac = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	if r == 0 {
		goto N
	}
	aO = Fn4595(m, q, -1, 0)
	a = m.M
N:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if ae == ad {
		l = ad
		goto d
	}
	s = ae
O:
	af = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if af == 0 {
		goto e
	}
	k = af
P:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(k+38))))
	if 2 < aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = aR & -2
	aS = *(*int32)(unsafe.Add(a, uint32(ag+108)))
	if aQ == aS {
		goto b
	}
	aT = Fn4510(m, ag, b)
	a = m.M
	if aT == 0 {
		goto b
	}
	l = -1
d:
	aU = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	f = aU + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aV = base.B2i32(n == 1)
	if n == 1 {
		goto Q
	}
	aj = n
R:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	if n == 1 {
		i = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak&1 == 0 {
		goto f
	}
	h = ak
S:
	if h&2 == 0 {
		goto T
	}
	Fn4674(m, f, 1904, f)
	a = m.M
U:
	i = l
	goto a
L:
	ac = r
	goto M
V:
	l = 0
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ai != 0 {
		s = ai
		goto O
	}
	goto V
b:
	ah = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ah != 0 {
		k = ah
		goto P
	}
	goto e
Q:
	aj = 0
	goto R
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto f
T:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aW = base.B2i32(g == h&255)
	if g == h&255 {
		goto X
	}
	al = g
Y:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	if g == h&255 {
		goto U
	}
	if g&1 != 0 {
		h = g
		goto S
	}
	goto W
X:
	al = 0
	goto Y
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, i, S, s, d, c, t, T, j, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, u, ah, o, ai, aj, ak, al, am, an, v int32
	var ao, p, ap, aq, ar, as, at, au, w, x, av, q, aw, ax, ay, az int32
	var aA, y, aB, aC, aD, aE, e, z, aF, aG, aH, aI, aJ, A, B, aK int32
	var k, aL, l, n, C, b, aM, aN, D, r, E, aO, aP, F, aQ, aR int32
	var G, H, g, aS, I, h, aT, aU, J, K, L, N, f, aV, O, aW int32
	var aX, aY, aZ, a0, P, a1, a2, Q, a3, a4, a5, a6 int32
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if S != 132 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 0
j:
	s = -2
	d = l1 & s
	c = l0 & s
	switch l3 {
	case 0, 13:
		goto k
	default:
	case 5, 18:
		goto l
	case 10, 23:
		goto m
	case 26:
		goto n
	}
b:
	f = 0
o:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if aV != l3 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	if O == 0 {
		goto p
	}
	aW = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if aW == 0 {
		goto d
	}
q:
	a5 = 132
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = f + 20425216
	a6 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a6)
a:
	m.G0 = i + 16
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if w != 20189268 {
		goto f
	}
	x = 8
	av = *(*int32)(unsafe.Add(a, uint32(d+x)))
	if uint32(x) < uint32(av&-5) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20187664 {
		goto r
	}
	aw = 137
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aw)
	ax = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ax)
	goto a
m:
	v = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c+v)))
	p = *(*int32)(unsafe.Add(a, uint32(d+v)))
	if ao != p {
		goto b
	}
	if p != 20189268 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ap) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(aq) {
		goto b
	}
	ar = 143
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ar)
	as = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(as)
	goto a
l:
	u = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+u)))
	o = *(*int32)(unsafe.Add(a, uint32(d+u)))
	if ah != o {
		goto b
	}
	if o != 20189268 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ai) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(aj) {
		goto b
	}
	ak = 134
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ak)
	al = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(al)
	goto a
k:
	t = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d+t)))
	if T != j {
		goto b
	}
	if j != 20225472 {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
	if U != 111 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
	W = *(*int32)(unsafe.Add(a, uint32(l4+V<<2)))
	if W&-2 != c {
		goto h
	}
	X = 3
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(X)
	Y = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(Y)
	goto a
u:
	if j != 20189268 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(ab) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(ac) {
		goto b
	}
	ad = 130
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	ae = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ae)
	goto a
h:
	Z = 131
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Z)
	aa = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aa)
	goto a
v:
	if j != 20182860 {
		goto b
	}
	af = 129
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(af)
	ag = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ag)
	goto a
t:
	if o != 20182860 {
		goto b
	}
	am = 133
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(am)
	an = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(an)
	goto a
s:
	if p != 20182860 {
		goto b
	}
	at = 142
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	au = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(au)
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if z == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aF != 803 {
		goto i
	}
	aG = 135
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aG)
	aH = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aH)
	goto a
r:
	if q == 20216096 {
		ay = 140
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
		az = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(az)
		goto a
	}
	if q != 20225472 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = 96
	if aA&y == y {
		aB = 139
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aB)
		aC = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aC)
		goto a
	}
	aD = 141
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aD)
	aE = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aE)
	goto a
i:
	if w != 20214992 {
		goto w
	}
	if e == 20187664 {
		aI = 138
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aI)
		aJ = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aJ)
		goto a
	}
w:
	A = 12
	B = i + A
	aK = m.G0
	k = aK - 16
	m.G0 = k
	aL = Fn2629(m, e, 20278548, k+A)
	a = m.M
	if B == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
x:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 1 {
		b = 0
		goto g
	}
	if l&1 != 0 {
		goto y
	}
	b = l
g:
	m.G0 = k + 16
	if b == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aM != 20184656 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if aN&2 == 0 {
		goto c
	}
	D = 24
	r = *(*int32)(unsafe.Add(a, uint32(b+D)))
	E = *(*int32)(unsafe.Add(a, uint32(r+D)))
	if E&12 != 0 {
		goto c
	}
	if E&1 == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if aP != 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	if aQ != 0 {
		goto z
	}
	G = 1
A:
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = 0
	if b == g {
		h = g
		goto e
	}
	if H == 0 {
		h = g
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+192)))
	I = Fn1446(m, b)
	a = m.M
	if aS != H {
		h = g
		goto e
	}
	if uint32(I) < 2 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+464))) = I
	*(*int32)(unsafe.Add(a, uint32(e+460))) = b
	h = 1
e:
	if h == 0 {
		goto c
	}
	aT = 136
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aT)
	aU = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aU)
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
y:
	n = l & -2
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		b = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	b = n
	goto g
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	G = base.B2i32(aR != 0)
	goto A
B:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a2)
	Q = l2 + 2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3&7<<1)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a4)
	goto a
d:
	P = f + 28
	if P != 1120 {
		f = P
		goto o
	}
	goto B
p:
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if aX != aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if aZ == a0 {
		goto q
	}
	goto d
	goto d
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, d, l, n, s, o, j, t, u, aJ, aK, v, w, x, y int32
	var e, z, A, aL, aM, B, aN, C, aO, D, aP, E, aQ, F, aR, G int32
	var aS, H, p, q, i, aT, I, aU, J, aV, K, aW, L, N, f, O int32
	var aX, P, aY, Q, aZ, R, a0, S, a1, T, a2, U, a3, V, a4, W int32
	var a5, a6, a7, X, a8, g, Y, a9, Z, ba, aa, bb, ab, bc, ac, bd int32
	var ad, be, ae, bf, af, bg, ag, ah, bh, h, ai, bi, aj, bj, ak, bk int32
	var al, bl, am, bm, an, bn, ao, bo, ap, bp, aq, ar, bq, b, as, br int32
	var at, bs, au, bt, av, bu, aw, bv, ax, bw, ay, bx, az, by, aA, bz int32
	var aB, bA, aC, bB, aD, bC, aE, bD, aF, bE, aG, bF, aH, bG, aI, bH int32
	var bI, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if base.I32_popcnt(r) != 1 {
		goto c
	}
	d = 20198636
	switch base.I32_ctz(r) {
	case 0:
		c = d
		goto a
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
	}
c:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4116(m, bI, 16917111)
	a = m.M
	c = bH
a:
	return c
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar+-1 < 0 {
		c = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = bq
	as = ar
h:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	at = b + 7
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bs)
	au = b + 6
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = b + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bt)
	aw = b + 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = b + 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bv)
	ay = b + 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = b + 3
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bx)
	aA = b + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = b + 15
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bA)
	aC = b + 11
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = b + 10
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = b + 9
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = b + 14
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bE)
	aG = b + 13
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bC)
	aH = b + 12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bG)
	aI = as + -1
	if aI != 0 {
		b = b + 16
		as = aI
		goto h
	}
	c = d
	goto a
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a5 != 90 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a6 != 102 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if a7 == 0 {
		goto i
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < 0 {
		c = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = a8
	Y = X
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Z = g + 7
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ba)
	aa = g + 6
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = g + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bb)
	ac = g + 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = g + 2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bd)
	ae = g + 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = g + 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bf)
	ag = Y + -1
	if ag != 0 {
		g = g + 8
		Y = ag
		goto j
	}
	c = d
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = p + -1
	if q < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p&1 != 0 {
		goto k
	}
	L = i
	N = q
l:
	if q == 0 {
		c = d
		goto a
	}
	f = L
	O = N + 1
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	P = f + 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aY)
	Q = f + 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = f + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aZ)
	S = f + 4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = f + 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(a2)
	U = f + 5
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = f + 6
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a3)
	W = O + -2
	if W != 0 {
		f = f + 8
		O = W
		goto m
	}
	c = d
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = l + -1
	if n < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = l & 3
	if o != 0 {
		goto n
	}
	x = s
	y = n
o:
	if uint32(n) < 3 {
		c = d
		goto a
	}
	e = x
	z = y + 1
p:
	A = e + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
	B = e + 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = e + 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aN)
	D = e + 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = e + 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aP)
	F = e + 6
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = e + 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = z + -4
	if H != 0 {
		e = e + 8
		z = H
		goto p
	}
	c = d
	goto a
n:
	j = s
	t = o
q:
	u = j + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aJ)
	v = j + 2
	w = t + -1
	if w != 0 {
		j = v
		t = w
		goto q
	}
	x = v
	y = o ^ -1 + l
	goto o
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = i + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aU)
	J = i + 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = i + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aV)
	L = i + 4
	N = p + -2
	goto l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah+-1 < 0 {
		c = d
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = bh
	ai = ah
r:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aj = h + 3
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bj)
	ak = h + 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = h + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bk)
	am = h + 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = h + 7
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bn)
	ao = h + 5
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = h + 6
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bo)
	aq = ai + -1
	if aq != 0 {
		h = h + 8
		ai = aq
		goto r
	}
	c = d
	goto a
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, e, b, d, r, K, s, t, L, N, O, u, P, aT, Q, v int32
	var w, R, S, aU, aV, T, aW, g, U, V, f, W, h, X, Y, aX int32
	var aY, x, Z, aZ, aa, a0, ab, a1, a2, ac, ad, i, ae, af, ag, ah int32
	var a3, ai, a4, aj, y, ak, z, al, a5, a6, a7, a8, am, A, an, B int32
	var ao, ap, a9, j, ba, C, aq, bb, ar, bc, as, at, bd, D, be, bf int32
	var bg, E, bh, bi, au, bj, av, F, aw, G, ax, bk, bl, bm, bn, ay int32
	var H, az, I, aA, aB, bo, k, bp, aC, aD, bq, aE, br, aF, aG, bs int32
	var aH, bt, aI, l, bu, J, bv, n, aJ, o, bw, aK, bx, c, aL, aM int32
	var p, aN, aO, aP, q, aQ, aR int32
	_, _ = a7, bm
	aS = m.G0
	e = aS - 16
	m.G0 = e
	b = Fn2167(m, l1, 20296536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	d = -1
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == 20197256 {
		goto k
	}
	K = 20197256
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto q
	}
	t = r
r:
	if t != K {
		goto s
	}
	w = 1
l:
	if w != 0 {
		goto k
	}
	f = b
b:
	W = l1 + 12
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	if h == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+72)))
	if aY != 2395 {
		goto t
	}
	x = Fn2161(m, l1, 20297696, 0, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if x != 0 {
		ac = x
		goto m
	}
	Z = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aa == Z {
		ab = Z
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = a0
u:
	if ab == 0 {
		goto n
	}
	c = d
a:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = aL
	aM = l1 + 12
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	if p == aL {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	aP = l1 + 24
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	m.G0 = e + 16
	return c
k:
	R = 8
	S = *(*int32)(unsafe.Add(a, uint32(b+R)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	if aU&32 != 0 {
		T = 0
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	T = aV
v:
	if T == l1 {
		goto w
	}
	f = b
	goto b
f:
	w = v
	goto l
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if O < 1 {
		v = N
		goto f
	}
	u = s + 16
	P = O
x:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT == K {
		goto y
	}
	Q = P + -1
	if Q == 0 {
		v = N
		goto f
	}
	u = u + 4
	P = Q
	goto x
z:
	v = 0
	goto f
s:
	L = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if L != 0 {
		t = L
		goto r
	}
	goto z
y:
	w = 1
	goto l
w:
	aW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if aW != 2394 {
		f = b
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		f = g
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		f = g
		goto b
	}
	Fn2144(m, b)
	a = m.M
	f = g
	goto b
m:
	ad = l1 + 24
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if i == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	ag = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if ah < ag {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if a3 != 0 {
		goto A
	}
	y = ag
	ak = 0
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	al = z + y
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if al <= a5 {
		j = z
		goto o
	}
	if z < y^1073741823 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn1132(m, a6)
	a = m.M
	c = d
	goto a
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = a2
	goto m
t:
	a1 = Fn2158(m, l1, 20297696, e+12)
	a = m.M
	if a1 < 0 {
		c = d
		goto a
	}
	goto n
h:
	E = 0
	bh = Fn5647(m, l0, l1, l2, E)
	a = m.M
	if bh < E {
		c = d
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bi != 0 {
		goto D
	}
	F = 1
	aw = E
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ax = G + F
	bk = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if ax <= bk {
		k = G
		goto p
	}
	if G < F^1073741823 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = Fn1132(m, bl)
	a = m.M
	c = d
	goto a
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	a4 = base.B2i32(ai == -1)
	if ai == -1 {
		goto G
	}
	aj = 2
H:
	y = aj
	ak = a4
	goto B
G:
	aj = 11
	goto H
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	C = ba + 16
	if ak == 0 {
		at = j
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = j
	aq = C + j
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(aq)+8)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(aq))) = -72340172838076674
	ar = l1 + 36
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bc + 9
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = as
I:
	bd = 128
	*(*uint8)(unsafe.Add(a, uint32(C+at))) = uint8(bd)
	D = l1 + 36
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*uint8)(unsafe.Add(a, uint32(C+be+1))) = uint8(ah)
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 2
	bg = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if bg < 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 1
	goto h
C:
	a8 = base.I32_div_s(al, int32(2))
	am = a8 * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = am
	A = l1 + 32
	an = Fn779(m, A, am)
	a = m.M
	if -1 < an {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	Fn2144(m, B)
	a = m.M
i:
	if an < 0 {
		c = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	j = a9
	goto o
D:
	au = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bj = base.B2i32(au == -1)
	if au == -1 {
		goto J
	}
	av = 1
K:
	F = av
	aw = bj
	goto E
J:
	av = 10
	goto K
p:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aC = bp + 16
	if aw == 0 {
		aG = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = k
	aD = aC + k
	bq = -2
	*(*uint8)(unsafe.Add(a, uint32(aD)+8)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(aD))) = -72340172838076674
	aE = l1 + 36
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = br + 9
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = aF
L:
	bs = 46
	*(*uint8)(unsafe.Add(a, uint32(aC+aG))) = uint8(bs)
	aH = l1 + 36
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bt + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	l = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bu == l {
		c = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if J == -1 {
		c = l
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	n = bv + J
	aJ = n + 16
	o = aI - J + -9
	if uint32(o) < 4 {
		goto M
	}
	bw = 149
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(n+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+17))) = o
N:
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = -1
	c = l
	goto a
F:
	bn = base.I32_div_s(ax, int32(2))
	ay = bn * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = ay
	H = l1 + 32
	az = Fn779(m, H, ay)
	a = m.M
	if -1 < az {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	if aB != 0 {
		goto j
	}
	Fn2144(m, I)
	a = m.M
j:
	if az < 0 {
		c = d
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	k = bo
	goto p
M:
	if o == 0 {
		goto O
	}
	base.MemoryCopy(m, aJ, n+25, o)
O:
	aK = l1 + 36
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + -9
	goto N
}
func Fn5723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, d, aO, n, N, aP, o, aQ, w, aR, O, P, x, Q, R, aS int32
	var y, aT, S, aU, aV, aW, aX, z, A, aY, aZ, T, a0, j, b, a1 int32
	var a2, U, V, e, a3, a4, W, X, a5, a6, Y, B, Z, aa, ab, C int32
	var ac, D, a7, E, ad, a8, k, ae, a9, af, F, ba, bb, ag, c, ah int32
	var f, bc, bd, be, G, ai, bf, bg, bh, bi, l, bj, bk, bl, p, bm int32
	var aj, ak, al, am, bn, H, I, an, bo, q, ao, ap, bp, aq, r, ar int32
	var bq, as, br, at, au, bs, bt, bu, s, av, J, bv, t, aw, ax, ay int32
	var bw, az, aA, aB, aC, bx, by, bz, bA, bB, K, aD, i, u, aE, L int32
	var bC, v, aF, aG, aH, bD, aI, aJ, aK, aL, bE, bF, bG, bH, aM int32
	var g, bI, h int64
	_, _, _, _, _, _ = aX, a2, a4, bd, bB, bH
	aN = m.G0
	d = aN - 16
	m.G0 = d
	if l1 != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aO, 16948124)
	a = m.M
a:
	aM = -1
o:
	m.G0 = d + 16
	return aM
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = 20439860
	aP = m.G0
	o = aP - 16
	m.G0 = o
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aQ&2 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if w == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if aR == N {
		z = w
		goto g
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(n+172)))
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if P < 2 {
		goto f
	}
	x = O + 20
	Q = P + -1
q:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(R+85))))
	if aS&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(R+448)))
	if y == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aT == N {
		z = y
		goto g
	}
h:
	S = Q + -1
	if S != 0 {
		x = x + 4
		Q = S
		goto q
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = Fn4103(m, aW, 16923199, o)
	a = m.M
	z = aV
g:
	m.G0 = o + 16
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	if A != aZ {
		goto r
	}
	T = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	j = *(*int32)(unsafe.Add(a, uint32(a0+T)))
	b = Fn2362(m, 16)
	a = m.M
	if b != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1132(m, a1)
	a = m.M
	goto a
i:
	Fn2365(m, b)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = Fn1132(m, bG)
	a = m.M
	goto a
c:
	aD = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	if i == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if u+-1 < 0 {
		aI = u
		goto u
	}
	aE = u
	L = u<<3 + -8
v:
	bC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	v = *(*int32)(unsafe.Add(a, uint32(bC+L)))
	if v == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
d:
	aH = aE + -1
	if 0 < aH {
		aE = aH
		L = L + -8
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aI = bD
u:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aJ
	aK = i + 12
	aL = aI << 3
	if aL == aJ {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aK)))
	base.MemoryFill(m, bE, int32(0), aL)
w:
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn2365(m, bF)
	a = m.M
	Fn2365(m, i)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	aM = 0
	goto o
r:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if bb&32 == 0 {
		goto x
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	c = Fn2362(m, 16)
	a = m.M
	if c == ag {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 7
	ah = 8
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = ah
	f = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	if f != 0 {
		goto z
	}
	Fn2365(m, c)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1132(m, bc)
	a = m.M
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b))) = 7
	U = 8
	*(*int32)(unsafe.Add(a, uint32(b+U))) = U
	V = b + 12
	e = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	if e == 0 {
		Fn2365(m, b)
		a = m.M
		a3 = *(*int32)(unsafe.Add(a, _consts[0]))
		a4 = Fn1132(m, a3)
		a = m.M
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	W = 8
	X = j + W
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b+W))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn2365(m, a6)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(uint32(Y) < 268435456) {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
		goto i
	}
	B = Fn2362(m, Y<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	if B == 0 {
		goto i
	}
	Z = j + 8
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto A
	}
	af = B
	F = 0
B:
	if F == 0 {
		K = b
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	base.MemoryCopy(m, af, ba, F)
	K = b
	goto c
A:
	ab = 0
	C = ab
	ac = ab
	D = aa
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	E = *(*int32)(unsafe.Add(a, uint32(a7+C)))
	if E == 0 {
		k = D
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		k = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	k = a8
j:
	ae = ac + 1
	if uint32(ae) < uint32(k) {
		C = C + 8
		ac = ae
		D = k
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	af = a9
	F = k << 3
	goto B
x:
	bz = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn4103(m, bA, 16848543, d)
	a = m.M
	goto a
z:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
D:
	be = Fn1785(m, l1, d+12, d+8, d+4, 0)
	a = m.M
	if be == 0 {
		K = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = 4
	bf = *(*int32)(unsafe.Add(a, uint32(G+ai)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&ai == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bh == 2 {
		goto F
	}
E:
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bi, 16845012)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if s+-1 < 0 {
		az = s
		goto G
	}
	av = s
	J = s<<3 + -8
H:
	bv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = *(*int32)(unsafe.Add(a, uint32(bv+J)))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	ay = av + -1
	if 0 < ay {
		av = ay
		J = J + -8
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = bw
G:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aA
	aB = c + 12
	aC = az << 3
	if aC == aA {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	base.MemoryFill(m, bx, int32(0), aC)
I:
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2365(m, by)
	a = m.M
	Fn2365(m, c)
	a = m.M
	goto a
F:
	l = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if l != 0 {
		goto J
	}
	Fn4147(m, 16960771, 714)
	a = m.M
l:
	aq = -1
K:
	r = aq
m:
	if r != -1 {
		au = r
		goto L
	}
	ar = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if as == ar {
		at = ar
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = br
M:
	if at != 0 {
		goto k
	}
	au = -1
L:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+20)))
	bu = Fn5677(m, c, bt, au)
	a = m.M
	if -1 < bu {
		goto D
	}
	goto k
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&1 == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bl, 16951298)
		a = m.M
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if !(15 < uint32(p)) {
		bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
		r = bm * (1 - p&3)
		goto m
	}
	aj = 3
	ak = int32(uint32(p) >> (uint(aj) % 32))
	al = p & aj
	am = ak<<2 + l
	bn = *(*int32)(unsafe.Add(a, uint32(am+8)))
	H = bn
	I = am + 4
	an = ak + -1
N:
	if 3 < uint32(H) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	q = bo | H<<30
	ao = an + -1
	if 0 < ao {
		H = q
		I = I + -4
		an = ao
		goto N
	}
	if q < 0 {
		goto O
	}
	r = q * (1 - al)
	goto m
b:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bp, 16803312)
	a = m.M
	goto l
O:
	if uint32(al) < 2 {
		goto b
	}
	ap = -2147483648
	if q == ap {
		aq = ap
		goto K
	}
	goto b
	goto b
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, j, a2, s, G, k, R, S, T, a3, t, a4, n, a5, U, H int32
	var V, a6, a7, I, b, u, a8, p, v, W, a9, ba, bb, l, bc, bd int32
	var be, bf, bg, bh, bi, w, X, Y, f, Z, aa, bj, ab, ac, q, ad int32
	var x, ae, af, y, ag, ah, ai, aj, bk, bl, ak, bm, e, J, al, am int32
	var o, an, K, g, bn, ao, h, ap, bo, aq, ar, z, bp, L, A, as int32
	var at, B, au, av, aw, bq, ax, br, ay, az, aA, aB, bs, c, C, aC int32
	var bt, bu, bv, aD, bw, r, bx, aE, N, D, by, aF, bz, aG, O, E int32
	var bA, aH, F, bB, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, P, bC, aU, bD, aV, aW, aX, aY, Q, aZ, a0, i int32
	_ = bh
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	if l4 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	G = a2
l:
	k = 0
	R = Fn4244(m, l2, l3, k, l4, 20444920, k, k, k, k, j+12)
	a = m.M
	if R == k {
		i = k
		goto a
	}
	S = R
	T = G
w:
	if l3 == 0-T {
		t = 20198636
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	t = a3
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != a5 {
		goto y
	}
	U = n + 20
	H = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		b = H
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	I = a6
z:
	if I != 0 {
		b = I
		goto m
	}
	i = 0
a:
	m.G0 = j + 16
	return i
v:
	s = 0
	if l2 == s {
		G = s
		goto l
	}
	if l3 == 0 {
		S = l2
		T = s
		goto w
	}
	G = s
	goto l
m:
	if t == 0 {
		goto A
	}
	if t != 20198636 {
		goto B
	}
A:
	u = 0
	a8 = m.G0
	p = a8 - 16
	m.G0 = p
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == u {
		goto C
	}
	l = Fn2166(m, b, 16872760)
	a = m.M
	if l != 0 {
		goto D
	}
	f = 0
c:
	m.G0 = p + 16
	if f == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != bj {
		goto e
	}
	ab = n + 24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto E
	}
	q = ac
F:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if x == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	if af != 0 {
		goto g
	}
	Fn2144(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if y == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	if ah != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	Fn2365(m, q)
	a = m.M
	if ad != 0 {
		q = ad
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	P = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aU == P {
		aV = P
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bD
G:
	if aV != 0 {
		goto H
	}
	aW = 20198636
I:
	i = aW
	goto a
y:
	a7 = Fn2166(m, l0, 16928819)
	a = m.M
	I = a7
	goto z
J:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	Q = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		i = Q
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		i = Q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	i = Q
	goto a
B:
	ai = 16873848
	aj = Fn12685(m, ai)
	a = m.M
	if -1 < aj {
		goto K
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bl, 16900328)
	a = m.M
	e = bk
L:
	if e != 0 {
		goto M
	}
	J = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		i = J
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		i = J
		goto a
	}
	Fn2144(m, b)
	a = m.M
	i = J
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if W == 0 {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a9 != 0 {
		f = 0
		goto c
	}
N:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, v, bb, 16920368)
	a = m.M
	f = ba
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	bc = Fn2184(m, l)
	a = m.M
	if bc != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn4108(m, v, bg, 16927714, p)
	a = m.M
	w = bf
P:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = w
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		f = w
		goto c
	}
	Fn2144(m, l)
	a = m.M
	f = w
	goto c
O:
	bi = Fn868(m, v, l, u, u)
	a = m.M
	w = bi
	goto P
M:
	o = Fn571(m, t)
	a = m.M
	if o == 0 {
		goto J
	}
	an = Fn572(m, o)
	a = m.M
	if an == 0 {
		goto d
	}
	K = n + 24
	g = an
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 != bn {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao == 0 {
		goto p
	}
	h = ao
R:
	ap = h + 8
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = Fn2162(m, g, bo, 2)
	a = m.M
	if aq < 0 {
		goto p
	}
	if aq != 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar != 0 {
		h = ar
		goto R
	}
p:
	aw = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if ax == aw {
		ay = aw
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = br
T:
	if ay == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto q
	}
	Fn2144(m, o)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
K:
	ak = 0
	bm = Fn3050(m, ai, aj, 1, ak, ak)
	a = m.M
	e = bm
	goto L
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	bs = m.G0
	c = bs - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == aB {
		goto U
	}
	if e != 0 {
		goto V
	}
U:
	aC = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if aC == 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if bt != 0 {
		d = 0
		goto b
	}
W:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, C, bv, 16920368)
	a = m.M
	d = bu
b:
	m.G0 = c + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	if d == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	aN = Fn572(m, o)
	a = m.M
	if aN != 0 {
		g = aN
		goto Q
	}
	goto d
S:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != h {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = z
X:
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = z
Y:
	if z == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = L
Z:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	if A == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto j
	}
	Fn2144(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if B == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto k
	}
	Fn2144(m, B)
	a = m.M
k:
	Fn2365(m, h)
	a = m.M
	goto i
V:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b | aD
	bw = Fn2179(m, C, c+12, e, c+8)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if -1 < bw {
		goto aa
	}
	if r&1 != 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	Fn2144(m, r)
	a = m.M
t:
	N = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&1 != 0 {
		d = N
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		d = N
		goto b
	}
	Fn2144(m, D)
	a = m.M
	d = N
	goto b
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	aG = -2
	O = Fn875(m, C, bz&aG, r&aG, j)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E&1 != 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto u
	}
	Fn2144(m, E)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F&1 != 0 {
		d = O
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		d = O
		goto b
	}
	Fn2144(m, F)
	a = m.M
	d = O
	goto b
H:
	aW = P
	goto I
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a2, b, a3, aa, x, o, ab, ac, i, ad, a4, a5, ae, af, ag int32
	var ah, ai, D, aj, E, y, ak, F, al, a6, a7, G, am, an, ao, ap int32
	var H, aq, ar, a8, a9, j, k, z, I, p, as, ba, bb, bc, e, at int32
	var q, bd, au, av, A, aw, ax, ay, az, r, aA, aB, aC, be, J, f int32
	var aD, aE, aF, bf, bg, bh, K, bi, c, L, bj, bk, aG, N, s, l int32
	var t, O, aH, aI, bl, aJ, bm, aK, P, bn, bo, aL, bp, aM, u, h int32
	var aN, aO, bq, br, aP, aQ, aR, Q, bs, bt, bu, v, R, S, bv, bw int32
	var aS, n, w, aT, aU, B, T, U, aV, bx, V, aW, W, aX, aY, by int32
	var aZ, a0, C, bz, a1, X, bA, bB, Y, bC, d, bD, bE int32
	var g int64
	_ = bg
	Z = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	if l3 == Z {
		aa = Z
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aa = a3
m:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if l1 == x {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		i = l1
		goto n
	}
c:
	o = 0
	ab = 1
	ac = Fn4244(m, l1, l2, o, l3, 20447888, ab, ab, o, o, b+96)
	a = m.M
	if ac == o {
		d = o
		goto a
	}
	i = ac
n:
	ad = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = Fn516(m, a4, b+48, ad)
	a = m.M
	if a5 != 0 {
		d = ad
		goto a
	}
	ae = aa + l2
	af = ae + -1
	if af != 0 {
		goto o
	}
	ag = 1
	j = ag
	k = ag
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 0 {
		goto p
	}
	e = 17588864
q:
	at = 2
	q = 3
	bd = base.I32_div_u_s(z+at, q)
	au = 0
	av = base.I32_div_s(z, q)
	A = z - av*q
	aw = q - A
	if uint32(aw) < uint32(q) {
		goto r
	}
	ax = au - A
s:
	ay = base.I32_div_u_s(ax<<2&252, int32(3))
	if j != 0 {
		goto t
	}
	az = ay
u:
	r = bd<<(uint(at)%32) - az
	if p == 0 {
		J = r
		f = p
		goto d
	}
	if r == 0 {
		J = r
		f = p
		goto d
	}
	aA = 4
	if uint32(aA) < uint32(p) {
		goto v
	}
	aB = aA
w:
	aC = aB & -4
	be = base.I32_div_u_s(r+-1, aC)
	J = be + r
	f = aC
d:
	aD = J + base.B2i32(k != 0)
	if -1 < aD {
		goto x
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 20198044 {
		goto e
	}
	bf = Fn2627(m, aF, 20198044)
	a = m.M
	if bf != 0 {
		goto e
	}
	bg = Fn4136(m)
	a = m.M
	K = 0
y:
	if K == 0 {
		d = aE
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn4116(m, bi, 17000794)
	a = m.M
	d = aE
a:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD == 0 {
		goto z
	}
	Fn515(m, b+48)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bE == 0 {
		goto A
	}
	Fn515(m, b)
	a = m.M
A:
	m.G0 = b + 128
	return d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ah != 0 {
		goto B
	}
	E = af
	y = 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ak == 0 {
		an = E
		goto f
	}
	F = 0
	al = Fn1665(m, ak, b+44, 4, 31)
	a = m.M
	if al < F {
		G = F
		goto g
	}
	if uint32(al) < 5 {
		G = 1
		goto g
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a7, 16803396)
	a = m.M
	G = a6
g:
	if G == 0 {
		d = F
		goto a
	}
	am = E + -1
	if am != 0 {
		an = am
		goto f
	}
	j = y
	k = 1
	goto b
B:
	ai = 0
	D = Fn2163(m, ah)
	a = m.M
	if D < ai {
		d = ai
		goto a
	}
	aj = ae + -2
	if aj != 0 {
		E = aj
		y = D
		goto C
	}
	j = D
	k = 1
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ao != 0 {
		goto D
	}
	aq = 1
E:
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a9 = Fn516(m, a8, b, ar)
	a = m.M
	if a9 != 0 {
		d = ar
		goto a
	}
	j = y
	k = aq
	goto b
D:
	ap = 0
	H = Fn2163(m, ao)
	a = m.M
	if H < ap {
		d = ap
		goto a
	}
	if uint32(an) < 2 {
		j = y
		k = H
		goto b
	}
	aq = H
	goto E
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba == 64 {
		e = as
		goto q
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bc, 17000838)
	a = m.M
	d = bb
	goto a
r:
	ax = aw
	goto s
t:
	az = au
	goto u
v:
	aB = p
	goto w
x:
	c = Fn743(m, aD, 0)
	a = m.M
	if c != 0 {
		goto F
	}
	d = 0
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = bh
	goto y
F:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		aG = c
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bj == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L+20)))
	N = bk
H:
	s = I + (z - A)
	if uint32(s) <= uint32(I) {
		goto I
	}
	l = N
	t = I
J:
	O = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+O))))
	aI = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t+aI))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(O)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bm)
	aK = bl << 8
	P = 63
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aK|aJ<<16)>>12)&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+aI))) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aK|aH)>>6)&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+O))) = uint8(bo)
	aL = 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+aH&P))))
	*(*uint8)(unsafe.Add(a, uint32(l+aL))) = uint8(bp)
	aM = t + aL
	if uint32(aM) < uint32(s) {
		l = l + 4
		t = aM
		goto J
	}
I:
	if j != 0 {
		goto K
	}
	u = 0
L:
	h = N + av<<2
	switch A + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		v = h
	}
i:
	if u == 0 {
		R = v
		goto O
	}
	if u == 0 {
		goto P
	}
	base.MemoryFill(m, v, int32(61), u)
P:
	R = v + u
O:
	if f == 0 {
		C = R
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if S == 0 {
		aS = c
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bv == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S+20)))
	n = bw
S:
	w = R - n
	if uint32(w) <= uint32(f) {
		a0 = w
		goto T
	}
	aT = base.I32_div_u_s(w+-1, f)
	aU = aT + w
	B = aT * f
	if B == 0 {
		goto k
	}
	T = w - B
	U = n + aU - T
	aV = n + B
	if T == 0 {
		goto U
	}
	base.MemoryCopy(m, U, aV, T)
U:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(U+-1))) = uint8(bx)
	if B == f {
		goto k
	}
	V = 0 - f
	aW = U
	W = aV + V
V:
	aX = aW + V
	aY = aX + -1
	if f == 0 {
		goto W
	}
	base.MemoryCopy(m, aY, W, f)
W:
	by = 10
	*(*uint8)(unsafe.Add(a, uint32(aX+-2))) = uint8(by)
	aZ = W + V
	if aZ != n {
		aW = aY
		W = aZ
		goto V
	}
k:
	a0 = aU
T:
	C = n + a0
Q:
	if k == 0 {
		a1 = C
		goto X
	}
	bz = 10
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bz)
	a1 = C + 1
X:
	X = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if X == 0 {
		Y = c
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bA == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X+20)))
	Y = bB
l:
	bC = Fn744(m, c, a1-Y)
	a = m.M
	d = bC
	goto a
h:
	N = aG
	goto H
G:
	aG = L + 16
	goto h
K:
	u = ay
	goto L
N:
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aP))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(Q)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aQ|aR<<8)>>4)&63))))
	*(*uint8)(unsafe.Add(a, uint32(h+aP))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+aQ<<(uint(Q)%32)&60))))
	*(*uint8)(unsafe.Add(a, uint32(h+Q))) = uint8(bu)
	v = h + 3
	goto i
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = 2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(aO)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+aN<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(br)
	v = h + aO
	goto i
j:
	n = aS
	goto S
R:
	aS = S + 16
	goto j
Y:
	Y = X + 16
	goto l
}
func Fn6045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, aL, b, aM, Y, y, n, Z, aa, o, ab, aN, aO, ac, ad, ae int32
	var af, C, ag, ah, D, ai, aj, ak, aP, aQ, E, al, aR, aS, p, q int32
	var am, k, an, aT, aU, aV, c, F, ao, i, ap, aW, G, aX, r, e int32
	var aq, ar, aY, aZ, a0, H, a1, d, I, a2, a3, as, J, j, K, L int32
	var at, N, au, s, t, av, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, aw, ax, ay, h, z, u, az, bf, aA, bg, O, v, w, bh, bi int32
	var aB, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, A, P, bu, bv int32
	var aC, l, x, aD, aE, B, Q, R, aF, bw, S, aG, T, aH, aI, bx int32
	var aJ, aK, U, V, by, bz, W, bA, f, bB, bC int32
	var g int64
	_ = aZ
	X = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	if l3 == X {
		Y = X
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Y = aM
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if l1 == y {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		o = l1
		goto p
	}
c:
	n = 0
	Z = 1
	aa = Fn4244(m, l1, l2, n, l3, 20448216, Z, Z, n, n, b+96)
	a = m.M
	if aa == n {
		f = n
		goto a
	}
	o = aa
p:
	ab = 0
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = Fn516(m, aN, b+48, ab)
	a = m.M
	if aO != 0 {
		f = ab
		goto a
	}
	ac = Y + l2
	ad = ac + -1
	if ad != 0 {
		goto q
	}
	p = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 0 {
		goto r
	}
	c = 17589760
s:
	F = int32(uint32(q+3)>>2) * 5
	if p != 0 {
		i = F
		goto d
	}
	ao = base.I32_rem_s(q, int32(4))
	if ao == 0 {
		i = F
		goto d
	}
	i = ao + F + -4
d:
	if k != 0 {
		goto t
	}
	r = i
	e = k
e:
	if -1 < r {
		goto u
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ar == 20198044 {
		goto f
	}
	aY = Fn2627(m, ar, 20198044)
	a = m.M
	if aY != 0 {
		goto f
	}
	aZ = Fn4136(m)
	a = m.M
	H = 0
v:
	if H == 0 {
		f = aq
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn4116(m, a1, 17000471)
	a = m.M
	f = aq
a:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bB == 0 {
		goto w
	}
	Fn515(m, b+48)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC == 0 {
		goto x
	}
	Fn515(m, b)
	a = m.M
x:
	m.G0 = b + 112
	return f
q:
	ae = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ae != 0 {
		goto y
	}
	ah = ad
	D = 0
z:
	ai = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ai == 0 {
		goto g
	}
	aj = 0
	ak = Fn1665(m, ai, b+44, 4, 31)
	a = m.M
	if ak < aj {
		E = aj
		goto h
	}
	if uint32(ak) < 5 {
		E = 1
		goto h
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aQ, 16803396)
	a = m.M
	E = aP
h:
	if E != 0 {
		goto A
	}
	f = 0
	goto a
y:
	af = 0
	C = Fn2163(m, ae)
	a = m.M
	if C < af {
		f = af
		goto a
	}
	ag = ac + -2
	if ag == 0 {
		p = C
		goto b
	}
	ah = ag
	D = C
	goto z
g:
	al = 0
	aR = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aS = Fn516(m, aR, b, al)
	a = m.M
	if aS != 0 {
		f = al
		goto a
	}
	p = D
	goto b
A:
	if uint32(ah) < 2 {
		p = D
		goto b
	}
	goto g
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == 85 {
		c = an
		goto s
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aV, 17000496)
	a = m.M
	f = aU
	goto a
t:
	if i == 0 {
		r = i
		e = k
		goto e
	}
	ap = 5
	if uint32(k) < uint32(ap) {
		G = ap
		goto B
	}
	aW = base.I32_rem_u_s(k, int32(5))
	G = k - aW
B:
	aX = base.I32_div_u_s(i+-1, G)
	r = aX + i
	e = G
	goto e
u:
	d = Fn743(m, r, 0)
	a = m.M
	if d != 0 {
		goto C
	}
	f = 0
	goto a
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = a0
	goto v
C:
	I = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if I == 0 {
		as = d
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if a2 == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = a3
E:
	if q < 4 {
		h = J
		z = am
		u = q
		goto F
	}
	j = J
	K = am
	L = q
G:
	at = 4
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	au = 8
	s = int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(au)%32)) ^ base.I32_rotr(N, au)
	t = 85
	av = base.I32_div_u_s(s, t)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(s-av*t)))))
	*(*uint8)(unsafe.Add(a, uint32(j+at))) = uint8(a4)
	a5 = base.I32_rem_u_s(av, t)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(a6)
	a7 = base.I32_div_u_s(s, int32(7225))
	a8 = base.I32_rem_u_s(a7, t)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+a8))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(a9)
	ba = base.I32_div_u_s(s, int32(614125))
	bb = base.I32_rem_u_s(ba, t)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+bb))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(bc)
	bd = base.I32_div_u_s(s, int32(52200625))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(be)
	aw = K + at
	ax = L + -4
	ay = j + 5
	if 7 < uint32(L) {
		j = ay
		K = aw
		L = ax
		goto G
	}
	h = ay
	z = aw
	u = ax
F:
	if u < 1 {
		A = h
		goto H
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if u != 1 {
		goto I
	}
	O = az << 16
j:
	v = O << 8
	if p != 0 {
		goto J
	}
	w = u + 1
K:
	if uint32(w) < 5 {
		goto L
	}
	bh = base.I32_rem_u_s(v, int32(85))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(bi)
M:
	aB = 85
	bj = base.I32_div_u_s(v, aB)
	bk = base.I32_rem_u_s(bj, aB)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bk))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bl)
N:
	bm = base.I32_div_u_s(v, int32(7225))
	bn = base.I32_rem_u_s(bm, int32(85))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+bn))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bo)
O:
	bp = base.I32_div_u_s(v, int32(614125))
	bq = base.I32_rem_u_s(bp, int32(85))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+bq))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(br)
	bs = base.I32_div_u_s(v, int32(52200625))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+bs))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bt)
	A = h + w
H:
	if r == 0 {
		U = A
		goto k
	}
	if e == 0 {
		U = A
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if P == 0 {
		aC = d
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bu == 0 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P+20)))
	l = bv
Q:
	x = A - l
	if uint32(x) <= uint32(e) {
		aK = x
		goto R
	}
	aD = base.I32_div_u_s(x+-1, e)
	aE = aD + x
	B = aD * e
	if B == 0 {
		goto m
	}
	Q = x - B
	R = l + aE - Q
	aF = l + B
	if Q == 0 {
		goto S
	}
	base.MemoryCopy(m, R, aF, Q)
S:
	bw = 10
	*(*uint8)(unsafe.Add(a, uint32(R+-1))) = uint8(bw)
	if B == e {
		goto m
	}
	S = 0 - e
	aG = R
	T = aF + S
T:
	aH = aG + S
	aI = aH + -1
	if e == 0 {
		goto U
	}
	base.MemoryCopy(m, aI, T, e)
U:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(aH+-2))) = uint8(bx)
	aJ = T + S
	if aJ != l {
		aG = aI
		T = aJ
		goto T
	}
m:
	aK = aE
R:
	U = l + aK
k:
	V = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if V == 0 {
		W = d
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if by == 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V+20)))
	W = bz
n:
	bA = Fn744(m, d, U-W)
	a = m.M
	f = bA
	goto a
i:
	J = as
	goto E
D:
	as = I + 16
	goto i
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	aA = bf<<8 | az<<16
	if uint32(u) < 3 {
		O = aA
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	O = aA | bg
	goto j
W:
	if uint32(w) < 3 {
		goto O
	}
	goto N
L:
	if w != 4 {
		goto W
	}
	goto M
J:
	w = 5
	goto K
l:
	l = aC
	goto Q
P:
	aC = P + 16
	goto l
V:
	W = V + 16
	goto n
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, ad, n, q, k, z, o, r, s, g, A, ae, af, l, B int32
	var ag, ah, ai, h, aj, ak, al, C, i, am, an, D, ao, E, F, ap int32
	var j, f, G, H, I, aq, J, K, L, ar, as, d, t, N, at, c int32
	var au, O, p, u, P, Q, R, v, S, av, aw, ax, ay, az, T, aA int32
	var U, aB, aC, aD, aE, aF, aG, aH, V, aI, aJ, aK, aL, aM, aN, aO int32
	var W, aP, aQ, aR, aS, X, aT, Y, aU, aV, aW, aX, Z, w, aY, aZ int32
	var a0, a1, a2, a3, a4, x, a5, a6, a7, a8, a9, ba, bb, y, aa, ab int32
	var e int32
	var bc, bd int64
	_, _, _, _, _, _, _ = af, ah, as, aM, aO, a9, bb
	ac = m.G0
	b = ac - 128
	m.G0 = b
	if l3 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = l2 + ad + -1
f:
	k = 0
	z = Fn4244(m, l1, l2, k, l3, 20453212, 1, 3, k, k, b+28)
	a = m.M
	if z == k {
		e = k
		goto b
	}
	o = z
	r = q
p:
	if r == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 0 {
		goto g
	}
	if r != 1 {
		goto g
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 20198044 {
		goto h
	}
	ae = Fn2627(m, A, 20198044)
	a = m.M
	if ae != 0 {
		goto h
	}
	af = Fn4136(m)
	a = m.M
i:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ak, 17048663)
	a = m.M
	e = aj
b:
	m.G0 = b + 128
	return e
o:
	n = l2 + -1
	if l1 == 0 {
		q = n
		goto f
	}
	if uint32(n) < 3 {
		o = l1
		r = n
		goto p
	}
	q = n
	goto f
r:
	al = m.G0
	C = 16
	i = al - C
	m.G0 = i
	am = *(*int32)(unsafe.Add(a, uint32(l+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&C == 0 {
		goto j
	}
	D = Fn3115(m, l)
	a = m.M
	if D == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	E = Fn4337(m, ao, D)
	a = m.M
	if E != 0 {
		d = E
		goto c
	}
	F = 12
	ap = *(*int32)(unsafe.Add(a, uint32(h+F)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	j = 0
	f = Fn873(m, ap, i+F, -2147483647, j)
	a = m.M
	if f == j {
		d = j
		goto c
	}
	G = Fn3115(m, f)
	a = m.M
	if G != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		d = j
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		d = j
		goto c
	}
	Fn2144(m, f)
	a = m.M
	d = j
c:
	m.G0 = i + 16
	if d != 0 {
		goto t
	}
	e = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(o+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 20198044 {
		goto l
	}
	ag = Fn2627(m, B, 20198044)
	a = m.M
	if ag != 0 {
		goto l
	}
	ah = Fn4136(m)
	a = m.M
	h = 0
u:
	if l != 0 {
		goto r
	}
	goto i
h:
	goto i
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = ai
	goto u
t:
	t = 0
	N = *(*int32)(unsafe.Add(a, uint32(h+8)))
	at = *(*int32)(unsafe.Add(a, uint32(N+152)))
	c = m.T0[at].(func(*base.Module, int32, int32) int32)(m, N, t)
	a = m.M
	if c == t {
		e = t
		goto b
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	O = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	u = *(*int32)(unsafe.Add(a, uint32(d+24)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	if p == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	v = 16
	S = 4
	av = *(*int32)(unsafe.Add(a, uint32(d+S)))
	*(*int32)(unsafe.Add(a, uint32(c+v))) = av
	bc = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(c+20))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d+v)))
	*(*int64)(unsafe.Add(a, uint32(c+28))) = bd
	aw = *(*int32)(unsafe.Add(a, uint32(s+S)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&v == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ay, 16904423)
	a = m.M
a:
	y = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		e = y
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = y
		goto b
	}
	Fn2144(m, c)
	a = m.M
	e = y
	goto b
k:
	d = 0
	goto c
j:
	ar = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	as = Fn4103(m, ar, 16978854, i)
	a = m.M
	goto k
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	J = Fn4337(m, aq, G)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if J != 0 {
		d = J
		goto c
	}
	goto j
x:
	e = c
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(s+4)))
	T = *(*int32)(unsafe.Add(a, uint32(az+80)))
	if T != 0 {
		goto y
	}
	U = 0
z:
	if U == 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aB, 16951514)
		a = m.M
		goto a
	}
	aC = Fn516(m, s, b+84, 0)
	a = m.M
	if aC == -1 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD < 2 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, aE, 16887575)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	goto a
y:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	U = base.B2i32(aA != 0)
	goto z
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	V = Fn8227(m, aF, aH, aG, b+40)
	a = m.M
	switch V {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	aO = Fn4103(m, aN, 16787032, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	Fn515(m, b+84)
	a = m.M
	goto a
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = W
	Fn515(m, b+84)
	a = m.M
	if W == 0 {
		goto a
	}
	if g != 0 {
		goto G
	}
	e = c
	goto b
F:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn1132(m, aL)
	a = m.M
	goto d
E:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aK, 16954925)
	a = m.M
	goto d
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aJ, 16898950)
	a = m.M
	goto d
C:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aI, 16891659)
	a = m.M
	goto d
G:
	if g == 20198636 {
		e = c
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&16 != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aR, 16904423)
		a = m.M
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if X != 0 {
		goto H
	}
	Y = 0
I:
	if Y == 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aU, 16951514)
		a = m.M
		goto a
	}
	aV = Fn516(m, g, b+40, 0)
	a = m.M
	if aV == -1 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 2 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn4116(m, aX, 16887575)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	goto a
H:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = base.B2i32(aT != 0)
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z < 2049 {
		goto K
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, w)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = Fn8230(m, aY, aZ, a0)
	a = m.M
	if w != 0 {
		goto L
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn515(m, b+40)
	a = m.M
	switch x {
	case 0:
		goto x
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ba = *(*int32)(unsafe.Add(a, _consts[68]))
	bb = Fn4103(m, ba, 16787032, b+16)
	a = m.M
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4 = Fn8230(m, a2, a3, Z)
	a = m.M
	x = a4
	goto n
Q:
	x = a1
	goto n
L:
	Fn4781(m, w)
	a = m.M
	goto Q
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = Fn1132(m, a8)
	a = m.M
	goto a
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a7, 16954925)
	a = m.M
	goto a
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a6, 16898950)
	a = m.M
	goto a
M:
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a5, 16891659)
	a = m.M
	goto a
}
func Fn6401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, g, au, av, aw, f, b, h, z, ax, A, r, ay, d, B, C int32
	var az, aA, D, aB, aC, aD, s, E, F, aE, j, G, n, H, I, J int32
	var K, t, L, aF, u, aG, N, e, O, aH, v, P, Q, aI, R, k int32
	var S, o, T, U, V, W, aJ, X, w, aK, Y, i, Z, aa, ab, ac int32
	var ad, ae, af, ag, p, ah, ai, aj, ak, al, q, aL, aM, aN, aO, aP int32
	var am, aQ, an, ao, x, aR, y, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ap, aq, a6, ar, l, as, c int32
	_ = aD
	at = m.G0
	g = at - 48
	m.G0 = g
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != 0 {
		goto q
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 16952407)
	a = m.M
	c = av
a:
	m.G0 = g + 48
	return c
q:
	f = 0
	b = Fn2166(m, l1, 16956163)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 65536
	z = g + 32
	ax = m.G0
	A = 16
	r = ax - A
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn868(m, ay, b, 16898522, z)
	a = m.M
	m.G0 = r + A
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B == 20225472 {
		goto r
	}
	if B != 20154224 {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C != 0 {
		j = d
		G = C
		goto e
	}
	i = d
d:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	aj = i
s:
	Fn2144(m, aj)
	a = m.M
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(h+72)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+36)))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, aL, 17063712, q, 1)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if am == q {
		an = q
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aQ
t:
	if an != 0 {
		c = q
		goto a
	}
	if aO != 0 {
		goto u
	}
	ao = 0
	x = l0 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	y = h + 72
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	Fn6399(m, h, aU, aY, a2, ao)
	a = m.M
	c = ao
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	aj = p
	goto s
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = f
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		c = f
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = f
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
e:
	n = Fn6397(m, h, l0, j+16, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 65536
	t = 16
	L = g + t
	aF = m.G0
	u = aF - t
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn868(m, aG, b, 16898522, L)
	a = m.M
	m.G0 = u + t
	if N == 0 {
		goto c
	}
	e = N
v:
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if O != 20225472 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aH == 0 {
		p = e
		goto g
	}
	v = Fn3093(m, e, 16999566, 16809078)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if v == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	k = v
	S = aI
x:
	o = Fn6397(m, h, l0, k+16, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
m:
	if o == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto n
	}
	Fn2144(m, o)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 65536
	aJ = m.G0
	X = 16
	w = aJ - X
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn868(m, aK, b, 16898522, g)
	a = m.M
	m.G0 = w + X
	if Y != 0 {
		e = Y
		goto v
	}
	goto c
r:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		p = d
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = 16999566
	aB = *(*int32)(unsafe.Add(a, uint32(h+72)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aA, D)
	a = m.M
	s = Fn3093(m, d, D, 16809078)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	if s == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s+8)))
	j = s
	G = aE
	goto e
w:
	if O != 20154224 {
		i = e
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if R == 0 {
		i = e
		goto d
	}
	k = e
	S = R
	goto x
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if a4 != a5 {
		c = 20198636
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[70])) = aq
	if aq != 0 {
		goto p
	}
	Fn2144(m, 20198636)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if ar != 0 {
		goto y
	}
	l = 20198636
z:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	c = l
	goto a
y:
	l = ar
	goto z
}
func Fn6667(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, x, y, z, d, A, B, C, e, D, E, F, f, G, H int32
	var I, g, J, K, L, h, N, O, P, i, Q, R, S, j, T, U int32
	var V, k, W, X, Y, l, Z, aa, ab, n, ac, ad, ae, o, af, ag int32
	var ah, p, ai, aj, ak, q, al, am, an, r, ao, ap, aq, s, ar, as int32
	var at, t, au, av, aw, u, ax, ay, aG, az, aA, v, aB, aC, aD, w int32
	var aE, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = y
			if y != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	z = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	C = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	F = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = H
			if H != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	I = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	L = b + 68
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	P = b + 40
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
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
	S = b + 36
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	V = b + 64
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			if X != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	Y = b + 52
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aa
			if aa != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	ab = b + 56
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ab))) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ad
			if ad != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ae = b + 60
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ag
			if ag != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ah = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ah))) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aj
			if aj != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	ak = b + 44
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ak))) = 0
		al = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = am
			if am != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	an = b + 24
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(an))) = 0
		ao = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ap
			if ap != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	aq = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aq))) = 0
		ar = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = as
			if as != 0 {
			} else {
				Fn2144(m, s)
				a = m.M
			}
		}
	}
	at = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(at))) = 0
		au = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < au {
		} else {
			av = au + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = av
			if av != 0 {
			} else {
				Fn2144(m, t)
				a = m.M
			}
		}
	}
	aw = b + 20
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aw))) = 0
		ax = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = ay
			if ay != 0 {
			} else {
				Fn2144(m, u)
				a = m.M
			}
		}
	}
	aG = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = az + 804
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	if v == aG {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aA))) = 0
		aB = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aC
			if aC != 0 {
			} else {
				Fn2144(m, v)
				a = m.M
			}
		}
	}
	aD = az + 808
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	if w == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aD))) = 0
		aE = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = aF
			if aF != 0 {
			} else {
				Fn2144(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, bA, ag, p, ah, h, bB, v, ai, aj, N, ak, al, O, am int32
	var an, P, q, r, ao, ap, aq, ar, Q, R, bC, g, bD, bE, bF, w int32
	var bG, as, at, au, av, bH, S, T, aw, bI, x, ax, ay, bJ, az, y int32
	var aA, aB, U, bK, aC, bL, aD, i, j, k, l, bM, bN, bO, bP, bQ int32
	var aE, bR, bS, aF, bT, bU, bV, bW, V, bX, bY, z, bZ, A, aG, aH int32
	var b0, b1, b2, b3, b4, b5, W, b6, b7, s, b8, b9, B, aI, aJ, ca int32
	var cb, cc, X, Y, aK, aL, aM, aN, aO, cd, C, ce, cf, cg, ch, D int32
	var ci, cj, ck, e, E, aP, aQ, cl, cm, cn, F, co, G, cp, aR, H int32
	var cq, Z, n, aS, aT, aU, aV, aa, aW, aX, aY, ab, aZ, a0, cr, t int32
	var a1, a2, cs, ct, a3, cu, cv, cw, cx, I, a4, a5, a6, cy, J, cz int32
	var a7, a8, cA, cB, cC, a9, cD, u, cE, ba, cF, bb, ac, K, cG, bc int32
	var L, bd, be, bf, cH, c int32
	var d, bg, o, bh, bi, bj, bk, cI, cJ, bl, cK, cL, ad, bm, bn, bo int64
	var bp, bq, br, ae, bs, bt, bu, bv, af, f, cM, bw, bx, by int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bX, b6, cc, cf, cj, cs, cu, cx, cy, cC, cF, cG
	bz = m.G0
	b = bz - 192
	m.G0 = b
	if l3 != 0 {
		goto x
	}
	ag = 0
y:
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(l2+-1) < 4 {
		h = l1
		goto z
	}
n:
	p = 0
	ah = Fn4244(m, l1, l2, p, l3, 20467992, 1, 4, p, p, b+32)
	a = m.M
	if ah == p {
		c = p
		goto a
	}
	h = ah
z:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	v = 100
	ai = ag + l2
	aj = ai + -1
	if aj != 0 {
		goto A
	}
	N = 0
	i = N
	j = N
	k = v
	l = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bM = Fn4873(m, b+64, bB, 3, 1000000000)
	a = m.M
	if bM < 0 {
		c = 0
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	switch int32(3) {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	if d < 0 {
		goto E
	}
	bq = 1000
	br = base.I64_div_u_s(d, bq)
	f = br + base.I64_extend_i32_u(base.B2i32(d-br*bq != 0))
b:
	if 0 < f {
		goto F
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bO, 17003122)
	a = m.M
	c = bN
a:
	m.G0 = b + 192
	return c
x:
	bA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ag = bA
	goto y
A:
	ak = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ak != 0 {
		goto G
	}
	P = aj
	q = 0
H:
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r == 0 {
		ap = P
		goto o
	}
	ao = P + -1
	if ao != 0 {
		ap = ao
		goto o
	}
	i = r
	j = q
	k = v
	l = 0
	goto c
G:
	al = 0
	O = Fn2163(m, ak)
	a = m.M
	if O < al {
		c = al
		goto a
	}
	am = ai + -2
	if am != 0 {
		P = am
		q = O
		goto H
	}
	an = 0
	i = an
	j = O
	k = v
	l = an
	goto c
o:
	aq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aq != 0 {
		goto I
	}
	R = 0
J:
	bC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g = Fn507(m, bC)
	a = m.M
	if g == 0 {
		goto K
	}
	if g != 0 {
		goto L
	}
	Fn4147(m, 16960771, 714)
	a = m.M
p:
	az = -1
M:
	y = az
q:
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
	if y != -1 {
		i = r
		j = q
		k = y
		l = R
		goto c
	}
K:
	U = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aC == U {
		aD = U
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bL
N:
	if aD != 0 {
		c = U
		goto a
	}
	i = r
	j = q
	k = -1
	l = R
	goto c
I:
	ar = 0
	Q = Fn2163(m, aq)
	a = m.M
	if Q < ar {
		c = ar
		goto a
	}
	if ap == 1 {
		i = r
		j = q
		k = v
		l = Q
		goto c
	}
	R = Q
	goto J
L:
	bD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bF, 16951298)
		a = m.M
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(w)) {
		bG = *(*int32)(unsafe.Add(a, uint32(g+12)))
		y = bG * (1 - w&3)
		goto q
	}
	as = 3
	at = int32(uint32(w) >> (uint(as) % 32))
	au = w & as
	av = at<<2 + g
	bH = *(*int32)(unsafe.Add(a, uint32(av+8)))
	S = bH
	T = av + 4
	aw = at + -1
O:
	if 3 < uint32(S) {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	x = bI | S<<30
	ax = aw + -1
	if 0 < ax {
		S = x
		T = T + -4
		aw = ax
		goto O
	}
	if x < 0 {
		goto P
	}
	y = x * (1 - au)
	goto q
f:
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bJ, 16803312)
	a = m.M
	goto p
P:
	if uint32(au) < 2 {
		goto f
	}
	ay = -2147483648
	if x == ay {
		az = ay
		goto M
	}
	goto f
F:
	if 2147483647999999 < uint64(f) {
		goto Q
	}
	cM = *(*int64)(unsafe.Add(a, _consts[71]))
	if f <= cM {
		goto R
	}
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bP, 16928991)
	a = m.M
	c = 0
	goto a
g:
	f = af
	goto b
B:
	if d < 0 {
		goto S
	}
	cL = base.I64_div_u_s(d, int64(1000))
	f = cL
	goto b
C:
	if d < 0 {
		goto T
	}
	bk = 1000
	cI = base.I64_div_u_s(d, bk)
	cJ = base.I64_rem_u_s(d, bk)
	f = cI + base.I64_extend_i32_u(base.B2i32(cJ != 0))
	goto b
D:
	bg = 1000
	o = base.I64_div_s(d, bg)
	bh = d - o*bg
	bi = bh >> 63
	bj = bh ^ bi - bi
	if 500 < uint64(bj) {
		goto U
	}
	if o&1 == 0 {
		af = o
		goto g
	}
	if bj != 500 {
		af = o
		goto g
	}
U:
	if !(d < 0) {
		f = o + 1
		goto b
	}
	f = o + -1
	goto b
T:
	bl = 0
	cK = base.I64_div_u_s(bl-d, int64(1000))
	f = bl - cK
	goto b
S:
	ad = 0
	bm = ad - d
	bn = 1000
	bo = base.I64_div_u_s(bm, bn)
	if bm-bo*bn != ad {
		goto V
	}
	bp = ad
W:
	f = bp - bo
	goto b
V:
	bp = -1
	goto W
E:
	ae = 0
	bs = ae - d
	bt = 1000
	bu = base.I64_div_u_s(bs, bt)
	if bs-bu*bt != ae {
		goto X
	}
	bv = ae
Y:
	af = bv - bu
	goto g
X:
	bv = -1
	goto Y
R:
	bQ = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if aE == 0 {
		bR = 0
		bS = *(*int32)(unsafe.Add(a, _consts[68]))
		Fn4116(m, bS, 16914421)
		a = m.M
		c = bR
		goto a
	}
	aF = Fn6784(m, b+76)
	a = m.M
	if aF < 0 {
		c = bQ
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[72]))
	if bT != 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, _consts[73]))
	if bU != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bV != 0 {
		goto Z
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(bW)
Z:
	V = 20244208
	bX = Fn12477(m, V)
	a = m.M
	bY = Fn12478(m, V, 20130272)
	a = m.M
	if bY != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = V
t:
	z = Fn2358(m, 1)
	a = m.M
	if z == 0 {
		goto aa
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bZ)
aa:
	*(*int32)(unsafe.Add(a, _consts[72])) = z
	if z != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto h
	}
	Fn2144(m, A)
	a = m.M
h:
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = Fn1132(m, b0)
	a = m.M
	c = b1
	goto a
s:
	b2 = *(*int32)(unsafe.Add(a, _consts[76]))
	if b2 != 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[73]))
	if b3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if b4 != 0 {
		goto ab
	}
	b5 = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(b5)
ab:
	W = 20244208
	b6 = Fn12477(m, W)
	a = m.M
	b7 = Fn12478(m, W, 20130272)
	a = m.M
	if b7 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = W
v:
	s = Fn2358(m, 1)
	a = m.M
	if s == 0 {
		goto ac
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b8)
ac:
	*(*int32)(unsafe.Add(a, _consts[76])) = s
	if s == 0 {
		goto ad
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b9 != 0 {
		goto ae
	}
ad:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto i
	}
	Fn2144(m, B)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = Fn1132(m, ca)
	a = m.M
	c = cb
	goto a
u:
	bw = 1000000
	bx = base.I64_div_u_s(f, bw)
	X = base.I32_wrap_i64(bx)
	Y = 60
	aK = base.I32_div_u_s(X, Y)
	aL = X - aK*Y
	aM = base.I32_div_u_s(X, int32(3600))
	aN = base.I32_rem_u_s(aK, Y)
	by = f - bx*bw
	if by == 0 {
		goto af
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(by)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aO = 16
	cd = m.G0
	C = cd - aO
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b + aO
	ce = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cf = Fn12661(m, b+80, 100, 17059293, ce)
	a = m.M
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(b+179))) = uint8(cg)
	m.G0 = C + 16
ag:
	e = Fn2368(m, b+80)
	a = m.M
	if e != 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, E)
	a = m.M
j:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = Fn1132(m, cl)
	a = m.M
	c = cm
	goto a
ae:
	cc = Fn4595(m, s, -1, 0)
	a = m.M
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	ch = m.G0
	D = ch - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cj = Fn12661(m, b+80, 100, 17059265, ci)
	a = m.M
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b+179))) = uint8(ck)
	m.G0 = D + 16
	goto ag
ah:
	if e&3 == 0 {
		n = e
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cn != 0 {
		goto ai
	}
	a1 = e - e
aj:
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a2 == 0 {
		goto w
	}
	Fn5124(m, a2)
	a = m.M
	cs = 5660
	ct = *(*int32)(unsafe.Add(a, _consts[72]))
	a3 = 1
	cu = Fn5125(m, ct, a3)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn5124(m, cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[76]))
	cx = Fn5125(m, cw, a3)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto k
	}
	Fn2144(m, I)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a6 == 0 {
		goto w
	}
	Fn2365(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
w:
	cy = 5616
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[77])) = cz
	if J == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto l
	}
	Fn2144(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	*(*int64)(unsafe.Add(a, _consts[80])) = f
	*(*int32)(unsafe.Add(a, _consts[81])) = aF
	cA = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	*(*int32)(unsafe.Add(a, _consts[82])) = k
	*(*int32)(unsafe.Add(a, _consts[83])) = a1
	*(*int32)(unsafe.Add(a, _consts[78])) = e
	*(*int32)(unsafe.Add(a, _consts[84])) = l
	*(*int32)(unsafe.Add(a, _consts[85])) = cA
	cB = *(*int32)(unsafe.Add(a, _consts[72]))
	cC = Fn4595(m, cB, -1, 0)
	a = m.M
	a9 = 0
	cD = m.G0
	u = cD - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a9
	cE = Fn5109(m, 3384, a9, u+12)
	a = m.M
	if cE != 0 {
		bb = -1
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = Fn12714(m, ba)
	a = m.M
	bb = ba
ak:
	m.G0 = u + 16
	if bb != -1 {
		c = 20198636
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cG = base.B2i32(K == 1)
	if K == 1 {
		goto al
	}
	bc = K
am:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bc)
	if K == 1 {
		goto an
	}
	Fn4611(m, ac)
	a = m.M
an:
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto m
	}
	Fn2144(m, L)
	a = m.M
m:
	Fn2365(m, e)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = bf
	cH = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4116(m, cH, 16955937)
	a = m.M
	c = bf
	goto a
e:
	a1 = t - e
	goto aj
d:
	aS = n + -5
	aT = n + -4
ao:
	aU = 4
	aV = aS + aU
	aa = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = aa
		goto ao
	}
	aY = aV
	ab = aa
ap:
	aZ = 1
	a0 = aY + aZ
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cr != 0 {
		aY = a0
		ab = ab + aZ
		goto ap
	}
	t = a0
	goto e
ai:
	F = e + 1
	if F&3 == 0 {
		n = F
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 0 {
		t = F
		goto e
	}
	G = e + 2
	if G&3 == 0 {
		n = G
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cp == 0 {
		t = G
		goto e
	}
	aR = 3
	H = e + aR
	if H&aR == 0 {
		n = H
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cq == 0 {
		t = H
		goto e
	}
	Z = e + 4
	if Z&3 != 0 {
		t = Z
		goto e
	}
	n = Z
	goto d
al:
	bc = 0
	goto am
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, q, ag, bf, c, bg, h, ah, bh, U, bi, z, bj, A, B, ai int32
	var e, bk, C, bl, x, D, aj, i, ak, al, E, bm, am, bn, F, bo int32
	var G, H, an, f, bp, I, bq, y, J, ao, j, ap, aq, K, br, bs int32
	var ar, V, W, b, bt, as, at, v, bu, L, X, bv, bw, bx, by, k int32
	var au, bz, av, bA, aw, Y, bB, bC, bD, N, bE, ax, bF, ay, bG, O int32
	var az, d, aA, aB, Z, bH, bI, bJ, P, bK, aC, bL, aD, bM, Q, aE int32
	var aF, aG, aH, aa, aI, aJ, r, aK, aL, aM, g, aN, bN, aO, ab, bO int32
	var w, aP, aQ, bP, l, aR, aS, bQ, aT, aU, aV, aW, aX, ac, ad, aY int32
	var n, o, p, R, S, T, aZ, a0, s, t, u, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, ae, bR, bb, bS, bc, bd, af int32
	_, _, _, _, _ = bj, bl, bo, bq, bx
	be = m.G0
	q = be - 16
	m.G0 = q
	if l2 == 2 {
		goto q
	}
	ag = 2
	bf = Fn4245(m, 16807308, l2, ag, ag)
	a = m.M
	if bf != 0 {
		goto q
	}
	af = 0
r:
	m.G0 = q + 16
	return af
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = Fn571(m, bg)
	a = m.M
	if h == 0 {
		af = 0
		goto r
	}
	ah = c + 4
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	U = 20290680
	bi = m.G0
	z = bi - 16
	m.G0 = z
	bj = Fn2629(m, bh, U, z+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 1 {
		e = 0
		goto c
	}
	if A&1 != 0 {
		goto F
	}
	e = A
c:
	m.G0 = z + 16
	bk = m.G0
	C = bk - 16
	m.G0 = C
	bl = Fn2629(m, 20190240, U, C+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if x == 1 {
		goto s
	}
	if x&1 == 0 {
		goto G
	}
	D = x & -2
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		i = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	i = D
t:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		E = i
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		E = i
		goto d
	}
	Fn2144(m, i)
	a = m.M
	E = i
d:
	m.G0 = C + 16
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	am = 20281388
	bn = m.G0
	F = bn - 16
	m.G0 = F
	bo = Fn2629(m, bm, am, F+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G == 1 {
		f = 0
		goto e
	}
	if G&1 != 0 {
		goto H
	}
	f = G
e:
	m.G0 = F + 16
	bp = m.G0
	I = bp - 16
	m.G0 = I
	bq = Fn2629(m, 20190240, am, I+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if y == 1 {
		goto u
	}
	if y&1 == 0 {
		goto I
	}
	J = y & -2
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ao {
		j = J
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	j = J
v:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		K = j
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		K = j
		goto f
	}
	Fn2144(m, j)
	a = m.M
	K = j
f:
	m.G0 = I + 16
	if e == 0 {
		goto b
	}
	if e != E {
		goto b
	}
	if f == 0 {
		goto b
	}
	if f != K {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&32 == 0 {
		goto b
	}
	ar = Fn572(m, h)
	a = m.M
	if ar != 0 {
		goto J
	}
	V = 0
	R = V
	S = V
	T = V
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = R
		t = S
		u = T
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = R
		t = S
		u = T
		goto g
	}
	Fn2144(m, e)
	a = m.M
	s = R
	t = S
	u = T
g:
	if f == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2144(m, h)
	a = m.M
w:
	if s == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	ae = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(bR+88)))
	if bb == ae {
		bc = ae
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = bS
L:
	if bc != 0 {
		goto M
	}
	bd = 20198636
N:
	af = bd
	goto r
F:
	B = A & -2
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		e = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
	e = B
	goto c
s:
	E = 0
	goto d
G:
	if x != 0 {
		i = x
		goto t
	}
	goto s
H:
	H = G & -2
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		f = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
	f = H
	goto e
u:
	K = 0
	goto f
I:
	if y != 0 {
		j = y
		goto v
	}
	goto u
a:
	if e == 0 {
		s = n
		t = o
		u = p
		goto g
	}
	R = n
	S = o
	T = p
	goto K
x:
	n = b
	o = 0
	p = aY
	goto a
l:
	aY = 0
	goto x
b:
	aJ = 0
	r = Fn2167(m, c, U)
	a = m.M
	if r != 0 {
		goto O
	}
	ac = 0
	ad = aJ
y:
	n = 0
	o = ac
	p = ad
	goto a
J:
	W = 20252448
	b = ar
P:
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bt != 20225472 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if as != -1 {
		v = as
		goto R
	}
Q:
	at = Fn2165(m, b)
	a = m.M
	if at == -1 {
		goto l
	}
	v = at
R:
	bu = m.G0
	L = bu - 16
	m.G0 = L
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 20193232 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X+84)))
	if bv&536870912 != 0 {
		goto m
	}
	bw = Fn2627(m, X, 20193232)
	a = m.M
	if bw != 0 {
		goto m
	}
	Fn4147(m, 16960634, 2497)
	a = m.M
	k = 0
S:
	m.G0 = L + 16
	if k != 0 {
		goto T
	}
	au = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if av == au {
		aw = au
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bA
U:
	if aw != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if bB&32 != 0 {
		goto V
	}
	if Y == 20193232 {
		goto W
	}
	bC = Fn2627(m, Y, 20193232)
	a = m.M
	if bC == 0 {
		goto X
	}
W:
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bD, 16792923)
	a = m.M
	O = -1
n:
	if !(0 <= O) {
		aY = 0
		goto x
	}
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto z
	}
	Fn2144(m, b)
	a = m.M
z:
	aa = 0
	aI = Fn572(m, h)
	a = m.M
	if aI != 0 {
		b = aI
		goto P
	}
	n = aa
	o = aa
	p = aa
	goto a
T:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
Y:
	d = Fn531(m, k, W)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto A
	}
	Fn2144(m, k)
	a = m.M
A:
	if d == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if bH&32 != 0 {
		goto Z
	}
	if Z == 20193232 {
		goto aa
	}
	bI = Fn2627(m, Z, 20193232)
	a = m.M
	if bI == 0 {
		goto ab
	}
aa:
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bJ, 16792923)
	a = m.M
	Q = -1
p:
	if 0 <= Q {
		goto ac
	}
	n = b
	o = 0
	p = d
	goto a
m:
	bx = Fn1781(m, c, b, v, L+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = by
	goto S
V:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bE != 20193444 {
		goto ad
	}
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
ae:
	ax = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ax + 1
af:
	bF = Fn1805(m, c, b, v, W)
	a = m.M
	O = bF
	goto n
X:
	Fn4147(m, 16960634, 2852)
	a = m.M
	O = -1
	goto n
ad:
	if 1073741823 < N {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
ag:
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ay + 1
ah:
	bG = Fn1806(m, c, b, v, W)
	a = m.M
	O = bG
	goto n
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
	goto o
Z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bK != 20193444 {
		goto ai
	}
	if 1073741823 < P {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ak:
	bL = Fn1805(m, c, b, v, d)
	a = m.M
	Q = bL
	goto p
ab:
	Fn4147(m, 16960634, 2852)
	a = m.M
	Q = -1
	goto p
ai:
	if 1073741823 < P {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
am:
	bM = Fn1806(m, c, b, v, d)
	a = m.M
	Q = bM
	goto p
O:
	aK = Fn572(m, h)
	a = m.M
	if aK == 0 {
		ac = r
		ad = aJ
		goto y
	}
	aL = 20252432
	aM = 0
	g = aK
an:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aL
	bN = m.G0
	aO = 16
	ab = bN - aO
	m.G0 = ab
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	w = Fn875(m, bO, aN, r, q)
	a = m.M
	m.G0 = ab + aO
	if w == 0 {
		n = g
		o = r
		p = aM
		goto a
	}
	if w != aL {
		goto ao
	}
	aP = 20252448
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < aQ {
		l = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aQ + 1
	l = aP
B:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto C
	}
	Fn2144(m, w)
	a = m.M
C:
	if l == 0 {
		n = g
		o = r
		p = aM
		goto a
	}
	bQ = Fn510(m, c, g, l)
	a = m.M
	if 0 <= bQ {
		goto ap
	}
	n = g
	o = r
	p = l
	goto a
aq:
	ac = r
	ad = 0
	goto y
ao:
	bP = Fn531(m, w, 20252448)
	a = m.M
	l = bP
	goto B
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto D
	}
	Fn2144(m, l)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
E:
	aX = Fn572(m, h)
	a = m.M
	if aX != 0 {
		g = aX
		goto an
	}
	goto aq
M:
	bd = ae
	goto N
}
func Fn7221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, am, an, ao, ap, B, aq, s, ar, o, as, bE, at, au, t, j int32
	var p, C, h, u, av, aw, bF, bG, ax, ay, az, q, v, w, aA, aB int32
	var D, f, E, aC, aD, F, aE, aF, G, H, aG, bH, aH, aI, aJ, aK int32
	var aL, aM, aN, b, c, aO, bI, aP, bJ, aQ, bK, aR, bL, aS, bM, aT int32
	var bN, aU, bO, aV, bP, aW, aX, I, bQ, J, K, L, N, O, P, Q int32
	var R, S, aY, T, U, k, l, i, x, aZ, a0, bR, bS, a1, a2, a3 int32
	var r, y, a4, z, a5, a6, V, a7, g, a8, a9, ba, bb, W, X, bc int32
	var bT, bd, be, bf, bg, bh, bi, bj, d, e, bk, bU, bl, bV, bm, bW int32
	var bn, bX, bo, bY, bp, bZ, bq, b0, br, b1, bs, bt, bu, bv, b2, Y int32
	var Z, aa, bw, bx, by, bz, A, bA, bB, bC, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, bD int32
	_, _ = bG, bS
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n < 2 {
		bD = 0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = n >> 1
	aq = 0 - B
	if B < l1 {
		goto h
	}
	if aq <= l1 {
		o = l1
		goto c
	}
h:
	s = base.I32_rem_s(l1, n)
	if s <= B {
		goto i
	}
	o = s - n
c:
	as = l0 + 28
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bE + at
	if at <= o {
		goto j
	}
	N = o
	O = am
	P = an
	Q = ao
	R = ap
	S = 0
k:
	if N <= -1 {
		goto l
	}
	bx = O
	by = P
	bz = R
	A = S
	bA = Q
m:
	bB = 0
	if A == bB {
		goto d
	}
	bC = l0 + 36
	ab = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 15 < ab {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0+ab<<2+40))) = A
d:
	ac = bB
	ad = bx
	ae = by
	af = bA
	ag = bz
e:
	ah = ac
	ai = ag
	aj = ad
	ak = ae
	al = af
f:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = al
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ai
	bD = ah
g:
	return bD
i:
	if s < aq {
		goto o
	}
	ar = 0
p:
	o = ar + s
	goto c
o:
	ar = n
	goto p
j:
	au = l0 + 36
	t = o
	j = ap
	p = am
	C = an
	h = ao
	u = 0
q:
	if C == 0 {
		goto r
	}
	v = C
	w = j
	aA = u
s:
	aB = p + 1
	if t < aB {
		goto t
	}
	D = aB
u:
	if D < v {
		goto v
	}
	f = v
w:
	E = v - f
	aC = 2
	aD = w + E<<(uint(aC)%32) + 4
	F = p - f
	aE = h + F<<(uint(aC)%32) + 8
	aF = f & 7
	if aF != 0 {
		goto x
	}
	aL = aE
	aM = aD
	aN = f
y:
	if uint32(f+-1) < 7 {
		goto z
	}
	b = aL
	c = aM
	aO = aN
A:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(b+aP)))
	*(*int32)(unsafe.Add(a, uint32(c+aP))) = bJ
	aQ = 8
	bK = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = bK
	aR = 12
	bL = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	*(*int32)(unsafe.Add(a, uint32(c+aR))) = bL
	aS = 16
	bM = *(*int32)(unsafe.Add(a, uint32(b+aS)))
	*(*int32)(unsafe.Add(a, uint32(c+aS))) = bM
	aT = 20
	bN = *(*int32)(unsafe.Add(a, uint32(b+aT)))
	*(*int32)(unsafe.Add(a, uint32(c+aT))) = bN
	aU = 24
	bO = *(*int32)(unsafe.Add(a, uint32(b+aU)))
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = bO
	aV = 28
	bP = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = bP
	aW = 32
	aX = aO + -8
	if aX != 0 {
		b = b + aW
		c = c + aW
		aO = aX
		goto A
	}
z:
	I = t - f
	if -1 < F {
		J = F
		K = h
		L = aA
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 63
	K = bQ
	L = h
B:
	if 0 < I {
		t = I
		j = w
		p = J
		C = E
		h = K
		u = L
		goto q
	}
	N = I
	O = J
	P = E
	Q = K
	R = w
	S = L
	goto k
r:
	if u != 0 {
		q = u
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != 0 {
		goto C
	}
	aw = Fn2362(m, 264)
	a = m.M
	if aw != 0 {
		q = aw
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1132(m, bF)
	a = m.M
	ah = -1
	ai = j
	aj = p
	ak = 0
	al = h
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(q+260))) = j
	v = 64
	w = q
	aA = 0
	goto s
C:
	ax = -1
	ay = av + ax
	*(*int32)(unsafe.Add(a, uint32(au))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0+40+ay<<2)))
	if az != 0 {
		q = az
		goto a
	}
	ah = ax
	ai = j
	aj = p
	ak = 0
	al = h
	goto f
t:
	D = t
	goto u
v:
	f = D
	goto w
x:
	G = aE
	H = aD
	aG = aF
D:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	aH = 4
	aI = H + aH
	aJ = G + aH
	aK = aG + -1
	if aK != 0 {
		G = aJ
		H = aI
		aG = aK
		goto D
	}
	aL = aJ
	aM = aI
	aN = f & -8
	goto y
l:
	aY = l0 + 36
	T = N
	U = O
	k = P
	l = Q
	i = R
	x = S
E:
	if U == 63 {
		goto F
	}
	y = U
	a4 = x
	z = l
G:
	a5 = 64 - k
	a6 = 0 - T
	if a5 < a6 {
		goto H
	}
	V = a6
I:
	a7 = 63 - y
	if V < a7 {
		goto J
	}
	g = a7
K:
	a8 = 2
	a9 = z + y<<(uint(a8)%32) + 8
	ba = i + k<<(uint(a8)%32) + 4
	bb = g & 7
	if bb != 0 {
		goto L
	}
	bh = ba
	bi = a9
	bj = g
M:
	if uint32(g+-1) < 7 {
		goto N
	}
	d = bh
	e = bi
	bk = bj
O:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	bl = 4
	bV = *(*int32)(unsafe.Add(a, uint32(d+bl)))
	*(*int32)(unsafe.Add(a, uint32(e+bl))) = bV
	bm = 8
	bW = *(*int32)(unsafe.Add(a, uint32(d+bm)))
	*(*int32)(unsafe.Add(a, uint32(e+bm))) = bW
	bn = 12
	bX = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	*(*int32)(unsafe.Add(a, uint32(e+bn))) = bX
	bo = 16
	bY = *(*int32)(unsafe.Add(a, uint32(d+bo)))
	*(*int32)(unsafe.Add(a, uint32(e+bo))) = bY
	bp = 20
	bZ = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = bZ
	bq = 24
	b0 = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	*(*int32)(unsafe.Add(a, uint32(e+bq))) = b0
	br = 28
	b1 = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(e+br))) = b1
	bs = 32
	bt = bk + -8
	if bt != 0 {
		d = d + bs
		e = e + bs
		bk = bt
		goto O
	}
N:
	bu = g + T
	bv = g + k
	if bv != 64 {
		Y = bv
		Z = i
		aa = a4
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i+260)))
	Y = 0
	Z = b2
	aa = i
P:
	bw = g + y
	if bu < 0 {
		T = bu
		U = bw
		k = Y
		l = z
		i = Z
		x = aa
		goto E
	}
	bx = bw
	by = Y
	bz = Z
	A = aa
	bA = z
	goto m
F:
	if x != 0 {
		r = x
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != 0 {
		goto Q
	}
	a0 = Fn2362(m, 264)
	a = m.M
	if a0 != 0 {
		r = a0
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = Fn1132(m, bR)
	a = m.M
	ac = -1
	ad = 63
	ae = k
	af = l
	ag = i
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(l+260))) = r
	y = -1
	a4 = 0
	z = r
	goto G
Q:
	a1 = -1
	a2 = aZ + a1
	*(*int32)(unsafe.Add(a, uint32(aY))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+40+a2<<2)))
	if a3 != 0 {
		r = a3
		goto b
	}
	ac = a1
	ad = 63
	ae = k
	af = l
	ag = i
	goto e
H:
	V = a5
	goto I
J:
	g = V
	goto K
L:
	W = ba
	X = a9
	bc = bb
R:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	bd = 4
	be = X + bd
	bf = W + bd
	bg = bc + -1
	if bg != 0 {
		W = bf
		X = be
		bc = bg
		goto R
	}
	bh = bf
	bi = be
	bj = g & -8
	goto M
n:
	Fn2365(m, A)
	a = m.M
	goto d
}
func Fn7656(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, bK, l, w, bL, ag, x, y, bM, bN, ah, q, ai, aj, ak, al int32
	var K, am, bO, an, bP, b, ao, z, ap, aq, bQ, bR, ar, bS, d, bT int32
	var bU, as, bV, at, L, bW, bX, N, au, av, A, aw, ax, bY, bZ, ay int32
	var b0, e, b1, b2, az, b3, aA, O, b4, b5, P, aB, aC, B, aD, aE int32
	var b6, b7, aF, b8, f, b9, ca, aG, cb, aH, Q, cc, cd, R, aI, aJ int32
	var C, aK, aL, ce, cf, aM, cg, g, ch, ci, aN, cj, aO, S, ck, cl int32
	var T, aP, aQ, D, aR, aS, cm, cn, aT, co, h, cp, cq, aU, cr, aV int32
	var U, cs, ct, V, aW, aX, E, aY, aZ, cu, cv, a0, cw, i, cx, cy int32
	var a1, cz, a2, W, cA, cB, X, a3, a4, F, a5, a6, cC, cD, a7, cE int32
	var j, cF, cG, a8, cH, a9, Y, cI, cJ, Z, ba, bb, G, bc, bd, cK int32
	var cL, be, cM, k, cN, cO, bf, cP, bg, aa, cQ, cR, ab, bh, bi, ac int32
	var bj, cS, r, bk, cT, cU, n, cV, cW, bl, cX, bm, ad, cY, cZ, ae int32
	var bn, bo, bp, c0, c1, c2, bq, br, bs, bt, c3, c4, bu, c5, s, p int32
	var c6, c7, c8, bv, c9, da, bw, bx, t, by, bz, db, dc, u, bA, dd int32
	var de, H, bB, bC, df, bD, dg, v, bE, dh, di, bF, o, af, bG, bH int32
	var c, bI, bJ, I int32
	J = 0
	bK = m.G0
	l = bK - 48
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	if y == ag {
		goto P
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))) = bN + -1
	Fn2197(m, y)
	a = m.M
	q = y
Q:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = q + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	am = q + -4
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bO&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = J
	*(*int32)(unsafe.Add(a, uint32(q+8))) = J
	an = ai + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	b = q
R:
	if b == 0 {
		I = J
		goto c
	}
	if w&292 == 32 {
		goto S
	}
	ao = w
T:
	if bL != 0 {
		goto U
	}
	z = ao
V:
	if z&2 == 0 {
		A = z
		goto d
	}
	ap = 16990390
	aq = Fn12685(m, ap)
	a = m.M
	if -1 < aq {
		goto W
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bR, 16900328)
	a = m.M
	d = bQ
X:
	if d != 0 {
		goto Y
	}
	c = 0
a:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		I = c
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		I = c
		goto c
	}
	Fn2144(m, b)
	a = m.M
	I = c
c:
	m.G0 = l + 48
	return I
Z:
	b = ag
	goto R
P:
	ah = Fn4220(m, 20187664)
	a = m.M
	if ah == 0 {
		goto Z
	}
	q = ah
	goto Q
b:
	af = 0
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		c = af
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		c = af
		goto a
	}
	Fn2144(m, o)
	a = m.M
	c = af
	goto a
d:
	if A&4 == 0 {
		B = A
		goto e
	}
	aw = 16991247
	ax = Fn12685(m, aw)
	a = m.M
	if -1 < ax {
		goto aa
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bZ, 16900328)
	a = m.M
	e = bY
ab:
	if e != 0 {
		goto ac
	}
	c = 0
	goto a
S:
	ao = w & -293
	goto T
U:
	z = w
	goto V
Y:
	if d == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+84)))
	if bU&33554432 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = b + 8
	L = *(*int32)(unsafe.Add(a, uint32(at)))
	if bV <= L {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = L + 1
	bW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bW+L<<2))) = d
	N = 0
g:
	if N <= -1 {
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	A = z & -3
	goto d
W:
	ar = 0
	bS = Fn3050(m, ap, aq, 1, ar, ar)
	a = m.M
	d = bS
	goto X
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	N = -1
	goto g
ae:
	bX = Fn1566(m, b, d)
	a = m.M
	N = bX
	goto g
e:
	if B&8 == 0 {
		C = B
		goto i
	}
	aD = 16990685
	aE = Fn12685(m, aD)
	a = m.M
	if -1 < aE {
		goto af
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b7, 16900328)
	a = m.M
	f = b6
ag:
	if f != 0 {
		goto ah
	}
	c = 0
	goto a
ac:
	if e == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if b2&33554432 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b3 <= O {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = O + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b4+O<<2))) = e
	P = 0
k:
	if P < 0 {
		o = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	B = A & -5
	goto e
aa:
	ay = 0
	b0 = Fn3050(m, aw, ax, 1, ay, ay)
	a = m.M
	e = b0
	goto ab
j:
	Fn4147(m, 16960581, 569)
	a = m.M
	P = -1
	goto k
aj:
	b5 = Fn1566(m, b, e)
	a = m.M
	P = b5
	goto k
i:
	if C&16 == 0 {
		D = C
		goto m
	}
	aK = 16986641
	aL = Fn12685(m, aK)
	a = m.M
	if -1 < aL {
		goto ak
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cf, 16900328)
	a = m.M
	g = ce
al:
	if g != 0 {
		goto am
	}
	c = 0
	goto a
ah:
	if f == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if ca&33554432 == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aH = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cb <= Q {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cc+Q<<2))) = f
	R = 0
o:
	if R < 0 {
		o = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	C = B & -9
	goto i
af:
	aF = 0
	b8 = Fn3050(m, aD, aE, 1, aF, aF)
	a = m.M
	f = b8
	goto ag
n:
	Fn4147(m, 16960581, 569)
	a = m.M
	R = -1
	goto o
ao:
	cd = Fn1566(m, b, f)
	a = m.M
	R = cd
	goto o
m:
	if D&32 == 0 {
		E = D
		goto q
	}
	aR = 16991418
	aS = Fn12685(m, aR)
	a = m.M
	if -1 < aS {
		goto ap
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cn, 16900328)
	a = m.M
	h = cm
aq:
	if h != 0 {
		goto ar
	}
	c = 0
	goto a
am:
	if g == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+84)))
	if ci&33554432 == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
as:
	cj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aO = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cj <= S {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = S + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ck+S<<2))) = g
	T = 0
s:
	if T < 0 {
		o = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2144(m, g)
	a = m.M
t:
	D = C & -17
	goto m
ak:
	aM = 0
	cg = Fn3050(m, aK, aL, 1, aM, aM)
	a = m.M
	g = cg
	goto al
r:
	Fn4147(m, 16960581, 569)
	a = m.M
	T = -1
	goto s
at:
	cl = Fn1566(m, b, g)
	a = m.M
	T = cl
	goto s
q:
	if E&64 == 0 {
		F = E
		goto u
	}
	aY = 16990357
	aZ = Fn12685(m, aY)
	a = m.M
	if -1 < aZ {
		goto au
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cv, 16900328)
	a = m.M
	i = cu
av:
	if i != 0 {
		goto aw
	}
	c = 0
	goto a
ar:
	if h == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+84)))
	if cq&33554432 == 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = b + 8
	U = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cr <= U {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = U + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cs+U<<2))) = h
	V = 0
w:
	if V < 0 {
		o = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto x
	}
	Fn2144(m, h)
	a = m.M
x:
	E = D & -33
	goto q
ap:
	aT = 0
	co = Fn3050(m, aR, aS, 1, aT, aT)
	a = m.M
	h = co
	goto aq
v:
	Fn4147(m, 16960581, 569)
	a = m.M
	V = -1
	goto w
ay:
	ct = Fn1566(m, b, h)
	a = m.M
	V = ct
	goto w
u:
	if F&128 == 0 {
		G = F
		goto y
	}
	a5 = 16988314
	a6 = Fn12685(m, a5)
	a = m.M
	if -1 < a6 {
		goto az
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cD, 16900328)
	a = m.M
	j = cC
aA:
	if j != 0 {
		goto aB
	}
	c = 0
	goto a
aw:
	if i == 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+84)))
	if cy&33554432 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
aC:
	cz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a2 = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cz <= W {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = W + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cA+W<<2))) = i
	X = 0
A:
	if X < 0 {
		o = i
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto B
	}
	Fn2144(m, i)
	a = m.M
B:
	F = E & -65
	goto u
au:
	a0 = 0
	cw = Fn3050(m, aY, aZ, 1, a0, a0)
	a = m.M
	i = cw
	goto av
z:
	Fn4147(m, 16960581, 569)
	a = m.M
	X = -1
	goto A
aD:
	cB = Fn1566(m, b, i)
	a = m.M
	X = cB
	goto A
y:
	if G&256 == 0 {
		ac = G
		goto C
	}
	bc = 16987750
	bd = Fn12685(m, bc)
	a = m.M
	if -1 < bd {
		goto aE
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cL, 16900328)
	a = m.M
	k = cK
aF:
	if k != 0 {
		goto aG
	}
	c = 0
	goto a
aB:
	if j == 0 {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+84)))
	if cG&33554432 == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8 + 1
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a9 = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cH <= Y {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cI+Y<<2))) = j
	Z = 0
E:
	if Z < 0 {
		o = j
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto F
	}
	Fn2144(m, j)
	a = m.M
F:
	G = F & -129
	goto y
az:
	a7 = 0
	cE = Fn3050(m, a5, a6, 1, a7, a7)
	a = m.M
	j = cE
	goto aA
D:
	Fn4147(m, 16960581, 569)
	a = m.M
	Z = -1
	goto E
aI:
	cJ = Fn1566(m, b, j)
	a = m.M
	Z = cJ
	goto E
C:
	if ac == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ac
	bj = l + 32
	cS = m.G0
	r = cS - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bj
	bk = r + 12
	Fn2994(m, bk)
	a = m.M
	cT = Fn3065(m, bk, 16785870, bj)
	a = m.M
	if -1 < cT {
		goto aJ
	}
	Fn2998(m, r+12)
	a = m.M
	n = 0
aK:
	m.G0 = r + 48
	if n != 0 {
		goto aL
	}
	c = 0
	goto a
aG:
	if k == 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+84)))
	if cO&33554432 == 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bg = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cP <= aa {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cQ+aa<<2))) = k
	ab = 0
I:
	if ab < 0 {
		o = k
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto J
	}
	Fn2144(m, k)
	a = m.M
J:
	ac = G & -257
	goto C
aE:
	be = 0
	cM = Fn3050(m, bc, bd, 1, be, be)
	a = m.M
	k = cM
	goto aF
H:
	Fn4147(m, 16960581, 569)
	a = m.M
	ab = -1
	goto I
aN:
	cR = Fn1566(m, b, k)
	a = m.M
	ab = cR
	goto I
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+87))))
	if c1&2 != 0 {
		goto aO
	}
	Fn4147(m, 16960581, 333)
	a = m.M
	bq = -1
aP:
	if bq < 1 {
		goto aQ
	}
	br = 0
	bs = 16781250
	bt = Fn12685(m, bs)
	a = m.M
	if -1 < bt {
		goto aR
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c4, 16900328)
	a = m.M
	s = c3
aS:
	if s == 0 {
		c = br
		goto a
	}
	p = Fn574(m, b, 16927446)
	a = m.M
	if p != 0 {
		goto aT
	}
	t = 0
aU:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto K
	}
	Fn2144(m, s)
	a = m.M
K:
	if t == 0 {
		c = br
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	dc = m.G0
	u = dc - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	bA = u + 12
	Fn2994(m, bA)
	a = m.M
	dd = Fn3065(m, bA, 17037207, l)
	a = m.M
	if -1 < dd {
		goto aV
	}
	Fn2998(m, u+12)
	a = m.M
	H = 0
aW:
	m.G0 = u + 48
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		c = H
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		c = H
		goto a
	}
	Fn2144(m, t)
	a = m.M
	c = H
	goto a
aL:
	if n == 0 {
		goto L
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+84)))
	if cW&33554432 == 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bl + 1
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bm = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cX <= ad {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
	cY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cY+ad<<2))) = n
	ae = 0
M:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto N
	}
	Fn2144(m, n)
	a = m.M
N:
	bp = 0
	if ae < bp {
		c = bp
		goto a
	}
	goto G
aJ:
	cU = Fn3011(m, r+12)
	a = m.M
	n = cU
	goto aK
L:
	Fn4147(m, 16960581, 569)
	a = m.M
	ae = -1
	goto M
aY:
	cZ = Fn1566(m, b, n)
	a = m.M
	ae = cZ
	goto M
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = df
	bD = l + 16
	dg = m.G0
	v = dg - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bD
	bE = v + 12
	Fn2994(m, bE)
	a = m.M
	dh = Fn3065(m, bE, 17037230, bD)
	a = m.M
	if -1 < dh {
		goto aZ
	}
	Fn2998(m, v+12)
	a = m.M
	bF = 0
a0:
	m.G0 = v + 48
	c = bF
	goto a
aO:
	c2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bq = c2
	goto aP
aR:
	bu = 0
	c5 = Fn3050(m, bs, bt, 1, bu, bu)
	a = m.M
	s = c5
	goto aS
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+87))))
	if c7&2 == 0 {
		goto a1
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bv = c8
a2:
	c9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	da = Fn3163(m, s, bv, c9)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto O
	}
	Fn2144(m, p)
	a = m.M
O:
	t = da
	goto aU
a1:
	bv = p + 16
	goto a2
aV:
	de = Fn3011(m, u+12)
	a = m.M
	H = de
	goto aW
aZ:
	di = Fn3011(m, v+12)
	a = m.M
	bF = di
	goto a0
}
func Fn7813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, bk, b, bl, D, an, bm, bn, bo, bp, bq, br, ao, r, ap, bs int32
	var x, bt, aq, bu, E, bv, bw, bx, by, ar, bz, o, bA, d, as, bB int32
	var bC, bD, bE, at, au, F, bF, av, bG, bH, aw, bI, ax, ay, bJ, az int32
	var bK, bL, bM, bN, aA, aB, aC, bO, bP, s, aD, aE, bQ, bR, aF, aG int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aH, aI int32
	var b6, b7, aJ, j, aK, aL, aM, b8, f, b9, ca, t, cb, cc, aN, cd int32
	var G, V, ce, cf, aO, cg, i, ch, c, aP, y, H, p, aQ, aR, u int32
	var W, I, X, z, A, Y, aS, ci, aT, cj, aU, ck, aV, cl, aW, cm int32
	var aX, cn, J, aY, e, K, Z, q, k, aZ, a0, a1, a2, aa, co, cp int32
	var l, a3, cq, cr, B, cs, a4, a5, L, a6, a7, ct, ab, a8, g, ac int32
	var ad, ae, a9, cu, N, cv, ba, O, cw, bb, af, ag, cx, bc, cy, bd int32
	var ah, ai, cz, be, cA, aj, ak, cB, bf, h, cC, bg, P, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, Q, cP, R, cQ, cR, al, am int32
	var S, bh, bi, T, cS, cT, n int32
	var v, bj, cU, cV, w, U int64
	_, _, _, _, _, _, _, _ = bt, by, ca, cc, cp, cG, cJ, cN
	C = 0
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 76
	bl = m.G0
	D = bl - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	an = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&an != 0 {
		goto t
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bp, 16924329)
	a = m.M
	ao = bo
u:
	m.G0 = D + 16
	if ao == 0 {
		n = C
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		goto v
	}
	ap = 0
	bs = m.G0
	x = bs - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bj = 1000000000
	bt = Fn12342(m, ap, bj, x+8)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cV = base.I64_div_u_s(cU, bj)
	m.G0 = x + 16
	aq = 0
	bu = m.G0
	E = bu - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, _consts[21])) = aq
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cV
	bv = Fn12523(m, E+8, b+24)
	a = m.M
	if bv != 0 {
		ar = aq
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, _consts[21]))
	if bw != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
x:
	bx = *(*int32)(unsafe.Add(a, _consts[87]))
	by = Fn4141(m, bx)
	a = m.M
	ar = -1
w:
	m.G0 = E + 16
	if ar == 0 {
		goto i
	}
	n = ap
a:
	m.G0 = b + 80
	return n
t:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	br = Fn4230(m, l1, l1+16, bq, 16920820, D+12, 0)
	a = m.M
	ao = br
	goto u
i:
	aK = -1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL < aK {
		aM = aK
		goto y
	}
	if aL < 2 {
		goto z
	}
	aM = 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if uint32(f) < 536870911 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = Fn1132(m, b9)
	a = m.M
	n = 0
	goto a
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = b + 24
	bA = m.G0
	d = bA - 48
	m.G0 = d
	w = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(o))) = w
	as = 4
	bB = *(*int32)(unsafe.Add(a, uint32(r+as)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+87))))
	if bC&as != 0 {
		goto B
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bE, 16951141)
	a = m.M
	s = bD
d:
	m.G0 = d + 48
	if s == 0 {
		n = C
		goto a
	}
	aD = b + 40
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
D:
	aF = b + 36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
F:
	bU = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(bU) < 24 {
		goto G
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bW, 16929663)
	a = m.M
	j = bV
b:
	if j == 0 {
		n = C
		goto a
	}
	goto i
B:
	at = 32
	*(*int32)(unsafe.Add(a, uint32(d+at))) = b + 56
	au = 28
	*(*int32)(unsafe.Add(a, uint32(d+au))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(d+24))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d+20))) = o
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b + au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 44
	F = 0
	bF = Fn4231(m, r, 16792326, d)
	a = m.M
	if bF == F {
		s = F
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if !(-2147481749 < av) {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bH, 16929738)
		a = m.M
		s = bG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av + -1900
	aw = b + 40
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + ax
	ay = b + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + ax
	az = b + 48
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	bL = base.I32_rem_s(bK+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(az))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bM != bN {
		goto j
	}
	aA = Fn2541(m, r, 9)
	a = m.M
	if aA == 20198636 {
		goto H
	}
	aB = Fn3115(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aB
	if aB == 0 {
		s = F
		goto d
	}
H:
	aC = Fn2541(m, r, 10)
	a = m.M
	if aC == 20198636 {
		goto j
	}
	bO = Fn1654(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bO
	bP = Fn4117(m)
	a = m.M
	if bP != 0 {
		s = F
		goto d
	}
j:
	s = 1
	goto d
C:
	if uint32(aE) < 12 {
		goto D
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bR, 16929839)
	a = m.M
	j = bQ
	goto b
E:
	if uint32(aG) < 32 {
		goto F
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bT, 16929832)
	a = m.M
	j = bS
	goto b
G:
	bX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if !(uint32(bX) < 60) {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bZ, 16929975)
		a = m.M
		j = bY
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if !(uint32(b0) < 62) {
		b1 = 0
		b2 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b2, 16929642)
		a = m.M
		j = b1
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if !(-1 < b3) {
		b4 = 0
		b5 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b5, 16929807)
		a = m.M
		j = b4
		goto b
	}
	aH = b + 52
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == -1 {
		*(*int32)(unsafe.Add(a, uint32(aH))) = 0
		j = 1
		goto b
	}
	if uint32(aI) < 366 {
		aJ = 1
		goto I
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b7, 16929731)
	a = m.M
	aJ = b6
I:
	j = aJ
	goto b
A:
	t = Fn2362(m, f<<2+4)
	a = m.M
	if t == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = Fn1132(m, cb)
		a = m.M
		n = 0
		goto a
	}
	aN = 0
	cd = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	if V == cd {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89]))) = cf + -1
	i = V
K:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 127
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(i+32))) = uint8(ch)
	c = i
L:
	if c == 0 {
		am = aN
		goto k
	}
	aP = 0
	y = aP
	H = 1024
	p = aP
M:
	if f <= p {
		goto N
	}
	aQ = f - p
	aR = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = u + 28
	I = aR
	X = p << 1
	z = aR
O:
	A = *(*int32)(unsafe.Add(a, uint32(u+16)))
	Y = A & 32
	switch int32(uint32(A)>>2)&7 + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if Y == 0 {
		goto R
	}
	if A&64 != 0 {
		goto S
	}
	aW = 28
T:
	aX = u + aW
U:
	cn = *(*int32)(unsafe.Add(a, uint32(aX+p<<2+I)))
	J = cn
l:
	if uint32(J+-128) < 4294967169 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t+I))) = J
	aY = z + 1
	if aQ != aY {
		I = I + 4
		X = X + 2
		z = aY
		goto O
	}
	e = f
	K = aQ
W:
	if K == 0 {
		ab = y
		a8 = H
		g = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t+K<<2))) = 0
	if uint32(H) <= 536870911 {
		goto X
	}
	aa = y
n:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = Fn1132(m, co)
	a = m.M
	al = aa
o:
	am = al
k:
	Fn2365(m, am)
	a = m.M
	Fn2365(m, t)
	a = m.M
	if c == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto f
	}
	Fn2144(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	if cS != 0 {
		goto Y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88]))) = c
Z:
	n = aN
	goto a
J:
	aO = Fn2362(m, 36)
	a = m.M
	if aO != 0 {
		i = aO
		goto K
	}
	cg = Fn4137(m)
	a = m.M
	c = cg
	goto L
N:
	Fn2365(m, y)
	a = m.M
	Fn2365(m, t)
	a = m.M
	cP = Fn3011(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89])))
	if cQ != 0 {
		goto aa
	}
	cR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88]))) = c
ab:
	n = cP
	goto a
V:
	e = p + z
	K = z
	goto W
Q:
	if Y == 0 {
		goto ac
	}
	if A&64 != 0 {
		goto ad
	}
	aU = 28
ae:
	aV = u + aU
af:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aV+X))))
	J = cl
	goto l
P:
	if Y == 0 {
		goto ag
	}
	if A&64 != 0 {
		goto ah
	}
	aS = 28
ai:
	aT = u + aS
aj:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aT+p+z))))
	J = cj
	goto l
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = ci
	goto aj
ah:
	aS = 20
	goto ai
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = ck
	goto af
ad:
	aU = 20
	goto ae
R:
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	aX = cm
	goto U
S:
	aW = 20
	goto T
m:
	if f <= e {
		h = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ad = ac & 32
	if ac&64 != 0 {
		goto ak
	}
	ae = 28
al:
	a9 = g + ae
	switch int32(uint32(ac)>>2)&7 + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if ad == 0 {
		goto ao
	}
	ah = g + (ae + e<<2)
	ai = e
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cz == 37 {
		h = ai
		goto c
	}
	be = ai + 1
	if f != be {
		ah = ah + 4
		ai = be
		goto ap
	}
e:
	h = f
c:
	cC = m.G0
	bg = 16
	P = cC - bg
	m.G0 = P
	cD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+87))))
	if cE&bg != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = Fn4103(m, cF, 16973985, P)
	a = m.M
	Q = -1
g:
	m.G0 = P + 16
	if 0 <= Q {
		y = ab
		H = a8
		p = h
		goto M
	}
	am = ab
	goto k
q:
	l = Fn3047(m, k, a2)
	a = m.M
	if l == 0 {
		al = k
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 20225472 {
		goto ar
	}
	cq = Fn3003(m, c, l)
	a = m.M
	L = cq
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto r
	}
	Fn2144(m, l)
	a = m.M
r:
	if L < 0 {
		al = k
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = k
	a8 = q
	g = ct
	goto m
X:
	Z = y
	q = H
as:
	k = Fn2364(m, Z, q<<2)
	a = m.M
	if k != 0 {
		goto at
	}
	Fn2365(m, Z)
	a = m.M
	aa = 0
	goto n
au:
	aa = k
	goto n
at:
	aZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if aZ != 0 {
		a1 = aZ
		goto av
	}
	a0 = 20540192
	*(*int32)(unsafe.Add(a, _consts[90])) = a0
	a1 = a0
av:
	a2 = Fn12532(m, k, q, t, b+24, a1)
	a = m.M
	if a2 != 0 {
		goto q
	}
	if uint32(K<<8) <= uint32(q) {
		goto q
	}
	if base.B2i32(268435455 < uint32(q)) == 0 {
		Z = k
		q = q << 1
		goto as
	}
	goto au
ar:
	if a3 == 20189268 {
		cr = Fn1684(m, c, l, 10, 0)
		a = m.M
		L = cr
		goto h
	}
	B = Fn2152(m, l)
	a = m.M
	if B == 0 {
		L = -1
		goto h
	}
	cs = Fn3003(m, c, B)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto s
	}
	Fn2144(m, B)
	a = m.M
s:
	L = cs
	goto h
ak:
	ae = 20
	goto al
an:
	af = e << 1
	ag = e
aw:
	if ad != 0 {
		bc = a9
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bc = cx
ax:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bc+af))))
	if cy == 37 {
		h = ag
		goto c
	}
	bd = ag + 1
	if f != bd {
		af = af + 2
		ag = bd
		goto aw
	}
	goto e
am:
	if ad != 0 {
		goto ay
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	N = e
az:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+N))))
	if cv == 37 {
		h = N
		goto c
	}
	ba = N + 1
	if f != ba {
		N = ba
		goto az
	}
	goto e
ay:
	O = e
aA:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+O))))
	if cw == 37 {
		h = O
		goto c
	}
	bb = O + 1
	if f != bb {
		O = bb
		goto aA
	}
	goto e
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aj = cA + e<<2
	ak = e
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cB == 37 {
		h = ak
		goto c
	}
	bf = ak + 1
	if f != bf {
		aj = aj + 4
		ak = bf
		goto aB
	}
	goto e
aq:
	if e < 0 {
		goto aC
	}
	if e <= h {
		goto aD
	}
aC:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	cJ = Fn4103(m, cI, 16791655, cH)
	a = m.M
	Q = -1
	goto g
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(h <= cK) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[2]))
		cN = Fn4103(m, cM, 16792670, cL)
		a = m.M
		Q = -1
		goto g
	}
	cO = Fn3007(m, c, g, e, h)
	a = m.M
	Q = cO
	goto g
aa:
	Fn2365(m, c)
	a = m.M
	goto ab
p:
	goto Z
Y:
	Fn2365(m, c)
	a = m.M
	goto p
}
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, p, B, C, af, ag, ah, D, ai, aj, E, ak, i, q, F, G int32
	var al, k, H, am, I, J, K, r, an, f, l, L, N, O, ao, n int32
	var ap, s, P, aq, Q, R, t, g, u, v, w, x, ar, b, h, as int32
	var at, S, T, au, U, y, V, av, j, W, z, X, d, Y, aw, ax int32
	var ay, az, Z, aa, aA, A, ab, o, aB, ac, ad, aC, aD, aE, ae, aF int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if p != 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	return 28
m:
	Fn8247(m, l0, j, 4790)
	a = m.M
	return 1
a:
	return c
c:
	if u != v&base.B2i32(g == 36) {
		c = w
		goto a
	}
	if x&base.B2i32(g == 29) == 0 {
		goto n
	}
	return 40
k:
	if e == 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 120 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ag != 109 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if ah != 108 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if D == 0 {
		goto o
	}
	if D != 110 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if ai != 115 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if aj != 0 {
		goto b
	}
	return 39
l:
	B = 0
	C = 1
	g = B
	u = B
	v = C
	w = 40
	x = C
	goto c
p:
	t = 1
	g = i + t
	u = t
	v = k
	w = 38
	x = t
	goto c
b:
	r = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	f = 0
	l = p
	L = r
	N = r
q:
	O = 0
	if L&255 == O {
		n = O
		goto e
	}
	if 36 < uint32(f) {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
	if l&255 == ao {
		n = 1
		goto e
	}
r:
	n = 0
e:
	if N&255 == 0 {
		goto f
	}
	if 29 < uint32(f) {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
	if l&255 == ap {
		s = 1
		goto s
	}
f:
	s = 0
s:
	if an&255 == 0 {
		goto d
	}
	P = l & 255
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if P != aq {
		goto d
	}
	switch P + -33 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto d
	default:
		c = 2
		goto a
	}
o:
	E = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	i = 0
	q = p
	F = E
t:
	G = 0
	if F&255 == G {
		k = G
		goto g
	}
	if 36 < uint32(i) {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))))
	if q&255 == al {
		k = 1
		goto g
	}
u:
	k = 0
g:
	if ak&255 == 0 {
		goto h
	}
	H = q & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if H != am {
		goto h
	}
	switch H + -33 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		c = 2
		goto a
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3+E+i))))
	if I == 0 {
		goto p
	}
	J = 1
	K = i + J
	if K == -1 {
		c = J
		goto a
	}
	i = K
	q = I
	F = k
	goto t
v:
	g = f + 1
	u = 0
	v = n
	w = 40
	x = s
	goto c
w:
	return 1
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3+r+f))))
	if Q == 0 {
		goto v
	}
	R = f + 1
	if R != -1 {
		f = R
		l = Q
		L = n
		N = s
		goto q
	}
	goto w
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if ar == 0 {
		b = g
		goto i
	}
	if g != -1 {
		goto x
	}
	return 1
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	if h == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if uint32(as) < uint32(b) {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+16)))
	V = at
A:
	av = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+404))) = av
	X = V
	d = h
B:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	if b == 0 {
		goto C
	}
	base.MemoryCopy(m, X, l3, b)
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	if Y == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(aw+b+-1))) = uint8(Y)
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l2
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ay != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	if l1 != az+152 {
		goto j
	}
	Z = 0
E:
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(l1+aa))) = Z
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = aA
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	A = 0
	if l2 == A {
		c = A
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if ab == 0 {
		c = A
		goto a
	}
	o = l0 + 636
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	ac = 0
	ad = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	if aE != 0 {
		goto F
	}
	ae = ac
G:
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, aC, aD, ae)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + -1
	c = ac
	goto a
x:
	b = g + 1
	goto i
y:
	j = Fn8243(m, l0, 28, 4783)
	a = m.M
	if j == 0 {
		c = 1
		goto a
	}
	if 4294967271 < uint32(b) {
		goto m
	}
	W = b + 24
	z = Fn8243(m, l0, W, 4794)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+16))) = z
	if z != 0 {
		goto H
	}
	Fn8247(m, l0, j, 4796)
	a = m.M
	return 1
z:
	S = 1
	if 4294967271 < uint32(b) {
		c = S
		goto a
	}
	T = h + 16
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	U = b + 24
	y = Fn8338(m, l0, au, U, 4775)
	a = m.M
	if y == 0 {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	V = y
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = W
	X = z
	d = j
	goto B
j:
	Z = d
	goto E
F:
	ae = l3
	goto G
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, aR, b, aS, x, R, aT, aU, X, aV, h, aW, S, aX, aY, Y int32
	var y, aZ, a0, a1, a2, k, Z, aa, a3, a4, a5, a6, z, ab, a7, ac int32
	var c, a8, l, A, ad, B, n, a9, o, C, ae, af, D, ba, bb, f int32
	var bc, bd, be, bf, E, ag, ah, F, bg, bh, u, G, bi, bj, bk, bl int32
	var ai, H, bm, bn, bo, bp, p, aj, ak, bq, br, bs, bt, I, al, bu int32
	var am, d, bv, q, J, an, K, bw, r, bx, by, g, bz, ao, bA, bB int32
	var bC, ap, aq, bD, bE, T, bF, U, ar, v, as, at, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, au, bP, av, bQ, aw, bR, bS, i, ax, ay, bT int32
	var bU, bV, bW, az, bX, bY, aA, w, bZ, b0, aB, L, b1, b2, b3, b4 int32
	var s, aC, aD, b5, b6, b7, b8, N, aE, b9, aF, e, ca, t, O, aG int32
	var cb, cc, cd, aH, j, P, aI, aJ, aK, aL, aM, ce, cf, cg, aN, aO int32
	var Q, ch, ci, cj, ck, cl, cm, cn, co, aP, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, V, aQ, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM int64
	_ = bP
	W = 0
	aR = m.G0
	b = aR - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+8)
	aS = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	if R == aS {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89]))) = aU + -1
	h = R
r:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 127
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(h+32))) = uint8(aW)
	S = h
s:
	if S != 0 {
		goto t
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aY + 88
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX
	if y == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	if a0 == 2 {
		goto v
	}
	a1 = 0
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = a1
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 239
	a3 = *(*int32)(unsafe.Add(a, _consts[93]))
	if a3 != 2 {
		goto w
	}
	Fn4273(m, aa)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = Z
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a5 == a4 {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = k + 16
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[96]))
	if aZ == a6 {
		goto x
	}
	z = b + 120
	ab = 0
	a7 = m.G0
	ac = 48
	c = a7 - ac
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a8)
	Fn11411(m, c+36, c+47)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = ck
	m.G0 = c + ac
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	B = b + 120
	cl = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
b:
	Fn8816(m, b+16)
	a = m.M
a:
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 240
	return
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	if w == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
A:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if bx == 3 {
		goto D
	}
	by = m.G0
	g = by - 16
	m.G0 = g
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ao)
	if bz != ao {
		goto i
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bA
	bC = Fn4272(m)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ap)
	if ap == aq {
		goto E
	}
	Fn4273(m, bC)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bB
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bE == bD {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	if 2 < uint32(T) {
		goto G
	}
	bF = Fn11390(m, T)
	a = m.M
	v = bF
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as + -1
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if as != 1 {
		goto I
	}
	Fn11391(m, v)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aQ
	if V == aQ {
		goto J
	}
F:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(at)
	bG = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = at
	bH = Fn4272(m)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if bI == 3 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	Fn11404(m, l3+28, g+8)
	a = m.M
K:
	Fn4273(m, bH)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bG
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bK == bJ {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bL != 1 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bM != 0 {
		goto j
	}
	m.G0 = g + 16
	au = l3 + 24
M:
	bP = 0
	cD = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cD
	av = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 239
	if av == 2 {
		az = 20515124
		goto N
	}
	bQ = 20515120
	aw = b + 64
	bR = 0
	bS = m.G0
	i = bS - 32
	m.G0 = i
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bR
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ax
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bT
	cE = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cE
	bU = *(*int32)(unsafe.Add(a, _consts[99]))
	if bU != 2 {
		goto O
	}
	Fn4273(m, ay)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ax
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bW == bV {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = i + 32
	az = 20515124
N:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	aA = 0
	w = Fn873(m, bX, b+64, -2147483646, aA)
	a = m.M
	if w == aA {
		goto P
	}
	aH = av
	j = W
	P = W
	goto f
Q:
	bw = m.G0
	r = bw - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765224
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16780778, r+8, 19765240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	n = b + 72
	a9 = Fn8682(m, b+64, 19766224, 17051317, b+56)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if a9 == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	if base.I32_wrap_i64(aP)&1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	cp = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, C)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	if ba != 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88]))) = o
T:
	goto b
q:
	X = Fn2362(m, 36)
	a = m.M
	if X != 0 {
		h = X
		goto r
	}
	aV = Fn4137(m)
	a = m.M
	S = aV
	goto s
u:
	l = b + 120
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11406(m, k+4)
	a = m.M
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ad)
	goto y
R:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if base.I32_wrap_i64(aP)&1 == 0 {
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	ct = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	if f == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, E)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	if bg != 0 {
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88]))) = f
X:
	goto b
l:
	goto T
S:
	Fn2365(m, o)
	a = m.M
	goto l
V:
	u = Fn3011(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	if bi != 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88]))) = f
Z:
	if u != 0 {
		goto C
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bl + 88
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk
	if H == 0 {
		goto aa
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bn = *(*int32)(unsafe.Add(a, _consts[93]))
	if bn == 2 {
		goto ab
	}
	bo = 0
	bp = m.G0
	p = bp - 16
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bo
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 239
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	if bq != 2 {
		goto ac
	}
	Fn4273(m, ak)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aj
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bs == br {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = p + 16
ab:
	bt = *(*int32)(unsafe.Add(a, _consts[96]))
	if bm == bt {
		goto B
	}
	I = b + 160
	al = 0
	bu = m.G0
	am = 48
	d = bu - am
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(al)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bv)
	Fn11411(m, d+36, d+47)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = cy
	m.G0 = d + am
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	K = b + 160
	cz = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	goto b
m:
	goto X
W:
	Fn2365(m, f)
	a = m.M
	goto m
Y:
	Fn2365(m, f)
	a = m.M
	goto Z
aa:
	q = b + 160
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto ae
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn11406(m, p+4)
	a = m.M
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(an)
	goto ad
D:
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bN != 1 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bO != 0 {
		goto h
	}
	au = l3 + 24
	goto M
j:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11405(m, g, g+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10203(m, g+8, 17063712, 20103702, 20103736)
	a = m.M
	goto o
G:
	U = T + -8
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
	if ar <= -1 {
		goto o
	}
	v = U
	goto H
O:
	Fn11419(m, bQ, i+8)
	a = m.M
	goto k
P:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = b0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bZ
	if L == 0 {
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b2 == 2 {
		goto ag
	}
	b3 = 0
	b4 = m.G0
	s = b4 - 16
	m.G0 = s
	aC = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = b3
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 239
	b5 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b5 != 2 {
		goto ah
	}
	Fn4273(m, aD)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aC
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if b7 == b6 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = s + 16
ag:
	b8 = *(*int32)(unsafe.Add(a, _consts[96]))
	if b1 == b8 {
		goto A
	}
	N = b + 200
	aE = 0
	b9 = m.G0
	aF = 48
	e = b9 - aF
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aE)
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ca)
	Fn11411(m, e+36, e+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cI
	m.G0 = e + aF
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aH = base.B2i32(cb == 0)
	j = cc
	P = cd
	goto f
af:
	t = b + 200
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto aj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn11406(m, s+4)
	a = m.M
	goto p
aj:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aG)
	goto ai
z:
	if aH&1 != 0 {
		goto a
	}
	if P == 0 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if aM == 0 {
		goto al
	}
	m.T0[aM].(func(*base.Module, int32))(m, P)
	a = m.M
al:
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ce == 0 {
		goto a
	}
	Fn12726(m, P)
	a = m.M
	goto a
ak:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(cf < cg) {
		Fn8601(m, j)
		a = m.M
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, b, a3, W, i, a4, X, a5, a6, g, Y, Z, a7, aa, a8, ab int32
	var a9, ac, ba, ad, bb, bc, O, bd, v, w, be, bf, ae, j, af, ag int32
	var ah, ai, aj, P, ak, bg, al, bh, c, bi, bj, bk, am, bl, bm, k int32
	var an, ao, bn, bo, bp, bq, ap, Q, br, x, y, bs, bt, t, bu, aq int32
	var z, ar, as, R, S, h, T, bv, bw, bx, at, au, by, A, bz, bA int32
	var av, B, bB, bC, bD, bE, l, aw, ax, bF, bG, bH, bI, C, ay, bJ int32
	var az, d, bK, n, D, aA, aB, aC, aD, aE, bL, U, bM, bN, aF, E int32
	var bO, bP, bQ, bR, o, aG, aH, bS, bT, bU, bV, F, aI, bW, aJ, e int32
	var bX, bY, bZ, b0, u, b1, b2, aK, G, b3, b4, b5, b6, p, aL, aM int32
	var b7, b8, b9, ca, H, aN, cb, aO, f, cc, aP, aQ, q, I, aR, r int32
	var J, aS, aT, aU, K, aV, aW, aX, aY, aZ, a0, L, N int32
	var cd, ce, cf, cg, ch, ci, cj, ck, s, V, a1, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	_, _ = bi, bu
	a2 = m.G0
	b = a2 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19582851
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19582823
	a3 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 191
	if a3 != 2 {
		goto q
	}
	O = 20539408
r:
	if l2 != 1 {
		goto s
	}
	bd = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	if w == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103]))) = bf + -1
	Fn2197(m, w)
	a = m.M
	j = w
u:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	P = j + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = P
	ak = j + -4
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bg&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = af
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = af
	al = ag + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	c = j
v:
	if c == 0 {
		goto w
	}
	bi = 0
	cj = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cj
	bj = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if bj == 2 {
		ap = 20507972
		goto x
	}
	bk = 20507968
	am = b + 64
	bl = 0
	bm = m.G0
	k = bm - 32
	m.G0 = k
	an = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bl
	ao = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bn
	ck = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ck
	bo = *(*int32)(unsafe.Add(a, _consts[105]))
	if bo != 2 {
		goto y
	}
	Fn4273(m, ao)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = an
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bq == bp {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = k + 32
	ap = 20507972
x:
	Q = *(*int32)(unsafe.Add(a, uint32(ap)))
	s = base.I64_extend_i32_u(l3)
	if 1024 < uint64(s) {
		goto z
	}
	h = base.I32_wrap_i64(s)<<4 + 20252432
b:
	if h == 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if bv&32 != 0 {
		goto B
	}
	if T == 20193232 {
		goto C
	}
	bw = Fn2627(m, T, 20193232)
	a = m.M
	if bw == 0 {
		goto D
	}
C:
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bx, 16792923)
	a = m.M
	A = -1
i:
	if -1 < A {
		goto j
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	av = bA + 88
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bz
	if B == 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[93]))
	if bC == 2 {
		goto F
	}
	bD = 0
	bE = m.G0
	l = bE - 16
	m.G0 = l
	aw = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bD
	ax = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 191
	bF = *(*int32)(unsafe.Add(a, _consts[93]))
	if bF != 2 {
		goto G
	}
	Fn4273(m, ax)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aw
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bH == bG {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = l + 16
F:
	bI = *(*int32)(unsafe.Add(a, _consts[96]))
	if bB == bI {
		goto H
	}
	C = b + 72
	ay = 0
	bJ = m.G0
	az = 48
	d = bJ - az
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ay)
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bK)
	Fn11411(m, d+36, d+47)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = co
	m.G0 = d + az
	cp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
j:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if 0 <= A {
		goto I
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
a:
	m.G0 = b + 192
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	goto a
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	if a0 != 0 {
		goto m
	}
	Fn2144(m, l1)
	a = m.M
m:
	if U != 0 {
		N = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	L = b + 112
	cN = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	goto a
f:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	if aU != 0 {
		goto n
	}
	Fn2144(m, l1)
	a = m.M
n:
	if u != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = b + 152
	cJ = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
K:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	r = b + 152
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	q = b + 112
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8570(m, B)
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
w:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
q:
	W = 64
	i = b + W
	a4 = 20539404
	X = b + 20
	a5 = 0
	a6 = m.G0
	g = a6 - W
	m.G0 = g
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = a5
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	cd = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cd
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a7
	aa = 20539408
	a8 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a8 != 2 {
		goto R
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	Fn4273(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = Y
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a9 == ab {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = g + 64
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb != 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	O = bc
	goto r
R:
	Fn9145(m, g+24, a4, g)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if ce == 1 {
		cf = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = ci
		*(*int32)(unsafe.Add(a, uint32(i))) = 1
		goto g
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	ba = *(*int32)(unsafe.Add(a, _consts[101]))
	if ba != 0 {
		goto S
	}
	ad = ac
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
	goto g
S:
	ad = aa
	goto T
I:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn851(m, b0, bY, b+68, -2147483647, c)
	a = m.M
	if u != 0 {
		goto f
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = b2 + 88
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b1
	if G == 0 {
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b4 == 2 {
		goto U
	}
	b5 = 0
	b6 = m.G0
	p = b6 - 16
	m.G0 = p
	aL = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = b5
	aM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 191
	b7 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b7 != 2 {
		goto V
	}
	Fn4273(m, aM)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aL
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if b9 == b8 {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = p + 16
U:
	ca = *(*int32)(unsafe.Add(a, _consts[96]))
	if b3 == ca {
		goto K
	}
	H = b + 152
	aN = 0
	cb = m.G0
	aO = 48
	f = cb - aO
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aN)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cc)
	Fn11411(m, f+36, f+47)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cE
	m.G0 = f + aO
	goto f
s:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	U = Fn862(m, bL, l1)
	a = m.M
	if U != 0 {
		goto e
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bN + 88
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM
	if E == 0 {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bP = *(*int32)(unsafe.Add(a, _consts[93]))
	if bP == 2 {
		goto W
	}
	bQ = 0
	bR = m.G0
	o = bR - 16
	m.G0 = o
	aG = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bQ
	aH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 191
	bS = *(*int32)(unsafe.Add(a, _consts[93]))
	if bS != 2 {
		goto X
	}
	Fn4273(m, aH)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aG
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bU == bT {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = o + 16
W:
	bV = *(*int32)(unsafe.Add(a, _consts[96]))
	if bO == bV {
		goto L
	}
	F = b + 112
	aI = 0
	bW = m.G0
	aJ = 48
	e = bW - aJ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aI)
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bX)
	Fn11411(m, e+36, e+47)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = cA
	m.G0 = e + aJ
	goto e
t:
	ae = Fn4220(m, 20190240)
	a = m.M
	if ae != 0 {
		j = ae
		goto u
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto v
y:
	Fn8670(m, bk, k+8)
	a = m.M
	goto h
z:
	if 1073741823 < uint64(s) {
		goto Y
	}
	br = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	if y == br {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))) = bt + -1
	Fn2197(m, y)
	a = m.M
	z = y
aa:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = base.I32_wrap_i64(s)
	ar = 8
	*(*int32)(unsafe.Add(a, uint32(z+ar))) = ar
	h = z
	goto b
Y:
	if uint64(s) < 1152921504606846976 {
		goto ab
	}
	as = 3
ac:
	R = Fn1646(m, as)
	a = m.M
	if R != 0 {
		goto ad
	}
	h = 0
	goto b
Z:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		bu = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	aq = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aq + 1
ae:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 1
	z = t
	goto aa
ad:
	V = s
	S = R + 12
af:
	*(*int32)(unsafe.Add(a, uint32(S))) = base.I32_wrap_i64(V) & 1073741823
	a1 = int64(uint64(V) >> 30)
	if a1 != 0 {
		V = a1
		S = S + 4
		goto af
	}
	h = R
	goto b
ab:
	as = 2
	goto ac
B:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ag:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
ah:
	by = Fn1792(m, c, Q, h)
	a = m.M
	A = by
	goto i
D:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto i
E:
	n = b + 32
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11406(m, l+4)
	a = m.M
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aA)
	goto j
X:
	Fn11406(m, o+4)
	a = m.M
	goto p
V:
	Fn11406(m, p+4)
	a = m.M
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aR)
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aS)
	goto f
J:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		N = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		N = u
		goto c
	}
	Fn2144(m, c)
	a = m.M
	N = u
	goto c
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, aX, b, aY, aZ, W, a0, a1, j, X, Y, a2, a3, a4, a5, Z int32
	var a6, a7, h, a8, a9, aa, y, ba, bb, bc, bd, l, ab, ac, be, bf int32
	var bg, bh, z, ad, bi, ae, c, bj, bk, A, B, bl, bm, x, bn, af int32
	var C, ag, ah, S, T, g, f, bo, bp, ai, D, bq, br, bs, bt, n int32
	var aj, ak, bu, bv, bw, bx, E, al, by, am, d, bz, o, F, an, p int32
	var G, ao, bA, H, ap, aq, ar, q, bB, r, as, I, bC, bD, bE, J int32
	var at, au, av, bF, bG, bH, bI, bJ, bK, aw, bL, bM, k, ax, ay, bN int32
	var bO, bP, bQ, az, bR, i, bS, bT, aA, K, bU, bV, bW, bX, s, aB int32
	var aC, bY, bZ, b0, b1, L, aD, b2, aE, e, b3, t, N, aF, b4, O int32
	var u, b5, v, aG, P, b6, b7, b8, Q, aH, aI, b9, ca, aJ, aK, aL int32
	var aM, aN, aO, U, aP, aQ, R, cb, aR, aS, cc, aT, aU int32
	var cd, ce, cf, cg, ch, ci, w, V, aV, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY int64
	_, _, _ = aW, bn, bI
	aW = 0
	aX = m.G0
	b = aX - 288
	m.G0 = b
	cd = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cd
	aY = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 287
	if aY == 2 {
		Z = 20507412
		goto o
	}
	aZ = 20507408
	W = b + 200
	a0 = 0
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = a0
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a2
	ce = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ce
	a3 = *(*int32)(unsafe.Add(a, _consts[108]))
	if a3 != 2 {
		goto p
	}
	Fn4273(m, Y)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = X
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a5 == a4 {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 32
	Z = 20507412
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = Fn2167(m, a6, a7)
	a = m.M
	if h != 0 {
		goto q
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = a9 + 88
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8
	if y == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb = *(*int32)(unsafe.Add(a, _consts[93]))
	if bb == 2 {
		goto s
	}
	bc = 0
	bd = m.G0
	l = bd - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bc
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 287
	be = *(*int32)(unsafe.Add(a, _consts[93]))
	if be != 2 {
		goto t
	}
	Fn4273(m, ac)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ab
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bg == bf {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = l + 16
s:
	bh = *(*int32)(unsafe.Add(a, _consts[96]))
	if ba == bh {
		goto u
	}
	z = b + 136
	ad = 0
	bi = m.G0
	ae = 48
	c = bi - ae
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ad)
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bj)
	Fn11411(m, c+36, c+47)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = ci
	m.G0 = c + ae
v:
	bA = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	H = b + 136
	cv = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	Fn8816(m, b+200)
	a = m.M
a:
	m.G0 = b + 288
	return
p:
	Fn8670(m, aZ, j+8)
	a = m.M
	goto f
h:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	if f == 0 {
		goto w
	}
	ar = 48
	q = b + ar
	bB = m.G0
	r = bB - ar
	m.G0 = r
	as = Fn2163(m, f)
	a = m.M
	if -1 < as {
		goto x
	}
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bD = *(*int32)(unsafe.Add(a, _consts[93]))
	if bD == 2 {
		goto z
	}
	Fn8564(m, r+47)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, _consts[96]))
	if bC == bE {
		goto A
	}
	Fn8565(m, r+8, I)
	a = m.M
B:
	J = r + 8
	cz = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cC
	au = 1
C:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(au)
	m.G0 = r + 48
	av = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bF != av {
		goto D
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bG)
b:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO == 0 {
		goto k
	}
	goto a
E:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = b + 136
	G = Fn12722(m, 8)
	a = m.M
	if G != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = base.I64_extend_i32_u(l2)
	if 1024 < uint64(w) {
		goto H
	}
	g = base.I32_wrap_i64(w)<<4 + 20252432
c:
	if g == 0 {
		goto F
	}
	f = Fn862(m, h, g)
	a = m.M
	if f == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	goto h
t:
	Fn11406(m, l+4)
	a = m.M
	goto g
H:
	if 1073741823 < uint64(w) {
		goto J
	}
	bk = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if B == bk {
		goto K
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18]))) = bm + -1
	Fn2197(m, B)
	a = m.M
	C = B
L:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = base.I32_wrap_i64(w)
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(C+ag))) = ag
	g = C
	goto c
J:
	if uint64(w) < 1152921504606846976 {
		goto M
	}
	ah = 3
N:
	S = Fn1646(m, ah)
	a = m.M
	if S != 0 {
		goto O
	}
	g = 0
	goto c
K:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		bn = Fn4137(m)
		a = m.M
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = af + 1
P:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	C = x
	goto L
O:
	V = w
	T = S + 12
Q:
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_wrap_i64(V) & 1073741823
	aV = int64(uint64(V) >> 30)
	if aV != 0 {
		V = aV
		T = T + 4
		goto Q
	}
	g = S
	goto c
M:
	ah = 2
	goto N
I:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bp + 88
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo
	if D == 0 {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	br = *(*int32)(unsafe.Add(a, _consts[93]))
	if br == 2 {
		goto S
	}
	bs = 0
	bt = m.G0
	n = bt - 16
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bs
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 287
	bu = *(*int32)(unsafe.Add(a, _consts[93]))
	if bu != 2 {
		goto T
	}
	Fn4273(m, ak)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aj
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bw == bv {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = n + 16
S:
	bx = *(*int32)(unsafe.Add(a, _consts[96]))
	if bq == bx {
		goto E
	}
	E = b + 208
	al = 0
	by = m.G0
	am = 48
	d = by - am
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(al)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bz)
	Fn11411(m, d+36, d+47)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = cm
	m.G0 = d + am
	cn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
U:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto h
R:
	o = b + 168
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11406(m, n+4)
	a = m.M
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(an)
	goto U
G:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(G))) = 19765396
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ao)
	goto v
k:
	Fn2144(m, h)
	a = m.M
	goto a
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto a
	}
	goto k
W:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8816(m, b+8)
	a = m.M
	cc = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cc)
	goto d
A:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(base.B2i32(as != at))
	au = at
	goto C
y:
	Fn8566(m, r+8)
	a = m.M
	goto B
e:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
X:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		R = U
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		R = U
		goto e
	}
	Fn2144(m, i)
	a = m.M
	R = U
	goto e
D:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if bH != 0 {
		R = av
		goto e
	}
	bI = 0
	cH = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cH
	bJ = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 287
	if bJ == 2 {
		az = 20507428
		goto Y
	}
	bK = 20507424
	aw = b + 200
	bL = 0
	bM = m.G0
	k = bM - 32
	m.G0 = k
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bL
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ax
	bN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cI
	bO = *(*int32)(unsafe.Add(a, _consts[110]))
	if bO != 2 {
		goto Z
	}
	Fn4273(m, ay)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ax
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bQ == bP {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = k + 32
	az = 20507428
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	i = Fn862(m, h, bR)
	a = m.M
	if i != 0 {
		goto aa
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bT + 88
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS
	if K == 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bV = *(*int32)(unsafe.Add(a, _consts[93]))
	if bV == 2 {
		goto ac
	}
	bW = 0
	bX = m.G0
	s = bX - 16
	m.G0 = s
	aB = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bW
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 287
	bY = *(*int32)(unsafe.Add(a, _consts[93]))
	if bY != 2 {
		goto ad
	}
	Fn4273(m, aC)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aB
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if b0 == bZ {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = s + 16
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[96]))
	if bU == b1 {
		goto W
	}
	L = b + 248
	aD = 0
	b2 = m.G0
	aE = 48
	e = b2 - aE
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aD)
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b3)
	Fn11411(m, e+36, e+47)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = cM
	m.G0 = e + aE
ae:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b4)
	O = b + 248
	cN = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	goto b
Z:
	Fn8670(m, bK, k+8)
	a = m.M
	goto m
aa:
	u = b + 88
	b5 = m.G0
	v = b5 - 48
	m.G0 = v
	aG = Fn2163(m, i)
	a = m.M
	if -1 < aG {
		goto af
	}
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		goto ag
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b7 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b7 == 2 {
		goto ah
	}
	Fn8564(m, v+47)
	a = m.M
ah:
	b8 = *(*int32)(unsafe.Add(a, _consts[96]))
	if b6 == b8 {
		goto ai
	}
	Fn8565(m, v+8, P)
	a = m.M
aj:
	Q = v + 8
	cR = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cU
	aI = 1
ak:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aI)
	m.G0 = v + 48
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if b9 != 1 {
		goto X
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ca)
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
ab:
	t = b + 248
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto al
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11406(m, s+4)
	a = m.M
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aF)
	goto ae
ai:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(base.B2i32(aG != aH))
	aI = aH
	goto ak
ag:
	Fn8566(m, v+8)
	a = m.M
	goto aj
}
func Fn8852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a0, a1, b, a2, a3, ae, a4, a5, o, af, ag, a6, a7, a8, a9, ah int32
	var X, ba, p, bb, bc, ai, B, bd, be, bf, bg, s, aj, ak, bh, bi int32
	var bj, bk, C, al, bl, am, f, bm, t, D, an, bn, E, i, bo, c int32
	var F, G, bp, bq, br, y, Y, bs, bt, H, bu, ao, ap, Z, bv, bw int32
	var bx, by, bz, bA, aq, bB, bC, q, ar, as, bD, bE, bF, bG, at, bH int32
	var l, bI, bJ, au, I, bK, bL, bM, bN, u, av, aw, bO, bP, bQ, bR int32
	var J, ax, bS, ay, g, bT, v, K, az, bU, L, j, bV, d, N, O int32
	var bW, bX, bY, z, aa, bZ, b0, P, b1, aA, aB, ab, b2, b3, b4, b5 int32
	var b6, b7, aC, b8, b9, r, aD, aE, ca, cb, cc, cd, aF, ce, n, cf int32
	var cg, aG, Q, ch, ci, cj, ck, w, aH, aI, cl, cm, cn, co, R, aJ int32
	var cp, aK, h, cq, x, S, aL, cr, T, k, cs, e, U, V, ct, cu int32
	var cv, A, ac, cw, cx, W, cy, aM, aN, ad, cz, cA, aO, aP, aQ, aR int32
	var aS, aT, cB, cC, aU, aV, aW, aX, aY, aZ int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	_, _, _ = a0, by, b5
	a0 = 0
	a1 = m.G0
	b = a1 - 272
	m.G0 = b
	cD = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	a2 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if a2 == 2 {
		ah = 20507780
		goto s
	}
	a3 = 20507776
	ae = b + 212
	a4 = 0
	a5 = m.G0
	o = a5 - 32
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = a4
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a6
	cE = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cE
	a7 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a7 != 2 {
		goto t
	}
	Fn4273(m, ag)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = af
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a9 == a8 {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = o + 32
	ah = 20507780
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = Fn2167(m, X, ba)
	a = m.M
	if p != 0 {
		goto u
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bc + 88
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb
	if B == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, _consts[93]))
	if be == 2 {
		goto w
	}
	bf = 0
	bg = m.G0
	s = bg - 16
	m.G0 = s
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bf
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 271
	bh = *(*int32)(unsafe.Add(a, _consts[93]))
	if bh != 2 {
		goto x
	}
	Fn4273(m, ak)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aj
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bj == bi {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = s + 16
w:
	bk = *(*int32)(unsafe.Add(a, _consts[96]))
	if bd == bk {
		goto y
	}
	C = b + 136
	al = 0
	bl = m.G0
	am = 48
	f = bl - am
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(al)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bm)
	Fn11411(m, f+36, f+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cI
	m.G0 = f + am
z:
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bn)
	E = b + 136
	cJ = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
a:
	m.G0 = b + 272
	return
t:
	Fn8670(m, a3, o+8)
	a = m.M
	goto d
A:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = b + 8
	bo = m.G0
	c = bo - 96
	m.G0 = c
	F = Fn1654(m, p)
	a = m.M
	if F != -1 {
		goto C
	}
	G = Fn4125(m)
	a = m.M
	if G != 0 {
		goto D
	}
	Y = 19642038
f:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 64
	bs = Fn8815(m, c+76, Y, 38)
	a = m.M
	if bs != 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt
	cR = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cR
	H = Fn12722(m, 12)
	a = m.M
	if H == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bu
	cS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cS
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(ao)
	Z = ap
g:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Z)
	m.G0 = c + 96
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bv != 1 {
		goto G
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bw)
b:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT == 0 {
		goto h
	}
	goto a
v:
	t = b + 136
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, s+4)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(an)
	goto z
F:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8600(m, 20089860, 55, c+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(F)
	Z = 0
	goto g
J:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if 0 <= F {
		goto K
	}
	Y = 19642038
	goto f
D:
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	if bq == 2 {
		goto L
	}
	Fn8564(m, c+95)
	a = m.M
L:
	br = *(*int32)(unsafe.Add(a, _consts[96]))
	if bp == br {
		goto J
	}
	y = c + 32
	Fn8565(m, y, G)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cQ
	Z = 1
	goto g
K:
	if uint32(F) <= 65535 {
		goto I
	}
	Y = 19642000
	goto f
h:
	Fn2144(m, p)
	a = m.M
	goto a
M:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b4)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bx)
	cC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cC)
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto a
	}
	goto h
G:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	by = 0
	cX = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cX
	bz = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if bz == 2 {
		at = 20507812
		goto N
	}
	bA = 20507808
	aq = b + 212
	bB = 0
	bC = m.G0
	q = bC - 32
	m.G0 = q
	ar = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bB
	as = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ar
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bD
	cY = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cY
	bE = *(*int32)(unsafe.Add(a, _consts[114]))
	if bE != 2 {
		goto O
	}
	Fn4273(m, as)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ar
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bG == bF {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = q + 32
	at = 20507812
N:
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	l = Fn2167(m, X, bH)
	a = m.M
	if l != 0 {
		goto P
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bJ + 88
	I = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bI
	if I == 0 {
		goto Q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bL = *(*int32)(unsafe.Add(a, _consts[93]))
	if bL == 2 {
		goto R
	}
	bM = 0
	bN = m.G0
	u = bN - 16
	m.G0 = u
	av = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bM
	aw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 271
	bO = *(*int32)(unsafe.Add(a, _consts[93]))
	if bO != 2 {
		goto S
	}
	Fn4273(m, aw)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = av
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bQ == bP {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = u + 16
R:
	bR = *(*int32)(unsafe.Add(a, _consts[96]))
	if bK == bR {
		goto B
	}
	J = b + 176
	ax = 0
	bS = m.G0
	ay = 48
	g = bS - ay
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ax)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bT)
	Fn11411(m, g+36, g+47)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = c2
	m.G0 = g + ay
T:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bU)
	L = b + 176
	c3 = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	goto b
O:
	Fn8670(m, bA, q+8)
	a = m.M
	goto k
P:
	j = b + 48
	bV = m.G0
	d = bV - 96
	m.G0 = d
	N = Fn1654(m, l)
	a = m.M
	if N != -1 {
		goto U
	}
	O = Fn4125(m)
	a = m.M
	if O != 0 {
		goto V
	}
	aa = 19642038
m:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 64
	bZ = Fn8815(m, d+76, aa, 38)
	a = m.M
	if bZ != 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b0
	db = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = db
	P = Fn12722(m, 12)
	a = m.M
	if P == 0 {
		goto X
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b1
	dc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = dc
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = P
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aA)
	ab = aB
n:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	m.G0 = d + 96
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if b2 != 1 {
		goto Y
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b3)
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
Q:
	v = b + 176
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto Z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11406(m, u+4)
	a = m.M
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(K))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(az)
	goto T
X:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8600(m, 20089860, 55, d+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(N)
	ab = 0
	goto n
ab:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if 0 <= N {
		goto ac
	}
	aa = 19642038
	goto m
V:
	bW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bX = *(*int32)(unsafe.Add(a, _consts[93]))
	if bX == 2 {
		goto ad
	}
	Fn8564(m, d+95)
	a = m.M
ad:
	bY = *(*int32)(unsafe.Add(a, _consts[96]))
	if bW == bY {
		goto ab
	}
	z = d + 32
	Fn8565(m, z, O)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = da
	ab = 1
	goto n
ac:
	if uint32(N) <= 255 {
		goto aa
	}
	aa = 19642000
	goto m
Y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	b5 = 0
	dh = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dh
	b6 = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if b6 == 2 {
		aF = 20507796
		goto ae
	}
	b7 = 20507792
	aC = b + 212
	b8 = 0
	b9 = m.G0
	r = b9 - 32
	m.G0 = r
	aD = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = b8
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aD
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ca
	di = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = di
	cb = *(*int32)(unsafe.Add(a, _consts[116]))
	if cb != 2 {
		goto af
	}
	Fn4273(m, aE)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aD
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if cd == cc {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = r + 32
	aF = 20507796
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	n = Fn2167(m, X, ce)
	a = m.M
	if n != 0 {
		goto ag
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cg + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cf
	if Q == 0 {
		goto ah
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ci = *(*int32)(unsafe.Add(a, _consts[93]))
	if ci == 2 {
		goto ai
	}
	cj = 0
	ck = m.G0
	w = ck - 16
	m.G0 = w
	aH = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cj
	aI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 271
	cl = *(*int32)(unsafe.Add(a, _consts[93]))
	if cl != 2 {
		goto aj
	}
	Fn4273(m, aI)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = aH
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if cn == cm {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = w + 16
ai:
	co = *(*int32)(unsafe.Add(a, _consts[96]))
	if ch == co {
		goto A
	}
	R = b + 232
	aJ = 0
	cp = m.G0
	aK = 48
	h = cp - aK
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aJ)
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cq)
	Fn11411(m, h+36, h+47)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = dm
	m.G0 = h + aK
ak:
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cr)
	T = b + 232
	dn = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	goto c
af:
	Fn8670(m, b7, r+8)
	a = m.M
	goto o
ag:
	k = b + 88
	cs = m.G0
	e = cs - 96
	m.G0 = e
	U = Fn1654(m, n)
	a = m.M
	if U != -1 {
		goto al
	}
	V = Fn4125(m)
	a = m.M
	if V != 0 {
		goto am
	}
	ac = 19642038
q:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = e + 64
	cw = Fn8815(m, e+76, ac, 38)
	a = m.M
	if cw != 0 {
		goto an
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx
	dv = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dv
	W = Fn12722(m, 12)
	a = m.M
	if W == 0 {
		goto ao
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cy
	dw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = dw
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = W
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aM)
	ad = aN
r:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ad)
	m.G0 = e + 96
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cz != 1 {
		goto M
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cA)
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
ah:
	x = b + 232
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto ap
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11406(m, w+4)
	a = m.M
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aL)
	goto ak
ao:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8600(m, 20089860, 55, e+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(U)
	ad = 0
	goto r
ar:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if 0 <= U {
		goto as
	}
	ac = 19642038
	goto q
am:
	ct = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cu = *(*int32)(unsafe.Add(a, _consts[93]))
	if cu == 2 {
		goto at
	}
	Fn8564(m, e+95)
	a = m.M
at:
	cv = *(*int32)(unsafe.Add(a, _consts[96]))
	if ct == cv {
		goto ar
	}
	A = e + 32
	Fn8565(m, A, V)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = du
	ad = 1
	goto r
as:
	if uint32(U) <= 255 {
		goto aq
	}
	ac = 19642000
	goto q
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bx, b, by, bz, c, bA, aw, bB, bC, bD, ax, ay, bE, bF, T, bG int32
	var U, az, u, aA, aB, bH, bI, bJ, bK, bL, bM, bN, bO, bP, g, bQ int32
	var bR, bS, aC, h, bT, bU, aD, V, E, W, X, aE, aF, aG, Y, aH int32
	var bV, aI, Z, aa, bW, bX, aJ, i, bY, bZ, aK, F, v, b0, b1, b2 int32
	var aL, j, b3, b4, aM, ab, G, ac, ad, aN, aO, aP, ae, aQ, b5, aR int32
	var af, ag, b6, b7, aS, k, b8, b9, aT, H, w, ca, ah, I, ai, aj int32
	var aU, aV, aW, ak, aX, cb, aY, al, am, l, aZ, an, cc, x, J, K int32
	var cd, a0, a1, a2, L, y, ce, e, cf, cg, ch, ci, a3, cj, a4, ck int32
	var cl, cm, cn, d, a5, co, cp, a6, a7, ao, a8, N, cq, cr, a9, ba int32
	var bb, cs, bc, z, ct, cu, bd, be, cv, cw, A, cx, cy, bf, bg, ap int32
	var cz, O, cA, f, aq, bh, cB, bi, ar, cC, cD, cE, cF, cG, B, cH int32
	var cI, bj, n, bk, as, cJ, C, P, Q, cK, bl, bm, bn, o, bo, at int32
	var cL, D, R, S, cM, bp, bq, br, cN, p, cO, q, cP, r, cQ, s int32
	var cR, t, au, bs, cS, cT, cU, bt, bu int32
	var av, bv, bw, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	bx = m.G0
	b = bx - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if by == 3 {
		goto y
	}
	bz = m.G0
	c = bz - 16
	m.G0 = c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aw)
	if bA != aw {
		goto l
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bB
	bD = Fn4272(m)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ax)
	if ax == ay {
		goto z
	}
	Fn4273(m, bD)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bC
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bF == bE {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	if 2 < uint32(T) {
		goto B
	}
	bG = Fn11390(m, T)
	a = m.M
	u = bG
C:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + -1
	bv = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aA != 1 {
		goto D
	}
	Fn11391(m, u)
	a = m.M
D:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bv
	if av == bv {
		goto E
	}
A:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aB)
	bH = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aB
	bI = Fn4272(m)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bJ == 3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Fn11404(m, l1+28, c+8)
	a = m.M
F:
	Fn4273(m, bI)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bH
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bL == bK {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bM != 1 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bN != 0 {
		goto m
	}
	m.G0 = c + 16
	g = l1 + 24
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if bR == 3 {
		aD = 20514912
		goto I
	}
	bS = m.G0
	aC = 16
	h = bS - aC
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+40, 20514872, 4618, 19579947, 36, h+4)
	a = m.M
	m.G0 = h + aC
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bT != 0 {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = bU
I:
	V = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	if V == E {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto K
	}
	X = V
L:
	if X != E {
		goto M
	}
	aa = 1
o:
	if aa != 0 {
		goto n
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if bW == 3 {
		aK = 20514912
		goto N
	}
	bX = m.G0
	aJ = 16
	i = bX - aJ
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	Fn8573(m, b+40, 20514872, 4618, 19579947, 36, i+4)
	a = m.M
	m.G0 = i + aJ
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bY != 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = bZ
N:
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	v = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = v + 1
	if v == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if b1 == 3 {
		aM = 20514464
		goto P
	}
	b2 = m.G0
	aL = 16
	j = b2 - aL
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 19605204
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	Fn8573(m, b+40, 20514424, 4617, 19579921, 26, j+4)
	a = m.M
	m.G0 = j + aL
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 != 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = b4
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ab == G {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ac != 0 {
		goto R
	}
	ad = ab
S:
	if ad != G {
		goto T
	}
	ag = 1
q:
	if ag != 0 {
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if b6 == 3 {
		aT = 20514464
		goto U
	}
	b7 = m.G0
	aS = 16
	k = b7 - aS
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 19605204
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn8573(m, b+40, 20514424, 4617, 19579921, 26, k+4)
	a = m.M
	m.G0 = k + aS
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 != 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aT = b9
U:
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= w {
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
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	I = *(*int32)(unsafe.Add(a, _consts[29]))
	if ah == I {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ai != 0 {
		goto W
	}
	aj = ah
X:
	if aj != I {
		goto Y
	}
	am = 1
s:
	if am != 0 {
		goto r
	}
	bw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4658))<<(uint(bw)%64) | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<(uint(bw)%64) | base.I64_extend_i32_u(b)
	l = b + 8
	aZ = 16780284
	an = b + 40
	cc = m.G0
	x = cc - 16
	m.G0 = x
	if an&1 == 0 {
		goto Z
	}
	J = Fn12722(m, 8)
	a = m.M
	if J == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = int32(uint32(an) >> 1)
	a0 = 19578120
	a1 = J
ab:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a2)
	m.G0 = x + 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	L = b + 8
	y = b + 40
	ce = m.G0
	e = ce - 32
	m.G0 = e
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+28)))
	if cf == 3 {
		goto ac
	}
	cg = Fn8991(m, L)
	a = m.M
	a3 = cg
ad:
	c0 = *(*int64)(unsafe.Add(a, uint32(y)))
	if c0 != 1 {
		a4 = 0
		goto ae
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = c4
	cj = Fn10264(m, e)
	a = m.M
	a4 = cj
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn1102(m, ck, a4)
	a = m.M
	m.G0 = e + 32
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
f:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cR == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if au == 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if bs == 0 {
		goto ag
	}
	m.T0[bs].(func(*base.Module, int32))(m, au)
	a = m.M
ag:
	cS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cS == 0 {
		goto a
	}
	Fn12726(m, au)
	a = m.M
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	df = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	goto a
V:
	cQ = m.G0
	s = cQ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(s))) = 19579921
	Fn11408(m, b+48)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(s)
	Fn8594(m, 16963262, s+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cP = m.G0
	r = cP - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(r))) = 19579921
	Fn11408(m, b+48)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16963262, r+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cO = m.G0
	q = cO - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(q))) = 19579947
	Fn11408(m, b+48)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16963262, q+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cN = m.G0
	p = cN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(p))) = 19579947
	Fn11408(m, b+48)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn8594(m, 16963262, p+8, 19765732)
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
y:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bO != 1 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bP != 0 {
		goto t
	}
	g = l1 + 24
	goto H
m:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11405(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10203(m, c+8, 17063712, 20103702, 20103736)
	a = m.M
	goto u
B:
	U = T + -8
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
	if az <= -1 {
		goto u
	}
	u = U
	goto C
r:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	o = l0 + 8
	bo = 16863342
	at = b + 40
	cL = m.G0
	D = cL - 16
	m.G0 = D
	if at&1 == 0 {
		goto ai
	}
	R = Fn12722(m, 8)
	a = m.M
	if R == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = int32(uint32(at) >> 1)
	bp = 19578120
	bq = R
ak:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(br)
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto f
p:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI + 36
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4659))<<32 | base.I64_extend_i32_u(b+bj)
	n = l0 + bj
	bk = 16780778
	as = b + 40
	cJ = m.G0
	C = cJ - 16
	m.G0 = C
	if as&1 == 0 {
		goto al
	}
	P = Fn12722(m, 8)
	a = m.M
	if P == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = int32(uint32(as) >> 1)
	bl = 19578120
	bm = P
an:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bn)
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto f
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if cl != 0 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn8902(m, b+40, cm+36)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if cn != 0 {
		goto ao
	}
	d = b + 40
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5 == 2 {
		goto g
	}
	if a5 != 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if co == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = cp
aq:
	Fn12725(m, bc)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if z == 0 {
		goto b
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[94]))
	if ct < cu {
		goto ar
	}
	Fn8601(m, z)
	a = m.M
b:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cv < 1 {
		goto as
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, cw)
	a = m.M
as:
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if A == 0 {
		goto c
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[94]))
	if cx < cy {
		goto at
	}
	Fn8601(m, A)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
h:
	aa = Z
	goto o
K:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aG < 1 {
		Z = aF
		goto h
	}
	Y = W + 16
	aH = aG
au:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bV == E {
		goto av
	}
	aI = aH + -1
	if aI == 0 {
		Z = aF
		goto h
	}
	Y = Y + 4
	aH = aI
	goto au
aw:
	Z = base.B2i32(E == 20217688)
	goto h
M:
	aE = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if aE != 0 {
		X = aE
		goto L
	}
	goto aw
av:
	aa = 1
	goto o
i:
	ag = af
	goto q
R:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if aP < 1 {
		af = aO
		goto i
	}
	ae = ac + 16
	aQ = aP
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b5 == G {
		goto ay
	}
	aR = aQ + -1
	if aR == 0 {
		af = aO
		goto i
	}
	ae = ae + 4
	aQ = aR
	goto ax
az:
	af = base.B2i32(G == 20217688)
	goto i
T:
	aN = *(*int32)(unsafe.Add(a, uint32(ad+128)))
	if aN != 0 {
		ad = aN
		goto S
	}
	goto az
ay:
	ag = 1
	goto q
j:
	am = al
	goto s
W:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if aW < 1 {
		al = aV
		goto j
	}
	ak = ai + 16
	aX = aW
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cb == I {
		goto aB
	}
	aY = aX + -1
	if aY == 0 {
		al = aV
		goto j
	}
	ak = ak + 4
	aX = aY
	goto aA
aC:
	al = base.B2i32(I == 20217688)
	goto j
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(aj+128)))
	if aU != 0 {
		aj = aU
		goto X
	}
	goto aC
aB:
	am = 1
	goto s
aD:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8591(m, x+4, aZ, an)
	a = m.M
	K = Fn12722(m, 12)
	a = m.M
	if K == 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cd
	cV = *(*int64)(unsafe.Add(a, uint32(x)+4))
	*(*int64)(unsafe.Add(a, uint32(K))) = cV
	a0 = 19577732
	a1 = K
	goto ab
w:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ch != 1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ci != 0 {
		goto w
	}
	a3 = b + 32
	goto ad
ao:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	cz = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if ap != cz {
		goto x
	}
	O = l4 + 144
	cA = m.G0
	f = cA - 16
	m.G0 = f
	aq = 4
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bi = bh << 1
	if uint32(aq) < uint32(bi) {
		goto aE
	}
	ar = aq
aF:
	Fn8635(m, f+aq, bh, cB, ar, 4, 36)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cC != 1 {
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, cD, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 == 0 {
		goto aH
	}
	ao = a6
	a8 = a7
aI:
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[94]))
	if cq < cr {
		goto aJ
	}
	Fn8601(m, N)
	a = m.M
k:
	bb = a8 + -1
	if bb != 0 {
		ao = ao + 4
		a8 = bb
		goto aI
	}
aH:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cs == 0 {
		goto g
	}
	bc = a6
	goto aq
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto k
	}
	Fn2144(m, N)
	a = m.M
	goto k
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
	goto b
c:
	goto v
at:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto c
	}
	Fn2144(m, A)
	a = m.M
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = ap + 1
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	B = cG + ap*36
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(B))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dc
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cH
	goto v
aE:
	ar = bi
	goto aF
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cF
	m.G0 = f + 16
	goto x
aK:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8591(m, C+4, bk, as)
	a = m.M
	Q = Fn12722(m, 12)
	a = m.M
	if Q == 0 {
		goto aK
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cK
	dd = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(Q))) = dd
	bl = 19577732
	bm = Q
	goto an
aL:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8591(m, D+4, bo, at)
	a = m.M
	S = Fn12722(m, 12)
	a = m.M
	if S == 0 {
		goto aL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cM
	de = *(*int64)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(S))) = de
	bp = 19577732
	bq = S
	goto ak
af:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(cT < cU) {
		Fn8601(m, t)
		a = m.M
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, aJ, b, aK, aL, w, n, aM, i, x, S, T, aN, U, V, y int32
	var z, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX, aY, o, aZ, a0 int32
	var a1, a2, B, a3, a4, a5, f, W, g, X, a6, C, Y, Z, aa, d int32
	var l, a7, D, a8, a9, ba, E, F, bb, G, p, ab, bc, j, bd, be int32
	var H, ac, q, ad, ae, bf, bg, bh, af, I, J, K, ag, k, bi, L int32
	var bj, N, bk, bl, bm, bn, bo, ah, ai, bp, bq, br, aj, bs, ak, r int32
	var bt, al, am, bu, c, bv, bw, an, bx, by, bz, h, bA, O, ao, bB int32
	var P, bC, bD, bE, bF, bG, bH, bI, s, t, ap, aq, ar, as, at, au int32
	var av, aw, Q, ax, ay, u, v, az, aA, aB, aC, aD, aE, aF, aG, bJ int32
	var e int32
	var bK, bL, bM, bN, bO, R, bP, bQ, bR, bS, bT, bU, bV, aH int64
	_ = a0
	aI = 0
	aJ = m.G0
	b = aJ - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aI)
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL != w {
		A = w
		goto h
	}
	n = 1
	aM = m.G0
	i = aM - 16
	m.G0 = i
	x = n + w
	if uint32(n) <= uint32(x) {
		goto p
	}
	S = 0
	Fn8633(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aU = 123
	*(*uint8)(unsafe.Add(a, uint32(aT+A))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if aV == 3 {
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	switch aW {
	default:
	case 2:
		goto q
	case 3:
		goto i
	}
	aX = 0
	aY = 2
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aY)
	o = Fn12722(m, 112)
	a = m.M
	if o == aX {
		goto r
	}
	aZ = 32
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	a0 = 0
	a1 = 3
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(a1)
	*(*int32)(unsafe.Add(a, _consts[120])) = o
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
d:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = Fn1785(m, a3, b+8|4, b+64, b+24, B)
	a = m.M
	if a4 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5 + -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
t:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	Fn8830(m, b+24, b+20, l2)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 != 1 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	Fn9002(m, l0, b+64)
	a = m.M
b:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	if ay != 0 {
		goto c
	}
	Fn2144(m, Q)
	a = m.M
c:
	m.G0 = b + 112
	return
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = aS
	goto h
p:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = 8
	V = T << 1
	if uint32(x) < uint32(V) {
		goto x
	}
	y = x
y:
	if uint32(y) < uint32(U) {
		goto z
	}
	z = y
A:
	Fn8635(m, i+4, T, aN, z, n, n)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aO != 1 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aP, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = V
	goto y
z:
	z = U
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aR
	m.G0 = i + 16
	goto w
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bJ = m.G0
	e = bJ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 111
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aH)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aH)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
E:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ak
	if v == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	if u == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
v:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bq != 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bs
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = br
	r = b + 24
	bt = *(*int32)(unsafe.Add(a, _consts[120]))
	al = 8
	am = bt + al
	bu = m.G0
	c = bu - 80
	m.G0 = c
	Fn9148(m, c+al, am, b+20, l2)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 1 {
		goto F
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bQ
	Fn9002(m, r, c+48)
	a = m.M
m:
	m.G0 = c + 80
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bH == -1 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	s = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aj
	t = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ak
	if t == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	if Z != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa&1 != 0 {
		goto D
	}
	if aa&65280 == 0 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = d + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a8 != 0 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = a9
g:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi != k {
		N = k
		goto H
	}
	L = 1
	Fn8631(m, d, k, L, L, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bj
H:
	bk = 255
	*(*uint8)(unsafe.Add(a, uint32(b+96))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = 125
	*(*uint8)(unsafe.Add(a, uint32(bl+N))) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bn == 255 {
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	bo = Fn9132(m, b+8, b+24)
	a = m.M
	if bo != 0 {
		goto C
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R&255 != 3 {
		goto I
	}
	ai = base.I32_wrap_i64(int64(uint64(R) >> 32))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.T0[bp].(func(*base.Module, int32))(m, ai)
	a = m.M
I:
	if ah != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
		*(*int32)(unsafe.Add(a, uint32(l0))) = ah
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
G:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != E {
		G = E
		goto J
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bb
J:
	p = G + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = 10
	*(*uint8)(unsafe.Add(a, uint32(ab+G))) = uint8(bc)
	if D == 0 {
		k = p
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		k = p
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	H = be
	ac = D
	q = p
	ad = ab
K:
	if uint32(j) <= uint32(H-q) {
		af = H
		I = q
		J = ad
		goto L
	}
	ae = 1
	Fn8631(m, d, q, j, ae, ae)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = bg
	I = bh
	J = bf
L:
	if j == 0 {
		goto M
	}
	base.MemoryCopy(m, J+I, bd, j)
M:
	K = I + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ag = ac + -1
	if ag != 0 {
		H = af
		ac = ag
		q = K
		ad = J
		goto K
	}
	k = K
	goto g
N:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn9150(m, c+8, b, an, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by != -1 {
		goto O
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bz == 1 {
		goto N
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 < uint32(bA-O) {
		P = O
		goto P
	}
	ao = 1
	Fn8631(m, h, O, 2, ao, ao)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = bB
P:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P + 2
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = 8250
	*(*uint16)(unsafe.Add(a, uint32(bC+P))) = uint16(bD)
	Fn8998(m, c+8, am, b+96, h, l2)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == -1 {
		goto Q
	}
O:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bF
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bU
R:
	if 4294967293 < uint32(bw+-1) {
		goto m
	}
	Fn12725(m, an)
	a = m.M
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(bG)
	goto R
}
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, aI, b, aJ, aK, x, n, aL, h, y, S, T, aM, U, V, z int32
	var A, aN, aO, aP, aQ, aR, B, aS, aT, aU, aV, aW, aX, o, aY, aZ int32
	var a0, a1, p, W, f, a2, C, X, Y, Z, d, l, a3, D, a4, a5 int32
	var a6, E, F, a7, G, q, aa, a8, j, a9, ba, H, ab, r, ac, ad int32
	var bb, bc, bd, ae, I, J, K, af, k, be, L, bf, N, bg, bh, bi int32
	var bj, bk, ag, ah, bl, i, bm, bn, bo, ai, bp, aj, s, bq, ak, al int32
	var br, c, bs, bt, am, bu, bv, bw, g, bx, O, an, by, P, bz, bA int32
	var bB, bC, bD, bE, bF, t, u, ao, ap, aq, ar, as, at, au, av, v int32
	var w, aw, ax, ay, az, aA, aB, aC, aD, bG, e, Q, aE, aF int32
	var bH, bI, bJ, bK, R, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var aG int64
	_ = aZ
	aH = 0
	aI = m.G0
	b = aI - 160
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aH)
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != x {
		B = x
		goto i
	}
	n = 1
	aL = m.G0
	h = aL - 16
	m.G0 = h
	y = n + x
	if uint32(n) <= uint32(y) {
		goto p
	}
	S = 0
	Fn8633(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = 123
	*(*uint8)(unsafe.Add(a, uint32(aS+B))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = B + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if aU == 3 {
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	switch aV {
	default:
	case 2:
		goto q
	case 3:
		goto j
	}
	aW = 0
	aX = 2
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aX)
	o = Fn12722(m, 112)
	a = m.M
	if o == aW {
		goto r
	}
	aY = 32
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	aZ = 0
	a0 = 3
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(a0)
	*(*int32)(unsafe.Add(a, _consts[120])) = o
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	p = b + 36
d:
	Fn8847(m, b+24, b+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == 2 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	bI = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bK
	Fn9002(m, l0, b+72)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, Q)
	a = m.M
b:
	m.G0 = b + 160
	return
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = aR
	goto i
p:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = 8
	V = T << 1
	if uint32(y) < uint32(V) {
		goto v
	}
	z = y
w:
	if uint32(z) < uint32(U) {
		goto x
	}
	A = z
y:
	Fn8635(m, h+4, T, aM, A, n, n)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aN != 1 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aO, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	z = V
	goto w
x:
	A = U
	goto y
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aQ
	m.G0 = h + 16
	goto u
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bG = m.G0
	e = bG - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 159
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aG)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aG)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	Fn8830(m, b+72, b+68, l2)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm != 1 {
		goto C
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	Fn9002(m, l0, b+112)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, C)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&1 != 0 {
		goto B
	}
	if Z&65280 == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = d + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a4 != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = a5
f:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != k {
		N = k
		goto E
	}
	L = 1
	Fn8631(m, d, k, L, L, L)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bf
E:
	bg = 255
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = 125
	*(*uint8)(unsafe.Add(a, uint32(bh+N))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if bj == 255 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	bk = Fn9132(m, b+8, b+72)
	a = m.M
	if bk != 0 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R&255 != 3 {
		goto F
	}
	ah = base.I32_wrap_i64(int64(uint64(R) >> 32))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.T0[bl].(func(*base.Module, int32))(m, ah)
	a = m.M
F:
	if ag != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
		*(*int32)(unsafe.Add(a, uint32(l0))) = ag
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 != E {
		G = E
		goto G
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = a7
G:
	q = G + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = 10
	*(*uint8)(unsafe.Add(a, uint32(aa+G))) = uint8(a8)
	if D == 0 {
		k = q
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		k = q
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ba
	ab = D
	r = q
	ac = aa
H:
	if uint32(j) <= uint32(H-r) {
		ae = H
		I = r
		J = ac
		goto I
	}
	ad = 1
	Fn8631(m, d, r, j, ad, ad)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = bc
	I = bd
	J = bb
I:
	if j == 0 {
		goto J
	}
	base.MemoryCopy(m, J+I, a9, j)
J:
	K = I + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	af = ab + -1
	if af != 0 {
		H = ae
		ab = af
		r = K
		ac = J
		goto H
	}
	k = K
	goto f
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
K:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aj
	if w == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	if v == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn != 1 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bp
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bo
	s = b + 72
	bq = *(*int32)(unsafe.Add(a, _consts[120]))
	ak = 8
	al = bq + ak
	br = m.G0
	c = br - 80
	m.G0 = c
	Fn9148(m, c+ak, al, b+68, l2)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bs != 1 {
		goto L
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bQ
	Fn9002(m, s, c+48)
	a = m.M
o:
	m.G0 = c + 80
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE == -1 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	bV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	t = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai
	u = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aj
	if u == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	if t == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
M:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn9150(m, c+8, b, am, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != -1 {
		goto N
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bw == 1 {
		goto M
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < uint32(bx-O) {
		P = O
		goto O
	}
	an = 1
	Fn8631(m, g, O, 2, an, an)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = by
O:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P + 2
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = 8250
	*(*uint16)(unsafe.Add(a, uint32(bz+P))) = uint16(bA)
	Fn8998(m, c+8, al, b+144, g, l2)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == -1 {
		goto P
	}
N:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bC
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bU
Q:
	if 4294967293 < uint32(bt+-1) {
		goto o
	}
	Fn12725(m, am)
	a = m.M
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(bD)
	goto Q
}
func Fn9493(m *base.Module, l0 int32) int32 {
	a := m.M
	var aY, d, p, u, c, g, S, v, T, i, aZ, q, a0, a1, U, V int32
	var W, j, X, w, Y, k, a2, a3, a4, A, Z, aa, ab, l, e, a5 int32
	var r, B, C, ac, ad, ae, af, ag, D, E, ah, ai, aj, F, ak, G int32
	var H, al, am, a6, x, an, I, ao, ap, aq, ar, as, b, at, J, K int32
	var au, L, av, aw, ax, ay, az, f, N, a7, aA, n, O, s, P, aB int32
	var Q, aC, aD, a8, t, aE, a9, aF, o, aG, aH, y, ba, h, bb int32
	var bc, bd, aI, be, R, bf, aJ, aK, z, bg, bh, aL, bi, aM, aN, bj int64
	var bk, bl, aO, aP, aQ, aR, aS, aT, aU, bm, bn, bo, aV, bp, aW, aX int64
	var bq, br, bs, bt, bu, bv, bw int64
	_ = a0
	aY = m.G0
	d = aY - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = p + 1
	if u == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = c + 1
	S = int32(uint32(g) >> 3)
	if uint32(c) < 8 {
		goto h
	}
	v = S * 7
i:
	if uint32(u) <= uint32(int32(uint32(v)>>1)) {
		goto j
	}
	T = v + 1
	if uint32(T) < uint32(u) {
		goto k
	}
	i = T
l:
	aZ = m.G0
	q = aZ - 16
	m.G0 = q
	if i != 0 {
		goto m
	}
	a0 = 0
	bc = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
n:
	m.G0 = q + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		y = l
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto o
	}
	be = *(*int64)(unsafe.Add(a, uint32(r)))
	B = 0
	C = r
	R = (be ^ -1) & -9187201950435737472
	ac = p
p:
	if R != 0 {
		E = B
		ah = C
		z = R
		goto q
	}
	ad = B
	ae = C
r:
	af = 8
	ag = ad + af
	D = ae + af
	bf = *(*int64)(unsafe.Add(a, uint32(D)))
	aJ = -9187201950435737472
	aK = bf & aJ
	if aK == aJ {
		ad = ag
		ae = D
		goto r
	}
	E = ag
	ah = D
	z = aK ^ -9187201950435737472
q:
	ai = int32(uint32(base.I32_wrap_i64(base.I64_ctz(z)))>>3) + E
	bg = *(*int64)(unsafe.Add(a, uint32(r-ai<<4+-16)))
	aj = base.I32_wrap_i64(bg)
	F = l & aj
	bh = *(*int64)(unsafe.Add(a, uint32(e+F)))
	aL = bh & -9187201950435737472
	if aL != 0 {
		al = F
		aN = aL
		goto s
	}
	ak = F
	G = 8
t:
	H = (ak + G) & l
	bi = *(*int64)(unsafe.Add(a, uint32(e+H)))
	aM = bi & -9187201950435737472
	if aM == 0 {
		ak = H
		G = G + 8
		goto t
	}
	al = H
	aN = aM
s:
	am = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aN)))>>3) + al) & l
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e+am))))
	if a6 < 0 {
		x = am
		goto u
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)))
	x = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bj&-9187201950435737472))) >> 3)
u:
	an = int32(uint32(aj) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(e+(x+-8)&l+8))) = uint8(an)
	I = -1
	ao = 4
	ap = e + (x^I)<<(uint(ao)%32)
	aq = r + (ai^I)<<(uint(ao)%32)
	bk = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bl
	ar = ac + I
	if ar != 0 {
		B = E
		C = ah
		R = (z + -1) & z
		ac = ar
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5 - p
	as = -1
	if c == 0 {
		y = as
		goto b
	}
	Fn12726(m, r-g<<4)
	a = m.M
	y = as
b:
	m.G0 = d + 16
	return y
g:
	ba = m.G0
	h = ba - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19643026
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if g == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = 0
	J = S + base.B2i32(g&7 != at)
	if J == 1 {
		ay = at
		goto v
	}
	K = 0
	au = J & 1073741822
w:
	L = b + K
	aO = *(*int64)(unsafe.Add(a, uint32(L)))
	aP = -1
	aQ = 7
	aR = 72340172838076673
	aS = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(L))) = int64(uint64(aO^aP)>>(uint(aQ)%64))&aR + (aO | aS)
	av = L + 8
	aT = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = int64(uint64(aT^aP)>>(uint(aQ)%64))&aR + (aT | aS)
	aw = K + 16
	ax = au + -2
	if ax != 0 {
		K = aw
		au = ax
		goto w
	}
	if J&1 == 0 {
		goto x
	}
	ay = aw
v:
	az = b + ay
	aU = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(az))) = int64(uint64(aU^-1)>>7)&72340172838076673 + (aU | 9187201950435737471)
x:
	if uint32(g) < 8 {
		goto y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = bm
e:
	f = 0
z:
	N = b + f
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a7 != 128 {
		goto c
	}
	aA = 4
	n = b + (f^-1)<<(uint(aA)%32)
A:
	bn = *(*int64)(unsafe.Add(a, uint32(b-f<<(uint(aA)%32)+-16)))
	O = base.I32_wrap_i64(bn)
	s = c & O
	bo = *(*int64)(unsafe.Add(a, uint32(b+s)))
	aV = bo & -9187201950435737472
	if aV != 0 {
		aC = s
		aX = aV
		goto B
	}
	P = 8
	aB = s
C:
	Q = (aB + P) & c
	bp = *(*int64)(unsafe.Add(a, uint32(b+Q)))
	aW = bp & -9187201950435737472
	if aW == 0 {
		P = P + 8
		aB = Q
		goto C
	}
	aC = Q
	aX = aW
B:
	aD = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aX)))>>3) + aC) & c
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+aD))))
	if a8 < 0 {
		t = aD
		goto D
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bq&-9187201950435737472))) >> 3)
D:
	if uint32((t-s^(f-s))&c) < 8 {
		goto f
	}
	aE = b + t
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = int32(uint32(O) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(b+(t+-8)&c+8))) = uint8(aF)
	o = b + (t^-1)<<4
	if a9 == 255 {
		goto E
	}
	br = *(*int64)(unsafe.Add(a, uint32(n)))
	bs = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bs
	*(*int64)(unsafe.Add(a, uint32(o))) = br
	bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bt
	goto A
h:
	v = c
	goto i
k:
	i = u
	goto l
m:
	if uint32(i) < 15 {
		goto F
	}
	if 536870911 < uint32(i) {
		goto G
	}
	a1 = base.I32_div_u_s(i<<3, int32(7))
	j = int32(1) << (uint(32-base.I32_clz(a1+-1)) % 32)
H:
	aI = base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(j)
	if base.I32_wrap_i64(int64(uint64(aI)>>32)) != 0 {
		goto a
	}
	X = base.I32_wrap_i64(aI)
	if 4294967288 < uint32(X) {
		goto a
	}
	w = j + 8
	Y = (X + 7) & -8
	k = w + Y
	if uint32(k) < uint32(w) {
		goto a
	}
	if 2147483640 < uint32(k) {
		goto a
	}
	if 7 < uint32(k) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	a2 = Fn12730(m, q+12, 8, k)
	a = m.M
	if a2 != 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = a3
K:
	if A != 0 {
		goto L
	}
J:
	Fn8571(m, 8, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Z = A + Y
	if w == 0 {
		goto M
	}
	base.MemoryFill(m, Z, int32(255), w)
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aa = j + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if uint32(j) < 9 {
		goto N
	}
	ab = int32(uint32(j)>>3) * 7
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	goto n
G:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	U = 4
	V = 8
	if uint32(i) < uint32(U) {
		goto P
	}
	W = i&V + V
Q:
	j = W
	goto H
P:
	W = U
	goto Q
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a4 = Fn12722(m, k)
	a = m.M
	A = a4
	goto K
N:
	ab = aa
	goto O
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v - p
	y = -1
	goto b
y:
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, b+8, b, g)
	goto e
c:
	if f != c {
		f = f + 1
		goto z
	}
	goto d
E:
	aH = 255
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aH)
	bv = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bw
	goto c
f:
	aG = int32(uint32(O) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b+(f+-8)&c+8))) = uint8(aG)
	goto c
	goto f
}
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, aJ, b, aK, aL, w, n, aM, i, x, S, T, aN, U, V, y int32
	var z, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX, aY, o, aZ, a0 int32
	var a1, a2, B, a3, a4, a5, f, W, g, X, a6, C, Y, Z, aa, d int32
	var l, a7, D, a8, a9, ba, E, F, bb, G, p, ab, bc, j, bd, be int32
	var H, ac, q, ad, ae, bf, bg, bh, af, I, J, K, ag, k, bi, L int32
	var bj, N, bk, bl, bm, bn, bo, ah, ai, bp, bq, br, aj, bs, ak, r int32
	var bt, al, am, bu, c, bv, bw, an, bx, by, bz, h, bA, O, ao, bB int32
	var P, bC, bD, bE, bF, bG, bH, bI, s, t, ap, aq, ar, as, at, au int32
	var av, aw, Q, ax, ay, u, v, az, aA, aB, aC, aD, aE, aF, aG, bJ int32
	var e int32
	var bK, bL, bM, bN, bO, R, bP, bQ, bR, bS, bT, bU, bV, aH int64
	_ = a0
	aI = 0
	aJ = m.G0
	b = aJ - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aI)
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL != w {
		A = w
		goto h
	}
	n = 1
	aM = m.G0
	i = aM - 16
	m.G0 = i
	x = n + w
	if uint32(n) <= uint32(x) {
		goto p
	}
	S = 0
	Fn8633(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aU = 123
	*(*uint8)(unsafe.Add(a, uint32(aT+A))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if aV == 3 {
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	switch aW {
	default:
	case 2:
		goto q
	case 3:
		goto i
	}
	aX = 0
	aY = 2
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aY)
	o = Fn12722(m, 112)
	a = m.M
	if o == aX {
		goto r
	}
	aZ = 32
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	a0 = 0
	a1 = 3
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(a1)
	*(*int32)(unsafe.Add(a, _consts[120])) = o
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
d:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = Fn1785(m, a3, b+8|4, b+64, b+24, B)
	a = m.M
	if a4 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5 + -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
t:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	Fn8830(m, b+24, b+20, l2)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 != 1 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	Fn9002(m, l0, b+64)
	a = m.M
b:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	if ay != 0 {
		goto c
	}
	Fn2144(m, Q)
	a = m.M
c:
	m.G0 = b + 112
	return
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = aS
	goto h
p:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = 8
	V = T << 1
	if uint32(x) < uint32(V) {
		goto x
	}
	y = x
y:
	if uint32(y) < uint32(U) {
		goto z
	}
	z = y
A:
	Fn8635(m, i+4, T, aN, z, n, n)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aO != 1 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aP, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = V
	goto y
z:
	z = U
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aR
	m.G0 = i + 16
	goto w
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bJ = m.G0
	e = bJ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 111
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aH)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aH)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
E:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ak
	if v == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	if u == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
v:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bq != 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bs
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = br
	r = b + 24
	bt = *(*int32)(unsafe.Add(a, _consts[120]))
	al = 8
	am = bt + al
	bu = m.G0
	c = bu - 80
	m.G0 = c
	Fn9148(m, c+al, am, b+20, l2)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 1 {
		goto F
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bQ
	Fn9002(m, r, c+48)
	a = m.M
m:
	m.G0 = c + 80
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bH == -1 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	s = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aj
	t = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ak
	if t == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	if Z != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa&1 != 0 {
		goto D
	}
	if aa&65280 == 0 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = d + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a8 != 0 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = a9
g:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi != k {
		N = k
		goto H
	}
	L = 1
	Fn8631(m, d, k, L, L, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bj
H:
	bk = 255
	*(*uint8)(unsafe.Add(a, uint32(b+96))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = 125
	*(*uint8)(unsafe.Add(a, uint32(bl+N))) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bn == 255 {
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	bo = Fn9132(m, b+8, b+24)
	a = m.M
	if bo != 0 {
		goto C
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R&255 != 3 {
		goto I
	}
	ai = base.I32_wrap_i64(int64(uint64(R) >> 32))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.T0[bp].(func(*base.Module, int32))(m, ai)
	a = m.M
I:
	if ah != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
		*(*int32)(unsafe.Add(a, uint32(l0))) = ah
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
G:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != E {
		G = E
		goto J
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bb
J:
	p = G + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = 10
	*(*uint8)(unsafe.Add(a, uint32(ab+G))) = uint8(bc)
	if D == 0 {
		k = p
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		k = p
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	H = be
	ac = D
	q = p
	ad = ab
K:
	if uint32(j) <= uint32(H-q) {
		af = H
		I = q
		J = ad
		goto L
	}
	ae = 1
	Fn8631(m, d, q, j, ae, ae)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = bg
	I = bh
	J = bf
L:
	if j == 0 {
		goto M
	}
	base.MemoryCopy(m, J+I, bd, j)
M:
	K = I + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ag = ac + -1
	if ag != 0 {
		H = af
		ac = ag
		q = K
		ad = J
		goto K
	}
	k = K
	goto g
N:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn9597(m, c+8, b, an, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by != -1 {
		goto O
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bz == 1 {
		goto N
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 < uint32(bA-O) {
		P = O
		goto P
	}
	ao = 1
	Fn8631(m, h, O, 2, ao, ao)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = bB
P:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P + 2
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = 8250
	*(*uint16)(unsafe.Add(a, uint32(bC+P))) = uint16(bD)
	Fn8997(m, c+8, am, b+96, h, l2)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == -1 {
		goto Q
	}
O:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bF
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bU
R:
	if 4294967293 < uint32(bw+-1) {
		goto m
	}
	Fn12725(m, an)
	a = m.M
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(bG)
	goto R
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, aI, b, aJ, aK, x, n, aL, h, y, S, T, aM, U, V, z int32
	var A, aN, aO, aP, aQ, aR, B, aS, aT, aU, aV, aW, aX, o, aY, aZ int32
	var a0, a1, p, W, f, a2, C, X, Y, Z, d, l, a3, D, a4, a5 int32
	var a6, E, F, a7, G, q, aa, a8, j, a9, ba, H, ab, r, ac, ad int32
	var bb, bc, bd, ae, I, J, K, af, k, be, L, bf, N, bg, bh, bi int32
	var bj, bk, ag, ah, bl, i, bm, bn, bo, ai, bp, aj, s, bq, ak, al int32
	var br, c, bs, bt, am, bu, bv, bw, g, bx, O, an, by, P, bz, bA int32
	var bB, bC, bD, bE, bF, t, u, ao, ap, aq, ar, as, at, au, av, v int32
	var w, aw, ax, ay, az, aA, aB, aC, aD, bG, e, Q, aE, aF int32
	var bH, bI, bJ, bK, R, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var aG int64
	_ = aZ
	aH = 0
	aI = m.G0
	b = aI - 160
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aH)
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != x {
		B = x
		goto i
	}
	n = 1
	aL = m.G0
	h = aL - 16
	m.G0 = h
	y = n + x
	if uint32(n) <= uint32(y) {
		goto p
	}
	S = 0
	Fn8633(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = 123
	*(*uint8)(unsafe.Add(a, uint32(aS+B))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = B + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if aU == 3 {
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	switch aV {
	default:
	case 2:
		goto q
	case 3:
		goto j
	}
	aW = 0
	aX = 2
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aX)
	o = Fn12722(m, 112)
	a = m.M
	if o == aW {
		goto r
	}
	aY = 32
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	aZ = 0
	a0 = 3
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(a0)
	*(*int32)(unsafe.Add(a, _consts[120])) = o
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	p = b + 36
d:
	Fn8847(m, b+24, b+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == 2 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	bI = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bK
	Fn9002(m, l0, b+72)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, Q)
	a = m.M
b:
	m.G0 = b + 160
	return
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = aR
	goto i
p:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = 8
	V = T << 1
	if uint32(y) < uint32(V) {
		goto v
	}
	z = y
w:
	if uint32(z) < uint32(U) {
		goto x
	}
	A = z
y:
	Fn8635(m, h+4, T, aM, A, n, n)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aN != 1 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aO, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	z = V
	goto w
x:
	A = U
	goto y
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aQ
	m.G0 = h + 16
	goto u
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bG = m.G0
	e = bG - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 159
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aG)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aG)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	Fn8830(m, b+72, b+68, l2)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm != 1 {
		goto C
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	Fn9002(m, l0, b+112)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, C)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&1 != 0 {
		goto B
	}
	if Z&65280 == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = d + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a4 != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = a5
f:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != k {
		N = k
		goto E
	}
	L = 1
	Fn8631(m, d, k, L, L, L)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bf
E:
	bg = 255
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = 125
	*(*uint8)(unsafe.Add(a, uint32(bh+N))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if bj == 255 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	bk = Fn9132(m, b+8, b+72)
	a = m.M
	if bk != 0 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R&255 != 3 {
		goto F
	}
	ah = base.I32_wrap_i64(int64(uint64(R) >> 32))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.T0[bl].(func(*base.Module, int32))(m, ah)
	a = m.M
F:
	if ag != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
		*(*int32)(unsafe.Add(a, uint32(l0))) = ag
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 != E {
		G = E
		goto G
	}
	F = 1
	Fn8631(m, d, E, F, F, F)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = a7
G:
	q = G + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = 10
	*(*uint8)(unsafe.Add(a, uint32(aa+G))) = uint8(a8)
	if D == 0 {
		k = q
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		k = q
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ba
	ab = D
	r = q
	ac = aa
H:
	if uint32(j) <= uint32(H-r) {
		ae = H
		I = r
		J = ac
		goto I
	}
	ad = 1
	Fn8631(m, d, r, j, ad, ad)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = bc
	I = bd
	J = bb
I:
	if j == 0 {
		goto J
	}
	base.MemoryCopy(m, J+I, a9, j)
J:
	K = I + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	af = ab + -1
	if af != 0 {
		H = ae
		ab = af
		r = K
		ac = J
		goto H
	}
	k = K
	goto f
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
K:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aj
	if w == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	if v == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn != 1 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bp
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bo
	s = b + 72
	bq = *(*int32)(unsafe.Add(a, _consts[120]))
	ak = 8
	al = bq + ak
	br = m.G0
	c = br - 80
	m.G0 = c
	Fn9148(m, c+ak, al, b+68, l2)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bs != 1 {
		goto L
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bQ
	Fn9002(m, s, c+48)
	a = m.M
o:
	m.G0 = c + 80
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE == -1 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	bV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	t = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai
	u = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aj
	if u == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	if t == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
M:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn9597(m, c+8, b, am, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != -1 {
		goto N
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bw == 1 {
		goto M
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < uint32(bx-O) {
		P = O
		goto O
	}
	an = 1
	Fn8631(m, g, O, 2, an, an)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = by
O:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P + 2
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = 8250
	*(*uint16)(unsafe.Add(a, uint32(bz+P))) = uint16(bA)
	Fn8997(m, c+8, al, b+144, g, l2)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == -1 {
		goto P
	}
N:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bC
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bU
Q:
	if 4294967293 < uint32(bt+-1) {
		goto o
	}
	Fn12725(m, am)
	a = m.M
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(bD)
	goto Q
}
func Fn9973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, g, c, o, B, C, D, p, E, q, F, G, H, I, r int32
	var h, s, J, K, L, N, O, i, t, P, e, j, u, d, v, Q int32
	var R, k, w, S, T, U, V, W, l, x, X, Y, Z, aa, ab, f int32
	var y, n, ac, ad, ae, af, z int32
	var ag, ah, ai, aj int64
	A = m.G0
	b = A - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20106744, o)
	a = m.M
	if g != 0 {
		if p != 0 {
			e = o
		} else {
			E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if E&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19610936
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19610804
				*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610536
				i = 19610552
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 68
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 74
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 73
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 56
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 72
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 75
				*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 20
				t = 7
				P = Fn9323(m, l1, 19613002, 5, 19613732, t, b+40, t)
				a = m.M
				e = P
			} else {
				q = 1
				F = *(*int32)(unsafe.Add(a, uint32(l1)))
				G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				H = *(*int32)(unsafe.Add(a, uint32(G)+12))
				I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19775650, q)
				a = m.M
				if I != 0 {
					e = q
				} else {
					ag = *(*int64)(unsafe.Add(a, uint32(l1)))
					r = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(r)
					*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
					ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+28)) = ah
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
					*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19610936
					*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19610804
					*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610536
					h = 19610552
					*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
					*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
					*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
					*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 68
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 74
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 73
					*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 56
					*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 72
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 75
					*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 36
					s = 7
					J = Fn9323(m, b+20, 19613002, 5, 19613732, s, b+40, s)
					a = m.M
					if J != 0 {
						e = r
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(b)+20))
						L = *(*int32)(unsafe.Add(a, uint32(b)+24))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19630309, 2)
						a = m.M
						e = O
					}
				}
			}
		}
		if g == 1 {
			n = e
		} else {
			j = 0
			u = e
			for {
				if u&1 == 0 {
					d = c + j
					v = d + 76
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if Q&128 == 0 {
						T = *(*int32)(unsafe.Add(a, uint32(l1)))
						U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						V = *(*int32)(unsafe.Add(a, uint32(U)+12))
						W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19774836, 2)
						a = m.M
						if W != 0 {
							f = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19610936
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19610804
							*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610536
							*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
							l = 19610552
							*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
							*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
							*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 144
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 150
							*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + 149
							*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 132
							*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 148
							*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 151
							*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 20
							x = 7
							X = Fn9323(m, l1, 19613002, 5, 19613732, x, b+40, x)
							a = m.M
							f = X
						}
					} else {
						ai = *(*int64)(unsafe.Add(a, uint32(l1)))
						R = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(R)
						*(*int64)(unsafe.Add(a, uint32(b)+4)) = ai
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
						aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19610936
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19610804
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 144
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19610536
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
						k = 19610552
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 150
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + 149
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19610520
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 132
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
						*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 148
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 151
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 36
						w = 7
						S = Fn9323(m, b+20, 19613002, 5, 19613732, w, b+40, w)
						a = m.M
						if S == 0 {
							Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
							Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
							aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
							ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630309, 2)
							a = m.M
							f = ab
						} else {
							f = 1
						}
					}
				} else {
					f = 1
				}
				y = j + 76
				if g*76+-76 != y {
					j = y
					u = f
					continue
				}
				break
				break
			}
			n = f
		}
	} else {
		n = p
	}
	if n != 0 {
		z = 1
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 20106745, 1)
		a = m.M
		z = af
	}
	m.G0 = b + 96
	return z
}
func Fn9974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, J, r, f, s, i, K, t, L, j, N, O, P, k, Q int32
	var R, S, T, U, V, W, X, Y, u, g, v, l, Z, w, aa, x int32
	var ab, ac, ad, ae, af, ag, n, ah, y, z, ai, A, B, aj, ak, al int32
	var C, D, d, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var e, az, aA, aB, aC, aD, E, aE, aF, aG, aH, aI, aJ, aK, aL, F int32
	var h, G, o, aM, H, aN, p, aO, aP, aQ, q, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, c int32
	var a0, a1, a2 int64
	I = m.G0
	b = I - 48
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch J {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	r = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19615444, 9)
	a = m.M
	if K != 0 {
		c = r
		goto a
	}
	t = l0 + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if L&128 != 0 {
		goto j
	}
	j = 1
	N = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, j)
	a = m.M
	if N != 0 {
		c = j
		goto a
	}
	O = Fn9975(m, t, l1)
	a = m.M
	if O == 0 {
		goto e
	}
	c = j
a:
	m.G0 = b + 48
	return c
b:
	c = 1
	goto a
i:
	F = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aM = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, h, 19615457, 6)
	a = m.M
	if aM != 0 {
		c = F
		goto a
	}
	H = l0 + 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aN&128 != 0 {
		goto k
	}
	p = 1
	aO = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630311, p)
	a = m.M
	if aO != 0 {
		c = p
		goto a
	}
	aP = Fn9977(m, H, l1)
	a = m.M
	if aP == 0 {
		goto d
	}
	c = p
	goto a
h:
	u = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Z = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, 19615453, 4)
	a = m.M
	if Z != 0 {
		c = u
		goto a
	}
	w = l0 + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aa&128 != 0 {
		goto l
	}
	x = 1
	ab = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, x)
	a = m.M
	if ab != 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19615920, 10)
	a = m.M
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = 1
	ah = Fn8678(m, b+20, 19615930, 5, b+8, 4877)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if z != n {
		goto m
	}
	if y&1 == 0 {
		goto n
	}
m:
	if z != 0 {
		c = n
		goto a
	}
	if y&1 == 0 {
		goto c
	}
	c = n
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19775928, 1)
	a = m.M
	c = Y
	goto a
j:
	P = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if P != 0 {
		c = r
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	Q = Fn9975(m, t, b+20)
	a = m.M
	if Q != 0 {
		c = k
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630309, 2)
	a = m.M
	if U != 0 {
		c = k
		goto a
	}
	goto e
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, 19775928, 1)
	a = m.M
	c = aL
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if az&128 != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19630533, 2)
	a = m.M
	if aD == 0 {
		goto c
	}
	c = 1
	goto a
l:
	ai = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if ai != 0 {
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	B = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	aj = Fn9216(m, B, 19615920, 10)
	a = m.M
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	al = Fn8678(m, b+40, 19615930, 5, b+36, 4877)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if D != A {
		goto f
	}
	if C&1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if am&128 != 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19630533, 2)
	a = m.M
	if aq != 0 {
		goto b
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 19630309, 2)
	a = m.M
	if ay == 0 {
		goto c
	}
	c = 1
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 19774971, 1)
	a = m.M
	if au != 0 {
		goto b
	}
	goto g
f:
	if D != 0 {
		goto b
	}
	if C&1 == 0 {
		goto g
	}
	goto b
o:
	E = 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, 19774971, E)
	a = m.M
	if aH != 0 {
		c = E
		goto a
	}
	goto c
d:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, 19775928, 1)
	a = m.M
	c = aZ
	goto a
k:
	aQ = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630312, 2)
	a = m.M
	if aQ != 0 {
		c = F
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	aR = Fn9977(m, H, b+20)
	a = m.M
	if aR != 0 {
		c = q
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, 19630309, 2)
	a = m.M
	if aV != 0 {
		c = q
		goto a
	}
	goto d
	goto d
}
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, g, aL, aM, aN, aO, aP, aQ, r, s, J, aR, aS, aT int32
	var K, aU, aV, n, L, N, aW, aX, aY, aZ, O, k, a0, a1, P, a2 int32
	var e, Q, x, a3, y, a4, a5, a6, a7, z, a8, a9, R, S, T, ba int32
	var U, V, bb, bc, bd, W, be, bf, o, X, Y, bg, bh, bi, bj, Z int32
	var l, bk, bl, aa, bm, f, ab, A, bn, B, bo, bp, bq, br, C, bs int32
	var bt, ac, ad, ae, bu, t, af, u, ag, ah, ai, bv, bw, bx, aj, by int32
	var bz, p, ak, al, bA, bB, bC, bD, am, i, an, bE, ao, bF, c, ap int32
	var D, bG, bH, bI, E, bJ, bK, bL, F, bM, aq, ar, as, at, bN, bO int32
	var bP, au, v, av, bQ, bR, bS, bT, bU, aw, bV, bW, q, ax, ay, bX int32
	var bY, bZ, b0, az, j, b1, aA, b2, d, aB, G, b3, b4, b5, H, b6 int32
	var b7, b8, I, b9, aC, aD, aE, aF, ca, cb, cc, aG, w, aH, cd, ce int32
	var h int32
	var cf, cg, ch, ci, cj, aI, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5 int64
	_, _, _, _ = aR, bb, bv, bS
	aJ = m.G0
	b = aJ - 160
	m.G0 = b
	Fn10105(m, b+24, l1, l2, l3)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK != 1 {
		goto q
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
r:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto s
	}
	Fn9805(m, b, g+8)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	aI = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI | base.I64_extend_i32_u(int32(19608208))
	Fn8591(m, b+144, 16968084, b+24)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	r = aL
	s = aM
	J = aN
t:
	aR = 0
	ck = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ck
	aS = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 159
	if aS == 2 {
		O = 20510516
		goto u
	}
	aT = 20510512
	K = b + 24
	aU = 0
	aV = m.G0
	n = aV - 32
	m.G0 = n
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aU
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aW
	cl = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cl
	aX = *(*int32)(unsafe.Add(a, _consts[124]))
	if aX != 2 {
		goto v
	}
	Fn4273(m, N)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = L
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aZ == aY {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = n + 32
	O = 20510516
u:
	if l2 == 0 {
		goto g
	}
	k = b + 64
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 0
	a2 = m.G0
	e = a2 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	Q = Fn1799(m, a0, a1, e+44)
	a = m.M
	if Q < P {
		goto w
	}
	if Q == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, x)
	a = m.M
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 == 0 {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cp
	R = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	if T != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
b:
	m.G0 = e + 96
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ba == 0 {
		goto A
	}
	t = b + 64
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cE = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	if r != 0 {
		Fn12726(m, s)
		a = m.M
	}
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af + -1
	if af != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, u+8)
	a = m.M
	if u == -1 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ag + -1
	if ag != 1 {
		goto h
	}
	Fn12725(m, u)
	a = m.M
h:
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19608208))
	Fn8591(m, b+24, 16967173, b+144)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = aO
	s = aP
	J = aQ
	goto t
v:
	Fn8670(m, aT, n+8)
	a = m.M
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bv = 0
	cI = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cI
	bw = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if bw == 2 {
		am = 20510532
		goto C
	}
	bx = 20510528
	aj = b + 144
	by = 0
	bz = m.G0
	p = bz - 32
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = by
	al = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ak
	bA = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bA
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cJ
	bB = *(*int32)(unsafe.Add(a, _consts[128]))
	if bB != 2 {
		goto D
	}
	Fn4273(m, al)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ak
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bD == bC {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = p + 32
	am = 20510532
C:
	i = b + 24
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = 0
	bF = m.G0
	c = bF - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = Fn1799(m, an, bE, c+8)
	a = m.M
	if ap < ao {
		goto E
	}
	if ap == 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, D)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG == 0 {
		goto G
	}
	cK = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cM
	bH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = bI
	ar = 1
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto c
	}
	Fn2144(m, D)
	a = m.M
c:
	m.G0 = c + 96
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bN != 1 {
		goto I
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cT
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	if r != 0 {
		Fn12726(m, s)
		a = m.M
	}
	if g == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = au + -1
	if au != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn9752(m, v+8)
	a = m.M
	if v == -1 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = av + -1
	if av != 1 {
		goto k
	}
	Fn12725(m, v)
	a = m.M
k:
	goto a
l:
	ai = 0
	goto i
J:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if ah != 2 {
		ai = ah
		goto i
	}
	goto l
m:
	bb = 0
	cu = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cu
	bc = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 159
	if bc == 2 {
		Z = 20510564
		goto K
	}
	bd = 20510560
	W = b + 24
	be = 0
	bf = m.G0
	o = bf - 32
	m.G0 = o
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = be
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = X
	bg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bg
	cv = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cv
	bh = *(*int32)(unsafe.Add(a, _consts[126]))
	if bh != 2 {
		goto L
	}
	Fn4273(m, Y)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = X
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bj == bi {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = o + 32
	Z = 20510564
K:
	if l2 == 0 {
		goto l
	}
	l = b + 104
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 0
	bm = m.G0
	f = bm - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aa
	ab = Fn1799(m, bk, bl, f+44)
	a = m.M
	if ab < aa {
		goto M
	}
	if ab == 0 {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, A)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bn == 0 {
		goto O
	}
	cw = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cz
	ac = 1
P:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	m.G0 = f + 96
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if bu == 0 {
		goto J
	}
	t = b + 104
	goto B
g:
	V = 0
	goto m
Q:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a9)
	R = 0
	goto z
x:
	a8 = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a8)
	goto b
w:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[93]))
	if a5 == 2 {
		goto S
	}
	Fn8564(m, e+95)
	a = m.M
S:
	a6 = *(*int32)(unsafe.Add(a, _consts[96]))
	if a4 == a6 {
		goto Q
	}
	Fn8565(m, e+56, y)
	a = m.M
T:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a7)
	z = e + 56
	cq = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ct
	goto b
R:
	Fn8566(m, e+56)
	a = m.M
	goto T
A:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if U != 2 {
		V = U
		goto m
	}
	goto g
L:
	Fn8670(m, bd, o+8)
	a = m.M
	goto n
U:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bt)
	ac = 0
	goto P
N:
	bs = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bs)
	goto d
M:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[93]))
	if bp == 2 {
		goto W
	}
	Fn8564(m, f+95)
	a = m.M
W:
	bq = *(*int32)(unsafe.Add(a, _consts[96]))
	if bo == bq {
		goto U
	}
	Fn8565(m, f+56, B)
	a = m.M
X:
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(br)
	C = f + 56
	cA = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cD
	goto d
V:
	Fn8566(m, f+56)
	a = m.M
	goto X
D:
	Fn8670(m, bx, p+8)
	a = m.M
	goto j
Y:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	aq = bM
	ar = 0
	goto H
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto c
E:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto Z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[93]))
	if bK == 2 {
		goto aa
	}
	Fn8564(m, c+95)
	a = m.M
aa:
	bL = *(*int32)(unsafe.Add(a, _consts[96]))
	if bJ == bL {
		goto Y
	}
	Fn8565(m, c+56, E)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	F = c + 56
	cN = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cQ
	goto c
Z:
	Fn8566(m, c+56)
	a = m.M
	goto ab
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = 0
	cU = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cU
	bT = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if bT == 2 {
		az = 20510548
		goto ac
	}
	bU = 20510544
	aw = b + 144
	bV = 0
	bW = m.G0
	q = bW - 32
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bV
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	bX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cV
	bY = *(*int32)(unsafe.Add(a, _consts[130]))
	if bY != 2 {
		goto ad
	}
	Fn4273(m, ay)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = ax
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if b0 == bZ {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 32
	az = 20510548
ac:
	j = b + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	b2 = m.G0
	d = b2 - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = Fn1799(m, an, b1, d+8)
	a = m.M
	if aB < aA {
		goto ae
	}
	if aB == 0 {
		goto af
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, G)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b3 == 0 {
		goto ag
	}
	cW = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = cY
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = b5
	aD = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	m.G0 = d + 96
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ca != 1 {
		goto ai
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c5
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	if r != 0 {
		Fn12726(m, s)
		a = m.M
	}
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + -1
	if aG != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn9752(m, w+8)
	a = m.M
	if w == -1 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aH + -1
	if aH != 1 {
		goto p
	}
	Fn12725(m, w)
	a = m.M
p:
	goto a
ad:
	Fn8670(m, bU, q+8)
	a = m.M
	goto o
aj:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	aC = b9
	aD = 0
	goto ah
af:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
ae:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b7 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b7 == 2 {
		goto al
	}
	Fn8564(m, d+95)
	a = m.M
al:
	b8 = *(*int32)(unsafe.Add(a, _consts[96]))
	if b6 == b8 {
		goto aj
	}
	Fn8565(m, d+56, H)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	I = d + 56
	cZ = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = c2
	goto e
ak:
	Fn8566(m, d+56)
	a = m.M
	goto am
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn12723(m, 112)
	a = m.M
	if h == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+45)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 58
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn10068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, az, b, G, s, H, T, U, d, aA, aB, t, i, V, I, W int32
	var X, aC, c, Y, J, aD, aE, K, p, j, aF, k, u, v, aG, aH int32
	var aI, w, Z, aa, aJ, aK, aL, q, l, aM, n, x, y, aN, aO, aP int32
	var z, ab, ac, aQ, aR, L, ad, ae, r, af, aS, N, A, aT, aU, aV int32
	var ag, aW, aX, aY, aZ, ah, ai, O, B, f, C, P, D, a0, a1, a2 int32
	var aj, ak, al, a3, am, an, ao, ap, aq, ar, a4, e, g, as, at, E int32
	var a5, o, Q, au, a6, a7, a8, av, aw, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, R, bn, bo int64
	var bp, bq, br, bs, ax, ay, h, F, bt, bu, bv int64
	S = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(s) < uint32(T) {
		goto j
	}
	U = T
k:
	if uint32(U) <= uint32(G) {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = b + 48
	i = b + 88
	V = G
	I = G << 2
	W = S
	X = S
l:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aC+I)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
m:
	J = V + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	K = aE & 67108864
	if K != 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	if p < 1073741824 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	B = -1
c:
	f = c
	C = B
	P = W
	D = X
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn9804(m, b+80, b+24, a0, aA)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 == 0 {
		goto q
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	ax = *(*int64)(unsafe.Add(a, uint32(b)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if !(4294967293 < uint32(C+-1)) {
		Fn12726(m, D)
		a = m.M
	}
	if K != 0 {
		g = aj
		h = ax
		goto b
	}
	E = aj
	F = ax
d:
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	if bt == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if Q == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au == 0 {
		goto s
	}
	m.T0[au].(func(*base.Module, int32))(m, Q)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6 != 0 {
		Fn12726(m, Q)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bv
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a9
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -2
t:
	m.G0 = b + 128
	return
j:
	U = s
	goto k
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		E = g
		F = h
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		E = g
		F = h
		goto d
	}
	Fn2144(m, c)
	a = m.M
	E = g
	F = h
	goto d
u:
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 127
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ay)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ay)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(P)<<32 | base.I64_extend_i32_u(D)
	goto t
o:
	*(*int32)(unsafe.Add(a, _consts[131])) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	O = -1
	if p == 1073741823 {
		B = O
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = p
	if p != 0 {
		B = O
		goto c
	}
	Fn2144(m, 20216096)
	a = m.M
	B = O
	goto c
n:
	j = b + 80
	aF = m.G0
	k = aF - 48
	m.G0 = k
	u = Fn2569(m, c, 0)
	a = m.M
	if u != 0 {
		goto w
	}
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[93]))
	if aH == 2 {
		goto y
	}
	Fn8564(m, k+47)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, _consts[96]))
	if aG == aI {
		goto z
	}
	Fn8565(m, k+8, v)
	a = m.M
A:
	w = k + 8
	ba = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bd
	aa = 1
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	m.G0 = k + 48
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aJ != 1 {
		goto C
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	bg = *(*int64)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = aL
	h = bg
	goto b
z:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	aa = 0
	goto B
x:
	Fn8566(m, k+8)
	a = m.M
	goto A
C:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = b + 80
	aM = m.G0
	n = aM - 48
	m.G0 = n
	x = Fn2569(m, c, 1)
	a = m.M
	if x != 0 {
		goto E
	}
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	if aO == 2 {
		goto G
	}
	Fn8564(m, n+47)
	a = m.M
G:
	aP = *(*int32)(unsafe.Add(a, _consts[96]))
	if aN == aP {
		goto H
	}
	Fn8565(m, n+8, y)
	a = m.M
I:
	z = n + 8
	bh = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bk
	ac = 1
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	m.G0 = n + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 1 {
		goto K
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	R = *(*int64)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		g = L
		h = R
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		g = L
		h = R
		goto b
	}
	Fn2144(m, q)
	a = m.M
	g = L
	h = R
	goto b
H:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	ac = 0
	goto J
F:
	Fn8566(m, n+8)
	a = m.M
	goto I
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	af = Fn2152(m, r)
	a = m.M
	if af != 0 {
		goto M
	}
	aS = m.G0
	N = aS - 16
	m.G0 = N
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[93]))
	if aU == 2 {
		goto O
	}
	Fn8564(m, N+15)
	a = m.M
O:
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
	if aT == aV {
		goto P
	}
	Fn8565(m, i, A)
	a = m.M
Q:
	m.G0 = N + 16
	bn = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bq
	ag = 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aW = Fn8801(m, r, b+40, b+28, 19618064)
	a = m.M
	if aW != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = q
	C = aZ
	P = aX
	D = aY
	goto p
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = 0
	goto R
P:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8566(m, i)
	a = m.M
	goto Q
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	if K == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if 1 < uint32(C+3) {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(s) < uint32(aq) {
		goto S
	}
	ar = aq
T:
	if uint32(J) < uint32(ar) {
		V = J
		I = I + 4
		W = P
		X = D
		goto l
	}
	goto f
S:
	ar = s
	goto T
r:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(a7 < a8) {
		Fn8601(m, o)
		a = m.M
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn10399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, k, K, h, L, aJ, aK, N, aL, aM, aN, aO, aP, O, P int32
	var Q, R, B, S, aQ, T, aR, aS, u, aT, aU, U, v, aV, aW, aX int32
	var aY, l, V, W, aZ, a0, a1, a2, w, X, a3, Y, c, a4, n, x int32
	var Z, aa, ab, d, ac, a5, f, a6, g, a7, ad, a8, a9, ba, ae, af int32
	var bb, bc, C, bd, D, ag, p, ah, ai, be, bf, bg, bh, bi, bj, bk int32
	var aj, ak, bl, bm, al, bn, i, am, E, bo, an, F, G, bp, y, bq int32
	var ao, br, q, ap, aq, r, z, ar, as, at, H, au, bs, bt, av, aw int32
	var bu, s, bv, bw, bx, by, bz, j, A, ax, ay, az, aA, bA, e, t int32
	var bB, bC, aB, bD, o, I, aC, bE, bF, bG, aD, aE, aF, aG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, J, aH, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	_, _ = bB, bC
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn10267(m, b+72, l4, b+4, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == -1 {
		goto r
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	if aG != 0 {
		goto a
	}
t:
	Fn2144(m, l2)
	a = m.M
a:
	m.G0 = b + 128
	return
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 20213584 {
		goto u
	}
	aJ = Fn2627(m, L, 20213584)
	a = m.M
	if aJ == 0 {
		goto v
	}
u:
	aK = Fn2470(m, h, k)
	a = m.M
	u = aK
h:
	if -1 < u {
		goto w
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aU + 88
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if v == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[93]))
	if aW == 2 {
		goto y
	}
	aX = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	V = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aX
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	aZ = *(*int32)(unsafe.Add(a, _consts[93]))
	if aZ != 2 {
		goto z
	}
	Fn4273(m, W)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = V
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a1 == a0 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = l + 16
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[96]))
	if aV == a2 {
		goto A
	}
	w = b + 80
	X = 0
	a3 = m.G0
	Y = 48
	c = a3 - Y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a4)
	Fn11411(m, c+36, c+47)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bO
	m.G0 = c + Y
	bP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
w:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if -1 < u {
		goto C
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if a5 == 3 {
		goto E
	}
	f = b + 40
	a6 = m.G0
	g = a6 - 16
	m.G0 = g
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	if a7 != ad {
		goto k
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = a8
	ba = Fn4272(m)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ae)
	if ae == af {
		goto F
	}
	Fn4273(m, ba)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = a9
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bc == bb {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if J == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if 2 < uint32(C) {
		goto H
	}
	bd = Fn11390(m, C)
	a = m.M
	p = bd
I:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + -1
	aH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ah != 1 {
		goto J
	}
	Fn11391(m, p)
	a = m.M
J:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aH
	if J == aH {
		goto K
	}
G:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	be = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = ai
	bf = Fn4272(m)
	a = m.M
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bg == 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	Fn11404(m, b+68, g+8)
	a = m.M
L:
	Fn4273(m, bf)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = be
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bi == bh {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bj != 1 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bk != 0 {
		goto l
	}
	m.G0 = g + 16
	al = b + 64
N:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	i = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
O:
	E = 0
	if i == E {
		j = E
		goto b
	}
	if d == 0 {
		j = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if an&67108864 == 0 {
		goto P
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = Fn3721(m, G, 2)
	a = m.M
	if bp == F {
		goto Q
	}
	y = G + 88
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	q = Fn3052(m, 16924155)
	a = m.M
	if q == ao {
		goto d
	}
	Fn4107(m, G, br, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	r = 0
	Fn4119(m, 16924106, r)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if z == r {
		j = r
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		j = r
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		j = r
		goto b
	}
	Fn2144(m, z)
	a = m.M
	A = 0
e:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if A != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	goto s
S:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if N == 20214160 {
		goto T
	}
	aL = Fn2627(m, N, 20214160)
	a = m.M
	if aL == 0 {
		goto p
	}
T:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM != 1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 20214160 {
		goto f
	}
	aO = Fn4225(m, h)
	a = m.M
	if aO != 0 {
		goto f
	}
	aP = Fn4225(m, k)
	a = m.M
	if aP == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = B
	S = h + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aQ&3
	T = O + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = B
f:
	aS = Fn2470(m, h, k)
	a = m.M
	u = aS
	goto h
p:
	Fn4147(m, 16960608, 3121)
	a = m.M
	u = -1
	goto h
x:
	n = b + 40
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, l+4)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	goto B
E:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bl != 1 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		goto o
	}
	al = b + 64
	goto N
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	if ak != 0 {
		goto a
	}
	goto t
l:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11405(m, g, g+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10203(m, g+8, 17063712, 20103702, 20103736)
	a = m.M
	goto q
H:
	D = C + -8
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
	if ag <= -1 {
		goto q
	}
	p = D
	goto I
b:
	A = j
	goto e
P:
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bu&64 != 0 {
		goto V
	}
	s = i
W:
	bv = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+84)))
	if -1 < bw {
		goto c
	}
	if -1 < an {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if bx&1073741824 == 0 {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if by&64 == 0 {
		goto c
	}
	bz = Fn2627(m, s, d)
	a = m.M
	A = bz
	goto e
Q:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at < 1 {
		j = F
		goto b
	}
	H = d + 16
	au = at
X:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	bt = Fn4118(m, i, bs)
	a = m.M
	if bt != 0 {
		goto Y
	}
	av = au + -1
	if av == 0 {
		j = F
		goto b
	}
	H = H + 4
	au = av
	goto X
Y:
	A = 1
	goto e
c:
	j = base.B2i32(s == d)
	goto b
V:
	s = aw
	goto W
R:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto S
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 1073741824 {
		goto Z
	}
	bB = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bD == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC == 0 {
		goto ab
	}
	m.T0[aC].(func(*base.Module, int32))(m, I)
	a = m.M
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE == 0 {
		goto a
	}
	Fn12726(m, I)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
	bC = 0
	ce = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	if t == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if t != 0 {
		goto g
	}
	Fn2144(m, l2)
	a = m.M
	goto g
aa:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(bF < bG) {
		Fn8601(m, o)
		a = m.M
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, i, r, s, t, u, C, D, j, E, g, k, o, F int32
	var G, H, c, l, p, I, d, e, f, n, q, v, J, h int32
	var K, L, N, O, w, x, y, P, Q, R, S, T, U, V, W, X int64
	var Y, z int64
	_ = E
	A = m.G0
	b = A - 192
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(B)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 19578796
	if l5 != 0 {
		goto g
	}
	r = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn10485(m, b+56, b+128, l1, l2)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 2 {
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch D {
	case 0:
		d = 19578332
		e = 9
		goto a
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	default:
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
b:
	m.G0 = b + 192
	return
t:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = m.G0
	h = J - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 191
	z = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(z)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(z)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto u
	}
	if l4 == 0 {
		q = 1
		goto c
	}
	n = Fn12723(m, l4)
	a = m.M
	if n == 0 {
		goto t
	}
	if l4 == 0 {
		q = n
		goto c
	}
	base.MemoryCopy(m, n, l3, l4)
	q = n
c:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if u == v {
		goto b
	}
	Fn12726(m, t)
	a = m.M
	goto b
s:
	d = 19578707
	e = 40
	goto a
r:
	d = 19578671
	e = 36
	goto a
q:
	d = 19578642
	e = 29
	goto a
p:
	d = 19578587
	e = 55
	goto a
o:
	d = 19578569
	e = 18
	goto a
n:
	d = 19578529
	e = 40
	goto a
m:
	d = 19578506
	e = 23
	goto a
l:
	d = 19578495
	e = 11
	goto a
k:
	d = 19578407
	e = 88
	goto a
j:
	d = 19578341
	e = 66
	goto a
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	G = Fn10471(m, F, b+152)
	a = m.M
	if G != 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto w
	}
	if l4 == 0 {
		p = 1
		goto d
	}
	l = Fn12723(m, l4)
	a = m.M
	if l == 0 {
		goto v
	}
	if l4 == 0 {
		p = l
		goto d
	}
	base.MemoryCopy(m, l, l3, l4)
	p = l
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = S
	I = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
f:
	j = Fn12723(m, 14)
	a = m.M
	if j == 0 {
		goto A
	}
	E = 0
	P = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(j))) = Q
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto z
	}
	if l4 == 0 {
		o = 1
		goto e
	}
	k = Fn12723(m, l4)
	a = m.M
	if k == 0 {
		goto y
	}
	if l4 == 0 {
		o = k
		goto e
	}
	base.MemoryCopy(m, k, l3, l4)
	o = k
e:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	r = b + 148
	goto h
}
func Fn10766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var ay, b, k, j, n, o, e, az, aA, aB, aC, aD, O, P, v, Q int32
	var w, aE, aF, f, x, R, aG, S, y, T, aH, aI, aJ, aK, aL, U int32
	var p, aM, z, aN, aO, g, A, V, aP, W, B, aQ, aR, aS, aT, aU int32
	var d, X, q, aV, C, aW, Y, Z, aX, r, aY, aZ, a0, c, aa, ab int32
	var a1, a2, ac, l, a3, s, a4, h, D, ad, E, ae, a5, af, F, G int32
	var a6, a7, a8, a9, ba, H, ag, bb, I, J, ah, ai, aj, K, bc, i int32
	var L, ak, bd, al, N, be, bf, bg, bh, bi, am, t, an, u, ao, ap int32
	var aq, ar, as, at, au, av, bj, aw int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, ax int64
	_ = aM
	ay = m.G0
	b = ay - 208
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	k = b + 144
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = b + 192
	o = l7
m:
	Fn10767(m, b+8, l9)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10267(m, b+24, aA+8, b+20, l4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch aB + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
r:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 208
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aw = o + 4
	if aw != l7+l8<<2 {
		o = aw
		goto m
	}
	goto e
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bj == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	if l12 != 0 {
		goto c
	}
	goto b
q:
	Fn9637(m, b+24)
	a = m.M
	goto d
s:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	s = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(l) <= uint32(a3-s) {
		goto u
	}
	a4 = m.G0
	h = a4 - 16
	m.G0 = h
	D = l + s
	if uint32(l) <= uint32(D) {
		goto v
	}
	ad = 0
	Fn8633(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = b + 136
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C != aW {
		goto w
	}
	Fn8791(m, l5)
	a = m.M
w:
	Y = 1
	Z = C + Y
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = Z
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+C<<2))) = aV
	if l1 != Y {
		goto x
	}
	if uint32(l2) < uint32(Z) {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a1 == -1 {
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto r
n:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	O = -1
	P = aD + O
	Fn10591(m, b+136, aC+8, 1, P, l4)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q != O {
		bk = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
		*(*int32)(unsafe.Add(a, uint32(l0))) = Q
		goto a
	}
	if v == 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w != aE {
		goto g
	}
	aF = m.G0
	f = aF - 16
	m.G0 = f
	x = 4
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	aG = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	S = R << 1
	if uint32(x) < uint32(S) {
		goto B
	}
	y = x
C:
	T = 4
	Fn11412(m, f+x, R, aG, y, T, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aH != 1 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
E:
	p = Fn12723(m, 48)
	a = m.M
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(P)
	aM = 0
	bo = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bs
	z = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if z != aN {
		goto h
	}
	aO = m.G0
	g = aO - 16
	m.G0 = g
	A = 4
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	aP = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	W = V << 1
	if uint32(A) < uint32(W) {
		goto F
	}
	B = A
G:
	Fn8635(m, g+A, V, aP, B, 8, 72)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aQ != 1 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = w + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aL+w<<2))) = v
	if l12 == 0 {
		goto b
	}
	goto c
B:
	y = S
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = y
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aK
	m.G0 = f + 16
	goto g
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	d = aU + z*72
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = by
	X = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = z + X
	if l12 != 0 {
		goto c
	}
	goto b
F:
	B = W
	goto G
H:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aT
	m.G0 = g + 16
	goto h
y:
	r = Fn12722(m, 5)
	a = m.M
	if r == 0 {
		goto I
	}
	aY = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	c = Fn12722(m, 72)
	a = m.M
	if c == aY {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
K:
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967296
	goto z
J:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if a2 != 0 {
		Fn12726(m, ac)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = ar
	goto d
j:
	ag = 72
	bb = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ax = base.I64_extend_i32_u(az)
	I = bb + H*ag
	J = ac
	ah = H
	ai = l * ag
L:
	base.MemoryCopy(m, b+136, J, int32(72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aj == -1 {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if K != aj {
		goto k
	}
	bc = m.G0
	i = bc - 16
	m.G0 = i
	L = 4
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = ak << 1
	if uint32(L) < uint32(al) {
		goto N
	}
	N = L
O:
	Fn8635(m, i+L, ak, bd, N, 8, 16)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != 1 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bf, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l == 0 {
		ar = s
		goto i
	}
	H = s
	goto j
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	H = ba
	goto j
v:
	E = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	af = ae << 1
	if uint32(D) < uint32(af) {
		goto R
	}
	F = D
S:
	if uint32(F) < uint32(E) {
		goto T
	}
	G = F
U:
	Fn8635(m, h+E, ae, a5, G, 8, 72)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a6 != 1 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	F = af
	goto S
T:
	G = E
	goto U
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a9
	m.G0 = h + 16
	goto Q
W:
	ar = ap
	goto i
l:
	u = 72
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	ao = b + 64
	base.MemoryCopy(m, ao, b+136, u)
	base.MemoryCopy(m, I, ao, u)
	ap = ah + 1
	aq = ai + -72
	if aq != 0 {
		I = I + u
		J = J + u
		ah = ap
		ai = aq
		goto L
	}
	goto W
M:
	t = Fn12723(m, 48)
	a = m.M
	if t == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	an = 1
	goto l
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	am = bi + K<<4
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(am))) = 2
	an = K + 1
	goto l
N:
	N = al
	goto O
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bh
	m.G0 = i + 16
	goto k
}
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, b, R, bZ, b0, b1, b2, D, S, aF, b3, aG, aH, aI, aJ, aK int32
	var aL, b4, T, U, aM, aN, aO, b5, b6, b7, aP, l, b8, b9, aQ, V int32
	var E, W, X, aR, aS, aT, Y, aU, ca, aV, Z, aa, cb, cc, aW, n int32
	var cd, ce, aX, ab, aY, aZ, F, a0, a1, a2, a3, f, G, H, cf, a4 int32
	var cg, ch, x, ac, h, ci, a5, I, J, o, i, cj, ck, a6, a7, cl int32
	var cm, cn, a8, co, a9, ba, cp, cq, p, bb, bc, cr, cs, ct, y, z int32
	var g, c, q, cu, bd, cv, cw, A, ad, j, cx, be, K, L, r, k int32
	var cy, cz, bf, bg, cA, cB, cC, bh, cD, bi, bj, cE, cF, s, bk, bl int32
	var cG, cH, cI, B, C, d, t, ae, af, ag, ah, bm, bn, bo, bp, bq int32
	var N, br, ai, aj, ak, bs, bt, bu, bv, bw, al, am, an, ao, ap, bx int32
	var by, bz, bA, bB, O, bC, aq, ar, as, at, bD, bE, bF, bG, bH, P int32
	var bI, au, av, aw, bJ, bK, bL, bM, bN, ax, ay, az, aA, aB, bO, bP int32
	var bQ, bR, bS, Q, bT, e, bU, cJ, aC, cK, u, cL, v, cM, w, aD int32
	var bV, cN, cO, cP, bW, bX, aE, cQ, cR int32
	_, _ = b3, cQ
	bY = m.G0
	b = bY - 144
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	if R <= -1 {
		goto z
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = R + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if b0 == bZ {
		goto A
	}
	b1 = 0
	b2 = m.G0
	D = b2 - 16
	m.G0 = D
	S = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if S == 1 {
		goto B
	}
	aF = S
C:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(aF)
	if S != 1 {
		goto h
	}
	b3 = 0
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	aH = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(aG)
	if aG == aH {
		goto D
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[147]))
	if aJ == aI {
		goto E
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[148]))
	b4 = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, _consts[149])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[147])) = aK
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(aK)
	T = aI
F:
	U = *(*int32)(unsafe.Add(a, uint32(aL+T)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aN
	if aN != 0 {
		goto l
	}
	Fn2144(m, U)
	a = m.M
l:
	aO = T + 4
	if aJ<<2 != aO {
		T = aO
		goto F
	}
	if b4 == 0 {
		goto h
	}
	Fn12725(m, aL)
	a = m.M
h:
	m.G0 = D + 16
A:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if b6 == 3 {
		aQ = 20514352
		goto G
	}
	b7 = m.G0
	aP = 16
	l = b7 - aP
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	Fn8573(m, b+104, 20514312, 4602, 19579843, 3, l+4)
	a = m.M
	m.G0 = l + aP
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aQ = b9
G:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == E {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto I
	}
	X = V
J:
	if X != E {
		goto K
	}
	aa = 1
n:
	if aa != 0 {
		goto m
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if cb == 3 {
		aX = 20514352
		goto L
	}
	cc = m.G0
	aW = 16
	n = cc - aW
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	Fn8573(m, b+104, 20514312, 4602, 19579843, 3, n+4)
	a = m.M
	m.G0 = n + aW
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cd != 0 {
		goto M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aX = ce
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aZ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ + 1
O:
	F = Fn12723(m, 8)
	a = m.M
	if F == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	Fn8641(m, b+32, 19938634, 5, b+72)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[151]))
	if a2 < 1073741824 {
		goto Q
	}
R:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cM == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == 0 {
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if bV == 0 {
		goto T
	}
	m.T0[bV].(func(*base.Module, int32))(m, aD)
	a = m.M
T:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cN != 0 {
		Fn12726(m, aD)
		a = m.M
	}
a:
	aE = 20199428
o:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cR + -1
	m.G0 = b + 144
	return aE
Q:
	*(*int32)(unsafe.Add(a, _consts[151])) = a2 + 1
	goto R
P:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cL = m.G0
	v = cL - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(v))) = 19579843
	Fn11408(m, b+112)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(v)
	Fn8594(m, 16963262, v+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cK = m.G0
	u = cK - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(u))) = 19579843
	Fn11408(m, b+112)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(u)
	Fn8594(m, 16963262, u+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cJ = m.G0
	aC = cJ - 16
	m.G0 = aC
	if R != -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aC+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aF = b1
	goto C
E:
	b5 = 0
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(b5)
	goto h
D:
	Fn10203(m, D+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(l2) < 6 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741824 <= a3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = a3 + 1
	goto a
i:
	aa = Z
	goto n
I:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aT < 1 {
		Z = aS
		goto i
	}
	Y = W + 16
	aU = aT
W:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ca == E {
		goto X
	}
	aV = aU + -1
	if aV == 0 {
		Z = aS
		goto i
	}
	Y = Y + 4
	aU = aV
	goto W
Y:
	Z = base.B2i32(E == 20217688)
	goto i
K:
	aR = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if aR != 0 {
		X = aR
		goto J
	}
	goto Y
X:
	aa = 1
	goto n
V:
	f = l0 + 8
	G = 24
	H = 20
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if cf != 1 {
		y = G
		z = H
		goto d
	}
	a4 = b + 16
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg != 1 {
		goto Z
	}
	a5 = l0 + 12
aa:
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	J = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(o) < uint32(i) {
		goto e
	}
	if uint32(I) < uint32(o) {
		goto e
	}
	if i == I {
		goto p
	}
	if i == 0 {
		goto ab
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(J+i))))
	if cj <= -65 {
		goto e
	}
ab:
	if o == I {
		goto p
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(J+o))))
	if ck <= -65 {
		goto e
	}
p:
	a6 = o - i
	a7 = J + i
ac:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a4))) = a7
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cl != 1 {
		y = 24
		z = 20
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn != 47 {
		y = 24
		z = 20
		goto d
	}
	a8 = 76
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if co == 3 {
		y = 80
		z = a8
		goto d
	}
	a9 = 80
	ba = l0 + a9
	cp = 0
	cq = m.G0
	p = cq - 16
	m.G0 = p
	bb = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cp
	bc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0 + 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+12)))
	if cr == 3 {
		goto ad
	}
	Fn9157(m, ba, p+4)
	a = m.M
q:
	m.G0 = p + 16
	y = a9
	z = a8
d:
	g = l1 + 8
	c = *(*int32)(unsafe.Add(a, uint32(f+y)))
	q = *(*int32)(unsafe.Add(a, uint32(f+z)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if cu != 1 {
		B = G
		C = H
		goto f
	}
	bd = b + 8
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if cv != 1 {
		goto ae
	}
	be = l1 + 12
af:
	K = *(*int32)(unsafe.Add(a, uint32(g)+24))
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if uint32(r) < uint32(k) {
		goto g
	}
	if uint32(K) < uint32(r) {
		goto g
	}
	if k == K {
		goto r
	}
	if k == 0 {
		goto ag
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(L+k))))
	if cy <= -65 {
		goto g
	}
ag:
	if r == K {
		goto r
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(L+r))))
	if cz <= -65 {
		goto g
	}
r:
	bf = r - k
	bg = L + k
ah:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA != 1 {
		B = G
		C = H
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if cC != 47 {
		B = G
		C = H
		goto f
	}
	bh = 76
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if cD == 3 {
		B = 80
		C = bh
		goto f
	}
	bi = 80
	bj = l1 + bi
	cE = 0
	cF = m.G0
	s = cF - 16
	m.G0 = s
	bk = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cE
	bl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1 + 8
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+12)))
	if cG == 3 {
		goto ai
	}
	Fn9157(m, bj, s+4)
	a = m.M
s:
	m.G0 = s + 16
	B = bi
	C = bh
f:
	d = *(*int32)(unsafe.Add(a, uint32(g+B)))
	t = *(*int32)(unsafe.Add(a, uint32(g+C)))
	switch l2 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	}
	if uint32(c) < uint32(d) {
		goto ao
	}
	ae = d
ap:
	af = 0
	if ae == af {
		N = af
		goto t
	}
	ag = q
	ah = t
	bm = ae
aq:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bn != bo {
		goto ar
	}
	bp = 1
	bq = bm + -1
	if bq != 0 {
		ag = ag + bp
		ah = ah + bp
		bm = bq
		goto aq
	}
	N = af
t:
	if N != 0 {
		goto as
	}
	br = c - d
at:
	if br < 0 {
		goto b
	}
	e = 20150632
c:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		aE = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
	aE = e
	goto o
e:
	Fn8634(m, J, I, i, o, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch != 0 {
		a5 = l0 + 20
		goto aa
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if h == 0 {
		goto j
	}
	if uint32(h) < uint32(x) {
		goto au
	}
	if x == h {
		goto j
	}
av:
	Fn8634(m, ac, x, h, x, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a6 = x - h
	a7 = ac + h
	goto ac
au:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(ac+h))))
	if ci < -64 {
		goto av
	}
	goto j
ad:
	Fn4273(m, bc)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bb
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if ct == cs {
		goto q
	}
	Fn8563(m)
	a = m.M
	goto q
g:
	Fn8634(m, L, K, k, r, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cw != 0 {
		be = l1 + 20
		goto af
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if j == 0 {
		goto k
	}
	if uint32(j) < uint32(A) {
		goto aw
	}
	if A == j {
		goto k
	}
ax:
	Fn8634(m, ad, A, j, A, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = A - j
	bg = ad + j
	goto ah
aw:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if cx < -64 {
		goto ax
	}
	goto k
ai:
	Fn4273(m, bl)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bk
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if cI == cH {
		goto s
	}
	Fn8563(m)
	a = m.M
	goto s
b:
	e = 20150616
	goto c
aj:
	if uint32(c) < uint32(d) {
		goto ay
	}
	ay = d
az:
	az = 0
	if ay == az {
		Q = az
		goto u
	}
	aA = q
	aB = t
	bO = ay
aA:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bP != bQ {
		goto aB
	}
	bR = 1
	bS = bO + -1
	if bS != 0 {
		aA = aA + bR
		aB = aB + bR
		bO = bS
		goto aA
	}
	Q = az
u:
	if Q != 0 {
		goto aC
	}
	bT = c - d
aD:
	if bT <= 0 {
		goto b
	}
	e = 20150632
	goto c
aE:
	au = 0
	if c == au {
		ax = au
		goto v
	}
	av = q
	aw = t
	bJ = c
aF:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bK != bL {
		goto aG
	}
	bM = 1
	bN = bJ + -1
	if bN != 0 {
		av = av + bM
		aw = aw + bM
		bJ = bN
		goto aF
	}
	ax = au
v:
	if ax == 0 {
		goto b
	}
	e = 20150632
	goto c
an:
	if uint32(c) < uint32(d) {
		goto aH
	}
	aq = d
aI:
	ar = 0
	if aq == ar {
		P = ar
		goto w
	}
	as = q
	at = t
	bD = aq
aJ:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bE != bF {
		goto aK
	}
	bG = 1
	bH = bD + -1
	if bH != 0 {
		as = as + bG
		at = at + bG
		bD = bH
		goto aJ
	}
	P = ar
w:
	if P != 0 {
		goto aL
	}
	bI = c - d
aM:
	if -1 < bI {
		goto b
	}
	e = 20150632
	goto c
am:
	if uint32(c) < uint32(d) {
		goto aN
	}
	am = d
aO:
	an = 0
	if am == an {
		O = an
		goto x
	}
	ao = q
	ap = t
	bx = am
aP:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if by != bz {
		goto aQ
	}
	bA = 1
	bB = bx + -1
	if bB != 0 {
		ao = ao + bA
		ap = ap + bA
		bx = bB
		goto aP
	}
	O = an
x:
	if O != 0 {
		goto aR
	}
	bC = c - d
aS:
	if 0 < bC {
		goto b
	}
	e = 20150632
	goto c
al:
	if c != d {
		goto b
	}
	ai = 0
	if c == ai {
		al = ai
		goto y
	}
	aj = q
	ak = t
	bs = c
aT:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bt != bu {
		goto aU
	}
	bv = 1
	bw = bs + -1
	if bw != 0 {
		aj = aj + bv
		ak = ak + bv
		bs = bw
		goto aT
	}
	al = ai
y:
	if al != 0 {
		goto b
	}
	e = 20150632
	goto c
ak:
	if c == d {
		goto aE
	}
	e = 20150632
	goto c
ao:
	ae = c
	goto ap
ar:
	N = bn - bo
	goto t
as:
	br = N
	goto at
aU:
	al = bt - bu
	goto y
aN:
	am = c
	goto aO
aQ:
	O = by - bz
	goto x
aR:
	bC = O
	goto aS
aH:
	aq = c
	goto aI
aK:
	P = bE - bF
	goto w
aL:
	bI = P
	goto aM
aG:
	ax = bK - bL
	goto v
ay:
	ay = c
	goto az
aB:
	Q = bP - bQ
	goto u
aC:
	bT = Q
	goto aD
U:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[94]))
	if !(cO < cP) {
		Fn8601(m, w)
		a = m.M
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
}
