//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p95"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 10615
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29272, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106982, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 16707
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 107542
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aE+106922, b+48)
	a = m.M
a:
	dV = m.G1
	Fn277(m, dV+22434, 977, dV+2009)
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
	Fn277(m, dH+22434, ad, dH+2009)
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
	Fn277(m, bJ+22434, 983, bJ+2009)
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
	dZ = Fn411(m, l3, l1+l2<<2, b+112, bh, b+108, l2, bf, dY+22438, bh)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 107542
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aC+106922, b+80)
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
	eU = m.Env.PyErr_Format(m, eT, eR+55781, b+32)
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
	aT = ez + 29282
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
	ev = m.Env.PyErr_Format(m, eu, es+107006, b)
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
	cs = 29282
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr + cs
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cr+55781, b+16)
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
	cs = 107542
	goto aR
aK:
	eB = m.G1
	cF = 0
	A = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		aS = 1
		aT = eB + 107542
		ax = 0
		ay = cF
		goto i
	}
	eC = m.G1
	aa = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aa == 0 {
		aS = 2
		aT = eC + 29282
		ax = A
		ay = cF
		goto i
	}
	eD = m.G1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if au == 0 {
		aS = 3
		aT = eD + 29282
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 72977
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 107542
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ab+106922, b+16)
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
	Fn780(m, aY+72950, 2847, aY+2244)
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
	Fn780(m, cR+72950, F, cR+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT + 72977
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aT+97034, b+48)
	a = m.M
	goto c
U:
	aC = 0
	de = m.G1
	df = Fn927(m, l3, aR, b+96, aC, b+88, l2, aa, de+72977, aC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 72977
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 107542
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+106922, b+64)
	a = m.M
	goto c
v:
	if l2 != 1 {
		goto W
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 72977
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aB+97034, b)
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
	c6 = Fn927(m, l3, aR, b+96, aA, b+88, l2, aa, c5+72977, aA)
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
	Fn780(m, cS+72950, s, cS+2244)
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
	Fn780(m, a9+72950, 2849, a9+2244)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bo {
		c = aF
		goto G
	}
	br = bo
	bs = bn + 915076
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
	bs = bp + 915072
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
	d3 = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 68221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 107542
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, ak+106922, b+32)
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
	Fn1332(m, cR+68191, 69, cR+2799)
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
	Fn1332(m, cC+68191, cv, cC+2799)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[22])))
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
	cV = Fn1408(m, l3, l1+l2<<2, b+96, c, b+92, l2, ax, cU+68221, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 68221
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai + 107542
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ai+106922, b+64)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[23])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[22])))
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 21364
	dh = m.G4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bb+107182, b)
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
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[25])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[26])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[27])))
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
	B = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[25])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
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
	m.Env.PyErr_SetString(m, d1, dZ+49217)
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
	o = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[28])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aI:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[22])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[29])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[30])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO
		dP = m.G16
		dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
		dR = m.Env.PyErr_Format(m, dQ, b1+29047, b+16)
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
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cs
	dS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 73313
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + 29282
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+106922, c)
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
	Fn1541(m, cq+73262, 413, cq+1088)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 73313
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 29282
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, X+106922, c+32)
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
	cF = m.G26
	if b == cF {
		goto v
	}
	cG = m.G14
	if b == cG {
		goto v
	}
	cH = m.G5
	if b != cH {
		goto X
	}
