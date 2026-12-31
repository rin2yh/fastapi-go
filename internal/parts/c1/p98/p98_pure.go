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
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 60718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 29282
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+106922, b)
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
	Fn277(m, cz+60714, 689, cz+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 60718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+106922, b+32)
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
	Fn277(m, cl+60714, o, cl+2009)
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
	cH = Fn411(m, l3, aT, b+64, aq, b+80, l2, U, cG+60718, aq)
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
	cC = Fn411(m, l3, aT, b+64, am, b+80, l2, U, cB+60718, am)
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
	Fn277(m, dv+26334, h, dv+2009)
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
	m.Env.PyErr_SetString(m, dB, dz+38944)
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
	eQ = m.Env.PyErr_Format(m, eP, eN+55781, e+32)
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
	ao = eB + 29282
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
	ex = m.Env.PyErr_Format(m, ew, eu+107006, e)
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
	cr = 29282
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cq + cr
	ey = m.G34
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, cq+55781, e+16)
	a = m.M
	i = c
	p = cp
	q = d
	r = a2
	goto b
a2:
	cr = 107542
	goto a3
aW:
	eD = m.G1
	cE = 0
	u = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if u == 0 {
		an = 1
		ao = eD + 107542
		ap = 0
		aq = cE
		goto i
	}
	eE = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		an = 2
		ao = eE + 29282
		ap = u
		aq = cE
		goto i
	}
	eF = m.G1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if S == 0 {
		an = 3
		ao = eF + 29282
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
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cA, b, cB, ak, al, aD, am, cC, cD, t, aa, cE, cF, cG, ab int32
	var aE, j, aF, cH, an, cI, B, aG, ac, cJ, cK, cL, aH, aI, aJ, cM int32
	var cN, cO, aK, l, cP, cQ, ao, ap, aL, aM, aN, aO, C, aP, v, aQ int32
	var c, aR, aS, aT, aU, cR, cS, cT, cU, aV, aW, cV, aX, cW, aY, cX int32
	var cY, d, aZ, cZ, aq, c0, D, a0, a1, c1, c2, c3, a2, n, c4, a3 int32
	var c5, a4, c6, c7, o, a5, a6, c8, c9, ar, as, a7, a8, a9, ba, bb int32
	var w, E, bc, g, bd, be, bf, bg, da, db, bh, ad, bi, dc, bj, dd int32
	var de, df, at, ae, bk, bl, bm, bn, bo, bp, bq, dg, au, dh, F, br int32
	var bs, di, dj, dk, bt, p, dl, bu, dm, bv, dn, do, q, bw, bx, dp int32
	var dq, av, aw, by, bz, bA, bB, bC, x, G, bD, k, bE, bF, bG, bH int32
	var dr, ds, dt, du, bI, bJ, bK, bL, bM, dv, bN, dw, bO, dx, dy, e int32
	var bP, dz, ax, dA, H, bQ, bR, dB, dC, dD, bS, r, dE, bT, dF, bU int32
	var dG, dH, s, I, bV, bW, dI, dJ, ay, az, bX, bY, bZ, b0, b1, J int32
	var y, b2, dK, dL, f, b3, b4, b5, b6, K, dM, dN, b7, af, b8, dO int32
	var dP, dQ, b9, ag, ca, cb, dR, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var L, N, cl, O, P, aA, cm, cn, Q, R, S, aB, T, U, V, W int32
	var co, cp, X, Y, u, cq, cr, ah, ai, cs, ct, h, i, cu, z, A int32
	var cv, cw, aj, cx, cy, cz, Z int32
	var dS int64
	_, _ = cG, cL
	aC = 0
	cA = m.G0
	b = cA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	cB = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	if l3 == aC {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 5800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 107542
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+106922, b)
	a = m.M
b:
	cz = m.G1
	Fn780(m, cz+5773, 1026, cz+2244)
	a = m.M
	Z = 0
d:
	m.G0 = b + 64
	return Z
k:
	if A == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == 0 {
		Z = z
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		Z = z
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		Z = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = z
	goto d
a:
	cu = m.G1
	Fn780(m, cu+5773, h, cu+2244)
	a = m.M
	z = 0
	A = i
	goto k
m:
	h = 1029
	i = 0
	goto a
n:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cQ = m.G32
	if cP == cQ {
		goto ab
	}
	C = l
	aP = b + 60
	v = 0
	aQ = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	c = Fn772(m, C, aP, aQ)
	a = m.M
	if v == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if c == 0 {
		goto m
	}
	cR = m.G26
	if c == cR {
		goto A
	}
	cS = m.G14
	if c == cS {
		goto A
	}
	cT = m.G5
	if c != cT {
		goto ad
	}
A:
	cU = m.G26
	aW = base.B2i32(c == cU)
ae:
	if aW == 0 {
		goto e
	}
	cV = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[20])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aY == 0 {
		goto af
	}
	cX = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	d = cX
ag:
	if d != 0 {
		goto ah
	}
	h = 1031
	i = c
	goto a
ai:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aj
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aJ, cN)
	a = m.M
	if cO == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn783(m, an)
	a = m.M
	if aK == 0 {
		goto m
	}
	l = aK
	goto n
ak:
	if t == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	aF = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	an = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cH, an, cI)
	a = m.M
	if B == 0 {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	l = B
	goto n
x:
	if l2 != 1 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	j = ab
	goto p
y:
	am = 0
	cC = m.G1
	cD = Fn927(m, l3, l1+l2<<2, b+56, am, b+52, l2, ak, cC+5800, am)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cD < am {
		goto ak
	}
	if l2 != 0 {
		j = t
		goto p
	}
	if t != 0 {
		j = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 5800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107542
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, aa+106922, b+32)
	a = m.M
	goto b
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	goto y
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	C = ao
	aP = b + 56
	v = ap
	aQ = 2
	goto ac
ad:
	aV = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto ae
	}
	h = 1030
	i = c
	goto a
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		h = ah
		i = c
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		h = ah
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = ah
	i = c
	goto a
f:
	if u == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if Y == 0 {
		h = X
		i = c
		goto a
	}
	ah = X
	ai = Y
	goto C
r:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		X = T
		Y = V
		u = W
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		X = T
		Y = V
		u = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = T
	Y = V
	u = W
	goto f
g:
	aB = 0
	if R == aB {
		X = Q
		Y = aB
		u = S
		goto f
	}
	T = Q
	U = R
	V = aB
	W = S
	goto r
s:
	aA = 1031
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		Q = aA
		R = O
		S = P
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		Q = aA
		R = O
		S = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = aA
	R = O
	S = P
	goto g
D:
	O = 0
	P = cl
	goto s
t:
	cl = 0
	goto D
e:
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[18])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if F == 0 {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		p = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	p = F
E:
	dl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[22])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bv == 0 {
		goto aq
	}
	dn = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, p, bu)
	a = m.M
	q = dn
ar:
	if q != 0 {
		goto as
	}
	ah = 1032
	ai = p
	goto C
af:
	cY = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	d = cY
	goto ag
ah:
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, aq, c0)
	a = m.M
	if D == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
F:
	c4 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[24])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a4 == 0 {
		goto au
	}
	c6 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	o = c6
av:
	if o == 0 {
		cl = n
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = m.G32
	if c8 == c9 {
		goto aw
	}
	bb = b + 60
	w = 0
	E = o
	bc = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	g = Fn772(m, E, bb, bc)
	a = m.M
	if w == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if g == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G11
	if da != db {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh <= ad {
		goto I
	}
	if ad <= bh>>1 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+ad<<2))) = g
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
at:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aA
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a2 = Fn783(m, aq)
	a = m.M
	if a2 == 0 {
		goto t
	}
	n = a2
	goto F
au:
	c7 = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	o = c7
	goto av
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bb = b + 56
	w = as
	E = ar
	bc = 2
	goto ax
