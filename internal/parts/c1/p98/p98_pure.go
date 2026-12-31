//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 60289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 29262
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+106450, b)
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
	Fn277(m, cz+60285, 689, cz+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 60289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29262
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+106450, b+32)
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
	Fn277(m, cl+60285, o, cl+2009)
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
	cH = Fn411(m, l3, aT, b+64, aq, b+80, l2, U, cG+60289, aq)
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
	cC = Fn411(m, l3, aT, b+64, am, b+80, l2, U, cB+60289, am)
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
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, e, b, dx, dy, bc, dz, dA, dB, bd, dC, aK, dD, G, be, bf int32
	var dE, dF, dG, bg, bh, aL, dH, dI, l, bi, dJ, dK, bj, dL, dM, dN int32
	var j, bk, bl, bm, bn, dO, aM, dP, H, bo, bp, dQ, dR, dS, bq, n int32
	var br, dT, dU, bs, dV, dW, dX, o, bt, bu, bv, B, bw, dY, bx, by int32
	var bz, dZ, bA, bB, d0, bC, aN, d1, bD, d2, d3, aO, bE, d4, aP, d5 int32
	var I, bF, bG, d6, d7, d8, bH, k, d9, bI, aQ, ea, bJ, eb, ec, C int32
	var ed, ee, aR, aS, bK, bL, bM, bN, bO, J, bP, D, bQ, g, bR, bS int32
	var bT, bU, bV, bW, bX, ef, eg, bY, bZ, b0, b1, b2, X, eh, b3, ei int32
	var Y, Z, aa, aT, b4, K, d, s, t, ej, ek, b5, el, aU, b6, aV int32
	var b7, aW, b8, aX, b9, ca, em, en, eo, cb, cc, cd, ce, cf, aY, c int32
	var cg, ep, eq, ch, ci, ab, cj, er, aZ, ac, ck, es, a0, ad, cl, et int32
	var cm, a1, cn, co, L, eu, ev, ew, ex, a2, cp, cq, cr, ey, ez, eA int32
	var ae, cs, af, ct, ag, cu, a3, cv, cw, cx, cy, a4, cz, N, O, P int32
	var Q, cA, cB, f, cC, cD, eB, eC, R, E, a5, eD, cE, u, eE, F int32
	var eF, S, eG, eH, cF, cG, cH, cI, cJ, cK, cL, T, U, V, W, ah int32
	var cM, cN, a6, cO, cP, ai, cQ, cR, aj, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, a7, ak, c0, c1, c2, c3, eI, eJ, eK, eL, al, am, c4, c5, an int32
	var ao, ap, aq, c6, c7, eM, eN, eO, eP, eQ, i, p, q, r, c8, c9 int32
	var da, db, ar, as, at, au, a8, av, aw, ax, ay, az, aA, aB, dc, dd int32
	var de, df, dg, dh, di, a9, aC, aD, aE, aF, aG, aH, aI, dj, dk, v int32
	var w, x, y, z, A, dl, dm, dn, do, dp, dq, dr, ds, dt, du, h int32
	var ba, eR, dv, aJ, bb int32
	_, _, _ = ex, eA, eQ
	dw = m.G0
	e = dw - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dx {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		bb = 0
	}
u:
	m.G0 = e + 48
	return bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	bb = aJ
	goto u
a:
	ba = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eR == ba {
		aJ = ba
		goto d
	}
	dv = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, dv+26314, h, dv+2009)
	a = m.M
	aJ = ba
	goto d
e:
	if x == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if A == 0 {
		h = v
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		h = v
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		h = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = v
	goto a
v:
	dj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dj {
		v = aC
		w = aE
		x = aF
		y = aG
		z = aH
		A = aI
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dk
	if dk != 0 {
		v = aC
		w = aE
		x = aF
		y = aG
		z = aH
		A = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	v = aC
	w = aE
	x = aF
	y = aG
	z = aH
	A = aI
	goto e
w:
	a9 = 0
	aC = df
	aD = dg
	aE = dh
	aF = di
	aG = a9
	aH = a9
	aI = a9
	goto v
x:
	de = 0
	df = dc
	dg = dd
	dh = de
	di = de
	goto w
y:
	dc = 1040
	dd = j
	goto x
n:
	if aw == 0 {
		v = av
		w = ax
		x = ay
		y = az
		z = aA
		A = aB
		goto e
	}
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = aB
	goto v
f:
	a8 = 0
	av = ar
	aw = as
	ax = at
	ay = au
	az = a8
	aA = a8
	aB = a8
	goto n
z:
	db = 0
	ar = da
	as = d
	at = db
	au = db
	goto f
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ar = p
	as = q
	at = 0
	au = r
	goto f
c:
	t = K
ad:
	if s != 0 {
		goto ae
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != ek {
		goto af
	}
	if b5 <= t {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(el+t<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b6 < 1073741824 {
		aW = aU
		b8 = b6
		goto B
	}
	aX = aU
C:
	aY = t + 1
	c = aX
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G13
	if cg == ep {
		goto ah
	}
	eq = m.G11
	if cg != eq {
		goto ai
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != 4 {
		L = ch
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		aZ = ci
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj + 1
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = er
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		a0 = aZ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = es
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		cm = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl + 1
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = et
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cn <= 1073741823 {
		cw = ab
		cx = ac
		cy = ad
		a4 = a1
		cz = cn
		goto E
	}
	N = ab
	O = ac
	P = ad
	Q = a1
F:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		T = N
		U = O
		V = P
		W = Q
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB == 0 {
		cH = c
		cI = N
		cJ = O
		cK = P
		cL = Q
		goto G
	}
	T = N
	U = O
	V = P
	W = Q
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if ah == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if ai == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if aj == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cW = m.Env.PySet_Contains(m, cU, cV)
	a = m.M
	if -1 < cW {
		cZ = cW
		goto I
	}
	cX = 0
	cY = Fn529(m, cU, cV)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto I
	}
	ar = 1045
	as = d
	at = cX
	au = 0
	goto f
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dJ = m.G9
	dK = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[11])))
	if bi == dJ {
		goto am
	}
	dL = m.G10
	if bi != dL {
		goto an
	}
am:
	dM = Fn260(m, l, bj)
	a = m.M
	j = dM
ao:
	bk = 0
	if j != 0 {
		goto ap
	}
	i = l
	p = 1039
	q = 0
	r = bk
	goto b
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	if l2 == aL {
		goto aq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = dI
	d = bh
	s = dH
	goto c
ab:
	dy = m.G5
	if l2 == dy {
		goto ar
	}
	bc = 1033
	if l2 == 0 {
		h = bc
		goto a
	}
	dz = m.G1
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+38840)
	a = m.M
	h = bc
	goto a
ar:
	bd = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[12])))
	dD = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aK, dD)
	a = m.M
	if G == 0 {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		l = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	l = G
	goto r
as:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	dE = m.G20
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bf, dF)
	a = m.M
	if dG != 0 {
		goto at
	}
	h = 1039
	goto a
J:
	bg = Fn278(m, aK)
	a = m.M
	if bg != 0 {
		l = bg
		goto r
	}
	h = 1039
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aq:
	ar = 1046
	as = bh
	at = aL
	au = 0
	goto f
an:
	dN = m.Env.PyObject_GetItem(m, l, bj)
	a = m.M
	j = dN
	goto ao
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	dP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aM, dP)
	a = m.M
	if H == 0 {
		goto au
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		n = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	n = H
L:
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dT = m.G9
	dU = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[13])))
	if br == dT {
		goto av
	}
	dV = m.G10
	if br != dV {
		goto aw
	}
av:
	dW = Fn260(m, n, bs)
	a = m.M
	o = dW
ax:
	if o != 0 {
		goto ay
	}
	i = n
	p = 1040
	q = j
	r = bk
	goto b
au:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto az
	}
	dQ = m.G20
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bp, dR)
	a = m.M
	if dS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bq = Fn278(m, aM)
	a = m.M
	if bq == 0 {
		goto y
	}
	n = bq
	goto L
aw:
	dX = m.Env.PyObject_GetItem(m, n, bs)
	a = m.M
	o = dX
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bv = 0
	B = m.Env.PySet_New(m, bv)
	a = m.M
	if B == 0 {
		df = 1039
		dg = j
		dh = bv
		di = o
		goto w
	}
	bw = 1039
	dY = m.Env.PySet_Add(m, B, j)
	a = m.M
	if !(0 <= dY) {
		i = B
		p = bw
		q = j
		r = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bz = 0
	dZ = m.Env.PySet_Add(m, B, o)
	a = m.M
	if !(bz <= dZ) {
		i = B
		p = bw
		q = bz
		r = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	d0 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[14])))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bD == 0 {
		goto aA
	}
	d2 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aN, bC)
	a = m.M
	aO = d2
aB:
	if aO != 0 {
		goto aC
	}
	h = 1043
	goto a
aA:
	d3 = m.Env.PyObject_GetAttr(m, aN, bC)
	a = m.M
	aO = d3
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	bE = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	aP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[15])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aP, d5)
	a = m.M
	if I == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		k = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	k = I
P:
	d9 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[16])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bJ == 0 {
		goto aE
	}
	eb = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aQ, bI)
	a = m.M
	C = eb
aF:
	if C != 0 {
		goto aG
	}
	dc = 1044
	dd = k
	goto x
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	d6 = m.G20
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bG, d7)
	a = m.M
	if d8 != 0 {
		goto aH
	}
	h = 1044
	goto a
Q:
	bH = Fn278(m, aP)
	a = m.M
	if bH != 0 {
		k = bH
		goto P
	}
	h = 1044
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aE:
	ec = m.Env.PyObject_GetAttr(m, aQ, bI)
	a = m.M
	C = ec
	goto aF
aG:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ee = m.G32
	if ed == ee {
		goto aI
	}
	bO = e + 44
	J = k
	bP = -2147483647
	D = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	bQ = 0
	g = Fn261(m, J, bO, bP, bQ)
	a = m.M
	if D == bQ {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if g != 0 {
		goto aK
	}
	h = 1044
	goto a
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	bO = e + 40
	J = aR
	bP = 2
	D = aS
	goto aJ
aK:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = m.G11
	if bX == ef {
		goto aN
	}
	eg = m.G13
	if bX != eg {
		goto aO
	}
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if bY <= 1073741823 {
		goto aP
	}
	K = 0
	d = g
	s = 0
	goto c
U:
	if 1073741823 < aT {
		K = Y
		d = Z
		s = aa
		goto c
	}
	b4 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		K = Y
		d = Z
		s = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	K = Y
	d = Z
	s = aa
	goto c
aO:
	b1 = 1044
	b2 = 0
	X = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if X != 0 {
		goto aQ
	}
	i = g
	p = b1
	q = 0
	r = b2
	goto b
aP:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	b0 = 0
	Y = b0
	Z = g
	aa = b0
	aT = bZ
	goto U
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	if b3 == 0 {
		i = g
		p = b1
		q = X
		r = b2
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = -1
	Z = X
	aa = b3
	aT = ei
	goto U
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	eM = Fn281(m)
	a = m.M
	if eM != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	eN = m.G1
	eO = m.G34
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, eN+55352, e+32)
	a = m.M
aR:
	av = 1044
	aw = d
	ax = E
	ay = ap
	az = aq
	aA = 0
	aB = 0
	goto n
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c2 == 0 {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if c3 == 0 {
		goto W
	}
	eI = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, ak, a7)
	a = m.M
	al = eI
X:
	if al != 0 {
		goto aT
	}
	da = 1046
	goto z
g:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		aJ = cd
		goto d
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	aJ = cf
	goto d
ae:
	b9 = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b9 != 0 {
		aY = t
		c = b9
		goto ag
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto g
	}
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = Fn276(m, ca, en)
	a = m.M
	if eo != 0 {
		goto aU
	}
	da = 1044
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(aW))) = b8 + 1
	aX = aW
	goto C
