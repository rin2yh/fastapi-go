//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p87"
	"unsafe"
)

func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dF, c, dG, aF, aG, a5, dH, dI, J, aH, a6, aI, a7, K, dJ int32
	var a8, a9, dK, dL, dM, ba, bb, aJ, bc, aK, aq, U, f, bd, be, bf int32
	var dN, dO, dP, dQ, dR, bg, dS, aL, dT, V, bh, dU, bi, bj, dV, dW int32
	var dX, aM, dY, aN, W, bk, dZ, d0, bl, d1, aO, d2, X, bm, bn, d3 int32
	var d4, d5, bo, t, d6, d7, aP, aQ, bp, bq, br, bs, L, Y, bt, bu int32
	var bv, h, bw, bx, by, bz, bA, aR, d8, d9, ar, bB, bC, bD, bE, ea int32
	var bF, eb, as, ec, q, bG, bH, ed, ee, ef, eg, eh, bI, aS, ei, bJ int32
	var ej, bK, ek, bL, bM, el, em, en, bN, u, w, at, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, au, bX, bY, aT, aU, bZ, eo, aV, ep, Z, b0 int32
	var b1, eq, er, es, b2, b, d, av, et, eu, g, b3, ev, ew, b4, b5 int32
	var b6, aw, ex, b7, b8, aW, i, ax, e, r, ey, ez, b9, eA, aX, ca int32
	var aY, cb, aZ, cc, a0, cd, ce, eB, eC, eD, cf, cg, eE, ch, eF, ci int32
	var eG, eH, E, cj, ck, eI, eJ, eK, cl, cm, eL, cn, eM, co, eN, eO int32
	var F, cp, cq, eP, eQ, eR, cr, cs, eS, ct, eT, cu, eU, eV, G, cv int32
	var N, cw, cx, cy, eW, eX, eY, cz, cA, eZ, cB, e0, cC, e1, e2, H int32
	var cD, O, cE, cF, cG, cH, e3, e4, e5, cI, cJ, cK, e6, e7, e8, cL int32
	var cM, cN, o, aa, cO, cP, e9, cQ, fa, cR, fb, fc, p, a1, a2, cS int32
	var fd, fe, s, cT, a3, cU, cV, cW, ff, fg, fh, fi, cX, cY, cZ, c0 int32
	var c1, fj, fk, ay, c2, c3, c4, c5, j, k, l, n, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, dl, dm, az, aA, aB, aC, aD, dn, x int32
	var y, z, A, B, do, dp, dq, dr, ds, P, Q, R, S, an, T, dt int32
	var du, dv, dw, dx, dy, C, dz, D, v, I, dA, dB, aE, dC, dD, dE int32
	var ao, ap int32
	var fl int64
	_ = dM
	a4 = 0
	dF = m.G0
	c = dF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	dG = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fl
	if l3 == a4 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF <= -1 {
		goto e
	}
	if aF == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 10525
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	if -1 < l2 {
		goto ak
	}
	a8 = K + 7219
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	if -1 < l2 {
		goto am
	}
	a9 = K + 27635
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, K+124861, c)
	a = m.M
e:
	dE = m.G1
	Fn435(m, dE+10515, 413, dE+2336)
	a = m.M
	ao = 0
	ap = c
f:
	m.G0 = ap + 32
	return ao
v:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
ao:
	be = 0
	bf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	dP = m.G18
	dQ = m.Env.PyDict_SetItem(m, dN, dO, dP)
	a = m.M
	if be <= dQ {
		goto ap
	}
	C = 416
b:
	dz = m.G1
	Fn435(m, dz+10515, C, dz+2336)
	a = m.M
	D = be
	v = c
	I = f
g:
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aE == 0 {
		ao = D
		ap = v
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		ao = D
		ap = v
		goto f
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		ao = D
		ap = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ao = D
	ap = v
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	f = U
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
	U = aq
	goto h
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bc {
		U = aJ
		goto h
	}
	aK = bc
	aq = aJ
	goto n
ar:
	if J == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto as
	case 1:
		goto aq
	default:
		goto aj
	}
u:
	dH = m.G1
	dI = Fn540(m, l3, l1+l2<<2, c+24, c+20, l2, aF, dH+10525)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dI < 0 {
		goto ar
	}
	if J != 0 {
		f = J
		goto v
	}
	aH = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if a6 < 1073741824 {
		aK = a6
		aq = aH
		goto n
	}
	U = aH
	goto h
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	goto u
as:
	aI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if a7 < 1073741824 {
		aK = a7
		aq = aI
		goto n
	}
	U = aI
	goto h
ak:
	a8 = K + 6745
	goto al
am:
	a9 = K + 125320
	goto an
ap:
	dR = m.G5
	if f == dR {
		goto i
	}
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	aL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if V == 0 {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if bh < 1073741824 {
		goto av
	}
	dU = m.G5
	if V == dU {
		goto i
	}
x:
	bZ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	ep = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aV, ep)
	a = m.M
	if Z == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		b = Z
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	b = Z
	d = f
d:
	av = 0
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4])))
	g = Fn431(m, eu, av, av)
	a = m.M
	if g != 0 {
		goto ax
	}
	x = 0
	y = av
	z = 431
	A = b
	B = d
c:
	do = m.G1
	Fn435(m, do+10515, z, do+2336)
	a = m.M
	dp = x
	dq = y
	dr = A
	ds = B
ay:
	P = dp
	Q = dq
	R = 0
	S = c
	an = dr
	T = ds
y:
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if P == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		D = R
		v = S
		I = T
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		D = R
		v = S
		I = T
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		D = R
		v = S
		I = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = R
	v = S
	I = T
	goto g
j:
	dn = m.G1
	Fn435(m, dn+10515, aD, dn+2336)
	a = m.M
	dp = az
	dq = aA
	dr = aB
	ds = aC
	goto ay
p:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	az = ah
	aA = ai
	aB = aj
	aC = ak
	aD = am
	goto j
k:
	if af == 0 {
		az = ab
		aA = ac
		aB = ad
		aC = ae
		aD = ag
		goto j
	}
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	goto p
A:
	ab = di
	ac = df
	ad = dg
	ae = dh
	af = dj
	ag = dk
	goto k
B:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	df = c8
	dg = da
	dh = db
	di = dc
	dj = dd
	dk = de
	goto A
i:
	bl = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	aO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aO, d2)
	a = m.M
	if X == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		t = X
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
	t = X
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d7 = m.G12
	if d6 == d7 {
		goto aA
	}
	L = 0
	Y = t
	bt = c + 28
	bu = -2147483648
aB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	h = Fn445(m, Y, bt, bu)
	a = m.M
	if L == bv {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if h != 0 {
		goto aC
	}
	C = 419
	goto b
E:
	if 1073741823 < aN {
		goto F
	}
	bk = aN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	dZ = m.G5
	if W != dZ {
		goto x
	}
	goto i
au:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bj, dW)
	a = m.M
	if dX != 0 {
		goto aD
	}
	C = 418
	goto b
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bi
	aN = bi
	W = V
	goto E
G:
	aM = Fn452(m, aL)
	a = m.M
	if aM != 0 {
		goto aE
	}
	C = 418
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dY
	W = aM
	goto E
F:
	d0 = m.G5
	if W != d0 {
		goto x
	}
	goto i
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto H
	}
	d3 = m.G22
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bn, d4)
	a = m.M
	if d5 != 0 {
		goto aF
	}
	C = 419
	goto b
H:
	bo = Fn452(m, aO)
	a = m.M
	if bo != 0 {
		t = bo
		goto C
	}
	C = 419
	goto b
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aA:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	L = aQ
	Y = aP
	bt = c + 24
	bu = 1
	goto aB
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aI:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	ar = m.Env.PyObject_VectorcallMethod(m, d9, c+24, int32(-2147483647), aR)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if ar != 0 {
		goto aJ
	}
	aT = 421
	aU = f
K:
	x = aR
	y = 0
	z = aT
	A = h
	B = aU
	goto c
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	ea = m.G5
	bF = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, eb, as, ec)
	a = m.M
	if f != ea {
		goto aK
	}
	if q == 0 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		aS = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bG + 1
	aS = q
M:
	ei = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bJ {
		goto N
	}
	ej = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = bK
	if bK != 0 {
		goto N
	}
	ek = m.G5
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
N:
	b = h
	d = aS
	goto d
O:
	aT = 424
	aU = bY
	goto K
aK:
	if q == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		u = q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
	u = q
P:
	w = m.Env.PySequence_List(m, f)
	a = m.M
	if w == 0 {
		goto Q
	}
	at = m.Env.PyNumber_Add(m, u, w)
	a = m.M
	if at == 0 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aN
	}
	b = h
	d = at
	goto d
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	ed = m.G22
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.G5
	eg = m.Env.PyErr_GivenExceptionMatches(m, bH, ee)
	a = m.M
	if eg == 0 {
		bY = ef
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	eh = m.G5
	bI = Fn452(m, as)
	a = m.M
	if bI == 0 {
		bY = eh
		goto O
	}
	aS = bI
	goto M
T:
	aT = 426
	aU = f
	goto K
aM:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aP
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bM, em)
	a = m.M
	if en == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bN = Fn452(m, as)
	a = m.M
	if bN == 0 {
		goto T
	}
	u = bN
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if bU <= 1073741823 {
		goto aQ
	}
	bV = 0
	ab = bV
	ac = bV
	ad = h
	ae = f
	af = w
	ag = 426
	goto k
aN:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		b = h
		d = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = h
	d = at
	goto d
aQ:
	bW = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	au = 0
	bX = 426
	if bW != 0 {
		ab = au
		ac = au
		ad = h
		ae = f
		af = w
		ag = bX
		goto k
	}
	c8 = au
	c9 = u
	da = h
	db = f
	dc = au
	dd = w
	de = bX
	goto B
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto U
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, b1, er)
	a = m.M
	if es != 0 {
		goto aR
	}
	C = 428
	goto b
U:
	b2 = Fn452(m, aV)
	a = m.M
	if b2 != 0 {
		b = b2
		d = f
		goto d
	}
	C = 428
	goto b
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G14
	if b3 == ev {
		goto aS
	}
	ew = m.G13
	if b3 != ew {
		goto aT
	}
aS:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		aW = b4
		i = d
		ax = b4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	b6 = 0
	aW = b6
	i = d
	ax = b6
V:
	e = 0
	r = aW
l:
	if ax != 0 {
		goto aU
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G14
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ey != ez {
		goto aV
	}
	if b9 <= r {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(eA+r<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ca < 1073741824 {
		aZ = aX
		cc = ca
		goto W
	}
	a0 = aX
X:
	o = a0
	aa = r + 1
aW:
	if e == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	e9 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[8])))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cR == 0 {
		goto aX
	}
	fb = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, g, cQ)
	a = m.M
	p = fb
aY:
	a1 = 0
	a2 = 434
	if p != 0 {
		goto aZ
	}
	j = o
	k = i
	l = a1
	n = a2
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		df = j
		dg = b
		dh = d
		di = g
		dj = l
		dk = n
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		ab = g
		ac = j
		ad = b
		ae = d
		af = l
		ag = n
		goto k
	}
	c8 = j
	c9 = k
	da = b
	db = d
	dc = g
	dd = l
	de = n
	goto B
aT:
	aw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aw == 0 {
		x = g
		y = av
		z = 433
		A = b
		B = d
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if b7 != 0 {
		aW = -1
		i = aw
		ax = b7
		goto V
	}
	b8 = 0
	j = b8
	k = aw
	l = b8
	n = 433
	goto a
m:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto Y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	eE = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[9])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ci == 0 {
		goto a0
	}
	eG = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	E = eG
a1:
	if E != 0 {
		goto a2
	}
	x = g
	y = e
	z = 436
	A = b
	B = d
	goto c
aU:
	cd = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cd != 0 {
		o = cd
		aa = r
		goto aW
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto m
	}
	eB = m.G25
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = Fn473(m, ce, eC)
	a = m.M
	if eD != 0 {
		goto a3
	}
	j = e
	k = i
	l = 0
	n = 433
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cc + 1
	a0 = aZ
	goto X
aV:
	if b9 <= r {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+16+r<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cb {
		a0 = aY
		goto X
	}
	aZ = aY
	cc = cb
	goto W
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
a0:
	eH = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	E = eH
	goto a1
a2:
	cj = 0
	ck = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[9])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, E)
	a = m.M
	if !(cj <= eK) {
		j = e
		k = E
		l = cj
		n = 436
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[10])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto a4
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	F = eN
a5:
	if F != 0 {
		goto a6
	}
	x = g
	y = e
	z = 437
	A = b
	B = d
	goto c
a4:
	eO = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	F = eO
	goto a5
a6:
	cp = 0
	cq = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[10])))
	eR = m.Env.PyDict_SetItem(m, eP, eQ, F)
	a = m.M
	if !(cp <= eR) {
		j = e
		k = F
		l = cp
		n = 437
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	eS = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[11])))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cu == 0 {
		goto a7
	}
	eU = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, b, ct)
	a = m.M
	G = eU
a8:
	if G != 0 {
		goto a9
	}
	x = g
	y = e
	z = 438
	A = b
	B = d
	goto c
a7:
	eV = m.Env.PyObject_GetAttr(m, b, ct)
	a = m.M
	G = eV
	goto a8
a9:
	cv = 0
	N = Fn556(m, G, 1, cv)
	a = m.M
	if N == 0 {
		j = e
		k = G
		l = cv
		n = 438
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cy = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[11])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, N)
	a = m.M
	if !(0 <= eY) {
		ah = g
		ai = e
		aj = b
		ak = d
		al = N
		am = 438
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[11])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cC == 0 {
		goto ba
	}
	e1 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, b, cB)
	a = m.M
	H = e1
bb:
	if H != 0 {
		goto bc
	}
	x = g
	y = e
	z = 439
	A = b
	B = d
	goto c
ba:
	e2 = m.Env.PyObject_GetAttr(m, b, cB)
	a = m.M
	H = e2
	goto bb
