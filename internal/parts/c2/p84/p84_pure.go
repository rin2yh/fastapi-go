//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p83"
	"unsafe"
)

func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, aO, dx, aa, aP, ar, aQ, as, aR, dy, dz, at, aS, au, aT int32
	var ab, dA, dB, dC, dD, dE, aU, av, aw, aV, dF, aW, aX, ax, F, G int32
	var dG, dH, dI, dJ, aY, dK, aZ, r, j, dL, a0, dM, dN, k, dO, dP int32
	var dQ, dR, ay, a1, a2, a3, a4, a5, a6, a7, a8, a9, dS, ba, dT, bb int32
	var dU, dV, q, az, dW, bc, bd, B, dX, be, bf, dY, dZ, bg, c, d0 int32
	var bh, bi, C, aA, bj, bk, aB, d1, t, aC, d2, aD, aE, bl, bm, bn int32
	var bo, N, H, bp, bq, br, ac, bs, bt, bu, bv, bw, bx, by, bz, u int32
	var d3, aF, D, d4, bA, aG, bB, aH, bC, d5, v, d, e, d6, bD, d7 int32
	var bE, d8, d9, i, ad, ea, eb, ec, ed, bF, bG, bH, bI, bJ, ee, ef int32
	var O, P, bK, bL, aI, aJ, bM, bN, w, E, ae, af, bO, ag, bP, bQ int32
	var bR, bS, bT, bU, eg, bV, eh, bW, ei, ej, ek, el, bX, em, bY, en int32
	var bZ, ah, b0, b1, b2, b3, b4, b5, eo, b6, ep, b7, eq, b8, b9, ca int32
	var cb, cc, cd, er, ce, es, cf, et, cg, ch, I, ci, f, cj, ck, eu int32
	var cl, l, cm, n, cn, co, cp, cq, Q, cr, cs, ct, cu, g, h, s int32
	var cv, cw, J, ev, cx, ew, ex, ey, cy, ez, eA, eB, eC, o, cz, cA int32
	var cB, cC, eD, eE, eF, eG, eH, aK, cD, cE, eI, aL, R, S, T, cF int32
	var ai, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aj int32
	var cU, cV, cW, cX, cY, cZ, eJ, eK, c0, eL, eM, eN, eO, K, c1, c2 int32
	var c3, c4, c5, eP, eQ, c6, eR, eS, eT, eU, L, c7, c8, c9, eV, da int32
	var eW, eX, eY, eZ, aM, aN, db, dc, ak, al, U, V, W, X, dd, de int32
	var x, y, z, df, dg, dh, di, A, dj, dk, dl, dm, p, am, dn, do int32
	var an, dp, dq, Y, ao, e0, e1, e2, ap, dr, ds, aq, dt, du, dv, Z int32
	var e3 int64
	_, _ = dC, e2
	dw = m.G0
	b = dw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	e3 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	if l3 == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto M
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto N
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 67339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27538
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ab+124398, b)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	dv = m.G1
	Fn3035(m, dv+67309, 18, dv+3530)
	a = m.M
	Z = 0
j:
	m.G0 = b + 80
	return Z
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 67339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+124398, b+32)
	a = m.M
	goto h
as:
	Y = F + 2
	goto d
at:
	Y = F + 3
	goto d
k:
	dK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[2])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a0 == 0 {
		goto au
	}
	dM = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	k = dM
av:
	if k != 0 {
		goto aw
	}
	A = 28
a:
	dj = m.G1
	Fn3035(m, dj+67309, A, dj+3530)
	a = m.M
	p = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		Z = p
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dp {
		Z = p
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dq
	if dq != 0 {
		Z = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Z = p
	goto j
O:
	aU = (2 - l2) & 3
	if aU == 0 {
		ax = l2
		goto ax
	}
	av = l2
	aw = b + 56 + l2<<2
	aV = aU
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dF == 0 {
		Y = av
		goto d
	}
	aW = av + 1
	aX = aV + -1
	if aX != 0 {
		av = aW
		aw = aw + 4
		aV = aX
		goto ay
	}
	ax = aW
ax:
	if uint32(l2+1) < 3 {
		goto k
	}
	F = ax
	G = b + 56 + ax<<2
az:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if dG == 0 {
		Y = F
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dH != 0 {
		goto aA
	}
	Y = F + 1
	goto d
ap:
	dD = m.G1
	dE = Fn3075(m, l3, aP, b+64, b+56, l2, aa, dD+67339)
	a = m.M
	if dE < 0 {
		goto h
	}
	goto O
M:
	if l2 != 2 {
		goto ar
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto k
N:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	dy = m.G1
	dz = Fn3075(m, l3, aP, b+64, b+56, l2, aa, dy+67339)
	a = m.M
	if dz < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto O
aq:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto N
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dI == 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dJ == 0 {
		goto at
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto az
	}
	goto k
au:
	dN = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	k = dN
	goto av
c:
	dk = m.G17
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		p = dk
		goto b
	}
	dm = m.G17
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	p = dm
	goto b
aw:
	dO = m.G18
	if k == dO {
		goto P
	}
	dP = m.G17
	if k == dP {
		goto P
	}
	dQ = m.G5
	if k != dQ {
		goto aF
	}
P:
	dR = m.G18
	a4 = base.B2i32(k == dR)
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if a4 == 0 {
		goto aH
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		p = a7
		goto b
	}
	a9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	p = a9
	goto b
e:
	if y == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if x == 0 {
		A = z
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		A = z
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		A = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = z
	goto a
p:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		x = V
		y = W
		z = X
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		x = V
		y = W
		z = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = V
	y = W
	z = X
	goto e
aF:
	ay = 0
	a1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ay <= a1 {
		a4 = a1
		goto aG
	}
	a2 = 28
	a3 = 0
	if k != 0 {
		U = k
		V = a3
		W = ay
		X = a2
		goto p
	}
	x = a3
	y = ay
	z = a2
	goto e
aH:
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == 0 {
		goto aI
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, j, ba)
	a = m.M
	q = dU
aJ:
	az = 31
	if q == 0 {
		A = az
		goto a
	}
	dW = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[4])))
	B = m.Env.X_PyType_Lookup(m, bc, bd)
	a = m.M
	if B == 0 {
		goto aK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dX)+136))
	if be != 0 {
		goto aL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		c = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	c = B
R:
	d0 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[5])))
	C = m.Env.X_PyType_Lookup(m, bh, bi)
	a = m.M
	if C == 0 {
		goto aM
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if bj != 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		t = C
		aC = aA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
	t = C
	aC = aA
S:
	d2 = m.G12
	if aC == d2 {
		goto aO
	}
	N = t
	H = 0
	bp = b + 68
	bq = -2147483648
aP:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ac = Fn3055(m, N, bp, bq)
	a = m.M
	if H == br {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if ac == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aF = d3
aQ:
	D = *(*int32)(unsafe.Add(a, uint32(aF)))
	if D == 0 {
		goto aR
	}
	d4 = m.G5
	if D != d4 {
		goto aS
	}
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bA != 0 {
		aF = bA
		goto aQ
	}
	aG = 0
	v = aG
	d = aG
	e = aG
aT:
	d6 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bE == 0 {
		goto aU
	}
	d8 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	i = d8
aV:
	ad = 32
	if i == 0 {
		I = ad
		goto f
	}
	ea = m.G18
	if i == ea {
		goto W
	}
	eb = m.G17
	if i == eb {
		goto W
	}
	ec = m.G5
	if i != ec {
		goto aW
	}
W:
	ed = m.G18
	bG = base.B2i32(i == ed)
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if bG != 0 {
		goto aY
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
aZ:
	ee = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ef = m.G12
	if ee == ef {
		goto a0
	}
	w = 0
	E = r
	ae = -2147483648
	af = b + 68
s:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ag = Fn3055(m, E, af, ae)
	a = m.M
	if w == bO {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if ag != 0 {
		goto a1
	}
	I = 33
f:
	ci = m.G1
	Fn3035(m, ci+67309, I, ci+3530)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = cj
	if f != 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	g = cj
	h = cl
	s = eu
g:
	if s == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if J == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cx != 0 {
		goto a3
	}
	ew = m.Env.PyObject_Call(m, c, J, int32(0))
	a = m.M
	o = ew
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if o == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	eD = m.G18
	if o == eD {
		goto ac
	}
	eE = m.G17
	if o == eE {
		goto ac
	}
	eF = m.G5
	if o != eF {
		goto a4
	}
ac:
	eG = m.G18
	aK = base.B2i32(o == eG)
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if aK < 0 {
		R = g
		S = f
		T = h
		goto v
	}
	if aK != 0 {
		goto a6
	}
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3082(m, eI, g, f, h)
	a = m.M
	aL = 0
	R = aL
	S = aL
	T = aL
v:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = v
	if ai == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cK = 31
	if d == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if R != 0 {
		U = R
		V = S
		W = T
		X = cK
		goto p
	}
	x = S
	y = T
	z = cK
	goto e
aI:
	dV = m.Env.PyObject_GetAttr(m, j, ba)
	a = m.M
	q = dV
	goto aJ
l:
	U = q
	V = ak
	W = 0
	X = al
	goto p
ae:
	ak = 0
	al = 31
	goto l
aL:
	bg = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, B, q, bc)
	a = m.M
	if bg != 0 {
		c = bg
		goto R
	}
	goto ae
aK:
	dY = m.G4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetObject(m, dZ, bd)
	a = m.M
	goto ae
r:
	aM = 0
	aN = 31
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		ak = aM
		al = aN
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		ak = aM
		al = aN
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aM
	al = aN
	goto l
aM:
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetObject(m, eZ, bi)
	a = m.M
	goto r
aN:
	aB = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, C, q, bh)
	a = m.M
	if aB == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	t = aB
	aC = d1
	goto S
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto af
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	N = aD
	H = aE
	bp = b + 64
	bq = 1
	goto aP
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB + 1
a9:
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bC + 1
ba:
	d5 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	v = D
	d = d5
	e = aH
	goto aT
aU:
	d9 = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	i = d9
	goto aV
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if L == 0 {
		A = az
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	eV = m.G18
	if 1073741823 < c9 {
		p = eV
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	eW = m.G18
	if da != 0 {
		p = eW
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	eX = m.G18
	p = eX
	goto b
bb:
	eP = m.G1
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+12755)
	a = m.M
	if eQ != 0 {
		goto ah
	}
	c6 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		L = c6
		goto z
	}
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto ah
	}
	eS = m.G1
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+51292)
	a = m.M
ah:
	L = 0
	goto z
ai:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto c
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if K == 0 {
		A = az
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto c
	}
	c5 = K
	goto ai
bc:
	eJ = m.G1
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12755)
	a = m.M
	if eK != 0 {
		goto ak
	}
	c0 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		K = c0
		goto A
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto ak
	}
	eM = m.G1
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+51292)
	a = m.M
ak:
	K = 0
	goto A
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		I = ad
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		I = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = ad
	goto f
aW:
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bF < 0 {
		goto bd
	}
	bG = bF
	goto aX
aY:
	if e == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	er = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[6])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if cf != 0 {
		goto bc
	}
	et = m.Env.PyObject_Call(m, c, ce, int32(0))
	a = m.M
	K = et
	goto A
a0:
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
be:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
bf:
	aI = 1
	aJ = b + 64
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = P
	E = O
	ae = aI
	af = aJ
	goto s
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto al
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	eg = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[2])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if bW == 0 {
		goto bg
	}
	ei = m.G18
	ej = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, j, bV, ei)
	a = m.M
	bX = ej
bh:
	if 0 <= bX {
		goto bi
	}
	I = 34
	goto f
bg:
	ek = m.G18
	el = m.Env.PyObject_SetAttr(m, j, bV, ek)
	a = m.M
	bX = el
	goto bh
bi:
	em = m.G18
	bY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bY {
		goto bj
	}
	en = m.G18
	*(*int32)(unsafe.Add(a, uint32(en))) = bY + 1
bj:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ah == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if d == 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	eo = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[6])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ep)+64))
	if b7 != 0 {
		goto bb
	}
	eq = m.Env.PyObject_Call(m, c, b6, int32(0))
	a = m.M
	L = eq
	goto z
a2:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cm + 1
bk:
	n = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if n == 0 {
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
am:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = f
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if n == 0 {
		g = l
		h = 0
		s = Q
		goto g
	}
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		g = l
		h = n
		s = Q
		goto g
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		g = l
		h = n
		s = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = n
	s = Q
	goto g
an:
	if n != 0 {
		goto bn
	}
	g = l
	h = 0
	s = Q
	goto g
a6:
	if g == 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	cT = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = v
	if aj == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if e == 0 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if d == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ == 0 {
		c5 = d
		goto ai
	}
	goto c
a3:
	ex = m.G1
	ey = m.Env.Py_EnterRecursiveCall(m, ex+12755)
	a = m.M
	if ey != 0 {
		goto ao
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		o = cy
		goto Z
	}
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez != 0 {
		goto ao
	}
	eA = m.G1
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+51292)
	a = m.M
ao:
	o = 0
	goto Z
a4:
	eH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aK = eH
	goto a5
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f, B, aq, c, C, j, D, ar, E, as, F, at, s, au, av int32
	var aw, G, ax, i, k, ay, az, aA, H, aB, aC, g, y, I, J, aD int32
	var K, aE, L, aF, aG, e, N, aH, aI, O, P, Q, R, aJ, z, t int32
	var S, d, aK, T, aL, U, aM, aN, b, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, u, V, W, A, aW, v, X, Y, Z, h, aX, aa, aY, aZ, ab int32
	var a0, a1, a2, a3, ac, ad, ae, af, ag, ah, ai, aj, l, n, o, p int32
	var q, r, ak, w, al, am, an, ao, x int32
	_ = aw
	ap = m.G0
	f = ap - 32
	m.G0 = f
	if l3 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto g
	}
	aq = m.G1
	Fn3383(m, aq+103879, l3)
	a = m.M
h:
	G = m.G1
	Fn3188(m, G+102568, 326, G+2677)
	a = m.M
	x = 0
d:
	m.G0 = f + 32
	return x
i:
	k = 0
	if i == k {
		o = k
		p = k
		q = k
		r = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if az&16 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto j
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	g = aB
s:
	if g != 0 {
		goto t
	}
	y = 0
	o = i
	p = y
	q = y
	r = y
b:
	Fn3163(m, o)
	a = m.M
	Fn3163(m, q)
	a = m.M
	Fn3163(m, r)
	a = m.M
	Fn3163(m, p)
	a = m.M
	ak = m.G1
	Fn3188(m, ak+102568, 327, ak+2677)
	a = m.M
	w = k
u:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		x = w
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = w
	goto d
v:
	ax = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	i = ax
	goto i
g:
	if l2 != 2 {
		goto w
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
x:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
y:
	ar = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if F == 0 {
		goto v
	}
	at = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	i = at
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 103879
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, s+124398, f)
	a = m.M
	goto h
j:
	aC = m.Env.PyObject_GetAttr(m, j, i)
	a = m.M
	g = aC
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[8])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if L == 0 {
		goto z
	}
	aF = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = aF
A:
	if e != 0 {
		goto B
	}
	N = 0
	l = N
	n = N
c:
	o = 0
	p = l
	q = g
	r = n
	goto b
z:
	aG = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aG
	goto A
B:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = m.G13
	if aH != aI {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O <= 1073741823 {
		goto D
	}
	d = e
e:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if U == 0 {
		goto E
	}
	aM = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	b = aM
F:
	if b != 0 {
		goto G
	}
	l = 0
	n = d
	goto c
m:
	if 1073741823 < z {
		d = t
		goto e
	}
	S = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		d = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = t
	goto e
C:
	Q = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if Q != 0 {
		goto H
	}
	R = 0
	o = e
	p = R
	q = g
	r = R
	goto b
D:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	z = P
	t = e
	goto m
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aJ
	t = Q
	goto m
E:
	aN = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	b = aN
	goto F
G:
	aO = m.G5
	if b == aO {
		aP = m.G1
		aQ = m.G15
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		m.Env.PyErr_SetString(m, aR, aP+62359)
		a = m.M
		aS = m.G5
		l = aS
		n = d
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = m.G16
	if aT != aU {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV != 1 {
		goto J
	}
	h = b
a:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	if aa == 0 {
		goto K
	}
	aY = m.G1
	aZ = m.Env.Py_EnterRecursiveCall(m, aY+12755)
	a = m.M
	if aZ != 0 {
		goto f
	}
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, g, d, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ab != 0 {
		ad = ab
		goto n
	}
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 != 0 {
		goto f
	}
	a1 = m.G1
	a2 = m.G20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+51292)
	a = m.M
f:
	o = h
	p = 0
	q = g
	r = d
	goto b
o:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = Z
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	aW = m.G16
	v = Fn3215(m, aW, f+28, -2147483647, A)
	a = m.M
	if v == A {
		l = b
		n = d
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		h = v
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		h = v
		goto a
	}
	Z = v
	goto o
J:
	u = m.Env.PyDict_Copy(m, b)
	a = m.M
	if u == 0 {
		l = b
		n = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		h = u
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W == 0 {
		Z = u
		goto o
	}
	h = u
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	w = ad
	goto u
K:
	ac = m.Env.PyObject_Call(m, g, d, h)
	a = m.M
	if ac == 0 {
		goto f
	}
	ad = ac
	goto n
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, a0, dS, aq, ar, a1, as, dT, dU, a2, dV, a3, dW, a4, at int32
	var dX, W, dY, dZ, d0, X, a5, a6, au, a7, d1, a8, d2, a9, q, d3 int32
	var ba, d, d4, bb, d5, Y, d6, d7, d8, Z, bc, bd, be, d9, l, ea int32
	var eb, ec, ed, bf, bg, bh, bi, r, ee, av, v, ef, bj, aw, bk, ax int32
	var bl, eg, aa, g, h, eh, bm, ei, bn, ej, ek, e, bo, el, w, bp int32
	var em, en, J, bq, br, bs, bt, bu, bv, bw, ab, bx, by, bz, bA, bB int32
	var bC, bD, ay, bE, bF, bG, K, eo, x, s, ep, bH, eq, er, es, et int32
	var eu, az, bI, bJ, aA, ev, bK, aB, bL, ew, ex, aC, ey, ac, bM, ad int32
	var bN, bO, ez, bP, eA, bQ, ae, bR, bS, bT, bU, eB, bV, eC, bW, eD int32
	var bX, af, bY, bZ, b0, b1, b2, b3, b4, b5, eE, eF, eG, eH, b6, b7 int32
	var eI, ag, eJ, b8, eK, eL, t, b9, eM, aD, eN, L, ca, cb, eO, eP int32
	var eQ, cc, eR, cd, eS, eT, y, ce, eU, aE, eV, N, cf, cg, eW, eX int32
	var eY, ch, F, ci, cj, ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct int32
	var cu, cv, H, eZ, aF, z, e0, cw, aG, cx, aH, cy, e1, A, i, j int32
	var aI, cz, aJ, e2, B, cA, e3, e4, C, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, e5, aK, e6, O, cM, cN, cO, e7, f, e8, D, e9 int32
	var n, fa, fb, fc, P, aL, aM, cP, cQ, aN, aO, cR, aP, fd, aQ, cS int32
	var fe, cT, aR, cU, aS, aT, cV, cW, aU, cX, ff, k, ah, fg, fh, cY int32
	var ai, cZ, c0, c1, fi, c2, fj, c3, aj, c4, c5, c6, c7, fk, c8, fl int32
	var c9, fm, da, ak, db, dc, dd, de, df, dg, dh, di, dj, fn, fo, fp int32
	var dk, p, fq, dl, fr, dm, fs, ft, I, fu, fv, Q, R, dn, do, aV int32
	var aW, dp, dq, al, u, E, am, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, an, aX, dB, dC, dD, aY, S, T, dE, dF, dG, dH, o, dI, dJ int32
	var fw, aZ, U, dK, dL, dM, c, ao, dN, dO, ap, dP, dQ, V int32
	var fx int64
	_, _ = d0, d8
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	fx = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 39516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 124857
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Y+124398, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	be = m.G1
	Fn3445(m, be+39482, 672, be+4445)
	a = m.M
	V = 0
f:
	m.G0 = b + 80
	return V
M:
	if l != 0 {
		goto aq
	}
	o = 674
c:
	dI = m.G1
	Fn3445(m, dI+39482, o, dI+4445)
	a = m.M
	c = 0
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		V = c
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		V = c
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		V = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	V = c
	goto f
ar:
	d9 = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	l = d9
	goto M
m:
	d3 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[12])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bb == 0 {
		goto ar
	}
	d5 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	l = d5
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d1 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < a8 {
		goto at
	}
	d2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d2))) = a8 + 1
at:
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	q = a9
	goto m
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
L:
	as = 0
	dT = m.G1
	dU = Fn3571(m, l3, l1+l2<<2, b+56, as, b+72, l2, aq, dT+39516, as)
	a = m.M
	if dU < as {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 != 0 {
		at = a2
		goto au
	}
	dV = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a3 {
		goto av
	}
	dW = m.G18
	*(*int32)(unsafe.Add(a, uint32(dW))) = a3 + 1
av:
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	at = a4
au:
	if l2 != 0 {
		q = at
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		q = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 39516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, W+124398, b+32)
	a = m.M
	goto j
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	goto L
n:
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto N
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dM = m.G1
	Fn3445(m, dM+39482, aZ, dM+4445)
	a = m.M
	c = 0
	goto a
O:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	fw = m.G17
	c = fw
	goto a
aq:
	ea = m.G18
	if l == ea {
		goto P
	}
	eb = m.G17
	if l == eb {
		goto P
	}
	ec = m.G5
	if l != ec {
		goto ax
	}
P:
	ed = m.G18
	bg = base.B2i32(l == ed)
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bg == 0 {
		goto az
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(r)+92))
	av = ee
aA:
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	if v == 0 {
		goto aB
	}
	ef = m.G5
	if v != ef {
		goto aC
	}
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bj != 0 {
		av = bj
		goto aA
	}
	aw = 0
	aa = aw
	g = aw
	h = aw
aD:
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[12])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto aE
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, d, bm)
	a = m.M
	e = ej
aF:
	if e == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	el = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[13])))
	if w == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bp + 1
aI:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[14])))
	J = m.Env.PyObject_VectorcallMethod(m, en, b+56, int32(-2147483647), w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if J == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aa
	if ab == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		c = J
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		c = J
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = J
	goto a
ax:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ay
	}
	aZ = 674
	U = l
	goto n
U:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	o = dG
	goto c
az:
	eE = m.G18
	if q == eE {
		goto V
	}
	eF = m.G17
	if q == eF {
		goto V
	}
	eG = m.G5
	if q != eG {
		goto aJ
	}
V:
	eH = m.G18
	b7 = base.B2i32(q == eH)
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if b7 == 0 {
		goto aL
	}
	eJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	if ag == 0 {
		goto aM
	}
	eK = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	t = eK