af:
	if b5 <= t {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b7 {
		aX = aV
		goto C
	}
	aW = aV
	b8 = b7
	goto B
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
G:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	T = cI
	U = cJ
	V = cK
	W = cL
	goto h
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	E = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E != 0 {
		goto aW
	}
	a5 = 0
	an = a5
	ao = eB + 29262
	ap = a5
	aq = a5
	goto i
aa:
	i = c
	p = 1044
	q = d
	r = 0
	goto b
ai:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aV
	}
	goto aa
E:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cz + 1
	N = cw
	O = cx
	P = cy
	Q = a4
	goto F
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs + 1
aY:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
aZ:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu + 1
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= cv {
		N = ae
		O = af
		P = ag
		Q = a3
		goto F
	}
	cw = ae
	cx = af
	cy = ag
	a4 = a3
	cz = cv
	goto E
D:
	if L < 5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	eu = m.G1
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, eu+106534, e)
	a = m.M
	goto aa
ah:
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if co == 4 {
		goto aX
	}
	L = co
	goto D
a1:
	a2 = 0
	cp = 1044
	if L < a2 {
		i = c
		p = cp
		q = d
		r = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	cq = m.G1
	if L == 1 {
		goto a2
	}
	cr = 29262
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cq + cr
	ey = m.G34
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cq+55352, e+16)
	a = m.M
	i = c
	p = cp
	q = d
	r = a2
	goto b
a2:
	cr = 107070
	goto a3
aW:
	eD = m.G1
	cE = 0
	u = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if u == 0 {
		an = 1
		ao = eD + 107070
		ap = 0
		aq = cE
		goto i
	}
	eE = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		an = 2
		ao = eE + 29262
		ap = u
		aq = cE
		goto i
	}
	eF = m.G1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if S == 0 {
		an = 3
		ao = eF + 29262
		ap = u
		aq = F
		goto i
	}
	eG = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eH = Fn409(m, eG, 4)
	a = m.M
	if !(0 <= eH) {
		av = 1044
		aw = d
		ax = E
		ay = u
		az = F
		aA = S
		aB = f
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		T = E
		U = u
		V = F
		W = S
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		T = E
		U = u
		V = F
		W = S
		goto h
	}
	cH = f
	cI = E
	cJ = u
	cK = F
	cL = S
	goto G
I:
	if cZ != 1 {
		t = aY
		goto ad
	}
	goto aS
W:
	if c1 == 0 {
		goto a4
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if eJ != 0 {
		eK = Fn430(m, ak, a7)
		a = m.M
		al = eK
		goto X
	}
a4:
	eL = Fn431(m, ak, a7)
	a = m.M
	al = eL
	goto X
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bb = al
	goto u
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
	cn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 51222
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
	aB = z + 29262
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, z+106450, b)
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
	Fn1193(m, aE+51191, 475, aE+2429)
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
	Fn1193(m, cb+51191, k, cb+2429)
	a = m.M
	O = 0
	W = j
	goto t
ad:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[19])))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		aG = af
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[20])))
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
	cp = Fn1234(m, l3, l1+l2<<2, b+56, b+72, l2, Z, co+51222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 51222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107070
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Q+106450, b+32)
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
	aB = z + 107070
	goto ac
c:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[21])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[22])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[22])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[21])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[23])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[25])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[21])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[22])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[21])))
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
	C = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[26])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[21])))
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
func Fn1451(m *base.Module, l0 int32) int32 {
	a := m.M
	var bX, d, bY, al, bZ, b0, b1, am, an, E, N, ao, ap, aq, ar, as int32
	var at, O, b2, b3, b4, b5, P, au, Q, av, b6, aw, R, b7, ax, b8 int32
	var ay, az, aA, aB, S, aC, aD, T, F, U, V, aE, b9, aF, aG, G int32
	var ca, H, cb, aH, aI, aJ, I, aK, j, l, cc, aL, cd, aM, ce, aN int32
	var W, cf, cg, ch, aO, ci, aP, cj, aQ, ck, aR, cl, aS, z, aT, aU int32
	var aV, aW, cm, cn, aX, co, cp, cq, cr, X, cs, ct, cu, cv, Y, cw int32
	var cx, aY, cy, cz, k, Z, cA, cB, cC, r, cD, aa, s, ab, aZ, cE int32
	var cF, cG, a0, a1, a2, cH, cI, o, a3, cJ, a4, t, cK, cL, cM, a5 int32
	var a6, a7, a8, ac, cN, cO, cP, i, a9, ba, J, bb, u, cQ, cR, cS int32
	var bc, bd, v, cT, cU, cV, be, bf, bg, bh, ad, cW, cX, cY, cZ, ae int32
	var c0, c1, c2, c3, af, c4, c5, c6, c7, ag, c8, c9, da, db, A, dc int32
	var dd, de, df, p, dg, bi, bj, dh, di, dj, bk, bl, B, dk, dl, dm int32
	var dn, n, do, dp, ah, bm, bn, bo, dq, dr, ds, bp, bq, C, dt, du int32
	var dv, dw, h, dx, K, dy, dz, br, ai, dA, dB, bs, dC, dD, bt, bu int32
	var dE, dF, dG, bv, bw, D, dH, dI, dJ, dK, q, dL, bx, by, dM, dN int32
	var dO, bz, bA, dP, dQ, w, bB, bC, dR, dS, dT, bD, bE, dU, dV, x int32
	var bF, bG, dW, dX, dY, bH, bI, y, bJ, bK, dZ, d0, d1, bL, bM, g int32
	var e, f, bN, bO, bP, bQ, bR, b, c, d2, bS, d3, d4, aj, bT, L int32
	var d5, bU, bV, d6, d7, d8, d9, ea, eb, bW, ak int32
	var ec, ed, ee int64
	_, _, _, _, _ = b6, dg, do, dx, dL
	bX = m.G0
	d = bX - 256
	m.G0 = d
	bY = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	if al == 0 {
		goto u
	}
	if al != l0 {
		goto v
	}
	ak = 0
e:
	m.G0 = d + 256
	return ak
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < am {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
w:
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[28]))) = E
	N = 0
	if E != 0 {
		goto x
	}
	b = N
	c = 1
a:
	d2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	if bS == 0 {
		goto y
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[28])))
	if b^1|base.B2i32(d4 == 0) != 0 {
		L = bS
		goto z
	}
	aj = m.G1
	Fn1463(m, aj+68716, c, aj+2859)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	if bT == 0 {
		goto c
	}
	L = bT
z:
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[27]))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c:
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[27])))
	if eb != 0 {
		goto A
	}
	bW = -1
B:
	ak = bW
	goto e
v:
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+105175)
	a = m.M
	ak = -1
	goto e
x:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
C:
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))) = aq
	if aq == 0 {
		b = N
		c = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30]))) = as
	if as == 0 {
		b = N
		c = 1
		goto a
	}
	at = 0
	O = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	b4 = m.Env.PyObject_SetAttrString(m, b2, O+88218, b3)
	a = m.M
	if !(at <= b4) {
		b = at
		c = 1
		goto a
	}
	b5 = m.G7
	P = *(*int32)(unsafe.Add(a, uint32(b5)))
	if P&-65536 == 51314688 {
		goto D
	}
	au = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(P) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(P)>>(uint(au)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q + 68721
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q + 57751
	av = d + 48
	b6 = m.Env.PyOS_snprintf(m, av, int32(200), Q+79204, d+au)
	a = m.M
	aw = 1
	R = 0
	b7 = m.Env.PyErr_WarnEx(m, R, av, aw)
	a = m.M
	if b7 < R {
		b = R
		c = aw
		goto a
	}
D:
	ax = 0
	b8 = m.G1
	ay = m.Env.PyTuple_New(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[31]))) = ay
	if ay == 0 {
		b = ax
		c = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+107070, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32]))) = aB
	if aB == 0 {
		b = az
		c = 1
		goto a
	}
	S = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+107070, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[33]))) = aD
	if aD == S {
		b = S
		c = 1
		goto a
	}
	T = 0
	F = T
	U = T
	V = T
E:
	aE = m.G1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+183904+F))))
	aF = b9 & 31
	aG = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aE+184160+U, aF, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	if G == aG {
		H = G
		goto f
	}
	if uint32(V) < 15 {
		H = G
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)+48))
	H = ca
f:
	if H != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aJ = m.G1
	I = aJ + 184160 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, I, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34]))) = aK
	j = 0
	l = 1
	if aK == j {
		b = j
		c = l
		goto a
	}
	cc = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, I+43, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[35]))) = aL
	if aL == 0 {
		b = j
		c = l
		goto a
	}
	cd = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, I+94, int32(96))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[36]))) = aM
	if aM == 0 {
		b = j
		c = l
		goto a
	}
	ce = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, I+190, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37]))) = aN
	if aN == 0 {
		b = j
		c = l
		goto a
	}
	W = 120
H:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+917540+W)))
	ch = m.Env.PyObject_Hash(m, cg)
	a = m.M
	if ch == -1 {
		b = j
		c = l
		goto a
	}
	aO = W + 4
	if aO != 392 {
		W = aO
		goto H
	}
	ci = m.G1
	aP = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[38]))) = aP
	if aP == 0 {
		b = j
		c = l
		goto a
	}
	cj = m.G1
	aQ = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[39]))) = aQ
	if aQ == 0 {
		b = j
		c = l
		goto a
	}
	ck = m.G1
	aR = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[40]))) = aR
	if aR == 0 {
		b = j
		c = l
		goto a
	}
	cl = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	aS = 1
	z = m.Env.PyTuple_Pack(m, aS, d)
	a = m.M
	if z == 0 {
		goto I
	}
	aT = m.G1
	aU = Fn1452(m, 0, aT+723248, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		aX = aU
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	aX = cn
J:
	if aX != 0 {
		goto g
	}
I:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto g
	}
	b = 1
	c = aS
	goto a
