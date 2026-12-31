//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p95"
	"unsafe"
)

func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, dW, b, dX, bf, bg, bG, bh, dY, dZ, z, aC, d0, d1, d2, aD int32
	var bH, bi, bI, j, bJ, aE, d3, d4, d5, bK, bL, bM, d6, bj, d7, aj int32
	var bN, bO, d8, d9, ea, bP, t, eb, ec, bk, bl, bQ, bR, bS, bT, Y int32
	var ak, bU, bV, bW, n, bX, bY, bZ, b0, b1, ed, ee, b2, b3, b4, b5 int32
	var aF, al, ef, b6, aG, eg, bm, aH, aI, aJ, b7, aK, d, am, an, e int32
	var q, f, g, h, i, eh, ei, b8, ej, bn, b9, bo, ca, cb, bp, bq int32
	var cc, cd, ek, el, em, ce, cf, cg, ch, Z, c, ci, en, eo, cj, ck int32
	var aL, cl, ep, br, aM, cm, eq, bs, aN, cn, er, co, bt, cp, cq, ao int32
	var es, et, eu, ev, cr, cs, ew, ex, ey, aO, ct, aP, cu, aQ, cv, bu int32
	var cw, bv, cx, cy, cz, cA, ap, aq, ar, as, cB, cC, k, cD, cE, ez int32
	var eA, at, w, bw, eB, cF, A, eC, aa, eD, au, eE, eF, cG, cH, cI int32
	var cJ, cK, cL, cM, l, o, r, p, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var eG, cV, eH, bx, eI, av, cW, cX, eJ, eK, eL, cY, u, eM, eN, by int32
	var bz, cZ, c0, c1, c2, aw, ab, c3, c4, c5, s, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, aR, dg, eO, eP, dh, di, bA, aS, aT, ax, ay int32
	var dj, dk, eQ, eR, eS, eT, eU, bB, aU, aV, aW, aX, bC, dl, dm, x int32
	var B, C, D, E, F, G, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var bD, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, H, I, J, K, L int32
	var N, ac, O, P, Q, R, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var az, ad, ae, af, ag, ah, ai, dH, eV, a8, bE, a9, ba, bb, bc, bd int32
	var dI, S, T, U, V, W, X, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, y, v, be, dT, dU, dV, aA, aB int32
	var eW int64
	_, _, _, _, _ = d2, d5, ev, ey, eU
	bF = 0
	dW = m.G0
	b = dW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	dX = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	if l3 == bF {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto a
	}
	if bf == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 22242
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 107423
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aE+106803, b+48)
	a = m.M
a:
	dV = m.G1
	Fn277(m, dV+22238, 977, dV+2009)
	a = m.M
	aA = 0
	aB = b
f:
	m.G0 = aB + 128
	return aA
c:
	be = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if be == 0 {
		aA = y
		aB = v
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dT {
		aA = y
		aB = v
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dU
	if dU != 0 {
		aA = y
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = y
	aB = v
	goto f
ae:
	bM = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	bj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, d6, bj, d7)
	a = m.M
	if aj == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bN {
		t = aj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bN + 1
	t = aj
G:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ec = m.G32
	if eb == ec {
		goto ag
	}
	Y = 0
	ak = t
	bU = b + 116
	bV = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bW = 0
	n = Fn261(m, ak, bU, bV, bW)
	a = m.M
	if Y == bW {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	if n == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ed = m.G11
	if b1 == ed {
		goto ai
	}
	ee = m.G13
	if b1 != ee {
		goto aj
	}
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b2 <= 1073741823 {
		goto ak
	}
	aK = 0
	d = n
	am = 0
l:
	an = 0
	e = an
	q = aK
	f = an
	g = an
	h = an
	i = an
d:
	if am != 0 {
		goto al
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eh != ei {
		goto am
	}
	if b8 <= q {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ej+q<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if b9 < 1073741824 {
		cb = b9
		bp = bn
		goto I
	}
	bq = bn
J:
	Z = q + 1
	c = bq
an:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G13
	if ci == en {
		goto ao
	}
	eo = m.G11
	if ci != eo {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != 4 {
		ao = cj
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cl {
		br = ck
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = ep
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cm {
		bs = br
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cm + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = eq
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cn {
		co = bs
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cn + 1
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = er
as:
	bt = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cp <= 1073741823 {
		bv = bt
		cx = aN
		cy = aM
		cz = aL
		cA = cp
		goto L
	}
	ap = bt
	aq = aN
	ar = aM
	as = aL
M:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		l = ap
		o = aq
		r = ar
		p = as
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC == 0 {
		cI = ap
		cJ = c
		cK = aq
		cL = ar
		cM = as
		goto N
	}
	l = ap
	o = aq
	r = ar
	p = as
h:
	if i == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	eG = m.G5
	if l == eG {
		e = l
		q = Z
		g = o
		h = r
		i = p
		goto d
	}
	cV = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[3])))
	eI = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, eH, bx, eI)
	a = m.M
	if av == 0 {
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cW {
		u = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cW + 1
	u = av
O:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G32
	if eM == eN {
		goto au
	}
	aw = u
	ab = 0
	c3 = -2147483645
	c4 = b + 112 | 4
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	c5 = 0
	s = Fn261(m, aw, c4, c3, c5)
	a = m.M
	if ab == c5 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	if s == 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dc = m.G5
	if s == dc {
		e = l
		q = Z
		f = dc
		g = o
		h = r
		i = p
		goto d
	}
	dd = 0
	de = m.Env.PySequence_Contains(m, j, s)
	a = m.M
	if dd <= de {
		goto aw
	}
	dh = 989
ax:
	di = 0
	aY = di
	aZ = dh
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = s
	a6 = di
	a7 = dd
t:
	H = aY
	I = aZ
	J = a0
	K = a1
	L = a2
	N = a3
	ac = a4
	O = a5
	P = 0
	Q = a6
	R = a7
u:
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if R == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ad = I
	ae = J
	af = K
	ag = L
	ah = N
	ai = O
e:
	dH = m.G1
	Fn277(m, dH+22238, ad, dH+2009)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = 0
	bE = eV
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
ay:
	if 1073741823 < bE {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	dI = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
y:
	if T == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if V == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if U == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if X == 0 {
		y = S
		v = b
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dR {
		y = S
		v = b
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dS
	if dS != 0 {
		y = S
		v = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	y = S
	v = b
	goto c
az:
	if z == 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
D:
	bI = 0
	j = m.Env.PyList_New(m, bI)
	a = m.M
	if j != 0 {
		goto ae
	}
	bJ = m.G1
	Fn277(m, bJ+22238, 983, bJ+2009)
	a = m.M
	y = bI
	v = b
	goto c
E:
	if l2 != 1 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	bi = aD
	goto D
F:
	bh = 0
	dY = m.G1
	dZ = Fn411(m, l3, l1+l2<<2, b+112, bh, b+108, l2, bf, dY+22242, bh)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dZ < bh {
		goto az
	}
	if l2 != 0 {
		bi = z
		goto D
	}
	if z != 0 {
		bi = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 22242
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 107423
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aC+106803, b+80)
	a = m.M
	goto a
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto F
k:
	az = 0
	ad = 984
	ae = az
	af = az
	ag = az
	ah = az
	ai = az
	goto e
af:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aC
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bP = Fn278(m, bj)
	a = m.M
	if bP == 0 {
		goto k
	}
	t = bP
	goto G
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bR + 1
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Y = bl
	ak = bk
	bU = b + 112
	bV = 2
	goto ah
S:
	bD = 0
	aY = bD
	aZ = dq
	a0 = dr
	a1 = ds
	a2 = dt
	a3 = du
	a4 = dv
	a5 = dw
	a6 = bD
	a7 = bD
	goto t
b:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	dp = 984
	if F == 0 {
		ad = dp
		ae = B
		af = C
		ag = D
		ah = E
		ai = G
		goto e
	}
	dq = dp
	dr = B
	ds = C
	dt = D
	du = E
	dv = F
	dw = G
	goto S
U:
	if 1073741823 < bm {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	b7 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aK = aH
	d = aI
	am = aJ
	goto l
aj:
	b5 = 0
	aF = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aF != 0 {
		goto aF
	}
	al = 0
	x = n
	B = b5
	C = al
	D = al
	E = al
	F = al
	G = al
	goto b
ak:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	b4 = 0
	bm = b3
	aH = b4
	aI = n
	aJ = b4
	goto U
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if b6 == 0 {
		aG = 0
		x = n
		B = b5
		C = aG
		D = aG
		E = aG
		F = aF
		G = aG
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = eg
	aH = -1
	aI = aF
	aJ = b6
	goto U
aG:
	aY = bB
	aZ = 984
	a0 = i
	a1 = e
	a2 = g
	a3 = h
	a4 = d
	a5 = f
	a6 = ay
	a7 = ax
	goto t
V:
	bC = 984
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aU
	I = bC
	J = i
	K = e
	L = g
	N = h
	ac = d
	O = f
	P = aW
	Q = aX
	R = aV
	goto u
i:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eQ = Fn281(m)
	a = m.M
	if eQ != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	eR = m.G1
	eS = m.G34
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+55889, b+32)
	a = m.M
aH:
	bB = 0
	if w == bB {
		goto aG
	}
	aU = bB
	aV = ax
	aW = 0
	aX = ay
	goto V
r:
	bA = 0
	aY = bA
	aZ = 986
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = f
	a6 = bA
	a7 = bA
	goto t
X:
	dh = 990
	goto ax
g:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if cg <= 1073741823 {
		goto aI
	}
	S = j
	T = i
	U = e
	V = g
	W = h
	X = f
	goto y
al:
	cc = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cc != 0 {
		Z = q
		c = cc
		goto an
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto g
	}
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn276(m, cd, el)
	a = m.M
	if em != 0 {
		goto aJ
	}
	dq = 984
	dr = i
	ds = e
	dt = g
	du = h
	dv = d
	dw = f
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
	bq = bp
	goto J
am:
	if b8 <= q {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		bq = bo
		goto J
	}
	cb = ca
	bp = bo
	goto I
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aI:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	a8 = j
	bE = ch
	a9 = i
	ba = e
	bb = g
	bc = h
	bd = f
	goto ay
N:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	l = cI
	o = cK
	r = cL
	p = cM
	goto h
ap:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k == 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	w = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto aK
	}
	bw = 0
	aS = bw
	aT = ez + 29060
	ax = bw
	ay = bw
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cA + 1
	ap = bv
	aq = cx
	ar = cy
	as = cz
	goto M
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cv + 1
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cw {
		ap = bu
		aq = aQ
		ar = aP
		as = aO
		goto M
	}
	bv = bu
	cx = aQ
	cy = aP
	cz = aO
	cA = cw
	goto L
K:
	if ao < 5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	es = m.G1
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+106887, b)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cq == 4 {
		goto aL
	}
	ao = cq
	goto K
aP:
	if ao < 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	cr = m.G1
	if ao == 1 {
		goto aQ
	}
	cs = 29060
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr + cs
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cr+55889, b+16)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
aQ:
	cs = 107423
	goto aR
aK:
	eB = m.G1
	cF = 0
	A = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		aS = 1
		aT = eB + 107423
		ax = 0
		ay = cF
		goto i
	}
	eC = m.G1
	aa = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aa == 0 {
		aS = 2
		aT = eC + 29060
		ax = A
		ay = cF
		goto i
	}
	eD = m.G1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if au == 0 {
		aS = 3
		aT = eD + 29060
		ax = A
		ay = aa
		goto i
	}
	eE = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eF = Fn409(m, eE, 4)
	a = m.M
	if !(0 <= eF) {
		aU = au
		aV = A
		aW = k
		aX = aa
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cI = au
	cJ = k
	cK = aa
	cL = A
	cM = w
	goto N
at:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto aS
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cX, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cY = Fn278(m, bx)
	a = m.M
	if cY == 0 {
		goto r
	}
	u = cY
	goto O
au:
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cZ + 1
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c0 + 1
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	aw = by
	ab = bz
	c3 = 4
	c4 = b + 112
	goto av
aw:
	if de != 0 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df <= aR {
		goto ab
	}
	if aR <= df>>1 {
		goto ab
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(eO+aR<<2))) = s
	e = l
	q = Z
	f = s
	g = o
	h = r
	i = p
	goto d
ab:
	eP = m.Env.PyList_Append(m, j, s)
	a = m.M
	if eP != -1 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	goto X
	goto X
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, cR, c, cS, an, ao, a2, ap, cT, cU, F, ac, cV, cW, cX, ad int32
	var a3, G, a4, cY, cZ, a5, a6, ae, c0, c1, c2, a7, a8, af, c3, a9 int32
	var ba, d, aq, bb, s, t, c4, c5, bc, c6, ar, bd, as, be, at, bf int32
	var au, bg, bh, c7, c8, c9, bi, bj, da, av, bk, db, dc, bl, b, K int32
	var bm, bn, dd, bo, de, bp, df, dg, i, aw, H, dh, L, di, dj, ax int32
	var dk, dl, dm, v, dn, do, dp, dq, dr, ay, bq, br, bs, ds, N, bt int32
	var bu, dt, ag, du, bv, dv, dw, O, bw, bx, dx, by, dy, dz, j, az int32
	var dA, P, dB, dC, aA, dD, dE, dF, w, dG, dH, dI, dJ, dK, aB, bz int32
	var bA, bB, dL, Q, bC, bD, bE, dM, dN, bF, bG, bH, bI, ah, dO, bJ int32
	var e, ai, aC, q, u, dP, dQ, bK, dR, aD, bL, aE, bM, aF, bN, aG int32
	var bO, bP, dS, dT, dU, bQ, bR, f, R, bS, bT, dV, bU, dW, bV, dX int32
	var dY, k, aH, dZ, S, d0, d1, aI, d2, d3, d4, x, d5, d6, d7, d8 int32
	var d9, aJ, bW, bX, ea, T, bY, bZ, b0, eb, ec, b1, b2, b3, b4, aj int32
	var ed, b5, aK, g, ak, I, B, ee, ef, b6, eg, aL, b7, aM, b8, aN int32
	var b9, aO, ca, cb, eh, ei, ej, cc, cd, ce, h, cf, cg, ek, ch, el int32
	var ci, em, en, l, cj, eo, U, ep, eq, aP, er, es, et, y, eu, ev int32
	var ew, ex, ey, aQ, ck, cl, ez, V, cm, cn, eA, co, eB, cp, eC, eD int32
	var W, cq, cr, cs, ct, cu, cv, cw, cx, cy, aR, aS, aT, aU, X, Y int32
	var Z, al, aV, aW, aX, cz, cA, cB, aY, n, z, r, A, o, p, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aZ, a0, C, D, cN, cO int32
	var J, E, am, cP, cQ, aa, ab int32
	var eE int64
	_, _ = cX, c2
	a1 = 0
	cR = m.G0
	c = cR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a1
	cS = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eE
	if l3 == a1 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto b
	}
	if an == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 60809
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 107423
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, ae+106803, c)
	a = m.M
b:
	ba = m.G1
	Fn780(m, ba+60772, 699, ba+2244)
	a = m.M
	aa = 0
	ab = c
e:
	m.G0 = ab + 80
	return aa
f:
	am = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if am == 0 {
		aa = J
		ab = E
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		aa = J
		ab = E
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		aa = J
		ab = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aa = J
	ab = E
	goto e
c:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		J = D
		E = c
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		J = D
		E = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = D
	E = c
	goto f
C:
	if aZ == 0 {
		J = a0
		E = c
		goto f
	}
	C = aZ
	D = a0
	goto c
D:
	cM = m.G1
	Fn780(m, cM+60772, cL, cM+2244)
	a = m.M
	aZ = cK
	a0 = 0
	goto C
a:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if o == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	cK = z
	cL = A
	goto D
F:
	aY = 0
	n = aY
	z = cz
	r = cA
	A = cB
	o = aY
	p = aY
	goto a
G:
	s = 0
	t = bb
g:
	if aq != 0 {
		goto al
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != c5 {
		goto am
	}
	if bc <= t {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c6+t<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bd < 1073741824 {
		at = ar
		bf = bd
		goto H
	}
	au = ar
I:
	b = au
	K = t + 1
an:
	if s == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	dd = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[5])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bp == 0 {
		goto ao
	}
	df = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	i = df
ap:
	aw = 703
	H = 0
	if i == H {
		al = aw
		goto x
	}
	dh = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[6])))
	di = m.G5
	if L != di {
		goto aq
	}
	dj = m.G5
	if i != dj {
		goto i
	}
	N = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if N == 0 {
		goto ar
	}
	du = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[7])))
	if ag == 0 {
		goto as
	}
	dv = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	O = dv
at:
	if O != 0 {
		goto au
	}
	al = 704
x:
	aV = b
	aW = al
	aX = 0
K:
	n = 0
	z = aV
	r = d
	A = aW
	o = aX
	p = H
	goto a
av:
	af = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if af != 0 {
		goto aw
	}
	cK = 0
	cL = 702
	goto D
ax:
	if F == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cY = m.G11
	if a4 == cY {
		goto ay
	}
	cZ = m.G13
	if a4 != cZ {
		goto av
	}
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		a6 = 0
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	a6 = 0
az:
	d = G
	aq = a6
	bb = 0
	goto G
A:
	if l2 != 1 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	G = ad
	goto y
B:
	ap = 0
	cT = m.G1
	cU = Fn927(m, l3, l1+l2<<2, c+64, ap, c+76, l2, an, cT+60809, ap)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cU < ap {
		goto ax
	}
	if l2 != 0 {
		G = F
		goto y
	}
	if F != 0 {
		G = F
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 60809
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 107423
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ac+106803, c+32)
	a = m.M
	goto b
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	goto B
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a9 != 0 {
		d = af
		aq = a9
		bb = -1
		goto G
	}
	cz = 0
	cA = af
	cB = 702
	goto F
d:
	aV = X
	aW = Y
	aX = Z
	goto K
z:
	n = aS
	z = aR
	r = d
	A = aT
	o = aU
	p = 0
	goto a
L:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	C = cw
	D = cx
	goto c
M:
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = l
	goto a
aC:
	eA = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[7])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cp == 0 {
		goto aD
	}
	eC = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	W = eC
aE:
	if W != 0 {
		goto aF
	}
	n = g
	z = h
	r = d
	A = 710
	o = e
	p = H
	goto a
h:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	da = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[8])))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		bl = av
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[8])))
	bl = dc
aG:
	aZ = s
	a0 = bl
	goto C
al:
	bg = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		b = bg
		K = t
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto h
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = Fn804(m, bh, c8)
	a = m.M
	if c9 != 0 {
		goto aH
	}
	cz = s
	cA = d
	cB = 702
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
	au = at
	goto I
am:
	if bc <= t {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		au = as
		goto I
	}
	at = as
	bf = be
	goto H
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ao:
	dg = m.Env.PyObject_GetAttr(m, b, bo)
	a = m.M
	i = dg
	goto ap
aI:
	ds = m.Env.PyUnicode_Equal(m, i, L)
	a = m.M
	N = base.B2i32(ds != 0)
	goto j
i:
	v = m.Env.PyObject_RichCompare(m, i, L, int32(2))
	a = m.M
	if v == 0 {
		X = b
		Y = aw
		Z = i
		goto d
	}
	dn = m.G26
	if v == dn {
		goto O
	}
	do = m.G14
	if v == do {
		goto O
	}
	dp = m.G5
	if v != dp {
		goto aJ
	}
O:
	dq = m.G26
	ay = base.B2i32(v == dq)
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	bs = 0
	if bs <= ay {
		N = ay
		goto j
	}
	aR = b
	aS = bs
	aT = aw
	aU = i
	goto z
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G25
	if ax == dk {
		goto i
	}
	dl = m.G27
	if ax != dl {
		goto aL
	}
	if i != L {
		goto i
	}
	N = 1
	goto j
aL:
	dm = m.G33
	if ax != dm {
		goto i
	}
	if i != L {
		goto aI
	}
	N = 1
	goto j
aJ:
	dr = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ay = dr
	goto aK
ar:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[5])))
	if ag == 0 {
		goto aM
	}
	dy = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, by)
	a = m.M
	j = dy
aN:
	az = 705
	if j == 0 {
		al = az
		goto x
	}
	dA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[9])))
	dB = m.G5
	if P != dB {
		goto aO
	}
	dC = m.G5
	if j != dC {
		goto k
	}
	Q = 1
l:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if Q == 0 {
		s = b
		t = K
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = m.G11
	if bE == dM {
		goto aP
	}
	dN = m.G13
	if bE != dN {
		goto aQ
	}
aP:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		e = b
		ai = bF
		aC = bF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
	bH = 0
	e = b
	ai = bH
	aC = bH
R:
	q = b
	u = aC
m:
	if ai != 0 {
		goto aR
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto aS
	}
	if bK <= u {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dR+u<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bL < 1073741824 {
		aF = aD
		bN = bL
		goto S
	}
	aG = aD
T:
	f = aG
	R = u + 1
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	dV = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[5])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bV == 0 {
		goto aU
	}
	dX = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	k = dX
aV:
	aH = 707
	if k == 0 {
		X = f
		Y = aH
		Z = e
		goto d
	}
	dZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[10])))
	d0 = m.G5
	if S != d0 {
		goto aW
	}
	d1 = m.G5
	if k != d1 {
		goto o
	}
	T = 1
p:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if T == 0 {
		q = f
		u = R
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G11
	if b0 == eb {
		goto aX
	}
	ec = m.G13
	if b0 != ec {
		goto aY
	}
aX:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		aK = b1
		g = f
		ak = b1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
	b3 = 0
	aK = b3
	g = f
	ak = b3
W:
	I = aK
	B = f
aZ:
	if ak != 0 {
		goto a0
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee != ef {
		goto a1
	}
	if b6 <= I {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(eg+I<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b7 < 1073741824 {
		aN = aL
		b9 = b7
		goto X
	}
	aO = aL
Y:
	ce = I + 1
	h = aO
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto Z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	if cg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[5])))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if ci == 0 {
		goto a3
	}
	em = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, h, ch)
	a = m.M
	l = em
a4:
	cj = 709
	if l != 0 {
		goto a5
	}
	n = g
	z = h
	r = d
	A = cj
	o = e
	p = H
	goto a
as:
	dw = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	O = dw
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		C = b
		D = O
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		C = b
		D = O
		goto c
	}
	cw = b
	cx = O
	cy = d
	goto L
aM:
	dz = m.Env.PyObject_GetAttr(m, b, by)
	a = m.M
	j = dz
	goto aN
a6:
	dL = m.Env.PyUnicode_Equal(m, j, P)
	a = m.M
	Q = base.B2i32(dL != 0)
	goto l
k:
	w = m.Env.PyObject_RichCompare(m, j, P, int32(2))
	a = m.M
	if w == 0 {
		X = b
		Y = az
		Z = j
		goto d
	}
	dG = m.G26
	if w == dG {
		goto aa
	}
	dH = m.G14
	if w == dH {
		goto aa
	}
	dI = m.G5
	if w != dI {
		goto a7
	}
aa:
	dJ = m.G26
	aB = base.B2i32(w == dJ)
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto ab
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	bB = 0
	if aB < bB {
		aR = b
		aS = bB
		aT = az
		aU = j
		goto z
	}
	Q = aB
	goto l
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = m.G25
	if aA == dD {
		goto k
	}
	dE = m.G27
	if aA != dE {
		goto a9
	}
	if j != P {
		goto k
	}
	Q = 1
	goto l
a9:
	dF = m.G33
	if aA != dF {
		goto k
	}
	if j != P {
		goto a6
	}
	Q = 1
	goto l
a7:
	dK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = dK
	goto a8
aQ:
	bI = 706
	ah = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if ah == 0 {
		al = bI
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if bJ == 0 {
		X = b
		Y = bI
		Z = ah
		goto d
	}
	e = ah
	ai = bJ
	aC = -1
	goto R
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		s = q
		t = K
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		s = q
		t = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = q
	t = K
	goto g
aR:
	bO = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bO != 0 {
		f = bO
		R = u
		goto aT
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto n
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn804(m, bP, dT)
	a = m.M
	if dU != 0 {
		goto ba
	}
	aV = q
	aW = 706
	aX = e
	goto K
S:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
	aG = aF
	goto T
aS:
	if bK <= u {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+16+u<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		aG = aE
		goto T
	}
	aF = aE
	bN = bM
	goto S
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aU:
	dY = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	k = dY
	goto aV
bb:
	ea = m.Env.PyUnicode_Equal(m, k, S)
	a = m.M
	T = base.B2i32(ea != 0)
	goto p
o:
	x = m.Env.PyObject_RichCompare(m, k, S, int32(2))
	a = m.M
	if x != 0 {
		goto bc
	}
	n = k
	z = f
	r = d
	A = aH
	o = e
	p = H
	goto a
aW:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = m.G25
	if aI == d2 {
		goto o
	}
	d3 = m.G27
	if aI != d3 {
		goto bd
	}
	if k != S {
		goto o
	}
	T = 1
	goto p
bd:
	d4 = m.G33
	if aI != d4 {
		goto o
	}
	if k != S {
		goto bb
	}
	T = 1
	goto p
bc:
	d5 = m.G26
	if x == d5 {
		goto ac
	}
	d6 = m.G14
	if x == d6 {
		goto ac
	}
	d7 = m.G5
	if x != d7 {
		goto be
	}
ac:
	d8 = m.G26
	aJ = base.B2i32(x == d8)
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto ad
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if aJ < 0 {
		aR = f
		aS = k
		aT = aH
		aU = e
		goto z
	}
	T = aJ
	goto p
be:
	d9 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aJ = d9
	goto bf
aY:
	b4 = 708
	aj = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aj == 0 {
		X = f
		Y = b4
		Z = e
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	if b5 != 0 {
		aK = -1
		g = aj
		ak = b5
		goto W
	}
	n = aj
	z = f
	r = d
	A = b4
	o = e
	p = H
	goto a
q:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		q = B
		u = R
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		q = B
		u = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = B
	u = R
	goto m
a0:
	ca = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ca != 0 {
		ce = I
		h = ca
		goto a2
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto q
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Fn804(m, cb, ei)
	a = m.M
	if ej != 0 {
		goto bg
	}
	n = g
	z = B
	r = d
	A = 708
	o = e
	p = H
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9 + 1
	aO = aN
	goto Y
a1:
	if b6 <= I {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16+I<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b8 {
		aO = aM
		goto Y
	}
	aN = aM
	b9 = b8
	goto X
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a3:
	en = m.Env.PyObject_GetAttr(m, h, ch)
	a = m.M
	l = en
	goto a4
a5:
	eo = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[6])))
	ep = m.G5
	if U != ep {
		goto bh
	}
	eq = m.G5
	if l != eq {
		goto r
	}
	V = 1
s:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if V == 0 {
		I = ce
		B = h
		goto aZ
	}
	goto aC
bi:
	ez = m.Env.PyUnicode_Equal(m, l, U)
	a = m.M
	V = base.B2i32(ez != 0)
	goto s
r:
	y = m.Env.PyObject_RichCompare(m, l, U, int32(2))
	a = m.M
	if y == 0 {
		goto M
	}
	eu = m.G26
	if y == eu {
		goto af
	}
	ev = m.G14
	if y == ev {
		goto af
	}
	ew = m.G5
	if y != ew {
		goto bj
	}
af:
	ex = m.G26
	aQ = base.B2i32(y == ex)
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if aQ < 0 {
		goto M
	}
	V = aQ
	goto s
bh:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G25
	if aP == er {
		goto r
	}
	es = m.G27
	if aP != es {
		goto bl
	}
	if l != U {
		goto r
	}
	V = 1
	goto s
bl:
	et = m.G33
	if aP != et {
		goto r
	}
	if l != U {
		goto bi
	}
	V = 1
	goto s
bj:
	ey = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aQ = ey
	goto bk
aD:
	eD = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	W = eD
	goto aE
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ah
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		C = h
		D = W
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv == 0 {
		cw = h
		cx = W
		cy = g
		goto L
	}
	C = h
	D = W
	goto c
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aQ, c4, aa, aR, az, aS, aA, c5, c6, aB, c7, c8, c9, da int32
	var ab, db, dc, dd, aC, de, df, dg, ac, dh, di, dj, g, aT, dk, dl int32
	var dm, dn, do, ad, aU, aV, ae, aW, aX, aY, dp, aZ, Q, dq, a0, dr int32
	var ds, f, dt, du, dv, dw, a1, a2, af, a3, y, a4, a5, dx, aD, dy int32
	var R, a6, a7, dz, dA, dB, a8, a9, n, dC, ba, dD, bb, dE, dF, o int32
	var S, bc, bd, T, aE, e, dG, be, dH, bf, dI, dJ, h, bg, dK, dL int32
	var dM, dN, bh, bi, bj, bk, bl, bm, bn, aF, bo, bp, aG, bq, br, bs int32
	var bt, dO, c, d, dP, aH, bu, dQ, dR, bv, dS, dT, bw, dU, bx, dV int32
	var dW, i, dX, dY, dZ, d0, by, bz, bA, bB, bC, d1, bD, d2, aI, d3 int32
	var U, bE, bF, d4, d5, d6, bG, d7, aJ, d8, V, bH, bI, d9, ea, eb int32
	var bJ, p, ec, ed, aK, aL, bK, bL, bM, bN, z, O, bO, bP, ee, A int32
	var bQ, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, q, ef, eg int32
	var aM, aN, b2, b3, b4, b5, P, B, b6, b7, eh, C, b8, ah, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, ci, cj, ck, cl, cm, ei, cn, ej, co, ek, el int32
	var j, cp, cq, em, en, D, cr, aO, cs, ct, cu, eo, cv, ep, cw, eq int32
	var er, E, cx, cy, aw, cz, cA, cB, cC, W, X, Y, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, F, k, u, v, l, w, cN, cO, cP, cQ int32
	var cR, aP, r, s, t, cS, G, H, I, J, cT, cU, K, L, N, cV int32
	var cW, cX, cY, x, ax, cZ, c0, ay, c1, c2, Z int32
	var es int64
	_, _, _, _ = da, dd, dj, do
	c3 = m.G0
	b = c3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aQ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	es = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = es
	if l3 == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto c
	}
	if aa == 0 {
		goto v
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 72882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 107423
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ab+106803, b+16)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	aY = m.G1
	Fn780(m, aY+72855, 2847, aY+2244)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
X:
	dp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[14])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a0 == 0 {
		goto Y
	}
	dr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	f = dr
Z:
	if f == 0 {
		goto k
	}
	dt = m.G26
	if f == dt {
		goto w
	}
	du = m.G14
	if f == du {
		goto w
	}
	dv = m.G5
	if f != dv {
		goto aa
	}
w:
	dw = m.G26
	a3 = base.B2i32(f == dw)
ab:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 != 0 {
		goto ac
	}
	if 1073741823 < y {
		goto x
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	a5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aD, dy)
	a = m.M
	if R == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		n = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	n = R
y:
	dC = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[17])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bb == 0 {
		goto ae
	}
	dE = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, ba)
	a = m.M
	o = dE
af:
	if o != 0 {
		goto ag
	}
	S = 0
	ap = 2849
	aq = n
	ar = S
	as = S
	at = S
	au = S
	av = S
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		F = ap
		k = ar
		u = as
		v = at
		l = au
		w = av
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj == 0 {
		cG = ap
		cH = aq
		cI = ar
		cJ = as
		cK = at
		cL = au
		cM = av
		goto z
	}
	F = ap
	k = ar
	u = as
	v = at
	l = au
	w = av
d:
	if k == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cR = m.G1
	Fn780(m, cR+72855, F, cR+2244)
	a = m.M
	aP = 0
	if u == aP {
		K = aP
		L = v
		N = w
		goto n
	}
	G = u
	H = aP
	I = v
	J = w
h:
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cT {
		K = H
		L = I
		N = J
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cU
	if cU != 0 {
		K = H
		L = I
		N = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	K = H
	L = I
	N = J
n:
	if N == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if L == 0 {
		x = K
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		x = K
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		x = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = K
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		Z = x
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		Z = x
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c2
	if c2 != 0 {
		Z = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Z = x
	goto g
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto X
	}
	aT = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT + 72882
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aT+96915, b+48)
	a = m.M
	goto c
U:
	aC = 0
	de = m.G1
	df = Fn927(m, l3, aR, b+96, aC, b+88, l2, aa, de+72882, aC)
	a = m.M
	if df < aC {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dg != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 72882
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 107423
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+106803, b+64)
	a = m.M
	goto c
v:
	if l2 != 1 {
		goto W
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 72882
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aB+96915, b)
	a = m.M
	goto c
V:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	aA = 0
	c5 = m.G1
	c6 = Fn927(m, l3, aR, b+96, aA, b+88, l2, aa, c5+72882, aA)
	a = m.M
	if c6 < aA {
		goto c
	}
	goto A
Y:
	ds = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	f = ds
	goto Z
a:
	cS = m.G1
	Fn780(m, cS+72855, s, cS+2244)
	a = m.M
	G = e
	H = 0
	I = r
	J = t
	goto h
z:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	F = cG
	k = cI
	u = cJ
	v = cK
	l = cL
	w = cM
	goto d
q:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD <= 1073741823 {
		goto aj
	}
	F = W
	k = Y
	u = e
	v = d
	l = 0
	w = c
	goto d
e:
	ei = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[18])))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if co == 0 {
		goto ak
	}
	ek = m.T0[co].(func(*base.Module, int32, int32) int32)(m, g, cn)
	a = m.M
	j = ek
al:
	cp = 2856
	if j == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	D = m.Env.PyObject_VectorcallMethod(m, en, b+96, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto r
	}
	aO = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		ct = aO
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
an:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if D == 0 {
		r = d
		s = cp
		t = c
		goto a
	}
	eo = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[18])))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cw == 0 {
		goto ao
	}
	eq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, g, cv)
	a = m.M
	E = eq
ap:
	cx = 2856
	if E != 0 {
		goto aq
	}
	W = cx
	X = D
	Y = 0
	goto q
B:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	if cl != 0 {
		goto e
	}
	cm = ah
	goto B
s:
	if aj == 0 {
		F = ai
		k = ak
		u = al
		v = am
		l = an
		w = ao
		goto d
	}
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = ao
	goto ah
b:
	dG = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bf == 0 {
		goto as
	}
	dI = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	h = dI
at:
	if h != 0 {
		goto au
	}
	bg = 0
	r = bg
	s = 2850
	t = bg
	goto a
C:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aE
	goto b
ac:
	if 1073741823 < y {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	if y == 1073741823 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		aE = f
		goto C
	}
	e = f
	goto b
k:
	a9 = m.G1
	Fn780(m, a9+72855, 2849, a9+2244)
	a = m.M
	x = 0
	goto i
aa:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ab
	}
	af = 0
	ai = 2849
	aj = f
	ak = a1
	al = af
	am = af
	an = af
	ao = af
	goto s
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto av
	}
	dz = m.G20
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, a7, dA)
	a = m.M
	if dB == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a8 = Fn783(m, aD)
	a = m.M
	if a8 != 0 {
		n = a8
		goto y
	}
	goto k
ae:
	dF = m.Env.PyObject_GetAttr(m, n, ba)
	a = m.M
	o = dF
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	if T == 1073741823 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		e = o
		goto b
	}
	aE = o
	goto C
as:
	dJ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	h = dJ
	goto at
au:
	dK = m.G26
	if h == dK {
		goto E
	}
	dL = m.G14
	if h == dL {
		goto E
	}
	dM = m.G5
	if h != dM {
		goto aw
	}
E:
	dN = m.G26
	bk = base.B2i32(h == dN)
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bk == 0 {
		goto ay
	}
	bn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[21])))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bo {
		c = aF
		goto G
	}
	br = bo
	bs = bn + 914612
	bt = aF
az:
	*(*int32)(unsafe.Add(a, uint32(bt))) = br + 1
	dO = *(*int32)(unsafe.Add(a, uint32(bs)))
	c = dO
G:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto aA
	}
	r = 0
	s = 2851
	t = c
	goto a
aw:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh <= bi {
		bk = bi
		goto ax
	}
	bj = 0
	F = 2850
	k = h
	u = e
	v = bj
	l = bh
	w = bj
	goto d
ay:
	bp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		c = aG
		goto G
	}
	br = bq
	bs = bp + 914608
	bt = aG
	goto az
aA:
	dP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[8])))
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bu {
		bv = aH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bu + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[8])))
	bv = dR
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bv
	dT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[23])))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bx == 0 {
		goto aC
	}
	dV = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, Q, bw)
	a = m.M
	i = dV
aD:
	if i != 0 {
		goto aE
	}
	r = d
	s = 2852
	t = c
	goto a
aC:
	dW = m.Env.PyObject_GetAttr(m, Q, bw)
	a = m.M
	i = dW
	goto aD
aE:
	dX = m.G26
	if i == dX {
		goto H
	}
	dY = m.G14
	if i == dY {
		goto H
	}
	dZ = m.G5
	if i != dZ {
		goto aF
	}
H:
	d0 = m.G26
	bA = base.B2i32(i == d0)
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d1 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[15])))
	if bA == 0 {
		goto aH
	}
	d2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[24])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aI, d3)
	a = m.M
	if U == 0 {
		goto aI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		q = U
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bE + 1
	q = U
J:
	ef = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eg = m.G32
	if ef == eg {
		goto aJ
	}
	P = q
	B = 0
	b6 = b + 96 | 4
	b7 = -2147483644
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	eh = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[25])))
	if C == 0 {
		cg = P
		ch = B
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b8 + 1
aM:
	ah = m.Env.PyObject_Vectorcall(m, P, b6, b7, C)
	a = m.M
	if B == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if ah != 0 {
		goto ar
	}
	cf = 0
	cg = cf
	ch = cf
aL:
	ai = 2853
	aj = cg
	ak = ch
	al = e
	am = d
	an = 0
	ao = c
	goto s
aF:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if by <= bz {
		bA = bz
		goto aG
	}
	W = 2852
	X = i
	Y = by
	goto q
aH:
	d7 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[26])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bD, aJ, d8)
	a = m.M
	if V == 0 {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		p = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	p = V
M:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G32
	if ec == ed {
		goto aO
	}
	z = 0
	O = p
	bO = b + 96 | 4
	bP = -2147483644
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ee = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	if A == 0 {
		bY = z
		bZ = O
		goto aQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aR:
	ag = m.Env.PyObject_Vectorcall(m, O, bO, bP, A)
	a = m.M
	if z == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if ag != 0 {
		goto aS
	}
	bX = 0
	bY = bX
	bZ = bX
aQ:
	ai = 2855
	aj = bY
	ak = 0
	al = e
	am = d
	an = bZ
	ao = c
	goto s
aI:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto P
	}
	d4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bF, d5)
	a = m.M
	if d6 != 0 {
		goto aT
	}
	r = d
	s = 2853
	t = c
	goto a
P:
	bG = Fn783(m, aI)
	a = m.M
	if bG != 0 {
		q = bG
		goto J
	}
	r = d
	s = 2853
	t = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aN:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bI, ea)
	a = m.M
	if eb != 0 {
		goto aU
	}
	r = d
	s = 2855
	t = c
	goto a
Q:
	bJ = Fn783(m, aJ)
	a = m.M
	if bJ != 0 {
		p = bJ
		goto M
	}
	r = d
	s = 2855
	t = c
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aO:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	z = aL
	O = aK
	bO = b + 96
	bP = 5
	goto aP
aS:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto e
	}
	cm = ag
	goto B
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	P = aM
	B = aN
	b6 = b + 96
	b7 = 5
	goto aK
ak:
	el = m.Env.PyObject_GetAttr(m, g, cn)
	a = m.M
	j = el
	goto al
ao:
	er = m.Env.PyObject_GetAttr(m, g, cv)
	a = m.M
	E = er
	goto ap
aq:
	cy = 0
	aw = Fn1000(m, D, E, cy)
	a = m.M
	if aw == cy {
		W = cx
		X = D
		Y = E
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		G = e
		H = aw
		I = d
		J = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	H = aw
	I = d
	J = c
	goto h
aj:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	cF = 0
	if cE != 0 {
		F = W
		k = Y
		u = e
		v = d
		l = cF
		w = c
		goto d
	}
	cG = W
	cH = X
	cI = Y
	cJ = e
	cK = d
	cL = cF
	cM = c
	goto z
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cS, b, c, cT, ax, ay, aP, cU, cV, q, ai, cW, cX, cY, aj int32
	var aQ, d, aR, cZ, aS, c0, aT, c1, ak, c2, c3, c4, aU, aV, c5, g int32
	var aW, c6, aX, c7, aY, c8, c9, r, R, da, db, h, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, dc, a9, dd, ba, de, df, e, dg, bb, dh int32
	var di, dj, bc, dk, dl, bd, dm, dn, be, bf, az, s, bg, bh, do, dp int32
	var aA, aB, bi, bj, dq, k, y, bk, bl, aC, t, bm, bn, bo, S, l int32
	var n, bp, dr, ds, aD, bq, br, aE, bs, bt, dt, u, bu, du, dv, T int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, dw, v, w, dx, aF, bF int32
	var dy, f, aG, bG, dz, bH, bI, bJ, bK, i, bL, bM, U, dA, dB, o int32
	var bN, dC, bO, dD, bP, dE, dF, j, bQ, aH, dG, bR, dH, bS, dI, dJ int32
	var z, bT, bU, dK, dL, p, bV, bW, bX, bY, bZ, aI, b0, dM, dN, b1 int32
	var dO, dP, dQ, dR, al, dS, dT, A, b2, b3, b4, aJ, b5, b6, b7, dU int32
	var B, b8, dV, dW, V, b9, ca, cb, cc, dX, dY, cd, ce, dZ, d0, d1 int32
	var cf, cg, ch, ci, cj, ck, cl, C, D, E, F, G, H, I, J, K int32
	var L, x, N, cm, cn, am, an, ao, ap, aq, ar, as, co, cp, W, X int32
	var Y, Z, aa, ab, at, cq, cr, cs, ct, cu, aK, aL, ac, aM, ad, au int32
	var cv, av, cw, cx, cy, cz, cA, cB, cC, d2, aN, cD, cE, cF, aO, cG int32
	var O, P, ae, Q, cH, cI, cJ, cK, aw, cL, cM, cN, cO, cP, cQ, cR int32
	var af, ag int32
	var d3 int64
	_, _, _, _ = cY, c4, dj, dR
	ah = 0
	cS = m.G0
	b = cS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ah {
		af = b
		ag = ah
		goto e
	}
	cT = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	if l3 == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto a
	}
	if ax == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 68173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 107423
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+106803, b+32)
	a = m.M
a:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	cR = m.G1
	Fn1332(m, cR+68143, 69, cR+2799)
	a = m.M
	af = b
	ag = ah
e:
	m.G0 = af + 144
	return ag
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	if g != 0 {
		goto W
	}
	a6 = 0
	a7 = 76
X:
	cs = 0
	ct = a6
	cu = a7
