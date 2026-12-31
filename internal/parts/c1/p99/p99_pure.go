//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98"
	"unsafe"
)

func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cA, b, aS, U, aT, aj, aU, ak, aV, al, aW, am, cB, cC, an int32
	var aX, ao, aY, ap, aZ, V, cD, cE, cF, aq, cG, cH, a0, a1, ar, as int32
	var cI, at, au, t, u, cJ, cK, cL, cM, a2, cN, B, c, C, cO, D int32
	var cP, cQ, v, a3, a4, a5, a6, cR, cS, w, a7, a8, a9, ba, cT, cU int32
	var x, bb, bc, bd, be, W, cV, cW, bf, cX, av, cY, E, bg, bh, cZ int32
	var c0, c1, bi, p, bj, bk, bl, bm, bn, bo, c2, aw, c3, F, bp, bq int32
	var c4, c5, c6, br, q, ax, bs, bt, bu, c7, r, c8, bv, c9, G, ay int32
	var bw, az, bx, by, bz, bA, H, bB, aA, aB, aC, da, db, aD, bC, dc int32
	var dd, de, df, aE, bD, bE, dg, aF, dh, I, bF, bG, di, dj, dk, bH int32
	var s, dl, bI, bJ, bK, bL, dm, dn, do, dp, y, bM, bN, l, bO, bP int32
	var dq, dr, J, bQ, X, bR, ds, h, dt, bS, du, aG, dv, bT, i, dw int32
	var dx, dy, dz, dA, Y, bU, bV, dB, K, aH, bW, aI, bX, bY, bZ, b0 int32
	var L, b1, aJ, aK, aL, dC, dD, aM, b2, dE, dF, N, b3, dG, dH, O int32
	var b4, Z, b5, b6, dI, aN, dJ, P, b7, b8, dK, dL, dM, b9, f, ca int32
	var cb, cc, cd, dN, dO, dP, dQ, z, ce, cf, cg, ch, dR, aO, dS, Q int32
	var ci, cj, dT, dU, dV, ck, j, k, n, o, g, cl, dW, aP, aQ, aa int32
	var ab, cm, e, d, ac, cn, co, ad, cp, cq, ae, cr, cs, R, af, dX int32
	var dY, dZ, ag, ct, cu, ah, cv, cw, ai, cx, cy, cz, S, T int32
	var d0, d1 int64
	var A float64
	_, _ = cF, dZ
	aR = 0
	cA = m.G0
	b = cA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aS = m.G1
	d0 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == aR {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
		goto w
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 60969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 29282
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+107209, b)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	cz = m.G1
	Fn277(m, cz+60965, 689, cz+2009)
	a = m.M
	S = 0
	T = b
i:
	m.G0 = T + 96
	return S
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 60969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+107209, b+32)
	a = m.M
	goto g
ac:
	R = u + 2
	goto e
ad:
	R = u + 3
	goto e
ae:
	R = l2 + as
	goto e
j:
	cN = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	if cO == 0 {
		goto k
	}
	D = 696
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[3])))
	v = Fn259(m, cQ)
	a = m.M
	if v == 0 {
		goto p
	}
	a3 = 0
	a4 = m.Env.PySequence_Contains(m, v, C)
	a = m.M
	if a4 < a3 {
		n = v
		o = D
		g = a3
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if a4 == 1 {
		goto k
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[4])))
	w = Fn259(m, cS)
	a = m.M
	if w == 0 {
		goto p
	}
	a7 = 0
	a8 = Fn440(m, C, w)
	a = m.M
	if a8 < a7 {
		n = w
		o = D
		g = a7
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if a8 != 0 {
		goto k
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[5])))
	x = Fn259(m, cU)
	a = m.M
	if x == 0 {
		goto p
	}
	bb = 0
	bc = Fn440(m, C, x)
	a = m.M
	if bc < bb {
		n = x
		o = D
		g = bb
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bc != 0 {
		goto k
	}
	W = 0
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Fn265(m, cW, W, W, W)
	a = m.M
	j = W
	k = D
b:
	n = j
	o = k
	g = 0
d:
	Fn236(m, n)
	a = m.M
	cl = m.G1
	Fn277(m, cl+60965, o, cl+2009)
	a = m.M
	if g != 0 {
		goto af
	}
	e = 0
	d = b
a:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ac == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ad == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ae == 0 {
		S = e
		T = d
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		S = e
		T = d
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		S = e
		T = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = e
	T = d
	goto i
C:
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		au = l2
		goto ag
	}
	ar = b + 80 + l2<<2
	as = 0
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cI == 0 {
		goto ae
	}
	at = as + 1
	if a1^at != 3 {
		ar = ar + 4
		as = at
		goto ah
	}
	au = l2 + at
ag:
	if uint32(l2) < 3 {
		goto j
	}
	t = b + 80 + au<<2
	u = au
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cJ == 0 {
		R = u
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cK != 0 {
		goto aj
	}
	R = u + 1
	goto e
Z:
	aq = 0
	cG = m.G1
	cH = Fn411(m, l3, aT, b+64, aq, b+80, l2, U, cG+60969, aq)
	a = m.M
	if cH < aq {
		goto g
	}
	goto C
w:
	if l2 != 3 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto j
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = 0
	cB = m.G1
	cC = Fn411(m, l3, aT, b+64, am, b+80, l2, U, cB+60969, am)
	a = m.M
	if cC < am {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto C
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto x
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto y
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cL == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cM == 0 {
		goto ad
	}
	a2 = u + 4
	if a2 != 3 {
		t = t + 16
		u = a2
		goto ai
	}
	goto j
D:
	if 1073741823 < aQ {
		e = aa
		d = ab
		goto a
	}
	cm = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cm
	if cm != 0 {
		e = aa
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = aa
	d = ab
	goto a
p:
	j = 0
	k = D
	goto b
k:
	bf = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	cY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cX, av, cY)
	a = m.M
	if E == 0 {
		goto aq
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		p = E
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
	p = E
E:
	bj = 0
	bk = Fn440(m, C, p)
	a = m.M
	if bj <= bk {
		goto ar
	}
	n = p
	o = 698
	g = bj
	goto d
F:
	j = 0
	k = 698
	goto b
aq:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto as
	}
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bh, c0)
	a = m.M
	if c1 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bi = Fn278(m, av)
	a = m.M
	if bi == 0 {
		goto F
	}
	p = bi
	goto E
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	if bk == 0 {
		goto at
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		e = c
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	e = c
	d = b
	goto a
at:
	bo = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aw, c3)
	a = m.M
	if F == 0 {
		goto au
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		q = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
	q = F
H:
	ax = 0
	bs = Fn440(m, C, q)
	a = m.M
	if ax <= bs {
		goto av
	}
	n = q
	o = 700
	g = ax
	goto d
I:
	j = 0
	k = 700
	goto b
au:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aw
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bq, c5)
	a = m.M
	if c6 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	br = Fn278(m, aw)
	a = m.M
	if br == 0 {
		goto I
	}
	q = br
	goto H
av:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bs == 0 {
		goto ax
	}
	c7 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[7])))
	c8 = m.G5
	if r == c8 {
		goto K
	}
	if r == c {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G27
	if bv != c9 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != ay {
		goto az
	}
	H = int32(uint32(G) >> 3)
aA:
	if H == 0 {
		goto s
	}
	if H == 1 {
		goto aB
	}
	bB = H<<2 + 8
	aA = H
	aB = r + bB
	aC = c + bB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = da - db
	if uint32(aA) < 2 {
		J = aD
		goto L
	}
	bC = -4
	if aD == 0 {
		aA = aA + -1
		aB = aB + bC
		aC = aC + bC
		goto aC
	}
	J = aD
L:
	if J == 0 {
		goto s
	}
	if G&2 != 0 {
		goto aD
	}
	bQ = J
aE:
	X = bQ
t:
	bR = base.B2i32(X < 1)
aF:
	if bR == 0 {
		goto f
	}
s:
	ds = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[8])))
	dt = m.G5
	if h == dt {
		goto M
	}
	if c == h {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G25
	if bS != du {
		goto aG
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(aG) {
		goto aH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_le(A, base.F64_convert_i32_s(dv*(1-aG&3))) != 0 {
		goto c
	}
f:
	ch = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[6])))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[9])))
	dS = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aO, dS)
	a = m.M
	if Q == 0 {
		goto aI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		e = Q
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci + 1
	e = Q
	d = b
	goto a
N:
	j = cg
	k = 702
	goto b
O:
	j = 0
	k = 705
	goto b
aB:
	dq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = dq - dr
	goto L
ax:
	bE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9])))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aF, dh)
	a = m.M
	if I == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		s = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	s = I
P:
	dl = m.G5
	if B != dl {
		goto aK
	}
	l = s
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO <= 1073741823 {
		goto aL
	}
	e = l
	d = b
	goto a
Q:
	bD = 0
	if bD <= aE {
		bR = aE
		goto aF
	}
	cg = bD
	goto N
K:
	de = m.Env.PyObject_RichCompare(m, r, c, int32(1))
	a = m.M
	df = Fn284(m, de)
	a = m.M
	aE = df
	goto Q
ay:
	dc = m.G25
	if bv != dc {
		goto K
	}
	dd = Fn489(m, r, c)
	a = m.M
	aE = dd
	goto Q
az:
	bw = 3
	az = G & bw
	bx = ay & bw
	if !(uint32(az) <= uint32(bx)) {
		X = -1
		goto t
	}
	if !(uint32(bx) <= uint32(az)) {
		X = 1
		goto t
	}
	by = 3
	bz = int32(uint32(G) >> (uint(by) % 32))
	bA = (bz - int32(uint32(ay)>>(uint(by)%32))) * (1 - az)
	if bA != 0 {
		X = bA
		goto t
	}
	H = bz
	goto aA
aJ:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aM
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bG, dj)
	a = m.M
	if dk == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bH = Fn278(m, aF)
	a = m.M
	if bH == 0 {
		goto O
	}
	s = bH
	goto P
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bK == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto R
	}
	dm = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, B, c)
	a = m.M
	y = dm
S:
	if y != 0 {
		goto aN
	}
	n = 0
	o = 707
	g = s
	goto d
R:
	if bJ == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if dn != 0 {
		do = Fn430(m, B, c)
		a = m.M
		y = do
		goto S
	}
aO:
	dp = Fn431(m, B, c)
	a = m.M
	y = dp
	goto S
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		l = y
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		l = y
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = y
	goto u
aL:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	aP = l
	aQ = bP
	aa = l
	ab = b
	goto D
aD:
	bQ = 0 - J
	goto aE
c:
	b6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[6])))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aN, dJ)
	a = m.M
	if P == 0 {
		goto aP
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		f = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b7 + 1
	f = P
T:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if cc == 0 {
		goto U
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto U
	}
	dN = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	z = dN
V:
	if z != 0 {
		goto aQ
	}
	n = f
	o = 703
	g = ax
	goto d
W:
	if b5 == 0 {
		goto f
	}
	goto c
l:
	b5 = base.B2i32(Z < 1)
	goto W
v:
	if O == 0 {
		goto c
	}
	if K&2 != 0 {
		goto aR
	}
	b4 = O
aS:
	Z = b4
	goto l
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = dG - dH
	goto v
m:
	b3 = 0
	if N < b3 {
		cg = b3
		goto N
	}
	b5 = N
	goto W
M:
	dE = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	dF = Fn284(m, dE)
	a = m.M
	N = dF
	goto m
aG:
	dB = m.G27
	if bS != dB {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K != aH {
		goto aU
	}
	L = int32(uint32(K) >> 3)
aV:
	if L == 0 {
		goto c
	}
	if L == 1 {
		goto aT
	}
	b1 = L<<2 + 8
	aJ = L
	aK = c + b1
	aL = h + b1
aW:
	dC = *(*int32)(unsafe.Add(a, uint32(aK)))
	dD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dC - dD
	if uint32(aJ) < 2 {
		O = aM
		goto v
	}
	b2 = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + b2
		aL = aL + b2
		goto aW
	}
	O = aM
	goto v
aH:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto aX
	}
	if base.F64_le(A, float64(0)) == 0 {
		goto f
	}
	goto c
aX:
	bT = aG & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto aY
	}
	if 1 < uint32(bT) {
		goto f
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		goto c
	}
aZ:
	i = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	if i != 0 {
		goto a0
	}
	j = 0
	k = 702
	goto b
aY:
	if bT == 0 {
		goto c
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto aZ
a0:
	dw = m.G26
	if i == dw {
		goto X
	}
	dx = m.G14
	if i == dx {
		goto X
	}
	dy = m.G5
	if i != dy {
		goto a1
	}
X:
	dz = m.G26
	Y = base.B2i32(i == dz)
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		N = Y
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		N = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	N = Y
	goto m
a1:
	dA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Y = dA
	goto a2
aU:
	bW = 3
	aI = K & bW
	bX = aH & bW
	if !(uint32(aI) <= uint32(bX)) {
		Z = -1
		goto l
	}
	if !(uint32(bX) <= uint32(aI)) {
		Z = 1
		goto l
	}
	bY = 3
	bZ = int32(uint32(K) >> (uint(bY) % 32))
	b0 = (bZ - int32(uint32(aH)>>(uint(bY)%32))) * (1 - aI)
	if b0 != 0 {
		Z = b0
		goto l
	}
	L = bZ
	goto aV
aR:
	b4 = 0 - O
	goto aS
Y:
	j = 0
	k = 703
	goto b
aP:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto a3
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, b8, dL)
	a = m.M
	if dM == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	b9 = Fn278(m, aN)
	a = m.M
	if b9 == 0 {
		goto Y
	}
	f = b9
	goto T
U:
	if cb == 0 {
		goto a4
	}
	dO = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if dO != 0 {
		dP = Fn430(m, f, c)
		a = m.M
		z = dP
		goto V
	}
a4:
	dQ = Fn431(m, f, c)
	a = m.M
	z = dQ
	goto V
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		e = z
		d = b
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		e = z
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = z
	d = b
	goto a
aI:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a5
	}
	dT = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, cj, dU)
	a = m.M
	if dV == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ck = Fn278(m, aO)
	a = m.M
	if ck != 0 {
		e = ck
		d = b
		goto a
	}
a6:
	j = 0
	k = 704
	goto b
af:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = g
	aQ = dW
	aa = 0
	ab = b
	goto D
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, am, cn, Z, aa, an, ab, ao, co, cp, ap, cq, aq, cr, ar int32
	var ac, cs, Q, ct, cu, cv, R, as, at, S, au, ad, ae, av, cw, aw int32
	var cx, ax, r, c, ay, e, z, cy, az, aA, aB, cz, cA, cB, T, aC int32
	var aD, aE, cC, af, aF, cD, cE, aG, cF, cG, cH, aH, cI, aI, cJ, cK int32
	var ag, cL, cM, aJ, cN, aK, cO, f, cP, aL, cQ, aM, cR, cS, l, cT int32
	var aN, cU, aO, cV, cW, v, U, ah, aP, aQ, aR, A, aS, aT, aU, aV int32
	var aW, aX, cX, aY, cY, aZ, cZ, c0, g, c1, a0, c2, a1, c3, c4, n int32
	var a2, a3, a4, a5, c5, c6, c7, c8, s, a6, a7, a8, a9, ba, bb, bc int32
	var c9, bd, da, be, db, dc, h, dd, bf, de, bg, df, dg, o, bh, bi int32
	var bj, bk, dh, di, dj, dk, i, bl, bm, bn, bo, bp, V, bq, dl, dm int32
	var br, dn, ai, do, J, bs, bt, dp, dq, dr, bu, p, ds, bv, dt, bw int32
	var du, dv, q, bx, by, dw, dx, aj, ak, bz, bA, bB, bC, B, bD, K int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, dy, bM, dz, bN, dA, dB, d, bO int32
	var dC, dD, C, al, bP, bQ, bR, dE, dF, dG, dH, dI, dJ, dK, dL, bS int32
	var bT, dM, D, t, bU, bV, dN, bW, dO, bX, dP, dQ, bY, bZ, b0, b1 int32
	var b2, b3, b4, w, u, x, y, b5, b6, E, F, G, b7, b8, L, N int32
	var H, I, b9, ca, j, k, cb, O, W, cc, cd, ce, cf, X, cg, ch int32
	var Y, ci, cj, P int32
	var dR, dS, dT, ck, cl int64
	var dU float64
	_, _, _ = cv, cy, cB
	cm = m.G0
	b = cm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dR
	if l3 == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto k
	}
	if Z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 51642
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	az = z + 7868
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto Z
	}
	aA = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto ab
	}
	aB = z + 29282
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, z+107209, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	aE = m.G1
	Fn1193(m, aE+51611, 475, aE+2429)
	a = m.M
	P = 0
f:
	m.G0 = b + 80
	return P
t:
	if e == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto u
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		P = O
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		P = O
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		P = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = O
	goto f
a:
	cb = m.G1
	Fn1193(m, cb+51611, k, cb+2429)
	a = m.M
	O = 0
	W = j
	goto t
ad:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[13])))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		aG = af
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[13])))
	aG = cE
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG
	cG = m.G5
	if r != cG {
		f = r
		goto c
	}
	cH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[14])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aI == 0 {
		goto af
	}
	cJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	ag = cJ
ag:
	cL = m.G5
	if ag != 0 {
		goto ah
	}
	j = cL
	k = 484
	goto a
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
ai:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto ad
	}
	j = r
	k = 482
	goto a
q:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto v
	case 1:
		goto aj
	default:
		goto W
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
r:
	co = m.G1
	cp = Fn1234(m, l3, l1+l2<<2, b+56, b+72, l2, Z, co+51642)
	a = m.M
	if cp < 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ac = ap
		goto ak
	}
	cq = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aq {
		goto al
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aq + 1
al:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ac = ar
ak:
	if l2 != 0 {
		r = ac
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cs != 0 {
		r = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 51642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107829
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Q+107209, b+32)
	a = m.M
	goto k
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ao + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto r
V:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto s
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ad != 0 {
		r = ad
		goto g
	}
	cw = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aw {
		goto ap
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aw + 1
ap:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	r = ax
	goto g
aj:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	ad = S
	goto v
X:
	az = z + 8549
	goto Y
Z:
	aA = 1
	goto aa
ab:
	aB = z + 107829
	goto ac
c:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[15])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto ar
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	l = cR
as:
	if l != 0 {
		goto at
	}
	j = f
	k = 486
	goto a
af:
	cK = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	ag = cK
	goto ag
ah:
	cM = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aJ {
		goto w
	}
	cN = m.G5
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = aK
	if aK != 0 {
		goto w
	}
	cO = m.G5
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
w:
	f = ag
	goto c
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		j = f
		k = I
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		j = f
		k = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = f
	k = I
	goto a
i:
	if L == 0 {
		j = f
		k = N
		goto a
	}
	H = L
	I = N
	goto h
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		L = F
		N = G
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	if b8 != 0 {
		L = F
		N = G
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	L = F
	N = G
	goto i
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if w == 0 {
		L = x
		N = y
		goto i
	}
	E = w
	F = x
	G = y
	goto j
au:
	w = b2
	u = b3
	x = 0
	y = b4
	goto b
ar:
	cS = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	l = cS
	goto as
at:
	cT = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[16])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aO == 0 {
		goto av
	}
	cV = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	v = cV
aw:
	U = 486
	ah = 0
	if v != 0 {
		goto ax
	}
	w = 0
	u = l
	x = ah
	y = U
	goto b
av:
	cW = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	v = cW
	goto aw
ax:
	aP = m.Env.PyObject_Size(m, v)
	a = m.M
	if aP == -1 {
		w = v
		u = l
		x = ah
		y = U
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	A = m.Env.PyLong_FromSsize_t(m, aP)
	a = m.M
	if A == 0 {
		w = 0
		u = l
		x = ah
		y = U
		goto b
	}
	aS = 0
	aT = Fn1263(m, l, A)
	a = m.M
	if aT < aS {
		w = A
		u = l
		x = aS
		y = U
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if aT == 0 {
		goto B
	}
	cX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[16])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aZ == 0 {
		goto ay
	}
	cZ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	g = cZ
az:
	if g != 0 {
		goto aA
	}
	j = f
	k = 487
	goto a
C:
	goto au
D:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	dy = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[15])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bN == 0 {
		goto aB
	}
	dA = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	d = dA
aC:
	if d != 0 {
		goto aD
	}
	j = f
	k = 491
	goto a
B:
	br = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[17])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ai, do)
	a = m.M
	if J == 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		p = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bs + 1
	p = J
F:
	ds = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[19])))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bw == 0 {
		goto aF
	}
	du = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, p, bv)
	a = m.M
	q = du
aG:
	if q != 0 {
		goto aH
	}
	H = p
	I = 493
	goto h
ay:
	c0 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	g = c0
	goto az
aA:
	c1 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[15])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if a1 == 0 {
		goto aI
	}
	c3 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	n = c3
aJ:
	if n != 0 {
		goto aK
	}
	E = g
	F = 0
	G = 487
	goto j
aI:
	c4 = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	n = c4
	goto aJ
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if a4 == 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto G
	}
	c5 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	s = c5
H:
	if s != 0 {
		goto aL
	}
	b2 = g
	b3 = n
	b4 = 487
	goto C