F:
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb+917540+F+120))) = H
	aH = U + aF
	aI = V + 1
	if aI != 64 {
		F = F + 4
		U = aH
		V = aI
		goto E
	}
	goto G
g:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp != 0 {
		goto d
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[42])))
	if cr == 0 {
		goto L
	}
	X = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[43])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	cv = m.Env.PyObject_SetAttr(m, cs, ct, cu)
	a = m.M
	if cv < 0 {
		goto d
	}
L:
	Y = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	cw = m.G1
	cx = m.Env.PyDict_GetItemString(m, Y, cw+68721)
	a = m.M
	if cx != 0 {
		goto M
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[27])))
	cz = m.Env.PyDict_SetItemString(m, Y, aY+68721, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
M:
	k = m.G1
	Z = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = k + 917908
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = k + 917888
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = k + 917868
	cA = Fn1453(m)
	a = m.M
	if cA < 0 {
		goto d
	}
	cB = Fn1454(m)
	a = m.M
	if cB < 0 {
		goto d
	}
	cC = Fn1455(m)
	a = m.M
	if cC < 0 {
		goto d
	}
	r = 1
	cD = Fn1456(m)
	a = m.M
	if 0 <= cD {
		goto N
	}
	b = r
	c = 1
	goto a
d:
	bR = 1
	b = bR
	c = bR
	goto a
N:
	aa = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ee
	s = Fn1457(m, d+48, 6)
	a = m.M
	if s == 0 {
		b = r
		c = 27
		goto a
	}
	ab = 0
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28])))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[54])))
	cG = m.Env.PyDict_SetItem(m, cE, cF, s)
	a = m.M
	if ab <= cG {
		goto O
	}
	g = s
	e = 27
	f = ab
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = r
		c = e
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		b = r
		c = e
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		b = r
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = r
	c = e
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	a2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	o = Fn1458(m, cI, d+48, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 37
		goto a
	}
	a3 = 37
	cJ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[55])))
	t = Fn1459(m, o, a4)
	a = m.M
	if t == 0 {
		g = o
		e = a3
		f = ab
		goto b
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28])))
	cM = m.Env.PyDict_SetItem(m, cL, a4, t)
	a = m.M
	if !(0 <= cM) {
		g = o
		e = a3
		f = t
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	ac = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	i = Fn1458(m, cP, d+48, 2)
	a = m.M
	if i == 0 {
		b = 1
		c = 38
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
	J = 38
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[57])))
	u = Fn1459(m, i, bb)
	a = m.M
	if u == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28])))
	cS = m.Env.PyDict_SetItem(m, cR, bb, u)
	a = m.M
	if cS < 0 {
		g = i
		e = J
		f = u
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = Fn1459(m, i, ba)
	a = m.M
	if v == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	cV = m.Env.PyDict_SetItem(m, cU, ba, v)
	a = m.M
	if cV < 0 {
		g = i
		e = J
		f = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[28])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[61])))
	cZ = m.Env.PyDict_SetItem(m, cW, cX, cY)
	a = m.M
	if !(0 <= cZ) {
		b = 1
		c = 40
		goto a
	}
	ae = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[28])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[63])))
	c3 = m.Env.PyDict_SetItem(m, c0, c1, c2)
	a = m.M
	if !(0 <= c3) {
		b = 1
		c = 41
		goto a
	}
	af = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
	c7 = m.Env.PyDict_SetItem(m, c4, c5, c6)
	a = m.M
	if !(0 <= c7) {
		b = 1
		c = 42
		goto a
	}
	ag = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[28])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	db = m.Env.PyDict_SetItem(m, c8, c9, da)
	a = m.M
	if !(0 <= db) {
		b = 1
		c = 45
		goto a
	}
	A = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	p = Fn1460(m, A+723184, dc, dd, de, df)
	a = m.M
	if p == 0 {
		b = 1
		c = 49
		goto a
	}
	dg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	bi = 0
	bj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[28])))
	di = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
	dj = m.Env.PyDict_SetItem(m, dh, di, p)
	a = m.M
	if !(bi <= dj) {
		g = p
		e = 49
		f = bi
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	B = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	n = Fn1460(m, B+723200, dk, dl, dm, dn)
	a = m.M
	if n == 0 {
		b = 1
		c = 59
		goto a
	}
	do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dp = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
P:
	bn = 0
	bo = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[28])))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[53])))
	ds = m.Env.PyDict_SetItem(m, dq, dr, n)
	a = m.M
	if !(bn <= ds) {
		g = n
		e = 59
		f = bn
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	C = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	h = Fn1460(m, C+723216, dt, du, dv, dw)
	a = m.M
	if h == 0 {
		b = 1
		c = 73
		goto a
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	K = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[74])))
	br = m.Env.PyObject_CallObject(m, dz, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = br
	ai = 73
	if br == K {
		g = h
		e = ai
		f = K
		goto b
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[62])))
	bs = Fn1461(m, dB)
	a = m.M
	if bs == 0 {
		g = h
		e = ai
		f = K
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = bs
	dD = m.G2
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = dD + 697
	bt = 0
	bu = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[28])))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[72])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, h)
	a = m.M
	if dG < bt {
		g = h
		e = ai
		f = bt
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	D = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	q = Fn1460(m, D+723232, dH, dI, dJ, dK)
	a = m.M
	if q == 0 {
		b = 1
		c = 97
		goto a
	}
	dL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bx = 0
	by = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, q)
	a = m.M
	if !(bx <= dO) {
		g = q
		e = 97
		f = bx
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[52])))
	w = Fn1461(m, dQ)
	a = m.M
	if w == 0 {
		b = 1
		c = 113
		goto a
	}
	bB = 0
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[28])))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[51])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, w)
	a = m.M
	if !(bB <= dT) {
		g = w
		e = 113
		f = bB
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto s
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[52])))
	x = Fn1461(m, dV)
	a = m.M
	if x == 0 {
		b = 1
		c = 114
		goto a
	}
	bF = 0
	bG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[28])))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[76])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, x)
	a = m.M
	if !(bF <= dY) {
		g = x
		e = 114
		f = bF
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bJ = 0
	bK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[28])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[77])))
	d1 = m.Env.PyDict_SetItem(m, dZ, d0, y)
	a = m.M
	if !(bJ <= d1) {
		g = y
		e = 1
		f = bJ
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
y:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 != 0 {
		goto c
	}
	d7 = m.G1
	d8 = m.G3
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+68716)
	a = m.M
	goto c
A:
	bW = 0
	goto B
}
func Fn1648(m *base.Module) int32 {
	a := m.M
	var K, b, k, L, l, g, N, O, n, o, P, p, q, Q, r, h int32
	var R, S, s, t, T, u, i, U, V, v, w, W, x, y, z, X int32
	var A, B, Y, C, f, Z, aa, ab, D, c, j, ac, ad, E, d, F int32
	var ae, G, e, H, af, I, J int32
	K = m.G0
	b = K - 32
	m.G0 = b
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = l
	if l == 0 {
		goto a
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, W, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = D
	if D == 0 {
		goto a
	}
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	E = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = E
	if E == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	G = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107]))) = G
	if G == 0 {
		goto a
	}
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	H = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	I = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109]))) = I
	if I != 0 {
		J = 0
		goto b
	}
a:
	J = -1
b:
	m.G0 = b + 32
	return J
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 107070
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, ac+106450, b+32)
	a = m.M
	goto b
k:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = cq
	goto c
T:
	cx = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[110])))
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
	m.Env.PyErr_SetString(m, cF, cD+52889)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 107070
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, R+106450, b)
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
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[111])))
	af = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[112])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[113])))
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
	m.Env.PyErr_SetString(m, cV, cT+53042)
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
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[114])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[115])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[116])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[117])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[119])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[114])))
	al = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[115])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[116])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[117])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[120])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[121])))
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
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aK, cJ, ah, ai, aL, cK, cL, aM, cM, aN, cN, aO, aj, cO int32
	var U, cP, cQ, cR, V, aP, aQ, ak, aR, cS, aS, cT, aT, u, c, aU int32
	var cU, cV, cW, cX, W, cY, cZ, c0, X, aV, aW, aX, aY, aZ, a0, a1 int32
	var c1, al, c2, F, a2, a3, c3, c4, c5, a4, n, c6, c7, am, an, a5 int32
	var a6, a7, a8, x, G, a9, ba, q, bb, bc, bd, be, c8, bf, c9, bg int32
	var da, db, h, bh, bi, dc, dd, de, df, bj, dg, dh, ao, bk, bl, bm int32
	var d, di, dj, dk, ap, bn, dl, dm, bo, dn, aq, do, H, bp, bq, dp int32
	var dq, dr, br, j, y, bs, ds, dt, du, I, J, bt, bu, ar, as, bv int32
	var bw, r, v, Y, Z, w, bx, by, bz, bA, bB, bC, bD, K, l, aa int32
	var bE, bF, bG, bH, dv, at, dw, L, bI, bJ, dx, dy, dz, bK, k, bL int32
	var dA, au, dB, N, bM, bN, dC, dD, dE, bO, o, dF, dG, av, aw, bP int32
	var bQ, bR, bS, z, O, bT, bU, s, bV, bW, bX, bY, dH, bZ, dI, b0 int32
	var dJ, dK, A, b1, b2, dL, dM, ax, ay, b3, b4, b5, b6, P, b7, B int32
	var b8, i, b9, ca, cb, cc, cd, ce, dN, dO, dP, dQ, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, dR, az, co, dS, dT, aA, cp, cq, dU, aB, cr int32
	var dV, dW, cs, ct, aC, aD, ab, aE, cu, cv, ac, ad, ae, cw, cx, cy int32
	var aF, aG, aH, aI, aJ, e, f, g, cz, C, D, E, Q, R, S, cA int32
	var cB, p, t, cC, cD, af, cE, cF, ag, cG, cH, T int32
	var dX int64
	_, _ = cR, c0
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	dX = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 44555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 107070
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, W+106450, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	aX = m.G1
	Fn3061(m, aX+44543, 329, aX+1860)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
b:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		T = p
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		T = p
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		T = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = p
	goto e
i:
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		p = Q
		t = S
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		p = Q
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = Q
	t = S
	goto b
c:
	if D == 0 {
		p = C
		t = E
		goto b
	}
	Q = C
	R = D
	S = E
	goto i
a:
	cz = m.G1
	Fn3061(m, cz+44543, g, cz+1860)
	a = m.M
	C = 0
	D = e
	E = f
	goto c
v:
	if a0 != 0 {
		goto ab
	}
	a1 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
	al = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[126])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if F == 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	n = F
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ad
	}
	x = 0
	G = n
	a9 = b + 60
	ba = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	q = Fn3059(m, G, a9, ba)
	a = m.M
	if x == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	c8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[127])))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bg == 0 {
		goto af
	}
	da = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	h = da