Y:
	aK = 0
	aL = cs
	ac = aK
	aM = aK
	ad = aK
	au = ct
	cv = cu
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
g:
	if ac == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	if ad == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	cC = m.G1
	Fn1332(m, cC+68143, cv, cC+2799)
	a = m.M
	if au != 0 {
		goto aa
	}
	O = aL
	P = b
	ae = 0
	Q = aM
w:
	if O == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if aw == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		af = P
		ag = ae
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		af = P
		ag = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = P
	ag = ae
	goto e
ab:
	c5 = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	g = c5
	goto v
ac:
	if q == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	cZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[29])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aT == aR {
		goto ab
	}
	c1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	g = c1
	goto v
s:
	if l2 != 1 {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	d = aj
	goto m
t:
	cU = m.G1
	cV = Fn1408(m, l3, l1+l2<<2, b+96, c, b+92, l2, ax, cU+68173, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cV < 0 {
		goto ac
	}
	if l2 != 0 {
		d = q
		goto m
	}
	if q != 0 {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 68173
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai + 107423
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ai+106803, b+64)
	a = m.M
	goto a
U:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	goto t
x:
	if 1073741823 < aN {
		goto y
	}
	cG = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	O = cF
	P = b
	ae = cE
	Q = cD
	goto w
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	aL = W
	ac = X
	aM = Y
	ad = Z
	au = ab
	cv = aa
	goto Z
z:
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cp
	if cp != 0 {
		W = am
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = am
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	goto b
af:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	dc = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[30])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if ba == a8 {
		goto ag
	}
	de = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = de
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e != 0 {
		goto ai
	}
	cs = 0
	ct = h
	cu = 77
	goto Y
W:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
aj:
	c6 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aY == 0 {
		goto ak
	}
	c8 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	r = c8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r != 0 {
		goto am
	}
	R = 0
	am = R
	an = g
	ao = R
	ap = R
	aq = R
	ar = 76
	as = R
	goto z
ak:
	c9 = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	r = c9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = m.Env.PyObject_VectorcallMethod(m, db, b+96, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if h != 0 {
		goto af
	}
	a6 = a3
	a7 = 76
	goto X
ag:
	df = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = df
	goto ah
ai:
	dg = m.G5
	if e != dg {
		goto an
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21168
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bb+107063, b)
	a = m.M
ao:
	bk = 0
	bl = 77
ap:
	aC = 0
	W = aC
	X = bk
	Y = aC
	Z = aC
	aa = bl
	ab = h
	goto b
D:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	l = S
	n = S
aq:
	bp = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ds = Fn1416(m, t, dr, b+128, b+132, b+136, bm)
	a = m.M
	switch ds + 1 {
	case 0:
		H = l
		I = S
		J = bp
		K = n
		L = bp
		x = t
		N = 77
		goto f
	case 1:
		goto ar
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	T = m.Env.PyObject_VectorcallMethod(m, dv, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	if T != 0 {
		goto at
	}
	by = 0
	H = aD
	I = by
	J = bx
	K = aE
	L = by
	x = t
	N = 78
f:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = h
		goto b
	}
	am = H
	an = I
	ao = J
	ap = K
	aq = L
	ar = N
	as = h
	goto z
H:
	t = s
	bm = 0
	goto D
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G9
	dl = m.G1
	if bc == dk {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[34])))
	dm = m.G10
	if bc != dm {
		goto av
	}
au:
	dn = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = e
		y = 1
		goto c
	}
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = be + bf
	k = e
	y = bf
c:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	if k != 0 {
		t = k
		bm = y
		goto D
	}
	goto ao
av:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	if bd == az {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bd, b+96, int32(-2147483647), int32(0))
	a = m.M
	if s != 0 {
		goto ax
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bk = bg
	bl = 77
	goto ap
aw:
	dq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	k = dq
	y = az
	goto c
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	do = m.G13
	if bh == do {
		goto H
	}
	dp = m.G11
	if bh == dp {
		goto H
	}
	aA = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aB = 0
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		k = aA
		y = aB
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		k = aA
		y = aB
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = aA
	y = aB
	goto c
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bD = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dw = m.Env.PyDict_Size(m, c)
	a = m.M
	if bD != dw {
		cd = l
		ce = n
		goto J
	}
	v = l
	w = n
az:
	dx = m.Env.PyDict_Next(m, c, b+124, b+96, b+140)
	a = m.M
	if dx == 0 {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		f = aF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = dy
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bG {
		bH = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bH = dz
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	if v == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bK
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	dA = m.Env.PyObject_HasAttrWithError(m, d, f)
	a = m.M
	switch dA + 1 {
	case 0:
		H = f
		I = U
		J = U
		K = i
		L = U
		x = c
		N = 80
		goto f
	case 1:
		goto aD
	default:
	}
	dU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[32])))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	V = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if V != 0 {
		goto aF
	}
	C = f
	D = U
	E = 0
	F = i
	G = 84
d:
	H = C
	I = D
	J = E
	K = F
	L = 0
	x = c
	N = G
	goto f
at:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	l = aD
	n = aE
	goto aq
M:
	C = f
	D = 0
	E = ck
	F = i
	G = cl
	goto d
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if ci <= 1073741823 {
		goto aG
	}
	O = v
	P = b
	ae = h
	Q = w
	goto w
J:
	dZ = m.G1
	d0 = m.G6
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+49297)
	a = m.M
	cf = 0
	C = cd
	D = cf
	E = cf
	F = ce
	G = 79
	goto d
aH:
	cd = f
	ce = i
	goto J
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[35])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[29])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bP == 0 {
		goto aJ
	}
	dE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	j = dE
aK:
	bQ = 83
	aH = 0
	if j == aH {
		C = f
		D = aH
		E = o
		F = i
		G = bQ
		goto d
	}
	dG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[36])))
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bS == 0 {
		goto aL
	}
	dI = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, j, bR)
	a = m.M
	z = dI
aM:
	if z != 0 {
		goto aN
	}
	H = f
	I = aH
	J = o
	K = i
	L = j
	x = c
	N = bQ
	goto f
aJ:
	dF = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	j = dF
	goto aK
aL:
	dJ = m.Env.PyObject_GetAttr(m, j, bR)
	a = m.M
	z = dJ
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	p = m.Env.PyObject_VectorcallMethod(m, dL, b+96, int32(-2147483645), int32(0))
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bZ = 82
	aI = 0
	if p == aI {
		ck = aI
		cl = bZ
		goto M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dM = m.G33
	if b0 == dM {
		goto aO
	}
	dN = m.G5
	if p != dN {
		b1 = m.G1
		dO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
		dP = m.G16
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
		dR = m.Env.PyErr_Format(m, dQ, b1+28825, b+16)
		a = m.M
		C = f
		D = p
		E = aI
		F = i
		G = bZ
		goto d
	}
aO:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	A = Fn1326(m, dT, b+100, -2147483647, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b4 = 81
	if A == 0 {
		ck = al
		cl = b4
		goto M
	}
	aJ = 0
	Fn1364(m, A, aJ, aJ)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	C = f
	D = aJ
	E = b7
	F = i
	G = b4
	goto d
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = m.Env.PyDict_Size(m, c)
	a = m.M
	if dX == dY {
		v = f
		w = i
		goto az
	}
	goto aH
aG:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	aN = cj
	cD = w
	cE = h
	cF = v
	aO = h
	goto x
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	aN = d2
	cD = aM
	cE = 0
	cF = aL
	aO = au
	goto x
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cf, b, ay, G, az, X, aA, Y, aB, Z, aC, aa, cg, ch, ab int32
	var aD, ac, aE, ad, aF, H, ci, cj, ck, ae, cl, cm, aG, aH, af, ag int32
	var cn, ah, ai, p, q, co, cp, cq, cr, aI, aJ, g, h, r, cs, aj int32
	var ct, v, aK, aL, cu, cv, cw, aM, j, cx, cy, ak, al, aN, aO, aP int32
	var aQ, w, s, aR, aS, I, aT, aU, aV, aW, aX, aY, am, cz, cA, cB int32
	var cC, aZ, cD, a0, cE, cF, i, a1, a2, cG, cH, d, a3, an, a4, a5 int32
	var a6, a7, a8, cI, cJ, c, a9, ba, x, cK, bb, cL, cM, ao, bc, cN int32
	var bd, k, cO, cP, cQ, cR, cS, J, be, bf, cT, bg, cU, K, ap, bh int32
	var bi, bj, bk, bl, y, bm, aq, ar, as, cV, cW, bn, bo, cX, at, bp int32
	var cY, bq, l, cZ, c0, c1, c2, c3, L, br, bs, c4, c5, c6, c7, c8 int32
	var bt, c9, da, db, dc, dd, bu, de, df, dg, dh, n, di, dj, dk, dl int32
	var dm, N, bv, bw, au, av, o, bx, by, bz, dn, do, e, bA, bB, bC int32
	var bD, O, bE, bF, dp, dq, bG, bH, dr, ds, t, bI, bJ, bK, bL, bM int32
	var bN, dt, du, bO, dv, dw, z, bP, bQ, bR, bS, bT, dx, dy, aw, bU int32
	var bV, P, bW, A, B, bX, bY, bZ, b0, f, b1, u, Q, b2, b3, R int32
	var b4, b5, S, b6, b7, C, T, dz, dA, dB, U, b8, b9, V, ca, cb int32
	var W, cc, cd, ce, D int32
	var dC, dD int64
	var dE, dF, E, F float64
	_, _ = ck, dB
	ax = 0
	cf = m.G0
	b = cf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == ax {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto t
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 64440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29060
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+106803, b)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	ce = m.G1
	Fn2925(m, ce+64325, 137, ce+873)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 64440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+106803, b+32)
	a = m.M
	goto h
T:
	C = q + 2
	goto f
U:
	C = q + 3
	goto f
V:
	C = l2 + ag
	goto f
k:
	aJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40])))
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41])))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cs, aj, ct)
	a = m.M
	if v == 0 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	j = v
w:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cy = m.G32
	if cx == cy {
		goto X
	}
	w = j
	s = 0
	aR = b + 68
	aS = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	I = Fn2918(m, w, aR, aS)
	a = m.M
	if s == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if I != 0 {
		goto Z
	}
	f = 147
b:
	b1 = m.G1
	Fn2925(m, b1+64325, f, b1+873)
	a = m.M
	u = 0
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		D = u
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		D = u
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		D = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = u
	goto j
z:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		ai = l2
		goto aa
	}
	af = b + 80 + l2<<2
	ag = 0
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn == 0 {
		goto V
	}
	ah = ag + 1
	if aH^ah != 3 {
		af = af + 4
		ag = ah
		goto ab
	}
	ai = l2 + ah
aa:
	if uint32(l2) < 3 {
		goto k
	}
	p = b + 80 + ai<<2
	q = ai
ac:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if co == 0 {
		C = q
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cp != 0 {
		goto ad
	}
	C = q + 1
	goto f
Q:
	ae = 0
	cl = m.G1
	cm = Fn3010(m, l3, az, b+64, ae, b+80, l2, G, cl+64440, ae)
	a = m.M
	if cm < ae {
		goto h
	}
	goto z
t:
	if l2 != 3 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	goto k
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 0
	cg = m.G1
	ch = Fn3010(m, l3, az, b+64, aa, b+80, l2, G, cg+64440, aa)
	a = m.M
	if ch < aa {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto z
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cq == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cr == 0 {
		goto U
	}
	aI = q + 4
	if aI != 3 {
		p = p + 16
		q = aI
		goto ac
	}
	goto k
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cu = m.G20
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aL, cv)
	a = m.M
	if cw != 0 {
		goto ak
	}
	f = 147
	goto b
A:
	aM = Fn2928(m, aj)
	a = m.M
	if aM != 0 {
		j = aM
		goto w
	}
	f = 147
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	w = ak
	s = al
	aR = b + 64
	aS = 2
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	am = 148
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[42])))
	cB = m.Env.PyObject_HasAttrWithError(m, g, cA)
	a = m.M
	switch cB + 1 {
	case 0:
		f = am
		goto b
	case 1:
		goto D
	default:
	}
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto an
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	i = cE
ao:
	if i == 0 {
		f = am
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
ap:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto q
	}
	an = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		a5 = an
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4
aq:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		f = am
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483647), a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G25
	if x != cK {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G25
	if bb != cL {
		goto at
	}
	dE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(dE, dF) != 0 {
		goto c
	}
	e = 1
a:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e == 0 {
		goto D
	}
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto au
	}
	f = 149
	goto b
H:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = bZ
	goto b
r:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		f = A
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		f = A
		goto b
	}
	bZ = A
	b0 = B
	goto H
D:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&16 == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
av:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if t != 0 {
		goto aw
	}
	f = 150
	goto b
an:
	cF = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	i = cF
	goto ao
c:
	e = 0
	goto a
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(dn-do == 0)
	goto a
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bz = 148
	if c == 0 {
		f = bz
		goto b
	}
	A = bz
	B = c
	goto r
d:
	if 0 <= o {
		e = o
		goto a
	}
	goto g
s:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = au
	goto d
e:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	di = m.G26
	if n == di {
		goto L
	}
	dj = m.G14
	if n == dj {
		goto L
	}
	dk = m.G5
	if n != dk {
		goto ay
	}
L:
	dl = m.G26
	N = base.B2i32(n == dl)
az:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		o = N
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		o = N
		goto d
	}
	au = N
	av = n
	goto s
as:
	cT = m.G27
	if x != cT {
		goto aA
	}
	if d == c {
		e = 1
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G27
	if bg != cU {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != ap {
		goto aC
	}
	y = int32(uint32(K) >> 3)
aD:
	if y == 0 {
		e = 1
		goto a
	}
	if y == 1 {
		goto ax
	}
	bm = y<<2 + 8
	aq = d + bm
	ar = y
	as = c + bm
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	bn = cV - cW
	if uint32(ar) < 2 {
		goto aF
	}
	bo = -4
	if bn == 0 {
		aq = aq + bo
		ar = ar + -1
		as = as + bo
		goto aE
	}
aF:
	e = base.B2i32(bn == 0)
	goto a
at:
	cM = m.G27
	if bb != cM {
		goto e
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aG
	}
	bc = 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(E, base.F64_convert_i32_s(cN*(bc-ao&3))) != 0 {
		goto c
	}
	e = bc
	goto a
aG:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(E)<<1) {
		goto c
	}
	bd = ao & 3
	if base.F64_ge(E, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bd) {
		goto c
	}
	if base.F64_lt(E, float64(1.073741824e+09)) != 0 {
		goto c
	}
aI:
	k = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if k == 0 {
		goto g
	}
	cO = m.G26
	if k == cO {
		goto M
	}
	cP = m.G14
	if k == cP {
		goto M
	}
	cQ = m.G5
	if k != cQ {
		goto aJ
	}
M:
	cR = m.G26
	J = base.B2i32(k == cR)
aK:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		o = J
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf == 0 {
		au = J
		av = k
		goto s
	}
	o = J
	goto d
aH:
	if bd == 0 {
		goto c
	}
	if base.F64_gt(E, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	cS = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	J = cS
	goto aK
aA:
	c4 = m.G33
	if x != c4 {
		goto aL
	}
	if d != c {
		goto aM
	}
	e = 1
	goto a
aB:
	cX = m.G25
	if bg != cX {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(at) {
		goto aN
	}
	bp = 1
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(F, base.F64_convert_i32_s(cY*(bp-at&3))) != 0 {
		e = bp
		goto a
	}
	goto c
aC:
	bh = 3
	bi = K & bh
	if bi != ap&bh {
		e = 0
		goto a
	}
	bj = 0
	bk = 3
	bl = int32(uint32(K) >> (uint(bk) % 32))
	if base.B2i32(bl-int32(uint32(ap)>>(uint(bk)%32)) != bj)&base.B2i32(bi != 1) != 0 {
		e = bj
		goto a
	}
	y = bl
	goto aD
aN:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto c
	}
	bq = at & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(bq) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto c
	}
aP:
	l = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if l == 0 {
		goto g
	}
	cZ = m.G26
	if l == cZ {
		goto N
	}
	c0 = m.G14
	if l == c0 {
		goto N
	}
	c1 = m.G5
	if l != c1 {
		goto aQ
	}
N:
	c2 = m.G26
	L = base.B2i32(l == c2)
aR:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		o = L
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs == 0 {
		au = L
		av = l
		goto s
	}
	o = L
	goto d
aO:
	if bq == 0 {
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	c3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	L = c3
	goto aR
aL:
	c8 = m.G42
	if x != c8 {
		goto aS
	}
	if d != c {
		goto aT
	}
	e = 1
	goto a
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = m.G33
	if c5 != c6 {
		goto e
	}
	c7 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(c7 != 0)
	goto a
aS:
	dd = m.G38
	if x != dd {
		goto e
	}
	if d != c {
		goto aU
	}
	e = 1
	goto a
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G42
	if bt == c9 {
		da = Fn3028(m, d, c)
		a = m.M
		e = da
		goto a
	}
	db = m.G38
	if bt != db {
		goto e
	}
	dc = Fn3029(m, d, c)
	a = m.M
	e = dc
	goto a
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G38
	if bu == de {
		df = Fn3030(m, d, c)
		a = m.M
		e = df
		goto a
	}
	dg = m.G42
	if bu != dg {
		goto e
	}
	dh = Fn3031(m, d, c)
	a = m.M
	e = dh
	goto a
ay:
	dm = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	N = dm
	goto az
au:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = h
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = g
	u = O
	goto y
I:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aw = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if aw != 0 {
		goto aY
	}
	f = 155
	goto b
aw:
	bK = m.Env.PyObject_Size(m, t)
	a = m.M
	if bK == -1 {
		A = 150
		B = t
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	if bK < 2 {
		goto I
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	bO = 153
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = Fn2918(m, dw, b+68, -2147483647)
	a = m.M
	if z == bN {
		f = bO
		goto b
	}
	bP = 0
	Fn2958(m, z, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		f = bO
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	bS = 153
	if bR == 0 {
		bZ = bS
		b0 = z
		goto H
	}
	f = bS
	goto b
aY:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P == 0 {
		A = 155
		B = aw
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	u = P
	goto y
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, du, b, dv, aD, aE, bi, dw, dx, r, al, dy, dz, dA, am, bj int32
	var e, bk, bl, dB, aF, dC, R, bm, an, dD, dE, dF, bn, bo, bp, dG int32
	var dH, dI, bq, j, dJ, dK, aG, aH, br, bs, bt, bu, bv, S, E, bw int32
	var bx, F, by, bz, bA, bB, bC, dL, aI, dM, T, bD, bE, dN, dO, dP int32
	var bF, G, bG, bH, bI, bJ, bK, dQ, aJ, dR, U, bL, bM, dS, dT, dU int32
	var bN, k, dV, dW, aK, aL, bO, bP, bQ, bR, H, V, bS, bT, bU, I int32
	var bV, bW, bX, bY, g, aM, bZ, b0, dX, dY, f, c, b1, b2, aN, b3 int32
	var b4, dZ, d0, d1, ao, b5, b6, b7, b8, b9, d2, d3, d4, ca, cb, cc int32
	var cd, ce, aO, J, ap, aP, d5, d6, d, cf, cg, ch, ci, d7, aQ, d8 int32
	var W, cj, ck, d9, ea, eb, cl, l, ec, cm, ed, cn, ee, ef, h, co int32
	var cp, cq, eg, aR, eh, X, cr, cs, ei, ej, ek, ct, n, el, cu, em int32
	var cv, en, eo, i, cw, cx, cy, ep, aS, eq, Y, cz, cA, er, es, et int32
	var cB, o, eu, cC, ev, cD, ew, ex, p, cE, cF, ey, ez, eA, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT, cU, aT, cV int32
	var cW, cX, cY, aU, cZ, c0, c1, L, aV, aW, aq, c2, eB, c3, eC, eD int32
	var c4, c5, c6, c7, c8, c9, aX, ar, aY, aZ, a0, a1, a2, da, db, as int32
	var at, au, av, aw, ax, dc, dd, N, O, P, s, Q, Z, aa, ab, ac int32
	var ad, ae, de, df, t, u, v, w, x, dg, dh, di, y, z, A, B int32
	var dj, a3, a4, a5, a6, a7, a8, a9, ba, bb, dk, bc, dl, bd, be, bf int32
	var bg, dm, af, ag, ah, ai, ay, az, aA, aB, dn, do, C, D, q, dp int32
	var dq, aC, dr, ds, dt, aj, ak int32
	var eE int64
	_, _, _ = dA, dF, d4
	bh = 0
	du = m.G0
	b = du - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	dv = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	if l3 == bh {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 47337
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 107423
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, an+106803, b+16)
	a = m.M
b:
	dt = m.G1
	Fn4659(m, dt+47310, 154, dt+1823)
	a = m.M
	aj = 0
	ak = b
e:
	m.G0 = ak + 80
	return aj
f:
	if C == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if aC == 0 {
		aj = D
		ak = q
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dr {
		aj = D
		ak = q
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ds
	if ds != 0 {
		aj = D
		ak = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aj = D
	ak = q
	goto e
u:
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		C = ay
		D = az
		q = aA
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = do
	if do != 0 {
		C = ay
		D = az
		q = aA
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	C = ay
	D = az
	q = aA
	goto f
g:
	if ai == 0 {
		C = af
		D = ag
		q = ah
		goto f
	}
	ay = af
	az = ag
	aA = ah
	aB = ai
	goto u
v:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	af = bc
	ag = bd
	ah = be
	ai = bf
	goto g
w:
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dk {
		af = a7
		ag = a8
		ah = a9
		ai = ba
		goto g
	}
	bc = a7
	dl = dk
	bd = a8
	be = a9
	bf = ba
	bg = bb
	goto v
x:
	if a6 == 0 {
		af = a3
		ag = a4
		ah = b
		ai = a5
		goto g
	}
	a7 = a3
	a8 = a4
	a9 = b
	ba = a5
	bb = a6
	goto w
a:
	dj = m.G1
	Fn4659(m, dj+47310, B, dj+1823)
	a = m.M
	a3 = y
	a4 = 0
	a5 = z
	a6 = A
	goto x
l:
	di = 0
	y = e
	z = di
	A = di
	B = 157
	goto a
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G32
	if dJ == dK {
		goto am
	}
	bv = b + 76
	S = j
	E = 0
	bw = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bx = 0
	F = Fn4655(m, S, bv, bw, bx)
	a = m.M
	if E == bx {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if F == 0 {
		goto l
	}
	bC = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48])))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aI, dM)
	a = m.M
	if T == 0 {
		goto ao
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		G = T
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bD + 1
	G = T
z:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if F == G {
		goto ap
	}
	L = e
	aV = 0
	aW = 0
aq:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto ar
	}
	y = L
	z = aV
	A = aW
	B = 162
	goto a
as:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto at
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bp, dH)
	a = m.M
	if dI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bq = Fn4666(m, aF)
	a = m.M
	if bq == 0 {
		goto l
	}
	j = bq
	goto m
au:
	if r == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
av:
	bl = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[50])))
	dC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aF, dC)
	a = m.M
	if R == 0 {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		j = R
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
	j = R
	goto m
s:
	if l2 != 1 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	e = am
	goto o
t:
	dw = m.G1
	dx = Fn4926(m, l3, l1+l2<<2, b+72, b+68, l2, aD, dw+47337)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx < 0 {
		goto au
	}
	if l2 != 0 {
		e = r
		goto o
	}
	if r != 0 {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 47337
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 107423
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, al+106803, b+48)
	a = m.M
	goto b
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto t
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
az:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bv = b + 72
	S = aG
	E = aH
	bw = 2
	goto an
h:
	if u == 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	z = v
	A = w
	B = x
	goto a
p:
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = Z
	u = aa
	v = ab
	w = ac
	x = ae
	goto h
c:
	if s == 0 {
		goto aA
	}
	Z = N
	aa = O
	ab = P
	ac = s
	ad = s
	ae = Q
	goto p
D:
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	N = as
	O = at
	P = au
	s = av
	Q = ax
	goto c
E:
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	if a1 == 0 {
		N = aX
		O = aY
		P = aZ
		s = a0
		Q = a2
		goto c
	}
	as = aX
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto D
G:
	c9 = 0
	aX = e
	ar = c5
	aY = c6
	aZ = c9
	a0 = c9
	a1 = c7
	a2 = c8
	goto E
H:
	c4 = 0
	c5 = F
	c6 = c4
	c7 = c4
	c8 = 157
	goto G
ao:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aB
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bF = Fn4666(m, aI)
	a = m.M
	if bF == 0 {
		goto H
	}
	G = bF
	goto z
ap:
	bK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if U == 0 {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		k = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + 1
	k = U
I:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G32
	if dV == dW {
		goto aD
	}
	H = 0
	V = k
	bS = b + 76
	bT = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bU = 0
	I = Fn4655(m, V, bS, bT, bU)
	a = m.M
	if H == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	if I == 0 {
		goto i
	}
	g = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if g != 0 {
		goto aF
	}
	aM = 0
	Z = e
	aa = aM
	ab = aM
	ac = aM
	ad = I
	ae = 158
	goto p
K:
	y = e
	z = c1
	A = 0
	B = 158
	goto a
i:
	c1 = 0
	goto K
aC:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aG
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bM, dT)
	a = m.M
	if dU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bN = Fn4666(m, aJ)
	a = m.M
	if bN == 0 {
		goto i
	}
	k = bN
	goto I
aD:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	H = aL
	V = aK
	bS = b + 72
	bT = 2
	goto aE
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	f = m.T0[dY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if f == 0 {
		goto aJ
	}
	c = m.Env.PySequence_List(m, g)
	a = m.M
	if c == 0 {
		c5 = g
		c6 = 0
		c7 = f
		c8 = 158
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= aO {
		goto aL
	}
	aU = 0
P:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	L = f
	aV = aU
	aW = c
	goto aq
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if b3 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto d
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn4694(m, b4, d0)
	a = m.M
	if d1 == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = b5
	if ao == b5 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
d:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9 + 29060
	d2 = m.G34
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, b9+55889, b)
	a = m.M
	c1 = b8
	goto K
aL:
	J = 0
	ap = aO
	aP = aO<<2 + -4
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap <= d5 {
		goto aN
	}
	aU = J
	goto P
S:
	Z = f
	aa = cX
	ab = d
	ac = c
	ad = c
	ae = cY
	goto p
T:
	cX = 0
	cY = 160
	goto S
U:
	as = f
	at = cW
	au = d
	av = c
	aw = h
	ax = 160
	goto D
V:
	cW = 0
	goto U
W:
	aX = f
	ar = i
	aY = cV
	aZ = d
	a0 = c
	a1 = h
	a2 = 160
	goto E
X:
	cV = 0
	goto W
j:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto aO
	}
	N = f
	O = 0
	P = d
	s = c
	Q = 161
	goto c
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aN:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(d6+aP)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aQ:
	if J == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	ci = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[52])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aQ, d8)
	a = m.M
	if W == 0 {
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		l = W
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cj + 1
	l = W
aa:
	ec = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if cn == 0 {
		goto aS
	}
	ee = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l, cm)
	a = m.M
	h = ee