G:
	if a3 == 0 {
		goto aM
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if c6 != 0 {
		c7 = Fn1275(m, g, n)
		a = m.M
		s = c7
		goto H
	}
aM:
	c8 = Fn1276(m, g, n)
	a = m.M
	s = c8
	goto H
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	ba = m.Env.PySequence_Contains(m, f, s)
	a = m.M
	if !(0 <= ba) {
		H = s
		I = 487
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if ba == 1 {
		goto B
	}
	c9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if be == 0 {
		goto aN
	}
	db = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	h = db
aO:
	if h != 0 {
		goto aP
	}
	j = f
	k = 490
	goto a
aN:
	dc = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	h = dc
	goto aO
aP:
	dd = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[15])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bg == 0 {
		goto aQ
	}
	df = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	o = df
aR:
	if o != 0 {
		goto aS
	}
	H = h
	I = 490
	goto h
aQ:
	dg = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	o = dg
	goto aR
aS:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bj == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto L
	}
	dh = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, h, o)
	a = m.M
	i = dh
M:
	if i != 0 {
		goto aT
	}
	w = 0
	u = o
	x = h
	y = 490
	goto b
L:
	if bi == 0 {
		goto aU
	}
	di = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if di != 0 {
		dj = Fn1275(m, h, o)
		a = m.M
		i = dj
		goto M
	}
aU:
	dk = Fn1276(m, h, o)
	a = m.M
	i = dk
	goto M
aT:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp <= V {
		goto P
	}
	if V <= bp>>1 {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+V<<2))) = i
	goto D
P:
	dm = m.Env.PyList_Append(m, e, i)
	a = m.M
	if dm != -1 {
		goto D
	}
	E = i
	F = 0
	G = 490
	goto j
o:
	j = f
	k = 493
	goto a
aE:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aW
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bt, dq)
	a = m.M
	if dr == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bu = Fn1199(m, ai)
	a = m.M
	if bu == 0 {
		goto o
	}
	p = bu
	goto F
aF:
	dv = m.Env.PyObject_GetAttr(m, p, bv)
	a = m.M
	q = dv
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto Q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dx = m.G32
	if dw == dx {
		goto aX
	}
	B = 0
	bD = -2147483647
	K = q
	bE = b + 60
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	bF = Fn1200(m, K, bE, bD)
	a = m.M
	if B == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	if bF != 0 {
		O = bF
		W = f
		goto t
	}
	goto o
aX:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
aZ:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	B = ak
	bD = 2
	K = aj
	bE = b + 56
	goto aY
aB:
	dB = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	d = dB
	goto aC
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = m.G27
	dD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[20])))
	if bO != dC {
		goto a1
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al&1 == 0 {
		goto a2
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		t = C
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bP + 1
	t = C
T:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	dN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[15])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bX == 0 {
		goto a3
	}
	dP = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, t)
	a = m.M
	bY = dP
a4:
	bZ = 0
	if bZ <= bY {
		goto a5
	}
	b2 = bZ
	b3 = t
	b4 = 491
	goto C
d:
	if D != 0 {
		t = D
		goto T
	}
	E = d
	F = 0
	G = 491
	goto j
a6:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != 0 {
		goto a7
	}
	bT = bS
a8:
	dM = m.Env.PyLong_FromLong(m, bT+1)
	a = m.M
	D = dM
	goto d
a1:
	dJ = m.G25
	if bO != dJ {
		goto a9
	}
	dU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dK = m.Env.PyFloat_FromDouble(m, base.F64_add(dU, float64(1)))
	a = m.M
	D = dK
	goto d
a2:
	bQ = al & 2
	bR = int32(uint32(al) >> 3)
	if bR == 1 {
		goto a6
	}
	if bR != 2 {
		goto ba
	}
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ck = dS<<30 | dT
	if bQ != 0 {
		goto bb
	}
	cl = ck
bc:
	dE = m.Env.PyLong_FromLongLong(m, cl+1)
	a = m.M
	D = dE
	goto d
ba:
	dF = m.G27
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	D = dI
	goto d
bb:
	cl = 0 - ck
	goto bc
a9:
	dL = m.Env.PyNumber_InPlaceAdd(m, d, C)
	a = m.M
	D = dL
	goto d
a7:
	bT = 0 - bS
	goto a8
a3:
	dQ = m.Env.PyObject_SetAttr(m, c, bW, t)
	a = m.M
	bY = dQ
	goto a4
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, at, b, H, n, I, v, J, w, K, x, L, au, av, y, N int32
	var z, O, A, P, o, aw, ax, ay, az, aA, Q, R, B, C, aB, D int32
	var E, h, i, aC, aD, aE, aF, S, e, f, d, c, T, U, aG, aH int32
	var V, p, W, aI, aJ, aK, X, q, Y, Z, aL, aa, F, ab, ac, ad int32
	var ae, af, j, ag, ah, g, ai, aj, ak, al, k, r, aM, aN, aO, s int32
	var am, an, t, ao, ap, u, aq, ar, as, l int32
	var aP, aQ int64
	_, _ = ay, aO
	G = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == G {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+107209, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	as = m.G1
	Fn2071(m, as+57557, 551, as+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 57621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+107209, b+32)
	a = m.M
	goto b
v:
	k = i + 2
	goto a
w:
	k = i + 3
	goto a
x:
	k = l2 + C
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G11
	if aG != aH {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V <= p {
		goto o
	}
	if p <= V>>1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aI+p<<2))) = c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		g = j
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		g = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
j:
	if f == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == 0 {
		l = g
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		l = g
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
r:
	Q = 3
	R = l2 & Q
	if R == Q {
		E = l2
		goto C
	}
	B = b + 80 + l2<<2
	C = 0
D:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if R^D != 3 {
		B = B + 4
		C = D
		goto D
	}
	E = l2 + D
C:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + E<<2
	i = E
E:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto F
	}
	k = i + 1
	goto a
s:
	az = m.G1
	aA = Fn2161(m, l3, I, b+64, b+80, l2, n, az+57621)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	au = m.G1
	av = Fn2161(m, l3, I, b+64, b+80, l2, n, au+57621)
	a = m.M
	if av < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto w
	}
	S = i + 4
	if S != 3 {
		h = h + 16
		i = S
		goto E
	}
	goto e
i:
	Fn2049(m, c)
	a = m.M
	aa = m.G1
	Fn2071(m, aa+57557, 552, aa+2406)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto j
	}
	j = F
	goto q
o:
	aL = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= aL {
		goto f
	}
	goto i
A:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	X = 0
	q = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), X)
	a = m.M
	if q == X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, cw, b, f, ao, ap, j, aq, ar, cx, ad, ae, as, at, au, cy int32
	var cz, k, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Q, aF, R, cA int32
	var cB, cC, c, w, cD, cE, cF, aG, aH, aI, S, af, cG, cH, cI, aJ int32
	var aK, cJ, cK, l, aL, aM, cL, aN, cM, aO, cN, cO, e, aP, aQ, aR int32
	var aS, i, cP, aT, ag, ah, cQ, cR, aU, cS, cT, cU, cV, aV, T, aW int32
	var aX, aY, aZ, a0, a1, a2, cW, ai, cX, H, a3, a4, cY, cZ, c0, a5 int32
	var n, c1, a6, c2, a7, c3, c4, g, a8, a9, c5, ba, c6, bb, c7, c8 int32
	var o, c9, bc, da, bd, db, dc, A, be, bf, dd, de, aj, ak, bg, bh int32
	var bi, bj, bk, bl, I, B, bm, x, bn, bo, bp, bq, br, bs, df, bt int32
	var dg, bu, dh, di, bv, bw, bx, by, dj, al, dk, J, bz, bA, dl, dm int32
	var dn, bB, p, do, bC, dp, bD, dq, dr, h, bE, bF, ds, bG, dt, bH int32
	var du, dv, q, bI, bJ, dw, bK, dx, bL, dy, dz, C, bM, bN, dA, dB int32
	var am, an, bO, bP, bQ, bR, bS, bT, K, D, bU, y, bV, bW, bX, bY int32
	var bZ, b0, dC, b1, dD, b2, dE, dF, b3, b4, b5, b6, b7, b8, U, V int32
	var b9, ca, s, r, t, u, cb, cc, L, E, N, O, cd, ce, W, X int32
	var Y, cf, cg, F, G, Z, aa, ch, ci, d, cj, P, ab, ck, cl, cm int32
	var cn, co, cp, cq, ac, dG, dH, dI, cr, cs, ct, cu, cv, z int32
	var dJ int64
	_, _ = cC, dI
	v = 0
	cw = m.G0
	b = cw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == v {
		z = v
		goto c
	}
	ao = 1
	if ao < l2 {
		goto R
	}
	ap = ao
S:
	j = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if j != 0 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		z = v
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar == 0 {
		cq = v
		goto k
	}
	z = v
c:
	m.G0 = b + 80
	return z
b:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	cv = m.G1
	Fn2266(m, cv+11932, 470, cv+777)
	a = m.M
	z = v
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 107829
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, ac+107209, b+32)
	a = m.M
	goto b
k:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = cq
	goto c
T:
	cx = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto o
	}
	if l2 == 0 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
U:
	at = 1
	if l2 < at {
		goto W
	}
	au = at
X:
	cy = m.G1
	cz = Fn2356(m, l3, l1+l2<<2, b+64, f, b+60, au, ad, cy+12021, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz < 0 {
		goto Y
	}
	if 0 < l2 {
		c = k
		goto g
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto Z
	}
	aw = l2
	ax = av
aa:
	if k == 0 {
		goto n
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto aa
	}
	aA = ay
Z:
	if uint32(l2+6) < 7 {
		c = k
		goto g
	}
	aB = aA + -1
ab:
	if k == 0 {
		goto n
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto ab
	}
	c = k
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto ac
	}
	cD = m.G1
	cE = m.G6
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+53309)
	a = m.M
	d = 471
a:
	cj = m.G1
	Fn2266(m, cj+11932, d, cj+777)
	a = m.M
	P = 0
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		z = P
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		z = P
		goto c
	}
	cq = P
	goto k
R:
	ap = l2
	goto S
o:
	if l2 < 1 {
		goto ad
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	c = Q
	goto g
W:
	au = l2
	goto X
Y:
	if k == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107829
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, R+107209, b)
	a = m.M
	goto b
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	af = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	if af != cG {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(S+aJ)))
	if aK == 0 {
		goto r
	}
	cJ = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, aH, -2147483646, 0)
	a = m.M
	l = cJ
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if l != 0 {
		goto aj
	}
	d = 471
	goto a
r:
	cK = m.Env.PyObject_VectorcallDict(m, S, aH, int32(-2147483646), int32(0))
	a = m.M
	l = cK
	goto ai
ag:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cH&8 == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aJ = cI
	goto ah
aj:
	cL = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[27])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aO == 0 {
		goto ak
	}
	cN = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, aN)
	a = m.M
	e = cN
al:
	if e != 0 {
		goto am
	}
	aP = 0
	s = aP
	r = l
	t = 471
	u = aP
d:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s != 0 {
		goto an
	}
	F = u
	G = t
e:
	if F == 0 {
		d = G
		goto a
	}
	Z = F
	aa = G
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		d = aa
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		d = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = aa
	goto a
ak:
	cO = m.Env.PyObject_GetAttr(m, l, aN)
	a = m.M
	e = cO
	goto al
u:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		F = W
		G = Y
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		F = W
		G = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = W
	G = Y
	goto e
f:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if N == 0 {
		F = L
		G = O
		goto e
	}
	W = L
	X = N
	Y = O
	goto u
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aS = 0
	i = m.Env.PyDict_Copy(m, f)
	a = m.M
	if i == 0 {
		L = aS
		E = e
		N = 0
		O = 471
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if aT == 0 {
		goto ap
	}
	ag = 471
	ah = 0
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+14230)
	a = m.M
	if cR != 0 {
		s = e
		r = i
		t = ag
		u = ah
		goto d
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, e, j, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		T = aU
		goto x
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		s = e
		r = i
		t = ag
		u = ah
		goto d
	}
	cT = m.G1
	cU = m.G24
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+53462)
	a = m.M
	s = e
	r = i
	t = ag
	u = ah
	goto d
x:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	a2 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ai, cX)
	a = m.M
	if H == 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		n = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a3 + 1
	n = H
B:
	c1 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[30])))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if a7 == 0 {
		goto ar
	}
	c3 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, n, a6)
	a = m.M
	g = c3
as:
	if g != 0 {
		goto at
	}
	L = aS
	E = n
	N = 0
	O = 472
	goto f
ap:
	aV = m.Env.PyObject_Call(m, e, j, i)
	a = m.M
	if aV != 0 {
		T = aV
		goto x
	}
	s = e
	r = i
	t = 471
	u = 0
	goto d
aq:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto C
	}
	cY = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, a4, cZ)
	a = m.M
	if c0 != 0 {
		goto au
	}
	d = 472
	goto a
C:
	a5 = Fn2273(m, ai)
	a = m.M
	if a5 != 0 {
		n = a5
		goto B
	}
	d = 472
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ar:
	c4 = m.Env.PyObject_GetAttr(m, n, a6)
	a = m.M
	g = c4
	goto as
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	c5 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[31])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bb == 0 {
		goto av
	}
	c7 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	o = c7
aw:
	if o != 0 {
		goto ax
	}
	W = 0
	X = g
	Y = 472
	goto u
av:
	c8 = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	o = c8
	goto aw
ax:
	c9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[32])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bd == 0 {
		goto ay
	}
	db = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, o, bc)
	a = m.M
	A = db
az:
	if A != 0 {
		goto aA
	}
	L = 0
	E = o
	N = g
	O = 472
	goto f
ay:
	dc = m.Env.PyObject_GetAttr(m, o, bc)
	a = m.M
	A = dc
	goto az
aA:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = m.G32
	if dd == de {
		goto aB
	}
	bk = -2147483647
	bl = b + 68
	I = g
	B = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bm = 0
	x = Fn2257(m, I, bl, bk, bm)
	a = m.M
	if B == bm {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if x != 0 {
		goto aD
	}
	d = 472
	goto a
aB:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bk = 2
	bl = b + 64
	I = aj
	B = ak
	goto aC
aD:
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[33])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bu == 0 {
		goto aG
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, x)
	a = m.M
	bv = dh
aH:
	if 0 <= bv {
		goto aI
	}
	U = x
	V = 472
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		d = V
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto a
aG:
	di = m.Env.PyObject_SetAttr(m, c, bt, x)
	a = m.M
	bv = di
	goto aH
aI:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	by = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	al = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dj, al, dk)
	a = m.M
	if J == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		p = J
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz + 1
	p = J
J:
	do = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[30])))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bD == 0 {
		goto aL
	}
	dq = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, p, bC)
	a = m.M
	h = dq
aM:
	if h != 0 {
		goto aN
	}
	Z = p
	aa = 473
	goto ao
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto K
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bA, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	d = 473
	goto a
K:
	bB = Fn2273(m, al)
	a = m.M
	if bB != 0 {
		p = bB
		goto J
	}
	d = 473
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aL:
	dr = m.Env.PyObject_GetAttr(m, p, bC)
	a = m.M
	h = dr
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	ds = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bH == 0 {
		goto aP
	}
	du = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	q = du
aQ:
	bI = 473
	bJ = 0
	if q != 0 {
		goto aR
	}
	s = bJ
	r = h
	t = bI
	u = 0
	goto d
aP:
	dv = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	q = dv
	goto aQ
aR:
	dw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[34])))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bL == 0 {
		goto aS
	}
	dy = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, q, bK)
	a = m.M
	C = dy
aT:
	if C == 0 {
		s = bJ
		r = h
		t = bI
		u = q
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = m.G32
	if dA == dB {
		goto aU
	}
	bS = -2147483647
	bT = b + 68
	K = h
	D = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bU = 0
	y = Fn2257(m, K, bT, bS, bU)
	a = m.M
	if D == bU {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if y != 0 {
		goto aW
	}
	d = 473
	goto a
aS:
	dz = m.Env.PyObject_GetAttr(m, q, bK)
	a = m.M
	C = dz
	goto aT
aU:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bP + 1
aY:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bS = 2
	bT = b + 64
	K = am
	D = an
	goto aV
aW:
	dC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[35])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if b2 == 0 {
		goto aZ
	}
	dE = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, b1, y)
	a = m.M
	b3 = dE
a0:
	if 0 <= b3 {
		goto a1
	}
	U = y
	V = 473
	goto aJ
aZ:
	dF = m.Env.PyObject_SetAttr(m, c, b1, y)
	a = m.M
	b3 = dF
	goto a0
a1:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		P = b6
		goto p
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	P = b8
	goto p
an:
	L = u
	E = s
	N = 0
	O = t
	goto f
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, dh, b, a3, aC, aD, a4, aE, a5, aF, a6, aG, di, dj, a7, dk int32
	var a8, dl, a9, V, dm, aH, dn, W, ba, aI, aJ, bb, aK, bc, do, bd int32
	var dp, be, F, dq, bf, bg, dr, ds, dt, q, j, X, B, aL, du, dv int32
	var C, bh, bi, bj, bk, dw, bl, dx, bm, dy, dz, h, bn, dA, dB, bo int32
	var bp, bq, br, bs, Y, bt, dC, bu, dD, aM, Z, aa, ab, bv, ac, c int32
	var G, bw, f, r, g, dE, dF, bx, dG, aN, by, aO, bz, bA, aP, aQ int32
	var bB, bC, dH, dI, dJ, aR, bD, bE, bF, d, bG, bH, dK, dL, bI, bJ int32
	var ad, bK, dM, bL, aS, bM, bN, H, dN, dO, dP, dQ, bO, bP, bQ, dR int32
	var dS, dT, ae, bR, aT, bS, bT, aU, bU, I, J, bV, bW, i, bX, bY int32
	var dU, aV, p, K, dV, dW, bZ, b0, b1, b2, b3, e, n, b4, b5, b6 int32
	var b7, b8, b9, dX, dY, D, ca, cb, cc, cd, ce, cf, dZ, cg, d0, ch int32
	var d1, d2, k, ci, cj, d3, d4, ck, cl, cm, aW, cn, co, cp, cq, cr int32
	var aX, aY, cs, ct, cu, cv, cw, cx, d5, cy, cz, d6, d7, d8, o, s int32
	var t, u, v, cA, cB, cC, cD, cE, cF, cG, cH, L, N, O, P, Q int32
	var R, S, af, ag, ah, ai, aj, ak, al, cI, cJ, w, am, x, an, ao int32
	var y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, at, cX, cY, E, l, z, A, cZ, c0, c1 int32
	var c2, au, c3, c4, av, c5, c6, aw, c7, c8, c9, ax, d9, ea, eb, ay int32
	var da, db, az, dc, dd, aA, de, df, dg, T, U int32
	var ec, ed int64
	_, _, _, _, _, _ = dq, dt, dQ, dT, d8, eb
	aB = 0
	dh = m.G0
	b = dh - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	if l3 == aB {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29282
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	bf = F + 7868
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 2 {
		goto ab
	}
	bg = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, F+107209, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dg = m.G1
	Fn2591(m, dg+13483, 506, dg+2886)
	a = m.M
	T = b
	U = 0
d:
	m.G0 = T + 144
	return U
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ay == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29282
	d9 = m.G16
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ax+107209, b+80)
	a = m.M
	goto g
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 2
B:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	C = m.Env.PyObject_VectorcallMethod(m, dv, b+112, int32(-2147483647), aL)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if C != 0 {
		goto ad
	}
	cQ = j
	cR = 512
ae:
	cS = aL
	cT = cQ
	cU = cR
	cV = 0
af:
	cW = m.G1
	Fn2591(m, cW+13483, cU, cW+2886)
	a = m.M
	aZ = cS
	a0 = cT
	a1 = 0
	a2 = cV
ag:
	if aZ == 0 {
		E = a0
		l = b
		z = a1
		A = a2
		goto j
	}
	ap = aZ
	aq = a0
	ar = b
	as = a1
	at = a2
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = aq
	l = ar
	z = as
	A = at
j:
	if A == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	au = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if au == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if av == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if aw == 0 {
		T = l
		U = z
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		T = l
		U = z
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		T = l
		U = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = l
	U = z
	goto d
w:
	switch l2 + -2 {
	case 0:
		aI = aB
		goto E
	case 1:
		goto ai
	default:
		goto Y
	}
x:
	aG = 0
	di = m.G1
	dj = Fn2694(m, l3, l1+l2<<2, b+112, aG, b+128, l2, aC, di+13583, aG)
	a = m.M
	if dj < aG {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		V = a7
		goto aj
	}
	dk = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto ak
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
ak:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	V = a9
aj:
	if 1 < uint32(l2) {
		q = V
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if dm == 0 {
		c9 = l2
		goto A
	}
	aH = l2 + 1
	if aH == 2 {
		q = V
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+128+aH<<2)))
	if dn == 0 {
		c9 = aH
		goto A
	}
	q = V
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	goto y
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	goto z
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	if aI != 0 {
		q = aI
		goto b
	}
	do = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bd {
		goto aq
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bd + 1
aq:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	q = be
	goto b
ai:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aI = W
	goto E
Z:
	bf = F + 8549
	goto aa
ab:
	bg = 2
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dw = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bm == 0 {
		goto as
	}
	dy = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, B, bl)
	a = m.M
	h = dy
at:
	if h != 0 {
		goto au
	}
	cQ = C
	cR = 513
	goto ae
