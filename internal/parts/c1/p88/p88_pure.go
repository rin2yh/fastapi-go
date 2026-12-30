//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p87"
	"unsafe"
)

func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 20289
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 99017
	d3 = m.G26
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aE+98397, b+48)
	a = m.M
a:
	dV = m.G1
	Fn508(m, dV+20285, 977, dV+2099)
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
	n = Fn492(m, ak, bU, bV, bW)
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
	ed = m.G22
	if b1 == ed {
		goto ai
	}
	ee = m.G16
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
	ei = m.G22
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
	en = m.G16
	if ci == en {
		goto ao
	}
	eo = m.G22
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
	s = Fn492(m, aw, c4, c3, c5)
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
	Fn508(m, dH+20285, ad, dH+2099)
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
	Fn508(m, bJ+20285, 983, bJ+2099)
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
	dZ = Fn641(m, l3, l1+l2<<2, b+112, bh, b+108, l2, bf, dY+20289, bh)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 20289
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 99017
	d0 = m.G26
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aC+98397, b+80)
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
	d8 = m.G8
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bP = Fn509(m, bj)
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
	eQ = Fn512(m)
	a = m.M
	if eQ != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	eR = m.G1
	eS = m.G39
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+49410, b+32)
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
	ek = m.G37
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn507(m, cd, el)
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
	aT = ez + 26280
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
	et = m.G39
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+98481, b)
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
	cs = 26280
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr + cs
	ew = m.G39
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cr+49410, b+16)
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
	cs = 99017
	goto aR
aK:
	eB = m.G1
	cF = 0
	A = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		aS = 1
		aT = eB + 99017
		ax = 0
		ay = cF
		goto i
	}
	eC = m.G1
	aa = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aa == 0 {
		aS = 2
		aT = eC + 26280
		ax = A
		ay = cF
		goto i
	}
	eD = m.G1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if au == 0 {
		aS = 3
		aT = eD + 26280
		ax = A
		ay = aa
		goto i
	}
	eE = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eF = Fn639(m, eE, 4)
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
	eJ = m.G8
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cX, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cY = Fn509(m, bx)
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
func Fn1381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	es = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 64294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 99017
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ab+98397, b+16)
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
	Fn1009(m, aY+64267, 2847, aY+2354)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
X:
	dp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[7])))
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
	dt = m.G33
	if f == dt {
		goto w
	}
	du = m.G34
	if f == du {
		goto w
	}
	dv = m.G5
	if f != dv {
		goto aa
	}
w:
	dw = m.G33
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
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[10])))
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
	Fn1009(m, cR+64267, F, cR+2354)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT + 64294
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	dm = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aT+88246, b+48)
	a = m.M
	goto c
U:
	aC = 0
	de = m.G1
	df = Fn1155(m, l3, aR, b+96, aC, b+88, l2, aa, de+64294, aC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 64294
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 99017
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+98397, b+64)
	a = m.M
	goto c
v:
	if l2 != 1 {
		goto W
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 64294
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G26
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aB+88246, b)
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
	c6 = Fn1155(m, l3, aR, b+96, aA, b+88, l2, aa, c5+64294, aA)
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
	Fn1009(m, cS+64267, s, cS+2354)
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
	cn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[11])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[12])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[11])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[13])))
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
	Fn1009(m, a9+64267, 2849, a9+2354)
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
	dz = m.G8
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, a7, dA)
	a = m.M
	if dB == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a8 = Fn1012(m, aD)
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
	dK = m.G33
	if h == dK {
		goto E
	}
	dL = m.G34
	if h == dL {
		goto E
	}
	dM = m.G5
	if h != dM {
		goto aw
	}
E:
	dN = m.G33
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
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bo {
		c = aF
		goto G
	}
	br = bo
	bs = bn + 885668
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
	aG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		c = aG
		goto G
	}
	br = bq
	bs = bp + 885664
	bt = aG
	goto az
aA:
	dP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[16])))
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bu {
		bv = aH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bu + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[16])))
	bv = dR
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bv
	dT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[17])))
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
	dX = m.G33
	if i == dX {
		goto H
	}
	dY = m.G34
	if i == dY {
		goto H
	}
	dZ = m.G5
	if i != dZ {
		goto aF
	}
H:
	d0 = m.G33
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
	bD = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[8])))
	if bA == 0 {
		goto aH
	}
	d2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[18])))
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
	C = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[19])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[20])))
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
	A = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[19])))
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
	d4 = m.G8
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
	bG = Fn1012(m, aI)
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
	d9 = m.G8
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
	bJ = Fn1012(m, aJ)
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
	aw = Fn1228(m, D, E, cy)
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
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, c, ap, cs, Q, aq, aa, ar, ab, as, ct, cu, ac, at, ad, au int32
	var R, cv, cw, cx, cy, cz, av, ae, af, aw, cA, ax, ay, ag, t, u int32
	var cB, cC, cD, cE, az, b, aA, f, cF, cG, cH, cI, aB, aC, aD, aE int32
	var cJ, aF, cK, aG, cL, cM, q, aH, cN, ah, cO, E, aI, aJ, cP, cQ int32
	var cR, aK, v, aL, aM, aN, aO, cS, cT, aP, cU, aQ, cV, aR, cW, cX int32
	var w, cY, cZ, S, aS, aT, aU, aV, aW, aX, n, aY, c0, ai, c1, F int32
	var aZ, a0, c2, c3, c4, a1, k, c5, a2, c6, a3, c7, c8, h, a4, a5 int32
	var a6, c9, da, a7, a8, aj, a9, ba, bb, db, dc, bc, dd, bd, de, df int32
	var r, be, dg, ak, dh, G, bf, bg, di, dj, dk, bh, x, bi, bj, bk int32
	var bl, dl, dm, bm, bn, dn, bo, do, bp, dp, dq, y, dr, ds, T, bq int32
	var br, bs, bt, bu, bv, g, bw, bx, dt, du, s, by, bz, bA, bB, bC int32
	var dv, al, dw, H, bD, bE, dx, dy, dz, bF, bG, dA, bH, dB, bI, dC int32
	var dD, z, dE, dF, j, bJ, bK, bL, bM, bN, bO, bP, dG, dH, U, bQ int32
	var am, bR, bS, bT, bU, bV, o, bW, bX, l, dI, bY, dJ, bZ, dK, dL int32
	var i, b0, b1, b2, dM, dN, b3, b4, an, b5, b6, b7, A, B, C, b8 int32
	var b9, I, J, K, ca, cb, cc, cd, ce, d, e, cf, cg, ao, dO, D int32
	var L, N, ch, p, V, ci, cj, W, ck, cl, O, X, dP, dQ, dR, Y int32
	var cm, cn, Z, co, cp, cq, P int32
	var dS int64
	_, _ = cx, dR
	cr = m.G0
	c = cr - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ap = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cs
	dS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dS
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto t
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto u
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 64546
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 26280
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+98397, c)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Z == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cq = m.G1
	Fn1768(m, cq+64495, 413, cq+1169)
	a = m.M
	P = 0
e:
	m.G0 = c + 80
	return P
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Y == 0 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 64546
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 26280
	dP = m.G26
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, X+98397, c+32)
	a = m.M
	goto c
U:
	O = t + 2
	goto b
V:
	O = t + 3
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
W:
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cF = m.G33
	if b == cF {
		goto v
	}
	cG = m.G34
	if b == cG {
		goto v
	}
	cH = m.G5
	if b != cH {
		goto X
	}
v:
	cI = m.G33
	aC = base.B2i32(b == cI)
Y:
	if aC != 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	p = b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		P = p
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		P = p
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	P = p
	goto e
w:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto ab
	}
	ae = l2
	af = c + 72 + l2<<2
	aw = av
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if cA == 0 {
		O = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ac
	}
	ag = ax
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = c + 72 + ag<<2
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if cB == 0 {
		O = t
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cC != 0 {
		goto ae
	}
	O = t + 1
	goto b
R:
	cy = m.G1
	cz = Fn1815(m, l3, aq, c+56, c+72, l2, Q, cy+64546)
	a = m.M
	if cz < 0 {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	goto f
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	ct = m.G1
	cu = Fn1815(m, l3, aq, c+56, c+72, l2, Q, ct+64546)
	a = m.M
	if cu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto u
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cD == 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cE == 0 {
		goto V
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto ad
	}
	goto f
h:
	if 1073741823 < N {
		p = D
		goto g
	}
	ch = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = D
	goto g
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	D = cg
	L = ao
	N = dO
	goto h
a:
	cf = m.G1
	Fn1768(m, cf+64495, d, cf+1169)
	a = m.M
	cg = 0
	ao = e
	goto x
X:
	aB = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Y
	}
	d = 422
	e = b
	goto a
Z:
	cJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aG == 0 {
		goto aj
	}
	cL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	q = cL
ak:
	if q != 0 {
		goto al
	}
	d = 424
	e = b
	goto a
aa:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	D = b
	L = b
	N = aE
	goto h
aj:
	cM = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	q = cM
	goto ak
al:
	aH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[25])))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ah, cO)
	a = m.M
	if E == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		v = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 1
	v = E
y:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if q != v {
		goto an
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&16 != 0 {
		goto ao
	}
	n = b
l:
	aY = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ai, c1)
	a = m.M
	if F == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		k = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ + 1
	k = F
B:
	c5 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[27])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a3 == 0 {
		goto aq
	}
	c7 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	h = c7
ar:
	if h != 0 {
		goto as
	}
	I = k
	J = 427
	K = n
C:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		d = J
		e = K
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		d = J
		e = K
		goto a
	}
	cc = I
	cd = J
	ce = K
at:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	d = cd
	e = ce
	goto a
am:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto au
	}
	cP = m.G8
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aJ, cQ)
	a = m.M
	if cR == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aK = Fn1770(m, ah)
	a = m.M
	if aK != 0 {
		v = aK
		goto y
	}
av:
	I = q
	J = 424
	K = b
	goto C
m:
	d = 427
	e = n
	goto a
an:
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[23])))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bd == 0 {
		goto aw
	}
	de = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, f, bc)
	a = m.M
	r = de
ax:
	if r != 0 {
		goto ay
	}
	d = 428
	e = b
	goto a
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
az:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[28])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto aA
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, aQ)
	a = m.M
	w = cW
aB:
	if w != 0 {
		goto aC
	}
	I = b
	J = 426
	K = b
	goto C
aA:
	cX = m.Env.PyObject_GetAttr(m, f, aQ)
	a = m.M
	w = cX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	S = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if S == 0 {
		d = 426
		e = b
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		n = S
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		n = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = S
	goto l
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aD
	}
	c2 = m.G8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a0, c3)
	a = m.M
	if c4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a1 = Fn1770(m, ai)
	a = m.M
	if a1 == 0 {
		goto m
	}
	k = a1
	goto B
aq:
	c8 = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	h = c8
	goto ar
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	a7 = m.Env.PyObject_VectorcallMethod(m, da, c+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	aj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		ba = aj
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9
aF:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if a7 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	D = a7
	L = n
	N = db
	goto h
aw:
	df = m.Env.PyObject_GetAttr(m, f, bc)
	a = m.M
	r = df
	goto ax
ay:
	be = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ak, dh)
	a = m.M
	if G == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		x = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	x = G
G:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	bm = dm & 268435456
	if r != x {
		goto aH
	}
	if bm != 0 {
		goto aI
	}
	g = b
o:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
aJ:
	bx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, du, c+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if s != 0 {
		goto aK
	}
	d = 437
	e = g
	goto a
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		d = B
		e = C
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		d = B
		e = C
		goto a
	}
	cc = A
	cd = B
	ce = C
	goto at
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aL
	}
	di = m.G8
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bg, dj)
	a = m.M
	if dk == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bh = Fn1770(m, ak)
	a = m.M
	if bh != 0 {
		x = bh
		goto G
	}
aM:
	A = r
	B = 428
	C = b
	goto i
p:
	dI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[34])))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bZ == 0 {
		goto aN
	}
	dK = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, l, bY)
	a = m.M
	i = dK
aO:
	if i != 0 {
		goto aP
	}
	A = l
	B = 438
	C = s
	goto i
aH:
	if bm != 0 {
		goto aQ
	}
	o = b
q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		p = o
		goto g
	}
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	D = o
	L = o
	N = bX
	goto h
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aR:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aS
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, f, bo)
	a = m.M
	y = dp
aT:
	if y != 0 {
		goto aU
	}
	A = b
	B = 436
	C = b
	goto i