v:
	cI = m.G26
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
	cz = Fn1588(m, l3, aq, c+56, c+72, l2, Q, cy+73313)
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
	cu = Fn1588(m, l3, aq, c+56, c+72, l2, Q, ct+73313)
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
	Fn1541(m, cf+73262, d, cf+1088)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[33])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	ah = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[36])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[37])))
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
	cP = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aJ, cQ)
	a = m.M
	if cR == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aK = Fn1543(m, ah)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[38])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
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
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a0, c3)
	a = m.M
	if c4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a1 = Fn1543(m, ai)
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[40])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[41])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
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
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bg, dj)
	a = m.M
	if dk == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bh = Fn1543(m, ak)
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
	bY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[44])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[38])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[39])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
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
	dx = m.G20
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
	bF = Fn1543(m, al)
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
	bH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[38])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[39])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[43])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[40])))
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
	dC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 64488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29282
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+106922, b)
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
	Fn2925(m, ce+64373, 137, ce+873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 64488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29282
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+106922, b+32)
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
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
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
	Fn2925(m, b1+64373, f, b1+873)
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
	cm = Fn3010(m, l3, az, b+64, ae, b+80, l2, G, cl+64488, ae)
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
	ch = Fn3010(m, l3, az, b+64, aa, b+80, l2, G, cg+64488, aa)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[50])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[51])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[52])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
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
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cZ, b, c0, ao, ap, aN, aq, c1, c2, x, X, c3, c4, c5, Y int32
	var aO, c, aP, aQ, c6, c7, c8, aR, aS, c9, ar, da, H, aT, Z, db int32
	var dc, dd, aU, aV, aW, de, df, dg, aX, k, dh, aY, di, aZ, dj, dk int32
	var i, a0, a1, a2, dl, dm, aa, ab, a3, a4, a5, a6, F, I, a7, a8 int32
	var a9, j, ba, bb, bc, bd, be, bf, dn, do, dp, dq, bg, dr, bh, l int32
	var bi, ds, bj, dt, du, dv, bk, dw, dx, bl, dy, bm, bn, bo, bp, y int32
	var bq, br, bs, dz, dA, as, at, bt, bu, dB, ac, ad, J, au, av, bv int32
	var d, bw, dC, dD, bx, by, bz, ae, dE, bA, e, bB, aw, f, t, dF int32
	var dG, bC, dH, ax, bD, ay, bE, bF, az, aA, bG, aB, bH, dI, dJ, dK int32
	var bI, bJ, bK, bL, bM, aC, K, bN, bO, bP, dL, aD, dM, L, bQ, bR int32
	var dN, dO, dP, bS, n, dQ, dR, aE, aF, bT, bU, bV, bW, N, G, bX int32
	var bY, bZ, z, b0, b1, b2, b3, dS, aG, dT, dU, b4, b5, af, ag, aH int32
	var b6, b7, b8, o, b9, ca, cb, p, q, ah, dV, O, cc, cd, P, ce int32
	var cf, aI, cg, dW, aJ, dX, Q, ch, ci, dY, dZ, d0, cj, r, d1, d2 int32
	var ai, aK, ck, cl, cm, cn, R, co, cp, cq, cr, d3, aj, cs, ct, cu int32
	var cv, S, d4, aL, cw, cx, cy, cz, T, U, cA, cB, ak, cC, cD, A int32
	var B, C, u, v, w, cE, cF, D, E, V, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, g, s, al, cP, cQ, cR, cS, am, cT, cU, cV, h, an int32
	var cW, cX, cY, W int32
	var d5 int64
	_, _, _ = c5, dd, dv
	aM = 0
	cZ = m.G0
	b = cZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	c0 = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	if l3 == aM {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 18361
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 107542
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, Z+106922, b+16)
	a = m.M
d:
	cY = m.G1
	Fn6255(m, cY+18345, 347, cY+2714)
	a = m.M
	W = 0
f:
	m.G0 = b + 96
	return W
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		W = h
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		W = h
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cX
	if cX != 0 {
		W = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = h
	goto f
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	cV = m.G1
	Fn6255(m, cV+18345, s, cV+2714)
	a = m.M
	h = 0
	goto a
C:
	g = 0
	s = 350
	goto b
g:
	h = c
	goto a
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if cI == 0 {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
	goto g
h:
	V = 0
	if D == V {
		g = V
		s = E
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		g = V
		s = E
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		g = V
		s = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = V
	s = E
	goto b
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if bh&536870912 == 0 {
		goto ae
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto af
	}
	g = 0
	s = 352
	goto b
n:
	dh = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[56])))
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aZ == 0 {
		goto ag
	}
	dj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, k, aY)
	a = m.M
	i = dj
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	a0 = 350
	if i == 0 {
		g = k
		s = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G32
	if dl == dm {
		goto ai
	}
	F = 0
	I = i
	a7 = b + 76
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a9 = 0
	j = Fn6235(m, I, a7, a8, a9)
	a = m.M
	if F == a9 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if j == bf {
		g = bc
		s = a0
		goto b
	}
	dn = m.G26
	if j == dn {
		goto H
	}
	do = m.G14
	if j == do {
		goto H
	}
	dp = m.G5
	if j != dp {
		goto ak
	}
H:
	dq = m.G26
	cI = base.B2i32(j == dq)
	goto D
al:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto am
	}
	de = m.G20
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, aW, df)
	a = m.M
	if dg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aX = Fn6258(m, ar)
	a = m.M
	if aX == 0 {
		goto C
	}
	k = aX
	goto n
an:
	if x == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
p:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = m.G25
	if aQ == c6 {
		goto ao
	}
	c7 = m.G25
	c8 = m.Env.PyType_IsSubtype(m, aQ, c7)
	a = m.M
	if c8 == 0 {
		goto ad
	}
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	aS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[58])))
	da = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ar, da)
	a = m.M
	if H == aR {
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		k = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
	k = H
	goto n
A:
	if l2 != 1 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	c = Y
	goto p
B:
	aq = 0
	c1 = m.G1
	c2 = Fn6687(m, l3, l1+l2<<2, b+72, aq, b+68, l2, ao, c1+18361, aq)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 < aq {
		goto an
	}
	if l2 != 0 {
		c = x
		goto p
	}
	if x != 0 {
		c = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 18361
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 107542
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+106922, b+48)
	a = m.M
	goto d
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto B
ag:
	dk = m.Env.PyObject_GetAttr(m, k, aY)
	a = m.M
	i = dk
	goto ah
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	F = aa
	I = ab
	a7 = b + 72
	a8 = 2
	goto aj
ak:
	bg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bg {
		cI = bg
		goto D
	}
	D = j
	E = 350
	goto h
e:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		D = v
		E = w
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		D = v
		E = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = v
	E = w
	goto h
c:
	u = A
	v = B
	w = C
	goto e
J:
	cb = 0
	p = cb
	q = cb
	ah = b + 88
q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	dV = Fn6736(m, o, b9, b+84, b+88, b+92, ca)
	a = m.M
	switch dV + 1 {
	case 0:
		T = p
		U = q
		goto K
	case 1:
		goto at
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	cg = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[57])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[59])))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aJ, dX)
	a = m.M
	if Q == aI {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		r = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch + 1
	r = Q
L:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G32
	if d1 == d2 {
		goto av
	}
	R = r
	co = 0
	cp = -2147483647
	cq = b + 76
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	cr = 0
	d3 = Fn6235(m, R, cq, cp, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d3
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == cr {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto M
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto i
	}
	d4 = m.Env.PyDict_SetItem(m, l, O, S)
	a = m.M
	if d4 != 0 {
		goto i
	}
	aL = b + 92
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		p = P
		q = O
		ah = aL
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		p = P
		q = O
		ah = aL
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = P
	q = O
	ah = aL
	goto q
N:
	o = y
	b9 = 0
	ca = bp
	goto J
ae:
	if bh&33554432 == 0 {
		goto ax
	}
	bv = 0
	d = m.Env.PyList_New(m, bv)
	a = m.M
	if d != 0 {
		goto ay
	}
	g = bv
	s = 354
	goto b
af:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	ds = m.G5
	if c != ds {
		goto az
	}
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 21364
	dt = m.G4
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bj+107182, b)
	a = m.M
	br = bi
aA:
	u = l
	v = br
	w = 352
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	if J != 0 {
		o = J
		b9 = au
		ca = av
		goto J
	}
	u = l
	v = 0
	w = 352
	goto e
j:
	J = ac
	au = ad
	av = 0
	goto u
aB:
	dB = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ac = dB
	ad = 0
	goto j
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dz = m.G13
	if bs == dz {
		goto N
	}
	dA = m.G11
	if bs == dA {
		goto N
	}
	as = m.Env.PyObject_GetIter(m, y)
	a = m.M
	at = 0
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		ac = as
		ad = at
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		ac = as
		ad = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ac = as
	ad = at
	goto j
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G9
	dx = m.G1
	if bk == dw {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[60])))
	dy = m.G10
	if bk != dy {
		goto aE
	}
aD:
	bm = m.Env.PyDict_Size(m, c)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		J = c
		au = bm
		av = 1
		goto u
	}
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + bo
	J = c
	au = bm
	av = bo
	goto u