aN:
	if t != 0 {
		goto aO
	}
	o = 680
	goto c
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
aP:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aQ:
	eg = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aa = v
	g = eg
	h = ax
	goto aD
aE:
	ek = m.Env.PyObject_GetAttr(m, d, bm)
	a = m.M
	e = ek
	goto aF
d:
	K = *(*int32)(unsafe.Add(a, uint32(r)+88))
	eo = m.G42
	if K == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	if x != s {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = 0
	ad = K
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ez = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bP {
		goto aT
	}
	eA = m.G17
	*(*int32)(unsafe.Add(a, uint32(eA))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aa
	if ae == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	eB = m.G17
	if g == 0 {
		c = eB
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = m.G17
	if 1073741823 < bV {
		c = eC
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	eD = m.G17
	if bW != 0 {
		c = eD
		goto a
	}
	dJ = g
	goto O
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto d
	}
	ay = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		bF = ay
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE
aU:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aa
	if af == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b2 = 676
	if g == 0 {
		o = b2
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		o = b2
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	b5 = 676
	if b4 != 0 {
		o = b5
		goto c
	}
	dG = b5
	dH = g
	goto U
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bH&67108864 == 0 {
		goto aV
	}
	eq = Fn3462(m, x, s)
	a = m.M
	aC = eq
W:
	if aC == 0 {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ac = ey
X:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = bM
	if ac == bM {
		goto q
	}
	ad = ac
	goto aS
aV:
	er = *(*int32)(unsafe.Add(a, uint32(x)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto h
	}
	if -1 < bH {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if et&1073741824 == 0 {
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eu&64 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bI < 1 {
		goto g
	}
	bJ = bI
	aA = az + 16
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ev == s {
		ac = K
		goto X
	}
	bK = bJ + -1
	if bK == 0 {
		goto g
	}
	bJ = bK
	aA = aA + 4
	goto aX
h:
	ex = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	aC = ex
	goto W
aW:
	aB = x
aY:
	if aB == 0 {
		goto aZ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bL != s {
		aB = bL
		goto aY
	}
	ac = K
	goto X
aZ:
	ew = m.G24
	aC = base.B2i32(s == ew)
	goto W
aJ:
	b6 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto aK
	}
	o = 679
	goto c
v:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		c = S
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto a
Y:
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	dD = m.G1
	Fn3445(m, dD+39482, dA, dD+4445)
	a = m.M
	aY = 0
	if aX == aY {
		c = aY
		goto a
	}
	S = aY
	T = aX
	goto v
aa:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aF = eZ
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	if z == 0 {
		goto a1
	}
	e0 = m.G5
	if z != e0 {
		goto a2
	}
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if cw != 0 {
		aF = cw
		goto a0
	}
	aG = 0
	A = aG
	i = aG
	j = aG
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		aJ = aI
		goto a4
	}
	cz = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	aJ = cz
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e2 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[13])))
	if B == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cA + 1
a6:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[16])))
	C = m.Env.PyObject_VectorcallMethod(m, e4, b+56, int32(-2147483647), B)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if C == 0 {
		goto i
	}
	if j == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[17])))
	aK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[18])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aK, e6)
	a = m.M
	if O == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		p = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cM + 1
	p = O
ad:
	fq = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[19])))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if dm == 0 {
		goto a8
	}
	fs = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, C, dl)
	a = m.M
	I = fs
a9:
	if I != 0 {
		goto ba
	}
	dA = 689
	an = p
	aX = C
	goto Y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ae
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if t != G {
		goto aa
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		c = ct
		goto a
	}
	cv = m.G17
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	c = cv
	goto a
aL:
	eR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[20])))
	if ag == 0 {
		goto bb
	}
	eS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	y = eS
bc:
	if y != 0 {
		goto bd
	}
	o = 683
	goto c
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	t = eL
	goto aN
aO:
	b9 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	eN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aD, eN)
	a = m.M
	if L == 0 {
		goto be
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		G = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ca + 1
	G = L
	goto z
be:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto ag
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cb, eP)
	a = m.M
	if eQ != 0 {
		goto bf
	}
	aZ = 680
	U = t
	goto n
ag:
	cc = Fn3464(m, aD)
	a = m.M
	if cc != 0 {
		G = cc
		goto z
	}
	aZ = 680
	U = t
	goto n
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bb:
	eT = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	y = eT
	goto bc
bd:
	ce = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[21])))
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aE, eV)
	a = m.M
	if N == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		F = N
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cf + 1
	F = N
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto ai
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if y != F {
		goto aa
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		c = cm
		goto a
	}
	co = m.G17
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	c = co
	goto a
ak:
	dA = 683
	an = y
	aX = 0
	goto Y
bg:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cg, eX)
	a = m.M
	if eY == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn3464(m, aE)
	a = m.M
	if ch == 0 {
		goto ak
	}
	F = ch
	goto ah
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cx + 1
bi:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cy + 1
bj:
	e1 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	i = e1
	j = aH
	goto a3
A:
	dz = m.G1
	Fn3445(m, dz+39482, 689, dz+4445)
	a = m.M
	S = 0
	T = C
	goto v
a7:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bk
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, dj, fo)
	a = m.M
	if fp == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dk = Fn3464(m, aK)
	a = m.M
	if dk == 0 {
		goto A
	}
	p = dk
	goto ad
i:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if cO != 0 {
		goto bl
	}
	f = 0
bm:
	e8 = m.G42
	D = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = m.G9
	if f == D {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(e9)))
	if f == n {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if -1 < fb {
		goto al
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fc&64 == 0 {
		goto al
	}
	if D == 0 {
		goto bn
	}
	P = 1
	if f == D {
		k = P
		goto b
	}
	if f == n {
		k = P
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL != 0 {
		goto bo
	}
	aM = f
bp:
	if aM == 0 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != D {
		aM = cP
		goto bp
	}
	k = P
b:
	ah = k
C:
	cY = ah
br:
	if cY == 0 {
		goto bs
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cZ
	if ai == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	fi = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < c2 {
		goto bt
	}
	fj = m.G17
	*(*int32)(unsafe.Add(a, uint32(fj))) = c2 + 1
bt:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = A
	if aj == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	fk = m.G17
	if i == 0 {
		c = fk
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = m.G17
	if 1073741823 < c8 {
		c = fl
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	fm = m.G17
	if c9 == 0 {
		dJ = i
		goto O
	}
	c = fm
	goto a
a5:
	if 1073741823 < aJ {
		goto i
	}
	cN = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
bl:
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	f = e7
	goto bm
bs:
	da = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = A
	if ak == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	df = 686
	if i == 0 {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		o = df
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	di = 686
	if dh == 0 {
		dG = di
		dH = i
		goto U
	}
	o = di
	goto c
al:
	fg = m.Env.PyErr_GivenExceptionMatches(m, f, D)
	a = m.M
	if fg != 0 {
		goto B
	}
	fh = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	cY = fh
	goto br
bn:
	cT = 1
	if f == n {
		k = cT
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aR == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cU {
		goto bv
	}
	ah = 0
	goto C
bq:
	fd = m.G24
	if D == fd {
		k = P
		goto b
	}
	aQ = f
bw:
	if aQ == 0 {
		goto bx
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if cS != n {
		aQ = cS
		goto bw
	}
	k = P
	goto b
bo:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= cQ) {
		ah = 0
		goto C
	}
	aN = aL + 16
	aO = cQ + -1
by:
	cR = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(cR == D) | base.B2i32(cR == n)
	if aP != 0 {
		k = aP
		goto b
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto by
	}
	k = aP
	goto b
bx:
	fe = m.G24
	ah = base.B2i32(n == fe)
	goto C
bu:
	aU = f
bz:
	if aU == 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cX != n {
		aU = cX
		goto bz
	}
	k = cT
	goto b
bv:
	aS = aR + 16
	aT = cU + -1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	cW = base.B2i32(cV == n)
	if cV == n {
		k = cW
		goto b
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bB
	}
	k = cW
	goto b
bA:
	ff = m.G24
	k = base.B2i32(n == ff)
	goto b
a8:
	ft = m.Env.PyObject_GetAttr(m, C, dl)
	a = m.M
	I = ft
	goto a9
ba:
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fv = m.G12
	if fu == fv {
		goto bC
	}
	al = -2147483647
	u = 0
	E = p
	am = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	dr = 0
	ds = Fn3456(m, E, am, al, dr)
	a = m.M
	if u == dr {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	if ds != 0 {
		S = ds
		T = C
		goto v
	}
	goto A
bC:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bD:
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = do + 1
bE:
	aV = 2
	aW = b + 56
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	al = aV
	u = R
	E = Q
	am = aW
	goto I
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, a0, dS, aq, ar, a1, as, dT, dU, a2, dV, a3, dW, a4, at int32
	var dX, W, dY, dZ, d0, X, a5, a6, au, a7, d1, a8, d2, a9, q, d3 int32
	var ba, d, d4, bb, d5, Y, d6, d7, d8, Z, bc, bd, be, d9, l, ea int32
	var eb, ec, ed, bf, bg, bh, bi, r, ee, av, v, ef, bj, aw, bk, ax int32
	var bl, eg, aa, g, h, eh, bm, ei, bn, ej, ek, e, bo, el, w, bp int32
	var em, en, J, bq, br, bs, bt, bu, bv, bw, ab, bx, by, bz, bA, bB int32
	var bC, bD, ay, bE, bF, bG, K, eo, x, s, ep, bH, eq, er, es, et int32
	var eu, az, bI, bJ, aA, ev, bK, aB, bL, ew, ex, aC, ey, ac, bM, ad int32
	var bN, bO, ez, bP, eA, bQ, ae, bR, bS, bT, bU, eB, bV, eC, bW, eD int32
	var bX, af, bY, bZ, b0, b1, b2, b3, b4, b5, eE, eF, eG, eH, b6, b7 int32
	var eI, ag, eJ, b8, eK, eL, t, b9, eM, aD, eN, L, ca, cb, eO, eP int32
	var eQ, cc, eR, cd, eS, eT, y, ce, eU, aE, eV, N, cf, cg, eW, eX int32
	var eY, ch, F, ci, cj, ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct int32
	var cu, cv, H, eZ, aF, z, e0, cw, aG, cx, aH, cy, e1, A, i, j int32
	var aI, cz, aJ, e2, B, cA, e3, e4, C, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, e5, aK, e6, O, cM, cN, cO, e7, f, e8, D, e9 int32
	var n, fa, fb, fc, P, aL, aM, cP, cQ, aN, aO, cR, aP, fd, aQ, cS int32
	var fe, cT, aR, cU, aS, aT, cV, cW, aU, cX, ff, k, ah, fg, fh, cY int32
	var ai, cZ, c0, c1, fi, c2, fj, c3, aj, c4, c5, c6, c7, fk, c8, fl int32
	var c9, fm, da, ak, db, dc, dd, de, df, dg, dh, di, dj, fn, fo, fp int32
	var dk, p, fq, dl, fr, dm, fs, ft, I, fu, fv, Q, R, dn, do, aV int32
	var aW, dp, dq, al, u, E, am, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, an, aX, dB, dC, dD, aY, S, T, dE, dF, dG, dH, o, dI, dJ int32
	var fw, aZ, U, dK, dL, dM, c, ao, dN, dO, ap, dP, dQ, V int32
	var fx int64
	_, _ = d0, d8
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	fx = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 65267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 124857
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Y+124398, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	be = m.G1
	Fn3445(m, be+65232, 691, be+4445)
	a = m.M
	V = 0
f:
	m.G0 = b + 80
	return V
M:
	if l != 0 {
		goto aq
	}
	o = 693
c:
	dI = m.G1
	Fn3445(m, dI+65232, o, dI+4445)
	a = m.M
	c = 0
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		V = c
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		V = c
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		V = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	V = c
	goto f
ar:
	d9 = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	l = d9
	goto M
m:
	d3 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[12])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bb == 0 {
		goto ar
	}
	d5 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	l = d5
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d1 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < a8 {
		goto at
	}
	d2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d2))) = a8 + 1
at:
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	q = a9
	goto m
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
L:
	as = 0
	dT = m.G1
	dU = Fn3571(m, l3, l1+l2<<2, b+56, as, b+72, l2, aq, dT+65267, as)
	a = m.M
	if dU < as {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 != 0 {
		at = a2
		goto au
	}
	dV = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a3 {
		goto av
	}
	dW = m.G18
	*(*int32)(unsafe.Add(a, uint32(dW))) = a3 + 1
av:
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	at = a4
au:
	if l2 != 0 {
		q = at
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		q = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 65267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, W+124398, b+32)
	a = m.M
	goto j
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	goto L
n:
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto N
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dM = m.G1
	Fn3445(m, dM+65232, aZ, dM+4445)
	a = m.M
	c = 0
	goto a
O:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	fw = m.G17
	c = fw
	goto a
aq:
	ea = m.G18
	if l == ea {
		goto P
	}
	eb = m.G17
	if l == eb {
		goto P
	}
	ec = m.G5
	if l != ec {
		goto ax
	}
P:
	ed = m.G18
	bg = base.B2i32(l == ed)
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bg == 0 {
		goto az
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(r)+92))
	av = ee
aA:
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	if v == 0 {
		goto aB
	}
	ef = m.G5
	if v != ef {
		goto aC
	}
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bj != 0 {
		av = bj
		goto aA
	}
	aw = 0
	aa = aw
	g = aw
	h = aw
aD:
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[12])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto aE
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, d, bm)
	a = m.M
	e = ej
aF:
	if e == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	el = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[13])))
	if w == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bp + 1
aI:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[22])))
	J = m.Env.PyObject_VectorcallMethod(m, en, b+56, int32(-2147483647), w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if J == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aa
	if ab == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		c = J
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		c = J
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = J
	goto a
ax:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ay
	}
	aZ = 693
	U = l
	goto n
U:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	o = dG
	goto c
az:
	eE = m.G18
	if q == eE {
		goto V
	}
	eF = m.G17
	if q == eF {
		goto V
	}
	eG = m.G5
	if q != eG {
		goto aJ
	}
V:
	eH = m.G18
	b7 = base.B2i32(q == eH)
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if b7 == 0 {
		goto aL
	}
	eJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	if ag == 0 {
		goto aM
	}
	eK = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	t = eK
aN:
	if t != 0 {
		goto aO
	}
	o = 699
	goto c
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
aP:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aQ:
	eg = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aa = v
	g = eg
	h = ax
	goto aD
aE:
	ek = m.Env.PyObject_GetAttr(m, d, bm)
	a = m.M
	e = ek
	goto aF
d:
	K = *(*int32)(unsafe.Add(a, uint32(r)+88))
	eo = m.G42
	if K == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	if x != s {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = 0
	ad = K
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ez = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bP {
		goto aT
	}
	eA = m.G17
	*(*int32)(unsafe.Add(a, uint32(eA))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aa
	if ae == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	eB = m.G17
	if g == 0 {
		c = eB
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = m.G17
	if 1073741823 < bV {
		c = eC
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	eD = m.G17
	if bW != 0 {
		c = eD
		goto a
	}
	dJ = g
	goto O
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto d
	}
	ay = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		bF = ay
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE
aU:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aa
	if af == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b2 = 695
	if g == 0 {
		o = b2
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		o = b2
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	b5 = 695
	if b4 != 0 {
		o = b5
		goto c
	}
	dG = b5
	dH = g
	goto U
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bH&67108864 == 0 {
		goto aV
	}
	eq = Fn3462(m, x, s)
	a = m.M
	aC = eq
W:
	if aC == 0 {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ac = ey
X:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = bM
	if ac == bM {
		goto q
	}
	ad = ac
	goto aS
aV:
	er = *(*int32)(unsafe.Add(a, uint32(x)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto h
	}
	if -1 < bH {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if et&1073741824 == 0 {
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eu&64 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bI < 1 {
		goto g
	}
	bJ = bI
	aA = az + 16
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ev == s {
		ac = K
		goto X
	}
	bK = bJ + -1
	if bK == 0 {
		goto g
	}
	bJ = bK
	aA = aA + 4
	goto aX
h:
	ex = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	aC = ex
	goto W
aW:
	aB = x
aY:
	if aB == 0 {
		goto aZ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bL != s {
		aB = bL
		goto aY
	}
	ac = K
	goto X
aZ:
	ew = m.G24
	aC = base.B2i32(s == ew)
	goto W
aJ:
	b6 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto aK
	}
	o = 698
	goto c
v:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		c = S
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto a
Y:
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	dD = m.G1
	Fn3445(m, dD+65232, dA, dD+4445)
	a = m.M
	aY = 0
	if aX == aY {
		c = aY
		goto a
	}
	S = aY
	T = aX
	goto v
aa:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aF = eZ
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	if z == 0 {
		goto a1
	}
	e0 = m.G5
	if z != e0 {
		goto a2
	}
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if cw != 0 {
		aF = cw
		goto a0
	}
	aG = 0
	A = aG
	i = aG
	j = aG
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		aJ = aI
		goto a4
	}
	cz = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	aJ = cz
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e2 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[13])))
	if B == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cA + 1
a6:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[16])))
	C = m.Env.PyObject_VectorcallMethod(m, e4, b+56, int32(-2147483647), B)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if C == 0 {
		goto i
	}
	if j == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[17])))
	aK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aK, e6)
	a = m.M
	if O == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		p = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cM + 1
	p = O
ad:
	fq = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[19])))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if dm == 0 {
		goto a8
	}
	fs = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, C, dl)
	a = m.M
	I = fs
a9:
	if I != 0 {
		goto ba
	}
	dA = 708
	an = p
	aX = C
	goto Y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ae
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if t != G {
		goto aa
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		c = ct
		goto a
	}
	cv = m.G17
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	c = cv
	goto a
aL:
	eR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[20])))
	if ag == 0 {
		goto bb
	}
	eS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	y = eS
bc:
	if y != 0 {
		goto bd
	}
	o = 702
	goto c
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	t = eL
	goto aN
aO:
	b9 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	eN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aD, eN)
	a = m.M
	if L == 0 {
		goto be
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		G = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ca + 1
	G = L
	goto z
be:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto ag
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cb, eP)
	a = m.M
	if eQ != 0 {
		goto bf
	}
	aZ = 699
	U = t
	goto n
ag:
	cc = Fn3464(m, aD)
	a = m.M
	if cc != 0 {
		G = cc
		goto z
	}
	aZ = 699
	U = t
	goto n
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bb:
	eT = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	y = eT
	goto bc
bd:
	ce = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[21])))
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aE, eV)
	a = m.M
	if N == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		F = N
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cf + 1
	F = N
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto ai
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if y != F {
		goto aa
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		c = cm
		goto a
	}
	co = m.G17
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	c = co
	goto a
ak:
	dA = 702
	an = y
	aX = 0
	goto Y
bg:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cg, eX)
	a = m.M
	if eY == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn3464(m, aE)
	a = m.M
	if ch == 0 {
		goto ak
	}
	F = ch
	goto ah
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cx + 1
bi:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cy + 1
bj:
	e1 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	i = e1
	j = aH
	goto a3
A:
	dz = m.G1
	Fn3445(m, dz+65232, 708, dz+4445)
	a = m.M
	S = 0
	T = C
	goto v
a7:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bk
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, dj, fo)
	a = m.M
	if fp == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dk = Fn3464(m, aK)
	a = m.M
	if dk == 0 {
		goto A
	}
	p = dk
	goto ad
i:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if cO != 0 {
		goto bl
	}
	f = 0