aS:
	dq = m.Env.PyObject_GetAttr(m, f, bo)
	a = m.M
	y = dq
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	T = m.Env.PyObject_VectorcallMethod(m, ds, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if T == 0 {
		d = 436
		e = b
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		g = T
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		g = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = T
	goto o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[24])))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[26])))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, al, dw)
	a = m.M
	if H == 0 {
		goto aV
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		l = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	l = H
	goto p
aV:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	dx = m.G8
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bE, dy)
	a = m.M
	if dz != 0 {
		goto aW
	}
	d = 438
	e = s
	goto a
N:
	bF = Fn1770(m, al)
	a = m.M
	if bF != 0 {
		l = bF
		goto p
	}
	d = 438
	e = s
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
aX:
	dA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[28])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bI == 0 {
		goto aY
	}
	dC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, f, bH)
	a = m.M
	z = dC
aZ:
	if z != 0 {
		goto a0
	}
	A = b
	B = 441
	C = b
	goto i
aY:
	dD = m.Env.PyObject_GetAttr(m, f, bH)
	a = m.M
	z = dD
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	j = m.Env.PyObject_VectorcallMethod(m, dF, c+56, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bN = 441
	if j == 0 {
		d = bN
		e = b
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
a1:
	bP = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	U = m.Env.PyObject_VectorcallMethod(m, dH, c+56, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto r
	}
	am = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		bS = am
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR
a2:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if U == 0 {
		d = bN
		e = b
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		o = U
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		o = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	o = U
	goto q
aN:
	dL = m.Env.PyObject_GetAttr(m, l, bY)
	a = m.M
	i = dL
	goto aO
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b3 = m.Env.PyObject_VectorcallMethod(m, dN, c+56, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto s
	}
	an = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		b6 = an
		goto a4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5
a4:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if b3 != 0 {
		cg = b3
		ao = s
		goto x
	}
	d = 438
	e = s
	goto a
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, c2, b, c3, aq, ar, aN, c4, c5, v, ac, c6, c7, c8, ad, aO int32
	var c, aP, aQ, c9, da, aR, h, aS, aT, ae, db, dc, dd, aU, aV, de int32
	var L, df, dg, as, dh, di, dj, aW, q, dk, dl, dm, dn, do, at, aX int32
	var aY, aZ, dp, N, a0, a1, au, dq, dr, a2, ds, a3, dt, a4, du, dv int32
	var i, dw, a5, dx, a6, av, dy, dz, aw, a7, dA, dB, dC, dD, a8, a9 int32
	var af, ba, bb, bc, bd, be, bf, dE, dF, ax, d, bg, bh, O, ag, dG int32
	var dH, dI, dJ, dK, bi, bj, bk, ay, bl, ah, bm, dL, az, dM, P, bn int32
	var bo, dN, dO, dP, bp, r, dQ, dR, aA, aB, bq, br, bs, bt, bu, B int32
	var Q, bv, bw, ai, bx, by, bz, bA, bB, bC, dS, f, bD, aC, w, bE int32
	var C, bF, e, bG, bH, dT, dU, bI, dV, dW, dX, dY, bJ, bK, bL, bM int32
	var bN, R, S, dZ, d0, j, bO, bP, bQ, bR, T, bS, d1, d2, bT, bU int32
	var bV, aj, d3, bW, d4, ak, al, aD, am, bX, an, g, U, l, k, d5 int32
	var d6, bY, d7, aE, bZ, aF, b0, aG, b1, aH, b2, b3, d8, d9, ea, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, V, u, cc, cd, eb, ec, ce, ed, aI int32
	var ee, W, cf, cg, ef, eg, eh, ch, s, ei, ej, aJ, aK, ci, cj, ck int32
	var cl, X, D, cm, cn, co, ao, cp, cq, cr, cs, ct, cu, cv, cw, E int32
	var F, G, cx, cy, Y, Z, aa, aL, cz, cA, cB, cC, cD, cE, cF, x int32
	var y, n, z, t, A, o, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, H, I, J, K, cT, cU, cV, cW, cX, cY, ap, cZ int32
	var c0, c1, ab int32
	var ek int64
	_, _, _ = c8, dd, dY
	aM = 0
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	c3 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	if l3 == aM {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 99017
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ae+98397, b+16)
	a = m.M
b:
	c1 = m.G1
	Fn3770(m, c1+13265, 417, c1+3699)
	a = m.M
	ab = 0
f:
	m.G0 = b + 96
	return ab
l:
	if K == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if J == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		ab = I
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		ab = I
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		ab = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = I
	goto f
C:
	cS = m.G1
	Fn3770(m, cS+13265, cQ, cS+3699)
	a = m.M
	H = cO
	I = 0
	J = cP
	K = cR
	goto l
a:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cO = y
	cP = z
	cQ = A
	cR = x
	goto C
E:
	cF = 0
	x = cz
	y = cA
	n = cF
	z = cB
	t = cC
	A = cD
	o = cF
	p = cE
	goto a
d:
	aL = 0
	cz = Y
	cA = aL
	cB = aL
	cC = Z
	cD = aa
	cE = aL
	goto E
F:
	Y = 0
	Z = cx
	aa = cy
	goto d
c:
	cO = E
	cP = F
	cQ = G
	cR = 0
	goto C
ag:
	de = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[37])))
	df = m.G5
	if L != df {
		goto ah
	}
	dg = m.G5
	if h != dg {
		goto g
	}
	N = 1
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if N == 0 {
		goto e
	}
	au = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	a2 = m.Env.PySequence_Contains(m, c, dr)
	a = m.M
	if au <= a2 {
		goto ai
	}
	E = 0
	F = au
	G = 422
	goto c
aj:
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ak:
	aQ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aR = 0
	h = m.Env.PyObject_VectorcallMethod(m, da, b+80, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if h != 0 {
		goto ag
	}
	E = 0
	F = aR
	G = 421
	goto c
A:
	if l2 != 1 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	c = ad
	goto s
B:
	c4 = m.G1
	c5 = Fn3867(m, l3, l1+l2<<2, b+80, b+76, l2, aq, c4+13284)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 < 0 {
		goto aj
	}
	if l2 != 0 {
		c = v
		goto s
	}
	if v != 0 {
		c = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 13284
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 99017
	c6 = m.G26
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ac+98397, b+48)
	a = m.M
	goto b
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
an:
	dp = m.Env.PyUnicode_Equal(m, h, L)
	a = m.M
	N = base.B2i32(dp != 0)
	goto h
g:
	aW = 421
	q = m.Env.PyObject_RichCompare(m, h, L, int32(2))
	a = m.M
	if q == 0 {
		cx = h
		cy = aW
		goto F
	}
	dk = m.G33
	if q == dk {
		goto I
	}
	dl = m.G34
	if q == dl {
		goto I
	}
	dm = m.G5
	if q != dm {
		goto ao
	}
I:
	dn = m.G33
	at = base.B2i32(q == dn)
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aZ = 0
	if aZ <= at {
		N = at
		goto h
	}
	Y = aZ
	Z = h
	aa = aW
	goto d
ah:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G12
	if as == dh {
		goto g
	}
	di = m.G11
	if as != di {
		goto aq
	}
	if h != L {
		goto g
	}
	N = 1
	goto h
aq:
	dj = m.G15
	if as != dj {
		goto g
	}
	if h != L {
		goto an
	}
	N = 1
	goto h
ao:
	do = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = do
	goto ap
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	bf = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ax = 0
	d = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483646), ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d != 0 {
		goto as
	}
	E = ax
	F = 0
	G = 425
	goto c
ai:
	if a2 != 0 {
		goto e
	}
	ds = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[42])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if a4 == 0 {
		goto at
	}
	du = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	i = du
au:
	if i != 0 {
		goto av
	}
	E = 0
	F = au
	G = 424
	goto c
at:
	dv = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	i = dv
	goto au
av:
	dw = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[43])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if a6 == 0 {
		goto aw
	}
	av = 424
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12836)
	a = m.M
	if dz != 0 {
		cx = i
		cy = av
		goto F
	}
	aw = 0
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, a5, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		af = a7
		goto L
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		Y = aw
		Z = i
		aa = av
		goto d
	}
	dB = m.G1
	dC = m.G28
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+47128)
	a = m.M
	Y = aw
	Z = i
	aa = av
	goto d
L:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aw:
	a8 = 0
	a9 = m.Env.PyObject_Call(m, i, a5, a8)
	a = m.M
	if a9 != 0 {
		af = a9
		goto L
	}
	Y = a8
	Z = i
	aa = 424
	goto d
as:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	ag = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if O == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 2
	if 1073741821 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	bk = ag
	ay = dH
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		ah = ay
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ay
u:
	if ah&536870912 == 0 {
		goto i
	}
	bm = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[44])))
	az = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if P == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		r = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	r = P
N:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = m.G32
	if dQ == dR {
		goto aA
	}
	bu = b + 84
	B = 0
	Q = r
	bv = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bw = 0
	ai = Fn3766(m, Q, bu, bv, bw)
	a = m.M
	if B == bw {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if ai != 0 {
		goto aC
	}
	E = 0
	F = d
	G = 426
	goto c
ax:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		ah = bi
		goto u
	}
	bk = bj
	ay = bi
	goto ay
t:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+84))
	ah = dJ
	goto u
P:
	E = ax
	F = d
	G = 426
	goto c
i:
	dS = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[46])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
aD:
	aC = 0
	w = aC
	bE = aC
	C = aC
	bF = 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(f+16+bE<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dT = m.G15
	if bH == dT {
		goto Q
	}
	dU = m.G5
	if e == dU {
		goto Q
	}
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	dW = m.G26
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, bI+26051, b)
	a = m.M
	bJ = 0
	x = C
	y = w
	n = bJ
	z = d
	t = f
	A = 427
	o = e
	p = bJ
	goto a
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aG
	}
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bo, dO)
	a = m.M
	if dP == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bp = Fn3773(m, az)
	a = m.M
	if bp == 0 {
		goto P
	}
	r = bp
	goto N
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aI:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	bu = b + 80
	B = aB
	Q = aA
	bv = 2
	goto aB
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto i
S:
	x = e
	y = u
	n = g
	z = d
	t = f
	A = cv
	o = 0
	p = cw
	goto a
aJ:
	cv = 430
	cw = T
	goto S
Q:
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aK:
	bN = 0
	R = 428
	S = m.Env.PyList_New(m, bN)
	a = m.M
	if S == 0 {
		x = e
		y = w
		n = bN
		z = d
		t = f
		A = R
		o = 0
		p = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	T = 0
	if j == 0 {
		cz = e
		cA = w
		cB = d
		cC = f
		cD = R
		cE = T
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = m.G22
	if bS == d1 {
		goto aL
	}
	d2 = m.G16
	if bS != d2 {
		goto aM
	}
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= 1073741823 {
		goto aN
	}
	an = 0
	g = j
	U = 0
x:
	l = an
	k = w
j:
	if U != 0 {
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != d6 {
		goto aP
	}
	if bY <= l {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d7+l<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ < 1073741824 {
		aG = aE
		b1 = bZ
		goto V
	}
	aH = aE
W:
	V = l + 1
	u = aH
aQ:
	if k == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		l = V
		k = u
		goto j
	}
	ce = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[44])))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[45])))
	ee = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aI, ee)
	a = m.M
	if W == 0 {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		s = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cf + 1
	s = W
X:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G32
	if ei == ej {
		goto aS
	}
	X = s
	D = 0
	cm = -2147483647
	cn = b + 84
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	co = 0
	ao = Fn3766(m, X, cn, cm, co)
	a = m.M
	if D == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if ao != 0 {
		goto aU
	}
	cv = 430
	cw = 0
	goto S
Z:
	if 1073741823 < aD {
		an = ak
		g = al
		U = am
		goto x
	}
	bX = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		an = ak
		g = al
		U = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	an = ak
	g = al
	U = am
	goto x
aM:
	aj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aj != 0 {
		goto aV
	}
	x = e
	y = w
	n = 0
	z = d
	t = f
	A = R
	o = j
	p = T
	goto a
aN:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	bV = 0
	ak = bV
	al = j
	aD = bU
	am = bV
	goto Z
aV:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	if bW == 0 {
		x = e
		y = w
		n = aj
		z = d
		t = f
		A = R
		o = j
		p = T
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = -1
	al = aj
	aD = d4
	am = bW
	goto Z
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b6 = 1
	if bF&b6 != 0 {
		w = k
		bE = b6
		C = e
		bF = 0
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		H = k
		I = b9
		J = d
		K = e
		goto l
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	H = k
	I = cb
	J = d
	K = e
	goto l
aO:
	b2 = m.T0[U].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b2 != 0 {
		V = l
		u = b2
		goto aQ
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto k
	}
	d8 = m.G37
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = Fn3794(m, b3, d9)
	a = m.M
	if ea != 0 {
		goto aW
	}
	x = e
	y = k
	n = g
	z = d
	t = f
	A = R
	o = 0
	p = T
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
	aH = aG
	goto W
aP:
	if bY <= l {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		aH = aF
		goto W
	}
	aG = aF
	b1 = b0
	goto V
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	goto aJ
aR:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	ef = m.G8
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cg, eg)
	a = m.M
	if eh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ch = Fn3773(m, aI)
	a = m.M
	if ch == 0 {
		goto ac
	}
	s = ch
	goto X
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	X = aJ
	D = aK
	cm = 2
	cn = b + 80
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ct {
		l = V
		k = u
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	if cu != 0 {
		l = V
		k = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	l = V
	k = u
	goto j
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+70167)
	a = m.M
	return 0
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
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
	cJ = Fn7203(m, l3, l1+l2<<2, b+80, b+64, aN, Z, cI+50187)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 50187
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, aO+88246, b+48)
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
	Fn7156(m, cG+50173, 80, cG+1972)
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
	Fn7156(m, cu+50173, F, cu+1972)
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
	dr = m.G15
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
	n = Fn7221(m, b+108, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 50187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 26280
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, K+98397, b+16)
	a = m.M
	goto a
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[50])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 50187
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ab+88246, b)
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
	cV = m.G8
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aU, cW)
	a = m.M
	if cX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aV = Fn7158(m, ac)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[50])))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[56])))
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
	c4 = m.G8
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a3, c5)
	a = m.M
	if c6 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn7158(m, ae)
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
	dc = m.G15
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
	dd = m.G11
	if aj != dd {
		goto az
	}
	de = m.G11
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
	Fn7156(m, bq+50173, 89, bq+1972)
	a = m.M
	l = 0
	goto b