bc:
	cD = 0
	O = Fn556(m, H, cD, cD)
	a = m.M
	if O == 0 {
		ah = g
		ai = e
		aj = b
		ak = d
		al = H
		am = 439
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	cG = 0
	cH = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[12])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, O)
	a = m.M
	if !(cG <= e5) {
		j = e
		k = O
		l = cG
		n = 439
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	cK = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[3])))
	e8 = m.Env.PyDict_SetItem(m, e6, e7, b)
	a = m.M
	if !(0 <= e8) {
		x = g
		y = e
		z = 441
		A = b
		B = d
		goto c
	}
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if !(cM <= 1073741823) {
		P = g
		Q = e
		R = cL
		S = c
		an = b
		T = d
		goto y
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	P = g
	Q = e
	R = cN
	S = c
	an = b
	T = d
	goto y
aX:
	fc = m.Env.PyObject_GetAttr(m, g, cQ)
	a = m.M
	p = fc
	goto aY
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cS + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	s = m.Env.PyObject_VectorcallMethod(m, fe, c+24, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto s
	}
	a3 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		cV = a3
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU
be:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if s == 0 {
		j = o
		k = i
		l = a1
		n = a2
		goto a
	}
	ff = m.G18
	if s == ff {
		goto af
	}
	fg = m.G17
	if s == fg {
		goto af
	}
	fh = m.G5
	if s != fh {
		goto bf
	}
af:
	fi = m.G18
	cY = base.B2i32(s == fi)
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if cY == 0 {
		e = o
		r = aa
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c1 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	ay = m.Env.PyObject_VectorcallMethod(m, fk, c+24, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	if ay != 0 {
		goto bi
	}
	j = o
	k = i
	l = a1
	n = 435
	goto a
bf:
	cX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cX {
		cY = cX
		goto bg
	}
	j = o
	k = i
	l = s
	n = a2
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		e = o
		r = aa
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		e = o
		r = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = o
	r = aa
	goto l
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, aF, dH, bd, aG, aH, be, aI, bf, aJ, bg, aK, bh, dI, dJ int32
	var bi, dK, bj, dL, bk, ag, bl, ah, bm, ai, dM, aL, dN, aM, aj, bn int32
	var bo, ak, bp, aN, aO, aP, bq, aQ, br, dO, bs, dP, bt, aR, al, bu int32
	var R, dQ, bv, bw, dR, dS, dT, f, S, bx, dU, e, dV, aS, dW, T int32
	var by, bz, dX, dY, dZ, bA, h, d0, d1, aT, aU, bB, bC, bD, bE, bF int32
	var y, p, bG, d2, q, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, d3, d4, d5, d6, bR, bS, bT, bU, bV, bW, bX, bY, bZ, d7, aV int32
	var d8, V, b0, b1, d9, ea, eb, b2, d, b3, ec, aW, ed, W, b4, b5 int32
	var ee, ef, eg, b6, i, eh, ei, aX, aY, b7, b8, b9, ca, X, cb, z int32
	var cc, j, cd, ce, cf, cg, ej, ch, ek, ci, el, em, k, aZ, a0, en int32
	var cj, eo, ck, ep, eq, n, cl, er, cm, es, cn, et, eu, r, ev, ew int32
	var a1, a2, co, cp, cq, cr, s, A, cs, ct, ex, t, cu, B, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, C, cJ, cK, cL int32
	var cM, cN, cO, a3, a4, a5, a6, a7, a8, a9, ba, D, E, F, G, H int32
	var I, J, K, cP, cQ, Y, Z, u, aa, ab, ac, ad, cR, cS, ey, ez int32
	var g, cT, cU, eA, eB, cV, eC, cW, eD, cX, eE, eF, L, eG, eH, am int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, an, ao, c7, c8, bb, ap, aq int32
	var ar, as, at, au, c9, da, av, ae, v, w, x, db, dc, dd, de, df int32
	var dg, dh, bc, N, O, di, o, l, P, dj, dk, dl, dm, Q, aw, dn int32
	var do, ax, dp, dq, ay, dr, ds, az, dt, du, dv, aA, eI, eJ, eK, aB int32
	var dw, dx, aC, dy, dz, aD, dA, dB, aE, dC, dD, dE, af int32
	var dF, eL, eM int64
	_, _, _ = dQ, dT, eK
	dG = m.G0
	b = dG - 112
	m.G0 = b
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	aF = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	eL = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto g
	}
	if aG == 0 {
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
		goto D
	case 4:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	dQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bv = R + 6745
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 2 {
		goto aj
	}
	bw = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, R+124861, b)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	dE = m.G1
	Fn996(m, dE+12600, 186, dE+4083)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 27635
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aA+124861, b+32)
	a = m.M
	goto g
c:
	bx = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	dW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aS, dW)
	a = m.M
	if T == 0 {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		h = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	h = T
F:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G12
	if d0 == d1 {
		goto am
	}
	bF = b + 84
	y = h
	p = 0
	bG = -2147483648
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d2 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[20])))
	if q == 0 {
		bP = y
		bQ = p
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ap:
	c = m.Env.PyObject_Vectorcall(m, y, bF, bG, q)
	a = m.M
	if p == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if c != 0 {
		goto aq
	}
	bO = 0
	bP = bO
	bQ = bO
ao:
	U = 0
	a3 = 197
	a4 = U
	a5 = bP
	a6 = U
	a7 = bQ
	a8 = U
	a9 = U
	ba = U
ar:
	if a7 == 0 {
		Y = a3
		Z = a4
		u = a5
		aa = a6
		ab = a8
		ac = a9
		ad = ba
		goto l
	}
	D = a3
	E = a4
	F = a5
	G = a6
	H = a7
	I = a8
	J = a9
	K = ba
m:
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = D
	Z = E
	u = F
	aa = G
	ab = I
	ac = J
	ad = K
l:
	if u == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if aa == 0 {
		av = Y
		ae = Z
		v = ab
		w = ac
		x = ad
		goto o
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = ac
	au = ad
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	av = ap
	ae = aq
	v = as
	w = at
	x = au
o:
	if w == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto r
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	dh = m.G1
	Fn996(m, dh+12600, av, dh+4083)
	a = m.M
	bc = 0
	if ae != 0 {
		o = ae
		l = bc
		P = bc
		goto a
	}
	Q = bc
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aw == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		af = Q
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		af = Q
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		af = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	af = Q
	goto f
z:
	aM = 0
	switch l2 + -2 {
	case 0:
		aN = aM
		aO = aM
		goto J
	case 1:
		bo = aM
		goto K
	case 2:
		goto at
	default:
		goto ag
	}
A:
	dI = m.G1
	dJ = Fn1095(m, l3, l1+l2<<2, b+80, b+64, l2, aG, dI+12686)
	a = m.M
	if dJ < 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi != 0 {
		ag = bi
		goto au
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto av
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
av:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	ag = bk
au:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bl != 0 {
		ai = bl
		goto aw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	ai = ah
aw:
	if 1 < uint32(l2) {
		f = ai
		S = ag
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dM == 0 {
		dv = l2
		goto E
	}
	aL = l2 + 1
	if aL == 2 {
		f = ai
		S = ag
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dN == 0 {
		dv = aL
		goto E
	}
	f = ai
	S = ag
	goto c
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bg {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bg + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto B
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto C
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto D
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		aR = aO
		goto aE
	}
	dO = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bs {
		goto aF
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bs + 1
aF:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	aR = bt
aE:
	if aN != 0 {
		f = aN
		S = aR
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = al
	S = aR
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aN = bo
	aO = ak
	goto J
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bo = aj
	goto K
ah:
	bv = R + 7219
	goto ai
aj:
	bw = 2
	goto ak
a:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if l == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = P
	goto I
b:
	di = m.G1
	Fn996(m, di+12600, O, di+4083)
	a = m.M
	o = c
	l = N
	P = 0
	goto a
M:
	N = 0
	O = 202
	goto b
w:
	bb = 0
	ap = 203
	aq = c
	ar = d
	as = bb
	at = bb
	au = bb
	goto as
aJ:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[22])))
	g = m.Env.PyUnicode_Join(m, ez, B)
	a = m.M
	if g != 0 {
		goto aK
	}
	an = 201
	ao = B
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		N = g
		O = an
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		N = g
		O = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = g
	O = an
	goto b
N:
	if bU != 0 {
		goto aM
	}
	bV = 0
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		o = c
		l = bV
		P = bW
		goto a
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	o = c
	l = bV
	P = bY
	goto a
O:
	bT = m.G1
	Fn996(m, bT+12600, 197, bT+4083)
	a = m.M
	Q = 0
	goto I
al:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aN
	}
	dX = m.G22
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bz, dY)
	a = m.M
	if dZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bA = Fn999(m, aS)
	a = m.M
	if bA == 0 {
		goto O
	}
	h = bA
	goto F
am:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC + 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bF = b + 80
	y = aT
	p = aU
	bG = 1
	goto an
aq:
	d3 = m.G18
	if c == d3 {
		goto Q
	}
	d4 = m.G17
	if c == d4 {
		goto Q
	}
	d5 = m.G5
	if c != d5 {
		goto aQ
	}
Q:
	d6 = m.G18
	bU = base.B2i32(c == d6)
	goto N
aQ:
	bR = 0
	bS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bR <= bS {
		bU = bS
		goto N
	}
	N = bR
	O = 198
	goto b
aM:
	bZ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[18])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[21])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aV, d8)
	a = m.M
	if V == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		d = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0 + 1
	d = V
R:
	b3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[23])))
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aW, ed)
	a = m.M
	if W == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		i = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	i = W
S:
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ei = m.G12
	if eh == ei {
		goto aT
	}
	X = i
	cb = b + 84
	z = 0
	cc = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	j = Fn986(m, X, cb, cc)
	a = m.M
	if z == 0 {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	if j == 0 {
		goto w
	}
	ej = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ci == 0 {
		goto aV
	}
	el = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	k = el
aW:
	aZ = 0
	if k != 0 {
		goto aX
	}
	a0 = 0
	D = 204
	E = c
	F = aZ
	G = d
	H = j
	I = a0
	J = a0
	K = a0
	goto m
aR:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aY
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, b1, ea)
	a = m.M
	if eb == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b2 = Fn999(m, aV)
	a = m.M
	if b2 == 0 {
		goto M
	}
	d = b2
	goto R
aS:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aZ
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, b5, ef)
	a = m.M
	if eg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b6 = Fn999(m, aW)
	a = m.M
	if b6 == 0 {
		goto w
	}
	i = b6
	goto S
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7 + 1
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	X = aX
	cb = b + 80
	z = aY
	cc = 2
	goto aU
aV:
	em = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	k = em
	goto aW
aX:
	en = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[25])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if ck == 0 {
		goto a2
	}
	ep = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, cj)
	a = m.M
	n = ep
a3:
	if n != 0 {
		goto a4
	}
	cl = 0
	D = 205
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = cl
	K = cl
	goto m
a2:
	eq = m.Env.PyObject_GetAttr(m, e, cj)
	a = m.M
	n = eq
	goto a3
a4:
	er = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[26])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cn == 0 {
		goto a5
	}
	et = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, e, cm)
	a = m.M
	r = et
a6:
	if r != 0 {
		goto a7
	}
	D = 206
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = n
	K = 0
	goto m
a5:
	eu = m.Env.PyObject_GetAttr(m, e, cm)
	a = m.M
	r = eu
	goto a6
a7:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G12
	if ev == ew {
		goto a8
	}
	s = 0
	A = d
	cs = b + 80 | 4
	ct = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ex = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[27])))
	if t == 0 {
		cJ = s
		cK = A
		cL = j
		cM = k
		cN = n
		cO = r
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cu + 1
bb:
	B = m.Env.PyObject_Vectorcall(m, A, cs, ct, t)
	a = m.M
	if s == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	if B != 0 {
		goto aJ
	}
	C = 0
	cJ = C
	cK = C
	cL = C
	cM = C
	cN = C
	cO = C
ba:
	a3 = 202
	a4 = c
	a5 = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	goto ar
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	s = a2
	A = a1
	cs = b + 80
	ct = 2
	goto a9
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	eA = m.G5
	if g == eA {
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eB == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
be:
	eC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[28])))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cX == 0 {
		goto bf
	}
	eE = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	L = eE
bg:
	if L != 0 {
		goto bh
	}
	an = 211
	ao = f
	goto aL
d:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		o = c
		l = g
		P = c4
		goto a
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	o = c
	l = g
	P = c6
	goto a
bf:
	eF = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	L = eF
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	am = m.Env.PyObject_VectorcallMethod(m, eH, b+80, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if am == 0 {
		N = g
		O = 211
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, dM, b, d, ay, dN, dO, bk, az, dP, dQ, dR, bl, h, dS, bm int32
	var dT, dU, dV, bn, dW, dX, bo, dY, bp, bq, br, bs, y, bt, bu, dZ int32
	var d0, aA, aB, bv, bw, d1, Z, aa, aC, J, aD, bx, by, bz, aE, d2 int32
	var d3, d4, bA, bB, bC, bD, aF, bE, bF, c, aG, aH, bG, d5, d6, d7 int32
	var d8, bH, d9, aI, bI, ea, bJ, aJ, bK, eb, bL, bM, ec, aK, ed, aL int32
	var bN, ee, aM, ef, eg, aN, bO, aO, bP, bQ, e, eh, ei, bR, aP, bS int32
	var aQ, bT, bU, bV, ej, ab, aR, aS, bW, ek, ac, el, bX, bY, ad, em int32
	var bZ, b0, aT, b1, en, aU, eo, K, b2, b3, ep, eq, er, b4, i, es int32
	var et, G, L, b5, b6, aV, aW, b7, b8, ae, z, af, ag, eu, ev, ah int32
	var b9, ca, cb, cc, cd, ce, A, ew, ex, ey, ez, cf, cg, eA, ai, ch int32
	var ci, cj, ck, cl, eB, aX, eC, N, cm, cn, eD, eE, eF, co, aY, B int32
	var eG, cp, eH, cq, eI, eJ, j, cr, cs, ct, cu, eK, eL, O, P, cv int32
	var cw, aZ, a0, cx, cy, l, C, aj, ak, eM, eN, eO, eP, cz, cA, cB int32
	var cC, al, cD, cE, H, eQ, eR, cF, a1, cG, cH, cI, cJ, cK, f, eS int32
	var k, am, cL, an, cM, cN, a2, eT, eU, eV, eW, eX, eY, eZ, a3, e0 int32
	var e1, cO, cP, cQ, cR, e2, a4, e3, e4, a5, cS, e5, e6, a6, g, a7 int32
	var cT, cU, cV, cW, e7, a8, e8, Q, cX, cY, e9, fa, fb, cZ, a9, n int32
	var I, fc, fd, c0, c1, D, fe, ff, ao, ba, c2, c3, c4, c5, R, c6 int32
	var E, c7, c8, fg, F, c9, fh, da, db, dc, dd, de, df, dg, dh, bb int32
	var di, dj, dk, dl, dm, dn, bc, do, dp, fi, dq, fj, ap, dr, ds, dt int32
	var du, dv, bd, o, p, q, dw, S, T, U, V, W, be, bf, dx, aq int32
	var ar, as, at, au, dy, dz, bg, bh, dA, r, s, t, u, av, dB, dC int32
	var X, v, w, x, aw, dD, dE, dF, dG, dH, dI, dJ, dK, bi, fk, dL int32
	var ax, bj int32
	_ = dV
	Y = 0
	dM = m.G0
	b = dM - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ay = b + 8
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		bj = Y
	}
C:
	m.G0 = b + 32
	return bj
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1007(m, l0)
	a = m.M
	bj = ax
	goto C
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bi = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fk == bi {
		ax = bi
		goto e
	}
	dL = m.G1
	Fn1108(m)
	a = m.M
	Fn996(m, dL+18142, X, dL+4083)
	a = m.M
	ax = bi
	goto e
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = r
	v = s
	w = t
	x = u
	goto c
m:
	dA = 0
	r = bg
	s = bh
	t = dA
	u = dA
	goto d
D:
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = aq
	s = ar
	t = at
	u = au
	goto d
n:
	dx = 0
	aq = be
	ar = bf
	as = c
	at = dx
	au = dx
	goto D
f:
	if U == 0 {
		r = S
		s = T
		t = V
		u = W
		goto d
	}
	aq = S
	ar = T
	as = U
	at = V
	au = W
	goto D
a:
	dw = 0
	S = o
	T = dw
	U = p
	V = q
	W = dw
	goto f
E:
	o = 237
	p = c
	q = 0
	goto a
o:
	o = bd
	p = c
	q = 0
	goto a
F:
	o = 240
	p = du
	q = dv
	goto a
G:
	aH = bE
	bG = bF
H:
	switch aH {
	case 0:
		goto al
	default:
	}
	if aF == 0 {
		goto am
	}
	d5 = m.Env.PyDict_Size(m, c)
	a = m.M
	if aG == d5 {
		goto an
	}
	d6 = m.G1
	d7 = m.G6
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+48711)
	a = m.M
	ab = -1