ay:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	at = 0
	ae = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483646), at)
	a = m.M
	if ae == at {
		O = g
		P = at
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
I:
	bj = 0
	dd = m.Env.PyList_Append(m, d, g)
	a = m.M
	if dd < bj {
		O = g
		P = bj
		goto s
	}
	goto h
ap:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto L
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bs, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	h = 1032
	i = c
	goto a
L:
	bt = Fn783(m, au)
	a = m.M
	if bt != 0 {
		p = bt
		goto E
	}
	h = 1032
	i = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	do = m.Env.PyObject_GetAttr(m, p, bu)
	a = m.M
	q = do
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	bC = b + 60
	x = 0
	G = q
	bD = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	k = Fn772(m, G, bC, bD)
	a = m.M
	if x == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if k != 0 {
		goto aG
	}
	h = 1032
	i = c
	goto a
aE:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bC = b + 56
	x = aw
	G = av
	bD = 2
	goto aF
aG:
	dr = m.G26
	if k == dr {
		goto P
	}
	ds = m.G14
	if k == ds {
		goto P
	}
	dt = m.G5
	if k != dt {
		goto aJ
	}
P:
	du = m.G26
	bK = base.B2i32(k == du)
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if bK == 0 {
		goto i
	}
	dv = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[20])))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bO == 0 {
		goto aL
	}
	dx = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	e = dx
aM:
	if e != 0 {
		goto aN
	}
	h = 1033
	i = c
	goto a
aJ:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aK
	}
	Q = 1032
	R = k
	S = bI
	goto g
c:
	T = L
	U = e
	V = 0
	W = N
	goto r
R:
	L = 1033
	N = 0
	goto c
i:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		z = ci
		A = c
		goto k
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	z = ck
	A = c
	goto k
aL:
	dy = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	e = dy
	goto aM
aN:
	bP = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[23])))
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ax, dA)
	a = m.M
	if H == 0 {
		goto aO
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		r = H
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
	r = H
S:
	dE = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bU == 0 {
		goto aP
	}
	dG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, r, bT)
	a = m.M
	s = dG
aQ:
	I = 1033
	if s != 0 {
		goto aR
	}
	T = I
	U = e
	V = r
	W = 0
	goto r
aO:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aS
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bR, dC)
	a = m.M
	if dD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bS = Fn783(m, ax)
	a = m.M
	if bS == 0 {
		goto R
	}
	r = bS
	goto S
aP:
	dH = m.Env.PyObject_GetAttr(m, r, bT)
	a = m.M
	s = dH
	goto aQ
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = m.G32
	if dI == dJ {
		goto aT
	}
	b1 = b + 60
	J = s
	y = 0
	b2 = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	f = Fn772(m, J, b1, b2)
	a = m.M
	if y == 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	K = 0
	if f == K {
		L = I
		N = K
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G11
	if dM != dN {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto V
	}
	if af <= b7>>1 {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dO+af<<2))) = f
j:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto i
aT:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bX + 1
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	b1 = b + 56
	J = ay
	y = az
	b2 = 2
	goto aU
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		L = I
		N = K
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		L = I
		N = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = I
	N = K
	goto c
V:
	dR = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= dR {
		goto j
	}
	goto Y
aV:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	b9 = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), b9)
	a = m.M
	if ag == b9 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto j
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
	cn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 51391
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
	cB = m.Env.PyErr_Format(m, cA, z+106922, b)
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
	Fn1193(m, aE+51360, 475, aE+2429)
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
	Fn1193(m, cb+51360, k, cb+2429)
	a = m.M
	O = 0
	W = j
	goto t
ad:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		aG = af
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[31])))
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
	cp = Fn1234(m, l3, l1+l2<<2, b+56, b+72, l2, Z, co+51391)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 51391
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107542
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Q+106922, b+32)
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
	aB = z + 107542
	goto ac
c:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[32])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[33])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[33])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[32])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[34])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[35])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[36])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[32])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[32])))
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
	C = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[37])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[32])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39]))) = E
	N = 0
	if E != 0 {
		goto x
	}
	b = N
	c = 1
a:
	d2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[38])))
	if bS == 0 {
		goto y
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[39])))
	if b^1|base.B2i32(d4 == 0) != 0 {
		L = bS
		goto z
	}
	aj = m.G1
	Fn1463(m, aj+69188, c, aj+2859)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
	if bT == 0 {
		goto c
	}
	L = bT
z:
	d5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[38]))) = 0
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[38])))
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
	m.Env.PyErr_SetString(m, b1, bZ+105647)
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
	aq = m.Env.PyImport_AddModuleRef(m, ap+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40]))) = aq
	if aq == 0 {
		b = N
		c = 1
		goto a
	}
	ar = m.G1
	as = m.Env.PyImport_AddModuleRef(m, ar+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41]))) = as
	if as == 0 {
		b = N
		c = 1
		goto a
	}
	at = 0
	O = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	b4 = m.Env.PyObject_SetAttrString(m, b2, O+88690, b3)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q + 69193
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q + 58180
	av = d + 48
	b6 = m.Env.PyOS_snprintf(m, av, int32(200), Q+79676, d+au)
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
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[42]))) = ay
	if ay == 0 {
		b = ax
		c = 1
		goto a
	}
	az = 0
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+107542, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[43]))) = aB
	if aB == 0 {
		b = az
		c = 1
		goto a
	}
	S = 0
	aC = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, aC+107542, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44]))) = aD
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+184384+F))))
	aF = b9 & 31
	aG = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aE+184640+U, aF, aG)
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
	I = aJ + 184640 + aH
	aK = m.Env.PyBytes_FromStringAndSize(m, I, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45]))) = aK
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
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[46]))) = aL
	if aL == 0 {
		b = j
		c = l
		goto a
	}
	cd = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, I+94, int32(96))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[47]))) = aM
	if aM == 0 {
		b = j
		c = l
		goto a
	}
	ce = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, I+190, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48]))) = aN
	if aN == 0 {
		b = j
		c = l
		goto a
	}
	W = 120
H:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+920788+W)))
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[49]))) = aP
	if aP == 0 {
		b = j
		c = l
		goto a
	}
	cj = m.G1
	aQ = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[50]))) = aQ
	if aQ == 0 {
		b = j
		c = l
		goto a
	}
	ck = m.G1
	aR = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[51]))) = aR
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
	aU = Fn1452(m, 0, aT+725072, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[52]))) = aU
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(cb+920788+F+120))) = H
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[53])))
	if cr == 0 {
		goto L
	}
	X = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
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
	cx = m.Env.PyDict_GetItemString(m, Y, cw+69193)
	a = m.M
	if cx != 0 {
		goto M
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	cz = m.Env.PyDict_SetItemString(m, Y, aY+69193, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
M:
	k = m.G1
	Z = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59]))) = k + 921156
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = k + 921136
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61]))) = k + 921116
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
	ec = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	o = Fn1458(m, cI, d+48, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 37
		goto a
	}
	a3 = 37
	cJ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[66])))
	t = Fn1459(m, o, a4)
	a = m.M
	if t == 0 {
		g = o
		e = a3
		f = ab
		goto b
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[39])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70])))
	i = Fn1458(m, cP, d+48, 2)
	a = m.M
	if i == 0 {
		b = 1
		c = 38
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[69])))
	J = 38
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	u = Fn1459(m, i, bb)
	a = m.M
	if u == 0 {
		g = i
		e = J
		f = 0
		goto b
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[39])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[39])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71])))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	cZ = m.Env.PyDict_SetItem(m, cW, cX, cY)
	a = m.M
	if !(0 <= cZ) {
		b = 1
		c = 40
		goto a
	}
	ae = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[73])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	c3 = m.Env.PyDict_SetItem(m, c0, c1, c2)
	a = m.M
	if !(0 <= c3) {
		b = 1
		c = 41
		goto a
	}
	af = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[75])))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
	c7 = m.Env.PyDict_SetItem(m, c4, c5, c6)
	a = m.M
	if !(0 <= c7) {
		b = 1
		c = 42
		goto a
	}
	ag = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	db = m.Env.PyDict_SetItem(m, c8, c9, da)
	a = m.M
	if !(0 <= db) {
		b = 1
		c = 45
		goto a
	}
	A = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	p = Fn1460(m, A+725008, dc, dd, de, df)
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
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	di = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[78])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	n = Fn1460(m, B+725024, dk, dl, dm, dn)
	a = m.M
	if n == 0 {
		b = 1
		c = 59
		goto a
	}
	do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dp = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
P:
	bn = 0
	bo = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[64])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	h = Fn1460(m, C+725040, dt, du, dv, dw)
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[85])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[73])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[39])))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[83])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	q = Fn1460(m, D+725056, dH, dI, dJ, dK)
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
	dM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[39])))
	dN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[63])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[63])))
	w = Fn1461(m, dQ)
	a = m.M
	if w == 0 {
		b = 1
		c = 113
		goto a
	}
	bB = 0
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[39])))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[62])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63])))
	x = Fn1461(m, dV)
	a = m.M
	if x == 0 {
		b = 1
		c = 114
		goto a
	}
	bF = 0
	bG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[39])))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[39])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[88])))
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
	m.Env.PyErr_SetString(m, d9, d7+69188)
	a = m.M
	goto c