az:
	dh = m.G12
	if aj == dh {
		di = m.G12
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = dk
		goto K
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[57])))
	dn = m.Env.PyObject_Format(m, e, dm)
	a = m.M
	J = dn
	goto K
ag:
	ds = m.G11
	if ak != ds {
		goto aA
	}
	dt = m.G11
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
	dw = m.G12
	if ak == dw {
		dx = m.G12
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		L = dz
		goto L
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[57])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[50])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[58])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[59])))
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
	Fn7156(m, cg+50173, 90, cg+1972)
	a = m.M
	aI = n
	goto w
aB:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dF = m.G8
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto O
P:
	an = Fn7158(m, am)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	c = Fn7183(m, E, bJ, bK)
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
	dQ = m.G15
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
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[62])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[61])))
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
	z = Fn7215(m, b+80, el+em+1, b2<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b2)>>(uint(b5)%32))&b6|(b1<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b1)>>(uint(b5)%32))&b6))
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
	dR = m.G11
	if at != dR {
		goto aT
	}
	dS = m.G11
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
	dV = m.G12
	if at == dV {
		dW = m.G12
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dY
		goto ab
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[57])))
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
	d = Fn7183(m, w, b+80|4, -2147483648)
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
	d6 = m.G15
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
	d7 = m.G11
	if av != d7 {
		goto aW
	}
	d8 = m.G11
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
	eb = m.G12
	if av == eb {
		ec = m.G12
		ed = *(*int32)(unsafe.Add(a, uint32(ec)+44))
		ee = m.T0[ed].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = ee
		goto ad
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[57])))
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
func Fn7246(m *base.Module) int32 {
	a := m.M
	var aH, b, N, c, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, O, d int32
	var aR, aS, aT, aU, aV, aW, aX, P, Q, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, R, B, a6, a7, a8, a9, ba, S, n, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, T, i, bk, bl, bm, bn, bo, U, V, bp, W, bq, br int32
	var bs, bt, X, s, bu, bv, bw, bx, by, bz, Y, C, bA, bB, bC, bD int32
	var bE, Z, aa, J, bF, bG, bH, bI, ab, p, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, ac, t, bR, bS, bT, bU, bV, bW, ad, f, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, ae, b7, b8, b9, ca, af, D, cb, cc, cd int32
	var ce, cf, ag, o, cg, ch, ci, cj, ck, cl, cm, cn, co, ah, E, cp int32
	var cq, cr, cs, ct, ai, q, cu, cv, cw, cx, cy, cz, cA, aj, F, cB int32
	var cC, cD, cE, cF, ak, u, cG, cH, cI, cJ, cK, cL, al, v, cM, cN int32
	var cO, cP, cQ, am, G, cR, cS, cT, cU, cV, an, k, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, ao, w, c6, ap, c7, c8, c9, da, aq, H int32
	var db, dc, dd, de, df, ar, x, dg, dh, di, dj, dk, dl, as, g, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, at, y, dA int32
	var dB, dC, dD, dE, dF, au, r, dG, dH, dI, dJ, dK, dL, dM, av, j int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aw, e, dZ, d0 int32
	var d1, ax, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ay, h int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, az, z int32
	var es, et, eu, ev, ew, ex, aA, A, ey, ez, eA, eB, eC, eD, aB, aC int32
	var aD, K, aE, L, aF, aG, I int32
	var eE, eF int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	N = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = N
		goto b
	}
	l = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	O = Fn7272(m, b+124, b+128, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	R = Fn7272(m, b+120, b+128, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = R
	if R == 0 {
		goto a
	}
	B = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	S = Fn7272(m, b+116, b+128, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	T = Fn7272(m, b+112, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bp
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	X = Fn7272(m, b+108, b+128, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))) = X
	if X == 0 {
		goto a
	}
	s = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	Y = Fn7272(m, b+104, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	Z = Fn7272(m, b+100, b+128, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113]))) = Z
	if Z == 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	J = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	ab = Fn7272(m, b+96, b+128, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115]))) = ab
	if ab == aa {
		goto a
	}
	p = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	ac = Fn7272(m, b+92, b+128, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	ad = Fn7272(m, b+88, b+128, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	af = Fn7272(m, b+84, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = af
	if af == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	ag = Fn7272(m, b+80, b+128, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	ah = Fn7272(m, b+76, b+128, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	ai = Fn7272(m, b+72, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	eE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(eE, int64(32))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	aj = Fn7272(m, b+68, b+128, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151]))) = aj
	if aj == 0 {
		goto a
	}
	F = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[153])))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	ak = Fn7272(m, b+64, b+128, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155]))) = ak
	if ak == 0 {
		goto a
	}
	u = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	al = Fn7272(m, b+60, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))) = al
	if al == 0 {
		goto a
	}
	v = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	eF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = base.I64_rotl(eF, int64(32))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	am = Fn7272(m, b+56, b+128, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))) = am
	if am == 0 {
		goto a
	}
	G = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[165])))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	an = Fn7272(m, b+52, b+128, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166]))) = an
	if an == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	ao = Fn7272(m, b+48, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))) = ao
	if ao == 0 {
		goto a
	}
	w = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	aq = Fn7272(m, b+44, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[178])))
	ar = Fn7272(m, b+40, b+128, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[179]))) = ar
	if ar == 0 {
		goto a
	}
	x = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	as = Fn7272(m, b+36, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	at = Fn7272(m, b+32, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187]))) = at
	if at == 0 {
		goto a
	}
	y = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	au = Fn7272(m, b+28, b+128, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191]))) = au
	if au == 0 {
		goto a
	}
	r = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	av = Fn7272(m, b+24, b+128, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	aw = Fn7272(m, b+20, b+128, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = aw
	if aw == 0 {
		goto a
	}
	e = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	ay = Fn7272(m, b+16, b+128, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))) = ay
	if ay == 0 {
		goto a
	}
	h = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	az = Fn7272(m, b+12, b+128, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = es
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	ew = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	aA = Fn7272(m, b+8, b+128, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231]))) = aA
	if aA == 0 {
		goto a
	}
	A = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	aB = Fn7272(m, b+4, b+128, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237]))) = aB
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		I = 0
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	K = 0
	if aD == K {
		aG = K
		goto c
	}
	I = K
b:
	m.G0 = b + 192
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aG
	goto b
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		I = N
		goto b
	}
	L = -1
	aF = aE + L
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		I = L
		goto b
	}
	aG = L
	goto c
}
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[239])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 46557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 26280
	df = m.G26
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+98397, b)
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
	Fn7660(m, da+46538, 826, da+1735)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 46557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 26280
	eg = m.G26
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+98397, b+32)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[240])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[241])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[240])))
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
	Fn7660(m, cP+46538, n, cP+1735)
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
	dj = Fn7760(m, l3, a2, b+64, b+56, l2, ad, di+46557)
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
	de = Fn7760(m, l3, a2, b+64, b+56, l2, ad, dd+46557)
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
	Fn7660(m, cu+46538, 828, cu+1735)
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
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[241])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[242])))
	aO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[243])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[244])))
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
	g = Fn7646(m, N, bv, bw)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[245])))
	bB = Fn7821(m, g, dR)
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
	dH = m.G8
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bm, dI)
	a = m.M
	if dJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn7656(m, aO)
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
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[242])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[243])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[244])))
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
	dU = m.G8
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
	bJ = Fn7656(m, aR)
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
	s = Fn7646(m, Q, bU, bT)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[245])))
	bZ = Fn7821(m, s, d4)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[242])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[246])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[247])))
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
	d7 = m.G8
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b6, d8)
	a = m.M
	if d9 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b7 = Fn7656(m, aU)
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
	I = Fn7776(m, q, y, aV)
	a = m.M
	if I == aV {
		cy = aV
		goto G
	}
	cc = 0
	T = Fn7776(m, r, z, cc)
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
	cj = Fn7646(m, U, ch, ci)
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
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ci, c, cj, af, ag, az, ah, ck, cl, y, X, cm, cn, co, Y int32
	var aA, H, aB, Z, aC, cp, aD, aE, I, cq, aa, cr, cs, ct, aF, aG int32
	var cu, aH, aI, aJ, aK, aL, aM, e, aN, cv, t, aO, aP, aQ, u, k int32
	var ab, cw, cx, cy, cz, cA, J, cB, cC, r, aR, aS, cD, cE, cF, cG int32
	var cH, aT, aU, v, aV, K, aW, cI, aX, ai, aY, cJ, aj, aZ, ak, a0 int32
	var cK, a1, al, a2, q, a3, cL, a4, a5, cM, G, am, a6, a7, n, a8 int32
	var a9, ba, bb, bc, l, bd, L, an, be, cN, ac, cO, cP, ad, bf, ao int32
	var cQ, d, bg, ap, aq, ar, cR, cS, cT, b, cU, bh, cV, cW, w, cX int32
	var as, bi, cY, cZ, bj, c0, c1, c2, c3, bk, c4, c5, bl, bm, bn, at int32
	var N, c6, c7, c8, c9, z, da, db, dc, bo, dd, de, bp, bq, br, bs int32
	var O, df, dg, dh, di, A, dj, dk, dl, bt, dm, dn, bu, bv, bw, bx int32
	var P, do, dp, dq, dr, B, ds, dt, du, by, dv, dw, bz, bA, bB, bC int32
	var Q, dx, dy, dz, dA, C, dB, dC, dD, bD, dE, dF, bE, bF, bG, bH int32
	var R, dG, dH, dI, dJ, D, dK, dL, dM, bI, dN, dO, bJ, bK, bL, bM int32
	var S, dP, dQ, dR, dS, E, dT, dU, dV, bN, dW, dX, bO, bP, bQ, dY int32
	var dZ, d0, bR, d1, d2, d3, d4, bS, bT, bU, d5, bV, au, d6, d7, d8 int32
	var bW, bX, d9, ea, j, T, bY, bZ, b0, b1, b2, b3, U, eb, ec, ed int32
	var b4, av, aw, ax, f, g, h, i, b5, b6, b7, b8, b9, ca, cb, cc int32
	var o, p, cd, x, s, F, ce, cf, ae, cg, ch, V, W int32
	var ee int64
	_, _, _, _ = co, cq, ct, cA
	ay = 0
	ci = m.G0
	c = ci - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ay
	cj = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ee
	if l3 == ay {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 3961
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 99017
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aa+98397, c)
	a = m.M
c:
	aM = m.G1
	Fn7935(m, aM+3951, 206, aM+1860)
	a = m.M
	V = 0
	W = c