bm:
	e8 = m.G42
	D = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = m.G9
	if f == D {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(e9)))
	if f == n {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if -1 < fb {
		goto al
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fc&64 == 0 {
		goto al
	}
	if D == 0 {
		goto bn
	}
	P = 1
	if f == D {
		k = P
		goto b
	}
	if f == n {
		k = P
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL != 0 {
		goto bo
	}
	aM = f
bp:
	if aM == 0 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != D {
		aM = cP
		goto bp
	}
	k = P
b:
	ah = k
C:
	cY = ah
br:
	if cY == 0 {
		goto bs
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cZ
	if ai == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	fi = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < c2 {
		goto bt
	}
	fj = m.G17
	*(*int32)(unsafe.Add(a, uint32(fj))) = c2 + 1
bt:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = A
	if aj == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	fk = m.G17
	if i == 0 {
		c = fk
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = m.G17
	if 1073741823 < c8 {
		c = fl
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	fm = m.G17
	if c9 == 0 {
		dJ = i
		goto O
	}
	c = fm
	goto a
a5:
	if 1073741823 < aJ {
		goto i
	}
	cN = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
bl:
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	f = e7
	goto bm
bs:
	da = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = A
	if ak == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	df = 705
	if i == 0 {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		o = df
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	di = 705
	if dh == 0 {
		dG = di
		dH = i
		goto U
	}
	o = di
	goto c
al:
	fg = m.Env.PyErr_GivenExceptionMatches(m, f, D)
	a = m.M
	if fg != 0 {
		goto B
	}
	fh = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	cY = fh
	goto br
bn:
	cT = 1
	if f == n {
		k = cT
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aR == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cU {
		goto bv
	}
	ah = 0
	goto C
bq:
	fd = m.G24
	if D == fd {
		k = P
		goto b
	}
	aQ = f
bw:
	if aQ == 0 {
		goto bx
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if cS != n {
		aQ = cS
		goto bw
	}
	k = P
	goto b
bo:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= cQ) {
		ah = 0
		goto C
	}
	aN = aL + 16
	aO = cQ + -1
by:
	cR = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(cR == D) | base.B2i32(cR == n)
	if aP != 0 {
		k = aP
		goto b
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto by
	}
	k = aP
	goto b
bx:
	fe = m.G24
	ah = base.B2i32(n == fe)
	goto C
bu:
	aU = f
bz:
	if aU == 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cX != n {
		aU = cX
		goto bz
	}
	k = cT
	goto b
bv:
	aS = aR + 16
	aT = cU + -1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	cW = base.B2i32(cV == n)
	if cV == n {
		k = cW
		goto b
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bB
	}
	k = cW
	goto b
bA:
	ff = m.G24
	k = base.B2i32(n == ff)
	goto b
a8:
	ft = m.Env.PyObject_GetAttr(m, C, dl)
	a = m.M
	I = ft
	goto a9
ba:
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fv = m.G12
	if fu == fv {
		goto bC
	}
	al = -2147483647
	u = 0
	E = p
	am = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	dr = 0
	ds = Fn3456(m, E, am, al, dr)
	a = m.M
	if u == dr {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	if ds != 0 {
		S = ds
		T = C
		goto v
	}
	goto A
bC:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bD:
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = do + 1
bE:
	aV = 2
	aW = b + 56
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	al = aV
	u = R
	E = Q
	am = aW
	goto I
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, ex, b, ey, aZ, a0, bq, a1, ez, eA, E, aD, eB, eC, eD, aE int32
	var br, c, eE, bs, eF, bt, eG, aF, eH, eI, eJ, bu, bv, eK, n, bw int32
	var eL, eM, eN, eO, bx, by, bz, bA, bB, eP, bC, eQ, bD, eR, eS, o int32
	var eT, eU, eV, eW, bE, bF, bG, bH, bI, eX, bJ, eY, bK, eZ, e0, p int32
	var bL, e1, e2, e3, e4, bM, bN, bO, bP, bQ, e5, bR, e6, bS, e7, e8 int32
	var F, a2, w, bT, bU, bV, bW, bX, bY, e9, fa, e, bZ, b0, b1, fb int32
	var b2, a3, fc, fd, fe, ff, V, a4, b3, b4, fg, b5, fh, fi, fj, fk int32
	var fl, b6, fm, b7, fn, W, b8, fo, b9, X, ca, cb, cc, fp, a5, fq int32
	var Y, cd, ce, fr, fs, ft, cf, r, fu, cg, fv, ch, fw, fx, g, L int32
	var ci, cj, ck, fy, cl, fz, cm, fA, fB, G, cn, co, cp, cq, cr, a6 int32
	var Z, cs, ct, fC, fD, h, cu, cv, cw, cx, cy, cz, cA, cB, cC, fE int32
	var fF, fG, fH, fI, fJ, fK, f, fL, cD, fM, fN, fO, fP, aa, a7, cE int32
	var cF, fQ, cG, fR, fS, fT, fU, fV, cH, fW, cI, fX, ab, cJ, fY, cK int32
	var aG, cL, cM, aH, fZ, f0, aI, f1, f2, ac, N, cN, cO, cP, f3, f4 int32
	var cQ, d, cR, cS, cT, f5, f6, cU, cV, aJ, cW, f7, a8, aK, cX, f8 int32
	var cY, a9, cZ, c0, ad, f9, ga, gb, gc, c1, c2, c3, gd, ge, gf, aL int32
	var c4, aM, c5, ba, c6, c7, bb, c8, c9, ae, af, ag, da, db, i, dc int32
	var dd, gg, gh, aN, O, de, gi, P, gj, ah, df, gk, gl, dg, dh, di int32
	var dj, dk, dl, dm, s, t, u, dn, gm, do, gn, dp, gp, gq, v, dq int32
	var dr, ds, dt, du, dv, gr, gs, Q, dw, dx, dy, ai, bc, bd, be, bf int32
	var dz, dA, gt, gu, dB, dC, dD, dE, dF, bg, bh, bi, dG, dH, gv, gw int32
	var gx, gy, gz, dI, j, k, l, dJ, dK, dL, R, S, T, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, aO, aj, dX, ak, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, gA, gB, gC, gD, gE, al, U, am, an, ao, ap, aq int32
	var ar, as, d6, d7, aP, aQ, aR, aS, aT, aU, aV, aW, d8, d9, x, y int32
	var z, A, B, C, D, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bj int32
	var bk, bl, bm, bn, at, au, aX, av, aw, ek, bo, ax, ay, az, aA, aB int32
	var el, em, H, I, J, K, en, eo, ep, eq, er, es, et, q, aY, eu int32
	var ev, ew, aC int32
	var gF int64
	_, _, _, _, _, _, _ = eD, eJ, fI, gc, gf, gz, gE
	bp = 0
	ex = m.G0
	b = ex - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	ey = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(ey)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	if l3 == bp {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto b
	}
	if aZ == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF + 124857
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, aF+124398, b+80)
	a = m.M
b:
	ew = m.G1
	Fn3445(m, ew+41105, 1442, ew+4445)
	a = m.M
	aC = 0
g:
	m.G0 = b + 160
	return aC
z:
	bw = 1446
	if n == 0 {
		aj = bw
		goto e
	}
	eL = m.G18
	if n == eL {
		goto A
	}
	eM = m.G17
	if n == eM {
		goto A
	}
	eN = m.G5
	if n != eN {
		goto ao
	}
A:
	eO = m.G18
	bz = base.B2i32(n == eO)
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bz != 0 {
		goto h
	}
	eP = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[26])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bD == 0 {
		goto aq
	}
	eR = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	o = eR
ar:
	if o == 0 {
		aj = bw
		goto e
	}
	eT = m.G18
	if o == eT {
		goto C
	}
	eU = m.G17
	if o == eU {
		goto C
	}
	eV = m.G5
	if o != eV {
		goto as
	}
C:
	eW = m.G18
	bG = base.B2i32(o == eW)
at:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if bG != 0 {
		goto h
	}
	eX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bK == 0 {
		goto au
	}
	eZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	p = eZ
av:
	bL = 1447
	if p == 0 {
		aj = bL
		goto e
	}
	e1 = m.G18
	if p == e1 {
		goto E
	}
	e2 = m.G17
	if p == e2 {
		goto E
	}
	e3 = m.G5
	if p != e3 {
		goto aw
	}
E:
	e4 = m.G18
	bO = base.B2i32(p == e4)
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if bO == 0 {
		goto h
	}
	e5 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[27])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if bS == 0 {
		goto ay
	}
	e7 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	F = e7
az:
	if F == 0 {
		aj = bL
		goto e
	}
	a2 = 0
	w = Fn3588(m, F, a2, a2)
	a = m.M
	if w != 0 {
		goto aA
	}
	j = F
	k = a2
	l = 1447
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if dJ <= 1073741823 {
		goto aB
	}
	dK = 0
	at = k
	au = dK
	aX = l
	av = 0
	aw = dK
n:
	ek = m.G1
	Fn3445(m, ek+41105, aX, ek+4445)
	a = m.M
	bo = 0
	if at == bo {
		H = bo
		I = au
		J = av
		K = aw
		goto o
	}
	ax = bo
	ay = at
	az = au
	aA = av
	aB = aw
G:
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		H = ax
		I = az
		J = aA
		K = aB
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		H = ax
		I = az
		J = aA
		K = aB
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = ax
	I = az
	J = aA
	K = aB
o:
	if J == 0 {
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto p
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eq
	if eq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if I == 0 {
		q = H
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		q = H
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		q = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	q = H
c:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aY == 0 {
		aC = q
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eu {
		aC = q
		goto g
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev
	if ev != 0 {
		aC = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aC = q
	goto g
aC:
	eK = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	n = eK
	goto z
aD:
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	eE = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[25])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bt == 0 {
		goto aC
	}
	eG = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	n = eG
	goto z
x:
	if l2 != 1 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = br + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	c = aE
	goto r
y:
	a1 = 0
	ez = m.G1
	eA = Fn3571(m, l3, l1+l2<<2, b+144, a1, b+140, l2, aZ, ez+41118, a1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eA < a1 {
		goto aD
	}
	if l2 != 0 {
		c = E
		goto r
	}
	if E != 0 {
		c = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 124857
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aD+124398, b+112)
	a = m.M
	goto b
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bq + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	goto y
h:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
	q = c
	goto c
s:
	at = bk
	au = bn
	aX = bl
	av = bm
	aw = bj
	goto n
H:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	bj = ee
	bk = eg
	bl = eh
	bm = ei
	bn = ej
	goto s
f:
	if B == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if y == 0 {
		bj = x
		bk = z
		bl = A
		bm = C
		bn = D
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ec {
		bj = x
		bk = z
		bl = A
		bm = C
		bn = D
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ed
	if ed != 0 {
		at = z
		au = D
		aX = A
		av = C
		aw = x
		goto n
	}
	ee = x
	ef = y
	eg = z
	eh = A
	ei = C
	ej = D
	goto H
I:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aU
		C = aV
		D = aW
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aU
		C = aV
		D = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aU
	C = aV
	D = aW
	goto f
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if ap == 0 {
		x = al
		y = am
		z = an
		A = ao
		B = aq
		C = ar
		D = as
		goto f
	}
	aP = al
	aQ = am
	aR = an
	aS = ao
	aT = ap
	aU = aq
	aV = ar
	aW = as
	goto I
K:
	gA = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = m.G1
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+65605, b)
	a = m.M
	al = dY
	U = dZ
	am = d0
	an = d1
	ao = d2
	ap = bV
	aq = 0
	ar = d4
	as = d5
	goto i
L:
	ak = 0
	dY = ak
	dZ = w
	d0 = ak
	d1 = ak
	d2 = 1447
	d3 = bW
	d4 = ak
	d5 = ak
	goto K
e:
	dX = m.G1
	Fn3445(m, dX+41105, aj, dX+4445)
	a = m.M
	q = 0
	goto c
u:
	aj = 1448
	goto e
M:
	aO = 0
	al = aO
	U = dS
	am = dT
	an = aO
	ao = dU
	ap = dV
	aq = dW
	ar = aO
	as = aO
	goto i
N:
	dR = m.G1
	Fn3445(m, dR+41105, dN, dR+4445)
	a = m.M
	ax = 0
	ay = h
	az = dO
	aA = dP
	aB = dQ
	goto G
d:
	dM = 0
	dN = S
	dO = dM
	dP = T
	dQ = dM
	goto N
ao:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bx <= by {
		bz = by
		goto ap
	}
	j = n
	k = bx
	l = 1446
	goto a
aq:
	eS = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	o = eS
	goto ar
as:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bE <= bF {
		bG = bF
		goto at
	}
	j = o
	k = bE
	l = 1446
	goto a
au:
	e0 = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	p = e0
	goto av
aw:
	bM = 0
	bN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bM <= bN {
		bO = bN
		goto ax
	}
	j = p
	k = bM
	l = 1447
	goto a
ay:
	e8 = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	F = e8
	goto az
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+56))
	if bX == bV {
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bY == 0 {
		goto L
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[28])))
	e = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, w, fa)
	a = m.M
	if e != 0 {
		goto aG
	}
	bZ = 0
	co = w
	cp = 1447
	cq = bZ
	cr = bZ
aH:
	dS = co
	dT = 0
	dU = cp
	dV = cq
	dW = cr
	goto M
aI:
	a6 = 0
	Z = Fn3588(m, G, a6, a6)
	a = m.M
	if Z != 0 {
		goto aJ
	}
	dS = g
	dT = a6
	dU = cn
	dV = G
	dW = g
	goto M
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	fb = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[29])))
	if e == b2 {
		goto Q
	}
	a3 = 0
	fc = m.G5
	if e == fc {
		X = a3
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fe = m.G27
	if fd != fe {
		goto aK
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ff != 1 {
		X = a3
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = V & 32
	b3 = int32(uint32(V)>>2) & 7
	if b3 == 1 {
		goto aL
	}
	if b3 != 2 {
		goto aM
	}
	if a4 == 0 {
		goto aN
	}
	if V&64 != 0 {
		goto aO
	}
	b4 = 28
aP:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(e+b4))))
	W = fg
k:
	if W == 126 {
		goto Q
	}
	X = a3
j:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if X == 0 {
		goto h
	}
	cc = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[17])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[30])))
	fq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a5, fq)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		r = Y
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd + 1
	r = Y
S:
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[31])))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if ch == 0 {
		goto aR
	}
	fw = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, r, cg)
	a = m.M
	g = fw
aS:
	if g != 0 {
		goto aT
	}
	L = 0
	aP = L
	aQ = L
	aR = L
	aS = 1448
	aT = r
	aU = L
	aV = L
	aW = L
	goto I
Q:
	X = 1
	goto j
aK:
	b8 = 0
	fo = m.Env.PyObject_RichCompare(m, e, b2, int32(2))
	a = m.M
	b9 = Fn3579(m, fo)
	a = m.M
	if b8 <= b9 {
		X = b9
		goto j
	}
	j = e
	k = b8
	l = 1447
	goto a
aM:
	if a4 == 0 {
		goto aU
	}
	if V&64 != 0 {
		goto aV
	}
	b6 = 28
aW:
	b7 = e + b6
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(b7)))
	W = fn
	goto k
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	W = fl
	goto k
aL:
	if a4 == 0 {
		goto aY
	}
	if V&64 != 0 {
		goto aZ
	}
	b5 = 28
a0:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+b5))))
	W = fh
	goto k
aO:
	b4 = 20
	goto aP
aY:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	W = fj
	goto k
aZ:
	b5 = 20
	goto a0
aU:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b7 = fm
	goto aX
aV:
	b6 = 20
	goto aW
aQ:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto a1
	}
	fr = m.G22
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, ce, fs)
	a = m.M
	if ft == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cf = Fn3464(m, a5)
	a = m.M
	if cf == 0 {
		goto u
	}
	r = cf
	goto S
aR:
	fx = m.Env.PyObject_GetAttr(m, r, cg)
	a = m.M
	g = fx
	goto aS
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
a2:
	fy = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[27])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cm == 0 {
		goto a3
	}
	fA = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	G = fA
a4:
	cn = 1448
	if G != 0 {
		goto aI
	}
	co = g
	cp = cn
	cq = 0
	cr = g
	goto aH
a3:
	fB = m.Env.PyObject_GetAttr(m, c, cl)
	a = m.M
	G = fB
	goto a4
aJ:
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, fD, b+144, int32(-2147483646), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if h == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+56))
	if cB == 0 {
		goto a5
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC != 0 {
		goto a6
	}
a5:
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = m.G1
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+65605, b+16)
	a = m.M
a7:
	S = 1449
	T = 0
	goto d
a8:
	fL = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[29])))
	if f != cD {
		goto a9
	}
	aG = 1
v:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if aG == 0 {
		goto ba
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f0
	aI = 1450
	f1 = m.G6
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ac = Fn3456(m, f2, b+148, -2147483647, aH)
	a = m.M
	if ac == aH {
		S = aI
		T = aH
		goto d
	}
	N = 0
	Fn3493(m, ac, N, N, N)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		S = aI
		T = N
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		S = aI
		T = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aI
	T = N
	goto d
a6:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[28])))
	f = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, h, fK)
	a = m.M
	if f != 0 {
		goto a8
	}
	goto a7
a9:
	fM = m.G5
	if f == fM {
		aG = 0
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fO = m.G27
	if fN != fO {
		goto bb
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fP != 1 {
		goto bc
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = aa & 32
	cE = int32(uint32(aa)>>2) & 7
	if cE == 1 {
		goto bd
	}
	if cE != 2 {
		goto be
	}
	if a7 == 0 {
		goto bf
	}
	if aa&64 != 0 {
		goto bg
	}
	cF = 28
bh:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+cF))))
	ab = fQ
l:
	if ab == 126 {
		cJ = 2
		goto bi
	}
bc:
	cJ = 3
bi:
	aG = base.B2i32(2 == cJ)
	goto v
bb:
	fY = m.Env.PyObject_RichCompare(m, f, cD, int32(2))
	a = m.M
	cK = Fn3579(m, fY)
	a = m.M
	if 0 <= cK {
		aG = cK
		goto v
	}
	j = f
	k = h
	l = 1449
	goto a
be:
	if a7 == 0 {
		goto bj
	}
	if aa&64 != 0 {
		goto bk
	}
	cH = 28
bl:
	cI = f + cH
bm:
	fX = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = fX
	goto l
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU))))
	ab = fV
	goto l
bd:
	if a7 == 0 {
		goto bn
	}
	if aa&64 != 0 {
		goto bo
	}
	cG = 28
bp:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f+cG))))
	ab = fR
	goto l
bg:
	cF = 20
	goto bh
bn:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	ab = fT
	goto l
bo:
	cG = 20
	goto bp
bj:
	fW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cI = fW
	goto bm
bk:
	cH = 20
	goto bl
ba:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cQ = 0
	d = m.Env.PyObject_VectorcallMethod(m, f4, b+144, int32(-2147483646), cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if d == 0 {
		S = 1451
		T = cQ
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G13
	if cT == f5 {
		goto br
	}
	f6 = m.G14
	if cT != f6 {
		goto bs
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cU != 3 {
		ad = cU
		goto aa
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cW {
		a8 = cV
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cW + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = f7
bt:
	aK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cX {
		cY = a8
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = f8
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cZ <= 1073741823 {
		c7 = cZ
		bb = a9
		c8 = aJ
		c9 = aK
		goto ab
	}
	ae = a9
	af = aJ
	ag = aK
ac:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		s = ae
		t = af
		u = ag
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db == 0 {
		dj = d
		dk = ae
		dl = af
		dm = ag
		goto ad
	}
	s = ae
	t = af
	u = ag
m:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bv:
	gm = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[27])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if dp == 0 {
		goto bw
	}
	gp = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	v = gp
bx:
	dq = 0
	if v != 0 {
		goto by
	}
	dr = 0
	bc = dq
	bd = 1452
	be = dr
	bf = dr
ae:
	al = u
	U = c
	am = bc
	an = h
	ao = bd
	ap = be
	aq = bf
	ar = t
	as = s
	goto i
w:
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	gv = Fn3640(m)
	a = m.M
	if gv != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	gw = m.G1
	gx = m.G9
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+52812, b+64)
	a = m.M
bz:
	dI = 0
	x = dI
	y = bi
	z = h
	A = 1451
	B = O
	C = 0
	D = dI
	goto f
ad:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	s = dk
	t = dl
	u = dm
	goto m
bs:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bA
	}
	j = d
	k = h
	l = 1451
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(bb))) = c7 + 1
	ae = bb
	af = c8
	ag = c9
	goto ac
bB:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4 + 1
bC:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bD:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= c6 {
		ae = ba
		af = aL
		ag = aM
		goto ac
	}
	c7 = c6
	bb = ba
	c8 = aL
	c9 = aM
	goto ab
aa:
	if ad < 4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	f9 = m.G1
	ga = m.G9
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, f9+124482, b+32)
	a = m.M
	j = d
	k = h
	l = 1451
	goto a
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 3 {
		goto bB
	}
	ad = c0
	goto aa
bE:
	c1 = 1451
	if ad < 0 {
		j = d
		k = h
		l = c1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	c2 = m.G1
	if ad == 1 {
		goto bF
	}
	c3 = 27538
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + c3
	gd = m.G9
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, c2+52812, b+48)
	a = m.M
	j = d
	k = h
	l = c1
	goto a
bF:
	c3 = 124857
	goto bG
bA:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto ag
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	O = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if O == 0 {
		de = 0
		bg = gg + 27538
		bh = de
		bi = de
		goto w
	}
	gi = m.G1
	P = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if P == 0 {
		bg = gi + 124857
		bh = 1
		bi = 0
		goto w
	}
	gj = m.G1
	ah = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		bg = gj + 27538
		bh = 2
		bi = P
		goto w
	}
	df = 0
	gk = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gl = Fn3639(m, gk, 3)
	a = m.M
	if !(df <= gl) {
		dg = 0
		al = dg
		U = ah
		am = P
		an = h
		ao = 1451
		ap = i
		aq = O
		ar = dg
		as = df
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		s = ah
		t = O
		u = P
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		s = ah
		t = O
		u = P
		goto m
	}
	dj = i
	dk = ah
	dl = O
	dm = P
	goto ad
bw:
	gq = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	v = gq
	goto bx
ah:
	dY = u
	dZ = c
	d0 = v
	d1 = h
	d2 = 1452
	d3 = ds
	d4 = t
	d5 = s
	goto K
bH:
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dB = m.Env.PyObject_VectorcallMethod(m, gu, b+144, int32(-2147483644), int32(0))
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aj
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	if dB == 0 {
		goto bI
	}
	ax = dB
	ay = h
	az = s
	aA = t
	aB = u
	goto G
by:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt == 0 {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto ah
	}
	dv = 1452
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[36])))
	Q = m.T0[du].(func(*base.Module, int32, int32) int32)(m, v, gs)
	a = m.M
	if Q == 0 {
		dw = 0
		bc = v
		bd = dv
		be = dw
		bf = dw
		goto ae
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	ai = Fn3635(m, s, Q)
	a = m.M
	if ai != 0 {
		goto bH
	}
	bc = dq
	bd = dv
	be = 0
	bf = Q
	goto ae
bI:
	dN = 1452
	dO = s
	dP = t
	dQ = u
	goto N
aB:
	dL = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	R = 0
	if dL != 0 {
		at = k
		au = R
		aX = l
		av = R
		aw = R
		goto n
	}
	ee = R
	ef = j
	eg = k
	eh = l
	ei = R
	ej = R
	goto H
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, bc, dB, ao, bd, aJ, be, aK, bf, aL, dC, dD, aM, bg, aN int32
	var bh, ap, dE, dF, dG, aO, dH, dI, bi, aP, aQ, bj, dJ, bk, bl, aR int32
	var C, D, dK, dL, dM, dN, bm, bn, f, u, bo, dO, dP, v, bp, dQ int32
	var dR, c, aS, K, bq, br, bs, bt, dS, dT, w, dU, dV, d, bu, L int32
	var bv, bw, bx, aq, dW, aT, x, dX, by, aU, bz, aV, bA, dY, E, o int32
	var p, bB, bC, dZ, d0, N, O, bD, bE, aW, aX, bF, bG, k, ar, as int32
	var l, d1, d2, y, bH, F, bI, bJ, bK, bL, bM, bN, bO, d3, d4, G int32
	var P, bP, bQ, aY, aZ, bR, bS, r, at, au, z, bT, e, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, A, b3, b4, a0, b5, b6, av, b7, B, d5 int32
	var b8, d6, d7, d8, d9, ea, a1, b9, a2, ca, eb, cb, a3, cc, ec, ed int32
	var a4, cd, s, ce, ee, cf, ef, cg, eg, eh, H, ch, ei, ej, Q, ci int32
	var cj, ck, ek, cl, cm, R, cn, q, a5, el, co, cp, a6, cq, S, cr int32
	var a7, cs, ct, cu, cv, cw, cx, cy, cz, em, en, n, cA, cB, cC, cD int32
	var eo, ep, eq, er, cE, cF, cG, cH, es, T, et, eu, ev, a8, cI, U int32
	var a9, ew, ex, V, cJ, cK, aw, ey, ez, I, cL, cM, ba, cN, cO, cP int32
	var W, cQ, X, cR, cS, cT, ax, cU, cV, cW, cX, cY, cZ, J, ay, az int32
	var eA, eB, aA, c0, c1, c2, c3, c4, c5, bb, t, c6, aB, c7, c8, c9 int32
	var da, Y, db, dc, g, h, i, j, dd, Z, aa, ab, ac, ad, de, df int32
	var ae, af, ag, ah, aC, dg, dh, aD, di, dj, dk, ai, aj, ak, al, dl int32
	var dm, dn, do, dp, dq, aE, dr, ds, aF, dt, du, am, aG, eC, eD, eE int32
	var aH, dv, dw, aI, dx, dy, dz, an int32
	var eF int64
	_, _, _ = dG, eB, eE
	dA = m.G0
	b = dA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	eF = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	if l3 == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto M
	}
	bd = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto N
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 52989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 27538
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ap+124398, b)
	a = m.M
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI == 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dz = m.G1
	Fn3445(m, dz+52976, 1472, dz+4445)
	a = m.M
	an = 0