ag:
	if h != 0 {
		goto ah
	}
	aC = 0
	aD = c
	ab = q
	aE = 339
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if aC == 0 {
		aI = aD
		aJ = aE
		goto z
	}
	ac = aC
	ad = aD
	ae = aE
aj:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		e = cw
		f = ad
		g = ae
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		e = cw
		f = ad
		g = ae
		goto a
	}
	aF = ac
	aG = ad
	aH = ae
A:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = aG
	aJ = aH
z:
	e = 0
	f = aI
	g = aJ
	goto a
ak:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto v
	}
	e = aY
	f = c
	g = 338
	goto a
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
al:
	cU = m.G26
	if u == cU {
		goto B
	}
	cV = m.G14
	if u == cV {
		goto B
	}
	cW = m.G5
	if u != cW {
		goto ak
	}
B:
	cX = m.G26
	a0 = base.B2i32(u == cX)
	goto v
s:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cS = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aS {
		goto an
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS + 1
an:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	u = aT
	goto l
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	cK = m.G1
	cL = Fn3150(m, l3, l1+l2<<2, b+56, b+72, l2, ah, cK+44555)
	a = m.M
	if cL < 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		aj = aM
		goto ao
	}
	cM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto ap
	}
	cN = m.G26
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
ap:
	aO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aj = aO
ao:
	if l2 != 0 {
		u = aj
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO != 0 {
		u = aj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 44555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107070
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, U+106450, b+32)
	a = m.M
	goto f
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
k:
	e = 0
	f = c
	g = 339
	goto a
C:
	if cq != 0 {
		goto ar
	}
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[128])))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		C = aB
		D = h
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[128])))
	C = dW
	D = h
	E = c
	goto c
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+87)))
	if dh&2 == 0 {
		d = c
		goto D
	}
	ao = 0
	bk = Fn3182(m, c, ao, ao)
	a = m.M
	if bk != 0 {
		goto as
	}
	e = ao
	f = c
	g = 345
	goto a
ac:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a3, c4)
	a = m.M
	if c5 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn3064(m, al)
	a = m.M
	if a4 == 0 {
		goto k
	}
	n = a4
	goto w
ad:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	x = an
	G = am
	a9 = b + 56
	ba = 2
	goto ae
af:
	db = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	h = db
	goto ag
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	dc = m.G26
	if h == dc {
		goto G
	}
	dd = m.G14
	if h == dd {
		goto G
	}
	de = m.G5
	if h != de {
		goto aw
	}
G:
	df = m.G26
	cq = base.B2i32(h == df)
	goto C
aw:
	bj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bj {
		cq = bj
		goto C
	}
	e = h
	f = c
	g = 340
	goto a
D:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+87)))
	if dj&16 != 0 {
		goto ax
	}
	dk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[128])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		p = ap
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[128])))
	p = dm
	t = d
	goto b
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	d = bk
	goto D
ax:
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aq, do)
	a = m.M
	if H == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		j = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	j = H
I:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = d
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = m.G32
	if dt == du {
		goto aB
	}
	r = 0
	v = j
	Y = b + 60
	Z = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	w = Fn3059(m, v, Y, Z)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bD = 350
	if w == 0 {
		aI = d
		aJ = bD
		goto z
	}
	K = 0
	l = Fn3182(m, w, K, K)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == K {
		goto aC
	}
	if 1073741823 < aa {
		goto L
	}
	bE = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bH = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[124])))
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[129])))
	dw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, at, dw)
	a = m.M
	if L == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		k = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	k = L
N:
	bL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126])))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, au, dB)
	a = m.M
	if N == 0 {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		o = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	o = N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dG = m.G32
	if dF == dG {
		goto aF
	}
	z = 0
	O = o
	bT = b + 60
	bU = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	s = Fn3059(m, O, bT, bU)
	a = m.M
	if z == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if s == 0 {
		goto p
	}
	dH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[127])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if b0 == 0 {
		goto aH
	}
	dJ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, s, bZ)
	a = m.M
	A = dJ
aI:
	if A != 0 {
		goto aJ
	}
	aC = k
	aD = l
	ab = s
	aE = 351
	goto ai
Q:
	e = 0
	f = d
	g = 350
	goto a
ay:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aK
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bq, dq)
	a = m.M
	if dr == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	br = Fn3064(m, aq)
	a = m.M
	if br == 0 {
		goto Q
	}
	j = br
	goto I
q:
	e = 0
	f = l
	g = 351
	goto a
p:
	ac = k
	ad = l
	ae = 351
	goto aj
aL:
	aA = 0
	cp = Fn3182(m, i, aA, aA)
	a = m.M
	if cp == aA {
		goto aM
	}
	Q = cp
	R = i
	S = l
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(az))) = co + 1
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[128])))
	C = dT
	D = i
	E = l
	goto c
R:
	e = i
	f = l
	g = 353
	goto a
S:
	if cm == 0 {
		goto aO
	}
	cn = m.Env.PyObject_Size(m, i)
	a = m.M
	if cn == -1 {
		goto R
	}
	if cn < 2 {
		goto aL
	}
aO:
	dR = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[128])))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	if co <= 1073741823 {
		goto aN
	}
	C = az
	D = i
	E = l
	goto c
aC:
	if 1073741823 < aa {
		e = K
		f = d
		g = bD
		goto a
	}
	ck = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 350
	if ck != 0 {
		e = K
		f = d
		g = cl
		goto a
	}
	aF = w
	aG = d
	aH = cl
	goto A
az:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if ch <= 1073741823 {
		goto aP
	}
	e = cg
	f = d
	g = 350
	goto a
aB:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
aR:
	ar = 2
	as = b + 56
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		r = J
		v = I
		Y = as
		Z = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = J
	v = I
	Y = as
	Z = ar
	goto m
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aS
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bJ, dy)
	a = m.M
	if dz == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bK = Fn3064(m, at)
	a = m.M
	if bK == 0 {
		goto q
	}
	k = bK
	goto N
aE:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bN, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn3064(m, au)
	a = m.M
	if bO == 0 {
		goto p
	}
	o = bO
	goto O
aF:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	z = aw
	O = av
	bT = b + 56
	bU = 2
	goto aG
aH:
	dK = m.Env.PyObject_GetAttr(m, s, bZ)
	a = m.M
	A = dK
	goto aI
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = m.G32
	if dL == dM {
		goto aW
	}
	P = k
	b7 = b + 60
	B = 0
	b8 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	i = Fn3059(m, P, b7, b8)
	a = m.M
	if B == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if i == 0 {
		goto q
	}
	dN = m.G26
	if i == dN {
		goto X
	}
	dO = m.G14
	if i == dO {
		goto X
	}
	dP = m.G5
	if i != dP {
		goto aY
	}
X:
	dQ = m.G26
	cm = base.B2i32(i == dQ)
	goto S
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	P = ax
	b7 = b + 56
	B = ay
	b8 = 2
	goto aX
aY:
	cf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cf {
		cm = cf
		goto S
	}
	goto R
aP:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	cj = 350
	if ci == 0 {
		aF = j
		aG = d
		aH = cj
		goto A
	}
	e = cg
	f = d
	g = cj
	goto a
aM:
	e = i
	f = l
	g = 356
	goto a
ar:
	cs = 0
	ct = Fn3182(m, h, cs, cs)
	a = m.M
	if ct != 0 {
		Q = ct
		R = h
		S = c
		goto i
	}
	e = h
	f = c
	g = 342
	goto a
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cN, b, cO, am, an, aO, cP, cQ, w, Y, cR, cS, cT, Z, aP int32
	var D, aQ, cU, ao, cV, E, aR, aa, cW, cX, cY, aS, aT, aU, cZ, c0 int32
	var c1, aV, k, c2, c3, ap, aq, aW, aX, aY, aZ, z, F, a0, a1, c4 int32
	var i, a2, a3, a4, a5, ab, c5, c6, c7, c8, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, c9, ar, da, G, bf, bg, db, dc, dd, bh, l, de, df int32
	var as, at, bi, bj, bk, bl, bm, A, H, bn, c, bo, bp, bq, br, u int32
	var bs, dg, au, dh, I, bt, bu, bv, di, dj, dk, av, dl, J, aw, bw int32
	var bx, dm, ax, dn, K, by, bz, bA, do, dp, dq, ay, dr, L, az, bB int32
	var bC, ds, aA, dt, N, bD, bE, du, dv, dw, bF, n, dx, dy, aB, aC int32
	var bG, bH, bI, bJ, B, bK, O, bL, h, bM, bN, bO, bP, bQ, dz, dA int32
	var bR, bS, bT, bU, aD, ac, dB, bV, dC, aE, ad, ae, af, bW, ag, d int32
	var P, x, o, dD, dE, bX, dF, aF, bY, aG, bZ, b0, aH, aI, b1, b2 int32
	var dG, dH, dI, b3, b4, b5, v, b6, b7, b8, dJ, aJ, dK, Q, b9, ca int32
	var dL, dM, dN, cb, p, dO, dP, aK, aL, cc, cd, ce, cf, R, cg, C int32
	var ch, dQ, j, ci, cj, ck, cl, dR, dS, dT, dU, cm, cn, co, cp, dV int32
	var cq, dW, cr, dX, cs, dY, dZ, y, ct, cu, cv, aM, cw, cx, cy, cz int32
	var ah, ai, S, aj, ak, cA, cB, T, U, V, W, cC, cD, cE, e, f int32
	var g, cF, q, r, s, cG, cH, cI, cJ, t, al, cK, cL, cM, X int32
	var d0 int64
	_, _ = cT, cY
	aN = 0
	cN = m.G0
	b = cN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cO = m.G1
	d0 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	if l3 == aN {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 107070
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aa+106450, b)
	a = m.M
b:
	cM = m.G1
	Fn3396(m, cM+48677, 134, cM+2957)
	a = m.M
	X = 0
g:
	m.G0 = b + 80
	return X
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = t
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		X = t
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		X = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = t
	goto g
d:
	if q == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		t = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		t = s
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
	goto c
a:
	cF = m.G1
	Fn3396(m, cF+48677, g, cF+2957)
	a = m.M
	q = e
	r = f
	s = 0
	goto d
y:
	e = 0
	f = cE
	g = 135
	goto a
z:
	cE = 0
	goto y
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = m.G32
	if c2 == c3 {
		goto ad
	}
	z = 0
	F = k
	a0 = b + 68
	a1 = -2147483646
ae:
	c4 = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn3393(m, F, a0, a1)
	a = m.M
	if z == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	ab = 0
	if i == ab {
		cE = ab
		goto y
	}
	c5 = m.G26
	if i == c5 {
		goto B
	}
	c6 = m.G14
	if i == c6 {
		goto B
	}
	c7 = m.G5
	if i != c7 {
		goto af
	}
B:
	c8 = m.G26
	a8 = base.B2i32(i == c8)
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if a8 == 0 {
		goto ah
	}
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		t = bb
		goto c
	}
	bd = m.G26
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	t = bd
	goto c