h:
	m.G0 = W + 80
	return V
e:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if ae == 0 {
		V = x
		W = s
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		V = x
		W = s
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		V = x
		W = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = x
	W = s
	goto h
b:
	cd = m.G1
	Fn7935(m, cd+3951, o, cd+1860)
	a = m.M
	x = 0
	s = c
	F = p
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
L:
	cv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[249])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO < 1 {
		goto M
	}
	aP = t + 16
	aQ = 0
	u = aQ
	k = aQ
N:
	ab = *(*int32)(unsafe.Add(a, uint32(aP+u<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if -1 < cx {
		goto O
	}
	if k != 0 {
		goto P
	}
	n = 0
d:
	a8 = u + 1
	if a8 != aO {
		u = a8
		k = n
		goto N
	}
	if n != 0 {
		goto Q
	}
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		l = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	l = t
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= bd {
		goto R
	}
	ao = 0
S:
	cQ = m.G10
	if ao != 0 {
		goto T
	}
	d = cQ
U:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
V:
	ap = 208
	aq = 0
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[250])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[251])))
	cT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[252])))
	b = Fn7928(m, d, l, cR, cS, cT, aq)
	a = m.M
	if b != 0 {
		goto W
	}
	f = d
	g = aq
	h = 0
	i = ap
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if f == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		o = i
		p = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		o = i
		p = e
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		o = i
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
	p = e
	goto b
u:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, Z, 0)
	a = m.M
	if aH != 0 {
		e = aH
		goto r
	}
	aI = 206
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		o = aI
		p = aJ
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	o = aI
	p = aL
	goto b
X:
	if y == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aB = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[253])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[254])))
	if aC < 1 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cp != 12 {
		goto u
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[254]))) = aE
	I = *(*int32)(unsafe.Add(a, uint32(aD+944148+aE<<2)+2580))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	cq = m.Env.PyObject_Init(m, I, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	e = I
	goto r
o:
	if l2 != 1 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	H = Y
	goto l
p:
	ah = 0
	ck = m.G1
	cl = Fn8095(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, ck+3961, ah)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cl < ah {
		goto X
	}
	if l2 != 0 {
		H = y
		goto l
	}
	if y != 0 {
		H = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 3961
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 99017
	cm = m.G26
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, X+98397, c+32)
	a = m.M
	goto c
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto p
Q:
	ba = m.Env.PyList_AsTuple(m, n)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if ba != 0 {
		l = ba
		goto s
	}
	o = 208
	p = e
	goto b
i:
	am = 208
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		o = am
		p = e
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		o = am
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	o = am
	p = e
	goto b
P:
	cM = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cM {
		n = k
		goto d
	}
	G = k
	goto i
O:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[255])))
	cA = m.Env.PyObject_GetOptionalAttr(m, ab, cz, c+64)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != 0 {
		goto aa
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto f
	}
	if k != 0 {
		goto ab
	}
	n = 0
	goto d
ac:
	if k != 0 {
		q = k
		goto g
	}
	v = m.Env.PyList_New(m, u)
	a = m.M
	if v != 0 {
		goto ad
	}
	o = 208
	p = e
	goto b
f:
	if k != 0 {
		G = k
		goto i
	}
	o = 208
	p = e
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	r = Fn7923(m, J, c+68, -2147483647)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if r == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 != 0 {
		goto ac
	}
	cF = m.G1
	cG = m.G26
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+62110)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
ab:
	cC = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cC {
		n = k
		goto d
	}
	G = k
	goto i
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = m.Env.PyList_SetSlice(m, q, a3, a3, r)
	a = m.M
	if cL < 0 {
		G = q
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		n = q
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = q
	goto d
ad:
	if u == 0 {
		q = v
		goto g
	}
	if u == 1 {
		a0 = 0
		goto ae
	}
	aV = 0
	K = aV
	aW = aV
af:
	cI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = t + K
	ai = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	*(*int32)(unsafe.Add(a, uint32(cI+K))) = ai
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	*(*int32)(unsafe.Add(a, uint32(cJ+K+4))) = aj
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
ah:
	ak = aW + 2
	if u&-2 != ak {
		K = K + 8
		aW = ak
		goto af
	}
	if u&1 == 0 {
		q = v
		goto g
	}
	a0 = ak
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a1 = a0 << 2
	al = *(*int32)(unsafe.Add(a, uint32(aP+a1)))
	*(*int32)(unsafe.Add(a, uint32(cK+a1))) = al
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		q = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
	q = v
	goto g
m:
	f = av
	g = 0
	h = aw
	i = ax
	goto a
ai:
	eb = m.G1
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+23065)
	a = m.M
	b4 = 0
	av = b4
	aw = b4
	ax = 208
	goto m
R:
	L = 0
	an = l + 16
	be = bd
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	ac = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if L != 0 {
		goto ak
	}
	ad = ac
x:
	bf = be + -1
	if bf != 0 {
		L = ad
		an = an + 4
		be = bf
		goto aj
	}
	ao = ad
	goto S
ak:
	cO = m.Env.PyType_IsSubtype(m, L, ac)
	a = m.M
	if cO != 0 {
		ad = L
		goto x
	}
	cP = m.Env.PyType_IsSubtype(m, ac, L)
	a = m.M
	if cP == 0 {
		goto ai
	}
	ad = ac
	goto x
T:
	d = ao
	goto U
W:
	cU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[249])))
	if l == bh {
		goto al
	}
	cV = m.G1
	cW = m.Env.PyDict_SetItemString(m, b, cV+79663, bh)
	a = m.M
	if cW < 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
al:
	w = m.Env.PyList_New(m, int32(1))
	a = m.M
	if w == 0 {
		f = d
		g = aq
		h = b
		i = 209
		goto a
	}
	cX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[256])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		bj = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[256])))
	bj = cZ
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = m.G23
	c3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[257])))
	if c1 != c2 {
		goto an
	}
	c4 = m.Env.PyDict_SetItem(m, b, bk, w)
	a = m.M
	bl = c4
ao:
	if 0 <= bl {
		goto ap
	}
	f = d
	g = w
	h = b
	i = 209
	goto a
an:
	c5 = m.Env.PyObject_SetItem(m, b, bk, w)
	a = m.M
	bl = c5
	goto ao
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	at = 0
	N = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[258])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[252])))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[259])))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[260])))
	z = Fn7919(m, N+815208, at, c6, at, c7, c8, c9)
	a = m.M
	if z == 0 {
		f = d
		g = at
		h = b
		i = 210
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = m.G23
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[261])))
	if da != db {
		goto aq
	}
	dd = m.Env.PyDict_SetItem(m, b, bo, z)
	a = m.M
	bp = dd
ar:
	if 0 <= bp {
		goto as
	}
	f = d
	g = z
	h = b
	i = 210
	goto a
aq:
	de = m.Env.PyObject_SetItem(m, b, bo, z)
	a = m.M
	bp = de
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bs = 0
	O = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[262])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[252])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	A = Fn7919(m, O+815224, bs, df, e, dg, dh, di)
	a = m.M
	if A == 0 {
		f = d
		g = bs
		h = b
		i = 212
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G23
	dl = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[264])))
	if dj != dk {
		goto at
	}
	dm = m.Env.PyDict_SetItem(m, b, bt, A)
	a = m.M
	bu = dm
au:
	if 0 <= bu {
		goto av
	}
	f = d
	g = A
	h = b
	i = 212
	goto a
at:
	dn = m.Env.PyObject_SetItem(m, b, bt, A)
	a = m.M
	bu = dn
	goto au
av:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bx = 0
	P = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[259])))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	B = Fn7919(m, P+815240, bx, do, e, dp, dq, dr)
	a = m.M
	if B == 0 {
		f = d
		g = bx
		h = b
		i = 214
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G23
	du = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[267])))
	if ds != dt {
		goto aw
	}
	dv = m.Env.PyDict_SetItem(m, b, by, B)
	a = m.M
	bz = dv
ax:
	if 0 <= bz {
		goto ay
	}
	f = d
	g = B
	h = b
	i = 214
	goto a
aw:
	dw = m.Env.PyObject_SetItem(m, b, by, B)
	a = m.M
	bz = dw
	goto ax
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bC = 0
	Q = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[268])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[259])))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	C = Fn7919(m, Q+815256, bC, dx, e, dy, dz, dA)
	a = m.M
	if C == 0 {
		f = d
		g = bC
		h = b
		i = 216
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = m.G23
	dD = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[270])))
	if dB != dC {
		goto az
	}
	dE = m.Env.PyDict_SetItem(m, b, bD, C)
	a = m.M
	bE = dE
aA:
	if 0 <= bE {
		goto aB
	}
	f = d
	g = C
	h = b
	i = 216
	goto a
az:
	dF = m.Env.PyObject_SetItem(m, b, bD, C)
	a = m.M
	bE = dF
	goto aA
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	bH = 0
	R = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[271])))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[252])))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259])))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272])))
	D = Fn7919(m, R+815272, bH, dG, e, dH, dI, dJ)
	a = m.M
	if D == 0 {
		f = d
		g = bH
		h = b
		i = 218
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = m.G23
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[273])))
	if dK != dL {
		goto aC
	}
	dN = m.Env.PyDict_SetItem(m, b, bI, D)
	a = m.M
	bJ = dN
aD:
	if 0 <= bJ {
		goto aE
	}
	f = d
	g = D
	h = b
	i = 218
	goto a
aC:
	dO = m.Env.PyObject_SetItem(m, b, bI, D)
	a = m.M
	bJ = dO
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bM = 0
	S = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[274])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[259])))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[275])))
	E = Fn7919(m, S+815288, bM, dP, e, dQ, dR, dS)
	a = m.M
	if E == 0 {
		f = d
		g = bM
		h = b
		i = 220
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = m.G23
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[276])))
	if dT != dU {
		goto aF
	}
	dW = m.Env.PyDict_SetItem(m, b, bN, E)
	a = m.M
	bO = dW
aG:
	if 0 <= bO {
		goto aH
	}
	f = d
	g = E
	h = b
	i = 220
	goto a
aF:
	dX = m.Env.PyObject_SetItem(m, b, bN, E)
	a = m.M
	bO = dX
	goto aG
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = m.G23
	d0 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[277])))
	if dY != dZ {
		goto aI
	}
	d1 = m.G5
	d2 = m.Env.PyDict_SetItem(m, b, bR, d1)
	a = m.M
	bS = d2
aJ:
	bT = 0
	if bT <= bS {
		goto aK
	}
	f = d
	g = bT
	h = b
	i = 222
	goto a
aI:
	d3 = m.G5
	d4 = m.Env.PyObject_SetItem(m, b, bR, d3)
	a = m.M
	bS = d4
	goto aJ
aK:
	bU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	bV = c + 64 | 4
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[278])))
	if au != d6 {
		goto aL
	}
	bW = 24
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(d+bW)))
	if bX == 0 {
		goto F
	}
	d9 = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, bV, -2147483645, 0)
	a = m.M
	j = d9
aN:
	if j == 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= U {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		x = j
		s = c
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	s = c
	F = e
	goto e
F:
	ea = m.Env.PyObject_VectorcallDict(m, d, bV, int32(-2147483645), int32(0))
	a = m.M
	j = ea
	goto aN
aL:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if d7&8 == 0 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bW = d8
	goto aM
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ea = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[280])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 63443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 26280
	cU = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Y
	}
	aY = C + 7019
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 0 {
		goto aa
	}
	aZ = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, C+98397, b)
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
	Fn7935(m, a4+63433, 555, a4+1860)
	a = m.M
	Z = 0
f:
	m.G0 = b + 64
	return Z
n:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[281])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[282])))
	if a7 < 1 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if cY != 16 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[282]))) = a9
	F = *(*int32)(unsafe.Add(a, uint32(a8+944148+a9<<2)+2688))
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
	e = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[283])))
	c5 = m.G5
	if e == c5 {
		goto x
	}
	if d == e {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G12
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[283])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[284])))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[252])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[259])))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[285])))
	p = Fn7919(m, X+815472, 0, d6, c, d7, d8, d9)
	a = m.M
	if p != 0 {
		goto ak
	}
	q = c
	r = 597
b:
	cC = m.G1
	Fn7935(m, cC+63433, r, cC+1860)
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
	a5 = m.G34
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
	cN = Fn8095(m, l3, l1+l2<<2, b+32, as, b+24, l2, ap, cM+63443, as)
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
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[286])))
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
	cP = m.G34
	aT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aT {
		af = ab
		goto h
	}
	cQ = m.G34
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
	cS = m.G34
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aX {
		af = au
		goto h
	}
	cT = m.G34
	*(*int32)(unsafe.Add(a, uint32(cT))) = aX + 1
	af = au
	goto h