aT:
	if h != 0 {
		goto aU
	}
	cX = l
	cY = 160
	goto S
aR:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aV
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, ck, ea)
	a = m.M
	if eb == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cl = Fn4666(m, aQ)
	a = m.M
	if cl == 0 {
		goto T
	}
	l = cl
	goto aa
aS:
	ef = m.Env.PyObject_GetAttr(m, l, cm)
	a = m.M
	h = ef
	goto aT
aU:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cq = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48])))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[52])))
	eh = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aR, eh)
	a = m.M
	if X == 0 {
		goto aW
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		n = X
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
	n = X
ac:
	el = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[54])))
	em = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cv == 0 {
		goto aX
	}
	en = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, n, cu)
	a = m.M
	i = en
aY:
	if i == 0 {
		cW = n
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cy = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[52])))
	eq = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aS, eq)
	a = m.M
	if Y == 0 {
		goto aZ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		o = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz + 1
	o = Y
ae:
	eu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[55])))
	ev = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cD == 0 {
		goto a0
	}
	ew = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, o, cC)
	a = m.M
	p = ew
a1:
	if p == 0 {
		cV = o
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	ey = m.Env.PyObject_IsInstance(m, d, h)
	a = m.M
	if ey != 0 {
		goto ag
	}
	ez = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if ez != 0 {
		goto ag
	}
	eA = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	if eA != 0 {
		goto j
	}
	if ap < 2 {
		aU = d
		goto P
	}
	J = d
	ap = ap + -1
	aP = aP + -4
	goto aM
aW:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto a2
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cs, ej)
	a = m.M
	if ek == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ct = Fn4666(m, aR)
	a = m.M
	if ct == 0 {
		goto V
	}
	n = ct
	goto ac
aX:
	eo = m.Env.PyObject_GetAttr(m, n, cu)
	a = m.M
	i = eo
	goto aY
aZ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a3
	}
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, cA, es)
	a = m.M
	if et == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cB = Fn4666(m, aS)
	a = m.M
	if cB == 0 {
		goto X
	}
	o = cB
	goto ae
a0:
	ex = m.Env.PyObject_GetAttr(m, o, cC)
	a = m.M
	p = ex
	goto a1
ag:
	goto aP
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = d
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cU <= 1073741823) {
		ay = f
		az = K
		aA = b
		aB = d
		goto u
	}
	aT = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		bc = f
		dl = aT
		bd = K
		be = b
		bf = d
		bg = c
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a7 = f
	a8 = K
	a9 = b
	ba = d
	bb = c
	goto w
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = L
	eB = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < c3 {
		goto a7
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = c3 + 1
a7:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = eD
	a3 = L
	a4 = aq
	a5 = aV
	a6 = aW
	goto x
aA:
	t = N
	u = O
	v = P
	w = 0
	x = Q
	goto h
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cH, b, aM, Z, aN, cI, cJ, e, i, H, aa, aO, cK, cL, cM int32
	var cN, cO, aP, aQ, ab, cP, cQ, cR, cS, aR, aS, cT, ac, cU, B, aT int32
	var aU, cV, cW, cX, aV, j, cY, aW, cZ, aX, c0, c1, g, aY, ad, aZ int32
	var a0, a1, c2, ae, c3, C, a2, a3, c4, c5, c6, a4, s, c7, c8, af int32
	var ag, a5, a6, a7, a8, x, t, a9, ba, ah, c9, da, u, bb, db, bc int32
	var bd, be, bf, bg, bh, bi, bj, I, ai, bk, bl, bm, bn, bo, aj, dc int32
	var bp, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, J, bq, K, do int32
	var dp, dq, ak, dr, br, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var L, v, n, al, bs, bt, bu, bv, bw, dD, am, dE, D, bx, by, dF int32
	var dG, dH, an, N, dI, bz, dJ, bA, dK, dL, k, bB, O, ao, bC, bD int32
	var bE, dM, dN, ap, aq, bF, bG, bH, bI, bJ, y, E, bK, bL, dO, dP int32
	var c, bM, bN, bO, bP, ar, as, bQ, bR, at, dQ, bS, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, P, bT, f, d2, bU, d3, bV, d4, d5 int32
	var w, au, d, bW, bX, av, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, Q, aw, ax, ay, ei, R, az, b0, h, ej, ek, b1 int32
	var el, em, b2, b3, b4, b5, b6, z, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, aA, aB, aC, cj, aD, aE, aF, aG, aH, o, p, A int32
	var q, F, r, S, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, aI int32
	var en, aJ, T, aK, cv, l, U, cw, cx, V, cy, cz, W, cA, cB, X int32
	var cC, cD, Y, cE, cF, cG, G int32
	var eo, ep int64
	_, _, _ = cO, cS, dq
	aL = 0
	cH = m.G0
	b = cH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aM = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	if l3 == aL {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aN = 0
	cI = m.G1
	cJ = Fn8089(m, l3, l1+l2<<2, b+80, b+64, aN, Z, cI+56847)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ < aN {
		goto ae
	}
	if e != 0 {
		goto af
	}
	aa = b + 80
u:
	aO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 56847
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, aO+96915, b+48)
	a = m.M
ae:
	if e == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	cG = m.G1
	Fn8042(m, cG+56833, 80, cG+1882)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		G = l
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		G = l
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		G = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = l
	goto d
v:
	if 1073741823 < aJ {
		l = T
		goto b
	}
	cv = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cv
	if cv != 0 {
		l = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = T
	goto b
w:
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = en
	T = 0
	aK = aI
	goto v
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	cu = m.G1
	Fn8042(m, cu+56833, F, cu+1882)
	a = m.M
	if A != 0 {
		aI = A
		goto w
	}
	l = 0
	goto b
o:
	o = aD
	p = aE
	A = 0
	q = aF
	F = aG
	r = aH
	goto c
p:
	cj = 0
	aD = aA
	aE = cj
	aF = cj
	aG = aB
	aH = aC
	goto o
x:
	aA = 0
	aB = ch
	aC = ci
	goto p
y:
	ch = 83
	ci = 0
	goto x
z:
	aA = g
	aB = 86
	aC = 0
	goto p
A:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G33
	if ak != dr {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		v = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	v = i
B:
	n = Fn8107(m, b+108, v)
	a = m.M
	if n != 0 {
		goto ah
	}
	aA = v
	aB = 89
	aC = 0
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 56847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29060
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, K+106803, b+16)
	a = m.M
	goto a
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ac, cU)
	a = m.M
	if B == aR {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
	j = B
C:
	cY = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aX == 0 {
		goto ak
	}
	c0 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	g = c0
al:
	aY = 83
	if g != 0 {
		goto am
	}
	ad = 0
	aD = ad
	aE = j
	aF = ad
	aG = aY
	aH = ad
	goto o
s:
	if l2 != 0 {
		goto t
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 56847
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ab+96915, b)
	a = m.M
	goto a
af:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		aa = b + 80 | 4
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto ai
	}
	aa = b + 80 | 8
	goto u
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto an
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aU, cW)
	a = m.M
	if cX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aV = Fn8044(m, ac)
	a = m.M
	if aV == 0 {
		goto y
	}
	j = aV
	goto C
ak:
	c1 = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	g = c1
	goto al
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[62])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ae, c3)
	a = m.M
	if C == 0 {
		goto ao
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		s = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	s = C
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G32
	if c7 == c8 {
		goto ap
	}
	x = g
	t = 0
	a9 = b + 80 | 4
	ba = -2147483648
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ah = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[65])))
	if u == 0 {
		bk = x
		bl = s
		bm = t
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bb + 1
as:
	db = m.Env.PyObject_Vectorcall(m, x, a9, ba, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if t == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I != 0 {
		goto at
	}
	ai = 0
	bk = ai
	bl = ai
	bm = ai
ar:
	aD = bk
	aE = bl
	aF = bm
	aG = aY
	aH = 0
	goto o
ao:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto au
	}
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a3, c5)
	a = m.M
	if c6 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn8044(m, ae)
	a = m.M
	if a4 == 0 {
		goto z
	}
	s = a4
	goto E
ap:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	x = af
	t = ag
	a9 = b + 80
	ba = 1
	goto aq
at:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G33
	if aj != dc {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	goto A
ax:
	dd = m.G27
	if aj != dd {
		goto az
	}
	de = m.G27
	df = *(*int32)(unsafe.Add(a, uint32(de)+44))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = dg
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if J != 0 {
		goto A
	}
	bq = m.G1
	Fn8042(m, bq+56833, 89, bq+1882)
	a = m.M
	l = 0
	goto b
az:
	dh = m.G25
	if aj == dh {
		di = m.G25
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = dk
		goto K
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[66])))
	dn = m.Env.PyObject_Format(m, e, dm)
	a = m.M
	J = dn
	goto K
ag:
	ds = m.G27
	if ak != ds {
		goto aA
	}
	dt = m.G27
	du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	L = dv
L:
	if L != 0 {
		v = L
		goto B
	}
	ch = 89
	ci = 0
	goto x
aA:
	dw = m.G25
	if ak == dw {
		dx = m.G25
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		L = dz
		goto L
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[66])))
	dC = m.Env.PyObject_Format(m, i, dB)
	a = m.M
	L = dC
	goto L
ah:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[59])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dD, am, dE)
	a = m.M
	if D == 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	N = D
aD:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[68])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aE
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, N, bz)
	a = m.M
	k = dK
aF:
	bB = 90
	if k != 0 {
		goto aG
	}
	O = 0
	o = O
	p = O
	A = n
	q = O
	F = bB
	r = O
	goto c
O:
	cg = m.G1
	Fn8042(m, cg+56833, 90, cg+1882)
	a = m.M
	aI = n
	goto w
aB:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto O
P:
	an = Fn8044(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if an == 0 {
		goto O
	}
	N = an
	goto aD
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aE:
	dL = m.Env.PyObject_GetAttr(m, N, bz)
	a = m.M
	k = dL
	goto aF
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	dM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = m.G32
	if dM == dN {
		goto aI
	}
	bJ = b + 80 | 4
	y = bE
	E = k
	bK = -2147483645
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	c = Fn8069(m, E, bJ, bK)
	a = m.M
	if y == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ar = 0
	if c != 0 {
		goto aK
	}
	as = 0
	o = as
	p = as
	A = n
	q = ar
	F = bB
	r = as
	goto c
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bJ = b + 80
	y = aq
	E = ap
	bK = 4
	goto aJ
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G33
	if at != dQ {
		goto aN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		f = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
	f = c
U:
	d2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[71])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bV == 0 {
		goto aO
	}
	d4 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, H, bU)
	a = m.M
	w = d4
aP:
	au = 91
	if w != 0 {
		goto aQ
	}
	aw = 0
	ax = au
	ay = f
V:
	o = aw
	p = 0
	A = c
	q = ar
	F = ax
	r = ay
	goto c
W:
	o = 0
	p = cf
	A = c
	q = ar
	F = au
	r = f
	goto c
e:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	em = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = 25
	b4 = 31
	b5 = 2
	b6 = 7
	z = Fn8101(m, b+80, el+em+1, b2<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b2)>>(uint(b5)%32))&b6|(b1<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b1)>>(uint(b5)%32))&b6))
	a = m.M
	if z == 0 {
		cf = h
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if cd <= 1073741823 {
		goto aR
	}
	l = z
	goto b
aa:
	if 1073741823 < az {
		h = R
		goto e
	}
	b0 = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		h = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = R
	goto e
aS:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	R = Q
	az = ei
	goto aa
aN:
	dR = m.G27
	if at != dR {
		goto aT
	}
	dS = m.G27
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = dU
ab:
	if P != 0 {
		f = P
		goto U
	}
	bT = 0
	aw = bT
	ax = 91
	ay = bT
	goto V
aT:
	dV = m.G25
	if at == dV {
		dW = m.G25
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dY
		goto ab
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[66])))
	d1 = m.Env.PyObject_Format(m, c, d0)
	a = m.M
	P = d1
	goto ab
aO:
	d5 = m.Env.PyObject_GetAttr(m, H, bU)
	a = m.M
	w = d5
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = Fn8069(m, w, b+80|4, -2147483648)
	a = m.M
	if d == 0 {
		cf = w
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = m.G33
	if av != d6 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto aV
	}
	h = d
	goto e
aU:
	d7 = m.G27
	if av != d7 {
		goto aW
	}
	d8 = m.G27
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	ea = m.T0[d9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = ea
ad:
	if Q != 0 {
		goto aS
	}
	aw = d
	ax = au
	ay = f
	goto V
aV:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	R = d
	az = bZ
	goto aa
aW:
	eb = m.G25
	if av == eb {
		ec = m.G25
		ed = *(*int32)(unsafe.Add(a, uint32(ec)+44))
		ee = m.T0[ed].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = ee
		goto ad
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[66])))
	eh = m.Env.PyObject_Format(m, d, eg)
	a = m.M
	Q = eh
	goto ad
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	aJ = ce
	T = z
	aK = z
	goto v
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, ai, cX, aj, ak, aL, al, aM, am, aN, an, aO, cY, cZ, aP int32
	var c0, aQ, c1, aR, K, aS, c2, L, aT, N, c3, ao, c4, ap, O, aU int32
	var aV, P, aW, aq, ar, as, aX, at, aY, c5, aZ, c6, a0, au, c7, Q int32
	var a1, x, c8, a2, a3, c9, da, db, n, q, dc, dd, de, a4, df, av int32
	var dg, y, a5, a6, dh, di, dj, a7, g, dk, a8, dl, a9, dm, dn, h int32
	var ba, bb, do, dp, aw, ax, bc, bd, be, bf, z, bg, r, bh, bi, f int32
	var bj, bk, bl, bm, bn, bo, dq, dr, bp, bq, ay, br, bs, bt, bu, ds int32
	var az, bv, dt, du, c, bw, dv, aA, dw, A, bx, by, dx, dy, dz, bz int32
	var i, dA, bA, dB, bB, dC, dD, d, bC, bD, bE, bF, dE, aB, dF, B int32
	var bG, bH, dG, dH, dI, bI, j, dJ, bJ, dK, bK, dL, dM, e, bL, bM int32
	var bN, bO, C, dN, dO, aC, aD, bP, bQ, bR, bS, s, D, bT, bU, bV int32
	var aE, bW, bX, bY, bZ, b0, b1, R, k, b2, b3, dP, dQ, E, b4, b5 int32
	var dR, dS, aF, aG, b6, b7, b8, b9, ca, t, cb, F, cc, S, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, G, H, aH, aI int32
	var aJ, cr, cs, T, U, V, ct, cu, o, I, cv, cw, cx, W, X, Y int32
	var cy, cz, u, p, cA, aK, v, w, cB, cC, l, Z, cD, cE, aa, cF int32
	var cG, ab, cH, cI, ac, cJ, cK, cL, ad, dT, dU, dV, ae, cM, cN, af int32
	var cO, cP, ag, cQ, cR, ah, cS, cT, cU, J int32
	var cV, dW, dX int64
	_, _, _ = c8, db, dV
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	dW = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dX
	if l3 == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto h
	}
	if aj == 0 {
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
		goto A
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 12123
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29060
	c8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	a2 = x + 7696
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 2 {
		goto ac
	}
	a3 = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, x+106803, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cU = m.G1
	Fn8163(m, cU+12107, 43, cU+1010)
	a = m.M
	J = 0
e:
	m.G0 = b + 112
	return J
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 12123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 29060
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ad+106803, b+32)
	a = m.M
	goto h
a:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == dc {
		goto ae
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	av = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[81])))
	dg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, df, av, dg)
	a = m.M
	if y == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		g = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	g = y
C:
	dk = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[82])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a9 == 0 {
		goto ag
	}
	dm = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	h = dm
ah:
	if h != 0 {
		goto ai
	}
	W = g
	X = 44
	Y = 0
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		u = X
		p = Y
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		u = X
		p = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	u = X
	p = Y
b:
	cA = m.G1
	Fn8163(m, cA+12107, u, cA+1010)
	a = m.M
	aK = 0
	if p == aK {
		l = aK
		goto f
	}
	v = aK
	w = p
l:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		l = v
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		l = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Z == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		J = l
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		J = l
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		J = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = l
	goto e
w:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = ap
		ar = ap
		goto D
	case 1:
		aV = ap
		goto E
	case 2:
		goto ak
	default:
		goto Z
	}