A:
	bW = 0
	goto B
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cw, b, ab, D, aL, ac, aM, ad, aN, ae, aO, af, aP, ag, aQ int32
	var ah, cx, cy, ai, aR, aj, aS, ak, aT, al, aU, am, aV, E, cz, cA int32
	var cB, an, cC, cD, aW, ao, aX, ap, cE, aY, aZ, aq, p, q, cF, cG int32
	var cH, cI, a0, i, a1, ar, c, u, a2, a3, cJ, cK, cL, as, a4, cM int32
	var cN, F, cO, a5, cP, a6, cQ, h, cR, a7, cS, cT, cU, cV, a8, cW int32
	var at, cX, cY, j, a9, cZ, c0, G, ba, bb, bc, bd, be, bf, c1, bg int32
	var c2, c3, c4, c5, bh, bi, c6, c7, bj, c8, bk, bl, bm, bn, k, bo int32
	var bp, c9, da, au, av, bq, br, db, H, I, v, aw, ax, d, bs, bt int32
	var ay, e, f, dc, dd, de, df, dg, az, bu, dh, bv, aA, bw, di, bx int32
	var by, dj, aB, dk, aC, bz, dl, aD, dm, dn, aE, bA, aF, bB, bC, do int32
	var J, bD, bE, g, dp, dq, bF, aG, bG, aH, bH, bI, bJ, bK, dr, aI int32
	var bL, bM, aJ, bN, bO, bP, ds, dt, w, bQ, bR, l, n, o, bS, bT int32
	var bU, bV, x, y, bW, bX, bY, z, A, K, L, N, O, bZ, b0, P int32
	var b1, b2, b3, r, s, t, b4, b5, b6, b7, b8, b9, Q, ca, cb, R int32
	var cc, cd, S, ce, cf, T, cg, ch, U, ci, cj, B, V, du, dv, dw int32
	var W, ck, cl, X, cm, cn, Y, co, cp, Z, cq, cr, aa, cs, ct, cu int32
	var C int32
	var cv, dx, dy, dz int64
	_, _ = cB, dw
	aK = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	ab = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == aK {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto E
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 12998
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29282
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, E+106922, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	cu = m.G1
	Fn1659(m, cu+12977, 115, cu+2352)
	a = m.M
	C = 0
d:
	m.G0 = b + 144
	return C
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 12998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 29282
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, V+106922, b+32)
	a = m.M
	goto b
aa:
	B = q + 2
	goto a
ab:
	B = q + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
ac:
	cJ = m.G5
	if u != cJ {
		h = u
		goto f
	}
	cK = m.G5
	if ar == cK {
		h = u
		goto f
	}
	cL = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[92])))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		F = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[92])))
	F = cN
ad:
	cO = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a5 {
		h = F
		goto f
	}
	cP = m.G5
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = a6
	if a6 != 0 {
		h = F
		goto f
	}
	cQ = m.G5
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	h = F
f:
	cR = m.G5
	if h == cR {
		goto J
	}
	a7 = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[93])))
	cU = m.Env.PyObject_SetItem(m, c, cT, h)
	a = m.M
	if a7 <= cU {
		goto J
	}
	z = a7
	A = 119
g:
	K = z
	L = 0
	N = A
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	b3 = m.G1
	Fn1659(m, b3+12977, N, b3+2352)
	a = m.M
	r = 0
	s = K
	t = L
K:
	if s == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		C = r
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		C = r
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		C = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = r
	goto d
L:
	aW = (1 - l2) & 3
	if aW == 0 {
		aq = l2
		goto ae
	}
	ao = b + 96 + l2<<2
	aX = aW
	ap = l2
af:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cE == 0 {
		B = ap
		goto a
	}
	aY = ap + 1
	aZ = aX + -1
	if aZ != 0 {
		ao = ao + 4
		aX = aZ
		ap = aY
		goto af
	}
	aq = aY
ae:
	if uint32(l2+-2) < 3 {
		goto e
	}
	p = b + 96 + aq<<2
	q = aq
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if cF == 0 {
		B = q
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cG != 0 {
		goto ah
	}
	B = q + 1
	goto a
X:
	an = 0
	cC = m.G1
	cD = Fn1705(m, l3, aL, b+64, an, b+96, l2, D, cC+12998, an)
	a = m.M
	if cD < an {
		goto b
	}
	goto L
E:
	if l2 != 5 {
		goto Z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = 0
	cx = m.G1
	cy = Fn1705(m, l3, aL, b+64, ah, b+96, l2, D, cx+12998, ah)
	a = m.M
	if cy < ah {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto L
G:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto F
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto G
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	goto H
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto I
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cI == 0 {
		goto ab
	}
	a0 = q + 4
	if a0 != 5 {
		p = p + 16
		q = a0
		goto ag
	}
	goto e
J:
	cV = m.G5
	if ar == cV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	at = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	if j == 0 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
au:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[96])))
	G = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), j)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto N
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if G != 0 {
		goto av
	}
at:
	z = 0
	A = 121
	goto g
h:
	c1 = m.G5
	if a1 == c1 {
		goto O
	}
	bg = 0
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[97])))
	c4 = m.Env.PyObject_SetItem(m, c, c3, a1)
	a = m.M
	if bg <= c4 {
		goto O
	}
	z = bg
	A = 126
	goto g
av:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
O:
	c5 = m.G5
	if i != c5 {
		goto aw
	}
	bh = 0
	x = bh
	y = bh
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		r = bW
		s = x
		t = y
		goto K
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	r = bY
	s = x
	t = y
	goto K
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G9
	c7 = m.G1
	if bi == c6 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[98])))
	c8 = m.G10
	if bi != c8 {
		goto ay
	}
ax:
	bk = m.Env.PyDict_Size(m, i)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		v = i
		aw = bk
		ax = 1
		goto P
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + bm
	v = i
	aw = bk
	ax = bm
P:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v != 0 {
		d = v
		bs = aw
		bt = ax
		goto Q
	}
	z = 0
	A = 128
	goto g
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	e = ay
	f = ay
az:
	if bt == 0 {
		goto aA
	}
	dc = m.Env.PyDict_Size(m, d)
	a = m.M
	if bs == dc {
		goto aB
	}
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+49217)
	a = m.M
	J = -1
A:
	switch J + 1 {
	case 0:
		l = e
		n = f
		o = 128
		goto i
	case 1:
		goto B
	default:
	}
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if w != 0 {
		goto aD
	}
	l = aI
	n = aJ
	o = 129
i:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		K = l
		L = n
		N = o
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		K = l
		L = n
		N = o
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = l
	L = n
	N = o
	goto p
T:
	d = k
	bs = 0
	bt = bn
	goto Q