am:
	cR = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[286])))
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
	aY = C + 7679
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[283])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	al = 594
	d0 = m.G26
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	V = Fn7923(m, d1, b+36, -2147483647)
	a = m.M
	if V == ct {
		q = c
		r = al
		goto b
	}
	aM = 0
	Fn7968(m, V, aM, aM, aM)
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
	dq = m.G13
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
	aD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[286])))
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
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[259])))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[288])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[259])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[289])))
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
	f = Fn7923(m, P, bM, bN)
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
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[290])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[252])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[259])))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[291])))
	s = Fn7919(m, Q+815456, bV, dI, c, dJ, dK, dL)
	a = m.M
	if s == bV {
		n = f
		o = bU
		goto d
	}
	dM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[292])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[259])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[293])))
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
	cj = Fn7923(m, S, ch, ci)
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
	Fn7935(m, co+63433, o, co+1860)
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
	dh = Fn8159(m, dg)
	a = m.M
	J = dh
	goto l
ah:
	dd = m.G11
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
	c8 = m.G33
	if j == c8 {
		goto O
	}
	c9 = m.G34
	if j == c9 {
		goto O
	}
	da = m.G5
	if j != da {
		goto aU
	}
O:
	db = m.G33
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
	dr = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != dr {
		ak = bu
		goto j
	}
	k = bu
	goto D
Q:
	ds = m.G13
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
	dw = m.G8
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bC, dx)
	a = m.M
	if dy == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bD = Fn7933(m, aF)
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
	dB = m.G8
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bG, dC)
	a = m.M
	if dD == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bH = Fn7933(m, aG)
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
	dS = m.G8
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
	b3 = Fn7933(m, aJ)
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
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ej = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[294])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 34813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 99017
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ad+98397, b)
	a = m.M
d:
	c1 = m.G1
	Fn8527(m, c1+34805, 132, c1+3224)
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
	Fn8527(m, c8+34805, A, c8+3224)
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
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[295])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[296])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[297])))
	if dl == ac {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 != 0 {
		goto E
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[298])))
	dq = m.G42
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn8580(m, dr, dp)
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
	dg = Fn8579(m, l3, l1+l2<<2, b+56, aw, b+52, l2, au, df+34813, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 34813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 99017
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+98397, b+32)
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
	dx = m.G8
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
	ay = Fn8536(m, ax)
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
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[295])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[299])))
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
	dH = Fn8525(m, N, bm, bo)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[295])))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[300])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[301])))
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
	d3 = m.G39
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
	Fn8527(m, an+34805, F, an+3224)
	a = m.M
	Fn8528(m, D, b+72, b+76, b+68)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[295])))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[299])))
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
	X = Fn8525(m, W, cB, cA)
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
	dC = m.G8
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bg, dD)
	a = m.M
	if dE == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bh = Fn8536(m, az)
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
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bB, dO)
	a = m.M
	if dP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aF = Fn8536(m, aE)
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
	dZ = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d0 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[302])))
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
	d7 = m.G30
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
	d8 = m.G30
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
	d9 = m.G30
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
	ee = m.G8
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, cu, ef)
	a = m.M
	if eg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cv = Fn8536(m, aU)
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
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[304])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 52614
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 26280
	db = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bp = D + 7019
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto aj
	}
	bq = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, D+98397, b)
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
	Fn8772(m, c3+52609, 52, c3+3194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 52614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 26280
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aC+98397, b+32)
	a = m.M
	goto l
b:
	df = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[305])))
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
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[305])))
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
	Fn8772(m, cP+52609, be, cP+3194)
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
	c6 = Fn8873(m, l3, l1+l2<<2, b+96, b+64, l2, aH, c5+52614)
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
	ag = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[306])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[306])))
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
	bp = D + 7679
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
	Fn8772(m, cJ+52609, av, cJ+3194)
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
	d1 = m.G15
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
	ed = m.G15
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
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[309])))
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
	v = Fn8883(m, b+96, 5, es+et+54, cc<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg|(cb<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cb)>>(uint(cf)%32))&cg))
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
	Fn8772(m, b6+52609, b5, b6+3194)
	a = m.M
	cK = 0
	cL = b
	bb = c
	goto E
d:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[310])))
	b4 = 0
	f = Fn8769(m, d0, b4, b4)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = Fn8883(m, b+80, 3, dS+58, bK<<25>>31+int32(uint32(bK)>>2)&7)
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[310])))
	bF = 0
	e = Fn8769(m, dB, bF, bF)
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
	i = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[312])))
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
	do = m.G12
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
	dz = Fn8882(m, dy)
	a = m.M
	G = dz
	goto k
aK:
	dv = m.G11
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
	dq = m.G33
	if j == dq {
		goto P
	}
	dr = m.G34
	if j == dr {
		goto P
	}
	ds = m.G5
	if j != ds {
		goto aS
	}
P:
	dt = m.G33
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
	dC = m.G15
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
	dD = m.G11
	if aW != dD {
		goto aW
	}
	dE = m.G11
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
	dH = m.G12
	if aW == dH {
		dI = m.G12
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
		dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = dK
		goto Q
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[313])))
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
	dT = m.G31
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[314])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[315])))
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
	eu = m.G31
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	ew = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[314])))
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
	d2 = m.G11
	if aX != d2 {
		goto a3
	}
	d3 = m.G11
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
	d6 = m.G12
	if aX == d6 {
		d7 = m.G12
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ap = d9
		goto Y
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[313])))
	ec = m.Env.PyObject_Format(m, c, eb)
	a = m.M
	ap = ec
	goto Y
aD:
	ee = m.G11
	if aZ != ee {
		goto a4
	}
	ef = m.G11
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
	ei = m.G12
	if aZ == ei {
		ej = m.G12
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aq = el
		goto Z
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[313])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[315])))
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
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aY, c7, ac, aZ, at, a0, au, a1, av, c8, c9, aw, a2, ax int32
	var a3, ad, da, db, dc, ay, dd, de, a4, az, aA, a5, df, a6, a7, aB int32
	var y, z, dg, dh, di, dj, a8, I, a9, k, ba, h, bb, dk, bc, dl int32
	var aC, dm, J, bd, be, dn, do, dp, dq, dr, bf, aD, ds, bg, dt, bh int32
	var du, d, l, bi, bj, dv, aE, dw, K, bk, bl, dx, dy, dz, bm, i int32
	var bn, dA, dB, A, aF, bo, bp, bq, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var br, bs, dK, B, C, bt, bu, dL, dM, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, D, bD, dN, aG, dO, L, bE, bF, dP, dQ, dR, bG, r, bH int32
	var bI, bJ, bK, bL, bM, aH, dS, dT, o, dU, dV, N, O, bN, bO, aI int32
	var aJ, bP, bQ, P, s, ae, af, dW, dX, Q, bR, bS, aK, bT, bU, bV int32
	var bW, aL, dY, dZ, bX, d0, d1, bY, d2, d3, bZ, b0, b1, b2, ag, b3 int32
	var b4, d4, d5, d6, aM, b5, E, b6, b7, b8, d7, d8, j, aN, d9, b9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, ah, ca, cb, cc, cd int32
	var ce, n, cf, el, em, en, cg, R, ch, ci, eo, ep, S, T, cj, ck int32
	var aO, aP, cl, cm, ai, t, U, aj, V, cn, co, cp, cq, cr, aQ, cs int32
	var ct, cu, cv, cw, cx, cy, W, X, Y, Z, cz, cA, ak, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, F, G, p, H, cK, cL, u, v, w, cM int32
	var cN, aR, aS, aT, cO, e, f, g, cP, eq, aU, aV, aW, aX, cQ, al int32
	var am, an, cR, cS, q, x, cT, cU, ao, cV, cW, ap, cX, cY, aa, aq int32
	var er, es, et, ar, cZ, c0, as, c1, c2, c3, ab int32
	var eu, ev, ew, c4, c5 int64
	var ex float64
	_, _ = dc, et
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aY = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	eu = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto f
	}
	if ac == 0 {
		goto u
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto v
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 17760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 26280
	da = m.G26
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+98397, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	c3 = m.G1
	Fn9099(m, c3+17748, 224, c3+1117)
	a = m.M
	ab = 0
h:
	m.G0 = b + 96
	return ab
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 17760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 26280
	er = m.G26
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aq+98397, b+32)
	a = m.M
	goto f
ab:
	aa = y + 2
	goto b
ac:
	aa = y + 3
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a9 + 1
ad:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ba = 0
	h = m.Env.PyList_New(m, ba)
	a = m.M
	if h != 0 {
		goto ae
	}
	bb = m.G1
	Fn9099(m, bb+17748, 230, bb+1117)
	a = m.M
	q = ba
	x = I
j:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		ab = q
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		ab = q
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		ab = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = q
	goto h
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aB = l2
		goto af
	}
	az = l2
	aA = b + 64 + l2<<2
	a5 = a4
ag:
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if df == 0 {
		aa = az
		goto b
	}
	a6 = az + 1
	a7 = a5 + -1
	if a7 != 0 {
		az = a6
		aA = aA + 4
		a5 = a7
		goto ag
	}
	aB = a6
af:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = aB
	z = b + 64 + aB<<2
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		aa = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto ai
	}
	aa = y + 1
	goto b
Y:
	ay = 0
	dd = m.G1
	de = Fn9199(m, l3, aZ, b+80, ay, b+64, l2, ac, dd+17760, ay)
	a = m.M
	if de < ay {
		goto f
	}
	goto x
u:
	if l2 != 2 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto i
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = 0
	c8 = m.G1
	c9 = Fn9199(m, l3, aZ, b+80, av, b+64, l2, ac, c8+17760, av)
	a = m.M
	if c9 < av {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto v
ai:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ac
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto ah
	}
	goto i
ae:
	dk = m.G5
	if I != dk {
		d = I
		goto an
	}
	bc = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[318])))
	aC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[319])))
	dm = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aC, dm)
	a = m.M
	if J == 0 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		aD = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
	aD = J
y:
	ds = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bg {
		goto z
	}
	dt = m.G5
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	if bh != 0 {
		goto z
	}
	du = m.G5
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
z:
	d = aD
an:
	l = 0
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aq:
	bj = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[318])))
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[320])))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aE, dw)
	a = m.M
	if K == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		i = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bk + 1
	i = K
A:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G11
	dB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[321])))
	if bn != dA {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aF&1 == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		C = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	C = A
B:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if c != 0 {
		goto au
	}
	e = l
	f = 234
	g = d
a:
	cP = m.G1
	Fn9099(m, cP+17748, f, cP+1117)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = 0
	aV = e
	aW = eq
	aX = g
av:
	if 1073741823 < aW {
		goto F
	}
	cQ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if aV == 0 {
		q = aU
		x = aX
		goto j
	}
	al = aU
	am = aV
	an = aX
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		q = al
		x = an
		goto j
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		q = al
		x = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = al
	x = an
	goto j
G:
	e = 0
	f = 232
	g = cO
	goto a
ao:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ax
	}
	dn = m.G8
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.G5
	dq = m.Env.PyErr_GivenExceptionMatches(m, be, do)
	a = m.M
	if dq == 0 {
		cO = dp
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	dr = m.G5
	bf = Fn9102(m, aC)
	a = m.M
	if bf == 0 {
		cO = dr
		goto G
	}
	aD = bf
	goto y
n:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	e = aS
	f = aT
	g = d
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		e = v
		f = w
		g = d
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		e = v
		f = w
		g = d
		goto a
	}
	aR = u
	aS = v
	aT = w
	goto n
d:
	if p == 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto o
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if F == 0 {
		e = G
		f = H
		g = d
		goto a
	}
	u = F
	v = G
	w = H
	goto c
H:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	F = cF
	G = cH
	p = cI
	H = cJ
	goto d
I:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB <= 1073741823 {
		goto ay
	}
	F = 0
	G = l
	p = ak
	H = 234
	goto d
J:
	ak = 0
	goto I
p:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cz {
		F = W
		G = c
		p = Y
		H = Z
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cA
	if cA == 0 {
		cF = W
		cG = X
		cH = c
		cI = Y
		cJ = Z
		goto H
	}
	F = W
	G = c
	p = Y
	H = Z
	goto d
K:
	W = cw
	X = D
	Y = cx
	Z = cy
	goto p
L:
	cv = 0
	cw = cv
	cx = cv
	cy = 235
	goto K
q:
	cf = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	em = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	en = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = Fn9202(m, b+80, 3, en+22, cg<<25>>31+int32(uint32(cg)>>2)&7)
	a = m.M
	if R != 0 {
		goto az
	}
	W = 0
	X = j
	Y = n
	Z = 241
	goto p
k:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto aA
	}
	al = h
	am = c
	an = d
	goto aw
M:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto k
aB:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[325])))
	j = Fn9080(m, d8)
	a = m.M
	if j != 0 {
		goto aC
	}
	e = c
	f = 241
	g = d
	goto a
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aD
	}
	dx = m.G8
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bl, dy)
	a = m.M
	if dz == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bm = Fn9102(m, aE)
	a = m.M
	if bm == 0 {
		goto J
	}
	i = bm
	goto A
e:
	if B == 0 {
		ak = i
		goto I
	}
	C = B
	goto B
aE:
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bp != 0 {
		goto aF
	}
	bs = br
aG:
	dK = m.Env.PyLong_FromLong(m, bs+1)
	a = m.M
	B = dK
	goto e
as:
	dH = m.G12
	if bn != dH {
		goto aH
	}
	ex = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dI = m.Env.PyFloat_FromDouble(m, base.F64_add(ex, float64(1)))
	a = m.M
	B = dI
	goto e
at:
	bp = aF & 2
	bq = int32(uint32(aF) >> 3)
	if bq == 1 {
		goto aE
	}
	if bq != 2 {
		goto aI
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	c4 = ev<<30 | ew
	if bp != 0 {
		goto aJ
	}
	c5 = c4
aK:
	dC = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	B = dC
	goto e
aI:
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, i, A)
	a = m.M
	B = dG
	goto e
aJ:
	c5 = 0 - c4
	goto aK
aH:
	dJ = m.Env.PyNumber_Add(m, i, A)
	a = m.M
	B = dJ
	goto e
aF:
	bs = 0 - br
	goto aG
au:
	if l == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bB = 235
	bC = m.Env.PyObject_Size(m, c)
	a = m.M
	if bC == -1 {
		e = c
		f = bB
		g = d
		goto a
	}
	D = m.Env.PyLong_FromSsize_t(m, bC)
	a = m.M
	if D == 0 {
		e = c
		f = bB
		g = d
		goto a
	}
	bD = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[318])))
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[320])))
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aG, dO)
	a = m.M
	if L == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		r = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bE + 1
	r = L
N:
	bH = 0
	bI = Fn9220(m, D, r)
	a = m.M
	if bH <= bI {
		goto aM
	}
	cw = r
	cx = bH
	cy = 235
	goto K
aL:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aN
	}
	dP = m.G8
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bF, dQ)
	a = m.M
	if dR == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bG = Fn9102(m, aG)
	a = m.M
	if bG == 0 {
		goto L
	}
	r = bG
	goto N
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bI == 0 {
		goto aO
	}
	aH = 236
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[326])))
	o = Fn9080(m, dT)
	a = m.M
	if o == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dV = m.G32
	if dU == dV {
		goto aP
	}
	P = 0
	s = o
	ae = -2147483647
	af = b + 84
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	Q = Fn9083(m, s, af, ae, 0)
	a = m.M
	Fn9066(m, P)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if Q == 0 {
		e = c
		f = aH
		g = d
		goto a
	}
	aK = 0
	Fn9136(m, Q, aK, aK, aK)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		e = c
		f = aH
		g = d
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	bV = 236
	if bU == 0 {
		aR = Q
		aS = c
		aT = bV
		goto n
	}
	e = c
	f = bV
	g = d
	goto a
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	aL = 237
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[328])))
	bX = Fn9221(m, c, dZ)
	a = m.M
	if 0 <= bX {
		goto aR
	}
	u = c
	v = c
	w = aL
	goto c
aP:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
aT:
	aI = 2
	aJ = b + 80
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		P = O
		s = N
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	P = O
	s = N
	ae = aI
	af = aJ
	goto s
aR:
	if bX != 0 {
		goto M
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[329])))
	bY = Fn9221(m, c, d1)
	a = m.M
	if !(0 <= bY) {
		u = c
		v = c
		w = aL
		goto c
	}
	if bY != 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[330])))
	bZ = Fn9221(m, c, d3)
	a = m.M
	if !(0 <= bZ) {
		u = c
		v = c
		w = aL
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if bZ != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b2 <= ag {
		goto S
	}
	if ag <= b2>>1 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aU:
	b4 = ag + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b4
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d4+ag<<2))) = c
	aM = b4
aV:
	b5 = 240
	if aM == -1 {
		e = c
		f = b5
		g = d
		goto a
	}
	E = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if E == 0 {
		e = c
		f = b5
		g = d
		goto a
	}
	b6 = Fn9220(m, E, d)
	a = m.M
	if 0 <= b6 {
		goto aW
	}
	u = E
	v = c
	w = 240
	goto c
S:
	d5 = m.Env.PyList_Append(m, h, c)
	a = m.M
	if d5 == -1 {
		e = c
		f = 239
		g = d
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = d6
	goto aV
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if b6 == 0 {
		l = c
		goto ap
	}
	goto aB
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = m.G15
	if aN != d9 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		n = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	n = d
	goto q
aX:
	ea = m.G11
	if aN != ea {
		goto aY
	}
	eb = m.G11
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ah = ed
U:
	if ah != 0 {
		n = ah
		goto q
	}
	ca = 0
	W = ca
	X = j
	Y = ca
	Z = 241
	goto p
aY:
	ee = m.G12
	if aN == ee {
		ef = m.G12
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ah = eh
		goto U
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[331])))
	ek = m.Env.PyObject_Format(m, d, ej)
	a = m.M
	ah = ek
	goto U
aA:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	aU = h
	aV = c
	aW = ce
	aX = d
	goto av
az:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G32
	if eo == ep {
		goto aZ
	}
	ai = -2147483647
	t = j
	U = 0
	aj = b + 76
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	V = Fn9083(m, t, aj, ai, 0)
	a = m.M
	Fn9066(m, U)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cr = 241
	if V == 0 {
		e = c
		f = cr
		g = d
		goto a
	}
	aQ = 0
	Fn9136(m, V, aQ, aQ, aQ)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		e = c
		f = cr
		g = d
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	cu = 241
	if ct == 0 {
		aR = V
		aS = c
		aT = cu
		goto n
	}
	e = c
	f = cu
	g = d
	goto a
aZ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cj + 1
a0:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
a1:
	aO = 2
	aP = b + 72
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		ai = aO
		t = S
		U = T
		aj = aP
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ai = aO
	t = S
	U = T
	aj = aP
	goto t
ay:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	cD = 234
	cE = 0
	if cC != 0 {
		F = cE
		G = l
		p = ak
		H = cD
		goto d
	}
	cF = cE
	cG = k
	cH = l
	cI = ak
	cJ = cD
	goto H
}
func Fn9265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, c, c9, aD, aE, a3, aF, da, db, s, an, dc, dd, de, ao int32
	var a4, p, df, a5, dg, a6, dh, ap, di, dj, dk, a7, a8, dl, aq, aG int32
	var dm, a9, dn, aH, do, R, ba, bb, dp, dq, dr, ds, dt, bc, aI, du int32
	var bd, dv, be, dw, d, dx, aJ, bf, dy, dz, bg, e, q, dA, bh, dB int32
	var bi, dC, dD, k, bj, bk, bl, dE, aK, dF, S, bm, bn, dG, dH, dI int32
	var bo, j, bp, dJ, dK, B, aL, bq, br, bs, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bt, bu, dT, C, D, bv, bw, dU, dV, b, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, t, bH, dW, aM, dX, T, bI, bJ, dY, dZ int32
	var d0, bK, u, bL, bM, bN, bO, bP, bQ, aN, d1, d2, r, d3, d4, U int32
	var V, bR, bS, aO, aP, bT, bU, v, W, ar, as, d5, d6, X, bV, bW int32
	var aQ, bX, bY, bZ, d7, d8, d9, ea, b0, b1, b2, b3, aR, eb, ec, b4 int32
	var b5, ed, ee, b6, b7, ef, eg, b8, b9, ca, cb, eh, ei, E, aS, cc int32
	var cd, ce, ej, ek, el, em, en, eo, ep, eq, cf, cg, ch, ci, cj, ck int32
	var cl, er, F, l, cm, cn, co, es, et, n, aT, eu, cp, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, at, cq, o, cr, eG, eH, eI, cs int32
	var Y, ct, cu, eJ, eK, Z, aa, cv, cw, aU, aV, cx, cy, w, ab, au int32
	var av, ac, cz, cA, cB, cC, cD, aW, cE, cF, cG, cH, G, ad, ae, af int32
	var ag, cI, cJ, aX, cK, cL, aw, ax, ay, az, aA, aB, cM, cN, ah, ai int32
	var aj, ak, al, H, I, J, K, L, cO, cP, x, y, z, A, cQ, cR int32
	var aY, aZ, a0, a1, cS, cT, f, g, h, i, cU, N, O, P, Q, cV int32
	var cW, cX, cY, cZ, c0, aC, c1, c2, c3, am int32
	var eL, eM, eN, c4, c5, eO, eP, c6, c7 int64
	var eQ, eR float64
	_, _ = de, dk
	a2 = 0
	c8 = m.G0
	c = c8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	c9 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eL
	if l3 == a2 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 38441
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 99017
	di = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, ap+98397, c)
	a = m.M
b:
	c3 = m.G1
	Fn9099(m, c3+38416, 577, c3+1117)
	a = m.M
	am = 0
f:
	m.G0 = c + 80
	return am
v:
	if aq != 0 {
		goto aa
	}
	aG = 0
	f = aG
	g = aG
	h = aG
	i = 580
a:
	cU = m.G1
	Fn9099(m, cU+38416, i, cU+1117)
	a = m.M
	N = f
	O = g
	P = h
	Q = 0
w:
	if P == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aC == 0 {
		am = Q
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		am = Q
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c2
	if c2 != 0 {
		am = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = Q
	goto f
ab:
	dl = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	aq = dl
	goto v
ac:
	if s == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	df = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[333])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a6 == 0 {
		goto ab
	}
	dh = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	aq = dh
	goto v
t:
	if l2 != 1 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	p = ao
	goto n
u:
	aF = 0
	da = m.G1
	db = Fn9199(m, l3, l1+l2<<2, c+64, aF, c+52, l2, aD, da+38441, aF)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db < aF {
		goto ac
	}
	if l2 != 0 {
		p = s
		goto n
	}
	if s != 0 {
		p = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an + 38441
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an + 99017
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, an+98397, c+32)
	a = m.M
	goto b
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	goto u
aa:
	dm = m.G5
	if aq != dm {
		d = aq
		goto af
	}
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[318])))
	aH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[319])))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aH, do)
	a = m.M
	if R == 0 {
		goto ag
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		aI = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	aI = R
x:
	du = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bd {
		goto y
	}
	dv = m.G5
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = be
	if be != 0 {
		goto y
	}
	dw = m.G5
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
y:
	d = aI
af:
	dx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[334])))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		bg = aJ
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[334])))
	bg = dz
ah:
	e = bg
	q = 0
ai:
	dA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[335])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bi == 0 {
		goto aj
	}
	dC = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, p, bh)
	a = m.M
	k = dC
ak:
	bj = 585
	if k != 0 {
		goto al
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
z:
	cT = 0
	f = cT
	g = cT
	h = cS
	i = 582
	goto a
ag:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto am
	}
	dp = m.G8
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.G5
	ds = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if ds == 0 {
		cS = dr
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	dt = m.G5
	bc = Fn9102(m, aH)
	a = m.M
	if bc == 0 {
		cS = dt
		goto z
	}
	aI = bc
	goto x
o:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	f = aZ
	g = a0
	h = d
	i = a1
	goto a
g:
	if x == 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		f = y
		g = z
		h = d
		i = A
		goto a
	}
	aY = x
	aZ = y
	a0 = z
	a1 = A
	goto o
h:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		x = H
		y = J
		z = K
		A = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = H
	y = J
	z = K
	A = L
	goto g
i:
	if ai == 0 {
		x = ah
		y = aj
		z = ak
		A = al
		goto g
	}
	H = ah
	I = ai
	J = aj
	K = ak
	L = al
	goto h
A:
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		ah = aw
		ai = ax
		aj = ay
		ak = az
		al = aA
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = aw
	ai = ax
	aj = ay
	ak = az
	al = aA
	goto i