as:
	dz = m.Env.PyObject_GetAttr(m, B, bl)
	a = m.M
	h = dz
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G11
	if bn == dA {
		goto av
	}
	dB = m.G13
	if bn != dB {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo <= 1073741823 {
		goto ax
	}
	ac = 0
	c = h
	G = 0
n:
	bw = 0
	f = bw
	r = ac
	g = bw
ay:
	if G != 0 {
		goto az
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE != dF {
		goto aA
	}
	if bx <= r {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dG+r<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if by < 1073741824 {
		bA = by
		aP = aN
		goto G
	}
	aQ = aN
H:
	d = aQ
	bG = r + 1
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G13
	if bH == dK {
		goto aC
	}
	dL = m.G11
	if bH != dL {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI != 2 {
		H = bI
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		bL = bJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = dM
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bM <= 1073741823 {
		bT = ad
		aU = aS
		bU = bM
		goto J
	}
	I = ad
	J = aS
K:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		e = I
		n = J
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = I
		b2 = d
		b3 = J
		goto L
	}
	e = I
	n = J
f:
	if f == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aF:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	D = m.Env.PyObject_VectorcallMethod(m, dY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	cc = 0
	if D != 0 {
		goto aG
	}
	aX = 514
	aY = cc
N:
	cs = 0
	L = cs
	N = aX
	O = c
	P = cs
	Q = e
	R = n
	S = aY
q:
	if O == 0 {
		w = L
		am = N
		x = P
		an = Q
		ao = R
		y = S
		goto r
	}
	af = L
	ag = N
	ah = O
	ai = P
	aj = Q
	ak = R
	al = S
aH:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	w = af
	am = ag
	x = ai
	an = aj
	ao = ak
	y = al
r:
	if w == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cS = an
	cT = C
	cU = am
	cV = ao
	goto af
O:
	L = cC
	N = cD
	O = cE
	P = cF
	Q = cG
	R = cH
	S = 0
	goto q
a:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cC = 0
	cD = s
	cE = t
	cF = 0
	cG = u
	cH = v
	goto O
Q:
	if 1073741823 < aM {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	bv = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = Z
	c = aa
	G = ab
	goto n
aw:
	br = 513
	bs = 0
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if Y != 0 {
		goto aI
	}
	bt = 0
	o = h
	s = br
	t = bt
	u = bs
	v = bt
	goto a
ax:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	bq = 0
	aM = bp
	Z = bq
	aa = h
	ab = bq
	goto Q
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	if bu == 0 {
		o = h
		s = br
		t = Y
		u = bs
		v = 0
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dD
	Z = -1
	aa = Y
	ab = bu
	goto Q
R:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto S
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cw = 0
	cx = 513
	d5 = Fn2729(m)
	a = m.M
	if d5 != 0 {
		cC = p
		cD = cx
		cE = c
		cF = cw
		cG = f
		cH = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cy = m.G1
	if p != 0 {
		goto aJ
	}
	cz = 29282
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy + cz
	d6 = m.G34
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cy+56032, b+64)
	a = m.M
	L = p
	N = cx
	O = c
	P = cw
	Q = f
	R = g
	S = 0
	goto q
aL:
	dZ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if ch == 0 {
		goto aM
	}
	d1 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, B, cg)
	a = m.M
	k = d1
aN:
	ci = 515
	if k == 0 {
		aX = ci
		aY = cc
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = 0
	cl = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483645), ck)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto v
	}
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		co = aW
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto v
	}
	co = cn
aP:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if cl == 0 {
		aX = ci
		aY = ck
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	ap = e
	aq = C
	ar = b
	as = cl
	at = n
	goto ah
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
aQ:
	aZ = f
	a0 = C
	a1 = q
	a2 = g
	goto ag
az:
	bB = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bB != 0 {
		d = bB
		bG = r
		goto aB
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto e
	}
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = Fn2615(m, bC, dI)
	a = m.M
	if dJ != 0 {
		goto aR
	}
	aR = 0
	af = aR
	ag = 513
	ah = c
	ai = aR
	aj = f
	ak = g
	al = aR
	goto aH
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bA + 1
	aQ = aP
	goto H
aA:
	if bx <= r {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		aQ = aO
		goto H
	}
	bA = bz
	aP = aO
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	e = b1
	n = b3
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aS
	}
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	I = bT
	J = aU
	goto K
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bS {
		I = ae
		J = aT
		goto K
	}
	bT = ae
	aU = aT
	bU = bS
	goto J
I:
	if H < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dN = m.G1
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+107293, b+32)
	a = m.M
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 2 {
		goto aT
	}
	H = bN
	goto I
aV:
	bO = 513
	if H < 0 {
		o = d
		s = bO
		t = c
		u = f
		v = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	bP = m.G1
	if H == 1 {
		goto aW
	}
	bQ = 29282
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP + bQ
	dR = m.G34
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, bP+56032, b+48)
	a = m.M
	o = d
	s = bO
	t = c
	u = f
	v = g
	goto a
aW:
	bQ = 107829
	goto aX
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	p = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == 0 {
		ct = 0
		goto R
	}
	K = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		ct = 1
		goto R
	}
	dV = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dW = Fn2728(m, dV, 2)
	a = m.M
	if !(0 <= dW) {
		L = p
		N = 513
		O = c
		P = K
		Q = f
		R = g
		S = i
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		e = p
		n = K
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		e = p
		n = K
		goto f
	}
	b1 = p
	b2 = i
	b3 = K
	goto L
aG:
	cd = Fn2716(m, D, C)
	a = m.M
	if !(0 <= cd) {
		o = D
		s = 514
		t = c
		u = e
		v = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if cd == 0 {
		f = e
		r = bG
		g = n
		goto ay
	}
	goto aL
aM:
	d2 = m.Env.PyObject_GetAttr(m, B, cg)
	a = m.M
	k = d2
	goto aN
aJ:
	cz = 107829
	goto aK
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cm, b, cn, aa, ab, aw, co, cp, s, R, cq, cr, cs, S, ax int32
	var e, ay, ct, ac, cu, F, az, T, cv, cw, cx, aA, aB, aC, cy, cz int32
	var cA, aD, h, cB, aE, cC, aF, cD, cE, i, aG, aH, aI, cF, cG, ad int32
	var ae, aJ, aK, aL, aM, G, aN, v, aO, cH, af, aP, aQ, aR, aS, cI int32
	var aT, cJ, ag, cK, H, aU, aV, cL, cM, cN, cO, cP, aW, j, cQ, cR int32
	var ah, ai, aX, aY, aZ, a0, w, a1, I, a2, a3, k, a4, a5, a6, a7 int32
	var aj, cS, cT, a8, cU, a9, cV, ba, cW, ak, cX, J, bb, bc, cY, cZ int32
	var c0, bd, be, f, c1, bf, c2, bg, c3, c4, l, U, bh, c5, c6, al int32
	var am, bi, bj, bk, bl, K, x, bm, bn, V, bo, bp, bq, br, bs, bt int32
	var c, bu, c7, bv, c8, bw, c9, da, y, db, dc, an, bx, by, bz, bA int32
	var dd, bB, de, ao, df, L, bC, bD, dg, dh, di, dj, dk, bE, bF, bG int32
	var bH, g, dl, bI, dm, bJ, dn, do, z, dp, dq, dr, ap, aq, bK, bL int32
	var bM, bN, bO, N, A, bP, d, bQ, bR, bS, bT, bU, bV, ds, bW, dt int32
	var bX, du, bY, dv, dw, bZ, dx, b0, dy, dz, n, dA, b1, b2, b3, ar int32
	var W, b4, as, b5, X, b6, b7, b8, O, P, B, Y, b9, ca, cb, cc int32
	var cd, at, au, o, p, q, ce, C, D, E, cf, cg, t, u, ch, ci int32
	var r, Z, cj, ck, cl, Q int32
	var dB int64
	_, _ = cs, cx
	av = 0
	cm = m.G0
	b = cm - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	cn = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == av {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107829
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, T+107209, b)
	a = m.M
b:
	cl = m.G1
	Fn4167(m, cl+66585, 90, cl+843)
	a = m.M
	Q = 0
d:
	m.G0 = b + 64
	return Q
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		Q = r
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		Q = r
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		Q = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = r
	goto d
e:
	if t == 0 {
		r = u
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		r = u
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		r = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto c
f:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		t = C
		u = E
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		t = C
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	u = E
	goto e
a:
	ce = m.G1
	Fn4167(m, ce+66585, q, ce+843)
	a = m.M
	C = o
	D = p
	E = 0
	goto f
i:
	o = 0
	p = at
	q = au
	goto a
v:
	at = cd
	au = 93
	goto i
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cb = m.G1
	Fn4167(m, cb+66585, Y, cb+843)
	a = m.M
	cc = 0
	if P != 0 {
		C = O
		D = P
		E = cc
		goto f
	}
	t = O
	u = cc
	goto e
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b8 = 98
	if n == 0 {
		o = d
		p = c
		q = b8
		goto a
	}
	O = d
	P = c
	B = n
	Y = b8
	goto g
j:
	C = X
	D = c
	E = X
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(as))) = b5 + 1
	X = as
	goto j
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		X = W
		goto j
	}
	as = W
	b5 = b4
	goto z
k:
	dl = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[46])))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bJ == 0 {
		goto X
	}
	dn = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	z = dn
Y:
	dp = m.G5
	if z != 0 {
		goto Z
	}
	O = dp
	P = c
	B = g
	Y = 98
	goto g
aa:
	if 1073741823 < U {
		goto B
	}
	bF = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bG = m.G1
	Fn4167(m, bG+66585, 94, bG+843)
	a = m.M
	bH = 0
	C = bH
	D = k
	E = bH
	goto f
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ab:
	c7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[47])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bw == 0 {
		goto ac
	}
	c9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = c9
ad:
	if y != 0 {
		goto ae
	}
	O = 0
	P = c
	B = c
	Y = 96
	goto g
l:
	c1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[48])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bg == 0 {
		goto af
	}
	c3 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	l = c3
ag:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto aa
	}
	if 1073741823 < U {
		goto C
	}
	bh = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ah
	}
	K = l
	x = 0
	bm = b + 60
	bn = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	V = Fn4163(m, K, bm, bn)
	a = m.M
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if V != 0 {
		goto aj
	}
	at = k
	au = 94
	goto i
n:
	be = m.G1
	Fn4167(m, be+66585, 91, be+843)
	a = m.M
	r = 0
	goto c
o:
	cB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aF == 0 {
		goto ak
	}
	cD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = cD
al:
	if i != 0 {
		goto am
	}
	aG = 0
	O = aG
	P = aG
	B = h
	Y = 91
	goto g
an:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ao
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aC, cz)
	a = m.M
	if cA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aD = Fn4170(m, ac)
	a = m.M
	if aD == 0 {
		goto n
	}
	h = aD
	goto o
ap:
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	ay = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ac, cu)
	a = m.M
	if F == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
	h = F
	goto o
t:
	if l2 != 1 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	e = S
	goto p
u:
	co = m.G1
	cp = Fn4296(m, l3, l1+l2<<2, b+56, b+52, l2, aa, co+66628)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cp < 0 {
		goto ap
	}
	if l2 != 0 {
		e = s
		goto p
	}
	if s != 0 {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 66628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 107829
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, R+107209, b+32)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto u
ak:
	cE = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = cE
	goto al
am:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = m.G32
	if cF == cG {
		goto as
	}
	G = i
	aN = b + 60
	v = 0
	aO = -2147483647
at:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	af = Fn4163(m, G, aN, aO)
	a = m.M
	if v == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if af == 0 {
		goto n
	}
	cI = m.G5
	if af != cI {
		c = af
		goto h
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[43])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if H == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		j = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aU + 1
	j = H
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cR = m.G32
	if cQ == cR {
		goto av
	}
	w = 0
	a1 = b + 60
	I = j
	a2 = -2147483648
aw:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn4163(m, I, a1, a2)
	a = m.M
	if w == a3 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	aj = 0
	cS = m.G5
	if k != 0 {
		goto ax
	}
	o = aj
	p = cS
	q = 93
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
az:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	G = ad
	aN = b + 56
	v = ae
	aO = 2
	goto at
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aA
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G5
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cO == 0 {
		cd = cN
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	cP = m.G5
	aW = Fn4170(m, ag)
	a = m.M
	if aW == 0 {
		cd = cP
		goto v
	}
	j = aW
	goto G
av:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	w = ai
	a1 = b + 56
	I = ah
	a2 = 1
	goto aw
ax:
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto K
	}
	cU = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9
	if a9 != 0 {
		goto K
	}
	cV = m.G5
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
K:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ak, cX)
	a = m.M
	if J == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		f = J
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	f = J
	goto l
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto L
	}
	cY = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto aE
	}
	o = aj
	p = k
	q = 94
	goto a
L:
	bd = Fn4170(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto l
	}
	o = aj
	p = k
	q = 94
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
af:
	c4 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	l = c4
	goto ag
ah:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	K = al
	x = am
	bm = b + 56
	bn = 2
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		c = k
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		c = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = k
	goto h
ac:
	da = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = da
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if an == 0 {
		at = c
		au = 96
		goto i
	}
	dd = m.G5
	if an != dd {
		W = an
		goto A
	}
	bB = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[43])))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[50])))
	df = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, de, ao, df)
	a = m.M
	if L == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		g = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	g = L
	goto k
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.G5
	dj = m.Env.PyErr_GivenExceptionMatches(m, bD, dh)
	a = m.M
	if dj != 0 {
		goto aI
	}
	o = di
	p = c
	q = 98
	goto a
P:
	dk = m.G5
	bE = Fn4170(m, ao)
	a = m.M
	if bE != 0 {
		g = bE
		goto k
	}
	o = dk
	p = c
	q = 98
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
X:
	do = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	z = do
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G32
	if dq == dr {
		goto aJ
	}
	bO = b + 60
	N = g
	A = 0
	bP = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	d = Fn4163(m, N, bO, bP)
	a = m.M
	if A == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	ds = m.G5
	if d != 0 {
		goto aL
	}
	o = ds
	p = c
	q = 98
	goto a
aJ:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bO = b + 56
	N = ap
	A = aq
	bP = 2
	goto aK
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
aO:
	dt = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bX {
		goto T
	}
	du = m.G5
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bY
	if bY != 0 {
		goto T
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
T:
	dw = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[47])))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if b0 == 0 {
		goto aP
	}
	dy = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	n = dy
aQ:
	if n == 0 {
		goto x
	}
	dA = m.Env.PyObject_SetItem(m, c, n, d)
	a = m.M
	if dA < 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		X = d
		goto j
	}
	ar = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		as = d
		b5 = ar
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = d
	goto A
aP:
	dz = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	n = dz
	goto aQ
}
func Fn5380(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, h, cl, am, cm, cn, co, an, ao, I, S, ap, aq, ar, as, at int32
	var au, T, cp, cq, cr, cs, U, av, V, aw, ct, ax, W, cu, ay, cv int32
	var az, aA, aB, aC, X, aD, aE, Y, J, Z, aa, aF, cw, aG, aH, K int32
	var cx, L, cy, aI, aJ, aK, aL, aM, ab, N, cz, aN, ac, cA, cB, cC int32
	var aO, cD, aP, D, aQ, aR, aS, aT, cE, cF, ad, cG, cH, cI, aU, aV int32
	var aW, aX, aY, aZ, a0, cJ, cK, cL, cM, cN, ae, cO, cP, cQ, cR, af int32
	var cS, cT, a1, cU, cV, o, ag, cW, cX, cY, cZ, a2, c0, a3, c1, t int32
	var a4, c2, a5, w, a6, c3, c4, c5, a7, a8, a9, ba, O, c6, c7, bb int32
	var c8, j, P, bc, bd, be, q, bf, x, bg, c9, da, db, bh, bi, y int32
	var bj, dc, dd, de, bk, bl, z, bm, df, dg, dh, bn, bo, A, bp, di int32
	var dj, dk, bq, br, bs, bt, bu, dl, dm, b, B, l, bv, bw, dn, do int32
	var dp, bx, by, dq, dr, ds, bz, bA, dt, du, dv, ah, E, dw, dx, dy int32
	var dz, n, dA, dB, ai, bB, F, dC, dD, dE, bC, dF, dG, bD, bE, bF int32
	var bG, u, k, bH, bI, dH, dI, dJ, bJ, bK, dK, dL, dM, bL, bM, dN int32
	var dO, dP, aj, bN, dQ, dR, dS, G, dT, dU, dV, dW, p, dX, H, dY int32
	var dZ, d0, bO, d1, d2, bP, bQ, bR, bS, bT, bU, d3, d4, v, d5, bV int32
	var bW, d6, d7, d8, bX, bY, bZ, b0, C, b1, b2, d9, ea, eb, b3, b4 int32
	var r, s, b5, b6, b7, c, d, i, e, b8, b9, ca, cb, Q, cc, cd int32
	var ce, f, g, ec, cf, ed, ee, ak, cg, R, ef, ch, ci, eg, eh, ei int32
	var ej, ek, el, cj, al int32
	var em int64
	_, _, _, _ = ct, dA, dX, d5
	ck = m.G0
	h = ck - 256
	m.G0 = h
	cl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[51])))
	if am == 0 {
		goto y
	}
	if am != l0 {
		goto z
	}
	al = 0
i:
	m.G0 = h + 256
	return al
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < an {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
A:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[51]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[52]))) = I
	S = 0
	if I != 0 {
		goto B
	}
	f = S
	g = 1
a:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[51])))
	if cf == 0 {
		goto C
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[52])))
	if f^1|base.B2i32(ee == 0) != 0 {
		R = cf
		goto D
	}
	ak = m.G1
	Fn5391(m, ak+55941, g, ak+2585)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
	if cg == 0 {
		goto d
	}
	R = cg
D:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[51]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[51])))
	if el != 0 {
		goto E
	}
	cj = -1
F:
	al = cj
	goto i
z:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+105052)
	a = m.M
	al = -1
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap + 1
G:
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53]))) = ar
	if ar == 0 {
		f = S
		g = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54]))) = at
	if at == 0 {
		f = S
		g = 1
		goto a
	}
	au = 0
	T = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	cr = m.Env.PyObject_SetAttrString(m, cp, T+88977, cq)
	a = m.M
	if !(au <= cr) {
		f = au
		g = 1
		goto a
	}
	cs = m.G7
	U = *(*int32)(unsafe.Add(a, uint32(cs)))
	if U&-65536 == 51314688 {
		goto H
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(U) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(U)>>(uint(av)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V + 55946
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V + 58431
	aw = h + 48
	ct = m.Env.PyOS_snprintf(m, aw, int32(200), V+79963, h+av)
	a = m.M
	ax = 1
	W = 0
	cu = m.Env.PyErr_WarnEx(m, W, aw, ax)
	a = m.M
	if cu < W {
		f = W
		g = ax
		goto a
	}
H:
	ay = 0
	cv = m.G1
	az = m.Env.PyTuple_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[55]))) = az
	if az == 0 {
		f = ay
		g = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+107829, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[56]))) = aC
	if aC == 0 {
		f = aA
		g = 1
		goto a
	}
	X = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+107829, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57]))) = aE
	if aE == X {
		f = X
		g = 1
		goto a
	}
	Y = 0
	J = Y
	Z = Y
	aa = Y
I:
	aF = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+346672+J))))
	aG = cw & 63
	aH = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aF+346896+Z, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = K
	if K == aH {
		L = K
		goto j
	}
	if uint32(aa) < 7 {
		L = K
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(h)+48))
	L = cx
j:
	if L != 0 {
		goto J
	}
	f = 0
	g = 1
	goto a
K:
	aK = m.G1
	aL = aK + 346896 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58]))) = aM
	ab = 1
	N = 0
	if aM == N {
		f = N
		g = ab
		goto a
	}
	cz = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aL+27, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59]))) = aN
	if aN == 0 {
		f = N
		g = ab
		goto a
	}
	ac = 108
L:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA+955668+ac)))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		f = N
		g = ab
		goto a
	}
	aO = ac + 4
	if aO != 340 {
		ac = aO
		goto L
	}
	cD = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	aP = 1
	D = m.Env.PyTuple_Pack(m, aP, h)
	a = m.M
	if D == 0 {
		goto M
	}
	aQ = m.G1
	aR = Fn5381(m, 0, aQ+789520, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		ad = aR
		goto N
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	ad = cF
N:
	if ad != 0 {
		aU = ad
		goto k
	}
M:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto P
	}
	f = aP
	g = 1
	goto a
J:
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+955668+J+108))) = L
	aI = Z + aG
	aJ = aa + 1
	if aJ != 56 {
		J = J + 4
		Z = aI
		aa = aJ
		goto I
	}
	goto K
k:
	aV = m.G1
	aW = 0
	aX = Fn5381(m, aU, aV+789608, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[61]))) = aX
	if aX == aW {
		goto Q
	}
	aY = m.G1
	aZ = 0
	a0 = Fn5381(m, aZ, aY+789628, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62]))) = a0
	if a0 != 0 {
		goto R
	}
Q:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto c
	}
R:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK != 0 {
		goto c
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto c
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	if cN == 0 {
		goto S
	}
	ae = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[64])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	cR = m.Env.PyObject_SetAttr(m, cO, cP, cQ)
	a = m.M
	if cR < 0 {
		goto c
	}