ai:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aj
	}
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aU, c0)
	a = m.M
	if c1 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aV = Fn3399(m, ao)
	a = m.M
	if aV == 0 {
		goto z
	}
	k = aV
	goto j
ak:
	if w == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132])))
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ao, cV)
	a = m.M
	if E == 0 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		k = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aR + 1
	k = E
	goto j
w:
	if l2 != 1 {
		goto ac
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	D = Z
	goto l
x:
	cP = m.G1
	cQ = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, am, cP+48700)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cQ < 0 {
		goto ak
	}
	if l2 != 0 {
		D = w
		goto l
	}
	if w != 0 {
		D = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 48700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 107070
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Y+106450, b+32)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	z = aq
	F = ap
	a0 = b + 64
	a1 = 3
	goto ae
m:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		e = T
		f = U
		g = V
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		e = T
		f = U
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = T
	f = U
	g = V
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ak == 0 {
		e = ah
		f = ai
		g = aj
		goto a
	}
	T = ah
	U = ai
	V = aj
	W = ak
	goto m
F:
	ah = cw
	ai = cx
	S = cy
	aj = cz
	ak = 0
	goto n
af:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ag
	}
	cw = a6
	cx = 0
	cy = i
	cz = 135
	goto F
ah:
	be = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[131])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[133])))
	da = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ar, da)
	a = m.M
	if G == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		l = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	l = G
G:
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	df = m.G32
	if de == df {
		goto aq
	}
	bm = b + 68
	A = 0
	H = l
	bn = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c = Fn3393(m, H, bm, bn)
	a = m.M
	if A == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	u = 0
	if c == u {
		aM = u
		goto p
	}
	bs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[131])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[134])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if I == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if bt < 1073741824 {
		goto at
	}
	if c != I {
		goto q
	}
f:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[135])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if N == 0 {
		goto au
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
I:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G32
	if dx == dy {
		goto av
	}
	B = 0
	bK = b + 68
	O = n
	bL = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	h = Fn3393(m, O, bK, bL)
	a = m.M
	if B == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if h != 0 {
		goto ax
	}
	e = c
	f = 0
	g = 139
	goto a
p:
	e = 0
	f = aM
	g = 137
	goto a
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto ay
	}
	db = m.G20
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bg, dc)
	a = m.M
	if dd == 0 {
		aM = ab
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bh = Fn3399(m, ar)
	a = m.M
	if bh == 0 {
		aM = ab
		goto p
	}
	l = bh
	goto G
aq:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bm = b + 64
	A = at
	H = as
	bn = 2
	goto ar
s:
	T = c
	U = v
	V = 140
	W = d
	goto m
e:
	ct = m.G14
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		q = c
		r = y
		s = ct
		goto d
	}
	cv = m.G14
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	q = c
	r = y
	s = cv
	goto d
q:
	bx = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[131])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[136])))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ax, dn)
	a = m.M
	if K == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by < 1073741824 {
		goto aC
	}
	if c == K {
		goto f
	}
	y = 0
	goto e
L:
	if 1073741823 < aw {
		goto M
	}
	bw = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if c == J {
		goto f
	}
	goto q
as:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto N
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bv, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	e = c
	f = u
	g = 138
	goto a
at:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	J = I
	aw = bu
	goto L
N:
	av = Fn3399(m, au)
	a = m.M
	if av != 0 {
		goto aE
	}
	e = c
	f = u
	g = 138
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aE:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	J = av
	aw = dl
	goto L
M:
	if c == J {
		goto f
	}
	goto q
O:
	if 1073741823 < az {
		goto P
	}
	bB = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto f
	}
	y = 0
	goto e
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto Q
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bA, dp)
	a = m.M
	if dq != 0 {
		goto aF
	}
	e = c
	f = u
	g = 138
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	L = K
	az = bz
	goto O
Q:
	ay = Fn3399(m, ax)
	a = m.M
	if ay != 0 {
		goto aG
	}
	e = c
	f = u
	g = 138
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aG:
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	L = ay
	az = dr
	goto O
P:
	if c == L {
		goto f
	}
	y = 0
	goto e
au:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto R
	}
	du = m.G20
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw != 0 {
		goto aH
	}
	e = c
	f = u
	g = 139
	goto a
R:
	bF = Fn3399(m, aA)
	a = m.M
	if bF != 0 {
		n = bF
		goto I
	}
	e = c
	f = u
	g = 139
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
av:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	B = aC
	bK = b + 64
	O = aB
	bL = 2
	goto aw
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dz = m.G11
	if bQ == dz {
		goto aK
	}
	dA = m.G13
	if bQ != dA {
		goto aL
	}
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bR <= 1073741823 {
		goto aM
	}
	ag = 0
	d = h
	P = 0
t:
	x = ag
	o = 0
aN:
	if P != 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != dE {
		goto aP
	}
	if bX <= x {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dF+x<<2)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bY < 1073741824 {
		b0 = bY
		aH = aF
		goto T
	}
	aI = aF
U:
	b5 = x + 1
	v = aI
aQ:
	if o == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[131])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[132])))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aJ, dK)
	a = m.M
	if Q == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		p = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9 + 1
	p = Q
V:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dP = m.G32
	if dO == dP {
		goto aS
	}
	R = p
	cg = -2147483646
	C = 0
	ch = b + 68
aT:
	dQ = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn3393(m, R, ch, cg)
	a = m.M
	if C == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto W
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if j == 0 {
		goto s
	}
	dR = m.G26
	if j == dR {
		goto X
	}
	dS = m.G14
	if j == dS {
		goto X
	}
	dT = m.G5
	if j != dT {
		goto aU
	}
X:
	dU = m.G26
	cn = base.B2i32(j == dU)
aV:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if cn == 0 {
		x = b5
		o = v
		goto aN
	}
	dV = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < cq {
		goto aW
	}
	dW = m.G26
	*(*int32)(unsafe.Add(a, uint32(dW))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = m.G26
	if cr <= 1073741823 {
		goto aX
	}
	q = c
	r = v
	s = dX
	goto d
Z:
	if 1073741823 < aE {
		ag = ad
		d = ae
		P = af
		goto t
	}
	bW = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		ag = ad
		d = ae
		P = af
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ag = ad
	d = ae
	P = af
	goto t
aL:
	bU = 139
	aD = 0
	ac = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ac == aD {
		cw = c
		cx = aD
		cy = h
		cz = bU
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+112))
	if bV == 0 {
		ah = c
		ai = aD
		S = h
		aj = bU
		ak = ac
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = dC
	ad = -1
	ae = ac
	af = bV
	goto Z
aM:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	bT = 0
	aE = bS
	ad = bT
	ae = h
	af = bT
	goto Z
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		y = o
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = o
	goto e
aO:
	b1 = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b1 != 0 {
		b5 = x
		v = b1
		goto aQ
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto h
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = Fn3420(m, b2, dH)
	a = m.M
	if dI != 0 {
		goto aY
	}
	T = c
	U = o
	V = 139
	W = d
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0 + 1
	aI = aH
	goto U
aP:
	if bX <= x {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bZ {
		aI = aG
		goto U
	}
	b0 = bZ
	aH = aG
	goto T
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aZ
	}
	dL = m.G20
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cb = Fn3399(m, aJ)
	a = m.M
	if cb == 0 {
		goto s
	}
	p = cb
	goto V
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cc + 1
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	R = aK
	cg = 3
	C = aL
	ch = b + 64
	goto aT
aU:
	cm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cm {
		cn = cm
		goto aV
	}
	ah = c
	ai = v
	S = j
	aj = 140
	ak = d
	goto n
aX:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	dY = m.G26
	if cs != 0 {
		q = c
		r = v
		s = dY
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dZ = m.G26
	q = c
	r = v
	s = dZ
	goto d
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ck, b, cl, ag, ah, aC, cm, cn, v, F, co, cp, cq, G, aD int32
	var c, aE, cr, aF, cs, aG, ct, H, cu, cv, cw, aH, aI, cx, k, z int32
	var aJ, cy, cz, cA, cB, aK, aL, aM, aN, aO, cC, aP, cD, aQ, cE, cF int32
	var l, cG, cH, cI, cJ, aR, aS, aT, aU, aV, cK, aW, cL, aX, cM, cN int32
	var n, cO, cP, cQ, cR, aY, aZ, a0, a1, a2, cS, a3, cT, a4, cU, cV int32
	var o, a5, cW, cX, cY, cZ, a6, a7, a8, a9, ba, c0, bb, c1, bc, c2 int32
	var c3, d, ai, aj, c4, bd, be, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, I, dg, ak, J, bf, r, dh, di, bg, bh, bi, dj, al, bj int32
	var dk, dl, dm, dn, bk, do, bl, dp, dq, e, w, am, dr, bm, bn, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, K, dD, an, L, bo, f int32
	var dE, bp, dF, bq, dG, dH, g, br, bs, bt, ao, dI, bu, bv, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, N, bw, dU, ap, O, bx, j int32
	var dV, by, dW, bz, dX, dY, h, aq, dZ, bA, bB, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, P, eb, Q, ar, bC, q, as, ec, ed, ee int32
	var bD, ef, eg, eh, bE, at, au, av, aw, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, ei, bN, ej, bO, ek, el, p, bP, em, en, eo, ep, bQ, bR, bS int32
	var bT, bU, eq, bV, er, bW, es, et, i, R, ax, eu, bX, bY, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, S, eG, ay, T, bZ, s, eH int32
	var eI, A, b0, b1, b2, b3, b4, az, b5, b6, aA, b7, b8, U, V, b9 int32
	var eJ, B, C, D, ca, t, cb, cc, cd, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, ce, eK, x, y, cf, cg, u, af, ch, ci, cj, E int32
	var eL int64
	_, _ = cq, cw
	aB = 0
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cl = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eL
	if l3 == aB {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 6023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 107070
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, H+106450, b)
	a = m.M
b:
	cj = m.G1
	Fn5307(m, cj+5984, 193, cj+1509)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
s:
	z = 194
	aJ = 0
	if k == aJ {
		t = z
		goto a
	}
	cy = m.G26
	if k == cy {
		goto t
	}
	cz = m.G14
	if k == cz {
		goto t
	}
	cA = m.G5
	if k != cA {
		goto Y
	}
t:
	cB = m.G26
	aM = base.B2i32(k == cB)
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if aM == 0 {
		goto v
	}
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[140])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto aa
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	l = cE
ab:
	if l == 0 {
		t = z
		goto a
	}
	cG = m.G26
	if l == cG {
		goto w
	}
	cH = m.G14
	if l == cH {
		goto w
	}
	cI = m.G5
	if l != cI {
		goto ac
	}
w:
	cJ = m.G26
	aT = base.B2i32(l == cJ)
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if aT == 0 {
		goto v
	}
	cK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[141])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aX == 0 {
		goto ae
	}
	cM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	n = cM
af:
	if n == 0 {
		t = z
		goto a
	}
	cO = m.G26
	if n == cO {
		goto y
	}
	cP = m.G14
	if n == cP {
		goto y
	}
	cQ = m.G5
	if n != cQ {
		goto ag
	}
y:
	cR = m.G26
	a0 = base.B2i32(n == cR)
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if a0 != 0 {
		goto ai
	}
v:
	cS = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[139])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a4 == 0 {
		goto aj
	}
	cU = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	o = cU