e:
	m.G0 = b + 112
	return an
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto d
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 52989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 27538
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, aG+124398, b+32)
	a = m.M
	goto c
am:
	am = C + 2
	goto b
an:
	am = C + 3
	goto b
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	bo = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
	v = Fn3440(m, dP, b+72, 1)
	a = m.M
	if v != 0 {
		goto ao
	}
	bp = 0
	g = bp
	h = u
	i = bp
	j = 1475
a:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dd == 0 {
		ae = g
		af = h
		ag = i
		ah = j
		goto g
	}
	Z = g
	aa = dd
	ab = h
	ac = i
	ad = j
O:
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = Z
	af = ab
	ag = ac
	ah = ad
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	dk = m.G1
	Fn3445(m, dk+52976, ah, dk+4445)
	a = m.M
	ai = ae
	aj = 0
	ak = af
	al = ag
ap:
	if ai == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if al == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		an = aj
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dt {
		an = aj
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = du
	if du != 0 {
		an = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = aj
	goto e
P:
	bi = (2 - l2) & 3
	if bi == 0 {
		aR = l2
		goto aq
	}
	aP = l2
	aQ = b + 64 + l2<<2
	bj = bi
ar:
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dJ == 0 {
		am = aP
		goto b
	}
	bk = aP + 1
	bl = bj + -1
	if bl != 0 {
		aP = bk
		aQ = aQ + 4
		bj = bl
		goto ar
	}
	aR = bk
aq:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = aR
	D = b + 64 + aR<<2
as:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if dK == 0 {
		am = C
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dL != 0 {
		goto at
	}
	am = C + 1
	goto b
aj:
	aO = 0
	dH = m.G1
	dI = Fn3571(m, l3, bd, b+72, aO, b+64, l2, ao, dH+52989, aO)
	a = m.M
	if dI < aO {
		goto c
	}
	goto P
M:
	if l2 != 2 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = 0
	dC = m.G1
	dD = Fn3571(m, l3, bd, b+72, aL, b+64, l2, ao, dC+52989, aL)
	a = m.M
	if dD < aL {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto P
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto N
at:
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dM == 0 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dN == 0 {
		goto an
	}
	bm = C + 4
	if bm != 2 {
		C = bm
		D = D + 16
		goto as
	}
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[39])))
	c = Fn3442(m, v, dR)
	a = m.M
	if c == 0 {
		aS = 0
		Z = aS
		aa = v
		ab = aS
		ac = aS
		ad = 1475
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	if K == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[42])))
	w = Fn3440(m, dT, b+72, 1)
	a = m.M
	if w == 0 {
		g = c
		h = bs
		i = 0
		j = 1476
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[41])))
	d = Fn3442(m, w, dV)
	a = m.M
	if d == 0 {
		bu = 0
		Z = c
		aa = w
		ab = bu
		ac = bu
		ad = 1476
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	if L == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bx = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aT = dW
ay:
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	if x == 0 {
		goto az
	}
	dX = m.G5
	if x != dX {
		goto aA
	}
az:
	by = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if by != 0 {
		aT = by
		goto ay
	}
	aU = 0
	E = aU
	o = aU
	p = aU
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = m.G12
	if dZ == d0 {
		goto aE
	}
	k = 0
	ar = bx
	as = -2147483647
	l = d
u:
	d1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	d2 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43])))
	if y == 0 {
		goto aF
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bH + 1
aG:
	F = m.Env.PyObject_Vectorcall(m, l, ar, as, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if k == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	if F != 0 {
		goto aH
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	A = bO
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if A == a0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	av = 1478
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if b7 == 0 {
		t = av
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if B == c {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if b8&67108864 == 0 {
		goto aI
	}
	d6 = Fn3462(m, B, c)
	a = m.M
	a4 = d6
V:
	if a4 == 0 {
		t = av
		goto i
	}
x:
	cd = m.G1
	Fn3445(m, cd+52976, 1478, cd+4445)
	a = m.M
	Fn3446(m, aq, b+108, b+104, b+100)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ce + 1
aJ:
	ee = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[44])))
	ef = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cg == 0 {
		goto aK
	}
	eg = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, s, cf)
	a = m.M
	H = eg
aL:
	if H == 0 {
		goto j
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	ei = m.G9
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	Q = Fn3456(m, ej, b+76, -2147483647, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	if Q == 0 {
		goto j
	}
	ck = 0
	ek = m.G5
	Fn3493(m, Q, ck, ck, ek)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)+92))
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = a5
	if q == a5 {
		goto aM
	}
	el = m.G5
	if q != el {
		goto aN
	}
aM:
	if q == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cP = 0
	W = cP
	cQ = a5
	X = cP
aO:
	Fn3446(m, R, b+96, b+92, b+88)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto X
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cT = *(*int32)(unsafe.Add(a, uint32(R)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cQ
	if ax == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if X == 0 {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto Y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if eA == J {
		goto Y
	}
	eB = m.Env.PyException_SetTraceback(m, az, J)
	a = m.M
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = az
	if aA == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if ay == 0 {
		goto D
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if J == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	t = 1480
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = E
	if aB == 0 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	if o == 0 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	Y = 0
	if p == Y {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = c
	h = Y
	i = d
	j = t
	goto a
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bz + 1
aP:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aQ:
	dY = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	E = x
	o = aV
	p = dY
	goto aB
aE:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
aS:
	aW = 2
	aX = b + 72
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		k = O
		ar = aX
		as = aW
		l = N
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		k = O
		ar = aX
		as = aW
		l = N
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = O
	ar = aX
	as = aW
	l = N
	goto u
aT:
	if o == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto I
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if p == 0 {
		goto J
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cy + 1
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	n = m.Env.PyObject_VectorcallMethod(m, en, b+72, int32(-2147483647), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = 1481
	if n == cC {
		g = c
		h = e
		i = d
		j = cD
		goto a
	}
	eo = m.G18
	if n == eo {
		goto aa
	}
	ep = m.G17
	if n == ep {
		goto aa
	}
	eq = m.G5
	if n != eq {
		goto aV
	}
aa:
	er = m.G18
	cF = base.B2i32(n == er)
aW:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cF != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	es = m.G1
	T = m.Env.PyObject_Repr(m, bn)
	a = m.M
	if T != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aZ:
	ae = c
	af = e
	ag = d
	ah = 1482
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		A = k
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		A = k
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = k
	goto w
aH:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G12
	if d3 == d4 {
		goto a0
	}
	r = 0
	at = -2147483647
	au = bx
	z = f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	bT = 0
	e = Fn3456(m, z, au, at, bT)
	a = m.M
	if r == bT {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if e != 0 {
		goto aT
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	goto h
a0:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bP + 1
a1:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aY = 2
	aZ = b + 72
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		r = P
		at = aY
		au = aZ
		z = G
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		r = P
		at = aY
		au = aZ
		z = G
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = P
	at = aY
	au = aZ
	z = G
	goto K
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	if -1 < d8 {
		goto k
	}
	if -1 < b8 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if d9&1073741824 == 0 {
		goto k
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ea&64 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a1 == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if b9 < 1 {
		t = av
		goto i
	}
	a2 = a1 + 16
	ca = b9
a4:
	eb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eb == c {
		goto x
	}
	cb = ca + -1
	if cb == 0 {
		t = av
		goto i
	}
	a2 = a2 + 4
	ca = cb
	goto a4
k:
	ed = m.Env.PyErr_GivenExceptionMatches(m, B, c)
	a = m.M
	a4 = ed
	goto V
a3:
	a3 = B
a5:
	if a3 == 0 {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cc != c {
		a3 = cc
		goto a5
	}
	goto x
a6:
	ec = m.G24
	a4 = base.B2i32(c == ec)
	goto V
aK:
	eh = m.Env.PyObject_GetAttr(m, s, cf)
	a = m.M
	H = eh
	goto aL
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cq + 1
a7:
	S = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if S != 0 {
		goto a8
	}
	a7 = 0
ae:
	W = a7
	cQ = q
	X = a6
	goto aO
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		a7 = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cr + 1
	a7 = S
	goto ae
aV:
	cE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cE < 0 {
		g = c
		h = e
		i = d
		j = cD
		goto a
	}
	cF = cE
	goto aW
af:
	a9 = 1482
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[46])))
	V = m.Env.PyUnicode_Concat(m, ex, U)
	a = m.M
	if V == 0 {
		g = c
		h = e
		i = d
		j = a9
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto ag
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	ey = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	I = Fn3456(m, ez, b+76, -2147483647, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	if I == 0 {
		g = c
		h = e
		i = d
		j = a9
		goto a
	}
	ba = 0
	Fn3493(m, I, ba, ba, ba)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = e
	i = d
	j = a9
	goto a
aX:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
a9:
	ai = c
	aj = e
	ak = e
	al = d
	goto ap
aY:
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[47])))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ev = m.G27
	if eu == ev {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
		U = T
		goto af
	}
	a8 = Fn3595(m, T, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 == 0 {
		goto aZ
	}
	U = a8
	goto af
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, bk, dV, ah, bl, ay, bm, az, bn, dW, dX, aA, bo, aB, bp int32
	var ai, dY, dZ, d0, d1, d2, bq, aC, aD, br, d3, bs, bt, aE, G, H int32
	var d4, d5, d6, d7, bu, o, p, aF, I, d8, aG, z, d9, bv, aH, bw int32
	var aI, bx, ea, A, d, e, by, eb, aJ, ec, Q, bz, bA, ed, ee, ef int32
	var bB, q, eg, eh, aK, aL, bC, bD, bE, bF, bG, R, J, bH, f, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ei, aM, ej, S, bT, bU int32
	var ek, c, el, B, em, j, en, eo, ep, T, aN, aO, bV, bW, aP, aQ int32
	var bX, aR, eq, aS, bY, er, bZ, aT, b0, aU, aV, b1, b2, aW, b3, es int32
	var g, aj, et, eu, b4, ak, b5, b6, b7, ev, b8, ew, b9, al, ca, cb int32
	var cc, cd, ex, ce, ey, cf, ez, eA, cg, am, ch, ci, cj, ck, cl, cm int32
	var cn, co, eB, eC, eD, cp, l, cq, eE, aX, eF, U, cr, cs, eG, eH int32
	var eI, ct, r, eJ, eK, aY, aZ, cu, cv, cw, cx, V, K, cy, cz, W int32
	var cA, cB, cC, cD, eL, eM, a0, a1, cE, cF, cG, cH, X, cI, L, cJ int32
	var N, cK, cL, cM, cN, cO, cP, eN, eO, eP, eQ, Y, h, a2, eR, cQ int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, an, e3, a3, cR, k int32
	var a4, e4, cS, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ao, n int32
	var a5, fg, cT, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ap, cU int32
	var s, a6, fs, ft, fu, cV, fv, fw, fx, cW, a7, a8, a9, ba, cX, C int32
	var cY, cZ, c0, c1, c2, c3, fy, fz, aq, ar, c4, bb, bc, fA, c5, fB int32
	var fC, bd, be, c6, c7, c8, c9, Z, D, da, db, dc, fD, E, dd, aa int32
	var de, df, dg, dh, di, dj, fE, dk, dl, fF, dm, fG, fH, dn, do, bf int32
	var as, bg, bh, bi, bj, dp, dq, dr, ds, dt, du, dv, t, u, F, v int32
	var w, x, dw, dx, dy, dz, dA, dB, ab, y, ac, dC, dD, dE, O, P int32
	var dF, dG, ad, ae, dH, dI, dJ, dK, i, at, dL, dM, au, dN, dO, af int32
	var av, fI, fJ, fK, aw, dP, dQ, ax, dR, dS, dT, ag int32
	var fL int64
	_, _ = d0, fK
	dU = m.G0
	b = dU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bk = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	fL = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fL
	if l3 == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto g
	}
	if ah == 0 {
		goto F
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto G
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 39743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27538
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+124398, b)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	dT = m.G1
	Fn5002(m, dT+39712, 662, dT+1555)
	a = m.M
	ag = 0
i:
	m.G0 = b + 112
	return ag
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 39743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 27538
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, av+124398, b+32)
	a = m.M
	goto g
aq:
	af = G + 2
	goto c
ar:
	af = G + 3
	goto c
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = b + 84
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aG = d8
as:
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	if z == 0 {
		goto at
	}
	d9 = m.G5
	if z != d9 {
		goto au
	}
at:
	bv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bv != 0 {
		aG = bv
		goto as
	}
	aH = 0
	A = aH
	d = aH
	e = aH
av:
	by = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[50])))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51])))
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aJ, ec)
	a = m.M
	if Q == 0 {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		q = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz + 1
	q = Q
H:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eh = m.G12
	if eg == eh {
		goto ax
	}
	bG = aF
	R = q
	J = 0
	bH = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	f = Fn4996(m, R, bG, bH)
	a = m.M
	if J == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	if f == 0 {
		goto m
	}
	if d == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto n
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bS = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[50])))
	aM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[52])))
	ej = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aM, ej)
	a = m.M
	if S == 0 {
		goto az
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		l = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
	l = S
J:
	cq = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[50])))
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[53])))
	eF = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aX, eF)
	a = m.M
	if U == 0 {
		goto aA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		r = U
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cr + 1
	r = U
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = m.G12
	if eJ == eK {
		goto aB
	}
	V = r
	K = 0
	cy = -2147483647
	cz = aF
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	W = Fn4996(m, V, cz, cy)
	a = m.M
	if K == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto L
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	if W == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = m.G12
	if eL == eM {
		goto aD
	}
	X = l
	cI = -2147483646
	L = 0
	cJ = aF
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = Fn4996(m, X, cJ, cI)
	a = m.M
	if L == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto M
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if N == 0 {
		goto t
	}
	eN = m.G5
	if N != eN {
		goto aF
	}
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[54])))
	eQ = m.G5
	Y = 682
	h = Fn4993(m, eP)
	a = m.M
	if h == 0 {
		O = eQ
		P = Y
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eR = m.G27
	if a2 != eR {
		goto aG
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		k = p
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
	k = p
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G27
	if a4 != e4 {
		goto aH
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		n = o
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cS + 1
	n = o
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fg = m.G27
	if a5 != fg {
		goto aI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		s = f
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cT + 1
	s = f
Q:
	a6 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = 25
	a8 = 31
	a9 = 2
	ba = 7
	cX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = Fn5129(m, b+80, 6, fv+fw+fx+67, cW<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cW)>>(uint(a9)%32))&ba|(cV<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cV)>>(uint(a9)%32))&ba)|(cX<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cX)>>(uint(a9)%32))&ba))
	a = m.M
	if C == 0 {
		aq = s
		ar = n
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto S
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto T
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fz = m.G12
	if fy == fz {
		goto aJ
	}
	Z = 0
	D = h
	da = -2147483647
	db = b + 72
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	dc = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	E = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[59])))
	if E == 0 {
		goto aL
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dd + 1
aM:
	aa = m.Env.PyObject_Vectorcall(m, D, db, da, E)
	a = m.M
	Fn4980(m, Z)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto V
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	di = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < di {
		goto X
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dj
	if dj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	fE = m.G5
	if aa == 0 {
		O = fE
		P = Y
		goto d
	}
	dk = 0
	Fn5037(m, aa, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(aa)))
	fF = m.G5
	if 1073741823 < dl {
		O = fF
		P = Y
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dm
	fG = m.G5
	if dm != 0 {
		O = fG
		P = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	fH = m.G5
	O = fH
	P = Y
d:
	dF = m.G1
	Fn5002(m, dF+39712, P, dF+1555)
	a = m.M
	dG = O
aN:
	ad = 0
	ae = dG
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		goto Y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if ae == 0 {
		i = ad
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		i = ad
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		i = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = ad
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		ag = i
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		ag = i
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		ag = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = i
	goto i
Z:
	bq = (2 - l2) & 3
	if bq == 0 {
		aE = l2
		goto aP
	}
	aC = l2
	aD = b + 56 + l2<<2
	br = bq
aQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if d3 == 0 {
		af = aC
		goto c
	}
	bs = aC + 1
	bt = br + -1
	if bt != 0 {
		aC = bs
		aD = aD + 4
		br = bt
		goto aQ
	}
	aE = bs
aP:
	if uint32(l2+1) < 3 {
		goto j
	}
	G = aE
	H = b + 56 + aE<<2
aR:
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if d4 == 0 {
		af = G
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if d5 != 0 {
		goto aS
	}
	af = G + 1
	goto c
an:
	d1 = m.G1
	d2 = Fn5104(m, l3, bl, b+80, b+56, l2, ah, d1+39743)
	a = m.M
	if d2 < 0 {
		goto g
	}
	goto Z
F:
	if l2 != 2 {
		goto ap
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bo {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bo + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto j
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	dW = m.G1
	dX = Fn5104(m, l3, bl, b+80, b+56, l2, ah, dW+39743)
	a = m.M
	if dX < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Z
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bm {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto G
aS:
	d6 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if d6 == 0 {
		goto aq
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if d7 == 0 {
		goto ar
	}
	bu = G + 4
	if bu != 2 {
		G = bu
		H = H + 16
		goto aR
	}
	goto j
au:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
aX:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bx + 1
aY:
	ea = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	d = aI
	e = ea
	goto av
t:
	O = 0
	P = 680
	goto d
az:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto aZ
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, co, eC)
	a = m.M
	if eD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cp = Fn5005(m, aM)
	a = m.M
	if cp == 0 {
		goto t
	}
	l = cp
	goto J
m:
	bU = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if bU != 0 {
		goto a0
	}
	c = 0
a1:
	el = m.G9
	B = *(*int32)(unsafe.Add(a, uint32(el)))
	em = m.G15
	if c == B {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(em)))
	if c == j {
		goto v
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto aa
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ep&64 == 0 {
		goto aa
	}
	if B == 0 {
		goto a2
	}
	T = 1
	if c == B {
		g = T
		goto a
	}
	if c == j {
		g = T
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aN != 0 {
		goto a3
	}
	aO = c
a4:
	if aO == 0 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bV != B {
		aO = bV
		goto a4
	}
	g = T
a:
	aj = g
w:
	b4 = aj
a6:
	if b4 == 0 {
		goto a7
	}
v:
	ak = *(*int32)(unsafe.Add(a, uint32(I)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = b5
	if ak == b5 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	ev = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < b8 {
		goto a8
	}
	ew = m.G17
	*(*int32)(unsafe.Add(a, uint32(ew))) = b8 + 1
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	al = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = A
	if al == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	ex = m.G17
	if e == 0 {
		i = ex
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	ey = m.G17
	if 1073741823 < ce {
		i = ey
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	ez = m.G17
	if cf != 0 {
		i = ez
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	eA = m.G17
	i = eA
	goto b
aw:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a9
	}
	ed = m.G22
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bA, ee)
	a = m.M
	if ef == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bB = Fn5005(m, aJ)
	a = m.M
	if bB == 0 {
		goto m
	}
	q = bB
	goto H
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
ba:
	bD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bD {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD + 1
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto ab
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	bG = b + 80
	R = aK
	J = aL
	bH = 2
	goto ay
a0:
	ek = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	c = ek
	goto a1
a7:
	cg = *(*int32)(unsafe.Add(a, uint32(I)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = A
	if am == 0 {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cn = m.G1
	Fn5002(m, cn+39712, 675, cn+1555)
	a = m.M
	i = 0
	goto b
aa:
	et = m.Env.PyErr_GivenExceptionMatches(m, c, B)
	a = m.M
	if et != 0 {
		goto v
	}
	eu = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	b4 = eu
	goto a6
a2:
	bZ = 1
	if c == j {
		g = bZ
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aT == 0 {
		goto bc
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= b0 {
		goto bd
	}
	aj = 0
	goto w
a5:
	eq = m.G24
	if B == eq {
		g = T
		goto a
	}
	aS = c
be:
	if aS == 0 {
		goto bf
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if bY != j {
		aS = bY
		goto be
	}
	g = T
	goto a
a3:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if !(1 <= bW) {
		aj = 0
		goto w
	}
	aP = aN + 16
	aQ = bW + -1
bg:
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = base.B2i32(bX == B) | base.B2i32(bX == j)
	if aR != 0 {
		g = aR
		goto a
	}
	if aQ != 0 {
		aP = aP + 4
		aQ = aQ + -1
		goto bg
	}
	g = aR
	goto a
bf:
	er = m.G24
	aj = base.B2i32(j == er)
	goto w
bc:
	aW = c
bh:
	if aW == 0 {
		goto bi
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b3 != j {
		aW = b3
		goto bh
	}
	g = bZ
	goto a
bd:
	aU = aT + 16
	aV = b0 + -1
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = base.B2i32(b1 == j)
	if b1 == j {
		g = b2
		goto a
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto bj
	}
	g = b2
	goto a
bi:
	es = m.G24
	g = base.B2i32(j == es)
	goto a
e:
	if y == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	dE = m.G1
	Fn5002(m, dE+39712, ac, dE+1555)
	a = m.M
	dG = ab
	goto aN
f:
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if t == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto E
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if x == 0 {
		ab = u
		y = v
		ac = w
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		ab = u
		y = v
		ac = w
		goto e
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		ab = u
		y = v
		ac = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = u
	y = v
	ac = w
	goto e
ad:
	dv = 0
	t = dv
	u = dr
	F = ds
	v = dt
	w = du
	x = dv
	goto f
ae:
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		goto af
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	if bh == 0 {
		ab = bg
		y = bi
		ac = bj
		goto e
	}
	dr = bg
	ds = bh
	dt = bi
	du = bj
	goto ad
r:
	bf = 0
	as = l
	bg = bf
	bh = bf
	bi = bf
	bj = 680
	goto ae
aA:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bk
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, cs, eH)
	a = m.M
	if eI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	ct = Fn5005(m, aX)
	a = m.M
	if ct == 0 {
		goto r
	}
	r = ct
	goto K
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cu {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cu + 1
bl:
	cv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cv {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cv + 1
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	V = aY
	K = aZ
	cy = 2
	cz = b + 80
	goto aC
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cE + 1
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cF + 1
bo:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	X = a0
	cI = 3
	L = a1
	cJ = b + 80
	goto aE
aF:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cR + 1
bp:
	ad = N
	ae = N
	goto aO
aG:
	eS = m.G26
	if a2 != eS {
		goto bq
	}
	eT = m.G26
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+44))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	an = eV
ai:
	e3 = m.G5
	if an != 0 {
		k = an
		goto O
	}
	a3 = 0
	t = a3
	u = e3
	F = h
	v = a3
	w = 683
	x = a3
	goto f
bq:
	eW = m.G10
	if a2 == eW {
		eX = m.G10
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		an = eZ
		goto ai
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[60])))
	e2 = m.Env.PyObject_Format(m, p, e1)
	a = m.M
	an = e2
	goto ai
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c6 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c6 + 1
br:
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
bs:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	Z = be
	D = bd
	da = 2
	db = b + 68
	goto aK
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = 0
	bc = 683
	fA = m.G5
	if 1073741823 < c4 {
		t = aq
		u = fA
		F = h
		v = bb
		w = bc
		x = ar
		goto f
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	fB = m.G5
	if c5 != 0 {
		t = aq
		u = fB
		F = h
		v = bb
		w = bc
		x = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fC = m.G5
	t = aq
	u = fC
	F = h
	v = bb
	w = bc
	x = ar
	goto f
ak:
	aq = 0
	ar = cU
	goto R
aH:
	e5 = m.G26
	if a4 != e5 {
		goto bt
	}
	e6 = m.G26
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ao = e8
al:
	if ao != 0 {
		n = ao
		goto P
	}
	cU = 0
	goto ak
bt:
	e9 = m.G10
	if a4 == e9 {
		fa = m.G10
		fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
		fc = m.T0[fb].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ao = fc
		goto al
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[60])))
	ff = m.Env.PyObject_Format(m, o, fe)
	a = m.M
	ao = ff
	goto al
aI:
	fh = m.G26
	if a5 != fh {
		goto bu
	}
	fi = m.G26
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ap = fk
am:
	if ap != 0 {
		s = ap
		goto Q
	}
	cU = n
	goto ak
bu:
	fl = m.G10
	if a5 == fl {
		fm = m.G10
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ap = fo
		goto am
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[60])))
	fr = m.Env.PyObject_Format(m, f, fq)
	a = m.M
	ap = fr
	goto am
aL:
	dn = 682
	do = m.G5
	if Z == 0 {
		dr = do
		ds = D
		dt = C
		du = dn
		goto ad
	}
	as = Z
	bg = do
	bh = D
	bi = C
	bj = dn
	goto ae
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eC, b, eD, aX, aY, bt, eE, bu, eF, B, aj, eG, eH, eI, ak int32
	var bv, L, bw, al, bx, eJ, by, bz, N, eK, am, eL, eM, eN, bA, bB int32
	var aZ, eO, bC, bD, bE, bF, bG, bH, c, bI, bJ, eP, a0, eQ, O, bK int32
	var bL, eR, eS, eT, bM, l, bN, eU, a1, eV, P, bO, bP, eW, eX, eY int32
	var bQ, q, bR, bS, bT, bU, eZ, e0, e1, e2, e3, e4, e5, y, bV, bW int32
	var bX, bY, e6, bZ, a2, e7, b0, e8, e9, J, an, fa, fb, a3, a4, b1 int32
	var b2, b3, b4, b5, Q, K, b6, e, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ao, fc, fd, fe, ff, cf, cg, C, ch, fg, fh, ci, cj, ck, cl, fi int32
	var cm, a5, fj, cn, fk, fl, n, co, cp, cq, fm, fn, ap, cr, a6, cs int32
	var ct, cu, cv, cw, f, cx, aq, cy, fo, cz, cA, D, fp, fq, cB, cC int32
	var cD, cE, z, cF, cG, fr, R, fs, ft, fu, fv, fw, j, cH, cI, r int32
	var S, ar, cJ, cK, cL, cM, fx, fy, cN, cO, cP, cQ, cR, as, cS, cT int32
	var cU, cV, cW, cX, fz, cY, cZ, c0, c1, c2, c3, c4, c5, c6, a7, o int32
	var at, c7, s, h, i, fA, fB, c8, fC, a8, c9, a9, da, db, ba, bb int32
	var dc, dd, fD, fE, fF, de, df, dg, dh, di, dj, dk, d, au, dl, fG int32
	var fH, dm, dn, av, do, fI, dp, bc, dq, dr, T, fJ, fK, fL, fM, bd int32
	var ds, dt, fN, fO, fP, aw, du, be, dv, dw, bf, dx, U, V, dy, dz int32
	var k, dA, dB, fQ, bg, A, W, dC, fR, fS, dD, dE, dF, dG, dH, p int32
	var g, dI, dJ, dK, dL, fT, E, dM, dN, fU, fV, dO, dP, dQ, dR, ax int32
	var t, dS, fW, bh, fX, fY, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, fZ, d4, d5, f0, f1, f2, bi, bj, d6, ay, d7, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, d8, d9, aJ, aK, F, aL, aM, ea, eb, bk int32
	var bl, bm, bn, aN, bo, bp, bq, X, ec, ed, ee, ef, br, eg, eh, ei int32
	var ej, ek, Y, Z, aa, ab, ac, ad, ae, el, em, G, aO, aP, H, aQ int32
	var I, en, eo, ep, eq, er, es, aR, aS, aT, u, v, w, x, et, af int32
	var ag, aU, ah, eu, ev, ew, ex, ey, ez, aV, eA, eB, ai int32
	var f3, aW int64
	_, _, _, _, _, _, _ = eI, eK, eN, fp, fM, fP, f2
	bs = 0
	eC = m.G0
	b = eC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	eD = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f3
	if l3 == bs {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto b
	}
	if aX == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 124857
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, am+124398, b+48)
	a = m.M
b:
	bH = m.G1
	Fn6861(m, bH+96370, 37, bH+2570)
	a = m.M
	ai = 0
c:
	m.G0 = b + 128
	return ai
F:
	if ag == 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eu {
		goto i
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ev
	if ev != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if af == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV == 0 {
		ai = ah
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		ai = ah
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		ai = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ai = ah
	goto c
a:
	et = m.G1
	Fn6861(m, et+96370, w, et+2570)
	a = m.M
	af = u
	ag = v
	aU = x
	ah = 0
	goto F
d:
	u = aR
	v = 0
	w = aS
	x = aT
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
as:
	bJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[62])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[63])))
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eP, a0, eQ)
	a = m.M
	if O == 0 {
		goto at
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		l = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
	l = O
I:
	bN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[62])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	eV = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eU, a1, eV)
	a = m.M
	if P == 0 {
		goto au
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		q = P
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	q = P
J:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto K
	}
	eZ = m.G27
	e0 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, q, eZ)
	a = m.M
	y = e0
L:
	bV = 44
	if y != 0 {
		goto av
	}
	bW = 0
	eg = bW
	eh = bV
	ei = q
	ej = bW
aw:
	ek = 0
	Y = ek
	Z = eg
	aa = l
	ab = eh
	ac = ei
	ad = ej
	ae = ek
M:
	el = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < el {
		G = Y
		aO = Z
		aP = ab
		H = ac
		aQ = ad
		I = ae
		goto k
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = em
	if em != 0 {
		G = Y
		aO = Z
		aP = ab
		H = ac
		aQ = ad
		I = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = Y
	aO = Z
	aP = ab
	H = ac
	aQ = ad
	I = ae
k:
	if H == 0 {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	u = aQ
	v = aO
	w = aP
	x = c
	goto a
N:
	aZ = 0
	eO = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bC = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, al, aZ)
	a = m.M
	if bC != 0 {
		c = bC
		goto H
	}
	bD = 37
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		aR = aZ
		aS = bD
		aT = bE
		goto d
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	aR = aZ
	aS = bD
	aT = bG
	goto d
ax:
	if B == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	bw = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[66])))
	if bx < 1 {
		goto N
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if eJ != 12 {
		goto N
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[66]))) = bz
	N = *(*int32)(unsafe.Add(a, uint32(by+1009764+bz<<2)+756))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	eK = m.Env.PyObject_Init(m, N, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
	goto H
D:
	if l2 != 1 {
		goto ar
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	L = ak
	goto o
E:
	eE = m.G1
	bu = 0
	eF = Fn6966(m, l3, l1+l2<<2, b+112, b+108, l2, aX, eE+96454, bu)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eF < bu {
		goto ax
	}
	if l2 != 0 {
		L = B
		goto o
	}
	if B != 0 {
		L = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 124857
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aj+124398, b+80)
	a = m.M
	goto b
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto E
O:
	aR = 0
	aS = 44
	aT = c
	goto d
at:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aA
	}
	eR = m.G22
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bL, eS)
	a = m.M
	if eT == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bM = Fn6864(m, a0)
	a = m.M
	if bM == 0 {
		goto O
	}
	l = bM
	goto I
P:
	br = 0
	eg = br
	eh = 44
	ei = br
	ej = br
	goto aw
au:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aB
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, bP, eX)
	a = m.M
	if eY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bQ = Fn6864(m, a1)
	a = m.M
	if bQ == 0 {
		goto P
	}
	q = bQ
	goto J
K:
	if bS == 0 {
		goto aC
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if e1 != 0 {
		e2 = m.G27
		e3 = Fn6865(m, q, e2)
		a = m.M
		y = e3
		goto L
	}
aC:
	e4 = m.G27
	e5 = Fn6866(m, q, e4)
	a = m.M
	y = e5
	goto L
av:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	e6 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[67])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b0 == 0 {
		goto aD
	}
	e8 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, a2, bZ)
	a = m.M
	J = e8
aE:
	if J != 0 {
		goto aF
	}
	an = 0
	Y = y
	Z = an
	aa = l
	ab = bV
	ac = an
	ad = an
	ae = an
	goto M
aD:
	e9 = m.Env.PyObject_GetAttr(m, a2, bZ)
	a = m.M
	J = e9
	goto aE
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fb = m.G12
	if fa == fb {
		goto aG
	}
	b5 = b + 116
	Q = l
	K = 0
	b6 = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	e = Fn6867(m, Q, b5, b6)
	a = m.M
	if K == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	ao = 0
	if e != 0 {
		goto aI
	}
	aR = ao
	aS = 44
	aT = c
	goto d
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	b5 = b + 112
	Q = a3
	K = a4
	b6 = 3
	goto aH
aI:
	fc = m.G18
	if e == fc {
		goto V
	}
	fd = m.G17
	if e == fd {
		goto V
	}
	fe = m.G5
	if e != fe {
		goto aL
	}
V:
	ff = m.G18
	cg = base.B2i32(e == ff)
aM:
	if cg == 0 {
		goto aN
	}
	f = e
e:
	cx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	if cy < 1 {
		goto W
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fo != 32 {
		goto W
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[69]))) = cA
	D = *(*int32)(unsafe.Add(a, uint32(cz+1009764+cA<<2)+792))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(D))) = aW
	fp = m.Env.PyObject_Init(m, D, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	z = D
aO:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cG + 1
aQ:
	fr = m.G2
	R = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	ft = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[71])))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	j = Fn6973(m, fs, fr+3726, ft, z, fu, fv, fw)
	a = m.M
	if j == 0 {
		S = z
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	r = m.Env.PyList_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto aR
	}
	u = j
	v = f
	w = 48
	x = c
	goto a
aL:
	cf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto aM
	}
	u = 0
	v = e
	w = 45
	x = c
	goto a