aE:
	if bl == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bp = 0
	y = m.Env.PyObject_VectorcallMethod(m, bl, b+72, int32(-2147483647), bp)
	a = m.M
	if y != 0 {
		goto aC
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = bq
	goto aA
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	goto g
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G11
	if bw == dC {
		goto aF
	}
	dD = m.G13
	if bw != dD {
		goto aG
	}
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		by = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
	by = 0
aH:
	e = c
	bB = by
	aw = 0
aI:
	f = 0
	t = bB
O:
	if aw != 0 {
		goto aJ
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF != dG {
		goto aK
	}
	if bC <= t {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dH+t<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bD < 1073741824 {
		bF = bD
		az = ax
		goto Q
	}
	aA = ax
R:
	aC = t + 1
	K = aA
aL:
	if f == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bP = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[57])))
	aD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[59])))
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aD, dM)
	a = m.M
	if L == 0 {
		goto aM
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		n = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ + 1
	n = L
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G32
	if dQ == dR {
		goto aN
	}
	N = n
	G = 0
	bX = -2147483647
	bY = b + 76
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bZ = 0
	z = Fn6235(m, N, bY, bX, bZ)
	a = m.M
	if G == bZ {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if z != 0 {
		goto aP
	}
	af = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	ag = K
aQ:
	aH = 354
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		A = d
		B = e
		C = aH
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		A = d
		B = e
		C = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = d
	v = e
	w = aH
	goto e
aG:
	bz = 354
	ae = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ae == 0 {
		u = d
		v = 0
		w = bz
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	if bA == 0 {
		A = d
		B = ae
		C = bz
		goto c
	}
	e = ae
	bB = -1
	aw = bA
	goto aI
aR:
	if f != 0 {
		ag = f
		goto aQ
	}
	u = d
	v = e
	w = 354
	goto e
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		h = d
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		h = d
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = d
	goto a
P:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	goto y
aJ:
	bG = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bG != 0 {
		aC = t
		K = bG
		goto aL
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == aB {
		goto y
	}
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = Fn6292(m, bH, dJ)
	a = m.M
	if dK == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
	aA = az
	goto R
aK:
	if bC <= t {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bE {
		aA = ay
		goto R
	}
	bF = bE
	az = ay
	goto Q
aM:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto V
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bR, dO)
	a = m.M
	if dP != 0 {
		goto aS
	}
	af = 0
	goto x
V:
	bS = Fn6258(m, aD)
	a = m.M
	if bS != 0 {
		n = bS
		goto S
	}
	af = 0
	goto x
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aN:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto W
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	N = aE
	G = aF
	bX = 2
	bY = b + 72
	goto aO
aP:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(dS <= aG) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG + 1
		dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(dT+aG<<2))) = z
		f = K
		t = aC
		goto O
	}
	dU = m.Env.PyList_Append(m, d, z)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	if dU == 0 {
		f = K
		t = aC
		goto O
	}
	af = z
	goto x
K:
	if U == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	ak = 352
	if T == 0 {
		A = l
		B = o
		C = ak
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cC {
		A = l
		B = o
		C = ak
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cD
	if cD != 0 {
		A = l
		B = o
		C = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = l
	B = o
	C = ak
	goto c
i:
	T = P
	U = O
	goto K
at:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	Fn6160(m, q)
	a = m.M
	Fn6160(m, p)
	a = m.M
	h = l
	goto a
au:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aV
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ci, dZ)
	a = m.M
	if d0 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cj = Fn6258(m, aJ)
	a = m.M
	if cj == 0 {
		goto i
	}
	r = cj
	goto L
av:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ck + 1
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cl + 1
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	R = aK
	co = ai
	cp = 2
	cq = b + 72
	goto aw
ac:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		h = cM
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN + 1
	h = cO
	goto a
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
	eo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[62])))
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
	cJ = Fn8089(m, l3, l1+l2<<2, b+80, b+64, aN, Z, cI+56739)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 56739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, aO+97034, b+48)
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
	Fn8042(m, cG+56725, 80, cG+1882)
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
	Fn8042(m, cu+56725, F, cu+1882)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 56739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29282
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, K+106922, b+16)
	a = m.M
	goto a
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 56739
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ab+97034, b)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[64])))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[67])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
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
	Fn8042(m, bq+56725, 89, bq+1882)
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[71])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[71])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[73])))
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
	Fn8042(m, cg+56725, 90, cg+1882)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[75])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[75])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[71])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[71])))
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
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cG, b, aJ, P, aK, aj, aL, ak, aM, al, aN, cH, cI, am, aO int32
	var an, aP, ao, aQ, Q, cJ, cK, cL, cM, cN, aR, aS, ap, aq, cO, ar int32
	var as, q, r, cP, cQ, cR, cS, aT, e, aU, cT, cU, aV, cV, cW, f int32
	var aW, aX, aY, w, cX, cY, cZ, x, c0, c1, l, c2, c3, at, au, aZ int32
	var a0, a1, a2, y, a3, av, a4, z, a5, a6, A, a7, a8, a9, ba, bb int32
	var c4, c5, bc, c, bd, be, B, c6, c7, c8, bf, c9, aw, da, C, bg int32
	var bh, db, dc, dd, bi, j, de, bj, df, bk, dg, dh, h, ax, bl, bm int32
	var bn, di, dj, bo, dk, dl, dm, s, bp, dn, do, ay, az, bq, br, bs int32
	var bt, D, t, bu, bv, bw, g, bx, by, bz, bA, bB, bC, dp, bD, dq int32
	var bE, dr, ds, d, bF, bG, dt, aA, du, E, bH, bI, dv, dw, dx, bJ int32
	var i, bK, dy, dz, bL, dA, dB, dC, u, bM, dD, dE, aB, aC, bN, bO int32
	var bP, bQ, F, v, bR, bS, bT, G, bU, bV, bW, bX, bY, bZ, dF, dG int32
	var R, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, S, H, T int32
	var U, V, cc, cd, W, X, Y, Z, ce, cf, I, n, aa, cg, ch, ci int32
	var aD, dH, ab, aE, aF, cj, J, ck, cl, aG, cm, o, p, cn, co, cp int32
	var dI, K, aH, L, cq, cr, cs, k, ac, ct, cu, ad, cv, cw, ae, cx int32
	var cy, N, af, dJ, dK, dL, ag, cz, cA, ah, cB, cC, ai, cD, cE, cF int32
	var O int32
	var dM, dN int64
	_, _ = cL, dL
	aI = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aJ = m.G1
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	if l3 == aI {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto t
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29282
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, Q+106922, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto i
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC
	if cC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	cF = m.G1
	Fn8164(m, cF+11172, 290, cF+1010)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cz {
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA
	if cA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, af+106922, b+32)
	a = m.M
	goto d
ad:
	N = r + 2
	goto b
ae:
	N = r + 3
	goto b
af:
	N = l2 + aq
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f != 0 {
		goto ah
	}
	aY = m.G1
	Fn8164(m, aY+11172, 291, aY+1010)
	a = m.M
	k = 0
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		O = k
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		O = k
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		O = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = k
	goto f
x:
	aR = 3
	aS = l2 & aR
	if aS == aR {
		as = l2
		goto ai
	}
	ap = b + 80 + l2<<2
	aq = 0
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cO == 0 {
		goto af
	}
	ar = aq + 1
	if aS^ar != 3 {
		ap = ap + 4
		aq = ar
		goto aj
	}
	as = l2 + ar
ai:
	if uint32(l2) < 3 {
		goto g
	}
	q = b + 80 + as<<2
	r = as
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if cP == 0 {
		N = r
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cQ != 0 {
		goto al
	}
	N = r + 1
	goto b
aa:
	cM = m.G1
	cN = Fn8358(m, l3, aK, b+64, b+80, l2, P, cM+11188)
	a = m.M
	if cN < 0 {
		goto d
	}
	goto x
t:
	if l2 != 3 {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto g
u:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	cH = m.G1
	cI = Fn8358(m, l3, aK, b+64, b+80, l2, P, cH+11188)
	a = m.M
	if cI < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto u
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto v
al:
	cR = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cR == 0 {
		goto ad
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cS == 0 {
		goto ae
	}
	aT = r + 4
	if aT != 3 {
		q = q + 16
		r = aT
		goto ak
	}
	goto g
ah:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w < 1073741824 {
		goto as
	}
	cX = m.G5
	if f != cX {
		goto m
	}
y:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
at:
	bb = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bc = 0
	c = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483646), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c != 0 {
		goto au
	}
	o = 293
	p = bc
a:
	cn = m.G1
	Fn8164(m, cn+11172, o, cn+1010)
	a = m.M
	co = 0
	cp = p
av:
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	K = co
	aH = dI
	L = cp
aw:
	if 1073741823 < aH {
		goto A
	}
	cq = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if L == 0 {
		k = K
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		k = K
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		k = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = K
	goto c
m:
	x = 292
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[82])))
	l = Fn8156(m, c1)
	a = m.M
	if l != 0 {
		goto ax
	}
	o = x
	p = 0
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cY = m.G5
	if f == cY {
		goto y
	}
	goto m
B:
	cZ = m.G5
	if f == cZ {
		goto y
	}
	goto m
ax:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c3 = m.G32
	if c2 == c3 {
		goto ay
	}
	y = l
	a3 = b + 68
	av = 0
	a4 = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	z = Fn8157(m, y, a3, a4, 0)
	a = m.M
	Fn8127(m, av)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	A = 0
	if z == A {
		o = x
		p = A
		goto a
	}
	a7 = 0
	Fn8197(m, z, a7, a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		o = x
		p = A
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		o = x
		p = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = x
	p = A
	goto a
ay:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	y = at
	a3 = b + 64
	av = au
	a4 = 3
	goto az
au:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B < 1073741824 {
		goto aC
	}
	c6 = m.G5
	if c != c6 {
		goto n
	}
E:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		k = ck
		goto c
	}
	aG = m.G5
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cm
	K = aG
	aH = cm
	L = aG
	goto aw
n:
	bf = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	aw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[84])))
	da = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aw, da)
	a = m.M
	if C == 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		j = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bg + 1
	j = C