ay:
	if bj == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bn = 0
	k = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483647), bn)
	a = m.M
	if k != 0 {
		goto aF
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	z = bo
	A = 128
	goto g
j:
	v = H
	aw = I
	ax = 0
	goto P
aE:
	db = m.Env.PyObject_GetIter(m, i)
	a = m.M
	H = db
	I = 0
	goto j
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = m.G13
	if bp == c9 {
		goto T
	}
	da = m.G11
	if bp == da {
		goto T
	}
	au = m.Env.PyObject_GetIter(m, k)
	a = m.M
	av = 0
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		H = au
		I = av
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		H = au
		I = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = au
	I = av
	goto j
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e = aI
	f = aJ
	goto az
k:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&4 == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF != 2 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto V
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	goto R
B:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		x = e
		y = f
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		x = e
		y = f
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = e
	y = f
	goto z
aA:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G13
	if by != dj {
		goto aK
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk <= aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(d+16+aB<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bz < 1073741824 {
		aF = aC
		bB = bz
		goto W
	}
	g = aC
	goto k
aB:
	dg = m.Env.PyDict_Next(m, d, b+128, b+64, b+140)
	a = m.M
	if dg == 0 {
		J = 0
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bu {
		bv = az
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bu + 1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = dh
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bw {
		bx = aA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bw + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bx = di
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	J = 1
	goto A
aN:
	bC = m.Env.PyIter_Next(m, d)
	a = m.M
	if bC != 0 {
		g = bC
		goto k
	}
	do = Fn1738(m)
	a = m.M
	J = do
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	g = aF
	goto k
aK:
	dl = m.G11
	if by != dl {
		goto aN
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm <= aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD + 1
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dn+aD<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bA {
		g = aE
		goto k
	}
	aF = aE
	bB = bA
	goto W
aG:
	dr = Fn1740(m, g, b+132, b+136)
	a = m.M
	if dr == 0 {
		goto R
	}
	l = e
	n = f
	o = 128
	goto i
aH:
	bK = 128
	if bF < 0 {
		l = e
		n = f
		o = bK
		goto i
	}
	Fn1739(m, g)
	a = m.M
	l = e
	n = f
	o = bK
	goto i
}
func Fn2054(m *base.Module) int32 {
	a := m.M
	var ax, b, K, c, B, ay, az, aA, aB, aC, L, r, aD, aE, aF, aG int32
	var aH, aI, N, s, aJ, aK, aL, aM, aN, aO, O, d, aP, aQ, aR, aS int32
	var aT, aU, P, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, Q, h, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, R, i, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, S int32
	var j, bz, bA, bB, bC, bD, bE, bF, bG, bH, T, t, bI, bJ, bK, bL int32
	var bM, bN, U, k, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, V, u int32
	var bY, bZ, b0, b1, b2, b3, W, e, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, X, n, cn, co, cp int32
	var cq, cr, cs, ct, cu, Y, o, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var Z, v, cE, cF, cG, cH, cI, cJ, aa, C, cK, cL, cM, cN, cO, ab int32
	var w, cP, cQ, cR, cS, cT, cU, ac, D, cV, cW, cX, cY, cZ, ad, f int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, ae, l, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, af, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, ag, x, dy, dz, dA, dB, dC, dD, ah, p int32
	var dE, dF, dG, dH, dI, dJ, dK, ai, q, dL, dM, dN, dO, dP, dQ, dR int32
	var aj, E, dS, dT, dU, dV, dW, ak, y, dX, al, dY, dZ, d0, d1, am int32
	var z, d2, an, d3, d4, d5, d6, ao, A, d7, d8, d9, ea, eb, ec, ap int32
	var F, ed, ee, ef, eg, eh, aq, G, ei, ej, ek, el, em, ar, as, at int32
	var I, au, J, av, aw, H int32
	var en, eo, ep int64
	ax = m.G0
	b = ax - 224
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	B = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	L = Fn2072(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	N = Fn2072(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	O = Fn2072(m, b+116, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	Q = Fn2072(m, b+112, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	R = Fn2072(m, b+108, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	S = Fn2072(m, b+104, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	en = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	eo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	T = Fn2072(m, b+100, b+128, bG, bF, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165])))
	U = Fn2072(m, b+96, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	V = Fn2072(m, b+92, b+128, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	W = Fn2072(m, b+88, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[176]))) = W
	if W == 0 {
		goto a
	}
	e = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	X = Fn2072(m, b+84, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	ep = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	Y = Fn2072(m, b+80, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	Z = Fn2072(m, b+76, b+128, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	aa = Fn2072(m, b+72, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159])))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	ab = Fn2072(m, b+68, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204]))) = ab
	if ab == 0 {
		goto a
	}
	w = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[208])))
	ac = Fn2072(m, b+64, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[209]))) = ac
	if ac == 0 {
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	cZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[212])))
	ad = Fn2072(m, b+60, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[213]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ae = Fn2072(m, b+56, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223])))
	af = Fn2072(m, b+52, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	ag = Fn2072(m, b+48, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	ah = Fn2072(m, b+44, b+128, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[236]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	ai = Fn2072(m, b+40, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	aj = Fn2072(m, b+36, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	ak = Fn2072(m, b+32, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[249]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[251])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	am = Fn2072(m, b+28, b+128, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253]))) = am
	if am == 0 {
		goto a
	}
	z = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	ao = Fn2072(m, b+24, b+128, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260])))
	ap = Fn2072(m, b+20, b+128, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[261]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264])))
	aq = Fn2072(m, b+16, b+128, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[265]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[267])))
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	ar = Fn2072(m, b+12, b+128, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269]))) = ar
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		H = 0
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = 0
	if at == I {
		aw = I
		goto c
	}
	H = I
b:
	m.G0 = b + 224
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto b
a:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		H = K
		goto b
	}
	J = -1
	av = au + J
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		H = J
		goto b
	}
	aw = J
	goto c
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cx, b, cy, ah, ai, aC, aj, cz, cA, t, V, cB, cC, cD, W int32
	var aD, c, cE, aE, cF, aF, cG, X, cH, cI, cJ, aG, aH, cK, B, aI int32
	var aJ, aK, aL, cL, cM, aM, cN, aN, cO, cP, u, ak, aO, aP, aQ, cQ int32
	var aR, cR, aS, cS, cT, v, al, j, aT, aU, cU, cV, aV, aW, aX, cW int32
	var am, Y, aY, cX, aZ, cY, a0, cZ, c0, d, a1, a2, c1, an, c2, F int32
	var a3, a4, c3, c4, c5, a5, o, c6, a6, c7, a7, c8, c9, k, a8, a9 int32
	var ba, da, db, Z, l, bb, ao, bc, bd, be, dc, dd, de, df, bf, bg int32
	var bh, bi, bj, dg, ap, dh, G, bk, bl, di, dj, dk, bm, p, dl, bn int32
	var dm, bo, dn, do, q, bp, bq, dp, dq, aq, ar, br, bs, bt, bu, H int32
	var C, bv, bw, bx, aa, by, bz, bA, bB, bC, bD, h, dr, bE, ds, bF int32
	var dt, du, r, bG, ab, bH, dv, bI, bJ, I, dw, dx, bK, bL, bM, bN int32
	var w, bO, dy, J, dz, dA, dB, dC, dD, s, bP, bQ, bR, bS, dE, dF int32
	var as, dG, dH, dI, K, bT, bU, bV, bW, dJ, dK, bX, D, bY, bZ, b0 int32
	var dL, dM, i, b1, b2, dN, dO, dP, b3, dQ, dR, dS, dT, at, dU, b4 int32
	var b5, au, ac, b6, x, dV, E, b7, dW, dX, L, b8, b9, ca, dY, cb int32
	var cc, dZ, d0, d1, d2, N, O, P, Q, cd, ce, cf, ad, ae, af, cg int32
	var ch, av, y, z, A, ci, cj, ck, aw, ax, ay, az, aA, cl, e, f int32
	var g, cm, R, S, T, cn, co, cp, cq, cr, cs, n, ag, ct, cu, cv int32
	var U int32
	var d3, cw int64
	_, _, _, _, _ = cD, cJ, dw, dK, d2
	aB = 0
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	cy = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	if l3 == aB {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 107542
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+106922, b+16)
	a = m.M
b:
	cv = m.G1
	Fn2266(m, cv+89730, 135, cv+777)
	a = m.M
	U = 0
e:
	m.G0 = b + 96
	return U
q:
	aI = 136
	aJ = 0
	if B == aJ {
		aA = aI
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cL = m.G5
	if B != cL {
		goto s
	}
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[272])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aN == 0 {
		goto U
	}
	cO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	u = cO
V:
	ak = 0
	if u == ak {
		e = ak
		f = ak
		g = aI
		goto a
	}
	aO = m.Env.PyObject_Size(m, u)
	a = m.M
	if aO != -1 {
		goto W
	}
	y = u
	z = 0
	A = 136
f:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if ci <= 1073741823 {
		goto X
	}
	e = 0
	f = z
	g = A
a:
	cm = m.G1
	Fn2266(m, cm+89730, g, cm+777)
	a = m.M
	R = e
	S = f
	T = aJ
Y:
	if S == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	if R == 0 {
		n = T
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		n = T
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		n = T
		goto c
	}
	cr = R
	cs = T
Z:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	n = cs
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		U = n
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		U = n
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		U = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = n
	goto e
aa:
	cK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	B = cK
	goto q
ab:
	if t == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	cE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[271])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aF == 0 {
		goto aa
	}
	cG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	B = cG
	goto q
o:
	if l2 != 1 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto j