ak:
	a5 = 195
	if o == 0 {
		t = a5
		goto a
	}
	cW = m.G26
	if o == cW {
		goto A
	}
	cX = m.G14
	if o == cX {
		goto A
	}
	cY = m.G5
	if o != cY {
		goto al
	}
A:
	cZ = m.G26
	a8 = base.B2i32(o == cZ)
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if a8 == 0 {
		goto an
	}
	c0 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[139])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bc == 0 {
		goto ao
	}
	c2 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	d = c2
ap:
	ai = 196
	if d == 0 {
		t = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G33
	if aj != c4 {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd <= 1073741823 {
		goto ar
	}
	r = d
i:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
	bg = m.Env.PyUnicode_Concat(m, di, r)
	a = m.M
	if bg == 0 {
		br = r
		bs = ai
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	b9 = bg
as:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = b9
	y = eJ
j:
	if y == 0 {
		u = x
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		u = x
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = x
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		E = u
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		E = u
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = u
	goto d
at:
	cx = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	k = cx
	goto s
au:
	if v == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
k:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	cr = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[138])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aG == aE {
		goto at
	}
	ct = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	k = ct
	goto s
q:
	if l2 != 1 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto k
r:
	cm = m.G1
	cn = Fn5347(m, l3, l1+l2<<2, b+64, b+60, l2, ag, cm+6023)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn < 0 {
		goto au
	}
	if l2 != 0 {
		c = v
		goto k
	}
	if v != 0 {
		c = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 6023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107070
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, F+106450, b+32)
	a = m.M
	goto b
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto r
f:
	Fn5289(m, aa)
	a = m.M
	Fn5289(m, ac)
	a = m.M
	Fn5289(m, ae)
	a = m.M
	Fn5289(m, ab)
	a = m.M
	ce = m.G1
	Fn5307(m, ce+5984, ad, ce+1509)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = aJ
	y = eK
	goto j
g:
	aa = 0
	ab = W
	ac = X
	ad = Y
	ae = Z
	goto f
E:
	cd = 0
	W = cb
	X = cd
	Y = cc
	Z = cd
	goto g
a:
	cb = 0
	cc = t
	goto E
c:
	ca = 0
	aa = B
	ab = C
	ac = ca
	ad = D
	ae = ca
	goto f
Y:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aL < aK {
		B = k
		C = aK
		D = z
		goto c
	}
	aM = aL
	goto Z
h:
	B = U
	C = 0
	D = V
	goto c
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = m.G33
	if ao != dI {
		goto ay
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if bu <= 1073741823 {
		goto az
	}
	j = g
l:
	dV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[141])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bz == 0 {
		goto aA
	}
	dX = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	h = dX
aB:
	if h != 0 {
		goto aC
	}
	W = 0
	X = f
	Y = w
	Z = j
	goto g
C:
	bt = 0
	W = bt
	X = br
	Y = bs
	Z = bt
	goto g
ai:
	dn = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[138])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bl == 0 {
		goto aD
	}
	dp = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	e = dp
aE:
	w = 199
	if e == 0 {
		t = w
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dr = m.G33
	if am != dr {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto aG
	}
	f = e
m:
	dE = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[140])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bq == 0 {
		goto aH
	}
	dG = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	g = dG
aI:
	if g != 0 {
		goto ax
	}
	br = f
	bs = w
	goto C
aa:
	cF = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	l = cF
	goto ab
ac:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aS < aR {
		B = l
		C = aR
		D = z
		goto c
	}
	aT = aS
	goto ad
ae:
	cN = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	n = cN
	goto af
ag:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aZ < aY {
		B = n
		C = aY
		D = z
		goto c
	}
	a0 = aZ
	goto ah
aj:
	cV = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	o = cV
	goto ak
al:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a7 < a6 {
		B = o
		C = a6
		D = a5
		goto c
	}
	a8 = a7
	goto am
an:
	dj = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[143])))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		b9 = al
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[143])))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = dl
	y = dm
	goto j
ao:
	c3 = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	d = c3
	goto ap
F:
	if 1073741823 < ak {
		r = J
		goto i
	}
	bf = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		r = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = J
	goto i
aq:
	c5 = m.G27
	if aj != c5 {
		goto aJ
	}
	c6 = m.G27
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+44))
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	I = c8
G:
	if I == 0 {
		U = d
		V = ai
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = dg
	J = I
	goto F
ar:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	ak = be
	J = d
	goto F
aJ:
	c9 = m.G25
	if aj == c9 {
		da = m.G25
		db = *(*int32)(unsafe.Add(a, uint32(da)+44))
		dc = m.T0[db].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		I = dc
		goto G
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[144])))
	df = m.Env.PyObject_Format(m, d, de)
	a = m.M
	I = df
	goto G
aD:
	dq = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	e = dq
	goto aE
H:
	if 1073741823 < an {
		f = L
		goto m
	}
	bo = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		f = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = L
	goto m
aF:
	ds = m.G27
	if am != ds {
		goto aK
	}
	dt = m.G27
	du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = dv
I:
	if K == 0 {
		U = e
		V = w
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	an = dD
	L = K
	goto H
aG:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	an = bn
	L = e
	goto H
aK:
	dw = m.G25
	if am == dw {
		dx = m.G25
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = dz
		goto I
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[144])))
	dC = m.Env.PyObject_Format(m, e, dB)
	a = m.M
	K = dC
	goto I
aH:
	dH = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	g = dH
	goto aI
J:
	if 1073741823 < ap {
		j = O
		goto l
	}
	bx = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		j = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = O
	goto l
ay:
	dJ = m.G27
	if ao != dJ {
		goto aL
	}
	dK = m.G27
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
	dM = m.T0[dL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	N = dM
K:
	if N != 0 {
		goto aM
	}
	bw = 0
	aa = g
	ab = bw
	ac = f
	ad = w
	ae = bw
	goto f
az:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	ap = bv
	O = g
	goto J
aL:
	dN = m.G25
	if ao == dN {
		dO = m.G25
		dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
		dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		N = dQ
		goto K
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[144])))
	dT = m.Env.PyObject_Format(m, g, dS)
	a = m.M
	N = dT
	goto K
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = dU
	O = N
	goto J
aA:
	dY = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	h = dY
	goto aB
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dZ = m.G33
	if aq != dZ {
		goto aN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if bA <= 1073741823 {
		goto aO
	}
	q = h
n:
	as = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	bF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bG = Fn5356(m, b+64, 6, ef+eg+eh+22, bE<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bE)>>(uint(av)%32))&aw|(bD<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bD)>>(uint(av)%32))&aw)|(bF<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(bF)>>(uint(av)%32))&aw))
	a = m.M
	if bG == 0 {
		W = q
		X = f
		Y = w
		Z = j
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	ei = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[139])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bO == 0 {
		goto aP
	}
	ek = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	p = ek
aQ:
	bP = 200
	if p == 0 {
		t = bP
		goto a
	}
	em = m.G26
	if p == em {
		goto O
	}
	en = m.G14
	if p == en {
		goto O
	}
	eo = m.G5
	if p != eo {
		goto aR
	}
O:
	ep = m.G26
	bS = base.B2i32(p == ep)
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if bS == 0 {
		goto o
	}
	eq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[139])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bW == 0 {
		goto aT
	}
	es = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	i = es
aU:
	R = 201
	if i == 0 {
		t = R
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eu = m.G33
	if ax != eu {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if bX <= 1073741823 {
		goto aW
	}
	s = i
p:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[148])))
	A = m.Env.PyUnicode_Concat(m, eI, s)
	a = m.M
	if A == 0 {
		cb = s
		cc = R
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	b2 = Fn5357(m, b+92, A)
	a = m.M
	if b2 == 0 {
		U = A
		V = R
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		u = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = b8
	y = b8
	goto j
S:
	if 1073741823 < ar {
		q = Q
		goto n
	}
	bC = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		q = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = Q
	goto n
aN:
	d0 = m.G27
	if aq != d0 {
		goto aX
	}
	d1 = m.G27
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	P = d3
T:
	if P != 0 {
		goto aY
	}
	aa = h
	ab = 0
	ac = f
	ad = w
	ae = j
	goto f
aO:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	Q = h
	ar = bB
	goto S
aX:
	d4 = m.G25
	if aq == d4 {
		d5 = m.G25
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		P = d7
		goto T
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[144])))
	ea = m.Env.PyObject_Format(m, h, d9)
	a = m.M
	P = ea
	goto T
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = P
	ar = eb
	goto S
aP:
	el = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	p = el
	goto aQ
aR:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bR < bQ {
		B = p
		C = bQ
		D = bP
		goto c
	}
	bS = bR
	goto aS
aT:
	et = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	i = et
	goto aU
U:
	if 1073741823 < ay {
		s = T
		goto p
	}
	bZ = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		s = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = T
	goto p
aV:
	ev = m.G27
	if ax != ev {
		goto aZ
	}
	ew = m.G27
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = ey
V:
	if S == 0 {
		U = i
		V = R
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = eG
	T = S
	goto U
aW:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	ay = bY
	T = i
	goto U
aZ:
	ez = m.G25
	if ax == ez {
		eA = m.G25
		eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
		eC = m.T0[eB].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		S = eC
		goto V
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[144])))
	eF = m.Env.PyObject_Format(m, i, eE)
	a = m.M
	S = eF
	goto V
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
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[149]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[150]))) = I
	S = 0
	if I != 0 {
		goto B
	}
	f = S
	g = 1
a:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[149])))
	if cf == 0 {
		goto C
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[150])))
	if f^1|base.B2i32(ee == 0) != 0 {
		R = cf
		goto D
	}
	ak = m.G1
	Fn5391(m, ak+55261, g, ak+2585)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	if cg == 0 {
		goto d
	}
	R = cg
D:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[149]))) = 0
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[149])))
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
	m.Env.PyErr_SetString(m, co, cm+104293)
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
	ar = m.Env.PyImport_AddModuleRef(m, aq+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[151]))) = ar
	if ar == 0 {
		f = S
		g = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152]))) = at
	if at == 0 {
		f = S
		g = 1
		goto a
	}
	au = 0
	T = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	cr = m.Env.PyObject_SetAttrString(m, cp, T+88218, cq)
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
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V + 55266
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V + 57751
	aw = h + 48
	ct = m.Env.PyOS_snprintf(m, aw, int32(200), V+79204, h+av)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[153]))) = az
	if az == 0 {
		f = ay
		g = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+107070, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[154]))) = aC
	if aC == 0 {
		f = aA
		g = 1
		goto a
	}
	X = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+107070, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[155]))) = aE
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+345904+J))))
	aG = cw & 63
	aH = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aF+346128+Z, aG, aH)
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
	aL = aK + 346128 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156]))) = aM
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
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[157]))) = aN
	if aN == 0 {
		f = N
		g = ab
		goto a
	}
	ac = 108
L:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA+950932+ac)))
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
	aR = Fn5381(m, 0, aQ+786768, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[158]))) = aR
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(cy+950932+J+108))) = L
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
	aX = Fn5381(m, aU, aV+786856, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159]))) = aX
	if aX == aW {
		goto Q
	}
	aY = m.G1
	aZ = 0
	a0 = Fn5381(m, aZ, aY+786876, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[160]))) = a0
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[161])))
	if cN == 0 {
		goto S
	}
	ae = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[149])))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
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
	cT = m.Env.PyDict_GetItemString(m, af, cS+55266)
	a = m.M
	if cT != 0 {
		goto T
	}
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[149])))
	cV = m.Env.PyDict_SetItemString(m, af, a1+55266, cU)
	a = m.M
	if cV < 0 {
		goto c
	}
T:
	o = m.G1
	ag = m.G9
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166]))) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167]))) = o + 951260
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168]))) = o + 951212
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))) = o + 951204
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
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c0
	a3 = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[171])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[158])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[170])))
	w = Fn5387(m, t, a5)
	a = m.M
	if w == 0 {
		r = a4
		s = t
		goto e
	}
	a6 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[150])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c7
	em = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = em
	bb = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[176])))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	be = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	q = 3
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	x = Fn5387(m, j, bf)
	a = m.M
	if x == 0 {
		r = q
		s = j
		goto e
	}
	bg = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[150])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[150])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[150])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[150])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[177])))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[178])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	do = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[172])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[180])))
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[181])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[182])))
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[183])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	n = Fn5389(m, E+786736, ah, dw, dx, dy, dz)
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
	ai = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[186])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[187])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[188])))
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[189])))
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[173])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[190])))
	dO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[176])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[182])))
	dR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[183])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[192])))
	p = Fn5389(m, G+786752, 8, dT, dU, dV, dW)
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
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[193])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[177])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[153])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[150])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[177])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[150])))
	ea = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[194])))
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
	m.Env.PyErr_SetString(m, ej, eh+55261)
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
	eb = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[195])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107070
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Y+106450, b+48)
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
	ea = m.Env.PyErr_Format(m, d9, d7+55352, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[198])))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= b4 {
		u = az
		goto G
	}
	b7 = b4
	b8 = b3 + 961024
	b9 = az
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = b7 + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	u = dO
G:
	ca = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[196])))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[199])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[200])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[201])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[196])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 107070
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, W+106450, b+80)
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
	aH = dy + 29262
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
	du = m.Env.PyErr_Format(m, dt, dr+106534, b)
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
	br = 29262
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq + br
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bq+55352, b+16)
	a = m.M
	goto e
az:
	br = 107070
	goto aA
au:
	dA = m.G1
	z = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		aH = dA + 107070
		ae = 0
		aI = 1
		goto m
	}
	dB = m.G1
	K = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if K == 0 {
		aH = dB + 29262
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
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[202])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[203])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		u = aA
		goto G
	}
	b7 = b6
	b8 = b5 + 960460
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
	cj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[201])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[204])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[205])))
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
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[206]))) = K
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
	aO = m.Env.PyImport_AddModuleRef(m, aN+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[207]))) = aO
	if aO == 0 {
		s = L
		goto e
	}
	aP = m.G1
	aQ = m.Env.PyImport_AddModuleRef(m, aP+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[208]))) = aQ
	if aQ == 0 {
		s = L
		goto e
	}
	aR = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[205])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88218, cs)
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 57751
	aT = e + 32
	cv = m.Env.PyOS_snprintf(m, aT, int32(200), ac+79204, e)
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
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[209]))) = aV
	if aV == ae {
		s = ae
		goto e
	}
	af = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+107070, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[210]))) = aX
	if aX == af {
		s = af
		goto e
	}
	ag = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107070, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[211]))) = aZ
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a0+436752+N))))
	a1 = cy & 31
	a2 = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, a0+436816+ai, a1, a2)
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
	*(*int32)(unsafe.Add(a, uint32(cA+972724+N+24))) = P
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = g
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[213])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = g
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[214])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = g
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[215])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = g
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[216])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = g
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[217])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = g
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[218])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[219])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[220])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[221])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[222])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[223])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[224])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[225])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[226])))
	if di == 0 {
		goto K
	}
	ak = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[205])))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[219])))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[217])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[205])))
	dq = m.Env.PyDict_SetItemString(m, al, a4+353, dp)
	a = m.M
	if dq < 0 {
		goto f
	}
L:
	am = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	dt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[214])))
	p = Fn7683(m, ds, e+32, dt)
	a = m.M
	if p == 0 {
		goto f
	}
	a5 = 1
	du = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[215])))
	z = Fn7684(m, p, a6)
	a = m.M
	if z == 0 {
		ap = a5
		aq = p
		goto i
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[206])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dy
	bb = 1
	dz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[222])))
	dA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[214])))
	q = Fn7683(m, dz, e+32, dA)
	a = m.M
	if q != 0 {
		goto M
	}
	c = bb
	b = 2
a:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[205])))
	if dQ == 0 {
		goto N
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[206])))
	if c^1|base.B2i32(dS == 0) != 0 {
		goto c
	}
	dT = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[227])))
	if G == 0 {
		goto h
	}
	dU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[228])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[206])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[205])))
	if Z == 0 {
		goto d
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[205]))) = 0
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[205])))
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
	m.Env.PyErr_SetString(m, cq, co+99469)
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
	bd = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[216])))
	A = Fn7684(m, q, bd)
	a = m.M
	if A == 0 {
		ap = bc
		aq = q
		goto i
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[206])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[214])))
	r = Fn7683(m, dG, e+32, dH)
	a = m.M
	if r == 0 {
		c = bb
		b = 3
		goto a
	}
	bi = 3
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[224])))
	B = Fn7684(m, r, bj)
	a = m.M
	if B == 0 {
		ap = bi
		aq = r
		goto i
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[206])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[206])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[221])))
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
	v = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[227]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[228]))) = 274877906945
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
	n = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[228])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[229]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[227]))) = aE
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[228])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[228])))
	ca = ed
ag:
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[228]))) = ca + 1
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
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[230]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[231]))) = K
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
	aL = m.Env.PyImport_AddModuleRef(m, aK+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[232]))) = aL
	if aL == 0 {
		s = L
		goto e
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[233]))) = aN
	if aN == 0 {
		s = L
		goto e
	}
	aO = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[230])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88218, cs)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 18131
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 57751
	aQ = e + 32
	cv = m.Env.PyOS_snprintf(m, aQ, int32(200), ac+79204, e)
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
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[234]))) = aS
	if aS == ae {
		s = ae
		goto e
	}
	af = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+107070, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[235]))) = aU
	if aU == af {
		s = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+107070, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[236]))) = aW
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX+449600+N))))
	aY = cy & 31
	aZ = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aX+449664+ai, aY, aZ)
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
	*(*int32)(unsafe.Add(a, uint32(cA+977076+N+24))) = P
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[237])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = g
		b = h
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[238])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = g
		b = h
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[239])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = g
		b = h
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[240])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = g
		b = h
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[241])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = g
		b = h
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[242])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = g
		b = h
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[243])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = g
		b = h
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[244])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = g
		b = h
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[245])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = h
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[246])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = h
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[247])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = h
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[248])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = h
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[249])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = h
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[250])))
	if df == 0 {
		goto K
	}
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[230])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[244])))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[242])))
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
	dl = m.Env.PyDict_GetItemString(m, al, dk+18131)
	a = m.M
	if dl != 0 {
		goto L
	}
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[230])))
	dn = m.Env.PyDict_SetItemString(m, al, a1+18131, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
L:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[249])))
	p = Fn8123(m, dp, e+32)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = 1
	dq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[239])))
	z = Fn8124(m, p, a4)
	a = m.M
	if z == 0 {
		am = a3
		an = p
		goto i
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[231])))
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
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = du
	ba = 1
	dv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	q = Fn8123(m, dv, e+32)
	a = m.M
	if q != 0 {
		goto M
	}
	c = ba
	b = 2
a:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[230])))
	if dK == 0 {
		goto N
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[231])))
	if c^1|base.B2i32(dM == 0) != 0 {
		goto c
	}
	dN = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[251])))
	if G == 0 {
		goto h
	}
	dO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[252])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[231])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[230])))
	if Z == 0 {
		goto d
	}
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[230]))) = 0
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[230])))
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
	m.Env.PyErr_SetString(m, cq, co+100782)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[240])))
	A = Fn8124(m, q, bc)
	a = m.M
	if A == 0 {
		am = bb
		an = q
		goto i
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[231])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[249])))
	r = Fn8123(m, dB, e+32)
	a = m.M
	if r == 0 {
		c = ba
		b = 3
		goto a
	}
	bi = 3
	dC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[241])))
	B = Fn8124(m, r, bj)
	a = m.M
	if B == 0 {
		am = bi
		an = r
		goto i
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[231])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[231])))
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[246])))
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
	au = m.Env.PyCode_NewEmpty(m, bE+1249, bE+18126, b)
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
	m.Env.PyErr_SetString(m, dT, dR+18126)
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
	v = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[251])))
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
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[251]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[252]))) = 274877906945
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
	bN = m.Env.PyCode_NewEmpty(m, bM+1249, bM+18126, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[252])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[253]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[251]))) = aB
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[252])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[252])))
	ca = d7
ag:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[252]))) = ca + 1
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
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dC = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81295
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29262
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
	co = m.Env.PyErr_Format(m, cn, w+106450, b)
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
	Fn8579(m, b8+81276, 919, b8+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 81295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 29262
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, U+106450, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[258])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[262])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[263])))
	aP = Fn8686(m, k, cI)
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
	Fn8579(m, bU+81276, d, bU+1614)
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
	J = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[256])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[257])))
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
	cb = Fn8680(m, l3, l1+l2<<2, b+64, b+80, l2, Z, ca+81295)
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
	aK = Fn8687(m, cB)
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
	cO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[259])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[260])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[261])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[262])))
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
	aZ = Fn8575(m, ah)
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
	bw = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[264])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[265])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[259])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[266])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[257])))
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
	ba = Fn8575(m, ai)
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
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[258])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[262])))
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
	bf = Fn8687(m, da)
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
	N = Fn8766(m, c)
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
	dl = Fn8767(m, b+92)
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
	dx = Fn8565(m, C, bD, bC)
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
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	dJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[269])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 41440
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29262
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
	cZ = m.Env.PyErr_Format(m, cY, F+106450, b)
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
	Fn8855(m, cO+41430, 35, cO+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 41440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29262
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, am+106450, b+32)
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
	dE = Fn8845(m, A, dD)
	a = m.M
	if dE != 0 {
		goto as
	}
	ci = c
	cj = 52