B:
	aw = cK
	ax = k
	ay = q
	az = e
	aA = cL
	aB = k
	goto A
C:
	cK = 0
	cL = 585
	goto B
j:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aX = 0
	if ag == aX {
		ah = aX
		ai = ad
		aj = b
		ak = ae
		al = af
		goto i
	}
	aw = aX
	ax = ad
	ay = b
	az = ae
	aA = af
	aB = ag
	goto A
E:
	cH = 0
	G = t
	ad = cH
	ae = e
	af = 586
	ag = cH
	goto j
an:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[325])))
	n = Fn9080(m, et)
	a = m.M
	if n != 0 {
		goto ao
	}
	f = b
	g = l
	h = d
	i = 600
	goto a
aj:
	dD = m.Env.PyObject_GetAttr(m, p, bh)
	a = m.M
	k = dD
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bk + 1
ap:
	bl = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[318])))
	aK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[320])))
	dF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aK, dF)
	a = m.M
	if S == 0 {
		goto aq
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		j = S
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
	j = S
F:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = m.G11
	dK = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[321])))
	if bp != dJ {
		goto ar
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aL&1 == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		D = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	D = B
G:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	b = m.Env.PyObject_VectorcallMethod(m, dV, c+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if b != 0 {
		goto at
	}
	f = q
	g = e
	h = d
	i = bj
	goto a
aq:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto au
	}
	dG = m.G8
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bn, dH)
	a = m.M
	if dI == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bo = Fn9102(m, aK)
	a = m.M
	if bo == 0 {
		goto C
	}
	j = bo
	goto F
c:
	if C != 0 {
		D = C
		goto G
	}
	cK = j
	cL = 585
	goto B
av:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if br != 0 {
		goto aw
	}
	bu = bt
ax:
	dT = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	C = dT
	goto c
ar:
	dQ = m.G12
	if bp != dQ {
		goto ay
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(eQ, float64(1)))
	a = m.M
	C = dR
	goto c
as:
	br = aL & 2
	bs = int32(uint32(aL) >> 3)
	if bs == 1 {
		goto av
	}
	if bs != 2 {
		goto az
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	c4 = eM<<30 | eN
	if br != 0 {
		goto aA
	}
	c5 = c4
aB:
	dL = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	C = dL
	goto c
az:
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	C = dP
	goto c
aA:
	c5 = 0 - c4
	goto aB
ay:
	dS = m.Env.PyNumber_Add(m, j, B)
	a = m.M
	C = dS
	goto c
aw:
	bu = 0 - bt
	goto ax
at:
	if q == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bF = 586
	bG = m.Env.PyObject_Size(m, b)
	a = m.M
	if bG == -1 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, bG)
	a = m.M
	if t == 0 {
		f = b
		g = e
		h = d
		i = bF
		goto a
	}
	bH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[318])))
	aM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[320])))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aM, dX)
	a = m.M
	if T == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		u = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
	u = T
L:
	bL = 0
	bM = Fn9220(m, t, u)
	a = m.M
	if bL <= bM {
		goto aD
	}
	G = t
	ad = u
	ae = e
	af = 586
	ag = bL
	goto j
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aE
	}
	dY = m.G8
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bJ, dZ)
	a = m.M
	if d0 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bK = Fn9102(m, aM)
	a = m.M
	if bK == 0 {
		goto E
	}
	u = bK
	goto L
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	if bM == 0 {
		goto aF
	}
	aN = 587
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[326])))
	r = Fn9080(m, d2)
	a = m.M
	if r == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d4 = m.G32
	if d3 == d4 {
		goto aG
	}
	v = r
	W = 0
	ar = -2147483647
	as = c + 68
q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d6
	X = Fn9083(m, v, as, ar, 0)
	a = m.M
	Fn9066(m, W)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if X == 0 {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	aQ = 0
	Fn9136(m, X, aQ, aQ, aQ)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		f = b
		g = e
		h = d
		i = aN
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 587
	if bY != 0 {
		f = b
		g = e
		h = d
		i = bZ
		goto a
	}
	aY = X
	aZ = b
	a0 = e
	a1 = bZ
	goto o
aF:
	d7 = m.G33
	if b == d7 {
		goto P
	}
	d8 = m.G34
	if b == d8 {
		goto P
	}
	d9 = m.G5
	if b != d9 {
		goto aH
	}
P:
	ea = m.G33
	b1 = base.B2i32(b == ea)
aI:
	if b1 == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 1
aJ:
	b3 = 0
	aR = 592
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[328])))
	b4 = Fn9221(m, b, ec)
	a = m.M
	if b3 <= b4 {
		goto aK
	}
	H = b3
	I = b
	J = b
	K = e
	L = aR
	goto h
aG:
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bR + 1
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bS + 1
aM:
	aO = 2
	aP = c + 64
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		v = U
		W = V
		ar = aO
		as = aP
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	v = U
	W = V
	ar = aO
	as = aP
	goto q
aH:
	b0 = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aI
	}
	f = b
	g = e
	h = d
	i = 588
	goto a
r:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	co = Fn9220(m, l, d)
	a = m.M
	if 0 <= co {
		goto aN
	}
	f = b
	g = l
	h = d
	i = 599
	goto a
e:
	if F != 0 {
		l = F
		goto r
	}
	f = b
	g = e
	h = d
	i = 598
	goto a
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cd != 0 {
		goto aP
	}
	cl = ck
aQ:
	er = m.Env.PyLong_FromLong(m, cl+1)
	a = m.M
	F = er
	goto e
d:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		N = b
		O = e
		P = d
		Q = ch
		goto w
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	N = b
	O = e
	P = d
	Q = cj
	goto w
aK:
	if b4 != 0 {
		goto R
	}
	b5 = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[329])))
	b6 = Fn9221(m, b, ee)
	a = m.M
	if b5 <= b6 {
		goto aR
	}
	H = b5
	I = b
	J = b
	K = e
	L = aR
	goto h
R:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
aR:
	if b6 != 0 {
		goto R
	}
	b7 = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[330])))
	b8 = Fn9221(m, b, eg)
	a = m.M
	if !(b7 <= b8) {
		H = b7
		I = b
		J = b
		K = e
		L = aR
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	if b8 != 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G11
	ei = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[321])))
	if cb != eh {
		goto aS
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS&1 == 0 {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		l = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	l = E
	goto r
aS:
	eo = m.G12
	if cb != eo {
		goto aU
	}
	eR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ep = m.Env.PyFloat_FromDouble(m, base.F64_add(eR, float64(1)))
	a = m.M
	F = ep
	goto e
aT:
	cd = aS & 2
	ce = int32(uint32(aS) >> 3)
	if ce == 1 {
		goto aO
	}
	if ce != 2 {
		goto aV
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eO<<30 | eP
	if cd != 0 {
		goto aW
	}
	c7 = c6
aX:
	ej = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = ej
	goto e
aV:
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)+48))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.T0[em].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	F = en
	goto e
aW:
	c7 = 0 - c6
	goto aX
aU:
	eq = m.Env.PyNumber_InPlaceAdd(m, e, E)
	a = m.M
	F = eq
	goto e
aP:
	cl = 0 - ck
	goto aQ
aN:
	if co == 0 {
		e = l
		q = b
		goto ai
	}
	goto an
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G15
	if aT != eu {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		o = d
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
	o = d
T:
	cr = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	eI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn9202(m, c+64, 3, eI+23, cs<<25>>31+int32(uint32(cs)>>2)&7)
	a = m.M
	if Y != 0 {
		goto aZ
	}
	G = n
	ad = 0
	ae = l
	af = 600
	ag = o
	goto j
aY:
	ev = m.G11
	if aT != ev {
		goto a0
	}
	ew = m.G11
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	at = ey
U:
	if at != 0 {
		o = at
		goto T
	}
	cq = 0
	G = n
	ad = cq
	ae = l
	af = 600
	ag = cq
	goto j
a0:
	ez = m.G12
	if aT == ez {
		eA = m.G12
		eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
		eC = m.T0[eB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		at = eC
		goto U
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[331])))
	eF = m.Env.PyObject_Format(m, d, eE)
	a = m.M
	at = eF
	goto U
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eK = m.G32
	if eJ == eK {
		goto a1
	}
	w = n
	ab = 0
	au = -2147483647
	av = c + 60
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	ac = Fn9083(m, w, av, au, 0)
	a = m.M
	Fn9066(m, ab)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cD = 600
	if ac != 0 {
		goto a2
	}
	f = b
	g = l
	h = d
	i = cD
	goto a
a1:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
a4:
	aU = 2
	aV = c + 56
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		w = Z
		ab = aa
		au = aU
		av = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = Z
	ab = aa
	au = aU
	av = aV
	goto s
a2:
	aW = 0
	Fn9136(m, ac, aW, aW, aW)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(cE <= 1073741823) {
		f = b
		g = l
		h = d
		i = cD
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	cG = 600
	if cF == 0 {
		aY = ac
		aZ = b
		a0 = l
		a1 = cG
		goto o
	}
	f = b
	g = l
	h = d
	i = cG
	goto a
}
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[338])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 46252
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 99017
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, am+98397, b+96)
	a = m.M
b:
	de = m.G1
	Fn9809(m, de+46216, 1049, de+3661)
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
	Fn9809(m, c1+46216, I, c1+3661)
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
	eA = Fn10005(m)
	a = m.M
	if eA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	cQ = m.G1
	if A != 0 {
		goto ae
	}
	cR = 26280
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + cR
	eB = m.G39
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cQ+49410, b+80)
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
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[344])))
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
	ee = m.G16
	if ca == ee {
		goto ai
	}
	ef = m.G22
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
	Fn9809(m, bQ+46216, 1060, bQ+3661)
	a = m.M
	y = 0
	goto e
u:
	du = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[341])))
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
	dr = m.G8
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bf = Fn9816(m, aQ)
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
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[339])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[340])))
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
	di = Fn9997(m, l3, l1+l2<<2, b+152, aO, b+148, l2, aM, dh+46252, aO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak + 46252
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak + 99017
	dj = m.G26
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ak+98397, b+128)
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[342])))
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
	dA = m.G16
	if bp == dA {
		goto az
	}
	dB = m.G22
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
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[345])))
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
	dE = m.G39
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+98481, b+48)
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
	by = 26280
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dH = m.G39
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bx+49410, b+64)
	a = m.M
aJ:
	i = 0
	j = f
	k = bw
	l = 1060
	goto a
aK:
	by = 99017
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
	dM = Fn10004(m, dL, 2)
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
	dQ = m.G12
	if aX == dQ {
		goto k
	}
	dR = m.G11
	if aX != dR {
		goto aM
	}
	if c == P {
		S = aq
		goto j
	}
	goto k
aM:
	dS = m.G15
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
	dU = m.G33
	if q == dU {
		goto U
	}
	dV = m.G34
	if q == dV {
		goto U
	}
	dW = m.G5
	if q != dW {
		goto aN
	}
U:
	dX = m.G33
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
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[346])))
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
	d3 = m.G12
	if aZ == d3 {
		goto m
	}
	d4 = m.G11
	if aZ != d4 {
		goto aT
	}
	if c != Q {
		goto m
	}
	R = 0
	goto n
aT:
	d5 = m.G15
	if aZ != d5 {
		goto m
	}
	if c != Q {
		goto aR
	}
	R = 0
	goto n
aS:
	d6 = m.G33
	if r == d6 {
		goto X
	}
	d7 = m.G34
	if r == d7 {
		goto X
	}
	d8 = m.G5
	if r != d8 {
		goto aU
	}
X:
	d9 = m.G33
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
	ev = Fn10005(m)
	a = m.M
	if ev != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	ew = m.G1
	ex = m.G39
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ew+49410, b+32)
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
	Fn9809(m, cD+46216, 1063, cD+3661)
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
	ej = m.G39
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+98481, b)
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
	ck = 26280
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	em = m.G39
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cj+49410, b+16)
	a = m.M
	i = c
	j = e
	k = d
	l = ci
	goto a