F:
	de = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[85])))
	df = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bk == 0 {
		goto aE
	}
	dg = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, j, bj)
	a = m.M
	h = dg
aF:
	if h != 0 {
		goto aG
	}
	ax = 0
	S = ax
	H = j
	T = ax
	U = ax
	V = 294
G:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto H
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if S == 0 {
		I = T
		n = U
		aa = V
		goto o
	}
	W = S
	X = T
	Y = U
	Z = V
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		I = X
		n = Y
		aa = Z
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		I = X
		n = Y
		aa = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	I = X
	n = Y
	aa = Z
o:
	if n == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ci = m.G1
	Fn8164(m, ci+11172, aa, ci+1010)
	a = m.M
	if I != 0 {
		aD = I
		goto I
	}
	J = 0
h:
	co = J
	cp = c
	goto av
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c7 = m.G5
	if c == c7 {
		goto E
	}
	goto n
J:
	c8 = m.G5
	if c == c8 {
		goto E
	}
	goto n
q:
	o = 294
	p = c
	goto a
aD:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	db = m.G20
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bh, dc)
	a = m.M
	if dd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn8167(m, aw)
	a = m.M
	if bi == 0 {
		goto q
	}
	j = bi
	goto F
aE:
	dh = m.Env.PyObject_GetAttr(m, j, bj)
	a = m.M
	h = dh
	goto aF
K:
	if 1073741823 < aE {
		J = ab
		goto h
	}
	cj = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		J = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	J = ab
	goto h