Y:
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		goto Z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Z:
	if X == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	if bm == 0 {
		G = bk
		aO = bl
		aP = bn
		H = bo
		aQ = bp
		I = bq
		goto k
	}
	Y = bk
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = bq
	goto M
s:
	c7 = 0
	s = a7
	h = c7
	i = c7
t:
	if at != 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = m.G14
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fA != fB {
		goto aT
	}
	if c8 <= s {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fC+s<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if c9 < 1073741824 {
		db = c9
		ba = a8
		goto aa
	}
	bb = a8
ab:
	d = bb
	au = s + 1
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = m.G13
	if dl == fG {
		goto aV
	}
	fH = m.G14
	if dl != fH {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 2 {
		T = dm
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		dp = dn
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = do + 1
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = fI
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dq <= 1073741823 {
		dw = av
		bf = bc
		dx = dq
		goto ad
	}
	U = av
	V = bc
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		p = U
		g = V
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz == 0 {
		dF = U
		dG = V
		dH = d
		goto af
	}
	p = U
	g = V
g:
	if i == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dJ
	if dJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	if dL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	fT = m.G5
	if g == fT {
		s = au
		h = g
		i = p
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == E {
		goto aY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		ax = g
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
	ax = g
ag:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto aZ
	}
	dV = ax
	dW = 0
a0:
	dX = dV
	dY = dW
a1:
	dZ = 0
	aD = dZ
	aE = dX
	aF = g
	aG = p
	aH = dZ
	aI = dY
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		aJ = aD
		aK = aE
		F = aF
		aL = aH
		aM = aI
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		aJ = aD
		aK = aE
		F = aF
		aL = aH
		aM = aI
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	aJ = aD
	aK = aE
	F = aF
	aL = aH
	aM = aI
w:
	if F == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bk = aJ
	bl = f
	bm = aK
	bn = 48
	aN = r
	bo = o
	bp = j
	bq = aL
	X = aM
	goto Y
ah:
	c6 = 0
	bk = c6
	bl = cZ
	bm = c0
	bn = c1
	aN = c2
	bo = c3
	bp = c4
	bq = c6
	X = c5
	goto Y
a3:
	fz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	if cY != 0 {
		a7 = -1
		o = as
		at = cY
		goto s
	}
	cZ = f
	c0 = 0
	c1 = cQ
	c2 = r
	c3 = as
	c4 = j
	c5 = cR
	goto ah
ai:
	cX = 0
	cZ = cS
	c0 = cX
	c1 = cT
	c2 = cU
	c3 = cX
	c4 = cV
	c5 = cW
	goto ah
aN:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ch + 1
a4:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[75])))
	ci = m.Env.PyObject_HasAttrWithError(m, C, fh)
	a = m.M
	if ci == -1 {
		cj = 0
		cS = e
		cT = 45
		cU = C
		cV = cj
		cW = cj
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	if ci == 0 {
		f = e
		goto e
	}
	fi = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[75])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cn == 0 {
		goto a5
	}
	fk = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, a5, cm)
	a = m.M
	n = fk
a6:
	co = 46
	if n != 0 {
		goto a7
	}
	u = 0
	v = e
	w = co
	x = c
	goto a
a5:
	fl = m.Env.PyObject_GetAttr(m, a5, cm)
	a = m.M
	n = fl
	goto a6
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cp + 1
a8:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	ap = m.Env.PyObject_VectorcallMethod(m, fn, b+112, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto y
	}
	a6 = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		ct = a6
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs
a9:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if ap == 0 {
		u = 0
		v = e
		w = co
		x = c
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		f = ap
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		f = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = ap
	goto e
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fx = m.G14
	if cM == fx {
		goto ba
	}
	fy = m.G13
	if cM != fy {
		goto bb
	}
ba:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		a7 = cN
		o = j
		at = cN
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cO + 1
	cP = 0
	a7 = cP
	o = j
	at = cP
	goto s
q:
	ar = 47
	cJ = m.G1
	Fn6861(m, cJ+35342, ar, cJ+2570)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if cK <= 1073741823 {
		goto bc
	}
	u = ao
	v = f
	w = ar
	x = c
	goto a
W:
	fq = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cB = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cB != 0 {
		z = cB
		goto aO
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		S = cC
		goto q
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	S = cE
	goto q
bc:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		u = ao
		v = f
		w = ar
		x = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = ao
	v = f
	w = ar
	x = c
	goto a
bb:
	cQ = 48
	cR = 0
	as = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if as != 0 {
		goto a3
	}
	cS = f
	cT = cQ
	cU = r
	cV = j
	cW = cR
	goto ai
z:
	if i == 0 {
		aJ = az
		aK = aA
		F = h
		aL = aB
		aM = aC
		goto w
	}
	aD = az
	aE = aA
	aF = h
	aG = i
	aH = aB
	aI = aC
	goto a2
h:
	d7 = 0
	az = d7
	aA = d
	aB = ay
	aC = d7
	goto z
A:
	d6 = 0
	az = bi
	aA = d6
	aB = bj
	aC = d6
	goto z
ak:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto al
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	d3 = 0
	fZ = Fn6975(m)
	a = m.M
	if fZ != 0 {
		bi = A
		bj = d3
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	d4 = m.G1
	if A != 0 {
		goto bd
	}
	d5 = 27538
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	f0 = m.G9
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, d4+52812, b+32)
	a = m.M
	bi = A
	bj = d3
	goto A
bf:
	dV = 0
	dW = t
	goto a0
f:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	if i == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	af = j
	ag = f
	aU = c
	ah = r
	goto F
aS:
	dc = m.T0[at].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if dc != 0 {
		d = dc
		au = s
		goto aU
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto f
	}
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn6887(m, dd, fE)
	a = m.M
	if fF != 0 {
		goto bg
	}
	de = 0
	bi = de
	bj = de
	goto A
aa:
	*(*int32)(unsafe.Add(a, uint32(ba))) = db + 1
	bb = ba
	goto ab
aT:
	if c8 <= s {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o+16+s<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		bb = a9
		goto ab
	}
	db = da
	ba = a9
	goto aa
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
af:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	p = dF
	g = dG
	goto g
aW:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bh
	}
	ay = 0
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dx + 1
	U = dw
	V = bf
	goto ae
bi:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
bj:
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= dv {
		U = aw
		V = be
		goto ae
	}
	dw = aw
	bf = be
	dx = dv
	goto ad
ac:
	if T < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fJ = m.G1
	fK = m.G9
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+124482, b)
	a = m.M
	ay = 0
	goto h
aV:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dr == 2 {
		goto bi
	}
	T = dr
	goto ac
bk:
	bd = 0
	if T < bd {
		ay = bd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	ds = m.G1
	if T != 0 {
		goto bl
	}
	dt = 27538
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds + dt
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ds+52812, b+16)
	a = m.M
	ay = bd
	goto h
bl:
	dt = 124857
	goto bm
bh:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fQ)+112))
	A = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		d0 = 0
		goto ak
	}
	W = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if W == 0 {
		d0 = 1
		goto ak
	}
	dC = 0
	fR = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fS = Fn6974(m, fR)
	a = m.M
	if !(dC <= fS) {
		az = A
		aA = dC
		aB = k
		aC = W
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		p = A
		g = W
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		p = A
		g = W
		goto g
	}
	dF = A
	dG = W
	dH = k
	goto af
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	dO = m.Env.PyObject_VectorcallMethod(m, fV, b+112, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	if dO != 0 {
		ax = dO
		goto ag
	}
	dR = 0
	dX = dR
	dY = dR
	goto a1
aZ:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dS + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	fW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(fW <= bh) {
		*(*int32)(unsafe.Add(a, uint32(r)+8)) = bh + 1
		fX = *(*int32)(unsafe.Add(a, uint32(r)+12))
		*(*int32)(unsafe.Add(a, uint32(fX+bh<<2))) = t
		s = au
		h = g
		i = p
		goto t
	}
	fY = m.Env.PyList_Append(m, r, t)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if fY == 0 {
		s = au
		h = g
		i = p
		goto t
	}
	goto bf
bd:
	d5 = 124857
	goto be
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, dZ, b, d0, a4, a5, bB, a6, d1, d2, y, az, d3, d4, d5, aA int32
	var bC, j, Z, c, aB, d6, d7, d8, bD, bE, r, bF, a7, d9, ea, g int32
	var bG, bH, a8, eb, ec, ed, bI, bJ, a9, aC, ee, ba, l, bK, aa, i int32
	var aD, ef, aE, O, bb, P, s, eg, e, bL, bM, eh, ei, bN, bO, aF int32
	var bP, ej, bQ, bc, bR, bS, ab, ek, el, em, en, bd, bT, bU, bV, eo int32
	var ep, eq, ac, bW, be, bX, bf, bY, bZ, aG, h, b0, b1, bg, er, bh int32
	var Q, b2, b3, b4, b5, b6, es, b7, b8, et, eu, ev, ew, ex, z, A int32
	var b9, ca, f, cb, cc, cd, n, ce, cf, cg, ad, ey, bi, B, ez, ch int32
	var bj, ci, bk, cj, eA, C, D, E, ck, eB, bl, eC, ae, cl, cm, eD int32
	var eE, eF, cn, bm, t, eG, co, eH, cp, eI, eJ, k, cq, cr, cs, ct int32
	var cu, cv, cw, eK, eL, eM, eN, d, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, eO, eP, eQ, cK, eR, cL, cM, eS, eT, R, S int32
	var cN, cO, bn, bo, cP, cQ, u, aH, aI, F, cR, o, cS, cT, cU, cV int32
	var bp, cW, aJ, cX, eU, eV, cY, cZ, aK, aL, eW, eX, eY, eZ, c0, bq int32
	var c1, c2, br, c3, c4, c5, e0, aM, e1, G, H, I, c6, c7, e2, c8 int32
	var e3, bs, e4, af, c9, da, e5, e6, e7, db, p, e8, dc, e9, dd, fa int32
	var fb, q, de, df, v, fc, dg, fd, dh, fe, ff, bt, fg, fh, fi, fj int32
	var di, bu, w, dj, dk, dl, dm, dn, aN, do, fk, fl, dp, dq, dr, ds int32
	var ag, ah, ai, aj, ak, dt, T, U, V, W, X, Y, du, dv, al, am int32
	var an, ao, ap, dw, dx, aO, dy, dz, dA, dB, dC, dD, aP, dE, dF, bv int32
	var bw, dG, bx, aq, by, aQ, dH, dI, aR, dJ, dK, dL, dM, dN, fm, bz int32
	var aS, aT, aU, aV, aW, dO, ar, as, at, au, av, aw, aX, aY, aZ, a0 int32
	var a1, a2, dP, dQ, J, x, K, L, N, dR, dS, dT, dU, dV, dW, a3 int32
	var dX, dY, ax, ay int32
	var fn int64
	_, _, _, _, _ = d5, d8, en, eq, ev
	bA = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	d0 = m.G1
	fn = *(*int64)(unsafe.Add(a, uint32(d0)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fn
	if l3 == bA {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto b
	}
	if a4 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 73999
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 124857
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aB+124398, b+48)
	a = m.M
b:
	dw = m.G1
	Fn8298(m, dw+73973, 846, dw+2515)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 128
	return ax
f:
	if K == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if L == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	if N == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if a3 == 0 {
		ax = J
		ay = x
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dX {
		ax = J
		ay = x
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dY
	if dY != 0 {
		ax = J
		ay = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = J
	ay = x
	goto e
E:
	dP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dP {
		J = aX
		x = aY
		K = aZ
		L = a0
		N = a2
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ
	if dQ != 0 {
		J = aX
		x = aY
		K = aZ
		L = a0
		N = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	J = aX
	x = aY
	K = aZ
	L = a0
	N = a2
	goto f
g:
	if av == 0 {
		J = ar
		x = as
		K = at
		L = au
		N = aw
		goto f
	}
	aX = ar
	aY = as
	aZ = at
	a0 = au
	a1 = av
	a2 = aw
	goto E
F:
	if 1073741823 < bz {
		ar = aS
		as = b
		at = aT
		au = aU
		av = aV
		aw = aW
		goto g
	}
	dO = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		ar = aS
		as = b
		at = aT
		au = aU
		av = aV
		aw = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = aS
	as = b
	at = aT
	au = aU
	av = aV
	aw = aW
	goto g
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dH {
		goto m
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dI
	if dI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if aq == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	dN = m.G1
	Fn8298(m, dN+73973, dG, dN+2515)
	a = m.M
	if c != 0 {
		goto ar
	}
	ar = 0
	as = b
	at = bv
	au = bw
	av = bx
	aw = by
	goto g
H:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	bv = dz
	bw = dA
	dG = dB
	bx = dy
	aq = dC
	by = dD
	goto G
I:
	aO = 0
	dy = Z
	dz = aO
	dA = aO
	dB = dx
	dC = aO
	dD = aO
	goto H
as:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto at
	}
	dx = 858
	goto I
au:
	if y == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
q:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	c = m.Env.PyList_New(m, Z)
	a = m.M
	if c != 0 {
		goto as
	}
	dx = 857
	goto I
C:
	if l2 != 1 {
		goto aq
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	j = aA
	goto q
D:
	a6 = 0
	d1 = m.G1
	d2 = Fn8423(m, l3, l1+l2<<2, b+104, a6, b+100, l2, a4, d1+73999, a6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d2 < a6 {
		goto au
	}
	if l2 != 0 {
		j = y
		goto q
	}
	if y != 0 {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 73999
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 124857
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, az+124398, b+80)
	a = m.M
	goto b
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto D
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
ax:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	g = m.Env.PyObject_VectorcallMethod(m, ea, b+104, int32(-2147483647), a7)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if g == 0 {
		a8 = 0
		bv = a8
		bw = a8
		dG = 859
		bx = r
		aq = a7
		by = a8
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G14
	if eb != ec {
		goto K
	}
	ed = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if ed == 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI <= 1073741823 {
		goto ay
	}
	i = g
h:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	ef = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ef < 1 {
		G = aD
		H = aD
		I = aD
		goto az
	}
	aE = 0
	O = aE
	bb = aE
	P = aE
	s = aE
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = *(*int32)(unsafe.Add(a, uint32(eg+bb<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G13
	if bM == eh {
		goto aC
	}
	ei = m.G14
	if bM != ei {
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN != 2 {
		ab = bN
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bP {
		bQ = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bP + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = ej
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bc = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bf = aF
M:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = bf
r:
	if O == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == cd {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	cg = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bi = ey
aG:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto aH
	}
	ez = m.G5
	if B != ez {
		goto aI
	}
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if ch != 0 {
		bi = ch
		goto aG
	}
	bj = 0
	C = bj
	D = bj
	E = bj
aJ:
	ck = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[80])))
	bl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[81])))
	eC = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eB, bl, eC)
	a = m.M
	if ae == 0 {
		goto aK
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	t = ae
aM:
	eG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[82])))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cp == 0 {
		goto aN
	}
	eI = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, t, co)
	a = m.M
	k = eI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if k == 0 {
		aK = t
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == cs {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto P
	}
	eK = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, f)
	a = m.M
	d = eK
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto aP
	}
	aK = 0
u:
	Fn8254(m, aK)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	eW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8254(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	eX = m.G36
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn8452(m, ad, eY)
	a = m.M
	if eZ == aL {
		goto aQ
	}
	c0 = m.G1
	Fn8298(m, c0+73973, 861, c0+2515)
	a = m.M
	Fn8443(m, ad, b+124, b+116, b+120)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c1 {
		goto R
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2
	if c2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
S:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c5
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8254(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	Fn8444(m, ad, E, C, D)
	a = m.M
	aM = s
T:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg < e1 {
		O = f
		bb = cg
		P = n
		s = aM
		goto aA
	}
	G = f
	H = n
	I = aM
az:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	e2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e2 == 0 {
		goto aR
	}
	c8 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[80])))
	bs = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[83])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, bs, e4)
	a = m.M
	if af == 0 {
		goto aS
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		p = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c9 + 1
	p = af
V:
	e8 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[84])))
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if dd == 0 {
		goto aT
	}
	fa = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, p, dc)
	a = m.M
	q = fa
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		dt = p
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	v = m.Env.PyDict_Copy(m, r)
	a = m.M
	if v == 0 {
		goto Y
	}
	fc = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[85])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	if dh == 0 {
		goto aV
	}
	fe = m.G1
	ff = m.Env.Py_EnterRecursiveCall(m, fe+12755)
	a = m.M
	if ff != 0 {
		goto v
	}
	bt = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, q, dg, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bt == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	w = bt
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dn <= aN {
		goto ab
	}
	if aN <= dn>>1 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = do + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aN<<2))) = w