x:
	cY = m.G1
	cZ = Fn8352(m, l3, l1+l2<<2, b+64, b+96, l2, aj, cY+12123)
	a = m.M
	if cZ < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		K = aP
		goto al
	}
	c0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aQ {
		goto am
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	K = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		N = aS
		goto an
	}
	c2 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[75])))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
an:
	if 1 < uint32(l2) {
		n = N
		q = K
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c3 == 0 {
		cL = l2
		goto B
	}
	ao = l2 + 1
	if ao == 2 {
		n = N
		q = K
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+ao<<2)))
	if c4 == 0 {
		cL = ao
		goto B
	}
	n = N
	q = K
	goto a
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	goto z
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	goto A
D:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if ar != 0 {
		au = ar
		goto av
	}
	c5 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aZ {
		goto aw
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aZ + 1
aw:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	au = a0
av:
	if aq != 0 {
		n = aq
		q = au
		goto a
	}
	c7 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[75])))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	n = Q
	q = au
	goto a
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aq = aV
	ar = P
	goto D
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aV = O
	goto E
aa:
	a2 = x + 8377
	goto ab
ac:
	a3 = 2
	goto ad
p:
	bw = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[76])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[77])))
	dw = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aA, dw)
	a = m.M
	if A == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		i = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bx + 1
	i = A
F:
	dA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[78])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bB == 0 {
		goto aB
	}
	dC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, i, bA)
	a = m.M
	d = dC
aC:
	if d != 0 {
		goto aD
	}
	bC = 0
	T = bC
	U = bC
	V = i
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		o = T
		I = U
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		o = T
		I = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	o = T
	I = U
q:
	if o == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	cx = 45
	if I == 0 {
		u = cx
		p = c
		goto b
	}
	W = I
	X = cx
	Y = c
	goto aj
ae:
	ds = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		c = az
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
	c = du
	goto p
g:
	bu = m.G1
	Fn8163(m, bu+12107, 44, bu+1010)
	a = m.M
	l = 0
	goto f
af:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	dh = m.G20
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	a7 = Fn8166(m, av)
	a = m.M
	if a7 == 0 {
		goto g
	}
	g = a7
	goto C
ag:
	dn = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	h = dn
	goto ah
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = m.G32
	if do == dp {
		goto aG
	}
	z = h
	bg = b + 68
	r = 0
	bh = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bi = 0
	f = Fn8156(m, z, bg, bh, bi)
	a = m.M
	if r == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if f == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + 1
aI:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.Env.PyObject_VectorcallMethod(m, dr, b+64, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	ay = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bs = ay
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aJ:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if bp != 0 {
		c = bp
		goto p
	}
	goto g
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bc + 1
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aL:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	z = aw
	bg = b + 64
	r = ax
	bh = 2
	goto aH
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto J
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, by, dy)
	a = m.M
	if dz != 0 {
		goto aM
	}
	u = 45
	p = c
	goto b
J:
	bz = Fn8166(m, aA)
	a = m.M
	if bz != 0 {
		i = bz
		goto F
	}
	u = 45
	p = c
	goto b
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	dD = m.Env.PyObject_GetAttr(m, i, bA)
	a = m.M
	d = dD
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bF = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aB, dF)
	a = m.M
	if B == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		j = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
	j = B
L:
	dJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[80])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == 0 {
		goto aO
	}
	dL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, j, bJ)
	a = m.M
	e = dL
aP:
	if e == 0 {
		cp = j
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bN = 0
	bO = m.Env.PyObject_Size(m, c)
	a = m.M
	if bO == -1 {
		G = bN
		H = e
		goto c
	}
	C = m.Env.PyLong_FromSsize_t(m, bO)
	a = m.M
	if C == 0 {
		G = bN
		H = e
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = m.G32
	if dN == dO {
		goto aQ
	}
	s = 0
	D = e
	bT = b + 64 | 4
	bU = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bV = 0
	aE = Fn8156(m, D, bT, bU, bV)
	a = m.M
	if s == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	R = 0
	if aE == R {
		cp = R
		goto M
	}
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k != 0 {
		goto aS
	}
	aH = R
	aI = 0
	aJ = aE
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if aJ == 0 {
		o = aH
		I = aI
		goto q
	}
	T = aH
	U = aI
	V = aJ
	goto aE
c:
	aH = G
	aI = H
	aJ = 0
	goto aT
R:
	cq = 0
	G = cq
	H = cq
	goto c
aN:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aU
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dH)
	a = m.M
	if dI == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bI = Fn8166(m, aB)
	a = m.M
	if bI == 0 {
		goto R
	}
	j = bI
	goto L
aO:
	dM = m.Env.PyObject_GetAttr(m, j, bJ)
	a = m.M
	e = dM
	goto aP
M:
	G = cp
	H = 0
	goto c
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	s = aD
	D = aC
	bT = b + 64
	bU = 4
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[75])))
	E = m.Env.PyBytes_Join(m, dQ, k)
	a = m.M
	if E == 0 {
		G = R
		H = k
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G32
	if dR == dS {
		goto aZ
	}
	ca = b + 68
	t = 0
	cb = -2147483647
	F = d
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cc = 0
	S = Fn8156(m, F, ca, cb, cc)
	a = m.M
	if t == cc {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if S != 0 {
		goto a1
	}
	cj = m.G1
	Fn8163(m, cj+12107, 45, cj+1010)
	a = m.M
	v = 0
	w = c
	goto l
aZ:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b6 + 1
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7 + 1
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	ca = b + 64
	t = aG
	cb = 2
	F = aF
	goto a0
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		v = cm
		w = c
		goto l
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	v = co
	w = c
	goto l
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cE, b, aD, aE, g, aF, ae, af, aG, ag, aH, ah, aI, aJ, aK int32
	var cF, cG, aL, aM, ai, aj, cH, ak, al, t, u, cI, cJ, cK, cL, aN int32
	var am, aO, an, aP, ao, aQ, F, cM, cN, cO, ap, n, G, aR, aS, cP int32
	var cQ, c, aT, aU, aV, w, cR, aq, o, cS, aW, ar, aX, as, aY, cT int32
	var p, d, f, aZ, cU, a0, cV, cW, a1, at, cX, cY, cZ, c0, a2, a3 int32
	var x, c1, c2, H, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, q, bi, c3, I, r, i, c4, bj, c5, c6, c7, c8, c9, au int32
	var bk, av, bl, da, bm, aw, bn, db, dc, ax, bo, e, bp, bq, dd, de int32
	var J, br, bs, bt, bu, bv, bw, K, bx, by, bz, bA, L, bB, bC, bD int32
	var N, bE, bF, bG, bH, bI, bJ, y, bK, h, ay, df, bL, bM, az, bN int32
	var z, bO, aA, bP, A, B, bQ, bR, bS, bT, O, bU, bV, bW, bX, bY int32
	var bZ, v, P, Q, dg, dh, R, b0, b1, b2, b3, b4, b5, aB, j, k int32
	var b6, S, b7, b8, b9, ca, cb, cc, l, C, T, cd, ce, U, cf, cg int32
	var ch, ci, cj, di, ck, cl, aC, V, cm, s, W, cn, co, X, cp, cq int32
	var Y, cr, cs, ct, cu, D, Z, dj, dk, dl, aa, cv, cw, ab, cx, cy int32
	var ac, cz, cA, cB, cC, cD, E int32
	var dm, dn int64
	_, _, _ = cO, dh, dl
	ad = 0
	cE = m.G0
	b = cE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = 3
	if aD < l2 {
		goto aa
	}
	aE = aD
ab:
	g = m.Env.PyTuple_FromArray(m, l1+12, aE+-3)
	a = m.M
	if g == 0 {
		E = ad
		goto c
	}
	aF = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto K
	}
	if ae == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
ac:
	aJ = 3
	if l2 < aJ {
		goto ai
	}
	aK = aJ
aj:
	cF = m.G1
	cG = Fn8352(m, l3, l1+l2<<2, b+64, b+88, aK, ae, cF+37295)
	a = m.M
	if cG < 0 {
		goto K
	}
	if 2 < l2 {
		goto d
	}
	aL = 3
	aM = l2 & aL
	if aM == aL {
		al = l2
		goto ak
	}
	ai = b + 88 + l2<<2
	aj = 0
al:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cH == 0 {
		goto am
	}
	ak = aj + 1
	if aM^ak != 3 {
		ai = ai + 4
		aj = ak
		goto al
	}
	al = l2 + ak
ak:
	if uint32(l2) < 3 {
		goto d
	}
	t = al
	u = b + 88 + al<<2
an:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if cI == 0 {
		D = t
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cJ != 0 {
		goto ao
	}
	D = t + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 37295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29060
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Z+106803, b+32)
	a = m.M
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	cD = m.G1
	Fn8163(m, cD+37270, 85, cD+1010)
	a = m.M
	E = ad
c:
	m.G0 = b + 128
	return E
aa:
	aE = l2
	goto ab
ap:
	D = t + 2
	goto e
aq:
	D = t + 3
	goto e
am:
	D = l2 + aj
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
ar:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto M
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	if c != 0 {
		goto as
	}
	l = aV
	C = 87
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cj = m.G1
	Fn8163(m, cj+37270, C, cj+1010)
	a = m.M
	if c != 0 {
		goto at
	}
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= ct {
		E = s
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		E = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = s
	goto c
J:
	if l2 < 3 {
		goto au
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto d
ai:
	aK = l2
	goto aj
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cK == 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cL == 0 {
		goto aq
	}
	aN = t + 4
	if aN != 3 {
		t = aN
		u = u + 16
		goto an
	}
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 37295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+106803, b)
	a = m.M
	goto f
N:
	if 1073741823 < aC {
		s = V
		goto h
	}
	cm = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		s = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = V
	goto h
a:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck <= 1073741823 {
		goto ay
	}
	s = c
	goto h
O:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aq = cR
az:
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o == 0 {
		goto aA
	}
	cS = m.G5
	if o != cS {
		goto aB
	}
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aW != 0 {
		aq = aW
		goto az
	}
	ar = 0
	p = ar
	d = ar
	f = ar
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if a0 == 0 {
		goto aE
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+14034)
	a = m.M
	if cW != 0 {
		goto i
	}
	a1 = 0
	at = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, ap, g, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at == a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	x = at
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if H == 0 {
		goto aH
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto R
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if d == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto a
	}
	goto O
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
aI:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
aJ:
	cT = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	d = as
	f = cT
	goto aC
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	bi = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c3 = m.G20
	I = 89
	if bi == q {
		j = q
		k = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c3)))
	if r == i {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bj&67108864 == 0 {
		goto aK
	}
	c5 = Fn8361(m, r, i)
	a = m.M
	ax = c5
S:
	if ax == 0 {
		j = q
		k = I
		goto b
	}
v:
	bo = m.G1
	Fn8163(m, bo+37270, 89, bo+1010)
	a = m.M
	Fn8362(m, w, b+124, b+116, b+120)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if J == 0 {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto W
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ == 0 {
		goto O
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
aE:
	a2 = 0
	a3 = m.Env.PyObject_Call(m, ap, g, a2)
	a = m.M
	if a3 == a2 {
		goto i
	}
	x = a3
	goto aG
aF:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		goto i
	}
	cY = m.G1
	cZ = m.G24
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+53319)
	a = m.M
	goto i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto j
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = p
	if S == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if f == 0 {
		l = j
		C = k
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		l = j
		C = k
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		l = j
		C = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	C = k
	goto g
aK:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto k
	}
	if -1 < bj {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if c8&1073741824 == 0 {
		goto k
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if c9&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if au == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bk < 1 {
		j = q
		k = I
		goto b
	}
	av = au + 16
	bl = bk
aP:
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if da == i {
		goto v
	}
	bm = bl + -1
	if bm == 0 {
		j = q
		k = I
		goto b
	}
	av = av + 4
	bl = bm
	goto aP
k:
	dc = m.Env.PyErr_GivenExceptionMatches(m, r, i)
	a = m.M
	ax = dc
	goto S
aO:
	aw = r
aQ:
	if aw == 0 {
		goto aR
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bn != i {
		aw = bn
		goto aQ
	}
	goto v
aR:
	db = m.G23
	ax = base.B2i32(i == db)
	goto S
aN:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(y)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	if h == ay {
		goto aS
	}
	df = m.G5
	if h != df {
		goto aT
	}
aS:
	if h == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bP = 0
	A = bP
	B = bP
	bQ = ay
aU:
	Fn8362(m, y, b+112, b+108, b+104)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bQ
	if O == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if B == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dg == v {
		goto Y
	}
	dh = m.Env.PyException_SetTraceback(m, Q, v)
	a = m.M
Y:
	R = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = Q
	if R == 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto H
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	j = e
	k = 91
	goto b
aT:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
aV:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if z != 0 {
		goto aW
	}
	aA = 0
Z:
	A = aA
	B = az
	bQ = h
	goto aU
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		aA = z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
	aA = z
	goto Z
at:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = di
	V = 0
	goto N
ay:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	aC = cl
	V = c
	goto N
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a1, dc, ad, a2, aH, a3, aI, a4, dd, de, aJ, a5, aK, a6 int32
	var ae, df, dg, dh, di, dj, a7, aL, aM, a8, dk, a9, ba, aN, B, C int32
	var dl, dm, dn, do, bb, dp, bc, D, E, dq, bd, dr, ds, d, dt, be int32
	var du, bf, dv, dw, c, dx, bg, dy, bh, dz, dA, e, af, dB, bi, dC int32
	var bj, dD, dE, f, K, bk, dF, aO, dG, L, bl, bm, dH, dI, dJ, bn int32
	var p, dK, bo, dL, bp, dM, dN, u, ag, bq, dO, dP, aP, aQ, br, bs int32
	var bt, bu, N, F, bv, bw, g, bx, by, bz, bA, G, dQ, dR, bB, O int32
	var bC, bD, ah, bE, bF, q, r, bG, dS, aR, dT, P, bH, bI, dU, dV int32
	var dW, bJ, v, dX, bK, dY, bL, dZ, d0, w, bM, bN, bO, d1, d2, aS int32
	var aT, bP, bQ, bR, bS, H, bT, Q, bU, s, bV, bW, bX, bY, d3, d4 int32
	var bZ, R, b0, b1, ai, b2, b3, y, z, b4, d5, aU, d6, S, b5, b6 int32
	var d7, d8, d9, b7, x, ea, b8, eb, b9, ec, ed, t, ca, cb, aV, I int32
	var cc, T, ee, ef, aW, aX, cd, ce, cf, cg, U, J, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aj, cx, cy, cz int32
	var cA, cB, aY, aZ, a0, cC, ak, V, al, am, an, ao, ap, aq, ar, cD int32
	var cE, as, at, au, av, aw, ax, ay, az, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, h, i, j, k, l, n, o, cP, W, aA, X, Y, aB int32
	var Z, aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, A, aC int32
	var c2, c3, aD, c4, c5, ab, aE, eg, eh, ei, aF, c6, c7, aG, c8, c9 int32
	var da, ac int32
	var ej int64
	_, _ = dh, ei
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a1 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto x
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto y
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 52352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 29060
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+106803, b)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
i:
	da = m.G1
	Fn8606(m, da+52333, 826, da+1614)
	a = m.M
	ac = 0
e:
	m.G0 = b + 80
	return ac
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 52352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 29060
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+106803, b+32)
	a = m.M
	goto c
aa:
	ab = B + 2
	goto b
ab:
	ab = B + 3
	goto b
f:
	dp = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[91])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bd == 0 {
		goto ac
	}
	dr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, E, bc)
	a = m.M
	d = dr
ad:
	if d == 0 {
		goto g
	}
	dt = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[92])))
	du = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bf == 0 {
		goto ae
	}
	dv = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, E, be)
	a = m.M
	c = dv
af:
	if c == 0 {
		goto ag
	}
	dx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bh == 0 {
		goto ah
	}
	dz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, D, bg)
	a = m.M
	e = dz
ai:
	if e != 0 {
		goto aj
	}
	af = 0
	h = af
	i = d
	j = af
	k = af
	l = c
	n = 829
	o = af
a:
	cP = m.G1
	Fn8606(m, cP+52333, n, cP+1614)
	a = m.M
	W = h
	aA = i
	X = j
	Y = k
	aB = l
	Z = 0
	aa = o
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if X == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if W == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if Y == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aa == 0 {
		A = Z
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		A = Z
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1
	if c1 != 0 {
		A = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	A = Z
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto m
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = A
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c4 {
		ac = A
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	if c5 != 0 {
		ac = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = A
	goto e
B:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aN = l2
		goto al
	}
	aL = l2
	aM = b + 56 + l2<<2
	a8 = a7
am:
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if dk == 0 {
		ab = aL
		goto b
	}
	a9 = aL + 1
	ba = a8 + -1
	if ba != 0 {
		aL = a9
		aM = aM + 4
		a8 = ba
		goto am
	}
	aN = a9
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aN
	C = b + 56 + aN<<2
an:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		ab = B
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto ao
	}
	ab = B + 1
	goto b
X:
	di = m.G1
	dj = Fn8707(m, l3, a2, b+64, b+56, l2, ad, di+52352)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto B
x:
	if l2 != 2 {
		goto Z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto f
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dd = m.G1
	de = Fn8707(m, l3, a2, b+64, b+56, l2, ad, dd+52352)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto y
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto ab
	}
	bb = B + 4
	if bb != 2 {
		B = bb
		C = C + 16
		goto an
	}
	goto f
ac:
	ds = m.Env.PyObject_GetAttr(m, E, bc)
	a = m.M
	d = ds
	goto ad
C:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	h = cH
	i = cK
	j = cL
	k = cM
	l = cN
	n = cO
	o = cI
	goto a
D:
	cF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cF {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cG
	if cG != 0 {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cH = as
	cI = az
	cJ = at
	cK = au
	cL = av
	cM = aw
	cN = ax
	cO = ay
	goto C
n:
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if al == 0 {
		h = ak
		i = am
		j = an
		k = ao
		l = ap
		n = aq
		o = ar
		goto a
	}
	as = ak
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	goto D
o:
	cC = 0
	h = f
	i = d
	j = e
	k = cC
	l = c
	n = 830
	o = cC
	goto a
p:
	h = r
	i = q
	j = e
	k = g
	l = c
	n = aZ
	o = a0
	goto a
q:
	aZ = 834
	a0 = aY
	goto p
F:
	h = r
	i = q
	j = cB
	k = g
	l = cz
	n = cA
	o = s
	goto a
r:
	cz = z
	cA = 838
	cB = y
	goto F
G:
	ak = r
	V = t
	al = cy
	am = q
	an = y
	ao = g
	ap = z
	aq = 838
	ar = s
	goto n
at:
	if ag <= 1073741823 {
		goto au
	}
	cv = 0
	h = f
	i = d
	j = e
	k = cv
	l = c
	n = 830
	o = cv
	goto a
g:
	cu = m.G1
	Fn8606(m, cu+52333, 828, cu+1614)
	a = m.M
	A = 0
	goto h
ae:
	dw = m.Env.PyObject_GetAttr(m, E, be)
	a = m.M
	c = dw
	goto af
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
ah:
	dA = m.Env.PyObject_GetAttr(m, D, bg)
	a = m.M
	e = dA
	goto ai
aj:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[92])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto av
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, D, bi)
	a = m.M
	f = dD
aw:
	if f != 0 {
		goto ax
	}
	K = 0
	ak = K
	V = e
	al = K
	am = d
	an = K
	ao = K
	ap = c
	aq = 829
	ar = K
	goto n
av:
	dE = m.Env.PyObject_GetAttr(m, D, bi)
	a = m.M
	f = dE
	goto aw
ax:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93])))
	aO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[94])))
	dG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aO, dG)
	a = m.M
	if L == 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		p = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	p = L
H:
	dK = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[95])))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bp == 0 {
		goto az
	}
	dM = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, p, bo)
	a = m.M
	u = dM
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto I
	}
	bq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = m.G32
	if dO == dP {
		goto aB
	}
	N = u
	F = 0
	bv = b + 68
	bw = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	g = Fn8592(m, N, bv, bw)
	a = m.M
	if F == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if g == 0 {
		goto o
	}
	G = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[96])))
	bB = Fn8768(m, g, dR)
	a = m.M
	if G <= bB {
		goto aD
	}
	h = f
	i = d
	j = e
	k = g
	l = c
	n = 831
	o = G
	goto a
ay:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dH = m.G20
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bm, dI)
	a = m.M
	if dJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn8602(m, aO)
	a = m.M
	if bn == 0 {
		goto o
	}
	p = bn
	goto H
az:
	dN = m.Env.PyObject_GetAttr(m, p, bo)
	a = m.M
	u = dN
	goto aA
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	N = aP
	F = aQ
	bv = b + 64
	bw = 3
	goto aC
aD:
	if bB != 0 {
		goto aH
	}
	q = d
	r = f
t:
	bG = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aR, dT)
	a = m.M
	if P == 0 {
		goto aI
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		v = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
	v = P
L:
	dX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[95])))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bL == 0 {
		goto aJ
	}
	dZ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	w = dZ
aK:
	if w != 0 {
		goto aL
	}
	bM = 0
	ak = r
	V = v
	al = bM
	am = q
	an = e
	ao = g
	ap = c
	aq = 834
	ar = bM
	goto n