at:
	Fn8846(m, A, v, u, w)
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
	Fn8855(m, cs+41430, ah, cs+1770)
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
	cT = Fn9016(m, l3, l1+l2<<2, b+64, ax, b+96, l2, as, cS+41440, ax)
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
	c8 = Fn8879(m, bp, c7)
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
	bF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[270])))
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
	dh = Fn8879(m, bC, dg)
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[271])))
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
	Fn8846(m, A, v, u, w)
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
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, cw, b, X, Y, Z, az, aa, aA, ab, aB, ac, aC, ad, aD, cx int32
	var cy, aE, cz, aF, cA, aG, q, cB, ae, cC, af, cD, ag, cE, E, aH int32
	var ah, ai, aI, aj, aJ, ak, aK, al, aL, cF, aM, cG, aN, u, cH, aO int32
	var aP, cI, cJ, cK, g, aQ, cL, cM, aR, cN, cO, am, cP, v, aS, aT int32
	var cQ, cR, cS, aU, j, cT, cU, an, ao, aV, aW, aX, aY, w, r, aZ int32
	var a0, c, a1, a2, a3, a4, cV, cW, cX, cY, a5, a6, a7, a8, cZ, ap int32
	var c0, x, a9, ba, c1, c2, c3, bb, k, c4, c5, aq, ar, bc, bd, be int32
	var bf, bg, s, bh, y, f, bi, bj, bk, bl, bm, c6, c7, c8, c9, bn int32
	var bo, bp, bq, br, F, bs, da, bt, bu, n, db, dc, bv, bw, bx, by int32
	var bz, bA, bB, o, bC, dd, z, de, df, dg, dh, di, bD, bE, bF, bG int32
	var bH, h, bI, dj, as, dk, A, bJ, B, bK, bL, bM, bN, bO, bP, dl int32
	var dm, dn, bQ, i, do, bR, dp, bS, dq, dr, l, G, bT, ds, dt, at int32
	var au, bU, bV, bW, bX, bY, t, bZ, C, b0, b1, b2, b3, b4, b5, b6 int32
	var av, aw, ax, d, e, b7, H, I, b8, b9, p, J, ca, cb, K, cc int32
	var cd, L, ce, cf, N, cg, ch, O, ci, cj, P, Q, du, dv, dw, R int32
	var ck, cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct, cu, D int32
	var cv, dx, dy, dz, ay int64
	_, _, _, _ = cH, cK, db, dw
	W = 0
	cw = m.G0
	b = cw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	X = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == W {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 98031
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29262
	cH = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aO = u + 7868
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 4 {
		goto Z
	}
	aP = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, u+106450, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cu = m.G1
	Fn9199(m, cu+98026, 135, cu+3054)
	a = m.M
	D = 0
d:
	m.G0 = b + 128
	return D
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 98031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29262
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, Q+106450, b+32)
	a = m.M
	goto f
b:
	aQ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[275])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[276])))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cO, am, cP)
	a = m.M
	if v == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		j = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	j = v
B:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G32
	if cT == cU {
		goto ac
	}
	w = j
	r = 0
	aZ = b + 64 | 4
	a0 = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn9192(m, w, aZ, a0)
	a = m.M
	if r == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	if c == 0 {
		goto l
	}
	cV = m.G26
	if g == cV {
		goto D
	}
	cW = m.G14
	if g == cW {
		goto D
	}
	cX = m.G5
	if g != cX {
		goto ae
	}
D:
	cY = m.G26
	a7 = base.B2i32(g == cY)
af:
	if a7 != 0 {
		h = c
		goto E
	}
	a8 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[275])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[277])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ap, c0)
	a = m.M
	if x == 0 {
		goto ag
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		k = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a9 + 1
	k = x
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = m.G32
	if c4 == c5 {
		goto ah
	}
	bg = b + 68
	s = 0
	bh = -2147483647
	y = k
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = Fn9192(m, y, bg, bh)
	a = m.M
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bm = 137
	if f == 0 {
		d = bm
		e = c
		goto a
	}
	c6 = m.G26
	if f == c6 {
		goto H
	}
	c7 = m.G14
	if f == c7 {
		goto H
	}
	c8 = m.G5
	if f != c8 {
		goto aj
	}
H:
	c9 = m.G26
	bo = base.B2i32(f == c9)
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bo != 0 {
		h = c
		goto E
	}
	br = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[278])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[279])))
	if bs < 1 {
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if da != 28 {
		goto J
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[279]))) = bu
	n = *(*int32)(unsafe.Add(a, uint32(bt+985924+bu<<2)+1556))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(n))) = ay
	db = m.Env.PyObject_Init(m, n, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	o = n
al:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
am:
	dd = m.G2
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[283])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[284])))
	bD = Fn9362(m, de, dd+5269, df, o, dg, dh, di)
	a = m.M
	if bD == 0 {
		B = o
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	h = bD
E:
	bI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[275])))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[285])))
	dk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dj, as, dk)
	a = m.M
	if A == 0 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		i = A
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
	i = A
M:
	do = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[286])))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bS == 0 {
		goto ao
	}
	dq = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, bR)
	a = m.M
	l = dq
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto N
	}
	bT = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dt = m.G32
	if ds == dt {
		goto ar
	}
	bY = b + 68
	t = 0
	bZ = -2147483646
	C = l
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b0 = Fn9192(m, C, bY, bZ)
	a = m.M
	if t == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if b0 != 0 {
		H = b0
		I = h
		goto at
	}
	d = 139
	e = h
a:
	b7 = m.G1
	Fn9199(m, b7+98026, d, b7+3054)
	a = m.M
	H = 0
	I = e
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		p = H
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		p = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = H
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		D = p
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		D = p
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = p
	goto d
v:
	switch l2 + -4 {
	case 0:
		ah = W
		goto P
	case 1:
		goto au
	default:
		goto W
	}
w:
	cx = m.G1
	cy = Fn9350(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cx+98031)
	a = m.M
	if cy < 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE != 0 {
		q = aE
		goto av
	}
	cz = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aF {
		goto aw
	}
	cA = m.G14
	*(*int32)(unsafe.Add(a, uint32(cA))) = aF + 1
aw:
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	q = aG
av:
	if 3 < uint32(l2) {
		g = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB != 0 {
		goto ax
	}
	P = l2
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto z
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto A
ax:
	ae = l2 + 1
	if ae == 4 {
		g = q
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ae<<2)))
	if cC == 0 {
		P = ae
		goto e
	}
	af = l2 + 2
	if af == 4 {
		g = q
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cD == 0 {
		P = af
		goto e
	}
	ag = l2 + 3
	if ag == 4 {
		g = q
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+96+ag<<2)))
	if cE == 0 {
		P = ag
		goto e
	}
	g = q
	goto b
P:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ah != 0 {
		g = ah
		goto b
	}
	cF = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aH
	}
	cG = m.G14
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aH:
	aN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	g = aN
	goto b
au:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ah = E
	goto P
X:
	aO = u + 8549
	goto Y
Z:
	aP = 4
	goto aa
l:
	a6 = m.G1
	Fn9199(m, a6+98026, 136, a6+3054)
	a = m.M
	p = 0
	goto p
ab:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aJ
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aT, cR)
	a = m.M
	if cS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	aU = Fn9206(m, am)
	a = m.M
	if aU == 0 {
		goto l
	}
	j = aU
	goto B
ac:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto Q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	w = an
	r = ao
	aZ = b + 64
	a0 = 4
	goto ad
ae:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a5 {
		a7 = a5
		goto af
	}
	d = 137
	e = c
	goto a
u:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	d = aw
	e = ax
	goto a
an:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bP, dm)
	a = m.M
	if dn != 0 {
		goto aM
	}
	d = 139
	e = h
	goto a
n:
	bK = 138
	bL = m.G1
	Fn9199(m, bL+37186, bK, bL+3054)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		d = bK
		e = c
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 138
	if bN == 0 {
		av = B
		aw = bO
		ax = c
		goto u
	}
	d = bO
	e = c
	goto a
ag:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto S
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, ba, c2)
	a = m.M
	if c3 != 0 {
		goto aN
	}
	d = 137
	e = c
	goto a
S:
	bb = Fn9206(m, ap)
	a = m.M
	if bb != 0 {
		k = bb
		goto F
	}
	d = 137
	e = c
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
aP:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto T
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	bg = b + 64
	s = ar
	bh = 2
	y = aq
	goto ai
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		d = bm
		e = c
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	bB = 137
	if bA == 0 {
		av = f
		aw = bB
		ax = c
		goto u
	}
	d = bB
	e = c
	goto a
aj:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bn < 0 {
		goto aQ
	}
	bo = bn
	goto ak
J:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+152))
	bv = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if bv != 0 {
		o = bv
		goto al
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		B = bw
		goto n
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	B = by
	goto n
R:
	bQ = Fn9206(m, as)
	a = m.M
	if bQ != 0 {
		i = bQ
		goto M
	}
	d = 139
	e = h
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ao:
	dr = m.Env.PyObject_GetAttr(m, i, bR)
	a = m.M
	l = dr
	goto ap
aq:
	if G <= 1073741823 {
		goto aR
	}
	d = 139
	e = h
	goto a
ar:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bY = b + 64
	t = au
	bZ = 3
	C = at
	goto as
aR:
	b5 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	b6 = 139
	if b5 != 0 {
		d = b6
		e = h
		goto a
	}
	av = i
	aw = b6
	ax = h
	goto u
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	d0 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[288])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 70048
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
	aX = t + 29262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, t+106450, b)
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
	Fn10474(m, a0+70038, 71, a0+3392)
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
	Fn10474(m, co+70038, i, co+3392)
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
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[289])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[290])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[291])))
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
	cb = Fn10477(m, P, b9, ca)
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
	ap = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[292])))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		f = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[292])))
	f = cN
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
an:
	aR = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[294])))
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
	cC = Fn10524(m, l3, l1+l2<<2, b+80, b+72, l2, aj, cB+70048)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 70048
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 107070
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, U+106450, b+48)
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
	aX = t + 107070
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[295])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = m.G33
	if c4 == c5 {
		u = Y
		goto aA
	}
	ba = Fn10525(m, Y, c3)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[296])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[293])))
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
	v = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[297])))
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
	H = Fn10477(m, c9, b+84, -2147483647)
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
	Fn10526(m, H, bh)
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
	di = Fn10521(m, bv, dh)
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
	bG = Fn10527(m, dw)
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
	bW = Fn10481(m, az)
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
	dZ = m.Env.PyErr_Format(m, dY, dW+71406, b+32)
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