a2:
	ck = 99017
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
		a5 = ep + 26280
		a6 = cv
		ax = cv
		goto x
	}
	er = m.G1
	F = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		a5 = er + 99017
		a6 = 1
		ax = 0
		goto x
	}
	es = m.G1
	X = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		a5 = es + 26280
		a6 = 2
		ax = F
		goto x
	}
	et = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eu = Fn10004(m, et, 3)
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
	cR = 99017
	goto af
}
func Fn12274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cD, b, aE, N, aF, af, aG, ag, aH, ah, aI, cE, cF, ai, aJ int32
	var aj, aK, ak, aL, O, cG, cH, cI, cJ, cK, aM, aN, al, am, cL, an int32
	var ao, v, w, cM, cN, cO, cP, aO, cQ, aP, cR, ap, c, cS, aQ, cT int32
	var cU, o, P, aR, aS, aT, cV, Q, cW, aU, cX, cY, p, aV, cZ, aW int32
	var aX, c0, aY, c1, c2, x, aZ, a0, a1, c3, c4, a2, c5, a3, c6, c7 int32
	var q, a4, a5, a6, f, c8, a7, c9, a8, da, db, g, a9, dc, ba, bb int32
	var dd, B, aq, bc, ar, bd, be, bf, bg, C, bh, as, at, au, de, df int32
	var av, bi, dg, dh, di, dj, aw, dk, dl, D, bj, R, E, bk, bl, bm int32
	var bn, dm, bo, dn, bp, do, dp, h, dq, dr, ds, dt, bq, br, bs, bt int32
	var du, bu, dv, bv, dw, dx, dy, dz, bw, bx, dA, ax, dB, F, by, bz int32
	var dC, dD, dE, bA, j, dF, bB, dG, bC, dH, dI, k, S, bD, dJ, dK int32
	var ay, az, bE, bF, bG, bH, G, y, bI, bJ, dL, dM, T, bK, bL, bM int32
	var bN, bO, bP, dN, bQ, dO, bR, dP, dQ, e, bS, dR, dS, z, aA, bT int32
	var bU, bV, dT, dU, dV, dW, dX, dY, dZ, d0, bW, bX, bY, bZ, d1, A int32
	var l, b0, b1, d2, b2, d3, b3, d4, d5, b4, b5, b6, b7, b8, b9, d6 int32
	var ca, d7, cb, d8, d9, r, ea, cc, cd, ce, cf, cg, U, V, ch, ci int32
	var s, t, u, cj, ck, H, I, W, X, cl, cm, aB, aC, d, cn, n int32
	var i, Y, co, cp, Z, cq, cr, aa, cs, ct, J, ab, eb, ec, ed, ac int32
	var cu, cv, ad, cw, cx, ae, cy, cz, cA, K, L int32
	var ee, ef, eg, eh, cB, cC int64
	var ei float64
	_, _ = cI, ed
	aD = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aD {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 69302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 26280
	cG = m.G26
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, O+98397, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	cA = m.G1
	Fn12152(m, cA+69259, 206, cA+3385)
	a = m.M
	K = 0
	L = b
g:
	m.G0 = L + 96
	return K
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 69302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 26280
	eb = m.G26
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ab+98397, b+32)
	a = m.M
	goto e
V:
	J = w + 2
	goto b
W:
	J = w + 3
	goto b
X:
	J = l2 + am
	goto b
h:
	cQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[349])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aQ == 0 {
		goto Y
	}
	cT = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = cT
Z:
	if o != 0 {
		goto aa
	}
	d = 207
a:
	cn = m.G1
	Fn12152(m, cn+69259, d, cn+3385)
	a = m.M
	n = 0
	i = b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if Y == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if Z == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if aa == 0 {
		K = n
		L = i
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		K = n
		L = i
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		K = n
		L = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	L = i
	goto g
x:
	aM = 3
	aN = l2 & aM
	if aN == aM {
		ao = l2
		goto ab
	}
	al = b + 80 + l2<<2
	am = 0
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if cL == 0 {
		goto X
	}
	an = am + 1
	if aN^an != 3 {
		al = al + 4
		am = an
		goto ac
	}
	ao = l2 + an
ab:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ao<<2
	w = ao
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = w
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ae
	}
	J = w + 1
	goto b
S:
	cJ = m.G1
	cK = Fn12239(m, l3, aF, b+64, b+80, l2, N, cJ+69302)
	a = m.M
	if cK < 0 {
		goto e
	}
	goto x
u:
	if l2 != 3 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	cE = m.G1
	cF = Fn12239(m, l3, aF, b+64, b+80, l2, N, cE+69302)
	a = m.M
	if cF < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	goto v
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto w
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto W
	}
	aO = w + 4
	if aO != 3 {
		v = v + 16
		w = aO
		goto ad
	}
	goto h
Y:
	cU = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = cU
	goto Z
aa:
	P = 0
	aR = m.Env.PySequence_Contains(m, o, ap)
	a = m.M
	if P <= aR {
		goto al
	}
	s = o
	t = P
	u = 207
j:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		H = t
		I = u
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		H = t
		I = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = t
	I = u
r:
	if H == 0 {
		d = I
		goto a
	}
	W = H
	X = I
am:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		d = X
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		d = X
		goto a
	}
	aB = W
	aC = X
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto a
al:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR != 1 {
		goto an
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[349])))
	if Q == 0 {
		goto ao
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	p = cX
ap:
	if p != 0 {
		goto aq
	}
	d = 208
	goto a
A:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		d = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci == 0 {
		aB = U
		aC = V
		goto y
	}
	d = V
	goto a
c:
	d6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[349])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cb == 0 {
		goto ar
	}
	d8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = d8
as:
	if r != 0 {
		goto at
	}
	d = 218
	goto a
an:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[350])))
	if Q == 0 {
		goto au
	}
	c1 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	x = c1
av:
	aZ = 209
	if x == 0 {
		d = aZ
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	c3 = m.G5
	if x == c3 {
		goto c
	}
	c4 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[349])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto aw
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	q = c6
ax:
	if q == 0 {
		d = aZ
		goto a
	}
	a4 = m.Env.PyObject_Size(m, q)
	a = m.M
	if a4 != -1 {
		goto ay
	}
	s = q
	t = P
	u = 209
	goto j
ao:
	cY = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	p = cY
	goto ap
aq:
	aV = 0
	cZ = m.Env.PyObject_DelItem(m, p, ap)
	a = m.M
	if !(aV <= cZ) {
		s = p
		t = aV
		u = 208
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
au:
	c2 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	x = c2
	goto av
aw:
	c7 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	q = c7
	goto ax
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, a4)
	a = m.M
	if f == 0 {
		d = 209
		goto a
	}
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[350])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto az
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	g = da
aA:
	a9 = 209
	if g == 0 {
		s = f
		t = P
		u = a9
		goto j
	}
	dc = m.G5
	if f == dc {
		goto D
	}
	ba = 1
	if f == g {
		E = ba
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G11
	if bb != dd {
		goto aB
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != aq {
		goto aC
	}
	C = int32(uint32(B) >> 3)
aD:
	if C == 0 {
		E = ba
		goto k
	}
	if C == 1 {
		goto aE
	}
	bh = C<<2 + 8
	as = C
	at = f + bh
	au = g + bh
aF:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	av = de - df
	if uint32(as) < 2 {
		D = av
		goto E
	}
	bi = -4
	if av == 0 {
		as = as + -1
		at = at + bi
		au = au + bi
		goto aF
	}
	D = av
E:
	if D != 0 {
		goto aG
	}
	E = 1
k:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if E == 0 {
		goto c
	}
	dm = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[351])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bp == 0 {
		goto aH
	}
	do = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = do
aI:
	if h != 0 {
		goto aJ
	}
	d = 210
	goto a
az:
	db = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	g = db
	goto aA
l:
	E = int32(uint32(R^-1) >> 31)
	goto k
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = dk - dl
	goto E
H:
	if 0 <= aw {
		E = aw
		goto k
	}
	s = f
	t = g
	u = a9
	goto j
D:
	di = m.Env.PyObject_RichCompare(m, f, g, int32(5))
	a = m.M
	dj = Fn12253(m, di)
	a = m.M
	aw = dj
	goto H
aB:
	dg = m.G12
	if bb != dg {
		goto D
	}
	dh = Fn12275(m, f, g)
	a = m.M
	aw = dh
	goto H
aC:
	bc = 3
	ar = B & bc
	bd = aq & bc
	if !(uint32(ar) <= uint32(bd)) {
		R = -1
		goto l
	}
	if !(uint32(bd) <= uint32(ar)) {
		R = 1
		goto l
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(aq)>>(uint(be)%32))) * (1 - ar)
	if bg != 0 {
		R = bg
		goto l
	}
	C = bf
	goto aD
aG:
	if B&2 != 0 {
		goto aK
	}
	bj = D
aL:
	R = bj
	goto l
aK:
	bj = 0 - D
	goto aL
aH:
	dp = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dp
	goto aI
aJ:
	dq = m.G33
	if h == dq {
		goto I
	}
	dr = m.G34
	if h == dr {
		goto I
	}
	ds = m.G5
	if h != ds {
		goto aM
	}
I:
	dt = m.G33
	br = base.B2i32(h == dt)
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if br != 0 {
		goto m
	}
	du = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[351])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bv == 0 {
		goto aO
	}
	dw = m.G33
	dx = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, dw)
	a = m.M
	bw = dx
aP:
	if 0 <= bw {
		goto aQ
	}
	d = 211
	goto a
aM:
	bq = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aN
	}
	H = h
	I = 210
	goto r
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[352])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b3 == 0 {
		goto aR
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, l)
	a = m.M
	b4 = d4
aS:
	if 0 <= b4 {
		goto aT
	}
	U = l
	V = 215
	goto A
d:
	if A != 0 {
		l = A
		goto s
	}
	W = e
	X = 215
	goto am
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bU != 0 {
		goto aV
	}
	bZ = bY
aW:
	d1 = m.Env.PyLong_FromLong(m, bZ+1)
	a = m.M
	A = d1
	goto d
aX:
	if S <= 1073741823 {
		goto aY
	}
	d = 212
	goto a
m:
	dN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[352])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bR == 0 {
		goto aZ
	}
	dP = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	e = dP
a0:
	if e != 0 {
		goto a1
	}
	d = 215
	goto a
aO:
	dy = m.G33
	dz = m.Env.PyObject_SetAttr(m, c, bu, dy)
	a = m.M
	bw = dz
	goto aP
aQ:
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[353])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[354])))
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ax, dB)
	a = m.M
	if F == 0 {
		goto a2
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	j = F
L:
	dF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[355])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bC == 0 {
		goto a3
	}
	dH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	k = dH
a4:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto aX
	}
	if 1073741823 < S {
		goto M
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G32
	if dJ == dK {
		goto a5
	}
	G = k
	y = 0
	bI = b + 68
	bJ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	T = Fn12145(m, G, bI, bJ)
	a = m.M
	if y == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if T != 0 {
		goto a7
	}
	d = 212
	goto a
a2:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	dC = m.G8
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bz, dD)
	a = m.M
	if dE != 0 {
		goto a8
	}
	d = 212
	goto a
O:
	bA = Fn12155(m, ax)
	a = m.M
	if bA != 0 {
		j = bA
		goto L
	}
	d = 212
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a3:
	dI = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	k = dI
	goto a4
a5:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	G = ay
	y = az
	bI = b + 64
	bJ = 2
	goto a6
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto m
aZ:
	dQ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	e = dQ
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G11
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[357])))
	if bS != dR {
		goto bb
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA&1 == 0 {
		goto bc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		l = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	l = z
	goto s
bb:
	dY = m.G12
	if bS != dY {
		goto bd
	}
	ei = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, float64(1)))
	a = m.M
	A = dZ
	goto d
bc:
	bU = aA & 2
	bV = int32(uint32(aA) >> 3)
	if bV == 1 {
		goto aU
	}
	if bV != 2 {
		goto be
	}
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cB = eg<<30 | eh
	if bU != 0 {
		goto bf
	}
	cC = cB
bg:
	dT = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	A = dT
	goto d
be:
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	A = dX
	goto d
bf:
	cC = 0 - cB
	goto bg
bd:
	d0 = m.Env.PyNumber_InPlaceAdd(m, e, z)
	a = m.M
	A = d0
	goto d
aY:
	bW = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 212
	if bW != 0 {
		d = bX
		goto a
	}
	aB = j
	aC = bX
	goto y
aV:
	bZ = 0 - bY
	goto aW
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, b2, l)
	a = m.M
	b4 = d5
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		n = b7
		i = b
		goto i
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	n = b9
	i = b
	goto i
ar:
	d9 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = d9
	goto as
at:
	ea = m.Env.PyObject_SetItem(m, r, ap, cR)
	a = m.M
	if !(0 <= ea) {
		U = r
		V = 218
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		n = ce
		i = b
		goto i
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	n = cg
	i = b
	goto i
}