p:
	aR = 0
	switch ab + 1 {
	case 0:
		S = 236
		T = aR
		U = c
		V = aR
		W = aR
		goto f
	case 1:
		goto q
	default:
	}
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = el
	if ac == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = em
	if ad == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[18])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[30])))
	eo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, en, aU, eo)
	a = m.M
	if K == aT {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		i = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b2 + 1
	i = K
J:
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	et = m.G12
	if es == et {
		goto ap
	}
	ae = -2147483647
	z = i
	af = 0
	ag = ay
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = Fn986(m, z, ag, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	ce = 237
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == 0 {
		o = ce
		p = c
		q = cb
		goto a
	}
	ew = m.G18
	if A == ew {
		goto L
	}
	ex = m.G17
	if A == ex {
		goto L
	}
	ey = m.G5
	if A != ey {
		goto aq
	}
L:
	ez = m.G18
	ai = A
	ch = base.B2i32(A != ez)
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ch == ck {
		goto as
	}
	cl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[31])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if N == 0 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	B = N
av:
	eG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[32])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cq == 0 {
		goto aw
	}
	eI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, B, cp)
	a = m.M
	j = eI
ax:
	cr = 238
	if j == 0 {
		bd = cr
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eL = m.G12
	if eK == eL {
		goto ay
	}
	l = cu
	C = j
	aj = -2147483646
	ak = ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = Fn986(m, C, ak, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eP
	if l == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto w
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		bd = cr
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	aH = 0
	bG = b + 16
	goto H
Q:
	aF = bA
	bE = 0
	bF = bB
	c = bC
	aG = bD
	goto G
R:
	bA = 0
	bB = b + 20
	bC = y
	bD = bs
	goto Q
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2
	if l2 == aE {
		du = bz
		dv = aE
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aF = d3
	bE = 1
	bF = Y
	c = bz
	aG = d4
	goto G
aj:
	dO = m.G5
	if l2 == dO {
		goto az
	}
	bk = 232
	az = 0
	if l2 == az {
		bg = bk
		bh = az
		goto m
	}
	dP = m.G1
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+36591)
	a = m.M
	bg = bk
	bh = az
	goto m
az:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = m.G5
	if h == dS {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20102
		dT = m.G4
		dU = *(*int32)(unsafe.Add(a, uint32(dT)))
		dV = m.Env.PyErr_Format(m, dU, bm+125025, b)
		a = m.M
		bg = 236
		bh = bl
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G16
	dX = m.G1
	if bn == dW {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	dY = m.G35
	if bn != dY {
		goto aB
	}
aA:
	bp = m.Env.PyDict_Size(m, h)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		aC = 1
		J = h
		aD = bp
		goto S
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + br
	aC = br
	J = h
	aD = bp
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bA = aC
		bB = b + 20
		bC = J
		bD = aD
		goto Q
	}
	bx = 0
aC:
	by = 0
	X = 236
	v = by
	w = bx
	x = by
	goto c
aB:
	if bo == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+4, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto aE
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bx = bt
	goto aC
g:
	aC = 0
	J = Z
	aD = aa
	goto S
aD:
	d1 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = d1
	aa = 0
	goto g
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dZ = m.G13
	if bu == dZ {
		goto R
	}
	d0 = m.G14
	if bu == d0 {
		goto R
	}
	aA = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aB = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		Z = aA
		aa = aB
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		Z = aA
		aa = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	Z = aA
	aa = aB
	goto g
x:
	du = c
	dv = 0
	goto F
aF:
	eS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[35])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto aG
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if cL < 1073741824 {
		cN = cL
		a2 = k
		goto T
	}
	g = k
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
U:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[18])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[36])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a8, e8)
	a = m.M
	if Q == cV {
		goto aH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	n = Q
aJ:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G27
	if fc != fd {
		goto aK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		D = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c0 + 1
	D = I
V:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G12
	if fe == ff {
		goto aL
	}
	R = n
	c6 = ay
	E = 0
	c7 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	F = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[38])))
	if F == 0 {
		dj = E
		dk = D
		goto aN
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
aO:
	fh = m.Env.PyObject_Vectorcall(m, R, c6, c7, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	if E == 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if di != 0 {
		goto aP
	}
	dj = bb
	dk = bb
aN:
	S = 240
	T = dj
	U = c
	V = dk
	W = g
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	aH = 1
	goto H
Z:
	goto aF
q:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		ax = cI
		goto e
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	ax = cK
	goto e
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aQ
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b4 = Fn999(m, aU)
	a = m.M
	if b4 == 0 {
		goto E
	}
	i = b4
	goto J
aR:
	be = 236
	bf = 0
	goto n
aS:
	ek = Fn1138(m, e, b+20, b+16)
	a = m.M
	if ek != 0 {
		goto aR
	}
	goto I
aT:
	aS = 0
	bW = 236
	if bR < aS {
		be = bW
		bf = aS
		goto n
	}
	Fn1137(m, e)
	a = m.M
	be = bW
	bf = aS
	goto n
am:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G13
	if bM != ec {
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ed <= aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c+aK<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bN < 1073741824 {
		aO = aL
		bP = bN
		goto ab
	}
	e = aL
z:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+87)))
	if ei&4 == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR != 2 {
		goto aT
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS + 1
aV:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT + 1
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto ac
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	goto I
an:
	bH = 0
	d9 = m.Env.PyDict_Next(m, c, b+24, b+4, b+28)
	a = m.M
	if d9 == bH {
		ab = bH
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		bJ = aI
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = ea
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		bL = aJ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = eb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	ab = 1
	goto p
aZ:
	ej = Fn1125(m)
	a = m.M
	ab = ej
	goto p
a0:
	bQ = m.Env.PyIter_Next(m, c)
	a = m.M
	if bQ == 0 {
		goto aZ
	}
	e = bQ
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP + 1
	e = aO
	goto z
aU:
	ee = m.G14
	if bM != ee {
		goto a0
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ef <= aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(eg+aM<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bO {
		e = aN
		goto z
	}
	aO = aN
	bP = bO
	goto ab
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b5 + 1
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b6 + 1
a2:
	aV = 2
	aW = b + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ae = aV
	z = L
	af = G
	ag = aW
	goto t
aq:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cg < cf {
		o = ce
		p = c
		q = cf
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = eA
	ch = base.B2i32(cg == 0)
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = m.G27
	if eQ != eR {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	f = H
	goto Z
aw:
	eJ = m.Env.PyObject_GetAttr(m, B, cp)
	a = m.M
	j = eJ
	goto ax
a5:
	o = 238
	p = c
	q = 0
	goto a
at:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ad
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cn, eE)
	a = m.M
	if eF != 0 {
		goto a6
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	o = 238
	p = c
	q = co
	goto a
ad:
	aY = Fn999(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	if aY == 0 {
		goto a5
	}
	B = aY
	goto av
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ay:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cv + 1
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a8:
	aZ = 3
	a0 = b + 4
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = P
	C = O
	aj = aZ
	ak = a0
	goto v
a3:
	a1 = m.Env.PyObject_Str(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if a1 != 0 {
		f = a1
		goto Z
	}
	goto x
a9:
	if am <= an^2147483647 {
		goto ba
	}
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+13899)
	a = m.M
	goto x
T:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cN + 1
	g = a2
	goto h
aG:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if an != 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cM {
		g = f
		goto h
	}
	cN = cM
	a2 = f
	goto T
ba:
	if f == k {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if eW != 1 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != -1 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G27
	if eY != eZ {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3&3 != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G27
	if e0 != e1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = 2
	cQ = 7
	if uint32(int32(uint32(a3)>>(uint(cP)%32))&cQ) < uint32(int32(uint32(cO)>>(uint(cP)%32))&cQ) {
		goto b
	}
	if a3&64 == 0 {
		goto bb
	}
	if cO&64 == 0 {
		goto b
	}
bb:
	cR = 240
	e2 = m.Env.PyUnicode_Resize(m, b+16, an+am)
	a = m.M
	if e2 != 0 {
		bd = cR
		goto o
	}
	a4 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = m.Env.PyUnicode_CopyCharacters(m, e3, am, k, a4, an)
	a = m.M
	if e4 < a4 {
		o = cR
		p = c
		q = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cS {
		g = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = e5
bc:
	if a6 == 0 {
		goto x
	}
	g = a6
	goto h
b:
	e6 = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	a6 = e6
	goto bc
ae:
	S = 240
	T = 0
	U = c
	V = dt
	W = g
	goto f
A:
	dt = 0
	goto ae
aH:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	e9 = m.G22
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cY, fa)
	a = m.M
	if fb != 0 {
		goto bd
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	dt = cZ
	goto ae
af:
	a9 = Fn999(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	if a9 == 0 {
		goto A
	}
	n = a9
	goto aJ
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aK:
	c1 = m.Env.PyObject_Str(m, I)
	a = m.M
	if c1 == 0 {
		goto A
	}
	D = c1
	goto V
aL:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c2 + 1
be:
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	R = ao
	c6 = b + 4
	E = ba
	c7 = 2
	goto aM
aP:
	dl = m.Env.PyNumber_Add(m, g, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	if dl == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fi
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == dq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = fj
	goto C
}
func Fn1169(m *base.Module, l0 int32) int32 {
	Fn1163(m, l0)
	return 0
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aO, dc, U, aP, ar, aQ, as, aR, dd, aS, de, at, aT, au int32
	var aU, V, df, dg, dh, di, aV, dj, aW, av, aw, aX, dk, aY, aZ, ax int32
	var B, C, dl, dm, dn, do, a0, ay, l, az, dp, a1, dq, a2, dr, ds int32
	var k, a3, dt, a4, a5, t, du, a6, a7, dv, dw, a8, c, dx, a9, ba int32
	var u, bb, bc, bd, W, dy, be, v, dz, X, aA, bf, bg, bh, bi, D int32
	var L, bj, bk, aB, N, bl, bm, bn, bo, bp, bq, br, bs, bt, Y, dA int32
	var aC, w, dB, bu, aD, bv, aE, bw, dC, x, f, g, dD, bx, dE, by int32
	var dF, dG, bz, E, dH, bA, dI, bB, dJ, dK, d, O, bC, dL, dM, bD int32
	var bE, bF, Z, dN, bG, dO, aF, aa, ab, ac, bH, ad, r, P, h, n int32
	var dP, dQ, bI, dR, aG, bJ, aH, bK, bL, aI, aJ, bM, aK, bN, dS, dT int32
	var dU, bO, aL, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dV, bY, dW, bZ int32
	var dX, dY, dZ, b0, d0, d1, d2, d3, F, b1, b2, b3, b4, i, ae, b5 int32
	var b6, b7, d4, d5, af, b8, b9, ca, cb, d6, d7, aM, cc, cd, Q, ce int32
	var cf, e, y, ag, cg, ch, ci, G, H, o, I, d8, cj, d9, ea, eb int32
	var ck, ec, ed, ee, ef, j, cl, cm, cn, co, eg, eh, ei, ej, ek, aN int32
	var cp, cq, el, ah, z, cr, ai, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, aj, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var p, q, ak, cQ, cR, R, s, al, cS, cT, cU, cV, cW, A, cX, cY int32
	var cZ, J, K, c0, c1, am, c2, c3, an, c4, c5, S, ao, em, en, eo int32
	var ap, c6, c7, aq, c8, c9, da, T int32
	var ep int64
	_, _ = dh, eo
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aO = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	if l3 == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto H
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto I
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 43816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 27635
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, V+124861, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	da = m.G1
	Fn1491(m, da+43764, 176, da+4270)
	a = m.M
	T = 0
h:
	m.G0 = b + 96
	return T
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 43816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ao+124861, b+32)
	a = m.M
	goto f
ak:
	S = B + 2
	goto c
al:
	S = B + 3
	goto c
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[41])))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a2 == az {
		goto am
	}
	dr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	k = dr
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto ao
	}
	a3 = 0
	R = a3
	s = a3
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cW = m.G1
	Fn1491(m, cW+43764, 177, cW+4270)
	a = m.M
	J = R
	K = 0
J:
	if J == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		T = K
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		T = K
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		T = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = K
	goto h
K:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto ap
	}
	av = l2
	aw = b + 64 + l2<<2
	aX = aW
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dk == 0 {
		S = av
		goto c
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto aq
	}
	ax = aY
ap:
	if uint32(l2+1) < 3 {
		goto i
	}
	B = ax
	C = b + 64 + ax<<2
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		S = B
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto as
	}
	S = B + 1
	goto c
ah:
	di = m.G1
	aV = 0
	dj = Fn1540(m, l3, aP, b+72, b+64, l2, U, di+43816, aV)
	a = m.M
	if dj < aV {
		goto f
	}
	goto K
H:
	if l2 != 2 {
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto i
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	dd = m.G1
	aS = 0
	de = Fn1540(m, l3, aP, b+72, b+64, l2, U, dd+43816, aS)
	a = m.M
	if de < aS {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto K
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto I
as:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto al
	}
	a0 = B + 4
	if a0 != 2 {
		B = a0
		C = C + 16
		goto ar
	}
	goto i
am:
	ds = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	k = ds
	goto an
a:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		J = A
		K = cX
		goto J
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	J = A
	K = cZ
	goto J
ao:
	dt = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[42])))
	t = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if t == 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if a6 != 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		c = t
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 + 1
	c = t
L:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[43])))
	u = m.Env.X_PyType_Lookup(m, a9, ba)
	a = m.M
	if u == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+136))
	if bc != 0 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	be = bb
	v = u
aC:
	dz = m.G12
	if be == dz {
		goto aD
	}
	D = 0
	L = v
	bj = b + 76
	bk = -2147483648
aE:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	N = Fn1483(m, L, bj, bk, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if D == aB {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	if N == bp {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aC = dA
aF:
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	if w == 0 {
		goto aG
	}
	dB = m.G5
	if w != dB {
		goto aH
	}
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bu != 0 {
		aC = bu
		goto aF
	}
	aD = 0
	x = aD
	f = aD
	g = aD
aI:
	dD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[44])))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if by == 0 {
		goto aJ
	}
	dF = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l, bx, ay)
	a = m.M
	bz = dF