S:
	af = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if af == 0 {
		goto c
	}
	cS = m.G1
	cT = m.Env.PyDict_GetItemString(m, af, cS+55946)
	a = m.M
	if cT != 0 {
		goto T
	}
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	cV = m.Env.PyDict_SetItemString(m, af, a1+55946, cU)
	a = m.M
	if cV < 0 {
		goto c
	}
T:
	o = m.G1
	ag = m.G9
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))) = o + 955996
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))) = o + 955948
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71]))) = o + 955940
	cW = Fn5382(m)
	a = m.M
	if cW < 0 {
		goto c
	}
	cX = Fn5383(m)
	a = m.M
	if cX < 0 {
		goto c
	}
	cY = Fn5384(m)
	a = m.M
	if cY < 0 {
		goto c
	}
	cZ = Fn5385(m)
	a = m.M
	if cZ < 0 {
		goto c
	}
	a2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c0
	a3 = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	t = Fn5386(m, c1, h+48, a3)
	a = m.M
	if t != 0 {
		goto U
	}
	f = a3
	g = 1
	goto a
P:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[60])))
	aU = cI
	goto k
c:
	ce = 1
	f = ce
	g = ce
	goto a
U:
	a4 = 1
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
	w = Fn5387(m, t, a5)
	a = m.M
	if w == 0 {
		r = a4
		s = t
		goto e
	}
	a6 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[52])))
	c5 = m.Env.PyDict_SetItem(m, c4, a5, w)
	a = m.M
	if c5 < a6 {
		c = w
		d = a4
		i = t
		e = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	O = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c7
	em = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = em
	bb = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	j = Fn5386(m, c8, h+48, 4)
	a = m.M
	if j != 0 {
		goto V
	}
	f = bb
	g = 3
	goto a
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if c == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	Q = 1
	if e == 0 {
		f = Q
		g = d
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		f = Q
		g = d
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		f = Q
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = Q
	g = d
	goto a
o:
	c = 0
	d = b5
	i = b6
	e = b7
	goto b
e:
	b5 = r
	b6 = s
	b7 = 0
	goto o
V:
	P = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	be = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[75])))
	q = 3
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[74])))
	x = Fn5387(m, j, bf)
	a = m.M
	if x == 0 {
		r = q
		s = j
		goto e
	}
	bg = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	db = m.Env.PyDict_SetItem(m, da, bf, x)
	a = m.M
	if db < bg {
		c = x
		d = q
		i = j
		e = bg
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = Fn5387(m, j, be)
	a = m.M
	if y == 0 {
		r = q
		s = j
		goto e
	}
	bj = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
	de = m.Env.PyDict_SetItem(m, dd, be, y)
	a = m.M
	if de < bj {
		c = y
		d = q
		i = j
		e = bj
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = Fn5387(m, j, bd)
	a = m.M
	if z == 0 {
		r = q
		s = j
		goto e
	}
	bm = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[52])))
	dh = m.Env.PyDict_SetItem(m, dg, bd, z)
	a = m.M
	if dh < bm {
		c = z
		d = q
		i = j
		e = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = Fn5387(m, j, bc)
	a = m.M
	if A == 0 {
		r = q
		s = j
		goto e
	}
	bp = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[52])))
	dk = m.Env.PyDict_SetItem(m, dj, bc, A)
	a = m.M
	if dk < bp {
		c = A
		d = q
		i = j
		e = bp
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bu = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	b = Fn5388(m, dl, dm)
	a = m.M
	if b == 0 {
		f = bb
		g = 8
		goto a
	}
	B = 9
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		r = B
		s = b
		goto e
	}
	bv = 0
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[81])))
	do = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[74])))
	dp = m.Env.PyDict_SetItem(m, l, dn, do)
	a = m.M
	if dp < bv {
		c = l
		d = B
		i = b
		e = bv
		goto b
	}
	bx = 0
	by = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[82])))
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[83])))
	ds = m.Env.PyDict_SetItem(m, l, dq, dr)
	a = m.M
	if ds < bx {
		c = l
		d = B
		i = b
		e = bx
		goto b
	}
	bz = 0
	bA = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[84])))
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[85])))
	dv = m.Env.PyDict_SetItem(m, l, dt, du)
	a = m.M
	if dv < bz {
		c = l
		d = B
		i = b
		e = bz
		goto b
	}
	ah = 0
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	n = Fn5389(m, E+789488, ah, dw, dx, dy, dz)
	a = m.M
	if n == ah {
		c = l
		d = B
		i = b
		e = ah
		goto b
	}
	dA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dB = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ai
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
W:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
	if F == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = m.G9
	dE = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[89])))
	if dC != dD {
		goto X
	}
	dF = m.Env.PyDict_SetItem(m, b, bC, n)
	a = m.M
	bD = dF
Y:
	bE = 0
	if bE <= bD {
		goto Z
	}
	c = bE
	d = B
	i = b
	e = n
	goto b
X:
	dG = m.Env.PyObject_SetItem(m, b, bC, n)
	a = m.M
	bD = dG
	goto Y
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	u = 15
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		r = u
		s = b
		goto e
	}
	bH = 0
	bI = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[90])))
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[76])))
	dJ = m.Env.PyDict_SetItem(m, k, dH, dI)
	a = m.M
	if dJ < bH {
		c = bH
		d = u
		i = b
		e = k
		goto b
	}
	bJ = 0
	bK = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[75])))
	dM = m.Env.PyDict_SetItem(m, k, dK, dL)
	a = m.M
	if dM < bJ {
		c = bJ
		d = u
		i = b
		e = k
		goto b
	}
	bL = 0
	bM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[92])))
	dO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[78])))
	dP = m.Env.PyDict_SetItem(m, k, dN, dO)
	a = m.M
	if dP < bL {
		c = bL
		d = u
		i = b
		e = k
		goto b
	}
	aj = 0
	bN = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[84])))
	dR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85])))
	dS = m.Env.PyDict_SetItem(m, k, dQ, dR)
	a = m.M
	if dS < aj {
		c = aj
		d = u
		i = b
		e = k
		goto b
	}
	G = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	p = Fn5389(m, G+789504, 8, dT, dU, dV, dW)
	a = m.M
	if p == 0 {
		c = aj
		d = u
		i = b
		e = k
		goto b
	}
	dX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = k
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = m.G9
	d0 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[95])))
	if dY != dZ {
		goto aa
	}
	d1 = m.Env.PyDict_SetItem(m, b, bO, p)
	a = m.M
	bP = d1
ab:
	bQ = 0
	if bQ <= bP {
		goto ac
	}
	c = p
	d = u
	i = b
	e = bQ
	goto b
aa:
	d2 = m.Env.PyObject_SetItem(m, b, bO, p)
	a = m.M
	bP = d2
	goto ab
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bT = 8
	bU = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[55])))
	v = Fn5390(m, d3, d4, b)
	a = m.M
	if v == 0 {
		r = bT
		s = b
		goto e
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bV = 0
	bW = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[79])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, v)
	a = m.M
	if d8 < bV {
		c = v
		d = bT
		i = b
		e = bV
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto c
	}
	b1 = 0
	b2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[52])))
	ea = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[96])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, C)
	a = m.M
	if !(b1 <= eb) {
		b5 = 1
		b6 = C
		b7 = b1
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
C:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg != 0 {
		goto d
	}
	eh = m.G1
	ei = m.G3
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetString(m, ej, eh+55941)
	a = m.M
	goto d
E:
	cj = 0
	goto F
}
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, c6, b, c7, an, ao, aZ, ap, c8, c9, r, W, da, db, dc, X int32
	var a0, aq, a1, dd, ar, de, E, a2, Y, df, dg, dh, a3, a4, a5, di int32
	var dj, dk, a6, k, dl, dm, as, at, a7, a8, a9, ba, y, F, bb, bc int32
	var bd, c, be, bf, bg, bh, bi, dn, do, bj, bk, Z, bl, dp, au, aa int32
	var bm, dq, bn, av, bo, bp, G, dr, ds, dt, du, bq, br, dv, dw, dx int32
	var ab, bs, ac, bt, aw, bu, bv, bw, bx, ax, H, I, J, by, bz, e int32
	var bA, bB, dy, dz, ad, s, bC, dA, z, dB, K, bD, dC, dD, bE, bF int32
	var bG, bH, bI, bJ, bK, t, d, l, bL, bM, dE, bN, dF, bO, dG, dH int32
	var f, bP, bQ, bR, dI, dJ, bS, i, bT, ay, bU, bV, bW, dK, dL, dM int32
	var dN, bX, bY, bZ, b0, b1, b2, b3, az, b4, b5, aA, b6, b7, b8, b9 int32
	var dO, u, ca, dP, aB, dQ, L, cb, cc, dR, dS, dT, cd, n, dU, ce int32
	var dV, cf, dW, dX, j, cg, ch, ci, dY, cj, dZ, ck, d0, d1, g, cl int32
	var d2, d3, cm, N, cn, aC, co, cp, cq, cr, cs, d4, d5, aD, aE, ct int32
	var cu, cv, cw, A, O, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aF int32
	var aG, cH, aH, ae, aI, cI, cJ, d6, d7, d8, d9, ea, cK, h, aJ, P int32
	var aK, aL, aM, aN, aO, aP, cL, cM, aQ, aR, aS, aT, aU, aV, aW, af int32
	var ag, ah, ai, aj, ak, al, cN, cO, B, o, C, D, p, Q, cP, cQ int32
	var cR, cS, cT, aX, R, S, T, U, cU, cV, v, w, x, cW, cX, cY int32
	var cZ, c0, c1, c2, q, am, c3, c4, c5, V int32
	var eb int64
	_, _, _, _, _ = dc, dh, du, dx, ea
	aY = 0
	c6 = m.G0
	b = c6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	c7 = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	if l3 == aY {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 5005
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107829
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Y+107209, b+48)
	a = m.M
a:
	c5 = m.G1
	Fn6255(m, c5+4989, 2155, c5+2714)
	a = m.M
	V = 0
d:
	m.G0 = b + 112
	return V
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		V = q
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		V = q
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c4
	if c4 != 0 {
		V = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = q
	goto d
y:
	q = 0
	goto b
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	c2 = m.G1
	Fn6255(m, c2+4989, 2158, c2+2714)
	a = m.M
	goto y
f:
	if x == 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if v == 0 {
		q = w
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		q = w
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		q = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto b
i:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		v = S
		w = T
		x = U
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		v = S
		w = T
		x = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	v = S
	w = T
	x = U
	goto f
c:
	if o == 0 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cT = m.G1
	Fn6255(m, cT+4989, Q, cT+2714)
	a = m.M
	aX = 0
	if B == aX {
		v = C
		w = aX
		x = D
		goto f
	}
	R = B
	S = C
	T = aX
	U = D
	goto i
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		B = af
		o = ag
		C = ah
		D = aj
		p = ak
		Q = al
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		B = af
		o = ag
		C = ah
		D = aj
		p = ak
		Q = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	B = af
	o = ag
	C = ah
	D = aj
	p = ak
	Q = al
	goto c
B:
	if aT == 0 {
		B = aQ
		o = aR
		C = aS
		D = aU
		p = aV
		Q = aW
		goto c
	}
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
	ak = aV
	al = aW
	goto A
l:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	aQ = aP
	aR = aL
	aS = aJ
	aT = aK
	aU = aO
	aV = aM
	aW = aN
	goto B
m:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	d6 = Fn6738(m)
	a = m.M
	if d6 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	d7 = m.G1
	d8 = m.G34
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, d7+56032, b+32)
	a = m.M
X:
	cK = 2158
	h = 0
	if ae == h {
		aQ = h
		aR = h
		aS = h
		aT = s
		aU = h
		aV = h
		aW = cK
		goto B
	}
	aJ = h
	P = ae
	aK = s
	aL = h
	aM = h
	aN = cK
	aO = h
	aP = h
	goto l
n:
	cH = m.G1
	Fn6255(m, cH+4989, aG, cH+2714)
	a = m.M
	R = d
	S = aF
	T = 0
	U = l
	goto i
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if b0 == 0 {
		goto Y
	}
	b3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[100])))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= b4 {
		u = az
		goto G
	}
	b7 = b4
	b8 = b3 + 965760
	b9 = az
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = b7 + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	u = dO
G:
	ca = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[98])))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aB, dQ)
	a = m.M
	if L == 0 {
		goto aa
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		n = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cb + 1
	n = L
H:
	dU = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[102])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if cf == 0 {
		goto ab
	}
	dW = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, n, ce)
	a = m.M
	j = dW
ac:
	if j != 0 {
		goto ad
	}
	cg = 0
	af = d
	ag = cg
	ah = u
	ai = n
	aj = l
	ak = cg
	al = 2160
	goto A
o:
	bZ = m.G1
	Fn6255(m, bZ+4989, 2158, bZ+2714)
	a = m.M
	goto y
p:
	dl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dm = m.G32
	if dl == dm {
		goto ae
	}
	y = 0
	F = k
	bb = b + 108
	bc = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	bd = 0
	c = Fn6235(m, F, bb, bc, bd)
	a = m.M
	if y == bd {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if c == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G13
	if bi == dn {
		goto ag
	}
	do = m.G11
	if bi != do {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj != 3 {
		G = bj
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		au = bk
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = dp
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bm {
		bn = au
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = dq
aj:
	av = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if bo <= 1073741823 {
		bv = aa
		bw = Z
		bx = bo
		ax = av
		goto K
	}
	H = aa
	I = Z
	J = av
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		t = H
		d = I
		l = J
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		bH = c
		bI = H
		bJ = I
		bK = J
		goto M
	}
	t = H
	d = I
	l = J
g:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	dE = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[103])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bO == 0 {
		goto ak
	}
	dG = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	f = dG
al:
	bP = 2159
	if f != 0 {
		goto am
	}
	aF = 0
	aG = bP
	goto n
an:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ao
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a5, dj)
	a = m.M
	if dk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a6 = Fn6258(m, ar)
	a = m.M
	if a6 == 0 {
		goto o
	}
	k = a6
	goto p
ap:
	if r == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
r:
	a1 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[98])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ar, de)
	a = m.M
	if E == 0 {
		goto an
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		k = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	k = E
	goto p
w:
	if l2 != 1 {
		goto W
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	aq = X
	goto r
x:
	ap = 0
	c8 = m.G1
	c9 = Fn6687(m, l3, l1+l2<<2, b+104, ap, b+100, l2, an, c8+5005, ap)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c9 < ap {
		goto ap
	}
	if l2 != 0 {
		aq = r
		goto r
	}
	if r != 0 {
		aq = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 5005
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 107829
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, W+107209, b+80)
	a = m.M
	goto a
V:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	goto x
ae:
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	y = at
	F = as
	bb = b + 104
	bc = 2
	goto af
M:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	t = bI
	d = bJ
	l = bK
	goto g
ah:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(dz)+112))
	s = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s != 0 {
		goto au
	}
	bC = 0
	aH = dy + 29282
	ae = bC
	aI = bC
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
	H = bv
	I = bw
	J = ax
	goto L
av:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bs {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs + 1
aw:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bt {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt + 1
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bu {
		H = ac
		I = ab
		J = aw
		goto L
	}
	bv = ac
	bw = ab
	bx = bu
	ax = aw
	goto K
J:
	if G < 4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dr = m.G1
	ds = m.G34
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+107293, b)
	a = m.M
	goto e
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 3 {
		goto av
	}
	G = bp
	goto J
ay:
	if G < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bq = m.G1
	if G == 1 {
		goto az
	}
	br = 29282
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq + br
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bq+56032, b+16)
	a = m.M
	goto e
az:
	br = 107829
	goto aA
au:
	dA = m.G1
	z = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		aH = dA + 107829
		ae = 0
		aI = 1
		goto m
	}
	dB = m.G1
	K = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if K == 0 {
		aH = dB + 29282
		ae = z
		aI = 2
		goto m
	}
	bD = 0
	dC = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dD = Fn6741(m, dC, 3)
	a = m.M
	if !(bD <= dD) {
		bE = 0
		aJ = bD
		P = z
		aK = s
		aL = K
		aM = e
		aN = 2158
		aO = bE
		aP = bE
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bF <= 1073741823) {
		t = z
		d = s
		l = K
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		t = z
		d = s
		l = K
		goto g
	}
	bH = e
	bI = z
	bJ = s
	bK = K
	goto M
ak:
	dH = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	f = dH
	goto al
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ + 1
aB:
	bR = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bS = 0
	i = m.Env.PyObject_VectorcallMethod(m, dJ, b+104, int32(-2147483646), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto s
	}
	ay = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bV = ay
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU
aC:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if i == 0 {
		aF = bS
		aG = bP
		goto n
	}
	dK = m.G26
	if i == dK {
		goto Q
	}
	dL = m.G14
	if i == dL {
		goto Q
	}
	dM = m.G5
	if i != dM {
		goto aD
	}
Q:
	dN = m.G26
	b0 = base.B2i32(i == dN)
	goto E
aD:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bX <= bY {
		b0 = bY
		goto E
	}
	B = d
	o = i
	C = bX
	D = l
	p = 0
	Q = 2159
	goto c
Y:
	b5 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		u = aA
		goto G
	}
	b7 = b6
	b8 = b5 + 965196
	b9 = aA
	goto Z
t:
	aF = u
	aG = 2160
	goto n
aa:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aE
	}
	dR = m.G20
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, cc, dS)
	a = m.M
	if dT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	cd = Fn6258(m, aB)
	a = m.M
	if cd == 0 {
		goto t
	}
	n = cd
	goto H
ab:
	dX = m.Env.PyObject_GetAttr(m, n, ce)
	a = m.M
	j = dX
	goto ac
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	dY = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[103])))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if ck == 0 {
		goto aF
	}
	d0 = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, d, cj)
	a = m.M
	g = d0
aG:
	if g != 0 {
		goto aH
	}
	cr = 0
aI:
	cs = 0
	aJ = u
	P = j
	aK = cs
	aL = cs
	aM = cr
	aN = 2160
	aO = l
	aP = d
	goto l
aF:
	d1 = m.Env.PyObject_GetAttr(m, d, cj)
	a = m.M
	g = d1
	goto aG
aJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d5 = m.G32
	if d4 == d5 {
		goto aK
	}
	A = 0
	O = j
	cx = b + 108
	cy = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	cz = 0
	cA = Fn6235(m, O, cx, cy, cz)
	a = m.M
	if A == cz {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto S
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if cA == 0 {
		goto t
	}
	R = d
	S = u
	T = cA
	U = l
	goto i
aH:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cm = 0
	N = m.Env.PyObject_VectorcallMethod(m, d3, b+104, int32(-2147483646), cm)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto v
	}
	aC = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		cp = aC
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto v
	}
	cp = co
aN:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if N != 0 {
		goto aJ
	}
	cr = cm
	goto aI
aK:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ct {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ct + 1
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cu + 1
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	A = aE
	O = aD
	cx = b + 104
	cy = 2
	goto aL
}
func Fn7682(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aJ, co, cp, cq, aK, aL, K, L, aM, aN, aO, aP, aQ int32
	var aR, aa, cr, cs, ct, cu, ab, aS, ac, aT, cv, aU, ad, cw, ae, cx int32
	var aV, af, aW, aX, ag, aY, aZ, ah, N, ai, aj, a0, cy, a1, a2, O int32
	var cz, P, cA, a3, f, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, ak, dj, dk, dl, dm, al, dn, do, a4, dp, dq, am, dr, ds int32
	var dt, p, a5, du, a6, z, dv, dw, dx, a7, a8, a9, ba, an, dy, bb int32
	var dz, dA, q, bc, dB, bd, A, dC, dD, dE, be, bf, bg, bh, ao, dF int32
	var dG, dH, r, bi, dI, bj, B, dJ, dK, dL, bk, bl, bm, bn, C, bo int32
	var bp, dM, dN, dO, bq, br, s, ap, aq, k, t, l, bs, bt, Q, bu int32
	var bv, bw, c, b, dP, dQ, dR, dS, dT, F, G, dU, R, bx, dV, S int32
	var ar, H, as, at, au, dW, dX, dY, dZ, d0, by, bz, av, bA, d1, T int32
	var bB, j, aw, u, bC, i, bD, bE, ax, bF, bG, bH, bI, bJ, bK, d2 int32
	var d3, bL, bM, bN, D, d, E, U, bO, bP, bQ, bR, bS, bT, d4, v int32
	var V, bU, bV, d5, n, bW, d6, W, ay, I, az, aA, aB, d7, bX, bY int32
	var J, aC, d8, aD, bZ, b0, b1, w, d9, ea, b2, aE, aF, eb, o, X int32
	var aG, Y, b3, b4, aH, x, b5, b6, b7, b8, b9, ec, ed, ca, ee, cb int32
	var cc, h, ef, eg, cd, y, eh, ce, cf, cg, ch, ci, ei, Z, ej, cj int32
	var ck, ek, el, cl, aI int32
	var em, en, eo, ep, eq int64
	_, _, _ = cv, d3, eh
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[107])))
	if aJ == 0 {
		goto D
	}
	if aJ != l0 {
		goto E
	}
	aI = 0