p:
	aj = 0
	cz = m.G1
	cA = Fn2356(m, l3, l1+l2<<2, b+80, aj, b+76, l2, ah, cz+90088, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA < aj {
		goto ab
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 107542
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, V+106922, b+48)
	a = m.M
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
h:
	cl = 0
	e = cl
	f = cl
	g = aA
	goto a
k:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = aw
	f = ay
	g = az
	goto a
t:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cg <= 1073741823 {
		goto ae
	}
	e = 0
	f = ae
	g = af
	goto a
s:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[271])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if a0 == 0 {
		goto af
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	d = cZ
ag:
	if d != 0 {
		goto ah
	}
	aA = 138
	goto h
U:
	cP = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	u = cP
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if aO != 1 {
		goto s
	}
	cQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[272])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aS == 0 {
		goto ai
	}
	cS = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	v = cS
aj:
	if v != 0 {
		goto ak
	}
	aA = 137
	goto h
ai:
	cT = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	v = cT
	goto aj
ak:
	al = 0
	j = Fn2358(m, v, al, al)
	a = m.M
	if j == 0 {
		y = v
		z = al
		A = 137
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G33
	if cU != cV {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV <= 1073741823 {
		goto am
	}
	n = j
	goto c
w:
	if 1073741823 < am {
		n = Y
		goto c
	}
	aY = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY == 0 {
		cr = j
		cs = Y
		goto Z
	}
	n = Y
	goto c
al:
	aX = m.Env.PyObject_Str(m, j)
	a = m.M
	if aX != 0 {
		goto an
	}
	ad = j
	ae = 0
	af = 137
	goto t
am:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	am = aW
	Y = j
	goto w
an:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	am = cW
	Y = aX
	goto w
af:
	c0 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	d = c0
	goto ag
ah:
	a1 = m.G5
	if d == a1 {
		h = a1
		goto d
	}
	a2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[280])))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[281])))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, an, c2)
	a = m.M
	if F == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	o = F
x:
	c6 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[282])))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a7 == 0 {
		goto ap
	}
	c8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, o, a6)
	a = m.M
	k = c8
aq:
	if k != 0 {
		goto ar
	}
	N = 0
	O = o
	P = d
	Q = 139
y:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		e = N
		f = P
		g = Q
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		e = N
		f = P
		g = Q
		goto a
	}
	aw = N
	ax = O
	ay = P
	az = Q
	goto k
z:
	e = 0
	f = d
	g = 139
	goto a
A:
	R = x
	S = h
	T = cf
	goto Y
d:
	dr = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[272])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bF == 0 {
		goto as
	}
	dt = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	r = dt
at:
	if r != 0 {
		goto au
	}
	e = 0
	f = h
	g = 141
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto av
	}
	c3 = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn2273(m, an)
	a = m.M
	if a5 == 0 {
		goto z
	}
	o = a5
	goto x
ap:
	c9 = m.Env.PyObject_GetAttr(m, o, a6)
	a = m.M
	k = c9
	goto aq
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, db, b+80, int32(-2147483646), Z)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto l
	}
	ao = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		bd = ao
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		e = Z
		f = d
		g = 139
		goto a
	}
	dc = m.G26
	if l == dc {
		goto C
	}
	dd = m.G14
	if l == dd {
		goto C
	}
	de = m.G5
	if l != de {
		goto ay
	}
C:
	df = m.G26
	bg = base.B2i32(l == df)
az:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bg == 0 {
		goto aA
	}
	h = d
	goto d
ay:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto az
	}
	y = l
	z = d
	A = 139
	goto f
aA:
	bj = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[280])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[281])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ap, dh)
	a = m.M
	if G == 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		p = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	p = G
E:
	dl = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[284])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bo == 0 {
		goto aC
	}
	dn = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	q = dn
aD:
	if q != 0 {
		goto aE
	}
	ad = p
	ae = d
	af = 140
	goto t
aB:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto F
	}
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bl, dj)
	a = m.M
	if dk != 0 {
		goto aF
	}
	e = Z
	f = d
	g = 140
	goto a
F:
	bm = Fn2273(m, ap)
	a = m.M
	if bm != 0 {
		p = bm
		goto E
	}
	e = Z
	f = d
	g = 140
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aC:
	do = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	q = do
	goto aD
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G32
	if dp == dq {
		goto aG
	}
	H = q
	C = 0
	bv = b + 84
	bw = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	bx = 0
	aa = Fn2257(m, H, bv, bw, bx)
	a = m.M
	if C == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if aa != 0 {
		goto aI
	}
	e = 0
	f = d
	g = 140
	goto a
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	H = aq
	C = ar
	bv = b + 80
	bw = 2
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		h = aa
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		h = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = aa
	goto d
as:
	du = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	r = du
	goto at
au:
	bG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[273])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[274])))
	if bH < 1 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dv != 16 {
		goto J
	}
	bI = m.G1
	bJ = bH + -1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[274]))) = bJ
	I = *(*int32)(unsafe.Add(a, uint32(bI+927364+bJ<<2)+1668))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(I))) = cw
	dw = m.Env.PyObject_Init(m, I, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	w = I
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bO + 1
aM:
	dy = m.G2
	J = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
	s = Fn2387(m, dz, dy+1108, dA, w, dB, dC, dD)
	a = m.M
	if s == 0 {
		K = w
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+60)))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(dF)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if dE == as {
		goto aN
	}
	dG = m.G1
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetString(m, dI, dG+58378)
	a = m.M
	bY = as
aO:
	N = bY
	O = s
	P = h
	Q = 141
	goto y
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[285])))
	i = m.Env.PyUnicode_Join(m, dM, D)
	a = m.M
	if i != 0 {
		goto aQ
	}
	y = D
	z = h
	A = 141
	goto f
aN:
	dJ = m.G5
	dK = Fn2282(m, s, dJ, b+80)
	a = m.M
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+60)) = uint8(bX)
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D != 0 {
		goto aP
	}
	bY = bX
	goto aO
n:
	bT = 141
	bU = m.G1
	Fn2266(m, bU+37145, bT, bU+777)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	y = r
	z = h
	A = bT
	goto f
J:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	bK = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if bK != 0 {
		w = bK
		goto aL
	}
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		K = bL
		goto n
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	K = bN
	goto n
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	dN = m.G5
	if i == dN {
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dO == 0 {
		goto P
	}
	dP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[286])))
	dQ = m.G5
	if b3 != dQ {
		goto aR
	}
	dR = m.G5
	dS = m.Env.PyNumber_Add(m, dR, i)
	a = m.M
	at = dS
aS:
	if at != 0 {
		goto aT
	}
	e = i
	f = h
	g = 142
	goto a
g:
	dV = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[287])))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b7 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	L = m.Env.PyObject_VectorcallMethod(m, dX, b+80, int32(-2147483645), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if L != 0 {
		goto aV
	}
	e = x
	f = h
	g = 143
	goto a
R:
	if 1073741823 < au {
		x = ac
		goto g
	}
	b6 = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		x = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = ac
	goto g
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 <= 1073741823 {
		goto aW
	}
	x = i
	goto g
aR:
	dT = m.Env.PyUnicode_Concat(m, b3, i)
	a = m.M
	at = dT
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	au = dU
	ac = at
	goto R
aW:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	au = b5
	ac = i
	goto R
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dY = m.G33
	if ca == dY {
		cf = L
		goto A
	}
	cb = m.G5
	if L == cb {
		cf = cb
		goto A
	}
	cc = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, cc+29047, b)
	a = m.M
	N = x
	O = L
	P = h
	Q = 143
	goto y
ae:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	av = 0
	if ch == av {
		aw = av
		ax = ad
		ay = ae
		az = af
		goto k
	}
	e = av
	f = ae
	g = af
	goto a
X:
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	ck = 0
	if cj != 0 {
		e = ck
		f = z
		g = A
		goto a
	}
	aw = ck
	ax = y
	ay = z
	az = A
	goto k
}
func Fn3279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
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
	d0 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[289])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 107542
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, aa+106922, b)
	a = m.M