aZ:
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dp {
		goto ac
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dq
	if dq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr <= 1073741823 {
		goto a0
	}
	aX = c
	aY = b
	aZ = G
	a0 = H
	a1 = r
	a2 = I
	goto E
c:
	dy = r
	dz = al
	dA = am
	dB = an
	dC = ao
	dD = ap
	goto H
ad:
	al = G
	am = H
	an = 872
	ao = 0
	ap = I
	goto c
i:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		al = U
		am = V
		an = W
		ao = X
		ap = Y
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dv
	if dv != 0 {
		al = U
		am = V
		an = W
		ao = X
		ap = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	al = U
	am = V
	an = W
	ao = X
	ap = Y
	goto c
ae:
	if 1073741823 < ba {
		goto af
	}
	bK = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	if aa == 1073741823 {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		i = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = l
	goto h
K:
	a9 = m.Env.PySequence_List(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	if a9 != 0 {
		goto a1
	}
	aC = 0
	T = g
	U = aC
	V = aC
	W = 859
	X = aC
	Y = aC
	goto i
ay:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	ba = bJ
	l = g
	goto ae
a1:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = ee
	l = a9
	goto ae
W:
	T = dt
	U = G
	V = H
	W = 872
	X = 0
	Y = I
	goto i
Y:
	al = G
	am = H
	an = 872
	ao = 0
	ap = I
	goto c
d:
	T = i
	U = ag
	V = ah
	W = ai
	X = aj
	Y = ak
	goto i
aQ:
	Fn8444(m, ad, E, C, D)
	a = m.M
	ag = f
	ah = n
	ai = 861
	aj = 0
	ak = s
	goto d
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		f = Q
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		f = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = Q
	goto r
a:
	ag = O
	ah = P
	ai = z
	aj = A
	ak = s
	goto d
aD:
	aG = 859
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a3
	}
	z = aG
	A = 0
	goto a
a4:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW + 1
a5:
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		bf = ac
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
	bf = ac
	goto M
L:
	if ab < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ek = m.G1
	el = m.G9
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+124482, b)
	a = m.M
	z = 859
	A = 0
	goto a
aC:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bS == 2 {
		goto a4
	}
	ab = bS
	goto L
a6:
	bd = 0
	bT = 859
	if ab < bd {
		z = bT
		A = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	bU = m.G1
	if ab == 1 {
		goto a7
	}
	bV = 27538
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU + bV
	eo = m.G9
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, bU+52812, b+16)
	a = m.M
	z = bT
	A = bd
	goto a
a7:
	bV = 124857
	goto a8
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto ag
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(er)+112))
	Q = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q == bg {
		b3 = bg
		goto a9
	}
	b2 = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	if b2 != 0 {
		goto ba
	}
	b3 = 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto ah
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	b6 = 0
	es = Fn8433(m)
	a = m.M
	if es != 0 {
		z = aG
		A = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b7 = m.G1
	if Q != 0 {
		goto bb
	}
	b8 = 27538
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7 + b8
	et = m.G9
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, b7+52812, b+32)
	a = m.M
	z = aG
	A = b6
	goto a
ba:
	ew = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ex = Fn8437(m, ew, 2)
	a = m.M
	if 0 <= ex {
		goto a2
	}
	z = aG
	A = h
	goto a
bb:
	b8 = 124857
	goto bc
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ci + 1
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cj + 1
be:
	eA = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = eA
	E = bk
	goto aJ
aK:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto ai
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cm, eE)
	a = m.M
	if eF != 0 {
		goto bf
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	aK = cn
	goto u
ai:
	bm = Fn8301(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if bm != 0 {
		t = bm
		goto aM
	}
	aK = 0
	goto u
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aN:
	eJ = m.Env.PyObject_GetAttr(m, t, co)
	a = m.M
	k = eJ
	goto aO
P:
	if cu == 0 {
		goto bg
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if eL != 0 {
		eM = Fn8456(m, k, f)
		a = m.M
		d = eM
		goto Q
	}
bg:
	eN = Fn8457(m, k, f)
	a = m.M
	d = eN
	goto Q
aP:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	if s == cz {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	if E == cC {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto x
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cJ = 0
	eO = m.Env.PyObject_DelItem(m, j, f)
	a = m.M
	if !(cJ <= eO) {
		ag = f
		ah = n
		ai = 865
		aj = cJ
		ak = d
		goto d
	}
	eP = m.G5
	if n == eP {
		goto ak
	}
	eQ = m.G5
	if d != eQ {
		goto bh
	}
	cK = 0
	eR = m.Env.PyDict_SetItem(m, r, f, n)
	a = m.M
	cL = m.G5
	if cK <= eR {
		aM = cL
		goto T
	}
	ag = f
	ah = n
	ai = 868
	aj = cK
	ak = cL
	goto d
al:
	ag = f
	ah = n
	ai = 870
	aj = bp
	ak = d
	goto d
ak:
	aM = d
	goto T
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = m.G12
	if eS == eT {
		goto bj
	}
	u = 0
	aH = -2147483647
	aI = b + 108
	F = d
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	cR = 0
	o = Fn8283(m, F, aI, aH, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if u == cR {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto am
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if o == bp {
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= aJ {
		goto an
	}
	if aJ <= cW>>1 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cX + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eU+aJ<<2))) = o
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto ao
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	if cZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ak
bj:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cN + 1
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cO + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	bn = 2
	bo = b + 104
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		u = R
		aH = bn
		aI = bo
		F = S
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		u = R
		aH = bn
		aI = bo
		F = S
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = R
	aH = bn
	aI = bo
	F = S
	goto A
an:
	eV = m.Env.PyList_Append(m, c, o)
	a = m.M
	if eV == -1 {
		goto al
	}
	goto bl
aS:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bo
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, da, e6)
	a = m.M
	if e7 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	db = Fn8301(m, bs)
	a = m.M
	if db == 0 {
		goto ad
	}
	p = db
	goto V
aT:
	fb = m.Env.PyObject_GetAttr(m, p, dc)
	a = m.M
	q = fb
	goto aU
aV:
	bu = m.Env.PyObject_Call(m, q, dg, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bu == 0 {
		dt = v
		goto W
	}
	w = bu
	goto aX
v:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	T = v
	U = G
	V = H
	W = 872
	X = di
	Y = I
	goto i
aW:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg != 0 {
		goto v
	}
	fh = m.G1
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.Env.PyErr_SetString(m, fj, fh+51292)
	a = m.M
	goto v
ab:
	fl = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fl == -1 {
		goto Y
	}
	goto aZ
a0:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	bz = ds
	aS = c
	aT = G
	aU = H
	aV = r
	aW = I
	goto F
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = fm
	aS = 0
	aT = bv
	aU = bw
	aV = bx
	aW = by
	goto F
}
func Fn8523(m *base.Module) int32 {
	a := m.M
	var aV, b, X, c, A, aW, aX, aY, aZ, a0, a1, Y, Q, a2, a3, a4 int32
	var a5, a6, Z, B, a7, a8, a9, ba, bb, bc, aa, C, bd, be, bf, bg int32
	var bh, bi, ab, D, bj, bk, bl, bm, bn, bo, ac, E, bp, bq, br, bs int32
	var bt, bu, ad, F, bv, bw, bx, by, bz, bA, ae, G, bB, bC, bD, bE int32
	var bF, bG, af, i, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ag, H int32
	var bR, bS, bT, bU, bV, bW, ah, e, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, ai, I, b8, b9, ca, cb, cc, cd, aj, d, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ak, J, cr, cs, ct, cu int32
	var cv, cw, al, f, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, am int32
	var K, cI, cJ, cK, cL, cM, cN, an, v, cO, cP, cQ, cR, cS, cT, cU int32
	var ao, q, cV, cW, cX, cY, cZ, c0, c1, c2, ap, r, c3, c4, c5, c6 int32
	var c7, c8, c9, da, aq, k, db, dc, dd, de, df, dg, dh, di, dj, ar int32
	var l, dk, dl, dm, dn, do, dp, dq, dr, ds, as, n, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, at, s, dC, dD, dE, dF, dG, dH, dI, dJ, au int32
	var g, dK, dL, dM, dN, dO, av, aw, dP, dQ, dR, dS, ax, w, dT, dU int32
	var dV, dW, dX, dY, dZ, ay, t, d0, d1, d2, d3, d4, d5, d6, d7, az int32
	var o, d8, d9, ea, eb, ec, ed, ee, ef, eg, aA, L, eh, ei, ej, ek int32
	var el, em, aB, x, en, eo, ep, eq, er, es, et, aC, y, eu, ev, ew int32
	var ex, ey, ez, eA, aD, u, eB, eC, eD, eE, eF, eG, eH, eI, aE, R int32
	var eJ, eK, eL, eM, eN, aF, S, eO, eP, eQ, eR, eS, aG, T, eT, eU int32
	var eV, eW, eX, aH, N, eY, aI, eZ, e0, e1, e2, aJ, O, e3, e4, e5 int32
	var e6, e7, e8, aK, j, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, aL int32
	var P, fj, fk, fl, fm, fn, fo, aM, p, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, aN, z, fy, fz, fA, fB, fC, fD, fE, aO, h, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, aP, aQ, aR, V, aS, W, aT, aU int32
	var U int32
	aV = m.G0
	b = aV - 224
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		U = X
		goto b
	}
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	Y = Fn8546(m, b+172, b+176, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92]))) = Y
	if Y == 0 {
		goto a
	}
	Q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	Z = Fn8546(m, b+168, b+176, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	aa = Fn8546(m, b+164, b+176, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	ab = Fn8546(m, b+160, b+176, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))) = ab
	if ab == 0 {
		goto a
	}
	D = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	ac = Fn8546(m, b+156, b+176, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108]))) = ac
	if ac == 0 {
		goto a
	}
	E = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89])))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	ad = Fn8546(m, b+152, b+176, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112]))) = ad
	if ad == 0 {
		goto a
	}
	F = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	ae = Fn8546(m, b+148, b+176, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[114]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	af = Fn8546(m, b+144, b+176, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117]))) = af
	if af == 0 {
		goto a
	}
	i = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	ag = Fn8546(m, b+140, b+176, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127]))) = ag
	if ag == 0 {
		goto a
	}
	H = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	ah = Fn8546(m, b+136, b+176, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133]))) = ah
	if ah == 0 {
		goto a
	}
	e = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	ai = Fn8546(m, b+132, b+176, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = ai
	if ai == 0 {
		goto a
	}
	I = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[139])))
	aj = Fn8546(m, b+128, b+176, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140]))) = aj
	if aj == 0 {
		goto a
	}
	d = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	ak = Fn8546(m, b+124, b+176, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = ak
	if ak == 0 {
		goto a
	}
	J = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[139])))
	al = Fn8546(m, b+120, b+176, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	am = Fn8546(m, b+116, b+176, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))) = am
	if am == 0 {
		goto a
	}
	K = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139])))
	an = Fn8546(m, b+112, b+176, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152]))) = an
	if an == 0 {
		goto a
	}
	v = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	ao = Fn8546(m, b+108, b+176, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	ap = Fn8546(m, b+104, b+176, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	aq = Fn8546(m, b+100, b+176, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))) = aq
	if aq == 0 {
		goto a
	}
	k = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = de
	df = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	ar = Fn8546(m, b+96, b+176, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167]))) = ar
	if ar == 0 {
		goto a
	}
	l = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	as = Fn8546(m, b+92, b+176, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175]))) = as
	if as == 0 {
		goto a
	}
	n = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	at = Fn8546(m, b+88, b+176, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	au = Fn8546(m, b+84, b+176, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dO
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aw
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	ax = Fn8546(m, b+80, b+176, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	dY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	ay = Fn8546(m, b+76, b+176, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	az = Fn8546(m, b+72, b+176, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190]))) = az
	if az == 0 {
		goto a
	}
	o = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	aA = Fn8546(m, b+68, b+176, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193]))) = aA
	if aA == 0 {
		goto a
	}
	L = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195])))
	aB = Fn8546(m, b+64, b+176, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[196]))) = aB
	if aB == 0 {
		goto a
	}
	x = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	es = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	et = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	aC = Fn8546(m, b+60, b+176, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199]))) = aC
	if aC == 0 {
		goto a
	}
	y = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	eA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	aD = Fn8546(m, b+56, b+176, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202]))) = aD
	if aD == 0 {
		goto a
	}
	u = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	eH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	aE = Fn8546(m, b+52, b+176, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89])))
	eM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[208])))
	aF = Fn8546(m, b+48, b+176, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[209]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89])))
	eR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[207])))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[208])))
	aG = Fn8546(m, b+44, b+176, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[211]))) = aG
	if aG == 0 {
		goto a
	}
	T = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	eX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[208])))
	aH = Fn8546(m, b+40, b+176, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213]))) = aH
	if aH == 0 {
		goto a
	}
	N = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eY
	aI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	aJ = Fn8546(m, b+36, b+176, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216]))) = aJ
	if aJ == 0 {
		goto a
	}
	O = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[89])))
	e7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[219])))
	e8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[220])))
	aK = Fn8546(m, b+32, b+176, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[221]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	aL = Fn8546(m, b+28, b+176, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228]))) = aL
	if aL == 0 {
		goto a
	}
	P = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	fn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[219])))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[230])))
	aM = Fn8546(m, b+24, b+176, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[231]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	fx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	aN = Fn8546(m, b+20, b+176, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235]))) = aN
	if aN == 0 {
		goto a
	}
	z = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[239])))
	fE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[240])))
	aO = Fn8546(m, b+16, b+176, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[241]))) = aO
	if aO == 0 {
		goto a
	}
	h = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fP
	aP = Fn8546(m, b+12, b+176, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246]))) = aP
	if aP == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		U = 0
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	V = 0
	if aR == V {
		aU = V
		goto c
	}
	U = V
b:
	m.G0 = b + 224
	return U
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = aU
	goto b
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		U = X
		goto b
	}
	W = -1
	aT = aS + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		U = W
		goto b
	}
	aU = W
	goto c
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ei, b, bq, ej, ao, br, aM, bs, aN, bt, ek, el, aO, bu, aP, bv int32
	var ap, em, en, eo, ep, eq, bw, aQ, aR, bx, er, by, bz, aS, S, T int32
	var es, et, eu, ev, bA, aT, bB, c, bC, bD, ew, ex, bE, ey, ez, eA int32
	var i, aU, aV, bF, bG, eB, eC, bH, bI, bJ, aq, bK, eD, bL, eE, aW int32
	var ar, as, at, bM, au, ac, j, k, z, eF, eG, bN, eH, aX, bO, aY int32
	var bP, aZ, bQ, a0, bR, bS, eI, eJ, eK, bT, bU, bV, bW, e, bX, a1 int32
	var av, bY, eL, eM, A, bZ, b0, eN, eO, eP, b1, b2, b3, eQ, eR, eS int32
	var ad, d, b4, b5, o, a2, b6, b7, eT, eU, ae, b8, b9, ca, eV, eW int32
	var cb, cc, cd, ce, cf, cg, ch, a3, B, eX, eY, p, eZ, e0, e1, e2 int32
	var e3, a4, ci, cj, ck, cl, cm, cn, e4, e5, e6, a5, C, e7, e8, q int32
	var e9, fa, fb, fc, fd, a6, co, cp, cq, cr, cs, ct, fe, ff, fg, cu int32
	var D, fh, fi, cv, fj, cw, cx, cy, cz, fk, fl, fm, cA, E, fn, fo int32
	var cB, fp, cC, cD, cE, cF, fq, fr, fs, cG, F, ft, fu, cH, fv, cI int32
	var cJ, cK, cL, fw, fx, fy, cM, G, fz, fA, fB, cN, fC, cO, cP, cQ int32
	var cR, fD, fE, fF, cS, cT, cU, cV, cW, a7, a8, g, h, cX, f, cY int32
	var cZ, c0, c1, fG, a9, fH, af, c2, c3, fI, fJ, fK, c4, l, c5, fL int32
	var ba, fM, ag, c6, c7, fN, fO, fP, c8, H, c9, da, db, fQ, dc, fR int32
	var dd, de, df, dg, I, fS, fT, bb, bc, dh, di, dj, dk, U, ah, dl int32
	var dm, J, dn, do, dp, dq, dr, ds, dt, du, fU, bd, fV, be, dv, dw int32
	var aw, dx, dy, dz, dA, dB, dC, r, s, t, u, v, w, dD, bf, V int32
	var x, W, X, dE, dF, bg, bh, bi, bj, bk, bl, bm, bn, bo, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, dS, dT, K, ai, L, aj, N, aG, ak, O, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, bp, Y, Z, aa, ab, d3, d4, P, Q, R int32
	var d5, d6, d7, d8, n, y, aH, d9, ea, aI, eb, ec, al, aJ, fW, fX int32
	var fY, aK, ed, ee, aL, ef, eg, eh, am, an int32
	var fZ int64
	_, _ = eo, fY
	ei = m.G0
	b = ei - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bq = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	fZ = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fZ
	if l3 == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto f
	}
	if ao == 0 {
		goto H
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto I
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 81012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 27538
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ap+124398, b)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	eh = m.G1
	Fn8736(m, eh+80972, 907, eh+3760)
	a = m.M
	am = b
	an = 0
h:
	m.G0 = am + 80
	return an
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto g
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 81012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 27538
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aJ+124398, b+32)
	a = m.M
	goto f
aq:
	al = S + 2
	goto e
ar:
	al = S + 3
	goto e
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bB = 0
	c = m.Env.PyList_New(m, bB)
	a = m.M
	if c != 0 {
		goto as
	}
	bC = m.G1
	Fn8736(m, bC+80972, 916, bC+3760)
	a = m.M
	n = b
	y = bB
j:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aH == 0 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		goto o
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aI == 0 {
		am = n
		an = y
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eb {
		am = n
		an = y
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		am = n
		an = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	am = n
	an = y
	goto h
J:
	bw = (2 - l2) & 3
	if bw == 0 {
		aS = l2
		goto at
	}
	aQ = l2
	aR = b + 72 + l2<<2
	bx = bw
au:
	er = *(*int32)(unsafe.Add(a, uint32(aR)))
	if er == 0 {
		al = aQ
		goto e
	}
	by = aQ + 1
	bz = bx + -1
	if bz != 0 {
		aQ = by
		aR = aR + 4
		bx = bz
		goto au
	}
	aS = by
at:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = aS
	T = b + 72 + aS<<2
av:
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if es == 0 {
		al = S
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if et != 0 {
		goto aw
	}
	al = S + 1
	goto e
an:
	ep = m.G1
	eq = Fn8873(m, l3, br, b+56, b+72, l2, ao, ep+81012)
	a = m.M
	if eq < 0 {
		goto f
	}
	goto J
H:
	if l2 != 2 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	goto i
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	ek = m.G1
	el = Fn8873(m, l3, br, b+56, b+72, l2, ao, ek+81012)
	a = m.M
	if el < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto I
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if eu == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if ev == 0 {
		goto ar
	}
	bA = S + 4
	if bA != 2 {
		S = bA
		T = T + 16
		goto av
	}
	goto i
as:
	bD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ew = m.G16
	ex = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[249])))
	if bD == ew {
		goto aB
	}
	ey = m.G35
	if bD != ey {
		goto aC
	}
aB:
	ez = Fn8894(m, aT, bE)
	a = m.M
	i = ez
aD:
	aU = 916
	aV = 0
	if i != 0 {
		goto aE
	}
	bF = 0
	dy = bF
	dz = aV
	dA = aU
	dB = bF
	dC = c
aF:
	r = dy
	s = dz
	t = 0
	u = dA
	v = dB
	w = dC
b:
	dK = r
	dL = s
	dM = t
	dN = u
	dO = v
	dP = w
	dQ = 0
aG:
	dR = 0
	ax = dR
	ay = dK
	az = dR
	aA = dL
	aB = dM
	aC = dN
	aD = dO
	aE = dP
	aF = dQ
aH:
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		K = ax
		ai = ay
		L = az
		aj = aA
		N = aB
		aG = aC
		ak = aD
		O = aF
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		K = ax
		ai = ay
		L = az
		aj = aA
		N = aB
		aG = aC
		ak = aD
		O = aF
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	K = ax
	ai = ay
	L = az
	aj = aA
	N = aB
	aG = aC
	ak = aD
	O = aF
p:
	if N == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	d2 = m.G1
	Fn8736(m, d2+80972, aG, d2+3760)
	a = m.M
	bp = 0
	if aj == bp {
		P = ai
		Q = bp
		R = ak
		goto u
	}
	Y = ai
	Z = aj
	aa = bp
	ab = ak
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		P = Y
		Q = aa
		R = ab
		goto u
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		P = Y
		Q = aa
		R = ab
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	P = Y
	Q = aa
	R = ab
u:
	if R == 0 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto w
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if P == 0 {
		n = b
		y = Q
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d7 {
		n = b
		y = Q
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d8
	if d8 != 0 {
		n = b
		y = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = b
	y = Q
	goto j
aC:
	eA = m.Env.PyObject_GetItem(m, aT, bE)
	a = m.M
	i = eA
	goto aD
K:
	dJ = 0
	dK = dJ
	dL = dG
	dM = dH
	dN = aU
	dO = dJ
	dP = c
	dQ = dI
	goto aG
L:
	bo = 0
	if bm == bo {
		K = bg
		ai = bo
		L = bh
		aj = bi
		N = bj
		aG = bk
		ak = bl
		O = bn
		goto p
	}
	ax = bg
	ay = bo
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aE = bm
	aF = bn
	goto aH
d:
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	bg = V
	bh = W
	bi = 0
	bj = X
	bk = 916
	bl = 0
	bm = c
	bn = j
	goto L
N:
	bf = 0
	V = bf
	x = f
	W = bf
	X = bf
	goto d
k:
	dD = 0
	V = dD
	x = f
	W = l
	X = dD
	goto d
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eB = m.G14
	if bG == eB {
		goto aI
	}
	eC = m.G13
	if bG != eC {
		goto aJ
	}
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bH <= 1073741823 {
		goto aK
	}
	au = 0
	ac = 0
	j = i
x:
	k = 0
	z = au
aL:
	if ac != 0 {
		goto aM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G14
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eF != eG {
		goto aN
	}
	if bN <= z {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(eH+z<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bO < 1073741824 {
		aZ = aX
		bQ = bO
		goto O
	}
	a0 = aX
P:
	f = a0
	cY = z + 1
aO:
	if k == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	c1 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[250])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[251])))
	fH = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fG, a9, fH)
	a = m.M
	if af == 0 {
		goto aP
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c2 {
		l = af
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c2 + 1
	l = af
Q:
	c5 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[250])))
	ba = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[252])))
	fM = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fL, ba, fM)
	a = m.M
	if ag == 0 {
		goto aQ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		H = ag
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
	H = ag
R:
	c9 = m.Env.PyObject_IsInstance(m, f, H)
	a = m.M
	if c9 != -1 {
		goto aR
	}
	V = H
	x = f
	W = l
	X = 0
	goto d
S:
	if 1073741823 < aW {
		au = ar
		ac = as
		j = at
		goto x
	}
	bM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		au = ar
		ac = as
		j = at
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	au = ar
	ac = as
	j = at
	goto x
aJ:
	aq = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aq != 0 {
		goto aS
	}
	bK = 0
	r = bK
	s = aV
	t = i
	u = aU
	v = bK
	w = c
	goto b
aK:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	bJ = 0
	aW = bI
	ar = bJ
	as = bJ
	at = i
	goto S
aS:
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eD)+112))
	if bL == 0 {
		dG = aV
		dH = i
		dI = aq
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = eE
	ar = -1
	as = bL
	at = aq
	goto S
aT:
	bY = 0
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch eL + 1 {
	case 0:
		g = bY
		h = 919
		goto a
	default:
	case 2:
		goto aU
	}
	b3 = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[253])))
	eS = m.Env.PyDict_SetItem(m, e, eR, c)
	a = m.M
	if b3 <= eS {
		goto m
	}
	g = b3
	h = 922
a:
	cX = m.G1
	Fn8736(m, cX+80972, h, cX+3760)
	a = m.M
	Y = g
	Z = c
	aa = bY
	ab = e
	goto v
aV:
	av = 0
	if k != 0 {
		V = av
		x = k
		W = av
		X = av
		goto d
	}
	dG = 0
	dH = av
	dI = j
	goto K
l:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if k == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aT
	}
	bX = m.G1
	Fn8736(m, bX+80972, 918, bX+3760)
	a = m.M
	a1 = 0
	Y = a1
	Z = c
	aa = a1
	ab = a1
	goto v
aM:
	bR = m.T0[ac].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bR != 0 {
		f = bR
		cY = z
		goto aO
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto l
	}
	eI = m.G25
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = Fn8760(m, bS, eJ)
	a = m.M
	if eK == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
	a0 = aZ
	goto P
aN:
	if bN <= z {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+16+z<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		a0 = aY
		goto P
	}
	aZ = aY
	bQ = bP
	goto O
m:
	ad = 0
	d = m.Env.PySet_New(m, ad)
	a = m.M
	if d == ad {
		cb = ad
		cc = ad
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aX:
	b5 = 0
	o = b5
	a2 = b5
	b6 = -1
aY:
	b7 = b6 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eT <= b7 {
		goto aZ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(eU+a2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8 + 1
a0:
	if o == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eW = m.Env.PySet_Add(m, d, eV)
	a = m.M
	if eW == 0 {
		o = ae
		a2 = a2 + 4
		b6 = b7
		goto aY
	}
	cb = ae
	cc = c
aW:
	Fn8704(m, cb)
	a = m.M
	cd = 0
	bg = cd
	bh = ad
	bi = c
	bj = cd
	bk = 924
	bl = e
	bm = d
	bn = cc
	goto L
aU:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(eM)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ + 1
a1:
	b0 = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[254])))
	eP = m.Env.PyDict_SetItem(m, e, eO, A)
	a = m.M
	if !(b0 <= eP) {
		dy = b0
		dz = c
		dA = 920
		dB = e
		dC = A
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto m
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if o == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	a3 = 0
	B = m.Env.PySet_New(m, a3)
	a = m.M
	if B == 0 {
		g = d
		h = 925
		goto a
	}
	eX = m.G27
	eY = m.Env.PySet_Add(m, B, eX)
	a = m.M
	if eY < 0 {
		a8 = a3
		goto C
	}
	p = m.Env.PyObject_RichCompare(m, d, B, int32(2))
	a = m.M
	if p == 0 {
		a8 = a3
		goto C
	}
	eZ = m.G18
	if p == eZ {
		goto V
	}
	e0 = m.G17
	if p == e0 {
		goto V
	}
	e1 = m.G5
	if p != e1 {
		goto a2
	}
V:
	e2 = m.G18
	a4 = base.B2i32(p == e2)
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	ck = 0
	if a4 < ck {
		a8 = ck
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	if a4 == 0 {
		goto a4
	}
	cn = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[255])))
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[256])))
	e6 = m.Env.PyDict_SetItem(m, e, e4, e5)
	a = m.M
	if 0 <= e6 {
		goto c
	}
	g = d
	h = 926
	goto a
C:
	r = d
	s = c
	t = a8
	u = 925
	v = e
	w = B
	goto b
a2:
	e3 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a4 = e3
	goto a3
D:
	r = d
	s = c
	t = a7
	u = 927
	v = e
	w = C
	goto b
Y:
	r = d
	s = c
	t = cW
	u = 929
	v = e
	w = D
	goto b
Z:
	r = d
	s = c
	t = cV
	u = 931
	v = e
	w = E
	goto b
aa:
	r = d
	s = c
	t = cU
	u = 933
	v = e
	w = F
	goto b
ab:
	r = d
	s = c
	t = cT
	u = 935
	v = e
	w = G
	goto b
c:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
a5:
	Y = d
	Z = c
	aa = e
	ab = e
	goto v
a4:
	a5 = 0
	C = m.Env.PySet_New(m, a5)
	a = m.M
	if C == 0 {
		g = d
		h = 927
		goto a
	}
	e7 = m.G26
	e8 = m.Env.PySet_Add(m, C, e7)
	a = m.M
	if e8 < 0 {
		a7 = a5
		goto D
	}
	q = m.Env.PyObject_RichCompare(m, d, C, int32(2))
	a = m.M
	if q == 0 {
		a7 = a5
		goto D
	}
	e9 = m.G18
	if q == e9 {
		goto ac
	}
	fa = m.G17
	if q == fa {
		goto ac
	}
	fb = m.G5
	if q != fb {
		goto a6
	}
ac:
	fc = m.G18
	a6 = base.B2i32(q == fc)
a7:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cq = 0
	if a6 < cq {
		a7 = cq
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if a6 == 0 {
		goto a8
	}
	ct = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[255])))
	ff = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[257])))
	fg = m.Env.PyDict_SetItem(m, e, fe, ff)
	a = m.M
	if 0 <= fg {
		goto c
	}
	g = d
	h = 928
	goto a
a6:
	fd = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a6 = fd
	goto a7
a8:
	cu = 0
	D = m.Env.PySet_New(m, cu)
	a = m.M
	if D == 0 {
		g = d
		h = 929
		goto a
	}
	fh = m.G10
	fi = m.Env.PySet_Add(m, D, fh)
	a = m.M
	if fi < 0 {
		cW = cu
		goto Y
	}
	cv = 0
	fj = m.Env.PyObject_RichCompare(m, d, D, int32(2))
	a = m.M
	cw = Fn8889(m, fj)
	a = m.M
	if cw < cv {
		cW = cv
		goto Y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if cw == 0 {
		goto a9
	}
	cz = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[255])))
	fl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[258])))
	fm = m.Env.PyDict_SetItem(m, e, fk, fl)
	a = m.M
	if 0 <= fm {
		goto c
	}
	g = d
	h = 930
	goto a
a9:
	cA = 0
	E = m.Env.PySet_New(m, cA)
	a = m.M
	if E == 0 {
		g = d
		h = 931
		goto a
	}
	fn = m.G47
	fo = m.Env.PySet_Add(m, E, fn)
	a = m.M
	if fo < 0 {
		cV = cA
		goto Z
	}
	cB = 0
	fp = m.Env.PyObject_RichCompare(m, d, E, int32(2))
	a = m.M
	cC = Fn8889(m, fp)
	a = m.M
	if cC < cB {
		cV = cB
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	if cC == 0 {
		goto ba
	}
	cF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[255])))
	fr = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[259])))
	fs = m.Env.PyDict_SetItem(m, e, fq, fr)
	a = m.M
	if 0 <= fs {
		goto c
	}
	g = d
	h = 932
	goto a
ba:
	cG = 0
	F = m.Env.PySet_New(m, cG)
	a = m.M
	if F == 0 {
		g = d
		h = 933
		goto a
	}
	ft = m.G14
	fu = m.Env.PySet_Add(m, F, ft)
	a = m.M
	if fu < 0 {
		cU = cG
		goto aa
	}
	cH = 0
	fv = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	cI = Fn8889(m, fv)
	a = m.M
	if cI < cH {
		cU = cH
		goto aa
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	if cI == 0 {
		goto bb
	}
	cL = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[255])))
	fx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[260])))
	fy = m.Env.PyDict_SetItem(m, e, fw, fx)
	a = m.M
	if 0 <= fy {
		goto c
	}
	g = d
	h = 934
	goto a
bb:
	cM = 0
	G = m.Env.PySet_New(m, cM)
	a = m.M
	if G == 0 {
		g = d
		h = 935
		goto a
	}
	fz = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fB = m.Env.PySet_Add(m, G, fA)
	a = m.M
	if fB < 0 {
		cT = cM
		goto ab
	}
	cN = 0
	fC = m.Env.PyObject_RichCompare(m, d, G, int32(2))
	a = m.M
	cO = Fn8889(m, fC)
	a = m.M
	if cO < cN {
		cT = cN
		goto ab
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	if cO == 0 {
		goto c
	}
	cR = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[255])))
	fE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[261])))
	fF = m.Env.PyDict_SetItem(m, e, fD, fE)
	a = m.M
	if 0 <= fF {
		goto c
	}
	g = d
	h = 936
	goto a
aP:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bc
	}
	fI = m.G22
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, c3, fJ)
	a = m.M
	if fK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	c4 = Fn8739(m, a9)
	a = m.M
	if c4 == 0 {
		goto N
	}
	l = c4
	goto Q
aQ:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bd
	}
	fN = m.G22
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, c7, fO)
	a = m.M
	if fP == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	c8 = Fn8739(m, ba)
	a = m.M
	if c8 == 0 {
		goto k
	}
	H = c8
	goto R
aR:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if c9 == 0 {
		goto be
	}
	fQ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[262])))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dd == 0 {
		goto bf
	}
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, f, dc)
	a = m.M
	if de == 0 {
		goto k
	}
	I = de
E:
	fS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fT = m.G12
	if fS == fT {
		goto bg
	}
	U = 0
	ah = l
	dl = -2147483647
	dm = b + 60
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	J = Fn8729(m, ah, dm, dl)
	a = m.M
	if U == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	dt = 0
	if J != 0 {
		goto bi
	}
	du = 0
	V = dt
	x = f
	W = du
	X = du
	goto d
be:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		I = f
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
	I = f
	goto E
bf:
	df = m.Env.PyObject_GetAttr(m, f, dc)
	a = m.M
	if df == 0 {
		goto k
	}
	I = df
	goto E
bg:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bj:
	di = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < di {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = di + 1
bk:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	U = bc
	ah = bb
	dl = 2
	dm = b + 56
	goto bh
bi:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fU <= bd {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fV+bd<<2))) = J
	aw = 0
G:
	dx = 0
	if aw == dx {
		k = f
		z = cY
		goto aL
	}
	V = dt
	x = f
	W = dx
	X = J
	goto d
bl:
	be = m.Env.PyList_Append(m, c, J)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		aw = be
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		aw = be
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aw = be
	goto G
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dV, b, dW, aR, aS, by, aT, dX, dY, F, aC, dZ, d0, d1, aD int32
	var bz, n, d2, bA, d3, aU, d4, Y, bB, aE, d5, d6, d7, bC, bD, bE int32
	var d8, d9, ea, bF, eb, ec, bG, w, bH, o, bI, ed, ee, bJ, bK, aF int32
	var bL, bM, ef, bN, k, aV, bO, bP, i, eg, eh, bQ, S, ei, aW, bR int32
	var aX, bS, aY, bT, ej, aZ, a0, bU, bV, ek, el, em, bW, bX, bY, bZ int32
	var b0, d, b1, b2, b3, b4, en, eo, s, b5, b6, a1, ep, eq, er, es int32
	var b7, b8, b9, ca, et, eu, ev, cb, ew, ex, G, ey, cc, cd, H, I int32
	var a2, a3, ce, cf, c, cg, ez, a4, eA, Z, ch, ci, eB, eC, eD, cj int32
	var aG, ck, e, cl, l, cm, cn, co, aa, a5, cp, eE, aH, eF, eG, aI int32
	var cq, a6, eH, j, cr, a7, eI, eJ, eK, E, eL, eM, cs, ct, cu, eN int32
	var cv, a8, eO, eP, eQ, cw, cx, eR, eS, f, cy, cz, cA, T, U, V int32
	var W, a9, cB, cC, ab, cD, cE, cF, cG, cH, cI, cJ, eT, cK, eU, eV int32
	var eW, eX, cL, eY, eZ, cM, e0, cN, cO, cP, ba, J, cQ, e1, e2, bb int32
	var bc, cR, cS, e3, aJ, aK, aL, bd, be, e4, e5, e6, x, y, z, A int32
	var B, ac, ad, ae, af, ag, cT, cU, K, ah, ai, aj, cV, cW, X, g int32
	var cX, cY, cZ, p, q, e7, e8, bf, c0, e9, bg, bh, c1, fa, c2, fb int32
	var bi, fc, bj, c3, fd, bk, fe, ff, bl, c4, c5, bm, c6, bn, c7, c8 int32
	var fg, fh, fi, aM, c9, da, db, dc, dd, de, fj, fk, fl, h, fm, fn int32
	var ak, al, df, am, dg, dh, di, aN, fo, fp, fq, fr, fs, dj, dk, dl int32
	var ft, fu, fv, C, dm, dn, do, fw, bo, L, an, dp, fx, dq, dr, fy int32
	var fz, fA, aO, ds, dt, fB, fC, fD, fE, bp, du, dv, fF, fG, fH, aP int32
	var dw, dx, dy, dz, dA, t, u, dB, dC, dD, dE, fI, bq, br, bs, N int32
	var O, D, P, Q, R, dF, dG, bt, bu, bv, dH, dI, bw, ao, ap, aq int32
	var ar, as, at, dJ, au, av, aw, ax, ay, az, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, r, v, aQ, dT, dU, aA, aB int32
	var fJ int64
	_, _, _, _, _, _, _ = d1, d7, eW, ft, fv, fA, fE
	bx = 0
	dV = m.G0
	b = dV - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	dW = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	if l3 == bx {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto f
	}
	if aR == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 55957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 124857
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aE+124398, b+80)
	a = m.M
f:
	dS = m.G1
	Fn10467(m, dS+55938, 150, dS+3285)
	a = m.M
	aA = b
	aB = 0
i:
	m.G0 = aA + 176
	return aB
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aQ == 0 {
		aA = r
		aB = v
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		aA = r
		aB = v
		goto i
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		aA = r
		aB = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aA = r
	aB = v
	goto i
F:
	if ay == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto n
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	if av == 0 {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	if aw == 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto p
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if au == 0 {
		r = ax
		v = az
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dQ {
		r = ax
		v = az
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dR
	if dR != 0 {
		r = ax
		v = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	r = ax
	v = az
	goto b
g:
	dJ = m.G1
	Fn10467(m, dJ+55938, at, dJ+3285)
	a = m.M
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = 0
	goto F
G:
	bw = 0
	ao = dH
	ap = bw
	aq = bw
	ar = b
	as = bw
	at = dI
	goto g
H:
	dH = 0
	dI = 152
	goto G
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		goto ap
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bG + 1
	c = n
I:
	cg = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[264])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[265])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if Z == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		aG = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ch + 1
	aG = Z
J:
	ck = 0
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto ar
	}
	cy = aG
	cz = ck
	cA = 0
as:
	T = cy
	U = cz
	V = cA
	W = 0
q:
	a9 = 161
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		x = U
		y = V
		z = c
		A = W
		B = a9
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = U
	y = V
	z = c
	A = W
	B = a9
c:
	if A == 0 {
		K = x
		ah = y
		ai = z
		aj = B
		goto r
	}
	ac = x
	ad = y
	ae = z
	af = A
	ag = B
K:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		K = ac
		ah = ad
		ai = ae
		aj = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = ac
	ah = ad
	ai = ae
	aj = ag
r:
	if K == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto s
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	X = 0
	if ah != 0 {
		N = X
		O = X
		D = ah
		P = ai
		Q = X
		R = aj
		goto d
	}
	ao = X
	ap = X
	aq = X
	ar = b
	as = ai
	at = aj
	goto g
at:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto au
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bE, d9)
	a = m.M
	if ea == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bF = Fn10469(m, aU)
	a = m.M
	if bF != 0 {
		r = b
		v = bF
		goto b
	}
	goto H
av:
	if F == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
t:
	d2 = m.G5
	if n != d2 {
		goto ao
	}
	bA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[264])))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[265])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aU, d4)
	a = m.M
	if Y == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		r = b
		v = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	r = b
	v = Y
	goto b
D:
	if l2 != 1 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	n = aD
	goto t
E:
	aT = 0
	dX = m.G1
	dY = Fn10509(m, l3, l1+l2<<2, b+144, aT, b+136, l2, aR, dX+55957, aT)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dY < aT {
		goto av
	}
	if l2 != 0 {
		n = F
		goto t
	}
	if F != 0 {
		n = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC + 55957
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC + 124857
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aC+124398, b+112)
	a = m.M
	goto f
am:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto E
L:
	bv = 0
	ao = bv
	ap = bv
	aq = bv
	ar = b
	as = c
	at = 161
	goto g
u:
	ao = bt
	ap = f
	aq = 0
	ar = b
	as = bu
	at = 164
	goto g
d:
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	ao = N
	ap = Q
	aq = O
	ar = b
	as = P
	at = R
	goto g
N:
	cZ = 0
	p = cZ
	q = cZ
ay:
	if cY == 0 {
		goto az
	}
	e7 = m.Env.PyDict_Size(m, g)
	a = m.M
	if cX != e7 {
		goto aA
	}
	e8 = m.Env.PyDict_Next(m, g, b+140, b+144, b+172)
	a = m.M
	if e8 == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c0 {
		bg = bf
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bg = e9
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		t = bg
		u = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t = bg
	u = fa
e:
	if p == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	fI = m.Env.PyObject_SetAttr(m, f, t, u)
	a = m.M
	if fI != -1 {
		p = t
		q = u
		goto ay
	}
	N = u
	O = t
	D = g
	P = c
	Q = f
	R = 165
	goto d
O:
	g = J
	cX = 0
	cY = 0
	goto N
ap:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		dH = 0
		dI = 158
		goto G
	}
	bH = 158
	o = m.Env.PyObject_Dir(m, n)
	a = m.M
	if o != 0 {
		goto aC
	}
	bL = 0