o:
	m.G0 = e + 240
	return aI
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + 1
F:
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[107]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[108]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
G:
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109]))) = aO
	if aO == 0 {
		s = L
		goto e
	}
	aP = m.G1
	aQ = m.Env.PyImport_AddModuleRef(m, aP+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[110]))) = aQ
	if aQ == 0 {
		s = L
		goto e
	}
	aR = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88977, cs)
	a = m.M
	if ct < aR {
		s = aR
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(e+aS))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 353
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 58431
	aT = e + 32
	cv = m.Env.PyOS_snprintf(m, aT, int32(200), ac+79963, e)
	a = m.M
	aU = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aT, aU)
	a = m.M
	if cw < ad {
		c = ad
		b = aU
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aV = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111]))) = aV
	if aV == ae {
		s = ae
		goto e
	}
	af = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+107829, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[112]))) = aX
	if aX == af {
		s = af
		goto e
	}
	ag = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107829, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[113]))) = aZ
	if aZ == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	a0 = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a0+437520+N))))
	a1 = cy & 31
	a2 = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, a0+437584+ai, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == a2 {
		P = O
		goto p
	}
	if uint32(aj) < 3 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+977460+N+24))) = P
	a3 = aj + 1
	if a3 != 14 {
		N = N + 4
		ai = ai + a1
		aj = a3
		goto I
	}
	f = 0
	g = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[114])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = g
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[115])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = g
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[116])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = g
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[117])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = g
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[118])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = g
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[119])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = g
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[120])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[122])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[123])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[124])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[125])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[126])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[127])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[128])))
	if di == 0 {
		goto K
	}
	ak = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	dm = m.Env.PyObject_SetAttr(m, dj, dk, dl)
	a = m.M
	if dm < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dn = m.G1
	do = m.Env.PyDict_GetItemString(m, al, dn+353)
	a = m.M
	if do != 0 {
		goto L
	}
	a4 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	dq = m.Env.PyDict_SetItemString(m, al, a4+353, dp)
	a = m.M
	if dq < 0 {
		goto f
	}
L:
	am = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[116])))
	p = Fn7683(m, ds, e+32, dt)
	a = m.M
	if p == 0 {
		goto f
	}
	a5 = 1
	du = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[117])))
	z = Fn7684(m, p, a6)
	a = m.M
	if z == 0 {
		ap = a5
		aq = p
		goto i
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[108])))
	dx = m.Env.PyDict_SetItem(m, dw, a6, z)
	a = m.M
	if dx < 0 {
		k = a5
		t = p
		l = z
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	an = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dy
	bb = 1
	dz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[124])))
	dA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[116])))
	q = Fn7683(m, dz, e+32, dA)
	a = m.M
	if q != 0 {
		goto M
	}
	c = bb
	b = 2
a:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[107])))
	if dQ == 0 {
		goto N
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[108])))
	if c^1|base.B2i32(dS == 0) != 0 {
		goto c
	}
	dT = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[129])))
	if G == 0 {
		goto h
	}
	dU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[130])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dV = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dV < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ar = bx
O:
	H = int32(uint32(ar-S)>>1) + S
	as = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < as {
		at = S
		au = H
		goto P
	}
	if b <= as {
		av = H
		goto Q
	}
	at = H + 1
	au = ar
P:
	if at < au {
		S = at
		ar = au
		goto O
	}
	by = H
	bz = as
R:
	av = by + base.B2i32(bz < b)
Q:
	if R <= av {
		goto h
	}
	bA = G + av<<3
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if d1 != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		h = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	h = T
b:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[108])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, h, eg, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eh = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ei = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[107])))
	if Z == 0 {
		goto d
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[107]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[107])))
	if el != 0 {
		goto U
	}
	cl = -1
V:
	aI = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+100228)
	a = m.M
	aI = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = ap
	t = aq
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bc = 2
	dB = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[118])))
	A = Fn7684(m, q, bd)
	a = m.M
	if A == 0 {
		ap = bc
		aq = q
		goto i
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[108])))
	dE = m.Env.PyDict_SetItem(m, dD, bd, A)
	a = m.M
	if dE < 0 {
		k = bc
		t = q
		l = A
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	ao = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[124])))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	r = Fn7683(m, dG, e+32, dH)
	a = m.M
	if r == 0 {
		c = bb
		b = 3
		goto a
	}
	bi = 3
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[126])))
	B = Fn7684(m, r, bj)
	a = m.M
	if B == 0 {
		ap = bi
		aq = r
		goto i
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[108])))
	dL = m.Env.PyDict_SetItem(m, dK, bj, B)
	a = m.M
	if dL < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[108])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, C)
	a = m.M
	if !(bo <= dO) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aw
	if j == aw {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	ax = m.Env.PyCode_NewEmpty(m, bE+3158, bE+348, b)
	a = m.M
	if ax != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = d0
	goto R
N:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW != 0 {
		goto d
	}
	dX = m.G1
	dY = m.G3
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetString(m, dZ, dX+348)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	d4 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[129])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[130]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	h = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+3158, bM+348, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = aw
	goto j
Y:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if d2 == i {
		D = i
		d = ax
		E = u
		goto j
	}
	d3 = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = ax
	E = u
	goto j
Z:
	d5 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[130])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d6 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d6 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	ay = bW
aa:
	I = int32(uint32(ay-W)>>1) + W
	az = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < az {
		aA = W
		aB = I
		goto ab
	}
	if b <= az {
		J = I
		goto ac
	}
	aA = I + 1
	aB = ay
ab:
	if aA < aB {
		W = aA
		ay = aB
		goto aa
	}
	bX = I
	bY = az
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	aC = v + J<<3
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if d8 != b {
		w = J
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b0 {
		h = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1
	if b1 != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	h = d
	goto b
n:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[131])))
	if n != ea {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aE = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aE == 0 {
		h = d
		goto b
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[129]))) = aE
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[130])))
	o = eb
	X = aE
af:
	if o <= w {
		ca = o
		goto ag
	}
	aG = (o - w) & 3
	if aG == 0 {
		aH = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aG
ai:
	em = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = em
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aH = o - aG
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aH<<3 + X + -32
	b5 = aH
ak:
	b6 = x + 24
	en = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = en
	b7 = x + 16
	eo = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ep = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ep
	*(*int64)(unsafe.Add(a, uint32(b6))) = eo
	eq = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = eq
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[130])))
	ca = ed
ag:
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[130]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	h = d
	goto b
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d7
	goto ad
U:
	cl = 0
	goto V
}
func Fn8122(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aG, co, cp, cq, aH, aI, K, L, aJ, aK, aL, aM, aN int32
	var aO, aa, cr, cs, ct, cu, ab, aP, ac, aQ, cv, aR, ad, cw, ae, cx int32
	var aS, af, aT, aU, ag, aV, aW, ah, N, ai, aj, aX, cy, aY, aZ, O int32
	var cz, P, cA, a0, g, h, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ak int32
	var dg, dh, di, dj, al, dk, dl, a1, dm, dn, a2, do, dp, p, a3, dq int32
	var a4, z, dr, ds, dt, a5, a6, a7, a8, a9, du, ba, dv, q, bb, dw int32
	var bc, A, dx, dy, dz, bd, be, bf, bg, bh, dA, dB, r, bi, dC, bj int32
	var B, dD, dE, dF, bk, bl, bm, bn, C, bo, bp, dG, dH, dI, bq, br int32
	var s, am, an, k, t, l, bs, bt, Q, bu, bv, bw, c, b, dJ, dK int32
	var dL, dM, dN, F, G, dO, R, bx, dP, S, ao, H, ap, aq, ar, dQ int32
	var dR, dS, dT, dU, by, bz, as, bA, dV, T, bB, j, at, u, bC, i int32
	var bD, bE, au, bF, bG, bH, bI, bJ, bK, dW, dX, bL, bM, bN, D, d int32
	var E, U, bO, bP, bQ, bR, bS, bT, dY, v, V, bU, bV, dZ, n, bW int32
	var d0, W, av, I, aw, ax, ay, d1, bX, bY, J, az, d2, aA, bZ, b0 int32
	var b1, w, d3, d4, b2, aB, aC, d5, o, X, aD, Y, b3, b4, aE, x int32
	var b5, b6, b7, b8, b9, d6, d7, ca, d8, cb, cc, f, d9, ea, cd, y int32
	var eb, ce, cf, cg, ch, ci, ec, Z, ed, cj, ck, ee, ef, cl, aF int32
	var eg, eh, ei, ej, ek int64
	_, _, _ = cv, dX, eb
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[132])))
	if aG == 0 {
		goto D
	}
	if aG != l0 {
		goto E
	}
	aF = 0
o:
	m.G0 = e + 240
	return aF
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
F:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[132]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[133]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
G:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[134]))) = aL
	if aL == 0 {
		s = L
		goto e
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[135]))) = aN
	if aN == 0 {
		s = L
		goto e
	}
	aO = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88977, cs)
	a = m.M
	if ct < aO {
		s = aO
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+aP))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 18151
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 58431
	aQ = e + 32
	cv = m.Env.PyOS_snprintf(m, aQ, int32(200), ac+79963, e)
	a = m.M
	aR = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aQ, aR)
	a = m.M
	if cw < ad {
		c = ad
		b = aR
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aS = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[136]))) = aS
	if aS == ae {
		s = ae
		goto e
	}
	af = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+107829, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[137]))) = aU
	if aU == af {
		s = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+107829, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138]))) = aW
	if aW == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	aX = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX+450368+N))))
	aY = cy & 31
	aZ = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aX+450432+ai, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == aZ {
		P = O
		goto p
	}
	if uint32(aj) < 2 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+981812+N+24))) = P
	a0 = aj + 1
	if a0 != 13 {
		N = N + 4
		ai = ai + aY
		aj = a0
		goto I
	}
	g = 0
	h = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[139])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = g
		b = h
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[140])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = g
		b = h
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[141])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = g
		b = h
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[142])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = g
		b = h
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[143])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = g
		b = h
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[144])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = g
		b = h
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[145])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = g
		b = h
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[146])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = g
		b = h
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[147])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = h
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[148])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = h
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[149])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = h
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[150])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = h
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[151])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = h
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[152])))
	if df == 0 {
		goto K
	}
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	dj = m.Env.PyObject_SetAttr(m, dg, dh, di)
	a = m.M
	if dj < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dk = m.G1
	dl = m.Env.PyDict_GetItemString(m, al, dk+18151)
	a = m.M
	if dl != 0 {
		goto L
	}
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[132])))
	dn = m.Env.PyDict_SetItemString(m, al, a1+18151, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
L:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
	p = Fn8123(m, dp, e+32)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = 1
	dq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[141])))
	z = Fn8124(m, p, a4)
	a = m.M
	if z == 0 {
		am = a3
		an = p
		goto i
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[133])))
	dt = m.Env.PyDict_SetItem(m, ds, a4, z)
	a = m.M
	if dt < 0 {
		k = a3
		t = p
		l = z
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	a9 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = du
	ba = 1
	dv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[151])))
	q = Fn8123(m, dv, e+32)
	a = m.M
	if q != 0 {
		goto M
	}
	c = ba
	b = 2
a:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[132])))
	if dK == 0 {
		goto N
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[133])))
	if c^1|base.B2i32(dM == 0) != 0 {
		goto c
	}
	dN = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[153])))
	if G == 0 {
		goto h
	}
	dO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[154])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dP = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dP < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ao = bx
O:
	H = int32(uint32(ao-S)>>1) + S
	ap = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < ap {
		aq = S
		ar = H
		goto P
	}
	if b <= ap {
		as = H
		goto Q
	}
	aq = H + 1
	ar = ao
P:
	if aq < ar {
		S = aq
		ao = ar
		goto O
	}
	by = H
	bz = ap
R:
	as = by + base.B2i32(bz < b)
Q:
	if R <= as {
		goto h
	}
	bA = G + as<<3
	dV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dV != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		f = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	f = T
b:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[133])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, f, ea, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eb = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ec = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[132])))
	if Z == 0 {
		goto d
	}
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[132]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[132])))
	if ef != 0 {
		goto U
	}
	cl = -1
V:
	aF = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+101541)
	a = m.M
	aF = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = am
	t = an
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bb = 2
	dw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[142])))
	A = Fn8124(m, q, bc)
	a = m.M
	if A == 0 {
		am = bb
		an = q
		goto i
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[133])))
	dz = m.Env.PyDict_SetItem(m, dy, bc, A)
	a = m.M
	if dz < 0 {
		k = bb
		t = q
		l = A
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[151])))
	r = Fn8123(m, dB, e+32)
	a = m.M
	if r == 0 {
		c = ba
		b = 3
		goto a
	}
	bi = 3
	dC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143])))
	B = Fn8124(m, r, bj)
	a = m.M
	if B == 0 {
		am = bi
		an = r
		goto i
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[133])))
	dF = m.Env.PyDict_SetItem(m, dE, bj, B)
	a = m.M
	if dF < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[133])))
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[148])))
	dI = m.Env.PyDict_SetItem(m, dG, dH, C)
	a = m.M
	if !(bo <= dI) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = at
	if j == at {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	au = m.Env.PyCode_NewEmpty(m, bE+1249, bE+18146, b)
	a = m.M
	if au != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = dU
	goto R
N:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto d
	}
	dR = m.G1
	dS = m.G3
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+18146)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	dY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[153])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[153]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[154]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	f = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+1249, bM+18146, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = at
	goto j
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dW == i {
		D = i
		d = au
		E = u
		goto j
	}
	dX = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = au
	E = u
	goto j
Z:
	dZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[154])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d0 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d0 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	av = bW
aa:
	I = int32(uint32(av-W)>>1) + W
	aw = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < aw {
		ax = W
		ay = I
		goto ab
	}
	if b <= aw {
		J = I
		goto ac
	}
	ax = I + 1
	ay = av
ab:
	if ax < ay {
		W = ax
		av = ay
		goto aa
	}
	bX = I
	bY = aw
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	az = v + J<<3
	d2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if d2 != b {
		w = J
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		f = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = d
	goto b
n:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[155])))
	if n != d4 {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aB = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aB == 0 {
		f = d
		goto b
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[155]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[153]))) = aB
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[154])))
	o = d5
	X = aB
af:
	if o <= w {
		ca = o
		goto ag
	}
	aD = (o - w) & 3
	if aD == 0 {
		aE = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aD
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = eg
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aE = o - aD
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aE<<3 + X + -32
	b5 = aE
ak:
	b6 = x + 24
	eh = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = eh
	b7 = x + 16
	ei = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ej = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ej
	*(*int64)(unsafe.Add(a, uint32(b6))) = ei
	ek = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = ek
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[154])))
	ca = d7
ag:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[154]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
C:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d1
	goto ad
U:
	cl = 0
	goto V
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, ci, c, d, cj, ck, aq, cl, cm, cn, ar, co, R, cp, w, as int32
	var at, cq, cr, cs, au, h, ct, av, cu, aw, cv, cw, i, ax, ay, cx int32
	var cy, S, T, az, aA, aB, aC, x, p, aD, aE, U, aF, aG, aH, aI int32
	var aJ, aK, cz, V, cA, y, aL, aM, cB, cC, cD, aN, j, cE, aO, cF int32
	var aP, cG, cH, k, aQ, aR, cI, cJ, W, X, aS, aT, aU, aV, q, z int32
	var aW, aX, Y, aY, aZ, a0, a1, a2, a3, cK, Z, cL, A, a4, a5, cM int32
	var cN, cO, a6, f, cP, a7, cQ, a8, cR, cS, l, K, a9, cT, cU, aa int32
	var ab, ba, bb, bc, bd, B, r, be, bf, ac, bg, bh, bi, bj, bk, cV int32
	var bl, cW, cX, C, cY, cZ, c0, c1, bm, D, c2, c3, c4, c5, bn, bo int32
	var c6, ad, c7, E, bp, bq, c8, c9, da, br, ae, bs, g, db, bt, dc int32
	var bu, dd, de, n, L, bv, df, dg, af, ag, bw, bx, by, bz, F, bA int32
	var s, bB, ah, e, bC, bD, bE, bF, bG, dh, G, di, dj, bH, bI, bJ int32
	var bK, bL, bM, bN, t, bO, bP, o, bQ, dk, dl, dm, dn, do, N, bR int32
	var bS, bT, bU, O, bV, ai, dp, dq, H, bW, bX, bY, bZ, aj, b0, b1 int32
	var I, dr, ds, dt, du, b2, P, ak, b3, dv, b4, al, b5, dw, b6, am int32
	var b7, Q, an, ao, b8, b9, ca, cb, u, J, v, cc, cd, ce, cf, b int32
	var dx, cg, dy, ch int32
	ap = 0
	ci = m.G0
	c = ci - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cj {
	case 0:
		goto O
	case 1:
		goto P
	default:
		ch = ap
	}
Q:
	m.G0 = c + 16
	return ch
j:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = dy
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	goto j
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto b
	}
	cg = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, cg+51508, b, cg+1010)
	a = m.M
	goto b
c:
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if u == 0 {
		b = v
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		b = v
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		b = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = v
	goto a
l:
	u = 0
	J = ca
	v = cb
	goto c
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if an == 0 {
		b = ao
		goto a
	}
	ca = an
	cb = ao
	goto l
R:
	am = 228
	if 1073741823 < L {
		b = am
		goto a
	}
	b7 = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		b = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = am
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b2
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto T
	}
	b = 237
	goto a
U:
	Fn8187(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
o:
	I = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	b2 = Fn8160(m, I+846884, 8, dr, d, ds, dt, du)
	a = m.M
	if b2 != 0 {
		goto S
	}
	b = 232
	goto a
d:
	ct = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[158])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aw == 0 {
		goto V
	}
	cv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	i = cv
W:
	if i != 0 {
		goto X
	}
	u = 0
	J = h
	v = 205
	goto c
P:
	if l2 != 0 {
		goto o
	}
	b = 230
	goto a
O:
	ck = m.G5
	if l2 == ck {
		goto Y
	}
	aq = 204
	if l2 == 0 {
		b = aq
		goto a
	}
	cl = m.G1
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+68759)
	a = m.M
	b = aq
	goto a
Y:
	ar = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[156])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if w == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
	goto d
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto p
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, at, cr)
	a = m.M
	if cs != 0 {
		goto aa
	}
	b = 205
	goto a
p:
	au = Fn8169(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto d
	}
	b = 205
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
V:
	cw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	i = cw
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = m.G32
	if cx == cy {
		goto ab
	}
	x = i
	p = 0
	aD = c + 8
	aE = -2147483648
ac:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aF = Fn8159(m, x, aD, aE, U)
	a = m.M
	if p == U {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aF != 0 {
		goto ad
	}
	b = 205
	goto a
ab:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	x = S
	p = T
	aD = c + 4
	aE = 1
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	aK = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[157])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cz, V, cA)
	a = m.M
	if y == 0 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		j = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	j = y
t:
	cE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[159])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aP == 0 {
		goto ah
	}
	cG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	k = cG
ai:
	if k != 0 {
		goto aj
	}
	Q = j
	an = 0
	ao = 206
	goto m
ag:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto u
	}
	cB = m.G20
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aM, cC)
	a = m.M
	if cD != 0 {
		goto ak
	}
	b = 206
	goto a
u:
	aN = Fn8169(m, V)
	a = m.M
	if aN != 0 {
		j = aN
		goto t
	}
	b = 206
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ah:
	cH = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	k = cH
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cJ = m.G32
	if cI == cJ {
		goto al
	}
	q = 0
	z = k
	aW = c + 8
	aX = -2147483648
am:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	aY = Fn8159(m, z, aW, aX, Y)
	a = m.M
	if q == Y {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if aY != 0 {
		goto an
	}
	b = 206
	goto a
al:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	q = X
	z = W
	aW = c + 4
	aX = 1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	a3 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[157])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, Z, cL)
	a = m.M
	if A == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		f = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	f = A
y:
	cP = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[159])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a8 == 0 {
		goto ar
	}
	cR = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, a7)
	a = m.M
	l = cR
as:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto at
	}
	if 1073741823 < K {
		goto z
	}
	a9 = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cU = m.G32
	if cT == cU {
		goto au
	}
	B = l
	r = 0
	be = c + 8
	bf = -2147483648
av:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bg = Fn8159(m, B, be, bf, ac)
	a = m.M
	if r == ac {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bg != 0 {
		goto aw
	}
	b = 207
	goto a
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a5, cN)
	a = m.M
	if cO != 0 {
		goto ax
	}
	b = 207
	goto a
B:
	a6 = Fn8169(m, Z)
	a = m.M
	if a6 != 0 {
		f = a6
		goto y
	}
	b = 207
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cS = m.Env.PyObject_GetAttr(m, f, a7)
	a = m.M
	l = cS
	goto as
h:
	db = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[165])))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bu == 0 {
		goto ay
	}
	dd = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	n = dd
az:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto R
	}
	if 1073741823 < L {
		goto C
	}
	bv = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dg = m.G32
	if df == dg {
		goto aA
	}
	F = n
	bA = c + 8
	s = 0
	bB = -2147483648