aK:
	E = 0
	if E <= bz {
		goto aL
	}
	e = E
	y = 178
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ci = m.G1
	Fn1491(m, ci+43764, y, ci+4270)
	a = m.M
	Fn1546(m, Y, b+88, b+92, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	I = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if I == 0 {
		z = o
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if cj != 0 {
		goto aM
	}
	d9 = m.Env.PyObject_Call(m, c, I, int32(0))
	a = m.M
	j = d9
P:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if j == 0 {
		z = o
		goto s
	}
	eg = m.G18
	if j == eg {
		goto S
	}
	eh = m.G17
	if j == eh {
		goto S
	}
	ei = m.G5
	if j != ei {
		goto aN
	}
S:
	ej = m.G18
	aN = base.B2i32(j == ej)
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aN < 0 {
		z = o
		goto s
	}
	if aN != 0 {
		goto aP
	}
	el = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1547(m, el, G, H, o)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	z = ah
s:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = x
	if ai == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = e
		q = z
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		p = e
		q = z
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		p = e
		q = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
	q = z
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		R = p
		s = q
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		R = p
		s = q
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		R = p
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	R = p
	s = q
	goto j
U:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	A = cO
	goto a
V:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		e = E
		y = O
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		e = E
		y = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = E
	y = O
	goto b
e:
	p = 0
	q = Q
	goto d
ay:
	a8 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, t, k, a4)
	a = m.M
	if a8 != 0 {
		c = a8
		goto L
	}
	Q = 0
	goto e
ax:
	dv = m.G4
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetObject(m, dw, a5)
	a = m.M
	Q = 0
	goto e
q:
	aM = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		Q = aM
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		Q = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aM
	goto e
az:
	d6 = m.G4
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetObject(m, d7, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aA:
	W = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, u, k, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	if W == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = dy
	v = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto W
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	D = aA
	L = X
	bj = b + 72
	bk = 1
	goto aE
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw + 1
aT:
	dC = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = dC
	g = aE
	goto aI
aJ:
	dG = m.Env.PyObject_SetAttr(m, l, bx, ay)
	a = m.M
	bz = dG
	goto aK
aL:
	dH = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[45])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bB == 0 {
		goto aU
	}
	dJ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	d = dJ
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	O = 179
	if d == 0 {
		e = E
		y = O
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = m.G14
	if bC == dL {
		goto aW
	}
	dM = m.G13
	if bC != dM {
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aY
	}
	ad = 0
	r = d
	P = 0
v:
	h = 0
	n = ad
w:
	if P != 0 {
		goto aZ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G14
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dP != dQ {
		goto a0
	}
	if bI <= n {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dR+n<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bJ < 1073741824 {
		bL = bJ
		aI = aG
		goto Y
	}
	aJ = aG
Z:
	i = aJ
	ae = n + 1
a1:
	if h == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	af = m.Env.PyObject_VectorcallMethod(m, d5, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if af != 0 {
		goto a3
	}
	e = i
	y = 180
	goto b
aU:
	dK = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	d = dK
	goto aV
ab:
	if 1073741823 < aF {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	bH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = aa
	r = ab
	P = ac
	goto v
aX:
	Z = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Z == 0 {
		goto V
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	if bG == 0 {
		goto V
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dO
	aa = -1
	ab = Z
	ac = bG
	goto ab
aY:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	bF = 0
	aF = bE
	aa = bF
	ab = d
	ac = bF
	goto ab
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bP {
		goto ac
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bQ
	if bQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if g == bR {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	dV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	if bZ != 0 {
		goto a4
	}
	dX = m.Env.PyObject_Call(m, c, bY, int32(0))
	a = m.M
	F = dX
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if F != 0 {
		goto a5
	}
	p = h
	q = 0
	goto d
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto y
aZ:
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bM != 0 {
		i = bM
		ae = n
		goto a1
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == aK {
		goto y
	}
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn1550(m, bN, dT)
	a = m.M
	if dU == 0 {
		e = h
		y = O
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL + 1
	aJ = aI
	goto Z
a0:
	if bI <= n {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+16+n<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		aJ = aH
		goto Z
	}
	bL = bK
	aI = aH
	goto Y
a4:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12782)
	a = m.M
	if dZ != 0 {
		goto af
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		F = b0
		goto ad
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto af
	}
	d1 = m.G1
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+51519)
	a = m.M
af:
	F = 0
	goto ad
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		A = h
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		A = h
		goto a
	}
	cO = h
	cP = F
	goto U
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		h = i
		n = ae
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		h = i
		n = ae
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = i
	n = ae
	goto w
aP:
	if G == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	if H == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if o == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = x
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if aj == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if f == 0 {
		A = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		A = e
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		A = e
		goto a
	}
	cO = e
	cP = f
	goto U
aM:
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+12782)
	a = m.M
	if eb != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		j = ck
		goto P
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto ag
	}
	ed = m.G1
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+51519)
	a = m.M
ag:
	j = 0
	goto P
aN:
	ek = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aN = ek
	goto aO
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40550
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6745
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124861, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1491(m, dh+40455, 763, dh+4270)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 40550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27635
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124861, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1491(m, cU+40455, al, cU+4270)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 775
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1483(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 778
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1493(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[53])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1538(m, a7, b+96, aD, b+92, dn+40550)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1539(m, l3, b+96, b+64, l2, U, dq+40550, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[54])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7219
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 778
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1493(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1491(m, b5+40455, 773, b5+4270)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[56])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 780
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[57])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 783
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 783
	N = c
	goto u
ba:
	cM = 789
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1491(m, cL+40455, k, cL+4270)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[59])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 789
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[51])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[53])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1493(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 781
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 789
	goto a
aa:
	cu = Fn1493(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 789
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6745
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124861, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1491(m, dh+66252, 791, dh+4270)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27635
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124861, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1491(m, cU+66252, al, cU+4270)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 803
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1483(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 806
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1493(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1538(m, a7, b+96, aD, b+92, dn+66345)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1539(m, l3, b+96, b+64, l2, U, dq+66345, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[54])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7219
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 806
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1493(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1491(m, b5+66252, 801, b5+4270)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[56])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 808
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[62])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 811
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 811
	N = c
	goto u
ba:
	cM = 816
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1491(m, cL+66252, k, cL+4270)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[59])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 816
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[51])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[61])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1493(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 809
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 816
	goto a
aa:
	cu = Fn1493(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 816
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6745
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124861, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1491(m, dh+40044, 818, dh+4270)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27635
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124861, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1491(m, cU+40044, al, cU+4270)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 830
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1483(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 833
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1493(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1538(m, a7, b+96, aD, b+92, dn+40147)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1539(m, l3, b+96, b+64, l2, U, dq+40147, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[54])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[54])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7219
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 833
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1493(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1491(m, b5+40044, 828, b5+4270)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[56])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 835
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[64])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 838
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 838
	N = c
	goto u
ba:
	cM = 843
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1491(m, cL+40044, k, cL+4270)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[59])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 843
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[51])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[63])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1493(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 836
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 843
	goto a
aa:
	cu = Fn1493(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 843
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, O, aJ, ad, aK, ae, aL, cE, cF, af, aM, ag, aN int32
	var P, cG, cH, cI, cJ, cK, aO, ah, ai, aP, cL, aQ, aR, aj, u, v int32
	var cM, cN, cO, cP, aS, c, d, A, cQ, aT, cR, cS, cT, ak, cU, cV int32
	var cW, aU, aV, aW, h, cX, cY, cZ, c0, c1, Q, aX, aY, c2, aZ, c3 int32
	var R, al, c4, a0, a1, c5, a2, a3, B, a4, am, an, ao, c6, c7, a5 int32
	var a6, c8, ap, c9, da, db, a7, a8, a9, i, dc, dd, de, df, dg, S int32
	var ba, bb, dh, di, dj, dk, dl, bc, dm, dn, aq, do, dp, dq, dr, ds int32
	var bd, dt, du, dv, dw, be, dx, dy, dz, dA, j, dB, dC, dD, dE, dF int32
	var T, bf, bg, ar, as, n, dG, dH, p, dI, bh, dJ, at, dK, C, bi int32
	var bj, dL, dM, dN, bk, w, bl, dO, bm, dP, dQ, U, au, dR, dS, bn int32
	var bo, dT, dU, av, bp, bq, e, dV, br, bs, dW, dX, q, bt, bu, bv int32
	var bw, bx, dY, aw, dZ, D, by, bz, d0, d1, d2, bA, bB, bC, bD, x int32
	var bE, d3, bF, d4, d5, V, ax, d6, d7, bG, bH, d8, d9, ay, bI, bJ int32
	var f, bK, ea, az, eb, E, bL, bM, ec, ed, ee, bN, k, ef, eg, aA int32
	var aB, bO, bP, bQ, bR, bS, F, y, bT, r, bU, bV, bW, bX, eh, bY int32
	var ei, bZ, ej, ek, b0, b1, b2, b3, el, aC, em, G, b4, b5, en, eo int32
	var ep, b6, l, eq, er, aD, aE, b7, b8, b9, ca, H, cb, z, cc, s int32
	var cd, ce, cf, cg, es, ch, et, ci, eu, ev, cj, ck, cl, aF, t, cm int32
	var W, I, aG, cn, co, cp, X, aH, cq, cr, o, cs, g, Y, ct, cu int32
	var Z, cv, cw, J, aa, ew, ex, ey, ab, cx, cy, ac, cz, cA, cB, K int32
	var ez int64
	var eA, eB, L, N float64
	_, _ = cI, ey
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto j
	}
	if O == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 21520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, P+124861, b)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	cB = m.G1
	Fn3790(m, cB+21508, 264, cB+1905)
	a = m.M
	K = 0
l:
	m.G0 = b + 80
	return K
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 21520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aa+124861, b+32)
	a = m.M
	goto j
Z:
	J = u + 2
	goto i
aa:
	J = u + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G10
	if A != cQ {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G10
	if aT != cR {
		goto ac
	}
	eA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.G10
	if base.F64_ne(eB, eA) != 0 {
		e = cS
		goto a
	}
b:
	bh = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	dK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, at, dK)
	a = m.M
	if C == 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		w = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bi + 1
	w = C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	bm = b + 68
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
	dQ = m.G42
	U = *(*int32)(unsafe.Add(a, uint32(dQ)))
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dP != au {
		goto ae
	}
	bn = 24
af:
	bo = *(*int32)(unsafe.Add(a, uint32(U+bn)))
	if bo == 0 {
		goto x
	}
	dT = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, bm, -2147483646, 0)
	a = m.M
	av = dT
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if av != 0 {
		f = av
		goto z
	}
	o = 274
c:
	cs = m.G1
	Fn3790(m, cs+21508, o, cs+1905)
	a = m.M
	g = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = g
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		K = g
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		K = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = g
	goto l
A:
	aO = (2 - l2) & 3
	if aO == 0 {
		aj = l2
		goto ah
	}
	ah = l2
	ai = b + 56 + l2<<2
	aP = aO
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL == 0 {
		J = ah
		goto i
	}
	aQ = ah + 1
	aR = aP + -1
	if aR != 0 {
		ah = aQ
		ai = ai + 4
		aP = aR
		goto ai
	}
	aj = aQ
ah:
	if uint32(l2+1) < 3 {
		goto m
	}
	u = aj
	v = b + 56 + aj<<2
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = u
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ak
	}
	J = u + 1
	goto i
W:
	cJ = m.G1
	cK = Fn3872(m, l3, aJ, b+64, b+56, l2, O, cJ+21520)
	a = m.M
	if cK < 0 {
		goto j
	}
	goto A
u:
	if l2 != 2 {
		goto Y
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cE = m.G1
	cF = Fn3872(m, l3, aJ, b+64, b+56, l2, O, cE+21520)
	a = m.M
	if cF < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto A
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto v
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto aa
	}
	aS = u + 4
	if aS != 2 {
		u = aS
		v = v + 16
		goto aj
	}
	goto m
n:
	o = 273
	goto c
B:
	aH = 0
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		g = aH
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		g = aH
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	g = aH
	goto f
q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cp = m.G1
	Fn3790(m, cp+21508, aG, cp+1905)
	a = m.M
	if W != 0 {
		X = W
		goto B
	}
	g = 0
	goto f
z:
	bK = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[67])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[71])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ea, az, eb)
	a = m.M
	if E == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
	k = E
D:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G12
	if ef == eg {
		goto aq
	}
	bS = b + 68
	F = k
	y = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn3820(m, F, bS, bT)
	a = m.M
	if y == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if r != 0 {
		goto as
	}
	t = 279
g:
	cm = m.G1
	Fn3790(m, cm+21508, t, cm+1905)
	a = m.M
	X = f
	goto B
a:
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[72])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bs == 0 {
		goto at
	}
	dW = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	q = dW
au:
	if q != 0 {
		goto av
	}
	o = 275
	goto c
d:
	if p != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = dI
	goto a
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(dG-dH == 0)
	goto d
e:
	if n < 0 {
		goto n
	}
	p = n
	goto d
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	n = ar
	goto e
h:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if j == 0 {
		goto n
	}
	dB = m.G18
	if j == dB {
		goto F
	}
	dC = m.G17
	if j == dC {
		goto F
	}
	dD = m.G5
	if j != dD {
		goto ax
	}
F:
	dE = m.G18
	T = base.B2i32(j == dE)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		n = T
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		n = T
		goto e
	}
	ar = T
	as = j
	goto s
ab:
	c2 = m.G26
	if A != c2 {
		goto az
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G26
	if aZ != c3 {
		goto aA
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != al {
		goto aB
	}
	B = int32(uint32(R) >> 3)
aC:
	if B == 0 {
		goto b
	}
	if B == 1 {
		goto aw
	}
	a4 = B<<2 + 8
	am = d + a4
	an = B
	ao = c + a4
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = c6 - c7
	if uint32(an) < 2 {
		goto aE
	}
	a6 = -4
	if a5 == 0 {
		am = am + a6
		an = an + -1
		ao = ao + a6
		goto aD
	}
aE:
	p = base.B2i32(a5 == 0)
	goto d
ac:
	cT = m.G26
	if aT != cT {
		goto h
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G26
	if base.F64_ne(L, base.F64_convert_i32_s(cU*(1-ak&3))) != 0 {
		e = cV
		goto a
	}
	goto b
aF:
	cW = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(L)<<1) {
		e = cW
		goto a
	}
	aU = ak & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aG
	}
	aV = m.G26
	if 1 < uint32(aU) {
		e = aV
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		e = aV
		goto a
	}
aH:
	h = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if h == 0 {
		goto n
	}
	cX = m.G18
	if h == cX {
		goto G
	}
	cY = m.G17
	if h == cY {
		goto G
	}
	cZ = m.G5
	if h != cZ {
		goto aI
	}
G:
	c0 = m.G18
	Q = base.B2i32(h == c0)
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		n = Q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY == 0 {
		ar = Q
		as = h
		goto s
	}
	n = Q
	goto e
aG:
	aW = m.G26
	if aU == 0 {
		e = aW
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		e = aW
		goto a
	}
	goto aH
aI:
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Q = c1
	goto aJ
az:
	dh = m.G27
	if A != dh {
		goto aK
	}
	if d == c {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G27
	if di != dj {
		goto h
	}
	dk = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	p = base.B2i32(dk != 0)
	goto d
aA:
	c8 = m.G10
	if aZ != c8 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	da = m.G10
	if base.F64_eq(N, base.F64_convert_i32_s(c9*(1-ap&3))) != 0 {
		goto b
	}
	e = da
	goto a
aB:
	c4 = m.G26
	a0 = 3
	a1 = R & a0
	if a1 != al&a0 {
		e = c4
		goto a
	}
	c5 = m.G26
	a2 = 3
	a3 = int32(uint32(R) >> (uint(a2) % 32))
	if base.B2i32(a3-int32(uint32(al)>>(uint(a2)%32)) != 0)&base.B2i32(a1 != 1) != 0 {
		e = c5
		goto a
	}
	B = a3
	goto aC
aL:
	db = m.G10
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(N)<<1) {
		e = db
		goto a
	}
	a7 = ap & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto aM
	}
	a8 = m.G10
	if 1 < uint32(a7) {
		e = a8
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		e = a8
		goto a
	}
aN:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if i == 0 {
		goto n
	}
	dc = m.G18
	if i == dc {
		goto H
	}
	dd = m.G17
	if i == dd {
		goto H
	}
	de = m.G5
	if i != de {
		goto aO
	}
H:
	df = m.G18
	S = base.B2i32(i == df)
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		n = S
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb == 0 {
		ar = S
		as = i
		goto s
	}
	n = S
	goto e
aM:
	a9 = m.G10
	if a7 == 0 {
		e = a9
		goto a
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) != 0 {
		e = a9
		goto a
	}
	goto aN