aH:
	O = m.Env.PyNumber_InPlaceFloorDivide(m, d, g)
	a = m.M
	if O == 0 {
		h = f
		i = d
		j = e
		k = g
		l = c
		n = 832
		o = G
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	ah = m.Env.PyNumber_InPlaceFloorDivide(m, f, g)
	a = m.M
	if ah == 0 {
		h = f
		i = O
		j = e
		k = g
		l = c
		n = 833
		o = G
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		q = O
		r = ah
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		q = O
		r = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = O
	r = ah
	goto t
aI:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aM
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bI, dV)
	a = m.M
	if dW == 0 {
		aY = G
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bJ = Fn8602(m, aR)
	a = m.M
	if bJ == 0 {
		aY = G
		goto q
	}
	v = bJ
	goto L
aJ:
	d0 = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	w = d0
	goto aK
aL:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aN
	}
	H = 0
	bT = -2147483646
	Q = w
	bU = b + 68
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	s = Fn8592(m, Q, bU, bT)
	a = m.M
	if H == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if s != 0 {
		goto aP
	}
	aY = 0
	goto q
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	H = aT
	bT = 3
	Q = aS
	bU = b + 64
	goto aO
aP:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[96])))
	bZ = Fn8768(m, s, d4)
	a = m.M
	if !(0 <= bZ) {
		aZ = 835
		a0 = s
		goto p
	}
	if bZ != 0 {
		goto aS
	}
	y = e
	z = c
v:
	b4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[93])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[97])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aU, d6)
	a = m.M
	if S == 0 {
		goto aT
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		x = S
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b5 + 1
	x = S
Q:
	ea = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[98])))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b9 == 0 {
		goto aU
	}
	ec = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, x, b8)
	a = m.M
	t = ec
aV:
	if t != 0 {
		goto aW
	}
	as = r
	at = x
	au = q
	av = y
	aw = g
	ax = z
	ay = 838
	az = s
	goto D
aS:
	R = m.Env.PyNumber_InPlaceFloorDivide(m, e, s)
	a = m.M
	if R == 0 {
		aZ = 836
		a0 = s
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	ai = m.Env.PyNumber_InPlaceFloorDivide(m, c, s)
	a = m.M
	if ai == 0 {
		cz = c
		cA = 837
		cB = R
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		y = R
		z = ai
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		y = R
		z = ai
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = R
	z = ai
	goto v
aT:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aX
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b6, d8)
	a = m.M
	if d9 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b7 = Fn8602(m, aU)
	a = m.M
	if b7 == 0 {
		goto r
	}
	x = b7
	goto Q
aU:
	ed = m.Env.PyObject_GetAttr(m, x, b8)
	a = m.M
	t = ed
	goto aV
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	aV = 0
	I = Fn8723(m, q, y, aV)
	a = m.M
	if I == aV {
		cy = aV
		goto G
	}
	cc = 0
	T = Fn8723(m, r, z, cc)
	a = m.M
	if T == 0 {
		cy = I
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G32
	if ee == ef {
		goto aY
	}
	U = t
	J = cc
	ch = b + 68
	ci = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	cj = Fn8592(m, U, ch, ci)
	a = m.M
	if J == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	if cj == 0 {
		goto r
	}
	W = r
	aA = q
	X = y
	Y = g
	aB = z
	Z = cj
	aa = s
	goto ak
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cd + 1
a0:
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ce {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ce + 1
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	U = aW
	J = aX
	ch = b + 64
	ci = 3
	goto aZ
au:
	cw = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	aj = 0
	cx = 830
	if cw != 0 {
		h = f
		i = d
		j = e
		k = aj
		l = c
		n = cx
		o = aj
		goto a
	}
	cH = f
	cI = aj
	cJ = p
	cK = d
	cL = e
	cM = aj
	cN = c
	cO = cx
	goto C
}
func Fn9131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aO, cL, ap, aq, aP, ar, aQ, as, cM, cN, u, cO, aa, aR int32
	var ab, aS, cP, aT, cQ, ac, aU, at, B, aV, cR, ad, aW, au, cS, aX int32
	var cT, C, cU, aY, aZ, cV, cW, cX, a0, a1, ae, a2, a3, a4, af, a5 int32
	var D, E, a6, ag, a7, cY, a8, a9, F, cZ, c0, ba, bb, bc, bd, be int32
	var c, bf, bg, v, G, c1, c2, c3, av, ah, d, c4, e, c5, bh, c6 int32
	var aw, c7, bi, j, c8, c9, da, db, dc, ai, bj, bk, dd, H, ax, bl int32
	var ay, bm, bn, bo, bp, I, bq, az, aA, aB, de, df, aC, br, dg, dh int32
	var J, K, di, dj, dk, dl, dm, dn, do, w, L, dp, dq, bs, bt, dr int32
	var bu, ds, bv, k, bw, dt, aD, bx, aE, by, bz, bA, du, aF, dv, N int32
	var bB, bC, dw, dx, dy, bD, g, bE, dz, aG, dA, O, bF, bG, dB, dC int32
	var dD, bH, x, dE, dF, aH, aI, bI, bJ, bK, bL, bM, P, y, bN, dG int32
	var dH, f, bO, bP, bQ, bR, bS, bT, bU, Q, bV, dI, dJ, dK, dL, s int32
	var dM, bW, dN, bX, dO, dP, bY, aj, bZ, b0, dQ, aJ, dR, R, b1, b2 int32
	var dS, dT, dU, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, l, dV, dW int32
	var aK, aL, cd, ce, cf, cg, ch, S, z, ci, cj, ck, cl, cm, cn, n int32
	var o, co, T, U, cp, cq, cr, cs, ak, dX, ct, dY, dZ, al, d0, d1 int32
	var V, aM, cu, cv, W, cw, am, cx, d2, d3, t, cy, d4, d5, cz, aN int32
	var cA, cB, X, d6, d7, d8, d9, p, Y, q, r, cC, i, h, cD, cE int32
	var an, cF, cG, ao, cH, cI, Z int32
	var ea, cJ int64
	var A float64
	_, _, _ = cU, cX, cZ
	cK = m.G0
	b = cK - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ea = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	if l3 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap <= -1 {
		goto e
	}
	if ap == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 72193
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29060
	cU = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Y
	}
	aY = C + 7696
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 0 {
		goto aa
	}
	aZ = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, C+106803, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	a4 = m.G1
	Fn8882(m, a4+72183, 555, a4+1770)
	a = m.M
	Z = 0
f:
	m.G0 = b + 64
	return Z
n:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[101])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[102])))
	if a7 < 1 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if cY != 16 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[102]))) = a9
	F = *(*int32)(unsafe.Add(a, uint32(a8+985956+a9<<2)+2688))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	cZ = m.Env.PyObject_Init(m, F, ag)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
ae:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G < 1073741824 {
		goto af
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	ah = c2
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah&16777216 == 0 {
		goto ag
	}
	c4 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[103])))
	c5 = m.G5
	if e == c5 {
		goto x
	}
	if d == e {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G25
	if bh != c6 {
		goto ah
	}
	A = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aw) {
		goto ai
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(A, base.F64_convert_i32_s(c7*(1-aw&3))) == 0 {
		goto a
	}
	t = e
g:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		cz = t
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cy + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[103])))
	cz = d5
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB
	if cB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a:
	X = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[104])))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[107])))
	p = Fn8866(m, X+855904, 0, d6, c, d7, d8, d9)
	a = m.M
	if p != 0 {
		goto ak
	}
	q = c
	r = 597
b:
	cC = m.G1
	Fn8882(m, cC+72183, r, cC+1770)
	a = m.M
	i = q
	h = 0
c:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao == 0 {
		Z = h
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		Z = h
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		Z = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Z = h
	goto f
h:
	a5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	D = af
	E = a5
	goto n
al:
	if u == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto am
	case 1:
		at = 0
		goto z
	case 2:
		goto an
	default:
		goto X
	}
u:
	as = 0
	cM = m.G1
	cN = Fn9043(m, l3, l1+l2<<2, b+32, as, b+24, l2, ap, cM+72193, as)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cN < as {
		goto al
	}
	if u != 0 {
		ab = u
		goto ao
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[108])))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = aa
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aS != 0 {
		D = ab
		E = aS
		goto n
	}
	cP = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aT {
		af = ab
		goto h
	}
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aT + 1
	af = ab
	goto h
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	goto u
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	goto v
A:
	cS = m.G14
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aX {
		af = au
		goto h
	}
	cT = m.G14
	*(*int32)(unsafe.Add(a, uint32(cT))) = aX + 1
	af = au
	goto h
am:
	cR = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	au = ad
	goto A
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if at != 0 {
		D = B
		E = at
		goto n
	}
	au = B
	goto A
an:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	at = ac
	goto z
Y:
	aY = C + 8377
	goto Z
aa:
	aZ = 0
	goto ab
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+152))
	ba = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, ag, 0)
	a = m.M
	if ba != 0 {
		c = ba
		goto ac
	}
	bb = 555
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		q = bc
		r = bb
		goto b
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	q = be
	r = bb
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if G == 1073741823 {
		ah = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	if G != 0 {
		ah = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ah = av
	goto o
B:
	if cx == 0 {
		goto a
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	t = d3
	goto g
i:
	cx = int32(uint32(am) >> 31)
	goto B
q:
	if W == 0 {
		goto a
	}
	if H&2 != 0 {
		goto av
	}
	cw = W
aw:
	am = cw
	goto i
j:
	dX = m.G5
	if ak == dX {
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	al = 594
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	V = Fn8870(m, d1, b+36, -2147483647)
	a = m.M
	if V == ct {
		q = c
		r = al
		goto b
	}
	aM = 0
	Fn8915(m, V, aM, aM, aM)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		q = c
		r = al
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		q = c
		r = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = c
	r = al
	goto b
C:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = m.G58
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp != dq {
		ak = bs
		goto j
	}
	k = bs
D:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ay:
	dt = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[108])))
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bx + 1
az:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	by = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	bA = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, du, aF, dv)
	a = m.M
	if N == 0 {
		goto aA
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		g = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	g = N
F:
	bE = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[106])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[111])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if O == 0 {
		goto aB
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		x = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	x = O
G:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = m.G32
	if dE == dF {
		goto aC
	}
	bM = b + 32 | 4
	P = g
	y = 0
	bN = -2147483644
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	f = Fn8870(m, P, bM, bN)
	a = m.M
	if y == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if f == 0 {
		goto k
	}
	bU = 590
	Q = m.G1
	bV = 0
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	s = Fn8866(m, Q+855888, bV, dI, c, dJ, dK, dL)
	a = m.M
	if s == bV {
		n = f
		o = bU
		goto d
	}
	dM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[114])))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bX == 0 {
		goto aE
	}
	dO = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, f, bW, s)
	a = m.M
	bY = dO
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if bY < 0 {
		goto aG
	}
	if 1073741823 < aj {
		goto J
	}
	bZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	b0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[106])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[115])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if R == 0 {
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		l = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	l = R
K:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto aI
	}
	ch = b + 36
	S = l
	z = 0
	ci = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	cj = Fn8870(m, S, ch, ci)
	a = m.M
	if z == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	if cj != 0 {
		T = f
		U = cj
		goto aK
	}
	n = f
	o = 591
d:
	co = m.G1
	Fn8882(m, co+72183, o, co+1770)
	a = m.M
	T = n
	U = 0
aK:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if T == 0 {
		i = c
		h = U
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		i = c
		h = U
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		i = c
		h = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = c
	h = U
	goto c
aL:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = dn - do
	goto q
ag:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < 1073741824 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if dj == 0 {
		goto N
	}
	goto C
l:
	if 0 <= J {
		cx = J
		goto B
	}
	q = c
	r = 583
	goto b
x:
	dg = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	dh = Fn9107(m, dg)
	a = m.M
	J = dh
	goto l
ah:
	dd = m.G27
	if bh != dd {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != ax {
		goto aN
	}
	I = int32(uint32(H) >> 3)
aO:
	if I == 0 {
		goto a
	}
	if I == 1 {
		goto aL
	}
	bq = I<<2 + 8
	az = e + bq
	aA = d + bq
	aB = I
aP:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = de - df
	if uint32(aB) < 2 {
		W = aC
		goto q
	}
	br = -4
	if aC == 0 {
		az = az + br
		aA = aA + br
		aB = aB + -1
		goto aP
	}
	W = aC
	goto q
ai:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto aQ
	}
	if base.F64_lt(A, float64(0)) != 0 {
		t = e
		goto g
	}
	goto a
aQ:
	bi = aw & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bi) {
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		t = e
		goto g
	}
aS:
	j = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	if j != 0 {
		goto aT
	}
	q = c
	r = 583
	goto b
aR:
	if bi == 0 {
		t = e
		goto g
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aS
aT:
	c8 = m.G26
	if j == c8 {
		goto O
	}
	c9 = m.G14
	if j == c9 {
		goto O
	}
	da = m.G5
	if j != da {
		goto aU
	}
O:
	db = m.G26
	ai = base.B2i32(j == db)
aV:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		J = ai
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		J = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = ai
	goto l
aU:
	dc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ai = dc
	goto aV
aN:
	bl = 3
	ay = H & bl
	bm = ax & bl
	if !(uint32(ay) <= uint32(bm)) {
		am = -1
		goto i
	}
	if !(uint32(bm) <= uint32(ay)) {
		am = 1
		goto i
	}
	bn = 3
	bo = int32(uint32(H) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(ax)>>(uint(bn)%32))) * (1 - ay)
	if bp != 0 {
		am = bp
		goto i
	}
	I = bo
	goto aO
N:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = dm
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+64))
	if K == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if dl != 0 {
		goto C
	}
	goto N
ax:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	if L != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dr = m.G58
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != dr {
		ak = bu
		goto j
	}
	k = bu
	goto D
Q:
	ds = m.G58
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != ds {
		ak = bv
		goto j
	}
	k = bv
	goto D
k:
	n = 0
	o = 589
	goto d
aA:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aW
	}
	dw = m.G20
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bC, dx)
	a = m.M
	if dy == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bD = Fn8880(m, aF)
	a = m.M
	if bD == 0 {
		goto k
	}
	g = bD
	goto F
R:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	n = ca
	o = cc
	goto d
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	b8 = 0
	b9 = 589
	if b7 != 0 {
		n = b8
		o = b9
		goto d
	}
	ca = b8
	cb = g
	cc = b9
	goto R
aB:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aX
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bG, dC)
	a = m.M
	if dD == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bH = Fn8880(m, aG)
	a = m.M
	if bH == 0 {
		goto S
	}
	x = bH
	goto G
aC:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	bM = b + 32
	P = aH
	y = aI
	bN = 5
	goto aD
aE:
	dP = m.Env.PyObject_SetAttr(m, f, bW, s)
	a = m.M
	bY = dP
	goto aF
aG:
	if 1073741823 < aj {
		n = f
		o = bU
		goto d
	}
	b4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	b5 = 590
	if b4 == 0 {
		ca = f
		cb = s
		cc = b5
		goto R
	}
	n = f
	o = b5
	goto d
aH:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto U
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b2, dT)
	a = m.M
	if dU != 0 {
		goto a0
	}
	n = f
	o = 591
	goto d
U:
	b3 = Fn8880(m, aJ)
	a = m.M
	if b3 != 0 {
		l = b3
		goto K
	}
	n = f
	o = 591
	goto d
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ce + 1
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ch = b + 32
	S = aK
	z = aL
	ci = 3
	goto aJ
av:
	cw = 0 - W
	goto aw
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= Y {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	if Y == 1073741823 {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = c
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = c
	h = p
	goto c
}
func Fn9537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, dd, b, de, au, av, a1, aw, df, dg, v, aa, dh, di, dj, ab int32
	var a2, w, ac, dk, dl, dm, dn, do, dp, dq, dr, ad, ds, dt, du, a3 int32
	var a4, a5, dv, ax, dw, J, a6, a7, dx, dy, dz, a8, ay, K, a9, ba int32
	var bb, bc, bd, be, dA, az, dB, L, bf, bg, dC, dD, dE, bh, l, dF int32
	var dG, ae, aA, bi, bj, bk, bl, bm, N, bn, bo, dH, af, bp, bq, br int32
	var bs, bt, bu, bv, D, dI, aB, x, dJ, bw, aC, bx, aD, by, dK, ag int32
	var e, f, bz, dL, aE, dM, O, bA, bB, dN, dO, dP, aF, n, bC, dQ int32
	var dR, q, dS, dT, dU, bD, dV, dW, c, bE, bF, bG, bH, bI, bJ, dX int32
	var dY, E, P, bK, bL, aG, aH, bM, bN, r, o, ah, ai, dZ, d0, s int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aI, bX, bY, bZ, b0, aj, b1 int32
	var b2, b3, b4, b5, b6, Q, R, S, T, b7, b8, b9, g, t, F, ca int32
	var ak, cb, cc, cd, ce, cf, al, cg, ch, aJ, ci, d1, d, d2, y, d3 int32
	var i, d4, d5, d6, U, aK, aL, cj, ck, aM, aN, cl, aO, d7, aP, cm int32
	var d8, cn, aQ, co, aR, aS, cp, cq, aT, cr, d9, h, am, ea, eb, cs int32
	var an, ec, aU, ed, V, ct, cu, ee, ef, eg, cv, p, eh, ei, aV, aW int32
	var cw, cx, cy, cz, cA, W, G, cB, X, cC, cD, cE, cF, aX, cG, cH int32
	var aY, cI, cJ, aZ, cK, cL, cM, ao, cN, cO, cP, cQ, cR, cS, cT, Y int32
	var cU, ap, cV, cW, cX, cY, cZ, c0, c1, j, k, aq, c2, c3, z, A int32
	var ar, c4, c5, as, c6, c7, c8, H, I, B, C, c9, da, u, at, db int32
	var dc, Z int32
	var ej int64
	_, _ = dj, du
	a0 = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	de = m.G1
	ej = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	if l3 == a0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto d
	}
	if au == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 37432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 107423
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ad+106803, b)
	a = m.M
d:
	c1 = m.G1
	Fn9476(m, c1+37424, 132, c1+3069)
	a = m.M
	Z = 0
h:
	m.G0 = b + 80
	return Z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		Z = u
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < db {
		Z = u
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	if dc != 0 {
		Z = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = u
	goto h
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		u = B
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		u = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = B
	goto e
g:
	if I == 0 {
		u = H
		goto e
	}
	B = H
	C = I
	goto f
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	c8 = m.G1
	Fn9476(m, c8+37424, A, c8+3069)
	a = m.M
	H = 0
	I = z
	goto g
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		z = j
		A = k
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c2 {
		z = j
		A = k
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c3
	if c3 != 0 {
		z = j
		A = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = j
	A = k
	goto b
E:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[117])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[118])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ax, dw)
	a = m.M
	if J == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a6 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	K = J
af:
	a9 = 0
	ba = m.Env.PySequence_Contains(m, K, w)
	a = m.M
	if a9 <= ba {
		goto ag
	}
	j = a9
	k = 135
	goto c
ah:
	if v == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[119])))
	if dl == ac {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 != 0 {
		goto E
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[120])))
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn9529(m, dr, dp)
	a = m.M
	j = 0
	k = 134
	goto c
C:
	if l2 != 1 {
		goto ac
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	w = ab
	goto l
D:
	aw = 0
	df = m.G1
	dg = Fn9528(m, l3, l1+l2<<2, b+56, aw, b+52, l2, au, df+37432, aw)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < aw {
		goto ah
	}
	if l2 != 0 {
		w = v
		goto l
	}
	if v != 0 {
		w = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 37432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107423
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+106803, b+32)
	a = m.M
	goto d
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto D
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto F
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz != 0 {
		goto ak
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	z = a8
	A = 135
	goto b
F:
	ay = Fn9485(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if ay != 0 {
		K = ay
		goto af
	}
	z = 0
	A = 135
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ba != 1 {
		goto al
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	dB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dA, az, dB)
	a = m.M
	if L == bd {
		goto am
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		l = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
	l = L
H:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G32
	if dF == dG {
		goto an
	}
	bm = b + 60
	N = l
	bn = 0
	bo = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	dH = Fn9474(m, N, bm, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		u = bu
		goto e
	}
	z = br
	A = 137
	goto b
J:
	j = 0
	k = 137
	goto c
al:
	bv = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aB = dI
ap:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aq
	}
	dJ = m.G5
	if x != dJ {
		goto ar
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bw != 0 {
		aB = bw
		goto ap
	}
	aC = 0
	ag = aC
	e = aC
	f = aC
as:
	bz = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[117])))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[122])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	n = O
av:
	bC = 141
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
	q = m.Env.PyNumber_Add(m, dR, w)
	a = m.M
	if q != 0 {
		goto aw
	}
	Q = n
	R = 0
	S = 0
	T = bC
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		g = R
		t = S
		F = T
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		g = R
		t = S
		F = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = R
	t = S
	F = T
i:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == ca {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	if t == cd {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	ci = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ci == aJ {
		d = aJ
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	d = d1
ax:
	d2 = m.G4
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = m.G34
	if d == y {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d == i {
		goto q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < d5 {
		goto L
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if d6&64 == 0 {
		goto L
	}
	if y == 0 {
		goto ay
	}
	U = 1
	if d == y {
		h = U
		goto a
	}
	if d == i {
		h = U
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK != 0 {
		goto az
	}
	aL = d
aA:
	if aL == 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if cj != y {
		aL = cj
		goto aA
	}
	h = U
a:
	am = h
r:
	cs = am
aC:
	if cs == 0 {
		Y = F
		goto M
	}
q:
	an = m.G1
	Fn9476(m, an+37424, F, an+3069)
	a = m.M
	Fn9477(m, D, b+72, b+76, b+68)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121])))
	ed = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aU, ed)
	a = m.M
	if V == 0 {
		goto aD
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		p = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ct + 1
	p = V
N:
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ei = m.G32
	if eh == ei {
		goto aE
	}
	cA = -2147483647
	W = p
	G = 0
	cB = bv
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	X = Fn9474(m, W, cB, cA)
	a = m.M
	if G == 0 {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto s
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto O
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if X == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cK {
		goto R
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cL
	if cL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ag
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	if ao == cN {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		H = X
		I = g
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		H = X
		I = g
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		H = X
		I = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = X
	I = g
	goto g
am:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aG
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bg, dD)
	a = m.M
	if dE == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bh = Fn9485(m, az)
	a = m.M
	if bh == 0 {
		goto J
	}
	l = bh
	goto H
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bj + 1
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	bm = b + 56
	N = aA
	bn = ae
	bo = 2
	goto ao
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx + 1
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aK:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ag = x
	e = aD
	f = dK
	goto as
T:
	b9 = 0
	g = b9
	t = b9
	F = 141
	goto i
at:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aL
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bB, dO)
	a = m.M
	if dP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aF = Fn9485(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF == 0 {
		goto T
	}
	n = aF
	goto av
aw:
	dS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+87)))
	if dT&16 == 0 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto U
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, q)
	a = m.M
	c = dV
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c != 0 {
		goto aN
	}
	Q = n
	R = 0
	S = q
	T = bC
	goto K
U:
	dW = m.Env.PyObject_GetAttr(m, n, q)
	a = m.M
	c = dW
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = m.G32
	if dX != dY {
		r = c
		o = bI
		ah = -2147483648
		ai = bv
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aG = 1
	aH = b + 56
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = E
	o = P
	ah = aG
	ai = aH
w:
	dZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d0 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s == 0 {
		goto aR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bO + 1
aS:
	bP = m.Env.PyObject_Vectorcall(m, r, ai, ah, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if o == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bP != 0 {
		goto aT
	}
	g = c
	t = bU
	F = 155
	goto i
aR:
	Q = r
	R = c
	S = o
	T = 155
	goto K
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ag
	if aj == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f == 0 {
		B = c
		C = c
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b5 <= 1073741823) {
		B = c
		C = c
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		B = c
		C = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = c
	C = c
	goto f
M:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ag
	if ap == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		j = g
		k = Y
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		j = g
		k = Y
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		j = g
		k = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	k = Y
	goto c
L:
	ea = m.Env.PyErr_GivenExceptionMatches(m, d, y)
	a = m.M
	if ea != 0 {
		goto q
	}
	eb = m.Env.PyErr_GivenExceptionMatches(m, d, i)
	a = m.M
	cs = eb
	goto aC
ay:
	cn = 1
	if d == i {
		h = cn
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aQ == 0 {
		goto aV
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= co {
		goto aW
	}
	am = 0
	goto r
aB:
	d7 = m.G23
	if y == d7 {
		h = U
		goto a
	}
	aP = d
aX:
	if aP == 0 {
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cm != i {
		aP = cm
		goto aX
	}
	h = U
	goto a
az:
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if !(1 <= ck) {
		am = 0
		goto r
	}
	aM = aK + 16
	aN = ck + -1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = base.B2i32(cl == y) | base.B2i32(cl == i)
	if aO != 0 {
		h = aO
		goto a
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto aZ
	}
	h = aO
	goto a
aY:
	d8 = m.G23
	am = base.B2i32(i == d8)
	goto r
aV:
	aT = d
a0:
	if aT == 0 {
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cr != i {
		aT = cr
		goto a0
	}
	h = cn
	goto a
aW:
	aR = aQ + 16
	aS = co + -1
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	cq = base.B2i32(cp == i)
	if cp == i {
		h = cq
		goto a
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto a2
	}
	h = cq
	goto a
a1:
	d9 = m.G23
	h = base.B2i32(i == d9)
	goto a
t:
	Y = 159
	goto M
aD:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto a3
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, cu, ef)
	a = m.M
	if eg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cv = Fn9485(m, aU)
	a = m.M
	if cv == 0 {
		goto t
	}
	p = cv
	goto N
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	cA = 2
	W = aV
	G = aW
	cB = b + 56
	goto aF
}
func Fn9832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c4, b, bf, aH, aI, bg, aJ, bh, aK, bi, c5, c6, bj, c7, ag int32
	var bk, ah, c8, aL, c9, ai, bl, aM, aN, bm, aO, bn, da, aj, bo, D int32
	var db, bp, bq, dc, dd, de, t, df, d, ak, dg, dh, di, br, dj, bs int32
	var dk, dl, c, dm, i, dn, p, bt, do, aP, dp, bu, bv, j, dq, dr int32
	var ds, dt, du, al, bw, bx, dv, E, aQ, by, aR, bz, bA, bB, bC, F int32
	var bD, aS, aT, aU, dw, dx, aV, bE, dy, dz, G, dA, dB, bF, e, bG int32
	var aW, dC, bH, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, am, bI int32
	var dO, dP, k, bJ, dQ, dR, dS, bK, u, bL, bM, dT, dU, dV, q, bN int32
	var dW, dX, an, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, H, b2, ao, b3, n, dY, dZ, d0, b4, f, b5, b6, b7, aX, d1 int32
	var b8, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ap, aY, h, aZ int32
	var ed, b9, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aq, ca, l int32
	var a0, ep, eq, er, cb, es, et, cc, cd, ce, cf, cg, v, a1, a2, a3 int32
	var a4, ch, ci, cj, ck, eu, ev, ew, r, cl, ex, ey, ar, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, ez, a5, a6, a7, a8 int32
	var a9, ba, as, at, w, cA, I, J, K, L, au, N, O, cB, cC, cD int32
	var cE, x, y, z, A, B, P, Q, R, S, T, U, cF, cG, V, av int32
	var s, W, X, cH, cI, cJ, cK, cL, bb, eA, aw, ax, ay, bc, bd, cM int32
	var Y, Z, aa, ab, ac, ad, cN, cO, be, cP, o, g, az, cQ, cR, aA int32
	var cS, cT, aB, cU, cV, cW, aC, eB, eC, eD, aD, cX, cY, aE, cZ, c0 int32
	var aF, c1, c2, c3, ae, af int32
	var eE, eF int64
	var C float64
	_, _, _ = db, de, eD
	aG = 0
	c4 = m.G0
	b = c4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eF
	if l3 == aG {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto l
	}
	if aH == 0 {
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 59669
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	db = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bp = D + 7696
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto aj
	}
	bq = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, D+106803, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	c3 = m.G1
	Fn9722(m, c3+59664, 52, c3+3039)
	a = m.M
	ae = 0
	af = b
f:
	m.G0 = af + 128
	return ae
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	if cY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 59669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 29060
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aC+106803, b+32)
	a = m.M
	goto l
b:
	df = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[127])))
	dh = m.Env.PyObject_HasAttrWithError(m, ak, dg)
	a = m.M
	switch dh + 1 {
	case 0:
		be = 53
		goto B
	case 1:
		goto al
	default:
	}
	di = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[127])))
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bs == 0 {
		goto am
	}
	dk = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, ak, br)
	a = m.M
	c = dk
an:
	if c != 0 {
		goto ao
	}
	be = 54
B:
	cP = m.G1
	Fn9722(m, cP+59664, be, cP+3039)
	a = m.M
	o = 0
	g = b
g:
	az = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if az == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aA == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aB == 0 {
		ae = o
		af = g
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cU {
		ae = o
		af = g
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cV
	if cV != 0 {
		ae = o
		af = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ae = o
	af = g
	goto f
w:
	switch l2 + -2 {
	case 0:
		aM = aG
		goto C
	case 1:
		goto ap
	default:
		goto ag
	}
x:
	c5 = m.G1
	c6 = Fn9824(m, l3, l1+l2<<2, b+96, b+64, l2, aH, c5+59669)
	a = m.M
	if c6 < 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj != 0 {
		ah = bj
		goto aq
	}
	c7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[128])))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = ag
aq:
	if 1 < uint32(l2) {
		t = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c8 == 0 {
		cW = l2
		goto A
	}
	aL = l2 + 1
	if aL == 2 {
		t = ah
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if c9 == 0 {
		cW = aL
		goto A
	}
	t = ah
	goto b
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto x
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto y
af:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto z
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aM != 0 {
		t = aM
		goto b
	}
	da = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	t = aj
	goto b
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aM = ai
	goto C
ah:
	bp = D + 8377
	goto ai
aj:
	bq = 2
	goto ak
q:
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		o = ac
		g = ad
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		o = ac
		g = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = ac
	g = ad
	goto g
h:
	if Y == 0 {
		o = Z
		g = aa
		goto g
	}
	ab = Y
	ac = Z
	ad = aa
	goto q
D:
	if 1073741823 < bc {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	cM = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM
	if cM != 0 {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	Y = aw
	Z = ax
	aa = ay
	goto h
E:
	eA = *(*int32)(unsafe.Add(a, uint32(bb)))
	aw = cK
	ax = 0
	ay = cL
	bc = eA
	bd = bb
	goto D
i:
	if s == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cJ = m.G1
	Fn9722(m, cJ+59664, av, cJ+3039)
	a = m.M
	if X != 0 {
		cK = V
		cL = W
		bb = X
		goto E
	}
	ab = V
	ac = 0
	ad = W
	goto q
s:
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = P
	av = Q
	s = R
	W = S
	X = T
	goto i
c:
	if B == 0 {
		V = x
		av = y
		s = z
		W = b
		X = A
		goto i
	}
	P = x
	Q = y
	R = z
	S = b
	T = A
	U = B
	goto s
F:
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	if O == 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cD {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	if cE != 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = I
	y = J
	z = K
	A = L
	B = N
	goto c
t:
	if at <= 1073741823 {
		goto az
	}
	Y = as
	Z = w
	aa = b
	goto h
H:
	if a9 == 0 {
		x = a5
		y = a6
		z = a7
		A = a8
		B = ba
		goto c
	}
	I = a5
	J = a6
	K = a7
	L = a8
	au = a9
	N = ba
	O = 0
	goto F
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G33
	if aX != d1 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		h = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	h = c
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G33
	if aZ != ed {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		l = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	l = d
J:
	a0 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	es = *(*int32)(unsafe.Add(a, uint32(h)+8))
	et = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = 25
	ce = 31
	cf = 2
	cg = 7
	v = Fn9834(m, b+96, 5, es+et+54, cc<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg|(cb<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cb)>>(uint(cf)%32))&cg))
	a = m.M
	if v != 0 {
		goto aE
	}
	a1 = 58
	a2 = 0
	a3 = l
	a4 = h
K:
	I = f
	J = a1
	K = a2
	L = c
	au = f
	N = a3
	O = a4
	goto F
L:
	b6 = m.G1
	Fn9722(m, b6+59664, b5, b6+3039)
	a = m.M
	cK = 0
	cL = b
	bb = c
	goto E
d:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[132])))
	b4 = 0
	f = Fn9719(m, d0, b4, b4)
	a = m.M
	if f != 0 {
		goto aA
	}
	b5 = 56
	goto L
M:
	b5 = 55
	goto L
a:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	as = n
	at = dY
	w = c
	goto t
N:
	if b3 != 0 {
		goto d
	}
	n = 0
	goto a
j:
	b3 = int32(uint32(ao) >> 31)
	goto N
u:
	if H == 0 {
		n = p
		goto a
	}
	if E&2 != 0 {
		goto aF
	}
	b2 = H
aG:
	ao = b2
	goto j
v:
	bJ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = Fn9834(m, b+80, 3, dS+58, bK<<25>>31+int32(uint32(bK)>>2)&7)
	a = m.M
	if u != 0 {
		goto aH
	}
	P = e
	Q = 65
	R = k
	S = b
	T = 0
	U = e
	goto s
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = dO - dP
	goto u
al:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[132])))
	bF = 0
	e = Fn9719(m, dB, bF, bF)
	a = m.M
	if e != 0 {
		goto aJ
	}
	be = 63
	goto B
am:
	dl = m.Env.PyObject_GetAttr(m, ak, br)
	a = m.M
	c = dl
	goto an
ao:
	dm = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[134])))
	dn = m.G5
	if i == dn {
		goto O
	}
	p = 0
	if c == i {
		n = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G25
	if bt != do {
		goto aK
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(aP) {
		goto aL
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.F64_lt(C, base.F64_convert_i32_s(dp*(1-aP&3))) == 0 {
		n = p
		goto a
	}
	goto d
k:
	if G < 0 {
		goto M
	}
	b3 = G
	goto N
O:
	dy = m.Env.PyObject_RichCompare(m, c, i, int32(0))
	a = m.M
	dz = Fn9833(m, dy)
	a = m.M
	G = dz
	goto k
aK:
	dv = m.G27
	if bt != dv {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E != aQ {
		goto aM
	}
	F = int32(uint32(E) >> 3)
aN:
	if F == 0 {
		n = p
		goto a
	}
	if F == 1 {
		goto aI
	}
	bD = F<<2 + 8
	aS = F
	aT = c + bD
	aU = i + bD
aO:
	dw = *(*int32)(unsafe.Add(a, uint32(aT)))
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dw - dx
	if uint32(aS) < 2 {
		H = aV
		goto u
	}
	bE = -4
	if aV == 0 {
		aS = aS + -1
		aT = aT + bE
		aU = aU + bE
		goto aO
	}
	H = aV
	goto u
aL:
	if uint64(base.I64_reinterpret_f64(C)<<1) < 18437736874454810624 {
		goto aP
	}
	if base.F64_lt(C, float64(0)) != 0 {
		goto d
	}
	n = p
	goto a
aP:
	bu = aP & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(bu) {
		n = p
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto d
	}
aR:
	bv = 0
	j = m.Env.PyObject_RichCompare(m, c, i, bv)
	a = m.M
	if j == bv {
		goto M
	}
	dq = m.G26
	if j == dq {
		goto P
	}
	dr = m.G14
	if j == dr {
		goto P
	}
	ds = m.G5
	if j != ds {
		goto aS
	}
P:
	dt = m.G26
	al = base.B2i32(j == dt)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		G = al
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		G = al
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	G = al
	goto k
aQ:
	if bu == 0 {
		goto d
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) != 0 {
		n = p
		goto a
	}
	goto aR
aS:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = du
	goto aT
aM:
	by = 3
	aR = E & by
	bz = aQ & by
	if !(uint32(aR) <= uint32(bz)) {
		ao = -1
		goto j
	}
	if !(uint32(bz) <= uint32(aR)) {
		ao = 1
		goto j
	}
	bA = 3
	bB = int32(uint32(E) >> (uint(bA) % 32))
	bC = (bB - int32(uint32(aQ)>>(uint(bA)%32))) * (1 - aR)
	if bC != 0 {
		ao = bC
		goto j
	}
	F = bB
	goto aN
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aU:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = m.G33
	if aW != dC {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		k = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	k = d
	goto v
aV:
	dD = m.G27
	if aW != dD {
		goto aW
	}
	dE = m.G27
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = dG
Q:
	if am != 0 {
		k = am
		goto v
	}
	bI = 0
	P = e
	Q = 66
	R = bI
	S = b
	T = bI
	U = e
	goto s
aW:
	dH = m.G25
	if aW == dH {
		dI = m.G25
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
		dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = dK
		goto Q
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[135])))
	dN = m.Env.PyObject_Format(m, d, dM)
	a = m.M
	am = dN
	goto Q
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	dT = m.G36
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[136])))
	if q != 0 {
		goto aX
	}
	bV = u
	bW = e
aY:
	bX = 0
	a5 = e
	a6 = 65
	a7 = bX
	a8 = bX
	a9 = bV
	ba = bW
	goto H
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		ab = e
		ac = d
		ad = b
		goto q
	}
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	as = e
	at = b1
	w = d
	goto t
aX:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bN + 1
a0:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[137])))
	an = m.Env.PyObject_VectorcallMethod(m, dX, b+96, int32(-2147483645), q)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if an != 0 {
		goto aZ
	}
	bU = 0
	bV = bU
	bW = bU
	goto aY
aF:
	b2 = 0 - H
	goto aG
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	eu = m.G36
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	ew = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[136])))
	if r != 0 {
		goto a1
	}
	ct = v
	cu = f
a2:
	a5 = f
	a6 = 58
	a7 = ct
	a8 = c
	a9 = cu
	ba = 0
	goto H
aC:
	d2 = m.G27
	if aX != d2 {
		goto a3
	}
	d3 = m.G27
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = d5
Y:
	if ap != 0 {
		h = ap
		goto I
	}
	aY = 0
	a1 = 58
	a2 = aY
	a3 = aY
	a4 = aY
	goto K
a3:
	d6 = m.G25
	if aX == d6 {
		d7 = m.G25
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ap = d9
		goto Y
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[135])))
	ec = m.Env.PyObject_Format(m, c, eb)
	a = m.M
	ap = ec
	goto Y
aD:
	ee = m.G27
	if aZ != ee {
		goto a4
	}
	ef = m.G27
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aq = eh
Z:
	if aq != 0 {
		l = aq
		goto J
	}
	ca = 0
	a1 = 59
	a2 = ca
	a3 = ca
	a4 = h
	goto K
a4:
	ei = m.G25
	if aZ == ei {
		ej = m.G25
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aq = el
		goto Z
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[135])))
	eo = m.Env.PyObject_Format(m, d, en)
	a = m.M
	aq = eo
	goto Z
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cx + 1
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	as = f
	at = ez
	w = d
	goto t
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cl + 1
a7:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[137])))
	ar = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), r)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if ar != 0 {
		goto a5
	}
	cs = 0
	ct = cs
	cu = cs
	goto a2
az:
	cA = at + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	aw = as
	ax = w
	ay = b
	bc = cA
	bd = w
	goto D
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, c, ar, cu, ab, ac, as, ad, at, ae, cv, cw, au, cx, J, av int32
	var af, cy, K, cz, cA, cB, L, aw, ax, N, ay, ag, ah, az, cC, O int32
	var aA, d, b, aB, cD, aC, cE, aD, cF, A, cG, aE, aF, aG, cH, cI int32
	var cJ, P, aH, aI, aJ, cK, B, aK, aL, aM, cL, cM, aN, cN, aO, cO int32
	var cP, i, cQ, G, cR, cS, ai, cT, cU, cV, aP, s, cW, cX, cY, cZ int32
	var c0, aj, aQ, aR, aS, c1, H, aT, aU, c2, ak, aV, c3, c4, c5, aW int32
	var c6, aX, c7, c8, l, c9, da, db, dc, aY, aZ, a0, a1, a2, a3, dd int32
	var de, a4, a5, a6, df, a7, dg, a8, dh, di, C, al, a9, ba, dj, dk int32
	var dl, bb, dm, bc, dn, bd, do, dp, u, be, bf, bg, bh, dq, bi, dr int32
	var bj, ds, dt, am, bk, bl, e, du, bm, dv, bn, dw, dx, n, bo, bp int32
	var dy, dz, f, bq, an, br, bs, bt, dA, dB, dC, dD, bu, bv, dE, dF int32
	var dG, dH, bw, bx, by, bz, dI, dJ, Q, bA, bB, bC, bD, dK, bE, dL int32
	var bF, dM, dN, D, bG, bH, dO, dP, bI, dQ, bJ, dR, dS, t, bK, ao int32
	var bL, E, v, bM, bN, bO, bP, dT, bQ, dU, bR, dV, dW, bS, bT, bU int32
	var dX, bV, dY, bW, dZ, d0, o, d1, d2, d3, d4, bX, bY, bZ, b0, b1 int32
	var b2, d5, d6, R, b3, b4, b5, b6, b7, b8, b9, S, T, ca, cb, q int32
	var r, cc, U, V, W, F, w, x, y, z, cd, ce, cf, cg, ch, ci int32
	var cj, ck, h, g, j, cl, d7, X, ap, Y, aq, cm, k, p, cn, co int32
	var Z, cp, cq, aa, cr, cs, I int32
	var d8 int64
	_, _, _ = cB, cG, cJ
	ct = m.G0
	c = ct - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	if l3 == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto l
	}
	if ab == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 98373
	cG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aE = A + 7696
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	if l2 < 1 {
		goto ab
	}
	aF = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	if l2 < 1 {
		goto ad
	}
	aG = A + 29060
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, A+106803, c)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	aJ = m.G1
	Fn10050(m, aJ+98348, 705, aJ+1036)
	a = m.M
	I = 0
f:
	m.G0 = c + 80
	return I
t:
	aK = 709
	if B == 0 {
		q = d
		r = aK
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	cL = m.G5
	if B == cL {
		goto af
	}
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[143])))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == 0 {
		goto ag
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	i = cO
ah:
	if i == 0 {
		q = d
		r = aK
		goto b
	}
	cQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[144])))
	cR = m.G5
	if G != cR {
		goto ai
	}
	cS = m.G5
	if i != cS {
		goto g
	}
	H = 1
h:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if H == 0 {
		goto aj
	}
af:
	c2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[142])))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		k = ak
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[142])))
	k = c4
	p = d
c:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa == 0 {
		I = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		I = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		I = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = k
	goto f
ak:
	cK = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	B = cK
	goto t
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
al:
	cD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[141])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aD == 0 {
		goto ak
	}
	cF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	B = cF
	goto t
q:
	switch l2 + -1 {
	case 0:
		ag = 0
		goto x
	case 1:
		goto am
	default:
		goto Y
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
r:
	ae = 0
	cv = m.G1
	cw = Fn10151(m, l3, l1+l2<<2, c+56, ae, c+72, l2, ab, cv+98373, ae)
	a = m.M
	if cw < ae {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au != 0 {
		af = au
		goto an
	}
	cx = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[140])))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	af = J
an:
	if l2 != 0 {
		d = af
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cy != 0 {
		d = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 98373
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 107423
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+106803, c+32)
	a = m.M
	goto l
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	goto r
X:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	goto s
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	if ag != 0 {
		d = ag
		goto i
	}
	cC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[140])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	d = O
	goto i
am:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	ag = N
	goto x
Z:
	aE = A + 8377
	goto aa
ab:
	aF = 1
	goto ac
ad:
	aG = A + 107423
	goto ae
y:
	if 1073741823 < ap {
		k = X
		p = Y
		goto c
	}
	cm = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		k = X
		p = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = X
	p = Y
	goto c
a:
	cl = m.G1
	Fn10050(m, cl+98348, j, cl+1036)
	a = m.M
	if g != 0 {
		goto au
	}
	k = 0
	p = h
	goto c
z:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	h = ch
	g = ci
	j = ck
	goto a
j:
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if y == 0 {
		h = w
		g = x
		j = z
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		h = w
		g = x
		j = z
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		h = w
		g = x
		j = z
		goto a
	}
	ch = w
	ci = x
	cj = y
	ck = z
	goto z
k:
	F = U
	w = d
	x = V
	y = 0
	z = W
	goto j
b:
	cc = m.G1
	Fn10050(m, cc+98348, r, cc+1036)
	a = m.M
	k = 0
	p = q
	goto c
aj:
	c5 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[145])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aX == 0 {
		goto av
	}
	c7 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	l = c7
aw:
	if l != 0 {
		goto ax
	}
	q = d
	r = 711
	goto b
ag:
	cP = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	i = cP
	goto ah
ay:
	c1 = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(c1 != 0)
	goto h
g:
	aP = 709
	s = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if s != 0 {
		goto az
	}
	U = i
	V = 0
	W = aP
	goto k
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G25
	if ai == cT {
		goto g
	}
	cU = m.G27
	if ai != cU {
		goto aA
	}
	if i != G {
		goto g
	}
	H = 1
	goto h
aA:
	cV = m.G33
	if ai != cV {
		goto g
	}
	if i != G {
		goto ay
	}
	H = 1
	goto h
az:
	cW = m.G26
	if s == cW {
		goto B
	}
	cX = m.G14
	if s == cX {
		goto B
	}
	cY = m.G5
	if s != cY {
		goto aB
	}
B:
	cZ = m.G26
	aj = base.B2i32(s == cZ)
aC:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aS = 0
	if aj < aS {
		U = i
		V = aS
		W = aP
		goto k
	}
	H = aj
	goto h
aB:
	c0 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aj = c0
	goto aC
av:
	c8 = m.Env.PyObject_GetAttr(m, b, aW)
	a = m.M
	l = c8
	goto aw
ax:
	c9 = m.G26
	if l == c9 {
		goto D
	}
	da = m.G14
	if l == da {
		goto D
	}
	db = m.G5
	if l != db {
		goto aD
	}
D:
	dc = m.G26
	a0 = base.B2i32(l == dc)
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a0 == 0 {
		goto aF
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	a4 = m.Env.PyObject_VectorcallMethod(m, de, c+56, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if a4 != 0 {
		k = a4
		p = d
		goto c
	}
	q = d
	r = 712
	goto b
aD:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aE
	}
	U = l
	V = aY
	W = 711
	goto k
aF:
	df = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[147])))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a8 == 0 {
		goto aH
	}
	dh = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	C = dh
aI:
	al = 713
	if C == 0 {
		q = d
		r = al
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	dj = m.G5
	if C == dj {
		e = d
		goto o
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[148])))
	bb = Fn10182(m, d, dl)
	a = m.M
	if bb < 0 {
		q = d
		r = al
		goto b
	}
	if bb != 0 {
		goto H
	}
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bd == 0 {
		goto aJ
	}
	do = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	u = do
aK:
	if u == 0 {
		q = d
		r = al
		goto b
	}
	be = 0
	bf = Fn10204(m, d, u)
	a = m.M
	if be <= bf {
		goto aL
	}
	U = u
	V = be
	W = 713
	goto k
aH:
	di = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	C = di
	goto aI
o:
	du = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[141])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bn == 0 {
		goto aM
	}
	dw = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	n = dw
aN:
	bo = 715
	if n == 0 {
		q = e
		r = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto p
	}
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		bs = an
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto p
	}
	bs = br
aP:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == 0 {
		q = e
		r = bo
		goto b
	}
	dA = m.G26
	if f == dA {
		goto I
	}
	dB = m.G14
	if f == dB {
		goto I
	}
	dC = m.G5
	if f != dC {
		goto aQ
	}
I:
	dD = m.G26
	bv = base.B2i32(f == dD)
aR:
	if bv != 0 {
		goto J
	}
	dE = m.G26
	if e == dE {
		goto K
	}
	dF = m.G14
	if e == dF {
		goto K
	}
	dG = m.G5
	if e != dG {
		goto aS
	}
K:
	dH = m.G26
	bx = base.B2i32(e == dH)
aT:
	if bx == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 1
aU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, dJ, c+56, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if Q != 0 {
		goto aV
	}
	h = e
	g = f
	j = 717
	goto a
H:
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[147])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bj == 0 {
		goto aW
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, b, bi)
	a = m.M
	am = ds
aX:
	if am != 0 {
		goto aY
	}
	q = d
	r = 714
	goto b
aJ:
	dp = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	u = dp
	goto aK
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bf == 0 {
		e = d
		goto o
	}
	goto H
aW:
	dt = m.Env.PyObject_GetAttr(m, b, bi)
	a = m.M
	am = dt
	goto aX
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e = am
	goto o
aM:
	dx = m.Env.PyObject_GetAttr(m, b, bm)
	a = m.M
	n = dx
	goto aN
aQ:
	bu = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aR
	}
	h = e
	g = f
	j = 716
	goto a
O:
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		h = e
		g = f
		j = T
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		h = e
		g = f
		j = T
		goto a
	}
	ch = e
	ci = f
	cj = S
	ck = T
	goto z
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 <= 1073741823 {
		goto aZ
	}
	k = f
	p = e
	goto c
P:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto d
J:
	dK = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[147])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bF == 0 {
		goto a0
	}
	dM = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, bE)
	a = m.M
	D = dM
a1:
	if D != 0 {
		goto a2
	}
	h = e
	g = f
	j = 718
	goto a
aS:
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aT
	}
	h = e
	g = f
	j = 716
	goto a
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD == 0 {
		b7 = Q
		goto P
	}
	goto d
a0:
	dN = m.Env.PyObject_GetAttr(m, b, bE)
	a = m.M
	D = dN
	goto a1
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	dO = m.G5
	if D == dO {
		goto d
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[147])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bJ == 0 {
		goto a3
	}
	dR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	t = dR
a4:
	if t != 0 {
		goto a5
	}
	h = e
	g = f
	j = 719
	goto a
a3:
	dS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	t = dS
	goto a4
a5:
	bK = 0
	ao = 719
	bL = m.Env.PyObject_Size(m, f)
	a = m.M
	if bL == -1 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	E = m.Env.PyLong_FromSsize_t(m, bL)
	a = m.M
	if E == 0 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	v = Fn10205(m, t, E, 1)
	a = m.M
	if v == 0 {
		F = t
		w = e
		x = f
		y = E
		z = ao
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	dT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[147])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bR == 0 {
		goto a6
	}
	dV = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, v)
	a = m.M
	bS = dV
a7:
	if 0 <= bS {
		goto a8
	}
	S = v
	T = 719
	goto O
a6:
	dW = m.Env.PyObject_SetAttr(m, b, bQ, v)
	a = m.M
	bS = dW
	goto a7
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[147])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bW == 0 {
		goto a9
	}
	dZ = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	o = dZ
ba:
	if o != 0 {
		goto bb
	}
	h = e
	g = f
	j = 720
	goto a
a9:
	d0 = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	o = d0
	goto ba
bb:
	d1 = m.G26
	if o == d1 {
		goto U
	}
	d2 = m.G14
	if o == d2 {
		goto U
	}
	d3 = m.G5
	if o != d3 {
		goto bc
	}
U:
	d4 = m.G26
	bY = base.B2i32(o == d4)
bd:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if bY != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b1 + 1
be:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	R = m.Env.PyObject_VectorcallMethod(m, d6, c+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if R != 0 {
		goto bf
	}
	h = e
	g = f
	j = 721
	goto a
bc:
	bX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bX {
		bY = bX
		goto bd
	}
	S = o
	T = 720
	goto O
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto d
	}
	b7 = R
	goto P
aZ:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	X = f
	ap = b9
	Y = e
	aq = f
	goto y
au:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	X = 0
	ap = d7
	Y = h
	aq = g
	goto y
}
func Fn11093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, df, b, dg, aM, aN, a8, aO, dh, di, z, ak, dj, dk, dl, al int32
	var a9, aP, ba, dm, aQ, dn, J, bb, am, do, dp, dq, bc, bd, be, dr int32
	var ds, dt, bf, p, du, bg, dv, bh, dw, dx, n, an, bi, bj, bk, dy int32
	var dz, f, bl, aR, bm, bn, bo, bp, dA, dB, bq, br, ao, bs, dC, bt int32
	var aS, bu, bv, K, dD, dE, dF, dG, bw, bx, by, dH, dI, dJ, ap, bz int32
	var aT, bA, aU, bB, bC, L, N, bD, bE, h, bF, bG, bH, dK, aV, A int32
	var O, bI, dL, dM, bJ, bK, bL, bM, bN, bO, c, d, aW, bP, aq, dN int32
	var P, dO, dP, aX, dQ, dR, dS, dT, bQ, bR, q, dU, dV, dW, dX, dY int32
	var aY, bS, bT, bU, dZ, d0, Q, d1, d2, aZ, d3, d4, d5, bV, r, d6 int32
	var d7, d8, d9, ea, a0, bW, bX, eb, R, bY, bZ, b0, b1, b2, b3, b4 int32
	var S, b5, b6, b7, ec, ed, e, b8, b9, ca, ee, ef, cb, cc, ar, cd int32
	var eg, a1, as, ce, eh, cf, a2, cg, ch, T, ei, ej, ek, el, ci, cj int32
	var ck, em, en, eo, at, cl, au, cm, a3, cn, a4, co, cp, cq, U, V int32
	var W, cr, cs, g, ct, cu, ep, eq, av, B, cv, er, F, es, X, et int32
	var eu, cw, cx, cy, cz, cA, cB, G, o, H, cC, cD, aw, a5, a6, ax int32
	var cE, cF, ev, ew, ex, ey, ez, ay, cG, az, aA, aB, aC, Y, aD, aE int32
	var cH, cI, aF, aG, aH, aI, aJ, aK, cJ, cK, i, j, k, l, cL, cM int32
	var cN, cO, cP, eA, cQ, cR, eB, eC, eD, cS, s, t, u, v, w, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, C, D, I, c1, x, Z, aa, E, ab int32
	var ac, ad, c2, c3, ae, af, ag, ah, ai, c4, c5, c6, c7, c8, c9, da int32
	var db, y, aL, dc, dd, de, aj int32
	var eE int64
	_, _, _, _, _, _, _, _ = dl, dq, dG, dJ, el, eo, ez, eD
	a7 = 0
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	dg = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == a7 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 51763
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 107423
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, am+106803, b+96)
	a = m.M
b:
	de = m.G1
	Fn10762(m, de+51727, 1049, de+3421)
	a = m.M
	aj = 0
g:
	m.G0 = b + 160
	return aj
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == 0 {
		aj = y
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dc {
		aj = y
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dd
	if dd != 0 {
		aj = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aj = y
	goto g
A:
	if ae == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if ah == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if ai == 0 {
		y = af
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		y = af
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		y = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = af
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ae = Z
	af = ad
	ag = ab
	ah = ac
	ai = aa
	goto A
c:
	c1 = m.G1
	Fn10762(m, c1+51727, I, c1+3421)
	a = m.M
	x = 0
	if D == x {
		ae = C
		af = x
		ag = x
		ah = x
		ai = x
		goto A
	}
	Z = C
	aa = x
	E = D
	ab = x
	ac = x
	ad = x
	goto f
C:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	C = cX
	D = cZ
	I = c0
	goto c
d:
	if w == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if t == 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		C = s
		D = u
		I = v
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cX = s
	cY = t
	cZ = u
	c0 = v
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	eA = Fn10959(m)
	a = m.M
	if eA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	cQ = m.G1
	if A != 0 {
		goto ae
	}
	cR = 29060
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + cR
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cQ+55889, b+80)
	a = m.M
ad:
	cS = 0
	s = cS
	t = cS
	u = 0
	v = 1060
	w = A
	goto d
a:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		C = i
		D = k
		I = l
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		C = i
		D = k
		I = l
		goto c
	}
	cX = i
	cY = j
	cZ = k
	c0 = l
	goto C
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cJ {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cK
	if cK != 0 {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aF
	t = aH
	u = aI
	v = aJ
	w = aK
	goto d
s:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if aA == 0 {
		s = az
		t = aB
		u = aC
		v = aD
		w = aE
		goto d
	}
	aF = az
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	goto F
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
ag:
	b7 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ed, b+152, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if e == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G13
	if ca == ee {
		goto ai
	}
	ef = m.G11
	if ca != ef {
		goto aj
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 3 {
		T = cb
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		a1 = cc
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd + 1
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = eg
ak:
	as = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ce {
		cf = a1
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ce + 1
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = eh
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cg <= 1073741823 {
		a4 = a2
		co = ar
		cp = cg
		cq = as
		goto J
	}
	U = a2
	V = ar
	W = as
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		G = U
		o = V
		H = W
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs == 0 {
		cy = U
		cz = e
		cA = V
		cB = W
		goto L
	}
	G = U
	o = V
	H = W
i:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if cC <= 1073741823 {
		goto am
	}
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
j:
	if 1073741823 < S {
		goto h
	}
	b5 = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
M:
	if bU != 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dZ
	goto j
k:
	bR = 1061
	q = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if q != 0 {
		goto ao
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
t:
	bQ = m.G1
	Fn10762(m, bQ+51727, 1060, bQ+3421)
	a = m.M
	y = 0
	goto e
u:
	du = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[154])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bh == 0 {
		goto ap
	}
	dw = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, p, bg)
	a = m.M
	n = dw
aq:
	if n != 0 {
		goto ar
	}
	an = 0
	aF = an
	aG = p
	aH = an
	aI = an
	aJ = 1060
	aK = an
	goto F
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto at
	}
	dr = m.G20
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bf = Fn10769(m, aQ)
	a = m.M
	if bf == 0 {
		goto t
	}
	p = bf
	goto u
au:
	if z == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
v:
	ba = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[152])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
	dn = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aQ, dn)
	a = m.M
	if J == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		p = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	p = J
	goto u
y:
	if l2 != 1 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	aP = al
	goto v
z:
	aO = 0
	dh = m.G1
	di = Fn10951(m, l3, l1+l2<<2, b+152, aO, b+148, l2, aM, dh+51763, aO)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if di < aO {
		goto au
	}
	if l2 != 0 {
		aP = z
		goto v
	}
	if z != 0 {
		aP = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak + 51763
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak + 107423
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ak+106803, b+128)
	a = m.M
	goto b
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	goto z
ap:
	dx = m.Env.PyObject_GetAttr(m, p, bg)
	a = m.M
	n = dx
	goto aq
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, b+152, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto w
	}
	aR = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		bn = aR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm
ay:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = m.G13
	if bp == dA {
		goto az
	}
	dB = m.G11
	if bp != dB {
		goto aA
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq != 2 {
		K = bq
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		bt = br
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = dC
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bu <= 1073741823 {
		aU = aS
		bB = bu
		bC = ao
		goto P
	}
	L = aS
	N = ao
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		c = L
		d = N
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE == 0 {
		bM = L
		bN = f
		bO = N
		goto R
	}
	c = L
	d = N
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		aq = aW
		goto aC
	}
	bP = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	aq = bP
aC:
	dN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[158])))
	dO = m.G5
	if P != dO {
		goto aD
	}
	dP = m.G5
	if c != dP {
		goto k
	}
	S = aq
	goto j
R:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	c = bM
	d = bO
	goto l
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	A = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A != 0 {
		goto aF
	}
	cN = 0
	goto D
T:
	bF = 0
	i = bF
	j = f
	k = bF
	l = 1060
	goto a
aA:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto T
P:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
	L = aU
	N = bC
	goto Q
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bA {
		L = aT
		N = ap
		goto Q
	}
	aU = aT
	bB = bA
	bC = ap
	goto P
O:
	if K < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	dD = m.G1
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+106887, b+48)
	a = m.M
	goto T
az:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bv == 2 {
		goto aG
	}
	K = bv
	goto O
aI:
	bw = 0
	if K < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bx = m.G1
	if K == 1 {
		goto aK
	}
	by = 29060
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bx+55889, b+64)
	a = m.M
aJ:
	i = 0
	j = f
	k = bw
	l = 1060
	goto a
aK:
	by = 107423
	goto aL
aF:
	O = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if O == 0 {
		cN = 1
		goto D
	}
	bI = 0
	dL = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dM = Fn10958(m, dL, 2)
	a = m.M
	if !(bI <= dM) {
		bJ = 0
		az = bJ
		aA = h
		aB = bJ
		aC = bI
		Y = O
		aD = 1060
		aE = A
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = O
		d = A
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = O
		d = A
		goto l
	}
	bM = O
	bN = h
	bO = A
	goto R
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G25
	if aX == dQ {
		goto k
	}
	dR = m.G27
	if aX != dR {
		goto aM
	}
	if c == P {
		S = aq
		goto j
	}
	goto k
aM:
	dS = m.G33
	if aX != dS {
		goto k
	}
	if c == P {
		S = aq
		goto j
	}
	dT = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	bU = base.B2i32(dT == 0)
	goto M
ao:
	dU = m.G26
	if q == dU {
		goto U
	}
	dV = m.G14
	if q == dV {
		goto U
	}
	dW = m.G5
	if q != dW {
		goto aN
	}
U:
	dX = m.G26
	aY = base.B2i32(q == dX)
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if 0 <= aY {
		bU = aY
		goto M
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
aN:
	dY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aY = dY
	goto aO
an:
	d0 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[159])))
	d1 = m.G5
	if Q != d1 {
		goto aP
	}
	d2 = m.G5
	if c != d2 {
		goto m
	}
	R = 0
n:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if R == 0 {
		goto h
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto aQ
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
aQ:
	b4 = 0
	Z = c
	aa = b4
	E = d
	ab = 0
	ac = b4
	ad = b3
	goto f
aR:
	eb = m.Env.PyUnicode_Equal(m, c, Q)
	a = m.M
	R = base.B2i32(eb == 0)
	goto n
m:
	bV = 1061
	r = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	if r != 0 {
		goto aS
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G25
	if aZ == d3 {
		goto m
	}
	d4 = m.G27
	if aZ != d4 {
		goto aT
	}
	if c != Q {
		goto m
	}
	R = 0
	goto n
aT:
	d5 = m.G33
	if aZ != d5 {
		goto m
	}
	if c != Q {
		goto aR
	}
	R = 0
	goto n
aS:
	d6 = m.G26
	if r == d6 {
		goto X
	}
	d7 = m.G14
	if r == d7 {
		goto X
	}
	d8 = m.G5
	if r != d8 {
		goto aU
	}
X:
	d9 = m.G26
	a0 = base.B2i32(r == d9)
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if 0 <= a0 {
		R = a0
		goto n
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aU:
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a0 = ea
	goto aV
x:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	ev = Fn10959(m)
	a = m.M
	if ev != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	ew = m.G1
	ex = m.G34
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ew+55889, b+32)
	a = m.M
aW:
	ay = 0
	cG = 1063
	if B == ay {
		s = c
		t = ay
		u = d
		v = cG
		w = ax
		goto d
	}
	az = c
	aA = ay
	aB = ay
	aC = d
	Y = B
	aD = cG
	aE = ax
	goto s
ah:
	cD = m.G1
	Fn10762(m, cD+51727, 1063, cD+3421)
	a = m.M
	aw = 0
	Z = c
	aa = aw
	E = d
	ab = aw
	ac = aw
	ad = aw
	goto f
L:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	G = cy
	o = cA
	H = cB
	goto i
aj:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto aX
	}
	i = c
	j = e
	k = d
	l = 1063
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cp + 1
	U = a4
	V = co
	W = cq
	goto K
aY:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
aZ:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cm + 1
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= cn {
		U = a3
		V = at
		W = au
		goto K
	}
	a4 = a3
	co = at
	cp = cn
	cq = au
	goto J
I:
	if T < 4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ei = m.G1
	ej = m.G34
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+106887, b)
	a = m.M
	i = c
	j = e
	k = d
	l = 1063
	goto a
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch == 3 {
		goto aY
	}
	T = ch
	goto I
a1:
	ci = 1063
	if T < 0 {
		i = c
		j = e
		k = d
		l = ci
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	cj = m.G1
	if T == 1 {
		goto a2
	}
	ck = 29060
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cj+55889, b+16)
	a = m.M
	i = c
	j = e
	k = d
	l = ci
	goto a
a2:
	ck = 107423
	goto a3
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(eq)+112))
	B = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if B == 0 {
		cv = 0
		a5 = ep + 29060
		a6 = cv
		ax = cv
		goto x
	}
	er = m.G1
	F = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		a5 = er + 107423
		a6 = 1
		ax = 0
		goto x
	}
	es = m.G1
	X = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		a5 = es + 29060
		a6 = 2
		ax = F
		goto x
	}
	et = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eu = Fn10958(m, et, 3)
	a = m.M
	if !(0 <= eu) {
		az = c
		aA = X
		aB = g
		aC = d
		Y = B
		aD = 1063
		aE = F
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		G = X
		o = B
		H = F
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		G = X
		o = B
		H = F
		goto i
	}
	cy = X
	cz = g
	cA = B
	cB = F
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = cC + 1
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
ae:
	cR = 107423
	goto af
}