aB:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	e = Fn8159(m, F, bA, bB, ah)
	a = m.M
	if s == ah {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if e != 0 {
		goto aC
	}
	b = 228
	goto a
at:
	ae = 207
	if 1073741823 < K {
		b = ae
		goto a
	}
	bs = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		b = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ae
	goto a
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	B = aa
	r = ab
	be = c + 4
	bf = 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cV = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bl {
		goto aF
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bl + 1
aF:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX
	C = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	bm = Fn8160(m, C+846852, 8, cY, d, cZ, c0, c1)
	a = m.M
	if bm == 0 {
		b = 210
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bm
	D = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	bn = Fn8160(m, D+846868, 8, c2, d, c3, c4, c5)
	a = m.M
	if bn == 0 {
		b = 217
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[157])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ad, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		g = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bp + 1
	g = E
	goto h
aG:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto F
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bq, c9)
	a = m.M
	if da != 0 {
		goto aH
	}
	b = 228
	goto a
F:
	br = Fn8169(m, ad)
	a = m.M
	if br != 0 {
		g = br
		goto h
	}
	b = 228
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ay:
	de = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	n = de
	goto az
aA:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	F = af
	bA = c + 4
	s = ag
	bB = 1
	goto aB
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = Fn8417(m, dh)
	a = m.M
	if G == 0 {
		Q = e
		an = e
		ao = 228
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, dj, c+4, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if bH == 0 {
		b = 228
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bO + 1
aL:
	bP = 229
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ca = t
		cb = bP
		goto l
	}
	bQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[169])))
	dl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[170])))
	dm = m.Env.PyDict_SetItem(m, o, dk, dl)
	a = m.M
	if dm < 0 {
		u = o
		J = t
		v = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = m.Env.PyObject_VectorcallMethod(m, do, c+4, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, t)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if N == 0 {
		b = 229
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bV + 1
aM:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[172])))
	H = m.Env.PyObject_VectorcallMethod(m, dq, c+4, int32(-2147483647), ai)
	a = m.M
	Fn8127(m, O)
	a = m.M
	bW = 230
	if H == ai {
		b = bW
		goto a
	}
	bX = Fn8395(m, l0, H, c+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if bX == 1 {
		goto U
	}
	if bX != 0 {
		b = bW
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
T:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		b4 = ak
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b3 + 1
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = dv
aN:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		b6 = al
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = dw
aO:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto b
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b9, b, aq, Z, aa, ar, ab, as, ac, at, ca, cb, au, cc, av int32
	var cd, aw, G, ce, ad, cf, H, ax, ae, af, ay, ag, az, cg, aA, ch int32
	var ci, cj, ck, w, cl, aB, aC, cm, cn, co, I, cp, cq, cr, c, h int32
	var aD, cs, aE, ct, aF, cu, cv, J, aG, cw, f, aH, cx, aI, aJ, cy int32
	var cz, cA, cB, aK, cC, x, aL, aM, cD, aN, cE, aO, cF, cG, k, cH int32
	var cI, aP, aQ, aR, cJ, aS, cK, aT, cL, cM, l, cN, K, aU, aV, aW int32
	var cO, ah, cP, y, aX, aY, cQ, cR, cS, aZ, j, cT, a0, cU, a1, cV int32
	var cW, n, L, a2, a3, a4, a5, a6, a7, cX, ai, cY, z, a8, a9, cZ int32
	var c0, c1, ba, c2, bb, c3, bc, c4, c5, g, c6, bd, be, c7, c8, c9 int32
	var da, bf, db, A, bg, bh, dc, bi, dd, bj, de, df, q, dg, B, bk int32
	var bl, dh, di, bm, N, dj, dk, dl, bn, r, dm, O, bo, bp, aj, bq int32
	var br, bs, i, dn, bt, do, bu, dp, dq, s, bv, ak, al, dr, bw, ds int32
	var bx, dt, du, t, dv, dw, am, an, by, bz, bA, bB, C, u, bC, bD int32
	var dx, bE, bF, bG, bH, bI, bJ, bK, bL, v, dy, P, bM, bN, o, p int32
	var bO, bP, D, Q, E, bQ, bR, bS, bT, ao, ap, d, bU, e, R, bV int32
	var bW, S, bX, bY, T, bZ, b0, b1, U, dz, dA, dB, V, b2, b3, W int32
	var b4, b5, X, b6, b7, b8, F int32
	var dC, dD int64
	var dE, dF float64
	_, _, _ = cl, co, dB
	Y = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == Y {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto i
	}
	if Z == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 82054
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29282
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aB = w + 7868
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto U
	}
	aC = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, w+107209, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	b8 = m.G1
	Fn8638(m, b8+82035, 919, b8+1614)
	a = m.M
	F = 0
e:
	m.G0 = b + 96
	return F
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 82054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 29282
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, U+107209, b+32)
	a = m.M
	goto i
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		F = e
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		F = e
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = e
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = 923
	if f == 0 {
		d = aH
		goto a
	}
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[177])))
	if f != aI {
		goto W
	}
	x = 1
f:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	cD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[181])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aO == 0 {
		goto X
	}
	cF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cF
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k == 0 {
		d = aH
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[182])))
	aP = Fn8745(m, k, cI)
	a = m.M
	if 0 <= aP {
		goto Z
	}
	o = k
	p = 923
c:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		d = p
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP == 0 {
		ao = o
		ap = p
		goto n
	}
	d = p
a:
	bU = m.G1
	Fn8638(m, bU+82035, d, bU+1614)
	a = m.M
	e = 0
	goto b
aa:
	cw = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	f = cw
	goto w
ab:
	cv = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[175])))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
	e = J
	goto b
z:
	cs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[176])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aF == 0 {
		goto aa
	}
	cu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	f = cu
	goto w
g:
	cp = m.G5
	if I != cp {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cr
	h = cq
	aD = b + 68
	goto z
r:
	switch l2 + -2 {
	case 0:
		ae = Y
		goto A
	case 1:
		goto ac
	default:
		goto R
	}
s:
	ca = m.G1
	cb = Fn8739(m, l3, l1+l2<<2, b+64, b+80, l2, Z, ca+82054)
	a = m.M
	if cb < 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		G = au
		goto ad
	}
	cc = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < av {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	G = aw
ad:
	if 1 < uint32(l2) {
		I = G
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ce == 0 {
		b1 = l2
		goto v
	}
	ad = l2 + 1
	if ad == 2 {
		I = G
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+80+ad<<2)))
	if cf == 0 {
		b1 = ad
		goto v
	}
	I = G
	goto g
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto t
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto u
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	if ae != 0 {
		I = ae
		goto g
	}
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto ak
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
ak:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = cj
	h = ck
	aD = b + 68
	goto z
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	ae = H
	goto A
S:
	aB = w + 8549
	goto T
U:
	aC = 2
	goto V
n:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto a
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if D == 0 {
		d = E
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		d = E
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		d = E
		goto a
	}
	ao = D
	ap = E
	goto n
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G27
	if aJ != cy {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz&-6 != 8 {
		x = 0
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = base.B2i32(cC == 1)
	goto f
am:
	cA = m.G25
	if aJ == cA {
		dE = *(*float64)(unsafe.Add(a, uint32(f)+8))
		x = base.F64_eq(dE, float64(1))
		goto f
	}
	cB = m.Env.PyObject_RichCompare(m, f, aI, int32(2))
	a = m.M
	aK = Fn8746(m, cB)
	a = m.M
	if 0 <= aK {
		x = aK
		goto f
	}
	o = f
	p = 923
	goto c
y:
	aW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[178])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[179])))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ah, cP)
	a = m.M
	if y == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		j = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	j = y
D:
	cT = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[180])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a1 == 0 {
		goto ao
	}
	cV = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	n = cV
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < L {
		goto E
	}
	a2 = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	a3 = m.Env.PyObject_IsInstance(m, h, n)
	a = m.M
	if a3 != -1 {
		goto ar
	}
	o = n
	p = 927
	goto c
X:
	cG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cG
	goto Y
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if aP == 0 {
		goto y
	}
	cJ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[181])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aT == 0 {
		goto as
	}
	cL = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	l = cL
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto au
	}
	d = 925
	goto a
as:
	cM = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	l = cM
	goto at
au:
	cN = m.G5
	K = m.Env.PyNumber_Power(m, h, l, cN)
	a = m.M
	if K == 0 {
		o = l
		p = 925
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		e = K
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		e = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = K
	goto b
an:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto G
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aY, cR)
	a = m.M
	if cS != 0 {
		goto av
	}
	d = 927
	goto a
G:
	aZ = Fn8634(m, ah)
	a = m.M
	if aZ != 0 {
		j = aZ
		goto D
	}
	d = 927
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	cW = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	n = cW
	goto ap
aw:
	dr = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[183])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bx == 0 {
		goto ax
	}
	dt = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	t = dt
ay:
	if t != 0 {
		goto az
	}
	D = s
	Q = i
	E = bv
	goto B
o:
	D = 0
	Q = ak
	E = al
	goto B
p:
	dn = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[184])))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bu == 0 {
		goto aA
	}
	dp = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, h, bt)
	a = m.M
	s = dp
aB:
	bv = 928
	if s != 0 {
		goto aw
	}
	ak = i
	al = bv
	goto o
aq:
	if L <= 1073741823 {
		goto aC
	}
	d = 927
	goto a
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a3 == a6 {
		goto aD
	}
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[178])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[185])))
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ai, cY)
	a = m.M
	if z == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		i = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	i = z
	goto p
aD:
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[176])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bc == 0 {
		goto aF
	}
	c4 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	g = c4
aG:
	if g != 0 {
		goto aH
	}
	d = 930
	goto a
aE:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto I
	}
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 != 0 {
		goto aI
	}
	d = 928
	goto a
I:
	ba = Fn8634(m, ai)
	a = m.M
	if ba != 0 {
		i = ba
		goto p
	}
	d = 928
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aF:
	c5 = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	g = c5
	goto aG
aH:
	c6 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[177])))
	if g != bd {
		goto aJ
	}
	A = 1
h:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if A == 0 {
		goto aK
	}
	dc = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[181])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bj == 0 {
		goto aL
	}
	de = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = de
aM:
	if q != 0 {
		goto aN
	}
	d = 931
	goto a
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = m.G27
	if be != c7 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c8&-6 != 8 {
		A = 0
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = base.B2i32(db == 1)
	goto h
aO:
	c9 = m.G25
	if be == c9 {
		dF = *(*float64)(unsafe.Add(a, uint32(g)+8))
		A = base.F64_eq(dF, float64(1))
		goto h
	}
	da = m.Env.PyObject_RichCompare(m, g, bd, int32(2))
	a = m.M
	bf = Fn8746(m, da)
	a = m.M
	if 0 <= bf {
		A = bf
		goto h
	}
	ak = g
	al = 930
	goto o
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G25
	if dh != di {
		goto aP
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	r = c
K:
	dm = m.G5
	O = m.Env.PyNumber_Power(m, h, r, dm)
	a = m.M
	if O == 0 {
		aj = r
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		e = O
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		e = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = O
	goto b
aL:
	df = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = df
	goto aM
aN:
	dg = m.G5
	B = m.Env.PyNumber_Power(m, h, q, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		ak = q
		al = 931
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		e = B
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		e = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = B
	goto b
L:
	bq = 933
	if aj == 0 {
		d = bq
		goto a
	}
	o = aj
	p = bq
	goto c
aP:
	N = Fn8825(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == 0 {
		d = 933
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dk = m.G25
	if dj == dk {
		r = N
		goto K
	}
	dl = Fn8826(m, b+92)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl < 0 {
		aj = bn
		goto L
	}
	r = bn
	goto K
aC:
	br = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	bs = 927
	if br != 0 {
		d = bs
		goto a
	}
	ao = j
	ap = bs
	goto n
aA:
	dq = m.Env.PyObject_GetAttr(m, h, bt)
	a = m.M
	s = dq
	goto aB
ax:
	du = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	t = du
	goto ay
az:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G32
	if dv == dw {
		goto aR
	}
	C = i
	u = 0
	bC = -2147483646
	bD = aD
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dx = Fn8624(m, C, bD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	if u == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v != 0 {
		goto aT
	}
	d = 928
	goto a
aR:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	C = am
	u = an
	bC = 3
	bD = b + 64
	goto aS
aT:
	dy = m.G5
	P = m.Env.PyNumber_Power(m, v, c, dy)
	a = m.M
	if P == 0 {
		o = v
		p = 928
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		e = P
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		e = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = P
	goto b
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ar, cR, I, as, at, aW, au, aX, av, aY, aw, aZ, ax, cS int32
	var cT, a0, J, a1, K, a2, L, a3, N, cU, ay, cV, az, O, a4, a5 int32
	var P, a6, aA, aB, aC, a7, aD, a8, Q, a9, aE, R, ba, F, cW, bb int32
	var bc, cX, cY, cZ, o, p, y, g, bd, c0, c1, be, bf, S, bg, c2 int32
	var bh, aF, bi, h, aG, bj, i, c, f, c3, c4, bk, c5, aH, bl, aI int32
	var bm, bn, aJ, aK, bo, bp, c6, c7, c8, bq, br, bs, c9, da, bt, bu int32
	var T, db, bv, bw, d, aL, q, j, dc, dd, bx, de, aM, by, aN, bz int32
	var bA, aO, aP, bB, bC, df, dg, dh, bD, bE, di, bF, dj, bG, dk, dl int32
	var bH, bI, U, k, bJ, bK, dm, dn, do, bL, dp, dq, e, aQ, aR, bM int32
	var r, dr, bN, bO, G, bP, bQ, ds, dt, V, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, z, l, b1, b2, A, du, aS, t, dv, b3, aT, b4 int32
	var aU, b5, dw, u, v, w, dx, dy, dz, b6, dA, dB, s, dC, dD, dE int32
	var b7, b8, dF, b9, ca, cb, cc, cd, ce, W, cf, cg, ch, ci, cj, X int32
	var Y, Z, aa, ab, n, ac, ad, B, x, ae, ck, cl, cm, aV, cn, co int32
	var cp, cq, cr, af, ag, ah, cs, C, D, E, ct, cu, cv, cw, ai, cx int32
	var cy, aj, cz, cA, ak, cB, cC, al, cD, cE, cF, am, dG, dH, dI, an int32
	var cG, cH, ao, cI, cJ, ap, cK, cL, aq, cM, cN, cO, H int32
	var cP, dJ, dK int64
	_, _, _ = cW, cZ, dI
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	dJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 41552
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29282
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	bb = F + 7868
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 2 {
		goto ad
	}
	bc = 4
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, F+107209, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	cO = m.G1
	Fn8914(m, cO+41542, 35, cO+1770)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 41552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29282
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, am+107209, b+32)
	a = m.M
	goto h
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c0 = m.G11
	if bd == c0 {
		goto af
	}
	c1 = m.G13
	if bd != c1 {
		goto ag
	}
af:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		bf = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
	bf = 0
ah:
	bi = 0
	h = o
	aG = bf
ai:
	bj = 0
	i = bi
	c = bj
	f = bj
b:
	if aG != 0 {
		goto aj
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c3 != c4 {
		goto ak
	}
	if bk <= i {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c5+i<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl < 1073741824 {
		bn = bl
		aJ = aH
		goto H
	}
	aK = aH
I:
	z = i + 1
	l = aK
al:
	if f == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aS = du
am:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto an
	}
	dv = m.G5
	if t != dv {
		goto ao
	}
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b3 != 0 {
		aS = b3
		goto am
	}
	aT = 0
	u = aT
	v = aT
	w = aT
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == 0 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if b6 == 0 {
		goto J
	}
	dA = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, y, l)
	a = m.M
	s = dA
aq:
	if s != 0 {
		goto ar
	}
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn8904(m, A, dD)
	a = m.M
	if dE != 0 {
		goto as
	}
	ci = c
	cj = 52
at:
	Fn8905(m, A, v, u, w)
	a = m.M
	X = 0
	Y = ci
	Z = l
	aa = h
	ab = cj
m:
	n = X
	ac = Y
	ad = Z
	B = aa
	x = 0
	ae = ab
n:
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if n == 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto f
	}
	aV = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		co = aV
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto f
	}
	co = cn
au:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if x == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	af = ad
	ag = ac
	ah = ae
p:
	cs = m.G1
	Fn8914(m, cs+41542, ah, cs+1770)
	a = m.M
	C = af
	D = ag
	E = 0
L:
	if C == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ai == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		H = E
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		H = E
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		H = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	H = E
	goto d
B:
	az = 0
	switch l2 + -2 {
	case 0:
		aA = az
		aB = az
		goto M
	case 1:
		a5 = az
		goto N
	case 2:
		goto av
	default:
		goto aa
	}
C:
	ax = 0
	cS = m.G1
	cT = Fn9075(m, l3, l1+l2<<2, b+64, ax, b+96, l2, as, cS+41552, ax)
	a = m.M
	if cT < ax {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 != 0 {
		K = a0
		goto aw
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 != 0 {
		N = a2
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
ay:
	if 1 < uint32(l2) {
		o = K
		p = N
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cU == 0 {
		cF = l2
		goto G
	}
	ay = l2 + 1
	if ay == 2 {
		o = K
		p = N
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if cV == 0 {
		cF = ay
		goto G
	}
	o = K
	p = N
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	goto D
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	goto E
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto F
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	if aA != 0 {
		aE = aA
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	aE = Q
aG:
	if aB != 0 {
		o = aE
		p = aB
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	o = aE
	p = R
	goto a
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aA = P
	aB = a5
	goto M
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a5 = O
	goto N
ab:
	bb = F + 8549
	goto ac
ad:
	bc = 2
	goto ae
ag:
	S = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if S == 0 {
		bg = 0
		af = bg
		ag = bg
		ah = 50
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c2)+112))
	if bh != 0 {
		bi = -1
		h = S
		aG = bh
		goto ai
	}
	aF = 0
	X = aF
	Y = aF
	Z = aF
	aa = S
	ab = 50
	goto m
O:
	X = 0
	Y = c
	Z = f
	aa = bZ
	ab = b0
	goto m
e:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G11
	if bs == c9 {
		goto aL
	}
	da = m.G13
	if bs != da {
		goto aM
	}
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		bu = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bt + 1
	bu = 0
aN:
	bw = 0
	d = p
	aL = bu
aO:
	q = bw
	j = f
v:
	if aL != 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto aQ
	}
	if bx <= q {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(de+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if by < 1073741824 {
		bA = by
		aO = aM
		goto Q
	}
	aP = aM
R:
	U = q + 1
	k = aP
aR:
	if j == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 == 0 {
		goto S
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bL == 0 {
		goto S
	}
	dp = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	e = dp
aS:
	aQ = 58
	aR = 0
	if e == aR {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
aT:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aU
	}
	n = e
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
aj:
	bo = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bo != 0 {
		z = i
		l = bo
		goto al
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto e
	}
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = Fn8938(m, bp, c7)
	a = m.M
	if c8 != 0 {
		goto aV
	}
	bZ = h
	b0 = 50
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
	aK = aJ
	goto I
ak:
	if bk <= i {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+16+i<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bm {
		aK = aI
		goto I
	}
	bn = bm
	aJ = aI
	goto H
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aW:
	bZ = T
	b0 = 57
	goto O
aM:
	T = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if T == 0 {
		af = f
		ag = c
		ah = 57
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bv == 0 {
		goto aW
	}
	bw = -1
	d = T
	aL = bv
	goto aO
aX:
	n = 0
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	di = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[189])))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bG == 0 {
		goto aY
	}
	dk = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, g, bF, y)
	a = m.M
	bH = dk
aZ:
	if 0 <= bH {
		goto a0
	}
	af = j
	ag = c
	ah = 61
	goto p
aP:
	bB = m.T0[aL].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bB != 0 {
		U = q
		k = bB
		goto aR
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto g
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn8938(m, bC, dg)
	a = m.M
	if dh != 0 {
		goto a1
	}
	X = 0
	Y = c
	Z = j
	aa = d
	ab = 57
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
	aP = aO
	goto R
aQ:
	if bx <= q {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		aP = aN
		goto R
	}
	bA = bz
	aO = aN
	goto Q
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aY:
	dl = m.Env.PyObject_SetAttr(m, g, bF, y)
	a = m.M
	bH = dl
	goto aZ
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		C = j
		D = c
		E = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
	C = j
	D = c
	E = g
	goto L
S:
	dq = m.Env.PyObject_GetAttr(m, g, k)
	a = m.M
	e = dq
	goto aS
T:
	goto aX
aU:
	dr = m.Env.PyObject_GetOptionalAttr(m, y, k, b+64)
	a = m.M
	if dr != 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
a3:
	G = r
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if V == 0 {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		q = U
		j = k
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		q = U
		j = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = U
	j = k
	goto v
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO != 0 {
		G = bO
		goto a4
	}
	n = e
	ac = c
	ad = k
	B = d
	x = r
	ae = aQ
	goto n
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b4 + 1
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5 + 1
a6:
	dw = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = aU
	w = dw
	goto ap
J:
	dB = m.Env.PyObject_GetAttr(m, y, l)
	a = m.M
	s = dB
	goto aq
as:
	W = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = cf
	if W == cf {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	Fn8905(m, A, v, u, w)
	a = m.M
	i = z
	f = l
	goto b
ar:
	if c == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	dF = m.Env.PyObject_SetAttr(m, g, l, s)
	a = m.M
	if dF == -1 {
		ci = s
		cj = 56
		goto at
	}
	if v == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if w == 0 {
		i = z
		c = s
		f = l
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		i = z
		c = s
		f = l
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		i = z
		c = s
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = z
	c = s
	f = l
	goto b
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, S, aO, ag, aP, ah, aQ, cX, cY, ai, aR, aj, aS int32
	var T, cZ, c0, c1, c2, c3, aT, ak, al, aU, c4, aV, aW, am, z, A int32
	var c5, c6, c7, c8, aX, c9, aY, aZ, a0, da, an, db, K, a1, a2, dc int32
	var dd, de, a3, g, df, a4, dg, a5, dh, di, e, U, a6, a7, dj, dk int32
	var a8, a9, ba, ao, bb, bc, bd, be, B, dl, ap, t, dm, bf, aq, bg int32
	var ar, bh, dn, as, k, l, bi, do, at, dp, L, bj, bk, dq, dr, ds int32
	var bl, h, dt, bm, du, bn, dv, dw, n, V, bo, dx, dy, au, av, bp int32
	var bq, br, bs, i, p, bt, bu, dz, u, bv, v, bw, bx, by, bz, bA int32
	var bB, bC, dA, aw, dB, N, bD, bE, dC, dD, dE, bF, o, dF, bG, dG int32
	var bH, dH, dI, j, ax, bI, bJ, dJ, bK, dK, bL, dL, dM, C, dN, dO int32
	var ay, az, bM, bN, bO, bP, O, bQ, D, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, dP, c, dQ, w, dR, f, dS, dT int32
	var dU, P, aA, aB, b6, b7, aC, aD, b8, aE, dV, aF, b9, dW, ca, aG int32
	var cb, aH, aI, cc, cd, aJ, ce, dX, d, W, dY, dZ, cf, aK, X, Y int32
	var cg, ch, ci, cj, ck, E, F, cl, Z, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, aL, aM, G, H, I, J, cv, aa, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, x, y, cJ, q, r, cK, cL, s, ab int32
	var cM, cN, ac, cO, cP, Q, ad, d0, d1, d2, ae, cQ, cR, af, cS, cT int32
	var cU, R int32
	var d3 int64
	_, _ = c1, d2
	cV = m.G0
	b = cV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	d3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	if l3 == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto C
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto D
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29282
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, T+107209, b)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	cU = m.G1
	Fn9258(m, cU+40199, 225, cU+3054)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 40204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 29282
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, ad+107209, b+32)
	a = m.M
	goto e
Z:
	Q = z + 2
	goto d
aa:
	Q = z + 3
	goto d
h:
	c9 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c9 != aZ {
		goto ab
	}
	a0 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[193])))
	an = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[194])))
	db = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, da, an, db)
	a = m.M
	if K == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		g = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a1 + 1
	g = K
E:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[195])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto ad
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	e = dh
ae:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto af
	}
	if 1073741823 < U {
		goto F
	}
	a6 = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a8 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, dk, b+64, int32(-2147483646), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto m
	}
	ao = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		bc = ao
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb
ah:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a9 != 0 {
		s = a9
		goto i
	}
	x = a8
	y = 228
c:
	cJ = m.G1
	Fn9258(m, cJ+40199, y, cJ+3054)
	a = m.M
	q = x
	r = 0
j:
	if q == 0 {
		s = r
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		s = r
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		s = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		R = s
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		R = s
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		R = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = s
	goto g
G:
	aT = (2 - l2) & 3
	if aT == 0 {
		am = l2
		goto ai
	}
	ak = l2
	al = b + 56 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c4 == 0 {
		Q = ak
		goto d
	}
	aV = ak + 1
	aW = aU + -1
	if aW != 0 {
		ak = aV
		al = al + 4
		aU = aW
		goto aj
	}
	am = aV
ai:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = am
	A = b + 56 + am<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		Q = z
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto al
	}
	Q = z + 1
	goto d
W:
	c2 = m.G1
	c3 = Fn9409(m, l3, aO, b+64, b+56, l2, S, c2+40204)
	a = m.M
	if c3 < 0 {
		goto e
	}
	goto G
C:
	if l2 != 2 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto h
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cX = m.G1
	cY = Fn9409(m, l3, aO, b+64, b+56, l2, S, cX+40204)
	a = m.M
	if cY < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto D
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto aa
	}
	aX = z + 4
	if aX != 2 {
		z = aX
		A = A + 16
		goto ak
	}
	goto h
o:
	x = 0
	y = 228
	goto c
H:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	x = cG
	y = cI
	goto c
p:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = as
	if aa == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		x = G
		y = J
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		x = G
		y = J
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		x = G
		y = J
		goto c
	}
	cG = G
	cH = H
	cI = J
	goto H