b:
	cM = m.G1
	Fn3396(m, cM+48815, 134, cM+2957)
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
	Fn3396(m, cF+48815, g, cF+2957)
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
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[290])))
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[291])))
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
	cQ = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, am, cP+48838)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 48838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 107542
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Y+106922, b+32)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[290])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[292])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[290])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[293])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[290])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[294])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[290])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[295])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[290])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[291])))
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
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, aA, cF, ai, aB, cG, cH, o, aC, aD, aj, aE, V, aF, i int32
	var cI, cJ, d, aG, aH, aI, ak, cK, cL, cM, cN, aJ, cO, al, cP, H int32
	var aK, aL, cQ, cR, cS, aM, am, W, cT, cU, cV, p, cW, cX, X, an int32
	var aN, aO, aP, aQ, I, aR, F, aS, aT, c, aU, aV, aW, aX, aY, ao int32
	var aZ, a0, a1, cY, ap, cZ, J, a2, a3, c0, c1, c2, a4, aq, q, c3 int32
	var c4, Y, ar, a5, a6, a7, a8, a9, K, G, ba, bb, r, bc, bd, be int32
	var bf, Z, bg, bh, c5, c6, bi, c7, c8, c9, e, bj, bk, bl, da, bm int32
	var db, dc, dd, bn, de, df, bo, dg, bp, bq, br, bs, y, bt, bu, dh int32
	var di, as, at, bv, bw, dj, aa, ab, L, au, av, aw, z, bx, by, bz int32
	var bA, ac, f, g, dk, ax, bB, bC, bD, ay, bE, bF, dl, bG, bH, dm int32
	var bI, dn, bJ, do, dp, h, bK, bL, bM, dq, dr, A, bN, az, bO, bP int32
	var bQ, bR, ds, bS, dt, bT, du, dv, bU, bV, bW, dw, bX, dx, bY, dy int32
	var dz, s, dA, bZ, dB, b0, dC, dD, b1, b2, b3, dE, b4, dF, b5, dG int32
	var dH, t, dI, b6, dJ, b7, dK, dL, b8, b9, ca, cb, B, C, D, E int32
	var cc, cd, N, O, P, j, k, l, n, ad, ce, cf, u, v, w, x int32
	var ae, cg, ch, ci, Q, R, S, T, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, af, ct, cu, ag, cv, cw, cx, cy, dM, dN, dO, dP, dQ, cz int32
	var cA, ah, cB, cC, cD, U int32
	var dR int64
	_, _, _, _ = cN, cV, dd, dQ
	cE = m.G0
	b = cE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	dR = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	if l3 == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	aB = 0
	cG = m.G1
	cH = Fn3650(m, l3, l1+l2<<2, b+72, b+88, aB, ai, cG+47214)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH < aB {
		goto R
	}
	if o != 0 {
		goto S
	}
	cx = b + 72
T:
	cy = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(cx)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy + 47214
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cy+97034, b+48)
	a = m.M
R:
	if o == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cD = m.G1
	Fn3552(m, cD+47195, 384, cD+3459)
	a = m.M
	U = 0
e:
	m.G0 = b + 112
	return U
w:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if d == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if T == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	if Q == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		U = R
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		U = R
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		U = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = R
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	ci = m.G1
	Fn3552(m, ci+47195, v, ci+3459)
	a = m.M
	Q = u
	R = 0
	S = w
	T = x
	goto w
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		u = j
		v = k
		w = l
		x = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	u = j
	v = k
	w = l
	x = n
	goto a
d:
	j = 0
	k = N
	l = O
	n = P
	goto c
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[298])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[299])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ap, cZ)
	a = m.M
	if J == a0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	q = J
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c4 = m.G32
	if c3 == c4 {
		goto Y
	}
	a9 = b + 76
	K = q
	G = 0
	ba = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bb = 0
	r = Fn3548(m, K, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if G == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	bg = 388
	if r == Z {
		N = bg
		O = c
		P = Z
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = m.G9
	c6 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[300])))
	if bh == c5 {
		goto aa
	}
	c7 = m.G10
	if bh != c7 {
		goto ab
	}
aa:
	c8 = Fn3666(m, r, bi)
	a = m.M
	e = c8
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		N = bg
		O = c
		P = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	da = m.G5
	if e != da {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 21364
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bm+107182, b+64)
	a = m.M
	aw = bl
A:
	u = aw
	v = 388
	w = c
	x = 0
	goto a
p:
	aZ = 0
	u = ao
	v = 387
	w = aZ
	x = aZ
	goto a
B:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G32
	if cW == cX {
		goto ae
	}
	I = p
	aR = b + 76
	F = 0
	aS = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aT = 0
	c = Fn3548(m, I, aR, aS, aT)
	a = m.M
	if F == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if c != 0 {
		goto U
	}
	ao = aY
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W + 47214
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W + 29282
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, W+106922, b+16)
	a = m.M
	goto b
ag:
	aJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[298])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[301])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if H == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	p = H
	goto B
u:
	if l2 != 0 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 47214
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, ak+97034, b)
	a = m.M
	goto b
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		cx = b + 72 | 4
		goto T
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aE {
		i = aj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		i = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
	i = V
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aI = 0
	N = 386
	O = aI
	P = aI
	goto d
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto F
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aL, cR)
	a = m.M
	if cS != 0 {
		goto aj
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ao = aM
	goto p
F:
	am = Fn3555(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		p = am
		goto B
	}
	ao = 0
	goto p
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ae:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	I = X
	aR = b + 72
	F = an
	aS = 2
	goto af
V:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto H
	}
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a3, c1)
	a = m.M
	if c2 != 0 {
		goto am
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	N = 388
	O = c
	P = a4
	goto d
H:
	aq = Fn3555(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		q = aq
		goto X
	}
	N = 388
	O = c
	P = 0
	goto d
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	a9 = b + 72
	K = Y
	G = ar
	ba = 2
	goto Z
ab:
	c9 = m.Env.PyObject_GetItem(m, r, bi)
	a = m.M
	e = c9
	goto ac
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	f = ac
	g = ac
ap:
	dk = Fn3677(m, z, bx, b+104, b+108, b+100, by)
	a = m.M
	switch dk + 1 {
	case 0:
		B = f
		C = 388
		D = g
		E = z
		goto f
	case 1:
		goto aq
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == bD {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = m.Env.PyObject_SetAttr(m, c, ax, ay)
	a = m.M
	if dl != -1 {
		f = ay
		g = ax
		goto ap
	}
	B = ay
	C = 389
	D = ax
	E = z
f:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		j = B
		k = C
		l = c
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = B
	k = C
	l = c
	n = D
	goto c
L:
	z = y
	bx = 0
	by = bs
	goto J
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if bn == de {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[304])))
	dg = m.G10
	if bn != dg {
		goto as
	}
ar:
	bp = m.Env.PyDict_Size(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto at
	}
	L = e
	au = bp
	av = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		z = L
		bx = au
		by = av
		goto J
	}
	aw = 0
	goto A
as:
	if bo == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto av
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	aw = bt
	goto A
at:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + br
	L = e
	au = bp
	av = br
	goto M
g:
	L = aa
	au = ab
	av = 0
	goto M
au:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aa = dj
	ab = 0
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = m.G13
	if bu == dh {
		goto L
	}
	di = m.G11
	if bu == di {
		goto L
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		aa = as
		ab = at
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		aa = as
		ab = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = as
	ab = at
	goto g
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	dm = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[305])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bJ == 0 {
		goto aw
	}
	do = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	h = do
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bK = 390
	if h == 0 {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
ay:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	A = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
t:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	if A == bR {
		u = f
		v = bK
		w = c
		x = g
		goto a
	}
	ds = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[305])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if bT == 0 {
		goto aA
	}
	du = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, A)
	a = m.M
	bU = du
aB:
	if 0 <= bU {
		goto aC
	}
	B = f
	C = 390
	D = g
	E = A
	goto f
aw:
	dp = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	h = dp
	goto ax
az:
	az = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bP = az
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
aD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO
	goto aE
aA:
	dv = m.Env.PyObject_SetAttr(m, c, bS, A)
	a = m.M
	bU = dv
	goto aB
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	dw = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[306])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bY == 0 {
		goto aF
	}
	dy = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, bX)
	a = m.M
	s = dy
aG:
	if s != 0 {
		goto aH
	}
	j = f
	k = 391
	l = c
	n = g
	goto c
aF:
	dz = m.Env.PyObject_GetAttr(m, d, bX)
	a = m.M
	s = dz
	goto aG
aH:
	dA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[306])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if b0 == 0 {
		goto aI
	}
	dC = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, s)
	a = m.M
	b1 = dC
aJ:
	if 0 <= b1 {
		goto aK
	}
	B = f
	C = 391
	D = g
	E = s
	goto f
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bZ, s)
	a = m.M
	b1 = dD
	goto aJ
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	dE = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[307])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if b5 == 0 {
		goto aL
	}
	dG = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = dG
aM:
	if t != 0 {
		goto aN
	}
	j = f
	k = 392
	l = c
	n = g
	goto c