I:
	dH = *(*int32)(unsafe.Add(a, uint32(aD)))
	ab = 0
	aE = dH
	aF = aD
	goto K
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G9
	dj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	if bn == di {
		goto aJ
	}
	dk = m.G10
	if bn != dk {
		goto aK
	}
aJ:
	dl = Fn8390(m, c, bo)
	a = m.M
	s = dl
aL:
	if s != 0 {
		goto aM
	}
	bp = 0
	W = h
	X = bp
	Y = bp
	Z = 294
	goto aH
aK:
	dm = m.Env.PyObject_GetItem(m, c, bo)
	a = m.M
	s = dm
	goto aL
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	do = m.G32
	if dn == do {
		goto aN
	}
	D = h
	t = 0
	bu = b + 68
	bv = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bw = 0
	g = Fn8157(m, D, bu, bv, bw)
	a = m.M
	if t == bw {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if g == 0 {
		goto q
	}
	dp = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[87])))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bE == 0 {
		goto aP
	}
	dr = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, g, bD)
	a = m.M
	d = dr
aQ:
	if d == 0 {
		goto O
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aR:
	bG = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	du = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aA, du)
	a = m.M
	if E == 0 {
		goto aS
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		i = E
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bH + 1
	i = E
P:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = m.G9
	dz = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[89])))
	if bK == dy {
		goto aT
	}
	dA = m.G10
	if bK != dA {
		goto aU
	}
aT:
	dB = Fn8390(m, c, bL)
	a = m.M
	u = dB
aV:
	bM = 295
	if u != 0 {
		goto aW
	}
	S = d
	H = d
	T = g
	U = i
	V = bM
	goto G
aN:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bq + 1
aX:
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = br + 1
aY:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto Q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	D = ay
	t = az
	bu = b + 64
	bv = 3
	goto aO
aP:
	ds = m.Env.PyObject_GetAttr(m, g, bD)
	a = m.M
	d = ds
	goto aQ
R:
	S = d
	H = d
	T = g
	U = 0
	V = cb
	goto G
S:
	cb = 295
	goto R
O:
	ca = m.G1
	Fn8164(m, ca+11172, 295, ca+1010)
	a = m.M
	aD = g
	goto I
aS:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aZ
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bI, dw)
	a = m.M
	if dx == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bJ = Fn8167(m, aA)
	a = m.M
	if bJ == 0 {
		goto S
	}
	i = bJ
	goto P
aU:
	dC = m.Env.PyObject_GetItem(m, c, bL)
	a = m.M
	u = dC
	goto aV
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dE = m.G32
	if dD == dE {
		goto a0
	}
	F = i
	v = 0
	bR = b + 68
	bS = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bT = 0
	G = Fn8157(m, F, bR, bS, bT)
	a = m.M
	if v == bT {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if G == 0 {
		cb = bM
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	R = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483646), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if R == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b8 <= 1073741823 {
		goto a2
	}
	J = g
	goto h
a0:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bN + 1
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bO + 1
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	F = aB
	v = aC
	bR = b + 64
	bS = 2
	goto a1
a2:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	ab = g
	aE = b9
	aF = g
	goto K
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 52244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 29282
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+106922, b)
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
	Fn8618(m, da+52225, 826, da+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 52244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 29282
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+106922, b+32)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[93])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[94])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[93])))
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
	Fn8618(m, cP+52225, n, cP+1614)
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
	dj = Fn8719(m, l3, a2, b+64, b+56, l2, ad, di+52244)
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
	de = Fn8719(m, l3, a2, b+64, b+56, l2, ad, dd+52244)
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
	Fn8618(m, cu+52225, 828, cu+1614)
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
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[94])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[95])))
	aO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[96])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[97])))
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
	g = Fn8604(m, N, bv, bw)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[98])))
	bB = Fn8780(m, g, dR)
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
	bn = Fn8614(m, aO)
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
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[97])))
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
	bJ = Fn8614(m, aR)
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
	s = Fn8604(m, Q, bU, bT)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[98])))
	bZ = Fn8780(m, s, d4)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[95])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[100])))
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
	b7 = Fn8614(m, aU)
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
	I = Fn8735(m, q, y, aV)
	a = m.M
	if I == aV {
		cy = aV
		goto G
	}
	cc = 0
	T = Fn8735(m, r, z, cc)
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
	cj = Fn8604(m, U, ch, ci)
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
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ee = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 3721
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 107542
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aa+106922, c)
	a = m.M