u:
	G = v
	H = aL
	I = 0
	J = aM
	goto p
I:
	aL = 0
	aM = 234
	goto u
af:
	if 1073741823 < U {
		goto o
	}
	cs = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	ct = 228
	cu = 0
	if cs != 0 {
		x = cu
		y = ct
		goto c
	}
	cG = cu
	cH = g
	cI = ct
	goto H
ab:
	be = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ap = dl
aq:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto ar
	}
	dm = m.G5
	if t != dm {
		goto as
	}
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bf != 0 {
		ap = bf
		goto aq
	}
	aq = 0
	as = aq
	k = aq
	l = aq
at:
	bi = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[193])))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[194])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if L == 0 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		h = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	h = L
J:
	dt = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[197])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bn == 0 {
		goto av
	}
	dv = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = dv
aw:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto ax
	}
	if 1073741823 < V {
		goto K
	}
	bo = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G32
	if dx == dy {
		goto ay
	}
	i = 0
	p = n
	bt = -2147483647
	bu = be
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dz = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[198])))
	if u == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
aB:
	v = m.Env.PyObject_Vectorcall(m, p, bu, bt, u)
	a = m.M
	if i == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if v == 0 {
		goto b
	}
	bC = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[193])))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[197])))
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aw, dB)
	a = m.M
	if N == 0 {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		o = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	o = N
N:
	dF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[199])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bH == 0 {
		goto aD
	}
	dH = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	j = dH
aE:
	ax = 234
	if j != 0 {
		goto aF
	}
	G = v
	H = 0
	I = o
	J = ax
	goto p
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aG
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a2, dd)
	a = m.M
	if de == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	a3 = Fn9265(m, an)
	a = m.M
	if a3 == 0 {
		goto o
	}
	g = a3
	goto E
ad:
	di = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	e = di
	goto ae
as:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
aI:
	dn = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	as = t
	k = ar
	l = dn
	goto at
w:
	cl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = as
	if Z == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		q = E
		r = F
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		q = E
		r = F
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		q = E
		r = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = E
	r = F
	goto j
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if b5 != 0 {
		goto aJ
	}
	c = 0
aK:
	dQ = m.G71
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G34
	if c == w {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(dR)))
	if c == f {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto O
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dU&64 == 0 {
		goto O
	}
	if w == 0 {
		goto aL
	}
	P = 1
	if c == w {
		d = P
		goto a
	}
	if c == f {
		d = P
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aA != 0 {
		goto aM
	}
	aB = c
aN:
	if aB == 0 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b6 != w {
		aB = b6
		goto aN
	}
	d = P
a:
	W = d
z:
	cf = W
aP:
	if cf != 0 {
		goto k
	}
	aK = 0
	G = aK
	H = aK
	I = aK
	J = 230
	goto p
au:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aQ
	}
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bk, dr)
	a = m.M
	if ds == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bl = Fn9265(m, at)
	a = m.M
	if bl == 0 {
		goto b
	}
	h = bl
	goto J
av:
	dw = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = dw
	goto aw
P:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto b
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if i == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto b
	}
	b4 = i
	goto P
ax:
	if 1073741823 < V {
		goto b
	}
	bZ = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ == 0 {
		b4 = h
		goto P
	}
	goto b
ay:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aS:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	i = av
	p = au
	bt = 2
	bu = b + 64
	goto az
aC:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aT
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bE, dD)
	a = m.M
	if dE == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bF = Fn9265(m, aw)
	a = m.M
	if bF == 0 {
		goto I
	}
	o = bF
	goto N
aD:
	dI = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	j = dI
	goto aE
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	dJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[200])))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bL == 0 {
		goto aU
	}
	dL = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	C = dL
aV:
	if C == 0 {
		aL = j
		aM = ax
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G32
	if dN == dO {
		goto aW
	}
	O = j
	bQ = -2147483647
	D = 0
	bR = be
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bS = Fn9251(m, O, bR, bQ)
	a = m.M
	if D == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if bS != 0 {
		E = v
		F = bS
		goto w
	}
	aL = 0
	aM = ax
	goto u
aU:
	dM = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	C = dM
	goto aV
aW:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	O = ay
	bQ = 2
	D = az
	bR = b + 64
	goto aX
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	c = dP
	goto aK
k:
	X = *(*int32)(unsafe.Add(a, uint32(B)+88))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = Y
	if X == Y {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	ci = m.G14
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		E = Y
		F = ci
		goto w
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	E = Y
	F = ck
	goto w
O:
	dY = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if dY != 0 {
		goto k
	}
	dZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	cf = dZ
	goto aP
aL:
	ca = 1
	if c == f {
		d = ca
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto a0
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 1 <= cb {
		goto a1
	}
	W = 0
	goto z
aO:
	dV = m.G23
	if w == dV {
		d = P
		goto a
	}
	aF = c
a2:
	if aF == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if b9 != f {
		aF = b9
		goto a2
	}
	d = P
	goto a
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if !(1 <= b7) {
		W = 0
		goto z
	}
	aC = aA + 16
	aD = b7 + -1
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = base.B2i32(b8 == w) | base.B2i32(b8 == f)
	if aE != 0 {
		d = aE
		goto a
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto a4
	}
	d = aE
	goto a
a3:
	dW = m.G23
	W = base.B2i32(f == dW)
	goto z
a0:
	aJ = c
a5:
	if aJ == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if ce != f {
		aJ = ce
		goto a5
	}
	d = ca
	goto a
a1:
	aH = aG + 16
	aI = cb + -1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	cd = base.B2i32(cc == f)
	if cc == f {
		d = cd
		goto a
	}
	if aI != 0 {
		aH = aH + 4
		aI = aI + -1
		goto a7
	}
	d = cd
	goto a
a6:
	dX = m.G23
	d = base.B2i32(f == dX)
	goto a
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aD, cA, aj, ak, aE, al, aF, cB, cC, aG, cD, aH, cE, aI int32
	var am, cF, U, cG, cH, cI, V, aJ, aK, W, aL, an, ao, aM, cJ, aN int32
	var cK, aO, r, cL, e, ap, aP, cM, cN, f, aQ, aR, cO, cP, aS, p int32
	var aT, aU, t, cQ, aV, aW, aX, cR, cS, cT, X, aY, aZ, a0, cU, cV int32
	var cW, cX, a1, a2, a3, a4, a5, cY, cZ, c0, c1, a6, a7, a8, c2, a9 int32
	var aq, Y, c3, c4, c5, ba, u, c6, c7, G, bb, bc, bd, c8, c9, H int32
	var be, bf, bg, bh, bi, bj, bk, ar, bl, da, db, bm, bn, bo, Z, dc int32
	var bp, j, as, aa, c, n, s, dd, de, bq, df, at, br, au, bs, av int32
	var bt, aw, bu, bv, dg, dh, di, bw, bx, d, ab, by, bz, dj, bA, dk int32
	var dl, dm, dn, I, ax, bB, bC, do, bD, dp, dq, dr, ds, dt, bE, du int32
	var bF, dv, J, dw, bG, bH, dx, dy, v, ay, bI, bJ, bK, dz, dA, dB int32
	var dC, dD, dE, dF, dG, bL, bM, dH, w, K, bN, bO, bP, bQ, bR, bS int32
	var k, o, bT, dI, az, dJ, L, bU, bV, dK, dL, dM, bW, q, dN, bX int32
	var dO, bY, dP, dQ, l, ac, bZ, b0, aA, dR, b1, b2, N, dS, O, b3 int32
	var b4, dT, dU, aB, aC, b5, b6, b7, b8, b9, x, P, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, dV, dW, dX, dY, dZ, y, z, A, B, ck int32
	var cl, C, D, E, F, cm, cn, ad, ae, af, ag, g, h, i, co, Q int32
	var R, S, cp, cq, cr, cs, ah, ct, cu, ai, cv, cw, T int32
	var d0, d1, d2, cx, cy int64
	var d3 float64
	_, _, _, _ = cI, cQ, cT, dZ
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	d0 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto n
	}
	if aj == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 70771
	cQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aV = t + 7868
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto Y
	}
	aW = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto aa
	}
	aX = t + 29282
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, t+107209, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	a0 = m.G1
	Fn10533(m, a0+70761, 71, a0+3392)
	a = m.M
	T = 0
d:
	m.G0 = b + 96
	return T
y:
	if R == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		T = Q
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		T = Q
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		T = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = Q
	goto d
a:
	co = m.G1
	Fn10533(m, co+70761, i, co+3392)
	a = m.M
	Q = 0
	R = g
	S = h
	goto y
ac:
	cU = m.G26
	if p == cU {
		goto z
	}
	cV = m.G14
	if p == cV {
		goto z
	}
	cW = m.G5
	if p != cW {
		goto ad
	}
z:
	cX = m.G26
	a3 = base.B2i32(p == cX)
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if a3 != 0 {
		goto af
	}
	k = f
	o = 0
e:
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[204])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if L == 0 {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		q = L
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bU + 1
	q = L
B:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[205])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto ah
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, q, bX)
	a = m.M
	l = dP
ai:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
		goto aj
	}
	if 1073741823 < ac {
		goto C
	}
	bZ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aA == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dR == 0 {
		goto D
	}
	b1 = 88
	b2 = m.G5
	N = m.Env.PySlice_New(m, k, b2, b2)
	a = m.M
	if N == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	O = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto E
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	if O == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dU = m.G32
	if dT == dU {
		goto ak
	}
	b9 = b + 80 | 4
	x = 0
	P = l
	ca = -2147483645
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cb = Fn10536(m, P, b9, ca)
	a = m.M
	if x == 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if cb == 0 {
		goto g
	}
	Q = cb
	R = k
	S = o
	goto y
h:
	cL = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[206])))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		f = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[206])))
	f = cN
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
an:
	aR = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aS = 0
	p = m.Env.PyObject_VectorcallMethod(m, cP, b+80, int32(-2147483646), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if p != 0 {
		goto ac
	}
	g = f
	h = aS
	i = 80
	goto a
v:
	switch l2 + -1 {
	case 0:
		an = 0
		goto I
	case 1:
		goto ao
	default:
		goto V
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
w:
	cB = m.G1
	cC = Fn10583(m, l3, l1+l2<<2, b+80, b+72, l2, aj, cB+70771)
	a = m.M
	if cC < 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG != 0 {
		am = aG
		goto ap
	}
	cD = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aH {
		goto aq
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aH + 1
aq:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	am = aI
ap:
	if l2 != 0 {
		r = am
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cF != 0 {
		r = am
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 70771
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 107829
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, U+107209, b+48)
	a = m.M
	goto n
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto w
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto x
I:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if an != 0 {
		r = an
		goto h
	}
	cJ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aN {
		goto au
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aN + 1
au:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	r = aO
	goto h
ao:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	an = W
	goto I
W:
	aV = t + 8549
	goto X
Y:
	aW = 1
	goto Z
aa:
	aX = t + 107829
	goto ab
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	h = af
	i = ag
	goto a
j:
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		g = D
		h = E
		i = F
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		g = D
		h = E
		i = F
		goto a
	}
	ad = C
	ae = D
	af = E
	ag = F
	goto i
ad:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ae
	}
	C = p
	D = f
	E = a1
	F = 80
	goto j
g:
	g = k
	h = o
	i = 88
	goto a
f:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if ck <= 1073741823 {
		goto aw
	}
	g = y
	h = z
	i = B
	goto a
af:
	cY = m.G26
	if r == cY {
		goto J
	}
	cZ = m.G14
	if r == cZ {
		goto J
	}
	c0 = m.G5
	if r != c0 {
		goto ax
	}
J:
	c1 = m.G26
	a8 = base.B2i32(r == c1)
ay:
	if a8 != 0 {
		goto az
	}
	c2 = m.G1
	a9 = 83
	aq = 0
	Y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if Y == aq {
		g = f
		h = aq
		i = a9
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[209])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = m.G33
	if c4 == c5 {
		u = Y
		goto aA
	}
	ba = Fn10584(m, Y, c3)
	a = m.M
	if ba == 0 {
		g = f
		h = aq
		i = a9
		goto a
	}
	u = ba
aA:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[210])))
	G = m.Env.PyUnicode_Concat(m, c7, u)
	a = m.M
	if G != 0 {
		goto aB
	}
	y = f
	z = 0
	A = u
	B = 82
	goto f
ax:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ay
	}
	g = f
	h = a6
	i = 81
	goto a
az:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G11
	if bl == da {
		goto aC
	}
	db = m.G13
	if bl != db {
		goto aD
	}
aC:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		j = e
		as = bm
		aa = bm
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + 1
	bo = 0
	j = e
	as = bo
	aa = bo
K:
	c = f
	n = 0
	s = as
t:
	if aa != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dd != de {
		goto aF
	}
	if bq <= s {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(df+s<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if br < 1073741824 {
		av = at
		bt = br
		goto L
	}
	aw = at
M:
	d = aw
	ab = s + 1
aG:
	if n == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[207])))
	if d == bA {
		goto N
	}
	dk = m.G5
	if d == dk {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G33
	if dl != dm {
		goto aH
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != 1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = I & 32
	bB = int32(uint32(I)>>2) & 7
	if bB == 1 {
		goto aI
	}
	if bB != 2 {
		goto aJ
	}
	if ax == 0 {
		goto aK
	}
	if I&64 != 0 {
		goto aL
	}
	bC = 28
aM:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d+bC))))
	J = do
m:
	if J != 46 {
		goto l
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G27
	dy = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[211])))
	if bH != dx {
		goto aN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay&1 == 0 {
		goto aO
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		K = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
	K = v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		c = K
		n = d
		s = ab
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		c = K
		n = d
		s = ab
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = K
	n = d
	s = ab
	goto t
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	H = Fn10536(m, c9, b+84, -2147483647)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bg = 82
	if H == 0 {
		g = f
		h = bd
		i = bg
		goto a
	}
	bh = 0
	Fn10585(m, H, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		g = f
		h = bh
		i = bg
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	bk = 82
	ar = 0
	if bj == ar {
		ad = H
		ae = f
		af = ar
		ag = bk
		goto i
	}
	g = f
	h = ar
	i = bk
	goto a
aD:
	Z = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if Z == 0 {
		g = f
		h = 0
		i = 84
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bp != 0 {
		j = Z
		as = -1
		aa = bp
		goto K
	}
	C = Z
	D = f
	E = 0
	F = 84
	goto j
R:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = c
	o = bS
	goto e
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto aP
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR == 0 {
		bS = d
		goto R
	}
aP:
	k = c
	o = d
	goto e
aQ:
	C = j
	D = c
	E = d
	F = bP
	goto j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		k = c
		o = n
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		k = c
		o = n
		goto e
	}
	bS = n
	goto R
aE:
	bu = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bu != 0 {
		d = bu
		ab = s
		goto aG
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto k
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn10580(m, bv, dh)
	a = m.M
	if di != 0 {
		goto aR
	}
	C = j
	D = c
	E = n
	F = 84
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
	aw = av
	goto M
aF:
	if bq <= s {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j+16+s<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bs {
		aw = au
		goto M
	}
	av = au
	bt = bs
	goto L
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	goto aQ
aH:
	dw = m.Env.PyObject_RichCompare(m, d, bA, int32(3))
	a = m.M
	bG = Fn10586(m, dw)
	a = m.M
	if 0 <= bG {
		goto aS
	}
	bP = 85
	goto S
aJ:
	if ax == 0 {
		goto aT
	}
	if I&64 != 0 {
		goto aU
	}
	bE = 28
aV:
	bF = d + bE
aW:
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	J = dv
	goto m
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	J = dt
	goto m
aI:
	if ax == 0 {
		goto aX
	}
	if I&64 != 0 {
		goto aY
	}
	bD = 28
aZ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bD))))
	J = dp
	goto m
aL:
	bC = 20
	goto aM
aX:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	J = dr
	goto m
aY:
	bD = 20
	goto aZ
aT:
	du = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bF = du
	goto aW
aU:
	bE = 20
	goto aV
aS:
	if bG != 0 {
		goto l
	}
	goto N
b:
	if w != 0 {
		K = w
		goto O
	}
	bP = 87
	goto S
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bJ != 0 {
		goto a1
	}
	bM = bL
a2:
	dH = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	w = dH
	goto b
aN:
	dE = m.G25
	if bH != dE {
		goto a3
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dF = m.Env.PyFloat_FromDouble(m, base.F64_add(d3, float64(1)))
	a = m.M
	w = dF
	goto b
aO:
	bJ = ay & 2
	bK = int32(uint32(ay) >> 3)
	if bK == 1 {
		goto a0
	}
	if bK != 2 {
		goto a4
	}
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cx = d1<<30 | d2
	if bJ != 0 {
		goto a5
	}
	cy = cx
a6:
	dz = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	w = dz
	goto b
a4:
	dA = m.G27
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	w = dD
	goto b
a5:
	cy = 0 - cx
	goto a6
a3:
	dG = m.Env.PyNumber_InPlaceAdd(m, c, v)
	a = m.M
	w = dG
	goto b
a1:
	bM = 0 - bL
	goto a2
ag:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto a7
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bW = Fn10540(m, az)
	a = m.M
	if bW == 0 {
		goto g
	}
	q = bW
	goto B
ah:
	dQ = m.Env.PyObject_GetAttr(m, q, bX)
	a = m.M
	l = dQ
	goto ai
D:
	dV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = m.G1
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, dW+72129, b+32)
	a = m.M
	y = k
	z = o
	A = l
	B = 88
	goto f
aj:
	if 1073741823 < ac {
		goto g
	}
	ci = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	cj = 88
	if ci == 0 {
		ad = q
		ae = k
		af = o
		ag = cj
		goto i
	}
	g = k
	h = o
	i = cj
	goto a
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	b9 = b + 80
	x = aC
	P = aB
	ca = 4
	goto al
aw:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		g = y
		h = z
		i = B
		goto a
	}
	ad = A
	ae = y
	af = z
	ag = B
	goto i
}
func Fn12374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, g, v, b1, E, R, S, ap, b2, b3, aq, b4, ar, b5 int32
	var as, T, at, b6, au, b7, av, U, aw, b8, ax, b9, ay, V, az, ca int32
	var aA, cb, aB, W, aC, cc, aD, cd, aE, X, aF, ce, aG, cf, aH, Y int32
	var aI, cg, aJ, ch, aK, Z, aL, ci, aM, cj, aN, aa, aO, ck, aP, cl int32
	var aQ, ab, cm, F, cn, co, cp, ac, aR, cq, aS, cr, cs, ct, w, cu int32
	var aT, cv, aU, cw, cx, cy, x, cz, aV, aW, cA, aX, cB, cC, aY, ad int32
	var cD, cE, cF, cG, aZ, cH, ae, af, G, o, h, p, q, r, H, s int32
	var I, J, a0, a1, cI, cJ, cK, cL, K, cM, cN, cO, L, ag, N, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, cP, cQ, cR, cS, ba, bb, cT, cU, cV int32
	var cW, bc, bd, cX, cY, cZ, c0, be, bf, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, bg, c9, da, bh, db, dc, dd, de, t, df, bi, dg, bj, dh, di int32
	var n, dj, bk, bl, dk, dl, ah, ai, bm, bn, bo, bp, y, bq, br, aj int32
	var bs, bt, bu, bv, bw, dm, ak, dn, z, bx, by, do, dp, dq, dr, ds int32
	var bz, al, dt, bA, du, bB, dv, d, c, u, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, am, dU, dV, dW, dX, dY, dZ, bC, d0, d1, l, bD, bE, bF int32
	var d2, d3, bG, bH, an, bI, bJ, bK, O, bL, bM, i, j, k, bN, bO int32
	var bP, bQ, bR, e, f, bS, A, B, bT, bU, ao, P, bV, bW, bX, bY int32
	var bZ, C int32
	var D, d4, d5, d6, d7, d8 int64
	_, _ = cp, cO
	Q = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == Q {
		C = Q
		goto d
	}
	v = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	d4 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == 0 {
		goto l
	}
	E = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < E {
		L = E
		goto e
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 107829
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, K+107209, b)
	a = m.M
	L = 0