aL:
	dH = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = dH
	goto aM
aN:
	dI = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[307])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if b7 == 0 {
		goto aO
	}
	dK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, t)
	a = m.M
	b8 = dK
aP:
	if 0 <= b8 {
		goto aQ
	}
	B = f
	C = 392
	D = g
	E = t
	goto f
aO:
	dL = m.Env.PyObject_SetAttr(m, c, b6, t)
	a = m.M
	b8 = dL
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aR:
	Q = f
	R = c
	S = c
	T = g
	goto w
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
	eL = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[308])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 107542
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, H+106922, b)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[311])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[312])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[310])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[310])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[313])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[309])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107542
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, F+106922, b+32)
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
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[312])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[309])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[311])))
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
	al = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[314])))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		b9 = al
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[314])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[315])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[315])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[315])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[318])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[310])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[310])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[319])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[315])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[315])))
	eF = m.Env.PyObject_Format(m, i, eE)
	a = m.M
	S = eF
	goto V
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
	eb = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[320])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 107542
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Y+106922, b+48)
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
	ea = m.Env.PyErr_Format(m, d9, d7+55781, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[323])))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= b4 {
		u = az
		goto G
	}
	b7 = b4
	b8 = b3 + 964272
	b9 = az
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = b7 + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	u = dO
G:
	ca = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[321])))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[324])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[325])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[326])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[321])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[322])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 107542
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, W+106922, b+80)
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
	du = m.Env.PyErr_Format(m, dt, dr+107006, b)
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
	dx = m.Env.PyErr_Format(m, dw, bq+55781, b+16)
	a = m.M
	goto e
az:
	br = 107542
	goto aA
au:
	dA = m.G1
	z = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		aH = dA + 107542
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
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[327])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[328])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		u = aA
		goto G
	}
	b7 = b6
	b8 = b5 + 963708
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
	cj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[326])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[329])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[330])))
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
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[330]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[331]))) = K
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
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[332]))) = aO
	if aO == 0 {
		s = L
		goto e
	}
	aP = m.G1
	aQ = m.Env.PyImport_AddModuleRef(m, aP+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[333]))) = aQ
	if aQ == 0 {
		s = L
		goto e
	}
	aR = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[330])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[332])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88690, cs)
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 58180
	aT = e + 32
	cv = m.Env.PyOS_snprintf(m, aT, int32(200), ac+79676, e)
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
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[334]))) = aV
	if aV == ae {
		s = ae
		goto e
	}
	af = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+107542, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[335]))) = aX
	if aX == af {
		s = af
		goto e
	}
	ag = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+107542, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[336]))) = aZ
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a0+437232+N))))
	a1 = cy & 31
	a2 = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, a0+437296+ai, a1, a2)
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
	*(*int32)(unsafe.Add(a, uint32(cA+975972+N+24))) = P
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[337])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = g
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[338])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = g
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[339])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = g
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[340])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = g
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[341])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = g
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[342])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = g
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[343])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[344])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[345])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[346])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[347])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[348])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[349])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[350])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[351])))
	if di == 0 {
		goto K
	}
	ak = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[330])))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[344])))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[342])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[330])))
	dq = m.Env.PyDict_SetItemString(m, al, a4+353, dp)
	a = m.M
	if dq < 0 {
		goto f
	}
L:
	am = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[347])))
	dt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	p = Fn7683(m, ds, e+32, dt)
	a = m.M
	if p == 0 {
		goto f
	}
	a5 = 1
	du = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[340])))
	z = Fn7684(m, p, a6)
	a = m.M
	if z == 0 {
		ap = a5
		aq = p
		goto i
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[331])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dy
	bb = 1
	dz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[347])))
	dA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[339])))
	q = Fn7683(m, dz, e+32, dA)
	a = m.M
	if q != 0 {
		goto M
	}
	c = bb
	b = 2
a:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[330])))
	if dQ == 0 {
		goto N
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[331])))
	if c^1|base.B2i32(dS == 0) != 0 {
		goto c
	}
	dT = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[352])))
	if G == 0 {
		goto h
	}
	dU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[353])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[331])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[330])))
	if Z == 0 {
		goto d
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[330]))) = 0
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[330])))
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
	m.Env.PyErr_SetString(m, cq, co+99941)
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
	bd = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[341])))
	A = Fn7684(m, q, bd)
	a = m.M
	if A == 0 {
		ap = bc
		aq = q
		goto i
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[331])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[347])))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[339])))
	r = Fn7683(m, dG, e+32, dH)
	a = m.M
	if r == 0 {
		c = bb
		b = 3
		goto a
	}
	bi = 3
	dI = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[349])))
	B = Fn7684(m, r, bj)
	a = m.M
	if B == 0 {
		ap = bi
		aq = r
		goto i
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[331])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[331])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[346])))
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
	v = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[352])))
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
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[352]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[353]))) = 274877906945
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
	n = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[353])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[354])))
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
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[354]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[352]))) = aE
	eb = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[353])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[353])))
	ca = ed
ag:
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[353]))) = ca + 1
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
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dx = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[357])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 98503
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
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
	cK = m.Env.PyErr_Format(m, cJ, u+106922, b)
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
	Fn9238(m, cu+98498, 135, cu+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 98503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29282
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, Q+106922, b+32)
	a = m.M
	goto f
b:
	aQ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[358])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[359])))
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
	c = Fn9231(m, w, aZ, a0)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[358])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[360])))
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
	f = Fn9231(m, y, bg, bh)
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
	F = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[361])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[362])))
	if bs < 1 {
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if da != 28 {
		goto J
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[362]))) = bu
	n = *(*int32)(unsafe.Add(a, uint32(bt+989572+bu<<2)+1556))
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
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[363])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[364])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[365])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[366])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[367])))
	bD = Fn9401(m, de, dd+5301, df, o, dg, dh, di)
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
	dj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[358])))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[368])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[369])))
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
	b0 = Fn9231(m, C, bY, bZ)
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
	Fn9238(m, b7+98498, d, b7+3054)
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
	cy = Fn9389(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cx+98503)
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
	Fn9238(m, a6+98498, 136, a6+3054)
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
	aU = Fn9245(m, am)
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
	Fn9238(m, bL+37290, bK, bL+3054)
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
	bb = Fn9245(m, ap)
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
	bQ = Fn9245(m, as)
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
func Fn10461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cw, b, aC, J, aD, ad, aE, ae, aF, af, aG, cx, cy, ag, aH int32
	var ah, aI, ai, aJ, K, cz, cA, cB, cC, cD, aK, aL, aj, ak, cE, al int32
	var am, r, s, cF, cG, cH, cI, aM, g, L, an, N, aN, cJ, cK, c int32
	var aO, aP, aQ, aR, cL, aS, cM, aT, cN, cO, q, aU, aV, aW, cP, cQ int32
	var h, cR, ao, ap, O, cS, cT, cU, aX, t, cV, cW, w, aY, aZ, cX int32
	var cY, aq, ar, a0, a1, a2, a3, a4, as, x, a5, y, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, cZ, at, c0, z, bg, bh, c1, c2, c3, bi int32
	var o, c4, c5, au, av, bj, bk, bl, bm, bn, A, u, bo, k, bp, bq int32
	var br, bs, c6, c7, c8, c9, bt, bu, bv, bw, da, db, f, dc, aw, B int32
	var P, dd, de, df, bx, l, dg, ax, Q, dh, di, dj, by, p, bz, dk int32
	var dl, bA, dm, dn, bB, bC, bD, bE, bF, C, D, bG, bH, i, j, n int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, do, dp, ay, az, bQ, bR, bS, bT int32
	var bU, aA, E, bV, F, bW, bX, bY, bZ, b0, b1, b2, b3, b4, dq, b5 int32
	var dr, ds, dt, b6, R, b7, du, b8, dv, b9, ca, cb, cc, cd, S, T int32
	var ce, cf, U, V, d, e, cg, v, G, ch, ci, W, cj, ck, X, cl int32
	var cm, Y, cn, co, H, Z, dw, dx, dy, aa, cp, cq, ab, cr, cs, ac int32
	var ct, cu, cv, I int32
	var dz, dA int64
	_, _ = cB, dy
	aB = 0
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	if l3 == aB {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto n
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 29282
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+106922, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cv = m.G1
	Fn10343(m, cv+92363, 303, cv+2132)
	a = m.M
	I = 0
f:
	m.G0 = b + 96
	return I
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+106922, b+32)
	a = m.M
	goto d