aO:
	dg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = dg
	goto aP
aK:
	dl = m.G31
	if A != dl {
		goto aQ
	}
	if d == c {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G31
	if bc != dm {
		goto aR
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = m.G31
	if aq != dn {
		e = do
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dr = m.G31
	if dq != dp {
		e = dr
		goto a
	}
	if aq == 1 {
		goto b
	}
	ds = m.G31
	bd = 16
	dt = m.Env.Memcmp(m, d+bd, c+bd, aq)
	a = m.M
	if dt != 0 {
		e = ds
		goto a
	}
	goto b
aQ:
	dw = m.G32
	if A != dw {
		goto h
	}
	if d == c {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G32
	if be != dx {
		goto aS
	}
	dy = Fn3913(m, d, c)
	a = m.M
	p = dy
	goto d
aR:
	du = m.G32
	if bc != du {
		goto h
	}
	dv = Fn3912(m, d, c)
	a = m.M
	p = dv
	goto d
aS:
	dz = m.G31
	if be != dz {
		goto h
	}
	dA = Fn3914(m, d, c)
	a = m.M
	p = dA
	goto d
ax:
	dF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	T = dF
	goto ay
ad:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bj, dM)
	a = m.M
	if dN != 0 {
		goto aT
	}
	o = 274
	goto c
I:
	bk = Fn3802(m, at)
	a = m.M
	if bk != 0 {
		w = bk
		goto w
	}
	o = 274
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
x:
	dU = m.Env.PyObject_VectorcallDict(m, U, bm, int32(-2147483646), int32(0))
	a = m.M
	av = dU
	goto ag
ae:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dR&8 == 0 {
		goto x
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bn = dS
	goto af
at:
	dX = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	q = dX
	goto au
av:
	bt = 0
	bu = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if !(bt <= bu) {
		W = bt
		I = q
		aG = 275
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bu != 1 {
		goto aU
	}
	bx = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[67])))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[68])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aw, dZ)
	a = m.M
	if D == 0 {
		goto aV
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		x = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	x = D
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	bF = b + 68
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[70])))
	d5 = m.G42
	V = *(*int32)(unsafe.Add(a, uint32(d5)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if d4 != ax {
		goto aW
	}
	bG = 24
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(V+bG)))
	if bH == 0 {
		goto L
	}
	d8 = m.T0[bH].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bF, -2147483646, 0)
	a = m.M
	ay = d8
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if ay != 0 {
		f = ay
		goto z
	}
	o = 276
	goto c
aU:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		g = bB
		goto f
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	g = bD
	goto f
aV:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto N
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bz, d1)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	o = 276
	goto c
N:
	bA = Fn3802(m, aw)
	a = m.M
	if bA != 0 {
		x = bA
		goto K
	}
	o = 276
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
L:
	d9 = m.Env.PyObject_VectorcallDict(m, V, bF, int32(-2147483646), int32(0))
	a = m.M
	ay = d9
	goto aY
aW:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d6&8 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bG = d7
	goto aX
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto O
	}
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bM, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	t = 279
	goto g
O:
	bN = Fn3802(m, az)
	a = m.M
	if bN != 0 {
		k = bN
		goto D
	}
	t = 279
	goto g
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bS = b + 64
	F = aA
	y = aB
	bT = 2
	goto ar
as:
	eh = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[74])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bZ == 0 {
		goto a3
	}
	ej = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, f, bY, r)
	a = m.M
	b0 = ej
a4:
	if 0 <= b0 {
		goto a5
	}
	W = f
	I = r
	aG = 279
	goto q
a3:
	ek = m.Env.PyObject_SetAttr(m, f, bY, r)
	a = m.M
	b0 = ek
	goto a4
a5:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	b3 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[67])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[71])))
	em = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, el, aC, em)
	a = m.M
	if G == 0 {
		goto a6
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		l = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
	l = G
R:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G12
	if eq == er {
		goto a7
	}
	H = l
	cb = b + 68
	z = 0
	cc = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn3820(m, H, cb, cc)
	a = m.M
	if z == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	if s != 0 {
		goto a9
	}
	t = 280
	goto g
a6:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto T
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b5, eo)
	a = m.M
	if ep != 0 {
		goto ba
	}
	t = 280
	goto g
T:
	b6 = Fn3802(m, aC)
	a = m.M
	if b6 != 0 {
		l = b6
		goto R
	}
	t = 280
	goto g
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	H = aD
	cb = b + 64
	z = aE
	cc = 2
	goto a8
a9:
	es = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if ci == 0 {
		goto bd
	}
	eu = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, f, ch, s)
	a = m.M
	cj = eu
be:
	if 0 <= cj {
		goto bf
	}
	W = f
	I = s
	aG = 280
	goto q
bd:
	ev = m.Env.PyObject_SetAttr(m, f, ch, s)
	a = m.M
	cj = ev
	goto be
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	aF = 0
	Fn3828(m, f, aF, aF, aF)
	a = m.M
	t = 281
	goto g
}
func Fn4644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c3, b, c4, av, aw, aQ, c5, c6, y, ah, c7, c8, c9, ai, aR int32
	var c, aj, aS, da, db, aT, P, aU, aV, ak, dc, dd, de, aW, aX, aY int32
	var aZ, df, a0, a1, dg, dh, a2, i, a3, a4, Q, di, dj, dk, a5, dl int32
	var ax, dm, R, a6, a7, dn, do, dp, a8, j, a9, dq, ay, dr, S, ba int32
	var bb, ds, dt, du, bc, q, dv, dw, dx, dy, dz, dA, bd, be, dB, bf int32
	var r, dC, dD, dE, dF, dG, dH, dI, dJ, dK, az, aA, bg, bh, bi, bj int32
	var C, bk, bl, T, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var D, E, bx, by, bz, bA, bB, dL, dM, U, bC, bD, dN, bE, bF, dO int32
	var dP, dQ, dR, dS, k, dT, dU, dV, w, dW, dX, dY, dZ, bG, d0, d1 int32
	var d2, bH, bI, d3, bJ, d4, z, bK, d5, d6, d7, d8, d9, ea, eb, aB int32
	var aC, bL, bM, bN, bO, bP, bQ, V, aD, am, bR, bS, bT, bU, bV, bW int32
	var ec, bX, ed, bY, ee, bZ, aE, e, d, ef, b0, eg, b1, eh, ei, l int32
	var ej, b2, ek, b3, el, em, b4, en, eo, ep, eq, b5, b6, o, b7, b8 int32
	var er, es, et, eu, b9, ca, cb, cc, ev, cd, ew, ce, ex, ey, n, ez int32
	var cf, eA, cg, aF, eB, eC, ch, eD, eE, eF, eG, ci, p, cj, ck, eH int32
	var eI, eJ, eK, cl, cm, cn, co, aG, eL, eM, x, eN, eO, aH, aI, cp int32
	var cq, cr, cs, ct, an, F, cu, aJ, eP, eQ, A, cv, W, cw, cx, cy int32
	var cz, aK, cA, cB, cC, ao, ap, aq, ar, as, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, G, H, I, J, K, cL, B, cM, cN, cO, cP, X, Y int32
	var Z, aa, ab, cQ, cR, ac, ad, ae, af, s, t, u, v, cS, cT, aL int32
	var aM, aN, aO, cU, f, g, h, cV, L, N, O, cW, cX, cY, cZ, au int32
	var c0, c1, c2, ag int32
	var eR int64
	_, _ = c9, de
	aP = 0
	c3 = m.G0
	b = c3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	c4 = m.G1
	eR = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
	if l3 == aP {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto c
	}
	if av == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 56574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 125320
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ak+124861, b)
	a = m.M
c:
	c2 = m.G1
	Fn4518(m, c2+56547, 314, c2+3249)
	a = m.M
	ag = 0
f:
	m.G0 = b + 80
	return ag
i:
	if L == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		ag = O
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c0 {
		ag = O
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c1
	if c1 != 0 {
		ag = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = O
	goto f
a:
	cV = m.G1
	Fn4518(m, cV+56547, h, cV+3249)
	a = m.M
	L = f
	N = g
	O = 0
	goto i
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	df = m.G5
	if P == df {
		goto ak
	}
	e = 0
	d = c
g:
	ef = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[78])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b1 == 0 {
		goto al
	}
	eh = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	l = eh
am:
	if l != 0 {
		goto an
	}
	f = e
	g = d
	h = 326
	goto a
ao:
	if y == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	if aj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 2
w:
	aS = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aT = 0
	P = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if P != 0 {
		goto aj
	}
	f = aT
	g = c
	h = 320
	goto a
t:
	if l2 != 1 {
		goto ai
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	c = ai
	goto l
u:
	c5 = m.G1
	c6 = Fn4602(m, l3, l1+l2<<2, b+64, b+60, l2, av, c5+56574)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c6 < 0 {
		goto ao
	}
	if l2 != 0 {
		c = y
		goto l
	}
	if y != 0 {
		c = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 56574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 125320
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ah+124861, b+32)
	a = m.M
	goto c
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto u
y:
	f = cU
	g = c
	h = 324
	goto a
m:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aL
	g = aM
	h = aO
	goto a
b:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		f = s
		g = t
		h = v
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		f = s
		g = t
		h = v
		goto a
	}
	aL = s
	aM = t
	aN = u
	aO = v
	goto m
h:
	if ae == 0 {
		f = ac
		g = ad
		h = af
		goto a
	}
	s = ac
	t = ad
	u = ae
	v = af
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto h
z:
	X = cP
	Y = c
	Z = k
	aa = 324
	ab = w
	goto n
d:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if cM <= 1073741823 {
		goto ar
	}
	f = e
	g = d
	h = 326
	goto a
A:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if cL <= 1073741823 {
		goto as
	}
	L = e
	N = d
	O = d
	goto i
e:
	if K == 0 {
		ac = G
		ad = H
		ae = I
		af = J
		goto h
	}
	X = G
	Y = H
	Z = I
	aa = J
	ab = K
	goto n
B:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	G = cF
	H = cG
	I = cH
	J = cI
	K = cK
	goto e
C:
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cD {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	if cE != 0 {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cF = ao
	cG = ap
	cH = aq
	cI = ar
	cJ = as
	cK = at
	goto B
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = 0
	i = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if i == 0 {
		f = a2
		g = c
		h = 321
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q < 1073741824 {
		goto au
	}
	di = m.G5
	if i != di {
		goto o
	}
E:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
av:
	bB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	dN = m.G5
	if U != 0 {
		goto aw
	}
	f = dN
	g = c
	h = 323
	goto a
p:
	e = i
	d = aE
	goto g
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bZ
	goto p
o:
	a5 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dl, ax, dm)
	a = m.M
	if R == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		j = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	j = R
H:
	a9 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ay, dr)
	a = m.M
	if S == 0 {
		goto ay
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		q = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	q = S
I:
	dv = m.G5
	if c != dv {
		goto az
	}
	dw = m.G1
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+62604)
	a = m.M
J:
	D = 0
	E = q
q:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx <= 1073741823 {
		goto aA
	}
	G = i
	H = c
	I = D
	J = 322
	K = E
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dj = m.G5
	if i == dj {
		goto E
	}
	goto o
K:
	dk = m.G5
	if i == dk {
		goto E
	}
	goto o
r:
	f = i
	g = c
	h = 322
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aB
	}
	dn = m.G22
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, a7, do)
	a = m.M
	if dp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a8 = Fn4521(m, ax)
	a = m.M
	if a8 == 0 {
		goto r
	}
	j = a8
	goto H
L:
	bw = 0
	D = bw
	E = bw
	goto q
ay:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aC
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bb, dt)
	a = m.M
	if du == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bc = Fn4521(m, ay)
	a = m.M
	if bc == 0 {
		goto L
	}
	q = bc
	goto I
az:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = m.G16
	if dz != dA {
		goto aD
	}
	bd = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bd == 0 {
		goto J
	}
	r = bd
aE:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[80])))
	dE = m.G18
	dF = m.Env.PyDict_SetItem(m, r, dD, dE)
	a = m.M
	if dF < 0 {
		D = r
		E = q
		goto q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[77])))
	dI = m.Env.PyDict_SetItem(m, r, dH, i)
	a = m.M
	if dI < 0 {
		D = r
		E = q
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G12
	if dJ == dK {
		goto aF
	}
	C = 0
	bk = b + 68
	bl = -2147483646
	T = j
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	al = Fn4517(m, T, bk, bl)
	a = m.M
	if C == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if al == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		aE = al
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		bZ = al
		goto G
	}
	aE = al
	goto p
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	dB = m.G16
	bf = Fn4517(m, dB, b+68, -2147483647)
	a = m.M
	if bf == be {
		goto J
	}
	r = bf
	goto aE
aF:
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bh + 1
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	C = aA
	bk = b + 64
	bl = 3
	T = az
	goto aG
aA:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	bz = 322
	if by != 0 {
		G = i
		H = c
		I = D
		J = bz
		K = E
		goto e
	}
	cF = i
	cG = c
	cH = D
	cI = bz
	cJ = j
	cK = E
	goto B
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	dO = m.G17
	dP = m.G5
	if U != dO {
		e = dP
		d = c
		goto g
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[81])))
	dS = m.G5
	k = Fn4512(m, dR)
	a = m.M
	if k == 0 {
		cU = dS
		goto y
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[82])))
	dV = m.G5
	w = Fn4512(m, dU)
	a = m.M
	if w == 0 {
		s = dV
		t = c
		u = k
		v = 324
		goto b
	}
	dW = m.G5
	if c == dW {
		dX = m.G1
		dY = m.G15
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		m.Env.PyErr_SetString(m, dZ, dX+62604)
		a = m.M
		bG = m.G5
		X = bG
		Y = bG
		Z = k
		aa = 324
		ab = w
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G16
	if d0 != d1 {
		goto aJ
	}
	d2 = m.G5
	bH = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bH != 0 {
		z = bH
		goto R
	}
	cP = d2
	goto z
R:
	bK = 0
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[77])))
	d7 = m.G18
	d8 = m.Env.PyDict_SetItem(m, z, d6, d7)
	a = m.M
	d9 = m.G5
	if bK <= d8 {
		goto aK
	}
	ao = d9
	ap = c
	aq = k
	ar = 324
	as = z
	at = w
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d3 = m.G16
	bJ = Fn4517(m, d3, b+68, -2147483647)
	a = m.M
	d4 = m.G5
	if bJ == bI {
		cP = d4
		goto z
	}
	z = bJ
	goto R
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = m.G12
	if ea == eb {
		goto aL
	}
	bP = -2147483646
	bQ = b + 68
	V = k
	aD = bK
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	am = Fn4517(m, V, bQ, bP)
	a = m.M
	Fn4501(m, aD)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ec = m.G5
	if am == 0 {
		cU = ec
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = m.G5
	if 1073741823 < bX {
		e = ed
		d = am
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	ee = m.G5
	if bY != 0 {
		e = ee
		d = am
		goto g
	}
	bZ = am
	goto G
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bM + 1
aO:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bP = 3
	bQ = b + 64
	V = aB
	aD = aC
	goto aM
al:
	ei = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	l = ei
	goto am
an:
	ej = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[84])))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	if b3 == 0 {
		goto aP
	}
	el = m.G1
	em = m.Env.Py_EnterRecursiveCall(m, el+12782)
	a = m.M
	if em != 0 {
		B = l
		goto d
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, l, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		o = b4
		goto W
	}
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en != 0 {
		B = l
		goto d
	}
	eo = m.G1
	ep = m.G20
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+51519)
	a = m.M
	B = l
	goto d
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	er = m.G18
	if o == er {
		goto Y
	}
	es = m.G17
	if o == es {
		goto Y
	}
	et = m.G5
	if o != et {
		goto aQ
	}