e:
	ag = L
J:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ag)))
	if N == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	a4 = ag + 4
	if a4 == 40 {
		goto K
	}
	ag = a4
	goto J
d:
	m.G0 = b + 160
	return C
g:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	ao = 0
L:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if P == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bX = ao + 4
	if bX != 40 {
		ao = bX
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		C = B
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = B
	goto d
a:
	bS = m.G1
	Fn12319(m, bS+20450, e, bS+3254)
	a = m.M
	A = f
	B = 0
	goto g
o:
	if a9 != 0 {
		goto c
	}
	cP = m.G26
	if q == cP {
		goto p
	}
	cQ = m.G14
	if q == cQ {
		goto p
	}
	cR = m.G5
	if q != cR {
		goto M
	}
p:
	cS = m.G26
	bb = base.B2i32(q == cS)
N:
	if bb == 0 {
		goto c
	}
	cT = m.G26
	if r == cT {
		goto q
	}
	cU = m.G14
	if r == cU {
		goto q
	}
	cV = m.G5
	if r != cV {
		goto O
	}
q:
	cW = m.G26
	bd = base.B2i32(r == cW)
P:
	if bd == 0 {
		goto c
	}
	cX = m.G26
	if p == cX {
		goto r
	}
	cY = m.G14
	if p == cY {
		goto r
	}
	cZ = m.G5
	if p != cZ {
		goto Q
	}
r:
	c0 = m.G26
	bf = base.B2i32(p == c0)
R:
	c1 = m.G5
	if J != c1 {
		goto c
	}
	c2 = m.G5
	if I != c2 {
		goto c
	}
	c3 = m.G5
	if H != c3 {
		goto c
	}
	c4 = m.G5
	if h != c4 {
		goto c
	}
	if bf == 0 {
		goto c
	}
	c5 = m.G26
	if s == c5 {
		goto s
	}
	c6 = m.G14
	if s == c6 {
		goto s
	}
	c7 = m.G5
	if s != c7 {
		goto S
	}
s:
	c8 = m.G26
	bh = base.B2i32(s == c8)
T:
	if bh != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if db != 0 {
		goto i
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[218])))
	de = m.G5
	t = Fn12316(m, dd)
	a = m.M
	if t != 0 {
		goto U
	}
	e = 234
	f = de
	goto a
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	a8 = m.G1
	Fn12319(m, a8+20450, 184, a8+3254)
	a = m.M
	C = Q
	goto d
V:
	a5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= a5 {
		a9 = a5
		goto o
	}
	e = 230
	f = h
	goto a
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
W:
	cI = m.G26
	if o == cI {
		goto u
	}
	cJ = m.G14
	if o == cJ {
		goto u
	}
	cK = m.G5
	if o != cK {
		goto V
	}
u:
	cL = m.G26
	a9 = base.B2i32(o == cL)
	goto o
l:
	if l2 != 1 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cq = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto Y
	}
	cr = m.G14
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
Y:
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = m.G26
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	if w < 1073741824 {
		goto Z
	}
	cu = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
aa:
	cv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
v:
	cx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(cy)))
	if x < 1073741824 {
		goto ab
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
ac:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	ad = cA
ad:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	if 1073741823 < ad {
		goto w
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = ad + 1
w:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G14
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	af = m.G26
	G = m.G5
	o = ae
	h = G
	p = af
	q = af
	r = af
	H = G
	s = ae
	I = G
	J = G
	goto j
m:
	b2 = m.G1
	b3 = Fn12359(m, l3, l1+l2<<2, b+64, g, b+112, l2, R, b2+20530, 1)
	a = m.M
	if b3 < 0 {
		L = E
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		T = aq
		goto af
	}
	b4 = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ar {
		goto ag
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar + 1
ag:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	T = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		U = at
		goto ah
	}
	b6 = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < au {
		goto ai
	}
	b7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b7))) = au + 1
ai:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	U = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw != 0 {
		V = aw
		goto aj
	}
	b8 = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ax {
		goto ak
	}
	b9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax + 1
ak:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	V = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az != 0 {
		W = az
		goto al
	}
	ca = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aA {
		goto am
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA + 1
am:
	aB = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	W = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC != 0 {
		X = aC
		goto an
	}
	cc = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aD {
		goto ao
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	X = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF != 0 {
		Y = aF
		goto ap
	}
	ce = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aG {
		goto aq
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	Y = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI != 0 {
		Z = aI
		goto ar
	}
	cg = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aJ {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	Z = aK
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aL != 0 {
		aa = aL
		goto at
	}
	ci = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aM {
		goto au
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aM + 1
au:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aa = aN
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO != 0 {
		ab = aO
		goto av
	}
	ck = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aP {
		goto aw
	}
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(cl))) = aP + 1
aw:
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	ab = aQ
av:
	if l2 != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cm != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107829
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, F+107209, b+32)
	a = m.M
	L = E
	goto e
H:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto m
ay:
	aU = m.G26
	*(*int32)(unsafe.Add(a, uint32(aU))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if 1073741821 < w {
		goto v
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = w + 3
	goto v
Z:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(aT))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	if w != 1073741823 {
		goto ay
	}
	goto aa
az:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	if x < 1073741822 {
		goto aA
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto w
ab:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if x != 1073741823 {
		goto az
	}
	goto ac
aA:
	cC = m.G5
	aY = x + 3
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	ad = aY
	goto ad
x:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bP
	f = bQ
	goto a
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		e = i
		f = j
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		e = i
		f = j
		goto a
	}
	bP = i
	bQ = j
	bR = k
	goto x
y:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aB
	}
	e = 238
	f = d
	goto a
i:
	bw = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[219])))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[220])))
	dn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ak, dn)
	a = m.M
	if z == 0 {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		al = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bx + 1
	al = z
z:
	dt = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bA {
		goto A
	}
	du = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bB
	if bB != 0 {
		goto A
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	d = al
	goto y
c:
	da = m.G5
	if h != da {
		d = h
		goto y
	}
	goto i
M:
	ba = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto N
	}
	e = 230
	f = h
	goto a
O:
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto P
	}
	e = 231
	f = h
	goto a
Q:
	be = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= be {
		bf = be
		goto R
	}
	e = 231
	f = h
	goto a
S:
	bg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	c9 = m.G5
	if 0 <= bg {
		bh = bg
		goto T
	}
	e = 233
	f = c9
	goto a
U:
	df = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[221])))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bj == 0 {
		goto aD
	}
	dh = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	n = dh
aE:
	dj = m.G5
	if n != 0 {
		goto aF
	}
	i = 234
	j = dj
	k = t
	goto b
aD:
	di = m.Env.PyObject_GetAttr(m, t, bi)
	a = m.M
	n = di
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dl = m.G32
	if dk == dl {
		goto aG
	}
	y = n
	bq = -2147483647
	br = b + 68
	aj = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	bs = Fn12318(m, y, br, bq, 0)
	a = m.M
	Fn12307(m, aj)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	bv = m.G5
	if bs != 0 {
		A = bv
		B = bs
		goto g
	}
	e = 234
	f = bv
	goto a
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm + 1
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	y = ah
	bq = 2
	br = b + 64
	aj = ai
	goto aH
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto E
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.G5
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dp)
	a = m.M
	if dr != 0 {
		goto aK
	}
	e = 236
	f = dq
	goto a
E:
	ds = m.G5
	bz = Fn12321(m, ak)
	a = m.M
	if bz != 0 {
		al = bz
		goto z
	}
	e = 236
	f = ds
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aB:
	u = 238
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[222])))
	dy = m.Env.PyDict_SetItem(m, c, dx, o)
	a = m.M
	if dy < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[223])))
	dB = m.Env.PyDict_SetItem(m, c, dA, q)
	a = m.M
	if dB < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[224])))
	dE = m.Env.PyDict_SetItem(m, c, dD, r)
	a = m.M
	if dE < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[225])))
	dH = m.Env.PyDict_SetItem(m, c, dG, p)
	a = m.M
	if dH < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[226])))
	dK = m.Env.PyDict_SetItem(m, c, dJ, H)
	a = m.M
	if dK < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[227])))
	dN = m.Env.PyDict_SetItem(m, c, dM, I)
	a = m.M
	if dN < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[228])))
	dQ = m.Env.PyDict_SetItem(m, c, dP, J)
	a = m.M
	if dQ < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[229])))
	dT = m.Env.PyDict_SetItem(m, c, dS, s)
	a = m.M
	if dT < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dV = m.G10
	if am == dV {
		goto F
	}
	if dU&536870912 != 0 {
		goto F
	}
	dW = m.G10
	dX = m.Env.PyType_IsSubtype(m, am, dW)
	a = m.M
	if dX == 0 {
		goto aL
	}
F:
	dY = Fn12360(m, c, g)
	a = m.M
	bC = dY
aM:
	if 0 <= bC {
		goto aN
	}
	O = 241
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		e = O
		f = d
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		e = O
		f = d
		goto a
	}
	bP = O
	bQ = d
	bR = c
	goto x
aL:
	dZ = Fn12361(m, c, g)
	a = m.M
	bC = dZ
	goto aM
aN:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[230])))
	l = Fn12362(m, d, d1, c)
	a = m.M
	if l == 0 {
		O = 237
		goto aO
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bG = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto k
	}
	an = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		bJ = an
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI
aQ:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if bG != 0 {
		A = d
		B = bG
		goto g
	}
	e = 241
	f = d
	goto a
}
func Fn12485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cD, b, aC, aD, ae, af, aE, ag, aF, ah, aG, cE, cF, aH, L int32
	var aI, N, cG, ai, cH, O, aJ, aj, ak, aK, al, aL, P, aM, B, cI int32
	var aN, aO, cJ, cK, cL, c, h, aP, aQ, aR, cM, cN, v, am, aS, aT int32
	var aU, cO, cP, cQ, cR, cS, cT, cU, cV, aV, aW, cW, w, x, cX, cY int32
	var an, ao, aX, aY, aZ, a0, y, a1, C, a2, f, a3, a4, a5, a6, a7 int32
	var a8, a9, cZ, l, c0, ap, t, c1, ba, aq, bb, ar, bc, c2, Q, d int32
	var e, bd, be, c3, c4, D, bf, bg, bh, c5, bi, c6, c7, as, c8, c9 int32
	var bj, da, bk, db, dc, dd, de, z, bl, bm, bn, R, bo, bp, bq, br int32
	var E, bs, bt, F, df, u, n, dg, bu, dh, di, dj, dk, dl, at, bv int32
	var bw, au, dm, bx, av, by, dn, do, aw, dp, S, bz, T, bA, bB, bC int32
	var U, bD, bE, bF, bG, bH, bI, dq, ax, bJ, dr, ds, o, bK, dt, ay int32
	var du, G, bL, bM, V, bN, bO, bP, bQ, az, bR, bS, bT, bU, bV, bW int32
	var dv, dw, dx, bX, bY, bZ, b0, i, dy, dz, aA, aB, b1, b2, b3, b4 int32
	var A, H, b5, b6, I, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var j, k, ci, p, q, r, cj, ck, cl, cm, g, s, W, cn, co, X int32
	var cp, cq, Y, cr, cs, ct, Z, dA, dB, dC, aa, cu, cv, ab, cw, cx int32
	var ac, cy, cz, cA, J, K int32
	var dD, dE, dF, dG, cB, cC int64
	var dH float64
	_, _, _ = cI, cL, dC
	ad = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ad {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto k
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 97307
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29282
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aN = B + 7868
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto Z
	}
	aO = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, B+107209, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cA = m.G1
	Fn12399(m, cA+97294, 60, cA+2383)
	a = m.M
	J = b
	K = 0
g:
	m.G0 = J + 96
	return K
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 97307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, Z+107209, b+32)
	a = m.M
	goto k
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G27
	cN = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[233])))
	if aR != cM {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am&1 == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		x = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	x = v
E:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G32
	if cX == cY {
		goto ae
	}
	y = 0
	a1 = b + 84
	C = c
	a2 = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn12411(m, C, a1, a2)
	a = m.M
	if y == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if f != 0 {
		goto ag
	}
	a9 = m.G1
	Fn12399(m, a9+97294, 61, a9+2383)
	a = m.M
ah:
	g = b
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if W == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if X == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if Y == 0 {
		J = g
		K = s
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		J = g
		K = s
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		J = g
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = g
	K = s
	goto g
z:
	switch l2 + -2 {
	case 0:
		aj = ad
		goto H
	case 1:
		goto ai
	default:
		goto W
	}
A:
	cE = m.G1
	cF = Fn12477(m, l3, l1+l2<<2, b+80, b+64, l2, ae, cE+97307)
	a = m.M
	if cF < 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH != 0 {
		N = aH
		goto aj
	}
	L = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = L
aj:
	if 1 < uint32(l2) {
		c = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cG == 0 {
		ct = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		c = N
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+64+ai<<2)))
	if cH == 0 {
		ct = ai
		goto D
	}
	c = N
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto B
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	goto C
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if aj != 0 {
		c = aj
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	c = P
	goto b
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	aj = O
	goto H
X:
	aN = B + 8549
	goto Y
Z:
	aO = 2
	goto aa
c:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if p == 0 {
		g = q
		s = r
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		g = q
		s = r
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		g = q
		s = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	s = r
	goto h
a:
	ci = m.G1
	Fn12399(m, ci+97294, k, ci+2383)
	a = m.M
	p = j
	q = b
	r = 0
	goto c
J:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	j = cf
	k = cg
	goto a
q:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G32
	if dy == dz {
		goto as
	}
	A = 0
	H = i
	b5 = b + 80 | 4
	b6 = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	I = Fn12411(m, H, b5, b6)
	a = m.M
	if A == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	cb = 68
	if I == 0 {
		j = o
		k = cb
		goto a
	}
	Fn12486(m, I, 0)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		j = o
		k = cb
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	ce = 68
	if cd != 0 {
		j = o
		k = ce
		goto a
	}
	cf = o
	cg = ce
	ch = I
	goto J
au:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto L
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	b0 = m.G1
	Fn12399(m, b0+97294, 61, b0+2383)
	a = m.M
	goto ah
d:
	if w == 0 {
		goto au
	}
	x = w
	goto E
av:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT != 0 {
		goto aw
	}
	aW = aV
ax:
	cW = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	w = cW
	goto d
ac:
	cT = m.G25
	if aR != cT {
		goto ay
	}
	dH = *(*float64)(unsafe.Add(a, uint32(h)+8))
	cU = m.Env.PyFloat_FromDouble(m, base.F64_add(dH, float64(1)))
	a = m.M
	w = cU
	goto d
ad:
	aT = am & 2
	aU = int32(uint32(am) >> 3)
	if aU == 1 {
		goto av
	}
	if aU != 2 {
		goto az
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cB = dF<<30 | dG
	if aT != 0 {
		goto aA
	}
	cC = cB
aB:
	cO = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	w = cO
	goto d
az:
	cP = m.G27
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, h, v)
	a = m.M
	w = cS
	goto d
aA:
	cC = 0 - cB
	goto aB
ay:
	cV = m.Env.PyNumber_Add(m, h, v)
	a = m.M
	w = cV
	goto d
aw:
	aW = 0 - aV
	goto ax
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
aC:
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + 1
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	y = ao
	a1 = b + 80
	C = an
	a2 = 3
	goto af
ag:
	cZ = m.G5
	if f == cZ {
		goto e
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ap = c0
aE:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto aF
	}
	c1 = m.G5
	if t != c1 {
		goto aG
	}
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ba != 0 {
		ap = ba
		goto aE
	}
	aq = 0
	Q = aq
	d = aq
	e = aq
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
aI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	D = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if D == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	bi = b + 84
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[236])))
	c7 = m.G27
	as = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c6 != as {
		goto aJ
	}
	bj = 24
aK:
	da = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(da+bj)))
	if bk == 0 {
		goto P
	}
	db = m.G27
	dc = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, db, bi, -2147483646, 0)
	a = m.M
	z = dc
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto Q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if z == 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	if R == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	E = 0
	if d == E {
		p = E
		q = b
		r = z
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		p = E
		q = b
		r = z
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		p = E
		q = b
		r = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = E
	q = b
	r = z
	goto c
aM:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bW, dw)
	a = m.M
	if dx != 0 {
		goto aN
	}
	j = o
	k = 68
	goto a
i:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Q
	if V == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = 0
	bR = 64
	if d == az {
		j = az
		k = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		j = az
		k = bR
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	bU = 0
	bV = 64
	if bT != 0 {
		j = bU
		k = bV
		goto a
	}
	cf = bU
	cg = bV
	ch = d
	goto J
e:
	dq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[237])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		o = ax
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[237])))
	o = ds
aO:
	bK = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[238])))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[239])))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ay, du)
	a = m.M
	if G == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		i = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	i = G
	goto q
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bb + 1
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aQ:
	c2 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	Q = t
	d = c2
	e = ar
	goto aH
O:
	F = *(*int32)(unsafe.Add(a, uint32(l)+88))
	df = m.G34
	if F == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int32)(unsafe.Add(a, uint32(df)))
	if u != n {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	T = F
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	if U == 0 {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if d == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
P:
	dd = m.G27
	de = m.Env.PyObject_VectorcallDict(m, dd, bi, int32(-2147483646), int32(0))
	a = m.M
	z = de
	goto aL
aJ:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+85)))
	if c8&8 == 0 {
		goto P
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	bj = c9
	goto aK
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if bu&67108864 == 0 {
		goto aT
	}
	dh = Fn12419(m, u, n)
	a = m.M
	aw = dh
S:
	if aw == 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)+88))
	S = dp
T:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bz
	if S == bz {
		goto w
	}
	T = S
	goto aS
aT:
	di = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	if -1 < dj {
		goto j
	}
	if -1 < bu {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if dk&1073741824 == 0 {
		goto j
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dl&64 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aU
	}
	bv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bv < 1 {
		goto i
	}
	bw = bv
	au = at + 16
aV:
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if dm == n {
		S = F
		goto T
	}
	bx = bw + -1
	if bx == 0 {
		goto i
	}
	bw = bx
	au = au + 4
	goto aV
j:
	do = m.Env.PyErr_GivenExceptionMatches(m, u, n)
	a = m.M
	aw = do
	goto S
aU:
	av = u
aW:
	if av == 0 {
		goto aX
	}
	by = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if by != n {
		av = by
		goto aW
	}
	S = F
	goto T
aX:
	dn = m.G23
	aw = base.B2i32(n == dn)
	goto S
R:
	bX = Fn12421(m, ay)
	a = m.M
	if bX != 0 {
		i = bX
		goto q
	}
	j = o
	k = 68
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
as:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	A = aB
	H = aA
	b5 = b + 80
	b6 = 4
	goto at
}