c:
	aM = m.G1
	Fn8894(m, aM+3711, 206, aM+1770)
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
	Fn8894(m, cd+3711, o, cd+1770)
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
	t = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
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
	cQ = m.G8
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
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[103])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	cT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
	b = Fn8887(m, d, l, cR, cS, cT, aq)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[107])))
	if aC < 1 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cp != 12 {
		goto u
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[107]))) = aE
	I = *(*int32)(unsafe.Add(a, uint32(aD+986484+aE<<2)+2580))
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
	cl = Fn9055(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, ck+3721, ah)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 3721
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 107542
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, X+106922, c+32)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[108])))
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
	r = Fn8882(m, J, c+68, -2147483647)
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
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+70607)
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
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+25552)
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
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[102])))
	if l == bh {
		goto al
	}
	cV = m.G1
	cW = m.Env.PyDict_SetItemString(m, b, cV+89022, bh)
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
	as = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[109])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		bj = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[109])))
	bj = cZ
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = m.G9
	c3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[110])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	z = Fn8878(m, N+856104, at, c6, at, c7, c8, c9)
	a = m.M
	if z == 0 {
		f = d
		g = at
		h = b
		i = 210
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = m.G9
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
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
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	A = Fn8878(m, O+856120, bs, df, e, dg, dh, di)
	a = m.M
	if A == 0 {
		f = d
		g = bs
		h = b
		i = 212
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G9
	dl = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[117])))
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
	do = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	B = Fn8878(m, P+856136, bx, do, e, dp, dq, dr)
	a = m.M
	if B == 0 {
		f = d
		g = bx
		h = b
		i = 214
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G9
	du = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[120])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	C = Fn8878(m, Q+856152, bC, dx, e, dy, dz, dA)
	a = m.M
	if C == 0 {
		f = d
		g = bC
		h = b
		i = 216
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = m.G9
	dD = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[123])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124])))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	D = Fn8878(m, R+856168, bH, dG, e, dH, dI, dJ)
	a = m.M
	if D == 0 {
		f = d
		g = bH
		h = b
		i = 218
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = m.G9
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[126])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[128])))
	E = Fn8878(m, S+856184, bM, dP, e, dQ, dR, dS)
	a = m.M
	if E == 0 {
		f = d
		g = bM
		h = b
		i = 220
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = m.G9
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[129])))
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
	dZ = m.G9
	d0 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[130])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	bV = c + 64 | 4
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[131])))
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
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ea = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 72214
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	cU = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Y
	}
	aY = C + 7868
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
	cX = m.Env.PyErr_Format(m, cW, C+106922, b)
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
	Fn8894(m, a4+72204, 555, a4+1770)
	a = m.M
	Z = 0
f:
	m.G0 = b + 64
	return Z
n:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[135])))
	if a7 < 1 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if cY != 16 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135]))) = a9
	F = *(*int32)(unsafe.Add(a, uint32(a8+986484+a9<<2)+2688))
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
	e = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[136])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[112])))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	p = Fn8878(m, X+856368, 0, d6, c, d7, d8, d9)
	a = m.M
	if p != 0 {
		goto ak
	}
	q = c
	r = 597
b:
	cC = m.G1
	Fn8894(m, cC+72204, r, cC+1770)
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
	cN = Fn9055(m, l3, l1+l2<<2, b+32, as, b+24, l2, ap, cM+72214, as)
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
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[139])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[139])))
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
	aY = C + 8549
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[136])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	al = 594
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	V = Fn8882(m, d1, b+36, -2147483647)
	a = m.M
	if V == ct {
		q = c
		r = al
		goto b
	}
	aM = 0
	Fn8927(m, V, aM, aM, aM)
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
	aD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[139])))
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
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[112])))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[141])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[112])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[142])))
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
	f = Fn8882(m, P, bM, bN)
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
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	s = Fn8878(m, Q+856352, bV, dI, c, dJ, dK, dL)
	a = m.M
	if s == bV {
		n = f
		o = bU
		goto d
	}
	dM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[145])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[112])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[146])))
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
	cj = Fn8882(m, S, ch, ci)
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
	Fn8894(m, co+72204, o, co+1770)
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
	dh = Fn9119(m, dg)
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
	bD = Fn8892(m, aF)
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
	bH = Fn8892(m, aG)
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
	b3 = Fn8892(m, aJ)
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
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ej = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 37575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 107542
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ad+106922, b)
	a = m.M
d:
	c1 = m.G1
	Fn9488(m, c1+37567, 132, c1+3069)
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
	Fn9488(m, c8+37567, A, c8+3069)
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
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[148])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[150])))
	if dl == ac {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 != 0 {
		goto E
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[151])))
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn9541(m, dr, dp)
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
	dg = Fn9540(m, l3, l1+l2<<2, b+56, aw, b+52, l2, au, df+37575, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 37575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 107542
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+106922, b+32)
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
	ay = Fn9497(m, ax)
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
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[148])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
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
	dH = Fn9486(m, N, bm, bo)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[148])))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[153])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[154])))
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
	Fn9488(m, an+37567, F, an+3069)
	a = m.M
	Fn9489(m, D, b+72, b+76, b+68)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[148])))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[152])))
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
	X = Fn9486(m, W, cB, cA)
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
	bh = Fn9497(m, az)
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
	aF = Fn9497(m, aE)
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
	s = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[155])))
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
	cv = Fn9497(m, aU)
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
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 59717
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	db = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bp = D + 7868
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
	de = m.Env.PyErr_Format(m, dd, D+106922, b)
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
	Fn9734(m, c3+59712, 52, c3+3039)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 59717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 29282
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aC+106922, b+32)
	a = m.M
	goto l