Y:
	eu = m.G18
	ca = base.B2i32(o == eu)
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if ca != 0 {
		goto A
	}
	ev = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if ce == 0 {
		goto aS
	}
	ex = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	n = ex
aT:
	if n != 0 {
		goto aU
	}
	f = e
	g = d
	h = 326
	goto a
aP:
	b5 = 0
	b6 = m.Env.PyObject_Call(m, l, b2, b5)
	a = m.M
	if b6 == b5 {
		B = l
		goto d
	}
	o = b6
	goto W
aQ:
	b9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aR
	}
	s = e
	t = d
	u = o
	v = 326
	goto b
aS:
	ey = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	n = ey
	goto aT
aU:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[85])))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cg == 0 {
		goto aV
	}
	aF = 326
	eB = m.G1
	eC = m.Env.Py_EnterRecursiveCall(m, eB+12782)
	a = m.M
	if eC != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, n, cf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		p = ch
		goto aa
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	eE = m.G1
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+51519)
	a = m.M
	s = e
	t = d
	u = n
	v = aF
	goto b
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	eH = m.G18
	if p == eH {
		goto ac
	}
	eI = m.G17
	if p == eI {
		goto ac
	}
	eJ = m.G5
	if p != eJ {
		goto aW
	}
ac:
	eK = m.G18
	cm = base.B2i32(p == eK)
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	if cm != 0 {
		goto A
	}
	aG = 327
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[86])))
	x = Fn4512(m, eM)
	a = m.M
	if x == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eO = m.G12
	if eN == eO {
		goto aY
	}
	ct = b + 68
	an = 0
	F = x
	cu = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	A = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89])))
	if A == 0 {
		goto a0
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cv + 1
a1:
	W = m.Env.PyObject_Vectorcall(m, F, ct, cu, A)
	a = m.M
	Fn4501(m, an)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	if W == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	aK = 0
	Fn4551(m, W, aK, aK, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		f = e
		g = d
		h = aG
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	cC = 327
	if cB == 0 {
		aL = e
		aM = d
		aN = W
		aO = cC
		goto m
	}
	f = e
	g = d
	h = cC
	goto a
aV:
	ci = m.Env.PyObject_Call(m, n, cf, int32(0))
	a = m.M
	if ci != 0 {
		p = ci
		goto aa
	}
	s = e
	t = d
	u = n
	v = 326
	goto b
aW:
	cl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto aX
	}
	B = p
	goto d
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cp + 1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	ct = b + 64
	an = aI
	F = aH
	cu = 2
	goto aZ
a0:
	ao = e
	ap = d
	aq = an
	ar = 327
	as = F
	at = 0
	goto C
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
	L = e
	N = d
	O = d
	goto i
ar:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	cO = 326
	if cN == 0 {
		aL = e
		aM = d
		aN = B
		aO = cO
		goto m
	}
	f = e
	g = d
	h = cO
	goto a
}
func Fn7603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, ct, b, cu, ag, ah, aG, cv, cw, t, L, cx, cy, cz, N, aH int32
	var ai, aI, p, cA, aj, u, cB, aJ, ak, O, cC, cD, cE, aK, aL, aM int32
	var al, aN, cF, am, j, k, aO, aP, cG, an, cH, C, aQ, aR, cI, cJ int32
	var cK, aS, l, cL, aT, cM, aU, cN, cO, h, aV, aW, cP, cQ, P, Q int32
	var aX, aY, aZ, a0, D, v, a1, a2, w, a3, a4, a5, a6, a7, a8, R int32
	var a9, ba, bb, bc, bd, be, E, S, bf, bg, i, bh, T, bi, bj, bk int32
	var bl, bm, U, bn, bo, q, ao, bp, x, bq, y, br, n, c, bs, cR int32
	var ap, cS, F, bt, bu, cT, cU, cV, bv, o, cW, bw, cX, bx, cY, cZ int32
	var d, by, bz, c0, c1, c2, c3, bA, c4, bB, aq, bC, ar, as, bD, bE int32
	var at, bF, c5, G, bG, au, av, bH, c6, bI, aw, z, c7, c8, c9, V int32
	var ax, bJ, ay, bK, da, bL, az, bM, db, bN, H, aA, dc, W, bO, bP int32
	var dd, de, X, bQ, bR, bS, bT, bU, bV, A, Y, df, aB, dg, I, bW int32
	var bX, dh, di, dj, bY, e, dk, bZ, dl, b0, aC, dm, dn, aD, b1, do int32
	var dp, dq, dr, b2, b3, J, b4, b5, B, aE, b6, b7, Z, aa, f, g int32
	var r, b8, ab, b9, ca, cb, cc, cd, ce, ac, cf, cg, ad, ch, ci, cj int32
	var ck, ae, cl, cm, cn, co, cp, s, af, cq, cr, cs, K int32
	var ds int64
	_, _, _ = cz, cE, de
	aF = 0
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	cu = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	if l3 == aF {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto c
	}
	if ag == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 125320
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, O+124861, b)
	a = m.M
c:
	cs = m.G1
	Fn7487(m, cs+47231, 174, cs+1676)
	a = m.M
	K = 0
g:
	m.G0 = b + 80
	return K
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[91])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[92])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if C == aO {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		l = C
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	l = C
H:
	cL = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[93])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aU == 0 {
		goto aa
	}
	cN = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	h = cN
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	if h == 0 {
		i = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cQ = m.G12
	if cP == cQ {
		goto ac
	}
	D = h
	v = 0
	a1 = b + 60
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = Fn7484(m, D, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if v == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if w == a7 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = am
	if R == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		s = w
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		s = w
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		s = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = w
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		K = s
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		K = s
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = s
	goto g
af:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ag:
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
ah:
	cF = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	am = u
	j = al
	k = cF
	goto G
ai:
	if t == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aj = cA
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	if u == 0 {
		goto ak
	}
	cB = m.G5
	if u != cB {
		goto af
	}
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aJ != 0 {
		aj = aJ
		goto aj
	}
	ak = 0
	am = ak
	j = ak
	k = ak
	goto G
E:
	if l2 != 1 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	ai = N
	goto m
F:
	cv = m.G1
	cw = Fn7579(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cv+47262)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cw < 0 {
		goto ai
	}
	if l2 != 0 {
		ai = t
		goto m
	}
	if t != 0 {
		ai = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 125320
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, L+124861, b+32)
	a = m.M
	goto c
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto F
a:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == bh {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if i == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if q != 0 {
		goto an
	}
	bp = 0
	n = bp
	c = bp
q:
	bs = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[91])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	cS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ap, cS)
	a = m.M
	if F == 0 {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	o = F
K:
	cW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[94])))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bx == 0 {
		goto ap
	}
	cY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	d = cY
aq:
	if d != 0 {
		goto ar
	}
	f = 0
	g = o
	r = 177
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = am
	if ab == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cp = m.G1
	Fn7487(m, cp+47231, r, cp+1676)
	a = m.M
	s = 0
	goto h
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto L
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aR, cJ)
	a = m.M
	if cK != 0 {
		goto as
	}
	i = 0
	goto a
L:
	aS = Fn7494(m, an)
	a = m.M
	if aS != 0 {
		l = aS
		goto H
	}
	i = 0
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aa:
	cO = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	h = cO
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	D = Q
	v = P
	a1 = b + 56
	a2 = 2
	goto ad
ae:
	E = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == E {
		i = E
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		i = E
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = E
	goto a
an:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
av:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y == 0 {
		n = 0
		c = x
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		n = y
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	n = y
	c = x
	goto q
i:
	f = Z
	g = 0
	r = aa
	goto b
N:
	Z = 0
	aa = 177
	goto i
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aw
	}
	cT = m.G22
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bu, cU)
	a = m.M
	if cV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bv = Fn7494(m, ap)
	a = m.M
	if bv == 0 {
		goto N
	}
	o = bv
	goto K
ap:
	cZ = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	d = cZ
	goto aq
ar:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if c == d {
		W = 1
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if -1 < c1 {
		goto A
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c2&64 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if -1 < bA {
		goto P
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c4&64 == 0 {
		goto P
	}
	bB = 1
	if c == d {
		G = bB
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aq == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 1 <= bC {
		goto ay
	}
	bG = 0
az:
	W = bG
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dd == n {
		goto R
	}
	de = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = q
	if X == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if W != 0 {
		goto aA
	}
	f = 0
	g = A
	r = 176
	goto b
A:
	dc = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dc
	goto z
P:
	if bA&67108864 == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= au {
		goto aB
	}
	aA = 0
S:
	W = aA
	goto z
d:
	bG = G
	goto az
ax:
	at = c
aC:
	if at == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != d {
		at = bF
		goto aC
	}
	G = bB
	goto d
ay:
	ar = aq + 16
	as = bC + -1
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = base.B2i32(bD == d)
	if bD == d {
		G = bE
		goto d
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aE
	}
	G = bE
	goto d
aD:
	c5 = m.G24
	G = base.B2i32(d == c5)
	goto d
aB:
	av = d + 16
	bH = au
aF:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == c6 {
		goto aG
	}
	bI = bH + -1
	if bI != 0 {
		av = av + 4
		bH = bI
		goto aF
	}
	aw = 0
aH:
	z = *(*int32)(unsafe.Add(a, uint32(d+16+aw<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if c9&64 == 0 {
		goto e
	}
	V = 1
	if c == z {
		H = V
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ax == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bJ < 1 {
		goto e
	}
	ay = ax + 16
	bK = bJ
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if da == z {
		H = V
		goto f
	}
	bL = bK + -1
	if bL == 0 {
		goto e
	}
	ay = ay + 4
	bK = bL
	goto aJ
aG:
	aA = 1
	goto S
f:
	aA = H
	goto S
aK:
	H = 0
	goto f
e:
	bN = aw + 1
	if bN != au {
		aw = bN
		goto aH
	}
	goto aK
aI:
	az = c
aL:
	if az == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bM != z {
		az = bM
		goto aL
	}
	H = V
	goto f
aM:
	db = m.G24
	if z == db {
		H = V
		goto f
	}
	goto e
aA:
	Y = m.G1
	Fn7487(m, Y+47231, 176, Y+1676)
	a = m.M
	Fn7586(m, p, b+72, b+68, b+76)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, df, aB, dg)
	a = m.M
	if I == 0 {
		goto aN
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		e = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bW + 1
	e = I
T:
	dk = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[96])))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if b0 == 0 {
		goto aO
	}
	aC = 178
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12782)
	a = m.M
	if dn != 0 {
		f = e
		g = A
		r = aC
		goto b
	}
	aD = 0
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, e, bZ, aD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b1 != 0 {
		J = b1
		goto U
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		f = e
		g = aD
		r = aC
		goto b
	}
	dp = m.G1
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+51519)
	a = m.M
	f = e
	g = aD
	r = aC
	goto b
V:
	f = 0
	g = A
	r = 178
	goto b
aN:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aP
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bX, di)
	a = m.M
	if dj == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bY = Fn7494(m, aB)
	a = m.M
	if bY == 0 {
		goto V
	}
	e = bY
	goto T
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	B = 0
	Fn7520(m, J, B, B, B)
	a = m.M
	aE = 178
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		Z = B
		aa = aE
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		Z = B
		aa = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Z = B
	aa = aE
	goto i
aO:
	b2 = 0
	b3 = m.Env.PyObject_Call(m, e, bZ, b2)
	a = m.M
	if b3 != 0 {
		J = b3
		goto U
	}
	f = e
	g = b2
	r = 178
	goto b
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dz, b, ba, aq, ar, bb, as, bc, at, bd, dA, dB, be, dC, bf int32
	var dD, bg, X, dE, au, dF, Y, bh, av, aw, bi, ax, bj, dG, bk, dH int32
	var bl, O, dI, bm, bn, dJ, dK, dL, c, g, d, dM, bo, f, bp, ay int32
	var dN, dO, h, bq, br, az, bs, Z, dP, P, dQ, dR, aA, dS, dT, dU int32
	var dV, i, bt, dW, dX, bu, bv, bw, bx, aa, by, dY, bz, bA, bB, o int32
	var aB, u, l, dZ, d0, bC, d1, aC, bD, aD, bE, aE, bF, aF, bG, bH int32
	var d2, d3, d4, bI, bJ, bK, bL, Q, bM, aG, y, bN, bO, bP, d5, d6 int32
	var w, bQ, bR, d7, aH, d8, d9, bS, bT, bU, bV, ab, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, r, ea, eb, ec, ed, ee, aI, b4, b5, b6, b7, ef int32
	var eg, R, eh, ei, aJ, ej, ek, el, b8, s, em, en, eo, ep, eq, aK int32
	var b9, ca, cb, er, S, cc, cd, z, ce, es, cf, cg, ch, T, ci, cj int32
	var ck, e, cl, et, eu, cm, cn, co, ac, ev, cp, j, aL, ad, q, t int32
	var ew, ex, cq, ey, aM, cr, aN, cs, aO, ct, aP, cu, cv, ez, eA, eB int32
	var cw, cx, cy, cz, n, ae, cA, cB, cC, cD, cE, cF, cG, eC, eD, eE int32
	var eF, v, aQ, cH, cI, eG, x, cJ, eH, eI, A, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, eJ, cU, cV, B, C, D, E, F, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, cW, G, af, H, U, I int32
	var ag, ah, a4, J, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, a5 int32
	var a6, c8, c9, a7, da, eK, a8, db, dc, a9, dd, de, K, L, N, df int32
	var dg, dh, di, dj, dk, k, p, ai, dl, dm, aj, dn, do, ak, dp, dq int32
	var dr, al, eL, eM, eN, am, ds, dt, an, du, dv, ao, dw, dx, dy, V int32
	var W int32
	var eO, eP int64
	_, _, _ = dI, dL, eN
	ap = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ba = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == ap {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto m
	}
	if aq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 58407
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27635
	dI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto av
	}
	bm = O + 6745
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	if l2 < 2 {
		goto ax
	}
	bn = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, O+124861, b)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	dy = m.G1
	Fn8765(m, dy+58367, 607, dy+3787)
	a = m.M
	V = b
	W = 0
f:
	m.G0 = V + 96
	return W
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	if dt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 58407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 27635
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+124861, b+32)
	a = m.M
	goto m
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	if bo&536870912 == 0 {
		goto az
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aA
	}
	dj = 610