aD:
	bM = 0
	ac = bL
	ad = bM
	ae = bM
	af = w
	ag = bH
	goto K
P:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	i = 0
j:
	if aV != 0 {
		goto aE
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G14
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != eh {
		goto aF
	}
	if bQ <= S {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ei+S<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bR < 1073741824 {
		aY = aW
		bT = bR
		goto R
	}
	aZ = S
	a0 = aW
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ + 1
	d = a0
aG:
	if i == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
aH:
	b4 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	s = m.Env.PyObject_VectorcallMethod(m, eo, b+144, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	a1 = 0
	if s == a1 {
		H = d
		I = a1
		goto l
	}
	ep = m.G18
	if s == ep {
		goto U
	}
	eq = m.G17
	if s == eq {
		goto U
	}
	er = m.G5
	if s != er {
		goto aI
	}
U:
	es = m.G18
	b8 = base.B2i32(s == es)
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if b8 != 0 {
		i = d
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+87)))
	if eu&16 == 0 {
		goto W
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto W
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, n, d)
	a = m.M
	G = ew
aK:
	if G == 0 {
		H = d
		I = a1
		goto l
	}
	ey = m.Env.PyDict_SetItem(m, w, d, G)
	a = m.M
	if ey == 0 {
		goto aL
	}
	H = d
	I = G
l:
	a2 = 158
	a3 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		x = I
		y = k
		z = a3
		A = w
		B = a2
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = I
	y = k
	z = a3
	A = w
	B = a2
	goto c
aM:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if bN != 0 {
		k = aF
		aV = bN
		goto P
	}
	ac = o
	ad = aF
	ae = 0
	af = w
	ag = bH
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = m.G14
	if bI == ed {
		goto aN
	}
	ee = m.G13
	if bI != ee {
		goto aO
	}
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ + 1
aP:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	k = o
	aV = bK
	goto P
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aF != 0 {
		goto aM
	}
	bL = o
	goto aD
aQ:
	b0 = 0
	if i == b0 {
		goto aR
	}
	H = i
	I = 0
	goto l
k:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if i == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	c = w
	goto I
aE:
	bU = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bU != 0 {
		d = bU
		goto aG
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto k
	}
	ek = m.G25
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn10524(m, bV, el)
	a = m.M
	if em == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = ej
	a0 = aY
	goto S
aF:
	if bQ <= S {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+16+S<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bS {
		aZ = S
		a0 = aX
		goto S
	}
	aY = aX
	bT = bS
	goto R
aR:
	x = 0
	y = k
	z = b0
	A = w
	B = 158
	goto c
aI:
	b7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aJ
	}
	H = d
	I = s
	goto l
W:
	ex = m.Env.PyObject_GetAttr(m, n, d)
	a = m.M
	G = ex
	goto aK
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		i = d
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		i = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	goto j
aq:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aS
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, ci, eC)
	a = m.M
	if eD == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cj = Fn10469(m, a4)
	a = m.M
	if cj == 0 {
		goto L
	}
	aG = cj
	goto J
aT:
	e4 = m.G1
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+24402)
	a = m.M
	x = 0
	y = l
	z = c
	A = e
	B = 161
	goto c
aU:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
	if ab == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	eT = m.G5
	if c != eT {
		goto aV
	}
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cK + 20011
	eU = m.G4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cK+124562, b)
	a = m.M
	eX = m.G5
	bt = cJ
	bu = eX
	goto u
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aG
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aW:
	l = Fn10458(m, e)
	a = m.M
	if l == 0 {
		T = e
		U = ck
		V = 0
		W = e
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= co {
		goto aX
	}
	a6 = 0
aY:
	eH = m.G8
	if a6 != 0 {
		goto aZ
	}
	j = eH
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr + 1
a1:
	a7 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[268])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[269])))
	eK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[270])))
	E = Fn10460(m, j, l, eI, eJ, 0, eK)
	a = m.M
	if E != 0 {
		goto a2
	}
	T = j
	U = 0
	V = l
	W = e
	goto q
aX:
	aa = 0
	a5 = l + 16
	cp = co
a3:
	eE = *(*int32)(unsafe.Add(a, uint32(a5)))
	aH = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if aa != 0 {
		goto a4
	}
	aI = aH
ac:
	cq = cp + -1
	if cq != 0 {
		aa = aI
		a5 = a5 + 4
		cp = cq
		goto a3
	}
	a6 = aI
	goto aY
a4:
	eF = m.Env.PyType_IsSubtype(m, aa, aH)
	a = m.M
	if eF != 0 {
		aI = aa
		goto ac
	}
	eG = m.Env.PyType_IsSubtype(m, aH, aa)
	a = m.M
	if eG == 0 {
		goto aT
	}
	aI = aH
	goto ac
aZ:
	j = a6
	goto a0
a2:
	if l == e {
		goto a5
	}
	eL = m.G1
	eM = m.Env.PyDict_SetItemString(m, E, eL+96495, e)
	a = m.M
	if eM < 0 {
		T = j
		U = E
		V = l
		W = e
		goto q
	}
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	cu = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cv = b + 144 | 4
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[271])))
	if a8 != eO {
		goto a6
	}
	cw = 24
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(j+cw)))
	if cx == 0 {
		goto ae
	}
	eR = m.T0[cx].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, cv, -2147483645, 0)
	a = m.M
	f = eR
a8:
	if f != 0 {
		goto aU
	}
	cy = j
	cz = E
	cA = l
	goto as
ae:
	eS = m.Env.PyObject_VectorcallDict(m, j, cv, int32(-2147483645), int32(0))
	a = m.M
	f = eS
	goto a8
a6:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+85)))
	if eP&8 == 0 {
		goto ae
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	cw = eQ
	goto a7
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = m.G16
	eZ = m.G1
	if cL == eY {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[272])))
	e0 = m.G35
	if cL != e0 {
		goto ba
	}
a9:
	cN = m.Env.PyDict_Size(m, c)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto bb
	}
	aL = c
	bd = cN
	be = 1
af:
	if aL != 0 {
		g = aL
		cX = bd
		cY = be
		goto N
	}
	bt = 0
	bu = c
	goto u
ba:
	if cM == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ba = 0
	J = m.Env.PyObject_VectorcallMethod(m, cM, b+144, int32(-2147483647), ba)
	a = m.M
	if J == ba {
		bt = ba
		bu = c
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e1 = m.G13
	if cQ == e1 {
		goto O
	}
	e2 = m.G14
	if cQ == e2 {
		goto O
	}
	bb = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bc = 0
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		aJ = bb
		aK = bc
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	if cS != 0 {
		aJ = bb
		aK = bc
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bb
	aK = bc
A:
	aL = aJ
	bd = aK
	be = 0
	goto af
bb:
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + cP
	aL = c
	bd = cN
	be = cP
	goto af
bc:
	e3 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aJ = e3
	aK = 0
	goto A
B:
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = 164
	goto d
C:
	Fn10448(m, C)
	a = m.M
	Fn10448(m, bq)
	a = m.M
	Fn10448(m, br)
	a = m.M
	Fn10448(m, bs)
	a = m.M
	goto B
ag:
	bq = L
	br = an
	bs = 0
	goto C
m:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+87)))
	if fn&4 == 0 {
		goto bd
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak != 2 {
		goto be
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		t = al
		u = am
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		t = al
		u = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = am
	goto e
ah:
	au = q
	av = f
	aw = p
	ax = b
	ay = c
	az = f
	goto F
aA:
	fj = m.G1
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	m.Env.PyErr_SetString(m, fl, fj+48484)
	a = m.M
	goto B
a:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = de + 1
	goto ah
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G13
	if c2 != fb {
		goto bh
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fc <= bi {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g+16+bi<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c3 < 1073741824 {
		c5 = c3
		bm = bj
		goto aj
	}
	h = bj
	goto m
bi:
	c6 = m.Env.PyIter_Next(m, g)
	a = m.M
	if c6 != 0 {
		h = c6
		goto m
	}
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	if c7 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto a
	}
	fg = m.G25
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = Fn10524(m, c8, fh)
	a = m.M
	if fi == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+88)) = c9
	if aM == c9 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = db
	if db != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(bm))) = c5 + 1
	h = bm
	goto m
bh:
	fd = m.G14
	if c2 != fd {
		goto bi
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe <= bk {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk + 1
	ff = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ff+bk<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= c4 {
		h = bl
		goto m
	}
	c5 = c4
	bm = bl
	goto aj
bd:
	C = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if C != 0 {
		goto bj
	}
	dm = 0
	bq = dm
	br = dm
	bs = h
	goto C
be:
	aN = 164
	if ak < 0 {
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fo = m.G5
	if h == fo {
		fp = m.G1
		fq = m.G15
		fr = *(*int32)(unsafe.Add(a, uint32(fq)))
		m.Env.PyErr_SetString(m, fr, fp+65530)
		a = m.M
		N = q
		O = p
		D = g
		P = c
		Q = f
		R = aN
		goto d
	}
	fs = m.G9
	dj = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1 < uint32(ak) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	dk = m.G1
	if ak == 1 {
		goto bl
	}
	dl = 27538
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk + dl
	ft = m.Env.PyErr_Format(m, dj, dk+52812, b+48)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fu = m.G1
	fv = m.Env.PyErr_Format(m, dj, fu+124482, b+64)
	a = m.M
	N = q
	O = p
	D = g
	P = c
	Q = f
	R = aN
	goto d
bl:
	dl = 124857
	goto bm
bj:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	fw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	L = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if L != 0 {
		goto bn
	}
	dp = 0
bo:
	fx = Fn10525(m)
	a = m.M
	if fx != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	if L != 0 {
		goto bq
	}
	dr = 27538
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq + dr
	fy = m.G9
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, dq+52812, b+16)
	a = m.M
bp:
	bq = L
	br = 0
	bs = 0
	goto C
bs:
	aO = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aO == 0 {
		goto bt
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fB = m.G1
	fC = m.G9
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+124482, b+32)
	a = m.M
	goto ag
bn:
	an = m.T0[bo].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if an != 0 {
		goto bs
	}
	dp = 1
	goto bo
bq:
	dr = 124857
	goto br
bt:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if du == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto h
	}
	fF = m.G25
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = Fn10524(m, dv, fG)
	a = m.M
	if fH == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = dw
	if aP == dw {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dx {
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dy
	if dy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
h:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		t = L
		u = an
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		t = L
		u = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = L
	u = an
	goto e
}
func Fn11169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dA, b, a6, aA, aB, a7, aC, dB, dC, a8, dD, a9, dE, ba, aD int32
	var bb, dF, bc, dG, bd, aE, dH, Y, dI, dJ, dK, Z, be, bf, aF, bg int32
	var dL, bh, dM, dN, dO, bi, dP, bj, dQ, h, x, dR, y, aa, dS, aG int32
	var z, dT, bk, aH, ab, dU, dV, dW, ac, bl, bm, ad, bn, bo, bp, bq int32
	var aI, br, dX, F, i, j, bs, dY, dZ, k, aJ, d0, d1, A, aK, d2 int32
	var bt, ae, aL, bu, c, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, d3 int32
	var d4, d5, d6, bF, bG, aM, bH, d7, af, B, n, d8, bI, d9, ea, eb int32
	var ec, ed, aN, bJ, bK, aO, ee, bL, aP, bM, ef, eg, aQ, bN, G, bO int32
	var bP, eh, ei, ej, ek, N, bQ, bR, bS, O, bT, l, ag, el, bU, bV int32
	var bW, aR, bX, P, bY, aS, bZ, b0, b1, Q, b2, R, b3, b4, b5, ah int32
	var b6, b7, b8, b9, ca, cb, H, ai, aj, em, en, ak, cc, cd, ce, cf int32
	var cg, ch, aT, S, ci, al, cj, ck, cl, cm, cn, co, cp, cq, cr, eo int32
	var aU, cs, ep, eq, o, er, es, I, J, ct, cu, aV, aW, cv, cw, p int32
	var C, am, an, et, q, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, d int32
	var eu, ev, ew, ex, cH, cI, aX, r, ey, cJ, ez, eA, eB, eC, cK, eD int32
	var eE, cL, eF, cM, cN, cO, cP, D, cQ, eG, eH, aY, aZ, cR, cS, eI int32
	var ao, ap, T, a0, a1, cT, K, cU, cV, a2, s, t, eJ, u, cW, cX int32
	var a3, cY, cZ, c0, c1, eK, eL, L, c2, c3, c4, eM, c5, c6, c7, c8 int32
	var c9, da, aq, ar, db, dc, E, dd, de, e, f, g, as, df, dg, at int32
	var dh, di, au, dj, dk, av, dl, dm, aw, dn, do, dp, a4, U, V, W int32
	var dq, dr, v, w, ds, dt, ax, du, dv, ay, dw, dx, az, dy, dz, X int32
	var eN, eO int64
	_, _, _, _ = dK, dW, en, eB
	a5 = 0
	dA = m.G0
	b = dA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	a6 = m.G1
	eN = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	if l3 == a5 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto k
	}
	if aA == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 65187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 124857
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, ab+124398, b+16)
	a = m.M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	bp = m.G1
	Fn11015(m, bp+65162, 326, bp+2158)
	a = m.M
	X = 0
d:
	m.G0 = b + 144
	return X
S:
	bs = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[276])))
	k = Fn11001(m, dZ, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	if k == 0 {
		goto e
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[275])))
	A = Fn11002(m, k, d1)
	a = m.M
	if A == aJ {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d2 != 0 {
		ae = aJ
		aL = aK
		goto T
	}
	if aK <= 1073741823 {
		goto ar
	}
	c = A
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto U
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	if i == bx {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	d3 = m.G18
	if h == d3 {
		goto V
	}
	d4 = m.G17
	if h == d4 {
		goto V
	}
	d5 = m.G5
	if h != d5 {
		goto at
	}
V:
	d6 = m.G18
	cq = base.B2i32(h == d6)
au:
	if cq == 0 {
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		o = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cr + 1
	o = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G12
	if er == es {
		goto aw
	}
	p = 0
	C = c
	am = b + 84
	an = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	et = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cx + 1
ay:
	cy = m.Env.PyObject_Vectorcall(m, C, am, an, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	if p == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto W
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if cy != 0 {
		goto az
	}
ax:
	e = 0
	f = c
	g = 334
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if as == 0 {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto u
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if at == 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto w
	}
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		goto w
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	dp = m.G1
	Fn11015(m, dp+65162, g, dp+2158)
	a = m.M
	a4 = 0
	if f == a4 {
		v = a4
		w = e
		goto f
	}
	U = a4
	V = e
	W = f
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		v = U
		w = V
		goto f
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		v = U
		w = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	v = U
	w = V
f:
	if w == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		X = v
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		X = v
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		X = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	X = v
	goto d
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bq + 1
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aC:
	dX = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	F = z
	i = aI
	j = dX
	goto S
C:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aG = dS
aD:
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	if z == 0 {
		goto aE
	}
	dT = m.G5
	if z != dT {
		goto aA
	}
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bk != 0 {
		aG = bk
		goto aD
	}
	aH = 0
	F = aH
	i = aH
	j = aH
	goto S
Q:
	if l2 != 1 {
		goto ap
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	dL = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto aG
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
aG:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	dO = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bi {
		goto aH
	}
	dP = m.G17
	*(*int32)(unsafe.Add(a, uint32(dP))) = bi + 1
aH:
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	dQ = m.G5
	h = dQ
	x = bj
	goto C
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Z == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
R:
	aC = 0
	dB = m.G1
	dC = Fn11120(m, l3, l1+l2<<2, b+80, aC, b+96, l2, aA, dB+65187, aC)
	a = m.M
	if dC < aC {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 != 0 {
		aD = a8
		goto aI
	}
	dD = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < a9 {
		goto aJ
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = a9 + 1
aJ:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	aD = ba
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb != 0 {
		aE = bb
		goto aK
	}
	dF = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bc {
		goto aL
	}
	dG = m.G17
	*(*int32)(unsafe.Add(a, uint32(dG))) = bc + 1
aL:
	bd = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	aE = bd
aK:
	if l2 != 0 {
		h = aD
		x = aE
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dH != 0 {
		h = aD
		x = aE
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 65187
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 124857
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Y+124398, b+48)
	a = m.M
	goto k
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto R
b:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	al = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = F
	if al == 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cn = 0
	if j == cn {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	e = 0
	f = cn
	g = S
	goto a
aa:
	Fn11137(m, O, b+136, b+112, b+108)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	if ah == 0 {
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if Q == 0 {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto ac
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if em == H {
		goto ac
	}
	en = m.Env.PyException_SetTraceback(m, aj, H)
	a = m.M
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = aj
	if ak == 0 {
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if H == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	S = 332
	goto b
g:
	b1 = 0
	Q = b1
	b2 = bU
	R = b1
	goto aa
at:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bZ <= b0 {
		cq = b0
		goto au
	}
	e = bZ
	f = c
	g = 334
	goto a
e:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	d7 = m.G3
	af = 330
	if bH == aM {
		S = af
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if B == n {
		goto M
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if bI&67108864 == 0 {
		goto aN
	}
	d9 = Fn11150(m, B, n)
	a = m.M
	aQ = d9
ad:
	if aQ == 0 {
		S = af
		goto b
	}
M:
	bN = m.G1
	Fn11015(m, bN+65162, 330, bN+2158)
	a = m.M
	Fn11137(m, aa, b+140, b+128, b+124)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bO + 1
aO:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	ej = m.G3
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = Fn11003(m, ek, b+84, -2147483647)
	a = m.M
	if N == bP {
		goto N
	}
	bQ = 0
	Fn11050(m, N, bQ, bQ, G)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(O)+92))
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	if l == ag {
		goto aP
	}
	el = m.G5
	if l != el {
		goto aQ
	}
aP:
	bU = 0
	if l == bU {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
T:
	if 1073741823 < aL {
		c = ae
		goto n
	}
	bu = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		c = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = ae
	goto n
ar:
	bt = aK + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	ae = A
	aL = bt
	goto T
aN:
	ea = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto h
	}
	if -1 < bI {
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ec&1073741824 == 0 {
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aN == 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if bJ < 1 {
		S = af
		goto b
	}
	bK = bJ
	aO = aN + 16
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ee == n {
		goto M
	}
	bL = bK + -1
	if bL == 0 {
		S = af
		goto b
	}
	bK = bL
	aO = aO + 4
	goto aS
h:
	eg = m.Env.PyErr_GivenExceptionMatches(m, B, n)
	a = m.M
	aQ = eg
	goto ad
aR:
	aP = B
aT:
	if aP == 0 {
		goto aU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if bM != n {
		aP = bM
		goto aT
	}
	goto M
aU:
	ef = m.G24
	aQ = base.B2i32(n == ef)
	goto ad
aQ:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
aV:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if P != 0 {
		goto aW
	}
	aS = 0
ae:
	Q = aS
	b2 = l
	R = aR
	goto aa
aW:
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		aS = P
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bY + 1
	aS = P
	goto ae
av:
	eo = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[279])))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cs {
		o = aU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs + 1
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[279])))
	o = eq
	goto r
aw:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ct + 1
aX:
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cu + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	aV = 2
	aW = b + 80
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		p = I
		C = J
		am = aW
		an = aV
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		p = I
		C = J
		am = aW
		an = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	C = J
	am = aW
	an = aV
	goto s
az:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eu = m.G18
	if x == eu {
		goto af
	}
	ev = m.G17
	if x == ev {
		goto af
	}
	ew = m.G5
	if x != ew {
		goto aZ
	}
af:
	ex = m.G18
	cI = base.B2i32(x == ex)
a0:
	if cI != 0 {
		goto a1
	}
	aX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	r = 336
	if aX == 0 {
		e = d
		f = c
		g = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ey = m.G5
	if d != ey {
		goto a2
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ + 20011
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, cJ+124562, b)
	a = m.M
	eC = m.G5
	e = eC
	f = c
	g = r
	goto a
aZ:
	cH = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= cH {
		cI = cH
		goto a0
	}
	e = d
	f = c
	g = 335
	goto a
ag:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	s = a2
	t = a2
a3:
	eJ = Fn11146(m, K, cU, b+132, b+116, b+120, cV)
	a = m.M
	switch eJ + 1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto O
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if s == 0 {
		goto P
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto P
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c0 + 1
a6:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	L = m.Env.PyObject_VectorcallMethod(m, eL, b+80, int32(-2147483647), c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	if L == c4 {
		goto ai
	}
	eM = m.Env.PyDict_SetItem(m, aX, L, a3)
	a = m.M
	if eM != 0 {
		goto ai
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	s = a3
	t = u
	goto a3
ak:
	K = D
	cU = cP
	cV = 0
	goto ag
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a7:
	U = d
	V = d
	W = c
	goto Z
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G16
	eE = m.G1
	if cK == eD {
		goto a8
	}
	cL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[281])))
	eF = m.G35
	if cK != eF {
		goto a9
	}
a8:
	cM = m.Env.PyDict_Size(m, d)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if cN <= 1073741823 {
		goto ba
	}
	T = d
	a0 = cM
	a1 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if T == 0 {
		e = d
		f = c
		g = r
		goto a
	}
	K = T
	cU = a0
	cV = a1
	goto ag
a9:
	if cL == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cP = 0
	D = m.Env.PyObject_VectorcallMethod(m, cL, b+80, int32(-2147483647), cP)
	a = m.M
	if D != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e = d
	f = c
	g = r
	goto a
ba:
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + cO
	T = d
	a0 = cM
	a1 = cO
	goto al
i:
	T = ao
	a0 = 0
	a1 = ap
	goto al
bb:
	eI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	ao = eI
	ap = 0
	goto i
bc:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = m.G13
	if cQ == eG {
		goto ak
	}
	eH = m.G14
	if cQ == eH {
		goto ak
	}
	aY = m.Env.PyObject_GetIter(m, D)
	a = m.M
	aZ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		ao = aY
		ap = aZ
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		ao = aY
		ap = aZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ao = aY
	ap = aZ
	goto i
j:
	if E == 0 {
		e = d
		f = c
		g = r
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		e = d
		f = c
		g = r
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		e = d
		f = c
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = d
	f = c
	g = r
	goto a
am:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		E = aq
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		E = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	E = aq
	goto j
ai:
	aq = a3
	ar = u
	goto am
a4:
	if t == 0 {
		E = s
		goto j
	}
	aq = s
	ar = t
	goto am
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	Fn10989(m, t)
	a = m.M
	Fn10989(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c9
	if c != 0 {
		U = da
		V = d
		W = c
		goto Z
	}
	v = da
	w = d
	goto f
}