T:
	H = s + 2
	goto c
U:
	H = s + 3
	goto c
V:
	H = l2 + ak
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c != 0 {
		goto W
	}
	d = 304
	e = g
a:
	cg = m.G1
	Fn10343(m, cg+92363, d, cg+2132)
	a = m.M
	v = 0
	G = e
s:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		I = v
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		I = v
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		I = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = v
	goto f
u:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		am = l2
		goto X
	}
	aj = b + 56 + l2<<2
	ak = 0
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cE == 0 {
		goto V
	}
	al = ak + 1
	if aL^al != 3 {
		aj = aj + 4
		ak = al
		goto Y
	}
	am = l2 + al
X:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + am<<2
	s = am
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if cF == 0 {
		H = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cG != 0 {
		goto aa
	}
	H = s + 1
	goto c
Q:
	cC = m.G1
	cD = Fn10435(m, l3, aD, b+80, b+56, l2, J, cC+92453)
	a = m.M
	if cD < 0 {
		goto d
	}
	goto u
n:
	if l2 != 3 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto g
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cx = m.G1
	cy = Fn10435(m, l3, aD, b+80, b+56, l2, J, cx+92453)
	a = m.M
	if cy < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto o
R:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto p
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cH == 0 {
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cI == 0 {
		goto U
	}
	aM = s + 4
	if aM != 3 {
		r = r + 16
		s = aM
		goto Z
	}
	goto g
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[373])))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aT == 0 {
		goto ah
	}
	cN = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, N, aS)
	a = m.M
	q = cN
ai:
	if q != 0 {
		goto aj
	}
	d = 305
	e = c
	goto a
ah:
	cO = m.Env.PyObject_GetAttr(m, N, aS)
	a = m.M
	q = cO
	goto ai
aj:
	aU = m.Env.PySequence_Contains(m, q, c)
	a = m.M
	if 0 <= aU {
		goto ak
	}
	S = q
	T = 305
al:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		d = T
		e = c
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		d = T
		e = c
		goto a
	}
	U = S
	V = T
l:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	e = c
	goto a
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if aU != 0 {
		goto am
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[374])))
	h = Fn10333(m, cQ)
	a = m.M
	if h != 0 {
		goto an
	}
	d = 306
	e = c
	goto a
ao:
	dq = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < b5 {
		goto ap
	}
	dr = m.G9
	*(*int32)(unsafe.Add(a, uint32(dr))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[375])))
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b6
	R = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto x
	}
	du = m.G9
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = b8
	if b8 != 0 {
		goto x
	}
	dv = m.G9
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	if R != 0 {
		goto aq
	}
	d = 309
	e = c
	goto a
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = m.G32
	if do == dp {
		goto as
	}
	bU = b + 76
	aA = 0
	E = f
	bV = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	F = Fn10335(m, E, bU, bV)
	a = m.M
	Fn10317(m, aA)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	b0 = 308
	if F == 0 {
		d = b0
		e = c
		goto a
	}
	b1 = 0
	Fn10374(m, F, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		d = b0
		e = c
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	b4 = 308
	if b3 != 0 {
		d = b4
		e = c
		goto a
	}
	U = F
	V = b4
	goto l
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i == 0 {
		d = j
		e = c
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		d = j
		e = c
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL == 0 {
		U = i
		V = j
		goto l
	}
	d = j
	e = c
	goto a
am:
	bf = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[376])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[377])))
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, at, c0)
	a = m.M
	if z == 0 {
		goto au
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		o = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	o = z
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = m.G32
	if c4 == c5 {
		goto av
	}
	bn = b + 84
	A = o
	u = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	k = Fn10335(m, A, bn, bo)
	a = m.M
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if k != 0 {
		goto ax
	}
	d = 307
	e = c
	goto a
an:
	cR = m.G1
	ao = 0
	ap = 306
	O = m.Env.PyObject_Repr(m, c)
	a = m.M
	if O == ao {
		i = ao
		j = ap
		n = h
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[378])))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cU = m.G33
	if cT == cU {
		t = O
		goto ay
	}
	aX = Fn10453(m, O, cS)
	a = m.M
	if aX == 0 {
		i = ao
		j = ap
		n = h
		goto b
	}
	t = aX
ay:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[379])))
	w = m.Env.PyUnicode_Concat(m, cW, t)
	a = m.M
	if w == 0 {
		i = t
		j = ap
		n = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G32
	if cX == cY {
		goto az
	}
	a4 = b + 84
	as = 0
	x = h
	a5 = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	y = Fn10335(m, x, a4, a5)
	a = m.M
	Fn10317(m, as)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	ba = 306
	if y == 0 {
		d = ba
		e = c
		goto a
	}
	bb = 0
	Fn10374(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		d = ba
		e = c
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	be = 306
	if bd == 0 {
		U = y
		V = be
		goto l
	}
	d = be
	e = c
	goto a
az:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a4 = b + 80
	as = ar
	x = aq
	a5 = 2
	goto aA
au:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bh, c2)
	a = m.M
	if c3 != 0 {
		goto aD
	}
	d = 307
	e = c
	goto a
J:
	bi = Fn10336(m, at)
	a = m.M
	if bi != 0 {
		o = bi
		goto D
	}
	d = 307
	e = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bk + 1
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bn = b + 80
	A = au
	u = av
	bo = 3
	goto aw
ax:
	c6 = m.G26
	if k == c6 {
		goto L
	}
	c7 = m.G14
	if k == c7 {
		goto L
	}
	c8 = m.G5
	if k != c8 {
		goto aG
	}
L:
	c9 = m.G26
	bu = base.B2i32(k == c9)
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if bu == 0 {
		goto ao
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[374])))
	f = Fn10333(m, db)
	a = m.M
	if f != 0 {
		goto aI
	}
	d = 308
	e = c
	goto a
aG:
	bt = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bt {
		bu = bt
		goto aH
	}
	S = k
	T = 307
	goto al
aI:
	dc = m.G1
	aw = 0
	B = 308
	P = m.Env.PyObject_Repr(m, c)
	a = m.M
	if P == aw {
		i = aw
		j = B
		n = f
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[378])))
	de = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = m.G33
	if de == df {
		l = P
		goto aJ
	}
	bx = Fn10453(m, P, dd)
	a = m.M
	if bx == 0 {
		i = aw
		j = B
		n = f
		goto b
	}
	l = bx
aJ:
	dg = m.G1
	ax = 0
	Q = m.Env.PyObject_Repr(m, an)
	a = m.M
	if Q == ax {
		D = ax
		goto N
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[378])))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = m.G33
	if di == dj {
		p = Q
		goto aK
	}
	by = Fn10453(m, Q, dh)
	a = m.M
	if by == 0 {
		D = ax
		goto N
	}
	p = by
aK:
	bz = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = 25
	bD = 31
	bE = 2
	bF = 7
	C = Fn10454(m, b+80, 4, dm+dn+47, bB<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bB)>>(uint(bE)%32))&bF|(bA<<(uint(bC)%32)>>(uint(bD)%32)+int32(uint32(bA)>>(uint(bE)%32))&bF))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = p
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		i = D
		j = B
		n = f
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		i = D
		j = B
		n = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = D
	j = B
	n = f
	goto b
as:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bR {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bR + 1
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bU = b + 72
	aA = az
	E = ay
	bV = 2
	goto at
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		v = cb
		G = c
		goto s
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc + 1
	v = cd
	G = c
	goto s
}
func Fn12465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dD = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[383])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 97020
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
	cL = m.Env.PyErr_Format(m, cK, B+106922, b)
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
	Fn12379(m, cA+97007, 60, cA+2383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 97020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, Z+106922, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[384])))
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
	f = Fn12391(m, C, a1, a2)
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
	Fn12379(m, a9+97007, 61, a9+2383)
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
	cF = Fn12457(m, l3, l1+l2<<2, b+80, b+64, l2, ae, cE+97020)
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
	Fn12379(m, ci+97007, k, ci+2383)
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
	I = Fn12391(m, H, b5, b6)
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
	Fn12466(m, I, 0)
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
	Fn12379(m, b0+97007, 61, b0+2383)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[385])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	bi = b + 84
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[387])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[388])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		o = ax
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[388])))
	o = ds
aO:
	bK = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[389])))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[390])))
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
	dh = Fn12399(m, u, n)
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
	bX = Fn12401(m, ay)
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