aB:
	dk = m.G1
	Fn8765(m, dk+58367, dj, dk+3787)
	a = m.M
	k = b
	p = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if ai == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if aj == 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ak == 0 {
		V = k
		W = p
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		V = k
		W = p
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		V = k
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = k
	W = p
	goto f
G:
	switch l2 + -2 {
	case 0:
		av = ap
		goto L
	case 1:
		goto aC
	default:
		goto au
	}
H:
	dA = m.G1
	dB = Fn8903(m, l3, l1+l2<<2, b+64, b+80, l2, aq, dA+58407)
	a = m.M
	if dB < 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be != 0 {
		X = be
		goto aD
	}
	dC = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bf {
		goto aE
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	X = bg
aD:
	if 1 < uint32(l2) {
		c = X
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dE == 0 {
		dr = l2
		goto K
	}
	au = l2 + 1
	if au == 2 {
		c = X
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+80+au<<2)))
	if dF == 0 {
		dr = au
		goto K
	}
	c = X
	goto d
I:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto I
at:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto J
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if av != 0 {
		c = av
		goto d
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto aK
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
aK:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	c = bl
	goto d
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	av = Y
	goto L
av:
	bm = O + 7219
	goto aw
ax:
	bn = 2
	goto ay
r:
	if N == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if K == 0 {
		k = b
		p = L
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dh {
		k = b
		p = L
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = di
	if di != 0 {
		k = b
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = b
	p = L
	goto a
M:
	if 1073741823 < a8 {
		goto N
	}
	de = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = de
	if de != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	K = db
	L = dc
	N = dd
	goto r
O:
	eK = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = eK
	db = c9
	dc = 0
	a9 = a7
	dd = da
	goto M
t:
	c8 = m.G1
	Fn8765(m, c8+58367, a5, c8+3787)
	a = m.M
	c9 = 0
	a7 = f
	da = a6
	goto O
u:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if J == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if H == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	c7 = m.G1
	Fn8765(m, c7+58367, a4, c7+3787)
	a = m.M
	if ag == 0 {
		goto aM
	}
	c9 = af
	a7 = ag
	da = ah
	goto O
z:
	cW = 0
	G = cW
	af = aX
	H = aY
	U = aZ
	I = cW
	ag = a0
	ah = a1
	a4 = a2
	J = a3
	goto u
A:
	aX = aR
	aY = 0
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	goto z
b:
	aR = B
	aS = C
	aT = D
	aU = E
	aV = F
	aW = 0
	goto A
c:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G14
	if cl == et {
		goto aN
	}
	eu = m.G13
	if cl != eu {
		goto aO
	}
aN:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		j = e
		aL = cm
		ad = cm
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
	co = 0
	j = e
	aL = co
	ad = co
Q:
	q = 0
	t = aL
B:
	if ad != 0 {
		goto aP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = m.G14
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != ex {
		goto aQ
	}
	if cq <= t {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ey+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cr < 1073741824 {
		aO = aM
		ct = cr
		goto R
	}
	aP = aM
S:
	n = aP
	ae = t + 1
aR:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto T
	}
	eC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	v = eC
U:
	aQ = 615
	cH = 0
	if v != 0 {
		goto aT
	}
	cI = 0
	G = g
	af = n
	H = cI
	U = j
	I = cI
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
V:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	e = ck
	goto c
h:
	if T <= 1073741823 {
		goto aU
	}
	e = h
	goto c
W:
	B = 0
	C = c
	D = f
	E = h
	F = ch
	goto b
X:
	if b7 != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	T = ef
	goto h
i:
	b3 = 612
	r = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if r == 0 {
		ch = b3
		goto W
	}
	ea = m.G18
	if r == ea {
		goto Y
	}
	eb = m.G17
	if r == eb {
		goto Y
	}
	ec = m.G5
	if r != ec {
		goto aW
	}
Y:
	ed = m.G18
	aI = base.B2i32(r == ed)
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	b6 = 0
	if aI < b6 {
		B = b6
		C = c
		D = f
		E = h
		F = b3
		goto b
	}
	b7 = aI
	goto X
az:
	if bo&33554432 == 0 {
		goto aY
	}
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto aZ
	}
	dj = 618
	goto aB
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
a0:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483647), ay)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto aa
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if h == 0 {
		a5 = 611
		a6 = ay
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		Z = az
		goto a1
	}
	bs = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	Z = bs
a1:
	dP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[100])))
	dQ = m.G5
	if P != dQ {
		goto a2
	}
	dR = m.G5
	if c != dR {
		goto i
	}
	T = Z
	goto h
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G10
	if aA == dS {
		goto i
	}
	dT = m.G26
	if aA != dT {
		goto a3
	}
	if c == P {
		T = Z
		goto h
	}
	goto i
a3:
	dU = m.G27
	if aA != dU {
		goto i
	}
	if c == P {
		T = Z
		goto h
	}
	dV = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	b7 = base.B2i32(dV == 0)
	goto X
ab:
	b2 = 0
	aR = b2
	aS = i
	aT = b0
	aU = b2
	aV = b1
	aW = bZ
	goto A
ac:
	u = bB
	l = 0
ad:
	if aB != 0 {
		goto a4
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G14
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dZ != d0 {
		goto a5
	}
	if bC <= u {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d1+u<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bD < 1073741824 {
		aE = aC
		bF = bD
		goto ae
	}
	aF = aC
af:
	aG = u + 1
	y = aF
a6:
	if l == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	w = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483645), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto ag
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if w == 0 {
		bU = y
		goto ah
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d7 <= aH {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d8+aH<<2))) = w
	u = aG
	l = y
	goto ad
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		k = b
		p = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
	k = b
	p = d
	goto a
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G14
	if bt == dW {
		goto a9
	}
	dX = m.G13
	if bt != dX {
		goto ba
	}
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		bv = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	bv = 0
bb:
	bB = 0
	o = d
	aB = bv
	goto ac
ba:
	bw = 618
	bx = 0
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		by = 0
		B = by
		C = i
		D = bx
		E = by
		F = bw
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	if bz != 0 {
		bB = -1
		o = aa
		aB = bz
		goto ac
	}
	bZ = aa
	b0 = bx
	b1 = bw
	goto ab
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto aj
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	bY = 0
	aX = bY
	aY = bV
	aZ = i
	a0 = 0
	a1 = bY
	a2 = 618
	a3 = o
	goto z
ah:
	bV = 0
	ab = bU
	goto ai
bc:
	bM = 0
	if l == bM {
		goto bd
	}
	bU = l
	goto ah
j:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto ak
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if l == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	k = b
	p = i
	goto a
a4:
	bG = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bG != 0 {
		aG = u
		y = bG
		goto a6
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto j
	}
	d2 = m.G25
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn8789(m, bH, d3)
	a = m.M
	if d4 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	aF = aE
	goto af
a5:
	if bC <= u {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+16+u<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		aF = aD
		goto af
	}
	aE = aD
	bF = bE
	goto ae
bd:
	bZ = o
	b0 = bM
	b1 = 618
	goto ab
a8:
	d9 = m.Env.PyList_Append(m, i, w)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto al
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if d9 == 0 {
		u = aG
		l = y
		goto ad
	}
	bV = w
	ab = y
	goto ai
aW:
	ee = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aI = ee
	goto aX
aV:
	eg = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[102])))
	eh = m.G5
	if R != eh {
		goto be
	}
	ei = m.G5
	if c != ei {
		goto k
	}
	S = 0
l:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto am
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if S != 0 {
		goto bf
	}
	e = h
	goto c
bg:
	er = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	S = base.B2i32(er == 0)
	goto l
k:
	b8 = 612
	s = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if s == 0 {
		ch = b8
		goto W
	}
	em = m.G18
	if s == em {
		goto an
	}
	en = m.G17
	if s == en {
		goto an
	}
	eo = m.G5
	if s != eo {
		goto bh
	}
an:
	ep = m.G18
	aK = base.B2i32(s == ep)
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ao
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cb = 0
	if aK < cb {
		B = cb
		C = c
		D = f
		E = h
		F = b8
		goto b
	}
	S = aK
	goto l
be:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G10
	if aJ == ej {
		goto k
	}
	ek = m.G26
	if aJ != ek {
		goto bj
	}
	if c != R {
		goto k
	}
	S = 0
	goto l
bj:
	el = m.G27
	if aJ != el {
		goto k
	}
	if c != R {
		goto bg
	}
	S = 0
	goto l
bh:
	eq = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aK = eq
	goto bi
bf:
	z = m.Env.PySequence_List(m, h)
	a = m.M
	if z == 0 {
		a5 = 613
		a6 = h
		goto t
	}
	ce = 0
	es = m.Env.PyList_Sort(m, z)
	a = m.M
	if !(ce <= es) {
		B = ce
		C = z
		D = f
		E = h
		F = 613
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		e = z
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg == 0 {
		cj = h
		ck = z
		goto V
	}
	e = z
	goto c
aU:
	ci = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = h
		goto c
	}
	cj = c
	ck = h
	goto V
aO:
	ac = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ac == 0 {
		a5 = 614
		a6 = e
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	if cp != 0 {
		j = ac
		aL = -1
		ad = cp
		goto Q
	}
	B = 0
	C = ac
	D = f
	E = e
	F = 614
	goto b
g:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto ap
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= 1073741823 {
		goto bk
	}
	K = q
	L = f
	N = e
	goto r
aP:
	cu = m.T0[ad].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cu != 0 {
		n = cu
		ae = t
		goto aR
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto g
	}
	ez = m.G25
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn8789(m, cv, eA)
	a = m.M
	if eB != 0 {
		goto bl
	}
	aR = q
	aS = j
	aT = f
	aU = e
	aV = 614
	aW = 0
	goto A
R:
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
	aP = aO
	goto S
aQ:
	if cq <= t {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+16+t<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		aP = aN
		goto S
	}
	aO = aN
	ct = cs
	goto R
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	a8 = cz
	db = q
	dc = f
	a9 = f
	dd = e
	goto M
T:
	if cE == 0 {
		goto bm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eD != 0 {
		eE = Fn8769(m, d, n)
		a = m.M
		v = eE
		goto U
	}
bm:
	eF = Fn8770(m, d, n)
	a = m.M
	v = eF
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	eG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[103])))
	if x == 0 {
		cR = g
		cS = v
		goto bn
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ + 1
bo:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[101])))
	A = m.Env.PyObject_VectorcallMethod(m, eI, b+64, int32(-2147483646), x)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto aq
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto ar
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	if A != 0 {
		goto bp
	}
	cQ = 0
	cR = cQ
	cS = cQ
bn:
	G = cR
	af = n
	H = 0
	U = j
	I = cS
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
bp:
	cT = 0
	eJ = m.Env.PyDict_SetItem(m, f, n, A)
	a = m.M
	if !(cT <= eJ) {
		aX = n
		aY = cT
		aZ = j
		a0 = f
		a1 = e
		a2 = aQ
		a3 = A
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		q = n
		t = ae
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		q = n
		t = ae
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = n
	t = ae
	goto B
aM:
	K = af
	L = 0
	N = ah
	goto r
}
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, de, b, aU, ah, aV, ax, aW, ay, aX, az, aY, df, dg, aA, aZ int32
	var aB, a0, aC, a1, ai, dh, di, dj, dk, dl, a2, a3, aD, aE, dm, aF int32
	var aG, D, E, dn, do, dp, dq, a4, a5, aj, aH, F, a6, dr, a7, a8 int32
	var J, ds, dt, a9, ba, bb, bc, bd, w, be, K, du, dv, dw, dx, L int32
	var aI, aJ, bf, bg, dy, aK, dz, N, bh, bi, dA, dB, dC, bj, k, dD int32
	var bk, dE, bl, dF, dG, c, bm, bn, bo, bp, bq, dH, aL, dI, O, br int32
	var bs, dJ, dK, dL, bt, l, dM, bu, dN, bv, dO, dP, f, bw, bx, dQ int32
	var by, dR, bz, dS, dT, n, ak, bA, dU, bB, dV, bC, dW, dX, d, bD int32
	var bE, dY, dZ, d0, d1, d2, d3, d4, d5, al, bF, bG, bH, d6, am, an int32
	var ao, bI, bJ, bK, g, d7, bL, d8, bM, d9, ea, bN, eb, ec, ed, ee int32
	var bO, e, bP, bQ, bR, bS, bT, ef, aM, eg, P, bU, bV, eh, ei, ej int32
	var bW, o, ek, bX, el, bY, em, en, h, aN, bZ, b0, b1, eo, b2, ep int32
	var b3, eq, er, x, b4, es, et, aO, aP, b5, b6, b7, b8, G, b9, y int32
	var ca, eu, cb, ev, z, cc, p, cd, ce, cf, cg, ch, ci, cj, ck, aQ int32
	var ew, ex, aR, aS, cl, cm, cn, co, i, q, cp, cq, ey, A, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, Q, cD, cE, R, S, T int32
	var U, H, V, W, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, r, s int32
	var t, j, u, v, cM, cN, aa, ab, ac, ad, ae, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, B, cW, ap, cX, cY, I, C, cZ, c0, aq, c1, c2, ar int32
	var c3, c4, as, c5, c6, af, at, ez, eA, eB, au, c7, c8, av, c9, da int32
	var aw, db, dc, dd, ag int32
	var eC, eD int64
	_, _, _ = dj, ds, eB
	aT = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	if l3 == aT {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto e
	}
	if ah == 0 {
		goto w
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27635
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+124861, b)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto j
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto k
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dd = m.G1
	Fn9155(m, dd+108946, 354, dd+2093)
	a = m.M
	ag = 0
g:
	m.G0 = b + 96
	return ag
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27635
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+124861, b+32)
	a = m.M
	goto e
ag:
	af = E + 2
	goto d
ah:
	af = E + 3
	goto d
ai:
	af = l2 + aE
	goto d
h:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[107]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+1039108+a8<<2)+2644))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ds = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	w = J
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
ak:
	K = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	L = Fn9147(m, K+906216, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 358
	aJ = w
A:
	bf = m.G1
	Fn9155(m, bf+108946, aI, bf+2093)
	a = m.M
	I = aJ
	C = 0
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ag = C
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		ag = C
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		ag = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ag = C
	goto g
C:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aG = l2
		goto am
	}
	aD = b + 64 + l2<<2
	aE = 0
an:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm == 0 {
		goto ai
	}
	aF = aE + 1
	if a3^aF != 3 {
		aD = aD + 4
		aE = aF
		goto an
	}
	aG = l2 + aF
am:
	if uint32(l2) < 3 {
		goto h
	}
	D = b + 64 + aG<<2
	E = aG
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if dn == 0 {
		af = E
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if do != 0 {
		goto ap
	}
	af = E + 1
	goto d
ad:
	dk = m.G1
	dl = Fn9212(m, l3, aV, b+80, b+64, l2, ah, dk+109833)
	a = m.M
	if dl < 0 {
		goto e
	}
	goto C
w:
	if l2 != 3 {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	df = m.G1
	dg = Fn9212(m, l3, aV, b+80, b+64, l2, ah, df+109833)
	a = m.M
	if dg < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto x
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto y
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dp == 0 {
		goto ag
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dq == 0 {
		goto ah
	}
	a4 = E + 4
	if a4 != 3 {
		D = D + 16
		E = a4
		goto ao
	}
	goto h
al:
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[110])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[112])))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aK, dz)
	a = m.M
	if N == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	k = N
D:
	dD = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[113])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bl == 0 {
		goto ax
	}
	dF = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	c = dF
ay:
	bm = 0
	if c != 0 {
		goto az
	}
	bn = 0
	R = k
	S = bn
	T = bn
	U = bm
i:
	H = R
	V = S
	W = T
	X = 368
	Y = U
o:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	Z = 0
	if W == Z {
		aa = Z
		ab = V
		ac = Z
		ad = X
		ae = Y
		goto aA
	}
	r = V
	s = Z
	t = Z
	j = W
	u = X
	v = Y
a:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aa = s
	ab = r
	ac = t
	ad = u
	ae = v