b:
	df = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[158])))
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
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[158])))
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
	Fn9734(m, cP+59712, be, cP+3039)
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
	c6 = Fn9836(m, l3, l1+l2<<2, b+96, b+64, l2, aH, c5+59717)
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
	ag = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[159])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[159])))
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
	bp = D + 8549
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
	Fn9734(m, cJ+59712, av, cJ+3039)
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
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[162])))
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
	v = Fn9846(m, b+96, 5, es+et+54, cc<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg|(cb<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cb)>>(uint(cf)%32))&cg))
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
	Fn9734(m, b6+59712, b5, b6+3039)
	a = m.M
	cK = 0
	cL = b
	bb = c
	goto E
d:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[163])))
	b4 = 0
	f = Fn9731(m, d0, b4, b4)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = Fn9846(m, b+80, 3, dS+58, bK<<25>>31+int32(uint32(bK)>>2)&7)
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[163])))
	bF = 0
	e = Fn9731(m, dB, bF, bF)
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
	i = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[165])))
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
	dz = Fn9845(m, dy)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[166])))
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
	q = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[167])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[168])))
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
	r = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[167])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[166])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[166])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[168])))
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
func Fn10254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 98492
	cG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aE = A + 7868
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
	aG = A + 29282
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, A+106922, c)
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
	Fn10062(m, aJ+98467, 705, aJ+1036)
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
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[174])))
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
	G = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[175])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[173])))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		k = ak
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[173])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[172])))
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
	cw = Fn10163(m, l3, l1+l2<<2, c+56, ae, c+72, l2, ab, cv+98492, ae)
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
	J = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 98492
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 8549
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 107542
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+106922, c+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[171])))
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
	aE = A + 8549
	goto aa
ab:
	aF = 1
	goto ac
ad:
	aG = A + 107542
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
	Fn10062(m, cl+98467, j, cl+1036)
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
	Fn10062(m, cc+98467, r, cc+1036)
	a = m.M
	k = 0
	p = q
	goto c
aj:
	c5 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[176])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[178])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[179])))
	bb = Fn10194(m, d, dl)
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
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[178])))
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
	bf = Fn10216(m, d, u)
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
	bm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[172])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[180])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[181])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[178])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[178])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[178])))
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
	v = Fn10217(m, t, E, 1)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[178])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[178])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[181])))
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
func Fn11105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 51655
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 107542
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, am+106922, b+96)
	a = m.M
b:
	de = m.G1
	Fn10774(m, de+51619, 1049, de+3421)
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
	Fn10774(m, c1+51619, I, c1+3421)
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
	eA = Fn10971(m)
	a = m.M
	if eA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	cQ = m.G1
	if A != 0 {
		goto ae
	}
	cR = 29282
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + cR
	eB = m.G34
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cQ+55781, b+80)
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
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[188])))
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
	Fn10774(m, bQ+51619, 1060, bQ+3421)
	a = m.M
	y = 0
	goto e
u:
	du = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[185])))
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
	bf = Fn10781(m, aQ)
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
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[183])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[184])))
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
	di = Fn10963(m, l3, l1+l2<<2, b+152, aO, b+148, l2, aM, dh+51655, aO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak + 51655
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak + 107542
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ak+106922, b+128)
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[186])))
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
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[189])))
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
	dG = m.Env.PyErr_Format(m, dF, dD+107006, b+48)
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
	by = 29282
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bx+55781, b+64)
	a = m.M
aJ:
	i = 0
	j = f
	k = bw
	l = 1060
	goto a
aK:
	by = 107542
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
	dM = Fn10970(m, dL, 2)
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
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[190])))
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
	ev = Fn10971(m)
	a = m.M
	if ev != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	ew = m.G1
	ex = m.G34
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ew+55781, b+32)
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
	Fn10774(m, cD+51619, 1063, cD+3421)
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
	el = m.Env.PyErr_Format(m, ek, ei+107006, b)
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
	ck = 29282
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cj+55781, b+16)
	a = m.M
	i = c
	j = e
	k = d
	l = ci
	goto a
a2:
	ck = 107542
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
		a5 = ep + 29282
		a6 = cv
		ax = cv
		goto x
	}
	er = m.G1
	F = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		a5 = er + 107542
		a6 = 1
		ax = 0
		goto x
	}
	es = m.G1
	X = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		a5 = es + 29282
		a6 = 2
		ax = F
		goto x
	}
	et = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eu = Fn10970(m, et, 3)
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
	cR = 107542
	goto af
}