aA:
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if aa == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if ac == 0 {
		B = ad
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		B = ad
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		B = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
b:
	cW = m.G1
	Fn9155(m, cW+108946, B, cW+2093)
	a = m.M
	ap = 0
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		I = w
		C = ap
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		I = w
		C = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	I = w
	C = ap
	goto l
z:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	a9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if a9 != 0 {
		w = a9
		goto aj
	}
	ba = 354
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		aI = ba
		aJ = bb
		goto A
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	aI = ba
	aJ = bd
	goto A
aw:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto G
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 368
	goto b
G:
	bj = Fn9158(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 368
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	dG = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	c = dG
	goto ay
H:
	cL = 0
	r = cI
	s = cL
	t = cJ
	j = c
	u = cK
	v = cL
	goto a
I:
	cH = 0
	cI = cH
	cJ = cH
	cK = 370
	goto H
s:
	H = g
	V = 0
	W = c
	X = 370
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 371
	goto H
az:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[112])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if O == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		l = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	l = O
L:
	dM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[114])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bv == 0 {
		goto aE
	}
	dO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	f = dO
aF:
	if f != 0 {
		goto aG
	}
	H = l
	V = 0
	W = c
	X = 370
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn9158(m, aL)
	a = m.M
	if bt == 0 {
		goto I
	}
	l = bt
	goto L
aE:
	dP = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	f = dP
	goto aF
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[115])))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bz == 0 {
		goto aI
	}
	dS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, by)
	a = m.M
	n = dS
aJ:
	ak = 0
	bA = 370
	if n != 0 {
		goto aK
	}
	an = 0
	ao = ak
t:
	r = an
	s = 0
	t = ao
	j = c
	u = bA
	v = f
	goto a
aI:
	dT = m.Env.PyObject_GetAttr(m, F, by)
	a = m.M
	n = dT
	goto aJ
c:
	d7 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[116])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+12782)
	a = m.M
	if ea != 0 {
		goto s
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, f, bL, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		e = bN
		goto N
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto s
	}
	ec = m.G1
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+51519)
	a = m.M
	goto s
O:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bK
	goto c
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		g = am
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		g = am
		goto c
	}
	bK = am
	goto O
aK:
	dU = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[117])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bC == 0 {
		goto aN
	}
	dW = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	d = dW
aO:
	if d != 0 {
		goto aP
	}
	r = 0
	s = n
	t = ak
	j = c
	u = bA
	v = f
	goto a
aN:
	dX = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	d = dX
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dY = m.G5
	if d == dY {
		dZ = m.G1
		d0 = m.G15
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+62604)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G16
	if d3 != d4 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 != 1 {
		goto aR
	}
	g = d
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	d6 = m.G16
	am = Fn9148(m, d6, b+84, -2147483647)
	a = m.M
	if am != 0 {
		goto aM
	}
	an = d
	ao = bH
	goto t
aR:
	al = m.Env.PyDict_Copy(m, d)
	a = m.M
	if al == 0 {
		an = d
		ao = ak
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		g = al
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bK = al
		goto O
	}
	g = al
	goto c
N:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bT = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[110])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aM, eg)
	a = m.M
	if P == 0 {
		goto aS
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		o = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
	o = P
S:
	ek = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[118])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 371
	if h != 0 {
		goto aV
	}
	bZ = 0
	r = e
	s = o
	t = bZ
	j = c
	u = aN
	v = bZ
	goto a
aL:
	bO = m.Env.PyObject_Call(m, f, bL, g)
	a = m.M
	if bO != 0 {
		e = bO
		goto N
	}
	H = g
	V = 0
	W = c
	X = 370
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn9158(m, aM)
	a = m.M
	if bW == 0 {
		goto J
	}
	o = bW
	goto S
aT:
	en = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	h = en
	goto aU
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	eo = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[119])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b3 == 0 {
		goto aX
	}
	eq = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, F, b2)
	a = m.M
	x = eq
aY:
	if x != 0 {
		goto aZ
	}
	b4 = 0
	r = e
	s = b4
	t = h
	j = c
	u = 372
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G12
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	if z == 0 {
		r = e
		s = x
		t = G
		j = c
		u = aN
		v = y
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
a2:
	p = m.Env.PyObject_Vectorcall(m, G, b9, ca, z)
	a = m.M
	if y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if p != 0 {
		goto a3
	}
	aQ = 0
	r = e
	s = aQ
	t = aQ
	j = c
	u = aN
	v = aQ
	goto a
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + 1
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	G = aO
	b9 = b + 80
	y = aP
	ca = 2
	goto a1
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G12
	if ew == ex {
		goto a6
	}
	i = 0
	q = c
	cp = b + 80 | 4
	cq = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ey = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[122])))
	if A == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cr + 1
a9:
	cs = m.Env.PyObject_Vectorcall(m, q, cp, cq, A)
	a = m.M
	if i == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if cs != 0 {
		ap = cs
		goto aB
	}
	B = 368
	goto b
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	i = aS
	q = aR
	cp = b + 80
	cq = 2
	goto a7
a8:
	Q = 0
	if i == Q {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	S = e
	T = q
	U = Q
	goto i
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, de, b, aU, ah, aV, ax, aW, ay, aX, az, aY, df, dg, aA, aZ int32
	var aB, a0, aC, a1, ai, dh, di, dj, dk, dl, a2, a3, aD, aE, dm, aF int32
	var aG, D, E, dn, do, dp, dq, a4, a5, aj, aH, F, a6, dr, a7, a8 int32
	var J, ds, dt, a9, ba, bb, bc, bd, w, be, K, du, dv, dw, dx, L int32
	var aI, aJ, bf, bg, dy, aK, dz, N, bh, bi, dA, dB, dC, bj, k, dD int32
	var bk, dE, bl, dF, dG, c, bm, bn, bo, bp, bq, dH, aL, dI, O, br int32
	var bs, dJ, dK, dL, bt, l, dM, bu, dN, bv, dO, dP, f, bw, bx, dQ int32
	var by, dR, bz, dS, dT, n, ak, bA, dU, bB, dV, bC, dW, dX, d, bD int32
	var bE, dY, dZ, d0, d1, d2, d3, d4, d5, al, bF, bG, bH, d6, am, an int32
	var ao, bI, bJ, bK, g, d7, bL, d8, bM, d9, ea, bN, eb, ec, ed, ee int32
	var bO, e, bP, bQ, bR, bS, bT, ef, aM, eg, P, bU, bV, eh, ei, ej int32
	var bW, o, ek, bX, el, bY, em, en, h, aN, bZ, b0, b1, eo, b2, ep int32
	var b3, eq, er, x, b4, es, et, aO, aP, b5, b6, b7, b8, G, b9, y int32
	var ca, eu, cb, ev, z, cc, p, cd, ce, cf, cg, ch, ci, cj, ck, aQ int32
	var ew, ex, aR, aS, cl, cm, cn, co, i, q, cp, cq, ey, A, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, Q, cD, cE, R, S, T int32
	var U, H, V, W, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, r, s int32
	var t, j, u, v, cM, cN, aa, ab, ac, ad, ae, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, B, cW, ap, cX, cY, I, C, cZ, c0, aq, c1, c2, ar int32
	var c3, c4, as, c5, c6, af, at, ez, eA, eB, au, c7, c8, av, c9, da int32
	var aw, db, dc, dd, ag int32
	var eC, eD int64
	_, _, _ = dj, ds, eB
	aT = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	if l3 == aT {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto e
	}
	if ah == 0 {
		goto w
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27635
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+124861, b)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto j
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto k
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dd = m.G1
	Fn9155(m, dd+108881, 572, dd+2093)
	a = m.M
	ag = 0
g:
	m.G0 = b + 96
	return ag
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27635
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+124861, b+32)
	a = m.M
	goto e
ag:
	af = E + 2
	goto d
ah:
	af = E + 3
	goto d
ai:
	af = l2 + aE
	goto d
h:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[124]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+1039108+a8<<2)+2680))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ds = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	w = J
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
ak:
	K = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[125])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	L = Fn9147(m, K+906384, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 576
	aJ = w
A:
	bf = m.G1
	Fn9155(m, bf+108881, aI, bf+2093)
	a = m.M
	I = aJ
	C = 0
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ag = C
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		ag = C
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		ag = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ag = C
	goto g
C:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aG = l2
		goto am
	}
	aD = b + 64 + l2<<2
	aE = 0
an:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm == 0 {
		goto ai
	}
	aF = aE + 1
	if a3^aF != 3 {
		aD = aD + 4
		aE = aF
		goto an
	}
	aG = l2 + aF
am:
	if uint32(l2) < 3 {
		goto h
	}
	D = b + 64 + aG<<2
	E = aG
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if dn == 0 {
		af = E
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if do != 0 {
		goto ap
	}
	af = E + 1
	goto d
ad:
	dk = m.G1
	dl = Fn9212(m, l3, aV, b+80, b+64, l2, ah, dk+109833)
	a = m.M
	if dl < 0 {
		goto e
	}
	goto C
w:
	if l2 != 3 {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	df = m.G1
	dg = Fn9212(m, l3, aV, b+80, b+64, l2, ah, df+109833)
	a = m.M
	if dg < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto x
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto y
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dp == 0 {
		goto ag
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dq == 0 {
		goto ah
	}
	a4 = E + 4
	if a4 != 3 {
		D = D + 16
		E = a4
		goto ao
	}
	goto h
al:
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[110])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[112])))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aK, dz)
	a = m.M
	if N == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	k = N
D:
	dD = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[113])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bl == 0 {
		goto ax
	}
	dF = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	c = dF
ay:
	bm = 0
	if c != 0 {
		goto az
	}
	bn = 0
	R = k
	S = bn
	T = bn
	U = bm
i:
	H = R
	V = S
	W = T
	X = 586
	Y = U
o:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	Z = 0
	if W == Z {
		aa = Z
		ab = V
		ac = Z
		ad = X
		ae = Y
		goto aA
	}
	r = V
	s = Z
	t = Z
	j = W
	u = X
	v = Y
a:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aa = s
	ab = r
	ac = t
	ad = u
	ae = v
aA:
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if aa == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if ac == 0 {
		B = ad
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		B = ad
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		B = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
b:
	cW = m.G1
	Fn9155(m, cW+108881, B, cW+2093)
	a = m.M
	ap = 0
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		I = w
		C = ap
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		I = w
		C = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	I = w
	C = ap
	goto l
z:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	a9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if a9 != 0 {
		w = a9
		goto aj
	}
	ba = 572
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		aI = ba
		aJ = bb
		goto A
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	aI = ba
	aJ = bd
	goto A
aw:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto G
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 586
	goto b
G:
	bj = Fn9158(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 586
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	dG = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	c = dG
	goto ay
H:
	cL = 0
	r = cI
	s = cL
	t = cJ
	j = c
	u = cK
	v = cL
	goto a
I:
	cH = 0
	cI = cH
	cJ = cH
	cK = 588
	goto H
s:
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 589
	goto H
az:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[112])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if O == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		l = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	l = O
L:
	dM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[127])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bv == 0 {
		goto aE
	}
	dO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	f = dO
aF:
	if f != 0 {
		goto aG
	}
	H = l
	V = 0
	W = c
	X = 588
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn9158(m, aL)
	a = m.M
	if bt == 0 {
		goto I
	}
	l = bt
	goto L
aE:
	dP = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	f = dP
	goto aF
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[115])))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bz == 0 {
		goto aI
	}
	dS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, by)
	a = m.M
	n = dS
aJ:
	ak = 0
	bA = 588
	if n != 0 {
		goto aK
	}
	an = 0
	ao = ak
t:
	r = an
	s = 0
	t = ao
	j = c
	u = bA
	v = f
	goto a
aI:
	dT = m.Env.PyObject_GetAttr(m, F, by)
	a = m.M
	n = dT
	goto aJ
c:
	d7 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[116])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+12782)
	a = m.M
	if ea != 0 {
		goto s
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, f, bL, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		e = bN
		goto N
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto s
	}
	ec = m.G1
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+51519)
	a = m.M
	goto s
O:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bK
	goto c
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		g = am
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		g = am
		goto c
	}
	bK = am
	goto O
aK:
	dU = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[117])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bC == 0 {
		goto aN
	}
	dW = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	d = dW
aO:
	if d != 0 {
		goto aP
	}
	r = 0
	s = n
	t = ak
	j = c
	u = bA
	v = f
	goto a
aN:
	dX = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	d = dX
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dY = m.G5
	if d == dY {
		dZ = m.G1
		d0 = m.G15
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+62604)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G16
	if d3 != d4 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 != 1 {
		goto aR
	}
	g = d
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	d6 = m.G16
	am = Fn9148(m, d6, b+84, -2147483647)
	a = m.M
	if am != 0 {
		goto aM
	}
	an = d
	ao = bH
	goto t
aR:
	al = m.Env.PyDict_Copy(m, d)
	a = m.M
	if al == 0 {
		an = d
		ao = ak
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		g = al
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bK = al
		goto O
	}
	g = al
	goto c
N:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bT = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[110])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aM, eg)
	a = m.M
	if P == 0 {
		goto aS
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		o = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
	o = P
S:
	ek = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[118])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 589
	if h != 0 {
		goto aV
	}
	bZ = 0
	r = e
	s = o
	t = bZ
	j = c
	u = aN
	v = bZ
	goto a
aL:
	bO = m.Env.PyObject_Call(m, f, bL, g)
	a = m.M
	if bO != 0 {
		e = bO
		goto N
	}
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn9158(m, aM)
	a = m.M
	if bW == 0 {
		goto J
	}
	o = bW
	goto S
aT:
	en = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	h = en
	goto aU
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	eo = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[119])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b3 == 0 {
		goto aX
	}
	eq = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, F, b2)
	a = m.M
	x = eq
aY:
	if x != 0 {
		goto aZ
	}
	b4 = 0
	r = e
	s = b4
	t = h
	j = c
	u = 590
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G12
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	if z == 0 {
		r = e
		s = x
		t = G
		j = c
		u = aN
		v = y
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
a2:
	p = m.Env.PyObject_Vectorcall(m, G, b9, ca, z)
	a = m.M
	if y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if p != 0 {
		goto a3
	}
	aQ = 0
	r = e
	s = aQ
	t = aQ
	j = c
	u = aN
	v = aQ
	goto a
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + 1
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	G = aO
	b9 = b + 80
	y = aP
	ca = 2
	goto a1
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G12
	if ew == ex {
		goto a6
	}
	i = 0
	q = c
	cp = b + 80 | 4
	cq = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ey = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[122])))
	if A == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cr + 1
a9:
	cs = m.Env.PyObject_Vectorcall(m, q, cp, cq, A)
	a = m.M
	if i == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if cs != 0 {
		ap = cs
		goto aB
	}
	B = 586
	goto b
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	i = aS
	q = aR
	cp = b + 80
	cq = 2
	goto a7
a8:
	Q = 0
	if i == Q {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	S = e
	T = q
	U = Q
	goto i
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27635
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+124861, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn9657(m, dm+107934, 2594, dm+2429)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27635
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+124861, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G12
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn9643(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[130])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G16
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[132])))
	if bv == dI {
		goto am
	}
	dK = m.G35
	if bv != dK {
		goto an
	}
am:
	dL = Fn9790(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2596
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn9657(m, c7+107934, g, c7+2429)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn9762(m, l3, a5, b+80, b+64, l2, ab, dt+109833)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn9762(m, l3, a5, b+80, b+64, l2, ab, do+109833)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn9657(m, bu+107934, 2595, bu+2429)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2596
	goto a
E:
	bt = Fn9660(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2596
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2600
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[133])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[134])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G12
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn9643(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2596
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[130])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[136])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[137])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2597
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2597
	goto a
O:
	b0 = Fn9660(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2597
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[138])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2598
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[130])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[136])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[139])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2600
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn9660(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[140])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G12
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[141])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G12
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[142])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2597
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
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
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2597
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
